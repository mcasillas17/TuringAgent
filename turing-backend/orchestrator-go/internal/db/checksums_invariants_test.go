package db

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplyMigrationsRecordsAndVerifiesSHA256Checksums(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	names, err := migrationNames()
	if err != nil {
		t.Fatal(err)
	}
	report, err := VerifyMigrationChecksums(ctx, database)
	if err != nil {
		t.Fatalf("VerifyMigrationChecksums: %v", err)
	}
	if report.AppliedCount != len(names) || report.VerifiedCount != len(names) || report.UnrecordedCount != 0 || report.PendingCount != 0 {
		t.Fatalf("report = %+v, want all %d migrations verified", report, len(names))
	}

	// Hooked migration (0017_run_outcomes) must also record its SHA-256 checksum.
	var recorded string
	if err := database.QueryRowContext(ctx,
		`SELECT checksum FROM schema_migrations WHERE version = ?`, runOutcomesMigrationVersion,
	).Scan(&recorded); err != nil {
		t.Fatal(err)
	}
	raw, err := migrationFS.ReadFile("schema/" + runOutcomesMigrationVersion + ".sql")
	if err != nil {
		t.Fatal(err)
	}
	if want := MigrationChecksum(raw); recorded != want {
		t.Fatalf("hooked migration checksum = %q, want %q", recorded, want)
	}
}

func TestApplyMigrationsDetectsAlteredAlreadyAppliedMigrationBeforeAnyWrite(t *testing.T) {
	ctx := context.Background()
	database, err := Open(filepath.Join(t.TempDir(), "turing.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	// Seed a pending legacy skill export table so we prove checksum refusal
	// happens BEFORE any filesystem export or schema write.
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE legacy_skill_export_recovery (id TEXT PRIMARY KEY, name TEXT NOT NULL, instructions TEXT NOT NULL);
		INSERT INTO legacy_skill_export_recovery (id, name, instructions)
		VALUES ('skill_1', 'Sensitive', 'Must not export when checksum mismatches');
	`); err != nil {
		t.Fatal(err)
	}
	var ledgerCountBefore, masterCountBefore int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&ledgerCountBefore); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master`).Scan(&masterCountBefore); err != nil {
		t.Fatal(err)
	}
	skillsRoot := t.TempDir()

	// Case 1: embedded migration SQL changed after being applied.
	origReader := readMigrationSQL
	t.Cleanup(func() { readMigrationSQL = origReader })
	readMigrationSQL = func(name string) ([]byte, error) {
		data, err := origReader(name)
		if err != nil {
			return nil, err
		}
		if name == "schema/0002_go_runtime.sql" {
			return append(data, []byte("\n-- tampered\n")...), nil
		}
		return data, nil
	}

	err = ApplyMigrationsWithSkillsRoot(ctx, database, skillsRoot)
	if !errors.Is(err, ErrMigrationChecksumMismatch) {
		t.Fatalf("ApplyMigrations error = %v, want ErrMigrationChecksumMismatch", err)
	}
	if !strings.Contains(err.Error(), "0002_go_runtime") {
		t.Fatalf("error %q does not name altered migration 0002_go_runtime", err)
	}
	if entries, readErr := os.ReadDir(skillsRoot); readErr != nil || len(entries) != 0 {
		t.Fatalf("skills root was written on checksum refusal: entries=%v err=%v", entries, readErr)
	}
	var ledgerCountAfter, masterCountAfter int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&ledgerCountAfter); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master`).Scan(&masterCountAfter); err != nil {
		t.Fatal(err)
	}
	if ledgerCountAfter != ledgerCountBefore || masterCountAfter != masterCountBefore {
		t.Fatalf("database mutated on checksum refusal: ledger %d->%d, sqlite_master %d->%d",
			ledgerCountBefore, ledgerCountAfter, masterCountBefore, masterCountAfter)
	}

	// Case 2: recorded checksum row in schema_migrations was altered.
	readMigrationSQL = origReader
	if _, err := database.ExecContext(ctx,
		`UPDATE schema_migrations SET checksum = ? WHERE version = '0005_timestamp_ordering'`,
		strings.Repeat("0", 64),
	); err != nil {
		t.Fatal(err)
	}
	err = ApplyMigrationsWithSkillsRoot(ctx, database, skillsRoot)
	if !errors.Is(err, ErrMigrationChecksumMismatch) || !strings.Contains(err.Error(), "0005_timestamp_ordering") {
		t.Fatalf("tampered ledger checksum error = %v, want ErrMigrationChecksumMismatch naming 0005_timestamp_ordering", err)
	}
}

func TestApplyMigrationsUpgradesPreChecksumLedgerAndBackfillsChecksums(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()

	// Simulate a pre-TUR-016b database whose schema_migrations table has only
	// (version, applied_at) without a checksum column.
	initial, err := migrationFS.ReadFile("schema/0001_initial.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, string(initial)); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx,
		`INSERT INTO schema_migrations (version, applied_at) VALUES ('0001_initial', '2026-06-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}

	// Read-only verification before upgrade reports 1 unrecorded row and no error.
	preReport, err := VerifyMigrationChecksums(ctx, database)
	if err != nil {
		t.Fatalf("pre-upgrade VerifyMigrationChecksums: %v", err)
	}
	if preReport.AppliedCount != 1 || preReport.UnrecordedCount != 1 || preReport.VerifiedCount != 0 {
		t.Fatalf("pre-upgrade report = %+v", preReport)
	}

	// Running ApplyMigrations adds checksum column, backfills 0001_initial,
	// and applies remaining migrations with SHA-256 checksums.
	applied, err := ApplyMigrationsWithReport(ctx, database, t.TempDir())
	if err != nil {
		t.Fatalf("ApplyMigrationsWithReport: %v", err)
	}
	if len(applied) == 0 {
		t.Fatal("expected remaining migrations to be newly applied")
	}
	postReport, err := VerifyMigrationChecksums(ctx, database)
	if err != nil {
		t.Fatalf("post-upgrade VerifyMigrationChecksums: %v", err)
	}
	if postReport.UnrecordedCount != 0 || postReport.PendingCount != 0 || postReport.VerifiedCount != postReport.AppliedCount {
		t.Fatalf("post-upgrade report = %+v, want every migration verified", postReport)
	}
}

func TestVerifyDatabaseInvariantsPassesCleanAndCatchesForeignKeyViolationWithoutLeakingContent(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "turing.db")
	database, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	const secretContent = "TOP_SECRET_USER_MESSAGE_CANARY_987654"
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('sess_1', 'Private Title', 'active', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_1', 'sess_1', 'user', ?, 'text', 1, '2026-12-31T00:00:00Z');
	`, secretContent); err != nil {
		t.Fatal(err)
	}

	report, err := VerifyDatabaseInvariants(ctx, database)
	if err != nil || !report.Passed {
		t.Fatalf("clean DB invariants failed: report=%+v err=%v", report, err)
	}
	if _, err := VerifyFTS5DeepIntegrity(ctx, database); err != nil {
		t.Fatalf("clean DB deep FTS5 integrity failed: %v", err)
	}

	// Inject a foreign-key violation (orphan message referencing non-existent session).
	if _, err := database.ExecContext(ctx, `PRAGMA foreign_keys = OFF`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_orphan', 'missing_session', 'user', ?, 'text', 1, '2026-12-31T00:00:01Z')
	`, secretContent); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `PRAGMA foreign_keys = ON`); err != nil {
		t.Fatal(err)
	}

	badReport, err := VerifyDatabaseInvariants(ctx, database)
	if !errors.Is(err, ErrDatabaseInvariantFailed) || badReport.Passed {
		t.Fatalf("expected ErrDatabaseInvariantFailed, got report=%+v err=%v", badReport, err)
	}
	if !strings.Contains(err.Error(), "foreign_keys") || !strings.Contains(err.Error(), "messages") {
		t.Fatalf("error %q should name foreign_keys and messages", err)
	}
	if strings.Contains(err.Error(), secretContent) {
		t.Fatalf("invariant error leaked row content: %q", err)
	}
}

// TestVerifyFTS5DeepIntegrityCatchesStaleExternalContentIndex verifies that
// rank=1 catches an out-of-sync FTS5 index even when row counts still match.
func TestVerifyFTS5DeepIntegrityCatchesStaleExternalContentIndex(t *testing.T) {
	ctx := context.Background()
	database, err := Open(filepath.Join(t.TempDir(), "turing.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES ('s1', 'FTS Test', 'active', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('m1', 's1', 'user', 'original indexed words', 'text', 1, '2026-12-31T00:00:00Z');
	`); err != nil {
		t.Fatal(err)
	}
	// Drop the update trigger temporarily and alter content so row count matches
	// but the FTS5 external-content tokens are stale.
	if _, err := database.ExecContext(ctx, `
		DROP TRIGGER messages_fts_au;
		UPDATE messages SET content = 'completely different unindexed text' WHERE id = 'm1';
	`); err != nil {
		t.Fatal(err)
	}

	res, err := VerifyFTS5DeepIntegrity(ctx, database)
	if !errors.Is(err, ErrDatabaseInvariantFailed) || res.Passed {
		t.Fatalf("expected stale FTS5 index failure, got res=%+v err=%v", res, err)
	}
	if !strings.Contains(err.Error(), "messages_fts") {
		t.Fatalf("error %q should name messages_fts", err)
	}
}

func TestVerifyDatabaseInvariantsCatchesDomainOwnershipViolation(t *testing.T) {
	ctx := context.Background()
	database, err := Open(filepath.Join(t.TempDir(), "turing.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	// Seed two sessions and an agent_run pointing to a user_message from the OTHER session.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at) VALUES
			('s1', 'One', 'active', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z'),
			('s2', 'Two', 'active', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('m_in_s2', 's2', 'user', 'hello', 'text', 1, '2026-12-31T00:00:00Z');
		INSERT INTO agent_runs (id, session_id, user_message_id, agent_id, trace_id, status, model_provider, model_name, created_at, state_version, state_updated_at, outcome_reason, assistant_content_sha256)
		VALUES ('r_bad', 's1', 'm_in_s2', 'general', 'tr1', 'completed', 'ollama', 'qwen2.5:7b', '2026-12-31T00:00:00Z', 1, '2026-12-31T00:00:00.000000000Z', 'none', '0000000000000000000000000000000000000000000000000000000000000000');
	`); err != nil {
		t.Fatal(err)
	}

	report, err := VerifyDatabaseInvariants(ctx, database)
	if !errors.Is(err, ErrDatabaseInvariantFailed) || report.Passed {
		t.Fatalf("expected domain invariant failure, got report=%+v err=%v", report, err)
	}
	if !strings.Contains(err.Error(), "run_user_message_session_match=1") {
		t.Fatalf("error %q should report run_user_message_session_match=1", err)
	}
}

// TestShippedMigrationChecksumsArePinned prevents accidental edits (even a
// comment edit) to an already-shipped schema/*.sql file, which would pass on
// fresh databases but refuse every existing installation with
// ErrMigrationChecksumMismatch. New migrations add a new entry here.
func TestShippedMigrationChecksumsArePinned(t *testing.T) {
	pinned := map[string]string{
		"0001_initial.sql":                                       "7f2d2abf243da523d71b8afd6c3378efc18dfccf80b31d7fe0ff633496af6e70",
		"0002_go_runtime.sql":                                    "b1dbc55333d92f5a6875d5ffea42f31bcb70e949168060bcc0181e96c9e528e7",
		"0003_messages_fts.sql":                                  "f53212f8cb00c9729c83c0f41f77b2eb48688a9c8be94e810126c487e9207770",
		"0003_tool_call_model_identity.sql":                      "5caf2188c79c4ac9fb1acfb57f5ba30e376cfe136a9bf6049b294b55977f9d0e",
		"0004_execution_exit_gate.sql":                           "8b080a8cffec54550747549dd4a476bdd9b5c823de76981a7e030ddc558e628b",
		"0005_timestamp_ordering.sql":                            "cba5dc407ab27a17d63a1b920365d21d91b36de24ce47cdf2a1510ee3c0cbde0",
		"0006_skills.sql":                                        "3e47e32e78b5984eb8e56fbd412303d305662ce505e86042bcb49cf5fd687d24",
		"0007_agents.sql":                                        "b197dae950ffc94716027480d64979323de5c5147c4ae1b084d06d6ddf826c8c",
		"0008_integrations.sql":                                  "d1d694455128898382bb8e0ede4b1d74d5e199429dfc712e8fde6f88121e1907",
		"0009_automations.sql":                                   "f7e50933c08958275c0adab2d54c2ae0a52eb2f7de1a1bae1933128026891912",
		"0010_session_title_origin.sql":                          "9022dffef69c5230ce2c5ec46d7de3124ebfd322b1b69fc00480b5ead4b5053f",
		"0010_telemetry.sql":                                     "b5ff6e05b19897314cc5c189ebb2e9699558e53d944d2dce91923a5a4ddbc874",
		"0011_approval_rationale.sql":                            "2a95a76f485d20404900e8022e7f9306f64280138d6e3a0ef272f3e9728babd8",
		"0011_file_skills.sql":                                   "3bd1094b670f7ba09b4789e6bea43f70f13d1f9ae2f501ce2954c556b2c686a3",
		"0012_audit_read.sql":                                    "fa41476d50d6c53ca7a6287a8e62ee2a07649838314070a9c15da350f15f9b71",
		"0012_derived_state_provenance.sql":                      "b4e31ecc7af2fd0a00e05cb296fc92952d8156320383cfb0cf2248b0329a57b5",
		"0012_worker_capability_routing.sql":                     "dcaf1a1da3c49c3a819445378ac175c3c96f9c9edd8e32a2cd22b7d671c031a6",
		"0013_internal_service_identities.sql":                   "333882556e996505aa90e9e2b52ce3b65ebd173cb5256b0bf026791925e67838",
		"0013_send_message_idempotency.sql":                      "c5d86a6f5be65d146b1047c8d47e5571dd9cf5bf2c57157602abe0577f7f71bd",
		"0014_run_egress_decisions.sql":                          "77b69859765e54ccd437dce04c5c572b3a40db44b0660d2e8c08f0d3dcdb0a14",
		"0014_session_deletion_withdrawal.sql":                   "c411ca09249fb1f0e861679666478036880f2fbf40723286cf1b7ac1fe574b0c",
		"0015_session_lifecycle.sql":                             "3ecab8353f25228d74de154513155d16e82b3da9a444fe88933961e40ed8eed5",
		"0016_mcp_registry.sql":                                  "9542f256624b66bbaed6ad0ccdadc0e67b64caa171369344ae663fb3bb4cde86",
		"0017_integrations_consumer.sql":                         "ff249b3a1779519fe4df27067efc3d2971b98802117772934b114dfc364590f2",
		"0017_run_outcomes.sql":                                  "bd58c7f4f31dc5a2670079a875ffddcacf756199e829fca94cc6af6d5ce3d1fd",
		"0018_mcp_approval_identity.sql":                         "dca2f9ec696d67fa775db10e6401995d5e61a4c54d7239d05f33ec6473991e9e",
		"0019_memory_vault.sql":                                  "4a4b2a420f4a665c1a7b27bd18e9d9116dcd25054d9f4bac5c337b417e4a55f0",
		"0020_queue_wait.sql":                                    "07918607f7ef59e7d117cdcbd802ef0164fd5d8bcbb4a06e1f12a8d6b2d39bc1",
		"0021_approval_previews.sql":                             "1842cd2f36c436e24e51484f760ee3c4ddb5df68e12ed7fc396ebe9540df42c3",
		"0022_explicit_cancel.sql":                               "4d2931b28bd41e4a7766c35326ecbb0ab89c770af0d049186bfaa3d6260b4dda",
		"0023_agent_profile_settings.sql":                        "239dab815afcacd7db46e7919be48dd4f4192aed054da947cde5184227136daa",
		"0024_delegation_groundwork.sql":                         "0fa154163ab44fb293913b36bb21005bbd62151a940d8c07007468d0ddee9f77",
		"0025_jobs_run_index.sql":                                "2e6009bcdda583f0c87c73d130a1e6e573d939148995df5525653db238023a40",
		"0026_delegations.sql":                                   "b1a97dcec4f30dc91b132d04f7425dd9c1ddfc705716d79352a419239b56f7f9",
		"0027_session_deletion_parent.sql":                       "c2340655e41f158b4daf92c103a4443a36eb4e8717414d2597fe5d684f6d775f",
		"0028_delegation_join.sql":                               "b3d23845142abf3972fdb6c3189ec2d755e4bbb935d16a17049177356ba23237",
		"0029_delegation_task.sql":                               "67ccb8e4cfb980e4b12019dccd294990663e40d8d1037c282c8fa48ee185dbdf",
		"0030_delegation_egress.sql":                             "fee66c1eeb0369fb5d036b8c0b83b86700f48212c5ceb816094a45e96b6949eb",
		"0031_attention.sql":                                     "6e31d4144714d9d4963b771987eab52ec26d7d6cc83e766cc362904b28912320",
		"0032_attended_claim.sql":                                "7c75238a228b7cb1d161b1d31577886d93b14358ac4da52de5adc66f5476e6b5",
		"0033_unattended_quiet.sql":                              "8474c2a5fbcfff7e513c002036c8593501047e16548c6c624b6d1d785fa2f81e",
		"0034_device_identity.sql":                               "0fc6bc9ec06f163edf9c174be3a9024566ee5146edcf27016be31940ada0f591",
		"0035_web_tools.sql":                                     "a6e2e8553f6a81624a6486d477cda765769691958af327042913f56cf200321a",
		"0036_external_agent_providers_and_budgets.sql":          "4cf573e91d6ac215bfd3972440ece9d5b0fb64feb65a30d2e8a6329ace8bbc6c",
		"0037_mcp_inline_tasks.sql":                              "2e55fbc620a2ffc7d830f568969cfaf428baaad1bcef6fda8db48726b32f47f1",
		"0038_mcp_server_auth.sql":                               "1210a51ba918be474e1b3e7a7dbf5cc6e08752a25f1de0fcd9ff253ed7c80941",
		"0039_inbound_mcp_and_webhooks.sql":                      "748b8eca90349bcb9335dbe9c9868bd400e824df2840eb55d59b08ae629e9dba",
		"0040_delegation_handoff.sql":                            "39a7fe7d3391cf1125291d905fa84a0909b32c272dc0bacea97c67b24960ccbb",
		"0041_a2a_peers.sql":                                     "6db472eb68e2d2b0416184317c6fe909964cc0f33f04bc9d6f2ee2b67a48960d",
		"0042_memory_governance_scoping.sql":                     "b99bddf8a1d19acfeedb0438a874d3e4afda644d9ba9dbe239e55ce06ea6b97e",
		"0043_active_execution_slot_index.sql":                   "09590fe66c9bd6ed35fc132201d73d8f29f5ee26becb840f21b2b70111d76d8e",
		"0044_remote_mcp_oauth_and_inbound_a2a.sql":              "2019b3a502fb6972f2d80964d455717fe23ee7c50a7529ae677cd0f058b822db",
		"0045_memory_revisions_and_forgetting.sql":               "9a77d6711eff73ce9ffbfa0a1e463a13f2d5a7646cf0faed51bc9e8e0925a4a3",
		"0046_mcp_deferred_operations.sql":                       "a4a725d89aa61ad391b311d4e8fb919cb9c19632ecba6004761b3a8885208cba",
		"0047_cjk_and_local_embeddings.sql":                      "778f76b732c35f03cbee6ede711cfc30d6ef213ec7f65b99a311c04f1b89fd35",
		"0048_channels_and_mail_integrations.sql":                "acb7bbf57f9abd0e435d3b1ead2155ada76db222b4823f3898960dd8c28a6ee2",
		"0049_provider_usage_and_timing.sql":                     "9a281f0575a6d1fc45c6c74a9edb006e1736e522054f5013fb74c5303389cde3",
		"0050_approval_delivery_ledger.sql":                      "bfcdb4af2f0746ab36e645ea1008b74805087dac51d25a756e473d59faa551bb",
		"0051_durable_transcript_interleaving.sql":               "caf63b913d1b16be67535ebde38947f0bc78636669789b620a5ff39449664b07",
		"0052_brokered_team_ask_and_external_controls.sql":       "b7c614d0d8447c1fb399dcbd20f0b3120d4274ae7a40f1a41f899592724de84d",
		"0053_proactive_github_watches.sql":                      "a0b8263c5fc20ccc6f8e9d4150469a22821be49ebf92eef9356f61657fd8b2c4",
		"0054_telegram_channel_platform.sql":                     "826629802e8e501073c9a953e02e32fd5650e2bff513f71014dc63aae955210e",
		"0055_memory_observability_and_tool_evidence.sql":        "adef809b40e3d8ed526794473737e1d857b69a001fa4d5fc8f16785091e6679f",
		"0056_mcp_elicitation_requests.sql":                      "b4589220e9aebec5efbffc9d0384af9eb8b2cbb6a8bbc8418dd150599ed41d75",
		"0057_oauth_imports_connectors_caldav_notion.sql":        "1e4f49df836b9581f2eee88cd337e6ce8e31fe9a0a67866bd037209c05a883c3",
		"0058_attachments_and_modalities.sql":                    "7bfb2b8874e3b3ed8a225df852e7834cc34e9a6ca3418a9d8c40c3b94f8627bc",
		"0059_bounded_retention_and_replay_watermarks.sql":       "1b76e44ab1b0c617110d9a118d1e6a1470a355f905f7b67dc3f3957f38d9c637",
		"0060_provider_capabilities_summaries_and_reminders.sql": "5c31d1f59683d364e289005bad05a7c033cada8ccdc6077f1aab70da8b30c112",
		"0061_xtools.sql":                                        "abb84849c180a8a16f48cb9ec7795dcdea79a718e71957c97c8922e082d38ecf",
		"0062_skill_proposals.sql":                               "c5ef495f2de443d8482419bbcbf73fa856a9beba54da5732b6348137130b3c1c",
		"0063_whatsapp_and_teams_channel_platforms.sql":          "2c7a657a4527405f96a348116ab8ee37475bed0e099916802717253d6d9a9b33",
		"0064_xtool_sandbox_tests_and_revisions.sql":             "8e3b1f4580b84a2b49b43acb2027995ac87afa9c9bd4e0464bf3d2a9a38d25f6",
		"0065_mcp_url_elicitation.sql":                           "d29e45b1b733621f75c42a569f11203efd1420c5ff6729f0224520648aa35b3c",
		"0066_session_local_engine.sql":                          "0ac0997abb69661e47ff5ca4cf7547ed3037343e48fb39a3a44bf46af7185729",
		"0067_agent_harnesses.sql":                               "75351c86ba59ef548b56fa8dc76eed67330d8c968d00254ecfafa6b9d4122bf2",
	}

	names, err := migrationNames()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		raw, err := migrationFS.ReadFile("schema/" + name)
		if err != nil {
			t.Fatal(err)
		}
		got := MigrationChecksum(raw)
		want, ok := pinned[name]
		if !ok {
			t.Errorf("new migration %s is missing from pinned checksum table (add %q: %q)", name, name, got)
			continue
		}
		if got != want {
			t.Errorf("shipped migration %s checksum changed: got %s, want %s (never edit an already-applied migration)", name, got, want)
		}
	}
	for name := range pinned {
		if _, err := migrationFS.ReadFile("schema/" + name); err != nil {
			t.Errorf("pinned migration %s was removed from schema/", name)
		}
	}
}
