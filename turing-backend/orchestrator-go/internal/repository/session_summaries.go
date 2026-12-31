package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

const (
	// MaxSessionSummaryBytes bounds one persisted MEM-014 summary body.
	MaxSessionSummaryBytes = 16 * 1024
	// MaxSessionSummarySources bounds how many source messages one summary row
	// can cite.
	MaxSessionSummarySources = 2000
	defaultSummaryListLimit  = 10
	maxSummaryListLimit      = 50
)

var (
	ErrSessionSummaryInvalid = errors.New("session summary is invalid")
	// ErrSessionSummarySourceChanged reports that one or more cited source
	// messages were deleted or modified in place (for example 30-day watch
	// excerpt expiry) between fetch and persistence.
	ErrSessionSummarySourceChanged = errors.New("session summary source messages changed")
)

// SessionSummary is a durable, source-linked token-aware conversation summary
// (MEM-014). Deleting the session or any cited source message invalidates and
// removes every summary derived from it.
type SessionSummary struct {
	SummaryID        string
	SessionID        string
	UpToSequence     int64
	UpToMessageID    string
	SummaryText      string
	SourceMessageIDs []string
	EstimatedTokens  int
	ModelProvider    string
	ModelName        string
	CreatedAt        string
}

// SaveSessionSummaryInput validates and persists one source-linked summary.
type SaveSessionSummaryInput struct {
	SessionID           string
	RunID               string
	AssignmentAttemptID string
	UpToSequence        int64
	UpToMessageID       string
	SummaryText         string
	SourceMessageIDs    []string
	SourceContentHashes []string
	EstimatedTokens     int
	ModelProvider       string
	ModelName           string
}

// SaveSessionSummary persists one durable, source-linked session summary after
// verifying active chat-session ownership (excluding delegation child
// sessions), optional live run assignment fencing, exact source message
// ownership/sequence bounds, and optional content hashes — serialized under
// the per-session decision lock so concurrent DeleteMessage calls can never
// race with summary creation.
func (r *Repository) SaveSessionSummary(ctx context.Context, input SaveSessionSummaryInput) (SessionSummary, error) {
	sessionID := strings.TrimSpace(input.SessionID)
	upToMsgID := strings.TrimSpace(input.UpToMessageID)
	summaryText := strings.TrimSpace(input.SummaryText)
	if sessionID == "" || upToMsgID == "" || summaryText == "" ||
		!utf8.ValidString(summaryText) || len(summaryText) > MaxSessionSummaryBytes ||
		input.UpToSequence < 1 || input.EstimatedTokens < 0 ||
		len(input.SourceMessageIDs) == 0 || len(input.SourceMessageIDs) > MaxSessionSummarySources {
		return SessionSummary{}, ErrSessionSummaryInvalid
	}
	if len(input.SourceContentHashes) != 0 && len(input.SourceContentHashes) != len(input.SourceMessageIDs) {
		return SessionSummary{}, ErrSessionSummaryInvalid
	}

	uniqueIDs := make([]string, 0, len(input.SourceMessageIDs))
	expectedHashes := make(map[string]string, len(input.SourceContentHashes))
	inheritedIDs := make([]string, 0)
	seen := make(map[string]struct{}, len(input.SourceMessageIDs))
	for i, raw := range input.SourceMessageIDs {
		id := strings.TrimSpace(raw)
		if id == "" {
			return SessionSummary{}, ErrSessionSummaryInvalid
		}
		if len(input.SourceContentHashes) > 0 {
			h := strings.ToLower(strings.TrimSpace(input.SourceContentHashes[i]))
			if h != "" {
				if len(h) != 64 {
					return SessionSummary{}, ErrSessionSummaryInvalid
				}
				if prev, exists := expectedHashes[id]; exists && prev != h {
					return SessionSummary{}, ErrSessionSummaryInvalid
				}
				expectedHashes[id] = h
			} else if _, dup := seen[id]; !dup {
				inheritedIDs = append(inheritedIDs, id)
			}
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		uniqueIDs = append(uniqueIDs, id)
	}
	// If an ID appeared both with an empty hash and a concrete hash, the
	// concrete hash wins.
	if len(inheritedIDs) > 0 {
		filtered := inheritedIDs[:0]
		for _, id := range inheritedIDs {
			if _, hasHash := expectedHashes[id]; !hasHash {
				filtered = append(filtered, id)
			}
		}
		inheritedIDs = filtered
	}
	if _, hasAnchor := seen[upToMsgID]; !hasAnchor {
		return SessionSummary{}, ErrSessionSummaryInvalid
	}

	// Strictly serialize with DeleteMessage so a concurrently forgotten message
	// can never be resurrected inside a summary whose generation was in flight.
	unlockSession, err := lockSessionDecision(ctx, sessionID)
	if err != nil {
		return SessionSummary{}, err
	}
	defer unlockSession()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return SessionSummary{}, err
	}
	defer func() { _ = tx.Rollback() }()

	// Strictly active chat sessions only — delegation child sessions are excluded.
	if err := requireChatSessionTx(ctx, tx, sessionID); err != nil {
		return SessionSummary{}, err
	}

	// When SourceContentHashes is supplied during a rolling extension, every
	// inherited source ID (empty hash) MUST still be cited by a live
	// session_summary_sources row for this session. If an earlier source was
	// rewritten in place (e.g. 30-day watch excerpt expiry), the AFTER UPDATE
	// trigger deleted the prior summary and its source rows, so this check
	// closes the rolling-extension TOCTOU race cleanly.
	if len(inheritedIDs) > 0 {
		inhPlaceholders, inhArgs := sqlInClause(inheritedIDs)
		inhQueryArgs := append([]any{sessionID}, inhArgs...)
		var liveInherited int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(DISTINCT message_id)
			FROM session_summary_sources
			WHERE session_id = ? AND message_id IN (`+inhPlaceholders+`)
		`, inhQueryArgs...).Scan(&liveInherited); err != nil {
			return SessionSummary{}, err
		}
		if liveInherited != len(inheritedIDs) {
			return SessionSummary{}, ErrSessionSummarySourceChanged
		}
	}

	// Fence against stale worker attempts when run/attempt identity is supplied.
	if runID := strings.TrimSpace(input.RunID); runID != "" {
		attemptID := strings.TrimSpace(input.AssignmentAttemptID)
		if attemptID == "" {
			return SessionSummary{}, ErrAssignmentFenced
		}
		var runSessionID, execAttemptID string
		var execActive int
		err := tx.QueryRowContext(ctx, `
			SELECT session_id, COALESCE(execution_attempt_id, ''), execution_active
			FROM agent_runs
			WHERE id = ?
		`, runID).Scan(&runSessionID, &execAttemptID, &execActive)
		if errors.Is(err, sql.ErrNoRows) {
			return SessionSummary{}, ErrAssignmentFenced
		}
		if err != nil {
			return SessionSummary{}, err
		}
		if runSessionID != sessionID || execActive != 1 || execAttemptID != attemptID {
			return SessionSummary{}, ErrAssignmentFenced
		}
	}

	// Verify every source message exists in this exact session, matches
	// sequence <= up_to_sequence (with up_to_message_id at exact up_to_sequence),
	// and matches any caller-supplied raw content SHA-256 hash.
	type sourceRow struct {
		messageID string
		sequence  int64
		content   string
	}
	placeholders, args := sqlInClause(uniqueIDs)
	queryArgs := append([]any{sessionID}, args...)
	rows, err := tx.QueryContext(ctx, `
		SELECT id, sequence, content
		FROM messages
		WHERE session_id = ? AND id IN (`+placeholders+`)
	`, queryArgs...)
	if err != nil {
		return SessionSummary{}, err
	}
	sources := make([]sourceRow, 0, len(uniqueIDs))
	anchorMatched := false
	for rows.Next() {
		var item sourceRow
		if err := rows.Scan(&item.messageID, &item.sequence, &item.content); err != nil {
			_ = rows.Close()
			return SessionSummary{}, err
		}
		if item.sequence < 1 || item.sequence > input.UpToSequence {
			_ = rows.Close()
			return SessionSummary{}, ErrSessionSummaryInvalid
		}
		if wantHash, checkHash := expectedHashes[item.messageID]; checkHash {
			sum := sha256.Sum256([]byte(item.content))
			if hex.EncodeToString(sum[:]) != wantHash {
				_ = rows.Close()
				return SessionSummary{}, ErrSessionSummarySourceChanged
			}
		}
		if item.messageID == upToMsgID {
			if item.sequence != input.UpToSequence {
				_ = rows.Close()
				return SessionSummary{}, ErrSessionSummaryInvalid
			}
			anchorMatched = true
		}
		sources = append(sources, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return SessionSummary{}, err
	}
	if err := rows.Close(); err != nil {
		return SessionSummary{}, err
	}
	if len(sources) != len(uniqueIDs) || !anchorMatched {
		return SessionSummary{}, ErrSessionSummaryInvalid
	}
	sort.Slice(sources, func(i, j int) bool {
		if sources[i].sequence == sources[j].sequence {
			return sources[i].messageID < sources[j].messageID
		}
		return sources[i].sequence < sources[j].sequence
	})

	createdAt := now()
	summaryID := ids.New("sum")
	modelProvider := strings.TrimSpace(input.ModelProvider)
	modelName := strings.TrimSpace(input.ModelName)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO session_summaries (
			id, session_id, up_to_sequence, up_to_message_id, summary_text,
			source_count, estimated_tokens, model_provider, model_name, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, summaryID, sessionID, input.UpToSequence, upToMsgID, summaryText,
		len(sources), input.EstimatedTokens, modelProvider, modelName, createdAt); err != nil {
		return SessionSummary{}, err
	}
	orderedIDs := make([]string, 0, len(sources))
	for _, src := range sources {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO session_summary_sources (summary_id, session_id, message_id, message_sequence)
			VALUES (?, ?, ?, ?)
		`, summaryID, sessionID, src.messageID, src.sequence); err != nil {
			return SessionSummary{}, err
		}
		orderedIDs = append(orderedIDs, src.messageID)
	}
	// Prune obsolete earlier summaries superseded by this newer compaction so
	// session_summaries and session_summary_sources stay bounded per session.
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM session_summaries
		WHERE session_id = ? AND up_to_sequence <= ? AND id <> ?
	`, sessionID, input.UpToSequence, summaryID); err != nil {
		return SessionSummary{}, err
	}
	// Content-free audit record (never records summary prose or message bodies).
	auditPayload, err := json.Marshal(map[string]any{
		"summaryId":     summaryID,
		"modelProvider": modelProvider,
		"sourceCount":   len(sources),
		"upToSequence":  input.UpToSequence,
	})
	if err != nil {
		return SessionSummary{}, err
	}
	if err := recordAuditTx(ctx, tx, strings.TrimSpace(input.RunID), "runtime", "", "session.summary.saved", sessionID, string(auditPayload)); err != nil {
		return SessionSummary{}, err
	}
	if err := tx.Commit(); err != nil {
		return SessionSummary{}, err
	}
	return SessionSummary{
		SummaryID:        summaryID,
		SessionID:        sessionID,
		UpToSequence:     input.UpToSequence,
		UpToMessageID:    upToMsgID,
		SummaryText:      summaryText,
		SourceMessageIDs: orderedIDs,
		EstimatedTokens:  input.EstimatedTokens,
		ModelProvider:    modelProvider,
		ModelName:        modelName,
		CreatedAt:        createdAt,
	}, nil
}

// ListSessionSummaries returns active durable summaries for sessionID ordered
// newest-coverage-first (up_to_sequence DESC, id DESC). When beforeMessageID
// is set, only summaries strictly preceding that anchor message are returned.
func (r *Repository) ListSessionSummaries(
	ctx context.Context,
	sessionID string,
	beforeMessageID string,
	limit int,
) ([]SessionSummary, error) {
	if limit <= 0 {
		limit = defaultSummaryListLimit
	}
	if limit > maxSummaryListLimit {
		limit = maxSummaryListLimit
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := requireChatSessionTx(ctx, tx, sessionID); err != nil {
		return nil, err
	}

	var rows *sql.Rows
	if anchorID := strings.TrimSpace(beforeMessageID); anchorID != "" {
		var anchorSeq int64
		if err := tx.QueryRowContext(ctx,
			`SELECT sequence FROM messages WHERE session_id = ? AND id = ?`,
			sessionID, anchorID,
		).Scan(&anchorSeq); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrMessageNotFound
			}
			return nil, err
		}
		rows, err = tx.QueryContext(ctx, `
			SELECT id, session_id, up_to_sequence, up_to_message_id, summary_text,
			       estimated_tokens, model_provider, model_name, created_at
			FROM session_summaries
			WHERE session_id = ? AND up_to_sequence < ?
			ORDER BY up_to_sequence DESC, id DESC
			LIMIT ?
		`, sessionID, anchorSeq, limit)
	} else {
		rows, err = tx.QueryContext(ctx, `
			SELECT id, session_id, up_to_sequence, up_to_message_id, summary_text,
			       estimated_tokens, model_provider, model_name, created_at
			FROM session_summaries
			WHERE session_id = ?
			ORDER BY up_to_sequence DESC, id DESC
			LIMIT ?
		`, sessionID, limit)
	}
	if err != nil {
		return nil, err
	}
	var summaries []SessionSummary
	summaryIDs := make([]string, 0)
	for rows.Next() {
		var item SessionSummary
		if err := rows.Scan(
			&item.SummaryID, &item.SessionID, &item.UpToSequence, &item.UpToMessageID,
			&item.SummaryText, &item.EstimatedTokens, &item.ModelProvider,
			&item.ModelName, &item.CreatedAt,
		); err != nil {
			_ = rows.Close()
			return nil, err
		}
		summaries = append(summaries, item)
		summaryIDs = append(summaryIDs, item.SummaryID)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if len(summaries) > 0 {
		placeholders, args := sqlInClause(summaryIDs)
		srcRows, err := tx.QueryContext(ctx, `
			SELECT summary_id, message_id
			FROM session_summary_sources
			WHERE summary_id IN (`+placeholders+`)
			ORDER BY summary_id, message_sequence ASC, message_id ASC
		`, args...)
		if err != nil {
			return nil, err
		}
		bySummary := make(map[string][]string, len(summaries))
		for srcRows.Next() {
			var sumID, msgID string
			if err := srcRows.Scan(&sumID, &msgID); err != nil {
				_ = srcRows.Close()
				return nil, err
			}
			bySummary[sumID] = append(bySummary[sumID], msgID)
		}
		if err := srcRows.Err(); err != nil {
			_ = srcRows.Close()
			return nil, err
		}
		if err := srcRows.Close(); err != nil {
			return nil, err
		}
		for i := range summaries {
			summaries[i].SourceMessageIDs = slices.Clone(bySummary[summaries[i].SummaryID])
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return summaries, nil
}

// deleteDerivedSessionSummariesTx explicitly removes every MEM-014 summary
// citing any deleted message in messageIDs, recording a content-free audit row
// and returning how many summary rows were invalidated.
func deleteDerivedSessionSummariesTx(ctx context.Context, tx *sql.Tx, sessionID string, messageIDs []string) (int, error) {
	return deleteDerivedSessionSummariesWithAuditTx(ctx, tx, sessionID, messageIDs, "client", "message_deleted")
}

func deleteDerivedSessionSummariesWithAuditTx(
	ctx context.Context,
	tx *sql.Tx,
	sessionID string,
	messageIDs []string,
	actorType string,
	reason string,
) (int, error) {
	if len(messageIDs) == 0 {
		return 0, nil
	}
	placeholders, args := sqlInClause(messageIDs)
	queryArgs := make([]any, 0, 1+len(args)*2)
	queryArgs = append(queryArgs, sessionID)
	queryArgs = append(queryArgs, args...)
	queryArgs = append(queryArgs, args...)
	res, err := tx.ExecContext(ctx, `
		DELETE FROM session_summaries
		WHERE session_id = ?
		  AND (
		    up_to_message_id IN (`+placeholders+`)
		    OR id IN (
		      SELECT summary_id FROM session_summary_sources WHERE message_id IN (`+placeholders+`)
		    )
		  )
	`, queryArgs...)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if n > 0 {
		payload, marshalErr := json.Marshal(map[string]any{
			"count":  n,
			"reason": reason,
		})
		if marshalErr != nil {
			return 0, marshalErr
		}
		if err := recordAuditTx(ctx, tx, "", actorType, "", "session.summary.invalidated", sessionID, string(payload)); err != nil {
			return 0, err
		}
	}
	return int(n), nil
}
