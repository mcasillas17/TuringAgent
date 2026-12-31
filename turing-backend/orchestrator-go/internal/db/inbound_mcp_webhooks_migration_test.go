package db

import (
	"context"
	"testing"
)

func TestInboundMCPAndWebhooksMigrationPreservesRunEgressDecisions(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0039_inbound_mcp_and_webhooks.sql")

	// Seed a session, run, and populated run_egress_decisions row before 0034.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('sess_pre34', 'Pre 0034', 'active', '2026-10-01T00:00:00Z', '2026-10-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_pre34', 'sess_pre34', 'user', 'hello', 'text', 1, '2026-10-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO agent_runs (
			id, session_id, user_message_id, agent_id, trace_id, status,
			model_provider, model_name, created_at, state_version, state_updated_at,
			outcome_reason, assistant_content_sha256
		) VALUES (
			'run_pre34', 'sess_pre34', 'msg_pre34', 'general_assistant', 'trace_1', 'completed',
			'openai_compatible', 'gpt-4o-mini', '2026-10-01T00:00:00.000000000Z', 1, '2026-10-01T00:00:00.000000000Z',
			'none', '0000000000000000000000000000000000000000000000000000000000000000'
		)
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO run_egress_decisions (
			decision_id, decision_version, run_id, challenge_nonce,
			challenge_fingerprint, request_digest, provider, model_name,
			external_agent_id, external_credential_ref_hash, endpoint, endpoint_host,
			data_categories_json, selected_tools_json, skill_snapshot_fingerprint,
			memory_snapshot_fingerprint, recall_applicable, memory_profile_applicable,
			consent_granted_at, remote_mcp_servers_json, integration_endpoints_json
		) VALUES (
			'egress_pre34', 1, 'run_pre34', 'nonce_pre34',
			'fp_chal', 'req_dig', 'openai_compatible', 'gpt-4o-mini',
			NULL, '', 'https://api.openai.com/v1', 'api.openai.com',
			'["EGRESS_DATA_CATEGORY_CURRENT_MESSAGE"]', '["system/system.time"]', 'fp_skills',
			'fp_mem', 1, 1,
			'2026-10-01T00:00:00Z', '[]', '[]'
		)
	`); err != nil {
		t.Fatal(err)
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatalf("ApplyMigrations(0034): %v", err)
	}

	var decisionID, endpoint, memoryFP, webhookJSON string
	if err := database.QueryRowContext(ctx, `
		SELECT decision_id, endpoint, memory_snapshot_fingerprint, webhook_endpoints_json
		FROM run_egress_decisions
		WHERE run_id = 'run_pre34'
	`).Scan(&decisionID, &endpoint, &memoryFP, &webhookJSON); err != nil {
		t.Fatalf("read migrated run_egress_decisions: %v", err)
	}
	if decisionID != "egress_pre34" || endpoint != "https://api.openai.com/v1" || memoryFP != "fp_mem" || webhookJSON != "[]" {
		t.Fatalf("migrated row = (%q, %q, %q, %q)", decisionID, endpoint, memoryFP, webhookJSON)
	}

	// Verify index survived rebuild.
	var indexCount int
	if err := database.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM sqlite_master
		WHERE type = 'index' AND name = 'idx_run_egress_decisions_provider_created'
	`).Scan(&indexCount); err != nil || indexCount != 1 {
		t.Fatalf("index count = %d, err = %v; want 1", indexCount, err)
	}

	// Verify ON DELETE CASCADE from agent_runs survived rebuild.
	if _, err := database.ExecContext(ctx, `DELETE FROM sessions WHERE id = 'sess_pre34'`); err != nil {
		t.Fatal(err)
	}
	var remaining int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM run_egress_decisions WHERE run_id = 'run_pre34'`).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("remaining run_egress_decisions after session delete = %d, err = %v; want 0", remaining, err)
	}

	// Verify webhooks pseudo-server tool insert passes updated trigger.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO tools (id, server_name, tool_name, policy, schema_json, enabled, discovered_at, mcp_server_id, present)
		VALUES ('tool_wh', 'webhooks', 'webhooks.trigger', 'approval_required', '{}', 1, '2026-10-01T00:00:00Z', NULL, 1)
	`); err != nil {
		t.Fatalf("webhooks pseudo-server tool rejected by trigger: %v", err)
	}
}
