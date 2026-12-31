package export

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
)

func openMigratedExportDB(t *testing.T) *db.DB {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "turing.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(context.Background(), database); err != nil {
		t.Fatal(err)
	}
	return database
}

// TestExportStrictDenylistAndAllowlistRoundTrip seeds every secret-bearing,
// credential, OAuth, sealed-header, device-secret, approval, audit, delegation,
// and symlink surface with distinct canaries, then verifies:
//   - ZERO canaries and ZERO forbidden JSON keys appear anywhere in the export;
//   - Every active chat session, user/assistant message, persona.md, profile.md,
//     and beliefs/*.md note round-trips byte-for-byte.
func TestExportStrictDenylistAndAllowlistRoundTrip(t *testing.T) {
	ctx := context.Background()
	database := openMigratedExportDB(t)

	// Set sensitive environment canaries to confirm nothing reads env secrets.
	t.Setenv("TURING_CLIENT_API_KEY", "CANARY_ENV_CLIENT_API_KEY_991")
	t.Setenv("OPENAI_API_KEY", "CANARY_ENV_OPENAI_KEY_992")
	t.Setenv("TURING_INTEGRATION_KEY", "CANARY_ENV_INTEGRATION_KEY_993")

	// Seed active chat session + user/assistant messages + disallowed system/tool/delegation rows.
	const (
		userPrompt    = "Hello Turing! Keep <markdown> & UTF-8 日本語 intact.\nLine 2."
		assistantBody = "Sure! Here is your answer with ```go\nfmt.Println(\"ok\")\n```."
	)
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, kind, deletion_state, created_at, updated_at) VALUES
			('sess_chat_1', 'Project Notes', 'active', 'chat', 'active', '2026-12-01T10:00:00Z', '2026-12-01T10:05:00Z'),
			('sess_archived', 'Old Chat', 'archived', 'chat', 'active', '2026-12-02T10:00:00Z', '2026-12-02T10:05:00Z'),
			('sess_deleting', 'CANARY_DELETING_SESSION_TITLE', 'active', 'chat', 'deleting', '2026-12-03T10:00:00Z', '2026-12-03T10:05:00Z'),
			('sess_delegation', 'CANARY_DELEGATION_SESSION_TITLE', 'active', 'delegation', 'active', '2026-12-04T10:00:00Z', '2026-12-04T10:05:00Z');

		INSERT INTO messages (id, session_id, run_id, role, content, content_type, sequence, created_at) VALUES
			('msg_u1', 'sess_chat_1', NULL, 'user', ?, 'text', 1, '2026-12-01T10:00:01Z'),
			('msg_a1', 'sess_chat_1', 'run_CANARY_RUN_ID_101', 'assistant', ?, 'text', 2, '2026-12-01T10:00:02Z'),
			('msg_sys', 'sess_chat_1', 'run_CANARY_RUN_ID_101', 'system', 'CANARY_SYSTEM_DELEGATION_JOIN', 'delegation_results', 3, '2026-12-01T10:00:03Z'),
			('msg_tool', 'sess_chat_1', 'run_CANARY_RUN_ID_101', 'tool', 'CANARY_TOOL_RAW_OUTPUT', 'text', 4, '2026-12-01T10:00:04Z'),
			('msg_watch', 'sess_chat_1', NULL, 'user', 'CANARY_WATCH_EVENT_BODY', 'watch_event', 5, '2026-12-01T10:00:05Z'),
			('msg_del', 'sess_deleting', NULL, 'user', 'CANARY_DELETING_MESSAGE', 'text', 1, '2026-12-03T10:00:01Z'),
			('msg_child', 'sess_delegation', NULL, 'user', 'CANARY_DELEGATION_BRIEF_TEXT', 'delegation_brief', 1, '2026-12-04T10:00:01Z');

		INSERT INTO agent_runs (id, session_id, user_message_id, assistant_message_id, agent_id, trace_id, status, model_provider, model_name, created_at, state_version, state_updated_at, outcome_reason, assistant_content_sha256)
		VALUES ('run_CANARY_RUN_ID_101', 'sess_chat_1', 'msg_u1', 'msg_a1', 'general', 'trace_CANARY_TRACE_102', 'completed', 'ollama', 'qwen2.5:7b', '2026-12-01T10:00:01Z', 1, '2026-12-01T10:00:01.000000000Z', 'none', '0000000000000000000000000000000000000000000000000000000000000000');

		INSERT INTO jobs (id, run_id, agent_id, status, payload_json, created_at)
		VALUES ('job_1', 'run_CANARY_RUN_ID_101', 'general', 'completed', '{"secret":"CANARY_JOB_PAYLOAD_SECRET"}', '2026-12-01T10:00:01Z');

		INSERT INTO events (id, session_id, run_id, trace_id, sequence, type, payload_json, created_at)
		VALUES ('evt_1', 'sess_chat_1', 'run_CANARY_RUN_ID_101', 'trace_CANARY_TRACE_102', 1, 'approval.requested', '{"approval_id":"appr_CANARY_APPROVAL_ID_201"}', '2026-12-01T10:00:01Z');

		INSERT INTO tool_calls (id, run_id, agent_id, server_name, tool_name, args_json, args_hash, status, approval_id, created_at)
		VALUES ('tc_1', 'run_CANARY_RUN_ID_101', 'general', 'files', 'files.write', '{"api_key":"CANARY_TOOL_ARG_KEY"}', 'hash1', 'completed', 'appr_CANARY_APPROVAL_ID_201', '2026-12-01T10:00:01Z');

		INSERT INTO approvals (id, run_id, tool_call_id, agent_id, tool_name, args_json, args_hash, status, approval_jti, approval_token, expires_at, created_at)
		VALUES ('appr_CANARY_APPROVAL_ID_201', 'run_CANARY_RUN_ID_101', 'tc_1', 'general', 'files.write', '{"secret":"CANARY_APPROVAL_ARGS"}', 'hash1', 'consumed', 'jti_CANARY_JTI_202', 'eyJ_CANARY_APPROVAL_JWT_203', '2026-12-01T10:05:00Z', '2026-12-01T10:00:01Z');

		INSERT INTO audit_logs (id, correlation_id, actor_type, actor_id, action, target, payload_json, created_at)
		VALUES ('aud_1', 'corr_1', 'system', 'orch', 'auth.ok', 'client', '{"note":"CANARY_AUDIT_PAYLOAD"}', '2026-12-01T10:00:01Z');

		INSERT INTO settings (key, value_json, updated_at)
		VALUES ('secret_setting', '{"token":"CANARY_SETTINGS_SECRET"}', '2026-12-01T10:00:01Z');

		INSERT INTO integration_connections (id, provider, display_name, status, credential_ciphertext, credential_hint, granted_scopes_json, consent_granted_at, connected_at, created_at, updated_at)
		VALUES ('int_1', 'github', 'CANARY_GH_DISPLAY', 'connected', X'43414E4152595F47485F544F4B454E', 'ghp_CANARY_HINT', '["repo"]', '2026-12-01T10:00:01Z', '2026-12-01T10:00:01Z', '2026-12-01T10:00:01Z', '2026-12-01T10:00:01Z');

		INSERT INTO mcp_servers (id, name, transport, url, tier, enabled, sealed_token, created_at)
		VALUES ('mcp_1', 'extsrv', 'http', 'https://mcp.example.com', 'remote_url', 1, X'43414E4152595F4D43505F424541524552', '2026-12-01T10:00:01Z');

		INSERT INTO mcp_server_headers (mcp_server_id, header_name, sealed_value)
		VALUES ('mcp_1', 'X-Api-Key', X'43414E4152595F5345414C45445F484541444552');

		INSERT INTO mcp_server_oauth (mcp_server_id, grant_type, token_url, client_id, sealed_client_secret, sealed_refresh_token, sealed_access_token, updated_at)
		VALUES ('mcp_1', 'refresh_token', 'https://auth.example.com/token', 'CANARY_OAUTH_CLIENT_ID', X'43414E4152595F4F415554485F534543524554', X'43414E4152595F4F415554485F52454652455348', X'43414E4152595F4F415554485F414343455353', '2026-12-01T10:00:01Z');

		INSERT INTO devices (id, display_name, public_key, public_key_fingerprint, scopes_json, status, created_at)
		VALUES ('dev_1', 'CANARY_DEVICE_NAME', zeroblob(32), 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '["chat"]', 'active', '2026-12-01T10:00:01Z');

		INSERT INTO device_tokens (id, device_id, token_hash, created_at, expires_at)
		VALUES ('dt_1', 'dev_1', 'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb', '2026-12-01T10:00:01Z', '2027-01-01T00:00:00Z');

		INSERT INTO inbound_mcp_clients (id, name, token_hash, token_hint, scopes_json, status, created_at, updated_at)
		VALUES ('imc_1', 'CANARY_INBOUND_CLIENT', 'cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc', 'CANARY_INBOUND_HINT', '["memory:read"]', 'active', '2026-12-01T10:00:01Z', '2026-12-01T10:00:01Z');

		INSERT INTO outbound_webhooks (id, name, display_name, endpoint, endpoint_host, auth_mode, credential_ciphertext, credential_hint, status, granted_scopes_json, consent_granted_at, created_at, updated_at)
		VALUES ('wh_1', 'hook1', 'CANARY_WEBHOOK_NAME', 'https://hooks.example.com/x', 'hooks.example.com', 'bearer', X'43414E4152595F574542484F4F4B5F534543524554', 'wh_CANARY', 'active', '["trigger"]', '2026-12-01T10:00:01Z', '2026-12-01T10:00:01Z', '2026-12-01T10:00:01Z');

		INSERT INTO a2a_peers (id, name, display_name, base_url, interface_url, endpoint_host, auth_scheme, credential_ciphertext, credential_hint, created_at, updated_at)
		VALUES ('peer_1', 'peer1', 'CANARY_A2A_PEER', 'https://peer.example.com', 'https://peer.example.com/a2a', 'peer.example.com', 'bearer', X'43414E4152595F4132415F534543524554', 'a2a_CANARY', '2026-12-01T10:00:01Z', '2026-12-01T10:00:01Z');
	`, userPrompt, assistantBody); err != nil {
		t.Fatal(err)
	}

	// Build a memory vault with persona, profile, beliefs, an unreviewed inbox note,
	// a hidden .env file, and a symlink pointing outside the vault to a secret file.
	rootDir := t.TempDir()
	outsideSecret := filepath.Join(rootDir, "host.env")
	if err := os.WriteFile(outsideSecret, []byte("CANARY_OUTSIDE_SYMLINK_SECRET=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	vaultDir := filepath.Join(rootDir, "memory")
	if err := os.MkdirAll(filepath.Join(vaultDir, "beliefs", "work"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(vaultDir, "inbox"), 0o700); err != nil {
		t.Fatal(err)
	}

	// Make persona.md > 4096 bytes to verify export preserves full content without prompt-budget truncation!
	personaBody := "# Turing Persona\n" + strings.Repeat("Be direct, accurate, and local-first. ", 150) + "\nEND_OF_LONG_PERSONA"
	profileBody := "# Owner Profile\nPrefers Go and Flutter.\n"
	beliefBody := "---\nid: mem_pref_1\ntitle: Coding Preferences\nkind: belief\nsensitivity: local_only\n---\n\nAlways verify before shipping.\n"
	inboxBody := "---\nid: mem_inbox_1\ntitle: Unreviewed\nkind: belief\n---\n\nCANARY_UNREVIEWED_INBOX_CLAIM\n"

	if err := os.WriteFile(filepath.Join(vaultDir, "persona.md"), []byte(personaBody), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vaultDir, "profile.md"), []byte(profileBody), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vaultDir, "beliefs", "work", "prefs.md"), []byte(beliefBody), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vaultDir, "inbox", "draft.md"), []byte(inboxBody), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vaultDir, "beliefs", ".env"), []byte("CANARY_HIDDEN_DOT_ENV=secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideSecret, filepath.Join(vaultDir, "beliefs", "evil-link.md")); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	summary, err := Stream(ctx, &buf, StreamOptions{
		Database:        database,
		MemoryRoot:      vaultDir,
		IncludeSessions: true,
		IncludeMemory:   true,
	})
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}
	rawExport := buf.String()

	// Strict denylist check: NONE of the seeded secrets, tokens, approval IDs,
	// hidden sessions, inbox drafts, or symlinked secrets may appear anywhere.
	denylist := []string{
		"CANARY_",
		"appr_CANARY_APPROVAL_ID_201",
		"jti_CANARY_JTI_202",
		"eyJ_CANARY_APPROVAL_JWT_203",
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
		"ghp_CANARY_HINT",
		"wh_CANARY",
		"a2a_CANARY",
		"\"approval_id\"",
		"\"approval_jti\"",
		"\"approval_token\"",
		"\"token_hash\"",
		"\"sealed_value\"",
		"\"credential_ciphertext\"",
		"\"secret_ciphertext\"",
		"\"sealed_client_secret\"",
		"\"sealed_refresh_token\"",
		"\"sealed_access_token\"",
		"\"run_id\"",
		"\"trace_id\"",
		"evil-link.md",
	}
	for _, forbidden := range denylist {
		if strings.Contains(rawExport, forbidden) {
			t.Errorf("export leaked forbidden value/key %q", forbidden)
		}
	}

	// Verify round-trip parsing, counts, SHA-256 footer, and exact content equality.
	var (
		gotSessions []SessionRecord
		gotMessages []MessageRecord
		gotMemory   = make(map[string]MemoryFileRecord)
	)
	parsed, err := ReadStream(bytes.NewReader(buf.Bytes()), Handlers{
		OnSession: func(r SessionRecord) error { gotSessions = append(gotSessions, r); return nil },
		OnMessage: func(r MessageRecord) error { gotMessages = append(gotMessages, r); return nil },
		OnMemoryFile: func(r MemoryFileRecord) error {
			gotMemory[r.RelPath] = r
			return nil
		},
	})
	if err != nil {
		t.Fatalf("ReadStream round-trip failed: %v", err)
	}
	if parsed.SHA256 != summary.SHA256 || parsed.Sessions != 2 || parsed.Messages != 2 || parsed.MemoryFiles != 3 {
		t.Fatalf("parsed summary = %+v, stream summary = %+v; want 2 sessions, 2 messages, 3 memory files", parsed, summary)
	}
	if gotSessions[0].ID != "sess_archived" || gotSessions[1].ID != "sess_chat_1" || gotSessions[1].Title != "Project Notes" {
		t.Fatalf("unexpected sessions: %+v", gotSessions)
	}
	if gotMessages[0].Content != userPrompt || gotMessages[1].Content != assistantBody {
		t.Fatalf("messages did not round-trip verbatim: %+v", gotMessages)
	}
	if gotMemory["persona.md"].Content != personaBody {
		t.Fatal("persona.md did not round-trip verbatim (possible truncation)")
	}
	if gotMemory["profile.md"].Content != profileBody {
		t.Fatal("profile.md did not round-trip verbatim")
	}
	if gotMemory["beliefs/work/prefs.md"].Content != beliefBody || gotMemory["beliefs/work/prefs.md"].NoteID != "mem_pref_1" {
		t.Fatalf("belief did not round-trip verbatim: %+v", gotMemory["beliefs/work/prefs.md"])
	}

	// Verify every JSONL line carries only allowlisted top-level keys.
	allowedKeys := map[string]map[string]bool{
		RecordTypeHeader:     {"type": true, "format_version": true, "exported_at": true, "schema_version": true, "session_filter": true, "includes": true},
		RecordTypeSession:    {"type": true, "id": true, "title": true, "status": true, "created_at": true, "updated_at": true},
		RecordTypeMessage:    {"type": true, "id": true, "session_id": true, "role": true, "content": true, "content_type": true, "sequence": true, "created_at": true},
		RecordTypeMemoryFile: {"type": true, "area": true, "rel_path": true, "note_id": true, "title": true, "kind": true, "sensitivity": true, "content": true, "content_hash": true, "size_bytes": true, "modified_at": true},
		RecordTypeFooter:     {"type": true, "format_version": true, "sessions": true, "messages": true, "memory_files": true, "sha256": true},
	}
	for i, line := range strings.Split(strings.TrimSpace(rawExport), "\n") {
		var obj map[string]any
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			t.Fatalf("line %d invalid JSON: %v", i+1, err)
		}
		recType, _ := obj["type"].(string)
		allowed := allowedKeys[recType]
		if allowed == nil {
			t.Fatalf("line %d unknown record type %q", i+1, recType)
		}
		for k := range obj {
			if !allowed[k] {
				t.Errorf("line %d (%s) emitted non-allowlisted key %q", i+1, recType, k)
			}
		}
	}
}

// TestExportStreamsLargeHistoryIncrementally proves large histories stream to
// the writer across multiple chunks rather than buffering the whole export.
func TestExportStreamsLargeHistoryIncrementally(t *testing.T) {
	ctx := context.Background()
	database := openMigratedExportDB(t)

	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, kind, deletion_state, created_at, updated_at)
		VALUES ('sess_big', 'Large History', 'active', 'chat', 'active', '2026-12-01T00:00:00Z', '2026-12-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	chunkText := strings.Repeat("Streaming message payload segment. ", 40) // ~1.4 KiB each
	const totalMessages = 2500
	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES (?, 'sess_big', ?, ?, 'text', ?, '2026-12-01T00:00:01Z')
	`)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= totalMessages; i++ {
		role := "user"
		if i%2 == 0 {
			role = "assistant"
		}
		if _, err := stmt.ExecContext(ctx, fmt.Sprintf("msg_%05d", i), role, fmt.Sprintf("#%d %s", i, chunkText), i); err != nil {
			t.Fatal(err)
		}
	}
	_ = stmt.Close()
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	writeCalls := 0
	var out bytes.Buffer
	spy := writerFunc(func(p []byte) (int, error) {
		writeCalls++
		return out.Write(p)
	})

	summary, err := Stream(ctx, spy, StreamOptions{
		Database:        database,
		IncludeSessions: true,
		IncludeMemory:   false,
	})
	if err != nil {
		t.Fatalf("Stream large history: %v", err)
	}
	if summary.Messages != totalMessages {
		t.Fatalf("messages = %d, want %d", summary.Messages, totalMessages)
	}
	// >3.5 MiB output with 64 KiB stream buffer must flush across dozens of writes.
	if writeCalls < 20 {
		t.Fatalf("writeCalls = %d, want >= 20 incremental streaming flushes", writeCalls)
	}

	parsed, err := ReadStream(bytes.NewReader(out.Bytes()), Handlers{})
	if err != nil {
		t.Fatalf("ReadStream large export: %v", err)
	}
	if parsed.Messages != totalMessages || parsed.SHA256 != summary.SHA256 {
		t.Fatalf("round-trip mismatch: parsed=%+v want=%+v", parsed, summary)
	}
}

func TestExportStreamToFileRefusesSymlinkAndSetsMode0600(t *testing.T) {
	ctx := context.Background()
	database := openMigratedExportDB(t)
	dir := t.TempDir()
	outPath := filepath.Join(dir, "export.jsonl")

	summary, err := StreamToFile(ctx, outPath, StreamOptions{
		Database:        database,
		IncludeSessions: true,
	})
	if err != nil {
		t.Fatalf("StreamToFile: %v", err)
	}
	info, err := os.Stat(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("export file mode = %04o, want 0600", info.Mode().Perm())
	}
	if summary.Bytes != info.Size() {
		t.Fatalf("summary.Bytes = %d, file size = %d", summary.Bytes, info.Size())
	}

	linkPath := filepath.Join(dir, "link.jsonl")
	if err := os.Symlink(outPath, linkPath); err != nil {
		t.Fatal(err)
	}
	if _, err := StreamToFile(ctx, linkPath, StreamOptions{Database: database, IncludeSessions: true}); err == nil {
		t.Fatal("StreamToFile allowed symlink output path")
	}
}

func TestExportRefusesHiddenDelegationSessionFilterAndDetectsTruncatedStream(t *testing.T) {
	ctx := context.Background()
	database := openMigratedExportDB(t)
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, kind, deletion_state, created_at, updated_at)
		VALUES ('sess_hidden', 'Secret Child', 'active', 'delegation', 'active', '2026-12-01T00:00:00Z', '2026-12-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if _, err := Stream(ctx, &buf, StreamOptions{
		Database:        database,
		SessionID:       "sess_hidden",
		IncludeSessions: true,
	}); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("err = %v, want ErrSessionNotFound for delegation session", err)
	}

	// Truncated stream must fail ReadStream.
	buf.Reset()
	if _, err := Stream(ctx, &buf, StreamOptions{Database: database, IncludeSessions: true}); err != nil {
		t.Fatal(err)
	}
	truncated := buf.Bytes()[:len(buf.Bytes())/2]
	if _, err := ReadStream(bytes.NewReader(truncated), Handlers{}); !errors.Is(err, ErrInvalidExport) {
		t.Fatalf("truncated ReadStream err = %v, want ErrInvalidExport", err)
	}
}

// TestExportQueryPlansUseNoTempBTreeSort proves Issue 9: neither the session
// keyset scan nor the per-session message scan materializes a temporary B-tree
// in SQLite's temp_store=MEMORY.
func TestExportQueryPlansUseNoTempBTreeSort(t *testing.T) {
	ctx := context.Background()
	database := openMigratedExportDB(t)

	for _, tc := range []struct {
		name  string
		query string
		args  []any
	}{
		{name: "session batch query", query: sessionBatchQuery, args: []any{"", 256}},
		{name: "session messages query", query: sessionMessagesQuery, args: []any{"sess_1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := database.QueryContext(ctx, "EXPLAIN QUERY PLAN "+tc.query, tc.args...)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = rows.Close() }()
			for rows.Next() {
				var id, parent, notused int
				var detail string
				if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
					t.Fatal(err)
				}
				if strings.Contains(strings.ToUpper(detail), "TEMP B-TREE") {
					t.Fatalf("%s uses temporary B-tree sort: %s", tc.name, detail)
				}
			}
		})
	}
}

// TestExportSessionFilterIncludeInboxAndOversizedNoteSkip covers single-session
// filtering, opt-in inbox export, and skipping an oversized note (>512 KiB)
// without aborting the rest of the export (Issue 12).
func TestExportSessionFilterIncludeInboxAndOversizedNoteSkip(t *testing.T) {
	ctx := context.Background()
	database := openMigratedExportDB(t)
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, status, kind, deletion_state, created_at, updated_at) VALUES
			('sess_a', 'Alpha', 'active', 'chat', 'active', '2026-12-01T00:00:00Z', '2026-12-01T00:00:00Z'),
			('sess_b', 'Beta', 'active', 'chat', 'active', '2026-12-02T00:00:00Z', '2026-12-02T00:00:00Z');
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at) VALUES
			('ma1', 'sess_a', 'user', 'Only A', 'text', 1, '2026-12-01T00:00:01Z'),
			('mb1', 'sess_b', 'user', 'Excluded B', 'text', 1, '2026-12-02T00:00:01Z');
	`); err != nil {
		t.Fatal(err)
	}

	vaultDir := filepath.Join(t.TempDir(), "memory")
	for _, d := range []string{filepath.Join(vaultDir, "beliefs"), filepath.Join(vaultDir, "inbox")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(vaultDir, "beliefs", "good.md"), []byte("Keep me\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vaultDir, "beliefs", "huge.md"), bytes.Repeat([]byte("X"), 600*1024), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vaultDir, "inbox", "pending.md"), []byte("Draft claim\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	summary, err := Stream(ctx, &buf, StreamOptions{
		Database:        database,
		MemoryRoot:      vaultDir,
		SessionID:       "sess_a",
		IncludeSessions: true,
		IncludeMemory:   true,
		IncludeInbox:    true,
	})
	if err != nil {
		t.Fatalf("Stream with oversized note + inbox + session filter failed: %v", err)
	}
	if summary.Sessions != 1 || summary.Messages != 1 || summary.MemoryFiles != 2 {
		t.Fatalf("summary = %+v, want 1 session, 1 message, 2 memory files (good + inbox)", summary)
	}
	if len(summary.SkippedMemoryFiles) != 1 || summary.SkippedMemoryFiles[0].RelPath != "beliefs/huge.md" {
		t.Fatalf("SkippedMemoryFiles = %+v, want beliefs/huge.md", summary.SkippedMemoryFiles)
	}
	raw := buf.String()
	if strings.Contains(raw, "Excluded B") || !strings.Contains(raw, "Only A") || !strings.Contains(raw, "Draft claim") {
		t.Fatalf("unexpected filtered/inbox output: %s", raw)
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }
