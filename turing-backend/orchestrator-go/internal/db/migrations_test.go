package db

import (
	"context"
	"database/sql"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestMessagesFTSStaysInSync(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	insertTestSession(t, ctx, database, "s1")

	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('m-insert', 's1', 'assistant', 'an inserted aurora', 'text', 1, datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	assertFTSMessageIDs(t, ctx, database, "aurora", 1, []string{"m-insert"})

	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('m-update', 's1', 'assistant', '', 'text', 2, datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx,
		`UPDATE messages SET content = 'the mitochondria is the powerhouse' WHERE id = 'm-update'`); err != nil {
		t.Fatal(err)
	}
	assertFTSMessageIDs(t, ctx, database, "mitochondria", 1, []string{"m-update"})
	if _, err := database.ExecContext(ctx,
		`UPDATE messages SET content = 'cellular respiration produces energy' WHERE id = 'm-update'`); err != nil {
		t.Fatal(err)
	}
	assertFTSMessageIDs(t, ctx, database, "mitochondria", 0, []string{})
	assertFTSMessageIDs(t, ctx, database, "respiration", 1, []string{"m-update"})

	if _, err := database.ExecContext(ctx, `DELETE FROM messages WHERE id = 'm-update'`); err != nil {
		t.Fatal(err)
	}
	assertFTSMessageIDs(t, ctx, database, "respiration", 0, []string{})
}

func TestMessagesFTSCascadeDeletePreservesOtherSessions(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	insertTestSession(t, ctx, database, "delete-me")
	insertTestSession(t, ctx, database, "keep-me")
	for _, row := range []struct{ id, sessionID string }{{"m-delete", "delete-me"}, {"m-keep", "keep-me"}} {
		if _, err := database.ExecContext(ctx, `
			INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
			VALUES (?, ?, 'user', 'shared cascade token', 'text', 1, datetime('now'))`, row.id, row.sessionID); err != nil {
			t.Fatal(err)
		}
	}
	assertFTSMessageIDs(t, ctx, database, "cascade", 2, []string{"m-delete", "m-keep"})
	if _, err := database.ExecContext(ctx, `DELETE FROM sessions WHERE id = 'delete-me'`); err != nil {
		t.Fatal(err)
	}
	assertFTSMessageIDs(t, ctx, database, "cascade", 1, []string{"m-keep"})
}

func TestApplyMigrationsIsIdempotentWithFTSData(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	insertTestSession(t, ctx, database, "s1")
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('m-idempotent', 's1', 'user', 'idempotent quasar', 'text', 1, datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatalf("second ApplyMigrations: %v", err)
	}
	assertFTSMessageIDs(t, ctx, database, "quasar", 1, []string{"m-idempotent"})
}

func TestMessagesFTSBackfillsMessagesFromBeforeMigration(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	applyMigration(t, ctx, database, "0001_initial.sql")
	applyMigration(t, ctx, database, "0002_go_runtime.sql")
	insertTestSession(t, ctx, database, "s1")
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('m-before-migration', 's1', 'user', 'preexisting nebula', 'text', 1, datetime('now'))`); err != nil {
		t.Fatal(err)
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	assertFTSMessageIDs(t, ctx, database, "nebula", 1, []string{"m-before-migration"})
}

func TestLatestSchemaVersionMatchesHighestRecordedMigration(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	var want string
	if err := database.QueryRowContext(ctx, `
		SELECT CASE WHEN instr(version, '_') > 0 THEN substr(version, 1, instr(version, '_') - 1) ELSE version END
		FROM schema_migrations
		ORDER BY version DESC
		LIMIT 1`).Scan(&want); err != nil {
		t.Fatal(err)
	}
	got, err := LatestSchemaVersion()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("latest schema version = %q, want %q", got, want)
	}
}

func TestApplyMigrationsRecordsEmbeddedMigrationsInLexicalOrder(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	rows, err := database.QueryContext(ctx, `SELECT version FROM schema_migrations ORDER BY rowid`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var got []string
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			t.Fatal(err)
		}
		got = append(got, version)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"0001_initial",
		"0002_go_runtime",
		"0003_messages_fts",
		"0003_tool_call_model_identity",
		"0004_execution_exit_gate",
		"0005_timestamp_ordering",
		"0006_skills",
		"0007_agents",
		"0008_integrations",
		"0009_automations",
		"0010_session_title_origin",
		"0010_telemetry",
		"0011_approval_rationale",
		"0011_file_skills",
		"0012_audit_read",
		"0012_derived_state_provenance",
		"0012_worker_capability_routing",
		"0013_internal_service_identities",
		"0013_send_message_idempotency",
		"0014_run_egress_decisions",
		"0014_session_deletion_withdrawal",
		"0015_session_lifecycle",
		"0016_mcp_registry",
		"0017_integrations_consumer",
		"0017_run_outcomes",
		"0018_mcp_approval_identity",
		"0019_memory_vault",
		"0020_queue_wait",
		"0021_approval_previews",
		"0022_explicit_cancel",
		"0023_agent_profile_settings",
		"0024_delegation_groundwork",
		"0025_jobs_run_index",
		"0026_delegations",
		"0027_session_deletion_parent",
		"0028_delegation_join",
		"0029_delegation_task",
		"0030_delegation_egress",
		"0031_attention",
		"0032_attended_claim",
		"0033_unattended_quiet",
		"0034_device_identity",
		"0035_web_tools",
		"0036_external_agent_providers_and_budgets",
		"0037_mcp_inline_tasks",
		"0038_mcp_server_auth",
		"0039_inbound_mcp_and_webhooks",
		"0040_delegation_handoff",
		"0041_a2a_peers",
		"0042_memory_governance_scoping",
		"0043_active_execution_slot_index",
		"0044_remote_mcp_oauth_and_inbound_a2a",
		"0045_memory_revisions_and_forgetting",
		"0046_mcp_deferred_operations",
		"0047_cjk_and_local_embeddings",
		"0048_channels_and_mail_integrations",
		"0049_provider_usage_and_timing",
		"0050_approval_delivery_ledger",
		"0051_durable_transcript_interleaving",
		"0052_brokered_team_ask_and_external_controls",
		"0053_proactive_github_watches",
		"0054_telegram_channel_platform",
		"0055_memory_observability_and_tool_evidence",
		"0056_mcp_elicitation_requests",
		"0057_oauth_imports_connectors_caldav_notion",
		"0058_attachments_and_modalities",
		"0059_bounded_retention_and_replay_watermarks",
		"0060_provider_capabilities_summaries_and_reminders",
		"0061_xtools",
		"0062_skill_proposals",
		"0063_whatsapp_and_teams_channel_platforms",
		"0064_xtool_sandbox_tests_and_revisions",
		"0065_mcp_url_elicitation",
		"0066_session_local_engine",
		"0067_agent_harnesses",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("applied migrations = %v, want %v", got, want)
	}
}

func TestMCPRegistryMigrationRegistersServersAndLinksTools(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0016_mcp_registry.sql")
	if _, err := database.ExecContext(ctx, `
		INSERT INTO tools (id, server_name, tool_name, policy, schema_json, enabled, discovered_at)
		VALUES
			('tool_system', 'system', 'system.time', 'safe', '{}', 1, '2026-08-21T00:00:00Z'),
			('tool_vendor', 'legacy-vendor', 'vendor.lookup', 'safe', '{}', 1, '2026-08-21T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	rows, err := database.QueryContext(ctx, `
		SELECT s.name, s.tier, s.enabled, t.tool_name, t.enabled
		FROM mcp_servers s
		LEFT JOIN tools t ON t.mcp_server_id = s.id
		ORDER BY s.name, t.tool_name
	`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var got []string
	for rows.Next() {
		var name, tier string
		var serverEnabled int
		var toolName sql.NullString
		var toolEnabled sql.NullInt64
		if err := rows.Scan(&name, &tier, &serverEnabled, &toolName, &toolEnabled); err != nil {
			t.Fatal(err)
		}
		got = append(got, fmt.Sprintf("%s:%s:%d:%s:%d", name, tier, serverEnabled, toolName.String, toolEnabled.Int64))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"files:bundled:1::0",
		"legacy-vendor:local_container:0:vendor.lookup:0",
		"system:bundled:1:system.time:1",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("registry rows = %v, want %v", got, want)
	}
}

// TestMCPApprovalIdentityMigrationAddsNullableForeignKeyColumn proves the
// schema shape 0018_mcp_approval_identity.sql adds: tool_calls gains a
// nullable mcp_server_id column with a foreign key to mcp_servers(id)
// whose ON DELETE action is SET NULL (never CASCADE — deleting a server
// must never delete the tool_calls history of a run that already called
// it, only sever this specific binding — see
// ApprovalEnforcer.ConsumeApprovalForThirdParty, which fails closed on a
// NULL binding), plus a supporting index.
func TestMCPApprovalIdentityMigrationAddsNullableForeignKeyColumn(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	rows, err := database.QueryContext(ctx, `PRAGMA table_info(tool_calls)`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	foundColumn := false
	for rows.Next() {
		var columnID, notNull, primaryKey int
		var name, columnType string
		var defaultValue sql.NullString
		if err := rows.Scan(&columnID, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			t.Fatal(err)
		}
		if name == "mcp_server_id" {
			foundColumn = true
			if notNull != 0 {
				t.Fatalf("mcp_server_id notnull = %d, want 0 (nullable)", notNull)
			}
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if !foundColumn {
		t.Fatal("tool_calls.mcp_server_id column is missing")
	}

	fkRows, err := database.QueryContext(ctx, `PRAGMA foreign_key_list(tool_calls)`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = fkRows.Close() }()
	foundFK := false
	for fkRows.Next() {
		var id, seq int
		var refTable, fromColumn, onUpdate, onDelete, match string
		var toColumn sql.NullString
		if err := fkRows.Scan(&id, &seq, &refTable, &fromColumn, &toColumn, &onUpdate, &onDelete, &match); err != nil {
			t.Fatal(err)
		}
		if fromColumn != "mcp_server_id" {
			continue
		}
		foundFK = true
		if refTable != "mcp_servers" {
			t.Fatalf("mcp_server_id references %q, want mcp_servers", refTable)
		}
		if onDelete != "SET NULL" {
			t.Fatalf("mcp_server_id ON DELETE = %q, want SET NULL", onDelete)
		}
	}
	if err := fkRows.Err(); err != nil {
		t.Fatal(err)
	}
	if !foundFK {
		t.Fatal("tool_calls.mcp_server_id has no foreign key to mcp_servers")
	}

	var indexCount int
	if err := database.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND tbl_name = 'tool_calls' AND name = 'idx_tool_calls_mcp_server_id'
	`).Scan(&indexCount); err != nil {
		t.Fatal(err)
	}
	if indexCount != 1 {
		t.Fatal("idx_tool_calls_mcp_server_id index is missing")
	}
}

// TestMCPApprovalIdentityMigrationNeverBackfillsPreMigrationToolCalls proves
// finding #1 of the post-merge round-3 review: this migration's ALTER TABLE
// adds tool_calls.mcp_server_id as a nullable column with no backfill at
// all. An earlier version of this migration backfilled by matching each
// existing row's own server_name against whichever mcp_servers row
// currently carries that name — unsafe, because a server name can be freely
// reused after its original row is deleted (DeleteMcpServer) and a
// different, unrelated server explicitly registered under that exact same
// name *before* an operator ever applies this migration. Backfilling by
// name in that case would silently rebind a historical tool_calls row — and
// any approval created and approved against it — from the server it was
// actually dispatched against to the id of a completely unrelated server
// that merely happens to share its name now, exactly the gap
// ConsumeApprovalForThirdParty's own immutable-id comparison exists to close
// (approvals/service.go) and exactly what that comparison's own NULL/empty
// fail-closed branch depends on this migration never silently defeating.
// Every pre-0018 row is therefore left NULL unconditionally — the identical
// fail-closed state a genuinely deleted server's own rows are left in going
// forward by ON DELETE SET NULL — regardless of whether its server_name
// currently resolves to the still-original server, an unrelated server that
// reused the name, or nothing at all.
//
// See TestConsumeApprovalForThirdPartyRefusesLegacyPreMigrationApprovalAfterNameReregistered
// (mcpregistry package) for the service-layer proof that this NULL binding
// actually refuses a third-party dispatch to a same-named replacement
// server, and repository's own
// TestRecordToolCallBeforePopulatesMCPServerIDFromCurrentRegistry for proof
// that every *new*, post-migration tool call still persists its own
// current, correctly-resolved id at insert time (recordToolCallBeforeTx),
// entirely unaffected by this migration carrying no backfill of its own.
func TestMCPApprovalIdentityMigrationNeverBackfillsPreMigrationToolCalls(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0018_mcp_approval_identity.sql")

	// Server A: registered before the migration ever runs — the real row
	// a pre-migration tool call (and its approval) was actually
	// dispatched against.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO mcp_servers (id, name, transport, url, tier, enabled, created_at)
		VALUES ('mcp_vendor_a', 'vendor', 'http', 'http://vendor-a:9000/mcp', 'local_container', 0, datetime('now'))
	`); err != nil {
		t.Fatal(err)
	}
	// Server C: registered before the migration too, and never touched
	// again afterward — the "obviously safe" case a smarter, conditional
	// backfill might be tempted to still special-case. It must be left
	// NULL just the same: this migration adds no backfill of any kind,
	// not even for a server whose identity never changed.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO mcp_servers (id, name, transport, url, tier, enabled, created_at)
		VALUES ('mcp_unchanged', 'unchanged-vendor', 'http', 'http://unchanged:9000/mcp', 'local_container', 0, datetime('now'))
	`); err != nil {
		t.Fatal(err)
	}

	if _, err := database.ExecContext(ctx, `PRAGMA foreign_keys = OFF`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO tool_calls (id, run_id, agent_id, server_name, tool_name, args_json, args_hash, status, created_at)
		VALUES
			('call_vendor', 'run_missing', 'general_assistant', 'vendor', 'vendor.write', '{}', 'sha256:x', 'completed', datetime('now')),
			('call_unchanged', 'run_missing', 'general_assistant', 'unchanged-vendor', 'unchanged-vendor.write', '{}', 'sha256:x', 'completed', datetime('now')),
			('call_skills', 'run_missing', 'general_assistant', 'skills', 'skills.search', '{}', 'sha256:x', 'completed', datetime('now')),
			('call_gone', 'run_missing', 'general_assistant', 'deleted-vendor', 'deleted-vendor.write', '{}', 'sha256:x', 'completed', datetime('now'))
	`); err != nil {
		t.Fatal(err)
	}
	// A pre-0018 approval for call_vendor, already approved — the exact
	// state a legacy, not-yet-consumed third-party approval is left in
	// across this upgrade.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO approvals (id, run_id, tool_call_id, agent_id, tool_name, args_json, args_hash, status, expires_at, created_at)
		VALUES ('appr_vendor', 'run_missing', 'call_vendor', 'general_assistant', 'vendor.write', '{}', 'sha256:x', 'approved', datetime('now', '+1 hour'), datetime('now'))
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `PRAGMA foreign_keys = ON`); err != nil {
		t.Fatal(err)
	}

	// Before the migration ever runs: server A is deleted and a
	// brand-new, otherwise-unrelated server B is explicitly registered
	// under A's exact former name "vendor" — the collision a name-based
	// backfill would get wrong.
	if _, err := database.ExecContext(ctx, `DELETE FROM mcp_servers WHERE id = 'mcp_vendor_a'`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO mcp_servers (id, name, transport, url, tier, enabled, created_at)
		VALUES ('mcp_vendor_b', 'vendor', 'http', 'http://vendor-b:9000/mcp', 'local_container', 0, datetime('now'))
	`); err != nil {
		t.Fatal(err)
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	for _, id := range []string{"call_vendor", "call_unchanged", "call_skills", "call_gone"} {
		var got sql.NullString
		if err := database.QueryRowContext(ctx, `SELECT mcp_server_id FROM tool_calls WHERE id = ?`, id).Scan(&got); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if got.Valid {
			t.Fatalf("%s mcp_server_id = %+v, want NULL: migration 0018 must never backfill any pre-existing row", id, got)
		}
	}

	// The migration itself never touches approvals: appr_vendor survives
	// untouched, still "approved" — it is ConsumeApprovalForThirdParty's
	// own NULL-binding comparison (proven at the service layer by
	// TestConsumeApprovalForThirdPartyRefusesLegacyPreMigrationApprovalAfterNameReregistered)
	// that refuses to let it authorise a call to B, not this schema
	// migration marking it consumed, denied, or expired.
	var approvalStatus string
	if err := database.QueryRowContext(ctx, `SELECT status FROM approvals WHERE id = 'appr_vendor'`).Scan(&approvalStatus); err != nil {
		t.Fatal(err)
	}
	if approvalStatus != "approved" {
		t.Fatalf("appr_vendor status = %q, want still approved", approvalStatus)
	}
}

func TestRunEgressMigrationFailsQueuedRemoteWorkWithoutConsent(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	names, err := migrationNames()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if name == "0014_run_egress_decisions.sql" {
			break
		}
		applyMigration(t, ctx, database, name)
	}
	const createdAt = "2026-08-20T01:02:03.000000000Z"
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('sess_remote_legacy', 'Legacy remote', 'active', ?, ?);
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES
			('msg_remote_user', 'sess_remote_legacy', 'user', 'legacy remote', 'text', 1, ?),
			('msg_remote_assistant', 'sess_remote_legacy', 'assistant', '', 'text', 2, ?);
		INSERT INTO agent_runs (
			id, session_id, user_message_id, assistant_message_id, agent_id,
			trace_id, status, model_provider, model_name, created_at
		) VALUES (
			'run_remote_legacy', 'sess_remote_legacy', 'msg_remote_user',
			'msg_remote_assistant', 'general_assistant', 'trace_remote_legacy',
			'queued', 'openai_compatible', 'legacy-model', ?
		);
		INSERT INTO jobs (
			id, run_id, agent_id, status, payload_json, created_at, created_at_ns
		) VALUES (
			'job_remote_legacy', 'run_remote_legacy', 'general_assistant',
			'pending', '{}', ?, 1
		);
		INSERT INTO send_message_idempotency (
			idempotency_key, session_id, request_fingerprint, user_message_id,
			assistant_message_id, run_id, job_id, trace_id,
			queued_event_sequence, created_at
		) VALUES (
			'legacy-remote-key', 'sess_remote_legacy', 'legacy-fingerprint',
			'msg_remote_user', 'msg_remote_assistant', 'run_remote_legacy',
			'job_remote_legacy', 'trace_remote_legacy', 1, ?
		)
	`, createdAt, createdAt, createdAt, createdAt, createdAt, createdAt, createdAt); err != nil {
		t.Fatal(err)
	}
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	var runStatus, runCode, jobStatus, jobCode string
	if err := database.QueryRowContext(ctx, `
		SELECT r.status, r.error_code, j.status, j.error_code
		FROM agent_runs r JOIN jobs j ON j.run_id = r.id
		WHERE r.id = 'run_remote_legacy'
	`).Scan(&runStatus, &runCode, &jobStatus, &jobCode); err != nil {
		t.Fatal(err)
	}
	if runStatus != "failed" || jobStatus != "failed" ||
		runCode != "egress_decision_required" || jobCode != "egress_decision_required" {
		t.Fatalf("legacy remote statuses = run %s/%s job %s/%s", runStatus, runCode, jobStatus, jobCode)
	}
	var eventType, payload string
	if err := database.QueryRowContext(ctx, `
		SELECT type, payload_json FROM events WHERE run_id = 'run_remote_legacy'
	`).Scan(&eventType, &payload); err != nil {
		t.Fatal(err)
	}
	if eventType != "agent.run.failed" ||
		!strings.Contains(payload, `"outcomeReason":"policy_denied"`) ||
		strings.Contains(payload, "egress_decision_required") ||
		strings.Contains(payload, "remote run was queued before explicit egress consent") {
		t.Fatalf("legacy remote failure event = %s %s", eventType, payload)
	}
	var idempotencyRows int
	if err := database.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM send_message_idempotency WHERE run_id = 'run_remote_legacy'`).
		Scan(&idempotencyRows); err != nil {
		t.Fatal(err)
	}
	if idempotencyRows != 0 {
		t.Fatalf("legacy remote idempotency rows = %d, want 0", idempotencyRows)
	}
}

func TestWorkerCapabilityMigrationBackfillsPopulatedJobsForKeysetOrdering(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	names, err := migrationNames()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if name == "0012_worker_capability_routing.sql" {
			break
		}
		applyMigration(t, ctx, database, name)
	}
	insertTestSession(t, ctx, database, "routing-upgrade")
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('routing-message', 'routing-upgrade', 'user', 'route these jobs', 'text', 1, '2026-01-01T00:00:00Z');
		INSERT INTO agent_runs (
			id, session_id, user_message_id, agent_id, trace_id, status,
			model_provider, model_name, created_at
		) VALUES (
			'routing-run', 'routing-upgrade', 'routing-message', 'general_assistant',
			'routing-trace', 'queued', 'ollama', 'qwen2.5:7b', '2026-01-01T00:00:00Z'
		);
		INSERT INTO messages (id, session_id, run_id, role, content, content_type, sequence, created_at)
		VALUES ('routing-answer', 'routing-upgrade', 'routing-run', 'assistant', '', 'text', 2, '2026-01-01T00:00:00Z');
		UPDATE agent_runs SET assistant_message_id = 'routing-answer' WHERE id = 'routing-run';
		INSERT INTO jobs (id, run_id, agent_id, status, payload_json, created_at)
		VALUES
			('job-no-fraction', 'routing-run', 'general_assistant', 'pending', '{}', '2026-01-01T00:00:00Z'),
			('job-one-digit', 'routing-run', 'general_assistant', 'pending', '{}', '2026-01-01T00:00:00.1Z'),
			('job-nine-digits', 'routing-run', 'general_assistant', 'pending', '{}', '2026-01-01T00:00:00.100000002Z')`); err != nil {
		t.Fatal(err)
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC).UnixNano()
	rows, err := database.QueryContext(ctx, `
		SELECT id, created_at_ns
		FROM jobs
		WHERE status = 'pending'
		  AND (created_at_ns > ? OR (created_at_ns = ? AND id > ?))
		ORDER BY created_at_ns, id
		LIMIT 2
	`, base, base, "job-no-fraction")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var gotIDs []string
	var gotTimestamps []int64
	for rows.Next() {
		var id string
		var createdAtNS int64
		if err := rows.Scan(&id, &createdAtNS); err != nil {
			t.Fatal(err)
		}
		gotIDs = append(gotIDs, id)
		gotTimestamps = append(gotTimestamps, createdAtNS)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"job-one-digit", "job-nine-digits"}; !reflect.DeepEqual(gotIDs, want) {
		t.Fatalf("keyset page IDs = %v, want %v", gotIDs, want)
	}
	if want := []int64{base + 100_000_000, base + 100_000_002}; !reflect.DeepEqual(gotTimestamps, want) {
		t.Fatalf("backfilled created_at_ns = %v, want %v", gotTimestamps, want)
	}
}

// 0009 rebuilds audit_logs to widen its actor CHECK. A rebuild that dropped
// rows would erase the record of what already happened, which is the one thing
// an audit table must never do.
func TestAuditRebuildKeepsExistingRowsAndAcceptsAutomationActors(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	for _, name := range []string{
		"0001_initial.sql", "0002_go_runtime.sql", "0003_messages_fts.sql",
		"0003_tool_call_model_identity.sql", "0004_execution_exit_gate.sql",
		"0005_timestamp_ordering.sql", "0006_skills.sql",
	} {
		applyMigration(t, ctx, database, name)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO audit_logs (id, correlation_id, actor_type, actor_id, action, target, payload_json, created_at)
		VALUES ('audit_first', 'run_1', 'client', 'actor_1', 'approval.approved', 'appr_1', '{"toolName":"files.update"}', '2026-01-01T00:00:00Z'),
		       ('audit_second', 'run_2', 'runtime', NULL, 'tool.call.before', 'call_1', '{"toolName":"files.read"}', '2026-01-02T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	var firstRowID, secondRowID int64
	if err := database.QueryRowContext(ctx, `SELECT rowid FROM audit_logs WHERE id = 'audit_first'`).Scan(&firstRowID); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRowContext(ctx, `SELECT rowid FROM audit_logs WHERE id = 'audit_second'`).Scan(&secondRowID); err != nil {
		t.Fatal(err)
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	// Every column, not just the one the migration widened: an INSERT…SELECT
	// with two TEXT columns transposed would corrupt the whole table and still
	// leave actor_type looking right.
	var correlationID, actorType, actorID, action, target, payload, createdAt string
	var rowID int64
	if err := database.QueryRowContext(ctx, `
		SELECT rowid, correlation_id, actor_type, COALESCE(actor_id, ''), action, target, payload_json, created_at
		FROM audit_logs WHERE id = 'audit_first'`).Scan(
		&rowID, &correlationID, &actorType, &actorID, &action, &target, &payload, &createdAt); err != nil {
		t.Fatalf("the pre-existing audit row did not survive the rebuild: %v", err)
	}
	got := []string{correlationID, actorType, actorID, action, target, payload, createdAt}
	// created_at is normalized to the canonical fixed-width form by 0012 (see
	// TestAuditReadMigrationNormalizesLegacyVariableWidthCreatedAt), so the
	// inserted "2026-01-01T00:00:00Z" is expected to come back zero-padded.
	want := []string{"run_1", "client", "actor_1", "approval.approved", "appr_1", `{"toolName":"files.update"}`, "2026-01-01T00:00:00.000000000Z"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("preserved row = %q, want %q", got, want)
	}
	// rowid is what audit reads order by, so a rebuild that renumbered would
	// silently reorder history.
	if rowID != firstRowID {
		t.Fatalf("rowid changed from %d to %d", firstRowID, rowID)
	}
	var secondAfter int64
	if err := database.QueryRowContext(ctx, `SELECT rowid FROM audit_logs WHERE id = 'audit_second'`).Scan(&secondAfter); err != nil {
		t.Fatal(err)
	}
	if secondAfter != secondRowID {
		t.Fatalf("second rowid changed from %d to %d", secondRowID, secondAfter)
	}
	// The rename drops the old indexes with the old table; the migration has
	// to put them back or every audit read becomes a scan.
	for _, index := range []string{"idx_audit_action", "idx_audit_correlation"} {
		var exists int
		if err := database.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = ? AND tbl_name = 'audit_logs'`,
			index).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if exists != 1 {
			t.Fatalf("index %s is missing after the rebuild", index)
		}
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO audit_logs (id, correlation_id, actor_type, actor_id, action, target, payload_json, created_at)
		VALUES ('audit_auto', 'run_1', 'automation', 'auto_1', 'approval.approved', 'appr_2', '{"unattended":true}', '2026-01-02T00:00:00Z')`); err != nil {
		t.Fatalf("an automation actor was rejected: %v", err)
	}
	// The constraint is widened, not removed.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO audit_logs (id, actor_type, action, created_at)
		VALUES ('audit_bogus', 'whoever', 'approval.approved', '2026-01-03T00:00:00Z')`); err == nil {
		t.Fatal("an unknown actor kind was accepted")
	}
}

func TestCurrentSchemaVersionUsesLatestEmbeddedMigrationPrefix(t *testing.T) {
	got, err := CurrentSchemaVersion()
	if err != nil {
		t.Fatal(err)
	}
	if got != "0067" {
		t.Fatalf("CurrentSchemaVersion = %q, want 0067", got)
	}
}

func TestChannelsMigrationWidensAuditActorTypeAndEnforcesContentFreeDrops(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	for _, index := range []string{
		"idx_audit_action",
		"idx_audit_correlation",
		"idx_audit_created_at",
		"idx_audit_target",
		"idx_audit_remote_egress_blocked",
	} {
		var exists int
		if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = ?`, index).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if exists != 1 {
			t.Fatalf("index %s missing after 0048 rebuild", index)
		}
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO audit_logs (id, correlation_id, actor_type, actor_id, action, target, payload_json, created_at)
		VALUES ('audit_ch', 'req_ch', 'channel-gateway', '127.0.0.1:9999', 'auth.failed', '/turing.v1.RuntimeService/ConnectWorker', '{}', '2026-12-31T00:00:00Z')
	`); err != nil {
		t.Fatalf("channel-gateway actor_type rejected: %v", err)
	}
	insertTestSession(t, ctx, database, "sess_ch_0048")
	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_bindings (
			id, platform, display_name, workspace_id, owner_user_id, dm_channel_id, session_id,
			app_token_ciphertext, app_token_hint, bot_token_ciphertext, bot_token_hint,
			status, allow_pointer_fallback, scope_snapshot_json, consent_granted_at, created_at, updated_at
		) VALUES (
			'chb_1', 'slack', 'My Slack DM', 'T123', 'U123', 'D123', 'sess_ch_0048',
			X'0102030405', '••••1234', X'0102030405', '••••5678',
			'active', 1, '{}', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z'
		)
	`); err != nil {
		t.Fatalf("insert active channel_binding failed: %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_deliveries (
			id, binding_id, session_id, delivery_key, subject_id, reason,
			state_version, generation, sequence, status, payload_text,
			attempt_count, max_attempts, next_attempt_at, created_at, updated_at, expires_at
		) VALUES (
			'chd_drop_with_body', 'chb_1', 'sess_ch_0048', 'k1', 'run_1', 'turn_reply',
			1, 1, 1, 'dropped', 'must be rejected',
			0, 3, '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2027-01-07T00:00:00Z'
		)
	`); err == nil {
		t.Fatal("expected CHECK constraint to reject dropped delivery carrying payload_text")
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_deliveries (
			id, binding_id, session_id, delivery_key, subject_id, reason,
			state_version, generation, sequence, status, payload_text,
			attempt_count, max_attempts, next_attempt_at, created_at, updated_at, expires_at
		) VALUES (
			'chd_bad_reason', 'chb_1', 'sess_ch_0048', 'k2', 'run_1', 'progress',
			1, 1, 1, 'queued', 'nope',
			0, 3, '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2027-01-07T00:00:00Z'
		)
	`); err == nil {
		t.Fatal("expected CHECK constraint to reject non-closed delivery reason 'progress'")
	}
}

func TestDurableTranscriptInterleavingMigrationBackfillsEventSequence(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0051_durable_transcript_interleaving.sql")
	insertTestSession(t, ctx, database, "sess_backfill")

	const ts = "2026-10-01T00:00:00.000000000Z"
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES
			('msg_u1', 'sess_backfill', 'user', 'hello', 'text', 1, ?),
			('msg_orphan', 'sess_backfill', 'system', 'orphan', 'text', 3, ?)
	`, ts, ts); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, run_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_a1', 'sess_backfill', 'run_1', 'assistant', 'world', 'text', 2, ?)
	`, ts); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO agent_runs (
			id, session_id, user_message_id, assistant_message_id, agent_id, trace_id, status,
			model_provider, model_name, created_at, state_version, state_updated_at, outcome_reason,
			assistant_content_sha256
		)
		VALUES (
			'run_1', 'sess_backfill', 'msg_u1', 'msg_a1', 'general_assistant', 'trace_1', 'completed',
			'ollama', 'qwen2.5:7b', ?, 2, ?, 'none',
			'486ea46224d1bb4fb680f34f7c9ad96a8f24ec88be73ea8e5a6c65260e9cb8a7'
		)
	`, ts, ts); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO events (id, session_id, run_id, trace_id, sequence, type, payload_json, created_at)
		VALUES
			('evt_1', 'sess_backfill', NULL, 'trace_1', 1, 'session.updated', '{}', ?),
			('evt_2', 'sess_backfill', 'run_1', 'trace_1', 2, 'agent.run.queued', '{}', ?),
			('evt_3', 'sess_backfill', 'run_1', 'trace_1', 5, 'message.delta', '{"delta":"world"}', ?)
	`, ts, ts, ts); err != nil {
		t.Fatal(err)
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatalf("ApplyMigrations: %v", err)
	}

	want := map[string]int64{
		"msg_u1":     2,
		"msg_a1":     2,
		"msg_orphan": 0,
	}
	for id, wantSeq := range want {
		var gotSeq int64
		if err := database.QueryRowContext(ctx, `SELECT event_sequence FROM messages WHERE id = ?`, id).Scan(&gotSeq); err != nil {
			t.Fatalf("scan event_sequence for %s: %v", id, err)
		}
		if gotSeq != wantSeq {
			t.Fatalf("message %s event_sequence = %d, want %d", id, gotSeq, wantSeq)
		}
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, event_sequence, created_at)
		VALUES ('msg_neg', 'sess_backfill', 'user', 'bad', 'text', 4, -1, ?)
	`, ts); err == nil {
		t.Fatal("negative event_sequence was accepted")
	}
	if _, err := VerifyDatabaseInvariants(ctx, database); err != nil {
		t.Fatalf("VerifyDatabaseInvariants after backfill: %v", err)
	}
	if _, err := VerifyFTS5DeepIntegrity(ctx, database); err != nil {
		t.Fatalf("VerifyFTS5DeepIntegrity after backfill: %v", err)
	}
}

func TestExternalAgentProvidersAndBudgetsMigrationBackfillsDefaults(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0036_external_agent_providers_and_budgets.sql")
	if _, err := database.ExecContext(ctx, `
		INSERT INTO external_agents (id, display_name, provider, base_url, model, credential_ref, created_at, updated_at)
		VALUES ('agent_legacy', 'Claude', 'anthropic', 'https://api.anthropic.com/v1', 'claude-sonnet-4-5', 'claude', '2026-10-01T00:00:00Z', '2026-10-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	var displayName, provider, baseURL, model, credentialRef, wireProtocol string
	var contextWindowTokens, maxOutputTokens int
	if err := database.QueryRowContext(ctx, `
		SELECT display_name, provider, base_url, model, credential_ref, wire_protocol, context_window_tokens, max_output_tokens
		FROM external_agents
		WHERE id = 'agent_legacy'
	`).Scan(&displayName, &provider, &baseURL, &model, &credentialRef, &wireProtocol, &contextWindowTokens, &maxOutputTokens); err != nil {
		t.Fatal(err)
	}
	if displayName != "Claude" || provider != "anthropic" ||
		baseURL != "https://api.anthropic.com/v1" || model != "claude-sonnet-4-5" ||
		credentialRef != "claude" {
		t.Fatalf("upgraded existing fields = %q/%q/%q/%q/%q, want original row intact",
			displayName, provider, baseURL, model, credentialRef)
	}
	if wireProtocol != "auto" || contextWindowTokens != 0 || maxOutputTokens != 0 {
		t.Fatalf("upgraded defaults = protocol %q context %d maxOutput %d, want auto / 0 / 0",
			wireProtocol, contextWindowTokens, maxOutputTokens)
	}
}

func TestDerivedStateCascadeKeysAreExplicitlyNonNull(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	for _, check := range []struct {
		table  string
		column string
	}{
		{table: "session_external_agent", column: "session_id"},
		{table: "automation_runs", column: "run_id"},
	} {
		rows, err := database.QueryContext(ctx, "PRAGMA table_info("+quoteSQLiteIdentifier(check.table)+")")
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for rows.Next() {
			var columnID, notNull, primaryKey int
			var name, columnType string
			var defaultValue sql.NullString
			if err := rows.Scan(
				&columnID,
				&name,
				&columnType,
				&notNull,
				&defaultValue,
				&primaryKey,
			); err != nil {
				_ = rows.Close()
				t.Fatal(err)
			}
			if name == check.column {
				found = true
				if notNull != 1 {
					_ = rows.Close()
					t.Fatalf("%s.%s notnull = %d, want 1", check.table, check.column, notNull)
				}
			}
		}
		if err := rows.Close(); err != nil {
			t.Fatal(err)
		}
		if !found {
			t.Fatalf("%s.%s is missing", check.table, check.column)
		}
	}
}

func TestDerivedStateProvenanceMigrationPreservesExistingRows(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	names, err := migrationNames()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if name == "0012_derived_state_provenance.sql" {
			break
		}
		applyMigration(t, ctx, database, name)
	}

	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('session_before_provenance', 'Existing', 'active', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('message_before_provenance', 'session_before_provenance', 'user', 'hello', 'text', 1, '2026-01-01T00:00:00Z');
		INSERT INTO agent_runs (id, session_id, user_message_id, agent_id, trace_id, status, model_provider, model_name, created_at)
		VALUES ('run_before_provenance', 'session_before_provenance', 'message_before_provenance', 'general_assistant', 'trace_before_provenance', 'completed', 'ollama', 'llama3.2', '2026-01-01T00:00:00Z');
		INSERT INTO external_agents (id, display_name, provider, base_url, model, credential_ref, created_at, updated_at)
		VALUES ('agent_before_provenance', 'Remote', 'openai', 'https://example.com/v1', 'model', 'remote', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z');
		INSERT INTO session_external_agent (session_id, agent_id, routed_at)
		VALUES ('session_before_provenance', 'agent_before_provenance', '2026-01-01T00:00:00Z');
		INSERT INTO automation_runs (run_id, automation_id, automation_name, allowed_tools_json, fired_at)
		VALUES ('run_before_provenance', 'automation_before_provenance', 'Existing automation', '[]', '2026-01-01T00:00:00Z');
	`); err != nil {
		t.Fatal(err)
	}

	applyMigration(t, ctx, database, "0012_derived_state_provenance.sql")

	var routedAgentID string
	if err := database.QueryRowContext(ctx, `
		SELECT agent_id FROM session_external_agent WHERE session_id = 'session_before_provenance'
	`).Scan(&routedAgentID); err != nil {
		t.Fatal(err)
	}
	if routedAgentID != "agent_before_provenance" {
		t.Fatalf("routed agent = %q, want agent_before_provenance", routedAgentID)
	}
	var automationName string
	if err := database.QueryRowContext(ctx, `
		SELECT automation_name FROM automation_runs WHERE run_id = 'run_before_provenance'
	`).Scan(&automationName); err != nil {
		t.Fatal(err)
	}
	if automationName != "Existing automation" {
		t.Fatalf("automation name = %q, want Existing automation", automationName)
	}
	for _, indexName := range []string{
		"session_external_agent_by_agent",
		"automation_runs_by_automation",
	} {
		var exists int
		if err := database.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM sqlite_master
			WHERE type = 'index' AND name = ?
		`, indexName).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if exists != 1 {
			t.Fatalf("rebuilt-table index %q count = %d, want 1", indexName, exists)
		}
	}
}

func TestDerivedStateProvenanceMigrationRejectsLegacyNullOwnershipKeys(t *testing.T) {
	testCases := []struct {
		name           string
		seedSQL        string
		constraintName string
		remainingQuery string
	}{
		{
			name: "session routing",
			seedSQL: `
				INSERT INTO external_agents (id, display_name, provider, base_url, model, credential_ref, created_at, updated_at)
				VALUES ('agent_with_null_owner', 'Remote', 'openai', 'https://example.com/v1', 'model', 'remote', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z');
				INSERT INTO session_external_agent (session_id, agent_id, routed_at)
				VALUES (NULL, 'agent_with_null_owner', '2026-01-01T00:00:00Z');
			`,
			constraintName: "derived_state_provenance_session_owner_required",
			remainingQuery: `SELECT COUNT(*) FROM session_external_agent WHERE session_id IS NULL`,
		},
		{
			name: "automation run",
			seedSQL: `
				INSERT INTO automation_runs (run_id, automation_id, automation_name, allowed_tools_json, fired_at)
				VALUES (NULL, 'automation_with_null_owner', 'Orphan', '[]', '2026-01-01T00:00:00Z');
			`,
			constraintName: "derived_state_provenance_run_owner_required",
			remainingQuery: `SELECT COUNT(*) FROM automation_runs WHERE run_id IS NULL`,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			ctx := context.Background()
			database, err := Open(":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer database.Close()
			names, err := migrationNames()
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range names {
				if name == "0012_derived_state_provenance.sql" {
					break
				}
				applyMigration(t, ctx, database, name)
			}
			if _, err := database.ExecContext(ctx, testCase.seedSQL); err != nil {
				t.Fatal(err)
			}

			err = ApplyMigrations(ctx, database)
			if err == nil || !strings.Contains(err.Error(), testCase.constraintName) {
				t.Fatalf("ApplyMigrations error = %v, want %q", err, testCase.constraintName)
			}
			var applied int
			if err := database.QueryRowContext(ctx, `
				SELECT COUNT(*) FROM schema_migrations
				WHERE version = '0012_derived_state_provenance'
			`).Scan(&applied); err != nil {
				t.Fatal(err)
			}
			if applied != 0 {
				t.Fatal("failed provenance migration was recorded as applied")
			}
			var remaining int
			if err := database.QueryRowContext(ctx, testCase.remainingQuery).Scan(&remaining); err != nil {
				t.Fatal(err)
			}
			if remaining != 1 {
				t.Fatalf("legacy invalid rows remaining = %d, want 1 after rollback", remaining)
			}
		})
	}
}

func TestApprovalRationaleMigrationPreservesExistingApprovals(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	applyMigration(t, ctx, database, "0001_initial.sql")
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('session_before_rationale', 'Existing', 'active', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('message_before_rationale', 'session_before_rationale', 'user', 'hello', 'text', 1, '2026-01-01T00:00:00Z');
		INSERT INTO agent_runs (id, session_id, user_message_id, agent_id, trace_id, status, model_provider, model_name, created_at)
		VALUES ('run_before_rationale', 'session_before_rationale', 'message_before_rationale', 'general_assistant', 'trace_before_rationale', 'waiting_approval', 'ollama', 'llama3.2', '2026-01-01T00:00:00Z');
		INSERT INTO tool_calls (id, run_id, agent_id, server_name, tool_name, args_json, args_hash, status, created_at)
		VALUES ('call_before_rationale', 'run_before_rationale', 'general_assistant', 'files', 'files.update', '{"path":"note.txt"}', 'sha256:args', 'approval_required', '2026-01-01T00:00:00Z');
		INSERT INTO approvals (id, run_id, tool_call_id, agent_id, tool_name, args_json, args_hash, status, expires_at, created_at)
		VALUES ('approval_before_rationale', 'run_before_rationale', 'call_before_rationale', 'general_assistant', 'files.update', '{"path":"note.txt"}', 'sha256:args', 'pending', '2026-01-01T00:01:00Z', '2026-01-01T00:00:00Z');
	`); err != nil {
		t.Fatal(err)
	}

	applyMigration(t, ctx, database, "0011_approval_rationale.sql")

	var status string
	var approvalComment, denialReason sql.NullString
	if err := database.QueryRowContext(ctx, `
		SELECT status, approval_comment, denial_reason
		FROM approvals
		WHERE id = 'approval_before_rationale'
	`).Scan(&status, &approvalComment, &denialReason); err != nil {
		t.Fatal(err)
	}
	if status != "pending" || approvalComment.Valid || denialReason.Valid {
		t.Fatalf(
			"upgraded approval = status %q comment %#v reason %#v, want pending and both NULL",
			status,
			approvalComment,
			denialReason,
		)
	}
}

// TestAuditReadMigrationAddsCreatedAtIndex guards the index the audit read
// path depends on for an unfiltered page: 0009 only left (action, created_at)
// and (correlation_id, created_at), neither of which helps a query ordered by
// created_at alone.
func TestAuditReadMigrationAddsCreatedAtIndex(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	var exists int
	if err := database.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = 'idx_audit_created_at' AND tbl_name = 'audit_logs'`,
	).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if exists != 1 {
		t.Fatal("idx_audit_created_at is missing after migrations")
	}
}

// TestAuditReadMigrationNormalizesLegacyVariableWidthCreatedAt guards against
// raw text ordering going wrong for audit_logs rows written before
// FormatTimestamp's fixed 9-digit fraction existed. The original now() was
// time.Now().UTC().Format(time.RFC3339Nano) (see commit ad935cb, "fix: close
// lifecycle recovery gaps", which introduced 0005 for exactly this class of
// bug on agent_runs/jobs but never touched audit_logs). RFC3339Nano trims a
// fraction that is exactly zero down to nothing at all — no digits and no
// '.' — while every other row keeps its '.'. Since '.' (0x2E) sorts below
// every digit and below 'Z' (0x5A), a row landed exactly on a whole second
// serializes as "...:05Z" and sorts *after* "...:05.000000001Z", even though
// 05.000000001 is one nanosecond *later*. 0012 must normalize every legacy
// row to the canonical fixed-width format before it builds the ordering
// index, or this reversal survives forever.
func TestAuditReadMigrationNormalizesLegacyVariableWidthCreatedAt(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}

	defer database.Close()
	names, err := migrationNames()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if name == "0012_audit_read.sql" {
			break
		}
		applyMigration(t, ctx, database, name)
	}

	// legacy_on_second reproduces the old now()'s output for an instant with
	// zero nanoseconds. The other rows exercise both a canonical fraction and
	// RFC3339Nano's common trimmed-fraction form.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO audit_logs (id, actor_type, action, created_at)
		VALUES ('legacy_on_second', 'runtime', 'tool.call.before', '2026-01-01T00:00:05Z'),
		       ('later_with_fraction', 'runtime', 'tool.call.after', '2026-01-01T00:00:05.000000001Z'),
		       ('legacy_trimmed_fraction', 'runtime', 'tool.call.after', '2026-01-01T00:00:05.12Z')`); err != nil {
		t.Fatal(err)
	}

	applyMigration(t, ctx, database, "0012_audit_read.sql")

	rows, err := database.QueryContext(ctx, `SELECT id, created_at FROM audit_logs ORDER BY created_at ASC, rowid ASC`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var gotIDs, gotCreatedAt []string
	for rows.Next() {
		var id, createdAt string
		if err := rows.Scan(&id, &createdAt); err != nil {
			t.Fatal(err)
		}
		gotIDs = append(gotIDs, id)
		gotCreatedAt = append(gotCreatedAt, createdAt)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	wantIDs := []string{"legacy_on_second", "later_with_fraction", "legacy_trimmed_fraction"}
	if !reflect.DeepEqual(gotIDs, wantIDs) {
		t.Fatalf("created_at ASC order = %v, want %v (05.000000000 must sort before 05.000000001)", gotIDs, wantIDs)
	}
	wantCreatedAt := []string{
		"2026-01-01T00:00:05.000000000Z",
		"2026-01-01T00:00:05.000000001Z",
		"2026-01-01T00:00:05.120000000Z",
	}
	if !reflect.DeepEqual(gotCreatedAt, wantCreatedAt) {
		t.Fatalf("normalized created_at = %v, want %v (fixed 9-digit fraction, matching repository.FormatTimestamp)", gotCreatedAt, wantCreatedAt)
	}
}

func TestSessionLifecycleMigrationNormalizesTimestampsAndAddsIndexes(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0015_session_lifecycle.sql")

	testCases := []struct {
		id        string
		createdAt string
		updatedAt string
		want      string
	}{
		{
			id:        "canonical",
			createdAt: "2026-08-20T04:00:00.000000001Z",
			updatedAt: "2026-08-20T04:00:00.000000001Z",
			want:      "2026-08-20T04:00:00.000000001Z",
		},
		{
			id:        "trimmed",
			createdAt: "2026-08-20T04:00:00.12Z",
			updatedAt: "2026-08-20T04:00:00.12Z",
			want:      "2026-08-20T04:00:00.120000000Z",
		},
		{
			id:        "whole-second",
			createdAt: "2026-08-20T04:00:00Z",
			updatedAt: "2026-08-20T04:00:00Z",
			want:      "2026-08-20T04:00:00.000000000Z",
		},
		{
			id:        "offset",
			createdAt: "2026-08-19T21:00:00-07:00",
			updatedAt: "2026-08-19T21:00:00-07:00",
			want:      "2026-08-20T04:00:00.000000000Z",
		},
	}
	for _, testCase := range testCases {
		if _, err := database.ExecContext(ctx, `
			INSERT INTO sessions (id, status, created_at, updated_at)
			VALUES (?, 'active', ?, ?)`,
			testCase.id,
			testCase.createdAt,
			testCase.updatedAt,
		); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 300; i++ {
		id := fmt.Sprintf("batch-%03d", i)
		if _, err := database.ExecContext(ctx, `
			INSERT INTO sessions (id, status, created_at, updated_at)
			VALUES (?, 'active', '2026-08-20T04:00:00Z', '2026-08-20T04:00:00Z')`,
			id,
		); err != nil {
			t.Fatal(err)
		}
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	for _, testCase := range testCases {
		var createdAt, updatedAt string
		if err := database.QueryRowContext(ctx, `
			SELECT created_at, updated_at FROM sessions WHERE id = ?`,
			testCase.id,
		).Scan(&createdAt, &updatedAt); err != nil {
			t.Fatal(err)
		}
		if createdAt != testCase.want || updatedAt != testCase.want {
			t.Fatalf(
				"session %q timestamps = (%q, %q), want %q",
				testCase.id,
				createdAt,
				updatedAt,
				testCase.want,
			)
		}
	}
	assertIndexColumns(t, ctx, database, "idx_sessions_updated", []indexColumn{
		{name: "updated_at", descending: true},
		{name: "id", descending: true},
	})
	assertIndexColumns(t, ctx, database, "idx_sessions_status_updated", []indexColumn{
		{name: "status"},
		{name: "updated_at", descending: true},
		{name: "id", descending: true},
	})
}

func TestSessionLifecycleMigrationUpgradesDatabaseThatAppliedOldVersion(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0015_session_lifecycle.sql")
	if _, err := database.ExecContext(ctx, `
		DROP INDEX IF EXISTS idx_sessions_updated;
		CREATE INDEX idx_sessions_updated
			ON sessions(updated_at DESC, id DESC);
		CREATE INDEX idx_sessions_status_updated
			ON sessions(status, updated_at DESC, id DESC);
		INSERT INTO schema_migrations (version, applied_at)
			VALUES ('0014_session_lifecycle', datetime('now'));
	`); err != nil {
		t.Fatal(err)
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatalf("upgrade old session lifecycle migration: %v", err)
	}
	assertIndexColumns(t, ctx, database, "idx_sessions_updated", []indexColumn{
		{name: "updated_at", descending: true},
		{name: "id", descending: true},
	})
	assertIndexColumns(t, ctx, database, "idx_sessions_status_updated", []indexColumn{
		{name: "status"},
		{name: "updated_at", descending: true},
		{name: "id", descending: true},
	})
}

func TestSessionLifecycleMigrationRollsBackMalformedTimestamp(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0015_session_lifecycle.sql")
	const original = "2026-08-20T04:00:00Z"
	for i := 0; i < 256; i++ {
		id := fmt.Sprintf("valid-%03d", i)
		if _, err := database.ExecContext(ctx, `
			INSERT INTO sessions (id, status, created_at, updated_at)
			VALUES (?, 'active', ?, ?)`,
			id,
			original,
			original,
		); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, status, created_at, updated_at)
		VALUES ('z-malformed', 'active', 'not-a-time', '2026-08-20T04:00:00Z')`,
	); err != nil {
		t.Fatal(err)
	}

	if err := ApplyMigrations(ctx, database); err == nil {
		t.Fatal("ApplyMigrations accepted malformed session timestamp")
	}

	var createdAt, updatedAt string
	if err := database.QueryRowContext(ctx, `
		SELECT created_at, updated_at FROM sessions WHERE id = 'valid-000'`,
	).Scan(&createdAt, &updatedAt); err != nil {
		t.Fatal(err)
	}
	if createdAt != original || updatedAt != original {
		t.Fatalf("valid row changed despite rollback: (%q, %q)", createdAt, updatedAt)
	}
	assertIndexColumns(t, ctx, database, "idx_sessions_updated", []indexColumn{
		{name: "updated_at"},
	})
	var statusIndexExists int
	if err := database.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM sqlite_master
		WHERE type = 'index' AND name = 'idx_sessions_status_updated'`,
	).Scan(&statusIndexExists); err != nil {
		t.Fatal(err)
	}
	if statusIndexExists != 0 {
		t.Fatal("status index exists after failed migration")
	}
	var applied int
	if err := database.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM schema_migrations WHERE version = '0015_session_lifecycle'`,
	).Scan(&applied); err != nil {
		t.Fatal(err)
	}
	if applied != 0 {
		t.Fatal("failed session lifecycle migration was recorded as applied")
	}
}

func TestApplyMigrationsUpgradesPopulated0002DatabaseWithNullableModelToolCallID(t *testing.T) {
	ctx := context.Background()
	sqlDB, err := sql.Open("sqlite3", fmt.Sprintf("file:%s?mode=memory&cache=shared&_foreign_keys=on", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	database := &DB{DB: sqlDB}
	t.Cleanup(func() { _ = database.Close() })

	applyThrough := func(name string) {
		t.Helper()
		sqlText, err := migrationFS.ReadFile("schema/" + name + ".sql")
		if err != nil {
			t.Fatal(err)
		}
		tx, err := database.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback() }()
		if _, err := tx.ExecContext(ctx, string(sqlText)); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (version, applied_at) VALUES (?, datetime('now'))`, name); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	applyThrough("0001_initial")
	applyThrough("0002_go_runtime")

	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('session_1', 'Upgrade', 'active', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('message_1', 'session_1', 'user', 'hello', 'text', 1, '2026-01-01T00:00:00Z');
		INSERT INTO agent_runs (id, session_id, user_message_id, agent_id, trace_id, status, model_provider, model_name, created_at)
		VALUES ('run_1', 'session_1', 'message_1', 'general_assistant', 'trace_1', 'running', 'ollama', 'llama3.2', '2026-01-01T00:00:00Z');
		INSERT INTO messages (id, session_id, run_id, role, content, content_type, sequence, created_at)
		VALUES ('message_2', 'session_1', 'run_1', 'assistant', '', 'text', 2, '2026-01-01T00:00:00Z');
		UPDATE agent_runs SET assistant_message_id = 'message_2' WHERE id = 'run_1';
		INSERT INTO tool_calls (id, run_id, agent_id, server_name, tool_name, args_json, args_hash, status, result_summary, created_at)
		VALUES ('call_1', 'run_1', 'general_assistant', 'system', 'system.echo', '{"value":"hello"}', 'sha256:args', 'completed', 'hello', '2026-01-01T00:00:00Z');
	`); err != nil {
		t.Fatal(err)
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	var status, resultSummary string
	var modelToolCallID sql.NullString
	if err := database.QueryRowContext(ctx, `SELECT status, result_summary, model_tool_call_id FROM tool_calls WHERE id = 'call_1'`).Scan(&status, &resultSummary, &modelToolCallID); err != nil {
		t.Fatal(err)
	}
	if status != "completed" || resultSummary != "hello" {
		t.Fatalf("upgraded tool call = status %q result %q, want preserved completed/hello", status, resultSummary)
	}
	if modelToolCallID.Valid {
		t.Fatalf("model_tool_call_id = %q, want NULL for pre-upgrade row", modelToolCallID.String)
	}
	var executionActive int
	var executionExitAcknowledgedAt sql.NullString
	if err := database.QueryRowContext(ctx, `SELECT execution_active, execution_exit_acknowledged_at FROM agent_runs WHERE id = 'run_1'`).Scan(&executionActive, &executionExitAcknowledgedAt); err != nil {
		t.Fatal(err)
	}
	if executionActive != 1 || executionExitAcknowledgedAt.Valid {
		t.Fatalf("upgraded execution gate = active %d exit_ack %q, want fenced active attempt and NULL", executionActive, executionExitAcknowledgedAt.String)
	}
	var applied int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version = '0003_tool_call_model_identity'`).Scan(&applied); err != nil {
		t.Fatal(err)
	}
	if applied != 1 {
		t.Fatalf("0003 migration count = %d, want 1", applied)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version = '0004_execution_exit_gate'`).Scan(&applied); err != nil {
		t.Fatal(err)
	}
	if applied != 1 {
		t.Fatalf("0004 migration count = %d, want 1", applied)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version = '0005_timestamp_ordering'`).Scan(&applied); err != nil {
		t.Fatal(err)
	}
	if applied != 1 {
		t.Fatalf("0005 migration count = %d, want 1", applied)
	}
}

func TestSessionTitleOriginMigrationClassifiesLegacyPlaceholders(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if _, err := database.ExecContext(ctx,
		`CREATE TABLE schema_migrations (version TEXT PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	names, err := migrationNames()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if name == "0010_session_title_origin.sql" {
			break
		}
		applyMigration(t, ctx, database, name)
	}
	for _, row := range []struct {
		id    string
		title any
	}{
		{id: "legacy", title: "New chat"},
		{id: "blank", title: nil},
		{id: "named", title: "Budget planning"},
		{id: "automation", title: "New chat"},
	} {
		if _, err := database.ExecContext(ctx, `
			INSERT INTO sessions (id, title, created_at, updated_at)
			VALUES (?, ?, datetime('now'), datetime('now'))
		`, row.id, row.title); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO automations (
			id, name, prompt, schedule_kind, interval_seconds, enabled,
			next_due_at, session_id, created_at, updated_at
		)
		VALUES (
			'auto_new_chat', 'New chat', 'Summarise the sandbox.', 'interval',
			300, 1, '2099-01-01T00:00:00Z', 'automation',
			'2026-08-18T00:00:00Z', '2026-08-18T00:00:00Z'
		)
	`); err != nil {
		t.Fatal(err)
	}

	applyMigration(t, ctx, database, "0010_session_title_origin.sql")

	for id, want := range map[string]string{
		"legacy":     "unset",
		"blank":      "unset",
		"named":      "explicit",
		"automation": "explicit",
	} {
		var got string
		if err := database.QueryRowContext(ctx,
			`SELECT title_origin FROM sessions WHERE id = ?`, id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("session %s title_origin = %q, want %q", id, got, want)
		}
	}
}

func TestMigration0054WidensChannelBindingsForTelegramPreservingSlackRows(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0054_telegram_channel_platform.sql")

	insertTestSession(t, ctx, database, "sess-slack")
	insertTestSession(t, ctx, database, "sess-tg")

	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_bindings (
			id, platform, display_name, workspace_id, owner_user_id, dm_channel_id, session_id,
			app_token_ciphertext, app_token_hint, bot_token_ciphertext, bot_token_hint,
			status, allow_pointer_fallback, scope_snapshot_json,
			consent_granted_at, created_at, updated_at
		) VALUES (
			'chb-slack-1', 'slack', 'Slack DM', 'T123', 'U123', 'D123', 'sess-slack',
			X'010203', '••••1111', X'040506', '••••2222',
			'active', 1, '{}', '2026-12-30T00:00:00Z', '2026-12-30T00:00:00Z', '2026-12-30T00:00:00Z'
		)
	`); err != nil {
		t.Fatalf("seed slack binding: %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_inbound_events (
			binding_id, session_id, platform_event_id, run_id, message_id, created_at, expires_at
		) VALUES (
			'chb-slack-1', 'sess-slack', 'Ev1', 'run-1', 'msg-1', '2026-12-30T00:00:00Z', '2027-01-06T00:00:00Z'
		)
	`); err != nil {
		t.Fatalf("seed slack inbound event: %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_deliveries (
			id, binding_id, session_id, run_id, delivery_key, subject_id, reason,
			state_version, generation, sequence, status, payload_text, is_pointer_only,
			attempt_count, max_attempts, next_attempt_at, created_at, updated_at, expires_at
		) VALUES (
			'chd-slack-1', 'chb-slack-1', 'sess-slack', 'run-1', 'turn:run-1', 'run-1', 'turn_reply',
			1, 1, 1, 'queued', 'hello slack', 0,
			0, 3, '2026-12-30T00:00:00Z', '2026-12-30T00:00:00Z', '2026-12-30T00:00:00Z', '2027-01-06T00:00:00Z'
		)
	`); err != nil {
		t.Fatalf("seed slack delivery: %v", err)
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatalf("ApplyMigrations through 0054: %v", err)
	}

	// Verify existing Slack binding + child rows survived intact.
	var slackCount, inboundCount, deliveryCount int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM channel_bindings WHERE id = 'chb-slack-1'`).Scan(&slackCount); err != nil || slackCount != 1 {
		t.Fatalf("slack binding count = %d, err = %v", slackCount, err)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM channel_inbound_events WHERE binding_id = 'chb-slack-1'`).Scan(&inboundCount); err != nil || inboundCount != 1 {
		t.Fatalf("slack inbound count = %d, err = %v", inboundCount, err)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM channel_deliveries WHERE id = 'chd-slack-1' AND payload_text = 'hello slack'`).Scan(&deliveryCount); err != nil || deliveryCount != 1 {
		t.Fatalf("slack delivery count = %d, err = %v", deliveryCount, err)
	}

	// Verify Telegram binding with NULL app_token_ciphertext is accepted.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_bindings (
			id, platform, display_name, workspace_id, owner_user_id, dm_channel_id, session_id,
			app_token_ciphertext, app_token_hint, bot_token_ciphertext, bot_token_hint,
			status, allow_pointer_fallback, scope_snapshot_json,
			consent_granted_at, created_at, updated_at
		) VALUES (
			'chb-tg-1', 'telegram', 'Telegram DM', 'telegram', '123456789', '123456789', 'sess-tg',
			NULL, '', X'0a0b0c', '••••9999',
			'active', 1, '{}', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z'
		)
	`); err != nil {
		t.Fatalf("insert telegram binding: %v", err)
	}

	// Verify Slack binding still refuses NULL app_token_ciphertext, and Telegram
	// refuses non-NULL app_token_ciphertext and non-NULL signing_secret_ciphertext,
	// using fresh sessions so only the CHECK constraint can reject each insert.
	insertTestSession(t, ctx, database, "sess-bad-slack")
	insertTestSession(t, ctx, database, "sess-bad-tg-app")
	insertTestSession(t, ctx, database, "sess-bad-tg-sign")

	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_bindings (
			id, platform, display_name, workspace_id, owner_user_id, dm_channel_id, session_id,
			app_token_ciphertext, bot_token_ciphertext, status, allow_pointer_fallback,
			scope_snapshot_json, consent_granted_at, created_at, updated_at
		) VALUES (
			'chb-bad-slack', 'slack', 'Bad Slack', 'T999', 'U999', 'D999', 'sess-bad-slack',
			NULL, X'01', 'active', 1, '{}', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z'
		)
	`); err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("expected slack binding without app_token_ciphertext to fail CHECK, got %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_bindings (
			id, platform, display_name, workspace_id, owner_user_id, dm_channel_id, session_id,
			app_token_ciphertext, bot_token_ciphertext, status, allow_pointer_fallback,
			scope_snapshot_json, consent_granted_at, created_at, updated_at
		) VALUES (
			'chb-bad-tg-app', 'telegram', 'Bad TG App', 'telegram', '222', '222', 'sess-bad-tg-app',
			X'01', X'02', 'active', 1, '{}', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z'
		)
	`); err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("expected telegram binding with app_token_ciphertext to fail CHECK, got %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_bindings (
			id, platform, display_name, workspace_id, owner_user_id, dm_channel_id, session_id,
			app_token_ciphertext, bot_token_ciphertext, signing_secret_ciphertext, status, allow_pointer_fallback,
			scope_snapshot_json, consent_granted_at, created_at, updated_at
		) VALUES (
			'chb-bad-tg-sign', 'telegram', 'Bad TG Sign', 'telegram', '333', '333', 'sess-bad-tg-sign',
			NULL, X'02', X'03', 'active', 1, '{}', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z'
		)
	`); err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("expected telegram binding with signing_secret_ciphertext to fail CHECK, got %v", err)
	}

	// Verify cascade delete still reaches child rows through the rebuilt FKs.
	if _, err := database.ExecContext(ctx, `DELETE FROM sessions WHERE id = 'sess-slack'`); err != nil {
		t.Fatalf("delete slack session: %v", err)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM channel_deliveries WHERE binding_id = 'chb-slack-1'`).Scan(&deliveryCount); err != nil || deliveryCount != 0 {
		t.Fatalf("expected cascade delete to remove slack deliveries, count=%d err=%v", deliveryCount, err)
	}
}

func TestMigration0063WidensChannelBindingsForWhatsAppAndTeamsPreservingFKsAndTrigger(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0063_whatsapp_and_teams_channel_platforms.sql")

	insertTestSession(t, ctx, database, "sess-slack")
	insertTestSession(t, ctx, database, "sess-wa")
	insertTestSession(t, ctx, database, "sess-teams")

	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_bindings (
			id, platform, display_name, workspace_id, owner_user_id, dm_channel_id, session_id,
			app_token_ciphertext, app_token_hint, bot_token_ciphertext, bot_token_hint,
			status, allow_pointer_fallback, scope_snapshot_json,
			consent_granted_at, created_at, updated_at
		) VALUES (
			'chb-slack-0063', 'slack', 'Slack DM', 'T123', 'U123', 'D123', 'sess-slack',
			X'010203', '••••1111', X'040506', '••••2222',
			'active', 1, '{}', '2026-12-30T00:00:00Z', '2026-12-30T00:00:00Z', '2026-12-30T00:00:00Z'
		)
	`); err != nil {
		t.Fatalf("seed slack binding: %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_inbound_events (
			binding_id, session_id, platform_event_id, run_id, message_id, created_at, expires_at
		) VALUES (
			'chb-slack-0063', 'sess-slack', 'Ev63', 'run-63', 'msg-63', '2026-12-30T00:00:00Z', '2027-01-06T00:00:00Z'
		)
	`); err != nil {
		t.Fatalf("seed slack inbound event: %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_deliveries (
			id, binding_id, session_id, run_id, delivery_key, subject_id, reason,
			state_version, generation, sequence, status, payload_text, is_pointer_only,
			attempt_count, max_attempts, next_attempt_at, created_at, updated_at, expires_at
		) VALUES (
			'chd-slack-0063', 'chb-slack-0063', 'sess-slack', 'run-63', 'turn:run-63', 'run-63', 'turn_reply',
			1, 1, 1, 'queued', 'hello before 0063', 0,
			0, 3, '2026-12-30T00:00:00Z', '2026-12-30T00:00:00Z', '2026-12-30T00:00:00Z', '2027-01-06T00:00:00Z'
		)
	`); err != nil {
		t.Fatalf("seed slack delivery: %v", err)
	}
	// Seed 0060 FK references from both reminders and automations.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO automations (
			id, name, prompt, schedule_kind, interval_seconds, enabled,
			result_push_policy, result_channel_binding_id, created_at, updated_at
		) VALUES (
			'auto-0063', 'Daily check', 'Check status', 'interval', 3600, 1,
			'failures_only', 'chb-slack-0063', '2026-12-30T00:00:00Z', '2026-12-30T00:00:00Z'
		)
	`); err != nil {
		t.Fatalf("seed automation referencing channel_bindings: %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO reminders (
			id, title, body, due_at, due_at_ns, timezone, local_due_wall,
			status, state_version, last_delivered_version, delivery_status, delivery_reason_code,
			session_id, automation_id, channel_binding_id, created_at, updated_at
		) VALUES (
			'rem-0063', 'Ping me', 'Time to review', '2026-12-31T10:00:00Z', 1798711200000000000, 'UTC', '2026-12-31T10:00',
			'delivered', 1, 1, 'queued', '',
			'sess-slack', 'auto-0063', 'chb-slack-0063', '2026-12-30T00:00:00Z', '2026-12-30T00:00:00Z'
		)
	`); err != nil {
		t.Fatalf("seed reminder referencing channel_bindings: %v", err)
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatalf("ApplyMigrations through 0063: %v", err)
	}

	// Verify 0060 referencing rows survived untouched (including reminder status/delivery_status).
	var remBinding, remStatus, remDeliveryStatus, autoBinding string
	if err := database.QueryRowContext(ctx, `SELECT channel_binding_id, status, delivery_status FROM reminders WHERE id = 'rem-0063'`).Scan(&remBinding, &remStatus, &remDeliveryStatus); err != nil {
		t.Fatalf("query reminder after 0063: %v", err)
	}
	if remBinding != "chb-slack-0063" || remStatus != "delivered" || remDeliveryStatus != "queued" {
		t.Fatalf("reminder after 0063 = (%q, %q, %q), want (chb-slack-0063, delivered, queued)", remBinding, remStatus, remDeliveryStatus)
	}
	if err := database.QueryRowContext(ctx, `SELECT result_channel_binding_id FROM automations WHERE id = 'auto-0063'`).Scan(&autoBinding); err != nil {
		t.Fatalf("query automation after 0063: %v", err)
	}
	if autoBinding != "chb-slack-0063" {
		t.Fatalf("automation.result_channel_binding_id = %q, want chb-slack-0063", autoBinding)
	}

	// Verify valid WhatsApp and Teams bindings are accepted.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_bindings (
			id, platform, display_name, workspace_id, owner_user_id, dm_channel_id, session_id,
			app_token_ciphertext, app_token_hint, bot_token_ciphertext, bot_token_hint,
			signing_secret_ciphertext, signing_secret_hint, status, allow_pointer_fallback,
			scope_snapshot_json, consent_granted_at, created_at, updated_at
		) VALUES (
			'chb-wa-1', 'whatsapp', 'WhatsApp DM', '106540352242922', '15551234567', '15551234567', 'sess-wa',
			NULL, '', X'0a0b0c', '••••1111',
			X'0d0e0f', '••••2222', 'active', 1,
			'{}', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z'
		)
	`); err != nil {
		t.Fatalf("insert whatsapp binding: %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_bindings (
			id, platform, display_name, workspace_id, owner_user_id, dm_channel_id, session_id,
			app_token_ciphertext, app_token_hint, bot_token_ciphertext, bot_token_hint,
			signing_secret_ciphertext, signing_secret_hint, status, allow_pointer_fallback,
			scope_snapshot_json, consent_granted_at, created_at, updated_at
		) VALUES (
			'chb-teams-1', 'teams', 'Teams DM', '11111111-1111-1111-1111-111111111111', '22222222-2222-2222-2222-222222222222', 'a:1personalconv', 'sess-teams',
			X'112233', '••••3333', X'445566', '••••4444',
			NULL, '', 'active', 1,
			'{}', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z'
		)
	`); err != nil {
		t.Fatalf("insert teams binding: %v", err)
	}

	// Verify CHECK constraints reject malformed credential shapes for WhatsApp and Teams.
	insertTestSession(t, ctx, database, "sess-bad-wa-nosig")
	insertTestSession(t, ctx, database, "sess-bad-wa-app")
	insertTestSession(t, ctx, database, "sess-bad-teams-noapp")
	insertTestSession(t, ctx, database, "sess-bad-teams-sig")

	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_bindings (
			id, platform, display_name, workspace_id, owner_user_id, dm_channel_id, session_id,
			app_token_ciphertext, bot_token_ciphertext, signing_secret_ciphertext, status, allow_pointer_fallback,
			scope_snapshot_json, consent_granted_at, created_at, updated_at
		) VALUES (
			'chb-bad-wa-1', 'whatsapp', 'Bad WA No Sig', '106540352242922', '15550001111', '15550001111', 'sess-bad-wa-nosig',
			NULL, X'01', NULL, 'active', 1, '{}', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z'
		)
	`); err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("expected whatsapp binding without signing_secret to fail CHECK, got %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_bindings (
			id, platform, display_name, workspace_id, owner_user_id, dm_channel_id, session_id,
			app_token_ciphertext, bot_token_ciphertext, signing_secret_ciphertext, status, allow_pointer_fallback,
			scope_snapshot_json, consent_granted_at, created_at, updated_at
		) VALUES (
			'chb-bad-wa-2', 'whatsapp', 'Bad WA App', '106540352242922', '15550002222', '15550002222', 'sess-bad-wa-app',
			X'01', X'02', X'03', 'active', 1, '{}', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z'
		)
	`); err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("expected whatsapp binding with app_token to fail CHECK, got %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_bindings (
			id, platform, display_name, workspace_id, owner_user_id, dm_channel_id, session_id,
			app_token_ciphertext, bot_token_ciphertext, signing_secret_ciphertext, status, allow_pointer_fallback,
			scope_snapshot_json, consent_granted_at, created_at, updated_at
		) VALUES (
			'chb-bad-teams-1', 'teams', 'Bad Teams No App', '11111111-1111-1111-1111-111111111111', '33333333-3333-3333-3333-333333333333', 'a:1bad1', 'sess-bad-teams-noapp',
			NULL, X'02', NULL, 'active', 1, '{}', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z'
		)
	`); err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("expected teams binding without app_token to fail CHECK, got %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO channel_bindings (
			id, platform, display_name, workspace_id, owner_user_id, dm_channel_id, session_id,
			app_token_ciphertext, bot_token_ciphertext, signing_secret_ciphertext, status, allow_pointer_fallback,
			scope_snapshot_json, consent_granted_at, created_at, updated_at
		) VALUES (
			'chb-bad-teams-2', 'teams', 'Bad Teams Sig', '11111111-1111-1111-1111-111111111111', '44444444-4444-4444-4444-444444444444', 'a:1bad2', 'sess-bad-teams-sig',
			X'01', X'02', X'03', 'active', 1, '{}', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z'
		)
	`); err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("expected teams binding with signing_secret to fail CHECK, got %v", err)
	}

	// Verify recreated trigger and ON DELETE SET NULL work after deleting the binding.
	if _, err := database.ExecContext(ctx, `DELETE FROM channel_bindings WHERE id = 'chb-slack-0063'`); err != nil {
		t.Fatalf("delete slack binding after 0063: %v", err)
	}
	var remBindingAfter, autoBindingAfter sql.NullString
	var remReason string
	if err := database.QueryRowContext(ctx, `SELECT channel_binding_id, status, delivery_status, delivery_reason_code FROM reminders WHERE id = 'rem-0063'`).Scan(&remBindingAfter, &remStatus, &remDeliveryStatus, &remReason); err != nil {
		t.Fatalf("query reminder after binding delete: %v", err)
	}
	if remBindingAfter.Valid || remStatus != "due" || remDeliveryStatus != "missed" || remReason != "channel_binding_deleted" {
		t.Fatalf("reminder after binding delete = (valid=%v, status=%q, delivery=%q, reason=%q), want (false, due, missed, channel_binding_deleted)",
			remBindingAfter.Valid, remStatus, remDeliveryStatus, remReason)
	}
	if err := database.QueryRowContext(ctx, `SELECT result_channel_binding_id FROM automations WHERE id = 'auto-0063'`).Scan(&autoBindingAfter); err != nil {
		t.Fatalf("query automation after binding delete: %v", err)
	}
	if autoBindingAfter.Valid {
		t.Fatalf("expected automation.result_channel_binding_id to become NULL on binding delete, got %q", autoBindingAfter.String)
	}

	// Verify database invariants (including PRAGMA foreign_key_check).
	if report, err := VerifyDatabaseInvariants(ctx, database); err != nil || !report.Passed {
		t.Fatalf("VerifyDatabaseInvariants failed: report=%+v err=%v", report, err)
	}
}

func TestMigration0066SessionLocalEngineConstraintsAndCascade(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0066_session_local_engine.sql")
	insertTestSession(t, ctx, database, "sess-local-eng")

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatalf("ApplyMigrations through 0066: %v", err)
	}

	if _, err := database.ExecContext(ctx, `
		INSERT INTO session_local_engine (session_id, local_engine_id, updated_at)
		VALUES ('sess-local-eng', '', '2027-01-01T00:00:00Z')
	`); err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("expected empty local_engine_id to fail CHECK, got %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO session_local_engine (session_id, local_engine_id, updated_at)
		VALUES ('sess-local-eng', ?, '2027-01-01T00:00:00Z')
	`, strings.Repeat("a", 65)); err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("expected >64-byte local_engine_id to fail CHECK, got %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO session_local_engine (session_id, local_engine_id, updated_at)
		VALUES ('sess-local-eng', 'ds4', '2027-01-01T00:00:00Z')
	`); err != nil {
		t.Fatalf("insert valid session_local_engine: %v", err)
	}
	if _, err := database.ExecContext(ctx, `DELETE FROM sessions WHERE id = 'sess-local-eng'`); err != nil {
		t.Fatalf("delete session: %v", err)
	}
	var remaining int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM session_local_engine WHERE session_id = 'sess-local-eng'`).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("expected cascade delete to remove session_local_engine row, remaining=%d err=%v", remaining, err)
	}
}

func TestMigration0067AgentHarnessesConstraintsAndCascade(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0067_agent_harnesses.sql")
	insertTestSession(t, ctx, database, "sess-harness")

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatalf("ApplyMigrations through 0067: %v", err)
	}

	// Invalid vendor, invalid transport, antigravity+cli_exec, and empty profile_id must fail CHECK.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO agent_harnesses (harness_id, display_name, vendor, transport, profile_id, governance_mode, created_at, updated_at)
		VALUES ('h_bad_vendor', 'Bad', 'unknown', 'cli_exec', 'p1', 'turing_mcp_only', '2027-01-01T00:00:00Z', '2027-01-01T00:00:00Z')
	`); err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("expected invalid vendor to fail CHECK, got %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO agent_harnesses (harness_id, display_name, vendor, transport, profile_id, governance_mode, created_at, updated_at)
		VALUES ('h_bad_combo', 'Bad Combo', 'antigravity', 'cli_exec', 'p1', 'turing_mcp_only', '2027-01-01T00:00:00Z', '2027-01-01T00:00:00Z')
	`); err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("expected antigravity+cli_exec to fail CHECK, got %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO agent_harnesses (harness_id, display_name, vendor, transport, profile_id, governance_mode, created_at, updated_at)
		VALUES ('h_blank_profile', 'Blank Profile', 'claude', 'cli_exec', '   ', 'turing_mcp_only', '2027-01-01T00:00:00Z', '2027-01-01T00:00:00Z')
	`); err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("expected blank profile_id to fail CHECK, got %v", err)
	}

	// Valid insert + case-insensitive unique display_name enforcement.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO agent_harnesses (harness_id, display_name, vendor, transport, profile_id, governance_mode, created_at, updated_at)
		VALUES ('h_claude', 'Claude Code', 'claude', 'cli_exec', 'claude-local', 'turing_mcp_only', '2027-01-01T00:00:00Z', '2027-01-01T00:00:00Z')
	`); err != nil {
		t.Fatalf("insert valid agent_harnesses row: %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO agent_harnesses (harness_id, display_name, vendor, transport, profile_id, governance_mode, created_at, updated_at)
		VALUES ('h_claude_dup', 'claude code', 'claude', 'cli_exec', 'claude-local-2', 'turing_mcp_only', '2027-01-01T00:00:00Z', '2027-01-01T00:00:00Z')
	`); err == nil || !strings.Contains(err.Error(), "UNIQUE constraint failed") {
		t.Fatalf("expected case-insensitive duplicate display_name to fail UNIQUE, got %v", err)
	}

	// Verify cascade delete removes session_agent_harnesses.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO session_agent_harnesses (session_id, harness_id, updated_at)
		VALUES ('sess-harness', 'h_claude', '2027-01-01T00:00:00Z')
	`); err != nil {
		t.Fatalf("insert session_agent_harnesses: %v", err)
	}
	if _, err := database.ExecContext(ctx, `DELETE FROM sessions WHERE id = 'sess-harness'`); err != nil {
		t.Fatalf("delete session: %v", err)
	}
	var remaining int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM session_agent_harnesses WHERE session_id = 'sess-harness'`).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("expected cascade delete to remove session_agent_harnesses row, remaining=%d err=%v", remaining, err)
	}

	// Verify run_egress_decisions CHECK constraints reject malformed harness and non-harness combinations.
	insertTestSession(t, ctx, database, "sess-egress-0067")
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('m_u67', 'sess-egress-0067', 'user', 'hi', 'text', 1, '2027-01-01T00:00:00Z'),
		       ('m_a67', 'sess-egress-0067', 'assistant', '', 'text', 2, '2027-01-01T00:00:00Z')
	`); err != nil {
		t.Fatalf("seed messages: %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO agent_runs (id, session_id, user_message_id, assistant_message_id, agent_id, trace_id, status, model_provider, model_name, created_at, state_version, state_updated_at, outcome_reason, assistant_content_sha256)
		VALUES ('run_h67', 'sess-egress-0067', 'm_u67', 'm_a67', 'general_assistant', 'tr_h67', 'queued', 'openai_compatible', 'default', '2027-01-01T00:00:00.000000000Z', 1, '2027-01-01T00:00:00.000000000Z', 'none', 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855')
	`); err != nil {
		t.Fatalf("seed run: %v", err)
	}
	// Non-harness row carrying agent_harness_mcp_bridge_enabled=1 MUST fail CHECK.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO run_egress_decisions (
			decision_id, decision_version, run_id, challenge_nonce, challenge_fingerprint, request_digest,
			provider, model_name, external_agent_id, external_credential_ref_hash, endpoint, endpoint_host,
			data_categories_json, selected_tools_json, skill_snapshot_fingerprint, memory_snapshot_fingerprint,
			recall_applicable, memory_profile_applicable, consent_granted_at,
			remote_mcp_servers_json, integration_endpoints_json, web_destinations_json, webhook_endpoints_json, a2a_peers_json,
			agent_harness_mcp_bridge_enabled
		) VALUES (
			'eg_bad_1', 5, 'run_h67', 'n1', 'fp1', 'rd1',
			'openai_compatible', 'gpt-4o', NULL, '', 'https://api.openai.com/v1', 'api.openai.com',
			'["EGRESS_DATA_CATEGORY_CURRENT_MESSAGE"]', '[]', 'sfp', 'mfp',
			0, 0, '2027-01-01T00:00:00Z', '[]', '[]', '[]', '[]', '[]', 1
		)
	`); err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("expected non-harness row with agent_harness_mcp_bridge_enabled=1 to fail CHECK, got %v", err)
	}
	// Harness row carrying non-empty endpoint MUST fail CHECK.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO run_egress_decisions (
			decision_id, decision_version, run_id, challenge_nonce, challenge_fingerprint, request_digest,
			provider, model_name, external_agent_id, external_credential_ref_hash, endpoint, endpoint_host,
			data_categories_json, selected_tools_json, skill_snapshot_fingerprint, memory_snapshot_fingerprint,
			recall_applicable, memory_profile_applicable, consent_granted_at,
			remote_mcp_servers_json, integration_endpoints_json, web_destinations_json, webhook_endpoints_json, a2a_peers_json,
			agent_harness_id, agent_harness_vendor, agent_harness_transport, agent_harness_profile_id, agent_harness_governance_mode
		) VALUES (
			'eg_bad_2', 5, 'run_h67', 'n2', 'fp2', 'rd2',
			'openai_compatible', 'default', NULL, '', 'https://should-be-empty.example', 'harness:claude/claude-local',
			'["EGRESS_DATA_CATEGORY_CURRENT_MESSAGE"]', '[]', 'sfp', 'mfp',
			0, 0, '2027-01-01T00:00:00Z', '[]', '[]', '[]', '[]', '[]',
			'h_claude', 'claude', 'cli_exec', 'claude-local', 'turing_mcp_only'
		)
	`); err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("expected harness row with non-empty endpoint to fail CHECK, got %v", err)
	}

	if report, err := VerifyDatabaseInvariants(ctx, database); err != nil || !report.Passed {
		t.Fatalf("VerifyDatabaseInvariants failed: report=%+v err=%v", report, err)
	}
}

func applyMigration(t *testing.T, ctx context.Context, database *DB, name string) {
	t.Helper()
	sqlText, err := migrationFS.ReadFile("schema/" + name)
	if err != nil {
		t.Fatal(err)
	}
	version := name[:len(name)-len(".sql")]
	// 0017_run_outcomes is not an ordinary single-statement-batch
	// migration (see migrationHooks/applyHookedMigration): it needs its
	// own Go Before/After hooks and pinned, foreign-key-toggled
	// connection, or its SQL text's own LEFT JOIN run_outcomes_backfill
	// fails outright ("no such table"). Every helper here that walks
	// migrations one at a time (this one, and databaseBeforeMigration's
	// own loop) delegates to the exact same applyHookedMigration
	// ApplyMigrationsWithSkillsRoot itself uses, so a test target that
	// lands anywhere after 0017_run_outcomes in migration order (not
	// just before it, as every prior caller of these helpers needed)
	// still gets a correctly-applied predecessor state.
	if hook, hooked := migrationHooks[version]; hooked {
		if err := applyHookedMigration(ctx, database, version, string(sqlText), hook); err != nil {
			t.Fatal(err)
		}
		return
	}

	if _, err := database.ExecContext(ctx, string(sqlText)); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx,
		`INSERT INTO schema_migrations (version, applied_at) VALUES (?, datetime('now'))`, version); err != nil {
		t.Fatal(err)
	}
}

func databaseBeforeMigration(t *testing.T, ctx context.Context, target string) *DB {
	t.Helper()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	names, err := migrationNames()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if name == target {
			return database
		}
		applyMigration(t, ctx, database, name)
	}
	t.Fatalf("migration %q not found", target)
	return nil
}

type indexColumn struct {
	name       string
	descending bool
}

func assertIndexColumns(t *testing.T, ctx context.Context, database *DB, indexName string, want []indexColumn) {
	t.Helper()
	rows, err := database.QueryContext(ctx, `PRAGMA index_xinfo(`+indexName+`)`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var got []indexColumn
	for rows.Next() {
		var seqno, cid, descending, key int
		var name, collation sql.NullString
		if err := rows.Scan(&seqno, &cid, &name, &descending, &collation, &key); err != nil {
			t.Fatal(err)
		}
		if key == 1 {
			got = append(got, indexColumn{name: name.String, descending: descending == 1})
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("index %q columns = %#v, want %#v", indexName, got, want)
	}
}

func TestXToolCandidatesMigrationEnforcesFailClosedHashConstraint(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	const hashA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const hashB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

	// Cannot insert an enabled unapproved candidate.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO xtool_candidates (
			id, name, display_name, description, runtime, input_schema_json,
			source_code, source_sha256, status, enabled, approved_source_sha256,
			created_at, created_at_ns, updated_at
		) VALUES (
			'xt-bad', 'bad_tool', 'Bad', 'desc', 'posix_sh', '{}',
			'echo hi', ?, 'pending_review', 1, '',
			'2026-01-01T00:00:00.000000000Z', 1, '2026-01-01T00:00:00.000000000Z'
		)`, hashA); err == nil {
		t.Fatal("expected CHECK constraint to reject enabled=1 on pending_review candidate")
	}

	// Cannot enable an approved candidate whose approved_source_sha256 differs from source_sha256.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO xtool_candidates (
			id, name, display_name, description, runtime, input_schema_json,
			source_code, source_sha256, status, enabled, approved_source_sha256,
			created_at, created_at_ns, updated_at
		) VALUES (
			'xt-mismatch', 'mismatch_tool', 'Mismatch', 'desc', 'posix_sh', '{}',
			'echo hi', ?, 'approved', 1, ?,
			'2026-01-01T00:00:00.000000000Z', 1, '2026-01-01T00:00:00.000000000Z'
		)`, hashA, hashB); err == nil {
		t.Fatal("expected CHECK constraint to reject enabled=1 when approved_source_sha256 != source_sha256")
	}

	// Valid approved + matching hash + enabled=1 succeeds.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO xtool_candidates (
			id, name, display_name, description, runtime, input_schema_json,
			source_code, source_sha256, status, enabled, approved_source_sha256,
			created_at, created_at_ns, updated_at
		) VALUES (
			'xt-ok', 'ok_tool', 'OK', 'desc', 'posix_sh', '{}',
			'echo hi', ?, 'approved', 1, ?,
			'2026-01-01T00:00:00.000000000Z', 1, '2026-01-01T00:00:00.000000000Z'
		)`, hashA, hashA); err != nil {
		t.Fatalf("expected valid approved+enabled row to insert, got %v", err)
	}
}

func insertTestSession(t *testing.T, ctx context.Context, database *DB, id string) {
	t.Helper()
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, created_at, updated_at)
		VALUES (?, '2026-01-01T00:00:00.000000000Z', '2026-01-01T00:00:00.000000000Z')`, id); err != nil {
		t.Fatal(err)
	}
}

func assertFTSMessageIDs(t *testing.T, ctx context.Context, database *DB, query string, wantCount int, want []string) {
	t.Helper()
	rows, err := database.QueryContext(ctx, `
		SELECT messages.id
		FROM messages_fts
		JOIN messages ON messages.rowid = messages_fts.rowid
		WHERE messages_fts MATCH ?
		ORDER BY messages.id`, query)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()

	got := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		got = append(got, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(got) != wantCount {
		t.Fatalf("FTS search %q count = %d, want %d (IDs = %v)", query, len(got), wantCount, got)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FTS search %q IDs = %v, want %v", query, got, want)
	}
}

// historicalDuplicateMigrationPrefixes is the closed list of legacy migration
// number prefixes that already shipped with multiple files before this guard
// existed, mapped to their exact file counts. Never add new entries here: pick
// the next unused four-digit prefix (see AGENTS.md for the concurrent-PR
// tie-breaker).
var historicalDuplicateMigrationPrefixes = map[string]int{
	"0003": 2,
	"0010": 2,
	"0011": 2,
	"0012": 3,
	"0013": 2,
	"0014": 2,
	"0017": 2,
}

var migrationFilenamePattern = regexp.MustCompile(`^([0-9]{4})_.+\.sql$`)

func validateMigrationNumberUniqueness(names []string) error {
	byPrefix := make(map[string][]string, len(names))
	for _, name := range names {
		matches := migrationFilenamePattern.FindStringSubmatch(name)
		if matches == nil {
			return fmt.Errorf("migration %q must use a four-digit NNNN_<name>.sql prefix", name)
		}
		prefix := matches[1]
		byPrefix[prefix] = append(byPrefix[prefix], name)
	}
	prefixes := make([]string, 0, len(byPrefix))
	for prefix := range byPrefix {
		prefixes = append(prefixes, prefix)
	}
	sort.Strings(prefixes)

	var problems []string
	for _, prefix := range prefixes {
		files := byPrefix[prefix]
		allowed := 1
		if legacy, ok := historicalDuplicateMigrationPrefixes[prefix]; ok {
			allowed = legacy
		}
		if len(files) > allowed {
			problems = append(problems, fmt.Sprintf(
				"prefix %s has %d files (max allowed %d): %v",
				prefix, len(files), allowed, files,
			))
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf(
			"duplicate migration number prefixes (%s); renumber newer migrations to the next unused prefix (see AGENTS.md)",
			strings.Join(problems, "; "),
		)
	}
	return nil
}

func TestEmbeddedMigrationsHaveUniqueNumberPrefixes(t *testing.T) {
	names, err := migrationNames()
	if err != nil {
		t.Fatal(err)
	}
	if err := validateMigrationNumberUniqueness(names); err != nil {
		t.Fatal(err)
	}
}

func TestValidateMigrationNumberUniqueness(t *testing.T) {
	t.Run("accepts legacy duplicates at exact allowlist counts plus unique new prefixes", func(t *testing.T) {
		valid := []string{
			"0003_a.sql", "0003_b.sql",
			"0012_a.sql", "0012_b.sql", "0012_c.sql",
			"0063_unique.sql",
		}
		if err := validateMigrationNumberUniqueness(valid); err != nil {
			t.Fatalf("validateMigrationNumberUniqueness(%v) = %v, want nil", valid, err)
		}
	})

	rejects := []struct {
		name      string
		files     []string
		wantParts []string
	}{
		{
			name:      "two new migrations sharing a prefix",
			files:     []string{"0062_a.sql", "0063_first.sql", "0063_second.sql"},
			wantParts: []string{"prefix 0063"},
		},
		{
			name:      "multiple collisions reported in sorted order",
			files:     []string{"0065_a.sql", "0065_b.sql", "0064_a.sql", "0064_b.sql"},
			wantParts: []string{"prefix 0064", "prefix 0065"},
		},
		{
			name:      "expanding a legacy duplicate prefix beyond its closed count",
			files:     []string{"0003_a.sql", "0003_b.sql", "0003_c.sql"},
			wantParts: []string{"prefix 0003"},
		},
		{
			name:      "empty name after underscore",
			files:     []string{"0063_.sql"},
			wantParts: []string{"0063_.sql"},
		},
		{
			name:      "missing underscore",
			files:     []string{"0063.sql"},
			wantParts: []string{"0063.sql"},
		},
		{
			name:      "five-digit prefix",
			files:     []string{"00063_x.sql"},
			wantParts: []string{"00063_x.sql"},
		},
		{
			name:      "three-digit prefix",
			files:     []string{"063_short.sql"},
			wantParts: []string{"063_short.sql"},
		},
		{
			name:      "non-numeric prefix",
			files:     []string{"abcd_invalid.sql"},
			wantParts: []string{"abcd_invalid.sql"},
		},
	}
	for _, tt := range rejects {
		t.Run(tt.name, func(t *testing.T) {
			err := validateMigrationNumberUniqueness(tt.files)
			if err == nil {
				t.Fatalf("validateMigrationNumberUniqueness(%v) = nil, want error", tt.files)
			}
			lastIdx := -1
			for _, part := range tt.wantParts {
				idx := strings.Index(err.Error(), part)
				if idx <= lastIdx {
					t.Fatalf("err = %q, want %q in order", err.Error(), tt.wantParts)
				}
				lastIdx = idx
			}
		})
	}
}

func TestMCPURLElicitationMigrationEnforcesModeCheckAndSealedURLPurge(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	insertTestSession(t, ctx, database, "sess_url_1")
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_url_1', 'sess_url_1', 'user', 'hi', 'text', 1, '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO agent_runs (
			id, session_id, user_message_id, agent_id, trace_id, status,
			model_provider, model_name, created_at, state_version, state_updated_at,
			outcome_reason, assistant_content_sha256
		) VALUES (
			'run_url_1', 'sess_url_1', 'msg_url_1', 'general_assistant', 'tr_1', 'running',
			'ollama', 'qwen2.5:7b', '2026-01-01T00:00:00.000000000Z', 1, '2026-01-01T00:00:00.000000000Z',
			'none', 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855'
		)`); err != nil {
		t.Fatal(err)
	}

	insertRow := func(id, elicitMode, targetHost, status string, sealedURL any) error {
		_, err := database.ExecContext(ctx, `
			INSERT INTO mcp_elicitation_requests (
				id, session_id, run_id, mode, elicitation_mode, target_host, external_elicitation_id,
				round_number, mcp_server_id, server_name, tool_name,
				pinned_endpoint, pinned_endpoint_host, credential_generation,
				input_keys_json, requests_json, sealed_target_url, status,
				created_at, created_at_ns, updated_at, expires_at, expires_at_ns
			) VALUES (
				?, 'sess_url_1', 'run_url_1', 'inline_mrtr', ?, ?, 'ext_1',
				1, 'srv_1', 'vendor', 'lookup',
				'https://mcp.vendor.example', 'mcp.vendor.example', '00',
				'["k1"]', '[]', ?, ?,
				'2026-01-01T00:00:00Z', 1, '2026-01-01T00:00:00Z', '2026-01-01T00:05:00Z', 2
			)`, id, elicitMode, targetHost, sealedURL, status)
		return err
	}

	if err := insertRow("bad_mode", "hybrid", "auth.vendor.example", "pending", []byte("sealed")); err == nil {
		t.Fatal("expected CHECK failure for invalid elicitation_mode")
	}
	if err := insertRow("missing_host", "url", "", "pending", []byte("sealed")); err == nil {
		t.Fatal("expected trigger failure for url mode without target_host")
	}
	if err := insertRow("missing_sealed", "url", "auth.vendor.example", "pending", nil); err == nil {
		t.Fatal("expected trigger failure for pending url mode without sealed_target_url")
	}
	if err := insertRow("terminal_with_sealed", "url", "auth.vendor.example", "submitted", []byte("sealed")); err == nil {
		t.Fatal("expected trigger failure for terminal row carrying sealed_target_url")
	}
	if err := insertRow("good_url", "url", "auth.vendor.example", "pending", []byte("sealed-bytes")); err != nil {
		t.Fatalf("valid pending URL row failed: %v", err)
	}
	if _, err := database.ExecContext(ctx, `
		UPDATE mcp_elicitation_requests SET status = 'submitted' WHERE id = 'good_url'`); err == nil {
		t.Fatal("expected trigger failure updating to terminal without purging sealed_target_url")
	}
	if _, err := database.ExecContext(ctx, `
		UPDATE mcp_elicitation_requests SET status = 'submitted', sealed_target_url = NULL WHERE id = 'good_url'`); err != nil {
		t.Fatalf("terminal transition with NULL sealed_target_url failed: %v", err)
	}
	if _, err := database.ExecContext(ctx, `DELETE FROM sessions WHERE id = 'sess_url_1'`); err != nil {
		t.Fatal(err)
	}
	var remaining int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM mcp_elicitation_requests WHERE id = 'good_url'`).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatalf("expected cascade delete of URL elicitation row, got %d remaining", remaining)
	}
}

func TestXToolSandboxTestsAndRevisionsMigrationEnforcesImmutabilityCascadeAndBackfill(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0064_xtool_sandbox_tests_and_revisions.sql")
	const hashA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

	// Seed an already-approved candidate before 0064 runs to verify backfill.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO xtool_candidates (
			id, name, display_name, description, runtime, input_schema_json,
			source_code, source_sha256, status, enabled, approved_source_sha256,
			approved_at, created_at, created_at_ns, updated_at
		) VALUES (
			'xt-pre', 'pre_tool', 'Pre Tool', 'desc', 'posix_sh', '{"type":"object"}',
			'echo pre', ?, 'approved', 1, ?,
			'2026-01-02T00:00:00.000000000Z', '2026-01-01T00:00:00.000000000Z', 100, '2026-01-02T00:00:00.000000000Z'
		)`, hashA, hashA); err != nil {
		t.Fatalf("seed pre-0064 approved candidate: %v", err)
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatalf("ApplyMigrations to 0064: %v", err)
	}

	var revID, revHash, revAction string
	var revNum int
	if err := database.QueryRowContext(ctx, `
		SELECT id, revision_number, source_sha256, action
		FROM xtool_revisions WHERE candidate_id = 'xt-pre'
	`).Scan(&revID, &revNum, &revHash, &revAction); err != nil {
		t.Fatalf("read backfilled revision: %v", err)
	}
	if revNum != 1 || revHash != hashA || revAction != "approved" {
		t.Fatalf("backfilled revision = (%s, %d, %s, %s), want (1, %s, approved)", revID, revNum, revHash, revAction, hashA)
	}

	// Revisions are immutable: UPDATE must fail.
	if _, err := database.ExecContext(ctx, `UPDATE xtool_revisions SET source_code = 'tampered' WHERE id = ?`, revID); err == nil {
		t.Fatal("expected BEFORE UPDATE trigger to reject xtool_revisions mutation")
	}

	// Invalid sandbox mode on last_test_sandbox_mode must fail CHECK constraint.
	if _, err := database.ExecContext(ctx, `UPDATE xtool_candidates SET last_test_sandbox_mode = 'host_root' WHERE id = 'xt-pre'`); err == nil {
		t.Fatal("expected CHECK constraint to reject invalid last_test_sandbox_mode")
	}

	// Deleting the owning candidate cascades cleanly to xtool_revisions.
	if _, err := database.ExecContext(ctx, `DELETE FROM xtool_candidates WHERE id = 'xt-pre'`); err != nil {
		t.Fatalf("delete candidate: %v", err)
	}
	var remaining int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM xtool_revisions WHERE candidate_id = 'xt-pre'`).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatalf("xtool_revisions remaining after candidate delete = %d, want 0", remaining)
	}
}
