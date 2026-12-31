package app

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	runtimetestkit "github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/testkit"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestWebServiceAuthIsolationBetweenPublicApprovalConsumerAndRuntime(t *testing.T) {
	app, err := New(config.Config{
		ClientAPIKey:          "client",
		RuntimeToken:          "internal",
		ApprovalConsumerToken: "internal-approval-consumer",
		ApprovalJWTSecret:     "approval-secret",
		EgressSigningSecret:   "egress-secret",
		DatabasePath:          t.TempDir() + "/turing.db",
		LocalModel:            "llama3.2",
		OpenAIModel:           "gpt-4o-mini",
		WebEnabled:            true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Stop)

	publicConn := newBufconnClient(t, app.PublicServer)
	internalConn := newBufconnClient(t, app.InternalServer)

	// 1. Public server does not expose WebService at all.
	publicCtx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer client")
	if _, err := turingv1.NewWebServiceClient(publicConn).ListWebTools(publicCtx, &turingv1.ListWebToolsRequest{}); status.Code(err) != codes.Unimplemented {
		t.Fatalf("public ListWebTools err = %v, want Unimplemented", err)
	}

	// 2. Approval consumer identity cannot access WebService.
	consumerCtx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer internal-approval-consumer")
	if _, err := turingv1.NewWebServiceClient(internalConn).ListWebTools(consumerCtx, &turingv1.ListWebToolsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("approval-consumer ListWebTools err = %v, want PermissionDenied", err)
	}

	// 3. Runtime identity CAN discover web tools.
	runtimeCtx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer internal")
	resp, err := turingv1.NewWebServiceClient(internalConn).ListWebTools(runtimeCtx, &turingv1.ListWebToolsRequest{})
	if err != nil {
		t.Fatalf("runtime ListWebTools err = %v", err)
	}
	if len(resp.GetTools()) != 1 || resp.GetTools()[0].GetToolName() != "web.fetch" {
		t.Fatalf("runtime ListWebTools = %+v, want [web.fetch]", resp.GetTools())
	}
}

type fakeWebOllama struct {
	mu           sync.Mutex
	seenSearch   bool
	seenFetch    bool
	toolMessages []string
}

func (f *fakeWebOllama) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	request := string(body)
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/x-ndjson")
	switch {
	case strings.Contains(request, "TURING_RETRIEVED_WEB_FETCH_"):
		f.toolMessages = append(f.toolMessages, request)
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":"Done researching from search and fetched page."},"done":true,"done_reason":"stop"}`+"\n")
	case strings.Contains(request, "TURING_RETRIEVED_WEB_SEARCH_"):
		f.toolMessages = append(f.toolMessages, request)
		f.seenFetch = true
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":"","tool_calls":[{"function":{"name":"web.fetch","arguments":{"url":"https://docs.go.dev/release"}}}]},"done":true,"done_reason":"tool_calls"}`+"\n")
	case strings.Contains(request, `"web.search"`):
		f.seenSearch = true
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":"","tool_calls":[{"function":{"name":"web.search","arguments":{"query":"go release","limit":2}}}]},"done":true,"done_reason":"tool_calls"}`+"\n")
	default:
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":"No web tools offered."},"done":true,"done_reason":"stop"}`+"\n")
	}
}

func TestWebSearchAndFetchEndToEndThroughRuntimeWithConsentApprovalAndRedaction(t *testing.T) {
	const searchSecret = "sk-e2e-web-search-secret-4242"

	app, err := New(config.Config{
		ClientAPIKey:          "client",
		RuntimeToken:          "internal",
		ApprovalConsumerToken: "internal-approval-consumer",
		ApprovalJWTSecret:     "approval-secret",
		EgressSigningSecret:   "egress-secret",
		DatabasePath:          t.TempDir() + "/turing.db",
		LocalModel:            "llama3.2",
		OpenAIModel:           "gpt-4o-mini",
		ApprovalTTLMS:         30000,
		JobTimeoutMS:          30000,
		JobMaxAttempts:        1,
		WebEnabled:            true,
		WebSearchProvider:     "brave",
		WebSearchEndpoint:     "https://search.example.test/res/v1/web/search",
		WebSearchAPIKey:       searchSecret,
		WebAllowedDomains:     []string{"docs.go.dev"},
		WebMaxResponseBytes:   64 * 1024,
		WebTimeoutMS:          5000,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Stop)

	app.WebService.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Host {
		case "search.example.test":
			if got := req.Header.Get("X-Subscription-Token"); got != searchSecret {
				t.Errorf("search API key header = %q, want %q", got, searchSecret)
			}
			body := `{"web":{"results":[{"title":"Go Releases ` + searchSecret + `","url":"https://docs.go.dev/release","description":"Official notes"}]}}`
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    req,
			}, nil
		case "docs.go.dev":
			if req.Header.Get("X-Subscription-Token") != "" || req.Header.Get("Authorization") != "" {
				t.Error("web.fetch must never send search credentials to fetched pages")
			}
			html := `<html><head><title>Go Release Notes</title><script>evil()</script></head><body><h1>Go 1.26</h1><p>Stable release.</p></body></html>`
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/html; charset=utf-8"}},
				Body:       io.NopCloser(strings.NewReader(html)),
				Request:    req,
			}, nil
		default:
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Header:     http.Header{"Content-Type": []string{"text/plain"}},
				Body:       io.NopCloser(strings.NewReader("unexpected host")),
				Request:    req,
			}, nil
		}
	})})

	model := &fakeWebOllama{}
	ollamaSrv := httptest.NewServer(model)
	t.Cleanup(ollamaSrv.Close)

	publicConn := newBufconnClient(t, app.PublicServer)
	internalConn := newBufconnClient(t, app.InternalServer)
	publicCtx, cancelPublic := context.WithTimeout(
		metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer client"),
		20*time.Second,
	)
	defer cancelPublic()

	workerCtx, stopWorker := context.WithCancel(context.Background())
	workerDone := make(chan error, 1)
	go func() {
		workerDone <- runtimetestkit.RunWorker(workerCtx, runtimetestkit.WorkerConfig{
			Conn:               internalConn,
			RuntimeToken:       "internal",
			WorkerID:           "web-e2e-runtime",
			MaxConcurrentRuns:  1,
			MaxToolCallsPerRun: 10,
			ApprovalTimeout:    15 * time.Second,
			OpenAIBaseURL:      ollamaSrv.URL,
			OpenAIModel:        "unused",
			OllamaBaseURL:      ollamaSrv.URL,
			LocalModel:         "llama3.2",
		})
	}()
	t.Cleanup(func() {
		stopWorker()
		select {
		case <-workerDone:
		case <-time.After(5 * time.Second):
		}
	})

	sessionsClient := turingv1.NewSessionServiceClient(publicConn)
	chatClient := turingv1.NewChatServiceClient(publicConn)
	approvalsClient := turingv1.NewApprovalServiceClient(publicConn)

	// Wait until worker discovers web.fetch and web.search.
	deadline := time.Now().Add(5 * time.Second)
	for {
		listed, listErr := sessionsClient.ListTools(publicCtx, &turingv1.ListToolsRequest{})
		if listErr == nil {
			haveFetch, haveSearch := false, false
			for _, tool := range listed.GetTools() {
				if tool.GetServerName() == "web" && tool.GetToolName() == "web.fetch" {
					haveFetch = true
				}
				if tool.GetServerName() == "web" && tool.GetToolName() == "web.search" {
					haveSearch = true
				}
			}
			if haveFetch && haveSearch {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for worker to advertise web.fetch and web.search")
		}
		time.Sleep(25 * time.Millisecond)
	}

	created, err := sessionsClient.CreateSession(publicCtx, &turingv1.CreateSessionRequest{Title: "Web E2E"})
	if err != nil {
		t.Fatal(err)
	}
	sessionID := created.GetSessionId()

	// PrepareRemoteEgress must disclose both web destinations.
	prep, err := chatClient.PrepareRemoteEgress(publicCtx, &turingv1.PrepareRemoteEgressRequest{
		SessionId:      sessionID,
		Content:        "Check the Go release notes",
		ContentType:    "text",
		AgentId:        turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:          "llama3.2",
		IdempotencyKey: "web_e2e_1",
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress: %v", err)
	}
	disclosure := prep.GetDisclosure()
	if disclosure == nil || len(disclosure.GetWebDestinations()) != 2 {
		t.Fatalf("disclosure = %+v, want 2 web destinations", disclosure)
	}

	// Send with consent; approve both web.search and web.fetch as their approval_requested events arrive.
	stream, err := chatClient.SendMessage(publicCtx, &turingv1.SendMessageRequest{
		SessionId:      sessionID,
		Content:        "Check the Go release notes",
		ContentType:    "text",
		AgentId:        turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:          "llama3.2",
		IdempotencyKey: "web_e2e_1",
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  disclosure.GetChallenge(),
			Acknowledged:               true,
			AcknowledgedDataCategories: slices.Clone(disclosure.GetDataCategories()),
		},
	})
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}

	approvedCount := 0
	var finalContent string
	for {
		event, recvErr := stream.Recv()
		if recvErr != nil {
			t.Fatalf("stream.Recv: %v", recvErr)
		}
		if persisted := event.GetPersistedEvent(); persisted != nil &&
			persisted.GetType() == turingv1.TuringEventType_TURING_EVENT_TYPE_APPROVAL_REQUESTED {
			payload := persisted.GetPayload().AsMap()
			approvalID, _ := payload["approvalId"].(string)
			if approvalID == "" {
				approvalID, _ = payload["approval_id"].(string)
			}
			details, err := approvalsClient.GetApprovalDetails(publicCtx, &turingv1.GetApprovalDetailsRequest{
				ApprovalId: approvalID,
			})
			if err != nil {
				t.Fatalf("GetApprovalDetails(%s): %v", approvalID, err)
			}
			if _, err := approvalsClient.ApproveApproval(publicCtx, &turingv1.ApproveApprovalRequest{
				ApprovalId:  approvalID,
				PreviewHash: details.GetPreviewHash(),
				ArgsHash:    details.GetArgsHash(),
			}); err != nil {
				t.Fatalf("ApproveApproval(%s): %v", approvalID, err)
			}
			approvedCount++
		}
		if completed := event.GetMessageCompleted(); completed != nil {
			finalContent = completed.GetContent()
		}
		if event.GetRunCompleted() != nil {
			break
		}
		if failed := event.GetRunFailed(); failed != nil {
			t.Fatalf("run failed unexpectedly: %+v", failed)
		}
	}

	if approvedCount != 2 {
		t.Fatalf("approved calls = %d, want 2 (web.search and web.fetch)", approvedCount)
	}
	if !strings.Contains(finalContent, "Done researching") {
		t.Fatalf("final assistant content = %q", finalContent)
	}
	model.mu.Lock()
	defer model.mu.Unlock()
	if !model.seenSearch || !model.seenFetch || len(model.toolMessages) != 2 {
		t.Fatalf("model did not observe both framed web tool responses: seenSearch=%v seenFetch=%v toolMessages=%d", model.seenSearch, model.seenFetch, len(model.toolMessages))
	}
	for _, msg := range model.toolMessages {
		if strings.Contains(msg, searchSecret) {
			t.Fatalf("search API secret leaked to model context: %s", msg)
		}
		if strings.Contains(msg, "evil()") {
			t.Fatalf("HTML script content leaked to model context: %s", msg)
		}
	}
}
