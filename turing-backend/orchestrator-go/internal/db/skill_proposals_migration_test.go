package db

import (
	"context"
	"strings"
	"testing"
)

func TestSkillProposalsMigrationEnforcesInvariants(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	insertTestSession(t, ctx, database, "sess_skl")

	goodHash := strings.Repeat("a", 64)
	baseHash := strings.Repeat("b", 64)

	// Valid candidate proposal (empty base_revision_sha256, pending -> resolved_at NULL).
	if _, err := database.ExecContext(ctx, `
		INSERT INTO skill_proposals (
			id, proposal_kind, skill_id, import_id, bundle_hash, base_revision_sha256,
			source_session_id, source_run_id, source_tool_call_id, status, created_at, created_at_ns, updated_at
		) VALUES (
			'sklprop_1', 'candidate', 'writing/concise', 'sklimp_aaaaaaaa', ?, '',
			'sess_skl', 'run_1', 'tc_1', 'pending', '2026-12-31T00:00:00Z', 1000, '2026-12-31T00:00:00Z'
		)`, goodHash); err != nil {
		t.Fatalf("insert valid candidate: %v", err)
	}

	// Improvement without 64-hex base_revision_sha256 must fail CHECK.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO skill_proposals (
			id, proposal_kind, skill_id, import_id, bundle_hash, base_revision_sha256,
			source_session_id, status, created_at, created_at_ns, updated_at
		) VALUES (
			'sklprop_bad_imp', 'improvement', 'writing/concise', 'sklimp_bbbbbbbb', ?, '',
			'sess_skl', 'pending', '2026-12-31T00:00:00Z', 1001, '2026-12-31T00:00:00Z'
		)`, goodHash); err == nil {
		t.Fatal("improvement without base_revision_sha256 was accepted")
	}

	// Valid improvement proposal with 64-hex base_revision_sha256 succeeds.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO skill_proposals (
			id, proposal_kind, skill_id, import_id, bundle_hash, base_revision_sha256,
			source_session_id, source_run_id, source_tool_call_id, capability_changed,
			status, created_at, created_at_ns, updated_at
		) VALUES (
			'sklprop_2', 'improvement', 'writing/concise', 'sklimp_cccccccc', ?, ?,
			'sess_skl', 'run_1', 'tc_2', 1,
			'pending', '2026-12-31T00:00:00Z', 1002, '2026-12-31T00:00:00Z'
		)`, goodHash, baseHash); err != nil {
		t.Fatalf("insert valid improvement: %v", err)
	}

	// Duplicate (source_run_id, source_tool_call_id) must fail unique index.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO skill_proposals (
			id, proposal_kind, skill_id, import_id, bundle_hash, base_revision_sha256,
			source_session_id, source_run_id, source_tool_call_id, status, created_at, created_at_ns, updated_at
		) VALUES (
			'sklprop_dup', 'candidate', 'writing/other', 'sklimp_dddddddd', ?, '',
			'sess_skl', 'run_1', 'tc_1', 'pending', '2026-12-31T00:00:00Z', 1003, '2026-12-31T00:00:00Z'
		)`, goodHash); err == nil {
		t.Fatal("duplicate (source_run_id, source_tool_call_id) was accepted")
	}

	// Installed row without resolved_at must fail CHECK.
	if _, err := database.ExecContext(ctx, `
		UPDATE skill_proposals SET status = 'installed' WHERE id = 'sklprop_1'
	`); err == nil {
		t.Fatal("terminal status without resolved_at was accepted")
	}

	// Deleting session cascades and removes its skill_proposals rows.
	if _, err := database.ExecContext(ctx, `DELETE FROM sessions WHERE id = 'sess_skl'`); err != nil {
		t.Fatalf("delete session: %v", err)
	}
	var remaining int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM skill_proposals`).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatalf("remaining skill_proposals after session delete = %d, want 0", remaining)
	}
}
