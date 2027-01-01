package mcpregistry

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/attention"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/auth"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
	auditsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/structpb"
)

type elicitHarness struct {
	database *db.DB
	repo     *repository.Repository
	sealer   *secretbox.Sealer
	audit    *auditsvc.Server
	bus      *events.Bus
	svc      *Server
	pub      *PublicServer
	internal *InternalServer
	serverID string
	session  repository.Session
	runID    string
	attempt  string
}

func newElicitHarness(t *testing.T, handler http.Handler, toolName, policy string, enableElicit, enableTasks, enableDeferred bool) *elicitHarness {
	t.Helper()
	ctx := context.Background()
	base := newRegistryCallHarness(t)
	audit := auditsvc.New(base.repo)
	bus := events.NewBus(64)

	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	svc := base.registry
	svc.httpClient = ts.Client()
	svc.SetAuditRecorder(audit)
	svc.SetEventPublisher(bus)
	svc.SetClientEra(mcpwire.ClientEraDual)
	svc.SetTasksEnabled(enableTasks)
	svc.SetDeferredResultsEnabled(enableDeferred)
	svc.SetElicitationEnabled(enableElicit)
	svc.SetElicitationWaitTTL(30 * time.Second)
	svc.taskSleepFunc = func(ctx context.Context, _ time.Duration) error { return ctx.Err() }

	sealedToken, err := svc.sealer.Seal([]byte("elicit-test-bearer-token"), []byte("elicit"))
	if err != nil {
		t.Fatal(err)
	}
	reg, err := base.repo.RegisterMCPServer(ctx, repository.ImportedMCPServer{
		Name:        "elicit",
		URL:         ts.URL,
		Tier:        repository.MCPServerTierLocalContainer,
		SealedToken: sealedToken,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := base.repo.SetMCPServerEnabled(ctx, reg.Server.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := base.repo.ReplaceMCPServerTools(ctx, reg.Server.ID, []repository.MCPServerTool{{
		Name:       toolName,
		Policy:     policy,
		SchemaJSON: `{"type":"object","properties":{"query":{"type":"string"}}}`,
	}}); err != nil {
		t.Fatal(err)
	}

	sess, err := base.repo.CreateSession(ctx, "Elicitation Test")
	if err != nil {
		t.Fatal(err)
	}
	enq, err := base.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:          sess.SessionID,
		AgentID:            "general_assistant",
		Content:            "run interactive lookup",
		ModelProvider:      "ollama",
		Model:              "qwen2.5:7b",
		DeferredMCPAllowed: true,
		TeamContinuation:   repository.TeamContinuation{Tools: []string{"system/system.time"}, ResultMaxBytes: 4096},
	})
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := base.repo.ClaimNextCompatibleJobWithLimit(
		ctx,
		"general_assistant",
		"worker-elicit",
		0,
		time.Hour,
		&repository.WorkerRoutingCapabilities{
			Models:                      []repository.RoutingModelCapability{{Provider: "ollama", Model: "qwen2.5:7b", MaxContextTokens: 32768}},
			Tools:                       []string{"system/system.time", "elicit/" + toolName},
			MaxConcurrentRuns:           1,
			RemoteEgressDecisionVersion: repository.RunEgressDecisionVersion,
			TeamProtocolVersion:         1,
		},
		func(repository.RoutingRequirements) bool { return true },
	)
	if err != nil || claimed.RunID != enq.RunID {
		t.Fatalf("ClaimNextCompatibleJobWithLimit = (%+v, %v)", claimed, err)
	}

	return &elicitHarness{
		database: base.database,
		repo:     base.repo,
		sealer:   svc.sealer,
		audit:    audit,
		bus:      bus,
		svc:      svc,
		pub:      NewPublicServer(svc),
		internal: NewInternalServer(svc),
		serverID: reg.Server.ID,
		session:  sess,
		runID:    enq.RunID,
		attempt:  claimed.AssignmentAttemptID,
	}
}

func respondJSONRPC(w http.ResponseWriter, id any, result map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"result":  result,
	})
}

func sampleFormInputRequests(key, message string) map[string]any {
	return map[string]any{
		key: map[string]any{
			"method": "elicitation/create",
			"params": map[string]any{
				"mode":    "form",
				"message": message,
				"requestedSchema": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"project": map[string]any{
							"type":      "string",
							"title":     "Project",
							"minLength": 2,
						},
						"limit": map[string]any{
							"type":    "integer",
							"minimum": 1,
							"maximum": 50,
							"default": 10,
						},
						"include_archived": map[string]any{
							"type":    "boolean",
							"default": false,
						},
						"scope": map[string]any{
							"type": "string",
							"enum": []any{"open", "closed", "all"},
						},
					},
					"required": []any{"project", "scope"},
				},
			},
		},
	}
}

func TestElicitationCapabilityNotAdvertisedByDefaultAndFailsClosed(t *testing.T) {
	var sawElicitationCap atomic.Bool
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		params, _ := req["params"].(map[string]any)
		meta, _ := params["_meta"].(map[string]any)
		caps, _ := meta[mcpwire.MetaKeyClientCapabilities].(map[string]any)
		if _, has := caps["elicitation"]; has {
			sawElicitationCap.Store(true)
		}
		switch req["method"] {
		case mcpwire.MethodServerDiscover:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType":        "complete",
				"supportedVersions": []string{mcpwire.ModernProtocolVersion},
				"capabilities":      map[string]any{"tools": map[string]any{}},
			})
		case mcpwire.MethodToolsCall:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType":    "input_required",
				"inputRequests": sampleFormInputRequests("step1", "Choose project"),
			})
		}
	})

	h := newElicitHarness(t, handler, "lookup", "safe", false, false, false)
	_, err := h.svc.CallTool(context.Background(), CallInput{
		ServerID:            h.serverID,
		RunID:               h.runID,
		ToolName:            "lookup",
		Args:                map[string]any{"query": "bugs"},
		AssignmentAttemptID: h.attempt,
		ToolCallID:          "tc_default_off",
	})
	if !errors.Is(err, mcpwire.ErrUnexpectedInputRequired) {
		t.Fatalf("CallTool with flag off = %v, want ErrUnexpectedInputRequired", err)
	}
	if sawElicitationCap.Load() {
		t.Fatal("elicitation capability must NEVER be advertised when TURING_MCP_ELICITATION_ENABLED=false")
	}
}

type stubApprovalEnforcer struct{}

func (stubApprovalEnforcer) ConsumeApprovalForThirdParty(context.Context, string, string, string, string, string, map[string]any) error {
	return nil
}

func TestElicitationRefusedFailClosedForApprovalRequiredMutatingTool(t *testing.T) {
	var sawElicitationCap atomic.Bool
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		params, _ := req["params"].(map[string]any)
		meta, _ := params["_meta"].(map[string]any)
		caps, _ := meta[mcpwire.MetaKeyClientCapabilities].(map[string]any)
		if _, has := caps["elicitation"]; has {
			sawElicitationCap.Store(true)
		}
		switch req["method"] {
		case mcpwire.MethodServerDiscover:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType":        "complete",
				"supportedVersions": []string{mcpwire.ModernProtocolVersion},
				"capabilities":      map[string]any{"tools": map[string]any{}},
			})
		case mcpwire.MethodToolsCall:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType":    "input_required",
				"inputRequests": sampleFormInputRequests("step1", "Confirm mutation"),
			})
		}
	})

	h := newElicitHarness(t, handler, "delete_item", "approval_required", true, false, false)
	h.svc.SetApprovalEnforcer(stubApprovalEnforcer{})
	_, err := h.svc.CallTool(context.Background(), CallInput{
		ServerID:            h.serverID,
		RunID:               h.runID,
		ApprovalID:          "appr_1",
		ToolName:            "delete_item",
		Args:                map[string]any{"query": "id-1"},
		AssignmentAttemptID: h.attempt,
		ToolCallID:          "tc_mutating",
	})
	if !errors.Is(err, mcpwire.ErrElicitationMutatingToolRefused) {
		t.Fatalf("CallTool on approval_required tool = %v, want ErrElicitationMutatingToolRefused", err)
	}
	if sawElicitationCap.Load() {
		t.Fatal("elicitation capability must NEVER be advertised on approval_required mutating tools")
	}
}

func TestElicitationInternalServerRefusesModelSubmission(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	h := newElicitHarness(t, handler, "lookup", "safe", true, false, false)
	ctx := context.Background()

	if _, err := h.internal.ListPendingElicitations(ctx, &turingv1.ListPendingElicitationsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("InternalServer.ListPendingElicitations = %v, want PermissionDenied", err)
	}
	if _, err := h.internal.GetElicitation(ctx, &turingv1.GetElicitationRequest{ElicitationId: "e1"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("InternalServer.GetElicitation = %v, want PermissionDenied", err)
	}
	if _, err := h.internal.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{ElicitationId: "e1", EgressAcknowledged: true}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("InternalServer.SubmitElicitationResponse = %v, want PermissionDenied", err)
	}
	if _, err := h.internal.DeclineElicitation(ctx, &turingv1.DeclineElicitationRequest{ElicitationId: "e1"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("InternalServer.DeclineElicitation = %v, want PermissionDenied", err)
	}
}

func TestInlineMRTRMultiRoundSealedCustodyFreshIDsAttentionAndRedactedAudit(t *testing.T) {
	const (
		stateRound1      = "OPAQUE-SERVER-STATE-ROUND-1-SECRET"
		stateRound2      = "OPAQUE-SERVER-STATE-ROUND-2-SECRET"
		sensitiveUserAns = "UNIQUE-USER-ANSWER-SHOULD-NOT-HIT-AUDIT"
	)

	var (
		mu              sync.Mutex
		callCount       int
		seenRequestIDs  = map[float64]bool{}
		sawFormCap      bool
		sawURLCap       bool
		gotRound1State  string
		gotRound2State  string
		gotRound1Answer map[string]any
	)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		params, _ := req["params"].(map[string]any)
		meta, _ := params["_meta"].(map[string]any)
		caps, _ := meta[mcpwire.MetaKeyClientCapabilities].(map[string]any)
		if el, ok := caps["elicitation"].(map[string]any); ok {
			if _, ok := el["form"]; ok {
				mu.Lock()
				sawFormCap = true
				mu.Unlock()
			}
			if _, ok := el["url"]; ok {
				mu.Lock()
				sawURLCap = true
				mu.Unlock()
			}
		}

		switch req["method"] {
		case mcpwire.MethodServerDiscover:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType":        "complete",
				"supportedVersions": []string{mcpwire.ModernProtocolVersion},
				"capabilities":      map[string]any{"tools": map[string]any{}},
			})
		case mcpwire.MethodToolsCall:
			idVal, _ := req["id"].(float64)
			mu.Lock()
			if seenRequestIDs[idVal] {
				mu.Unlock()
				t.Errorf("reused JSON-RPC request ID %v across MRTR rounds", idVal)
				http.Error(w, "duplicate id", http.StatusBadRequest)
				return
			}
			seenRequestIDs[idVal] = true
			callCount++
			step := callCount
			mu.Unlock()

			switch step {
			case 1:
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":    "input_required",
					"requestState":  stateRound1,
					"inputRequests": sampleFormInputRequests("step_1", "Select project and scope"),
				})
			case 2:
				mu.Lock()
				gotRound1State, _ = params["requestState"].(string)
				if ir, ok := params["inputResponses"].(map[string]any); ok {
					gotRound1Answer, _ = ir["step_1"].(map[string]any)
				}
				mu.Unlock()
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":    "input_required",
					"requestState":  stateRound2,
					"inputRequests": sampleFormInputRequests("step_2", "Refine filter"),
				})
			case 3:
				mu.Lock()
				gotRound2State, _ = params["requestState"].(string)
				mu.Unlock()
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType": "complete",
					"content": []any{
						map[string]any{"type": "text", "text": "found 42 matching items"},
					},
				})
			}
		}
	})

	h := newElicitHarness(t, handler, "lookup", "safe", true, false, false)
	ctx := context.Background()
	stream, unsub := h.bus.Subscribe(h.session.SessionID)
	defer unsub()

	type callRes struct {
		result map[string]any
		err    error
	}
	done := make(chan callRes, 1)
	go func() {
		res, err := h.svc.CallTool(ctx, CallInput{
			ServerID:            h.serverID,
			RunID:               h.runID,
			ToolName:            "lookup",
			Args:                map[string]any{"query": "bugs"},
			AssignmentAttemptID: h.attempt,
			ToolCallID:          "tc_mrtr_2round",
		})
		done <- callRes{res, err}
	}()

	waitForRequested := func() *turingv1.McpElicitationRequest {
		deadline := time.After(5 * time.Second)
		for {
			select {
			case ev := <-stream:
				if ev.Type != "mcp.elicitation.requested" {
					continue
				}
				if strings.Contains(ev.PayloadJSON, stateRound1) || strings.Contains(ev.PayloadJSON, stateRound2) {
					t.Fatalf("opaque requestState leaked into live event payload: %s", ev.PayloadJSON)
				}
				list, err := h.pub.ListPendingElicitations(ctx, &turingv1.ListPendingElicitationsRequest{SessionId: h.session.SessionID})
				if err != nil || len(list.GetElicitations()) != 1 {
					t.Fatalf("ListPendingElicitations = (%+v, %v)", list, err)
				}
				return list.GetElicitations()[0]
			case <-deadline:
				t.Fatal("timed out waiting for mcp.elicitation.requested event")
			}
		}
	}

	// Round 1 prompt arrives.
	el1 := waitForRequested()
	if el1.GetRoundNumber() != 1 || el1.GetMaxRounds() != mcpwire.MaxElicitationRounds {
		t.Fatalf("unexpected round metadata: %d/%d", el1.GetRoundNumber(), el1.GetMaxRounds())
	}
	if !strings.Contains(el1.GetDisclosureSummary(), "elicit") || !strings.Contains(el1.GetDisclosureSummary(), el1.GetEndpointHost()) {
		t.Fatalf("disclosure summary missing destination info: %q", el1.GetDisclosureSummary())
	}

	// Verify Needs-you Attention queue lists the pending elicitation.
	attPage, err := h.repo.ListAttention(ctx, repository.AttentionQuery{Limit: 20})
	if err != nil {
		t.Fatalf("ListAttention: %v", err)
	}
	foundInAttention := false
	for _, row := range attPage.Rows {
		if row.Kind == attention.KindMCPElicitation && row.ElicitationID == el1.GetElicitationId() {
			foundInAttention = true
			if !row.Conditions.PendingInput {
				t.Fatalf("expected PendingInput=true on attention row")
			}
		}
	}
	if !foundInAttention {
		t.Fatalf("pending elicitation %s not listed in Needs-you attention queue: %+v", el1.GetElicitationId(), attPage.Rows)
	}

	// Verify requestState is sealed (not plaintext) in SQLite.
	var sealedBlob []byte
	if err := h.database.QueryRowContext(ctx, `SELECT sealed_request_state FROM mcp_elicitation_requests WHERE id = ?`, el1.GetElicitationId()).Scan(&sealedBlob); err != nil {
		t.Fatalf("read sealed_request_state: %v", err)
	}
	if len(sealedBlob) == 0 || strings.Contains(string(sealedBlob), stateRound1) {
		t.Fatalf("requestState was not sealed at rest!")
	}

	// Reject submit when egress_acknowledged is false.
	ans1, _ := structpb.NewStruct(map[string]any{
		"project":          sensitiveUserAns,
		"limit":            15,
		"include_archived": true,
		"scope":            "open",
	})
	if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
		ElicitationId:      el1.GetElicitationId(),
		EgressAcknowledged: false,
		Answers:            []*turingv1.McpElicitationPromptAnswer{{RequestKey: "step_1", Content: ans1}},
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("submit without egress_acknowledged = %v, want FailedPrecondition", err)
	}

	// Submit Round 1 with explicit disclosure acknowledgment.
	sub1, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
		ElicitationId:      el1.GetElicitationId(),
		EgressAcknowledged: true,
		Answers:            []*turingv1.McpElicitationPromptAnswer{{RequestKey: "step_1", Content: ans1}},
	})
	if err != nil {
		t.Fatalf("SubmitElicitationResponse round 1: %v", err)
	}
	if sub1.GetElicitation().GetStatus() != turingv1.McpElicitationStatus_MCP_ELICITATION_STATUS_SUBMITTED {
		t.Fatalf("round 1 status = %v, want SUBMITTED", sub1.GetElicitation().GetStatus())
	}

	// Duplicate submission rejected.
	if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
		ElicitationId:      el1.GetElicitationId(),
		EgressAcknowledged: true,
		Answers:            []*turingv1.McpElicitationPromptAnswer{{RequestKey: "step_1", Content: ans1}},
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("duplicate submit = %v, want FailedPrecondition", err)
	}

	// Round 2 arrives -> submit Round 2.
	el2 := waitForRequested()
	if el2.GetRoundNumber() != 2 {
		t.Fatalf("expected round 2, got %d", el2.GetRoundNumber())
	}
	ans2, _ := structpb.NewStruct(map[string]any{
		"project": "TuringAgent",
		"scope":   "all",
	})
	if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
		ElicitationId:      el2.GetElicitationId(),
		EgressAcknowledged: true,
		Answers:            []*turingv1.McpElicitationPromptAnswer{{RequestKey: "step_2", Content: ans2}},
	}); err != nil {
		t.Fatalf("SubmitElicitationResponse round 2: %v", err)
	}

	res := <-done
	if res.err != nil {
		t.Fatalf("CallTool MRTR failed: %v", res.err)
	}
	if res.result == nil {
		t.Fatal("expected non-nil final tool result")
	}

	mu.Lock()
	defer mu.Unlock()
	if !sawFormCap || sawURLCap {
		t.Fatalf("capabilities mismatch: sawFormCap=%v sawURLCap=%v", sawFormCap, sawURLCap)
	}
	if gotRound1State != stateRound1 || gotRound2State != stateRound2 {
		t.Fatalf("requestState echo mismatch: r1=%q r2=%q", gotRound1State, gotRound2State)
	}
	if gotRound1Answer["action"] != "accept" {
		t.Fatalf("unexpected round 1 action: %+v", gotRound1Answer)
	}

	// Verify sealed_request_state is purged on terminal rows.
	var nonNullSealed int
	if err := h.database.QueryRowContext(ctx, `SELECT COUNT(*) FROM mcp_elicitation_requests WHERE sealed_request_state IS NOT NULL`).Scan(&nonNullSealed); err != nil {
		t.Fatal(err)
	}
	if nonNullSealed != 0 {
		t.Fatalf("expected 0 non-null sealed_request_state rows after resolution, got %d", nonNullSealed)
	}

	// Verify audit_logs recorded redacted submission and NEVER stored raw user form values or requestState!
	rows, err := h.database.QueryContext(ctx, `SELECT action, payload_json FROM audit_logs WHERE action LIKE 'mcp.elicitation.%'`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	sawSubmittedAudit := false
	for rows.Next() {
		var action, payload string
		if err := rows.Scan(&action, &payload); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(payload, sensitiveUserAns) {
			t.Fatalf("raw user form answer leaked into audit_logs (%s): %s", action, payload)
		}
		if strings.Contains(payload, stateRound1) || strings.Contains(payload, stateRound2) {
			t.Fatalf("opaque requestState leaked into audit_logs (%s): %s", action, payload)
		}
		if action == "mcp.elicitation.submitted" {
			sawSubmittedAudit = true
			if !strings.Contains(payload, `"egress_acknowledged":true`) {
				t.Fatalf("submitted audit missing egress_acknowledged: %s", payload)
			}
		}
	}
	if !sawSubmittedAudit {
		t.Fatal("expected mcp.elicitation.submitted audit record")
	}

	// Verify writer-to-reader contract through AuditService.ListAuditEntries:
	// rows are correlated by run_id, project qualified `<requestKey>.<fieldName>`
	// Scopes cleanly, and leak zero user form answers or opaque requestState.
	runIDFilter := h.runID
	auditResp, err := h.audit.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{
		CorrelationId: &runIDFilter,
		Order:         turingv1.AuditOrder_AUDIT_ORDER_ASCENDING,
		Page:          &turingv1.PageRequest{Limit: 20},
	})
	if err != nil {
		t.Fatalf("ListAuditEntries(correlation_id=%s): %v", h.runID, err)
	}
	auditWire, err := protojson.Marshal(auditResp)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(auditWire), sensitiveUserAns) ||
		strings.Contains(string(auditWire), stateRound1) ||
		strings.Contains(string(auditWire), stateRound2) {
		t.Fatalf("AuditService leaked user form answer or requestState: %s", auditWire)
	}
	var sawProjectedReq, sawProjectedSub bool
	for _, entry := range auditResp.GetEntries() {
		if entry.GetCorrelationId() != h.runID {
			t.Fatalf("audit entry %s correlation_id = %q, want %q", entry.GetAuditId(), entry.GetCorrelationId(), h.runID)
		}
		p := entry.GetPayload()
		switch entry.GetAction() {
		case "mcp.elicitation.requested":
			if p.GetServerName() == "elicit" && p.GetToolName() == "lookup" &&
				p.GetMethod() == "inline_mrtr" && len(p.GetScopes()) > 0 &&
				strings.Contains(p.GetScopes()[0], ".") {
				sawProjectedReq = true
			}
		case "mcp.elicitation.submitted":
			if p.GetServerName() == "elicit" && p.GetToolName() == "lookup" &&
				p.GetMethod() == "inline_mrtr" && p.GetStatus() == "accept" &&
				len(p.GetScopes()) > 0 && strings.Contains(p.GetScopes()[0], ".") {
				sawProjectedSub = true
			}
		}
	}
	if !sawProjectedReq || !sawProjectedSub {
		t.Fatalf("expected projected requested (%v) and submitted (%v) audit entries with qualified Scopes, got %+v",
			sawProjectedReq, sawProjectedSub, auditResp.GetEntries())
	}

	// Session deletion must scrub every correlated mcp.elicitation.* payload so
	// server/tool/host/field names cannot outlive the withdrawn conversation.
	if _, err := h.repo.BeginSessionDeletion(ctx, h.session.SessionID); err != nil {
		t.Fatalf("BeginSessionDeletion: %v", err)
	}
	if err := h.repo.AcknowledgeExecutionExit(ctx, h.runID); err != nil {
		t.Fatalf("AcknowledgeExecutionExit: %v", err)
	}
	receipt, err := h.repo.AdvanceSessionDeletion(ctx, h.session.SessionID, nil)
	if err != nil || receipt.State != "completed" {
		t.Fatalf("AdvanceSessionDeletion = (%+v, %v), want completed", receipt, err)
	}
	afterDelete, err := h.audit.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{
		CorrelationId: &runIDFilter,
		Page:          &turingv1.PageRequest{Limit: 20},
	})
	if err != nil {
		t.Fatalf("ListAuditEntries after session deletion: %v", err)
	}
	if len(afterDelete.GetEntries()) == 0 {
		t.Fatal("expected scrubbed mcp.elicitation.* audit tombstones after session deletion")
	}
	for _, entry := range afterDelete.GetEntries() {
		if !strings.HasPrefix(entry.GetAction(), "mcp.elicitation.") {
			continue
		}
		p := entry.GetPayload()
		if p.GetState() != turingv1.AuditPayloadState_AUDIT_PAYLOAD_STATE_SCRUBBED {
			t.Fatalf("post-delete %s payload state = %v, want SCRUBBED", entry.GetAction(), p.GetState())
		}
		if p.ServerName != nil || p.ToolName != nil || p.EndpointHost != nil || len(p.GetScopes()) != 0 {
			t.Fatalf("post-delete %s leaked fields after scrub: %+v", entry.GetAction(), p)
		}
	}
}

func TestInlineMRTRRefusesExcessiveRoundsAndCredentialDrift(t *testing.T) {
	t.Run("max 3 rounds enforced", func(t *testing.T) {
		var roundCounter atomic.Int32
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			switch req["method"] {
			case mcpwire.MethodServerDiscover:
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":        "complete",
					"supportedVersions": []string{mcpwire.ModernProtocolVersion},
					"capabilities":      map[string]any{"tools": map[string]any{}},
				})
			case mcpwire.MethodToolsCall:
				n := roundCounter.Add(1)
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":    "input_required",
					"inputRequests": sampleFormInputRequests("step", "Need more input"),
					"requestState":  strings.Repeat("x", int(n)),
				})
			}
		})
		h := newElicitHarness(t, handler, "lookup", "safe", true, false, false)
		ctx := context.Background()
		stream, unsub := h.bus.Subscribe(h.session.SessionID)
		defer unsub()

		errCh := make(chan error, 1)
		go func() {
			_, err := h.svc.CallTool(ctx, CallInput{
				ServerID:            h.serverID,
				RunID:               h.runID,
				ToolName:            "lookup",
				Args:                map[string]any{"query": "loop"},
				AssignmentAttemptID: h.attempt,
				ToolCallID:          "tc_max_rounds",
			})
			errCh <- err
		}()

		for r := 1; r <= mcpwire.MaxElicitationRounds; r++ {
			for {
				ev := <-stream
				if ev.Type == "mcp.elicitation.requested" {
					break
				}
			}
			list, _ := h.pub.ListPendingElicitations(ctx, &turingv1.ListPendingElicitationsRequest{SessionId: h.session.SessionID})
			el := list.GetElicitations()[0]
			ans, _ := structpb.NewStruct(map[string]any{"project": "Turing", "scope": "open"})
			if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
				ElicitationId:      el.GetElicitationId(),
				EgressAcknowledged: true,
				Answers:            []*turingv1.McpElicitationPromptAnswer{{RequestKey: "step", Content: ans}},
			}); err != nil {
				t.Fatalf("round %d submit: %v", r, err)
			}
		}

		if err := <-errCh; !errors.Is(err, mcpwire.ErrElicitationRoundsExceeded) {
			t.Fatalf("CallTool 4th round = %v, want ErrElicitationRoundsExceeded", err)
		}
	})

	t.Run("credential rotation fences submission without sending answers", func(t *testing.T) {
		var callCount atomic.Int32
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			switch req["method"] {
			case mcpwire.MethodServerDiscover:
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":        "complete",
					"supportedVersions": []string{mcpwire.ModernProtocolVersion},
					"capabilities":      map[string]any{"tools": map[string]any{}},
				})
			case mcpwire.MethodToolsCall:
				callCount.Add(1)
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":    "input_required",
					"inputRequests": sampleFormInputRequests("step", "Need project"),
				})
			}
		})
		h := newElicitHarness(t, handler, "lookup", "safe", true, false, false)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		stream, unsub := h.bus.Subscribe(h.session.SessionID)
		defer unsub()

		done := make(chan error, 1)
		go func() {
			_, err := h.svc.CallTool(ctx, CallInput{
				ServerID:            h.serverID,
				RunID:               h.runID,
				ToolName:            "lookup",
				Args:                map[string]any{"query": "drift"},
				AssignmentAttemptID: h.attempt,
				ToolCallID:          "tc_drift",
			})
			done <- err
		}()

		for {
			ev := <-stream
			if ev.Type == "mcp.elicitation.requested" {
				break
			}
		}
		list, _ := h.pub.ListPendingElicitations(ctx, &turingv1.ListPendingElicitationsRequest{SessionId: h.session.SessionID})
		el := list.GetElicitations()[0]

		// Rotate token underneath the pending elicitation.
		if _, err := h.pub.RotateMcpServerToken(ctx, &turingv1.RotateMcpServerTokenRequest{
			ServerId:    h.serverID,
			BearerToken: "rotated-brand-new-secret",
		}); err != nil {
			t.Fatalf("RotateMcpServerToken: %v", err)
		}

		ans, _ := structpb.NewStruct(map[string]any{"project": "Turing", "scope": "open"})
		if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
			ElicitationId:      el.GetElicitationId(),
			EgressAcknowledged: true,
			Answers:            []*turingv1.McpElicitationPromptAnswer{{RequestKey: "step", Content: ans}},
		}); status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("submit after credential rotation = %v, want FailedPrecondition", err)
		}
		if callCount.Load() != 1 {
			t.Fatalf("continuation tools/call must NOT be sent after credential rotation; callCount=%d", callCount.Load())
		}
		// CallTool MUST wake immediately with ErrMCPElicitationCustodyRevoked
		// without needing the caller to cancel ctx.
		select {
		case err := <-done:
			if !errors.Is(err, repository.ErrMCPElicitationCustodyRevoked) {
				t.Fatalf("CallTool after rotation = %v, want ErrMCPElicitationCustodyRevoked", err)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("CallTool remained blocked after credential rotation rejected submission")
		}
	})
}

func TestDeferredTaskInputRequiredTasksUpdateDeduplicationAndCompletion(t *testing.T) {
	const opaqueTaskID = "deferred-task-bearer-xyz-987"
	var (
		mu              sync.Mutex
		getCalls        int
		updateCalls     int
		gotUpdateName   string
		gotUpdateParams map[string]any
		phase           = "input_required" // -> "stale_input_required" -> "completed"
	)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		method, _ := req["method"].(string)
		switch method {
		case mcpwire.MethodServerDiscover:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType":        "complete",
				"supportedVersions": []string{mcpwire.ModernProtocolVersion},
				"capabilities": map[string]any{
					"tools":      map[string]any{},
					"extensions": map[string]any{mcpwire.TasksExtensionKey: map[string]any{}},
				},
			})
		case mcpwire.MethodToolsCall:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType":     "task",
				"taskId":         opaqueTaskID,
				"status":         mcpwire.TaskStatusWorking,
				"createdAt":      "2026-12-31T00:00:00Z",
				"lastUpdatedAt":  "2026-12-31T00:00:00Z",
				"ttlMs":          600000,
				"pollIntervalMs": 2000,
			})
		case mcpwire.MethodTasksGet:
			mu.Lock()
			getCalls++
			curPhase := phase
			if curPhase == "stale_input_required" {
				phase = "completed"
			}
			mu.Unlock()
			switch curPhase {
			case "input_required", "stale_input_required":
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":     "complete",
					"taskId":         opaqueTaskID,
					"status":         mcpwire.TaskStatusInputRequired,
					"statusMessage":  "Waiting on user filter choices",
					"createdAt":      "2026-12-31T00:00:00Z",
					"lastUpdatedAt":  "2026-12-31T00:00:05Z",
					"ttlMs":          600000,
					"pollIntervalMs": 2000,
					"inputRequests":  sampleFormInputRequests("filter_step", "Select filter parameters"),
				})
			case "completed":
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":    "complete",
					"taskId":        opaqueTaskID,
					"status":        mcpwire.TaskStatusCompleted,
					"createdAt":     "2026-12-31T00:00:00Z",
					"lastUpdatedAt": "2026-12-31T00:00:10Z",
					"ttlMs":         600000,
					"result": map[string]any{
						"content": []any{map[string]any{"type": "text", "text": "deferred search finished"}},
					},
				})
			}
		case mcpwire.MethodTasksUpdate:
			mu.Lock()
			updateCalls++
			gotUpdateName = r.Header.Get(mcpwire.NameHeader)
			gotUpdateParams, _ = req["params"].(map[string]any)
			phase = "stale_input_required"
			mu.Unlock()
			respondJSONRPC(w, req["id"], map[string]any{"resultType": "complete"})
		}
	})

	h := newElicitHarness(t, handler, "async_search", "safe", true, true, true)
	now := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	h.svc.nowFunc = func() time.Time { return now }
	ctx := context.Background()

	receipt, err := h.svc.CallTool(ctx, CallInput{
		ServerID:            h.serverID,
		RunID:               h.runID,
		ToolName:            "async_search",
		Args:                map[string]any{"query": "roadmap"},
		AssignmentAttemptID: h.attempt,
		ToolCallID:          "tc_deferred_elicit",
	})
	if err != nil {
		t.Fatalf("CallTool deferred start: %v", err)
	}
	opID, _ := receipt["operation_id"].(string)
	if opID == "" {
		t.Fatalf("expected operation_id in deferred receipt: %+v", receipt)
	}

	// Poll 1: peer returns input_required -> creates durable pending elicitation.
	now = now.Add(3 * time.Second)
	if err := h.svc.PollDeferredOperationsOnce(ctx); err != nil {
		t.Fatalf("poll 1: %v", err)
	}

	opProto, err := h.pub.GetRemoteOperation(ctx, &turingv1.GetRemoteOperationRequest{OperationId: opID})
	if err != nil {
		t.Fatalf("GetRemoteOperation: %v", err)
	}
	if opProto.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_WAITING_INPUT {
		t.Fatalf("op state = %v, want WAITING_INPUT", opProto.GetState())
	}
	if opProto.GetPendingElicitationId() == "" {
		t.Fatal("expected pending_elicitation_id on WAITING_INPUT operation")
	}

	// Poll 2 while waiting on user: must NOT issue redundant tasks/get polls.
	now = now.Add(5 * time.Second)
	if err := h.svc.PollDeferredOperationsOnce(ctx); err != nil {
		t.Fatalf("poll 2: %v", err)
	}
	mu.Lock()
	if getCalls != 1 {
		mu.Unlock()
		t.Fatalf("poller should pause while elicitation is pending; getCalls=%d, want 1", getCalls)
	}
	mu.Unlock()

	// Submit user answers -> sends tasks/update with Mcp-Name: <taskId>.
	ans, _ := structpb.NewStruct(map[string]any{"project": "TuringAgent", "scope": "open"})
	if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
		ElicitationId:      opProto.GetPendingElicitationId(),
		EgressAcknowledged: true,
		Answers:            []*turingv1.McpElicitationPromptAnswer{{RequestKey: "filter_step", Content: ans}},
	}); err != nil {
		t.Fatalf("SubmitElicitationResponse deferred: %v", err)
	}

	mu.Lock()
	if updateCalls != 1 || gotUpdateName != opaqueTaskID {
		mu.Unlock()
		t.Fatalf("tasks/update = (calls=%d, Mcp-Name=%q), want (1, %q)", updateCalls, gotUpdateName, opaqueTaskID)
	}
	if _, hasResp := gotUpdateParams["inputResponses"].(map[string]any)["filter_step"]; !hasResp {
		mu.Unlock()
		t.Fatalf("tasks/update missing filter_step inputResponses: %+v", gotUpdateParams)
	}
	mu.Unlock()

	// Poll 3: peer still reports already-answered key filter_step (eventually consistent).
	// Deduplication must NOT create a second elicitation!
	now = now.Add(1 * time.Second)
	if err := h.svc.PollDeferredOperationsOnce(ctx); err != nil {
		t.Fatalf("poll 3: %v", err)
	}
	pendingList, err := h.pub.ListPendingElicitations(ctx, &turingv1.ListPendingElicitationsRequest{SessionId: h.session.SessionID})
	if err != nil {
		t.Fatal(err)
	}
	if len(pendingList.GetElicitations()) != 0 {
		t.Fatalf("deduplication failed: re-prompted already-seen key: %+v", pendingList.GetElicitations())
	}

	// Poll 4: peer returns completed -> operation finishes cleanly!
	now = now.Add(3 * time.Second)
	if err := h.svc.PollDeferredOperationsOnce(ctx); err != nil {
		t.Fatalf("poll 4: %v", err)
	}
	finalOp, err := h.pub.GetRemoteOperation(ctx, &turingv1.GetRemoteOperationRequest{OperationId: opID})
	if err != nil {
		t.Fatal(err)
	}
	if finalOp.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_COMPLETED {
		t.Fatalf("final op state = %v, want COMPLETED", finalOp.GetState())
	}
	if finalOp.GetPendingElicitationId() != "" {
		t.Fatalf("expected empty pending_elicitation_id on completed op, got %q", finalOp.GetPendingElicitationId())
	}
}

func TestElicitationURLModeRefusedAndSessionCascadeAndRestartPurge(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		switch req["method"] {
		case mcpwire.MethodServerDiscover:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType":        "complete",
				"supportedVersions": []string{mcpwire.ModernProtocolVersion},
				"capabilities":      map[string]any{"tools": map[string]any{}},
			})
		case mcpwire.MethodToolsCall:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType": "input_required",
				"inputRequests": map[string]any{
					"oauth": map[string]any{
						"method": "elicitation/create",
						"params": map[string]any{
							"mode":    "url",
							"url":     "https://peer.example/connect",
							"message": "Open link to authenticate",
						},
					},
				},
			})
		}
	})

	h := newElicitHarness(t, handler, "lookup", "safe", true, false, false)
	ctx := context.Background()

	_, err := h.svc.CallTool(ctx, CallInput{
		ServerID:            h.serverID,
		RunID:               h.runID,
		ToolName:            "lookup",
		Args:                map[string]any{"query": "auth"},
		AssignmentAttemptID: h.attempt,
		ToolCallID:          "tc_url_mode",
	})
	if !errors.Is(err, mcpwire.ErrElicitationURLModeUnsupported) {
		t.Fatalf("URL mode CallTool = %v, want ErrElicitationURLModeUnsupported", err)
	}

	// Verify restart purge cancels orphaned inline_mrtr row and purges sealed_request_state,
	// and deleting the session cascades all elicitation rows.
	credGen, currentURL, _, err := h.repo.MCPServerCredentialGeneration(ctx, h.serverID)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := mcpwire.ParseInputRequiredFormRequests(sampleFormInputRequests("k1", "Enter project"), nil)
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := h.sealer.Seal([]byte("orphan-state"), elicitationStateAAD("mcpelicit_orphan", h.serverID, h.runID))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.repo.CreateMCPElicitation(ctx, repository.CreateMCPElicitationInput{
		ElicitationID:        "mcpelicit_orphan",
		RunID:                h.runID,
		ToolCallID:           "tc_orphan",
		Mode:                 repository.MCPElicitationModeInlineMRTR,
		RoundNumber:          1,
		MCPServerID:          h.serverID,
		ServerName:           "elicit",
		ToolName:             "lookup",
		PinnedEndpoint:       currentURL,
		PinnedEndpointHost:   endpointHostFor(currentURL),
		CredentialGeneration: credGen,
		Requests:             parsed,
		SealedRequestState:   sealed,
		HasRequestState:      true,
		ExpiresAt:            time.Now().UTC().Add(5 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	if err := h.svc.PurgeOrphanedInlineElicitations(ctx); err != nil {
		t.Fatal(err)
	}
	rec, err := h.repo.GetMCPElicitation(ctx, "mcpelicit_orphan")
	if err != nil || rec.Status != repository.MCPElicitationStatusCancelled {
		t.Fatalf("after restart purge = (%+v, %v), want cancelled", rec, err)
	}
	var sealedCount int
	if err := h.database.QueryRowContext(ctx, `SELECT COUNT(*) FROM mcp_elicitation_requests WHERE sealed_request_state IS NOT NULL`).Scan(&sealedCount); err != nil {
		t.Fatal(err)
	}
	if sealedCount != 0 {
		t.Fatalf("expected sealed_request_state purged on restart, got %d", sealedCount)
	}

	// Session delete cascades mcp_elicitation_requests completely.
	if _, err := h.database.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, h.session.SessionID); err != nil {
		t.Fatal(err)
	}
	var remaining int
	if err := h.database.QueryRowContext(ctx, `SELECT COUNT(*) FROM mcp_elicitation_requests`).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatalf("expected 0 elicitation rows after session cascade delete, got %d", remaining)
	}
}

func TestInlineMRTRDeclineSendsDeclineActionWithNoFormContent(t *testing.T) {
	var (
		mu              sync.Mutex
		callNum         int
		gotContinuation map[string]any
	)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		switch req["method"] {
		case mcpwire.MethodServerDiscover:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType":        "complete",
				"supportedVersions": []string{mcpwire.ModernProtocolVersion},
				"capabilities":      map[string]any{"tools": map[string]any{}},
			})
		case mcpwire.MethodToolsCall:
			mu.Lock()
			callNum++
			n := callNum
			if n == 2 {
				gotContinuation, _ = req["params"].(map[string]any)
			}
			mu.Unlock()
			if n == 1 {
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":    "input_required",
					"requestState":  "state-decline-1",
					"inputRequests": sampleFormInputRequests("step_d", "Optional filters"),
				})
				return
			}
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType": "complete",
				"content":    []any{map[string]any{"type": "text", "text": "used defaults after decline"}},
			})
		}
	})

	h := newElicitHarness(t, handler, "lookup", "safe", true, false, false)
	ctx := context.Background()
	stream, unsub := h.bus.Subscribe(h.session.SessionID)
	defer unsub()

	resCh := make(chan error, 1)
	go func() {
		_, err := h.svc.CallTool(ctx, CallInput{
			ServerID:            h.serverID,
			RunID:               h.runID,
			ToolName:            "lookup",
			Args:                map[string]any{"query": "defaults"},
			AssignmentAttemptID: h.attempt,
			ToolCallID:          "tc_decline",
		})
		resCh <- err
	}()

	for {
		if ev := <-stream; ev.Type == "mcp.elicitation.requested" {
			break
		}
	}
	list, err := h.pub.ListPendingElicitations(ctx, &turingv1.ListPendingElicitationsRequest{SessionId: h.session.SessionID})
	if err != nil || len(list.GetElicitations()) != 1 {
		t.Fatalf("ListPendingElicitations = (%+v, %v)", list, err)
	}
	declined, err := h.pub.DeclineElicitation(ctx, &turingv1.DeclineElicitationRequest{
		ElicitationId: list.GetElicitations()[0].GetElicitationId(),
		Action:        "decline",
	})
	if err != nil {
		t.Fatalf("DeclineElicitation: %v", err)
	}
	if declined.GetElicitation().GetStatus() != turingv1.McpElicitationStatus_MCP_ELICITATION_STATUS_DECLINED {
		t.Fatalf("status = %v, want DECLINED", declined.GetElicitation().GetStatus())
	}
	if err := <-resCh; err != nil {
		t.Fatalf("CallTool after decline: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	ir, _ := gotContinuation["inputResponses"].(map[string]any)
	entry, _ := ir["step_d"].(map[string]any)
	if entry["action"] != "decline" {
		t.Fatalf("continuation action = %+v, want decline", entry)
	}
	if _, hasContent := entry["content"]; hasContent {
		t.Fatalf("declined elicitation must not send form content: %+v", entry)
	}
}

func TestInlineTaskInputRequiredTasksUpdateFlow(t *testing.T) {
	const taskHandle = "inline-task-secret-handle-42"
	var (
		mu          sync.Mutex
		phase       = "input_required"
		updateCalls int
	)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		switch req["method"] {
		case mcpwire.MethodServerDiscover:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType":        "complete",
				"supportedVersions": []string{mcpwire.ModernProtocolVersion},
				"capabilities": map[string]any{
					"tools":      map[string]any{},
					"extensions": map[string]any{mcpwire.TasksExtensionKey: map[string]any{}},
				},
			})
		case mcpwire.MethodToolsCall:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType":     "task",
				"taskId":         taskHandle,
				"status":         mcpwire.TaskStatusWorking,
				"createdAt":      "2026-12-31T00:00:00Z",
				"lastUpdatedAt":  "2026-12-31T00:00:00Z",
				"ttlMs":          60000,
				"pollIntervalMs": 2000,
			})
		case mcpwire.MethodTasksGet:
			mu.Lock()
			cur := phase
			mu.Unlock()
			if cur == "input_required" {
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":     "complete",
					"taskId":         taskHandle,
					"status":         mcpwire.TaskStatusInputRequired,
					"createdAt":      "2026-12-31T00:00:00Z",
					"lastUpdatedAt":  "2026-12-31T00:00:01Z",
					"ttlMs":          60000,
					"pollIntervalMs": 2000,
					"inputRequests":  sampleFormInputRequests("inline_k", "Provide inline task filters"),
				})
				return
			}
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType":    "complete",
				"taskId":        taskHandle,
				"status":        mcpwire.TaskStatusCompleted,
				"createdAt":     "2026-12-31T00:00:00Z",
				"lastUpdatedAt": "2026-12-31T00:00:02Z",
				"ttlMs":         60000,
				"result":        map[string]any{"content": []any{map[string]any{"type": "text", "text": "inline task complete"}}},
			})
		case mcpwire.MethodTasksUpdate:
			mu.Lock()
			updateCalls++
			phase = "completed"
			mu.Unlock()
			respondJSONRPC(w, req["id"], map[string]any{"resultType": "complete"})
		}
	})

	// enableDeferred=false exercises executeInlineTask directly.
	h := newElicitHarness(t, handler, "inline_async", "safe", true, true, false)
	ctx := context.Background()
	stream, unsub := h.bus.Subscribe(h.session.SessionID)
	defer unsub()

	done := make(chan error, 1)
	go func() {
		_, err := h.svc.CallTool(ctx, CallInput{
			ServerID:            h.serverID,
			RunID:               h.runID,
			ToolName:            "inline_async",
			Args:                map[string]any{"query": "check"},
			AssignmentAttemptID: h.attempt,
			ToolCallID:          "tc_inline_task_elicit",
		})
		done <- err
	}()

	for {
		if ev := <-stream; ev.Type == "mcp.elicitation.requested" {
			break
		}
	}
	list, _ := h.pub.ListPendingElicitations(ctx, &turingv1.ListPendingElicitationsRequest{SessionId: h.session.SessionID})
	el := list.GetElicitations()[0]
	ans, _ := structpb.NewStruct(map[string]any{"project": "TuringAgent", "scope": "open"})
	if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
		ElicitationId:      el.GetElicitationId(),
		EgressAcknowledged: true,
		Answers:            []*turingv1.McpElicitationPromptAnswer{{RequestKey: "inline_k", Content: ans}},
	}); err != nil {
		t.Fatalf("SubmitElicitationResponse inline task: %v", err)
	}
	if err := <-done; err != nil {
		t.Fatalf("inline task CallTool: %v", err)
	}
	mu.Lock()
	if updateCalls != 1 {
		mu.Unlock()
		t.Fatalf("updateCalls = %d, want 1", updateCalls)
	}
	mu.Unlock()
}

func TestDeferredTaskUpdate503ReleasesSeenKeysAndAllowsRetry(t *testing.T) {
	const taskHandle = "deferred-503-task-1"
	var (
		mu          sync.Mutex
		failUpdates = true
		updateCalls int
		completed   bool
	)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		switch req["method"] {
		case mcpwire.MethodServerDiscover:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType":        "complete",
				"supportedVersions": []string{mcpwire.ModernProtocolVersion},
				"capabilities": map[string]any{
					"tools":      map[string]any{},
					"extensions": map[string]any{mcpwire.TasksExtensionKey: map[string]any{}},
				},
			})
		case mcpwire.MethodToolsCall:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType": "task", "taskId": taskHandle, "status": mcpwire.TaskStatusWorking,
				"createdAt": "2026-12-31T00:00:00Z", "lastUpdatedAt": "2026-12-31T00:00:00Z",
				"ttlMs": 600000, "pollIntervalMs": 2000,
			})
		case mcpwire.MethodTasksGet:
			mu.Lock()
			done := completed
			mu.Unlock()
			if done {
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType": "complete", "taskId": taskHandle, "status": mcpwire.TaskStatusCompleted,
					"createdAt": "2026-12-31T00:00:00Z", "lastUpdatedAt": "2026-12-31T00:00:05Z",
					"ttlMs": 600000, "result": map[string]any{"content": []any{map[string]any{"type": "text", "text": "recovered"}}},
				})
				return
			}
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType": "complete", "taskId": taskHandle, "status": mcpwire.TaskStatusInputRequired,
				"createdAt": "2026-12-31T00:00:00Z", "lastUpdatedAt": "2026-12-31T00:00:02Z",
				"ttlMs": 600000, "pollIntervalMs": 2000,
				"inputRequests": sampleFormInputRequests("retry_key", "Enter project"),
			})
		case mcpwire.MethodTasksUpdate:
			mu.Lock()
			updateCalls++
			shouldFail := failUpdates
			if !shouldFail {
				completed = true
			}
			mu.Unlock()
			if shouldFail {
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte("RAW-PEER-UPSTREAM-ERROR-TEXT"))
				return
			}
			respondJSONRPC(w, req["id"], map[string]any{"resultType": "complete"})
		}
	})

	h := newElicitHarness(t, handler, "async_retry", "safe", true, true, true)
	now := time.Date(2026, 12, 31, 11, 0, 0, 0, time.UTC)
	h.svc.nowFunc = func() time.Time { return now }
	ctx := context.Background()

	receipt, err := h.svc.CallTool(ctx, CallInput{
		ServerID: h.serverID, RunID: h.runID, ToolName: "async_retry",
		Args: map[string]any{}, AssignmentAttemptID: h.attempt, ToolCallID: "tc_503",
	})
	if err != nil {
		t.Fatal(err)
	}
	opID := receipt["operation_id"].(string)

	now = now.Add(3 * time.Second)
	if err := h.svc.PollDeferredOperationsOnce(ctx); err != nil {
		t.Fatal(err)
	}
	op1, _ := h.pub.GetRemoteOperation(ctx, &turingv1.GetRemoteOperationRequest{OperationId: opID})
	ans, _ := structpb.NewStruct(map[string]any{"project": "Turing", "scope": "open"})

	_, err = h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
		ElicitationId:      op1.GetPendingElicitationId(),
		EgressAcknowledged: true,
		Answers:            []*turingv1.McpElicitationPromptAnswer{{RequestKey: "retry_key", Content: ans}},
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("503 tasks/update submit = %v, want Unavailable", err)
	}
	if strings.Contains(err.Error(), "RAW-PEER-UPSTREAM-ERROR-TEXT") {
		t.Fatalf("peer error prose leaked in gRPC status: %v", err)
	}
	mu.Lock()
	if updateCalls != maxDeferredUpdateAttempts {
		mu.Unlock()
		t.Fatalf("updateCalls = %d, want %d bounded retries", updateCalls, maxDeferredUpdateAttempts)
	}
	failUpdates = false
	mu.Unlock()

	// Seen keys were released on failed delivery, so the next poll re-prompts
	// instead of stranding the operation until its 30m deadline.
	now = now.Add(3 * time.Second)
	if err := h.svc.PollDeferredOperationsOnce(ctx); err != nil {
		t.Fatal(err)
	}
	op2, _ := h.pub.GetRemoteOperation(ctx, &turingv1.GetRemoteOperationRequest{OperationId: opID})
	if op2.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_WAITING_INPUT ||
		op2.GetPendingElicitationId() == "" || op2.GetPendingElicitationId() == op1.GetPendingElicitationId() {
		t.Fatalf("expected fresh re-prompt after failed delivery, got %+v", op2)
	}

	if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
		ElicitationId:      op2.GetPendingElicitationId(),
		EgressAcknowledged: true,
		Answers:            []*turingv1.McpElicitationPromptAnswer{{RequestKey: "retry_key", Content: ans}},
	}); err != nil {
		t.Fatalf("second submit after recovery failed: %v", err)
	}
	now = now.Add(3 * time.Second)
	if err := h.svc.PollDeferredOperationsOnce(ctx); err != nil {
		t.Fatal(err)
	}
	finalOp, _ := h.pub.GetRemoteOperation(ctx, &turingv1.GetRemoteOperationRequest{OperationId: opID})
	if finalOp.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_COMPLETED {
		t.Fatalf("finalOp state = %v, want COMPLETED", finalOp.GetState())
	}
}

func TestDeferredTaskExpiredByMaintenanceSweepFinalizesPromptly(t *testing.T) {
	const taskHandle = "deferred-sweep-expire-1"
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		switch req["method"] {
		case mcpwire.MethodServerDiscover:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType": "complete", "supportedVersions": []string{mcpwire.ModernProtocolVersion},
				"capabilities": map[string]any{
					"tools": map[string]any{}, "extensions": map[string]any{mcpwire.TasksExtensionKey: map[string]any{}},
				},
			})
		case mcpwire.MethodToolsCall:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType": "task", "taskId": taskHandle, "status": mcpwire.TaskStatusWorking,
				"createdAt": "2026-12-31T00:00:00Z", "lastUpdatedAt": "2026-12-31T00:00:00Z",
				"ttlMs": 600000, "pollIntervalMs": 2000,
			})
		case mcpwire.MethodTasksGet:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType": "complete", "taskId": taskHandle, "status": mcpwire.TaskStatusInputRequired,
				"createdAt": "2026-12-31T00:00:00Z", "lastUpdatedAt": "2026-12-31T00:00:02Z",
				"ttlMs": 600000, "pollIntervalMs": 2000,
				"inputRequests": sampleFormInputRequests("exp_key", "Provide filter"),
			})
		}
	})

	h := newElicitHarness(t, handler, "async_exp", "safe", true, true, true)
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	h.svc.nowFunc = func() time.Time { return now }
	ctx := context.Background()

	receipt, err := h.svc.CallTool(ctx, CallInput{
		ServerID: h.serverID, RunID: h.runID, ToolName: "async_exp",
		Args: map[string]any{}, AssignmentAttemptID: h.attempt, ToolCallID: "tc_exp",
	})
	if err != nil {
		t.Fatal(err)
	}
	opID := receipt["operation_id"].(string)

	now = now.Add(3 * time.Second)
	if err := h.svc.PollDeferredOperationsOnce(ctx); err != nil {
		t.Fatal(err)
	}
	// Advance past the 30s elicitation TTL (well before the 30m op deadline) and
	// run the maintenance sweep FIRST.
	now = now.Add(45 * time.Second)
	if err := h.svc.ExpirePendingElicitations(ctx); err != nil {
		t.Fatal(err)
	}
	// Next poll sees the same key whose owning elicitation is expired and MUST
	// finalize immediately as elicitation_expired rather than polling until 30m.
	if err := h.svc.PollDeferredOperationsOnce(ctx); err != nil {
		t.Fatal(err)
	}
	finalOp, _ := h.pub.GetRemoteOperation(ctx, &turingv1.GetRemoteOperationRequest{OperationId: opID})
	if finalOp.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_FAILED ||
		finalOp.GetErrorCode() != "elicitation_expired" {
		t.Fatalf("after sweep-first expiry: state=%v errorCode=%q, want FAILED/elicitation_expired",
			finalOp.GetState(), finalOp.GetErrorCode())
	}
}

func TestElicitationNotAdvertisedOnDelegationSessionAndMRTRToDeferredSharesRoundCap(t *testing.T) {
	t.Run("delegation session never advertises elicitation capability", func(t *testing.T) {
		var sawElicitationCap atomic.Bool
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			params, _ := req["params"].(map[string]any)
			meta, _ := params["_meta"].(map[string]any)
			caps, _ := meta[mcpwire.MetaKeyClientCapabilities].(map[string]any)
			if _, has := caps["elicitation"]; has {
				sawElicitationCap.Store(true)
			}
			switch req["method"] {
			case mcpwire.MethodServerDiscover:
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType": "complete", "supportedVersions": []string{mcpwire.ModernProtocolVersion},
					"capabilities": map[string]any{"tools": map[string]any{}},
				})
			case mcpwire.MethodToolsCall:
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType": "complete",
					"content":    []any{map[string]any{"type": "text", "text": "specialist ok"}},
				})
			}
		})
		h := newElicitHarness(t, handler, "lookup", "safe", true, false, false)
		ctx := context.Background()
		// Mark the session as kind='delegation' to simulate a specialist child run.
		if _, err := h.database.ExecContext(ctx, `UPDATE sessions SET kind = 'delegation' WHERE id = ?`, h.session.SessionID); err != nil {
			t.Fatal(err)
		}
		if _, err := h.svc.CallTool(ctx, CallInput{
			ServerID: h.serverID, RunID: h.runID, ToolName: "lookup",
			Args: map[string]any{}, AssignmentAttemptID: h.attempt, ToolCallID: "tc_specialist",
		}); err != nil {
			t.Fatalf("specialist CallTool: %v", err)
		}
		if sawElicitationCap.Load() {
			t.Fatal("delegation specialist run must NEVER advertise elicitation capability")
		}
	})

	t.Run("MRTR transitioning to deferred task shares 3-round ceiling", func(t *testing.T) {
		const taskHandle = "mrtr-then-deferred-task"
		var (
			mu      sync.Mutex
			callNum int
			getNum  int
		)
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			switch req["method"] {
			case mcpwire.MethodServerDiscover:
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType": "complete", "supportedVersions": []string{mcpwire.ModernProtocolVersion},
					"capabilities": map[string]any{
						"tools": map[string]any{}, "extensions": map[string]any{mcpwire.TasksExtensionKey: map[string]any{}},
					},
				})
			case mcpwire.MethodToolsCall:
				mu.Lock()
				callNum++
				n := callNum
				mu.Unlock()
				if n <= 2 {
					respondJSONRPC(w, req["id"], map[string]any{
						"resultType":    "input_required",
						"inputRequests": sampleFormInputRequests("mrtr_"+string(rune('0'+n)), "MRTR prompt"),
					})
					return
				}
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType": "task", "taskId": taskHandle, "status": mcpwire.TaskStatusWorking,
					"createdAt": "2026-12-31T00:00:00Z", "lastUpdatedAt": "2026-12-31T00:00:00Z",
					"ttlMs": 600000, "pollIntervalMs": 2000,
				})
			case mcpwire.MethodTasksGet:
				mu.Lock()
				getNum++
				g := getNum
				mu.Unlock()
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType": "complete", "taskId": taskHandle, "status": mcpwire.TaskStatusInputRequired,
					"createdAt": "2026-12-31T00:00:00Z", "lastUpdatedAt": "2026-12-31T00:00:02Z",
					"ttlMs": 600000, "pollIntervalMs": 2000,
					"inputRequests": sampleFormInputRequests("def_"+string(rune('0'+g)), "Deferred prompt"),
				})
			case mcpwire.MethodTasksUpdate:
				respondJSONRPC(w, req["id"], map[string]any{"resultType": "complete"})
			}
		})

		h := newElicitHarness(t, handler, "hybrid", "safe", true, true, true)
		now := time.Date(2026, 12, 31, 13, 0, 0, 0, time.UTC)
		h.svc.nowFunc = func() time.Time { return now }
		ctx := context.Background()
		stream, unsub := h.bus.Subscribe(h.session.SessionID)
		defer unsub()

		type resT struct {
			m   map[string]any
			err error
		}
		done := make(chan resT, 1)
		go func() {
			m, err := h.svc.CallTool(ctx, CallInput{
				ServerID: h.serverID, RunID: h.runID, ToolName: "hybrid",
				Args: map[string]any{}, AssignmentAttemptID: h.attempt, ToolCallID: "tc_hybrid",
			})
			done <- resT{m, err}
		}()

		ans, _ := structpb.NewStruct(map[string]any{"project": "Turing", "scope": "open"})
		// Answer 2 MRTR rounds.
		for r := 1; r <= 2; r++ {
			for {
				if ev := <-stream; ev.Type == "mcp.elicitation.requested" {
					break
				}
			}
			list, _ := h.pub.ListPendingElicitations(ctx, &turingv1.ListPendingElicitationsRequest{SessionId: h.session.SessionID})
			el := list.GetElicitations()[0]
			if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
				ElicitationId:      el.GetElicitationId(),
				EgressAcknowledged: true,
				Answers:            []*turingv1.McpElicitationPromptAnswer{{RequestKey: el.GetPrompts()[0].GetRequestKey(), Content: ans}},
			}); err != nil {
				t.Fatalf("MRTR round %d submit: %v", r, err)
			}
		}
		r0 := <-done
		if r0.err != nil {
			t.Fatalf("hybrid CallTool: %v", r0.err)
		}
		opID := r0.m["operation_id"].(string)

		// Poll 1: round 3 overall succeeds.
		now = now.Add(3 * time.Second)
		if err := h.svc.PollDeferredOperationsOnce(ctx); err != nil {
			t.Fatal(err)
		}
		op3, _ := h.pub.GetRemoteOperation(ctx, &turingv1.GetRemoteOperationRequest{OperationId: opID})
		el3, _ := h.pub.GetElicitation(ctx, &turingv1.GetElicitationRequest{ElicitationId: op3.GetPendingElicitationId()})
		if el3.GetRoundNumber() != 3 {
			t.Fatalf("deferred round number = %d, want 3 (shared with 2 MRTR rounds)", el3.GetRoundNumber())
		}
		if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
			ElicitationId:      el3.GetElicitationId(),
			EgressAcknowledged: true,
			Answers:            []*turingv1.McpElicitationPromptAnswer{{RequestKey: el3.GetPrompts()[0].GetRequestKey(), Content: ans}},
		}); err != nil {
			t.Fatalf("round 3 submit: %v", err)
		}

		// Poll 2: 4th round overall MUST fail closed with elicitation_rounds_exceeded!
		now = now.Add(3 * time.Second)
		if err := h.svc.PollDeferredOperationsOnce(ctx); err != nil {
			t.Fatal(err)
		}
		finalOp, _ := h.pub.GetRemoteOperation(ctx, &turingv1.GetRemoteOperationRequest{OperationId: opID})
		if finalOp.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_FAILED ||
			finalOp.GetErrorCode() != "elicitation_rounds_exceeded" {
			t.Fatalf("4th combined round = (%v, %q), want FAILED/elicitation_rounds_exceeded",
				finalOp.GetState(), finalOp.GetErrorCode())
		}
	})
}

func TestCancelActionWordingAndPolicyUpgradeFencing(t *testing.T) {
	t.Run("cancel action reports properly spelled cancelled error when peer re-prompts", func(t *testing.T) {
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			switch req["method"] {
			case mcpwire.MethodServerDiscover:
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType": "complete", "supportedVersions": []string{mcpwire.ModernProtocolVersion},
					"capabilities": map[string]any{"tools": map[string]any{}},
				})
			case mcpwire.MethodToolsCall:
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":    "input_required",
					"inputRequests": sampleFormInputRequests("k_cxl", "Prompt"),
				})
			}
		})
		h := newElicitHarness(t, handler, "lookup", "safe", true, false, false)
		ctx := context.Background()
		stream, unsub := h.bus.Subscribe(h.session.SessionID)
		defer unsub()

		errCh := make(chan error, 1)
		go func() {
			_, err := h.svc.CallTool(ctx, CallInput{
				ServerID: h.serverID, RunID: h.runID, ToolName: "lookup",
				Args: map[string]any{}, AssignmentAttemptID: h.attempt, ToolCallID: "tc_cxl_word",
			})
			errCh <- err
		}()

		for {
			if ev := <-stream; ev.Type == "mcp.elicitation.requested" {
				break
			}
		}
		list, _ := h.pub.ListPendingElicitations(ctx, &turingv1.ListPendingElicitationsRequest{SessionId: h.session.SessionID})
		if _, err := h.pub.DeclineElicitation(ctx, &turingv1.DeclineElicitationRequest{
			ElicitationId: list.GetElicitations()[0].GetElicitationId(),
			Action:        "cancel",
		}); err != nil {
			t.Fatal(err)
		}
		err := <-errCh
		if err == nil || !strings.Contains(err.Error(), "cancelled by the user") {
			t.Fatalf("cancel error = %v, want properly spelled 'cancelled by the user'", err)
		}
	})

	t.Run("upgrading tool policy to approval_required while pending fences submission", func(t *testing.T) {
		var calls atomic.Int32
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			switch req["method"] {
			case mcpwire.MethodServerDiscover:
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType": "complete", "supportedVersions": []string{mcpwire.ModernProtocolVersion},
					"capabilities": map[string]any{"tools": map[string]any{}},
				})
			case mcpwire.MethodToolsCall:
				calls.Add(1)
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":    "input_required",
					"inputRequests": sampleFormInputRequests("k_pol", "Prompt"),
				})
			}
		})
		h := newElicitHarness(t, handler, "lookup", "safe", true, false, false)
		ctx := context.Background()
		stream, unsub := h.bus.Subscribe(h.session.SessionID)
		defer unsub()

		done := make(chan error, 1)
		go func() {
			_, err := h.svc.CallTool(ctx, CallInput{
				ServerID: h.serverID, RunID: h.runID, ToolName: "lookup",
				Args: map[string]any{}, AssignmentAttemptID: h.attempt, ToolCallID: "tc_pol_upgrade",
			})
			done <- err
		}()
		for {
			if ev := <-stream; ev.Type == "mcp.elicitation.requested" {
				break
			}
		}
		list, _ := h.pub.ListPendingElicitations(ctx, &turingv1.ListPendingElicitationsRequest{SessionId: h.session.SessionID})
		el := list.GetElicitations()[0]

		// Operator tightens policy to approval_required while prompt is open.
		if _, err := h.pub.UpdateMcpToolPolicy(ctx, &turingv1.UpdateMcpToolPolicyRequest{
			ServerId: h.serverID,
			ToolName: "lookup",
			Policy:   turingv1.ToolPolicy_TOOL_POLICY_APPROVAL_REQUIRED,
		}); err != nil {
			t.Fatal(err)
		}

		ans, _ := structpb.NewStruct(map[string]any{"project": "Turing", "scope": "open"})
		if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
			ElicitationId:      el.GetElicitationId(),
			EgressAcknowledged: true,
			Answers:            []*turingv1.McpElicitationPromptAnswer{{RequestKey: "k_pol", Content: ans}},
		}); status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("submit after policy upgrade = %v, want FailedPrecondition", err)
		}
		if err := <-done; !errors.Is(err, repository.ErrMCPElicitationCustodyRevoked) {
			t.Fatalf("CallTool after policy upgrade = %v, want ErrMCPElicitationCustodyRevoked", err)
		}
		if calls.Load() != 1 {
			t.Fatalf("expected no continuation call after policy upgrade; calls=%d", calls.Load())
		}
	})
}

func TestElicitationUnexpectedInputRequiredAuditsDelegationAndUnattendedRefusals(t *testing.T) {
	cases := []struct {
		name       string
		setup      func(t *testing.T, h *elicitHarness)
		wantReason string
	}{
		{
			name: "delegation session",
			setup: func(t *testing.T, h *elicitHarness) {
				if _, err := h.database.ExecContext(context.Background(), `UPDATE sessions SET kind = 'delegation' WHERE id = ?`, h.session.SessionID); err != nil {
					t.Fatal(err)
				}
			},
			wantReason: "delegation_session_refused",
		},
		{
			name: "unattended automation run",
			setup: func(t *testing.T, h *elicitHarness) {
				ctx := context.Background()
				h.svc.SetUnattendedRefuser(&recordingRefuser{})
				auto, err := h.repo.CreateAutomation(ctx, repository.AutomationInput{
					Name:         "Auto Elicit",
					Prompt:       "run",
					Schedule:     repository.Schedule{Kind: repository.ScheduleInterval, Interval: 60 * time.Minute},
					Enabled:      true,
					AllowedTools: []repository.AutomationTool{{ServerName: "elicit", ToolName: "lookup"}},
				})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := h.database.ExecContext(ctx, `
					INSERT INTO automation_runs (run_id, automation_id, automation_name, allowed_tools_json, fired_at)
					VALUES (?, ?, 'Auto Elicit', '[{"serverName":"elicit","toolName":"lookup"}]', '2026-12-31T00:00:00Z')
				`, h.runID, auto.AutomationID); err != nil {
					t.Fatal(err)
				}
			},
			wantReason: "unattended_run_refused",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var sawCap atomic.Bool
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req map[string]any
				_ = json.NewDecoder(r.Body).Decode(&req)
				params, _ := req["params"].(map[string]any)
				meta, _ := params["_meta"].(map[string]any)
				caps, _ := meta[mcpwire.MetaKeyClientCapabilities].(map[string]any)
				if _, has := caps["elicitation"]; has {
					sawCap.Store(true)
				}
				switch req["method"] {
				case mcpwire.MethodServerDiscover:
					respondJSONRPC(w, req["id"], map[string]any{
						"resultType": "complete", "supportedVersions": []string{mcpwire.ModernProtocolVersion},
						"capabilities": map[string]any{"tools": map[string]any{}},
					})
				case mcpwire.MethodToolsCall:
					respondJSONRPC(w, req["id"], map[string]any{
						"resultType":    "input_required",
						"inputRequests": sampleFormInputRequests("k_unexp", "Unexpected prompt"),
					})
				}
			})
			h := newElicitHarness(t, handler, "lookup", "safe", true, false, false)
			tc.setup(t, h)

			_, err := h.svc.CallTool(context.Background(), CallInput{
				ServerID: h.serverID, RunID: h.runID, ToolName: "lookup",
				Args: map[string]any{}, AssignmentAttemptID: h.attempt, ToolCallID: "tc_refuse_" + tc.wantReason,
			})
			if !errors.Is(err, mcpwire.ErrUnexpectedInputRequired) {
				t.Fatalf("CallTool = %v, want ErrUnexpectedInputRequired", err)
			}
			if sawCap.Load() {
				t.Fatalf("%s must never advertise elicitation capability", tc.name)
			}
			var count int
			if err := h.database.QueryRowContext(context.Background(), `
				SELECT COUNT(*) FROM audit_logs
				WHERE action = 'mcp.elicitation.refused' AND instr(payload_json, ?) > 0
			`, `"reason":"`+tc.wantReason+`"`).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("mcp.elicitation.refused count for %q = %d, want 1", tc.wantReason, count)
			}
		})
	}
}

func sampleURLInputRequests(key, targetURL, message, extID string) map[string]any {
	params := map[string]any{
		"mode":    mcpwire.ElicitationModeURL,
		"url":     targetURL,
		"message": message,
	}
	if extID != "" {
		params["elicitationId"] = extID
	}
	return map[string]any{
		key: map[string]any{
			"method": mcpwire.MethodElicitationCreate,
			"params": params,
		},
	}
}

func TestInlineMRTRURLModeHappyPathIDNASealedCustodyAndRedactedAudit(t *testing.T) {
	const (
		stateSecret = "OPAQUE-URL-MRTR-STATE-SECRET-8801"
		querySecret = "URL_QUERY_TOKEN_SECRET_8802"
	)

	var (
		mu              sync.Mutex
		sawFormCap      bool
		sawURLCap       bool
		gotState        string
		gotStepResponse map[string]any
		callCount       int
	)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		params, _ := req["params"].(map[string]any)
		meta, _ := params["_meta"].(map[string]any)
		caps, _ := meta[mcpwire.MetaKeyClientCapabilities].(map[string]any)
		if el, ok := caps["elicitation"].(map[string]any); ok {
			mu.Lock()
			if _, ok := el["form"]; ok {
				sawFormCap = true
			}
			if _, ok := el["url"]; ok {
				sawURLCap = true
			}
			mu.Unlock()
		}

		switch req["method"] {
		case mcpwire.MethodServerDiscover:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType":        "complete",
				"supportedVersions": []string{mcpwire.ModernProtocolVersion},
				"capabilities":      map[string]any{"tools": map[string]any{}},
			})
		case mcpwire.MethodToolsCall:
			mu.Lock()
			callCount++
			n := callCount
			mu.Unlock()
			if n == 1 {
				// Include Unicode IDN host to prove IDNA ASCII normalization.
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":   "input_required",
					"requestState": stateSecret,
					"inputRequests": sampleURLInputRequests(
						"oauth_step",
						"https://bücher.example/oauth/authorize?state="+querySecret,
						"Sign in on bücher.example to authorize OAuth access.",
						"ext-url-elicit-42",
					),
				})
				return
			}
			mu.Lock()
			gotState, _ = params["requestState"].(string)
			responses, _ := params["inputResponses"].(map[string]any)
			gotStepResponse, _ = responses["oauth_step"].(map[string]any)
			mu.Unlock()
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType": "complete",
				"content":    []map[string]any{{"type": "text", "text": "url_oauth_done"}},
			})
		}
	})

	h := newElicitHarness(t, handler, "lookup", "safe", true, false, false)
	h.svc.SetURLElicitationEnabled(true)
	h.svc.SetElicitationURLLookupIP(func(_ context.Context, host string) ([]net.IPAddr, error) {
		if host != "xn--bcher-kva.example" {
			return nil, errors.New("unexpected non-IDNA host: " + host)
		}
		return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
	})
	ctx := context.Background()

	type callRes struct {
		result map[string]any
		err    error
	}
	done := make(chan callRes, 1)
	go func() {
		res, err := h.svc.CallTool(ctx, CallInput{
			ServerID:            h.serverID,
			RunID:               h.runID,
			ToolName:            "lookup",
			Args:                map[string]any{"query": "connect"},
			AssignmentAttemptID: h.attempt,
			ToolCallID:          "tc_url_mrtr_happy",
		})
		done <- callRes{res, err}
	}()

	var pending *turingv1.McpElicitationRequest
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		listed, err := h.pub.ListPendingElicitations(ctx, &turingv1.ListPendingElicitationsRequest{SessionId: h.session.SessionID})
		if err == nil && len(listed.GetElicitations()) == 1 {
			pending = listed.GetElicitations()[0]
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if pending == nil {
		t.Fatal("timed out waiting for pending URL-mode elicitation")
	}

	if pending.GetElicitationMode() != mcpwire.ElicitationModeURL ||
		pending.GetTargetHost() != "xn--bcher-kva.example" ||
		pending.GetTargetUrl() != "https://xn--bcher-kva.example/oauth/authorize?state="+querySecret ||
		pending.GetExternalElicitationId() != "ext-url-elicit-42" {
		t.Fatalf("unexpected pending URL elicitation proto: %+v", pending)
	}
	if strings.Contains(pending.GetDisclosureSummary(), querySecret) {
		t.Fatalf("disclosure_summary leaked URL query secret: %q", pending.GetDisclosureSummary())
	}

	// While pending, sealed_request_state & sealed_target_url are encrypted ciphertext
	// with ZERO plaintext occurrences across all DB tables!
	leaksPending, err := h.repo.MCPElicitationPlaintextLeakCount(ctx, querySecret)
	if err != nil {
		t.Fatal(err)
	}
	if leaksPending != 0 {
		t.Fatalf("URL query secret leaked %d times in SQLite while pending", leaksPending)
	}
	stateLeaksPending, err := h.repo.MCPElicitationPlaintextLeakCount(ctx, stateSecret)
	if err != nil {
		t.Fatal(err)
	}
	if stateLeaksPending != 0 {
		t.Fatalf("requestState leaked %d times in SQLite while pending", stateLeaksPending)
	}

	// Missing egress_acknowledged -> FailedPrecondition.
	if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
		ElicitationId:      pending.GetElicitationId(),
		EgressAcknowledged: false,
		UrlCompleted:       true,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("submit without egress_acknowledged = %v, want FailedPrecondition", err)
	}
	// Missing url_completed -> FailedPrecondition.
	if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
		ElicitationId:      pending.GetElicitationId(),
		EgressAcknowledged: true,
		UrlCompleted:       false,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("submit without url_completed = %v, want FailedPrecondition", err)
	}
	// Providing form answers for a URL-mode prompt -> InvalidArgument.
	badAns, _ := structpb.NewStruct(map[string]any{"x": "y"})
	if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
		ElicitationId:      pending.GetElicitationId(),
		EgressAcknowledged: true,
		UrlCompleted:       true,
		Answers:            []*turingv1.McpElicitationPromptAnswer{{RequestKey: "oauth_step", Content: badAns}},
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("submit with form answers on URL mode = %v, want InvalidArgument", err)
	}

	// Valid owner confirmation completes the inline MRTR loop!
	subResp, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
		ElicitationId:      pending.GetElicitationId(),
		EgressAcknowledged: true,
		UrlCompleted:       true,
	})
	if err != nil {
		t.Fatalf("SubmitElicitationResponse(url) failed: %v", err)
	}
	if subResp.GetElicitation().GetStatus() != turingv1.McpElicitationStatus_MCP_ELICITATION_STATUS_SUBMITTED {
		t.Fatalf("status = %v, want SUBMITTED", subResp.GetElicitation().GetStatus())
	}
	if subResp.GetElicitation().GetTargetUrl() != "" {
		t.Fatalf("terminal GetElicitation must omit purged target_url, got %q", subResp.GetElicitation().GetTargetUrl())
	}

	res := <-done
	if res.err != nil || res.result == nil {
		t.Fatalf("CallTool URL MRTR = (%+v, %v), want success", res.result, res.err)
	}

	mu.Lock()
	defer mu.Unlock()
	if !sawFormCap || !sawURLCap {
		t.Fatalf("capabilities mismatch: sawFormCap=%v sawURLCap=%v", sawFormCap, sawURLCap)
	}
	if gotState != stateSecret {
		t.Fatalf("requestState = %q, want %q", gotState, stateSecret)
	}
	if gotStepResponse["action"] != mcpwire.ElicitationActionAccept {
		t.Fatalf("unexpected step response: %+v", gotStepResponse)
	}
	if _, hasContent := gotStepResponse["content"]; hasContent {
		t.Fatalf("URL-mode continuation must omit content: %+v", gotStepResponse)
	}

	// Both sealed_request_state AND sealed_target_url MUST be purged!
	sealedAfter, err := h.repo.MCPElicitationSealedCount(ctx)
	if err != nil || sealedAfter != 0 {
		t.Fatalf("MCPElicitationSealedCount after terminalization = (%d, %v), want (0, nil)", sealedAfter, err)
	}
	leaksAfter, err := h.repo.MCPElicitationPlaintextLeakCount(ctx, querySecret)
	if err != nil || leaksAfter != 0 {
		t.Fatalf("MCPElicitationPlaintextLeakCount(querySecret) = (%d, %v), want (0, nil)", leaksAfter, err)
	}

	// AuditService projects url_host, mode="url", outcome, server_name, and leaks zero query secrets!
	runFilter := h.runID
	auditResp, err := h.audit.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{
		CorrelationId: &runFilter,
		Order:         turingv1.AuditOrder_AUDIT_ORDER_ASCENDING,
		Page:          &turingv1.PageRequest{Limit: 20},
	})
	if err != nil {
		t.Fatal(err)
	}
	wire, err := protojson.Marshal(auditResp)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(wire), querySecret) || strings.Contains(string(wire), stateSecret) {
		t.Fatalf("AuditService leaked URL query secret or requestState: %s", wire)
	}
	var sawReqAudit, sawSubAudit bool
	for _, entry := range auditResp.GetEntries() {
		p := entry.GetPayload()
		switch entry.GetAction() {
		case "mcp.elicitation.requested":
			if p.GetEndpointHost() == "xn--bcher-kva.example" && p.GetMethod() == "url" && p.GetStatus() == "requested" && p.GetServerName() == "elicit" {
				sawReqAudit = true
			}
		case "mcp.elicitation.submitted":
			if p.GetEndpointHost() == "xn--bcher-kva.example" && p.GetMethod() == "url" && p.GetStatus() == "submitted" && p.GetServerName() == "elicit" {
				sawSubAudit = true
			}
		}
	}
	if !sawReqAudit || !sawSubAudit {
		t.Fatalf("missing URL-mode audit entries: req=%v sub=%v entries=%+v", sawReqAudit, sawSubAudit, auditResp.GetEntries())
	}
}

func TestURLModeSSRFAndNonHTTPSRefusedFailClosedWithZeroSecretLeak(t *testing.T) {
	const querySecret = "SSRF_QUERY_SECRET_SENTINEL_9101"

	cases := []struct {
		name       string
		targetURL  string
		lookup     backendegress.LookupIP
		wantReason string
	}{
		{
			name:       "http scheme refused",
			targetURL:  "http://auth.vendor.example/oauth?token=" + querySecret,
			wantReason: "invalid_elicitation_url",
		},
		{
			name:       "javascript scheme refused",
			targetURL:  "javascript:alert('" + querySecret + "')",
			wantReason: "invalid_elicitation_url",
		},
		{
			name:      "private IP DNS answer refused",
			targetURL: "https://internal.vendor.example/oauth?token=" + querySecret,
			lookup: func(context.Context, string) ([]net.IPAddr, error) {
				return []net.IPAddr{{IP: net.ParseIP("10.0.0.5")}}, nil
			},
			wantReason: "url_ssrf_refused",
		},
		{
			name:      "loopback DNS answer refused",
			targetURL: "https://loop.vendor.example/oauth?token=" + querySecret,
			lookup: func(context.Context, string) ([]net.IPAddr, error) {
				return []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}}, nil
			},
			wantReason: "url_ssrf_refused",
		},
		{
			name:      "CGNAT 100.64.0.0/10 DNS answer refused",
			targetURL: "https://cgnat.vendor.example/oauth?token=" + querySecret,
			lookup: func(context.Context, string) ([]net.IPAddr, error) {
				return []net.IPAddr{{IP: net.ParseIP("100.64.1.2")}}, nil
			},
			wantReason: "url_ssrf_refused",
		},
		{
			name:      "mixed public and private DNS answer refused",
			targetURL: "https://mixed.vendor.example/oauth?token=" + querySecret,
			lookup: func(context.Context, string) ([]net.IPAddr, error) {
				return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}, {IP: net.ParseIP("192.168.1.9")}}, nil
			},
			wantReason: "url_ssrf_refused",
		},
		{
			name:       "fullwidth IDNA loopback refused",
			targetURL:  "https://１２７.０.０.１/oauth?token=" + querySecret,
			wantReason: "url_ssrf_refused",
		},
		{
			name:       "metadata link-local IP literal refused as SSRF",
			targetURL:  "https://169.254.169.254/latest/meta-data?token=" + querySecret,
			wantReason: "url_ssrf_refused",
		},
		{
			name:       "loopback IP literal refused as SSRF",
			targetURL:  "https://127.0.0.1/oauth?token=" + querySecret,
			wantReason: "url_ssrf_refused",
		},
		{
			name:       "localhost hostname refused as SSRF",
			targetURL:  "https://localhost/oauth?token=" + querySecret,
			wantReason: "url_ssrf_refused",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req map[string]any
				_ = json.NewDecoder(r.Body).Decode(&req)
				switch req["method"] {
				case mcpwire.MethodServerDiscover:
					respondJSONRPC(w, req["id"], map[string]any{
						"resultType": "complete", "supportedVersions": []string{mcpwire.ModernProtocolVersion},
						"capabilities": map[string]any{"tools": map[string]any{}},
					})
				case mcpwire.MethodToolsCall:
					respondJSONRPC(w, req["id"], map[string]any{
						"resultType":    "input_required",
						"inputRequests": sampleURLInputRequests("bad_step", tc.targetURL, "Authorize", "ext_bad"),
					})
				}
			})

			h := newElicitHarness(t, handler, "lookup", "safe", true, false, false)
			h.svc.SetURLElicitationEnabled(true)
			if tc.lookup != nil {
				h.svc.SetElicitationURLLookupIP(tc.lookup)
			}
			ctx := context.Background()

			_, err := h.svc.CallTool(ctx, CallInput{
				ServerID: h.serverID, RunID: h.runID, ToolName: "lookup",
				Args: map[string]any{}, AssignmentAttemptID: h.attempt, ToolCallID: "tc_ssrf_" + tc.name,
			})
			if !errors.Is(err, mcpwire.ErrElicitationInvalidURL) {
				t.Fatalf("CallTool = %v, want ErrElicitationInvalidURL", err)
			}
			if strings.Contains(err.Error(), querySecret) {
				t.Fatalf("error leaked URL query secret: %v", err)
			}
			pending, err := h.pub.ListPendingElicitations(ctx, &turingv1.ListPendingElicitationsRequest{SessionId: h.session.SessionID})
			if err != nil || len(pending.GetElicitations()) != 0 {
				t.Fatalf("expected zero pending elicitations, got (%d, %v)", len(pending.GetElicitations()), err)
			}
			leaks, err := h.repo.MCPElicitationPlaintextLeakCount(ctx, querySecret)
			if err != nil || leaks != 0 {
				t.Fatalf("SQLite/audit/events leaked query secret (%d times, err=%v)", leaks, err)
			}
			var count int
			if err := h.database.QueryRowContext(ctx, `
				SELECT COUNT(*) FROM audit_logs
				WHERE action = 'mcp.elicitation.refused'
				  AND instr(payload_json, '"mode":"url"') > 0
				  AND instr(payload_json, ?) > 0
			`, `"reason":"`+tc.wantReason+`"`).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("expected 1 refused audit row for reason %q, got %d", tc.wantReason, count)
			}
		})
	}
}

func TestDeferredTaskURLModeRoundTripAndDeclineAndFlagOffGuard(t *testing.T) {
	const querySecret = "DEFERRED_URL_QUERY_SECRET_9201"
	const taskHandle = "deferred-url-task-secret-9202"

	var (
		mu             sync.Mutex
		updatedAction  string
		updatedHasBody bool
		taskStage      int
	)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		params, _ := req["params"].(map[string]any)
		switch req["method"] {
		case mcpwire.MethodServerDiscover:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType":        "complete",
				"supportedVersions": []string{mcpwire.ModernProtocolVersion},
				"capabilities": map[string]any{
					"tools":      map[string]any{},
					"extensions": map[string]any{mcpwire.TasksExtensionKey: map[string]any{}},
				},
			})
		case mcpwire.MethodToolsCall:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType":     "task",
				"taskId":         taskHandle,
				"status":         mcpwire.TaskStatusWorking,
				"pollIntervalMs": 2000,
			})
		case mcpwire.MethodTasksGet:
			mu.Lock()
			stage := taskStage
			mu.Unlock()
			if stage == 0 {
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":     "complete",
					"taskId":         taskHandle,
					"status":         mcpwire.TaskStatusInputRequired,
					"pollIntervalMs": 2000,
					"inputRequests": sampleURLInputRequests(
						"browser_auth",
						"https://auth.deferred.example/connect?nonce="+querySecret,
						"Open auth.deferred.example to connect your account.",
						"ext_def_1",
					),
				})
				return
			}
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType": "complete",
				"taskId":     taskHandle,
				"status":     mcpwire.TaskStatusCompleted,
				"result":     map[string]any{"content": []map[string]any{{"type": "text", "text": "deferred_url_ok"}}},
			})
		case mcpwire.MethodTasksUpdate:
			responses, _ := params["inputResponses"].(map[string]any)
			step, _ := responses["browser_auth"].(map[string]any)
			mu.Lock()
			updatedAction, _ = step["action"].(string)
			_, updatedHasBody = step["content"]
			taskStage = 1
			mu.Unlock()
			respondJSONRPC(w, req["id"], map[string]any{"resultType": "complete"})
		}
	})

	h := newElicitHarness(t, handler, "lookup", "safe", true, true, true)
	h.svc.SetURLElicitationEnabled(true)
	h.svc.SetElicitationURLLookupIP(func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
	})
	ctx := context.Background()

	receipt, err := h.svc.CallTool(ctx, CallInput{
		ServerID: h.serverID, RunID: h.runID, ToolName: "lookup",
		Args: map[string]any{}, AssignmentAttemptID: h.attempt, ToolCallID: "tc_def_url",
	})
	if err != nil {
		t.Fatalf("CallTool deferred URL: %v", err)
	}
	opID, _ := receipt["operation_id"].(string)
	if opID == "" {
		t.Fatalf("expected deferred receipt with operation_id, got %+v", receipt)
	}

	// Poll once -> transitions deferred op to WAITING_INPUT with URL elicitation.
	if _, err := h.database.ExecContext(ctx, `UPDATE mcp_deferred_operations SET next_poll_at_ns = 0 WHERE id = ?`, opID); err != nil {
		t.Fatal(err)
	}
	if err := h.svc.PollDeferredOperationsOnce(ctx); err != nil {
		t.Fatalf("PollDeferredOperationsOnce(1): %v", err)
	}

	opResp, err := h.pub.GetRemoteOperation(ctx, &turingv1.GetRemoteOperationRequest{OperationId: opID})
	if err != nil {
		t.Fatal(err)
	}
	if opResp.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_WAITING_INPUT ||
		!strings.Contains(opResp.GetSummary(), "external browser step") {
		t.Fatalf("unexpected deferred op waiting URL state: state=%v summary=%q", opResp.GetState(), opResp.GetSummary())
	}
	elicitResp, err := h.pub.GetElicitation(ctx, &turingv1.GetElicitationRequest{ElicitationId: opResp.GetPendingElicitationId()})
	if err != nil {
		t.Fatal(err)
	}
	if elicitResp.GetElicitationMode() != mcpwire.ElicitationModeURL ||
		elicitResp.GetTargetHost() != "auth.deferred.example" ||
		elicitResp.GetTargetUrl() != "https://auth.deferred.example/connect?nonce="+querySecret {
		t.Fatalf("unexpected deferred URL elicitation: %+v", elicitResp)
	}

	// Turning flag off refuses confirmation fail-closed!
	h.svc.SetURLElicitationEnabled(false)
	if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
		ElicitationId: elicitResp.GetElicitationId(), EgressAcknowledged: true, UrlCompleted: true,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("submit with URL flag turned off = %v, want FailedPrecondition", err)
	}
	h.svc.SetURLElicitationEnabled(true)

	// Confirm completion -> dispatches tasks/update without content, purges sealed URL, completes op!
	if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
		ElicitationId: elicitResp.GetElicitationId(), EgressAcknowledged: true, UrlCompleted: true,
	}); err != nil {
		t.Fatalf("SubmitElicitationResponse(deferred URL): %v", err)
	}

	mu.Lock()
	gotAction, gotHasBody := updatedAction, updatedHasBody
	mu.Unlock()
	if gotAction != mcpwire.ElicitationActionAccept || gotHasBody {
		t.Fatalf("tasks/update = (action=%q, hasContent=%v), want (accept, false)", gotAction, gotHasBody)
	}

	if err := h.svc.PollDeferredOperationsOnce(ctx); err != nil {
		t.Fatalf("PollDeferredOperationsOnce(2): %v", err)
	}
	finalOp, err := h.pub.GetRemoteOperation(ctx, &turingv1.GetRemoteOperationRequest{OperationId: opID})
	if err != nil {
		t.Fatal(err)
	}
	if finalOp.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_COMPLETED {
		t.Fatalf("final deferred op state = %v, want COMPLETED", finalOp.GetState())
	}
	leaks, err := h.repo.MCPElicitationPlaintextLeakCount(ctx, querySecret)
	if err != nil || leaks != 0 {
		t.Fatalf("deferred URL query secret leaked (%d times, err=%v)", leaks, err)
	}
}

func TestInlineMRTRURLModeDeclinePurgesSealedURLAndAudits(t *testing.T) {
	const (
		stateSecret = "DECLINE-URL-STATE-SECRET-9301"
		querySecret = "DECLINE_URL_QUERY_SECRET_9302"
	)

	var (
		mu            sync.Mutex
		gotAction     string
		gotHasContent bool
		callCount     int
	)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		params, _ := req["params"].(map[string]any)
		switch req["method"] {
		case mcpwire.MethodServerDiscover:
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType":        "complete",
				"supportedVersions": []string{mcpwire.ModernProtocolVersion},
				"capabilities":      map[string]any{"tools": map[string]any{}},
			})
		case mcpwire.MethodToolsCall:
			mu.Lock()
			callCount++
			n := callCount
			mu.Unlock()
			if n == 1 {
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":   "input_required",
					"requestState": stateSecret,
					"inputRequests": sampleURLInputRequests(
						"oauth_decline",
						"https://auth.decline.example/oauth?secret="+querySecret,
						"Open auth.decline.example to authorize.",
						"ext-decline-1",
					),
				})
				return
			}
			responses, _ := params["inputResponses"].(map[string]any)
			step, _ := responses["oauth_decline"].(map[string]any)
			mu.Lock()
			gotAction, _ = step["action"].(string)
			_, gotHasContent = step["content"]
			mu.Unlock()
			respondJSONRPC(w, req["id"], map[string]any{
				"resultType": "complete",
				"content":    []map[string]any{{"type": "text", "text": "declined_gracefully"}},
			})
		}
	})

	h := newElicitHarness(t, handler, "lookup", "safe", true, false, false)
	h.svc.SetURLElicitationEnabled(true)
	h.svc.SetElicitationURLLookupIP(func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
	})
	ctx := context.Background()

	done := make(chan error, 1)
	go func() {
		_, err := h.svc.CallTool(ctx, CallInput{
			ServerID: h.serverID, RunID: h.runID, ToolName: "lookup",
			Args: map[string]any{}, AssignmentAttemptID: h.attempt, ToolCallID: "tc_url_decline",
		})
		done <- err
	}()

	var pending *turingv1.McpElicitationRequest
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		listed, err := h.pub.ListPendingElicitations(ctx, &turingv1.ListPendingElicitationsRequest{SessionId: h.session.SessionID})
		if err == nil && len(listed.GetElicitations()) == 1 {
			pending = listed.GetElicitations()[0]
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if pending == nil {
		t.Fatal("timed out waiting for pending URL-mode elicitation to decline")
	}

	decResp, err := h.pub.DeclineElicitation(ctx, &turingv1.DeclineElicitationRequest{
		ElicitationId: pending.GetElicitationId(),
	})
	if err != nil {
		t.Fatalf("DeclineElicitation(url): %v", err)
	}
	if decResp.GetElicitation().GetStatus() != turingv1.McpElicitationStatus_MCP_ELICITATION_STATUS_DECLINED ||
		decResp.GetElicitation().GetTargetUrl() != "" {
		t.Fatalf("unexpected declined URL elicitation: %+v", decResp.GetElicitation())
	}
	if err := <-done; err != nil {
		t.Fatalf("CallTool after URL decline failed: %v", err)
	}

	mu.Lock()
	act, hasCnt := gotAction, gotHasContent
	mu.Unlock()
	if act != mcpwire.ElicitationActionDecline || hasCnt {
		t.Fatalf("continuation decline = (action=%q, hasContent=%v), want (decline, false)", act, hasCnt)
	}
	sealedAfter, err := h.repo.MCPElicitationSealedCount(ctx)
	if err != nil || sealedAfter != 0 {
		t.Fatalf("sealed count after decline = (%d, %v), want (0, nil)", sealedAfter, err)
	}
	leaks, err := h.repo.MCPElicitationPlaintextLeakCount(ctx, querySecret)
	if err != nil || leaks != 0 {
		t.Fatalf("query secret leaked after decline (%d times, err=%v)", leaks, err)
	}
	var count int
	if err := h.database.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM audit_logs
		WHERE action = 'mcp.elicitation.declined'
		  AND instr(payload_json, '"mode":"url"') > 0
		  AND instr(payload_json, '"url_host":"auth.decline.example"') > 0
		  AND instr(payload_json, '"outcome":"declined"') > 0
	`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected 1 URL-mode declined audit row, got %d", count)
	}
}

func TestElicitationRefusedForChannelAndExternalMCPRuns(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, h *elicitHarness)
	}{
		{
			name: "external_mcp trigger_origin",
			setup: func(t *testing.T, h *elicitHarness) {
				if _, err := h.database.ExecContext(context.Background(), `UPDATE agent_runs SET trigger_origin = 'external_mcp' WHERE id = ?`, h.runID); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "channel memoryDestination",
			setup: func(t *testing.T, h *elicitHarness) {
				if _, err := h.database.ExecContext(context.Background(), `
					UPDATE jobs SET payload_json = json_set(payload_json, '$.memoryDestination', json('{"destinationKind":"channel","destination":"slack_dm"}'))
					WHERE run_id = ?`, h.runID); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "channel triggerOrigin in job payload",
			setup: func(t *testing.T, h *elicitHarness) {
				if _, err := h.database.ExecContext(context.Background(), `
					UPDATE jobs SET payload_json = json_set(payload_json, '$.triggerOrigin', 'channel')
					WHERE run_id = ?`, h.runID); err != nil {
					t.Fatal(err)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var sawCap atomic.Bool
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req map[string]any
				_ = json.NewDecoder(r.Body).Decode(&req)
				params, _ := req["params"].(map[string]any)
				meta, _ := params["_meta"].(map[string]any)
				caps, _ := meta[mcpwire.MetaKeyClientCapabilities].(map[string]any)
				if _, has := caps["elicitation"]; has {
					sawCap.Store(true)
				}
				switch req["method"] {
				case mcpwire.MethodServerDiscover:
					respondJSONRPC(w, req["id"], map[string]any{
						"resultType": "complete", "supportedVersions": []string{mcpwire.ModernProtocolVersion},
						"capabilities": map[string]any{"tools": map[string]any{}},
					})
				case mcpwire.MethodToolsCall:
					respondJSONRPC(w, req["id"], map[string]any{
						"resultType":    "input_required",
						"inputRequests": sampleURLInputRequests("k_ch", "https://auth.vendor.example/oauth", "Authorize", "ext_ch"),
					})
				}
			})

			h := newElicitHarness(t, handler, "lookup", "safe", true, false, false)
			h.svc.SetURLElicitationEnabled(true)
			h.svc.SetElicitationURLLookupIP(func(context.Context, string) ([]net.IPAddr, error) {
				return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
			})
			tc.setup(t, h)

			_, err := h.svc.CallTool(context.Background(), CallInput{
				ServerID: h.serverID, RunID: h.runID, ToolName: "lookup",
				Args: map[string]any{}, AssignmentAttemptID: h.attempt, ToolCallID: "tc_ch_" + tc.name,
			})
			if !errors.Is(err, mcpwire.ErrUnexpectedInputRequired) {
				t.Fatalf("CallTool = %v, want ErrUnexpectedInputRequired", err)
			}
			if sawCap.Load() {
				t.Fatalf("%s must never advertise elicitation capability", tc.name)
			}
			var count int
			if err := h.database.QueryRowContext(context.Background(), `
				SELECT COUNT(*) FROM audit_logs
				WHERE action = 'mcp.elicitation.refused' AND instr(payload_json, '"reason":"channel_or_external_run_refused"') > 0
			`).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("expected 1 channel_or_external_run_refused audit row, got %d", count)
			}
		})
	}
}

func TestURLModeInlineTaskInitialDeferredDeclineTransientDNSDeviceScopeAndRedaction(t *testing.T) {
	t.Run("inline task URL mode round trip with port and message/error redaction and Read-only device gate", func(t *testing.T) {
		const (
			querySecret = "INLINE_TASK_URL_QUERY_SECRET_7101"
			taskHandle  = "inline-url-task-secret-7102"
		)
		var (
			mu         sync.Mutex
			stage      int
			gotAction  string
			gotHasBody bool
		)
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			params, _ := req["params"].(map[string]any)
			switch req["method"] {
			case mcpwire.MethodServerDiscover:
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":        "complete",
					"supportedVersions": []string{mcpwire.ModernProtocolVersion},
					"capabilities": map[string]any{
						"tools":      map[string]any{},
						"extensions": map[string]any{mcpwire.TasksExtensionKey: map[string]any{}},
					},
				})
			case mcpwire.MethodToolsCall:
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":     "task",
					"taskId":         taskHandle,
					"status":         mcpwire.TaskStatusInputRequired,
					"pollIntervalMs": 2000,
					"inputRequests": sampleURLInputRequests(
						"port_step",
						"https://auth.port.example:8443/oauth?state="+querySecret,
						"Visit https://auth.port.example:8443/oauth?state="+querySecret+" to finish auth",
						"ext-port-1",
					),
				})
			case mcpwire.MethodTasksUpdate:
				responses, _ := params["inputResponses"].(map[string]any)
				step, _ := responses["port_step"].(map[string]any)
				mu.Lock()
				gotAction, _ = step["action"].(string)
				_, gotHasBody = step["content"]
				stage = 1
				mu.Unlock()
				respondJSONRPC(w, req["id"], map[string]any{"resultType": "complete"})
			case mcpwire.MethodTasksGet:
				mu.Lock()
				s := stage
				mu.Unlock()
				if s == 1 {
					respondJSONRPC(w, req["id"], map[string]any{
						"resultType": "complete",
						"taskId":     taskHandle,
						"status":     mcpwire.TaskStatusCompleted,
						"result":     map[string]any{"content": []map[string]any{{"type": "text", "text": "inline_task_url_ok"}}},
					})
					return
				}
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType": "complete", "taskId": taskHandle, "status": mcpwire.TaskStatusWorking,
				})
			}
		})

		h := newElicitHarness(t, handler, "lookup", "safe", true, true, false)
		h.svc.SetURLElicitationEnabled(true)
		h.svc.SetElicitationURLLookupIP(func(context.Context, string) ([]net.IPAddr, error) {
			return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
		})
		ctx := context.Background()

		done := make(chan error, 1)
		go func() {
			_, err := h.svc.CallTool(ctx, CallInput{
				ServerID: h.serverID, RunID: h.runID, ToolName: "lookup",
				Args: map[string]any{}, AssignmentAttemptID: h.attempt, ToolCallID: "tc_inline_task_url",
			})
			done <- err
		}()

		var pending *turingv1.McpElicitationRequest
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			listed, err := h.pub.ListPendingElicitations(ctx, &turingv1.ListPendingElicitationsRequest{SessionId: h.session.SessionID})
			if err == nil && len(listed.GetElicitations()) == 1 {
				pending = listed.GetElicitations()[0]
				break
			}
			time.Sleep(15 * time.Millisecond)
		}
		if pending == nil {
			t.Fatal("timed out waiting for inline-task URL elicitation")
		}
		if pending.GetTargetHost() != "auth.port.example:8443" {
			t.Fatalf("target_host = %q, want auth.port.example:8443", pending.GetTargetHost())
		}
		if strings.Contains(pending.GetPrompts()[0].GetMessage(), querySecret) {
			t.Fatalf("message leaked query secret: %q", pending.GetPrompts()[0].GetMessage())
		}

		// Read-only paired device must NOT receive the unsealed target_url (only target_host).
		readOnlyCtx := auth.WithPrincipal(ctx, auth.Principal{
			Kind: auth.PrincipalDevice, DeviceID: "dev_ro", Scopes: []string{repository.DeviceScopeRead},
		})
		roResp, err := h.pub.GetElicitation(readOnlyCtx, &turingv1.GetElicitationRequest{ElicitationId: pending.GetElicitationId()})
		if err != nil {
			t.Fatal(err)
		}
		if roResp.GetTargetUrl() != "" || roResp.GetTargetHost() != "auth.port.example:8443" {
			t.Fatalf("read-only device got target_url=%q host=%q, want empty target_url and preserved host", roResp.GetTargetUrl(), roResp.GetTargetHost())
		}
		// Approvals-scoped paired device DOES receive the unsealed target_url.
		approvalsCtx := auth.WithPrincipal(ctx, auth.Principal{
			Kind: auth.PrincipalDevice, DeviceID: "dev_ap", Scopes: []string{repository.DeviceScopeRead, repository.DeviceScopeApprovals},
		})
		apResp, err := h.pub.GetElicitation(approvalsCtx, &turingv1.GetElicitationRequest{ElicitationId: pending.GetElicitationId()})
		if err != nil {
			t.Fatal(err)
		}
		if apResp.GetTargetUrl() != "https://auth.port.example:8443/oauth?state="+querySecret {
			t.Fatalf("approvals device target_url = %q, want full verified URL", apResp.GetTargetUrl())
		}

		// Zero plaintext leakage while pending even though peer embedded URL in message!
		if leaks, err := h.repo.MCPElicitationPlaintextLeakCount(ctx, querySecret); err != nil || leaks != 0 {
			t.Fatalf("pending plaintext leak count = (%d, %v), want (0, nil)", leaks, err)
		}

		if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
			ElicitationId: pending.GetElicitationId(), EgressAcknowledged: true, UrlCompleted: true,
		}); err != nil {
			t.Fatalf("SubmitElicitationResponse(inline task URL): %v", err)
		}
		if err := <-done; err != nil {
			t.Fatalf("CallTool inline task URL failed: %v", err)
		}
		mu.Lock()
		act, hasBody := gotAction, gotHasBody
		mu.Unlock()
		if act != mcpwire.ElicitationActionAccept || hasBody {
			t.Fatalf("inline tasks/update = (action=%q, hasContent=%v), want (accept, false)", act, hasBody)
		}
		if leaks, err := h.repo.MCPElicitationPlaintextLeakCount(ctx, querySecret); err != nil || leaks != 0 {
			t.Fatalf("post-terminal plaintext leak count = (%d, %v), want (0, nil)", leaks, err)
		}
	})

	t.Run("initial deferred input_required seals URL, redacts statusMessage, and supports Decline", func(t *testing.T) {
		const querySecret = "INIT_DEF_QUERY_SECRET_7201"
		var (
			mu         sync.Mutex
			declined   bool
			gotHasBody bool
		)
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			params, _ := req["params"].(map[string]any)
			switch req["method"] {
			case mcpwire.MethodServerDiscover:
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType": "complete", "supportedVersions": []string{mcpwire.ModernProtocolVersion},
					"capabilities": map[string]any{"tools": map[string]any{}, "extensions": map[string]any{mcpwire.TasksExtensionKey: map[string]any{}}},
				})
			case mcpwire.MethodToolsCall:
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":     "task",
					"taskId":         "init-def-task-1",
					"status":         mcpwire.TaskStatusInputRequired,
					"statusMessage":  "waiting on https://93.184.216.34/auth?state=" + querySecret,
					"pollIntervalMs": 2000,
					"inputRequests":  sampleURLInputRequests("ip_step", "https://93.184.216.34/auth?state="+querySecret, "Open public IP auth", "ext-ip-1"),
				})
			case mcpwire.MethodTasksUpdate:
				responses, _ := params["inputResponses"].(map[string]any)
				step, _ := responses["ip_step"].(map[string]any)
				mu.Lock()
				declined = step["action"] == mcpwire.ElicitationActionDecline
				_, gotHasBody = step["content"]
				mu.Unlock()
				respondJSONRPC(w, req["id"], map[string]any{"resultType": "complete"})
			}
		})

		h := newElicitHarness(t, handler, "lookup", "safe", true, true, true)
		h.svc.SetURLElicitationEnabled(true)
		ctx := context.Background()

		receipt, err := h.svc.CallTool(ctx, CallInput{
			ServerID: h.serverID, RunID: h.runID, ToolName: "lookup",
			Args: map[string]any{}, AssignmentAttemptID: h.attempt, ToolCallID: "tc_init_def_url",
		})
		if err != nil {
			t.Fatalf("CallTool initial deferred URL: %v", err)
		}
		opID, _ := receipt["operation_id"].(string)
		opResp, err := h.pub.GetRemoteOperation(ctx, &turingv1.GetRemoteOperationRequest{OperationId: opID})
		if err != nil {
			t.Fatal(err)
		}
		if opResp.GetPendingElicitationId() == "" || strings.Contains(opResp.GetStatusMessage(), querySecret) {
			t.Fatalf("unexpected initial deferred op: id=%q statusMsg=%q", opResp.GetPendingElicitationId(), opResp.GetStatusMessage())
		}
		elicitResp, err := h.pub.GetElicitation(ctx, &turingv1.GetElicitationRequest{ElicitationId: opResp.GetPendingElicitationId()})
		if err != nil {
			t.Fatal(err)
		}
		if elicitResp.GetTargetHost() != "93.184.216.34" {
			t.Fatalf("public IP literal target_host = %q, want 93.184.216.34", elicitResp.GetTargetHost())
		}
		if _, err := h.pub.DeclineElicitation(ctx, &turingv1.DeclineElicitationRequest{ElicitationId: elicitResp.GetElicitationId()}); err != nil {
			t.Fatalf("DeclineElicitation(deferred URL): %v", err)
		}
		mu.Lock()
		gotDec, hasBody := declined, gotHasBody
		mu.Unlock()
		if !gotDec || hasBody {
			t.Fatalf("deferred decline update = (declined=%v, hasBody=%v), want (true, false)", gotDec, hasBody)
		}
		if leaks, err := h.repo.MCPElicitationPlaintextLeakCount(ctx, querySecret); err != nil || leaks != 0 {
			t.Fatalf("initial deferred query secret leaked (%d, %v)", leaks, err)
		}
	})

	t.Run("deferred transient DNS blip retries and succeeds without false failure, and expiry purges sealed URL", func(t *testing.T) {
		const querySecret = "TRANSIENT_DNS_SECRET_7301"
		var dnsAttempts atomic.Int32
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			switch req["method"] {
			case mcpwire.MethodServerDiscover:
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType": "complete", "supportedVersions": []string{mcpwire.ModernProtocolVersion},
					"capabilities": map[string]any{"tools": map[string]any{}, "extensions": map[string]any{mcpwire.TasksExtensionKey: map[string]any{}}},
				})
			case mcpwire.MethodToolsCall:
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType": "task", "taskId": "dns-task-1", "status": mcpwire.TaskStatusWorking, "pollIntervalMs": 2000,
				})
			case mcpwire.MethodTasksGet:
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType": "complete", "taskId": "dns-task-1", "status": mcpwire.TaskStatusInputRequired, "pollIntervalMs": 2000,
					"inputRequests": sampleURLInputRequests("dns_step", "https://flaky.dns.example/oauth?s="+querySecret, "Authorize", "ext-dns"),
				})
			}
		})

		h := newElicitHarness(t, handler, "lookup", "safe", true, true, true)
		h.svc.SetURLElicitationEnabled(true)
		h.svc.SetElicitationWaitTTL(5 * time.Second)
		baseNow := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
		curNow := baseNow
		h.svc.nowFunc = func() time.Time { return curNow }
		h.svc.SetElicitationURLLookupIP(func(_ context.Context, _ string) ([]net.IPAddr, error) {
			if dnsAttempts.Add(1) == 1 {
				return nil, errors.New("temporary DNS lookup timeout")
			}
			return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
		})
		ctx := context.Background()

		receipt, err := h.svc.CallTool(ctx, CallInput{
			ServerID: h.serverID, RunID: h.runID, ToolName: "lookup",
			Args: map[string]any{}, AssignmentAttemptID: h.attempt, ToolCallID: "tc_dns_retry",
		})
		if err != nil {
			t.Fatal(err)
		}
		opID, _ := receipt["operation_id"].(string)
		if _, err := h.database.ExecContext(ctx, `UPDATE mcp_deferred_operations SET next_poll_at_ns = 0 WHERE id = ?`, opID); err != nil {
			t.Fatal(err)
		}
		// Poll 1: transient DNS error reschedules without failing op.
		if err := h.svc.PollDeferredOperationsOnce(ctx); err != nil {
			t.Fatal(err)
		}
		opAfter1, err := h.pub.GetRemoteOperation(ctx, &turingv1.GetRemoteOperationRequest{OperationId: opID})
		if err != nil {
			t.Fatal(err)
		}
		if opAfter1.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_WORKING {
			t.Fatalf("after transient DNS error op state = %v, want WORKING (rescheduled)", opAfter1.GetState())
		}

		// Poll 2: DNS succeeds -> creates pending URL elicitation.
		if _, err := h.database.ExecContext(ctx, `UPDATE mcp_deferred_operations SET next_poll_at_ns = 0 WHERE id = ?`, opID); err != nil {
			t.Fatal(err)
		}
		if err := h.svc.PollDeferredOperationsOnce(ctx); err != nil {
			t.Fatal(err)
		}
		opAfter2, err := h.pub.GetRemoteOperation(ctx, &turingv1.GetRemoteOperationRequest{OperationId: opID})
		if err != nil {
			t.Fatal(err)
		}
		if opAfter2.GetState() != turingv1.McpRemoteOperationState_MCP_REMOTE_OPERATION_STATE_WAITING_INPUT {
			t.Fatalf("after DNS recovery op state = %v, want WAITING_INPUT", opAfter2.GetState())
		}

		// Advance clock past TTL and run ExpirePendingElicitations -> purges sealed_target_url!
		curNow = baseNow.Add(10 * time.Second)
		if err := h.svc.ExpirePendingElicitations(ctx); err != nil {
			t.Fatal(err)
		}
		if sealed, err := h.repo.MCPElicitationSealedCount(ctx); err != nil || sealed != 0 {
			t.Fatalf("sealed count after expiry = (%d, %v), want (0, nil)", sealed, err)
		}
	})

	t.Run("credential drift before URL continuation audits url mode and sends nothing", func(t *testing.T) {
		var calls atomic.Int32
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			switch req["method"] {
			case mcpwire.MethodServerDiscover:
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType": "complete", "supportedVersions": []string{mcpwire.ModernProtocolVersion},
					"capabilities": map[string]any{"tools": map[string]any{}},
				})
			case mcpwire.MethodToolsCall:
				calls.Add(1)
				respondJSONRPC(w, req["id"], map[string]any{
					"resultType":    "input_required",
					"inputRequests": sampleURLInputRequests("drift_step", "https://auth.drift.example/oauth?s=DRIFT_SECRET_7401", "Authorize", "ext-drift"),
				})
			}
		})

		h := newElicitHarness(t, handler, "lookup", "safe", true, false, false)
		h.svc.SetURLElicitationEnabled(true)
		h.svc.SetElicitationURLLookupIP(func(context.Context, string) ([]net.IPAddr, error) {
			return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
		})
		ctx := context.Background()

		done := make(chan error, 1)
		go func() {
			_, err := h.svc.CallTool(ctx, CallInput{
				ServerID: h.serverID, RunID: h.runID, ToolName: "lookup",
				Args: map[string]any{}, AssignmentAttemptID: h.attempt, ToolCallID: "tc_url_drift",
			})
			done <- err
		}()

		var pending *turingv1.McpElicitationRequest
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			listed, err := h.pub.ListPendingElicitations(ctx, &turingv1.ListPendingElicitationsRequest{SessionId: h.session.SessionID})
			if err == nil && len(listed.GetElicitations()) == 1 {
				pending = listed.GetElicitations()[0]
				break
			}
			time.Sleep(15 * time.Millisecond)
		}
		if pending == nil {
			t.Fatal("timed out waiting for pending drift URL elicitation")
		}
		// Rotate server token to trigger credential drift.
		if _, err := h.pub.RotateMcpServerToken(ctx, &turingv1.RotateMcpServerTokenRequest{
			ServerId: h.serverID, BearerToken: "rotated-new-token",
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := h.pub.SubmitElicitationResponse(ctx, &turingv1.SubmitElicitationResponseRequest{
			ElicitationId: pending.GetElicitationId(), EgressAcknowledged: true, UrlCompleted: true,
		}); status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("submit after drift = %v, want FailedPrecondition", err)
		}
		if err := <-done; !errors.Is(err, repository.ErrMCPElicitationCustodyRevoked) {
			t.Fatalf("CallTool after drift = %v, want ErrMCPElicitationCustodyRevoked", err)
		}
		if calls.Load() != 1 {
			t.Fatalf("continuation was sent after credential drift: calls=%d", calls.Load())
		}
		var driftAudit int
		if err := h.database.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM audit_logs
			WHERE action = 'mcp.elicitation.refused'
			  AND instr(payload_json, '"mode":"url"') > 0
			  AND instr(payload_json, '"url_host":"auth.drift.example"') > 0
			  AND instr(payload_json, '"outcome":"refused"') > 0
			  AND instr(payload_json, '"reason":"destination_or_credential_drift"') > 0
		`).Scan(&driftAudit); err != nil {
			t.Fatal(err)
		}
		if driftAudit != 1 {
			t.Fatalf("expected 1 URL-mode credential-drift audit row, got %d", driftAudit)
		}
	})

	t.Run("mcpwire and internal/egress special-use IP classification parity", func(t *testing.T) {
		sampleIPs := []string{
			"0.0.0.1", "10.0.0.1", "100.64.0.1", "127.0.0.1", "169.254.169.254",
			"172.16.0.1", "192.0.0.1", "192.0.2.1", "192.88.99.1", "192.168.1.1",
			"198.18.0.1", "198.51.100.1", "203.0.113.1", "224.0.0.1", "240.0.0.1",
			"::1", "::ffff:127.0.0.1", "64:ff9b::1", "64:ff9b:1::1", "100::1",
			"100:0:0:1::1", "2001::1", "2001:db8::1", "2002::1", "3fff::1",
			"5f00::1", "fc00::1", "fe80::1", "ff02::1",
			"93.184.216.34", "1.1.1.1", "2606:2800:220:1:248:1893:25c8:1946",
		}
		for _, ipStr := range sampleIPs {
			ip := net.ParseIP(ipStr)
			egressPublic := backendegress.IsPublicIP(ip)
			hostLit := ipStr
			if strings.Contains(ipStr, ":") {
				hostLit = "[" + ipStr + "]"
			}
			_, wireErr := mcpwire.ValidateElicitationURLStructure("https://" + hostLit + "/oauth")
			wirePublic := wireErr == nil
			if wirePublic != egressPublic {
				t.Fatalf("IP %s parity mismatch: mcpwire=%v internal/egress=%v (err=%v)", ipStr, wirePublic, egressPublic, wireErr)
			}
		}
	})
}
