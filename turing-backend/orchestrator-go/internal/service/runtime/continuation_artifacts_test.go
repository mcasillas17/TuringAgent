package runtime

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

type failingContinuationPreparer struct {
	calls int
	err   error
}

func (f *failingContinuationPreparer) PrepareContinuationArtifacts(_ context.Context, _ repository.Job) error {
	f.calls++
	return f.err
}

// A failed child -> parent return artifact copy must fail ONLY that
// continuation run (releasing its pending_send execution) and never disconnect
// the worker or block dispatch for unrelated chats.
func TestFailedContinuationArtifactCopyFailsOnlyThatRunAndKeepsDispatchingOtherChats(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	preparer := &failingContinuationPreparer{err: errors.New("mcp-files unreachable")}
	h.service.SetContinuationArtifactPreparer(preparer)

	// Seed a parent run and a queued continuation run (older) plus an unrelated chat run (newer).
	parent := h.enqueueRun(t, "parent turn")
	var contRunID string
	{
		tx, err := h.database.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE agent_runs SET status = 'completed', execution_active = 0 WHERE id = ?`, parent.RunID); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE jobs SET status = 'completed' WHERE run_id = ?`, parent.RunID); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		contRunID = "run_cont_fail_isolation"
		msgID := "msg_cont_join_anchor"
		replyID := "msg_cont_reply_placeholder"
		nowTS := repository.FormatTimestamp(time.Now().UTC())
		if _, err := h.database.ExecContext(ctx, `
			INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
			VALUES (?, ?, 'system', 'joined', 'delegation_results', 10, ?)`,
			msgID, parent.SessionID, nowTS); err != nil {
			t.Fatal(err)
		}
		if _, err := h.database.ExecContext(ctx, `
			INSERT INTO messages (id, session_id, run_id, role, content, content_type, sequence, created_at)
			VALUES (?, ?, ?, 'assistant', '', 'text', 11, ?)`,
			replyID, parent.SessionID, contRunID, nowTS); err != nil {
			t.Fatal(err)
		}
		if _, err := h.database.ExecContext(ctx, `
			INSERT INTO agent_runs (id, session_id, user_message_id, assistant_message_id, agent_id, trace_id, status,
				model_provider, model_name, created_at, state_version, state_updated_at, outcome_reason,
				assistant_content_sha256, queued_since_ns, continues_run_id)
			VALUES (?, ?, ?, ?, 'general_assistant', 'trace_cont', 'queued', 'ollama', 'llama3.2', ?, 1, ?, 'none',
				'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855', 1, ?)`,
			contRunID, parent.SessionID, msgID, replyID, nowTS, nowTS, parent.RunID); err != nil {
			t.Fatal(err)
		}
		if _, err := h.database.ExecContext(ctx, `
			INSERT INTO jobs (id, run_id, agent_id, status, payload_json, created_at, created_at_ns)
			VALUES ('job_cont_fail_iso', ?, 'general_assistant', 'pending',
				'{"userText":"framed","selectedTools":[],"enforceSelectedTools":true,"skipAutomaticRecall":true,"minimumTeamProtocolVersion":1}',
				?, 1)`, contRunID, nowTS); err != nil {
			t.Fatal(err)
		}
	}

	unrelated := h.enqueueRun(t, "unrelated chat turn")
	connected := registerWorkerCapabilities(t, h, "worker-cont-iso", "reg-cont-iso", teamCapabilities(1))

	if err := h.service.DispatchPending(ctx); err != nil {
		t.Fatalf("DispatchPending returned error on continuation copy failure: %v", err)
	}
	if preparer.calls != 1 {
		t.Fatalf("PrepareContinuationArtifacts calls = %d, want 1", preparer.calls)
	}

	// Continuation run failed cleanly with artifact_handoff_failed and released execution.
	contRun, err := h.repo.GetRun(ctx, contRunID)
	if err != nil {
		t.Fatal(err)
	}
	var errorCode string
	if err := h.database.QueryRowContext(ctx, `SELECT COALESCE(error_code, '') FROM agent_runs WHERE id = ?`, contRunID).Scan(&errorCode); err != nil {
		t.Fatal(err)
	}
	if contRun.Status != "failed" || errorCode != "artifact_handoff_failed" || contRun.ExecutionActive {
		t.Fatalf("continuation run = status %q code %q active %v; want failed/artifact_handoff_failed/false",
			contRun.Status, errorCode, contRun.ExecutionActive)
	}

	// Unrelated chat run was STILL dispatched to the same live worker!
	if got := assignedRun(t, connected); got != unrelated.RunID {
		t.Fatalf("assigned run = %q, want unrelated chat run %q", got, unrelated.RunID)
	}
}
