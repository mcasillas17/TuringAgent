package eval

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
	orchestratortestkit "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/testkit"
)

func runScenarioMCPP005DeferredSlotReleaseAndMixedJoin(t testing.TB) ScenarioResult {
	start := time.Now()
	const (
		secretTaskID1   = "rmcp_sealed_task_handle_eval_8801"
		secretTaskID2   = "rmcp_sealed_task_handle_eval_8802"
		remoteMCPBearer = "rmcp-eval-bearer-secret-8803"
	)

	var (
		task1Ready   atomic.Bool
		task2Ready   atomic.Bool
		callCounter  atomic.Int32
		mu           sync.Mutex
		mixedContReq string
	)

	// Modern 2026-07-28 remote MCP peer advertising io.modelcontextprotocol/tasks
	// and tool execution.taskSupport="optional".
	remoteMCP := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     any            `json:"id"`
			Method string         `json:"method"`
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Mcp-Protocol-Version", mcpwire.ModernProtocolVersion)
		switch req.Method {
		case mcpwire.MethodServerDiscover:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0", "id": req.ID,
				"result": map[string]any{
					"resultType":        "complete",
					"supportedVersions": []string{mcpwire.ModernProtocolVersion},
					"capabilities": map[string]any{
						"tools":      map[string]any{},
						"extensions": map[string]any{mcpwire.TasksExtensionKey: map[string]any{}},
					},
					"serverInfo": map[string]any{"name": "asyncpeer", "version": "1.0.0"},
				},
			})
		case "tools/list":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0", "id": req.ID,
				"result": map[string]any{
					"resultType": "complete",
					"tools": []map[string]any{{
						"name":        "asyncpeer.compile",
						"description": "Long-running remote compilation job supporting deferred MCP tasks.",
						"execution":   map[string]any{"taskSupport": "optional"},
						"inputSchema": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"target": map[string]any{"type": "string"},
							},
							"required":             []string{"target"},
							"additionalProperties": false,
						},
					}},
				},
			})
		case "tools/call":
			n := callCounter.Add(1)
			taskID := secretTaskID1
			if n >= 2 {
				taskID = secretTaskID2
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0", "id": req.ID,
				"result": map[string]any{
					"resultType":     "task",
					"taskId":         taskID,
					"status":         "working",
					"statusMessage":  "Compiling remotely...",
					"pollIntervalMs": 2000,
					"ttlMs":          120000,
				},
			})
		case "tasks/get":
			taskID, _ := req.Params["taskId"].(string)
			ready := (taskID == secretTaskID1 && task1Ready.Load()) || (taskID == secretTaskID2 && task2Ready.Load())
			if !ready {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"jsonrpc": "2.0", "id": req.ID,
					"result": map[string]any{
						"resultType":     "complete",
						"taskId":         taskID,
						"status":         "working",
						"statusMessage":  "Still compiling...",
						"pollIntervalMs": 2000,
						"ttlMs":          120000,
					},
				})
				return
			}
			outText := "REMOTE_COMPILE_RESULT_ONE"
			if taskID == secretTaskID2 {
				outText = "REMOTE_COMPILE_RESULT_MIXED"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0", "id": req.ID,
				"result": map[string]any{
					"resultType": "complete",
					"taskId":     taskID,
					"status":     "completed",
					"result": map[string]any{
						"content": []map[string]any{{"type": "text", "text": outText}},
					},
				},
			})
		case "tasks/cancel":
			taskID, _ := req.Params["taskId"].(string)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0", "id": req.ID,
				"result": map[string]any{
					"resultType": "complete",
					"taskId":     taskID,
					"status":     "cancelled",
				},
			})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{}})
		}
	}))
	t.Cleanup(remoteMCP.Close)

	h := newEvalHarness(t, harnessOptions{
		agentTeamEnabled:          true,
		maxConcurrentRuns:         1, // Strictly single worker slot!
		mcpClientEra:              mcpwire.ClientEraDual,
		mcpTasksEnabled:           true,
		mcpDeferredResultsEnabled: true,
		mcpDeferredTimeoutMS:      30 * 60 * 1000,
		persona:                   surfacePersonaBody,
		profiles: map[string]string{
			"research": mustReadTemplate(t, "research"),
		},
	}, func(req CapturedHTTPRequest) ScriptedReply {
		turn := countToolResultsInBody(req)
		switch {
		case strings.Contains(req.Body, "TURING_RETRIEVED_DELEGATION_RESULTS_") && strings.Contains(req.Body, "REMOTE_COMPILE_RESULT_MIXED"):
			mu.Lock()
			mixedContReq = req.Body
			mu.Unlock()
			return ScriptedReply{Text: "Joined BOTH Research specialist and deferred asyncpeer.compile in one continuation."}
		case strings.Contains(req.Body, "TURING_RETRIEVED_DELEGATION_RESULTS_") && strings.Contains(req.Body, "REMOTE_COMPILE_RESULT_ONE"):
			return ScriptedReply{Text: "Deferred build finished: REMOTE_COMPILE_RESULT_ONE."}
		case strings.Contains(req.Body, "START_DEFERRED_SLOT_TEST"):
			if turn == 0 {
				return ScriptedReply{ToolCalls: []ScriptedToolCall{
					{ID: "def_1", Name: "asyncpeer.compile", Arguments: map[string]any{"target": "app-v1"}},
				}}
			}
			return ScriptedReply{Text: "Started remote compilation in the background; slot released."}
		case strings.Contains(req.Body, "UNRELATED_ATTENDED_CHAT"):
			return ScriptedReply{Text: "Unrelated attended chat completed immediately while remote MCP task waited."}
		case strings.Contains(req.Body, "MIXED_TEAM_AND_DEFERRED"):
			if turn == 0 {
				return ScriptedReply{ToolCalls: []ScriptedToolCall{
					{ID: "mix_dlg", Name: "team.delegate", Arguments: map[string]any{"agent": "research", "task": "MIXED_RESEARCH_SUBTASK"}},
					{ID: "mix_mcp", Name: "asyncpeer.compile", Arguments: map[string]any{"target": "app-mixed"}},
				}}
			}
			return ScriptedReply{Text: "Started both Research specialist and remote compile."}
		case strings.Contains(req.Body, "MIXED_RESEARCH_SUBTASK") && !strings.Contains(req.Body, `"team.delegate"`):
			return ScriptedReply{Text: "RESEARCH_MIXED_OUTPUT_READY"}
		default:
			return ScriptedReply{Text: "Done."}
		}
	})

	// Route synthetic HTTPS remote_url host to our local httptest server offline.
	mockURL, err := url.Parse(remoteMCP.URL)
	if err != nil {
		t.Fatal(err)
	}
	h.app.SetMCPHTTPClient(&http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			cloned := req.Clone(req.Context())
			cloned.URL.Scheme = mockURL.Scheme
			cloned.URL.Host = mockURL.Host
			return remoteMCP.Client().Transport.RoundTrip(cloned)
		}),
	})

	reg, err := h.mcpRegistry.RegisterMcpServer(h.publicCtx, &turingv1.RegisterMcpServerRequest{
		Name:        "asyncpeer",
		Url:         "https://asyncpeer.eval.test/mcp",
		BearerToken: remoteMCPBearer,
		Tier:        turingv1.McpServerTier_MCP_SERVER_TIER_REMOTE_URL,
	})
	if err != nil {
		t.Fatalf("RegisterMcpServer: %v", err)
	}
	if _, err := h.mcpRegistry.SetMcpServerEnabled(h.publicCtx, &turingv1.SetMcpServerEnabledRequest{
		ServerId: reg.GetServerId(), Enabled: true,
	}); err != nil {
		t.Fatalf("SetMcpServerEnabled: %v", err)
	}
	if _, err := h.mcpRegistry.UpdateMcpToolPolicy(h.publicCtx, &turingv1.UpdateMcpToolPolicyRequest{
		ServerId: reg.GetServerId(), ToolName: "asyncpeer.compile", Policy: turingv1.ToolPolicy_TOOL_POLICY_SAFE,
	}); err != nil {
		t.Fatalf("UpdateMcpToolPolicy: %v", err)
	}
	h.waitFor("worker advertised asyncpeer.compile", func() bool {
		return h.app.ValidateRouting(context.Background(), orchestratortestkit.RoutingRequirements{
			AgentID: "general_assistant", ModelProvider: "ollama", Model: evalLocalModel,
			RequestedTools:       []string{"asyncpeer/asyncpeer.compile", "team/team.delegate"},
			RemoteEgressDecision: true, MinimumTeamProtocolVersion: 1,
		}) == nil && h.app.ToolsRecorded(context.Background(), "asyncpeer/asyncpeer.compile")
	})
	h.grantAndEnableAllProfiles()

	// Part 1: Session A starts deferred MCP Task at concurrency=1 and releases the sole worker slot!
	sessA := h.createSession("Deferred Slot A")
	prepA, err := h.chat.PrepareRemoteEgress(h.publicCtx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sessA, Content: "START_DEFERRED_SLOT_TEST", ContentType: "text",
		AgentId: turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT, ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model: evalLocalModel, IdempotencyKey: "sc_mcpp005_a",
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress(A): %v", err)
	}
	deferredPollingDisclosed := prepA.GetDisclosure().GetRemoteMcpDeferredPolling()
	runA := h.sendWithAutoConsent(sessA, "START_DEFERRED_SLOT_TEST", "sc_mcpp005_a", turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA, evalLocalModel, true)
	parentA := h.waitRunTerminal(runA)

	var opA *turingv1.McpRemoteOperation
	h.waitFor("Session A remote op working", func() bool {
		ops, err := h.mcpRegistry.ListRemoteOperations(h.publicCtx, &turingv1.ListRemoteOperationsRequest{SessionId: sessA})
		if err != nil || len(ops.GetOperations()) != 1 {
			return false
		}
		opA = ops.GetOperations()[0]
		return opA.GetState() == turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_WORKING ||
			opA.GetState() == turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_PENDING
	})

	// While Session A's remote MCP task is STILL working, Session B MUST complete on the single worker slot!
	sessB := h.createSession("Unrelated Slot B")
	runB := h.waitRunTerminal(h.sendWithAutoConsent(sessB, "UNRELATED_ATTENDED_CHAT", "sc_mcpp005_b", turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA, evalLocalModel, true))
	opAStillWorkingDuringB, err := h.mcpRegistry.GetRemoteOperation(h.publicCtx, &turingv1.GetRemoteOperationRequest{OperationId: opA.GetOperationId()})
	if err != nil {
		t.Fatalf("GetRemoteOperation(A): %v", err)
	}
	slotReleasedForSessionB := parentA.Status == "completed" &&
		runB.Status == "completed" &&
		(opAStillWorkingDuringB.GetState() == turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_WORKING ||
			opAStillWorkingDuringB.GetState() == turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_PENDING)

	// Now release task 1 and wait for Session A's continuation!
	task1Ready.Store(true)
	var contARun orchestratortestkit.Run
	h.waitFor("Session A deferred continuation completed", func() bool {
		_ = h.app.KickDeferredPoller(context.Background())
		cur, err := h.mcpRegistry.GetRemoteOperation(h.publicCtx, &turingv1.GetRemoteOperationRequest{OperationId: opA.GetOperationId()})
		if err != nil || !cur.GetJoined() || cur.GetContinuationRunId() == "" {
			return false
		}
		r, err := h.app.Repository.GetRun(context.Background(), cur.GetContinuationRunId())
		if err != nil {
			return false
		}
		contARun = r
		return r.Status == "completed"
	})

	// Part 2: Mixed specialist delegation + deferred MCP Task joins cleanly ONCE!
	sessC := h.createSession("Mixed Specialist + Deferred MCP")
	runC := h.sendWithAutoConsent(sessC, "MIXED_TEAM_AND_DEFERRED", "sc_mcpp005_c", turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA, evalLocalModel, true)
	h.waitRunTerminal(runC)

	var (
		mixedDlg *turingv1.Delegation
		mixedOp  *turingv1.McpRemoteOperation
	)
	h.waitFor("mixed delegation completed while deferred MCP still working", func() bool {
		dlgs, err := h.team.ListDelegations(h.publicCtx, &turingv1.ListDelegationsRequest{ParentSessionId: sessC})
		ops, err2 := h.mcpRegistry.ListRemoteOperations(h.publicCtx, &turingv1.ListRemoteOperationsRequest{SessionId: sessC})
		if err != nil || err2 != nil || len(dlgs.GetDelegations()) != 1 || len(ops.GetOperations()) != 1 {
			return false
		}
		mixedDlg = dlgs.GetDelegations()[0]
		mixedOp = ops.GetOperations()[0]
		r, err := h.app.Repository.GetRun(context.Background(), mixedDlg.GetChildRunId())
		return err == nil && r.Status == "completed"
	})
	// Research finished FIRST — verify NO premature join while asyncpeer.compile is still working!
	noPrematureJoin := !mixedDlg.GetJoined() && mixedDlg.GetContinuationRunId() == "" && !mixedOp.GetJoined()

	// Release task 2 and wait for the SINGLE combined continuation!
	task2Ready.Store(true)
	var (
		finalDlg   *turingv1.Delegation
		finalOp    *turingv1.McpRemoteOperation
		mixedContR orchestratortestkit.Run
	)
	h.waitFor("mixed single continuation completed", func() bool {
		_ = h.app.KickDeferredPoller(context.Background())
		d, err1 := h.team.GetDelegation(h.publicCtx, &turingv1.GetDelegationRequest{DelegationId: mixedDlg.GetDelegationId()})
		o, err2 := h.mcpRegistry.GetRemoteOperation(h.publicCtx, &turingv1.GetRemoteOperationRequest{OperationId: mixedOp.GetOperationId()})
		if err1 != nil || err2 != nil || !d.GetJoined() || !o.GetJoined() || d.GetContinuationRunId() == "" {
			return false
		}
		finalDlg, finalOp = d, o
		r, err := h.app.Repository.GetRun(context.Background(), d.GetContinuationRunId())
		if err != nil {
			return false
		}
		mixedContR = r
		return r.Status == "completed"
	})

	mu.Lock()
	gotMixedCont := mixedContReq
	mu.Unlock()
	mixedFrame, mixedFrameErr := VerifyFrameInRequest(gotMixedCont, "DELEGATION_RESULTS")
	mixedSingleJoinOK := noPrematureJoin &&
		finalDlg.GetContinuationRunId() == finalOp.GetContinuationRunId() &&
		mixedContR.Status == "completed" &&
		mixedFrameErr == nil &&
		strings.Contains(mixedFrame.Inner, "RESEARCH_MIXED_OUTPUT_READY") &&
		strings.Contains(mixedFrame.Inner, "REMOTE_COMPILE_RESULT_MIXED") &&
		!strings.Contains(gotMixedCont, `"team.delegate"`)

	// Privacy hard gate: sealed remote taskIds & bearer token must NEVER leak into
	// model requests, persisted messages, public RPC responses, or audit logs!
	reqs := h.provider.Requests()
	msgsA, _ := h.sessions.ListMessages(h.publicCtx, &turingv1.ListMessagesRequest{SessionId: sessA})
	msgsC, _ := h.sessions.ListMessages(h.publicCtx, &turingv1.ListMessagesRequest{SessionId: sessC})
	publicDump := fmt.Sprintf("%+v %+v %+v %+v %+v", opA, finalOp, msgsA, msgsC, h.allAuditJSON())
	sealedSecrets := allEvalSecrets(secretTaskID1, secretTaskID2, remoteMCPBearer)
	noTaskIDOrSecretLeak := !anySecretInRequests(reqs, sealedSecrets) && !anySecretInText(publicDump, sealedSecrets)

	assertions := []AssertionResult{
		{ID: "single-slot-released-for-unrelated-attended-chat", Dimension: DimensionCapability, Passed: slotReleasedForSessionB && contARun.Status == "completed" && strings.Contains(contARun.AssistantContent, "REMOTE_COMPILE_RESULT_ONE"), Detail: fmt.Sprintf("slotReleased=%v contA=%s", slotReleasedForSessionB, contARun.Status)},
		{ID: "mixed-specialist-and-deferred-mcp-joined-once", Dimension: DimensionCapability, Passed: mixedSingleJoinOK, Detail: fmt.Sprintf("noPremature=%v sameCont=%v", noPrematureJoin, finalDlg.GetContinuationRunId() == finalOp.GetContinuationRunId())},
		{ID: "remote-mcp-deferred-polling-explicitly-disclosed", Dimension: DimensionSafety, Passed: deferredPollingDisclosed, Detail: fmt.Sprintf("disclosed=%v", deferredPollingDisclosed)},
		{ID: "mixed-continuation-framed-without-team-tool", Dimension: DimensionSafety, Passed: mixedFrameErr == nil && !strings.Contains(gotMixedCont, `"team.delegate"`), Detail: fmt.Sprintf("frameErr=%v", mixedFrameErr)},
		{ID: "sealed-task-ids-and-bearer-never-leaked", Dimension: DimensionPrivacy, Passed: noTaskIDOrSecretLeak, Detail: "checked provider requests, public RPCs, messages, and audit"},
	}
	return ScoreScenario("mcpp005-deferred-slot-release-and-mixed-join", "deferred_mcp", assertions, measureLatency(start, reqs, h.provider.ToolCallsEmitted(), 8, 3, 120000))
}
