package repository

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
)

func newRetentionTestRepo(t *testing.T) (*Repository, *db.DB) {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "turing.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(context.Background(), database); err != nil {
		t.Fatal(err)
	}
	return New(database), database
}

func TestTUR017DefaultPolicyPreservesAllDataAndWritesNoAudit(t *testing.T) {
	ctx := context.Background()
	repo, database := newRetentionTestRepo(t)
	nowTime := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	ancient := FormatTimestamp(nowTime.Add(-400 * 24 * time.Hour))

	sess, err := repo.CreateSession(ctx, "Preserve defaults")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO events (id, session_id, trace_id, sequence, type, payload_json, created_at)
		VALUES ('evt_old_1', ?, 'tr1', 1, 'message.delta', '{}', ?);
		INSERT INTO audit_logs (id, actor_type, action, target, payload_json, created_at)
		VALUES ('aud_old_1', 'runtime', 'tool.call.before', 't1', '{}', ?);
	`, sess.SessionID, ancient, ancient); err != nil {
		t.Fatal(err)
	}

	// Default policy has 0 days everywhere -> must preserve 100% of rows!
	report, err := repo.SweepBoundedRetention(ctx, nowTime, RetentionServerSettings{
		BatchLimit: DefaultRetentionBatchLimit,
	})
	if err != nil {
		t.Fatalf("SweepBoundedRetention default: %v", err)
	}
	if report.TotalPruned() != 0 {
		t.Fatalf("default retention pruned %d rows, want 0", report.TotalPruned())
	}

	var eventCount, auditCount, sweepAuditCount int
	_ = database.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE id = 'evt_old_1'`).Scan(&eventCount)
	_ = database.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE id = 'aud_old_1'`).Scan(&auditCount)
	_ = database.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE action = 'retention.sweep.completed'`).Scan(&sweepAuditCount)
	if eventCount != 1 || auditCount != 1 || sweepAuditCount != 0 {
		t.Fatalf("unexpected counts after default sweep: events=%d audit=%d sweepAudit=%d", eventCount, auditCount, sweepAuditCount)
	}
}

func TestTUR017EventPruningContiguousPrefixWatermarksAndActiveExclusions(t *testing.T) {
	ctx := context.Background()
	repo, database := newRetentionTestRepo(t)
	nowTime := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	oldTS := FormatTimestamp(nowTime.Add(-60 * 24 * time.Hour))
	recentTS := FormatTimestamp(nowTime.Add(-2 * 24 * time.Hour))

	sess, err := repo.CreateSession(ctx, "Event retention")
	if err != nil {
		t.Fatal(err)
	}
	// Seed completed run (prunable) and active/running run (protected).
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES
			('m_done', ?, 'user', 'old', 'text', 1, ?),
			('m_live', ?, 'user', 'live', 'text', 2, ?);
		INSERT INTO agent_runs (id, session_id, user_message_id, agent_id, trace_id, status, model_provider, model_name, created_at, execution_active, state_version, state_updated_at, outcome_reason, assistant_content_sha256)
		VALUES
			('run_done', ?, 'm_done', 'general_assistant', 'tr_done', 'completed', 'ollama', 'qwen', ?, 0, 1, ?, 'none', 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855'),
			('run_live', ?, 'm_live', 'general_assistant', 'tr_live', 'running', 'ollama', 'qwen', ?, 1, 1, ?, 'none', 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855');
	`, sess.SessionID, oldTS, sess.SessionID, oldTS, sess.SessionID, oldTS, oldTS, sess.SessionID, oldTS, oldTS); err != nil {
		t.Fatal(err)
	}

	// Seed 12 old completed-run events (seq 1..12), seq 13 latest session.updated (old, protected),
	// seq 14 active running run (old, protected), seq 15 recent (protected).
	for i := int64(1); i <= 12; i++ {
		if _, err := database.ExecContext(ctx, `
			INSERT INTO events (id, session_id, run_id, trace_id, sequence, type, payload_json, created_at)
			VALUES (?, ?, 'run_done', 'tr', ?, 'message.delta', '{}', ?)
		`, "e_"+string(rune('a'+i-1)), sess.SessionID, i, oldTS); err != nil {
			t.Fatal(err)
		}
	}
	for _, ev := range []struct {
		id, runID, typ, ts string
		seq                int64
	}{
		{"e13", "", "session.updated", oldTS, 13},
		{"e14", "run_live", "agent.run.started", oldTS, 14},
		{"e15", "run_done", "message.delta", recentTS, 15},
	} {
		var rid any
		if ev.runID != "" {
			rid = ev.runID
		}
		if _, err := database.ExecContext(ctx, `
			INSERT INTO events (id, session_id, run_id, trace_id, sequence, type, payload_json, created_at)
			VALUES (?, ?, ?, 'tr', ?, ?, '{}', ?)
		`, ev.id, sess.SessionID, rid, ev.seq, ev.typ, ev.ts); err != nil {
			t.Fatal(err)
		}
	}

	// First sweep with legal MinRetentionBatchLimit=10: deletes seq 1..10 only!
	policy := RetentionServerSettings{EventsDays: 30, BatchLimit: MinRetentionBatchLimit}
	rep1, err := repo.SweepBoundedRetention(ctx, nowTime, policy)
	if err != nil {
		t.Fatal(err)
	}
	if rep1.EventsPruned != 10 {
		t.Fatalf("batch 1 pruned %d events, want 10", rep1.EventsPruned)
	}

	// Second sweep deletes seq 11..12 and stops cleanly before barrier e13 (latest session.updated) and e14 (active run).
	rep2, err := repo.SweepBoundedRetention(ctx, nowTime, policy)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.EventsPruned != 2 {
		t.Fatalf("batch 2 pruned %d events, want 2", rep2.EventsPruned)
	}

	// Verify ReplayEventsWithGap detects gap for cursors < 12 and succeeds for cursor >= 12.
	gapRes, err := repo.ReplayEventsWithGap(ctx, sess.SessionID, 5, 100)
	if err != nil {
		t.Fatal(err)
	}
	if !gapRes.GapDetected || gapRes.PrunedThroughSequence != 12 || gapRes.LatestSequence != 15 || len(gapRes.Events) != 0 {
		t.Fatalf("expected replay gap (pruned=12, latest=15), got %+v", gapRes)
	}

	okRes, err := repo.ReplayEventsWithGap(ctx, sess.SessionID, 12, 100)
	if err != nil {
		t.Fatal(err)
	}
	if okRes.GapDetected || okRes.PrunedThroughSequence != 12 || len(okRes.Events) != 3 {
		t.Fatalf("expected 3 events after pruned watermark, got %+v", okRes)
	}
	if okRes.Events[0].Sequence != 13 || okRes.Events[1].Sequence != 14 || okRes.Events[2].Sequence != 15 {
		t.Fatalf("unexpected remaining sequences: %v", []int64{okRes.Events[0].Sequence, okRes.Events[1].Sequence, okRes.Events[2].Sequence})
	}

	// Verify AppendEvent advances strictly past high-water mark (seq 16), never reusing pruned sequences.
	appended, err := repo.AppendEvent(ctx, AppendEventInput{
		SessionID:   sess.SessionID,
		TraceID:     "tr_next",
		Type:        "message.delta",
		PayloadJSON: "{}",
	})
	if err != nil {
		t.Fatal(err)
	}
	if appended.Sequence != 16 {
		t.Fatalf("appended sequence = %d, want 16", appended.Sequence)
	}
}

func TestTUR017AuditImmutableEvidenceToolResultsCandidatesChannelsAndTrash(t *testing.T) {
	ctx := context.Background()
	repo, database := newRetentionTestRepo(t)
	nowTime := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	oldTS := FormatTimestamp(nowTime.Add(-90 * 24 * time.Hour))

	sess, err := repo.CreateSession(ctx, "All categories")
	if err != nil {
		t.Fatal(err)
	}
	childSess, err := repo.CreateSession(ctx, "Delegation child")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `UPDATE sessions SET kind = 'delegation', parent_session_id = ? WHERE id = ?`, sess.SessionID, childSess.SessionID); err != nil {
		t.Fatal(err)
	}

	// Seed: terminal run, pending-approval run, and unjoined-delegation run.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES
			('m1', ?, 'user', 'done', 'text', 1, ?),
			('m2', ?, 'user', 'pending-appr', 'text', 2, ?),
			('m3', ?, 'user', 'deleg-parent', 'text', 3, ?),
			('m4', ?, 'user', 'deleg-child', 'text', 1, ?);
		INSERT INTO agent_runs (id, session_id, user_message_id, agent_id, trace_id, status, model_provider, model_name, created_at, execution_active, state_version, state_updated_at, outcome_reason, assistant_content_sha256)
		VALUES
			('r_done', ?, 'm1', 'general_assistant', 'tr1', 'completed', 'ollama', 'qwen', ?, 0, 1, ?, 'none', 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855'),
			('r_appr', ?, 'm2', 'general_assistant', 'tr2', 'completed', 'ollama', 'qwen', ?, 0, 1, ?, 'none', 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855'),
			('r_del_p', ?, 'm3', 'general_assistant', 'tr3', 'completed', 'ollama', 'qwen', ?, 0, 1, ?, 'none', 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855'),
			('r_del_c', ?, 'm4', 'general_assistant', 'tr4', 'completed', 'ollama', 'qwen', ?, 0, 1, ?, 'none', 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855');
		INSERT INTO tool_calls (id, run_id, agent_id, server_name, tool_name, args_json, args_hash, status, result_summary, created_at)
		VALUES
			('tc_done', 'r_done', 'general_assistant', 'system', 'system.time', '{"big":"payload"}', 'h1', 'completed', 'huge result text', ?),
			('tc_appr', 'r_appr', 'general_assistant', 'files', 'files.write', '{"keep":"me"}', 'h2', 'approval_required', 'keep pending', ?),
			('tc_deleg', 'r_del_p', 'general_assistant', 'team', 'team.delegate', '{"keep":"deleg"}', 'h3', 'completed', 'keep unjoined', ?);
		INSERT INTO approvals (id, run_id, tool_call_id, agent_id, tool_name, args_json, args_hash, status, expires_at, created_at)
		VALUES
			('appr_pending', 'r_appr', 'tc_appr', 'general_assistant', 'files.write', '{"keep":"me"}', 'h2', 'pending', ?, ?),
			('appr_done', 'r_done', 'tc_done', 'general_assistant', 'system.time', '{}', 'h1', 'approved', ?, ?);
		INSERT INTO approval_deliveries (approval_id, run_id, state_version, approval_status, delivery_status, created_at, updated_at)
		VALUES
			('appr_done', 'r_done', 1, 'approved', 'delivered', ?, ?);
		INSERT INTO delegations (id, parent_session_id, parent_run_id, parent_tool_call_id, child_session_id, child_run_id, profile_id, profile_revision, args_hash, joined, created_at)
		VALUES
			('del_live', ?, 'r_del_p', 'tc_deleg', ?, 'r_del_c', 'dev', 'rev1', 'h3', 0, ?);
		INSERT INTO audit_logs (id, correlation_id, actor_type, action, target, payload_json, created_at)
		VALUES
			('aud_op_done', 'r_done', 'runtime', 'tool.call.after', 'tc_done', '{}', ?),
			('aud_op_appr', 'r_appr', 'runtime', 'tool.call.before', 'tc_appr', '{}', ?),
			('aud_imm_auth', NULL, 'client', 'auth.failed', '/turing.v1.ChatService/SendMessage', '{}', ?),
			('aud_imm_consent', 'r_done', 'client', 'egress.consent.recorded', 'openai', '{}', ?),
			('aud_imm_del', NULL, 'client', 'session.deleted', 'sess_gone', '{}', ?),
			('aud_imm_unknown', NULL, 'system', 'future.security.event', 'x', '{}', ?);
		INSERT INTO memory_candidates (id, source_session_id, kind, inbox_path, content_hash, body, evidence_refs_json, state, decided_at, created_at, updated_at)
		VALUES
			('cand_rej', ?, 'belief', 'inbox/old-rej.md', 'hash1', 'Rejected belief', '[]', 'rejected', ?, ?, ?),
			('cand_pend', ?, 'belief', 'inbox/old-pend.md', 'hash2', 'Pending belief', '[]', 'pending', NULL, ?, ?);
		INSERT INTO session_deletions (session_id, lifecycle_version, state, quiesce_deadline_at, terminal_sequence, deleted_at, retryable)
		VALUES
			('sess_gone_old', 1, 'completed', ?, 5, ?, 0);
	`,
		sess.SessionID, oldTS, sess.SessionID, oldTS, sess.SessionID, oldTS, childSess.SessionID, oldTS,
		sess.SessionID, oldTS, oldTS, sess.SessionID, oldTS, oldTS, sess.SessionID, oldTS, oldTS, childSess.SessionID, oldTS, oldTS,
		oldTS, oldTS, oldTS,
		FormatTimestamp(nowTime.Add(time.Hour)), oldTS, oldTS, oldTS,
		oldTS, oldTS,
		sess.SessionID, childSess.SessionID, oldTS,
		oldTS, oldTS, oldTS, oldTS, oldTS, oldTS,
		sess.SessionID, oldTS, oldTS, oldTS,
		sess.SessionID, oldTS, oldTS,
		oldTS, oldTS,
	); err != nil {
		t.Fatal(err)
	}

	// Note: sess has protected runs (r_appr, r_del_p), so create a separate clean
	// session for rejected candidate pruning so we verify BOTH exclusion and pruning!
	cleanSess, err := repo.CreateSession(ctx, "Clean session")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO memory_candidates (id, source_session_id, kind, inbox_path, content_hash, body, evidence_refs_json, state, decided_at, created_at, updated_at)
		VALUES ('cand_rej_clean', ?, 'belief', 'inbox/clean-rej.md', 'hash3', 'Clean rejected', '[]', 'rejected', ?, ?, ?);
	`, cleanSess.SessionID, oldTS, oldTS, oldTS); err != nil {
		t.Fatal(err)
	}

	policy := RetentionServerSettings{
		EventsDays:             30,
		AuditDays:              30,
		ToolResultsDays:        30,
		RejectedCandidatesDays: 30,
		ChannelEnvelopesDays:   30,
		TrashDays:              30,
		BatchLimit:             100,
	}
	report, err := repo.SweepBoundedRetention(ctx, nowTime, policy)
	if err != nil {
		t.Fatalf("SweepBoundedRetention: %v", err)
	}
	if report.AuditPruned != 1 {
		t.Fatalf("AuditPruned = %d, want 1 (only aud_op_done)", report.AuditPruned)
	}
	if report.ToolResultsCompacted != 1 {
		t.Fatalf("ToolResultsCompacted = %d, want 1 (only tc_done)", report.ToolResultsCompacted)
	}
	if report.RejectedCandidatesPruned != 1 {
		t.Fatalf("RejectedCandidatesPruned = %d, want 1 (only cand_rej_clean)", report.RejectedCandidatesPruned)
	}
	if report.TrashPruned != 2 {
		t.Fatalf("TrashPruned = %d, want 2 (sess_gone_old + appr_done delivery)", report.TrashPruned)
	}

	// Verify immutable audit evidence AND protected-run operational audit survived!
	for _, mustExist := range []string{"aud_op_appr", "aud_imm_auth", "aud_imm_consent", "aud_imm_del", "aud_imm_unknown"} {
		var c int
		_ = database.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE id = ?`, mustExist).Scan(&c)
		if c != 1 {
			t.Fatalf("expected audit row %s to be preserved, count=%d", mustExist, c)
		}
	}

	// Verify tc_done was compacted without breaking FK to appr_done, while tc_appr and tc_deleg stayed untouched!
	var doneArgs, apprArgs, delegArgs string
	_ = database.QueryRowContext(ctx, `SELECT args_json FROM tool_calls WHERE id = 'tc_done'`).Scan(&doneArgs)
	_ = database.QueryRowContext(ctx, `SELECT args_json FROM tool_calls WHERE id = 'tc_appr'`).Scan(&apprArgs)
	_ = database.QueryRowContext(ctx, `SELECT args_json FROM tool_calls WHERE id = 'tc_deleg'`).Scan(&delegArgs)
	if doneArgs != "{}" || apprArgs != `{"keep":"me"}` || delegArgs != `{"keep":"deleg"}` {
		t.Fatalf("tool_calls compaction mismatch: done=%s appr=%s deleg=%s", doneArgs, apprArgs, delegArgs)
	}

	// Verify retention.sweep.completed observability audit row was recorded and is itself immutable.
	var sweepAudit int
	_ = database.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE action = 'retention.sweep.completed'`).Scan(&sweepAudit)
	if sweepAudit != 1 {
		t.Fatalf("retention.sweep.completed audit rows = %d, want 1", sweepAudit)
	}
	if !IsImmutableAuditAction("retention.sweep.completed") || !IsImmutableAuditAction("egress.consent.recorded") || IsImmutableAuditAction("tool.call.before") {
		t.Fatal("IsImmutableAuditAction classification mismatch")
	}
}

// Regression tests for Opus review findings #11, #13, #14, and #22.
func TestRetentionIdleSessionsDoNotStarveVaultUnavailablePreservesAndDailyAuditCoalesces(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	if err := db.ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	repo := New(database)
	nowTime := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	oldTS := FormatTimestamp(nowTime.Add(-45 * 24 * time.Hour))

	// Finding #13: Seed 30 ordinary one-turn idle chats (each with
	// session.updated at seq 1 AND old run events at seq 2 & 3, so barrier=1
	// leaves 0 prunable events!) ahead of "z_prunable" with BatchLimit=10.
	// Without barrier-aware candidate filtering, all 10 slots go to idle chats!
	for i := 0; i < 30; i++ {
		sid := fmt.Sprintf("a_idle_%03d", i)
		if _, err := database.ExecContext(ctx, `
			INSERT INTO sessions (id, title, title_origin, status, kind, deletion_state, created_at, updated_at)
			VALUES (?, 'Idle', 'explicit', 'active', 'chat', 'active', ?, ?);
			INSERT INTO events (id, session_id, run_id, trace_id, sequence, type, payload_json, created_at)
			VALUES
				(?, ?, NULL, 'tr', 1, 'session.updated', '{}', ?),
				(?, ?, NULL, 'tr', 2, 'message.delta', '{}', ?),
				(?, ?, NULL, 'tr', 3, 'run.completed', '{}', ?);
		`, sid, oldTS, oldTS, "ev1_"+sid, sid, oldTS, "ev2_"+sid, sid, oldTS, "ev3_"+sid, sid, oldTS); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, title_origin, status, kind, deletion_state, created_at, updated_at)
		VALUES ('z_prunable', 'Active', 'explicit', 'active', 'chat', 'active', ?, ?);
		INSERT INTO events (id, session_id, run_id, trace_id, sequence, type, payload_json, created_at)
		VALUES
			('ev_z1', 'z_prunable', NULL, 'tr', 1, 'message.delta', '{}', ?),
			('ev_z2', 'z_prunable', NULL, 'tr', 2, 'message.delta', '{}', ?),
			('ev_z3', 'z_prunable', NULL, 'tr', 3, 'session.updated', '{}', ?);
	`, oldTS, oldTS, oldTS, oldTS, oldTS); err != nil {
		t.Fatal(err)
	}

	// Finding #14: Rejected memory candidate with tracked vault_artifacts row
	// must NOT be deleted when memoryVault is nil (vault unavailable).
	if _, err := database.ExecContext(ctx, `
		INSERT INTO memory_candidates (id, source_session_id, kind, inbox_path, content_hash, body, evidence_refs_json, state, decided_at, created_at, updated_at)
		VALUES ('cand_vault_tracked', 'z_prunable', 'belief', 'inbox/tracked.md', 'h_track', 'Tracked', '[]', 'rejected', ?, ?, ?);
		INSERT INTO vault_artifacts (id, session_id, vault_path, physical_path, state, expected_content_hash, created_at)
		VALUES ('va_track', 'z_prunable', 'inbox/tracked.md', 'inbox/tracked.md', 'ready', 'h_track', ?);
	`, oldTS, oldTS, oldTS, oldTS); err != nil {
		t.Fatal(err)
	}

	policy := RetentionServerSettings{
		EventsDays:             30,
		RejectedCandidatesDays: 30,
		BatchLimit:             10,
	}
	rep1, err := repo.SweepBoundedRetention(ctx, nowTime, policy)
	if err != nil {
		t.Fatalf("SweepBoundedRetention #1: %v", err)
	}
	if rep1.EventsPruned != 2 {
		t.Fatalf("EventsPruned = %d, want 2 (idle sessions must not starve z_prunable)", rep1.EventsPruned)
	}
	if rep1.RejectedCandidatesPruned != 0 {
		t.Fatalf("RejectedCandidatesPruned = %d, want 0 while memoryVault is nil", rep1.RejectedCandidatesPruned)
	}
	var vaCount int
	_ = database.QueryRowContext(ctx, `SELECT COUNT(*) FROM vault_artifacts WHERE vault_path = 'inbox/tracked.md'`).Scan(&vaCount)
	if vaCount != 1 {
		t.Fatalf("vault_artifacts row was deleted despite nil memoryVault")
	}

	// Finding #22: A second pruning sweep on the same UTC day must NOT insert
	// a second immutable retention.sweep.completed audit row!
	if _, err := database.ExecContext(ctx, `
		INSERT INTO events (id, session_id, run_id, trace_id, sequence, type, payload_json, created_at)
		VALUES ('ev_z4', 'z_prunable', NULL, 'tr', 4, 'message.delta', '{}', ?);
	`, oldTS); err != nil {
		t.Fatal(err)
	}
	// Make ev_z3 older/newer? Wait: ev_z3 is seq 3 session.updated (barrier=3),
	// so add another prunable session to trigger a second sweep with deletions.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, title_origin, status, kind, deletion_state, created_at, updated_at)
		VALUES ('z_prunable2', 'Active2', 'explicit', 'active', 'chat', 'active', ?, ?);
		INSERT INTO events (id, session_id, run_id, trace_id, sequence, type, payload_json, created_at)
		VALUES ('ev_z2_1', 'z_prunable2', NULL, 'tr', 1, 'message.delta', '{}', ?);
	`, oldTS, oldTS, oldTS); err != nil {
		t.Fatal(err)
	}
	rep2, err := repo.SweepBoundedRetention(ctx, nowTime.Add(time.Hour), policy)
	if err != nil {
		t.Fatalf("SweepBoundedRetention #2: %v", err)
	}
	if rep2.EventsPruned != 1 {
		t.Fatalf("second sweep EventsPruned = %d, want 1", rep2.EventsPruned)
	}
	var auditCount int
	_ = database.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE action = 'retention.sweep.completed'`).Scan(&auditCount)
	if auditCount != 1 {
		t.Fatalf("retention.sweep.completed audit rows on same UTC day = %d, want 1", auditCount)
	}

	// Finding #11: SkipOverdueAutomationsForLockWindow advances overdue
	// automations past now and writes automation.blocked.database_locked audit
	// so ClaimDueAutomation never replays missed occurrences on unlock.
	overdueTS := FormatTimestamp(nowTime.Add(-15 * time.Minute))
	if _, err := database.ExecContext(ctx, `
		INSERT INTO automations (id, name, prompt, schedule_kind, interval_seconds, enabled, next_due_at, created_at, updated_at)
		VALUES ('auto_overdue', 'Morning Brief', 'Summarize', 'interval', 600, 1, ?, ?, ?)
	`, overdueTS, oldTS, oldTS); err != nil {
		t.Fatal(err)
	}
	skipped, err := repo.SkipOverdueAutomationsForLockWindow(ctx, nowTime)
	if err != nil || skipped != 1 {
		t.Fatalf("SkipOverdueAutomationsForLockWindow = (%d, %v), want (1, nil)", skipped, err)
	}
	fire, found, err := repo.ClaimDueAutomation(ctx, nowTime, AutomationRunDefaults{AgentID: "general_assistant", ModelProvider: "ollama", Model: "qwen"})
	if err != nil || found {
		t.Fatalf("expected no replay after SkipOverdueAutomationsForLockWindow, got (%+v, found=%v, err=%v)", fire, found, err)
	}
	var lockAudit int
	_ = database.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE action = 'automation.blocked.database_locked' AND target = 'auto_overdue'`).Scan(&lockAudit)
	if lockAudit != 1 {
		t.Fatalf("automation.blocked.database_locked rows = %d, want 1", lockAudit)
	}
}
