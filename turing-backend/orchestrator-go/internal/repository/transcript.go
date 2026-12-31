package repository

import (
	"context"
	"database/sql"
	"strings"
)

// TranscriptPage is a single read-transaction snapshot of one bounded message
// page together with the durable events belonging to the correlated assistant
// runs on that page and the session's latest durable event sequence (EVT-001).
type TranscriptPage struct {
	Messages            []Message
	EventsByRun         map[string][]Event
	LatestEventSequence int64
}

// ListTranscriptPage reads one bounded message page, the session's latest
// durable event sequence, and every durable event for the correlated assistant
// runs on that page inside a single read-only SQLite transaction.
//
// Reading all three inside one transaction guarantees that LatestEventSequence
// is an exact upper bound for the returned run events: no event committed
// after the message read leaks into the projection, and no event committed at
// or before LatestEventSequence is omitted from the returned runs.
func (r *Repository) ListTranscriptPage(
	ctx context.Context,
	sessionID string,
	beforeMessageID string,
	limit int,
) (TranscriptPage, error) {
	if limit <= 0 {
		limit = 50
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return TranscriptPage{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var rows *sql.Rows
	if beforeMessageID == "" {
		rows, err = tx.QueryContext(ctx, newestHistoryQuery, historyJoinArgs(sessionID, limit)...)
	} else {
		var boundarySequence int64
		if err := tx.QueryRowContext(ctx, `
			SELECT m.sequence
			FROM messages m
			JOIN sessions s ON s.id = m.session_id AND s.deletion_state = 'active'
			WHERE m.session_id = ? AND m.id = ?
		`, sessionID, beforeMessageID).Scan(&boundarySequence); err != nil {
			return TranscriptPage{}, err
		}
		rows, err = tx.QueryContext(ctx, olderHistoryQuery, historyJoinArgs(sessionID, boundarySequence, limit)...)
	}
	if err != nil {
		return TranscriptPage{}, err
	}
	messages, err := scanHistoryPage(rows)
	closeErr := rows.Close()
	if err != nil {
		return TranscriptPage{}, err
	}
	if closeErr != nil {
		return TranscriptPage{}, closeErr
	}

	if len(messages) > 0 {
		msgIDs := make([]string, 0, len(messages))
		for _, m := range messages {
			msgIDs = append(msgIDs, m.MessageID)
		}
		attachments, attErr := loadMessageAttachmentsTx(ctx, tx, sessionID, msgIDs)
		if attErr != nil {
			return TranscriptPage{}, attErr
		}
		if len(attachments) > 0 {
			byMsg := make(map[string][]Attachment)
			for _, a := range attachments {
				if a.State == AttachmentStateBound {
					byMsg[a.MessageID] = append(byMsg[a.MessageID], a)
				}
			}
			for i := range messages {
				if bound := byMsg[messages[i].MessageID]; len(bound) > 0 {
					messages[i].Attachments = bound
				}
			}
		}
	}

	var latestSeq int64
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(sequence), 0)
		FROM events
		WHERE session_id = ?
	`, sessionID).Scan(&latestSeq); err != nil {
		return TranscriptPage{}, err
	}

	runIDs := correlatedAssistantRunIDs(messages)
	eventsByRun := make(map[string][]Event, len(runIDs))
	if len(runIDs) > 0 {
		query, args := pageRunEventsQuery(sessionID, runIDs)
		evRows, err := tx.QueryContext(ctx, query, args...)
		if err != nil {
			return TranscriptPage{}, err
		}
		for evRows.Next() {
			var ev Event
			if err := evRows.Scan(
				&ev.EventID,
				&ev.SessionID,
				&ev.RunID,
				&ev.TraceID,
				&ev.Sequence,
				&ev.Type,
				&ev.PayloadJSON,
				&ev.CreatedAt,
			); err != nil {
				_ = evRows.Close()
				return TranscriptPage{}, err
			}
			if ev.RunID.Valid && ev.RunID.String != "" {
				eventsByRun[ev.RunID.String] = append(eventsByRun[ev.RunID.String], ev)
			}
		}
		if err := evRows.Err(); err != nil {
			_ = evRows.Close()
			return TranscriptPage{}, err
		}
		if err := evRows.Close(); err != nil {
			return TranscriptPage{}, err
		}
	}

	return TranscriptPage{
		Messages:            messages,
		EventsByRun:         eventsByRun,
		LatestEventSequence: latestSeq,
	}, nil
}

// correlatedAssistantRunIDs returns the distinct run IDs whose bidirectional
// run/message ownership was proven by scanHistoryPage (message.RunState != nil).
// An inconsistent legacy link whose RunState was omitted never receives events
// belonging to another run.
func correlatedAssistantRunIDs(messages []Message) []string {
	seen := make(map[string]struct{}, len(messages))
	out := make([]string, 0, len(messages))
	for _, msg := range messages {
		if msg.Role != "assistant" || msg.RunState == nil || msg.RunID == "" {
			continue
		}
		if _, dup := seen[msg.RunID]; dup {
			continue
		}
		seen[msg.RunID] = struct{}{}
		out = append(out, msg.RunID)
	}
	return out
}

func pageRunEventsQuery(sessionID string, runIDs []string) (string, []any) {
	placeholders := strings.TrimRight(strings.Repeat("?,", len(runIDs)), ",")
	// Order by (run_id, sequence) rather than sequence alone so SQLite walks
	// idx_events_session_run_seq with one index seek per page run instead of
	// walking idx_events_replay across the entire session history to avoid a
	// sort. Each EventsByRun[runID] slice is still strictly sequence-ordered.
	query := `
		SELECT id, session_id, run_id, trace_id, sequence, type, payload_json, created_at
		FROM events
		WHERE session_id = ?
		  AND run_id IS NOT NULL
		  AND run_id IN (` + placeholders + `)
		ORDER BY run_id ASC, sequence ASC
	`
	args := make([]any, 0, len(runIDs)+1)
	args = append(args, sessionID)
	for _, runID := range runIDs {
		args = append(args, runID)
	}
	return query, args
}
