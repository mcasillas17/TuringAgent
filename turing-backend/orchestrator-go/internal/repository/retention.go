package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
)

const (
	// MaxRetentionDays caps every per-category retention window at 10 years.
	// Zero disables pruning for that category (preserve indefinitely — default).
	MaxRetentionDays = 3650

	// DefaultRetentionBatchLimit bounds rows pruned or compacted per category
	// on each maintenance tick so sweeps never monopolize SQLite's single writer.
	DefaultRetentionBatchLimit = 200
	MinRetentionBatchLimit     = 10
	MaxRetentionBatchLimit     = 1000
)

// RetentionServerSettings holds orchestrator-owned bounded retention policies
// (TUR-017). Every *_Days field defaults to 0 (preserve indefinitely) so
// defaults never delete data silently out of the box.
type RetentionServerSettings struct {
	EventsDays             int   `json:"eventsDays"`
	AuditDays              int   `json:"auditDays"`
	ToolResultsDays        int   `json:"toolResultsDays"`
	RejectedCandidatesDays int   `json:"rejectedCandidatesDays"`
	ChannelEnvelopesDays   int   `json:"channelEnvelopesDays"`
	TrashDays              int   `json:"trashDays"`
	BatchLimit             int   `json:"batchLimit"`
	Revision               int64 `json:"-"`
	Unavailable            bool  `json:"-"`
}

func (s RetentionServerSettings) AnyEnabled() bool {
	return s.EventsDays > 0 ||
		s.AuditDays > 0 ||
		s.ToolResultsDays > 0 ||
		s.RejectedCandidatesDays > 0 ||
		s.ChannelEnvelopesDays > 0 ||
		s.TrashDays > 0
}

func (s RetentionServerSettings) equalValues(other RetentionServerSettings) bool {
	return s.EventsDays == other.EventsDays &&
		s.AuditDays == other.AuditDays &&
		s.ToolResultsDays == other.ToolResultsDays &&
		s.RejectedCandidatesDays == other.RejectedCandidatesDays &&
		s.ChannelEnvelopesDays == other.ChannelEnvelopesDays &&
		s.TrashDays == other.TrashDays &&
		s.BatchLimit == other.BatchLimit
}

func (s RetentionServerSettings) changedFields(other RetentionServerSettings) []string {
	var fields []string
	if s.EventsDays != other.EventsDays {
		fields = append(fields, "events_days")
	}
	if s.AuditDays != other.AuditDays {
		fields = append(fields, "audit_days")
	}
	if s.ToolResultsDays != other.ToolResultsDays {
		fields = append(fields, "tool_results_days")
	}
	if s.RejectedCandidatesDays != other.RejectedCandidatesDays {
		fields = append(fields, "rejected_candidates_days")
	}
	if s.ChannelEnvelopesDays != other.ChannelEnvelopesDays {
		fields = append(fields, "channel_envelopes_days")
	}
	if s.TrashDays != other.TrashDays {
		fields = append(fields, "trash_days")
	}
	if s.BatchLimit != other.BatchLimit {
		fields = append(fields, "batch_limit")
	}
	return fields
}

func ValidateRetentionServerSettings(s RetentionServerSettings) error {
	for _, field := range []struct {
		name string
		val  int
	}{
		{"events_days", s.EventsDays},
		{"audit_days", s.AuditDays},
		{"tool_results_days", s.ToolResultsDays},
		{"rejected_candidates_days", s.RejectedCandidatesDays},
		{"channel_envelopes_days", s.ChannelEnvelopesDays},
		{"trash_days", s.TrashDays},
	} {
		if field.val < 0 || field.val > MaxRetentionDays {
			return fmt.Errorf("%w: %s must be between 0 and %d", ErrServerSettingsInvalid, field.name, MaxRetentionDays)
		}
	}
	if s.BatchLimit < MinRetentionBatchLimit || s.BatchLimit > MaxRetentionBatchLimit {
		return fmt.Errorf("%w: batch_limit must be between %d and %d", ErrServerSettingsInvalid, MinRetentionBatchLimit, MaxRetentionBatchLimit)
	}
	return nil
}

// PrunableAuditActions is the closed allowlist of high-volume operational trace
// audit actions that TUR-017 audit retention may prune once older than
// audit_days. Every security, auth, device, approval, consent, deletion,
// sensitivity, settings, retention, key-custody, and future unknown action is
// immutable by default and is never pruned.
var PrunableAuditActions = []string{
	"channel.delivery.dropped",
	"channel.delivery.gone",
	"channel.delivery.sent",
	"channel.delivery.uncertain",
	"channel.inbound.accepted",
	"channel.inbound.rejected",
	"inbound_mcp.tool.called",
	"inbound_mcp.tool.denied",
	"tool.call.after",
	"tool.call.before",
	"webhook.triggered",
}

// IsImmutableAuditAction reports whether action belongs to the immutable
// evidence boundary that bounded audit retention must never delete.
func IsImmutableAuditAction(action string) bool {
	return !slices.Contains(PrunableAuditActions, action)
}

// RetentionSweepReport summarizes one bounded retention pass (strictly
// content-free counts and timing).
type RetentionSweepReport struct {
	EventsPruned             int64
	AuditPruned              int64
	ToolResultsCompacted     int64
	RejectedCandidatesPruned int64
	ChannelEnvelopesPruned   int64
	TrashPruned              int64
	SweptAt                  time.Time
	Duration                 time.Duration
}

func (r RetentionSweepReport) TotalPruned() int64 {
	return r.EventsPruned +
		r.AuditPruned +
		r.ToolResultsCompacted +
		r.RejectedCandidatesPruned +
		r.ChannelEnvelopesPruned +
		r.TrashPruned
}

// SweepBoundedRetention runs one bounded, batched retention sweep across every
// enabled policy category. Categories set to 0 days are skipped completely so
// defaults preserve all data. Active/in-flight runs, pending approvals, live
// delegations, active deferred MCP operations, and deleting sessions are
// strictly excluded from every pass. When any rows are removed or compacted,
// one content-free `retention.sweep.completed` audit entry is recorded.
func (r *Repository) SweepBoundedRetention(ctx context.Context, nowTime time.Time, policy RetentionServerSettings) (RetentionSweepReport, error) {
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	} else {
		nowTime = nowTime.UTC()
	}
	started := time.Now()
	report := RetentionSweepReport{SweptAt: nowTime}
	if !policy.AnyEnabled() {
		report.Duration = time.Since(started)
		return report, nil
	}
	batchLimit := policy.BatchLimit
	if batchLimit < MinRetentionBatchLimit || batchLimit > MaxRetentionBatchLimit {
		batchLimit = DefaultRetentionBatchLimit
	}

	var errs []error
	if policy.EventsDays > 0 {
		n, err := r.pruneOldEventsBatch(ctx, nowTime.Add(-time.Duration(policy.EventsDays)*24*time.Hour), batchLimit)
		if err != nil {
			errs = append(errs, fmt.Errorf("prune events: %w", err))
		} else {
			report.EventsPruned = n
		}
	}
	if policy.AuditDays > 0 {
		n, err := r.pruneOldAuditBatch(ctx, nowTime.Add(-time.Duration(policy.AuditDays)*24*time.Hour), batchLimit)
		if err != nil {
			errs = append(errs, fmt.Errorf("prune audit logs: %w", err))
		} else {
			report.AuditPruned = n
		}
	}
	if policy.ToolResultsDays > 0 {
		n, err := r.compactOldToolResultsBatch(ctx, nowTime.Add(-time.Duration(policy.ToolResultsDays)*24*time.Hour), batchLimit)
		if err != nil {
			errs = append(errs, fmt.Errorf("compact tool results: %w", err))
		} else {
			report.ToolResultsCompacted = n
		}
	}
	if policy.RejectedCandidatesDays > 0 {
		n, err := r.pruneRejectedMemoryCandidatesBatch(ctx, nowTime.Add(-time.Duration(policy.RejectedCandidatesDays)*24*time.Hour), batchLimit)
		if err != nil {
			errs = append(errs, fmt.Errorf("prune rejected memory candidates: %w", err))
		} else {
			report.RejectedCandidatesPruned = n
		}
	}
	if policy.ChannelEnvelopesDays > 0 {
		n, err := r.pruneChannelEnvelopesBatch(ctx, nowTime.Add(-time.Duration(policy.ChannelEnvelopesDays)*24*time.Hour), batchLimit)
		if err != nil {
			errs = append(errs, fmt.Errorf("prune channel envelopes: %w", err))
		} else {
			report.ChannelEnvelopesPruned = n
		}
	}
	if policy.TrashDays > 0 {
		n, err := r.pruneTrashBatch(ctx, nowTime.Add(-time.Duration(policy.TrashDays)*24*time.Hour), batchLimit)
		if err != nil {
			errs = append(errs, fmt.Errorf("prune trash: %w", err))
		} else {
			report.TrashPruned = n
		}
	}

	report.Duration = time.Since(started)
	if report.TotalPruned() > 0 {
		// Coalesce immutable retention.sweep.completed audit rows to at most one
		// summary row per UTC day so enabled retention never causes unbounded
		// immutable audit_logs growth on its own (finding #22). Live per-sweep
		// counts remain visible via SettingsService RetentionSummary.
		dayStart := FormatTimestamp(time.Date(nowTime.Year(), nowTime.Month(), nowTime.Day(), 0, 0, 0, 0, time.UTC))
		var alreadyRecorded int
		if qErr := r.db.QueryRowContext(ctx, `
			SELECT COUNT(1) FROM audit_logs
			WHERE action = 'retention.sweep.completed' AND created_at >= ?
			LIMIT 1
		`, dayStart).Scan(&alreadyRecorded); qErr != nil {
			errs = append(errs, fmt.Errorf("check daily retention audit: %w", qErr))
		} else if alreadyRecorded == 0 {
			summary := fmt.Sprintf(
				"events=%d audit=%d tool_results=%d rejected_candidates=%d channel_envelopes=%d trash=%d",
				report.EventsPruned,
				report.AuditPruned,
				report.ToolResultsCompacted,
				report.RejectedCandidatesPruned,
				report.ChannelEnvelopesPruned,
				report.TrashPruned,
			)
			payload, err := json.Marshal(map[string]any{
				"status":                   "completed",
				"reason":                   summary,
				"durationMs":               report.Duration.Milliseconds(),
				"eventsPruned":             report.EventsPruned,
				"auditPruned":              report.AuditPruned,
				"toolResultsCompacted":     report.ToolResultsCompacted,
				"rejectedCandidatesPruned": report.RejectedCandidatesPruned,
				"channelEnvelopesPruned":   report.ChannelEnvelopesPruned,
				"trashPruned":              report.TrashPruned,
			})
			if err != nil {
				errs = append(errs, err)
			} else if err := r.RecordAudit(ctx, "", "system", "maintenance", "retention.sweep.completed", "retention", string(payload)); err != nil {
				errs = append(errs, fmt.Errorf("record retention audit: %w", err))
			}
		}
	}
	return report, errors.Join(errs...)
}

// protectedRunPredicateSQL matches any run that is active/in-flight, holds a
// pending approval, participates in an unjoined delegation, or owns an active
// deferred remote MCP operation.
const protectedRunPredicateSQL = `(
	r.status IN ('queued', 'running', 'waiting_approval', 'recovering')
	OR COALESCE(r.execution_active, 0) = 1
	OR EXISTS (SELECT 1 FROM approvals a WHERE a.run_id = r.id AND a.status = 'pending')
	OR EXISTS (SELECT 1 FROM delegations d WHERE (d.parent_run_id = r.id OR d.child_run_id = r.id) AND d.joined = 0)
	OR EXISTS (SELECT 1 FROM mcp_deferred_operations op WHERE op.parent_run_id = r.id AND op.status IN ('pending', 'working', 'cancel_requested'))
)`

// pruneOldEventsBatch prunes contiguous oldest prefixes of eligible events per
// active session and advances each affected session's durable high-water and
// pruned-through sequence watermarks inside the same transaction so replay
// callers receive an explicit resync_required signal instead of silent gaps.
func (r *Repository) pruneOldEventsBatch(ctx context.Context, cutoff time.Time, limit int) (int64, error) {
	cutoffStr := FormatTimestamp(cutoff.UTC())
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	// Select ONLY sessions that actually have at least one old event strictly
	// below their retention barrier (newest-of-cutoff, latest session.updated,
	// or protected run). Ordinary one-turn idle chats write session.updated at
	// seq 1 followed by run events at seq 2+; checking eb.sequence <= e.sequence
	// ensures zero false-positive idle sessions ever starve later sessions!
	sessRows, err := tx.QueryContext(ctx, `
		SELECT DISTINCT e.session_id
		FROM events e
		JOIN sessions s ON s.id = e.session_id
		WHERE s.deletion_state = 'active'
		  AND e.created_at < ?
		  AND NOT EXISTS (
			SELECT 1
			FROM events eb
			LEFT JOIN agent_runs r ON r.id = eb.run_id
			WHERE eb.session_id = e.session_id
			  AND eb.sequence <= e.sequence
			  AND (
				eb.created_at >= ?
				OR (
					eb.type = 'session.updated'
					AND eb.sequence = (
						SELECT MAX(e2.sequence) FROM events e2
						WHERE e2.session_id = e.session_id AND e2.type = 'session.updated'
					)
				)
				OR (r.id IS NOT NULL AND `+protectedRunPredicateSQL+`)
			  )
		  )
		ORDER BY e.session_id
		LIMIT ?
	`, cutoffStr, cutoffStr, limit)
	if err != nil {
		return 0, err
	}
	var sessionIDs []string
	for sessRows.Next() {
		var sid string
		if err := sessRows.Scan(&sid); err != nil {
			_ = sessRows.Close()
			return 0, err
		}
		sessionIDs = append(sessionIDs, sid)
	}
	if err := sessRows.Close(); err != nil {
		return 0, err
	}
	if err := sessRows.Err(); err != nil {
		return 0, err
	}

	var totalDeleted int64
	remaining := limit
	for _, sid := range sessionIDs {
		if remaining <= 0 {
			break
		}
		// Compute the session's current live max sequence BEFORE deleting so
		// event_sequence_high_water never moves backward.
		var sessionMaxSeq int64
		if err := tx.QueryRowContext(ctx, `
			SELECT COALESCE(MAX(sequence), 0) FROM events WHERE session_id = ?
		`, sid).Scan(&sessionMaxSeq); err != nil {
			return 0, err
		}
		if sessionMaxSeq == 0 {
			continue
		}

		// Preserve the latest session.updated event so SubscribeSessionUpdates
		// keeps serving each active session's sidebar snapshot.
		var latestUpdatedSeq sql.NullInt64
		if err := tx.QueryRowContext(ctx, `
			SELECT MAX(sequence)
			FROM events
			WHERE session_id = ? AND type = 'session.updated'
		`, sid).Scan(&latestUpdatedSeq); err != nil {
			return 0, err
		}

		// Find the earliest sequence in this session that MUST be retained
		// (newer than cutoff, latest session.updated, or belonging to a
		// protected active/pending-approval/live-delegation run). Only the
		// contiguous prefix strictly below this barrier is eligible, ensuring
		// zero internal sequence holes and an exact pruned_through watermark.
		var barrierSeq sql.NullInt64
		if err := tx.QueryRowContext(ctx, `
			SELECT MIN(e.sequence)
			FROM events e
			LEFT JOIN agent_runs r ON r.id = e.run_id
			WHERE e.session_id = ?
			  AND (
				e.created_at >= ?
				OR (? IS NOT NULL AND e.sequence = ?)
				OR (r.id IS NOT NULL AND `+protectedRunPredicateSQL+`)
			  )
		`, sid, cutoffStr, nullableInt64(latestUpdatedSeq), nullableInt64(latestUpdatedSeq)).Scan(&barrierSeq); err != nil {
			return 0, err
		}

		var rows *sql.Rows
		if barrierSeq.Valid {
			rows, err = tx.QueryContext(ctx, `
				SELECT id, sequence
				FROM events
				WHERE session_id = ? AND sequence < ? AND created_at < ?
				ORDER BY sequence ASC
				LIMIT ?
			`, sid, barrierSeq.Int64, cutoffStr, remaining)
		} else {
			rows, err = tx.QueryContext(ctx, `
				SELECT id, sequence
				FROM events
				WHERE session_id = ? AND created_at < ?
				ORDER BY sequence ASC
				LIMIT ?
			`, sid, cutoffStr, remaining)
		}
		if err != nil {
			return 0, err
		}
		var deleteIDs []string
		var maxDeletedSeq int64
		for rows.Next() {
			var id string
			var seq int64
			if err := rows.Scan(&id, &seq); err != nil {
				_ = rows.Close()
				return 0, err
			}
			deleteIDs = append(deleteIDs, id)
			if seq > maxDeletedSeq {
				maxDeletedSeq = seq
			}
		}
		if err := rows.Close(); err != nil {
			return 0, err
		}
		if err := rows.Err(); err != nil {
			return 0, err
		}
		if len(deleteIDs) == 0 {
			continue
		}

		placeholders := strings.Repeat("?,", len(deleteIDs))
		placeholders = placeholders[:len(placeholders)-1]
		args := make([]any, len(deleteIDs))
		for i, id := range deleteIDs {
			args[i] = id
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM events WHERE id IN (`+placeholders+`)`, args...)
		if err != nil {
			return 0, err
		}
		deleted, err := res.RowsAffected()
		if err != nil {
			return 0, err
		}
		if deleted > 0 {
			if _, err := tx.ExecContext(ctx, `
				UPDATE sessions
				SET event_sequence_high_water = MAX(event_sequence_high_water, ?),
				    events_pruned_through_sequence = MAX(events_pruned_through_sequence, ?)
				WHERE id = ?
			`, sessionMaxSeq, maxDeletedSeq, sid); err != nil {
				return 0, err
			}
			totalDeleted += deleted
			remaining -= int(deleted)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return totalDeleted, nil
}

func nullableInt64(v sql.NullInt64) any {
	if !v.Valid {
		return nil
	}
	return v.Int64
}

func (r *Repository) pruneOldAuditBatch(ctx context.Context, cutoff time.Time, limit int) (int64, error) {
	cutoffStr := FormatTimestamp(cutoff.UTC())
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	placeholders := strings.Repeat("?,", len(PrunableAuditActions))
	placeholders = placeholders[:len(placeholders)-1]
	args := make([]any, 0, len(PrunableAuditActions)+2)
	args = append(args, cutoffStr)
	for _, action := range PrunableAuditActions {
		args = append(args, action)
	}
	args = append(args, limit)

	res, err := tx.ExecContext(ctx, `
		DELETE FROM audit_logs
		WHERE rowid IN (
			SELECT al.rowid
			FROM audit_logs al
			WHERE al.created_at < ?
			  AND al.action IN (`+placeholders+`)
			  AND (
				al.correlation_id IS NULL
				OR NOT EXISTS (
					SELECT 1 FROM agent_runs r
					WHERE r.id = al.correlation_id AND `+protectedRunPredicateSQL+`
				)
			  )
			ORDER BY al.created_at ASC, al.rowid ASC
			LIMIT ?
		)
	`, args...)
	if err != nil {
		return 0, err
	}
	deleted, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return deleted, nil
}

// compactOldToolResultsBatch scrubs bulky args_json / result_summary payloads
// on old terminal tool_calls (plus matching tool steps and terminal deferred
// MCP operation payloads) while preserving tool_calls rows so approval foreign
// keys, flow taint, and telemetry aggregates stay intact.
func (r *Repository) compactOldToolResultsBatch(ctx context.Context, cutoff time.Time, limit int) (int64, error) {
	cutoffStr := FormatTimestamp(cutoff.UTC())
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	res1, err := tx.ExecContext(ctx, `
		UPDATE tool_calls
		SET result_summary = NULL,
		    args_json = '{}'
		WHERE id IN (
			SELECT tc.id
			FROM tool_calls tc
			JOIN agent_runs r ON r.id = tc.run_id
			JOIN sessions s ON s.id = r.session_id
			WHERE s.deletion_state = 'active'
			  AND tc.created_at < ?
			  AND (tc.result_summary IS NOT NULL OR tc.args_json <> '{}')
			  AND r.status IN ('completed', 'failed', 'cancelled')
			  AND NOT `+protectedRunPredicateSQL+`
			ORDER BY tc.created_at ASC, tc.id ASC
			LIMIT ?
		)
	`, cutoffStr, limit)
	if err != nil {
		return 0, err
	}
	n1, _ := res1.RowsAffected()

	remaining := limit - int(n1)
	var n2, n3 int64
	if remaining > 0 {
		res2, err := tx.ExecContext(ctx, `
			UPDATE agent_run_steps
			SET payload_json = NULL
			WHERE id IN (
				SELECT st.id
				FROM agent_run_steps st
				JOIN agent_runs r ON r.id = st.run_id
				JOIN sessions s ON s.id = r.session_id
				WHERE s.deletion_state = 'active'
				  AND st.kind = 'tool'
				  AND st.payload_json IS NOT NULL
				  AND st.created_at < ?
				  AND r.status IN ('completed', 'failed', 'cancelled')
				  AND NOT `+protectedRunPredicateSQL+`
				ORDER BY st.created_at ASC, st.id ASC
				LIMIT ?
			)
		`, cutoffStr, remaining)
		if err != nil {
			return 0, err
		}
		n2, _ = res2.RowsAffected()
		remaining -= int(n2)
	}
	if remaining > 0 {
		res3, err := tx.ExecContext(ctx, `
			UPDATE mcp_deferred_operations
			SET result_json = ''
			WHERE id IN (
				SELECT op.id
				FROM mcp_deferred_operations op
				JOIN agent_runs r ON r.id = op.parent_run_id
				JOIN sessions s ON s.id = op.session_id
				WHERE s.deletion_state = 'active'
				  AND op.result_json <> ''
				  AND op.status IN ('completed', 'failed', 'cancelled', 'unknown_outcome')
				  AND COALESCE(op.finished_at, op.updated_at) < ?
				  AND r.status IN ('completed', 'failed', 'cancelled')
				  AND NOT `+protectedRunPredicateSQL+`
				ORDER BY op.updated_at ASC, op.id ASC
				LIMIT ?
			)
		`, cutoffStr, remaining)
		if err != nil {
			return 0, err
		}
		n3, _ = res3.RowsAffected()
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return n1 + n2 + n3, nil
}

func (r *Repository) pruneRejectedMemoryCandidatesBatch(ctx context.Context, cutoff time.Time, limit int) (int64, error) {
	cutoffStr := FormatTimestamp(cutoff.UTC())
	rows, err := r.db.QueryContext(ctx, `
		SELECT c.id, c.source_session_id, c.inbox_path, COALESCE(va.expected_content_hash, '')
		FROM memory_candidates c
		JOIN sessions s ON s.id = c.source_session_id
		LEFT JOIN vault_artifacts va
		  ON va.session_id = c.source_session_id AND va.vault_path = c.inbox_path
		WHERE s.deletion_state = 'active'
		  AND c.state IN ('rejected', 'withdrawn')
		  AND c.decided_at IS NOT NULL
		  AND c.decided_at < ?
		  AND NOT EXISTS (
			SELECT 1 FROM agent_runs r
			WHERE r.session_id = c.source_session_id AND `+protectedRunPredicateSQL+`
		  )
		ORDER BY c.decided_at ASC, c.id ASC
		LIMIT ?
	`, cutoffStr, limit)
	if err != nil {
		return 0, err
	}
	type item struct {
		id, sessionID, inboxPath, expectedHash string
	}
	var items []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.id, &it.sessionID, &it.inboxPath, &it.expectedHash); err != nil {
			_ = rows.Close()
			return 0, err
		}
		items = append(items, it)
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(items) == 0 {
		return 0, nil
	}

	var deleted int64
	for _, it := range items {
		if ctx.Err() != nil {
			return deleted, ctx.Err()
		}
		// When a tracked inbox file is bound to this candidate, require
		// manifest-verified vault removal before deleting the candidate or its
		// vault_artifacts row so the file can never be orphaned on disk if the
		// vault is temporarily unavailable or removal fails (finding #14).
		if it.expectedHash != "" && it.inboxPath != "" {
			if r.memoryVault == nil {
				continue
			}
			if rmErr := r.memoryVault.RemoveInboxNote(ctx, retiredCandidateRemoval(it.inboxPath, it.expectedHash)); rmErr != nil {
				if !errors.Is(rmErr, memoryfiles.ErrStaleContent) {
					log.Printf("retention prune rejected candidate %s inbox file deferred: %v", it.id, rmErr)
					continue
				}
				// ErrStaleContent means the user edited the file on disk; drop
				// the rejected DB row without touching the user's edited file.
			}
		}
		tx, err := r.db.BeginTx(ctx, nil)
		if err != nil {
			return deleted, err
		}
		res, err := tx.ExecContext(ctx, `
			DELETE FROM memory_candidates
			WHERE id = ? AND state IN ('rejected', 'withdrawn') AND decided_at < ?
		`, it.id, cutoffStr)
		if err != nil {
			_ = tx.Rollback()
			return deleted, err
		}
		n, _ := res.RowsAffected()
		if n > 0 && it.inboxPath != "" {
			_, _ = tx.ExecContext(ctx, `
				DELETE FROM vault_artifacts
				WHERE session_id = ? AND vault_path = ?
			`, it.sessionID, it.inboxPath)
		}
		if err := tx.Commit(); err != nil {
			return deleted, err
		}
		deleted += n
	}
	return deleted, nil
}

func (r *Repository) pruneChannelEnvelopesBatch(ctx context.Context, cutoff time.Time, limit int) (int64, error) {
	cutoffStr := FormatTimestamp(cutoff.UTC())
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	res1, err := tx.ExecContext(ctx, `
		DELETE FROM channel_inbound_events
		WHERE rowid IN (
			SELECT cie.rowid
			FROM channel_inbound_events cie
			WHERE cie.created_at < ?
			  AND NOT EXISTS (
				SELECT 1 FROM agent_runs r
				WHERE r.id = cie.run_id AND `+protectedRunPredicateSQL+`
			  )
			ORDER BY cie.created_at ASC, cie.rowid ASC
			LIMIT ?
		)
	`, cutoffStr, limit)
	if err != nil {
		return 0, err
	}
	n1, _ := res1.RowsAffected()

	remaining := limit - int(n1)
	var n2 int64
	if remaining > 0 {
		res2, err := tx.ExecContext(ctx, `
			DELETE FROM channel_deliveries
			WHERE id IN (
				SELECT cd.id
				FROM channel_deliveries cd
				WHERE cd.status IN ('sent', 'dropped', 'gone', 'uncertain', 'expired')
				  AND cd.updated_at < ?
				  AND (
					cd.run_id IS NULL
					OR NOT EXISTS (
						SELECT 1 FROM agent_runs r
						WHERE r.id = cd.run_id AND `+protectedRunPredicateSQL+`
					)
				  )
				ORDER BY cd.updated_at ASC, cd.id ASC
				LIMIT ?
			)
		`, cutoffStr, remaining)
		if err != nil {
			return 0, err
		}
		n2, _ = res2.RowsAffected()
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return n1 + n2, nil
}

func (r *Repository) pruneTrashBatch(ctx context.Context, cutoff time.Time, limit int) (int64, error) {
	cutoffStr := FormatTimestamp(cutoff.UTC())
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	// 1. Completed session deletion receipts whose session is gone and that no
	// unfinished child deletion receipt still depends on.
	res1, err := tx.ExecContext(ctx, `
		DELETE FROM session_deletions
		WHERE session_id IN (
			SELECT sd.session_id
			FROM session_deletions sd
			WHERE sd.state = 'completed'
			  AND sd.deleted_at IS NOT NULL
			  AND sd.deleted_at < ?
			  AND NOT EXISTS (SELECT 1 FROM sessions s WHERE s.id = sd.session_id)
			  AND NOT EXISTS (
				SELECT 1 FROM session_deletions child
				WHERE child.parent_session_id = sd.session_id AND child.state <> 'completed'
			  )
			ORDER BY sd.deleted_at ASC, sd.session_id ASC
			LIMIT ?
		)
	`, cutoffStr, limit)
	if err != nil {
		return 0, err
	}
	n1, _ := res1.RowsAffected()
	remaining := limit - int(n1)

	// 2. Terminal approval delivery rows on finished runs.
	var n2, n3 int64
	if remaining > 0 {
		res2, err := tx.ExecContext(ctx, `
			DELETE FROM approval_deliveries
			WHERE approval_id IN (
				SELECT ad.approval_id
				FROM approval_deliveries ad
				JOIN agent_runs r ON r.id = ad.run_id
				WHERE ad.delivery_status IN ('delivered', 'superseded', 'gone')
				  AND ad.updated_at < ?
				  AND r.status IN ('completed', 'failed', 'cancelled')
				  AND NOT `+protectedRunPredicateSQL+`
				ORDER BY ad.updated_at ASC, ad.approval_id ASC
				LIMIT ?
			)
		`, cutoffStr, remaining)
		if err != nil {
			return 0, err
		}
		n2, _ = res2.RowsAffected()
		remaining -= int(n2)
	}

	// 3. Expired send_message_idempotency receipts for finished runs.
	if remaining > 0 {
		res3, err := tx.ExecContext(ctx, `
			DELETE FROM send_message_idempotency
			WHERE rowid IN (
				SELECT smi.rowid
				FROM send_message_idempotency smi
				JOIN agent_runs r ON r.id = smi.run_id
				WHERE smi.created_at < ?
				  AND r.status IN ('completed', 'failed', 'cancelled')
				  AND NOT `+protectedRunPredicateSQL+`
				ORDER BY smi.created_at ASC, smi.rowid ASC
				LIMIT ?
			)
		`, cutoffStr, remaining)
		if err != nil {
			return 0, err
		}
		n3, _ = res3.RowsAffected()
		remaining -= int(n3)
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	// 4. Expired skill quarantine rollback snapshots on disk (outside DB tx).
	var n4 int64
	if remaining > 0 && r.skillStore != nil {
		prunedFiles, err := r.skillStore.PruneExpiredRollbacks(cutoff, remaining)
		if err != nil {
			return n1 + n2 + n3, err
		}
		n4 = int64(prunedFiles)
	}
	return n1 + n2 + n3 + n4, nil
}
