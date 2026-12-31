package db

import (
	"context"
	"strings"
	"testing"
)

func TestBrokeredTeamAskAndExternalControlsMigrationBackfillsAndEnforcesConstraints(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0052_brokered_team_ask_and_external_controls.sql")

	// Seed pre-0043 rows: a chat session, parent run, child session, child run,
	// legacy delegation row, and session_memory_settings row.
	insertTestSession(t, ctx, database, "s_chat")
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, kind, parent_session_id, title, title_origin, created_at, updated_at)
		VALUES ('s_child', 'delegation', 's_chat', 'Dev', 'explicit', '2026-12-01T00:00:00Z', '2026-12-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		id, sid, role string
		seq           int
	}{
		{"m_u1", "s_chat", "user", 1}, {"m_a1", "s_chat", "assistant", 2},
		{"m_u2", "s_child", "user", 1}, {"m_a2", "s_child", "assistant", 2},
	} {
		if _, err := database.ExecContext(ctx, `
			INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
			VALUES (?, ?, ?, 'hi', 'text', ?, '2026-12-01T00:00:00Z')
		`, row.id, row.sid, row.role, row.seq); err != nil {
			t.Fatal(err)
		}
	}
	for _, run := range []struct{ id, sid, u, a string }{
		{"r_parent", "s_chat", "m_u1", "m_a1"},
		{"r_child", "s_child", "m_u2", "m_a2"},
	} {
		if _, err := database.ExecContext(ctx, `
			INSERT INTO agent_runs (id, session_id, user_message_id, assistant_message_id, agent_id, trace_id, status, model_provider, model_name, created_at, state_version, state_updated_at, outcome_reason, assistant_content_sha256)
			VALUES (?, ?, ?, ?, 'general_assistant', 'tr', 'completed', 'ollama', 'llama3.2', '2026-12-01T00:00:00.000000000Z', 1, '2026-12-01T00:00:00.000000000Z', 'none', '0000000000000000000000000000000000000000000000000000000000000000')
		`, run.id, run.sid, run.u, run.a); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO delegations (id, parent_session_id, parent_run_id, parent_tool_call_id, child_session_id, child_run_id, profile_id, profile_revision, args_hash, created_at)
		VALUES ('dlg_legacy', 's_chat', 'r_parent', 'call_1', 's_child', 'r_child', 'dev', 'rev1', 'hash1', '2026-12-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO session_memory_settings (session_id, recall_enabled, updated_at)
		VALUES ('s_chat', 1, '2026-12-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatalf("ApplyMigrations: %v", err)
	}

	var rootRunID, taintJSON string
	var depth int
	if err := database.QueryRowContext(ctx, `
		SELECT root_run_id, depth, taint_labels_json FROM delegations WHERE id = 'dlg_legacy'
	`).Scan(&rootRunID, &depth, &taintJSON); err != nil {
		t.Fatal(err)
	}
	if rootRunID != "r_parent" || depth != 1 || taintJSON != "[]" {
		t.Fatalf("backfilled delegation = (%q, %d, %q), want (r_parent, 1, [])", rootRunID, depth, taintJSON)
	}

	var runTaint string
	if err := database.QueryRowContext(ctx, `SELECT flow_taint_json FROM agent_runs WHERE id = 'r_parent'`).Scan(&runTaint); err != nil {
		t.Fatal(err)
	}
	if runTaint != "[]" {
		t.Fatalf("flow_taint_json = %q, want []", runTaint)
	}

	// CHECK constraints reject depth < 1 and invalid external toggle values.
	if _, err := database.ExecContext(ctx, `UPDATE delegations SET depth = 0 WHERE id = 'dlg_legacy'`); err == nil {
		t.Fatal("expected CHECK failure for depth = 0")
	}
	if _, err := database.ExecContext(ctx, `UPDATE session_memory_settings SET external_recall_enabled = 2 WHERE session_id = 's_chat'`); err == nil {
		t.Fatal("expected CHECK failure for external_recall_enabled = 2")
	}
	if _, err := database.ExecContext(ctx, `UPDATE session_memory_settings SET external_delegation_enabled = -1 WHERE session_id = 's_chat'`); err == nil {
		t.Fatal("expected CHECK failure for external_delegation_enabled = -1")
	}

	// Verify TreeDelegationCount's query uses idx_delegations_root_run rather
	// than scanning the delegations table.
	var id, parent, notUsed int
	var detail string
	if err := database.QueryRowContext(ctx, `EXPLAIN QUERY PLAN SELECT COUNT(*) FROM delegations WHERE root_run_id = 'r_parent'`).Scan(&id, &parent, &notUsed, &detail); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(detail, "idx_delegations_root_run") {
		t.Fatalf("EXPLAIN QUERY PLAN = %q, want idx_delegations_root_run", detail)
	}
}
