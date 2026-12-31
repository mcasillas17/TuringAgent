package runtime

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestToolAuthorizationFencesNonActiveTransitionsDeterministically proves
// TUR-025's core guarantee: once a run leaves an active lifecycle (cancelled,
// failed, completed, recovering, or deleting session / deleting parent session)
// between the pre-check read and the authorization transaction, the single
// database transaction refuses authorization leaving ZERO tool_calls rows,
// ZERO approvals rows, ZERO tool/approval events, and ZERO audit records.
func TestToolAuthorizationFencesNonActiveTransitionsDeterministically(t *testing.T) {
	type toolKind struct {
		name   string
		beacon func(t *testing.T, run repository.EnqueueUserMessageResult, callID string) *turingv1.ToolCallBeacon
	}
	kinds := []toolKind{
		{
			name: "approval_required",
			beacon: func(t *testing.T, run repository.EnqueueUserMessageResult, callID string) *turingv1.ToolCallBeacon {
				t.Helper()
				return &turingv1.ToolCallBeacon{
					RunId: run.RunID, TraceId: run.TraceID, ToolCallId: callID,
					AgentId: turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT, ServerName: "files", ToolName: "files.update",
					Phase: turingv1.ToolCallPhase_TOOL_CALL_PHASE_BEFORE,
					Args:  mustStruct(t, map[string]any{"path": "note.txt", "content": "mutated"}),
				}
			},
		},
		{
			name: "safe",
			beacon: func(t *testing.T, run repository.EnqueueUserMessageResult, callID string) *turingv1.ToolCallBeacon {
				t.Helper()
				return safeBeforeBeacon(run, callID)
			},
		},
		{
			name: "denied",
			beacon: func(t *testing.T, run repository.EnqueueUserMessageResult, callID string) *turingv1.ToolCallBeacon {
				t.Helper()
				b := safeBeforeBeacon(run, callID)
				b.ToolName = "unknown.tool"
				return b
			},
		},
	}

	type transitionCase struct {
		name          string
		leaveActive   func(t *testing.T, h *harness, run repository.EnqueueUserMessageResult) (wantLifecycle string)
		checkDeleting bool
	}
	cases := []transitionCase{
		{
			name: "cancelled",
			leaveActive: func(t *testing.T, h *harness, run repository.EnqueueUserMessageResult) string {
				t.Helper()
				cancelRunFixture(t, h, run.RunID)
				return "cancelled"
			},
		},
		{
			name: "failed",
			leaveActive: func(t *testing.T, h *harness, run repository.EnqueueUserMessageResult) string {
				t.Helper()
				st := h.runState(t, run.RunID)
				if _, err := h.repo.FailRunCanonical(context.Background(), repository.FailRunInput{
					RunID: run.RunID, ExpectedStateVersion: st.StateVersion,
					Failure: runoutcome.NormalizeFailure(runoutcome.OriginWorkerRuntime, "runtime_error", runoutcome.RetryClassNever),
				}); err != nil {
					t.Fatalf("FailRunCanonical: %v", err)
				}
				return "failed"
			},
		},
		{
			name: "completed",
			leaveActive: func(t *testing.T, h *harness, run repository.EnqueueUserMessageResult) string {
				t.Helper()
				st := h.runState(t, run.RunID)
				if _, err := h.repo.CompleteRunCanonical(context.Background(), repository.CompleteRunInput{
					RunID: run.RunID, AssistantMessageID: run.AssistantMessageID, Content: "done",
					ExpectedStateVersion: st.StateVersion,
				}); err != nil {
					t.Fatalf("CompleteRunCanonical: %v", err)
				}
				return "completed"
			},
		},
		{
			name: "recovering",
			leaveActive: func(t *testing.T, h *harness, run repository.EnqueueUserMessageResult) string {
				t.Helper()
				st := h.runState(t, run.RunID)
				if _, err := h.repo.FenceRunOwnership(context.Background(), repository.FenceRunOwnershipInput{
					RunID: run.RunID, ExpectedStateVersion: st.StateVersion,
				}); err != nil {
					t.Fatalf("FenceRunOwnership: %v", err)
				}
				return "recovering"
			},
		},
		{
			name:          "deleting_session",
			checkDeleting: true,
			leaveActive: func(t *testing.T, h *harness, run repository.EnqueueUserMessageResult) string {
				t.Helper()
				if _, err := h.database.ExecContext(context.Background(),
					`UPDATE sessions SET deletion_state = 'deleting' WHERE id = ?`, run.SessionID); err != nil {
					t.Fatalf("mark session deleting: %v", err)
				}
				return "running"
			},
		},
		{
			name:          "deleting_parent_session",
			checkDeleting: true,
			leaveActive: func(t *testing.T, h *harness, run repository.EnqueueUserMessageResult) string {
				t.Helper()
				parent, err := h.repo.CreateSession(context.Background(), "parent deleting")
				if err != nil {
					t.Fatalf("CreateSession parent: %v", err)
				}
				if _, err := h.database.ExecContext(context.Background(), `
					UPDATE sessions SET kind = 'delegation', parent_session_id = ? WHERE id = ?;
					UPDATE sessions SET deletion_state = 'deleting' WHERE id = ?;
				`, parent.SessionID, run.SessionID, parent.SessionID); err != nil {
					t.Fatalf("link deleting parent session: %v", err)
				}
				return "running"
			},
		},
	}

	for _, kind := range kinds {
		for _, tc := range cases {
			t.Run(kind.name+"/"+tc.name, func(t *testing.T) {
				h := newHarness(t)
				ctx := context.Background()
				run := h.createRunningRunResult(t, "fence "+kind.name+" "+tc.name)

				var wantLifecycle string
				var wantVersion int64
				hookCalled := false
				h.service.testBeforeToolAuthCommit = func(runID string) {
					if runID != run.RunID || hookCalled {
						return
					}
					hookCalled = true
					wantLifecycle = tc.leaveActive(t, h, run)
					wantVersion = h.runState(t, run.RunID).StateVersion
				}
				defer func() { h.service.testBeforeToolAuthCommit = nil }()

				callID := "call_fence_" + kind.name + "_" + tc.name
				decision, err := h.service.handleToolBeacon(ctx, kind.beacon(t, run, callID))
				if !hookCalled {
					t.Fatal("testBeforeToolAuthCommit hook did not run")
				}
				if status.Code(err) != codes.FailedPrecondition {
					t.Fatalf("handleToolBeacon decision=%+v err=%v, want FailedPrecondition", decision, err)
				}
				if decision != nil {
					t.Fatalf("fenced beacon returned non-nil decision: %+v", decision)
				}

				assertZeroLateToolAuthorizationArtifacts(t, h, run.RunID, callID)
				after := h.runState(t, run.RunID)
				if after.Lifecycle != wantLifecycle || after.StateVersion != wantVersion {
					t.Fatalf("run state mutated after fenced auth: got %s v%d, want %s v%d",
						after.Lifecycle, after.StateVersion, wantLifecycle, wantVersion)
				}
			})
		}
	}
}

// TestToolAuthorizationFencesStateVersionAndOwnershipAdvance proves that even
// when a run is still in `running`, advancing its state_version OR changing
// only its worker_id OR changing only its execution_attempt_id between pre-read
// and commit fences authorization inside the single transaction.
func TestToolAuthorizationFencesStateVersionAndOwnershipAdvance(t *testing.T) {
	subtests := []struct {
		name   string
		mutate func(t *testing.T, h *harness, runID string)
	}{
		{
			name: "state_version_advance",
			mutate: func(t *testing.T, h *harness, runID string) {
				t.Helper()
				ctx := context.Background()
				st := h.runState(t, runID)
				fenced, err := h.repo.FenceRunOwnership(ctx, repository.FenceRunOwnershipInput{
					RunID: runID, ExpectedStateVersion: st.StateVersion,
					WorkerID: "worker-a", AssignmentAttemptID: "att-a",
				})
				if err != nil {
					t.Fatalf("FenceRunOwnership: %v", err)
				}
				if _, err := h.repo.ResumeRecoveringRun(ctx, repository.ResumeRecoveringRunInput{
					RunID: runID, ExpectedStateVersion: fenced.State.StateVersion,
					WorkerID: "worker-a", AssignmentAttemptID: "att-a",
				}); err != nil {
					t.Fatalf("ResumeRecoveringRun: %v", err)
				}
			},
		},
		{
			name: "worker_id_mismatch_same_version",
			mutate: func(t *testing.T, h *harness, runID string) {
				t.Helper()
				if _, err := h.database.ExecContext(context.Background(),
					`UPDATE agent_runs SET worker_id = 'worker-b' WHERE id = ?`, runID); err != nil {
					t.Fatalf("reassign worker_id: %v", err)
				}
			},
		},
		{
			name: "attempt_id_mismatch_same_version",
			mutate: func(t *testing.T, h *harness, runID string) {
				t.Helper()
				if _, err := h.database.ExecContext(context.Background(),
					`UPDATE agent_runs SET execution_attempt_id = 'att-b' WHERE id = ?`, runID); err != nil {
					t.Fatalf("reassign execution_attempt_id: %v", err)
				}
			},
		},
	}

	for _, sub := range subtests {
		t.Run(sub.name, func(t *testing.T) {
			h := newHarness(t)
			ctx := context.Background()
			run := h.createRunningRunResult(t, "fence "+sub.name)
			if _, err := h.database.ExecContext(ctx,
				`UPDATE agent_runs SET worker_id = 'worker-a', execution_attempt_id = 'att-a' WHERE id = ?`, run.RunID); err != nil {
				t.Fatal(err)
			}

			hookRan := false
			h.service.testBeforeToolAuthCommit = func(runID string) {
				if runID != run.RunID || hookRan {
					return
				}
				hookRan = true
				sub.mutate(t, h, run.RunID)
			}
			defer func() { h.service.testBeforeToolAuthCommit = nil }()

			callID := "call_" + sub.name
			beacon := &turingv1.ToolCallBeacon{
				RunId: run.RunID, TraceId: run.TraceID, ToolCallId: callID,
				AgentId: turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT, ServerName: "files", ToolName: "files.update",
				Phase: turingv1.ToolCallPhase_TOOL_CALL_PHASE_BEFORE,
				Args:  mustStruct(t, map[string]any{"path": "note.txt", "content": "x"}),
			}
			decision, err := h.service.handleToolBeacon(ctx, beacon)
			if !hookRan {
				t.Fatal("testBeforeToolAuthCommit hook did not run")
			}
			if status.Code(err) != codes.FailedPrecondition || decision != nil {
				t.Fatalf("%s beacon = %+v / %v, want nil / FailedPrecondition", sub.name, decision, err)
			}
			assertZeroLateToolAuthorizationArtifacts(t, h, run.RunID, callID)
		})
	}
}

// TestToolAuthorizationContextCancellationDoesNotPermanentlyFailRun proves
// that a stream disconnect (context.Canceled) during the atomic authorization
// transaction rolls back with zero artifacts and leaves the run running so
// normal disconnect recovery can requeue it instead of permanently failing it.
func TestToolAuthorizationContextCancellationDoesNotPermanentlyFailRun(t *testing.T) {
	h := newHarness(t)
	run := h.createRunningRunResult(t, "ctx cancel during auth")
	reqCtx, cancelReq := context.WithCancel(context.Background())
	defer cancelReq()

	h.service.testBeforeToolAuthCommit = func(runID string) {
		if runID == run.RunID {
			cancelReq()
		}
	}
	defer func() { h.service.testBeforeToolAuthCommit = nil }()

	callID := "call_ctx_cancel"
	beacon := &turingv1.ToolCallBeacon{
		RunId: run.RunID, TraceId: run.TraceID, ToolCallId: callID,
		AgentId: turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT, ServerName: "files", ToolName: "files.update",
		Phase: turingv1.ToolCallPhase_TOOL_CALL_PHASE_BEFORE,
		Args:  mustStruct(t, map[string]any{"path": "note.txt", "content": "x"}),
	}
	decision, err := h.service.handleToolBeacon(reqCtx, beacon)
	if !errors.Is(err, context.Canceled) || decision != nil {
		t.Fatalf("canceled beacon = %+v / %v, want nil / context.Canceled", decision, err)
	}
	assertZeroLateToolAuthorizationArtifacts(t, h, run.RunID, callID)
	after := h.runState(t, run.RunID)
	if after.Lifecycle != "running" {
		t.Fatalf("run lifecycle after ctx cancel = %q, want running (recoverable, not permanently failed)", after.Lifecycle)
	}
}

// TestToolAuthorizationConcurrentCancellationRaceNeverProducesLateSideEffect
// runs barrier-synchronized goroutines racing CancelRun against BEFORE
// authorization (and simulated approval/consume side effect) across many
// iterations under -race to prove no late approval, tool record, event, or
// side effect can slip past cancellation.
func TestToolAuthorizationConcurrentCancellationRaceNeverProducesLateSideEffect(t *testing.T) {
	const iterations = 25
	var cancelWonBeforeAuth, authWonBeforeCancel int

	for i := 0; i < iterations; i++ {
		h := newHarness(t)
		ctx := context.Background()
		run := h.createRunningRunResult(t, fmt.Sprintf("race iter %d", i))
		callID := fmt.Sprintf("call_race_%d", i)
		beacon := &turingv1.ToolCallBeacon{
			RunId: run.RunID, TraceId: run.TraceID, ToolCallId: callID,
			AgentId: turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT, ServerName: "files", ToolName: "files.update",
			Phase: turingv1.ToolCallPhase_TOOL_CALL_PHASE_BEFORE,
			Args:  mustStruct(t, map[string]any{"path": "note.txt", "content": "race"}),
		}

		var (
			sideEffects atomic.Int32
			decision    *turingv1.ToolPolicyDecision
			beaconErr   error
			wg          sync.WaitGroup
		)
		start := make(chan struct{})
		wg.Add(2)

		// Guarantee both interleavings are exercised while still running true
		// un-barriered concurrent races on the remaining iterations:
		//   i == 0: cancel starts first, beacon waits 1ms -> cancel wins before auth
		//   i == 1: beacon starts first, cancel waits 5ms -> auth wins before cancel
		//   i >= 2: simultaneous release -> exercises natural scheduler races
		go func() {
			defer wg.Done()
			<-start
			if i == 0 {
				time.Sleep(2 * time.Millisecond)
			}
			decision, beaconErr = h.service.handleToolBeacon(ctx, beacon)
		}()
		go func() {
			defer wg.Done()
			<-start
			if i == 1 {
				time.Sleep(10 * time.Millisecond)
			} else if i > 1 && i%2 == 1 {
				time.Sleep(100 * time.Microsecond)
			}
			// Retry on state-version conflict just like ChatService.CancelRun
			// when authorization moved running -> waiting_approval first.
			for attempt := 0; attempt < 5; attempt++ {
				st := h.runState(t, run.RunID)
				if st.Lifecycle == "cancelled" {
					return
				}
				_, err := h.repo.CancelRunCanonical(ctx, repository.CancelRunInput{
					RunID:                run.RunID,
					ExpectedStateVersion: st.StateVersion,
					Cancellation:         runoutcome.AbandonedCancellation(),
				})
				if err == nil {
					return
				}
				if !errors.Is(err, repository.ErrRunTransitionConflict) {
					t.Errorf("iter %d: CancelRunCanonical: %v", i, err)
					return
				}
			}
			t.Errorf("iter %d: CancelRunCanonical exhausted version retries", i)
		}()

		close(start)
		wg.Wait()

		finalState := h.runState(t, run.RunID)
		if finalState.Lifecycle != "cancelled" {
			t.Fatalf("iter %d: final lifecycle = %q, want cancelled", i, finalState.Lifecycle)
		}

		if beaconErr != nil {
			cancelWonBeforeAuth++
			if status.Code(beaconErr) != codes.FailedPrecondition {
				t.Fatalf("iter %d: beacon err = %v, want FailedPrecondition", i, beaconErr)
			}
			assertZeroLateToolAuthorizationArtifacts(t, h, run.RunID, callID)
			continue
		}

		// Auth committed before cancel: cancel must have immediately closed
		// the approval and tool call so neither approve nor consume can run.
		authWonBeforeCancel++
		if decision.GetApprovalId() == "" {
			t.Fatalf("iter %d: missing approval ID on accepted approval-required beacon", i)
		}
		if _, err := h.repo.ApproveApprovalWithEvent(ctx, decision.GetApprovalId(), "late-token", sql.NullString{}, ""); err == nil {
			t.Fatalf("iter %d: late ApproveApprovalWithEvent succeeded on cancelled run", i)
		}
		if _, err := h.repo.ConsumeApprovalWithEvent(ctx, decision.GetApprovalId(), ""); err == nil {
			sideEffects.Add(1)
			t.Fatalf("iter %d: late ConsumeApprovalWithEvent succeeded on cancelled run", i)
		}
		if sideEffects.Load() != 0 {
			t.Fatalf("iter %d: side effects = %d, want 0", i, sideEffects.Load())
		}
	}
	if cancelWonBeforeAuth == 0 || authWonBeforeCancel == 0 {
		t.Fatalf("expected both orderings to be exercised: cancelWonBeforeAuth=%d authWonBeforeCancel=%d",
			cancelWonBeforeAuth, authWonBeforeCancel)
	}
}

// TestDeletingSessionFencesApprovalDecisionAndConsumption proves that a
// deleting session blocks ApproveApprovalWithEvent and ConsumeApprovalWithEvent
// inside their write transactions even if the run row has not yet transitioned.
func TestDeletingSessionFencesApprovalDecisionAndConsumption(t *testing.T) {
	t.Run("approve_refused_on_deleting_session", func(t *testing.T) {
		h := newHarness(t)
		ctx := context.Background()
		run := h.createRunningRunResult(t, "deleting session approve fence")
		beacon := &turingv1.ToolCallBeacon{
			RunId: run.RunID, TraceId: run.TraceID, ToolCallId: "call_del_approve",
			AgentId: turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT, ServerName: "files", ToolName: "files.update",
			Phase: turingv1.ToolCallPhase_TOOL_CALL_PHASE_BEFORE,
			Args:  mustStruct(t, map[string]any{"path": "note.txt", "content": "x"}),
		}
		decision, err := h.service.handleToolBeacon(ctx, beacon)
		if err != nil || decision.GetApprovalId() == "" {
			t.Fatalf("before beacon = %+v / %v", decision, err)
		}
		if _, err := h.database.ExecContext(ctx, `UPDATE sessions SET deletion_state = 'deleting' WHERE id = ?`, run.SessionID); err != nil {
			t.Fatal(err)
		}
		if _, err := h.repo.ApproveApprovalWithEvent(ctx, decision.GetApprovalId(), "tok", sql.NullString{}, ""); err == nil {
			t.Fatal("ApproveApprovalWithEvent succeeded on deleting session")
		}
	})

	t.Run("consume_refused_on_deleting_session", func(t *testing.T) {
		h := newHarness(t)
		ctx := context.Background()
		run := h.createRunningRunResult(t, "deleting session consume fence")
		beacon := &turingv1.ToolCallBeacon{
			RunId: run.RunID, TraceId: run.TraceID, ToolCallId: "call_del_consume",
			AgentId: turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT, ServerName: "files", ToolName: "files.update",
			Phase: turingv1.ToolCallPhase_TOOL_CALL_PHASE_BEFORE,
			Args:  mustStruct(t, map[string]any{"path": "note.txt", "content": "x"}),
		}
		decision, err := h.service.handleToolBeacon(ctx, beacon)
		if err != nil || decision.GetApprovalId() == "" {
			t.Fatalf("before beacon = %+v / %v", decision, err)
		}
		if _, err := h.repo.ApproveApprovalWithEvent(ctx, decision.GetApprovalId(), "tok", sql.NullString{}, ""); err != nil {
			t.Fatal(err)
		}
		if _, err := h.database.ExecContext(ctx, `UPDATE sessions SET deletion_state = 'deleting' WHERE id = ?`, run.SessionID); err != nil {
			t.Fatal(err)
		}
		if _, err := h.repo.ConsumeApprovalWithEvent(ctx, decision.GetApprovalId(), ""); err == nil {
			t.Fatal("ConsumeApprovalWithEvent succeeded on deleting session")
		}
	})
}

func assertZeroLateToolAuthorizationArtifacts(t *testing.T, h *harness, runID string, callID string) {
	t.Helper()
	ctx := context.Background()
	var toolCalls, approvals, events, audits int
	if err := h.database.QueryRowContext(ctx, `SELECT COUNT(*) FROM tool_calls WHERE run_id = ? AND id = ?`, runID, callID).Scan(&toolCalls); err != nil {
		t.Fatal(err)
	}
	if err := h.database.QueryRowContext(ctx, `SELECT COUNT(*) FROM approvals WHERE run_id = ?`, runID).Scan(&approvals); err != nil {
		t.Fatal(err)
	}
	if err := h.database.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM events
		WHERE run_id = ? AND type IN ('tool.call.started', 'tool.call.denied', 'approval.requested')
	`, runID).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if err := h.database.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM audit_logs
		WHERE correlation_id = ? AND action IN ('tool.call.before', 'approval.requested')
	`, runID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if toolCalls != 0 || approvals != 0 || events != 0 || audits != 0 {
		t.Fatalf("fenced authorization leaked artifacts: tool_calls=%d approvals=%d events=%d audits=%d (want all 0)",
			toolCalls, approvals, events, audits)
	}
}
