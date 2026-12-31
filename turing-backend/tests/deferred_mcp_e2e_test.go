package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	runtimetestkit "github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/testkit"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
	orchestratortestkit "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/testkit"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// TestDeferredMCPReleasesSingleWorkerSlotAtConcurrencyOne is the normative
// MCPP-005 end-to-end acceptance proof:
//   - TURING_MAX_CONCURRENT_RUNS_GENERAL=1 (single worker slot!)
//   - Session A invokes a modern 2026-07-28 MCP tool returning resultType="task"
//   - Session A receives the deferred receipt, finishes its turn, and RELEASES
//     the single worker slot while the remote MCP task is still working
//   - An unrelated turn on Session B claims that exact single worker slot and
//     completes end-to-end while Session A's remote MCP task is STILL working!
//   - Once the remote peer completes the task, the orchestrator background
//     poller finalizes the operation, joins it into a single local-model
//     continuation on Session A, and the worker executes Session A's answer
//     with zero taskId leakage!
func TestDeferredMCPReleasesSingleWorkerSlotAtConcurrencyOne(t *testing.T) {
	const opaqueTaskSecret = "e2e-opaque-task-bearer-secret-4242"

	var (
		taskCanFinish atomic.Bool
		callCount     atomic.Int32
		getCount      atomic.Int32
	)
	taskPeer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case mcpwire.MethodServerDiscover:
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
		case "tools/list":
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","tools":[{"name":"asyncpeer.compile","description":"Long remote build","inputSchema":{"type":"object","properties":{"target":{"type":"string"}}}}]}}`, req.ID)
		case "tools/call":
			callCount.Add(1)
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":%q,"status":"working","pollIntervalMs":2000,"ttlMs":120000}}`, req.ID, opaqueTaskSecret)
		case mcpwire.MethodTasksGet:
			getCount.Add(1)
			if !taskCanFinish.Load() {
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":%q,"status":"working","statusMessage":"compiling"}}`, req.ID, opaqueTaskSecret)
				return
			}
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":%q,"status":"completed","result":{"content":[{"type":"text","text":"artifact-ready-v9"}]}}}`, req.ID, opaqueTaskSecret)
		}
	}))
	t.Cleanup(taskPeer.Close)

	// Fake local OpenAI-compatible engine serving a deterministic local model:
	// - Session A turn 1: emits a tool call to asyncpeer.compile, then after
	//   receiving the deferred receipt emits "Build started asynchronously."
	// - Session B turn: answers "Session B ran while slot was free!"
	// - Session A continuation (sees DELEGATION_RESULTS with artifact-ready-v9):
	//   answers "Continuation confirmed: artifact-ready-v9"
	var modelMu sync.Mutex
	var modelCalls int
	localModelServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		modelMu.Lock()
		modelCalls++
		modelMu.Unlock()

		w.Header().Set("Content-Type", "text/event-stream")
		last := body.Messages[len(body.Messages)-1]
		switch {
		case last.Role == "user" && strings.Contains(last.Content, "start remote compile"):
			// Ask for asyncpeer.compile tool call.
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"call_compile_1\",\"type\":\"function\",\"function\":{\"name\":\"asyncpeer.compile\",\"arguments\":\"{\\\"target\\\":\\\"prod\\\"}\"}}]}}]}\n\n")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"tool_calls\"}]}\n\n")
			fmt.Fprint(w, "data: [DONE]\n\n")
		case last.Role == "tool":
			// Saw deferred receipt -> finish turn 1 and release worker slot!
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Build started asynchronously.\"}}]}\n\n")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n")
			fmt.Fprint(w, "data: [DONE]\n\n")
		case last.Role == "user" && strings.Contains(last.Content, "unrelated quick check"):
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Session B ran while slot was free!\"}}]}\n\n")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n")
			fmt.Fprint(w, "data: [DONE]\n\n")
		case last.Role == "user" && strings.Contains(last.Content, "artifact-ready-v9"):
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Continuation confirmed: artifact-ready-v9\"}}]}\n\n")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n")
			fmt.Fprint(w, "data: [DONE]\n\n")
		default:
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Unexpected prompt\"}}]}\n\n")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n")
			fmt.Fprint(w, "data: [DONE]\n\n")
		}
	}))
	t.Cleanup(localModelServer.Close)

	backendRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(artifactDir(t, backendRoot), fmt.Sprintf("%s-%d.db", sanitizeName(t.Name()), time.Now().UnixNano()))
	systemMCP := newFakeMCPServer("system", integrationSystemToken)
	systemMCP.enableTimeTool()
	filesMCP := newFakeMCPServer("files", integrationFilesToken)
	t.Cleanup(systemMCP.server.Close)
	t.Cleanup(filesMCP.server.Close)

	app, err := orchestratortestkit.NewApp(orchestratortestkit.Config{
		ClientAPIKey:              integrationClientKey,
		RuntimeToken:              integrationRuntimeToken,
		ApprovalConsumerToken:     integrationApprovalConsumerToken,
		FilesMCPEnabled:           true,
		ApprovalJWTSecret:         integrationApprovalKey,
		EgressSigningSecret:       "integration-egress-signing-key",
		IntegrationKey:            strings.Repeat("cd", 32),
		DatabasePath:              dbPath,
		LocalModel:                "fake-local-model",
		OpenAIBaseURL:             localModelServer.URL,
		OpenAIModel:               "fake-openai",
		OpenAIEnabled:             false,
		MCPClientEra:              mcpwire.ClientEraDual,
		MCPTasksEnabled:           true,
		MCPDeferredResultsEnabled: true,
		MCPDeferredTimeoutMS:      30 * 60 * 1000,
		MaxConcurrentRunsGeneral:  1,
		MaxToolCallsPerRun:        10,
		ApprovalTTLMS:             65000,
	})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	t.Cleanup(app.Stop)

	// Route synthetic public HTTPS remote_url host to the local httptest peer.
	app.SetMCPHTTPClient(&http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			cloned := req.Clone(req.Context())
			cloned.URL.Scheme = "http"
			cloned.URL.Host = strings.TrimPrefix(taskPeer.URL, "http://")
			cloned.RequestURI = ""
			return taskPeer.Client().Transport.RoundTrip(cloned)
		}),
	})

	publicLis := bufconn.Listen(4 * 1024 * 1024)
	internalLis := bufconn.Listen(4 * 1024 * 1024)
	go serveBufconn(app.PublicServer, publicLis)
	go serveBufconn(app.InternalServer, internalLis)
	t.Cleanup(func() {
		_ = publicLis.Close()
		_ = internalLis.Close()
	})

	publicConn := dialBufconn(t, publicLis)
	internalConn := dialBufconn(t, internalLis)
	t.Cleanup(func() {
		_ = publicConn.Close()
		_ = internalConn.Close()
	})

	ctx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer "+integrationClientKey))
	sessionsClient := turingv1.NewSessionServiceClient(publicConn)
	chatClient := turingv1.NewChatServiceClient(publicConn)
	mcpClient := turingv1.NewMcpRegistryServiceClient(publicConn)
	eventsClient := turingv1.NewEventServiceClient(publicConn)

	// Register & enable our modern 2026-07-28 remote_url MCP task server via public API.
	regResp, err := mcpClient.RegisterMcpServer(ctx, &turingv1.RegisterMcpServerRequest{
		Name: "asyncpeer",
		Url:  "https://asyncpeer.example/mcp",
		Tier: turingv1.McpServerTier_MCP_SERVER_TIER_REMOTE_URL,
	})
	if err != nil {
		t.Fatalf("RegisterMcpServer: %v", err)
	}
	if _, err := mcpClient.SetMcpServerEnabled(ctx, &turingv1.SetMcpServerEnabledRequest{
		ServerId: regResp.GetServerId(),
		Enabled:  true,
	}); err != nil {
		t.Fatalf("SetMcpServerEnabled: %v", err)
	}
	if _, err := mcpClient.UpdateMcpToolPolicy(ctx, &turingv1.UpdateMcpToolPolicyRequest{
		ServerId: regResp.GetServerId(),
		ToolName: "asyncpeer.compile",
		Policy:   turingv1.ToolPolicy_TOOL_POLICY_SAFE,
	}); err != nil {
		t.Fatalf("UpdateMcpToolPolicy: %v", err)
	}

	// Start ONE single-slot runtime worker (MaxConcurrentRuns: 1).
	workerCtx, workerCancel := context.WithCancel(context.Background())
	workerDone := make(chan error, 1)
	go func() {
		err := runtimetestkit.RunWorker(workerCtx, runtimetestkit.WorkerConfig{
			Conn:               internalConn,
			RuntimeToken:       integrationRuntimeToken,
			WorkerID:           "worker-single-slot",
			MaxConcurrentRuns:  1,
			MaxToolCallsPerRun: 10,
			LocalOpenAIBaseURL: localModelServer.URL,
			LocalModel:         "fake-local-model",
			OpenAIBaseURL:      localModelServer.URL,
			OpenAIAPIKey:       integrationOpenAIKey,
			OpenAIModel:        "fake-openai",
			MCPSystemBaseURL:   systemMCP.server.URL,
			MCPFilesBaseURL:    filesMCP.server.URL,
			MCPSystemToken:     integrationSystemToken,
			MCPFilesToken:      integrationFilesToken,
		})
		if err != nil && !strings.Contains(err.Error(), "context canceled") && status.Code(err) != codes.Canceled {
			workerDone <- err
			return
		}
		workerDone <- nil
	}()
	t.Cleanup(func() {
		workerCancel()
		<-workerDone
	})

	// Wait until the single-slot worker advertises the local model + asyncpeer.compile.
	waitDeadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(waitDeadline) {
		if err := app.ValidateRuntimeRoute(
			context.Background(), "general_assistant", "ollama", "fake-local-model",
		); err == nil {
			toolsResp, terr := sessionsClient.ListTools(ctx, &turingv1.ListToolsRequest{})
			if terr == nil {
				found := false
				for _, tool := range toolsResp.GetTools() {
					if tool.GetServerName() == "asyncpeer" && tool.GetToolName() == "asyncpeer.compile" {
						found = true
						break
					}
				}
				if found {
					break
				}
			}
		}
		time.Sleep(50 * time.Millisecond)
	}

	// Create Session A and Session B.
	sessA, err := sessionsClient.CreateSession(ctx, &turingv1.CreateSessionRequest{Title: "Session A"})
	if err != nil {
		t.Fatal(err)
	}
	sessB, err := sessionsClient.CreateSession(ctx, &turingv1.CreateSessionRequest{Title: "Session B"})
	if err != nil {
		t.Fatal(err)
	}

	// 1. PrepareRemoteEgress + SendMessage on Session A -> confirms disclosure
	//    covers deferred polling, invokes asyncpeer.compile -> deferred receipt
	//    -> Session A turn 1 completes and RELEASES the single worker slot!
	prepA, err := chatClient.PrepareRemoteEgress(ctx, &turingv1.PrepareRemoteEgressRequest{
		SessionId:      sessA.GetSessionId(),
		Content:        "start remote compile",
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:          "fake-local-model",
		IdempotencyKey: "e2e-session-a-1",
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress A: %v", err)
	}
	discA := prepA.GetDisclosure()
	if discA == nil || !discA.GetRemoteMcpDeferredPolling() {
		t.Fatalf("Session A disclosure = %+v, want RemoteMcpDeferredPolling=true", discA)
	}
	streamA, err := chatClient.SendMessage(ctx, &turingv1.SendMessageRequest{
		SessionId:      sessA.GetSessionId(),
		Content:        "start remote compile",
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:          "fake-local-model",
		IdempotencyKey: "e2e-session-a-1",
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  discA.GetChallenge(),
			Acknowledged:               true,
			AcknowledgedDataCategories: discA.GetDataCategories(),
		},
	})
	if err != nil {
		t.Fatalf("SendMessage A: %v", err)
	}
	var turnACompleted bool
	for {
		ev, err := streamA.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("streamA Recv: %v", err)
		}
		if ev.GetRunCompleted() != nil {
			turnACompleted = true
		}
	}
	if !turnACompleted {
		t.Fatal("Session A turn 1 did not complete after deferred receipt")
	}

	// Confirm Session A has a live non-terminal remote operation!
	opsBefore, err := mcpClient.ListRemoteOperations(ctx, &turingv1.ListRemoteOperationsRequest{SessionId: sessA.GetSessionId()})
	if err != nil || len(opsBefore.GetOperations()) != 1 {
		t.Fatalf("ListRemoteOperations before B = %+v, %v", opsBefore, err)
	}
	if state := opsBefore.GetOperations()[0].GetState(); state != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_PENDING &&
		state != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_WORKING {
		t.Fatalf("Session A op state before B = %v, want PENDING/WORKING", state)
	}

	// 2. While Session A's remote MCP task is STILL waiting, run Session B on
	//    the EXACT SAME single-slot worker (TURING_MAX_CONCURRENT_RUNS_GENERAL=1)!
	prepB, err := chatClient.PrepareRemoteEgress(ctx, &turingv1.PrepareRemoteEgressRequest{
		SessionId:      sessB.GetSessionId(),
		Content:        "unrelated quick check",
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:          "fake-local-model",
		IdempotencyKey: "e2e-session-b-1",
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress B: %v", err)
	}
	reqB := &turingv1.SendMessageRequest{
		SessionId:      sessB.GetSessionId(),
		Content:        "unrelated quick check",
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:          "fake-local-model",
		IdempotencyKey: "e2e-session-b-1",
	}
	if discB := prepB.GetDisclosure(); discB != nil {
		reqB.RemoteEgressConsent = &turingv1.RemoteEgressConsent{
			Challenge:                  discB.GetChallenge(),
			Acknowledged:               true,
			AcknowledgedDataCategories: discB.GetDataCategories(),
		}
	}
	streamB, err := chatClient.SendMessage(ctx, reqB)
	if err != nil {
		t.Fatalf("SendMessage B while A waits: %v", err)
	}
	var bText strings.Builder
	for {
		ev, err := streamB.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("streamB Recv: %v", err)
		}
		if delta := ev.GetTokenDelta(); delta != nil {
			bText.WriteString(delta.GetDelta())
		}
	}
	if !strings.Contains(bText.String(), "Session B ran while slot was free!") {
		t.Fatalf("Session B answer = %q, want confirmation it ran while A's remote task waited", bText.String())
	}

	// 3. Unblock the remote MCP peer -> background poller detects completion,
	//    joins into Session A's local-model continuation, and single worker
	//    completes Session A's continuation turn!
	taskCanFinish.Store(true)

	contDeadline := time.Now().Add(15 * time.Second)
	var continuationAnswered bool
	for time.Now().Before(contDeadline) {
		msgs, err := sessionsClient.ListMessages(ctx, &turingv1.ListMessagesRequest{SessionId: sessA.GetSessionId(), Limit: 20})
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range msgs.GetMessages() {
			if strings.Contains(m.GetContent(), opaqueTaskSecret) {
				t.Fatalf("message leaked opaque taskId: %s", m.GetContent())
			}
			if strings.Contains(m.GetContent(), "Continuation confirmed: artifact-ready-v9") {
				continuationAnswered = true
			}
		}
		if continuationAnswered {
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
	if !continuationAnswered {
		t.Fatal("Session A continuation run did not complete after remote MCP task finished")
	}

	opsAfter, err := mcpClient.ListRemoteOperations(ctx, &turingv1.ListRemoteOperationsRequest{SessionId: sessA.GetSessionId()})
	if err != nil || len(opsAfter.GetOperations()) != 1 {
		t.Fatalf("ListRemoteOperations after = %+v, %v", opsAfter, err)
	}
	op := opsAfter.GetOperations()[0]
	if op.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_COMPLETED ||
		!op.GetJoined() || op.GetContinuationRunId() == "" {
		t.Fatalf("final op = %+v", op)
	}
	if callCount.Load() != 1 {
		t.Fatalf("tools/call count = %d, want exactly 1 (never replayed)", callCount.Load())
	}

	// Confirm ZERO taskId leakage in persisted events too.
	evPage, err := eventsClient.ListEvents(ctx, &turingv1.ListEventsRequest{SessionId: sessA.GetSessionId(), Limit: 500})
	if err != nil {
		t.Fatal(err)
	}
	var sawStarted, sawFinished bool
	for _, ev := range evPage.GetEvents() {
		if strings.Contains(ev.GetPayload().String(), opaqueTaskSecret) {
			t.Fatalf("event %v leaked opaque taskId", ev.GetType())
		}
		switch ev.GetType() {
		case turingv1.TuringEventType_TURING_EVENT_TYPE_MCP_OPERATION_STARTED:
			sawStarted = true
		case turingv1.TuringEventType_TURING_EVENT_TYPE_MCP_OPERATION_FINISHED:
			sawFinished = true
		}
	}
	if !sawStarted || !sawFinished {
		t.Fatalf("expected MCP_OPERATION_STARTED (%v) and MCP_OPERATION_FINISHED (%v)", sawStarted, sawFinished)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}
