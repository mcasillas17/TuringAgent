package repository

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
)

func registerDeferredTestServer(t *testing.T, ctx context.Context, repo *Repository, name, rawURL string) (MCPServerRecord, [32]byte) {
	t.Helper()
	reg, err := repo.RegisterMCPServer(ctx, ImportedMCPServer{
		Name: name, URL: rawURL, Tier: MCPServerTierLocalContainer,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.SetMCPServerEnabled(ctx, reg.Server.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := repo.ReplaceMCPServerTools(ctx, reg.Server.ID, []MCPServerTool{
		{Name: name + ".job", Policy: "safe", SchemaJSON: `{"type":"object"}`},
	}); err != nil {
		t.Fatal(err)
	}
	credGen, _, _, err := repo.MCPServerCredentialGeneration(ctx, reg.Server.ID)
	if err != nil {
		t.Fatal(err)
	}
	return reg.Server, credGen
}

func createDeferredOpForFixture(
	t *testing.T,
	f delegationFixture,
	server MCPServerRecord,
	credGen [32]byte,
	toolCallID string,
	nowTime time.Time,
) MCPDeferredOperation {
	t.Helper()
	created, err := f.repo.CreateMCPDeferredOperation(f.ctx, CreateMCPDeferredOperationInput{
		OperationID:          ids.New("mcpop"),
		ParentRunID:          f.parent.RunID,
		ParentToolCallID:     toolCallID,
		DispatchAttemptID:    f.attempt,
		ArgsHash:             "sha256:args-" + toolCallID,
		MCPServerID:          server.ID,
		ServerName:           server.Name,
		ServerTier:           server.Tier,
		ToolName:             server.Name + ".job",
		ExpectedPolicy:       "safe",
		PinnedEndpoint:       server.URL,
		PinnedEndpointHost:   "peer.local",
		CredentialGeneration: credGen,
		AllowedMethods:       []string{"tasks/get", "tasks/cancel"},
		SealedTaskID:         []byte("sealed-opaque-bytes-" + toolCallID),
		PollIntervalMS:       5000,
		NextPollAt:           nowTime.Add(5 * time.Second),
		DeadlineAt:           nowTime.Add(30 * time.Minute),
		Now:                  nowTime,
	})
	if err != nil {
		t.Fatalf("CreateMCPDeferredOperation: %v", err)
	}
	return created.Operation
}

func TestDeferredOperationJoinExactlyOnceMixedWithSpecialistDelegation(t *testing.T) {
	f := newDelegationFixture(t)
	nowTime := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	server, credGen := registerDeferredTestServer(t, f.ctx, f.repo, "buildpeer", "http://127.0.0.1:9999/mcp")

	// Parent launches BOTH a specialist delegation and a deferred remote MCP op.
	child := f.delegate(t, "call_spec_1")
	op := createDeferredOpForFixture(t, f, server, credGen, "call_mcp_1", nowTime)

	// 1. Parent completes first -> no continuation yet (both child & op pending).
	parentDone := f.complete(t, f.parent.RunID, "I delegated research and kicked off the remote build.")
	if parentDone.ContinuationRunID != "" {
		t.Fatalf("parent completion queued premature continuation %q", parentDone.ContinuationRunID)
	}

	// 2. Specialist finishes -> still no continuation (remote MCP op still pending).
	f.startChild(t, child)
	childDone := f.complete(t, child.ChildRunID, "specialist findings: ready")
	if childDone.ContinuationRunID != "" {
		t.Fatalf("child completion queued premature continuation %q while MCP op still pending", childDone.ContinuationRunID)
	}

	// 3. Remote MCP operation completes -> EXACTLY ONE mixed continuation queued.
	finalized, err := f.repo.FinalizeMCPDeferredOperation(f.ctx, FinalizeMCPDeferredOperationInput{
		OperationID: op.ID,
		Status:      MCPDeferredStatusCompleted,
		ResultJSON:  `{"content":[{"type":"text","text":"build green"}]}`,
		Now:         nowTime.Add(10 * time.Second),
	})
	if err != nil {
		t.Fatalf("FinalizeMCPDeferredOperation: %v", err)
	}
	if finalized.ContinuationRunID == "" {
		t.Fatal("expected mixed continuation run to be queued when last deferred op finished")
	}

	// Verify both delegation.finished and mcp.operation.finished carry the same continuationRunId.
	var sawDelegFinished, sawOpFinished bool
	for _, ev := range finalized.Events {
		switch ev.Type {
		case "delegation.finished":
			sawDelegFinished = true
			if !strings.Contains(ev.PayloadJSON, finalized.ContinuationRunID) {
				t.Fatalf("delegation.finished missing continuationRunId: %s", ev.PayloadJSON)
			}
		case "mcp.operation.finished":
			sawOpFinished = true
			if !strings.Contains(ev.PayloadJSON, finalized.ContinuationRunID) {
				t.Fatalf("mcp.operation.finished missing continuationRunId: %s", ev.PayloadJSON)
			}
		}
	}
	if !sawDelegFinished || !sawOpFinished {
		t.Fatalf("expected both delegation.finished (%v) and mcp.operation.finished (%v)", sawDelegFinished, sawOpFinished)
	}

	// Verify exactly one continuation row exists and its join message holds both results.
	var contCount int
	if err := f.repo.db.QueryRowContext(f.ctx, `SELECT COUNT(*) FROM agent_runs WHERE continues_run_id = ?`, f.parent.RunID).Scan(&contCount); err != nil {
		t.Fatal(err)
	}
	if contCount != 1 {
		t.Fatalf("continuation count = %d, want 1", contCount)
	}
	joins := f.joinMessages(t)
	if len(joins) != 1 {
		t.Fatalf("join messages = %d, want 1", len(joins))
	}
	if !strings.Contains(joins[0].Content, "specialist findings: ready") || !strings.Contains(joins[0].Content, "build green") {
		t.Fatalf("mixed join content missing specialist or remote MCP result: %s", joins[0].Content)
	}

	// Attempting to finalize again is a no-op and never creates a second continuation.
	again, err := f.repo.FinalizeMCPDeferredOperation(f.ctx, FinalizeMCPDeferredOperationInput{
		OperationID: op.ID,
		Status:      MCPDeferredStatusFailed,
		ErrorCode:   "late_error",
		Now:         nowTime.Add(20 * time.Second),
	})
	if err != nil {
		t.Fatal(err)
	}
	if again.ContinuationRunID != "" || again.Operation.Status != MCPDeferredStatusCompleted {
		t.Fatalf("duplicate finalize mutated terminal op: %+v", again)
	}
}

func TestDeferredOperationJoinWaitsForParentCompletion(t *testing.T) {
	f := newDelegationFixture(t)
	nowTime := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	server, credGen := registerDeferredTestServer(t, f.ctx, f.repo, "fastpeer", "http://127.0.0.1:9998/mcp")

	op := createDeferredOpForFixture(t, f, server, credGen, "call_fast_1", nowTime)

	// Operation finishes BEFORE parent run completes -> no continuation yet.
	finalized, err := f.repo.FinalizeMCPDeferredOperation(f.ctx, FinalizeMCPDeferredOperationInput{
		OperationID: op.ID,
		Status:      MCPDeferredStatusCompleted,
		ResultJSON:  `{"ok":true}`,
		Now:         nowTime.Add(3 * time.Second),
	})
	if err != nil {
		t.Fatal(err)
	}
	if finalized.ContinuationRunID != "" {
		t.Fatalf("operation finalized while parent running queued continuation %q", finalized.ContinuationRunID)
	}

	// Now parent completes -> immediately joins into one continuation!
	parentDone := f.complete(t, f.parent.RunID, "Started the task.")
	if parentDone.ContinuationRunID == "" {
		t.Fatal("parent completion did not join already-finished deferred MCP operation")
	}
}

func TestParentFailureAbandonsDeferredOperationsAndSuppressesContinuation(t *testing.T) {
	f := newDelegationFixture(t)
	nowTime := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	server, credGen := registerDeferredTestServer(t, f.ctx, f.repo, "failpeer", "http://127.0.0.1:9997/mcp")

	op := createDeferredOpForFixture(t, f, server, credGen, "call_fail_1", nowTime)

	failed := f.fail(t, f.parent.RunID, runoutcome.NormalizeFailure(runoutcome.OriginProviderTransport, "model_stream_error", runoutcome.RetryClassNever))
	if failed.ContinuationRunID != "" {
		t.Fatalf("failed parent queued continuation %q", failed.ContinuationRunID)
	}

	got, err := f.repo.GetMCPDeferredOperation(f.ctx, op.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != MCPDeferredStatusUnknownOutcome || got.ErrorCode != "parent_run_ended" || !got.Joined {
		t.Fatalf("abandoned op = %+v, want unknown_outcome/parent_run_ended/joined", got)
	}

	// Verify sealed_task_id was purged from disk.
	var sealedLen int
	if err := f.repo.db.QueryRowContext(f.ctx, `SELECT COALESCE(length(sealed_task_id), 0) FROM mcp_deferred_operations WHERE id = ?`, op.ID).Scan(&sealedLen); err != nil {
		t.Fatal(err)
	}
	if sealedLen != 0 {
		t.Fatalf("sealed_task_id still holds %d bytes after abandonment", sealedLen)
	}

	// Abandonment must also emit a content-free mcp.operation.finished audit row.
	audits, err := f.repo.ListAuditRecords(f.ctx, AuditQuery{
		CorrelationID: sql.NullString{String: f.parent.RunID, Valid: true},
		Action:        sql.NullString{String: "mcp.operation.finished", Valid: true},
		Limit:         10,
	})
	if err != nil || len(audits) != 1 {
		t.Fatalf("abandonment mcp.operation.finished audits = (%d, %v), want 1", len(audits), err)
	}
	if audits[0].ActorType != "system" || audits[0].Target.String != op.ID {
		t.Fatalf("abandonment audit metadata = %+v, want actor=system target=%s", audits[0], op.ID)
	}
	if !strings.Contains(audits[0].PayloadJSON.String, `"status":"unknown_outcome"`) ||
		!strings.Contains(audits[0].PayloadJSON.String, `"errorCode":"parent_run_ended"`) {
		t.Fatalf("abandonment audit payload = %s", audits[0].PayloadJSON.String)
	}
}

func TestStaleWorkerCrashWithDeferredOperationFailsRunAsSideEffectUncertain(t *testing.T) {
	f := newDelegationFixture(t)
	nowTime := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	server, credGen := registerDeferredTestServer(t, f.ctx, f.repo, "crashpeer", "http://127.0.0.1:9996/mcp")

	op := createDeferredOpForFixture(t, f, server, credGen, "call_crash_1", nowTime)

	// Worker dies before reporting turn completion -> stale-lease recovery MUST
	// fail the parent run as side_effect_uncertain (never requeue / replay
	// tools/call!) and abandon the deferred operation.
	reconciled, err := f.repo.RecoverAssignmentWithLimit(f.ctx, Assignment{
		JobID:     f.parent.JobID,
		RunID:     f.parent.RunID,
		WorkerID:  "team-worker",
		AttemptID: f.attempt,
	}, 3)
	if err != nil {
		t.Fatalf("RecoverAssignmentWithLimit: %v", err)
	}
	if reconciled.Requeued {
		t.Fatal("stale recovery requeued a run that already persisted a deferred MCP operation")
	}
	state, err := f.repo.GetRunState(f.ctx, f.parent.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if state.Lifecycle != lifecycleFailed || state.OutcomeReason != string(runoutcome.ReasonSideEffectUncertain) {
		t.Fatalf("parent state = (%s, %s), want (failed, side_effect_uncertain)", state.Lifecycle, state.OutcomeReason)
	}
	got, err := f.repo.GetMCPDeferredOperation(f.ctx, op.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != MCPDeferredStatusUnknownOutcome || got.ErrorCode != "parent_run_ended" {
		t.Fatalf("deferred op after crash = %+v, want abandoned unknown_outcome", got)
	}
}

func TestDeferredOperationSessionDeletionFencesAndCascades(t *testing.T) {
	f := newDelegationFixture(t)
	nowTime := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	server, credGen := registerDeferredTestServer(t, f.ctx, f.repo, "delpeer", "http://127.0.0.1:9995/mcp")

	op := createDeferredOpForFixture(t, f, server, credGen, "call_del_1", nowTime)
	f.complete(t, f.parent.RunID, "waiting on remote op")

	if _, err := f.repo.BeginSessionDeletion(f.ctx, f.parent.SessionID); err != nil {
		t.Fatalf("BeginSessionDeletion: %v", err)
	}

	// Claim must skip withdrawing session immediately.
	claimed, err := f.repo.ClaimDueMCPDeferredOperations(f.ctx, "poller-1", nowTime.Add(10*time.Second), time.Minute, 8, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(claimed) != 0 {
		t.Fatalf("claimed %d ops for deleting session, want 0", len(claimed))
	}

	// Custody check must report SessionDeleting.
	check, err := f.repo.VerifyMCPDeferredOperationCustody(f.ctx, op.ID, "tasks/get", nowTime.Add(10*time.Second), false)
	if err != nil {
		t.Fatal(err)
	}
	if check.Authorized || !check.SessionDeleting {
		t.Fatalf("custody check = %+v, want SessionDeleting=true", check)
	}

	// Late Finalize must commit nothing and emit no events.
	res, err := f.repo.FinalizeMCPDeferredOperation(f.ctx, FinalizeMCPDeferredOperationInput{
		OperationID: op.ID,
		Status:      MCPDeferredStatusCompleted,
		ResultJSON:  `{"late":true}`,
		Now:         nowTime.Add(11 * time.Second),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Events) != 0 || res.ContinuationRunID != "" {
		t.Fatalf("late finalize during deletion wrote events/continuation: %+v", res)
	}

	// Advancing deletion cascade-removes the row completely.
	receipt, err := f.repo.AdvanceSessionDeletion(f.ctx, f.parent.SessionID, nil)
	if err != nil || receipt.State != "completed" {
		t.Fatalf("AdvanceSessionDeletion = %+v, %v", receipt, err)
	}
	var remaining int
	if err := f.repo.db.QueryRowContext(f.ctx, `SELECT COUNT(*) FROM mcp_deferred_operations WHERE id = ?`, op.ID).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatalf("remaining rows after cascade = %d, want 0", remaining)
	}
}

func TestSessionWithDeferredOperationRequiresProtocolV1OnSubsequentTurns(t *testing.T) {
	f := newDelegationFixture(t)
	nowTime := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	server, credGen := registerDeferredTestServer(t, f.ctx, f.repo, "v1peer", "http://127.0.0.1:9994/mcp")

	_ = createDeferredOpForFixture(t, f, server, credGen, "call_v1_1", nowTime)
	has, err := f.repo.SessionHasDelegations(f.ctx, f.parent.SessionID)
	if err != nil || !has {
		t.Fatalf("SessionHasDelegations = (%v, %v), want (true, nil)", has, err)
	}

	var observedMin int
	_, err = f.repo.EnqueueUserMessage(f.ctx, EnqueueUserMessageInput{
		SessionID:     f.parent.SessionID,
		Content:       "next turn",
		AgentID:       "general_assistant",
		ModelProvider: "ollama",
		Model:         "llama3.2",
		ValidateRouting: func(_ context.Context, route RoutingRequirements) error {
			observedMin = route.MinimumTeamProtocolVersion
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if observedMin != 1 {
		t.Fatalf("subsequent turn MinimumTeamProtocolVersion = %d, want 1", observedMin)
	}
}

func TestCompetingPollersLeaseAndConcurrencyBounds(t *testing.T) {
	f := newDelegationFixture(t)
	nowTime := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	s1, g1 := registerDeferredTestServer(t, f.ctx, f.repo, "srv1", "http://127.0.0.1:9991/mcp")
	s2, g2 := registerDeferredTestServer(t, f.ctx, f.repo, "srv2", "http://127.0.0.1:9992/mcp")

	_ = createDeferredOpForFixture(t, f, s1, g1, "call_s1_a", nowTime)
	_ = createDeferredOpForFixture(t, f, s1, g1, "call_s1_b", nowTime)
	_ = createDeferredOpForFixture(t, f, s2, g2, "call_s2_a", nowTime)

	due := nowTime.Add(10 * time.Second)

	// maxGlobal=2, maxPerServer=1 -> poller-a gets 1 from srv1 and 1 from srv2.
	claimA, err := f.repo.ClaimDueMCPDeferredOperations(f.ctx, "poller-a", due, 30*time.Second, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(claimA) != 2 {
		t.Fatalf("poller-a claimed %d ops, want 2", len(claimA))
	}
	if claimA[0].MCPServerID == claimA[1].MCPServerID {
		t.Fatalf("poller-a violated maxPerServer=1: %+v", claimA)
	}

	// Competing poller-b sees active leases hitting maxGlobal=2 -> gets 0!
	claimB, err := f.repo.ClaimDueMCPDeferredOperations(f.ctx, "poller-b", due.Add(1*time.Second), 30*time.Second, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(claimB) != 0 {
		t.Fatalf("competing poller-b claimed %d ops while maxGlobal=2 full, want 0", len(claimB))
	}

	// Even with maxGlobal=8, srv1's second op is still held back by maxPerServer=1!
	claimB2, err := f.repo.ClaimDueMCPDeferredOperations(f.ctx, "poller-b", due.Add(1*time.Second), 30*time.Second, 8, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(claimB2) != 0 {
		t.Fatalf("competing poller-b claimed %d ops while srv1 at maxPerServer=1, want 0", len(claimB2))
	}

	// Once leases expire, poller-b can claim cleanly.
	claimAfterExpiry, err := f.repo.ClaimDueMCPDeferredOperations(f.ctx, "poller-b", due.Add(35*time.Second), 30*time.Second, 8, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(claimAfterExpiry) != 3 {
		t.Fatalf("poller-b after lease expiry claimed %d ops, want 3", len(claimAfterExpiry))
	}
}
