package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	runtimetestkit "github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/testkit"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestMultiLocalEnginesConcurrentOllamaAndDS4 proves one worker can advertise
// and serve BOTH Ollama and DS4 concurrently, selectable per conversation with
// zero remote egress consent, while preserving MODEL_PROVIDER_OLLAMA wire
// compatibility.
func TestMultiLocalEnginesConcurrentOllamaAndDS4(t *testing.T) {
	var ollamaCalls atomic.Int32
	ollamaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			http.NotFound(w, r)
			return
		}
		ollamaCalls.Add(1)
		w.Header().Set("content-type", "application/x-ndjson")
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":"answer-from-ollama"},"done":false}`+"\n")
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":""},"done":true,"prompt_eval_count":10,"eval_count":4}`+"\n")
	}))
	defer ollamaServer.Close()

	var ds4Calls atomic.Int32
	ds4Server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		ds4Calls.Add(1)
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("content-type", "text/event-stream")
		_, _ = fmt.Fprintf(w, `data: {"choices":[{"index":0,"delta":{"content":"answer-from-ds4 (%s)"},"finish_reason":null}]}`+"\n\n", body["model"])
		_, _ = io.WriteString(w, `data: {"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`+"\n\n")
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
	}))
	defer ds4Server.Close()

	h := newGRPCHarness(t, withoutRuntimeWorker())
	workerCtx, stopWorker := context.WithCancel(context.Background())
	workerDone := make(chan error, 1)
	go func() {
		workerDone <- runtimetestkit.RunWorker(workerCtx, runtimetestkit.WorkerConfig{
			Conn:              h.internalConn,
			RuntimeToken:      integrationRuntimeToken,
			WorkerID:          "worker-multi-local-e2e",
			MaxConcurrentRuns: 2,
			OpenAIBaseURL:     h.fakeModel.server.URL,
			OpenAIAPIKey:      integrationOpenAIKey,
			OpenAIModel:       "gpt-4o-mini",
			OllamaBaseURL:     ollamaServer.URL,
			LocalModel:        "qwen2.5:7b",
			DS4BaseURL:        ds4Server.URL + "/v1",
			DS4Model:          "deepseek-chat",
			MCPSystemBaseURL:  h.systemMCP.server.URL,
			MCPFilesBaseURL:   h.filesMCP.server.URL,
			MCPSystemToken:    integrationSystemToken,
			MCPFilesToken:     integrationFilesToken,
		})
	}()
	t.Cleanup(func() {
		stopWorker()
		<-workerDone
	})

	ctx, cancel := context.WithTimeout(h.clientContext(), 20*time.Second)
	defer cancel()
	pubCtx := ctx

	// Wait until GetConfig reports both ollama and ds4 available.
	var cfgResp *turingv1.GetConfigResponse
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var err error
		cfgResp, err = h.sessions.GetConfig(pubCtx, &turingv1.GetConfigRequest{})
		if err == nil && len(cfgResp.GetLocalEngines()) >= 2 &&
			cfgResp.GetLocalEngines()[0].GetAvailable() &&
			cfgResp.GetLocalEngines()[1].GetAvailable() {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if cfgResp == nil || cfgResp.GetDefaultLocalEngineId() != "ollama" || len(cfgResp.GetLocalEngines()) != 2 {
		t.Fatalf("GetConfig local engines = %+v, default = %q", cfgResp.GetLocalEngines(), cfgResp.GetDefaultLocalEngineId())
	}

	// Session 1 uses default local engine (ollama).
	sessOllama, err := h.sessions.CreateSession(pubCtx, &turingv1.CreateSessionRequest{Title: "Ollama chat"})
	if err != nil {
		t.Fatal(err)
	}
	// Session 2 pins ds4 via SessionService.SetSessionLocalEngine.
	sessDS4, err := h.sessions.CreateSession(pubCtx, &turingv1.CreateSessionRequest{Title: "DS4 chat"})
	if err != nil {
		t.Fatal(err)
	}
	setResp, err := h.sessions.SetSessionLocalEngine(pubCtx, &turingv1.SetSessionLocalEngineRequest{
		SessionId:     sessDS4.GetSessionId(),
		LocalEngineId: "ds4",
	})
	if err != nil {
		t.Fatalf("SetSessionLocalEngine(ds4): %v", err)
	}
	if setResp.GetEffectiveLocalEngineId() != "ds4" || setResp.GetEngine().GetModel() != "deepseek-chat" {
		t.Fatalf("SetSessionLocalEngine = %+v", setResp)
	}

	// PrepareRemoteEgress returns nil disclosure for DS4 (strictly local, zero consent).
	preflight, err := h.chat.PrepareRemoteEgress(pubCtx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sessDS4.GetSessionId(),
		Content:   "hi ds4",
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress(ds4): %v", err)
	}
	if preflight.GetDisclosure() != nil {
		t.Fatalf("expected consent-free local DS4 route, got disclosure %+v", preflight.GetDisclosure())
	}

	// Send on Session 1 (Ollama) and Session 2 (DS4) without consent or model override.
	replyOllama := sendAndWaitForContent(t, pubCtx, h.chat, &turingv1.SendMessageRequest{
		SessionId: sessOllama.GetSessionId(),
		Content:   "hello ollama",
	})
	if replyOllama != "answer-from-ollama" {
		t.Fatalf("ollama reply = %q, want answer-from-ollama", replyOllama)
	}

	replyDS4 := sendAndWaitForContent(t, pubCtx, h.chat, &turingv1.SendMessageRequest{
		SessionId: sessDS4.GetSessionId(),
		Content:   "hello ds4",
	})
	if replyDS4 != "answer-from-ds4 (deepseek-chat)" {
		t.Fatalf("ds4 reply = %q, want answer-from-ds4 (deepseek-chat)", replyDS4)
	}
	if ollamaCalls.Load() != 1 || ds4Calls.Load() != 1 {
		t.Fatalf("provider calls: ollama=%d ds4=%d, want 1 and 1", ollamaCalls.Load(), ds4Calls.Load())
	}

	// Per-request local_engine_id override on Session 1 routes a single turn to DS4.
	replyOverride := sendAndWaitForContent(t, pubCtx, h.chat, &turingv1.SendMessageRequest{
		SessionId:     sessOllama.GetSessionId(),
		Content:       "one-off ds4",
		LocalEngineId: "ds4",
	})
	if !strings.HasPrefix(replyOverride, "answer-from-ds4") {
		t.Fatalf("override reply = %q, want ds4 reply", replyOverride)
	}

	// Requesting an unconfigured local_engine_id fails before enqueue.
	badStream, err := h.chat.SendMessage(pubCtx, &turingv1.SendMessageRequest{
		SessionId:     sessOllama.GetSessionId(),
		Content:       "hello missing",
		LocalEngineId: "openai",
	})
	if err == nil {
		_, err = badStream.Recv()
	}
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("unavailable local_engine_id error = %v, want FailedPrecondition", err)
	}
}

func sendAndWaitForContent(t *testing.T, ctx context.Context, client turingv1.ChatServiceClient, req *turingv1.SendMessageRequest) string {
	t.Helper()
	stream, err := client.SendMessage(ctx, req)
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	var content string
	for {
		ev, err := stream.Recv()
		if err == io.EOF {
			return content
		}
		if err != nil {
			t.Fatalf("SendMessage Recv: %v", err)
		}
		if done := ev.GetMessageCompleted(); done != nil {
			content = done.GetContent()
		}
		if failed := ev.GetRunFailed(); failed != nil {
			t.Fatalf("run failed: %+v", failed)
		}
		if ev.GetRunCompleted() != nil {
			return content
		}
	}
}
