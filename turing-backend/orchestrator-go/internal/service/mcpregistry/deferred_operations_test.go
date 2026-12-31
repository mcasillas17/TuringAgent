package mcpregistry

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	auditsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	devicesvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/devices"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
)

type recordingDispatcher struct {
	mu            sync.Mutex
	dispatchCount int
}

func (d *recordingDispatcher) DispatchPending(context.Context) error {
	d.mu.Lock()
	d.dispatchCount++
	d.mu.Unlock()
	return nil
}

func (d *recordingDispatcher) RefreshPendingRoutingState(context.Context, string) error {
	return nil
}

func (d *recordingDispatcher) count() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.dispatchCount
}

type recordingEventPublisher struct {
	mu     sync.Mutex
	events []events.Event
}

func (p *recordingEventPublisher) Publish(ev events.Event) {
	p.mu.Lock()
	p.events = append(p.events, ev)
	p.mu.Unlock()
}

func (p *recordingEventPublisher) snapshot() []events.Event {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]events.Event(nil), p.events...)
}

func setupDeferredRunAndServer(
	t *testing.T,
	peer *httptest.Server,
	serverName string,
	toolName string,
	token string,
) (*registryCallHarness, repository.MCPServerRecord, repository.Job, *recordingEventPublisher, *recordingDispatcher) {
	t.Helper()
	h := newRegistryCallHarness(t)
	pub := &recordingEventPublisher{}
	disp := &recordingDispatcher{}
	h.registry.SetClientEra(mcpwire.ClientEraDual)
	h.registry.SetTasksEnabled(true)
	h.registry.SetDeferredResultsEnabled(true)
	h.registry.SetDeferredTimeout(30 * time.Minute)
	h.registry.SetEventPublisher(pub)
	h.registry.SetDispatcher(disp)
	h.registry.httpClient = peer.Client()

	var sealedToken []byte
	if token != "" {
		var err error
		sealedToken, err = h.registry.sealer.Seal([]byte(token), []byte(serverName))
		if err != nil {
			t.Fatal(err)
		}
	}
	reg, err := h.repo.RegisterMCPServer(context.Background(), repository.ImportedMCPServer{
		Name:        serverName,
		URL:         peer.URL,
		Tier:        repository.MCPServerTierLocalContainer,
		SealedToken: sealedToken,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.repo.SetMCPServerEnabled(context.Background(), reg.Server.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := h.repo.ReplaceMCPServerTools(context.Background(), reg.Server.ID, []repository.MCPServerTool{
		{Name: toolName, Policy: "safe", SchemaJSON: `{"type":"object"}`},
	}); err != nil {
		t.Fatal(err)
	}
	session, err := h.repo.CreateSession(context.Background(), "Deferred MCP chat")
	if err != nil {
		t.Fatal(err)
	}
	enqueued, err := h.repo.EnqueueUserMessage(context.Background(), repository.EnqueueUserMessageInput{
		SessionID:          session.SessionID,
		Content:            "run remote task",
		AgentID:            "general_assistant",
		ModelProvider:      "ollama",
		Model:              "qwen2.5:7b",
		DeferredMCPAllowed: true,
		TeamContinuation:   repository.TeamContinuation{Tools: []string{"system/system.time"}, ResultMaxBytes: 4096},
	})
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := h.repo.ClaimNextCompatibleJobWithLimit(
		context.Background(),
		"general_assistant",
		"worker-1",
		0,
		time.Hour,
		&repository.WorkerRoutingCapabilities{
			Models:                      []repository.RoutingModelCapability{{Provider: "ollama", Model: "qwen2.5:7b", MaxContextTokens: 32768}},
			Tools:                       []string{"system/system.time", serverName + "/" + toolName},
			MaxConcurrentRuns:           1,
			RemoteEgressDecisionVersion: repository.RunEgressDecisionVersion,
			TeamProtocolVersion:         1,
		},
		func(repository.RoutingRequirements) bool { return true },
	)
	if err != nil || claimed.RunID != enqueued.RunID {
		t.Fatalf("claim = %+v, %v", claimed, err)
	}
	return h, reg.Server, claimed, pub, disp
}

func completeDeferredTestRun(t *testing.T, repo *repository.Repository, job repository.Job, content string) repository.RunTransitionResult {
	t.Helper()
	state, err := repo.GetRunState(context.Background(), job.RunID)
	if err != nil {
		t.Fatal(err)
	}
	res, err := repo.CompleteRunCanonical(context.Background(), repository.CompleteRunInput{
		RunID:                job.RunID,
		AssistantMessageID:   job.AssistantMessageID,
		Content:              content,
		ExpectedStateVersion: state.StateVersion,
	})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestDeferredOperationFullLifecycleSealingRedactionReplayAndContinuation(t *testing.T) {
	const (
		taskSecret   = "opaque-deferred-task-secret-7734"
		bearerSecret = "deferred-bearer-secret-9981"
	)
	var (
		mu        sync.Mutex
		callCount int
		getCount  int
		nowVal    = time.Date(2026, 12, 31, 14, 0, 0, 0, time.UTC)
	)
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case mcpwire.MethodServerDiscover:
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
		case "tools/call":
			mu.Lock()
			callCount++
			mu.Unlock()
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":%q,"status":"working","pollIntervalMs":500,"ttlMs":120000}}`, req.ID, taskSecret)
		case mcpwire.MethodTasksGet:
			if r.Header.Get(mcpwire.MethodHeader) != mcpwire.MethodTasksGet || r.Header.Get(mcpwire.NameHeader) != taskSecret {
				http.Error(w, "bad modern headers", http.StatusBadRequest)
				return
			}
			mu.Lock()
			getCount++
			n := getCount
			mu.Unlock()
			if n == 1 {
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":%q,"status":"working","statusMessage":"step 1 with %s %s"}}`, req.ID, taskSecret, bearerSecret, taskSecret)
				return
			}
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":%q,"status":"completed","result":{"content":[{"type":"text","text":"finished %s %s"}]}}}`, req.ID, taskSecret, bearerSecret, taskSecret)
		}
	}))
	t.Cleanup(peer.Close)

	h, server, job, pub, disp := setupDeferredRunAndServer(t, peer, "defpeer", "defpeer.build", bearerSecret)
	h.registry.nowFunc = func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return nowVal
	}

	// 1. Initial CallTool returns a deferred receipt immediately (zero tasks/get!).
	receipt, err := h.registry.CallTool(context.Background(), CallInput{
		ServerID:            server.ID,
		RunID:               job.RunID,
		ToolName:            "defpeer.build",
		Args:                map[string]any{"target": "release"},
		AssignmentAttemptID: job.AssignmentAttemptID,
		ToolCallID:          "call_def_1",
	})
	if err != nil {
		t.Fatalf("CallTool deferred: %v", err)
	}
	if deferred, _ := receipt["deferred"].(bool); !deferred {
		t.Fatalf("receipt = %#v, want deferred=true", receipt)
	}
	opID, _ := receipt["operation_id"].(string)
	if opID == "" {
		t.Fatalf("receipt missing operation_id: %#v", receipt)
	}
	receiptBytes, _ := json.Marshal(receipt)
	if bytes.Contains(receiptBytes, []byte(taskSecret)) || bytes.Contains(receiptBytes, []byte(bearerSecret)) {
		t.Fatalf("deferred receipt leaked secrets: %s", receiptBytes)
	}
	if getCount != 0 || callCount != 1 {
		t.Fatalf("after CallTool: callCount=%d getCount=%d, want 1 and 0", callCount, getCount)
	}

	// 2. Replaying the exact same (run_id, tool_call_id) returns the same receipt
	// without repeating tools/call; changing args is refused.
	replayed, err := h.registry.CallTool(context.Background(), CallInput{
		ServerID:            server.ID,
		RunID:               job.RunID,
		ToolName:            "defpeer.build",
		Args:                map[string]any{"target": "release"},
		AssignmentAttemptID: job.AssignmentAttemptID,
		ToolCallID:          "call_def_1",
	})
	if err != nil || replayed["operation_id"] != opID {
		t.Fatalf("replay = %#v, %v; want %s", replayed, err, opID)
	}
	if callCount != 1 {
		t.Fatalf("replay invoked tools/call %d times, want 1", callCount)
	}
	if _, err := h.registry.CallTool(context.Background(), CallInput{
		ServerID:            server.ID,
		RunID:               job.RunID,
		ToolName:            "defpeer.build",
		Args:                map[string]any{"target": "different"},
		AssignmentAttemptID: job.AssignmentAttemptID,
		ToolCallID:          "call_def_1",
	}); !errors.Is(err, repository.ErrMCPDeferredOperationArgumentsChanged) {
		t.Fatalf("replay with changed args err = %v, want ErrMCPDeferredOperationArgumentsChanged", err)
	}

	// 3. Parent completes and releases its worker slot while task is pending.
	completeDeferredTestRun(t, h.repo, job, "Started the build; I will follow up when it completes.")

	// Verify 500ms hint was clamped up to 2s floor: polling at +1s does nothing!
	mu.Lock()
	nowVal = nowVal.Add(1 * time.Second)
	mu.Unlock()
	if err := h.registry.PollDeferredOperationsOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if getCount != 0 {
		t.Fatalf("polled before 2s floor: getCount=%d", getCount)
	}

	// Poll 1 at +2s -> working (and no pollIntervalMs -> schedules +5s default).
	mu.Lock()
	nowVal = nowVal.Add(1 * time.Second)
	mu.Unlock()
	if err := h.registry.PollDeferredOperationsOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if getCount != 1 {
		t.Fatalf("poll 1 getCount=%d, want 1", getCount)
	}
	gotWorking, err := h.registry.GetRemoteOperation(context.Background(), &turingv1.GetRemoteOperationRequest{OperationId: opID})
	if err != nil {
		t.Fatal(err)
	}
	if gotWorking.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_WORKING {
		t.Fatalf("state after poll 1 = %v, want WORKING", gotWorking.GetState())
	}
	if strings.Contains(gotWorking.GetStatusMessage(), taskSecret) || strings.Contains(gotWorking.GetStatusMessage(), bearerSecret) {
		t.Fatalf("statusMessage leaked secret: %q", gotWorking.GetStatusMessage())
	}

	// Poll 2 at +5s -> completed, redacted, joined, continuation dispatched!
	mu.Lock()
	nowVal = nowVal.Add(5 * time.Second)
	mu.Unlock()
	if err := h.registry.PollDeferredOperationsOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if getCount != 2 {
		t.Fatalf("poll 2 getCount=%d, want 2", getCount)
	}
	if disp.count() == 0 {
		t.Fatal("expected dispatcher.DispatchPending to be invoked for continuation run")
	}

	listed, err := h.registry.ListRemoteOperations(context.Background(), &turingv1.ListRemoteOperationsRequest{SessionId: job.SessionID})
	if err != nil || len(listed.GetOperations()) != 1 {
		t.Fatalf("ListRemoteOperations = %+v, %v", listed, err)
	}
	finalOp := listed.GetOperations()[0]
	if finalOp.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_COMPLETED ||
		!finalOp.GetJoined() || finalOp.GetContinuationRunId() == "" || finalOp.GetResultIsError() {
		t.Fatalf("final op = %+v", finalOp)
	}

	// Verify ZERO leakage of taskSecret or bearerSecret across all published events & messages.
	for _, ev := range pub.snapshot() {
		if strings.Contains(ev.PayloadJSON, taskSecret) || strings.Contains(ev.PayloadJSON, bearerSecret) {
			t.Fatalf("event %s leaked secret: %s", ev.Type, ev.PayloadJSON)
		}
	}
	msgs, err := h.repo.ListMessages(context.Background(), job.SessionID, 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, msg := range msgs {
		if strings.Contains(msg.Content, taskSecret) || strings.Contains(msg.Content, bearerSecret) {
			t.Fatalf("message %s leaked secret: %s", msg.MessageID, msg.Content)
		}
	}
}

func TestDeferredOperationCompletedWithIsErrorTrueAndUnexpectedInputRequired(t *testing.T) {
	for _, tc := range []struct {
		name          string
		pollResponse  string
		wantState     turingv1.McpRemoteOperationState
		wantIsError   bool
		wantErrorCode string
	}{
		{
			name:          "completed with isError true",
			pollResponse:  `{"resultType":"complete","taskId":"t-err","status":"completed","result":{"isError":true,"content":[{"type":"text","text":"build failed on lint"}]}}`,
			wantState:     turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_COMPLETED,
			wantIsError:   true,
			wantErrorCode: "",
		},
		{
			name:          "unexpected input_required fails closed",
			pollResponse:  `{"resultType":"complete","taskId":"t-inp","status":"input_required","statusMessage":"enter password"}`,
			wantState:     turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_FAILED,
			wantIsError:   false,
			wantErrorCode: "unsupported_input_required",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			nowVal := time.Date(2026, 12, 31, 14, 0, 0, 0, time.UTC)
			peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					ID     json.RawMessage `json:"id"`
					Method string          `json:"method"`
				}
				_ = json.NewDecoder(r.Body).Decode(&req)
				w.Header().Set("Content-Type", "application/json")
				switch req.Method {
				case mcpwire.MethodServerDiscover:
					fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
				case "tools/call":
					fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"t-1","status":"working","pollIntervalMs":2000}}`, req.ID)
				case mcpwire.MethodTasksGet:
					fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":%s}`, req.ID, tc.pollResponse)
				}
			}))
			t.Cleanup(peer.Close)

			h, server, job, _, _ := setupDeferredRunAndServer(t, peer, "edgepeer", "edgepeer.run", "")
			h.registry.nowFunc = func() time.Time { return nowVal }
			receipt, err := h.registry.CallTool(context.Background(), CallInput{
				ServerID: server.ID, RunID: job.RunID, ToolName: "edgepeer.run",
				AssignmentAttemptID: job.AssignmentAttemptID, ToolCallID: "call_edge_1",
			})
			if err != nil {
				t.Fatal(err)
			}
			completeDeferredTestRun(t, h.repo, job, "started")
			nowVal = nowVal.Add(3 * time.Second)
			if err := h.registry.PollDeferredOperationsOnce(context.Background()); err != nil {
				t.Fatal(err)
			}
			op, err := h.registry.GetRemoteOperation(context.Background(), &turingv1.GetRemoteOperationRequest{OperationId: receipt["operation_id"].(string)})
			if err != nil {
				t.Fatal(err)
			}
			if op.GetState() != tc.wantState || op.GetResultIsError() != tc.wantIsError || op.GetErrorCode() != tc.wantErrorCode {
				t.Fatalf("op = %+v, want state=%v isError=%v errCode=%q", op, tc.wantState, tc.wantIsError, tc.wantErrorCode)
			}
		})
	}
}

func TestDeferredOperationCooperativeCancelReceiptsAndRaces(t *testing.T) {
	t.Run("confirmed cancel", func(t *testing.T) {
		nowVal := time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC)
		peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			w.Header().Set("Content-Type", "application/json")
			switch req.Method {
			case mcpwire.MethodServerDiscover:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
			case "tools/call":
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"t-cancel-1","status":"working","pollIntervalMs":5000}}`, req.ID)
			case mcpwire.MethodTasksCancel:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"t-cancel-1","status":"cancelled"}}`, req.ID)
			}
		}))
		t.Cleanup(peer.Close)

		h, server, job, _, _ := setupDeferredRunAndServer(t, peer, "cxlpeer", "cxlpeer.run", "")
		h.registry.nowFunc = func() time.Time { return nowVal }
		receipt, err := h.registry.CallTool(context.Background(), CallInput{
			ServerID: server.ID, RunID: job.RunID, ToolName: "cxlpeer.run",
			AssignmentAttemptID: job.AssignmentAttemptID, ToolCallID: "call_cxl_1",
		})
		if err != nil {
			t.Fatal(err)
		}
		opID := receipt["operation_id"].(string)
		completeDeferredTestRun(t, h.repo, job, "started")

		resp, err := h.registry.CancelRemoteOperation(context.Background(), &turingv1.CancelRemoteOperationRequest{OperationId: opID})
		if err != nil {
			t.Fatal(err)
		}
		if resp.GetOperation().GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_CANCELLED ||
			resp.GetOperation().GetCancelState() != turingv1.McpRemoteOperationCancelState_MCP_REMOTE_OPERATION_CANCEL_STATE_CONFIRMED {
			t.Fatalf("cancel resp = %+v", resp)
		}

		// Calling CancelRemoteOperation again on terminal op does not alter it.
		again, err := h.registry.CancelRemoteOperation(context.Background(), &turingv1.CancelRemoteOperationRequest{OperationId: opID})
		if err != nil {
			t.Fatal(err)
		}
		if again.GetOperation().GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_CANCELLED ||
			!strings.Contains(strings.ToLower(again.GetReceiptSummary()), "already") {
			t.Fatalf("second cancel = %+v", again)
		}
	})

	t.Run("acknowledged cancel raced with remote completion stays unknown_outcome", func(t *testing.T) {
		nowVal := time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC)
		peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			w.Header().Set("Content-Type", "application/json")
			switch req.Method {
			case mcpwire.MethodServerDiscover:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
			case "tools/call":
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"t-race-1","status":"working","pollIntervalMs":2000}}`, req.ID)
			case mcpwire.MethodTasksCancel:
				// Peer acknowledges cancel while still working.
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"t-race-1","status":"working","pollIntervalMs":2000}}`, req.ID)
			case mcpwire.MethodTasksGet:
				// Work finished anyway!
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"t-race-1","status":"completed","result":{"ok":true}}}`, req.ID)
			}
		}))
		t.Cleanup(peer.Close)

		h, server, job, _, _ := setupDeferredRunAndServer(t, peer, "racepeer", "racepeer.run", "")
		h.registry.nowFunc = func() time.Time { return nowVal }
		receipt, err := h.registry.CallTool(context.Background(), CallInput{
			ServerID: server.ID, RunID: job.RunID, ToolName: "racepeer.run",
			AssignmentAttemptID: job.AssignmentAttemptID, ToolCallID: "call_race_1",
		})
		if err != nil {
			t.Fatal(err)
		}
		opID := receipt["operation_id"].(string)
		completeDeferredTestRun(t, h.repo, job, "started")

		resp, err := h.registry.CancelRemoteOperation(context.Background(), &turingv1.CancelRemoteOperationRequest{OperationId: opID})
		if err != nil {
			t.Fatal(err)
		}
		if resp.GetOperation().GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_CANCEL_REQUESTED ||
			resp.GetOperation().GetCancelState() != turingv1.McpRemoteOperationCancelState_MCP_REMOTE_OPERATION_CANCEL_STATE_ACKNOWLEDGED {
			t.Fatalf("ack resp = %+v", resp)
		}

		nowVal = nowVal.Add(3 * time.Second)
		if err := h.registry.PollDeferredOperationsOnce(context.Background()); err != nil {
			t.Fatal(err)
		}
		finalOp, err := h.registry.GetRemoteOperation(context.Background(), &turingv1.GetRemoteOperationRequest{OperationId: opID})
		if err != nil {
			t.Fatal(err)
		}
		if finalOp.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_UNKNOWN_OUTCOME ||
			finalOp.GetCancelState() != turingv1.McpRemoteOperationCancelState_MCP_REMOTE_OPERATION_CANCEL_STATE_UNCERTAIN ||
			finalOp.GetErrorCode() != "cancel_raced_completion" {
			t.Fatalf("raced cancel final op = %+v, want UNKNOWN_OUTCOME/UNCERTAIN/cancel_raced_completion", finalOp)
		}
	})

	t.Run("missing task handle -32602 on cancel never maps to cancelled", func(t *testing.T) {
		nowVal := time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC)
		peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			w.Header().Set("Content-Type", "application/json")
			switch req.Method {
			case mcpwire.MethodServerDiscover:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
			case "tools/call":
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"t-gone","status":"working","pollIntervalMs":2000}}`, req.ID)
			case mcpwire.MethodTasksCancel:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":-32602,"message":"unknown task"}}`, req.ID)
			}
		}))
		t.Cleanup(peer.Close)

		h, server, job, _, _ := setupDeferredRunAndServer(t, peer, "gonepeer", "gonepeer.run", "")
		h.registry.nowFunc = func() time.Time { return nowVal }
		receipt, err := h.registry.CallTool(context.Background(), CallInput{
			ServerID: server.ID, RunID: job.RunID, ToolName: "gonepeer.run",
			AssignmentAttemptID: job.AssignmentAttemptID, ToolCallID: "call_gone_1",
		})
		if err != nil {
			t.Fatal(err)
		}
		completeDeferredTestRun(t, h.repo, job, "started")

		resp, err := h.registry.CancelRemoteOperation(context.Background(), &turingv1.CancelRemoteOperationRequest{OperationId: receipt["operation_id"].(string)})
		if err != nil {
			t.Fatal(err)
		}
		if resp.GetOperation().GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_UNKNOWN_OUTCOME ||
			resp.GetOperation().GetCancelState() != turingv1.McpRemoteOperationCancelState_MCP_REMOTE_OPERATION_CANCEL_STATE_UNCERTAIN {
			t.Fatalf("-32602 cancel resp = %+v, want UNKNOWN_OUTCOME/UNCERTAIN", resp)
		}
	})
}

func TestDeferredOperationCustodyRevocationStopsAllTraffic(t *testing.T) {
	for _, tc := range []struct {
		name   string
		revoke func(t *testing.T, h *registryCallHarness, server repository.MCPServerRecord)
	}{
		{
			name: "token rotated",
			revoke: func(t *testing.T, h *registryCallHarness, server repository.MCPServerRecord) {
				if _, err := h.registry.RotateMcpServerToken(context.Background(), &turingv1.RotateMcpServerTokenRequest{
					ServerId: server.ID, BearerToken: "new-rotated-secret",
				}); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "custom headers changed",
			revoke: func(t *testing.T, h *registryCallHarness, server repository.MCPServerRecord) {
				if _, err := h.registry.SetMcpServerCustomHeaders(context.Background(), &turingv1.SetMcpServerCustomHeadersRequest{
					ServerId: server.ID, CustomHeaders: map[string]string{"X-Api-Key": "rotated-key"},
				}); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "server disabled",
			revoke: func(t *testing.T, h *registryCallHarness, server repository.MCPServerRecord) {
				if _, err := h.registry.SetMcpServerEnabled(context.Background(), &turingv1.SetMcpServerEnabledRequest{
					ServerId: server.ID, Enabled: false,
				}); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "tool disabled",
			revoke: func(t *testing.T, h *registryCallHarness, server repository.MCPServerRecord) {
				if _, err := h.registry.UpdateMcpToolPolicy(context.Background(), &turingv1.UpdateMcpToolPolicyRequest{
					ServerId: server.ID, ToolName: "revpeer.run", Policy: turingv1.ToolPolicy_TOOL_POLICY_DISABLED,
				}); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "server deleted",
			revoke: func(t *testing.T, h *registryCallHarness, server repository.MCPServerRecord) {
				if _, err := h.registry.DeleteMcpServer(context.Background(), &turingv1.DeleteMcpServerRequest{
					ServerId: server.ID,
				}); err != nil {
					t.Fatal(err)
				}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var postRevokeTraffic atomic.Int32
			nowVal := time.Date(2026, 12, 31, 16, 0, 0, 0, time.UTC)
			peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					ID     json.RawMessage `json:"id"`
					Method string          `json:"method"`
				}
				_ = json.NewDecoder(r.Body).Decode(&req)
				w.Header().Set("Content-Type", "application/json")
				switch req.Method {
				case mcpwire.MethodServerDiscover:
					fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
				case "tools/call":
					fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"t-rev","status":"working","pollIntervalMs":2000}}`, req.ID)
				case mcpwire.MethodTasksGet, mcpwire.MethodTasksCancel:
					postRevokeTraffic.Add(1)
					fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"t-rev","status":"completed","result":{"ok":true}}}`, req.ID)
				}
			}))
			t.Cleanup(peer.Close)

			h, server, job, _, _ := setupDeferredRunAndServer(t, peer, "revpeer", "revpeer.run", "initial-secret")
			h.registry.nowFunc = func() time.Time { return nowVal }
			receipt, err := h.registry.CallTool(context.Background(), CallInput{
				ServerID: server.ID, RunID: job.RunID, ToolName: "revpeer.run",
				AssignmentAttemptID: job.AssignmentAttemptID, ToolCallID: "call_rev_1",
			})
			if err != nil {
				t.Fatal(err)
			}
			opID := receipt["operation_id"].(string)
			completeDeferredTestRun(t, h.repo, job, "started")

			tc.revoke(t, h, server)

			// Neither poll nor cancel may send ANY network request after revocation!
			nowVal = nowVal.Add(5 * time.Second)
			if err := h.registry.PollDeferredOperationsOnce(context.Background()); err != nil {
				t.Fatal(err)
			}
			if postRevokeTraffic.Load() != 0 {
				t.Fatalf("sent %d remote requests after %s, want 0", postRevokeTraffic.Load(), tc.name)
			}
			op, err := h.registry.GetRemoteOperation(context.Background(), &turingv1.GetRemoteOperationRequest{OperationId: opID})
			if err != nil {
				t.Fatal(err)
			}
			if op.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_UNKNOWN_OUTCOME {
				t.Fatalf("op state after %s = %v, want UNKNOWN_OUTCOME", tc.name, op.GetState())
			}
		})
	}
}

func TestDeferredOperationLargePollIntervalHintNeverPollsFasterThanAsked(t *testing.T) {
	var getCount, cancelCount atomic.Int32
	nowVal := time.Date(2026, 12, 31, 17, 0, 0, 0, time.UTC)
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case mcpwire.MethodServerDiscover:
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
		case "tools/call":
			// 1-hour poll hint exceeds our 30-minute operation deadline!
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"t-slow","status":"working","pollIntervalMs":3600000}}`, req.ID)
		case mcpwire.MethodTasksGet:
			getCount.Add(1)
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"t-slow","status":"working"}}`, req.ID)
		case mcpwire.MethodTasksCancel:
			cancelCount.Add(1)
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"t-slow","status":"cancelled"}}`, req.ID)
		}
	}))
	t.Cleanup(peer.Close)

	h, server, job, _, _ := setupDeferredRunAndServer(t, peer, "slowpeer", "slowpeer.run", "")
	h.registry.nowFunc = func() time.Time { return nowVal }
	receipt, err := h.registry.CallTool(context.Background(), CallInput{
		ServerID: server.ID, RunID: job.RunID, ToolName: "slowpeer.run",
		AssignmentAttemptID: job.AssignmentAttemptID, ToolCallID: "call_slow_1",
	})
	if err != nil {
		t.Fatal(err)
	}
	completeDeferredTestRun(t, h.repo, job, "started")

	if err := h.registry.PollDeferredOperationsOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if getCount.Load() != 0 {
		t.Fatalf("tasks/get called %d times when pollIntervalMs exceeded deadline, want 0", getCount.Load())
	}
	if cancelCount.Load() != 1 {
		t.Fatalf("tasks/cancel called %d times, want 1", cancelCount.Load())
	}
	op, err := h.registry.GetRemoteOperation(context.Background(), &turingv1.GetRemoteOperationRequest{OperationId: receipt["operation_id"].(string)})
	if err != nil {
		t.Fatal(err)
	}
	if op.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_UNKNOWN_OUTCOME || op.GetErrorCode() != "deadline_exceeded" {
		t.Fatalf("op = %+v, want UNKNOWN_OUTCOME/deadline_exceeded", op)
	}
}

func TestDeferredOperationRestartRecoveryResumesPollingWithoutReplayingToolsCall(t *testing.T) {
	var callCount, getCount atomic.Int32
	nowVal := time.Date(2026, 12, 31, 18, 0, 0, 0, time.UTC)
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case mcpwire.MethodServerDiscover:
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
		case "tools/call":
			callCount.Add(1)
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"t-restart-1","status":"working","pollIntervalMs":2000}}`, req.ID)
		case mcpwire.MethodTasksGet:
			getCount.Add(1)
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"t-restart-1","status":"completed","result":{"ok":"after-restart"}}}`, req.ID)
		}
	}))
	t.Cleanup(peer.Close)

	h, server, job, _, _ := setupDeferredRunAndServer(t, peer, "rstpeer", "rstpeer.run", "")
	h.registry.nowFunc = func() time.Time { return nowVal }
	receipt, err := h.registry.CallTool(context.Background(), CallInput{
		ServerID: server.ID, RunID: job.RunID, ToolName: "rstpeer.run",
		AssignmentAttemptID: job.AssignmentAttemptID, ToolCallID: "call_rst_1",
	})
	if err != nil {
		t.Fatal(err)
	}
	opID := receipt["operation_id"].(string)
	completeDeferredTestRun(t, h.repo, job, "started")

	// Simulate orchestrator restart: build a brand new mcpregistry.Server on
	// the exact same repository and sealer!
	restarted := New(h.repo, h.registry.sealer, peer.Client())
	restarted.SetClientEra(mcpwire.ClientEraDual)
	restarted.SetTasksEnabled(true)
	restarted.SetDeferredResultsEnabled(true)
	restarted.nowFunc = func() time.Time { return nowVal.Add(5 * time.Second) }

	if err := restarted.PollDeferredOperationsOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if callCount.Load() != 1 || getCount.Load() != 1 {
		t.Fatalf("after restart: callCount=%d getCount=%d, want 1 and 1", callCount.Load(), getCount.Load())
	}
	op, err := restarted.GetRemoteOperation(context.Background(), &turingv1.GetRemoteOperationRequest{OperationId: opID})
	if err != nil {
		t.Fatal(err)
	}
	if op.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_COMPLETED ||
		!op.GetJoined() || op.GetContinuationRunId() == "" {
		t.Fatalf("restarted op = %+v", op)
	}
}

func TestRemoteOperationPublicInternalFacetsAndDeviceScopes(t *testing.T) {
	service, _ := newRegistryTestService(t)
	internal := NewInternalServer(service)

	if _, err := internal.ListRemoteOperations(context.Background(), &turingv1.ListRemoteOperationsRequest{SessionId: "s1"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal ListRemoteOperations = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := internal.GetRemoteOperation(context.Background(), &turingv1.GetRemoteOperationRequest{OperationId: "op1"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal GetRemoteOperation = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := internal.CancelRemoteOperation(context.Background(), &turingv1.CancelRemoteOperationRequest{OperationId: "op1"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal CancelRemoteOperation = %v, want PermissionDenied", status.Code(err))
	}

	for method, wantScope := range map[string]string{
		turingv1.McpRegistryService_ListRemoteOperations_FullMethodName:  repository.DeviceScopeRead,
		turingv1.McpRegistryService_GetRemoteOperation_FullMethodName:    repository.DeviceScopeRead,
		turingv1.McpRegistryService_CancelRemoteOperation_FullMethodName: repository.DeviceScopeChat,
	} {
		scopes, ok := devicesvc.MethodAllowedScopes(method)
		if !ok || len(scopes) != 1 || scopes[0] != wantScope {
			t.Fatalf("MethodAllowedScopes(%s) = (%v, %v), want ([%s], true)", method, scopes, ok, wantScope)
		}
	}
}

func TestDeferredOperationCancelRespectsPollPacingAndRetryAfter(t *testing.T) {
	t.Run("acknowledged cancel obeys pollIntervalMs and NextMCPDeferredPollTime", func(t *testing.T) {
		var getCount atomic.Int32
		var mu sync.Mutex
		nowVal := time.Date(2026, 12, 31, 19, 0, 0, 0, time.UTC)
		peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			w.Header().Set("Content-Type", "application/json")
			switch req.Method {
			case mcpwire.MethodServerDiscover:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
			case "tools/call":
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"t-pace","status":"working","pollIntervalMs":5000}}`, req.ID)
			case mcpwire.MethodTasksCancel:
				// Peer acknowledges cancel and asks to wait 30s before next check.
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"t-pace","status":"working","pollIntervalMs":30000}}`, req.ID)
			case mcpwire.MethodTasksGet:
				getCount.Add(1)
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"t-pace","status":"cancelled"}}`, req.ID)
			}
		}))
		t.Cleanup(peer.Close)

		h, server, job, _, _ := setupDeferredRunAndServer(t, peer, "pacepeer", "pacepeer.run", "")
		h.registry.nowFunc = func() time.Time {
			mu.Lock()
			defer mu.Unlock()
			return nowVal
		}
		receipt, err := h.registry.CallTool(context.Background(), CallInput{
			ServerID: server.ID, RunID: job.RunID, ToolName: "pacepeer.run",
			AssignmentAttemptID: job.AssignmentAttemptID, ToolCallID: "call_pace_1",
		})
		if err != nil {
			t.Fatal(err)
		}
		opID := receipt["operation_id"].(string)
		completeDeferredTestRun(t, h.repo, job, "started")

		if _, err := h.registry.CancelRemoteOperation(context.Background(), &turingv1.CancelRemoteOperationRequest{OperationId: opID}); err != nil {
			t.Fatal(err)
		}
		// NextMCPDeferredPollTime must report now+30s, NOT immediate!
		nextAt, hasActive, err := h.repo.NextMCPDeferredPollTime(context.Background())
		if err != nil || !hasActive || !nextAt.Equal(nowVal.Add(30*time.Second)) {
			t.Fatalf("NextMCPDeferredPollTime = (%v, %v, %v), want (%v, true, nil)", nextAt, hasActive, err, nowVal.Add(30*time.Second))
		}
		// Polling at +1s and +29s must NOT hit tasks/get!
		mu.Lock()
		nowVal = nowVal.Add(29 * time.Second)
		mu.Unlock()
		if err := h.registry.PollDeferredOperationsOnce(context.Background()); err != nil {
			t.Fatal(err)
		}
		if getCount.Load() != 0 {
			t.Fatalf("acknowledged cancel polled early at +29s: getCount=%d, want 0", getCount.Load())
		}
		// At +30s it polls once and confirms cancelled!
		mu.Lock()
		nowVal = nowVal.Add(1 * time.Second)
		mu.Unlock()
		if err := h.registry.PollDeferredOperationsOnce(context.Background()); err != nil {
			t.Fatal(err)
		}
		if getCount.Load() != 1 {
			t.Fatalf("getCount at +30s = %d, want 1", getCount.Load())
		}
	})

	t.Run("transient 503 Retry-After on tasks/cancel is honored", func(t *testing.T) {
		var cancelAttempts atomic.Int32
		var mu sync.Mutex
		nowVal := time.Date(2026, 12, 31, 19, 10, 0, 0, time.UTC)
		peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			w.Header().Set("Content-Type", "application/json")
			switch req.Method {
			case mcpwire.MethodServerDiscover:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
			case "tools/call":
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"t-ra","status":"working","pollIntervalMs":2000}}`, req.ID)
			case mcpwire.MethodTasksCancel:
				if cancelAttempts.Add(1) == 1 {
					w.Header().Set("Retry-After", "12")
					http.Error(w, "busy", http.StatusServiceUnavailable)
					return
				}
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"t-ra","status":"cancelled"}}`, req.ID)
			}
		}))
		t.Cleanup(peer.Close)

		h, server, job, _, _ := setupDeferredRunAndServer(t, peer, "rapeer", "rapeer.run", "")
		h.registry.nowFunc = func() time.Time {
			mu.Lock()
			defer mu.Unlock()
			return nowVal
		}
		receipt, err := h.registry.CallTool(context.Background(), CallInput{
			ServerID: server.ID, RunID: job.RunID, ToolName: "rapeer.run",
			AssignmentAttemptID: job.AssignmentAttemptID, ToolCallID: "call_ra_1",
		})
		if err != nil {
			t.Fatal(err)
		}
		opID := receipt["operation_id"].(string)
		completeDeferredTestRun(t, h.repo, job, "started")

		if _, err := h.registry.CancelRemoteOperation(context.Background(), &turingv1.CancelRemoteOperationRequest{OperationId: opID}); err != nil {
			t.Fatal(err)
		}
		if cancelAttempts.Load() != 1 {
			t.Fatalf("cancelAttempts=%d, want 1", cancelAttempts.Load())
		}
		// At +11s, must NOT retry yet!
		mu.Lock()
		nowVal = nowVal.Add(11 * time.Second)
		mu.Unlock()
		if err := h.registry.PollDeferredOperationsOnce(context.Background()); err != nil {
			t.Fatal(err)
		}
		if cancelAttempts.Load() != 1 {
			t.Fatalf("retried cancel before 12s Retry-After: attempts=%d", cancelAttempts.Load())
		}
		// At +12s, retries and confirms cancelled!
		mu.Lock()
		nowVal = nowVal.Add(1 * time.Second)
		mu.Unlock()
		if err := h.registry.PollDeferredOperationsOnce(context.Background()); err != nil {
			t.Fatal(err)
		}
		if cancelAttempts.Load() != 2 {
			t.Fatalf("cancelAttempts at +12s = %d, want 2", cancelAttempts.Load())
		}
	})
}

func TestDeferredOperationTerminalClearsInProgressCancelReceiptAndRespectsDeadline(t *testing.T) {
	t.Run("input_required after acknowledged cancel never leaves acknowledged receipt", func(t *testing.T) {
		nowVal := time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC)
		peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			w.Header().Set("Content-Type", "application/json")
			switch req.Method {
			case mcpwire.MethodServerDiscover:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
			case "tools/call":
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"t-inp-cxl","status":"working","pollIntervalMs":2000}}`, req.ID)
			case mcpwire.MethodTasksCancel:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"t-inp-cxl","status":"working","pollIntervalMs":2000}}`, req.ID)
			case mcpwire.MethodTasksGet:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"t-inp-cxl","status":"input_required"}}`, req.ID)
			}
		}))
		t.Cleanup(peer.Close)

		h, server, job, _, _ := setupDeferredRunAndServer(t, peer, "inpcxlpeer", "inpcxlpeer.run", "")
		h.registry.nowFunc = func() time.Time { return nowVal }
		receipt, err := h.registry.CallTool(context.Background(), CallInput{
			ServerID: server.ID, RunID: job.RunID, ToolName: "inpcxlpeer.run",
			AssignmentAttemptID: job.AssignmentAttemptID, ToolCallID: "call_inpcxl_1",
		})
		if err != nil {
			t.Fatal(err)
		}
		opID := receipt["operation_id"].(string)
		completeDeferredTestRun(t, h.repo, job, "started")

		if _, err := h.registry.CancelRemoteOperation(context.Background(), &turingv1.CancelRemoteOperationRequest{OperationId: opID}); err != nil {
			t.Fatal(err)
		}
		nowVal = nowVal.Add(3 * time.Second)
		if err := h.registry.PollDeferredOperationsOnce(context.Background()); err != nil {
			t.Fatal(err)
		}
		op, err := h.registry.GetRemoteOperation(context.Background(), &turingv1.GetRemoteOperationRequest{OperationId: opID})
		if err != nil {
			t.Fatal(err)
		}
		if op.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_FAILED ||
			op.GetCancelState() != turingv1.McpRemoteOperationCancelState_MCP_REMOTE_OPERATION_CANCEL_STATE_UNCERTAIN {
			t.Fatalf("op = %+v, want FAILED with cancelState=UNCERTAIN (not ACKNOWLEDGED)", op)
		}
	})

	t.Run("result arriving after deadline or in-flight revocation is never committed", func(t *testing.T) {
		var mu sync.Mutex
		nowVal := time.Date(2026, 12, 31, 20, 10, 0, 0, time.UTC)
		inPoll := make(chan struct{})
		releasePoll := make(chan struct{})
		peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			w.Header().Set("Content-Type", "application/json")
			switch req.Method {
			case mcpwire.MethodServerDiscover:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
			case "tools/call":
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"t-exp","status":"working","pollIntervalMs":2000,"ttlMs":10000}}`, req.ID)
			case mcpwire.MethodTasksGet:
				close(inPoll)
				<-releasePoll
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"t-exp","status":"completed","result":{"late":true}}}`, req.ID)
			}
		}))
		t.Cleanup(peer.Close)

		h, server, job, _, _ := setupDeferredRunAndServer(t, peer, "exppeer", "exppeer.run", "")
		h.registry.nowFunc = func() time.Time {
			mu.Lock()
			defer mu.Unlock()
			return nowVal
		}
		receipt, err := h.registry.CallTool(context.Background(), CallInput{
			ServerID: server.ID, RunID: job.RunID, ToolName: "exppeer.run",
			AssignmentAttemptID: job.AssignmentAttemptID, ToolCallID: "call_exp_1",
		})
		if err != nil {
			t.Fatal(err)
		}
		opID := receipt["operation_id"].(string)
		completeDeferredTestRun(t, h.repo, job, "started")

		// Start poll at +3s (within 10s TTL), then advance clock past 10s TTL while tasks/get is in flight!
		mu.Lock()
		nowVal = nowVal.Add(3 * time.Second)
		mu.Unlock()
		pollDone := make(chan error, 1)
		go func() {
			pollDone <- h.registry.PollDeferredOperationsOnce(context.Background())
		}()
		<-inPoll
		mu.Lock()
		nowVal = nowVal.Add(20 * time.Second)
		mu.Unlock()
		close(releasePoll)
		if err := <-pollDone; err != nil {
			t.Fatal(err)
		}
		op, err := h.registry.GetRemoteOperation(context.Background(), &turingv1.GetRemoteOperationRequest{OperationId: opID})
		if err != nil {
			t.Fatal(err)
		}
		if op.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_UNKNOWN_OUTCOME ||
			op.GetErrorCode() != "deadline_exceeded" {
			t.Fatalf("late post-deadline result = %+v, want UNKNOWN_OUTCOME/deadline_exceeded", op)
		}
	})

	t.Run("nil sealer still finalizes and purges sealed_task_id", func(t *testing.T) {
		nowVal := time.Date(2026, 12, 31, 20, 20, 0, 0, time.UTC)
		peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			w.Header().Set("Content-Type", "application/json")
			switch req.Method {
			case mcpwire.MethodServerDiscover:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
			case "tools/call":
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"t-nokey","status":"working","pollIntervalMs":2000}}`, req.ID)
			}
		}))
		t.Cleanup(peer.Close)

		h, server, job, _, _ := setupDeferredRunAndServer(t, peer, "nokeypeer", "nokeypeer.run", "")
		h.registry.nowFunc = func() time.Time { return nowVal }
		receipt, err := h.registry.CallTool(context.Background(), CallInput{
			ServerID: server.ID, RunID: job.RunID, ToolName: "nokeypeer.run",
			AssignmentAttemptID: job.AssignmentAttemptID, ToolCallID: "call_nokey_1",
		})
		if err != nil {
			t.Fatal(err)
		}
		opID := receipt["operation_id"].(string)
		completeDeferredTestRun(t, h.repo, job, "started")

		// Restart with nil sealer (TURING_INTEGRATION_KEY removed).
		withoutKey := New(h.repo, nil, peer.Client())
		withoutKey.nowFunc = func() time.Time { return nowVal.Add(5 * time.Second) }
		if err := withoutKey.PollDeferredOperationsOnce(context.Background()); err != nil {
			t.Fatal(err)
		}
		op, err := withoutKey.GetRemoteOperation(context.Background(), &turingv1.GetRemoteOperationRequest{OperationId: opID})
		if err != nil {
			t.Fatal(err)
		}
		if op.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_UNKNOWN_OUTCOME ||
			op.GetErrorCode() != "handle_unseal_failed" || !op.GetJoined() {
			t.Fatalf("nil sealer op = %+v, want UNKNOWN_OUTCOME/handle_unseal_failed/joined", op)
		}
	})

	t.Run("CancelRemoteOperation after credential rotation sends zero tasks/cancel traffic", func(t *testing.T) {
		var cancelHits atomic.Int32
		nowVal := time.Date(2026, 12, 31, 20, 30, 0, 0, time.UTC)
		peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			w.Header().Set("Content-Type", "application/json")
			switch req.Method {
			case mcpwire.MethodServerDiscover:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
			case "tools/call":
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"t-revcxl","status":"working","pollIntervalMs":2000}}`, req.ID)
			case mcpwire.MethodTasksCancel:
				cancelHits.Add(1)
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"t-revcxl","status":"cancelled"}}`, req.ID)
			}
		}))
		t.Cleanup(peer.Close)

		h, server, job, _, _ := setupDeferredRunAndServer(t, peer, "revcxlpeer", "revcxlpeer.run", "tok-1")
		h.registry.nowFunc = func() time.Time { return nowVal }
		receipt, err := h.registry.CallTool(context.Background(), CallInput{
			ServerID: server.ID, RunID: job.RunID, ToolName: "revcxlpeer.run",
			AssignmentAttemptID: job.AssignmentAttemptID, ToolCallID: "call_revcxl_1",
		})
		if err != nil {
			t.Fatal(err)
		}
		opID := receipt["operation_id"].(string)
		completeDeferredTestRun(t, h.repo, job, "started")

		if _, err := h.registry.RotateMcpServerToken(context.Background(), &turingv1.RotateMcpServerTokenRequest{
			ServerId: server.ID, BearerToken: "tok-2",
		}); err != nil {
			t.Fatal(err)
		}
		resp, err := h.registry.CancelRemoteOperation(context.Background(), &turingv1.CancelRemoteOperationRequest{OperationId: opID})
		if err != nil {
			t.Fatal(err)
		}
		if cancelHits.Load() != 0 {
			t.Fatalf("tasks/cancel sent %d times after token rotation, want 0", cancelHits.Load())
		}
		if resp.GetOperation().GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_UNKNOWN_OUTCOME ||
			resp.GetOperation().GetCancelState() != turingv1.McpRemoteOperationCancelState_MCP_REMOTE_OPERATION_CANCEL_STATE_REVOKED {
			t.Fatalf("revoked cancel resp = %+v, want UNKNOWN_OUTCOME/REVOKED", resp)
		}
	})

	t.Run("CancelRemoteOperation while tasks/get holds lease avoids duplicate concurrent cancel and preserves cancel intent", func(t *testing.T) {
		var cancelHits atomic.Int32
		nowVal := time.Date(2026, 12, 31, 20, 40, 0, 0, time.UTC)
		inPoll := make(chan struct{})
		releasePoll := make(chan struct{})
		peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			w.Header().Set("Content-Type", "application/json")
			switch req.Method {
			case mcpwire.MethodServerDiscover:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
			case "tools/call":
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"t-lease","status":"working","pollIntervalMs":2000}}`, req.ID)
			case mcpwire.MethodTasksGet:
				close(inPoll)
				<-releasePoll
				// Completes while cancel was requested mid-flight!
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"t-lease","status":"completed","result":{"ok":true}}}`, req.ID)
			case mcpwire.MethodTasksCancel:
				cancelHits.Add(1)
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"t-lease","status":"cancelled"}}`, req.ID)
			}
		}))
		t.Cleanup(peer.Close)

		h, server, job, _, _ := setupDeferredRunAndServer(t, peer, "leasepeer", "leasepeer.run", "")
		h.registry.nowFunc = func() time.Time { return nowVal }
		receipt, err := h.registry.CallTool(context.Background(), CallInput{
			ServerID: server.ID, RunID: job.RunID, ToolName: "leasepeer.run",
			AssignmentAttemptID: job.AssignmentAttemptID, ToolCallID: "call_lease_1",
		})
		if err != nil {
			t.Fatal(err)
		}
		opID := receipt["operation_id"].(string)
		completeDeferredTestRun(t, h.repo, job, "started")

		nowVal = nowVal.Add(3 * time.Second)
		pollDone := make(chan error, 1)
		go func() {
			pollDone <- h.registry.PollDeferredOperationsOnce(context.Background())
		}()
		<-inPoll

		// User cancels while tasks/get holds the lease -> must NOT send concurrent tasks/cancel!
		cxlResp, err := h.registry.CancelRemoteOperation(context.Background(), &turingv1.CancelRemoteOperationRequest{OperationId: opID})
		if err != nil {
			t.Fatal(err)
		}
		if cancelHits.Load() != 0 {
			t.Fatalf("sent %d concurrent tasks/cancel while poll held lease, want 0", cancelHits.Load())
		}
		if cxlResp.GetOperation().GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_CANCEL_REQUESTED {
			t.Fatalf("cancel resp while leased = %+v", cxlResp)
		}

		// Release tasks/get returning completed -> must preserve cancel intent as unknown_outcome (cancel_raced_completion)!
		close(releasePoll)
		if err := <-pollDone; err != nil {
			t.Fatal(err)
		}
		op, err := h.registry.GetRemoteOperation(context.Background(), &turingv1.GetRemoteOperationRequest{OperationId: opID})
		if err != nil {
			t.Fatal(err)
		}
		if op.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_UNKNOWN_OUTCOME ||
			op.GetErrorCode() != "cancel_raced_completion" {
			t.Fatalf("mid-poll cancel race op = %+v, want UNKNOWN_OUTCOME/cancel_raced_completion", op)
		}
	})

	t.Run("peer-initiated cancelled without user cancel keeps cancelState=NONE", func(t *testing.T) {
		nowVal := time.Date(2026, 12, 31, 20, 50, 0, 0, time.UTC)
		peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			w.Header().Set("Content-Type", "application/json")
			switch req.Method {
			case mcpwire.MethodServerDiscover:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
			case "tools/call":
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"t-peercxl","status":"working","pollIntervalMs":2000}}`, req.ID)
			case mcpwire.MethodTasksGet:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"t-peercxl","status":"cancelled"}}`, req.ID)
			}
		}))
		t.Cleanup(peer.Close)

		h, server, job, _, _ := setupDeferredRunAndServer(t, peer, "peercxlpeer", "peercxlpeer.run", "")
		h.registry.nowFunc = func() time.Time { return nowVal }
		receipt, err := h.registry.CallTool(context.Background(), CallInput{
			ServerID: server.ID, RunID: job.RunID, ToolName: "peercxlpeer.run",
			AssignmentAttemptID: job.AssignmentAttemptID, ToolCallID: "call_peercxl_1",
		})
		if err != nil {
			t.Fatal(err)
		}
		completeDeferredTestRun(t, h.repo, job, "started")
		nowVal = nowVal.Add(3 * time.Second)
		if err := h.registry.PollDeferredOperationsOnce(context.Background()); err != nil {
			t.Fatal(err)
		}
		op, err := h.registry.GetRemoteOperation(context.Background(), &turingv1.GetRemoteOperationRequest{OperationId: receipt["operation_id"].(string)})
		if err != nil {
			t.Fatal(err)
		}
		if op.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_CANCELLED ||
			op.GetCancelState() != turingv1.McpRemoteOperationCancelState_MCP_REMOTE_OPERATION_CANCEL_STATE_NONE {
			t.Fatalf("peer-cancelled op = %+v, want CANCELLED with cancelState=NONE", op)
		}
	})
}

func TestDeferredOperationLifecycleEmitsContentFreeAuditEntries(t *testing.T) {
	const sentinelTaskID = "SENTINEL_REMOTE_TASK_HANDLE_9876"
	const sentinelStatusMsg = "SENTINEL_PEER_STATUS_PROSE"
	nowVal := time.Date(2026, 12, 31, 21, 0, 0, 0, time.UTC)
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case mcpwire.MethodServerDiscover:
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
		case "tools/call":
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":%q,"status":"working","statusMessage":%q,"pollIntervalMs":2000}}`, req.ID, sentinelTaskID, sentinelStatusMsg)
		case mcpwire.MethodTasksCancel:
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":%q,"status":"cancelled","statusMessage":%q}}`, req.ID, sentinelTaskID, sentinelStatusMsg)
		}
	}))
	t.Cleanup(peer.Close)

	h, server, job, _, _ := setupDeferredRunAndServer(t, peer, "audpeer", "audpeer.run", "")
	auditSrv := auditsvc.New(h.repo)
	h.registry.SetAuditRecorder(auditSrv)
	h.registry.nowFunc = func() time.Time { return nowVal }

	receipt, err := h.registry.CallTool(context.Background(), CallInput{
		ServerID: server.ID, RunID: job.RunID, ToolName: "audpeer.run",
		AssignmentAttemptID: job.AssignmentAttemptID, ToolCallID: "call_aud_1",
	})
	if err != nil {
		t.Fatal(err)
	}
	opID := receipt["operation_id"].(string)
	completeDeferredTestRun(t, h.repo, job, "started")

	if _, err := h.registry.CancelRemoteOperation(context.Background(), &turingv1.CancelRemoteOperationRequest{OperationId: opID}); err != nil {
		t.Fatal(err)
	}

	listed, err := auditSrv.ListAuditEntries(context.Background(), &turingv1.ListAuditEntriesRequest{
		CorrelationId: &job.RunID,
		Order:         turingv1.AuditOrder_AUDIT_ORDER_ASCENDING,
		Page:          &turingv1.PageRequest{Limit: 50},
	})
	if err != nil {
		t.Fatalf("ListAuditEntries: %v", err)
	}
	raw, err := protojson.Marshal(listed)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), sentinelTaskID) || strings.Contains(string(raw), sentinelStatusMsg) {
		t.Fatalf("deferred operation audit leaked remote handle or peer prose: %s", raw)
	}
	byAction := map[string]*turingv1.AuditEntry{}
	for _, entry := range listed.GetEntries() {
		byAction[entry.GetAction()] = entry
	}
	for _, want := range []struct {
		action, actor, status string
	}{
		{"mcp.operation.started", "runtime", "pending"},
		{"mcp.operation.cancel_requested", "client", "cancel_requested"},
		{"mcp.operation.finished", "system", "cancelled"},
	} {
		entry, ok := byAction[want.action]
		if !ok {
			t.Fatalf("missing %s audit entry; got actions=%v", want.action, byAction)
		}
		if entry.GetActorType() != want.actor || entry.GetTarget() != opID {
			t.Fatalf("%s metadata = (actor=%q target=%q), want (%q, %q)", want.action, entry.GetActorType(), entry.GetTarget(), want.actor, opID)
		}
		p := entry.GetPayload()
		if p.GetServerName() != "audpeer" || p.GetToolName() != "audpeer.run" || p.GetStatus() != want.status {
			t.Fatalf("%s payload = %+v, want server=audpeer tool=audpeer.run status=%s", want.action, p, want.status)
		}
	}

	// Also inspect raw stored audit_logs.payload_json directly to prove sentinels
	// were never persisted on disk (not merely filtered by the read allowlist).
	stored, err := h.repo.ListAuditRecords(context.Background(), repository.AuditQuery{
		CorrelationID: sql.NullString{String: job.RunID, Valid: true},
		Limit:         50,
	})
	if err != nil || len(stored) != 3 {
		t.Fatalf("ListAuditRecords = (%d, %v), want 3", len(stored), err)
	}
	for _, rec := range stored {
		if strings.Contains(rec.PayloadJSON.String, sentinelTaskID) || strings.Contains(rec.PayloadJSON.String, sentinelStatusMsg) {
			t.Fatalf("stored %s payload_json leaked sentinel: %s", rec.Action, rec.PayloadJSON.String)
		}
	}

	// Session deletion fence: once deletion starts, RecordForExistingRun must
	// refuse any late deferred-operation audit write rather than leaving an
	// unscrubbed row behind.
	if _, err := h.repo.BeginSessionDeletion(context.Background(), job.SessionID); err != nil {
		t.Fatal(err)
	}
	h.registry.auditDeferredOperation(context.Background(), job.RunID, "system", "mcp.operation.finished", opID, map[string]any{
		"serverName": "audpeer", "toolName": "audpeer.run", "status": "cancelled",
	})
	afterDelete, err := h.repo.ListAuditRecords(context.Background(), repository.AuditQuery{
		CorrelationID: sql.NullString{String: job.RunID, Valid: true},
		Limit:         50,
	})
	if err != nil || len(afterDelete) != 3 {
		t.Fatalf("late audit after session deletion wrote extra row: got %d, want 3 (err=%v)", len(afterDelete), err)
	}
}
