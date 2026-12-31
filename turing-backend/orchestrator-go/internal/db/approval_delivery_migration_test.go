package db

import (
	"context"
	"strings"
	"testing"
)

func TestApprovalDeliveryLedgerMigrationSchemaConstraintsAndCascade(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	// Verify table and partial index exist.
	exists, err := tableExists(ctx, database, "approval_deliveries")
	if err != nil || !exists {
		t.Fatalf("approval_deliveries exists=%v err=%v", exists, err)
	}
	var indexCount int
	if err := database.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM sqlite_master
		WHERE type = 'index' AND name IN ('idx_approval_deliveries_deliverable', 'idx_approval_deliveries_run')
	`).Scan(&indexCount); err != nil {
		t.Fatal(err)
	}
	if indexCount != 2 {
		t.Fatalf("approval_deliveries index count = %d, want 2", indexCount)
	}

	// Seed session -> message -> run -> approval -> delivery row and confirm
	// constraints + ON DELETE CASCADE clean up cleanly.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('sess_deliv', 'delivery test', 'active', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_u', 'sess_deliv', 'user', 'hi', 'text', 1, '2026-12-31T00:00:00Z');
		INSERT INTO messages (id, session_id, run_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_a', 'sess_deliv', 'run_deliv', 'assistant', '', 'text', 2, '2026-12-31T00:00:00Z');
		INSERT INTO agent_runs (id, session_id, user_message_id, assistant_message_id, agent_id, trace_id, status, outcome_reason, model_provider, model_name, created_at, state_version, state_updated_at, assistant_content_sha256)
		VALUES ('run_deliv', 'sess_deliv', 'msg_u', 'msg_a', 'general_assistant', 'trace_1', 'waiting_approval', 'none', 'ollama', 'qwen2.5:7b', '2026-12-31T00:00:00Z', 3, '2026-12-31T00:00:00.000000000Z', 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855');
		INSERT INTO approvals (id, run_id, agent_id, tool_name, args_json, args_hash, status, expires_at, created_at)
		VALUES ('appr_deliv', 'run_deliv', 'general_assistant', 'files.create', '{}', 'sha256:abc', 'approved', '2099-01-01T00:00:00Z', '2026-12-31T00:00:00Z');
		INSERT INTO approval_deliveries (approval_id, run_id, assignment_id, attempt, state_version, generation, approval_status, delivery_status, created_at, updated_at)
		VALUES ('appr_deliv', 'run_deliv', 'att_1', 1, 3, 1, 'approved', 'pending', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z');
	`); err != nil {
		t.Fatalf("seed delivery row: %v", err)
	}

	// Reject invalid delivery_status and zero state_version via CHECK constraints.
	if _, err := database.ExecContext(ctx, `
		UPDATE approval_deliveries SET delivery_status = 'unknown' WHERE approval_id = 'appr_deliv'
	`); err == nil {
		t.Fatal("expected CHECK constraint failure for invalid delivery_status")
	}
	if _, err := database.ExecContext(ctx, `
		UPDATE approval_deliveries SET state_version = 0 WHERE approval_id = 'appr_deliv'
	`); err == nil {
		t.Fatal("expected CHECK constraint failure for state_version = 0")
	}

	if _, err := VerifyDatabaseInvariants(ctx, database); err != nil {
		t.Fatalf("VerifyDatabaseInvariants with valid delivery row: %v", err)
	}

	// Deleting the session cascades cleanly to approval_deliveries.
	if _, err := database.ExecContext(ctx, `DELETE FROM sessions WHERE id = 'sess_deliv'`); err != nil {
		t.Fatalf("delete session: %v", err)
	}
	var remaining int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM approval_deliveries`).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatalf("remaining approval_deliveries after session delete = %d, want 0", remaining)
	}
}

func TestApprovalDeliveryRunMatchInvariantDetectsMismatch(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	const emptyHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('sess_inv', 'inv test', 'active', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_u1', 'sess_inv', 'user', 'one', 'text', 1, '2026-12-31T00:00:00Z');
		INSERT INTO messages (id, session_id, run_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_a1', 'sess_inv', 'run_1', 'assistant', '', 'text', 2, '2026-12-31T00:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_u2', 'sess_inv', 'user', 'two', 'text', 3, '2026-12-31T00:00:00Z');
		INSERT INTO messages (id, session_id, run_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_a2', 'sess_inv', 'run_2', 'assistant', '', 'text', 4, '2026-12-31T00:00:00Z');
		INSERT INTO agent_runs (id, session_id, user_message_id, assistant_message_id, agent_id, trace_id, status, outcome_reason, model_provider, model_name, created_at, state_version, state_updated_at, assistant_content_sha256)
		VALUES ('run_1', 'sess_inv', 'msg_u1', 'msg_a1', 'general_assistant', 'trace_1', 'waiting_approval', 'none', 'ollama', 'qwen2.5:7b', '2026-12-31T00:00:00Z', 2, '2026-12-31T00:00:00.000000000Z', ?);
		INSERT INTO agent_runs (id, session_id, user_message_id, assistant_message_id, agent_id, trace_id, status, outcome_reason, model_provider, model_name, created_at, state_version, state_updated_at, assistant_content_sha256)
		VALUES ('run_2', 'sess_inv', 'msg_u2', 'msg_a2', 'general_assistant', 'trace_2', 'running', 'none', 'ollama', 'qwen2.5:7b', '2026-12-31T00:00:00Z', 2, '2026-12-31T00:00:00.000000000Z', ?);
		INSERT INTO approvals (id, run_id, agent_id, tool_name, args_json, args_hash, status, expires_at, created_at)
		VALUES ('appr_mismatch', 'run_1', 'general_assistant', 'files.create', '{}', 'sha256:m', 'approved', '2099-01-01T00:00:00Z', '2026-12-31T00:00:00Z');
		INSERT INTO approval_deliveries (approval_id, run_id, assignment_id, attempt, state_version, generation, approval_status, delivery_status, created_at, updated_at)
		VALUES ('appr_mismatch', 'run_2', 'att_1', 1, 2, 1, 'approved', 'pending', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z');
	`, emptyHash, emptyHash); err != nil {
		t.Fatalf("seed mismatched delivery: %v", err)
	}

	report, err := VerifyDatabaseInvariants(ctx, database)
	if err == nil || report.Passed {
		t.Fatalf("VerifyDatabaseInvariants unexpectedly passed: report=%+v", report)
	}
	if !strings.Contains(err.Error(), "approval_delivery_run_match=1") {
		t.Fatalf("error %q missing approval_delivery_run_match=1", err)
	}
}
