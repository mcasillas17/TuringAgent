package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/embeddings"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
)

const (
	// DefaultEmbeddingSyncBatchLimit bounds rows scanned per maintenance tick.
	DefaultEmbeddingSyncBatchLimit = 32
	// maxEmbedSubBatchItems and maxEmbedSubBatchBytes keep each local embed
	// HTTP call small so the default timeout succeeds even on large messages
	// and a single bad row cannot stall the entire queue.
	maxEmbedSubBatchItems = 4
	maxEmbedSubBatchBytes = 16 << 10
)

func upsertMessageEmbeddingTx(
	ctx context.Context,
	exec interface {
		ExecContext(context.Context, string, ...any) (sql.Result, error)
	},
	messageID string,
	sessionID string,
	model string,
	contentHash string,
	vec []float32,
	timestamp string,
) error {
	blob, norm, err := embeddings.EncodeVector(vec)
	if err != nil {
		return err
	}
	_, err = exec.ExecContext(ctx, `
		INSERT INTO message_embeddings (
			message_id, session_id, model, dimensions, content_hash, vector_blob, norm, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(message_id) DO UPDATE SET
			session_id = excluded.session_id,
			model = excluded.model,
			dimensions = excluded.dimensions,
			content_hash = excluded.content_hash,
			vector_blob = excluded.vector_blob,
			norm = excluded.norm,
			updated_at = excluded.updated_at
	`, messageID, sessionID, model, len(vec), contentHash, blob, norm, timestamp)
	return err
}

func upsertMemoryEmbeddingTx(
	ctx context.Context,
	exec interface {
		ExecContext(context.Context, string, ...any) (sql.Result, error)
	},
	noteID string,
	model string,
	contentHash string,
	vec []float32,
	timestamp string,
) error {
	blob, norm, err := embeddings.EncodeVector(vec)
	if err != nil {
		return err
	}
	_, err = exec.ExecContext(ctx, `
		INSERT INTO memory_embeddings (
			note_id, model, dimensions, content_hash, vector_blob, norm, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(note_id) DO UPDATE SET
			model = excluded.model,
			dimensions = excluded.dimensions,
			content_hash = excluded.content_hash,
			vector_blob = excluded.vector_blob,
			norm = excluded.norm,
			updated_at = excluded.updated_at
	`, noteID, model, len(vec), contentHash, blob, norm, timestamp)
	return err
}

// UpsertMessageEmbedding stores or replaces one derived message embedding row.
// The row cascades on both message and session deletion.
func (r *Repository) UpsertMessageEmbedding(
	ctx context.Context,
	messageID string,
	sessionID string,
	model string,
	contentHash string,
	vec []float32,
) error {
	return upsertMessageEmbeddingTx(ctx, r.db, messageID, sessionID, model, contentHash, vec, now())
}

// UpsertMemoryEmbedding stores or replaces one derived accepted-belief vector.
func (r *Repository) UpsertMemoryEmbedding(
	ctx context.Context,
	noteID string,
	model string,
	contentHash string,
	vec []float32,
) error {
	return upsertMemoryEmbeddingTx(ctx, r.db, noteID, model, contentHash, vec, now())
}

// SyncPendingEmbeddings indexes up to batchLimit unembedded recallable messages
// and up to batchLimit unembedded accepted beliefs using embedder. Both passes
// always run so an error in one store cannot starve the other. Sub-batches are
// byte-bounded and isolate single-row embedding failures without hammering an
// offline engine.
func (r *Repository) SyncPendingEmbeddings(
	ctx context.Context,
	embedder embeddings.Embedder,
	batchLimit int,
) (int, error) {
	if embedder == nil {
		return 0, nil
	}
	model := strings.TrimSpace(embedder.Model())
	if model == "" {
		return 0, fmt.Errorf("embedder model is empty")
	}
	if batchLimit <= 0 {
		batchLimit = DefaultEmbeddingSyncBatchLimit
	}
	msgCount, msgErr := r.syncPendingMessageEmbeddings(ctx, embedder, model, batchLimit)
	noteCount, noteErr := r.syncPendingMemoryEmbeddings(ctx, embedder, model, batchLimit)
	return msgCount + noteCount, errors.Join(msgErr, noteErr)
}

type pendingEmbedItem struct {
	id        string
	sessionID string
	content   string
	hash      string
}

func chunkEmbedItems(items []pendingEmbedItem) [][]pendingEmbedItem {
	var batches [][]pendingEmbedItem
	var current []pendingEmbedItem
	currentBytes := 0
	for _, item := range items {
		itemBytes := len(item.content)
		if len(current) > 0 && (len(current) >= maxEmbedSubBatchItems || currentBytes+itemBytes > maxEmbedSubBatchBytes) {
			batches = append(batches, current)
			current = nil
			currentBytes = 0
		}
		current = append(current, item)
		currentBytes += itemBytes
	}
	if len(current) > 0 {
		batches = append(batches, current)
	}
	return batches
}

func embedSubBatchWithIsolation(
	ctx context.Context,
	embedder embeddings.Embedder,
	batch []pendingEmbedItem,
) ([]pendingEmbedItem, [][]float32, bool, error) {
	texts := make([]string, len(batch))
	for i, item := range batch {
		texts[i] = item.content
	}
	vecs, err := embeddings.EmbedDocumentTexts(ctx, embedder, texts)
	if err == nil && len(vecs) == len(batch) {
		return batch, vecs, false, nil
	}
	if len(batch) == 1 {
		if err == nil {
			err = fmt.Errorf("embedder returned %d vectors for 1 item", len(vecs))
		}
		return nil, nil, true, err
	}

	var (
		okItems             []pendingEmbedItem
		okVecs              [][]float32
		errs                error
		consecutiveFailures int
	)
	for _, item := range batch {
		if ctx.Err() != nil {
			errs = errors.Join(errs, ctx.Err())
			return okItems, okVecs, true, errs
		}
		single, singleErr := embeddings.EmbedDocumentTexts(ctx, embedder, []string{item.content})
		if singleErr != nil || len(single) != 1 {
			if singleErr == nil {
				singleErr = fmt.Errorf("embedder returned %d vectors for 1 item", len(single))
			}
			errs = errors.Join(errs, singleErr)
			consecutiveFailures++
			// Two consecutive single-item failures (or deadline/cancel) indicate
			// an unreachable or overloaded local engine; abort this tick early
			// while still isolating a single poisoned row even at index 0.
			if consecutiveFailures >= 2 || errors.Is(singleErr, context.DeadlineExceeded) || errors.Is(singleErr, context.Canceled) {
				return okItems, okVecs, true, errs
			}
			continue
		}
		consecutiveFailures = 0
		okItems = append(okItems, item)
		okVecs = append(okVecs, single[0])
	}
	return okItems, okVecs, false, errs
}

func (r *Repository) syncPendingMessageEmbeddings(
	ctx context.Context,
	embedder embeddings.Embedder,
	model string,
	batchLimit int,
) (int, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT m.id, m.session_id, m.content
		FROM messages m
		JOIN sessions s
		  ON s.id = m.session_id
		 AND s.deletion_state = 'active'
		 AND s.status IN ('active', 'archived')
		 AND s.kind = 'chat'
		LEFT JOIN message_embeddings e
		  ON e.message_id = m.id
		 AND e.model = ?
		WHERE e.message_id IS NULL
		  AND length(trim(m.content, ' ' || char(9) || char(10) || char(13))) > 0
		  AND NOT EXISTS (SELECT 1 FROM watch_threads wt WHERE wt.session_id = s.id)
		  AND (
			(m.role IN ('user', 'assistant') AND m.content_type IN ('', 'text')) OR
			(m.role = 'system' AND m.content_type = ?)
		  )
		ORDER BY m.created_at DESC, m.id ASC
		LIMIT ?
	`, model, backendegress.DelegationResultsContentType, batchLimit)
	if err != nil {
		return 0, err
	}
	var pending []pendingEmbedItem
	for rows.Next() {
		var item pendingEmbedItem
		if err := rows.Scan(&item.id, &item.sessionID, &item.content); err != nil {
			_ = rows.Close()
			return 0, err
		}
		if strings.TrimSpace(item.content) == "" {
			continue
		}
		item.hash = embeddings.ContentHash(item.content)
		pending = append(pending, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, err
	}
	_ = rows.Close()
	if len(pending) == 0 {
		return 0, nil
	}

	written := 0
	var syncErr error
	for _, batch := range chunkEmbedItems(pending) {
		okItems, okVecs, stopEarly, batchErr := embedSubBatchWithIsolation(ctx, embedder, batch)
		if batchErr != nil {
			syncErr = errors.Join(syncErr, batchErr)
		}
		if len(okItems) > 0 {
			n, writeErr := r.commitMessageEmbeddings(ctx, model, okItems, okVecs)
			written += n
			if writeErr != nil {
				return written, errors.Join(syncErr, writeErr)
			}
		}
		if stopEarly {
			break
		}
	}
	return written, syncErr
}

func (r *Repository) commitMessageEmbeddings(
	ctx context.Context,
	model string,
	items []pendingEmbedItem,
	vectors [][]float32,
) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	timestamp := now()
	written := 0
	for i, item := range items {
		var currentContent string
		err = tx.QueryRowContext(ctx, `
			SELECT m.content
			FROM messages m
			JOIN sessions s
			  ON s.id = m.session_id
			 AND s.deletion_state = 'active'
			 AND s.kind = 'chat'
			WHERE m.id = ? AND m.session_id = ?
		`, item.id, item.sessionID).Scan(&currentContent)
		if err != nil || embeddings.ContentHash(currentContent) != item.hash {
			continue
		}
		if err := upsertMessageEmbeddingTx(ctx, tx, item.id, item.sessionID, model, item.hash, vectors[i], timestamp); err != nil {
			return 0, err
		}
		written++
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return written, nil
}

func (r *Repository) syncPendingMemoryEmbeddings(
	ctx context.Context,
	embedder embeddings.Embedder,
	model string,
	batchLimit int,
) (int, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT n.id, n.content
		FROM memory_notes n
		LEFT JOIN memory_embeddings e
		  ON e.note_id = n.id
		 AND e.model = ?
		WHERE e.note_id IS NULL
		  AND length(trim(n.content, ' ' || char(9) || char(10) || char(13))) > 0
		  AND n.status IN (?, ?)
		  AND n.superseded_at IS NULL
		  AND n.superseded_by_note_id IS NULL
		  AND n.path LIKE ? ESCAPE '\'
		ORDER BY n.updated_at DESC, n.id ASC
		LIMIT ?
	`, model, MemoryNoteStatusManaged, MemoryNoteStatusUnmanaged, memoryfiles.BeliefsDirName+"/%", batchLimit)
	if err != nil {
		return 0, err
	}
	var pending []pendingEmbedItem
	for rows.Next() {
		var item pendingEmbedItem
		if err := rows.Scan(&item.id, &item.content); err != nil {
			_ = rows.Close()
			return 0, err
		}
		if strings.TrimSpace(item.content) == "" {
			continue
		}
		item.hash = embeddings.ContentHash(item.content)
		pending = append(pending, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, err
	}
	_ = rows.Close()
	if len(pending) == 0 {
		return 0, nil
	}

	written := 0
	var syncErr error
	for _, batch := range chunkEmbedItems(pending) {
		okItems, okVecs, stopEarly, batchErr := embedSubBatchWithIsolation(ctx, embedder, batch)
		if batchErr != nil {
			syncErr = errors.Join(syncErr, batchErr)
		}
		if len(okItems) > 0 {
			n, writeErr := r.commitMemoryEmbeddings(ctx, model, okItems, okVecs)
			written += n
			if writeErr != nil {
				return written, errors.Join(syncErr, writeErr)
			}
		}
		if stopEarly {
			break
		}
	}
	return written, syncErr
}

func (r *Repository) commitMemoryEmbeddings(
	ctx context.Context,
	model string,
	items []pendingEmbedItem,
	vectors [][]float32,
) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	timestamp := now()
	written := 0
	for i, item := range items {
		var currentContent string
		err = tx.QueryRowContext(ctx, `
			SELECT content
			FROM memory_notes
			WHERE id = ? AND status IN (?, ?) AND superseded_at IS NULL AND superseded_by_note_id IS NULL AND path LIKE ? ESCAPE '\'
		`, item.id, MemoryNoteStatusManaged, MemoryNoteStatusUnmanaged, memoryfiles.BeliefsDirName+"/%").Scan(&currentContent)
		if err != nil || embeddings.ContentHash(currentContent) != item.hash {
			continue
		}
		if err := upsertMemoryEmbeddingTx(ctx, tx, item.id, model, item.hash, vectors[i], timestamp); err != nil {
			return 0, err
		}
		written++
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return written, nil
}

// MessageDerivedIndexCounts reports how many CJK bigram and semantic embedding
// rows exist for messageID (exposed for forgetting/cascade verification).
func (r *Repository) MessageDerivedIndexCounts(ctx context.Context, messageID string) (int, int, error) {
	var cjkCount, embedCount int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM message_cjk_bigrams WHERE message_id = ?`, messageID).Scan(&cjkCount); err != nil {
		return 0, 0, err
	}
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM message_embeddings WHERE message_id = ?`, messageID).Scan(&embedCount); err != nil {
		return 0, 0, err
	}
	return cjkCount, embedCount, nil
}

// MemoryNoteDerivedIndexCounts reports how many CJK bigram and semantic
// embedding rows exist for noteID (exposed for forgetting/cascade verification).
func (r *Repository) MemoryNoteDerivedIndexCounts(ctx context.Context, noteID string) (int, int, error) {
	var cjkCount, embedCount int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM memory_note_cjk_bigrams WHERE note_id = ?`, noteID).Scan(&cjkCount); err != nil {
		return 0, 0, err
	}
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM memory_embeddings WHERE note_id = ?`, noteID).Scan(&embedCount); err != nil {
		return 0, 0, err
	}
	return cjkCount, embedCount, nil
}
