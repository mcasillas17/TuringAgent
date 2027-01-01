package db

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"testing"
)

type schemaTablePolicyKind string

const (
	schemaTableIndependent       schemaTablePolicyKind = "independent"
	schemaTableCascadeOwned      schemaTablePolicyKind = "cascade_owned"
	schemaTableFTSProjection     schemaTablePolicyKind = "fts_projection"
	schemaTableScrubbedException schemaTablePolicyKind = "scrubbed_exception"
)

type schemaTablePresence int

const (
	schemaTableRequired schemaTablePresence = iota
	schemaTableOptional
)

type schemaTablePolicy struct {
	table         string
	kind          schemaTablePolicyKind
	presence      schemaTablePresence
	sourceTable   string
	deleteTrigger string
	rationale     string
}

var approvedScrubbedExceptionTables = map[string]struct{}{
	"audit_logs":        {},
	"session_deletions": {},
}

var ftsProjectionDeleteChecks = map[string]func(context.Context, *DB) error{
	"messages_fts":      validateMessagesFTSDeleteBehavior,
	"memory_notes_fts":  validateMemoryNotesFTSDeleteBehavior,
	"tool_evidence_fts": validateToolEvidenceFTSDeleteBehavior,
}

var currentSchemaTablePolicies = []schemaTablePolicy{
	{
		table:     "schema_migrations",
		kind:      schemaTableIndependent,
		rationale: "Schema migration metadata is system state, not user-derived content.",
	},
	{
		table:     "settings",
		kind:      schemaTableIndependent,
		rationale: "Settings are user-managed source configuration with their own lifecycle.",
	},
	{
		table:     "sessions",
		kind:      schemaTableIndependent,
		rationale: "Sessions are ownership roots whose deletion drives conversation cascades.",
	},
	{table: "messages", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{table: "agent_runs", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{table: "run_cancellation_receipts", kind: schemaTableCascadeOwned, sourceTable: "agent_runs"},
	{table: "agent_run_steps", kind: schemaTableCascadeOwned, sourceTable: "agent_runs"},
	{table: "jobs", kind: schemaTableCascadeOwned, sourceTable: "agent_runs"},
	{table: "events", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{
		table:     "tools",
		kind:      schemaTableIndependent,
		rationale: "Tools are a discovered capability catalog, not user-derived memory.",
	},
	{
		table:     "mcp_servers",
		kind:      schemaTableIndependent,
		rationale: "MCP servers are user-managed capability destinations with explicit enablement.",
	},
	{table: "mcp_server_status", kind: schemaTableCascadeOwned, sourceTable: "mcp_servers"},
	{table: "mcp_server_headers", kind: schemaTableCascadeOwned, sourceTable: "mcp_servers"},
	{table: "mcp_server_oauth", kind: schemaTableCascadeOwned, sourceTable: "mcp_servers"},
	{table: "mcp_inline_tasks", kind: schemaTableCascadeOwned, sourceTable: "agent_runs"},
	// Deferred remote MCP task handles and results belong to the conversation
	// that started them and cascade with its session.
	{table: "mcp_deferred_operations", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	// MCP 2026-07-28 user-answered form and opt-in URL-mode elicitation
	// requests (with sealed requestState and sealed target URLs) and
	// deduplicated task input keys belong to the conversation and cascade with
	// its session.
	{table: "mcp_elicitation_requests", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{table: "mcp_elicitation_seen_keys", kind: schemaTableCascadeOwned, sourceTable: "mcp_deferred_operations"},
	{
		table:     "mcp_import_issues",
		kind:      schemaTableIndependent,
		rationale: "Import issues are configuration diagnostics derived only from the local mcp.json file.",
	},
	{
		table:     "mcp_import_tombstones",
		kind:      schemaTableIndependent,
		rationale: "Import tombstones preserve an explicit local deletion across future mcp.json startup imports.",
	},
	{table: "tool_calls", kind: schemaTableCascadeOwned, sourceTable: "agent_runs"},
	{table: "approvals", kind: schemaTableCascadeOwned, sourceTable: "agent_runs"},
	{table: "approval_previews", kind: schemaTableCascadeOwned, sourceTable: "approvals"},
	{table: "approval_deliveries", kind: schemaTableCascadeOwned, sourceTable: "approvals"},
	{
		table:     "audit_logs",
		kind:      schemaTableScrubbedException,
		rationale: "Session deletion scrubs payload content before retaining minimal action evidence.",
	},
	{
		table:     "session_deletions",
		kind:      schemaTableScrubbedException,
		rationale: "Deletion receipts retain only lifecycle, bounded counts, and opaque failure state for idempotent retries.",
	},
	{
		table:         "messages_fts",
		kind:          schemaTableFTSProjection,
		sourceTable:   "messages",
		deleteTrigger: "messages_fts_ad",
	},
	{
		table:     "skill_settings",
		kind:      schemaTableIndependent,
		rationale: "Skill enablement is user-managed source configuration with its own lifecycle.",
	},
	{
		table:     "skill_capability_grants",
		kind:      schemaTableIndependent,
		rationale: "Capability grants are user-managed consent records with explicit revocation.",
	},
	{
		table:     "agent_profile_settings",
		kind:      schemaTableIndependent,
		rationale: "Specialist enablement and declaration grants are user-managed consent records with their own lifecycle.",
	},
	{
		table:     "legacy_skill_export_recovery",
		kind:      schemaTableIndependent,
		presence:  schemaTableOptional,
		rationale: "Legacy skill rows are migration recovery state retained until explicit operator cleanup.",
	},
	{
		table:     "external_agents",
		kind:      schemaTableIndependent,
		rationale: "External agents are user-managed routing destinations, not conversation-derived state.",
	},
	{table: "session_external_agent", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{table: "session_local_engine", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{
		table:     "agent_harnesses",
		kind:      schemaTableIndependent,
		rationale: "Agent harnesses are user-managed routing destinations referencing host-configured profiles, not conversation-derived state.",
	},
	{table: "session_agent_harnesses", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{
		table:     "integration_connections",
		kind:      schemaTableIndependent,
		rationale: "Integration connections are user-managed consent records with explicit revocation.",
	},
	{
		table:     "a2a_peers",
		kind:      schemaTableIndependent,
		rationale: "A2A peers are user-managed outbound agent destinations with explicit enablement and sealed credentials, not conversation-derived state.",
	},
	{
		table:     "automations",
		kind:      schemaTableIndependent,
		rationale: "Automations are user-authored schedules that intentionally survive session deletion.",
	},
	{table: "automation_allowed_tools", kind: schemaTableCascadeOwned, sourceTable: "automations"},
	{table: "automation_runs", kind: schemaTableCascadeOwned, sourceTable: "agent_runs"},
	{table: "send_message_idempotency", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{table: "run_egress_decisions", kind: schemaTableCascadeOwned, sourceTable: "agent_runs"},
	// A delegation lives and dies with the conversation it was made from.
	{table: "delegations", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{table: "sandbox_artifacts", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	// Unreviewed model claims about the user. They are conversation-derived
	// and nothing has accepted them, so they live and die with the session
	// that produced them.
	{table: "memory_candidates", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	// Self-authored skill candidates and improvement proposals (SKL-003/SKL-004)
	// are conversation-derived quarantine drafts; accepted skills live on disk
	// as user-owned files under SKILLS_ROOT.
	{table: "skill_proposals", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{
		table: "memory_notes",
		kind:  schemaTableIndependent,
		// AMENDMENT to this manifest's default reading, stated rather than
		// implied. Every other independent table here holds configuration,
		// catalogues, or consent records; memory_notes holds content that
		// began as conversation-derived material, which this manifest
		// otherwise requires to cascade from its session.
		//
		// It is independent because a promoted note is no longer session
		// state: promotion is an explicit user act that moves a claim out of
		// one conversation and into a vault the user owns, edits by hand, and
		// expects to survive housekeeping. Making notes cascade would mean
		// deleting one old conversation silently erases memory the user
		// deliberately kept.
		//
		// The privacy promise is not weakened, it is relocated. The
		// conversation link lives in memory_evidence, which cascades from both
		// the note and the session; deleting a session withdraws the evidence
		// that justified the note, and a note left without evidence is
		// withdrawable by the memory lifecycle rather than retained as
		// unattributed content. What survives a session deletion is only what
		// the user promoted out of it, never the transcript it came from.
		rationale: "AMENDMENT: promoted vault notes are user-owned files whose lifecycle the user controls; their session provenance cascades separately through memory_evidence.",
	},
	{
		table:         "memory_notes_fts",
		kind:          schemaTableFTSProjection,
		sourceTable:   "memory_notes",
		deleteTrigger: "memory_notes_fts_ad",
	},
	// Provenance, not content: only an excerpt hash. Declared against sessions
	// because that is the cascade this manifest exists to guarantee — deleting
	// a conversation withdraws every claim it was evidence for. It cascades
	// from memory_notes as well.
	{table: "memory_evidence", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	// Files a run wrote into the user's vault. Deliberately its own table
	// rather than a kind column on sandbox_artifacts: different root,
	// different retention answer, different owner.
	{table: "vault_artifacts", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{
		table:     "devices",
		kind:      schemaTableIndependent,
		rationale: "Paired remote devices are user-managed cryptographic identities with explicit pairing and revocation lifecycles.",
	},
	{
		table:     "device_pairing_challenges",
		kind:      schemaTableIndependent,
		rationale: "Short-lived one-time pairing and token-refresh challenges are authentication control state, not conversation-derived content.",
	},
	{table: "device_tokens", kind: schemaTableCascadeOwned, sourceTable: "devices"},
	{
		table:     "inbound_mcp_clients",
		kind:      schemaTableIndependent,
		rationale: "Inbound MCP client credentials are user-managed access grants with explicit scopes and immediate revocation.",
	},
	{
		table:       "inbound_mcp_event_subscriptions",
		kind:        schemaTableCascadeOwned,
		sourceTable: "inbound_mcp_clients",
	},
	{
		table:     "outbound_webhooks",
		kind:      schemaTableIndependent,
		rationale: "Outbound webhook targets are user-managed remote destinations with explicit consent and sealed credentials.",
	},
	// Per-session memory channel controls belong to the conversation and
	// cascade with it.
	{table: "session_memory_settings", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{
		table:     "memory_sensitivity_overrides",
		kind:      schemaTableIndependent,
		rationale: "Destination-specific memory sensitivity overrides are user-managed consent records with explicit revocation and contain no conversation content.",
	},
	{
		table:       "inbound_mcp_oauth_auth_requests",
		kind:        schemaTableCascadeOwned,
		sourceTable: "inbound_mcp_clients",
	},
	{
		table:       "inbound_mcp_oauth_auth_codes",
		kind:        schemaTableCascadeOwned,
		sourceTable: "inbound_mcp_clients",
	},
	{
		table:       "inbound_mcp_oauth_tokens",
		kind:        schemaTableCascadeOwned,
		sourceTable: "inbound_mcp_clients",
	},
	{
		table:       "inbound_mcp_tasks",
		kind:        schemaTableCascadeOwned,
		sourceTable: "sessions",
	},
	{
		table:     "inbound_a2a_peers",
		kind:      schemaTableIndependent,
		rationale: "Inbound A2A peer credentials are user-managed access grants with explicit scopes, tool/skill ceilings, and immediate revocation.",
	},
	{
		table:       "inbound_a2a_tasks",
		kind:        schemaTableCascadeOwned,
		sourceTable: "sessions",
	},
	// Immutable revision history owned by its belief note; deleting the note
	// cascades every revision row.
	{table: "memory_note_revisions", kind: schemaTableCascadeOwned, sourceTable: "memory_notes"},
	// Revision-level supporting provenance (excerpt hashes only); cascades from
	// both the owning revision and the source session/message.
	{table: "memory_note_revision_evidence", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{table: "message_cjk_bigrams", kind: schemaTableCascadeOwned, sourceTable: "messages"},
	{table: "memory_note_cjk_bigrams", kind: schemaTableCascadeOwned, sourceTable: "memory_notes"},
	{table: "message_embeddings", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{table: "memory_embeddings", kind: schemaTableCascadeOwned, sourceTable: "memory_notes"},
	// Exact owner DM channel bindings and their inbound dedup + outbound
	// delivery ledger records belong to their bound chat session and cascade
	// away completely when that conversation is deleted.
	{table: "channel_bindings", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{table: "channel_inbound_events", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{table: "channel_deliveries", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{
		table:     "integration_writes",
		kind:      schemaTableIndependent,
		rationale: "Write-ahead body hashes and approved issue links for GitHub comment loop guarding; intentionally outlive session deletion and are swept after 30 days.",
	},
	{
		table:     "watches",
		kind:      schemaTableIndependent,
		rationale: "Owner-authored proactive GitHub watches with explicit enablement, mode, and retention lifecycle.",
	},
	{table: "watch_repositories", kind: schemaTableCascadeOwned, sourceTable: "watches"},
	{table: "watch_stream_states", kind: schemaTableCascadeOwned, sourceTable: "watches"},
	{table: "watch_threads", kind: schemaTableCascadeOwned, sourceTable: "watches"},
	{table: "watch_events", kind: schemaTableCascadeOwned, sourceTable: "watches"},
	{table: "watch_event_expiries", kind: schemaTableCascadeOwned, sourceTable: "messages"},
	{table: "watch_pending_fires", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	// Allowlisted read-only external tool outputs (MEM-015): attributed
	// untrusted evidence owned by its conversation and run, cascading with
	// both, plus its external-content FTS5 index.
	{table: "tool_evidence", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{
		table:         "tool_evidence_fts",
		kind:          schemaTableFTSProjection,
		sourceTable:   "tool_evidence",
		deleteTrigger: "tool_evidence_fts_ad",
	},
	// Content-free memory lifecycle observability traces (MEM-012): owned by
	// their session via NOT NULL ON DELETE CASCADE and containing only opaque
	// IDs and closed enum metadata (never private memory prose).
	{table: "memory_traces", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	// INT-002: User-owned OAuth client registrations and ephemeral PKCE auth sessions.
	{
		table:     "oauth_client_registrations",
		kind:      schemaTableIndependent,
		rationale: "User-owned OAuth client registrations are explicit configuration and consent records with immediate revocation.",
	},
	{table: "oauth_auth_sessions", kind: schemaTableCascadeOwned, sourceTable: "oauth_client_registrations"},
	// CON-004: Unified connector lifecycle and external source-item tracking.
	{table: "connector_lifecycles", kind: schemaTableCascadeOwned, sourceTable: "integration_connections"},
	{table: "connector_source_items", kind: schemaTableCascadeOwned, sourceTable: "integration_connections"},
	// CON-003: Reversible local Markdown/JSON imports into inert memory candidates.
	{
		table:     "local_memory_imports",
		kind:      schemaTableIndependent,
		rationale: "User-initiated local Markdown/JSON import batches are user-owned provenance roots with explicit rollback removing every derived projection.",
	},
	{table: "local_memory_import_items", kind: schemaTableCascadeOwned, sourceTable: "local_memory_imports"},
	// Confined local attachment metadata and derived audio transcripts belong
	// strictly to their conversation (and message when bound); session
	// withdrawal deletes their confined files before cascading the rows.
	{table: "attachments", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	// Durable token-aware session summaries (MEM-014) belong to their session
	// and invalidate/cascade on session deletion or source-message forgetting.
	{table: "session_summaries", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{table: "session_summary_sources", kind: schemaTableCascadeOwned, sourceTable: "sessions"},
	{
		table:     "reminders",
		kind:      schemaTableIndependent,
		rationale: "Structured prospective-memory reminders are owner-managed state with their own due, snooze, completion, and deletion lifecycle.",
	},
	// XTOOL-001/XTOOL-002: owner-managed executable custom tool candidates with
	// explicit revision-bound approval, enablement, and deletion lifecycles.
	{
		table:     "xtool_candidates",
		kind:      schemaTableIndependent,
		rationale: "Custom executable tool candidates are owner-managed capability records with explicit review, hash-bound approval, enablement, and deletion lifecycles; optional session/run provenance links clear via ON DELETE SET NULL.",
	},
	{
		table:       "xtool_revisions",
		kind:        schemaTableCascadeOwned,
		sourceTable: "xtool_candidates",
		rationale:   "Immutable approved/applied custom tool revision snapshots cascade cleanly when their owning xtool_candidates row is deleted.",
	},
}

func TestDerivedStateSchemaPoliciesCoverCurrentSchema(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if err := validateDerivedStateSchema(ctx, database, currentSchemaTablePolicies); err != nil {
		t.Fatal(err)
	}
}

func TestDerivedStateSchemaPoliciesRequireDeletionReceiptAndSandboxArtifacts(t *testing.T) {
	var receipt, artifacts *schemaTablePolicy
	for index := range currentSchemaTablePolicies {
		policy := &currentSchemaTablePolicies[index]
		switch policy.table {
		case "session_deletions":
			receipt = policy
		case "sandbox_artifacts":
			artifacts = policy
		}
	}

	if receipt == nil {
		t.Fatal("session_deletions must be classified as a content-free deletion receipt")
	}
	if receipt.kind != schemaTableScrubbedException {
		t.Fatalf("session_deletions policy = %q, want scrubbed exception", receipt.kind)
	}
	if receipt.rationale == "" {
		t.Fatal("session_deletions requires an explicit retention rationale")
	}
	if artifacts == nil {
		t.Fatal("sandbox_artifacts must be classified as session-owned state")
	}
	if artifacts.kind != schemaTableCascadeOwned || artifacts.sourceTable != "sessions" {
		t.Fatalf("sandbox_artifacts policy = %+v, want session-owned cascade", *artifacts)
	}
}

// memory_notes is the one independent table in this manifest that holds
// conversation-derived content. That exception is only defensible if it is
// written down, so the manifest is required to carry it explicitly.
func TestDerivedStateSchemaPoliciesRecordVaultMemoryClassification(t *testing.T) {
	byTable := make(map[string]schemaTablePolicy, len(currentSchemaTablePolicies))
	for _, policy := range currentSchemaTablePolicies {
		byTable[policy.table] = policy
	}

	notes, classified := byTable["memory_notes"]
	if !classified {
		t.Fatal("memory_notes must be classified in the derived-state manifest")
	}
	if notes.kind != schemaTableIndependent {
		t.Fatalf("memory_notes policy = %q, want independent", notes.kind)
	}
	if !strings.Contains(notes.rationale, "AMENDMENT") {
		t.Fatalf(
			"memory_notes rationale = %q, want a written amendment to the default cascade reading",
			notes.rationale,
		)
	}

	for _, table := range []string{"memory_candidates", "memory_evidence", "vault_artifacts"} {
		policy, ok := byTable[table]
		if !ok {
			t.Fatalf("%s must be classified in the derived-state manifest", table)
		}
		if policy.kind != schemaTableCascadeOwned || policy.sourceTable != "sessions" {
			t.Fatalf("%s policy = %+v, want session-owned cascade", table, policy)
		}
	}

	projection, ok := byTable["memory_notes_fts"]
	if !ok {
		t.Fatal("memory_notes_fts must be classified in the derived-state manifest")
	}
	if projection.kind != schemaTableFTSProjection ||
		projection.sourceTable != "memory_notes" ||
		projection.deleteTrigger != "memory_notes_fts_ad" {
		t.Fatalf("memory_notes_fts policy = %+v, want external-content projection over memory_notes", projection)
	}
	if _, checked := ftsProjectionDeleteChecks["memory_notes_fts"]; !checked {
		t.Fatal("memory_notes_fts needs a behavioral delete check, not just a trigger name")
	}
}

func TestDerivedStateSchemaPoliciesCoverMigrationRecoverySchema(t *testing.T) {
	ctx := context.Background()
	database := databaseThrough0010(t, ctx)
	if _, err := database.ExecContext(ctx, `
		INSERT INTO skills (id, name, instructions, created_at, updated_at)
		VALUES ('skill_recovery_policy', 'Recovery policy', 'Retain until verified.', datetime('now'), datetime('now'))`,
	); err != nil {
		t.Fatal(err)
	}
	if err := ApplyMigrationsWithSkillsRoot(ctx, database, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if err := validateDerivedStateSchema(ctx, database, currentSchemaTablePolicies); err != nil {
		t.Fatal(err)
	}
}

func TestDerivedStateSchemaRejectsTableWithoutSourceCascade(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE memory_summaries (
			id TEXT PRIMARY KEY,
			source_message_id TEXT NOT NULL REFERENCES messages(id),
			summary TEXT NOT NULL
		)`); err != nil {
		t.Fatal(err)
	}

	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies, schemaTablePolicy{
		table:       "memory_summaries",
		kind:        schemaTableCascadeOwned,
		sourceTable: "messages",
	})
	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(err.Error(), "no ON DELETE CASCADE path") {
		t.Fatalf("validateDerivedStateSchema error = %v, want missing cascade", err)
	}
}

func TestDerivedStateSchemaRejectsUnclassifiedTable(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE unclassified_memories (
			id TEXT PRIMARY KEY,
			content TEXT NOT NULL
		)`); err != nil {
		t.Fatal(err)
	}

	err := validateDerivedStateSchema(ctx, database, currentSchemaTablePolicies)
	if err == nil || !strings.Contains(err.Error(), `application table "unclassified_memories" has no derived-state policy`) {
		t.Fatalf("validateDerivedStateSchema error = %v, want unclassified table", err)
	}
}

func TestDerivedStateSchemaDoesNotCollapseDistinctNonASCIIIdentifiers(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE "Å" (id TEXT PRIMARY KEY);
		CREATE TABLE "å" (id TEXT PRIMARY KEY);
	`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies, schemaTablePolicy{
		table:     "Å",
		kind:      schemaTableIndependent,
		rationale: "Uppercase non-ASCII identifier for this regression.",
	})

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(err.Error(), `application table "å" has no derived-state policy`) {
		t.Fatalf("validateDerivedStateSchema error = %v, want distinct non-ASCII table rejection", err)
	}
}

func TestDerivedStateSchemaRequiresScrubbedExceptionJustification(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	for index := range policies {
		if policies[index].table == "audit_logs" {
			policies[index].rationale = ""
		}
	}

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(err.Error(), `scrubbed exception "audit_logs" requires an explicit justification`) {
		t.Fatalf("validateDerivedStateSchema error = %v, want missing scrubbed-exception justification", err)
	}
}

func TestDerivedStateSchemaRejectsUnapprovedScrubbedException(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE memory_tombstones (
			id TEXT PRIMARY KEY,
			payload TEXT NOT NULL
		)`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies, schemaTablePolicy{
		table:     "memory_tombstones",
		kind:      schemaTableScrubbedException,
		rationale: "A future scrubber will remove payload content.",
	})

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(err.Error(), `scrubbed exception "memory_tombstones" is not approved`) {
		t.Fatalf("validateDerivedStateSchema error = %v, want unapproved scrubbed exception", err)
	}
}

func TestDerivedStateSchemaRejectsScrubbedExceptionAsProvenanceSource(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE audit_projections (
			id TEXT PRIMARY KEY,
			audit_id TEXT NOT NULL REFERENCES audit_logs(id) ON DELETE CASCADE,
			content TEXT NOT NULL
		)`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies, schemaTablePolicy{
		table:       "audit_projections",
		kind:        schemaTableCascadeOwned,
		sourceTable: "audit_logs",
	})

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(
		err.Error(),
		`derived table "audit_projections" cannot use scrubbed exception "audit_logs" as its provenance source`,
	) {
		t.Fatalf("validateDerivedStateSchema error = %v, want scrubbed-source rejection", err)
	}
}

func TestDerivedStateSchemaRejectsApprovedScrubbedExceptionAsProvenanceSourceAfterReclassification(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE audit_projections (
			id TEXT PRIMARY KEY,
			audit_id TEXT NOT NULL REFERENCES audit_logs(id) ON DELETE CASCADE,
			content TEXT NOT NULL
		)`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	for index := range policies {
		if policies[index].table == "audit_logs" {
			policies[index].kind = schemaTableIndependent
			policies[index].rationale = "Incorrectly reclassified for this regression."
		}
	}
	policies = append(policies, schemaTablePolicy{
		table:       "audit_projections",
		kind:        schemaTableCascadeOwned,
		sourceTable: "audit_logs",
	})

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(
		err.Error(),
		`derived table "audit_projections" cannot use scrubbed exception "audit_logs" as its provenance source`,
	) {
		t.Fatalf("validateDerivedStateSchema error = %v, want approved scrubbed-source rejection", err)
	}
}

func TestDerivedStateSchemaRejectsFTSProjectionOverScrubbedException(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	for index := range policies {
		if policies[index].table == "messages_fts" {
			policies[index].sourceTable = "AUDIT_LOGS"
		}
	}

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(
		err.Error(),
		`derived table "messages_fts" cannot use scrubbed exception "AUDIT_LOGS" as its provenance source`,
	) {
		t.Fatalf("validateDerivedStateSchema error = %v, want FTS scrubbed-source rejection", err)
	}
}

func TestDerivedStateSchemaRejectsMixedCaseSourceOnScrubbedExceptionPolicy(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	for index := range policies {
		if policies[index].table == "audit_logs" {
			policies[index].sourceTable = "AUDIT_LOGS"
		}
	}

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(
		err.Error(),
		`derived table "audit_logs" cannot use scrubbed exception "AUDIT_LOGS" as its provenance source`,
	) {
		t.Fatalf("validateDerivedStateSchema error = %v, want scrubbed-policy source rejection", err)
	}
}

func TestDerivedStateSchemaRequiresApprovedScrubbedExceptionPolicy(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	for index := range policies {
		if policies[index].table == "audit_logs" {
			policies[index].kind = schemaTableIndependent
			policies[index].rationale = "Incorrectly reclassified for this regression."
		}
	}

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(
		err.Error(),
		`approved scrubbed exception "audit_logs" must use the scrubbed_exception policy`,
	) {
		t.Fatalf("validateDerivedStateSchema error = %v, want approved exception policy rejection", err)
	}
}

func TestDerivedStateSchemaRejectsIndependentTableReferencingScrubbedException(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE memory_facts (
			id TEXT PRIMARY KEY,
			audit_id TEXT NOT NULL REFERENCES audit_logs(id),
			content TEXT NOT NULL
		)`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies, schemaTablePolicy{
		table:     "memory_facts",
		kind:      schemaTableIndependent,
		rationale: "Incorrectly classified for this regression.",
	})

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(
		err.Error(),
		`table "memory_facts" has a foreign-key path to scrubbed exception "audit_logs"`,
	) {
		t.Fatalf("validateDerivedStateSchema error = %v, want structural scrubbed-source rejection", err)
	}
}

func TestDerivedStateSchemaRejectsAdditionalNullableScrubbedProvenance(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE memory_facts (
			id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
			audit_id TEXT REFERENCES audit_logs(id) ON DELETE CASCADE,
			content TEXT NOT NULL
		)`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies, schemaTablePolicy{
		table:       "memory_facts",
		kind:        schemaTableCascadeOwned,
		sourceTable: "sessions",
	})

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(
		err.Error(),
		`table "memory_facts" has a foreign-key path to scrubbed exception "audit_logs"`,
	) {
		t.Fatalf("validateDerivedStateSchema error = %v, want additional scrubbed-source rejection", err)
	}
}

func TestDerivedStateSchemaRejectsMixedCaseScrubbedProvenance(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE memory_facts (
			id TEXT PRIMARY KEY,
			audit_id TEXT NOT NULL REFERENCES AUDIT_LOGS(id),
			content TEXT NOT NULL
		)`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies, schemaTablePolicy{
		table:     "memory_facts",
		kind:      schemaTableIndependent,
		rationale: "Incorrectly classified for this regression.",
	})

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(
		err.Error(),
		`table "memory_facts" has a foreign-key path to scrubbed exception "audit_logs"`,
	) {
		t.Fatalf("validateDerivedStateSchema error = %v, want case-insensitive scrubbed-source rejection", err)
	}
}

func TestDerivedStateSchemaRejectsTransitiveMixedCaseScrubbedProvenance(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE memory_index (
			id TEXT PRIMARY KEY,
			audit_id TEXT NOT NULL REFERENCES AUDIT_LOGS(id)
		);
		CREATE TABLE memory_facts (
			id TEXT PRIMARY KEY,
			index_id TEXT NOT NULL REFERENCES memory_index(id) ON DELETE CASCADE,
			content TEXT NOT NULL
		);
	`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies,
		schemaTablePolicy{
			table:       "memory_facts",
			kind:        schemaTableCascadeOwned,
			sourceTable: "memory_index",
		},
		schemaTablePolicy{
			table:     "memory_index",
			kind:      schemaTableIndependent,
			rationale: "Incorrectly classified for this regression.",
		},
	)

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(
		err.Error(),
		`table "memory_facts" has a foreign-key path to scrubbed exception "audit_logs"`,
	) {
		t.Fatalf("validateDerivedStateSchema error = %v, want transitive scrubbed-source rejection", err)
	}
}

func TestDerivedStateSchemaAcceptsTransitiveSourceCascade(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE memory_facts (
			id TEXT PRIMARY KEY,
			source_message_id TEXT NOT NULL REFERENCES MESSAGES(id) ON DELETE CASCADE,
			content TEXT NOT NULL
		)`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies, schemaTablePolicy{
		table:       "memory_facts",
		kind:        schemaTableCascadeOwned,
		sourceTable: "SeSsIoNs",
	})

	if err := validateDerivedStateSchema(ctx, database, policies); err != nil {
		t.Fatalf("validateDerivedStateSchema rejected transitive source cascade: %v", err)
	}
}

func TestDerivedStateSchemaRejectsNullableCompositeSourceCascade(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE memory_sources (
			tenant_id TEXT NOT NULL,
			source_id TEXT NOT NULL,
			PRIMARY KEY (tenant_id, source_id)
		);
		CREATE TABLE memory_facts (
			id TEXT PRIMARY KEY,
			source_tenant_id TEXT NOT NULL,
			source_id TEXT,
			content TEXT NOT NULL,
			FOREIGN KEY (source_tenant_id, source_id)
				REFERENCES memory_sources(tenant_id, source_id) ON DELETE CASCADE
		);
	`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies,
		schemaTablePolicy{
			table:     "memory_sources",
			kind:      schemaTableIndependent,
			rationale: "Synthetic composite source for this regression.",
		},
		schemaTablePolicy{
			table:       "memory_facts",
			kind:        schemaTableCascadeOwned,
			sourceTable: "memory_sources",
		},
	)

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(err.Error(), "no ON DELETE CASCADE path with non-null source columns") {
		t.Fatalf("validateDerivedStateSchema error = %v, want nullable composite source rejection", err)
	}
}

func TestDerivedStateSchemaAcceptsNonNullCompositeSourceCascade(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE memory_sources (
			tenant_id TEXT NOT NULL,
			source_id TEXT NOT NULL,
			PRIMARY KEY (tenant_id, source_id)
		);
		CREATE TABLE memory_facts (
			id TEXT PRIMARY KEY,
			source_tenant_id TEXT NOT NULL,
			source_id TEXT NOT NULL,
			content TEXT NOT NULL,
			FOREIGN KEY (source_tenant_id, source_id)
				REFERENCES memory_sources(tenant_id, source_id) ON DELETE CASCADE
		);
	`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies,
		schemaTablePolicy{
			table:     "memory_sources",
			kind:      schemaTableIndependent,
			rationale: "Synthetic composite source for this regression.",
		},
		schemaTablePolicy{
			table:       "memory_facts",
			kind:        schemaTableCascadeOwned,
			sourceTable: "memory_sources",
		},
	)

	if err := validateDerivedStateSchema(ctx, database, policies); err != nil {
		t.Fatalf("validateDerivedStateSchema rejected non-null composite source: %v", err)
	}
}

func TestDerivedStateSchemaForeignKeyCyclesTerminate(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE cycle_a (
			id TEXT PRIMARY KEY,
			b_id TEXT NOT NULL REFERENCES cycle_b(id) ON DELETE CASCADE
		);
		CREATE TABLE cycle_b (
			id TEXT PRIMARY KEY,
			a_id TEXT NOT NULL REFERENCES cycle_a(id) ON DELETE CASCADE
		);
	`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies,
		schemaTablePolicy{
			table:       "cycle_a",
			kind:        schemaTableCascadeOwned,
			sourceTable: "sessions",
		},
		schemaTablePolicy{
			table:     "cycle_b",
			kind:      schemaTableIndependent,
			rationale: "Synthetic cycle for this regression.",
		},
	)

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(err.Error(), `derived table "cycle_a" has no ON DELETE CASCADE path`) {
		t.Fatalf("validateDerivedStateSchema error = %v, want finite missing-cascade rejection", err)
	}
}

func TestDerivedStateSchemaRequiresIndependentTableJustification(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	for index := range policies {
		if policies[index].table == "settings" {
			policies[index].rationale = ""
		}
	}

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(err.Error(), `independent table "settings" requires an explicit justification`) {
		t.Fatalf("validateDerivedStateSchema error = %v, want missing independent-table justification", err)
	}
}

func TestDerivedStateSchemaRejectsFTSProjectionWithoutDeleteTrigger(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, "DROP TRIGGER messages_fts_ad"); err != nil {
		t.Fatal(err)
	}

	err := validateDerivedStateSchema(ctx, database, currentSchemaTablePolicies)
	if err == nil || !strings.Contains(err.Error(), `FTS projection "messages_fts" is missing delete trigger "messages_fts_ad"`) {
		t.Fatalf("validateDerivedStateSchema error = %v, want missing FTS delete trigger", err)
	}
}

func TestDerivedStateSchemaRejectsFTSProjectionWithDisabledDeleteTrigger(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		DROP TRIGGER messages_fts_ad;
		CREATE TRIGGER messages_fts_ad AFTER DELETE ON messages WHEN 0 BEGIN
			INSERT INTO messages_fts(messages_fts, rowid, content)
			VALUES ('delete', old.rowid, old.content);
		END;
	`); err != nil {
		t.Fatal(err)
	}

	err := validateDerivedStateSchema(ctx, database, currentSchemaTablePolicies)
	if err == nil || !strings.Contains(err.Error(), `FTS projection "messages_fts" retained its probe after source deletion`) {
		t.Fatalf("validateDerivedStateSchema error = %v, want nonfunctional FTS delete trigger", err)
	}
}

func TestDerivedStateSchemaRejectsFTSProjectionWithMalformedDeleteTrigger(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		DROP TRIGGER messages_fts_ad;
		CREATE TRIGGER messages_fts_ad AFTER DELETE ON messages BEGIN
			SELECT old.rowid;
		END;
	`); err != nil {
		t.Fatal(err)
	}

	err := validateDerivedStateSchema(ctx, database, currentSchemaTablePolicies)
	if err == nil || !strings.Contains(err.Error(), `does not remove projection rows transactionally`) {
		t.Fatalf("validateDerivedStateSchema error = %v, want malformed FTS delete trigger", err)
	}
}

func TestDerivedStateSchemaRejectsFTSProjectionWithoutExternalContentSource(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		DROP TRIGGER messages_fts_ai;
		DROP TRIGGER messages_fts_ad;
		DROP TRIGGER messages_fts_au;
		DROP TABLE messages_fts;
		CREATE VIRTUAL TABLE messages_fts USING fts5(content);
	`); err != nil {
		t.Fatal(err)
	}

	err := validateDerivedStateSchema(ctx, database, currentSchemaTablePolicies)
	if err == nil || !strings.Contains(err.Error(), `must use "messages" as external content keyed by rowid`) {
		t.Fatalf("validateDerivedStateSchema error = %v, want missing FTS external-content source", err)
	}
}

func TestDerivedStateSchemaAcceptsMixedCaseFTSPolicyIdentifiers(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	for index := range policies {
		if policies[index].table == "messages_fts" {
			policies[index].table = "MESSAGES_FTS"
			policies[index].sourceTable = "MESSAGES"
			policies[index].deleteTrigger = "MESSAGES_FTS_AD"
		}
	}

	if err := validateDerivedStateSchema(ctx, database, policies); err != nil {
		t.Fatalf("validateDerivedStateSchema rejected mixed-case FTS policy identifiers: %v", err)
	}
}

func TestDerivedStateSchemaRejectsFTSProjectionOverDistinctNonASCIIIdentifier(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE "Å" (
			id INTEGER PRIMARY KEY,
			content TEXT NOT NULL
		);
		CREATE TABLE "å" (
			id INTEGER PRIMARY KEY,
			content TEXT NOT NULL
		);
		CREATE VIRTUAL TABLE unicode_fts USING fts5(
			content,
			content='å',
			content_rowid='rowid'
		);
		CREATE TRIGGER unicode_fts_ad AFTER DELETE ON "å" BEGIN
			INSERT INTO unicode_fts(unicode_fts, rowid, content)
			VALUES ('delete', old.rowid, old.content);
		END;
	`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies,
		schemaTablePolicy{
			table:     "Å",
			kind:      schemaTableIndependent,
			rationale: "Distinct uppercase non-ASCII source for this regression.",
		},
		schemaTablePolicy{
			table:     "å",
			kind:      schemaTableIndependent,
			rationale: "Distinct lowercase non-ASCII source for this regression.",
		},
		schemaTablePolicy{
			table:         "unicode_fts",
			kind:          schemaTableFTSProjection,
			sourceTable:   "Å",
			deleteTrigger: "unicode_fts_ad",
		},
	)

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(
		err.Error(),
		`FTS projection "unicode_fts" must use "Å" as external content keyed by rowid`,
	) {
		t.Fatalf("validateDerivedStateSchema error = %v, want distinct non-ASCII FTS source rejection", err)
	}
}

func TestDerivedStateSchemaRejectsUnknownPolicyKind(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	for index := range policies {
		if policies[index].table == "settings" {
			policies[index].kind = "unchecked"
		}
	}

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(err.Error(), `application table "settings" has unsupported derived-state policy kind "unchecked"`) {
		t.Fatalf("validateDerivedStateSchema error = %v, want unsupported policy kind", err)
	}
}

func TestDerivedStateSchemaRejectsDuplicatePolicy(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies, schemaTablePolicy{
		table:     "settings",
		kind:      schemaTableIndependent,
		rationale: "Duplicate policy for this regression.",
	})

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(
		err.Error(),
		`application table "settings" has duplicate derived-state policies`,
	) {
		t.Fatalf("validateDerivedStateSchema error = %v, want duplicate policy rejection", err)
	}
}

func TestDerivedStateSchemaRejectsPolicyForAbsentTable(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies, schemaTablePolicy{
		table:     "never_created",
		kind:      schemaTableIndependent,
		rationale: "Absent table policy for this regression.",
	})

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(
		err.Error(),
		`derived-state policy names absent application table "never_created"`,
	) {
		t.Fatalf("validateDerivedStateSchema error = %v, want absent table policy rejection", err)
	}
}

func TestDerivedStateSchemaRejectsFTSProjectionThatIsNotVirtual(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE memory_fts (
			id TEXT PRIMARY KEY,
			content TEXT NOT NULL
		)`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies, schemaTablePolicy{
		table:         "memory_fts",
		kind:          schemaTableFTSProjection,
		sourceTable:   "messages",
		deleteTrigger: "memory_fts_ad",
	})

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(
		err.Error(),
		`FTS projection "memory_fts" is not a virtual table`,
	) {
		t.Fatalf("validateDerivedStateSchema error = %v, want non-virtual FTS rejection", err)
	}
}

func TestDerivedStateSchemaRejectsFTSProjectionWithoutBehavioralDeleteCheck(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE memory_sources (
			id INTEGER PRIMARY KEY,
			content TEXT NOT NULL
		);
		CREATE VIRTUAL TABLE memory_fts USING fts5(
			content,
			content='memory_sources',
			content_rowid='rowid'
		);
		CREATE TRIGGER memory_fts_ad AFTER DELETE ON memory_sources BEGIN
			INSERT INTO memory_fts(memory_fts, rowid, content)
			VALUES ('delete', old.rowid, old.content);
		END;
	`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies, schemaTablePolicy{
		table:     "memory_sources",
		kind:      schemaTableIndependent,
		rationale: "Synthetic FTS source for this regression.",
	})
	policies = append(policies, schemaTablePolicy{
		table:         "memory_fts",
		kind:          schemaTableFTSProjection,
		sourceTable:   "memory_sources",
		deleteTrigger: "memory_fts_ad",
	})

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(
		err.Error(),
		`FTS projection "memory_fts" has no behavioral delete check`,
	) {
		t.Fatalf("validateDerivedStateSchema error = %v, want missing behavioral check rejection", err)
	}
}

func TestDerivedStateSchemaRejectsMissingDeclaredSource(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE memory_facts (
			id TEXT PRIMARY KEY,
			source_id TEXT NOT NULL REFERENCES missing_sources(id) ON DELETE CASCADE,
			content TEXT NOT NULL
		)`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies, schemaTablePolicy{
		table:       "memory_facts",
		kind:        schemaTableCascadeOwned,
		sourceTable: "missing_sources",
	})

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(err.Error(), `declares absent source table "missing_sources"`) {
		t.Fatalf("validateDerivedStateSchema error = %v, want absent source", err)
	}
}

func TestDerivedStateSchemaRejectsSelfAsDeclaredSource(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE memory_facts (
			id TEXT PRIMARY KEY,
			parent_id TEXT NOT NULL REFERENCES memory_facts(id) ON DELETE CASCADE,
			content TEXT NOT NULL
		)`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies, schemaTablePolicy{
		table:       "memory_facts",
		kind:        schemaTableCascadeOwned,
		sourceTable: "memory_facts",
	})

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(err.Error(), `cannot declare itself as its source`) {
		t.Fatalf("validateDerivedStateSchema error = %v, want self-source rejection", err)
	}
}

func TestDerivedStateSchemaRejectsNullableSourceCascade(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE memory_facts (
			id TEXT PRIMARY KEY,
			source_message_id TEXT REFERENCES messages(id) ON DELETE CASCADE,
			content TEXT NOT NULL
		)`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies, schemaTablePolicy{
		table:       "memory_facts",
		kind:        schemaTableCascadeOwned,
		sourceTable: "messages",
	})

	err := validateDerivedStateSchema(ctx, database, policies)
	if err == nil || !strings.Contains(err.Error(), "no ON DELETE CASCADE path with non-null source columns") {
		t.Fatalf("validateDerivedStateSchema error = %v, want nullable source rejection", err)
	}
}

func TestDerivedStateSchemaAcceptsImplicitPrimaryKeyReference(t *testing.T) {
	ctx := context.Background()
	database := openMigratedInvariantDB(t, ctx)
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE memory_facts (
			id TEXT PRIMARY KEY,
			source_message_id TEXT NOT NULL REFERENCES messages ON DELETE CASCADE,
			content TEXT NOT NULL
		)`); err != nil {
		t.Fatal(err)
	}
	policies := append([]schemaTablePolicy(nil), currentSchemaTablePolicies...)
	policies = append(policies, schemaTablePolicy{
		table:       "memory_facts",
		kind:        schemaTableCascadeOwned,
		sourceTable: "messages",
	})

	if err := validateDerivedStateSchema(ctx, database, policies); err != nil {
		t.Fatalf("validateDerivedStateSchema rejected implicit primary-key reference: %v", err)
	}
}

func openMigratedInvariantDB(t *testing.T, ctx context.Context) *DB {
	t.Helper()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	return database
}

func validateDerivedStateSchema(ctx context.Context, database *DB, policies []schemaTablePolicy) error {
	policyByTable := make(map[string]schemaTablePolicy, len(policies))
	for _, policy := range policies {
		tableName := canonicalSQLiteIdentifier(policy.table)
		if _, exists := policyByTable[tableName]; exists {
			return fmt.Errorf("application table %q has duplicate derived-state policies", policy.table)
		}
		policyByTable[tableName] = policy
	}

	tableTypes, err := applicationSchemaTableTypes(ctx, database)
	if err != nil {
		return err
	}
	tableNames := make([]string, 0, len(tableTypes))
	for tableName := range tableTypes {
		tableNames = append(tableNames, tableName)
	}
	sort.Strings(tableNames)
	for _, tableName := range tableNames {
		if _, classified := policyByTable[tableName]; !classified {
			return fmt.Errorf("application table %q has no derived-state policy", tableName)
		}
	}
	for _, policy := range policies {
		if _, exists := tableTypes[canonicalSQLiteIdentifier(policy.table)]; !exists &&
			policy.presence != schemaTableOptional {
			return fmt.Errorf("derived-state policy names absent application table %q", policy.table)
		}
	}

	for _, policy := range policies {
		if policy.sourceTable == "" {
			continue
		}
		sourceTable := canonicalSQLiteIdentifier(policy.sourceTable)
		sourcePolicy, sourceClassified := policyByTable[sourceTable]
		_, sourceApproved := approvedScrubbedExceptionTables[sourceTable]
		if sourceApproved ||
			(sourceClassified && sourcePolicy.kind == schemaTableScrubbedException) {
			return fmt.Errorf(
				"derived table %q cannot use scrubbed exception %q as its provenance source",
				policy.table,
				policy.sourceTable,
			)
		}
	}
	for table := range approvedScrubbedExceptionTables {
		policy, classified := policyByTable[canonicalSQLiteIdentifier(table)]
		if !classified || policy.kind != schemaTableScrubbedException {
			return fmt.Errorf(
				"approved scrubbed exception %q must use the scrubbed_exception policy",
				table,
			)
		}
	}
	scrubbedExceptionTables := make(map[string]struct{}, len(approvedScrubbedExceptionTables))
	for table := range approvedScrubbedExceptionTables {
		scrubbedExceptionTables[canonicalSQLiteIdentifier(table)] = struct{}{}
	}
	for _, policy := range policies {
		if policy.kind == schemaTableScrubbedException {
			scrubbedExceptionTables[canonicalSQLiteIdentifier(policy.table)] = struct{}{}
		}
	}
	for _, policy := range policies {
		tableName := canonicalSQLiteIdentifier(policy.table)
		if _, exists := tableTypes[tableName]; !exists {
			continue
		}
		if _, scrubbed := scrubbedExceptionTables[tableName]; scrubbed {
			continue
		}
		scrubbedAncestor, err := findForeignKeyAncestor(
			ctx,
			database,
			policy.table,
			scrubbedExceptionTables,
			nil,
		)
		if err != nil {
			return err
		}
		if scrubbedAncestor != "" {
			return fmt.Errorf(
				"table %q has a foreign-key path to scrubbed exception %q",
				policy.table,
				scrubbedAncestor,
			)
		}
	}

	for _, policy := range policies {
		switch policy.kind {
		case schemaTableIndependent:
			if strings.TrimSpace(policy.rationale) == "" {
				return fmt.Errorf(
					"independent table %q requires an explicit justification",
					policy.table,
				)
			}
		case schemaTableCascadeOwned:
			sourceTable := canonicalSQLiteIdentifier(policy.sourceTable)
			if sourceTable == canonicalSQLiteIdentifier(policy.table) {
				return fmt.Errorf(
					"derived table %q cannot declare itself as its source",
					policy.table,
				)
			}
			if _, exists := tableTypes[sourceTable]; !exists {
				return fmt.Errorf(
					"derived table %q declares absent source table %q",
					policy.table,
					policy.sourceTable,
				)
			}
			hasCascadePath, err := tableHasCascadePath(ctx, database, policy.table, sourceTable, nil)
			if err != nil {
				return err
			}
			if !hasCascadePath {
				return fmt.Errorf(
					"derived table %q has no ON DELETE CASCADE path with non-null source columns to declared source %q",
					policy.table,
					policy.sourceTable,
				)
			}
		case schemaTableFTSProjection:
			if tableTypes[canonicalSQLiteIdentifier(policy.table)] != "virtual" {
				return fmt.Errorf("FTS projection %q is not a virtual table", policy.table)
			}
			if err := validateExternalContentFTSProjection(ctx, database, policy); err != nil {
				return err
			}
		case schemaTableScrubbedException:
			if strings.TrimSpace(policy.rationale) == "" {
				return fmt.Errorf(
					"scrubbed exception %q requires an explicit justification",
					policy.table,
				)
			}
			if _, approved := approvedScrubbedExceptionTables[canonicalSQLiteIdentifier(policy.table)]; !approved {
				return fmt.Errorf("scrubbed exception %q is not approved", policy.table)
			}
		default:
			return fmt.Errorf(
				"application table %q has unsupported derived-state policy kind %q",
				policy.table,
				policy.kind,
			)
		}
	}
	return nil
}

func validateExternalContentFTSProjection(
	ctx context.Context,
	database *DB,
	policy schemaTablePolicy,
) error {
	var tableSQL string
	if err := database.QueryRowContext(
		ctx,
		`SELECT sql FROM sqlite_schema WHERE type = 'table' AND name = ? COLLATE NOCASE`,
		policy.table,
	).Scan(&tableSQL); err != nil {
		return fmt.Errorf("inspect FTS projection %q: %w", policy.table, err)
	}
	compactTableSQL := normalizeSQLiteSQLForComparison(tableSQL)
	expectedContent := "content='" + canonicalSQLiteIdentifier(policy.sourceTable) + "'"
	if !strings.Contains(compactTableSQL, expectedContent) ||
		!strings.Contains(compactTableSQL, "content_rowid='rowid'") {
		return fmt.Errorf(
			"FTS projection %q must use %q as external content keyed by rowid",
			policy.table,
			policy.sourceTable,
		)
	}

	var triggerSQL string
	if err := database.QueryRowContext(
		ctx,
		`SELECT sql FROM sqlite_schema WHERE type = 'trigger' AND name = ? COLLATE NOCASE`,
		policy.deleteTrigger,
	).Scan(&triggerSQL); err != nil {
		return fmt.Errorf(
			"FTS projection %q is missing delete trigger %q: %w",
			policy.table,
			policy.deleteTrigger,
			err,
		)
	}
	compactTriggerSQL := normalizeSQLiteSQLForComparison(triggerSQL)
	expectedDeleteTarget := "afterdeleteon" + canonicalSQLiteIdentifier(policy.sourceTable)
	expectedDeleteCommand := "insertinto" + canonicalSQLiteIdentifier(policy.table) +
		"(" + canonicalSQLiteIdentifier(policy.table) + ",rowid,content)" +
		"values('delete',old.rowid,old.content)"
	if !strings.Contains(compactTriggerSQL, expectedDeleteTarget) ||
		!strings.Contains(compactTriggerSQL, expectedDeleteCommand) {
		return fmt.Errorf(
			"FTS projection %q delete trigger %q does not remove projection rows transactionally",
			policy.table,
			policy.deleteTrigger,
		)
	}
	checkDeleteBehavior, exists := ftsProjectionDeleteChecks[canonicalSQLiteIdentifier(policy.table)]
	if !exists {
		return fmt.Errorf("FTS projection %q has no behavioral delete check", policy.table)
	}
	return checkDeleteBehavior(ctx, database)
}

func validateMessagesFTSDeleteBehavior(ctx context.Context, database *DB) error {
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin messages_fts delete probe: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	const (
		sessionID = "__schema_invariant_fts_session__"
		messageID = "__schema_invariant_fts_message__"
		token     = "schemainvariantftsprobe"
	)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES (?, 'schema invariant probe', 'active', datetime('now'), datetime('now'))`,
		sessionID,
	); err != nil {
		return fmt.Errorf("insert messages_fts probe session: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES (?, ?, 'user', ?, 'text', 1, datetime('now'))`,
		messageID,
		sessionID,
		token,
	); err != nil {
		return fmt.Errorf("insert messages_fts probe message: %w", err)
	}
	var indexed int
	if err := tx.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM messages_fts WHERE messages_fts MATCH ?`,
		token,
	).Scan(&indexed); err != nil {
		return fmt.Errorf("query inserted messages_fts probe: %w", err)
	}
	if indexed != 1 {
		return fmt.Errorf("FTS projection %q did not index its probe", "messages_fts")
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM messages WHERE id = ?`, messageID); err != nil {
		return fmt.Errorf("delete messages_fts probe source: %w", err)
	}
	if err := tx.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM messages_fts WHERE messages_fts MATCH ?`,
		token,
	).Scan(&indexed); err != nil {
		return fmt.Errorf("query deleted messages_fts probe: %w", err)
	}
	if indexed != 0 {
		return fmt.Errorf("FTS projection %q retained its probe after source deletion", "messages_fts")
	}
	return nil
}

// Hand-written rather than generated from the messages probe: the point of a
// behavioral check is that it exercises this projection's own triggers against
// this projection's own source table, transactionally, and is rolled back so
// the probe never becomes durable memory content.
func validateMemoryNotesFTSDeleteBehavior(ctx context.Context, database *DB) error {
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin memory_notes_fts delete probe: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	const (
		noteID = "__schema_invariant_memory_fts_note__"
		token  = "schemainvariantmemoryftsprobe"
	)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO memory_notes (id, path, content, content_hash, status, created_at, updated_at)
		VALUES (?, ?, ?, 'schema-invariant-probe', 'managed', datetime('now'), datetime('now'))`,
		noteID,
		"__schema_invariant__/probe.md",
		token,
	); err != nil {
		return fmt.Errorf("insert memory_notes_fts probe note: %w", err)
	}
	var indexed int
	if err := tx.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM memory_notes_fts WHERE memory_notes_fts MATCH ?`,
		token,
	).Scan(&indexed); err != nil {
		return fmt.Errorf("query inserted memory_notes_fts probe: %w", err)
	}
	if indexed != 1 {
		return fmt.Errorf("FTS projection %q did not index its probe", "memory_notes_fts")
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM memory_notes WHERE id = ?`, noteID); err != nil {
		return fmt.Errorf("delete memory_notes_fts probe source: %w", err)
	}
	if err := tx.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM memory_notes_fts WHERE memory_notes_fts MATCH ?`,
		token,
	).Scan(&indexed); err != nil {
		return fmt.Errorf("query deleted memory_notes_fts probe: %w", err)
	}
	if indexed != 0 {
		return fmt.Errorf("FTS projection %q retained its probe after source deletion", "memory_notes_fts")
	}
	return nil
}

func validateToolEvidenceFTSDeleteBehavior(ctx context.Context, database *DB) error {
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tool_evidence_fts delete probe: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	const (
		sessionID  = "__schema_invariant_tool_ev_session__"
		messageID  = "__schema_invariant_tool_ev_msg__"
		runID      = "__schema_invariant_tool_ev_run__"
		evidenceID = "__schema_invariant_tool_ev_row__"
		token      = "schemainvarianttoolevidenceftsprobe"
	)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, created_at, updated_at)
		VALUES (?, 'schema invariant tool evidence probe', 'active', datetime('now'), datetime('now'))`,
		sessionID,
	); err != nil {
		return fmt.Errorf("insert tool_evidence_fts probe session: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES (?, ?, 'user', 'probe', 'text', 1, datetime('now'))`,
		messageID, sessionID,
	); err != nil {
		return fmt.Errorf("insert tool_evidence_fts probe message: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO agent_runs (
			id, session_id, trace_id, agent_id, user_message_id, status,
			model_provider, model_name, state_version, state_updated_at, outcome_reason,
			assistant_content_sha256, created_at
		) VALUES (
			?, ?, 'trace_probe', 'general_assistant', ?, 'completed',
			'ollama', 'qwen2.5:7b', 1, '2026-01-01T00:00:00.000000000Z', 'none',
			'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855', '2026-01-01T00:00:00.000000000Z'
		)`,
		runID, sessionID, messageID,
	); err != nil {
		return fmt.Errorf("insert tool_evidence_fts probe run: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO tool_evidence (
			id, session_id, run_id, tool_call_id, server_name, tool_name,
			source_label, trust_class, content, content_hash, created_at
		) VALUES (
			?, ?, ?, 'tc_probe', 'web', 'web.fetch',
			'https://example.test/probe', 'external_tool_evidence', ?, 'sha256:probe', datetime('now')
		)`,
		evidenceID, sessionID, runID, token,
	); err != nil {
		return fmt.Errorf("insert tool_evidence_fts probe row: %w", err)
	}
	var indexed int
	if err := tx.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM tool_evidence_fts WHERE tool_evidence_fts MATCH ?`,
		token,
	).Scan(&indexed); err != nil {
		return fmt.Errorf("query inserted tool_evidence_fts probe: %w", err)
	}
	if indexed != 1 {
		return fmt.Errorf("FTS projection %q did not index its probe", "tool_evidence_fts")
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, sessionID); err != nil {
		return fmt.Errorf("delete tool_evidence_fts probe session: %w", err)
	}
	if err := tx.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM tool_evidence_fts WHERE tool_evidence_fts MATCH ?`,
		token,
	).Scan(&indexed); err != nil {
		return fmt.Errorf("query deleted tool_evidence_fts probe: %w", err)
	}
	if indexed != 0 {
		return fmt.Errorf("FTS projection %q retained its probe after session cascade deletion", "tool_evidence_fts")
	}
	return nil
}

func normalizeSQLiteSQLForComparison(sqlText string) string {
	return canonicalSQLiteIdentifier(strings.Join(strings.Fields(sqlText), ""))
}

func canonicalSQLiteIdentifier(identifier string) string {
	canonical := []byte(identifier)
	for index, value := range canonical {
		if value >= 'A' && value <= 'Z' {
			canonical[index] = value + ('a' - 'A')
		}
	}
	return string(canonical)
}

func applicationSchemaTableTypes(ctx context.Context, database *DB) (map[string]string, error) {
	rows, err := database.QueryContext(ctx, "PRAGMA table_list")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	tableTypes := make(map[string]string)
	for rows.Next() {
		var schemaName, tableName, tableType string
		var columnCount, withoutRowID, strict int
		if err := rows.Scan(
			&schemaName,
			&tableName,
			&tableType,
			&columnCount,
			&withoutRowID,
			&strict,
		); err != nil {
			return nil, err
		}
		if schemaName != "main" ||
			strings.HasPrefix(tableName, "sqlite_") ||
			(tableType != "table" && tableType != "virtual") {
			continue
		}
		tableTypes[canonicalSQLiteIdentifier(tableName)] = tableType
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tableTypes, nil
}

func findForeignKeyAncestor(
	ctx context.Context,
	database *DB,
	table string,
	candidates map[string]struct{},
	visited map[string]bool,
) (string, error) {
	table = canonicalSQLiteIdentifier(table)
	if visited == nil {
		visited = make(map[string]bool)
	}
	if visited[table] {
		return "", nil
	}
	visited[table] = true

	parentTables, err := foreignKeyParentTables(ctx, database, table)
	if err != nil {
		return "", err
	}
	for _, parentTable := range parentTables {
		if _, candidate := candidates[parentTable]; candidate {
			return parentTable, nil
		}
		ancestor, err := findForeignKeyAncestor(ctx, database, parentTable, candidates, visited)
		if err != nil {
			return "", err
		}
		if ancestor != "" {
			return ancestor, nil
		}
	}
	return "", nil
}

func foreignKeyParentTables(ctx context.Context, database *DB, table string) ([]string, error) {
	rows, err := database.QueryContext(ctx, "PRAGMA foreign_key_list("+quoteSQLiteIdentifier(table)+")")
	if err != nil {
		return nil, fmt.Errorf("inspect foreign keys for %q: %w", table, err)
	}
	defer func() { _ = rows.Close() }()

	parentSet := make(map[string]struct{})
	for rows.Next() {
		var id, sequence int
		var referencedTable, fromColumn, onUpdate, onDelete, match string
		var toColumn sql.NullString
		if err := rows.Scan(
			&id,
			&sequence,
			&referencedTable,
			&fromColumn,
			&toColumn,
			&onUpdate,
			&onDelete,
			&match,
		); err != nil {
			return nil, fmt.Errorf("scan foreign key for %q: %w", table, err)
		}
		parentSet[canonicalSQLiteIdentifier(referencedTable)] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate foreign keys for %q: %w", table, err)
	}
	parentTables := make([]string, 0, len(parentSet))
	for parentTable := range parentSet {
		parentTables = append(parentTables, parentTable)
	}
	sort.Strings(parentTables)
	return parentTables, nil
}

func tableHasCascadePath(
	ctx context.Context,
	database *DB,
	table string,
	sourceTable string,
	visited map[string]bool,
) (bool, error) {
	table = canonicalSQLiteIdentifier(table)
	sourceTable = canonicalSQLiteIdentifier(sourceTable)
	if visited == nil {
		visited = make(map[string]bool)
	}
	if visited[table] {
		return false, nil
	}
	visited[table] = true

	cascadeParents, err := cascadeDeleteParentTables(ctx, database, table)
	if err != nil {
		return false, err
	}
	for _, referencedTable := range cascadeParents {
		if referencedTable == sourceTable {
			return true, nil
		}
		hasCascadePath, err := tableHasCascadePath(
			ctx,
			database,
			referencedTable,
			sourceTable,
			visited,
		)
		if err != nil {
			return false, err
		}
		if hasCascadePath {
			return true, nil
		}
	}
	return false, nil
}

func cascadeDeleteParentTables(ctx context.Context, database *DB, table string) ([]string, error) {
	nonNullColumns, err := explicitlyNonNullTableColumns(ctx, database, table)
	if err != nil {
		return nil, err
	}
	rows, err := database.QueryContext(ctx, "PRAGMA foreign_key_list("+quoteSQLiteIdentifier(table)+")")
	if err != nil {
		return nil, fmt.Errorf("inspect foreign keys for %q: %w", table, err)
	}
	defer func() { _ = rows.Close() }()

	type cascadeForeignKey struct {
		parent                  string
		allSourceColumnsNonNull bool
	}
	cascadeForeignKeys := make(map[int]*cascadeForeignKey)
	for rows.Next() {
		var id, sequence int
		var referencedTable, fromColumn, onUpdate, onDelete, match string
		var toColumn sql.NullString
		if err := rows.Scan(
			&id,
			&sequence,
			&referencedTable,
			&fromColumn,
			&toColumn,
			&onUpdate,
			&onDelete,
			&match,
		); err != nil {
			return nil, fmt.Errorf("scan foreign key for %q: %w", table, err)
		}
		if strings.EqualFold(onDelete, "CASCADE") {
			foreignKey, exists := cascadeForeignKeys[id]
			if !exists {
				foreignKey = &cascadeForeignKey{
					parent:                  canonicalSQLiteIdentifier(referencedTable),
					allSourceColumnsNonNull: true,
				}
				cascadeForeignKeys[id] = foreignKey
			}
			foreignKey.allSourceColumnsNonNull =
				foreignKey.allSourceColumnsNonNull && nonNullColumns[fromColumn]
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate foreign keys for %q: %w", table, err)
	}
	var cascadeParents []string
	for _, foreignKey := range cascadeForeignKeys {
		if foreignKey.allSourceColumnsNonNull {
			cascadeParents = append(cascadeParents, foreignKey.parent)
		}
	}
	sort.Strings(cascadeParents)
	return cascadeParents, nil
}

func explicitlyNonNullTableColumns(
	ctx context.Context,
	database *DB,
	table string,
) (map[string]bool, error) {
	rows, err := database.QueryContext(ctx, "PRAGMA table_info("+quoteSQLiteIdentifier(table)+")")
	if err != nil {
		return nil, fmt.Errorf("inspect columns for %q: %w", table, err)
	}
	defer func() { _ = rows.Close() }()

	nonNullColumns := make(map[string]bool)
	for rows.Next() {
		var columnID, notNull, primaryKey int
		var columnName, columnType string
		var defaultValue sql.NullString
		if err := rows.Scan(
			&columnID,
			&columnName,
			&columnType,
			&notNull,
			&defaultValue,
			&primaryKey,
		); err != nil {
			return nil, fmt.Errorf("scan column for %q: %w", table, err)
		}
		nonNullColumns[columnName] = notNull == 1
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate columns for %q: %w", table, err)
	}
	return nonNullColumns, nil
}

func quoteSQLiteIdentifier(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}
