package db

import (
	"context"
	"testing"
)

func TestA2APeersMigrationPreservesDecisionsAndAllowsA2APseudoServer(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0041_a2a_peers.sql")

	// Seed an existing local-provider egress decision to verify it survives the rebuild.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, created_at, updated_at)
		VALUES ('sess_a2a_mig', 'Mig', '2026-12-01T00:00:00Z', '2026-12-01T00:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_a2a_mig', 'sess_a2a_mig', 'user', 'hi', 'text', 1, '2026-12-01T00:00:00Z');
		INSERT INTO agent_runs (id, session_id, user_message_id, agent_id, trace_id, status, model_provider, model_name, created_at, state_version, state_updated_at, outcome_reason, assistant_content_sha256)
		VALUES ('run_a2a_mig', 'sess_a2a_mig', 'msg_a2a_mig', 'general_assistant', 'tr_a2a_mig', 'queued', 'ollama', 'qwen2.5:7b', '2026-12-01T00:00:00.000000000Z', 1, '2026-12-01T00:00:00.000000000Z', 'none', 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855');
		INSERT INTO run_egress_decisions (
			decision_id, decision_version, run_id, challenge_nonce,
			challenge_fingerprint, request_digest, provider, model_name,
			external_agent_id, external_credential_ref_hash, endpoint, endpoint_host,
			data_categories_json, selected_tools_json, skill_snapshot_fingerprint,
			memory_snapshot_fingerprint, recall_applicable, memory_profile_applicable,
			consent_granted_at, remote_mcp_servers_json, integration_endpoints_json
		) VALUES (
			'egress_mig', 3, 'run_a2a_mig', 'nonce_mig',
			'fp_mig', 'dig_mig', 'ollama', 'qwen2.5:7b',
			NULL, '', '', '',
			'["EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS","EGRESS_DATA_CATEGORY_TOOL_RESULTS"]',
			'["integrations/github.list_issues"]', 'skill_fp',
			'mem_fp', 0, 0,
			'2026-12-01T00:00:00Z', '[]',
			'[{"endpoint":"https://api.github.com","endpoint_host":"api.github.com","connection_id":"conn_1","display_name":"GH","tools":["github.list_issues"]}]'
		);
	`); err != nil {
		t.Fatalf("seed pre-0034 state: %v", err)
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatalf("ApplyMigrations: %v", err)
	}

	var (
		decisionVersion                                                       int
		runID, nonce, challengeFP, requestDigest, provider, modelName         string
		credHash, endpoint, endpointHost, catsJSON, toolsJSON, skillFP, memFP string
		recallApp, memProfileApp                                              int
		grantedAt, remoteMCPJSON, integrationJSON, a2aPeersJSON               string
	)
	if err := database.QueryRowContext(ctx, `
		SELECT decision_version, run_id, challenge_nonce, challenge_fingerprint, request_digest,
			provider, model_name, external_credential_ref_hash, endpoint, endpoint_host,
			data_categories_json, selected_tools_json, skill_snapshot_fingerprint,
			memory_snapshot_fingerprint, recall_applicable, memory_profile_applicable,
			consent_granted_at, remote_mcp_servers_json, integration_endpoints_json, a2a_peers_json
		FROM run_egress_decisions WHERE decision_id = 'egress_mig'`).Scan(
		&decisionVersion, &runID, &nonce, &challengeFP, &requestDigest,
		&provider, &modelName, &credHash, &endpoint, &endpointHost,
		&catsJSON, &toolsJSON, &skillFP, &memFP, &recallApp, &memProfileApp,
		&grantedAt, &remoteMCPJSON, &integrationJSON, &a2aPeersJSON,
	); err != nil {
		t.Fatalf("read preserved decision: %v", err)
	}
	if decisionVersion != 3 || runID != "run_a2a_mig" || nonce != "nonce_mig" ||
		challengeFP != "fp_mig" || requestDigest != "dig_mig" ||
		provider != "ollama" || modelName != "qwen2.5:7b" ||
		credHash != "" || endpoint != "" || endpointHost != "" ||
		skillFP != "skill_fp" || memFP != "mem_fp" ||
		recallApp != 0 || memProfileApp != 0 ||
		grantedAt != "2026-12-01T00:00:00Z" || remoteMCPJSON != "[]" ||
		a2aPeersJSON != "[]" || len(integrationJSON) < 20 {
		t.Fatalf("preserved decision columns drifted: ver=%d run=%q nonce=%q provider=%q model=%q skill=%q mem=%q a2a=%q",
			decisionVersion, runID, nonce, provider, modelName, skillFP, memFP, a2aPeersJSON)
	}

	// 'a2a' pseudo-server tool rows are allowed without an mcp_servers row.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO tools (id, server_name, tool_name, policy, schema_json, enabled, discovered_at, mcp_server_id, present)
		VALUES ('tool_a2a_1', 'a2a', 'a2a.peer', 'approval_required', '{}', 1, '2026-12-01T00:00:00Z', NULL, 1)
	`); err != nil {
		t.Fatalf("insert a2a pseudo tool: %v", err)
	}

	// An unknown NULL-server name is still rejected.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO tools (id, server_name, tool_name, policy, schema_json, enabled, discovered_at, mcp_server_id, present)
		VALUES ('tool_bad', 'rogue', 'rogue.call', 'approval_required', '{}', 1, '2026-12-01T00:00:00Z', NULL, 1)
	`); err == nil {
		t.Fatal("expected unregistered NULL server tool insert to fail")
	}

	// A local-provider egress decision backed only by an A2A peer is accepted.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_a2a_mig2', 'sess_a2a_mig', 'user', 'hi2', 'text', 2, '2026-12-01T00:00:01Z');
		INSERT INTO agent_runs (id, session_id, user_message_id, agent_id, trace_id, status, model_provider, model_name, created_at, state_version, state_updated_at, outcome_reason, assistant_content_sha256)
		VALUES ('run_a2a_mig2', 'sess_a2a_mig', 'msg_a2a_mig2', 'general_assistant', 'tr_a2a_mig2', 'queued', 'ollama', 'qwen2.5:7b', '2026-12-01T00:00:01.000000000Z', 1, '2026-12-01T00:00:01.000000000Z', 'none', 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855');
		INSERT INTO run_egress_decisions (
			decision_id, decision_version, run_id, challenge_nonce,
			challenge_fingerprint, request_digest, provider, model_name,
			external_agent_id, external_credential_ref_hash, endpoint, endpoint_host,
			data_categories_json, selected_tools_json, skill_snapshot_fingerprint,
			memory_snapshot_fingerprint, recall_applicable, memory_profile_applicable,
			consent_granted_at, remote_mcp_servers_json, integration_endpoints_json,
			a2a_peers_json
		) VALUES (
			'egress_mig2', 3, 'run_a2a_mig2', 'nonce_mig2',
			'fp_mig2', 'dig_mig2', 'ollama', 'qwen2.5:7b',
			NULL, '', '', '',
			'["EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS","EGRESS_DATA_CATEGORY_TOOL_RESULTS"]',
			'["a2a/a2a.peer"]', 'skill_fp',
			'mem_fp', 0, 0,
			'2026-12-01T00:00:01Z', '[]', '[]',
			'[{"peer_id":"a2a_1","peer_name":"peer","display_name":"Peer","endpoint":"https://peer.example","endpoint_host":"peer.example","tool_name":"a2a.peer"}]'
		);
	`); err != nil {
		t.Fatalf("insert local A2A egress decision: %v", err)
	}
}
