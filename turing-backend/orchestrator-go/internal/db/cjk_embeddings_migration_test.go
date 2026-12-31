package db

import (
	"context"
	"strings"
	"testing"
)

func TestCJKAndEmbeddingsMigrationBackfillsAndMaintainsTriggers(t *testing.T) {
	ctx := context.Background()
	database := databaseBeforeMigration(t, ctx, "0047_cjk_and_local_embeddings.sql")

	insertTestSession(t, ctx, database, "s_cjk")
	insertTestSession(t, ctx, database, "s_keep")
	// Include a message spanning the 256-rune chunk boundary to prove boundary bigrams survive.
	boundaryMsg := strings.Repeat("a", 255) + "東京" + "研究室"
	if _, err := database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES
			('m_backfill', 's_cjk', 'user', '東京都の研究室は青色です', 'text', 1, '2026-01-01T00:00:00Z'),
			('m_boundary', 's_cjk', 'user', ?, 'text', 2, '2026-01-01T00:00:01Z'),
			('m_iter', 's_cjk', 'user', '佐々木さんの買い物と引っ越し', 'text', 3, '2026-01-01T00:00:02Z'),
			('m_ascii', 's_keep', 'user', 'quartz QX771 only ascii', 'text', 1, '2026-01-01T00:00:00Z'),
			('m_noncjk_utf8', 's_keep', 'user', 'ordinary text — smart “quotes” café 🚀 clúster', 'text', 2, '2026-01-01T00:00:01Z')
	`, boundaryMsg); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO memory_notes (id, path, content, content_hash, status, sensitivity, created_at, updated_at)
		VALUES ('n_cjk', 'beliefs/cjk.md', '北京市数据库集群配置', 'hash1', 'managed', 'local_only', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}

	if err := ApplyMigrations(ctx, database); err != nil {
		t.Fatalf("ApplyMigrations: %v", err)
	}

	// Verify backfill on messages (including boundary pair 東京 at rune 256..257) and memory_notes.
	var count int
	if err := database.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM message_cjk_bigrams WHERE message_id = 'm_backfill' AND gram IN ('東京', '研究', '究室', '青色')`,
	).Scan(&count); err != nil || count != 4 {
		t.Fatalf("backfilled m_backfill grams = %d, err=%v; want 4", count, err)
	}
	if err := database.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM message_cjk_bigrams WHERE message_id = 'm_boundary' AND gram IN ('東京', '京研', '研究', '究室')`,
	).Scan(&count); err != nil || count != 4 {
		t.Fatalf("backfilled m_boundary grams = %d, err=%v; want 4", count, err)
	}
	if err := database.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM message_cjk_bigrams WHERE message_id = 'm_iter' AND gram IN ('佐々', '々木', '買い', 'い物', '引っ', 'っ越', '越し')`,
	).Scan(&count); err != nil || count != 7 {
		t.Fatalf("backfilled m_iter grams = %d, err=%v; want 7", count, err)
	}
	if err := database.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM message_cjk_bigrams WHERE message_id IN ('m_ascii', 'm_noncjk_utf8')`,
	).Scan(&count); err != nil || count != 0 {
		t.Fatalf("ASCII / non-CJK multibyte messages generated %d CJK bigrams, want 0", count)
	}
	if err := database.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM memory_note_cjk_bigrams WHERE note_id = 'n_cjk' AND gram IN ('北京', '数据', '据库', '集群')`,
	).Scan(&count); err != nil || count != 4 {
		t.Fatalf("backfilled n_cjk grams = %d, err=%v; want 4", count, err)
	}

	// Insert embeddings and verify content update invalidates stale vectors and updates bigrams.
	vec := make([]byte, 16) // 4 float32 dims
	if _, err := database.ExecContext(ctx, `
		INSERT INTO message_embeddings(message_id, session_id, model, dimensions, content_hash, vector_blob, norm, updated_at)
		VALUES ('m_backfill', 's_cjk', 'test-embed', 4, 'h1', ?, 1.0, '2026-01-01T00:00:00Z')
	`, vec); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO memory_embeddings(note_id, model, dimensions, content_hash, vector_blob, norm, updated_at)
		VALUES ('n_cjk', 'test-embed', 4, 'hash1', ?, 1.0, '2026-01-01T00:00:00Z')
	`, vec); err != nil {
		t.Fatal(err)
	}

	if _, err := database.ExecContext(ctx, `UPDATE messages SET content = '서울특별시 배포' WHERE id = 'm_backfill'`); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM message_embeddings WHERE message_id = 'm_backfill'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("stale message_embeddings row survived content update: count=%d err=%v", count, err)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM message_cjk_bigrams WHERE message_id = 'm_backfill' AND gram = '東京'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("stale CJK bigram survived update: count=%d err=%v", count, err)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM message_cjk_bigrams WHERE message_id = 'm_backfill' AND gram IN ('서울', '특별', '배포')`).Scan(&count); err != nil || count != 3 {
		t.Fatalf("updated Korean bigrams = %d, err=%v; want 3", count, err)
	}

	// Withdrawing a note drops its memory_embeddings row immediately.
	if _, err := database.ExecContext(ctx, `UPDATE memory_notes SET status = 'withdrawn' WHERE id = 'n_cjk'`); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM memory_embeddings WHERE note_id = 'n_cjk'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("withdrawn note retained memory_embeddings: count=%d err=%v", count, err)
	}

	// Re-insert embedding on m_backfill and verify session deletion cascades both bigrams and embeddings.
	if _, err := database.ExecContext(ctx, `
		INSERT INTO message_embeddings(message_id, session_id, model, dimensions, content_hash, vector_blob, norm, updated_at)
		VALUES ('m_backfill', 's_cjk', 'test-embed', 4, 'h2', ?, 1.0, '2026-01-01T00:00:00Z')
	`, vec); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `DELETE FROM sessions WHERE id = 's_cjk'`); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM message_cjk_bigrams WHERE message_id IN ('m_backfill', 'm_boundary')`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("message_cjk_bigrams survived session delete: %d", count)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM message_embeddings WHERE session_id = 's_cjk'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("message_embeddings survived session delete: %d", count)
	}

	// Deleting note cascades memory_note_cjk_bigrams and memory_embeddings.
	if _, err := database.ExecContext(ctx, `DELETE FROM memory_notes WHERE id = 'n_cjk'`); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM memory_note_cjk_bigrams WHERE note_id = 'n_cjk'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("memory_note_cjk_bigrams survived note delete: %d", count)
	}
}
