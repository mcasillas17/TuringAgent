package repository

import (
	"context"
	"database/sql"
	"errors"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

// ErrLocalEngineIDInvalid is returned when a caller supplies a non-canonical
// local engine identifier.
var ErrLocalEngineIDInvalid = errors.New("local_engine_id is invalid")

// GetSessionLocalEngine returns the explicit local engine ID pinned for
// sessionID, or "" when the session uses the runtime's default local engine.
func (r *Repository) GetSessionLocalEngine(ctx context.Context, sessionID string) (string, error) {
	if err := r.requireSession(ctx, sessionID); err != nil {
		return "", err
	}
	return sessionLocalEngineTx(ctx, r.db, sessionID)
}

func sessionLocalEngineTx(ctx context.Context, q rowQuerier, sessionID string) (string, error) {
	var localEngineID string
	err := q.QueryRowContext(ctx, `SELECT local_engine_id FROM session_local_engine WHERE session_id = ?`, sessionID).Scan(&localEngineID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return localEngineID, nil
}

// SetSessionLocalEngine pins a local inference engine (such as "ollama", "ds4",
// or "openai") on sessionID — or clears the override when localEngineID is "".
// Because local engines and external agents are mutually exclusive conversation
// destinations, this also clears any session_external_agent row in the same
// transaction (recording session.unrouted when an external agent was removed).
func (r *Repository) SetSessionLocalEngine(ctx context.Context, sessionID string, localEngineID string) error {
	if localEngineID != "" {
		if err := backendegress.ValidateLocalEngineID(localEngineID); err != nil {
			return ErrLocalEngineIDInvalid
		}
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := requireChatSessionTx(ctx, tx, sessionID); err != nil {
		return err
	}

	unrouted, err := tx.ExecContext(ctx, `DELETE FROM session_external_agent WHERE session_id = ?`, sessionID)
	if err != nil {
		return err
	}
	affected, err := unrouted.RowsAffected()
	if err != nil {
		return err
	}
	if affected > 0 {
		if err := recordAuditTx(ctx, tx, "", "client", "", "session.unrouted", sessionID, "{}"); err != nil {
			return err
		}
	}
	clearedHarness, err := tx.ExecContext(ctx, `DELETE FROM session_agent_harnesses WHERE session_id = ?`, sessionID)
	if err != nil {
		return err
	}
	if harnessAffected, err := clearedHarness.RowsAffected(); err != nil {
		return err
	} else if harnessAffected > 0 {
		if err := recordAuditTx(ctx, tx, "", "client", "", "session.agent_harness.cleared", sessionID, "{}"); err != nil {
			return err
		}
	}

	if localEngineID == "" {
		clearedLocal, err := tx.ExecContext(ctx, `DELETE FROM session_local_engine WHERE session_id = ?`, sessionID)
		if err != nil {
			return err
		}
		if localAffected, err := clearedLocal.RowsAffected(); err != nil {
			return err
		} else if localAffected > 0 {
			if err := recordAuditTx(ctx, tx, "", "client", "", "session.local_engine.cleared", sessionID, "{}"); err != nil {
				return err
			}
		}
	} else {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO session_local_engine (session_id, local_engine_id, updated_at) VALUES (?, ?, ?)
			ON CONFLICT(session_id) DO UPDATE SET local_engine_id = excluded.local_engine_id, updated_at = excluded.updated_at`,
			sessionID, localEngineID, now()); err != nil {
			return err
		}
		if err := recordAuditTx(ctx, tx, "", "client", "", "session.local_engine.set", sessionID, auditPayload(map[string]any{
			"provider": localEngineID,
		})); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ClearSessionLocalEngine removes any pinned local engine override from
// sessionID so local turns return to the runtime's default local engine.
func (r *Repository) ClearSessionLocalEngine(ctx context.Context, sessionID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := requireChatSessionTx(ctx, tx, sessionID); err != nil {
		return err
	}
	clearedLocal, err := tx.ExecContext(ctx, `DELETE FROM session_local_engine WHERE session_id = ?`, sessionID)
	if err != nil {
		return err
	}
	if localAffected, err := clearedLocal.RowsAffected(); err != nil {
		return err
	} else if localAffected > 0 {
		if err := recordAuditTx(ctx, tx, "", "client", "", "session.local_engine.cleared", sessionID, "{}"); err != nil {
			return err
		}
	}
	return tx.Commit()
}
