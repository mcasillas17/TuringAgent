package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

// fakeLocalEngine is an OpenAI-compatible server on this machine that streams
// the given SSE data lines and records the one request it was sent.
type fakeLocalEngine struct {
	mu            sync.Mutex
	path          string
	authorization string
	body          map[string]any
}

func (f *fakeLocalEngine) serve(t *testing.T, chunks ...string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.path, f.authorization = r.URL.Path, r.Header.Get("authorization")
		_ = json.Unmarshal(raw, &f.body)
		f.mu.Unlock()
		w.Header().Set("content-type", "text/event-stream")
		for _, chunk := range chunks {
			fmt.Fprint(w, "data: "+chunk+"\n\n")
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	t.Cleanup(server.Close)
	return server.URL + "/v1"
}

func newLocalOpenAI(t *testing.T, baseURL, apiKey string) Provider {
	t.Helper()
	provider, err := NewLocal(LocalOptions{
		Engine: LocalEngineOpenAI, BaseURL: baseURL, APIKey: apiKey,
		ContextWindowTokens: 8192, MaxOutputTokens: 512,
	})
	if err != nil {
		t.Fatal(err)
	}
	return provider
}

func TestNewLocalBuildsOllamaForTheOllamaEngine(t *testing.T) {
	provider, err := NewLocal(LocalOptions{
		Engine: LocalEngineOllama, BaseURL: "http://host.docker.internal:11434", KeepAlive: "2m",
		ContextWindowTokens: 8192, MaxOutputTokens: 512,
	})
	if err != nil {
		t.Fatal(err)
	}
	ollama, ok := provider.(*Ollama)
	if !ok || provider.ID() != egress.LocalProvider {
		t.Fatalf("provider = %T %q, want Ollama as the local provider", provider, provider.ID())
	}
	// The configured keep-alive travels with every Ollama request.
	if string(ollama.keepAlive) != `"2m"` {
		t.Fatalf("keep-alive = %s, want \"2m\"", ollama.keepAlive)
	}
}

// The local route needs no consent because its engine is on this machine, so
// the OpenAI-compatible engine must never present a remote endpoint: the
// runtime's egress check reads exactly that.
func TestTheLocalOpenAIEngineIsNotAnEgressProvider(t *testing.T) {
	provider := newLocalOpenAI(t, "http://localhost:8000/v1", "")
	if _, ok := provider.(EgressProvider); ok {
		t.Fatalf("%T exposes an egress endpoint", provider)
	}
	if provider.ID() != egress.LocalProvider || provider.ContextWindowTokens() != 8192 || provider.MaxOutputTokens() != 512 {
		t.Fatalf("provider = %q %d %d", provider.ID(), provider.ContextWindowTokens(), provider.MaxOutputTokens())
	}
}

func TestNewLocalRefusesANonLocalURL(t *testing.T) {
	for _, engine := range []string{LocalEngineOllama, LocalEngineDS4, LocalEngineOpenAI} {
		if _, err := NewLocal(LocalOptions{
			Engine: engine, BaseURL: "http://192.168.1.20:8000/v1", ContextWindowTokens: 8192, MaxOutputTokens: 512,
		}); err == nil {
			t.Fatalf("%s accepted a LAN address", engine)
		}
	}
}

func TestNewLocalBuildsDS4AsConsentFreeLocalOpenAI(t *testing.T) {
	engine := &fakeLocalEngine{}
	url := engine.serve(t, `{"choices":[{"index":0,"delta":{"content":"ds4 ok"},"finish_reason":"stop"}]}`)
	provider, err := NewLocal(LocalOptions{
		Engine:              LocalEngineDS4,
		BaseURL:             url,
		APIKey:              "ds4-local-key",
		ContextWindowTokens: 16384,
		MaxOutputTokens:     1024,
	})
	if err != nil {
		t.Fatalf("NewLocal(ds4): %v", err)
	}
	if _, ok := provider.(EgressProvider); ok {
		t.Fatalf("ds4 provider %T must not implement EgressProvider", provider)
	}
	if provider.ID() != egress.LocalProvider || provider.ContextWindowTokens() != 16384 || provider.MaxOutputTokens() != 1024 {
		t.Fatalf("ds4 provider = %q %d/%d", provider.ID(), provider.ContextWindowTokens(), provider.MaxOutputTokens())
	}
	events, err := provider.StreamChat(context.Background(), ChatRequest{
		Model:    "deepseek-chat",
		Messages: []ChatMessage{{Role: "user", Content: "ping"}},
	})
	if err != nil {
		t.Fatalf("StreamChat: %v", err)
	}
	if got := deltaText(collectEvents(events)); got != "ds4 ok" {
		t.Fatalf("text = %q, want ds4 ok", got)
	}
	engine.mu.Lock()
	defer engine.mu.Unlock()
	if engine.authorization != "Bearer ds4-local-key" || engine.body["max_tokens"] != float64(1024) {
		t.Fatalf("ds4 request = auth %q body %v", engine.authorization, engine.body)
	}
}

func TestNewLocalRefusesAnUnknownEngineOrAKeyForOllama(t *testing.T) {
	if _, err := NewLocal(LocalOptions{Engine: "vllm", BaseURL: "http://localhost:8000/v1", ContextWindowTokens: 8192, MaxOutputTokens: 512}); err == nil {
		t.Fatal("an unknown engine was accepted")
	}
	if _, err := NewLocal(LocalOptions{
		Engine: LocalEngineOllama, BaseURL: "http://localhost:11434", APIKey: "k", ContextWindowTokens: 8192, MaxOutputTokens: 512,
	}); err == nil {
		t.Fatal("an API key was accepted for Ollama")
	}
}

func TestTheLocalOpenAIEngineStreamsAToolCall(t *testing.T) {
	for _, apiKey := range []string{"dsv4-local", ""} {
		engine := &fakeLocalEngine{}
		url := engine.serve(t,
			`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"system.time","arguments":"{}"}}]}}]}`,
			`{"choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`,
		)
		events, err := newLocalOpenAI(t, url, apiKey).StreamChat(context.Background(), ChatRequest{
			Model: "deepseek-chat", Messages: []ChatMessage{{Role: "user", Content: "time?"}},
			Tools: []ToolDefinition{{Name: "system.time", Parameters: map[string]any{"type": "object"}}},
		})
		if err != nil {
			t.Fatal(err)
		}
		var calls []ToolCall
		for _, event := range collectEvents(events) {
			calls = append(calls, event.ToolCalls...)
		}
		if len(calls) != 1 || calls[0].Name != "system.time" {
			t.Fatalf("tool calls = %+v, want system.time", calls)
		}
		engine.mu.Lock()
		_, maxTokens := engine.body["max_tokens"]
		_, maxCompletion := engine.body["max_completion_tokens"]
		wantAuth := ""
		if apiKey != "" {
			wantAuth = "Bearer " + apiKey
		}
		if engine.path != "/v1/chat/completions" || !maxTokens || maxCompletion || engine.authorization != wantAuth {
			t.Fatalf("request = %s auth %q body %v", engine.path, engine.authorization, engine.body)
		}
		engine.mu.Unlock()
	}
}

func deltaText(events []StreamEvent) string {
	var text strings.Builder
	for _, event := range events {
		if event.Type == "delta" {
			text.WriteString(event.Text)
		}
	}
	return text.String()
}

// A thinking model's reasoning arrives apart from its answer; Turing neither
// shows nor stores it.
func TestTheLocalOpenAIEngineDropsReasoning(t *testing.T) {
	engine := &fakeLocalEngine{}
	url := engine.serve(t,
		`{"choices":[{"index":0,"delta":{"reasoning_content":"hmm"}}]}`,
		`{"choices":[{"index":0,"delta":{"content":"Hi"},"finish_reason":"stop"}]}`,
	)
	events, err := newLocalOpenAI(t, url, "").StreamChat(context.Background(), ChatRequest{Model: "deepseek-v4-flash"})
	if err != nil {
		t.Fatal(err)
	}
	if text := deltaText(collectEvents(events)); text != "Hi" {
		t.Fatalf("text = %q, want only the answer", text)
	}
}

// A thinking model that spends its whole budget reasoning stops on length
// with nothing to show: that is the ordinary length stop, not an error.
func TestTheLocalOpenAIEngineReportsALengthStopWithNoText(t *testing.T) {
	engine := &fakeLocalEngine{}
	url := engine.serve(t,
		`{"choices":[{"index":0,"delta":{"reasoning_content":"still thinking"}}]}`,
		`{"choices":[{"index":0,"delta":{},"finish_reason":"length"}]}`,
	)
	events, err := newLocalOpenAI(t, url, "").StreamChat(context.Background(), ChatRequest{Model: "deepseek-v4-flash"})
	if err != nil {
		t.Fatal(err)
	}
	got := collectEvents(events)
	completed := 0
	for _, event := range got {
		if event.Type == "error" {
			t.Fatalf("events = %+v, want no error", got)
		}
		if event.Type == "completed" && event.FinishReason == "length" {
			completed++
		}
	}
	if text := deltaText(got); text != "" || completed != 1 {
		t.Fatalf("events = %+v, want one length completion and no text", got)
	}
}

// A local alias that happens to look like an OpenAI reasoning model is still a
// local model: the engine always gets max_tokens with the configured limit.
func TestTheLocalOpenAIEngineAlwaysSendsMaxTokens(t *testing.T) {
	for _, model := range []string{"o3", "gpt-5", "gpt-5-mini"} {
		engine := &fakeLocalEngine{}
		url := engine.serve(t, `{"choices":[{"index":0,"delta":{"content":"Hi"},"finish_reason":"stop"}]}`)
		events, err := newLocalOpenAI(t, url, "").StreamChat(context.Background(), ChatRequest{Model: model})
		if err != nil {
			t.Fatal(err)
		}
		collectEvents(events)
		engine.mu.Lock()
		maxTokens, hasMax := engine.body["max_tokens"]
		_, hasCompletion := engine.body["max_completion_tokens"]
		engine.mu.Unlock()
		if !hasMax || maxTokens != float64(512) || hasCompletion {
			t.Fatalf("%s: body = %v, want max_tokens 512 and no max_completion_tokens", model, engine.body)
		}
	}
}

func TestTheLocalOpenAIEngineForwardsReasoningEffortWithMaxTokens(t *testing.T) {
	engine := &fakeLocalEngine{}
	url := engine.serve(t, `{"choices":[{"index":0,"delta":{"content":"Hi"},"finish_reason":"stop"}]}`)
	events, err := newLocalOpenAI(t, url, "").StreamChat(context.Background(), ChatRequest{
		Model:           "deepseek-v4-flash",
		Messages:        []ChatMessage{{Role: "user", Content: "solve"}},
		ReasoningEffort: "high",
	})
	if err != nil {
		t.Fatal(err)
	}
	collectEvents(events)
	engine.mu.Lock()
	defer engine.mu.Unlock()
	if engine.body["max_tokens"] != float64(512) {
		t.Fatalf("max_tokens = %v, want 512", engine.body["max_tokens"])
	}
	if _, hasCompletion := engine.body["max_completion_tokens"]; hasCompletion {
		t.Fatalf("unexpected max_completion_tokens in body %v", engine.body)
	}
	if engine.body["reasoning_effort"] != "high" {
		t.Fatalf("reasoning_effort = %v, want \"high\" (body = %v)", engine.body["reasoning_effort"], engine.body)
	}
}

// ds4-server sends SSE keepalive comments during hidden reasoning, streams
// DSML tool calls as a start delta (arguments:"") followed by argument
// fragments without id/name, reports cached_tokens + cache_write_tokens in the
// trailing usage chunk, emits SSE event:error envelopes, and returns HTTP 408
// on stalled uploads.
func TestTheLocalOpenAIEngineHandlesDS4WireContract(t *testing.T) {
	t.Run("keepalives, live tool deltas, and cache usage", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("content-type", "text/event-stream")
			_, _ = io.WriteString(w, ": keepalive\n\n")
			_, _ = io.WriteString(w, `data: {"id":"ds4_1","object":"chat.completion.chunk","created":1767225600,"model":"deepseek-chat","choices":[{"index":0,"delta":{"role":"assistant"},"finish_reason":null}]}`+"\n\n")
			_, _ = io.WriteString(w, `data: {"id":"ds4_1","object":"chat.completion.chunk","created":1767225600,"model":"deepseek-chat","choices":[{"index":0,"delta":{"reasoning_content":"checking"},"finish_reason":null}]}`+"\n\n")
			_, _ = io.WriteString(w, ": keepalive\n\n")
			_, _ = io.WriteString(w, `data: {"id":"ds4_1","object":"chat.completion.chunk","created":1767225600,"model":"deepseek-chat","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_ds4_0","type":"function","function":{"name":"files_read","arguments":""}}]},"finish_reason":null}]}`+"\n\n")
			_, _ = io.WriteString(w, `data: {"id":"ds4_1","object":"chat.completion.chunk","created":1767225600,"model":"deepseek-chat","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"{\"path\":\"a.txt\"}"}}]},"finish_reason":null}]}`+"\n\n")
			_, _ = io.WriteString(w, `data: {"id":"ds4_1","object":"chat.completion.chunk","created":1767225600,"model":"deepseek-chat","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`+"\n\n")
			_, _ = io.WriteString(w, `data: {"id":"ds4_1","object":"chat.completion.chunk","created":1767225600,"model":"deepseek-chat","choices":[],"usage":{"prompt_tokens":120,"completion_tokens":14,"total_tokens":134,"prompt_tokens_details":{"cached_tokens":96,"cache_write_tokens":24}}}`+"\n\n")
			_, _ = io.WriteString(w, "data: [DONE]\n\n")
		}))
		t.Cleanup(server.Close)

		events, err := newLocalOpenAI(t, server.URL+"/v1", "").StreamChat(context.Background(), ChatRequest{
			Model:    "deepseek-chat",
			Messages: []ChatMessage{{Role: "user", Content: "read a.txt"}},
			Tools:    []ToolDefinition{{Name: "files_read", Parameters: map[string]any{"type": "object"}}},
		})
		if err != nil {
			t.Fatal(err)
		}
		got := collectEvents(events)
		if len(got) != 2 || got[0].Type != "tool_call" || got[1].Type != "completed" {
			t.Fatalf("events = %+v, want [tool_call, completed]", got)
		}
		if len(got[0].ToolCalls) != 1 || got[0].ToolCalls[0].ID != "call_ds4_0" ||
			got[0].ToolCalls[0].Name != "files_read" || got[0].ToolCalls[0].Arguments["path"] != "a.txt" {
			t.Fatalf("tool calls = %+v", got[0].ToolCalls)
		}
		usage := got[1].Usage
		if usage == nil || usage.InputTokens == nil || *usage.InputTokens != 120 ||
			usage.OutputTokens == nil || *usage.OutputTokens != 14 ||
			usage.CacheReadTokens == nil || *usage.CacheReadTokens != 96 ||
			usage.CacheCreationTokens == nil || *usage.CacheCreationTokens != 24 {
			t.Fatalf("usage = %+v, want input=120 output=14 cacheRead=96 cacheCreation=24", usage)
		}
	})

	t.Run("SSE error event", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("content-type", "text/event-stream")
			_, _ = io.WriteString(w, "event: error\ndata: {\"error\":{\"message\":\"backend failure\",\"type\":\"server_error\"}}\n\n")
		}))
		t.Cleanup(server.Close)

		events, err := newLocalOpenAI(t, server.URL+"/v1", "").StreamChat(context.Background(), ChatRequest{Model: "deepseek-chat"})
		if err != nil {
			t.Fatal(err)
		}
		got := collectEvents(events)
		if len(got) != 1 || got[0].Type != "error" || got[0].Code != "model_unavailable" ||
			got[0].Origin != turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL {
			t.Fatalf("events = %+v, want model_unavailable protocol error", got)
		}
	})

	t.Run("HTTP 408 request timeout is unavailable without retry", func(t *testing.T) {
		requests := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests++
			w.Header().Set("content-type", "application/json")
			w.WriteHeader(http.StatusRequestTimeout)
			_, _ = io.WriteString(w, `{"error":{"message":"request timed out","type":"request_timeout"}}`)
		}))
		t.Cleanup(server.Close)

		events, err := newLocalOpenAI(t, server.URL+"/v1", "").StreamChat(context.Background(), ChatRequest{Model: "deepseek-chat"})
		if err != nil {
			t.Fatal(err)
		}
		got := collectEvents(events)
		if requests != 1 {
			t.Fatalf("requests = %d, want 1 (408 must not retry without stream_options)", requests)
		}
		if len(got) != 1 || got[0].Type != "error" || got[0].Code != "model_unavailable" ||
			got[0].Origin != turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL {
			t.Fatalf("events = %+v, want model_unavailable protocol error", got)
		}
	})
}
