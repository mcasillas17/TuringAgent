package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
)

func TestApprovalDeliveryLedgerKeyUpsertAndGenerationFence(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	defer func() { _ = database.Close() }()
	repo := New(database)

	enqueued := enqueueAndClaimApprovalTestRun(t, ctx, repo, database, "worker-deliv", "att-deliv-1", 2)
	approval, _, err := repo.CreateApprovalWithEvent(ctx, enqueued.RunID, "", "general_assistant",
		"files.create", `{"path":"a.txt"}`, "sha256:deliv", time.Now().Add(time.Hour).UTC().Format(time.RFC3339Nano))
	if err != nil {
		t.Fatalf("CreateApprovalWithEvent: %v", err)
	}
	waitingState, err := repo.GetRunState(ctx, enqueued.RunID)
	if err != nil {
		t.Fatal(err)
	}

	// Approving atomically writes one delivery ledger row keyed by
	// (approval_id, run_id, assignment_id, attempt, state_version).
	if _, err := repo.ApproveApprovalWithEvent(ctx, approval.ApprovalID, "jwt-secret-token", sql.NullString{}, ""); err != nil {
		t.Fatalf("ApproveApprovalWithEvent: %v", err)
	}
	rec, err := repo.GetApprovalDelivery(ctx, approval.ApprovalID)
	if err != nil {
		t.Fatalf("GetApprovalDelivery: %v", err)
	}
	if rec.Key.ApprovalID != approval.ApprovalID ||
		rec.Key.RunID != enqueued.RunID ||
		rec.Key.AssignmentID != "att-deliv-1" ||
		rec.Key.Attempt != 2 ||
		rec.Key.StateVersion != waitingState.StateVersion {
		t.Fatalf("delivery key = %+v, want approval=%s run=%s att=att-deliv-1 attempt=2 version=%d",
			rec.Key, approval.ApprovalID, enqueued.RunID, waitingState.StateVersion)
	}
	if rec.Generation != 1 || rec.ApprovalStatus != "approved" || rec.DeliveryStatus != ApprovalDeliveryPending {
		t.Fatalf("delivery state = gen:%d approval:%s delivery:%s", rec.Generation, rec.ApprovalStatus, rec.DeliveryStatus)
	}
	if rec.ApprovalToken != "jwt-secret-token" {
		t.Fatalf("live joined approval token = %q, want jwt-secret-token", rec.ApprovalToken)
	}

	// F21: deferral (no waiter connected) increments deferred_count and NEVER
	// increments failed_attempts.
	for i := 1; i <= 3; i++ {
		ok, err := repo.DeferApprovalDelivery(ctx, approval.ApprovalID, rec.Generation, rec.Key.StateVersion)
		if err != nil || !ok {
			t.Fatalf("DeferApprovalDelivery #%d = %v, %v; want true, nil", i, ok, err)
		}
	}
	rec, err = repo.GetApprovalDelivery(ctx, approval.ApprovalID)
	if err != nil {
		t.Fatal(err)
	}
	if rec.DeferredCount != 3 || rec.FailedAttempts != 0 || rec.DeliveryStatus != ApprovalDeliveryPending {
		t.Fatalf("after 3 deferrals: deferred=%d failed=%d status=%s; want 3, 0, pending",
			rec.DeferredCount, rec.FailedAttempts, rec.DeliveryStatus)
	}

	// F21: a newer state_version (expiring the approved decision) supersedes
	// the existing row, bumps generation, and resets counters — and an older
	// in-flight attempt (generation=1, old state_version) cannot mutate or
	// remove the newer generation.
	oldGen := rec.Generation
	oldVer := rec.Key.StateVersion
	if _, err := repo.ExpireApprovalWithEvent(ctx, approval.ApprovalID, ""); err != nil {
		t.Fatalf("ExpireApprovalWithEvent: %v", err)
	}
	newer, err := repo.GetApprovalDelivery(ctx, approval.ApprovalID)
	if err != nil {
		t.Fatal(err)
	}
	if newer.Generation <= oldGen || newer.Key.StateVersion <= oldVer || newer.ApprovalStatus != "expired" || newer.DeliveryStatus != ApprovalDeliveryPending {
		t.Fatalf("superseded delivery = %+v, want gen>%d version>%d expired/pending", newer, oldGen, oldVer)
	}
	if newer.FailedAttempts != 0 || newer.DeferredCount != 0 {
		t.Fatalf("newer generation kept stale counts: failed=%d deferred=%d", newer.FailedAttempts, newer.DeferredCount)
	}

	// Every mutation attempted by the stale in-flight generation MUST fail to
	// match (0 rows affected) and leave generation=2 completely untouched.
	if ok, err := repo.MarkApprovalDeliverySent(ctx, approval.ApprovalID, oldGen, oldVer); err != nil || ok {
		t.Fatalf("stale MarkApprovalDeliverySent = %v, %v; want false, nil", ok, err)
	}
	if ok, err := repo.MarkApprovalDeliveryDelivered(ctx, approval.ApprovalID, oldGen, oldVer); err != nil || ok {
		t.Fatalf("stale MarkApprovalDeliveryDelivered = %v, %v; want false, nil", ok, err)
	}
	if ok, err := repo.DeferApprovalDelivery(ctx, approval.ApprovalID, oldGen, oldVer); err != nil || ok {
		t.Fatalf("stale DeferApprovalDelivery = %v, %v; want false, nil", ok, err)
	}
	if ok, err := repo.RecordApprovalDeliveryFailure(ctx, approval.ApprovalID, oldGen, oldVer, "stream_send_failed"); err != nil || ok {
		t.Fatalf("stale RecordApprovalDeliveryFailure = %v, %v; want false, nil", ok, err)
	}
	if ok, err := repo.MarkApprovalDeliveryGone(ctx, approval.ApprovalID, oldGen, oldVer, "waiter_gone"); err != nil || ok {
		t.Fatalf("stale MarkApprovalDeliveryGone = %v, %v; want false, nil", ok, err)
	}
	afterStale, err := repo.GetApprovalDelivery(ctx, approval.ApprovalID)
	if err != nil {
		t.Fatal(err)
	}
	if afterStale.Generation != newer.Generation || afterStale.DeliveryStatus != ApprovalDeliveryPending || afterStale.FailedAttempts != 0 || afterStale.DeferredCount != 0 {
		t.Fatalf("stale attempt disturbed newer generation: got %+v, want %+v", afterStale, newer)
	}

	// Marking typed 'gone' produces a content-free record that is never listed
	// as deliverable again.
	if ok, err := repo.MarkApprovalDeliveryGone(ctx, approval.ApprovalID, newer.Generation, newer.Key.StateVersion, "waiter_gone"); err != nil || !ok {
		t.Fatalf("MarkApprovalDeliveryGone = %v, %v; want true, nil", ok, err)
	}
	deliverable, err := repo.ListDeliverableApprovalDeliveries(ctx, time.Now().UTC().Add(time.Hour), 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(deliverable) != 0 {
		t.Fatalf("deliverable count after gone = %d, want 0", len(deliverable))
	}
	gone, err := repo.GetApprovalDelivery(ctx, approval.ApprovalID)
	if err != nil {
		t.Fatal(err)
	}
	if gone.DeliveryStatus != ApprovalDeliveryGone || gone.LastErrorCode != "waiter_gone" || gone.ApprovalToken != "" {
		t.Fatalf("gone record = %+v, want gone / waiter_gone / empty token", gone)
	}
}

func TestApprovalDeliveryConfirmedByResumeAndSupersededByCancel(t *testing.T) {
	ctx := context.Background()
	t.Run("resume_confirms_delivery", func(t *testing.T) {
		database := openTestDB(t)
		defer func() { _ = database.Close() }()
		repo := New(database)
		enqueued := enqueueAndClaimApprovalTestRun(t, ctx, repo, database, "worker-resume", "att-resume", 1)
		approval, _, err := repo.CreateApprovalWithEvent(ctx, enqueued.RunID, "", "general_assistant",
			"files.create", `{}`, "sha256:r", time.Now().Add(time.Hour).UTC().Format(time.RFC3339Nano))
		if err != nil {
			t.Fatal(err)
		}
		waiting, err := repo.GetRunState(ctx, enqueued.RunID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.ApproveApprovalWithEvent(ctx, approval.ApprovalID, "tok", sql.NullString{}, ""); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.ResumeApprovedRun(ctx, ResumeApprovedRunInput{
			RunID: enqueued.RunID, ApprovalID: approval.ApprovalID,
			WorkerID: "worker-resume", AssignmentAttemptID: "att-resume",
			ExpectedStateVersion: waiting.StateVersion,
		}); err != nil {
			t.Fatalf("ResumeApprovedRun: %v", err)
		}
		rec, err := repo.GetApprovalDelivery(ctx, approval.ApprovalID)
		if err != nil {
			t.Fatal(err)
		}
		if rec.DeliveryStatus != ApprovalDeliveryDelivered || rec.DeliveredAt == "" {
			t.Fatalf("delivery after resume = %+v, want delivered with timestamp", rec)
		}
	})

	t.Run("cancel_supersedes_pending_approved_delivery", func(t *testing.T) {
		database := openTestDB(t)
		defer func() { _ = database.Close() }()
		repo := New(database)
		enqueued := enqueueAndClaimApprovalTestRun(t, ctx, repo, database, "worker-cancel", "att-cancel", 1)
		approval, _, err := repo.CreateApprovalWithEvent(ctx, enqueued.RunID, "", "general_assistant",
			"files.create", `{}`, "sha256:c", time.Now().Add(time.Hour).UTC().Format(time.RFC3339Nano))
		if err != nil {
			t.Fatal(err)
		}
		waiting, err := repo.GetRunState(ctx, enqueued.RunID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.ApproveApprovalWithEvent(ctx, approval.ApprovalID, "tok", sql.NullString{}, ""); err != nil {
			t.Fatal(err)
		}
		before, err := repo.GetApprovalDelivery(ctx, approval.ApprovalID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.CancelRunCanonical(ctx, CancelRunInput{
			RunID: enqueued.RunID, ExpectedStateVersion: waiting.StateVersion,
			Cancellation: runoutcome.AbandonedCancellation(),
		}); err != nil {
			t.Fatalf("CancelRunCanonical: %v", err)
		}
		after, err := repo.GetApprovalDelivery(ctx, approval.ApprovalID)
		if err != nil {
			t.Fatal(err)
		}
		if after.DeliveryStatus != ApprovalDeliverySuperseded || after.Generation != before.Generation+1 {
			t.Fatalf("delivery after cancel = %+v, want superseded at gen %d", after, before.Generation+1)
		}
		// Single consumption also remains refused after cancel.
		if _, err := repo.ConsumeApprovalWithEvent(ctx, approval.ApprovalID, ""); err == nil {
			t.Fatal("ConsumeApprovalWithEvent succeeded after cancel")
		}
	})

	t.Run("consume_confirms_and_blocks_duplicate", func(t *testing.T) {
		database := openTestDB(t)
		defer func() { _ = database.Close() }()
		repo := New(database)
		enqueued := enqueueAndClaimApprovalTestRun(t, ctx, repo, database, "worker-consume", "att-consume", 1)
		approval, _, err := repo.CreateApprovalWithEvent(ctx, enqueued.RunID, "", "general_assistant",
			"files.create", `{}`, "sha256:k", time.Now().Add(time.Hour).UTC().Format(time.RFC3339Nano))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.ApproveApprovalWithEvent(ctx, approval.ApprovalID, "tok", sql.NullString{}, ""); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.ConsumeApprovalWithEvent(ctx, approval.ApprovalID, ""); err != nil {
			t.Fatalf("first ConsumeApprovalWithEvent: %v", err)
		}
		if _, err := repo.ConsumeApprovalWithEvent(ctx, approval.ApprovalID, ""); !errors.Is(err, ErrApprovalAlreadyConsumed) {
			t.Fatalf("duplicate ConsumeApprovalWithEvent err = %v, want ErrApprovalAlreadyConsumed", err)
		}
		rec, err := repo.GetApprovalDelivery(ctx, approval.ApprovalID)
		if err != nil {
			t.Fatal(err)
		}
		if rec.DeliveryStatus != ApprovalDeliveryDelivered {
			t.Fatalf("delivery after consume = %q, want delivered", rec.DeliveryStatus)
		}
	})
}

func enqueueAndClaimApprovalTestRun(t *testing.T, ctx context.Context, repo *Repository, database interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, workerID string, attemptID string, attempt int) EnqueueUserMessageResult {
	t.Helper()
	session, err := repo.CreateSession(ctx, "delivery ledger session")
	if err != nil {
		t.Fatal(err)
	}
	enqueued, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "hello", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkRunRunning(ctx, enqueued.RunID); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		UPDATE agent_runs SET worker_id = ?, execution_attempt_id = ?, execution_active = 1 WHERE id = ?;
		UPDATE jobs SET assignment_attempt_id = ?, attempt = ? WHERE run_id = ?;
	`, workerID, attemptID, enqueued.RunID, attemptID, attempt, enqueued.RunID); err != nil {
		t.Fatal(err)
	}
	return enqueued
}

func TestAuthorizeToolCallWithApprovalEnforcesToolSelectionInTx(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	defer func() { _ = database.Close() }()
	repo := New(database)

	enqueued := enqueueAndClaimApprovalTestRun(t, ctx, repo, database, "worker-sel", "att-sel", 1)
	if _, err := database.ExecContext(ctx, `
		UPDATE jobs
		SET payload_json = json_set(payload_json, '$.enforceSelectedTools', json('true'), '$.selectedTools', json('["system/system.time"]'))
		WHERE id = ?
	`, enqueued.JobID); err != nil {
		t.Fatal(err)
	}
	st, err := repo.GetRunState(ctx, enqueued.RunID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = repo.AuthorizeToolCallWithApproval(ctx, ToolCallApprovalAuthInput{
		ToolCall:           ToolCallRecord{ToolCallID: "call_disallowed", RunID: enqueued.RunID},
		AgentID:            "general_assistant",
		ServerName:         "files",
		ToolName:           "files.update",
		ArgsJSON:           `{"path":"a.txt"}`,
		ArgsHash:           "sha256:disallowed",
		ExpiresAt:          time.Now().Add(time.Hour).UTC().Format(time.RFC3339Nano),
		StartedEvent:       ToolCallBeforeEvent{SessionID: enqueued.SessionID, TraceID: enqueued.TraceID, Type: "tool.call.started", PayloadJSON: `{"toolCallId":"call_disallowed"}`},
		Fence:              ToolAuthorizationFence{ExpectedStateVersion: st.StateVersion, WorkerID: "worker-sel", AssignmentAttemptID: "att-sel"},
		CheckToolSelection: true,
	})
	if !errors.Is(err, ErrToolNotSelected) {
		t.Fatalf("AuthorizeToolCallWithApproval err = %v, want ErrToolNotSelected", err)
	}
	var toolCount, approvalCount int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM tool_calls WHERE run_id = ?`, enqueued.RunID).Scan(&toolCount); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM approvals WHERE run_id = ?`, enqueued.RunID).Scan(&approvalCount); err != nil {
		t.Fatal(err)
	}
	if toolCount != 0 || approvalCount != 0 {
		t.Fatalf("disallowed selection leaked rows: tool_calls=%d approvals=%d", toolCount, approvalCount)
	}
}
