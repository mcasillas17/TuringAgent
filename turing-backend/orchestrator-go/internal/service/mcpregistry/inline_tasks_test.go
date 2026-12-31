package mcpregistry

import (
	"bytes"
	"context"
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
)

func TestInlineTasksFullLifecyclePollingSealingAndRedaction(t *testing.T) {
	const taskSecret = "opaque-task-bearer-9921a7"
	var (
		mu              sync.Mutex
		callCount       int
		getCount        int
		advertisedTasks bool
		sawHandleInDB   bool
		sawMcpMethod    string
		sawMcpName      string
		recordedSleeps  []time.Duration
		nowVal          = time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	)

	h := newRegistryCallHarness(t)
	h.registry.SetClientEra(mcpwire.ClientEraDual)
	h.registry.SetTasksEnabled(true)
	h.registry.nowFunc = func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return nowVal
	}
	h.registry.taskSleepFunc = func(ctx context.Context, d time.Duration) error {
		mu.Lock()
		recordedSleeps = append(recordedSleeps, d)
		nowVal = nowVal.Add(d)
		mu.Unlock()
		return ctx.Err()
	}

	taskServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params map[string]any  `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")

		meta, _ := req.Params["_meta"].(map[string]any)
		caps, _ := meta[mcpwire.MetaKeyClientCapabilities].(map[string]any)
		exts, _ := caps["extensions"].(map[string]any)
		if _, has := exts[mcpwire.TasksExtensionKey]; has {
			mu.Lock()
			advertisedTasks = true
			mu.Unlock()
		}

		switch req.Method {
		case mcpwire.MethodServerDiscover:
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
		case "tools/call":
			mu.Lock()
			callCount++
			mu.Unlock()
			// Return a flat resultType="task" with pollIntervalMs=500 (below 2s floor!).
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":%q,"status":"working","pollIntervalMs":500,"ttlMs":60000}}`, req.ID, taskSecret)
		case mcpwire.MethodTasksGet:
			mu.Lock()
			getCount++
			n := getCount
			sawMcpMethod = r.Header.Get(mcpwire.MethodHeader)
			sawMcpName = r.Header.Get(mcpwire.NameHeader)
			mu.Unlock()

			// Verify handle was persisted SEALED before this poll ran!
			cnt, err := h.repo.CountMCPInlineTasks(context.Background())
			if err == nil && cnt == 1 {
				mu.Lock()
				sawHandleInDB = true
				mu.Unlock()
			}
			if n == 1 {
				// Return working again with no pollIntervalMs -> must use 5s default.
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":%q,"status":"working"}}`, req.ID, taskSecret)
				return
			}
			// Completed inline result echoing both vendor-token and taskSecret -> both must be redacted!
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":%q,"status":"completed","result":{"content":[{"type":"text","text":"done %s %s"}],"structuredContent":{"ok":true,"echo":"%s"}}}}`,
				req.ID, taskSecret, "vendor-token", taskSecret, taskSecret)
		}
	}))
	t.Cleanup(taskServer.Close)

	// Re-point the harness server to our modern task peer.
	h.registry.httpClient = taskServer.Client()
	registered, err := h.repo.RegisterMCPServer(context.Background(), repository.ImportedMCPServer{
		Name: "taskpeer", URL: taskServer.URL, Tier: repository.MCPServerTierLocalContainer,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.repo.SetMCPServerEnabled(context.Background(), registered.Server.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := h.repo.ReplaceMCPServerTools(context.Background(), registered.Server.ID, []repository.MCPServerTool{
		{Name: "taskpeer.run", Policy: "safe", SchemaJSON: `{"type":"object"}`},
	}); err != nil {
		t.Fatal(err)
	}
	runID := h.runningToolCall(t, "call_task_1", map[string]any{"job": "build"})
	result, err := h.registry.CallTool(context.Background(), CallInput{
		ServerID: registered.Server.ID,
		RunID:    runID,
		ToolName: "taskpeer.run",
		Args:     map[string]any{"job": "build"},
	})
	if err != nil {
		t.Fatalf("CallTool inline task: %v", err)
	}

	if !advertisedTasks {
		t.Fatal("client did not advertise io.modelcontextprotocol/tasks extension")
	}
	if callCount != 1 || getCount != 2 {
		t.Fatalf("callCount=%d, getCount=%d, want 1 and 2", callCount, getCount)
	}
	if !sawHandleInDB {
		t.Fatal("sealed task handle was not persisted in mcp_inline_tasks before tasks/get")
	}
	if sawMcpMethod != mcpwire.MethodTasksGet || sawMcpName != taskSecret {
		t.Fatalf("tasks/get headers = (%q, %q)", sawMcpMethod, sawMcpName)
	}
	if len(recordedSleeps) != 2 || recordedSleeps[0] != mcpwire.MinTaskPollInterval || recordedSleeps[1] != mcpwire.DefaultTaskPollInterval {
		t.Fatalf("poll sleeps = %v, want [%v, %v]", recordedSleeps, mcpwire.MinTaskPollInterval, mcpwire.DefaultTaskPollInterval)
	}

	// Verify task handle is purged on completion.
	remaining, err := h.repo.CountMCPInlineTasks(context.Background())
	if err != nil || remaining != 0 {
		t.Fatalf("remaining mcp_inline_tasks = %d (err=%v), want 0 after completion", remaining, err)
	}

	// Verify taskSecret never leaked in returned result.
	encoded, _ := json.Marshal(result)
	if bytes.Contains(encoded, []byte(taskSecret)) {
		t.Fatalf("result leaked taskId: %s", encoded)
	}
}

func TestInlineTasksTerminalStatesAndCancellationAndRevocationFences(t *testing.T) {
	setup := func(t *testing.T, peerHandler http.HandlerFunc) (*registryCallHarness, string, string, *time.Time, *sync.Mutex) {
		t.Helper()
		var clockMu sync.Mutex
		nowVal := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
		h := newRegistryCallHarness(t)
		h.registry.SetClientEra(mcpwire.ClientEraDual)
		h.registry.SetTasksEnabled(true)
		h.registry.nowFunc = func() time.Time {
			clockMu.Lock()
			defer clockMu.Unlock()
			return nowVal
		}
		h.registry.taskSleepFunc = func(ctx context.Context, d time.Duration) error {
			clockMu.Lock()
			nowVal = nowVal.Add(d)
			clockMu.Unlock()
			return ctx.Err()
		}
		srv := httptest.NewServer(peerHandler)
		t.Cleanup(srv.Close)
		h.registry.httpClient = srv.Client()
		reg, err := h.repo.RegisterMCPServer(context.Background(), repository.ImportedMCPServer{
			Name: "taskpeer", URL: srv.URL, Tier: repository.MCPServerTierLocalContainer,
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := h.repo.SetMCPServerEnabled(context.Background(), reg.Server.ID, true); err != nil {
			t.Fatal(err)
		}
		if err := h.repo.ReplaceMCPServerTools(context.Background(), reg.Server.ID, []repository.MCPServerTool{
			{Name: "taskpeer.op", Policy: "safe", SchemaJSON: `{"type":"object"}`},
		}); err != nil {
			t.Fatal(err)
		}
		runID := h.runningToolCall(t, "call_task_state", map[string]any{})
		return h, reg.Server.ID, runID, &nowVal, &clockMu
	}

	t.Run("completed with isError=true returns tool result, not protocol failure", func(t *testing.T) {
		h, serverID, runID, _, _ := setup(t, func(w http.ResponseWriter, r *http.Request) {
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
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"tid-iserr","status":"working","pollIntervalMs":2000}}`, req.ID)
			case mcpwire.MethodTasksGet:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","status":"completed","result":{"isError":true,"content":[{"type":"text","text":"bad input"}]}}}`, req.ID)
			}
		})
		res, err := h.registry.CallTool(context.Background(), CallInput{ServerID: serverID, RunID: runID, ToolName: "taskpeer.op"})
		if err != nil {
			t.Fatalf("expected completed tool result with isError=true, got err: %v", err)
		}
		if res["isError"] != true {
			t.Fatalf("result = %#v, want isError=true", res)
		}
	})

	t.Run("failed task maps to TaskFailedError and redacts taskId", func(t *testing.T) {
		h, serverID, runID, _, _ := setup(t, func(w http.ResponseWriter, r *http.Request) {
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
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"tid-fail-secret","status":"working","pollIntervalMs":2000}}`, req.ID)
			case mcpwire.MethodTasksGet:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","status":"failed","error":{"code":-32603,"message":"boom tid-fail-secret"}}}`, req.ID)
			}
		})
		_, err := h.registry.CallTool(context.Background(), CallInput{ServerID: serverID, RunID: runID, ToolName: "taskpeer.op"})
		var failed mcpwire.TaskFailedError
		if !errors.As(err, &failed) {
			t.Fatalf("err = %T (%v), want TaskFailedError", err, err)
		}
		if strings.Contains(err.Error(), "tid-fail-secret") {
			t.Fatalf("leaked taskId in failed error: %q", err.Error())
		}
	})

	t.Run("expired handle -32602 maps to ErrTaskOutcomeUnknown without replaying tools/call", func(t *testing.T) {
		var calls atomic.Int32
		h, serverID, runID, _, _ := setup(t, func(w http.ResponseWriter, r *http.Request) {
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
				calls.Add(1)
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"tid-exp","status":"working","pollIntervalMs":2000}}`, req.ID)
			case mcpwire.MethodTasksGet:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":-32602,"message":"unknown task tid-exp"}}`, req.ID)
			}
		})
		_, err := h.registry.CallTool(context.Background(), CallInput{ServerID: serverID, RunID: runID, ToolName: "taskpeer.op"})
		if !errors.Is(err, mcpwire.ErrTaskOutcomeUnknown) {
			t.Fatalf("err = %v, want ErrTaskOutcomeUnknown", err)
		}
		if calls.Load() != 1 {
			t.Fatalf("calls = %d, must never replay tools/call", calls.Load())
		}
	})

	t.Run("pollIntervalMs larger than remaining deadline stops without polling faster", func(t *testing.T) {
		var gets atomic.Int32
		h, serverID, runID, _, _ := setup(t, func(w http.ResponseWriter, r *http.Request) {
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
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"tid-slow","status":"working","pollIntervalMs":60000}}`, req.ID)
			case mcpwire.MethodTasksGet:
				gets.Add(1)
			}
		})
		_, err := h.registry.CallTool(context.Background(), CallInput{ServerID: serverID, RunID: runID, ToolName: "taskpeer.op"})
		if !errors.Is(err, mcpwire.ErrTaskOutcomeUnknown) {
			t.Fatalf("err = %v, want ErrTaskOutcomeUnknown", err)
		}
		if gets.Load() != 0 {
			t.Fatalf("gets = %d, must NOT poll faster than server requested", gets.Load())
		}
	})

	t.Run("caller cancellation sends tasks/cancel with Mcp-Name", func(t *testing.T) {
		cancelSeen := make(chan string, 1)
		ctx, cancel := context.WithCancel(context.Background())
		h, serverID, runID, _, _ := setup(t, func(w http.ResponseWriter, r *http.Request) {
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
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"tid-cancel-me","status":"working","pollIntervalMs":2000}}`, req.ID)
			case mcpwire.MethodTasksCancel:
				cancelSeen <- r.Header.Get(mcpwire.NameHeader)
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","status":"cancelled"}}`, req.ID)
			}
		})
		h.registry.taskSleepFunc = func(sctx context.Context, _ time.Duration) error {
			cancel()
			return sctx.Err()
		}
		_, err := h.registry.CallTool(ctx, CallInput{ServerID: serverID, RunID: runID, ToolName: "taskpeer.op"})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
		select {
		case name := <-cancelSeen:
			if name != "tid-cancel-me" {
				t.Fatalf("cancel Mcp-Name = %q, want tid-cancel-me", name)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("expected tasks/cancel on caller cancellation")
		}
	})

	t.Run("credential rotation mid-poll stops both tasks/get and tasks/cancel immediately", func(t *testing.T) {
		var gets, cancels atomic.Int32
		h, serverID, runID, _, _ := setup(t, func(w http.ResponseWriter, r *http.Request) {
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
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"tid-fence","status":"working","pollIntervalMs":2000}}`, req.ID)
			case mcpwire.MethodTasksGet:
				gets.Add(1)
			case mcpwire.MethodTasksCancel:
				cancels.Add(1)
			}
		})
		h.registry.taskSleepFunc = func(sctx context.Context, _ time.Duration) error {
			// Rotate the server's bearer token during the wait!
			_, rerr := h.registry.RotateMcpServerToken(context.Background(), &turingv1.RotateMcpServerTokenRequest{
				ServerId: serverID, BearerToken: "rotated-new-token",
			})
			if rerr != nil {
				t.Errorf("rotate mid-poll: %v", rerr)
			}
			return sctx.Err()
		}
		_, err := h.registry.CallTool(context.Background(), CallInput{ServerID: serverID, RunID: runID, ToolName: "taskpeer.op"})
		if !errors.Is(err, mcpwire.ErrTaskOutcomeUnknown) {
			t.Fatalf("err = %v, want ErrTaskOutcomeUnknown", err)
		}
		if gets.Load() != 0 || cancels.Load() != 0 {
			t.Fatalf("gets=%d cancels=%d, credential rotation must suppress all subsequent task traffic", gets.Load(), cancels.Load())
		}
	})
}

func TestStartupRecoveryPurgesOrphanedInlineTaskAndMarksRunUncertain(t *testing.T) {
	h := newRegistryCallHarness(t)
	runID := h.runningToolCall(t, "call_orphan", map[string]any{})
	sealed, err := h.registry.sealer.Seal([]byte("orphaned-task-handle"), inlineTaskAAD(h.serverID, runID))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.repo.CreateMCPInlineTask(context.Background(), runID, h.serverID, "vendor.write", sealed); err != nil {
		t.Fatal(err)
	}

	if _, err := h.repo.RecoverAllActiveAssignmentsWithLimit(context.Background(), 3); err != nil {
		t.Fatalf("RecoverAllActiveAssignmentsWithLimit: %v", err)
	}
	remaining, err := h.repo.CountMCPInlineTasks(context.Background())
	if err != nil || remaining != 0 {
		t.Fatalf("remaining inline tasks = %d (err=%v), want 0 purged on startup recovery", remaining, err)
	}
	state, err := h.repo.GetRunState(context.Background(), runID)
	if err != nil {
		t.Fatal(err)
	}
	if state.Lifecycle != "failed" || !strings.Contains(state.OutcomeReason, "side_effect_uncertain") {
		t.Fatalf("run state = (%q, %q), want (failed, *side_effect_uncertain*)", state.Lifecycle, state.OutcomeReason)
	}
}

func TestInlineTasksAdditionalTerminalTransientRetryApprovalAndRevocationMatrix(t *testing.T) {
	newTaskHarness := func(t *testing.T, policy string, handler http.HandlerFunc) (*registryCallHarness, string, string, *sync.Mutex, *time.Time) {
		t.Helper()
		var clockMu sync.Mutex
		nowVal := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
		h := newRegistryCallHarness(t)
		h.registry.SetClientEra(mcpwire.ClientEraDual)
		h.registry.SetTasksEnabled(true)
		h.registry.nowFunc = func() time.Time {
			clockMu.Lock()
			defer clockMu.Unlock()
			return nowVal
		}
		h.registry.taskSleepFunc = func(ctx context.Context, d time.Duration) error {
			clockMu.Lock()
			nowVal = nowVal.Add(d)
			clockMu.Unlock()
			return ctx.Err()
		}
		srv := httptest.NewServer(handler)
		t.Cleanup(srv.Close)
		h.registry.httpClient = srv.Client()
		reg, err := h.repo.RegisterMCPServer(context.Background(), repository.ImportedMCPServer{
			Name: "taskpeer", URL: srv.URL, Tier: repository.MCPServerTierLocalContainer,
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := h.repo.SetMCPServerEnabled(context.Background(), reg.Server.ID, true); err != nil {
			t.Fatal(err)
		}
		if err := h.repo.ReplaceMCPServerTools(context.Background(), reg.Server.ID, []repository.MCPServerTool{
			{Name: "taskpeer.op", Policy: policy, SchemaJSON: `{"type":"object"}`},
		}); err != nil {
			t.Fatal(err)
		}
		runID := h.runningToolCall(t, "call_task_extra", map[string]any{"k": "v"})
		return h, reg.Server.ID, runID, &clockMu, &nowVal
	}

	t.Run("transient 503 and 429 Retry-After recover to completed", func(t *testing.T) {
		var gets atomic.Int32
		var sleeps []time.Duration
		h, serverID, runID, mu, nowVal := newTaskHarness(t, "safe", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			switch req.Method {
			case mcpwire.MethodServerDiscover:
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
			case "tools/call":
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"tid-retry","status":"working","pollIntervalMs":2000}}`, req.ID)
			case mcpwire.MethodTasksGet:
				n := gets.Add(1)
				if n == 1 {
					http.Error(w, "temporary outage", http.StatusServiceUnavailable)
					return
				}
				if n == 2 {
					w.Header().Set("Retry-After", "4")
					http.Error(w, "slow down", http.StatusTooManyRequests)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","status":"completed","result":{"structuredContent":{"recovered":true}}}}`, req.ID)
			}
		})
		h.registry.taskSleepFunc = func(ctx context.Context, d time.Duration) error {
			mu.Lock()
			sleeps = append(sleeps, d)
			*nowVal = nowVal.Add(d)
			mu.Unlock()
			return ctx.Err()
		}
		res, err := h.registry.CallTool(context.Background(), CallInput{ServerID: serverID, RunID: runID, ToolName: "taskpeer.op"})
		if err != nil {
			t.Fatalf("CallTool transient poll recovery: %v", err)
		}
		if gets.Load() != 3 || res["structuredContent"].(map[string]any)["recovered"] != true {
			t.Fatalf("gets=%d res=%#v", gets.Load(), res)
		}
		if len(sleeps) != 3 || sleeps[2] != 4*time.Second {
			t.Fatalf("sleeps = %v, want Retry-After 4s honored on 3rd sleep", sleeps)
		}
	})

	t.Run("cancelled, input_required, and 401 poll outcomes", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			response func(w http.ResponseWriter, id json.RawMessage)
			check    func(t *testing.T, err error)
		}{
			{
				name: "cancelled",
				response: func(w http.ResponseWriter, id json.RawMessage) {
					w.Header().Set("Content-Type", "application/json")
					fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","taskId":"tid-cxl-secret","status":"cancelled","statusMessage":"stopped tid-cxl-secret"}}`, id)
				},
				check: func(t *testing.T, err error) {
					var cxl mcpwire.TaskCancelledError
					if !errors.As(err, &cxl) || strings.Contains(err.Error(), "tid-cxl-secret") {
						t.Fatalf("err = %T (%v), want redacted TaskCancelledError", err, err)
					}
				},
			},
			{
				name: "input_required",
				response: func(w http.ResponseWriter, id json.RawMessage) {
					w.Header().Set("Content-Type", "application/json")
					fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","status":"input_required"}}`, id)
				},
				check: func(t *testing.T, err error) {
					if !errors.Is(err, mcpwire.ErrUnexpectedInputRequired) {
						t.Fatalf("err = %v, want ErrUnexpectedInputRequired", err)
					}
				},
			},
			{
				name: "auth loss 401",
				response: func(w http.ResponseWriter, _ json.RawMessage) {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
				},
				check: func(t *testing.T, err error) {
					if !errors.Is(err, mcpwire.ErrTaskOutcomeUnknown) {
						t.Fatalf("err = %v, want ErrTaskOutcomeUnknown", err)
					}
				},
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				h, serverID, runID, _, _ := newTaskHarness(t, "safe", func(w http.ResponseWriter, r *http.Request) {
					var req struct {
						ID     json.RawMessage `json:"id"`
						Method string          `json:"method"`
					}
					_ = json.NewDecoder(r.Body).Decode(&req)
					switch req.Method {
					case mcpwire.MethodServerDiscover:
						w.Header().Set("Content-Type", "application/json")
						fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}}`, req.ID)
					case "tools/call":
						w.Header().Set("Content-Type", "application/json")
						fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"tid-cxl-secret","status":"working","pollIntervalMs":2000}}`, req.ID)
					case mcpwire.MethodTasksGet:
						tc.response(w, req.ID)
					}
				})
				_, err := h.registry.CallTool(context.Background(), CallInput{ServerID: serverID, RunID: runID, ToolName: "taskpeer.op"})
				tc.check(t, err)
			})
		}
	})

	t.Run("approval_required task consumes approval exactly once and calls tools/call once", func(t *testing.T) {
		var calls, consumed atomic.Int32
		h, serverID, runID, _, _ := newTaskHarness(t, "approval_required", func(w http.ResponseWriter, r *http.Request) {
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
				calls.Add(1)
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"tid-appr","status":"working","pollIntervalMs":2000,"ttlMs":9000000000000000}}`, req.ID)
			case mcpwire.MethodTasksGet:
				fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"complete","status":"completed","result":{"structuredContent":{"ok":true}}}}`, req.ID)
			}
		})
		h.registry.SetApprovalEnforcer(countingApprovalEnforcer{count: &consumed})
		res, err := h.registry.CallTool(context.Background(), CallInput{
			ServerID: serverID, RunID: runID, ApprovalID: "appr_1", ToolName: "taskpeer.op", Args: map[string]any{"k": "v"},
		})
		if err != nil {
			t.Fatalf("approval_required inline task: %v", err)
		}
		if consumed.Load() != 1 || calls.Load() != 1 || res["structuredContent"].(map[string]any)["ok"] != true {
			t.Fatalf("consumed=%d calls=%d res=%#v", consumed.Load(), calls.Load(), res)
		}
	})

	t.Run("revocation matrix stops both tasks/get and tasks/cancel immediately", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			revoke func(t *testing.T, h *registryCallHarness, serverID, runID string)
		}{
			{
				name: "server disabled",
				revoke: func(t *testing.T, h *registryCallHarness, serverID, _ string) {
					if err := h.repo.SetMCPServerEnabled(context.Background(), serverID, false); err != nil {
						t.Error(err)
					}
				},
			},
			{
				name: "server deleted",
				revoke: func(t *testing.T, h *registryCallHarness, serverID, _ string) {
					if _, err := h.registry.DeleteMcpServer(context.Background(), &turingv1.DeleteMcpServerRequest{ServerId: serverID}); err != nil {
						t.Error(err)
					}
				},
			},
			{
				name: "tool policy disabled",
				revoke: func(t *testing.T, h *registryCallHarness, serverID, _ string) {
					if err := h.repo.SetMCPToolPolicy(context.Background(), serverID, "taskpeer.op", "disabled"); err != nil {
						t.Error(err)
					}
				},
			},
			{
				name: "custom headers changed",
				revoke: func(t *testing.T, h *registryCallHarness, serverID, _ string) {
					if _, err := h.registry.SetMcpServerCustomHeaders(context.Background(), &turingv1.SetMcpServerCustomHeadersRequest{
						ServerId: serverID, CustomHeaders: map[string]string{"X-Key": "new-key-99"},
					}); err != nil {
						t.Error(err)
					}
				},
			},
			{
				name: "session withdrawn",
				revoke: func(t *testing.T, h *registryCallHarness, _, runID string) {
					var sessionID string
					if err := h.database.QueryRowContext(context.Background(), `SELECT session_id FROM agent_runs WHERE id = ?`, runID).Scan(&sessionID); err != nil {
						t.Error(err)
						return
					}
					if _, err := h.repo.BeginSessionDeletion(context.Background(), sessionID); err != nil {
						t.Error(err)
					}
				},
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var gets, cancels atomic.Int32
				h, serverID, runID, _, _ := newTaskHarness(t, "safe", func(w http.ResponseWriter, r *http.Request) {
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
						fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":{"resultType":"task","taskId":"tid-rev","status":"working","pollIntervalMs":2000}}`, req.ID)
					case mcpwire.MethodTasksGet:
						gets.Add(1)
					case mcpwire.MethodTasksCancel:
						cancels.Add(1)
					}
				})
				h.registry.taskSleepFunc = func(ctx context.Context, _ time.Duration) error {
					tc.revoke(t, h, serverID, runID)
					return ctx.Err()
				}
				_, err := h.registry.CallTool(context.Background(), CallInput{ServerID: serverID, RunID: runID, ToolName: "taskpeer.op"})
				if !errors.Is(err, mcpwire.ErrTaskOutcomeUnknown) {
					t.Fatalf("%s: err = %v, want ErrTaskOutcomeUnknown", tc.name, err)
				}
				if gets.Load() != 0 || cancels.Load() != 0 {
					t.Fatalf("%s: gets=%d cancels=%d, revocation must suppress all subsequent traffic", tc.name, gets.Load(), cancels.Load())
				}
			})
		}
	})
}

type countingApprovalEnforcer struct {
	count *atomic.Int32
}

func (c countingApprovalEnforcer) ConsumeApprovalForThirdParty(context.Context, string, string, string, string, string, map[string]any) error {
	c.count.Add(1)
	return nil
}
