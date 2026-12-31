package db

import (
	"context"
	"testing"
)

func TestWebToolsMigrationReservesWebPseudoServerAndPreservesCarveOuts(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)

	for _, pseudoServer := range []string{"skills", "integrations", "memory", "team", "web"} {
		if _, err := database.ExecContext(ctx, `
			INSERT INTO tools (id, server_name, tool_name, policy, schema_json, enabled, discovered_at)
			VALUES (?, ?, ?, 'approval_required', '{}', 1, '2026-12-31T00:00:00Z')`,
			"tool_"+pseudoServer, pseudoServer, pseudoServer+".probe",
		); err != nil {
			t.Fatalf("pseudo-server %q was rejected on insert: %v", pseudoServer, err)
		}
	}
	for _, refused := range []string{"not-a-server", "Web", "WEB"} {
		if _, err := database.ExecContext(ctx, `
			INSERT INTO tools (id, server_name, tool_name, policy, schema_json, enabled, discovered_at)
			VALUES (?, ?, 'web.probe', 'approval_required', '{}', 1, '2026-12-31T00:00:00Z')`,
			"tool_refused_"+refused, refused,
		); err == nil {
			t.Fatalf("unregistered server %q was accepted on insert", refused)
		}
	}
	if _, err := database.ExecContext(ctx, `UPDATE tools SET server_name = 'web' WHERE id = 'tool_skills'`); err != nil {
		t.Fatalf("update to the web pseudo-server was rejected: %v", err)
	}
	if _, err := database.ExecContext(ctx, `UPDATE tools SET server_name = 'not-a-server' WHERE id = 'tool_web'`); err == nil {
		t.Fatal("an unregistered server name was accepted on update")
	}
}

func TestWebToolsMigrationRebuildsRunEgressDecisionsWithWebDestinations(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0035_web_tools.sql")

	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, created_at, updated_at)
		VALUES ('sess_pre_web', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES
			('msg_pre_web_u', 'sess_pre_web', 'user', 'hi', 'text', 1, '2026-12-31T00:00:00Z'),
			('msg_pre_web_a', 'sess_pre_web', 'assistant', '', 'text', 2, '2026-12-31T00:00:00Z'),
			('msg_local_web_u', 'sess_pre_web', 'user', 'fetch', 'text', 3, '2026-12-31T00:00:01Z'),
			('msg_local_web_a', 'sess_pre_web', 'assistant', '', 'text', 4, '2026-12-31T00:00:01Z')
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO agent_runs (id, session_id, user_message_id, assistant_message_id, agent_id, model_provider, model_name, status, outcome_reason, trace_id, created_at, state_version, state_updated_at, assistant_content_sha256)
		VALUES ('run_pre_web', 'sess_pre_web', 'msg_pre_web_u', 'msg_pre_web_a', 'general_assistant', 'openai_compatible', 'gpt-4o-mini', 'queued', 'none', 'trace_1', '2026-12-31T00:00:00.000000000Z', 1, '2026-12-31T00:00:00.000000000Z', '0000000000000000000000000000000000000000000000000000000000000000')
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
			'egress_pre_web', 3, 'run_pre_web', 'nonce_pre_web',
			'fp_pre_web', 'digest_pre_web', 'openai_compatible', 'gpt-4o-mini',
			NULL, '', 'https://api.openai.com/v1', 'api.openai.com',
			'["EGRESS_DATA_CATEGORY_CURRENT_MESSAGE"]', '[]', 'skill_fp',
			'mem_fp', 1, 0,
			'2026-12-31T00:00:00Z', '[]', '[]'
		)
	`); err != nil {
		t.Fatal(err)
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	var webDestinationsJSON string
	var decisionVersion int
	if err := database.QueryRowContext(ctx, `
		SELECT decision_version, web_destinations_json FROM run_egress_decisions WHERE decision_id = 'egress_pre_web'
	`).Scan(&decisionVersion, &webDestinationsJSON); err != nil {
		t.Fatal(err)
	}
	if decisionVersion != 3 || webDestinationsJSON != "[]" {
		t.Fatalf("preserved row = (version=%d, web_destinations_json=%q), want (3, \"[]\")", decisionVersion, webDestinationsJSON)
	}

	// Verify local-provider decisions carrying only web_destinations_json are now accepted.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO agent_runs (id, session_id, user_message_id, assistant_message_id, agent_id, model_provider, model_name, status, outcome_reason, trace_id, created_at, state_version, state_updated_at, assistant_content_sha256)
		VALUES ('run_local_web', 'sess_pre_web', 'msg_local_web_u', 'msg_local_web_a', 'general_assistant', 'ollama', 'llama3.2', 'queued', 'none', 'trace_2', '2026-12-31T00:00:01.000000000Z', 1, '2026-12-31T00:00:01.000000000Z', '0000000000000000000000000000000000000000000000000000000000000000')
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
			consent_granted_at, remote_mcp_servers_json, integration_endpoints_json,
			web_destinations_json
		) VALUES (
			'egress_local_web', 4, 'run_local_web', 'nonce_local_web',
			'fp_local_web', 'digest_local_web', 'ollama', 'llama3.2',
			NULL, '', '', '',
			'["EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS","EGRESS_DATA_CATEGORY_TOOL_RESULTS"]',
			'["web/web.fetch"]', 'skill_fp', 'mem_fp', 0, 0,
			'2026-12-31T00:00:01Z', '[]', '[]',
			'[{"kind":"fetch","display_name":"Web fetch","endpoint":"","endpoint_host":"public HTTPS","tools":["web.fetch"]}]'
		)
	`); err != nil {
		t.Fatalf("local-provider decision with web_destinations_json rejected: %v", err)
	}

	// Verify index and cascade delete survived the table rebuild.
	var indexExists int
	if err := database.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM sqlite_master
		WHERE type = 'index' AND name = 'idx_run_egress_decisions_provider_created'
		  AND tbl_name = 'run_egress_decisions'
	`).Scan(&indexExists); err != nil || indexExists != 1 {
		t.Fatalf("idx_run_egress_decisions_provider_created count=%d err=%v, want 1", indexExists, err)
	}
	if _, err := database.ExecContext(ctx, `DELETE FROM sessions WHERE id = 'sess_pre_web'`); err != nil {
		t.Fatal(err)
	}
	var remaining int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM run_egress_decisions`).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("remaining run_egress_decisions = %d err=%v, want 0 after cascade", remaining, err)
	}
}
