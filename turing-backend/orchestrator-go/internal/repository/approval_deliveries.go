package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

const (
	ApprovalDeliveryPending    = "pending"
	ApprovalDeliverySent       = "sent"
	ApprovalDeliveryDelivered  = "delivered"
	ApprovalDeliverySuperseded = "superseded"
	ApprovalDeliveryGone       = "gone"
)

// ApprovalDeliveryKey is the exact waiter identity for one committed approval
// decision (TUR-024).
type ApprovalDeliveryKey struct {
	ApprovalID   string
	RunID        string
	AssignmentID string
	Attempt      int
	StateVersion int64
}

// ApprovalDeliveryRecord is one durable row of the approval_deliveries ledger
// joined with live approvals and agent_runs state so the runtime can validate
// freshness and fetch the live approval token without persisting tokens in the
// ledger itself.
type ApprovalDeliveryRecord struct {
	Key                       ApprovalDeliveryKey
	Generation                int64
	ApprovalStatus            string
	DeliveryStatus            string
	ApprovalToken             string
	ApprovalExpiresAt         string
	CurrentApprovalStatus     string
	CurrentRunStatus          string
	CurrentRunStateVersion    int64
	CurrentRunExecutionActive bool
	CurrentRunAttemptID       string
	FailedAttempts            int
	DeferredCount             int
	LastErrorCode             string
	CreatedAt                 string
	UpdatedAt                 string
	LastSentAt                string
	DeliveredAt               string
}

func runAttemptNumberTx(ctx context.Context, q rowQuerier, runID string, attemptID string) (int, error) {
	if attemptID != "" {
		var attempt int
		err := q.QueryRowContext(ctx, `
			SELECT CASE WHEN COUNT(*) = 1 THEN MAX(j.attempt) ELSE 0 END
			FROM jobs j
			WHERE j.run_id = ? AND j.assignment_attempt_id = ?
		`, runID, attemptID).Scan(&attempt)
		if err != nil {
			return 0, err
		}
		if attempt > 0 {
			return attempt, nil
		}
	}
	var fallback int
	if err := q.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(attempt), 0) FROM jobs WHERE run_id = ?
	`, runID).Scan(&fallback); err != nil {
		return 0, err
	}
	if fallback < 0 {
		fallback = 0
	}
	return fallback, nil
}

// upsertApprovalDeliveryTx records or supersedes the single coalesced delivery
// row for key.ApprovalID inside the same transaction that commits the approval
// decision (TUR-024 / F21). A newer state_version (or a different status at
// the same version) replaces the payload and bumps generation so any older
// in-flight attempt can never modify or complete the newer delivery.
func upsertApprovalDeliveryTx(ctx context.Context, tx *sql.Tx, key ApprovalDeliveryKey, approvalStatus string, at string) (int64, error) {
	if key.ApprovalID == "" || key.RunID == "" || key.StateVersion < 1 {
		return 0, errors.New("approval delivery key is incomplete")
	}
	if at == "" {
		at = now()
	}
	attempt := key.Attempt
	if attempt <= 0 {
		var err error
		attempt, err = runAttemptNumberTx(ctx, tx, key.RunID, key.AssignmentID)
		if err != nil {
			return 0, err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO approval_deliveries (
			approval_id, run_id, assignment_id, attempt, state_version,
			generation, approval_status, delivery_status,
			failed_attempts, deferred_count, last_error_code,
			created_at, updated_at, last_sent_at, delivered_at
		) VALUES (?, ?, ?, ?, ?, 1, ?, 'pending', 0, 0, NULL, ?, ?, NULL, NULL)
		ON CONFLICT(approval_id) DO UPDATE SET
			run_id = excluded.run_id,
			assignment_id = excluded.assignment_id,
			attempt = excluded.attempt,
			state_version = excluded.state_version,
			generation = approval_deliveries.generation + 1,
			approval_status = excluded.approval_status,
			delivery_status = 'pending',
			failed_attempts = 0,
			deferred_count = 0,
			last_error_code = NULL,
			updated_at = excluded.updated_at,
			last_sent_at = NULL,
			delivered_at = NULL
		WHERE excluded.state_version > approval_deliveries.state_version
			OR (excluded.state_version = approval_deliveries.state_version
				AND excluded.approval_status <> approval_deliveries.approval_status)
	`, key.ApprovalID, key.RunID, key.AssignmentID, attempt, key.StateVersion, approvalStatus, at, at); err != nil {
		return 0, err
	}
	var generation int64
	if err := tx.QueryRowContext(ctx, `SELECT generation FROM approval_deliveries WHERE approval_id = ?`, key.ApprovalID).Scan(&generation); err != nil {
		return 0, err
	}
	return generation, nil
}

// markApprovalDeliveryConfirmedTx marks an approved delivery as durably
// confirmed once the matching waiter resumes the run or consumes the approval.
func markApprovalDeliveryConfirmedTx(ctx context.Context, tx *sql.Tx, approvalID string, maxStateVersion int64, at string) error {
	if approvalID == "" {
		return nil
	}
	if at == "" {
		at = now()
	}
	_, err := tx.ExecContext(ctx, `
		UPDATE approval_deliveries
		SET delivery_status = 'delivered',
			delivered_at = COALESCE(delivered_at, ?),
			updated_at = ?,
			last_error_code = NULL
		WHERE approval_id = ?
			AND approval_status = 'approved'
			AND state_version <= ?
			AND delivery_status IN ('pending', 'sent')
	`, at, at, approvalID, maxStateVersion)
	return err
}

// supersedeRunApprovalDeliveriesTx supersedes any deliverable ledger entries
// for runID computed against an older state_version when the run moves to a
// non-active lifecycle or clears ownership. Bumping generation ensures any
// in-flight delivery attempt for the old version cannot overwrite the row.
func supersedeRunApprovalDeliveriesTx(ctx context.Context, tx *sql.Tx, runID string, newStateVersion int64, at string) error {
	if runID == "" || newStateVersion < 1 {
		return nil
	}
	if at == "" {
		at = now()
	}
	_, err := tx.ExecContext(ctx, `
		UPDATE approval_deliveries
		SET delivery_status = 'superseded',
			generation = generation + 1,
			updated_at = ?
		WHERE run_id = ?
			AND state_version < ?
			AND delivery_status IN ('pending', 'sent')
	`, at, runID, newStateVersion)
	return err
}

const approvalDeliverySelectColumns = `
	SELECT d.approval_id, d.run_id, d.assignment_id, d.attempt, d.state_version,
		d.generation, d.approval_status, d.delivery_status,
		COALESCE(a.approval_token, ''), a.expires_at, a.status,
		r.status, r.state_version, r.execution_active, COALESCE(r.execution_attempt_id, ''),
		d.failed_attempts, d.deferred_count, COALESCE(d.last_error_code, ''),
		d.created_at, d.updated_at, COALESCE(d.last_sent_at, ''), COALESCE(d.delivered_at, '')
	FROM approval_deliveries d
	JOIN approvals a ON a.id = d.approval_id
	JOIN agent_runs r ON r.id = d.run_id
`

func scanApprovalDelivery(scanner interface{ Scan(...any) error }) (ApprovalDeliveryRecord, error) {
	var rec ApprovalDeliveryRecord
	err := scanner.Scan(
		&rec.Key.ApprovalID,
		&rec.Key.RunID,
		&rec.Key.AssignmentID,
		&rec.Key.Attempt,
		&rec.Key.StateVersion,
		&rec.Generation,
		&rec.ApprovalStatus,
		&rec.DeliveryStatus,
		&rec.ApprovalToken,
		&rec.ApprovalExpiresAt,
		&rec.CurrentApprovalStatus,
		&rec.CurrentRunStatus,
		&rec.CurrentRunStateVersion,
		&rec.CurrentRunExecutionActive,
		&rec.CurrentRunAttemptID,
		&rec.FailedAttempts,
		&rec.DeferredCount,
		&rec.LastErrorCode,
		&rec.CreatedAt,
		&rec.UpdatedAt,
		&rec.LastSentAt,
		&rec.DeliveredAt,
	)
	return rec, err
}

func (r *Repository) GetApprovalDelivery(ctx context.Context, approvalID string) (ApprovalDeliveryRecord, error) {
	return scanApprovalDelivery(r.db.QueryRowContext(ctx, approvalDeliverySelectColumns+`WHERE d.approval_id = ?`, approvalID))
}

// ListDeliverableApprovalDeliveries returns pending approval deliveries plus
// unconfirmed 'sent' approved deliveries whose last_sent_at is at or before
// redeliverSentBefore, ordered oldest-updated first.
func (r *Repository) ListDeliverableApprovalDeliveries(ctx context.Context, redeliverSentBefore time.Time, limit int) ([]ApprovalDeliveryRecord, error) {
	return r.listDeliverableApprovalDeliveries(ctx, nil, redeliverSentBefore, limit)
}

// ListDeliverableApprovalDeliveriesForRuns scopes deliverable lookup to a set
// of live run IDs owned by one worker (heartbeat / connect recovery).
func (r *Repository) ListDeliverableApprovalDeliveriesForRuns(ctx context.Context, runIDs []string, redeliverSentBefore time.Time, limit int) ([]ApprovalDeliveryRecord, error) {
	if len(runIDs) == 0 {
		return nil, nil
	}
	return r.listDeliverableApprovalDeliveries(ctx, runIDs, redeliverSentBefore, limit)
}

func (r *Repository) listDeliverableApprovalDeliveries(ctx context.Context, runIDs []string, redeliverSentBefore time.Time, limit int) ([]ApprovalDeliveryRecord, error) {
	if limit <= 0 {
		limit = 100
	}
	var whereRun string
	args := make([]any, 0, len(runIDs)+2)
	if len(runIDs) > 0 {
		placeholders := make([]string, len(runIDs))
		for i, runID := range runIDs {
			placeholders[i] = "?"
			args = append(args, runID)
		}
		whereRun = `d.run_id IN (` + strings.Join(placeholders, ",") + `) AND `
	}
	args = append(args, redeliverSentBefore.UTC().UnixNano(), limit)
	rows, err := r.db.QueryContext(ctx, approvalDeliverySelectColumns+`
		WHERE `+whereRun+`(d.delivery_status = 'pending'
			OR (d.delivery_status = 'sent' AND d.approval_status = 'approved'
				AND (d.last_sent_at IS NULL OR d.last_sent_at = '' OR `+sqliteTimestampNanos("d.last_sent_at")+` <= ?)))
		ORDER BY d.updated_at ASC, d.approval_id ASC
		LIMIT ?
	`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var records []ApprovalDeliveryRecord
	for rows.Next() {
		rec, err := scanApprovalDelivery(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, rec)
	}
	return records, rows.Err()
}

// MarkApprovalDeliverySent transitions an approved delivery to 'sent' after
// stream.Send succeeds, fenced by (approval_id, generation, state_version).
func (r *Repository) MarkApprovalDeliverySent(ctx context.Context, approvalID string, generation int64, stateVersion int64) (bool, error) {
	ts := now()
	res, err := r.db.ExecContext(ctx, `
		UPDATE approval_deliveries
		SET delivery_status = 'sent',
			last_sent_at = ?,
			updated_at = ?,
			last_error_code = NULL
		WHERE approval_id = ?
			AND generation = ?
			AND state_version = ?
			AND delivery_status IN ('pending', 'sent')
	`, ts, ts, approvalID, generation, stateVersion)
	if err != nil {
		return false, err
	}
	changed, err := res.RowsAffected()
	return changed == 1, err
}

// MarkApprovalDeliveryDelivered marks a delivery as durably delivered, fenced
// by (approval_id, generation, state_version).
func (r *Repository) MarkApprovalDeliveryDelivered(ctx context.Context, approvalID string, generation int64, stateVersion int64) (bool, error) {
	ts := now()
	res, err := r.db.ExecContext(ctx, `
		UPDATE approval_deliveries
		SET delivery_status = 'delivered',
			delivered_at = COALESCE(delivered_at, ?),
			updated_at = ?,
			last_error_code = NULL
		WHERE approval_id = ?
			AND generation = ?
			AND state_version = ?
			AND delivery_status IN ('pending', 'sent')
	`, ts, ts, approvalID, generation, stateVersion)
	if err != nil {
		return false, err
	}
	changed, err := res.RowsAffected()
	return changed == 1, err
}

// DeferApprovalDelivery records a F21 deferral (no matching waiter currently
// connected). It increments deferred_count and NEVER increments failed_attempts.
func (r *Repository) DeferApprovalDelivery(ctx context.Context, approvalID string, generation int64, stateVersion int64) (bool, error) {
	ts := now()
	res, err := r.db.ExecContext(ctx, `
		UPDATE approval_deliveries
		SET deferred_count = deferred_count + 1,
			updated_at = ?
		WHERE approval_id = ?
			AND generation = ?
			AND state_version = ?
			AND delivery_status IN ('pending', 'sent')
	`, ts, approvalID, generation, stateVersion)
	if err != nil {
		return false, err
	}
	changed, err := res.RowsAffected()
	return changed == 1, err
}

// RecordApprovalDeliveryFailure records a real transport send failure, fenced
// by (approval_id, generation, state_version). errorCode is an internal typed
// code, never untrusted text.
func (r *Repository) RecordApprovalDeliveryFailure(ctx context.Context, approvalID string, generation int64, stateVersion int64, errorCode string) (bool, error) {
	ts := now()
	res, err := r.db.ExecContext(ctx, `
		UPDATE approval_deliveries
		SET failed_attempts = failed_attempts + 1,
			last_error_code = ?,
			updated_at = ?
		WHERE approval_id = ?
			AND generation = ?
			AND state_version = ?
			AND delivery_status IN ('pending', 'sent')
	`, nullableText(errorCode), ts, approvalID, generation, stateVersion)
	if err != nil {
		return false, err
	}
	changed, err := res.RowsAffected()
	return changed == 1, err
}

// MarkApprovalDeliverySuperseded closes an obsolete delivery whose generation
// and state_version still match.
func (r *Repository) MarkApprovalDeliverySuperseded(ctx context.Context, approvalID string, generation int64, stateVersion int64) (bool, error) {
	ts := now()
	res, err := r.db.ExecContext(ctx, `
		UPDATE approval_deliveries
		SET delivery_status = 'superseded',
			updated_at = ?
		WHERE approval_id = ?
			AND generation = ?
			AND state_version = ?
			AND delivery_status IN ('pending', 'sent')
	`, ts, approvalID, generation, stateVersion)
	if err != nil {
		return false, err
	}
	changed, err := res.RowsAffected()
	return changed == 1, err
}

// MarkApprovalDeliveryGone writes a content-free F21 drop record when the
// target waiter can permanently never receive the decision.
func (r *Repository) MarkApprovalDeliveryGone(ctx context.Context, approvalID string, generation int64, stateVersion int64, reasonCode string) (bool, error) {
	ts := now()
	res, err := r.db.ExecContext(ctx, `
		UPDATE approval_deliveries
		SET delivery_status = 'gone',
			last_error_code = ?,
			updated_at = ?
		WHERE approval_id = ?
			AND generation = ?
			AND state_version = ?
			AND delivery_status IN ('pending', 'sent')
	`, nullableText(reasonCode), ts, approvalID, generation, stateVersion)
	if err != nil {
		return false, err
	}
	changed, err := res.RowsAffected()
	return changed == 1, err
}

// ListExpiredApprovalIDs returns up to limit expired approvals that still gate
// live work: pending approvals, plus approved approvals whose tool call is
// still open (or absent). An approved approval left behind by a read-only tool
// call that already failed before consumption (e.g. blocked domain on
// web.fetch) is intentionally excluded so sweeping expiry never fails a
// healthy continuing run.
func (r *Repository) ListExpiredApprovalIDs(ctx context.Context, atTime time.Time, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT a.id
		FROM approvals a
		JOIN agent_runs r ON r.id = a.run_id
		LEFT JOIN tool_calls tc ON tc.id = a.tool_call_id AND tc.run_id = a.run_id
		WHERE (
				a.status = 'pending'
				OR (a.status = 'approved' AND (a.tool_call_id IS NULL OR tc.status IN ('requested', 'allowed', 'approval_required')))
			)
			AND r.status IN ('waiting_approval', 'running', 'recovering')
			AND `+sqliteTimestampNanos("a.expires_at")+` <= ?
		ORDER BY `+sqliteTimestampNanos("a.expires_at")+` ASC, a.id ASC
		LIMIT ?
	`, atTime.UTC().UnixNano(), limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
