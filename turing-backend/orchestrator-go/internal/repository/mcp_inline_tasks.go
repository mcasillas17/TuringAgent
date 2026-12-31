package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

// CreateMCPInlineTask durably persists a sealed task handle BEFORE the first
// tasks/get poll begins, verifying in the same transaction that the owning run
// is still actively running and its session is active.
func (r *Repository) CreateMCPInlineTask(
	ctx context.Context,
	runID string,
	serverID string,
	toolName string,
	sealedTaskID []byte,
) (string, error) {
	if len(sealedTaskID) == 0 {
		return "", errors.New("sealed task handle is required")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()

	var sessionID string
	err = tx.QueryRowContext(ctx, `
		SELECT run.session_id
		FROM agent_runs run
		JOIN sessions session ON session.id = run.session_id
		WHERE run.id = ?
			AND run.execution_active = 1
			AND run.status = 'running'
			AND session.deletion_state = 'active'
	`, runID).Scan(&sessionID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", errors.New("MCP inline task run is no longer active")
	}
	if err != nil {
		return "", err
	}

	taskRowID := ids.New("mcptask")
	ts := now()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO mcp_inline_tasks (
			id, run_id, session_id, mcp_server_id, tool_name,
			sealed_task_id, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`, taskRowID, runID, sessionID, serverID, toolName, sealedTaskID, ts); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return taskRowID, nil
}

// PurgeMCPInlineTask removes a sealed inline task handle once its call ends
// (or is abandoned). Idempotent when the row was already deleted by cascade.
func (r *Repository) PurgeMCPInlineTask(ctx context.Context, taskRowID string) error {
	if taskRowID == "" {
		return nil
	}
	_, err := r.db.ExecContext(ctx, `DELETE FROM mcp_inline_tasks WHERE id = ?`, taskRowID)
	return err
}

// CountMCPInlineTasks returns how many sealed inline task handles currently
// exist in the database (used by tests to verify purge on completion/recovery).
func (r *Repository) CountMCPInlineTasks(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM mcp_inline_tasks`).Scan(&count)
	return count, err
}

// SessionWithdrawalStateForRun reads the deletion_state of the session owning
// runID (used to suppress best-effort tasks/cancel traffic after withdrawal).
func (r *Repository) SessionWithdrawalStateForRun(ctx context.Context, runID string) (string, error) {
	var state string
	err := r.db.QueryRowContext(ctx, `
		SELECT s.deletion_state
		FROM agent_runs r
		JOIN sessions s ON s.id = r.session_id
		WHERE r.id = ?
	`, runID).Scan(&state)
	return state, err
}

func hasOrphanedMCPInlineTasksTx(ctx context.Context, tx *sql.Tx, runID string) (bool, error) {
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM mcp_inline_tasks WHERE run_id = ?`, runID).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func purgeMCPInlineTasksForRunTx(ctx context.Context, tx *sql.Tx, runID string) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM mcp_inline_tasks WHERE run_id = ?`, runID)
	return err
}

func purgeAllMCPInlineTasksTx(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM mcp_inline_tasks`)
	return err
}
