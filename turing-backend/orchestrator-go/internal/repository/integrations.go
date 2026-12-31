package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

// Bounded here rather than in an editor, which is one client of several.
const (
	maxConnectionNameRunes         = 120
	maxConnectionAccountLabelRunes = 320
	maxConnectionEndpointRunes     = 255
)

const (
	ConnectionStatusConnected = "connected"
	ConnectionStatusRevoked   = "revoked"
)

// credentialHeaderBytes is how much of the sealed value the read path is
// allowed to see: its format version and key fingerprint, and not one byte of
// ciphertext. Kept in step with secretbox.HeaderSize by the test that seals a
// real value and compares the two.
const credentialHeaderBytes = 5

func credentialHeader(sealed []byte) []byte {
	if len(sealed) < credentialHeaderBytes {
		return nil
	}
	return append([]byte(nil), sealed[:credentialHeaderBytes]...)
}

var (
	ErrConnectionNotFound         = errors.New("connection not found")
	ErrConnectionNameTaken        = errors.New("a connection with that name already exists")
	ErrConnectionNameEmpty        = errors.New("connection name is required")
	ErrConnectionNameTooLong      = errors.New("connection name is too long")
	ErrConnectionAccountTooLong   = errors.New("account label is too long")
	ErrConnectionEndpointTooLong  = errors.New("endpoint is too long")
	ErrConnectionEndpointInvalid  = errors.New("endpoint must be a bare host name, optionally with a port")
	ErrConnectionProviderRequired = errors.New("provider is required")
	ErrConnectionIDRequired       = errors.New("connection id is required")
	ErrConnectionSecretRequired   = errors.New("a sealed credential is required")
	ErrConnectionAlreadyRevoked   = errors.New("connection is already revoked")
	ErrConnectionConsentRequired  = errors.New("what the connection grants must be recorded")
	ErrConnectionNotUsable        = errors.New("connection credential is unavailable")
)

// Connection is the metadata-only read model. The only full-ciphertext read is
// GetSealedGitHubCredential, whose result is reserved for one dispatch.
type Connection struct {
	ConnectionID   string
	Provider       string
	DisplayName    string
	AccountLabel   string
	Endpoint       string
	CredentialHint string
	// CredentialHeader is the first few bytes of the sealed value — its
	// format version and key fingerprint, never any part of the secret. It is
	// read so a caller can say "the key that sealed this is gone" without
	// opening anything, and is empty once revoked.
	CredentialHeader []byte
	Status           string
	GrantedScopes    []string
	ConsentGrantedAt string
	ConnectedAt      string
	RevokedAt        string
	CreatedAt        string
	UpdatedAt        string
}

type SealedConnectionCredential struct {
	ConnectionID string
	Provider     string
	DisplayName  string
	AccountLabel string
	Endpoint     string
	Status       string
	Ciphertext   []byte
}

// GetSealedIntegrationCredential reads the full sealed value and status for
// one exact provider in a single statement so revocation can never be observed
// separately from the secret, and legacy or cross-provider rows can never be
// read or unsealed by another provider's tools.
func (r *Repository) GetSealedIntegrationCredential(ctx context.Context, connectionID, provider string) (SealedConnectionCredential, error) {
	var result SealedConnectionCredential
	var ciphertext []byte
	err := r.db.QueryRowContext(ctx, `
		SELECT id, provider, display_name, account_label, endpoint, status, credential_ciphertext
		FROM integration_connections WHERE id = ? AND provider = ?
	`, connectionID, provider).Scan(
		&result.ConnectionID, &result.Provider, &result.DisplayName,
		&result.AccountLabel, &result.Endpoint, &result.Status, &ciphertext,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return SealedConnectionCredential{}, ErrConnectionNotFound
	}
	if err != nil {
		return SealedConnectionCredential{}, err
	}
	if result.Status != ConnectionStatusConnected || len(ciphertext) == 0 {
		return SealedConnectionCredential{}, ErrConnectionNotUsable
	}
	result.Ciphertext = append([]byte(nil), ciphertext...)
	return result, nil
}

// GetSealedGitHubCredential reads the full sealed value and status for one
// live GitHub connection.
func (r *Repository) GetSealedGitHubCredential(ctx context.Context, connectionID string) (SealedConnectionCredential, error) {
	return r.GetSealedIntegrationCredential(ctx, connectionID, "github")
}

// NewConnection is the write side. The credential arrives already sealed —
// the plaintext the user pasted never reaches this package, so it cannot
// reach a SQL statement, a query log, or a scan destination.
type NewConnection struct {
	// ConnectionID is chosen by the caller, because the credential is sealed
	// against it before it gets here: the sealed value is bound to this exact
	// row and will not open under another.
	ConnectionID         string
	Provider             string
	DisplayName          string
	AccountLabel         string
	Endpoint             string
	CredentialCiphertext []byte
	CredentialHint       string
	GrantedScopes        []string
}

func validateConnection(input NewConnection) (NewConnection, error) {
	input.Provider = strings.TrimSpace(input.Provider)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	input.AccountLabel = strings.TrimSpace(input.AccountLabel)
	input.Endpoint = strings.TrimSpace(input.Endpoint)
	input.ConnectionID = strings.TrimSpace(input.ConnectionID)
	switch {
	case input.ConnectionID == "":
		return NewConnection{}, ErrConnectionIDRequired
	case input.Provider == "":
		return NewConnection{}, ErrConnectionProviderRequired
	case input.DisplayName == "":
		return NewConnection{}, ErrConnectionNameEmpty
	case len([]rune(input.DisplayName)) > maxConnectionNameRunes:
		return NewConnection{}, ErrConnectionNameTooLong
	case len([]rune(input.AccountLabel)) > maxConnectionAccountLabelRunes:
		return NewConnection{}, ErrConnectionAccountTooLong
	case len([]rune(input.Endpoint)) > maxConnectionEndpointRunes:
		return NewConnection{}, ErrConnectionEndpointTooLong
	case input.Provider == "caldav" && input.Endpoint != "":
		if _, _, _, err := CanonicalCalDAVEndpoint(input.Endpoint); err != nil {
			return NewConnection{}, ErrConnectionEndpointInvalid
		}
	case input.Provider != "caldav" && !isPlausibleHost(input.Endpoint):
		return NewConnection{}, ErrConnectionEndpointInvalid
	case len(input.CredentialCiphertext) == 0:
		return NewConnection{}, ErrConnectionSecretRequired
	case len(input.GrantedScopes) == 0:
		return NewConnection{}, ErrConnectionConsentRequired
	}
	return input, nil
}

// CreateConnection stores a connected account.
//
// SECRET AT REST — this is the point of storage. credential_ciphertext is an
// AES-256-GCM sealed box; its key lives in turing-backend/.env, never in this
// database. See internal/secretbox and schema/0008_integrations.sql for what
// that does and does not protect against. Nothing else about a connection is
// secret, and nothing here is written to an event or an audit row.
// isPlausibleHost keeps a URL, a path, or anything with structure in it out of
// a column that a mail or calendar client will eventually dial. It is not a
// full host parser and does not pretend to be one — it rejects the shapes that
// would change what "connect to this endpoint" means.
func isPlausibleHost(endpoint string) bool {
	if endpoint == "" {
		return true // absent is fine; whether one is required is the provider's business
	}
	return backendegress.IsPlausibleIntegrationHost(endpoint)
}

func (r *Repository) CreateConnection(ctx context.Context, input NewConnection) (Connection, error) {
	input, err := validateConnection(input)
	if err != nil {
		return Connection{}, err
	}
	scopesJSON, err := json.Marshal(input.GrantedScopes)
	if err != nil {
		return Connection{}, err
	}
	createdAt := now()
	connection := Connection{
		ConnectionID:     input.ConnectionID,
		Provider:         input.Provider,
		DisplayName:      input.DisplayName,
		AccountLabel:     input.AccountLabel,
		Endpoint:         input.Endpoint,
		CredentialHint:   input.CredentialHint,
		CredentialHeader: credentialHeader(input.CredentialCiphertext),
		Status:           ConnectionStatusConnected,
		GrantedScopes:    input.GrantedScopes,
		ConsentGrantedAt: createdAt,
		ConnectedAt:      createdAt,
		CreatedAt:        createdAt,
		UpdatedAt:        createdAt,
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO integration_connections (
			id, provider, display_name, account_label, endpoint,
			credential_ciphertext, credential_hint, status, granted_scopes_json,
			consent_granted_at, connected_at, revoked_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, ?, ?)`,
		connection.ConnectionID, connection.Provider, connection.DisplayName,
		connection.AccountLabel, connection.Endpoint,
		input.CredentialCiphertext, connection.CredentialHint,
		connection.Status, string(scopesJSON),
		createdAt, createdAt, createdAt, createdAt)
	if err != nil {
		if isUniqueViolation(err) {
			return Connection{}, ErrConnectionNameTaken
		}
		return Connection{}, err
	}
	return connection, nil
}

// ListConnections puts live connections above revoked ones, then orders by
// name so the list reads the same way every visit. Revoked ones stay visible
// on purpose: an account that once had standing access to your mail is a
// thing you should still be able to see a record of.
func (r *Repository) ListConnections(ctx context.Context) ([]Connection, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, provider, display_name, account_label, endpoint, credential_hint,
		       substr(credential_ciphertext, 1, ?), status, granted_scopes_json,
		       consent_granted_at, connected_at, revoked_at, created_at, updated_at
		FROM integration_connections
		ORDER BY CASE status WHEN 'connected' THEN 0 ELSE 1 END,
		         display_name COLLATE NOCASE, id`, credentialHeaderBytes)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var connections []Connection
	for rows.Next() {
		connection, err := scanConnection(rows)
		if err != nil {
			return nil, err
		}
		connections = append(connections, connection)
	}
	return connections, rows.Err()
}

func (r *Repository) GetConnection(ctx context.Context, connectionID string) (Connection, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, provider, display_name, account_label, endpoint, credential_hint,
		       substr(credential_ciphertext, 1, ?), status, granted_scopes_json,
		       consent_granted_at, connected_at, revoked_at, created_at, updated_at
		FROM integration_connections WHERE id = ?`, credentialHeaderBytes, connectionID)
	connection, err := scanConnection(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Connection{}, ErrConnectionNotFound
	}
	return connection, err
}

// RevokeConnection destroys the stored credential.
//
// It overwrites the ciphertext column with NULL rather than setting a flag
// beside it, because a revocation that leaves the secret readable is not a
// revocation. The match is on "not already revoked" rather than on
// "connected", so a row whose status this build does not recognise still gets
// its credential destroyed — refusing to revoke something we cannot classify
// is the one outcome that must not happen here.
//
// Two honest limits: SQLite runs here with secure_delete off and WAL on, so
// the freed bytes can survive in the file until they are reused or the
// database is VACUUMed (they are ciphertext, and the key is not in this
// file); and nothing Turing does can invalidate the credential at the
// provider — only the provider can, by deleting the app password or token.
func (r *Repository) RevokeConnection(ctx context.Context, connectionID string) (Connection, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Connection{}, err
	}
	defer func() { _ = tx.Rollback() }()

	revokedAt := now()
	result, err := tx.ExecContext(ctx, `
		UPDATE integration_connections
		SET credential_ciphertext = NULL, credential_hint = '', status = ?,
		    revoked_at = ?, updated_at = ?
		WHERE id = ? AND status != ?`,
		ConnectionStatusRevoked, revokedAt, revokedAt, connectionID, ConnectionStatusRevoked)
	if err != nil {
		return Connection{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return Connection{}, err
	}
	// The read happens inside the same transaction as the write. Outside it, a
	// concurrent delete between the two would turn a revocation that really
	// happened into a "not found", which is the one report that would leave
	// someone believing their credential is still live.
	row := tx.QueryRowContext(ctx, `
		SELECT id, provider, display_name, account_label, endpoint, credential_hint,
		       substr(credential_ciphertext, 1, ?), status, granted_scopes_json,
		       consent_granted_at, connected_at, revoked_at, created_at, updated_at
		FROM integration_connections WHERE id = ?`, credentialHeaderBytes, connectionID)
	connection, err := scanConnection(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Connection{}, ErrConnectionNotFound
	}
	if err != nil {
		return Connection{}, err
	}
	if affected == 0 {
		// The row exists and nothing changed, so it was already revoked. The
		// two cases mean different things to whoever pressed the button.
		return Connection{}, ErrConnectionAlreadyRevoked
	}
	// CON-004: Revocation stops connector sync immediately in the same
	// transaction by advancing sync_generation and marking sync_state='revoked'
	// plus revoking active source items.
	if _, err := tx.ExecContext(ctx, `
		UPDATE connector_lifecycles
		SET sync_state = ?, sync_generation = sync_generation + 1,
		    revoked_at = ?, updated_at = ?
		WHERE connection_id = ?
	`, ConnectorSyncStateRevoked, revokedAt, revokedAt, connectionID); err != nil {
		return Connection{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE connector_source_items
		SET status = ?, updated_at = ?
		WHERE connection_id = ? AND status = ?
	`, ConnectorSourceItemStatusRevoked, revokedAt, connectionID, ConnectorSourceItemStatusActive); err != nil {
		return Connection{}, err
	}
	if err := tx.Commit(); err != nil {
		return Connection{}, err
	}
	return connection, nil
}

// ReplaceConnectionCredential atomically rotates the sealed credential (and
// optional refreshed consent/scope snapshot) of a live connection while
// advancing its CON-004 sync generation fence.
func (r *Repository) ReplaceConnectionCredential(
	ctx context.Context,
	connectionID string,
	sealedCiphertext []byte,
	hint string,
	grantedScopes []string,
	scopeSnapshot []string,
	oauthRegistrationID string,
) (Connection, error) {
	if len(sealedCiphertext) == 0 {
		return Connection{}, ErrConnectionSecretRequired
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Connection{}, err
	}
	defer func() { _ = tx.Rollback() }()

	updatedAt := now()
	var result sql.Result
	if len(grantedScopes) > 0 {
		scopesJSON, err := json.Marshal(grantedScopes)
		if err != nil {
			return Connection{}, err
		}
		result, err = tx.ExecContext(ctx, `
			UPDATE integration_connections
			SET credential_ciphertext = ?, credential_hint = ?,
			    granted_scopes_json = ?, consent_granted_at = ?, updated_at = ?
			WHERE id = ? AND status = ?
		`, sealedCiphertext, hint, string(scopesJSON), updatedAt, updatedAt, connectionID, ConnectionStatusConnected)
		if err != nil {
			return Connection{}, err
		}
	} else {
		result, err = tx.ExecContext(ctx, `
			UPDATE integration_connections
			SET credential_ciphertext = ?, credential_hint = ?, updated_at = ?
			WHERE id = ? AND status = ?
		`, sealedCiphertext, hint, updatedAt, connectionID, ConnectionStatusConnected)
		if err != nil {
			return Connection{}, err
		}
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return Connection{}, err
	}
	row := tx.QueryRowContext(ctx, `
		SELECT id, provider, display_name, account_label, endpoint, credential_hint,
		       substr(credential_ciphertext, 1, ?), status, granted_scopes_json,
		       consent_granted_at, connected_at, revoked_at, created_at, updated_at
		FROM integration_connections WHERE id = ?`, credentialHeaderBytes, connectionID)
	connection, err := scanConnection(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Connection{}, ErrConnectionNotFound
	}
	if err != nil {
		return Connection{}, err
	}
	if affected == 0 {
		return Connection{}, ErrConnectionAlreadyRevoked
	}

	var regID any
	if strings.TrimSpace(oauthRegistrationID) != "" {
		regID = strings.TrimSpace(oauthRegistrationID)
	}
	effectiveSnapshot := scopeSnapshot
	if len(effectiveSnapshot) == 0 {
		effectiveSnapshot = connection.GrantedScopes
	}
	snapJSON, err := json.Marshal(effectiveSnapshot)
	if err != nil {
		return Connection{}, err
	}
	// Upsert so connections predating migration 0054 also receive atomic
	// OAuth registration, scope-snapshot, and generation tracking on rotation.
	if len(scopeSnapshot) > 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO connector_lifecycles (
				connection_id, provider, oauth_registration_id, trust_class,
				sync_cursor, sync_generation, sync_state, scope_snapshot_json,
				provider_revoke_limit, last_error_code, last_synced_at, last_rotated_at,
				revoked_at, created_at, updated_at
			) VALUES (?, ?, ?, ?, '', 2, ?, ?, '', '', NULL, ?, NULL, ?, ?)
			ON CONFLICT(connection_id) DO UPDATE SET
				oauth_registration_id = COALESCE(excluded.oauth_registration_id, connector_lifecycles.oauth_registration_id),
				scope_snapshot_json = excluded.scope_snapshot_json,
				sync_generation = connector_lifecycles.sync_generation + 1,
				last_rotated_at = excluded.last_rotated_at,
				updated_at = excluded.updated_at
			WHERE connector_lifecycles.sync_state <> ?
		`, connectionID, connection.Provider, regID, ConnectorTrustClassUntrusted,
			ConnectorSyncStateIdle, string(snapJSON), updatedAt, updatedAt, updatedAt, ConnectorSyncStateRevoked); err != nil {
			return Connection{}, err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO connector_lifecycles (
				connection_id, provider, oauth_registration_id, trust_class,
				sync_cursor, sync_generation, sync_state, scope_snapshot_json,
				provider_revoke_limit, last_error_code, last_synced_at, last_rotated_at,
				revoked_at, created_at, updated_at
			) VALUES (?, ?, ?, ?, '', 2, ?, ?, '', '', NULL, ?, NULL, ?, ?)
			ON CONFLICT(connection_id) DO UPDATE SET
				oauth_registration_id = COALESCE(excluded.oauth_registration_id, connector_lifecycles.oauth_registration_id),
				sync_generation = connector_lifecycles.sync_generation + 1,
				last_rotated_at = excluded.last_rotated_at,
				updated_at = excluded.updated_at
			WHERE connector_lifecycles.sync_state <> ?
		`, connectionID, connection.Provider, regID, ConnectorTrustClassUntrusted,
			ConnectorSyncStateIdle, string(snapJSON), updatedAt, updatedAt, updatedAt, ConnectorSyncStateRevoked); err != nil {
			return Connection{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return Connection{}, err
	}
	return connection, nil
}

// PersistRotatedConnectionCredential atomically updates the sealed OAuth
// credential after an automatic token refresh only when the connection is still
// connected, not revoked in connector_lifecycles, and its stored ciphertext
// still matches expectedCiphertext (CAS). Returns true if persisted.
func (r *Repository) PersistRotatedConnectionCredential(
	ctx context.Context,
	connectionID string,
	provider string,
	expectedCiphertext []byte,
	newCiphertext []byte,
	newHint string,
) (bool, error) {
	if len(expectedCiphertext) == 0 || len(newCiphertext) == 0 {
		return false, ErrConnectionSecretRequired
	}
	updatedAt := now()
	result, err := r.db.ExecContext(ctx, `
		UPDATE integration_connections
		SET credential_ciphertext = ?, credential_hint = ?, updated_at = ?
		WHERE id = ? AND provider = ? AND status = ?
		  AND credential_ciphertext = ?
		  AND COALESCE((SELECT sync_state FROM connector_lifecycles WHERE connection_id = integration_connections.id), 'idle') <> ?
	`, newCiphertext, newHint, updatedAt, connectionID, provider, ConnectionStatusConnected, expectedCiphertext, ConnectorSyncStateRevoked)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected == 1, nil
}

// DeleteConnection removes the row, credential included. Revoking first is not
// required — deleting a live connection destroys the secret in the same
// statement.
func (r *Repository) DeleteConnection(ctx context.Context, connectionID string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM integration_connections WHERE id = ?`, connectionID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrConnectionNotFound
	}
	return nil
}

type connectionScanner interface {
	Scan(dest ...any) error
}

func scanConnection(row connectionScanner) (Connection, error) {
	var connection Connection
	var scopesJSON string
	var revokedAt sql.NullString
	if err := row.Scan(
		&connection.ConnectionID, &connection.Provider, &connection.DisplayName,
		&connection.AccountLabel, &connection.Endpoint, &connection.CredentialHint,
		&connection.CredentialHeader, &connection.Status, &scopesJSON,
		&connection.ConsentGrantedAt, &connection.ConnectedAt, &revokedAt,
		&connection.CreatedAt, &connection.UpdatedAt,
	); err != nil {
		return Connection{}, err
	}
	connection.RevokedAt = revokedAt.String
	if err := json.Unmarshal([]byte(scopesJSON), &connection.GrantedScopes); err != nil {
		return Connection{}, err
	}
	return connection, nil
}
