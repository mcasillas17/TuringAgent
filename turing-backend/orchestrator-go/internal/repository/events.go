package repository

import (
	"context"
	"database/sql"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

type Event struct {
	EventID     string
	SessionID   string
	RunID       sql.NullString
	TraceID     string
	Sequence    int64
	Type        string
	PayloadJSON string
	CreatedAt   string
}

type AppendEventInput struct {
	SessionID   string
	RunID       string
	TraceID     string
	Type        string
	PayloadJSON string
}

type ReplayResult struct {
	Events                []Event
	LatestSequence        int64
	PrunedThroughSequence int64
	GapDetected           bool
}

// nextEventSequenceTx allocates the strictly monotonic next event sequence for
// sessionID, taking the maximum of live events and sessions.event_sequence_high_water
// so retention pruning can never cause sequence reuse even if every historical
// event in a session was pruned.
func nextEventSequenceTx(ctx context.Context, tx *sql.Tx, sessionID string) (int64, error) {
	latest, err := latestEventSequenceTx(ctx, tx, sessionID)
	if err != nil {
		return 0, err
	}
	next := latest + 1
	if _, err := tx.ExecContext(ctx, `
		UPDATE sessions
		SET event_sequence_high_water = MAX(event_sequence_high_water, ?)
		WHERE id = ?
	`, next, sessionID); err != nil {
		return 0, err
	}
	return next, nil
}

// latestEventSequenceTx returns the authoritative latest sequence ever
// assigned to sessionID, combining live events with the durable high-water
// mark preserved across TUR-017 retention pruning.
func latestEventSequenceTx(ctx context.Context, q rowQuerier, sessionID string) (int64, error) {
	var latest int64
	if err := q.QueryRowContext(ctx, `
		SELECT MAX(
			COALESCE((SELECT MAX(e.sequence) FROM events e WHERE e.session_id = ?), 0),
			COALESCE((SELECT s.event_sequence_high_water FROM sessions s WHERE s.id = ?), 0)
		)
	`, sessionID, sessionID).Scan(&latest); err != nil {
		return 0, err
	}
	return latest, nil
}

func (r *Repository) AppendEvent(ctx context.Context, input AppendEventInput) (Event, error) {
	createdAt := now()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Event{}, err
	}
	defer func() { _ = tx.Rollback() }()
	next, err := nextEventSequenceTx(ctx, tx, input.SessionID)
	if err != nil {
		return Event{}, err
	}
	event := Event{EventID: ids.New("evt"), SessionID: input.SessionID, TraceID: input.TraceID, Sequence: next, Type: input.Type, PayloadJSON: input.PayloadJSON, CreatedAt: createdAt}
	var runID any
	if input.RunID != "" {
		event.RunID = sql.NullString{String: input.RunID, Valid: true}
		runID = input.RunID
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO events (id, session_id, run_id, trace_id, sequence, type, payload_json, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, event.EventID, event.SessionID, runID, event.TraceID, event.Sequence, event.Type, event.PayloadJSON, event.CreatedAt); err != nil {
		return Event{}, err
	}
	if err := tx.Commit(); err != nil {
		return Event{}, err
	}
	return event, nil
}

func (r *Repository) ReplayEvents(ctx context.Context, sessionID string, afterSequence int64, limit int) ([]Event, int64, error) {
	res, err := r.ReplayEventsWithGap(ctx, sessionID, afterSequence, limit)
	if err != nil {
		return nil, 0, err
	}
	return res.Events, res.LatestSequence, nil
}

// ReplayEventsWithGap replays persisted session events strictly after
// afterSequence inside a single read snapshot, detecting TUR-017 retention
// gaps whenever afterSequence falls behind the session's pruned-through
// sequence watermark. When a gap exists, Events is empty and GapDetected is
// true so callers explicitly resync rather than silently omitting history.
func (r *Repository) ReplayEventsWithGap(ctx context.Context, sessionID string, afterSequence int64, limit int) (ReplayResult, error) {
	if limit <= 0 || limit > 500 {
		limit = 500
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return ReplayResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var highWater, prunedThrough int64
	err = tx.QueryRowContext(ctx, `
		SELECT event_sequence_high_water, events_pruned_through_sequence
		FROM sessions
		WHERE id = ? AND deletion_state = 'active'
	`, sessionID).Scan(&highWater, &prunedThrough)
	if err != nil {
		if err == sql.ErrNoRows {
			return ReplayResult{}, ErrSessionNotFound
		}
		return ReplayResult{}, err
	}

	var maxLive int64
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(sequence), 0)
		FROM events
		WHERE session_id = ?
	`, sessionID).Scan(&maxLive); err != nil {
		return ReplayResult{}, err
	}
	latest := max(maxLive, highWater)

	if prunedThrough > 0 && afterSequence < prunedThrough {
		return ReplayResult{
			LatestSequence:        latest,
			PrunedThroughSequence: prunedThrough,
			GapDetected:           true,
		}, nil
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT id, session_id, run_id, trace_id, sequence, type, payload_json, created_at
		FROM events
		WHERE session_id = ? AND sequence > ?
		ORDER BY sequence
		LIMIT ?
	`, sessionID, afterSequence, limit)
	if err != nil {
		return ReplayResult{}, err
	}
	defer func() { _ = rows.Close() }()
	var events []Event
	for rows.Next() {
		var event Event
		if err := rows.Scan(&event.EventID, &event.SessionID, &event.RunID, &event.TraceID, &event.Sequence, &event.Type, &event.PayloadJSON, &event.CreatedAt); err != nil {
			return ReplayResult{}, err
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return ReplayResult{}, err
	}
	return ReplayResult{
		Events:                events,
		LatestSequence:        latest,
		PrunedThroughSequence: prunedThrough,
	}, nil
}

func (r *Repository) ListLatestSessionUpdatedEvents(ctx context.Context, limit int) ([]Event, error) {
	if limit <= 0 || limit > 50 {
		limit = 50
	}
	query := `
		WITH page AS (
			SELECT id, updated_at
			FROM sessions
			WHERE deletion_state = 'active' AND kind = 'chat'
			ORDER BY ` + sqliteTimestampNanos("updated_at") + ` DESC, id DESC
			LIMIT ?
		),
		latest AS (
			SELECT e.session_id, MAX(e.sequence) AS sequence
			FROM events e
			JOIN page ON page.id = e.session_id
			WHERE e.type = 'session.updated'
			GROUP BY e.session_id
		)
		SELECT e.id, e.session_id, e.run_id, e.trace_id, e.sequence, e.type, e.payload_json, e.created_at
		FROM events e
		JOIN latest
			ON latest.session_id = e.session_id
			AND latest.sequence = e.sequence
		JOIN page ON page.id = e.session_id
		ORDER BY ` + sqliteTimestampNanos("page.updated_at") + ` DESC, page.id DESC
	`
	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var events []Event
	for rows.Next() {
		var event Event
		if err := rows.Scan(
			&event.EventID,
			&event.SessionID,
			&event.RunID,
			&event.TraceID,
			&event.Sequence,
			&event.Type,
			&event.PayloadJSON,
			&event.CreatedAt,
		); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}
