package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
)

const (
	ConnectorTrustClassUntrusted = "untrusted"

	ConnectorSyncStateIdle    = "idle"
	ConnectorSyncStateSyncing = "syncing"
	ConnectorSyncStatePaused  = "paused"
	ConnectorSyncStateRevoked = "revoked"
	ConnectorSyncStateError   = "error"

	ConnectorSourceItemStatusActive        = "active"
	ConnectorSourceItemStatusSourceDeleted = "source_deleted"
	ConnectorSourceItemStatusRevoked       = "revoked"

	maxConnectorSyncCursorBytes = 2048
	maxConnectorSourceItemID    = 512
	maxConnectorDeletionBatch   = 200
)

var (
	ErrConnectorRevoked           = errors.New("connector is revoked; sync and dispatch are stopped")
	ErrConnectorSyncStale         = errors.New("connector sync generation is stale")
	ErrConnectorSourceItemInvalid = errors.New("connector source item is invalid")
)

// ConnectorLifecycle is the unified CON-004 lifecycle view shared by every
// account connector (GitHub, Google/Gmail, IMAP, CalDAV, Notion).
type ConnectorLifecycle struct {
	ConnectionID        string
	Provider            string
	OAuthRegistrationID string
	TrustClass          string
	SyncCursor          string
	SyncGeneration      int64
	SyncState           string
	ScopeSnapshot       []string
	ProviderRevokeLimit string
	ActiveSourceItems   int
	DeletedSourceItems  int
	LastErrorCode       string
	LastSyncedAt        string
	LastRotatedAt       string
	RevokedAt           string
	CreatedAt           string
	UpdatedAt           string
}

type UpsertConnectorLifecycleInput struct {
	ConnectionID        string
	Provider            string
	OAuthRegistrationID string
	ScopeSnapshot       []string
	ProviderRevokeLimit string
}

type ConnectorSourceItem struct {
	ID               string
	ConnectionID     string
	ExternalItemID   string
	ContentHash      string
	ETag             string
	TrustClass       string
	Status           string
	InboxPath        string
	InboxContentHash string
	CandidateID      string
	NoteID           string
	SyncCursor       string
	ObservedAt       string
	DeletedAt        string
	UpdatedAt        string
}

type SourceDeletionResult struct {
	ConnectionID       string
	ItemsMarkedDeleted int
	CandidatesRemoved  int
	NotesWithdrawn     int
}

func (r *Repository) UpsertConnectorLifecycle(ctx context.Context, input UpsertConnectorLifecycleInput) (ConnectorLifecycle, error) {
	scopeSnapshot := slices.Clone(input.ScopeSnapshot)
	if scopeSnapshot == nil {
		scopeSnapshot = []string{}
	}
	scopesJSON, err := json.Marshal(scopeSnapshot)
	if err != nil {
		return ConnectorLifecycle{}, err
	}
	ts := now()
	var regID any
	if strings.TrimSpace(input.OAuthRegistrationID) != "" {
		regID = strings.TrimSpace(input.OAuthRegistrationID)
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO connector_lifecycles (
			connection_id, provider, oauth_registration_id, trust_class,
			sync_cursor, sync_generation, sync_state, scope_snapshot_json,
			provider_revoke_limit, last_error_code, last_synced_at, last_rotated_at,
			revoked_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, '', 1, ?, ?, ?, '', NULL, NULL, NULL, ?, ?)
		ON CONFLICT(connection_id) DO UPDATE SET
			oauth_registration_id = COALESCE(excluded.oauth_registration_id, connector_lifecycles.oauth_registration_id),
			scope_snapshot_json = excluded.scope_snapshot_json,
			provider_revoke_limit = excluded.provider_revoke_limit,
			updated_at = excluded.updated_at
	`,
		input.ConnectionID, input.Provider, regID, ConnectorTrustClassUntrusted,
		ConnectorSyncStateIdle, string(scopesJSON), strings.TrimSpace(input.ProviderRevokeLimit),
		ts, ts,
	)
	if err != nil {
		return ConnectorLifecycle{}, err
	}
	return r.GetConnectorLifecycle(ctx, input.ConnectionID)
}

func (r *Repository) GetConnectorLifecycle(ctx context.Context, connectionID string) (ConnectorLifecycle, error) {
	conn, err := r.GetConnection(ctx, connectionID)
	if err != nil {
		return ConnectorLifecycle{}, err
	}
	lc, found, err := r.readConnectorLifecycleRow(ctx, connectionID)
	if err != nil {
		return ConnectorLifecycle{}, err
	}
	if !found {
		lc = synthesizedConnectorLifecycle(conn)
	}
	active, deleted, err := r.countConnectorSourceItems(ctx, connectionID)
	if err != nil {
		return ConnectorLifecycle{}, err
	}
	lc.ActiveSourceItems = active
	lc.DeletedSourceItems = deleted
	return lc, nil
}

func (r *Repository) GetConnectorLifecyclesByConnectionIDs(ctx context.Context, connections []Connection) (map[string]ConnectorLifecycle, error) {
	out := make(map[string]ConnectorLifecycle, len(connections))
	if len(connections) == 0 {
		return out, nil
	}
	idsList := make([]string, 0, len(connections))
	for _, conn := range connections {
		out[conn.ConnectionID] = synthesizedConnectorLifecycle(conn)
		idsList = append(idsList, conn.ConnectionID)
	}
	placeholders, args := sqlInClause(idsList)
	rows, err := r.db.QueryContext(ctx, `
		SELECT connection_id, provider, COALESCE(oauth_registration_id, ''), trust_class,
		       sync_cursor, sync_generation, sync_state, scope_snapshot_json,
		       provider_revoke_limit, last_error_code,
		       COALESCE(last_synced_at, ''), COALESCE(last_rotated_at, ''),
		       COALESCE(revoked_at, ''), created_at, updated_at
		FROM connector_lifecycles
		WHERE connection_id IN (`+placeholders+`)
	`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		lc, err := scanConnectorLifecycle(rows)
		if err != nil {
			return nil, err
		}
		out[lc.ConnectionID] = lc
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	countRows, err := r.db.QueryContext(ctx, `
		SELECT connection_id,
		       SUM(CASE WHEN status = 'active' THEN 1 ELSE 0 END),
		       SUM(CASE WHEN status = 'source_deleted' THEN 1 ELSE 0 END)
		FROM connector_source_items
		WHERE connection_id IN (`+placeholders+`)
		GROUP BY connection_id
	`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = countRows.Close() }()
	for countRows.Next() {
		var cid string
		var active, deleted int
		if err := countRows.Scan(&cid, &active, &deleted); err != nil {
			return nil, err
		}
		if lc, ok := out[cid]; ok {
			lc.ActiveSourceItems = active
			lc.DeletedSourceItems = deleted
			out[cid] = lc
		}
	}
	return out, countRows.Err()
}

func synthesizedConnectorLifecycle(conn Connection) ConnectorLifecycle {
	state := ConnectorSyncStateIdle
	if conn.Status == ConnectionStatusRevoked {
		state = ConnectorSyncStateRevoked
	}
	return ConnectorLifecycle{
		ConnectionID:   conn.ConnectionID,
		Provider:       conn.Provider,
		TrustClass:     ConnectorTrustClassUntrusted,
		SyncGeneration: 1,
		SyncState:      state,
		ScopeSnapshot:  slices.Clone(conn.GrantedScopes),
		RevokedAt:      conn.RevokedAt,
		CreatedAt:      conn.CreatedAt,
		UpdatedAt:      conn.UpdatedAt,
	}
}

func (r *Repository) readConnectorLifecycleRow(ctx context.Context, connectionID string) (ConnectorLifecycle, bool, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT connection_id, provider, COALESCE(oauth_registration_id, ''), trust_class,
		       sync_cursor, sync_generation, sync_state, scope_snapshot_json,
		       provider_revoke_limit, last_error_code,
		       COALESCE(last_synced_at, ''), COALESCE(last_rotated_at, ''),
		       COALESCE(revoked_at, ''), created_at, updated_at
		FROM connector_lifecycles
		WHERE connection_id = ?
	`, connectionID)
	lc, err := scanConnectorLifecycle(row)
	if errors.Is(err, sql.ErrNoRows) {
		return ConnectorLifecycle{}, false, nil
	}
	if err != nil {
		return ConnectorLifecycle{}, false, err
	}
	return lc, true, nil
}

func (r *Repository) countConnectorSourceItems(ctx context.Context, connectionID string) (active int, deleted int, err error) {
	var a, d sql.NullInt64
	err = r.db.QueryRowContext(ctx, `
		SELECT SUM(CASE WHEN status = 'active' THEN 1 ELSE 0 END),
		       SUM(CASE WHEN status = 'source_deleted' THEN 1 ELSE 0 END)
		FROM connector_source_items
		WHERE connection_id = ?
	`, connectionID).Scan(&a, &d)
	return int(a.Int64), int(d.Int64), err
}

// BeginConnectorSync starts one generation-fenced sync attempt for a live
// connector. Revoked or non-connected accounts are refused immediately.
func (r *Repository) BeginConnectorSync(ctx context.Context, connectionID string) (cursor string, generation int64, err error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var status, provider string
	err = tx.QueryRowContext(ctx, `
		SELECT status, provider FROM integration_connections WHERE id = ?
	`, connectionID).Scan(&status, &provider)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, ErrConnectionNotFound
	}
	if err != nil {
		return "", 0, err
	}
	if status != ConnectionStatusConnected {
		return "", 0, ErrConnectorRevoked
	}
	ts := now()
	var syncState string
	err = tx.QueryRowContext(ctx, `
		SELECT sync_cursor, sync_generation, sync_state
		FROM connector_lifecycles
		WHERE connection_id = ?
	`, connectionID).Scan(&cursor, &generation, &syncState)
	if errors.Is(err, sql.ErrNoRows) {
		generation = 1
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO connector_lifecycles (
				connection_id, provider, trust_class, sync_cursor, sync_generation,
				sync_state, scope_snapshot_json, created_at, updated_at
			) VALUES (?, ?, ?, '', 1, ?, '[]', ?, ?)
		`, connectionID, provider, ConnectorTrustClassUntrusted, ConnectorSyncStateSyncing, ts, ts); err != nil {
			return "", 0, err
		}
		if err := tx.Commit(); err != nil {
			return "", 0, err
		}
		return "", 1, nil
	}
	if err != nil {
		return "", 0, err
	}
	if syncState == ConnectorSyncStateRevoked {
		return "", 0, ErrConnectorRevoked
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE connector_lifecycles
		SET sync_state = ?, updated_at = ?
		WHERE connection_id = ? AND sync_generation = ? AND sync_state <> ?
	`, ConnectorSyncStateSyncing, ts, connectionID, generation, ConnectorSyncStateRevoked); err != nil {
		return "", 0, err
	}
	if err := tx.Commit(); err != nil {
		return "", 0, err
	}
	return cursor, generation, nil
}

// CommitConnectorSyncCursor commits an updated sync cursor and observed
// untrusted external items strictly fenced on sync_generation and active status.
// If revocation happened mid-sync, this refuses with ErrConnectorRevoked and
// writes nothing.
func (r *Repository) CommitConnectorSyncCursor(
	ctx context.Context,
	connectionID string,
	expectedGeneration int64,
	newCursor string,
	items []ConnectorSourceItem,
) (int64, error) {
	if len(newCursor) > maxConnectorSyncCursorBytes {
		return 0, ErrConnectorSourceItemInvalid
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var connStatus string
	err = tx.QueryRowContext(ctx, `SELECT status FROM integration_connections WHERE id = ?`, connectionID).Scan(&connStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrConnectionNotFound
	}
	if err != nil {
		return 0, err
	}
	if connStatus != ConnectionStatusConnected {
		return 0, ErrConnectorRevoked
	}
	var currentGen int64
	var syncState string
	err = tx.QueryRowContext(ctx, `
		SELECT sync_generation, sync_state FROM connector_lifecycles WHERE connection_id = ?
	`, connectionID).Scan(&currentGen, &syncState)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrConnectionNotFound
	}
	if err != nil {
		return 0, err
	}
	if syncState == ConnectorSyncStateRevoked {
		return 0, ErrConnectorRevoked
	}
	if currentGen != expectedGeneration {
		return 0, ErrConnectorSyncStale
	}
	ts := now()
	nextGen := expectedGeneration + 1
	res, err := tx.ExecContext(ctx, `
		UPDATE connector_lifecycles
		SET sync_cursor = ?, sync_generation = ?, sync_state = ?,
		    last_synced_at = ?, last_error_code = '', updated_at = ?
		WHERE connection_id = ? AND sync_generation = ? AND sync_state <> ?
	`, newCursor, nextGen, ConnectorSyncStateIdle, ts, ts, connectionID, expectedGeneration, ConnectorSyncStateRevoked)
	if err != nil {
		return 0, err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return 0, ErrConnectorSyncStale
	}
	for _, item := range items {
		extID := strings.TrimSpace(item.ExternalItemID)
		hash := strings.TrimSpace(item.ContentHash)
		if extID == "" || len(extID) > maxConnectorSourceItemID || hash == "" {
			return 0, ErrConnectorSourceItemInvalid
		}
		itemID := strings.TrimSpace(item.ID)
		if itemID == "" {
			itemID = ids.New("csrc")
		}
		var candID, noteID any
		if strings.TrimSpace(item.CandidateID) != "" {
			candID = strings.TrimSpace(item.CandidateID)
		}
		if strings.TrimSpace(item.NoteID) != "" {
			noteID = strings.TrimSpace(item.NoteID)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO connector_source_items (
				id, connection_id, external_item_id, content_hash, etag,
				trust_class, status, inbox_path, inbox_content_hash,
				candidate_id, note_id, sync_cursor, observed_at, deleted_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, ?)
			ON CONFLICT(connection_id, external_item_id) DO UPDATE SET
				content_hash = excluded.content_hash,
				etag = excluded.etag,
				status = 'active',
				inbox_path = COALESCE(NULLIF(excluded.inbox_path, ''), connector_source_items.inbox_path),
				inbox_content_hash = COALESCE(NULLIF(excluded.inbox_content_hash, ''), connector_source_items.inbox_content_hash),
				candidate_id = COALESCE(excluded.candidate_id, connector_source_items.candidate_id),
				note_id = COALESCE(excluded.note_id, connector_source_items.note_id),
				sync_cursor = excluded.sync_cursor,
				deleted_at = NULL,
				updated_at = excluded.updated_at
		`,
			itemID, connectionID, extID, hash, strings.TrimSpace(item.ETag),
			ConnectorTrustClassUntrusted, ConnectorSourceItemStatusActive,
			strings.TrimSpace(item.InboxPath), strings.TrimSpace(item.InboxContentHash),
			candID, noteID, newCursor, ts, ts,
		); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return nextGen, nil
}

// ConnectorAllowsDispatch checks that connectionID's lifecycle is not revoked.
func (r *Repository) ConnectorAllowsDispatch(ctx context.Context, connectionID string) (bool, error) {
	var syncState string
	err := r.db.QueryRowContext(ctx, `
		SELECT sync_state FROM connector_lifecycles WHERE connection_id = ?
	`, connectionID).Scan(&syncState)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return syncState != ConnectorSyncStateRevoked, nil
}

// PropagateConnectorSourceDeletion marks upstream-deleted connector items and
// propagates deletion cleanly to any derived pending inbox candidates and
// promoted belief provenance (CON-004).
func (r *Repository) PropagateConnectorSourceDeletion(
	ctx context.Context,
	connectionID string,
	externalItemIDs []string,
) (SourceDeletionResult, error) {
	if _, err := r.GetConnection(ctx, connectionID); err != nil {
		return SourceDeletionResult{}, err
	}
	if len(externalItemIDs) == 0 || len(externalItemIDs) > maxConnectorDeletionBatch {
		return SourceDeletionResult{}, ErrConnectorSourceItemInvalid
	}
	cleanIDs := make([]string, 0, len(externalItemIDs))
	for _, id := range externalItemIDs {
		trimmed := strings.TrimSpace(id)
		if trimmed == "" || len(trimmed) > maxConnectorSourceItemID {
			return SourceDeletionResult{}, ErrConnectorSourceItemInvalid
		}
		cleanIDs = append(cleanIDs, trimmed)
	}
	slices.Sort(cleanIDs)
	cleanIDs = slices.Compact(cleanIDs)

	r.memoryVaultMutex.Lock()
	defer r.memoryVaultMutex.Unlock()

	placeholders, idArgs := sqlInClause(cleanIDs)
	queryArgs := append([]any{connectionID}, idArgs...)
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, external_item_id, status, inbox_path, inbox_content_hash,
		       COALESCE(candidate_id, ''), COALESCE(note_id, '')
		FROM connector_source_items
		WHERE connection_id = ? AND external_item_id IN (`+placeholders+`)
	`, queryArgs...)
	if err != nil {
		return SourceDeletionResult{}, err
	}
	type deletionTarget struct {
		id               string
		externalItemID   string
		status           string
		inboxPath        string
		inboxContentHash string
		candidateID      string
		noteID           string
	}
	var targets []deletionTarget
	for rows.Next() {
		var tgt deletionTarget
		if err := rows.Scan(&tgt.id, &tgt.externalItemID, &tgt.status, &tgt.inboxPath, &tgt.inboxContentHash, &tgt.candidateID, &tgt.noteID); err != nil {
			_ = rows.Close()
			return SourceDeletionResult{}, err
		}
		targets = append(targets, tgt)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return SourceDeletionResult{}, err
	}
	_ = rows.Close()

	result := SourceDeletionResult{ConnectionID: connectionID}
	ts := now()

	// Remove derived inbox candidate files before committing DB state so no
	// unreviewed external text lingers in the vault. Fail closed on any real
	// removal error (only confirmed non-existence is skipped) so paths are
	// never cleared while files remain on disk.
	for _, tgt := range targets {
		if tgt.inboxPath != "" && r.memoryVault != nil {
			inboxDoc, readErr := r.memoryVault.ReadInboxNote(ctx, tgt.inboxPath)
			if readErr != nil {
				if errors.Is(readErr, os.ErrNotExist) {
					continue
				}
				return SourceDeletionResult{}, fmt.Errorf("read connector staged inbox note %s: %w", tgt.inboxPath, readErr)
			}
			expectedHash := tgt.inboxContentHash
			if expectedHash == "" {
				expectedHash = inboxDoc.ContentHash
			}
			if rmErr := r.memoryVault.RemoveInboxNote(ctx, memoryfiles.RemoveInboxNoteRequest{
				RelPath:             tgt.inboxPath,
				ExpectedContentHash: expectedHash,
			}); rmErr != nil {
				return SourceDeletionResult{}, fmt.Errorf("remove connector staged inbox note %s: %w", tgt.inboxPath, rmErr)
			}
			if err := sweepDecidedResidue(ctx, r.memoryVault, expectedHash); err != nil {
				return SourceDeletionResult{}, fmt.Errorf("sweep connector staged inbox residue %s: %w", tgt.inboxPath, err)
			}
			result.CandidatesRemoved++
		}
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return SourceDeletionResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	// Advance sync_generation atomically so any concurrent in-flight sync
	// cannot commit stale state that resurrects deleted external items.
	if _, err := tx.ExecContext(ctx, `
		UPDATE connector_lifecycles
		SET sync_generation = sync_generation + 1, updated_at = ?
		WHERE connection_id = ?
	`, ts, connectionID); err != nil {
		return SourceDeletionResult{}, err
	}

	for _, tgt := range targets {
		if tgt.status != ConnectorSourceItemStatusSourceDeleted {
			if _, err := tx.ExecContext(ctx, `
				UPDATE connector_source_items
				SET status = ?, inbox_path = '', inbox_content_hash = '',
				    candidate_id = NULL, deleted_at = ?, updated_at = ?
				WHERE id = ?
			`, ConnectorSourceItemStatusSourceDeleted, ts, ts, tgt.id); err != nil {
				return SourceDeletionResult{}, err
			}
			result.ItemsMarkedDeleted++
		}
		if tgt.candidateID != "" {
			res, err := tx.ExecContext(ctx, `DELETE FROM memory_candidates WHERE id = ?`, tgt.candidateID)
			if err != nil {
				return SourceDeletionResult{}, err
			}
			if n, _ := res.RowsAffected(); n > 0 && tgt.inboxPath == "" {
				result.CandidatesRemoved++
			}
		}
		if tgt.noteID != "" {
			res, err := tx.ExecContext(ctx, `
				UPDATE memory_notes
				SET status = ?, updated_at = ?
				WHERE id = ? AND status <> ?
			`, MemoryNoteStatusWithdrawn, ts, tgt.noteID, MemoryNoteStatusWithdrawn)
			if err != nil {
				return SourceDeletionResult{}, err
			}
			if n, _ := res.RowsAffected(); n > 0 {
				result.NotesWithdrawn++
			}
		}
	}

	auditPayload, err := json.Marshal(map[string]any{
		"itemsMarkedDeleted": result.ItemsMarkedDeleted,
		"candidatesRemoved":  result.CandidatesRemoved,
		"notesWithdrawn":     result.NotesWithdrawn,
	})
	if err != nil {
		return SourceDeletionResult{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "connector.source_deleted", connectionID, string(auditPayload)); err != nil {
		return SourceDeletionResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SourceDeletionResult{}, err
	}
	return result, nil
}

// CleanupConnectionDerivedProjections propagates deletion of an entire
// connection to any derived inbox candidates and promoted belief statuses
// before the connection row cascades away.
func (r *Repository) CleanupConnectionDerivedProjections(ctx context.Context, connectionID string) error {
	rows, err := r.db.QueryContext(ctx, `
		SELECT external_item_id FROM connector_source_items WHERE connection_id = ?
	`, connectionID)
	if err != nil {
		return err
	}
	var itemIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return err
		}
		itemIDs = append(itemIDs, id)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	for len(itemIDs) > 0 {
		batch := itemIDs[:min(len(itemIDs), maxConnectorDeletionBatch)]
		itemIDs = itemIDs[len(batch):]
		if _, err := r.PropagateConnectorSourceDeletion(ctx, connectionID, batch); err != nil {
			return err
		}
	}
	return nil
}

func scanConnectorLifecycle(row connectionScanner) (ConnectorLifecycle, error) {
	var lc ConnectorLifecycle
	var scopesJSON string
	if err := row.Scan(
		&lc.ConnectionID, &lc.Provider, &lc.OAuthRegistrationID, &lc.TrustClass,
		&lc.SyncCursor, &lc.SyncGeneration, &lc.SyncState, &scopesJSON,
		&lc.ProviderRevokeLimit, &lc.LastErrorCode,
		&lc.LastSyncedAt, &lc.LastRotatedAt, &lc.RevokedAt,
		&lc.CreatedAt, &lc.UpdatedAt,
	); err != nil {
		return ConnectorLifecycle{}, err
	}
	if err := json.Unmarshal([]byte(scopesJSON), &lc.ScopeSnapshot); err != nil {
		return ConnectorLifecycle{}, err
	}
	return lc, nil
}
