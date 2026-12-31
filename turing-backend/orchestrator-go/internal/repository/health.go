package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/health"
)

// QueuePressure is the live local queue and execution snapshot read directly
// from SQLite. It carries only counts and durations — never content.
type QueuePressure struct {
	QueuedTotal         int64
	QueuedAttended      int64
	QueuedUnattended    int64
	InFlightRuns        int64
	WaitingApprovalRuns int64
	UnroutableQueued    int64
	OldestQueuedAgeMs   *int64
}

// BundledMCPHealthRow describes one migration-seeded bundled MCP server's
// owner enablement and tool counts. TotalToolCount vs EnabledToolCount lets
// health distinguish "owner disabled every tool on this server" (paused) from
// "tools failed to discover" (degraded).
type BundledMCPHealthRow struct {
	Name             string
	Enabled          bool
	PresentToolCount int64
	TotalToolCount   int64
	EnabledToolCount int64
}

// ClaimDatabaseHealth registers repository as the sole owner of
// health.ComponentDatabase on tracker.
func (r *Repository) ClaimDatabaseHealth(tracker *health.Tracker) error {
	if tracker == nil {
		return nil
	}
	writer, err := tracker.Claim(health.ComponentDatabase, health.OwnerRepository, health.ComponentOptions{Required: true})
	if err != nil {
		return err
	}
	r.dbHealth = writer
	return nil
}

// ProbeDatabaseHealth pings SQLite and updates ComponentDatabase through
// repository's sole claimed writer. Raw database errors are never forwarded
// into health details.
func (r *Repository) ProbeDatabaseHealth(ctx context.Context) error {
	curDB := r.CurrentDB()
	if curDB == nil && r.dbPing == nil {
		err := errors.New("database is locked or closed")
		if r.dbHealth != nil {
			r.dbHealth.RecordFailure(health.FailureDefinitiveNeedsPerson, health.ReasonDatabaseUnavailable)
		}
		return err
	}
	var ping func(context.Context) error
	if r.dbPing != nil {
		ping = r.dbPing
	} else {
		ping = curDB.PingContext
	}
	err := ping(ctx)
	if r.dbHealth == nil {
		return err
	}
	if err == nil {
		r.dbHealth.RecordSuccess()
		return nil
	}
	if errors.Is(err, sql.ErrConnDone) || strings.Contains(strings.ToLower(err.Error()), "database is closed") {
		r.dbHealth.RecordFailure(health.FailureDefinitiveRestart, health.ReasonDatabaseClosed)
		return err
	}
	r.dbHealth.RecordFailure(health.FailureTransient, health.ReasonDatabaseUnavailable)
	return err
}

// QueuePressure returns the live queue depth, attended/unattended breakdown,
// unroutable count, oldest queued age, and active execution counts as of now.
func (r *Repository) QueuePressure(ctx context.Context, now time.Time) (QueuePressure, error) {
	curDB := r.CurrentDB()
	if curDB == nil {
		return QueuePressure{}, errors.New("database is locked or closed")
	}
	nowNanos := now.UTC().UnixNano()
	var pressure QueuePressure
	var attended, unattended, unroutable sql.NullInt64
	var oldestMs sql.NullFloat64
	if err := curDB.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			SUM(CASE WHEN j.unattended = 0 THEN 1 ELSE 0 END),
			SUM(CASE WHEN j.unattended = 1 THEN 1 ELSE 0 END),
			SUM(CASE WHEN r.queue_unroutable_since_ns IS NOT NULL THEN 1 ELSE 0 END),
			MAX(CASE
				WHEN (r.queue_waited_ns + MAX(0, ? - COALESCE(r.queued_since_ns, j.created_at_ns))) >= 0
				THEN (r.queue_waited_ns + MAX(0, ? - COALESCE(r.queued_since_ns, j.created_at_ns))) / 1000000.0
			END)
		FROM jobs j
		JOIN agent_runs r ON r.id = j.run_id
		WHERE j.status = 'pending' AND r.status = 'queued'
	`, nowNanos, nowNanos).Scan(
		&pressure.QueuedTotal,
		&attended,
		&unattended,
		&unroutable,
		&oldestMs,
	); err != nil {
		return QueuePressure{}, err
	}
	pressure.QueuedAttended = attended.Int64
	pressure.QueuedUnattended = unattended.Int64
	pressure.UnroutableQueued = unroutable.Int64
	pressure.OldestQueuedAgeMs = roundedMilliseconds(oldestMs)

	if err := curDB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM agent_runs WHERE execution_active = 1
	`).Scan(&pressure.InFlightRuns); err != nil {
		return QueuePressure{}, err
	}
	if err := curDB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM agent_runs WHERE status = 'waiting_approval'
	`).Scan(&pressure.WaitingApprovalRuns); err != nil {
		return QueuePressure{}, err
	}
	return pressure, nil
}

// BundledMCPServerHealth returns enablement and tool counts for the bundled
// "files" and "system" MCP servers.
func (r *Repository) BundledMCPServerHealth(ctx context.Context) ([]BundledMCPHealthRow, error) {
	curDB := r.CurrentDB()
	if curDB == nil {
		return nil, errors.New("database is locked or closed")
	}
	rows, err := curDB.QueryContext(ctx, `
		SELECT
			s.name,
			s.enabled,
			COALESCE(SUM(CASE WHEN t.present = 1 THEN 1 ELSE 0 END), 0),
			COUNT(t.id),
			COALESCE(SUM(CASE WHEN t.enabled = 1 AND t.policy <> 'disabled' THEN 1 ELSE 0 END), 0)
		FROM mcp_servers s
		LEFT JOIN tools t ON t.mcp_server_id = s.id
		WHERE s.tier = 'bundled' AND s.name IN ('files', 'system')
		GROUP BY s.id, s.name, s.enabled
		ORDER BY s.name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]BundledMCPHealthRow, 0, 2)
	for rows.Next() {
		var row BundledMCPHealthRow
		var enabledInt int
		if err := rows.Scan(&row.Name, &enabledInt, &row.PresentToolCount, &row.TotalToolCount, &row.EnabledToolCount); err != nil {
			return nil, err
		}
		row.Enabled = enabledInt != 0
		out = append(out, row)
	}
	return out, rows.Err()
}
