package db

import (
	"context"
	"testing"
)

func TestMigration0056SummariesInvalidationAndRemindersConstraints(t *testing.T) {
	ctx := context.Background()
	database, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	insertTestSession(t, ctx, database, "sess-1")
	for i, id := range []string{"m-1", "m-2", "m-3"} {
		if _, err := database.ExecContext(ctx, `
			INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
			VALUES (?, 'sess-1', 'user', 'hello', 'text', ?, '2026-12-31T00:00:00Z')
		`, id, i+1); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO session_summaries (id, session_id, up_to_sequence, up_to_message_id, summary_text, source_count, estimated_tokens, created_at)
		VALUES ('sum-1', 'sess-1', 2, 'm-2', 'compact summary', 2, 12, '2026-12-31T00:00:01Z')
	`); err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"m-1", "m-2"} {
		if _, err := database.ExecContext(ctx, `
			INSERT INTO session_summary_sources (summary_id, session_id, message_id, message_sequence)
			VALUES ('sum-1', 'sess-1', ?, ?)
		`, id, i+1); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := VerifyDatabaseInvariants(ctx, database); err != nil {
		t.Fatalf("VerifyDatabaseInvariants failed: %v", err)
	}

	// Deleting ANY summarized source message invalidates the derived summary
	// via the BEFORE DELETE trigger even when up_to_message_id itself remains.
	if _, err := database.ExecContext(ctx, `DELETE FROM messages WHERE id = 'm-1'`); err != nil {
		t.Fatal(err)
	}
	var remainingSummaries, remainingSources int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM session_summaries`).Scan(&remainingSummaries); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM session_summary_sources`).Scan(&remainingSources); err != nil {
		t.Fatal(err)
	}
	if remainingSummaries != 0 || remainingSources != 0 {
		t.Fatalf("expected summary invalidation on source delete, got summaries=%d sources=%d", remainingSummaries, remainingSources)
	}

	// Reminders reject invalid status and default automations result_push_policy.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO reminders (id, title, body, due_at, due_at_ns, timezone, status, created_at, updated_at)
		VALUES ('rem-bad', 'Test', '', '2026-12-31T10:00:00Z', 1, 'UTC', 'bogus', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z')
	`); err == nil {
		t.Fatal("expected CHECK constraint failure for invalid reminder status")
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO reminders (id, title, body, due_at, due_at_ns, timezone, status, created_at, updated_at)
		VALUES ('rem-ok', 'Check deploy', 'Verify metrics', '2026-12-31T10:00:00Z', 1798711200000000000, 'America/New_York', 'pending', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z')
	`); err != nil {
		t.Fatalf("valid reminder insert failed: %v", err)
	}
	if _, err := VerifyDatabaseInvariants(ctx, database); err != nil {
		t.Fatalf("VerifyDatabaseInvariants after reminder insert failed: %v", err)
	}
}
