package runtime

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

// TestLostPostCommitApprovalNotificationRecoversAndResumesExactWaiter proves
// TUR-024's primary acceptance scenario: when an approval decision commits in
// SQLite and its immediate post-commit notification is lost, the durable
// delivery ledger recovers and delivers RuntimeApprovalUpdated (carrying full
// waiter identity) to the exact matching worker so Ready/Accepted resumes the
// run and marks the delivery delivered.
func TestLostPostCommitApprovalNotificationRecoversAndResumesExactWaiter(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	fixture := newApprovalResumeFixture(t, h, "worker-recover-lost", "lost post-commit notification")

	// newApprovalResumeFixture called repo.ApproveApprovalWithEvent directly
	// without calling NotifyApprovalUpdated — simulating a lost post-commit
	// notification (e.g. crash or transient error right after DB commit).
	rec, err := h.repo.GetApprovalDelivery(ctx, fixture.approvalID)
	if err != nil {
		t.Fatalf("GetApprovalDelivery: %v", err)
	}
	if rec.DeliveryStatus != repository.ApprovalDeliveryPending {
		t.Fatalf("initial delivery status = %q, want pending", rec.DeliveryStatus)
	}

	// Recovery sweep delivers the persisted approval decision to the exact
	// waiting worker stream.
	if err := h.service.DeliverPendingApprovalDecisions(ctx); err != nil {
		t.Fatalf("DeliverPendingApprovalDecisions: %v", err)
	}
	pushed := approvalResumeCommand(t, fixture.stream, func(cmd *turingv1.RuntimeCommand) bool {
		return cmd.GetApprovalUpdated() != nil
	}).GetApprovalUpdated()
	if pushed.GetApprovalId() != fixture.approvalID ||
		pushed.GetStatus() != "approved" ||
		pushed.GetApprovalToken() != "approval-token" ||
		pushed.GetRunId() != fixture.runID ||
		pushed.GetAssignmentAttemptId() != fixture.job.GetAssignmentAttemptId() ||
		pushed.GetAttempt() != fixture.job.GetAttempt() ||
		pushed.GetStateVersion() != fixture.waiting.StateVersion {
		t.Fatalf("pushed approval updated = %+v, want exact waiter identity for run=%s att=%s attempt=%d v=%d",
			pushed, fixture.runID, fixture.job.GetAssignmentAttemptId(), fixture.job.GetAttempt(), fixture.waiting.StateVersion)
	}

	// Wait until sendTrackedApprovalDelivery marks the ledger 'sent'.
	waitForDeliveryStatus(t, h, fixture.approvalID, repository.ApprovalDeliverySent)

	// Worker completes Ready -> Accepted handshake; ResumeApprovedRun marks
	// the delivery durably 'delivered'.
	fixture.sendReady(t, fixture.ready())
	_ = approvalResumeCommand(t, fixture.stream, func(cmd *turingv1.RuntimeCommand) bool {
		return cmd.GetApprovalResumeAccepted() != nil
	})
	waitForDeliveryStatus(t, h, fixture.approvalID, repository.ApprovalDeliveryDelivered)
}

// TestUnconfirmedSentApprovalRedeliversAfterCooldownAndNotBefore proves that
// if stream.Send returns nil but the worker never confirms via Ready (e.g.
// dropped frame), the ledger redelivers idempotently once the redelivery
// cooldown elapses and does not spam duplicates before it.
func TestUnconfirmedSentApprovalRedeliversAfterCooldownAndNotBefore(t *testing.T) {
	h := newHarnessWithDispatch(t, DispatchConfig{ApprovalRedeliveryInterval: 2 * time.Second})
	now := time.Now().UTC()
	h.service.queueNow = func() time.Time { return now }

	ctx := context.Background()
	fixture := newApprovalResumeFixture(t, h, "worker-redeliver-cooldown", "redeliver after cooldown")

	// First delivery moves row to 'sent'.
	if err := h.service.DeliverPendingApprovalDecisions(ctx); err != nil {
		t.Fatalf("first DeliverPendingApprovalDecisions: %v", err)
	}
	_ = approvalResumeCommand(t, fixture.stream, func(cmd *turingv1.RuntimeCommand) bool {
		return cmd.GetApprovalUpdated() != nil
	})
	waitForDeliveryStatus(t, h, fixture.approvalID, repository.ApprovalDeliverySent)

	// Before cooldown elapses, a second sweep does NOT duplicate-send.
	now = now.Add(500 * time.Millisecond)
	if err := h.service.DeliverPendingApprovalDecisions(ctx); err != nil {
		t.Fatalf("pre-cooldown DeliverPendingApprovalDecisions: %v", err)
	}
	select {
	case cmd := <-fixture.stream.commands:
		t.Fatalf("unexpected pre-cooldown command: %+v", cmd)
	case <-time.After(50 * time.Millisecond):
	}

	// Past cooldown, the orchestrator redelivers idempotently.
	now = now.Add(3 * time.Second)
	if err := h.service.DeliverPendingApprovalDecisions(ctx); err != nil {
		t.Fatalf("post-cooldown DeliverPendingApprovalDecisions: %v", err)
	}
	redelivered := approvalResumeCommand(t, fixture.stream, func(cmd *turingv1.RuntimeCommand) bool {
		return cmd.GetApprovalUpdated() != nil
	}).GetApprovalUpdated()
	if redelivered.GetApprovalId() != fixture.approvalID || redelivered.GetApprovalToken() != "approval-token" {
		t.Fatalf("redelivered command = %+v", redelivered)
	}
}

// TestApprovalDeliveryHeartbeatRecoversLostNotification proves that an
// ordinary worker heartbeat also recovers a lost approval notification for a
// run that worker holds.
func TestApprovalDeliveryHeartbeatRecoversLostNotification(t *testing.T) {
	h := newHarness(t)
	fixture := newApprovalResumeFixture(t, h, "worker-hb-recover", "heartbeat recovers approval")

	fixture.stream.updates <- &turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_Heartbeat{
			Heartbeat: &turingv1.RuntimeHeartbeat{WorkerId: fixture.workerID},
		},
	}

	pushed := approvalResumeCommand(t, fixture.stream, func(cmd *turingv1.RuntimeCommand) bool {
		return cmd.GetApprovalUpdated() != nil
	}).GetApprovalUpdated()
	if pushed.GetApprovalId() != fixture.approvalID || pushed.GetApprovalToken() != "approval-token" {
		t.Fatalf("heartbeat-recovered approval = %+v", pushed)
	}
}

// TestApprovalDeliveryMatchesExactWaiterAndDefersWithoutFailureCount proves
// two F21 properties together:
//  1. A connected worker holding a DIFFERENT assignment_id never receives the
//     approval decision.
//  2. When no matching waiter is connected, delivery is deferred
//     (deferred_count increments, failed_attempts stays 0).
func TestApprovalDeliveryMatchesExactWaiterAndDefersWithoutFailureCount(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	fixture := newApprovalResumeFixture(t, h, "worker-mismatch", "mismatch waiter")

	// Simulate the connected worker holding a different assignment_id for the
	// same run (e.g. stale vs replacement attempt).
	connected := fixture.connectedWorker(t)
	connected.mu.Lock()
	held := connected.assignments[fixture.runID]
	held.attemptID = "att_different_waiter"
	connected.assignments[fixture.runID] = held
	connected.mu.Unlock()

	if err := h.service.DeliverPendingApprovalDecisions(ctx); err != nil {
		t.Fatalf("DeliverPendingApprovalDecisions: %v", err)
	}
	select {
	case cmd := <-fixture.stream.commands:
		t.Fatalf("wrong waiter unexpectedly received command: %+v", cmd)
	case <-time.After(50 * time.Millisecond):
	}
	rec, err := h.repo.GetApprovalDelivery(ctx, fixture.approvalID)
	if err != nil {
		t.Fatal(err)
	}
	if rec.DeferredCount != 1 || rec.FailedAttempts != 0 || rec.DeliveryStatus != repository.ApprovalDeliveryPending {
		t.Fatalf("delivery after mismatched waiter = deferred:%d failed:%d status:%s, want 1/0/pending",
			rec.DeferredCount, rec.FailedAttempts, rec.DeliveryStatus)
	}
}

// TestNewerStateVersionSupersedesInFlightApprovalDelivery proves F21's core
// concurrency invariant end-to-end on a live worker stream: while an approved
// delivery (gen 1, v3) is blocked inside stream.Send, expiring the approval
// commits a newer state_version (gen 2, v4). When the blocked gen-1 send
// unblocks (returning nil or error), it CANNOT overwrite or remove gen 2, and
// gen 2 is delivered cleanly.
func TestNewerStateVersionSupersedesInFlightApprovalDelivery(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	fixture := newApprovalResumeFixture(t, h, "worker-supersede", "supersede in flight")

	entered, release := fixture.stream.gateCommand(func(cmd *turingv1.RuntimeCommand) bool {
		u := cmd.GetApprovalUpdated()
		return u != nil && u.GetStatus() == "approved"
	})

	if err := h.service.DeliverPendingApprovalDecisions(ctx); err != nil {
		t.Fatalf("DeliverPendingApprovalDecisions gen1: %v", err)
	}
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for gen-1 approval send to enter stream.Send")
	}

	// While gen-1 is in flight inside stream.Send, expire the approval —
	// committing a newer state_version and generation=2 ('expired', pending).
	if _, err := h.repo.ExpireApprovalWithEvent(ctx, fixture.approvalID, ""); err != nil {
		t.Fatalf("ExpireApprovalWithEvent: %v", err)
	}
	gen2, err := h.repo.GetApprovalDelivery(ctx, fixture.approvalID)
	if err != nil {
		t.Fatal(err)
	}
	if gen2.Generation <= 1 || gen2.ApprovalStatus != "expired" || gen2.DeliveryStatus != repository.ApprovalDeliveryPending {
		t.Fatalf("gen2 before release = %+v, want gen>1 expired pending", gen2)
	}

	// Release the older gen-1 send. Its completion MUST NOT mark gen-2 as sent
	// or delivered!
	close(release)
	_ = approvalResumeCommand(t, fixture.stream, func(cmd *turingv1.RuntimeCommand) bool {
		u := cmd.GetApprovalUpdated()
		return u != nil && u.GetStatus() == "approved"
	})
	// Give sendTrackedApprovalDelivery a moment to run its post-Send DB update.
	time.Sleep(50 * time.Millisecond)

	stillGen2, err := h.repo.GetApprovalDelivery(ctx, fixture.approvalID)
	if err != nil {
		t.Fatal(err)
	}
	if stillGen2.Generation != gen2.Generation || stillGen2.DeliveryStatus != repository.ApprovalDeliveryPending || stillGen2.ApprovalStatus != "expired" {
		t.Fatalf("gen-1 completion disturbed gen-2: got %+v", stillGen2)
	}

	// Delivering pending decisions now pushes gen-2 ('expired') and marks it
	// delivered once stream.Send completes.
	if err := h.service.DeliverPendingApprovalDecisions(ctx); err != nil {
		t.Fatalf("DeliverPendingApprovalDecisions gen2: %v", err)
	}
	expiredCmd := approvalResumeCommand(t, fixture.stream, func(cmd *turingv1.RuntimeCommand) bool {
		u := cmd.GetApprovalUpdated()
		return u != nil && u.GetStatus() == "expired"
	}).GetApprovalUpdated()
	if expiredCmd.GetStateVersion() != gen2.Key.StateVersion || expiredCmd.GetApprovalToken() != "" {
		t.Fatalf("gen-2 expired command = %+v, want version=%d and empty token", expiredCmd, gen2.Key.StateVersion)
	}
	waitForDeliveryStatus(t, h, fixture.approvalID, repository.ApprovalDeliveryDelivered)
}

// TestOrchestratorRestartRecoversPersistedPendingApprovalDelivery proves that
// a brand-new runtime.Server opened against the same SQLite database recovers
// a pending approval decision committed before the restart.
func TestOrchestratorRestartRecoversPersistedPendingApprovalDelivery(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	enqueued := h.enqueueRun(t, "restart recovery")

	// Start server 1, assign run to worker, create + approve approval without
	// delivering notification.
	fixture1 := connectApprovalResumeWorker(t, h, "worker-restart")
	assigned := approvalResumeCommand(t, fixture1.stream, func(cmd *turingv1.RuntimeCommand) bool {
		job := cmd.GetRunAssigned()
		return job != nil && job.GetRunId() == enqueued.RunID
	}).GetRunAssigned()
	approval, _, err := h.repo.CreateApprovalWithEvent(ctx, enqueued.RunID, "", "general_assistant",
		"files.create", `{"path":"r.txt"}`, "sha256:restart", time.Now().Add(time.Hour).UTC().Format(time.RFC3339Nano))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.repo.ApproveApprovalWithEvent(ctx, approval.ApprovalID, "restart-token", sql.NullString{}, ""); err != nil {
		t.Fatal(err)
	}

	// Simulate orchestrator restart: a brand-new runtime.Server sharing the
	// same SQLite repo. Before any matching waiter connects, recovery defers
	// without counting a failure.
	restarted := NewWithConfig(h.repo, h.bus, h.service.dispatch, h.approvals)
	if err := restarted.DeliverPendingApprovalDecisions(ctx); err != nil {
		t.Fatalf("restarted DeliverPendingApprovalDecisions (no waiter): %v", err)
	}
	rec, err := h.repo.GetApprovalDelivery(ctx, approval.ApprovalID)
	if err != nil {
		t.Fatal(err)
	}
	if rec.DeliveryStatus != repository.ApprovalDeliveryPending || rec.DeferredCount != 1 || rec.FailedAttempts != 0 {
		t.Fatalf("after restart deferral = %+v, want pending deferred=1 failed=0", rec)
	}

	// Once a worker holding that exact assignment is registered on the
	// restarted server, recovery delivers the persisted decision cleanly.
	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	stream2 := newApprovalResumeStream(ctx2, "worker-restart")
	done2 := make(chan error, 1)
	go func() { done2 <- restarted.ConnectWorker(stream2) }()
	t.Cleanup(func() {
		cancel2()
		select {
		case <-done2:
		case <-time.After(5 * time.Second):
			t.Error("restarted stream did not exit")
		}
	})
	approvalResumeCommand(t, stream2, func(cmd *turingv1.RuntimeCommand) bool {
		return cmd.GetWorkerAccepted() != nil
	})
	w2 := restarted.registeredWorker("worker-restart")
	w2.mu.Lock()
	w2.assignments[enqueued.RunID] = assignment{
		jobID: enqueued.JobID, runID: enqueued.RunID, attemptID: assigned.GetAssignmentAttemptId(), job: assigned,
	}
	w2.mu.Unlock()

	if err := restarted.DeliverPendingApprovalDecisions(ctx); err != nil {
		t.Fatalf("restarted DeliverPendingApprovalDecisions (with waiter): %v", err)
	}
	pushed := approvalResumeCommand(t, stream2, func(cmd *turingv1.RuntimeCommand) bool {
		return cmd.GetApprovalUpdated() != nil
	}).GetApprovalUpdated()
	if pushed.GetApprovalId() != approval.ApprovalID || pushed.GetApprovalToken() != "restart-token" {
		t.Fatalf("restarted server delivered = %+v", pushed)
	}
}

// TestApprovalDeliveryStreamFailureCountsFailedAttemptAndStaysRetryable proves
// that a real stream.Send error increments failed_attempts (unlike deferral)
// while keeping the delivery pending for recovery if ownership survives.
func TestApprovalDeliveryStreamFailureCountsFailedAttemptAndStaysRetryable(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	fixture := newApprovalResumeFixture(t, h, "worker-send-fail", "stream send fail")

	entered := fixture.stream.failCommand(func(cmd *turingv1.RuntimeCommand) bool {
		return cmd.GetApprovalUpdated() != nil
	}, errors.New("broken pipe"))

	if err := h.service.DeliverPendingApprovalDecisions(ctx); err != nil {
		t.Fatalf("DeliverPendingApprovalDecisions: %v", err)
	}
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for failed approval send")
	}
	_ = fixture.awaitExit(t)

	rec, err := h.repo.GetApprovalDelivery(ctx, fixture.approvalID)
	if err != nil {
		t.Fatal(err)
	}
	if rec.FailedAttempts != 1 || rec.LastErrorCode != "stream_send_failed" {
		t.Fatalf("delivery after stream failure = failed:%d err:%q, want 1 / stream_send_failed",
			rec.FailedAttempts, rec.LastErrorCode)
	}
}

// TestDeliverApprovalRecordMarksGoneSupersededAndCoalescesInFlight covers
// service-level F21 state transitions and in-flight bookkeeping:
//   - Denied/expired approval with no live worker -> marked 'gone' (content-free).
//   - Approved approval whose run is no longer active -> marked 'superseded'.
//   - Second sweep while the same generation is still in flight -> coalesced
//     (no duplicate RuntimeApprovalUpdated enqueued).
//   - clearWorkerInFlightDeliveries releases queued refs when a worker closes.
func TestDeliverApprovalRecordMarksGoneSupersededAndCoalescesInFlight(t *testing.T) {
	ctx := context.Background()

	t.Run("service_marks_unowned_terminal_denied_gone", func(t *testing.T) {
		h := newHarness(t)
		enqueued := h.createRunningRunResult(t, "unowned denied gone")
		approval, _, err := h.repo.CreateApprovalWithEvent(ctx, enqueued.RunID, "", "general_assistant",
			"files.create", `{}`, "sha256:g", time.Now().Add(time.Hour).UTC().Format(time.RFC3339Nano))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.repo.DenyApprovalWithEvent(ctx, approval.ApprovalID, sql.NullString{String: "no", Valid: true}, ""); err != nil {
			t.Fatal(err)
		}
		if err := h.service.DeliverPendingApprovalDecisions(ctx); err != nil {
			t.Fatalf("DeliverPendingApprovalDecisions: %v", err)
		}
		rec, err := h.repo.GetApprovalDelivery(ctx, approval.ApprovalID)
		if err != nil {
			t.Fatal(err)
		}
		if rec.DeliveryStatus != repository.ApprovalDeliveryGone || rec.LastErrorCode != "waiter_gone" {
			t.Fatalf("delivery = %+v, want gone / waiter_gone", rec)
		}
	})

	t.Run("service_marks_obsolete_approved_superseded", func(t *testing.T) {
		h := newHarness(t)
		enqueued := h.createRunningRunResult(t, "obsolete approved superseded")
		approval, _, err := h.repo.CreateApprovalWithEvent(ctx, enqueued.RunID, "", "general_assistant",
			"files.create", `{}`, "sha256:s", time.Now().Add(time.Hour).UTC().Format(time.RFC3339Nano))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.repo.ApproveApprovalWithEvent(ctx, approval.ApprovalID, "tok", sql.NullString{}, ""); err != nil {
			t.Fatal(err)
		}
		// Simulate an approval row whose status changed externally while the
		// ledger row remained pending.
		if _, err := h.database.ExecContext(ctx, `UPDATE approvals SET status = 'expired', approval_token = NULL WHERE id = ?`, approval.ApprovalID); err != nil {
			t.Fatal(err)
		}
		if err := h.service.DeliverPendingApprovalDecisions(ctx); err != nil {
			t.Fatalf("DeliverPendingApprovalDecisions: %v", err)
		}
		rec, err := h.repo.GetApprovalDelivery(ctx, approval.ApprovalID)
		if err != nil {
			t.Fatal(err)
		}
		if rec.DeliveryStatus != repository.ApprovalDeliverySuperseded {
			t.Fatalf("delivery status = %q, want superseded", rec.DeliveryStatus)
		}
	})

	t.Run("in_flight_coalescing_suppresses_duplicate_and_close_clears_slot", func(t *testing.T) {
		h := newHarness(t)
		fixture := newApprovalResumeFixture(t, h, "worker-coalesce", "in-flight coalescing")
		entered, release := fixture.stream.gateCommand(func(cmd *turingv1.RuntimeCommand) bool {
			return cmd.GetApprovalUpdated() != nil
		})

		if err := h.service.DeliverPendingApprovalDecisions(ctx); err != nil {
			t.Fatal(err)
		}
		select {
		case <-entered:
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for first delivery send")
		}

		// Second sweep while the exact same generation is in flight MUST NOT
		// enqueue a second RuntimeApprovalUpdated.
		if err := h.service.DeliverPendingApprovalDecisions(ctx); err != nil {
			t.Fatal(err)
		}
		close(release)
		_ = approvalResumeCommand(t, fixture.stream, func(cmd *turingv1.RuntimeCommand) bool {
			return cmd.GetApprovalUpdated() != nil
		})
		select {
		case dup := <-fixture.stream.commands:
			t.Fatalf("in-flight coalescing allowed duplicate command: %+v", dup)
		case <-time.After(60 * time.Millisecond):
		}

		// Verify clearWorkerInFlightDeliveries clears queued undrained refs.
		ref := approvalDeliveryRef{approvalID: "appr_queued_clear", generation: 1, stateVersion: 2}
		if !h.service.tryBeginApprovalDelivery(ref) {
			t.Fatal("tryBeginApprovalDelivery unexpectedly rejected fresh ref")
		}
		fakeW := &worker{commands: make(chan workerCommand, 2)}
		fakeW.commands <- workerCommand{approvalDelivery: &ref}
		h.service.clearWorkerInFlightDeliveries(fakeW)
		if !h.service.tryBeginApprovalDelivery(ref) {
			t.Fatal("expected clearWorkerInFlightDeliveries to release in-flight slot")
		}
	})
}

// TestRecoverOrphanedAssignmentsDeliversPendingApprovalDecisions verifies that
// the periodic recovery sweep also drives TUR-024 approval decision redelivery.
func TestRecoverOrphanedAssignmentsDeliversPendingApprovalDecisions(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	fixture := newApprovalResumeFixture(t, h, "worker-reaper-deliv", "reaper recovers approval")

	if err := h.service.RecoverOrphanedAssignments(ctx); err != nil {
		t.Fatalf("RecoverOrphanedAssignments: %v", err)
	}
	pushed := approvalResumeCommand(t, fixture.stream, func(cmd *turingv1.RuntimeCommand) bool {
		return cmd.GetApprovalUpdated() != nil
	}).GetApprovalUpdated()
	if pushed.GetApprovalId() != fixture.approvalID || pushed.GetApprovalToken() != "approval-token" {
		t.Fatalf("reaper-recovered approval = %+v", pushed)
	}
}

func waitForDeliveryStatus(t *testing.T, h *harness, approvalID string, want string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		rec, err := h.repo.GetApprovalDelivery(context.Background(), approvalID)
		if err == nil && rec.DeliveryStatus == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	rec, _ := h.repo.GetApprovalDelivery(context.Background(), approvalID)
	t.Fatalf("delivery %s status = %q, want %q (full=%+v)", approvalID, rec.DeliveryStatus, want, rec)
}
