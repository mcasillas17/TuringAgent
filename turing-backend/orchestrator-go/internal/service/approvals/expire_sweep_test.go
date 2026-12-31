package approvals

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

// TestExpireDueApprovalsSkipsFinishedReadOnlyToolCallAndExpiresOpenOnes proves
// that sweeping expired approvals:
//  1. NEVER expires an approved approval whose read-only tool call already
//     finished/failed before consumption (e.g. web.fetch blocked by domain
//     policy, where the run recovered and kept running).
//  2. DOES expire an overdue pending approval and fails its waiting run.
//  3. DOES expire an overdue approved approval whose tool call is still open.
func TestExpireDueApprovalsSkipsFinishedReadOnlyToolCallAndExpiresOpenOnes(t *testing.T) {
	ctx := context.Background()
	past := time.Now().Add(-2 * time.Minute).UTC().Format(time.RFC3339Nano)
	future := time.Now().Add(time.Hour).UTC().Format(time.RFC3339Nano)

	t.Run("finished_readonly_tool_call_keeps_healthy_run_running", func(t *testing.T) {
		h := newApprovalHarness(t)
		session, err := h.repo.CreateSession(ctx, "readonly failed before consume")
		if err != nil {
			t.Fatal(err)
		}
		enqueued, err := h.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
			SessionID: session.SessionID, Content: "fetch", AgentID: "general_assistant",
			ModelProvider: "ollama", Model: "qwen2.5:7b",
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := h.repo.MarkRunRunning(ctx, enqueued.RunID); err != nil {
			t.Fatal(err)
		}
		if _, err := h.database.ExecContext(ctx, `
			UPDATE agent_runs SET worker_id = 'w1', execution_attempt_id = 'att1', execution_active = 1 WHERE id = ?;
			UPDATE jobs SET assignment_attempt_id = 'att1', attempt = 1 WHERE run_id = ?;
		`, enqueued.RunID, enqueued.RunID); err != nil {
			t.Fatal(err)
		}
		if err := h.repo.RecordToolCallBefore(ctx, repository.ToolCallRecord{
			ToolCallID: "call_web_blocked", RunID: enqueued.RunID,
		}, "general_assistant", "web", "web.fetch", `{"url":"https://blocked.example"}`, "sha256:web"); err != nil {
			t.Fatal(err)
		}
		approval, _, err := h.repo.CreateApprovalWithEvent(ctx, enqueued.RunID, "call_web_blocked", "general_assistant",
			"web.fetch", `{"url":"https://blocked.example"}`, "sha256:web", future)
		if err != nil {
			t.Fatal(err)
		}
		waiting, err := h.repo.GetRunState(ctx, enqueued.RunID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.repo.ApproveApprovalWithEvent(ctx, approval.ApprovalID, "tok-web", sql.NullString{}, ""); err != nil {
			t.Fatal(err)
		}
		if _, err := h.repo.ResumeApprovedRun(ctx, repository.ResumeApprovedRunInput{
			RunID: enqueued.RunID, ApprovalID: approval.ApprovalID,
			WorkerID: "w1", AssignmentAttemptID: "att1", ExpectedStateVersion: waiting.StateVersion,
		}); err != nil {
			t.Fatal(err)
		}
		// Tool failed before consuming approval (RecoverableToolError); model
		// continues running.
		if _, _, err := h.repo.RecordToolCallAfterWithEvent(ctx, repository.ToolCallAfterRecord{
			ToolCallID: "call_web_blocked", RunID: enqueued.RunID,
			ServerName: "web", ToolName: "web.fetch", ArgsHash: "sha256:web",
			Status: "failed", ErrorCode: "mcp_call_failed",
		}, "tool.call.failed", `{"toolCallId":"call_web_blocked"}`); err != nil {
			t.Fatal(err)
		}
		// Move approval deadline into the past and run the expiry sweep.
		if _, err := h.database.ExecContext(ctx, `UPDATE approvals SET expires_at = ? WHERE id = ?`, past, approval.ApprovalID); err != nil {
			t.Fatal(err)
		}
		if err := h.service.ExpireDueApprovals(ctx); err != nil {
			t.Fatalf("ExpireDueApprovals: %v", err)
		}
		afterRun, err := h.repo.GetRunState(ctx, enqueued.RunID)
		if err != nil {
			t.Fatal(err)
		}
		if afterRun.Lifecycle != "running" {
			t.Fatalf("healthy run lifecycle after sweep = %q, want running", afterRun.Lifecycle)
		}
	})

	t.Run("overdue_pending_approval_is_expired", func(t *testing.T) {
		h := newApprovalHarness(t)
		enqueued := h.createRunningToolCall(t)
		approval, _, err := h.repo.CreateApprovalWithEvent(ctx, enqueued.RunID, "call_1", "general_assistant",
			"files.update", `{"path":"note.txt"}`, "sha256:p", past)
		if err != nil {
			t.Fatal(err)
		}
		if err := h.service.ExpireDueApprovals(ctx); err != nil {
			t.Fatalf("ExpireDueApprovals: %v", err)
		}
		got, err := h.repo.GetApproval(ctx, approval.ApprovalID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != "expired" {
			t.Fatalf("pending overdue approval status = %q, want expired", got.Status)
		}
		afterRun, err := h.repo.GetRunState(ctx, enqueued.RunID)
		if err != nil {
			t.Fatal(err)
		}
		if afterRun.Lifecycle != "failed" {
			t.Fatalf("run lifecycle = %q, want failed", afterRun.Lifecycle)
		}
	})

	t.Run("overdue_approved_open_tool_call_is_expired", func(t *testing.T) {
		h := newApprovalHarness(t)
		enqueued := h.createRunningToolCall(t)
		approval, _, err := h.repo.CreateApprovalWithEvent(ctx, enqueued.RunID, "call_1", "general_assistant",
			"files.update", `{"path":"note.txt"}`, "sha256:open", future)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.repo.ApproveApprovalWithEvent(ctx, approval.ApprovalID, "tok", sql.NullString{}, ""); err != nil {
			t.Fatal(err)
		}
		if _, err := h.database.ExecContext(ctx, `UPDATE approvals SET expires_at = ? WHERE id = ?`, past, approval.ApprovalID); err != nil {
			t.Fatal(err)
		}
		if err := h.service.ExpireDueApprovals(ctx); err != nil {
			t.Fatalf("ExpireDueApprovals: %v", err)
		}
		got, err := h.repo.GetApproval(ctx, approval.ApprovalID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != "expired" {
			t.Fatalf("open overdue approved approval status = %q, want expired", got.Status)
		}
	})
}
