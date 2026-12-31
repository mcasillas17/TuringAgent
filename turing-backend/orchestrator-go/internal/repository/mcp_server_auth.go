package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

// MCPOAuthGrantType names the OAuth 2.0/2.1 client grants Turing supports for
// registered remote MCP servers.
type MCPOAuthGrantType string

const (
	MCPOAuthGrantClientCredentials MCPOAuthGrantType = "client_credentials"
	MCPOAuthGrantRefreshToken      MCPOAuthGrantType = "refresh_token"
)

// ErrMCPServerOAuthActive reports an attempt to set a static bearer token while
// OAuth client authentication is configured for the same server.
var ErrMCPServerOAuthActive = errors.New("clear OAuth configuration before setting a static bearer token")

// ErrMCPServerOAuthTierUnsupported reports an attempt to configure OAuth on a
// non-remote_url MCP server.
var ErrMCPServerOAuthTierUnsupported = errors.New("OAuth authentication is only supported for remote_url MCP servers")

// MCPServerHeader is one write-only custom HTTP header stored sealed for a
// registered MCP server.
type MCPServerHeader struct {
	Name        string
	SealedValue []byte
}

// MCPServerOAuthRecord stores a remote MCP server's OAuth 2.0/2.1 client
// configuration and optional sealed cached access token.
type MCPServerOAuthRecord struct {
	ServerID             string
	GrantType            MCPOAuthGrantType
	TokenURL             string
	ClientID             string
	SealedClientSecret   []byte
	SealedRefreshToken   []byte
	Scopes               []string
	Resource             string
	SealedAccessToken    []byte
	AccessTokenExpiresAt string
	UpdatedAt            string
}

// MCPServerOAuthSummary is the read-only, secret-free projection included in
// McpServerDescriptor responses.
type MCPServerOAuthSummary struct {
	GrantType MCPOAuthGrantType
	TokenURL  string
	ClientID  string
	Scopes    []string
	Resource  string
}

func (r *Repository) ListMCPServerHeaders(ctx context.Context, serverID string) ([]MCPServerHeader, error) {
	return listMCPServerHeadersRows(ctx, r.db, serverID)
}

func listMCPServerHeadersRows(ctx context.Context, q mcpRowsQuerier, serverID string) ([]MCPServerHeader, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT header_name, sealed_value
		FROM mcp_server_headers
		WHERE mcp_server_id = ?
		ORDER BY header_name
	`, serverID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	headers := make([]MCPServerHeader, 0)
	for rows.Next() {
		var h MCPServerHeader
		var sealed []byte
		if err := rows.Scan(&h.Name, &sealed); err != nil {
			return nil, err
		}
		h.SealedValue = append([]byte(nil), sealed...)
		headers = append(headers, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return headers, nil
}

func (r *Repository) ListMCPServerHeaderNames(ctx context.Context, serverID string) ([]string, error) {
	return listMCPServerHeaderNamesRows(ctx, r.db, serverID)
}

// listMCPServerHeaderNamesRows reads ONLY the header names, never touching the
// sealed_value column on read/list paths.
func listMCPServerHeaderNamesRows(ctx context.Context, q mcpRowsQuerier, serverID string) ([]string, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT header_name
		FROM mcp_server_headers
		WHERE mcp_server_id = ?
		ORDER BY header_name
	`, serverID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return names, nil
}

func replaceServerHeadersTx(ctx context.Context, tx *sql.Tx, serverID string, headers []MCPServerHeader) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM mcp_server_headers WHERE mcp_server_id = ?`, serverID); err != nil {
		return err
	}
	for _, h := range headers {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO mcp_server_headers (mcp_server_id, header_name, sealed_value)
			VALUES (?, ?, ?)
		`, serverID, h.Name, h.SealedValue); err != nil {
			return err
		}
	}
	return nil
}

// ReplaceMCPServerHeaders atomically replaces a non-bundled server's sealed
// custom HTTP headers and resets its liveness status to unknown.
func (r *Repository) ReplaceMCPServerHeaders(ctx context.Context, serverID string, headers []MCPServerHeader) (MCPServerRecord, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return MCPServerRecord{}, err
	}
	defer func() { _ = tx.Rollback() }()

	server, err := mcpServerByID(ctx, tx, serverID)
	if errors.Is(err, sql.ErrNoRows) {
		return MCPServerRecord{}, ErrMCPServerNotFound
	}
	if err != nil {
		return MCPServerRecord{}, err
	}
	if server.Tier == MCPServerTierBundled {
		return MCPServerRecord{}, ErrMCPServerBundled
	}
	if err := replaceServerHeadersTx(ctx, tx, serverID, headers); err != nil {
		return MCPServerRecord{}, err
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE mcp_server_status SET status = 'unknown', error = '', checked_at = NULL WHERE mcp_server_id = ?
	`, serverID)
	if err != nil {
		return MCPServerRecord{}, err
	}
	if err := expectOneRow(result, "MCP server status not found"); err != nil {
		return MCPServerRecord{}, err
	}
	record, err := mcpServerByID(ctx, tx, serverID)
	if err != nil {
		return MCPServerRecord{}, err
	}
	if err := tx.Commit(); err != nil {
		return MCPServerRecord{}, err
	}
	return record, nil
}

func (r *Repository) GetMCPServerOAuth(ctx context.Context, serverID string) (*MCPServerOAuthRecord, error) {
	return getMCPServerOAuthRow(ctx, r.db, serverID)
}

func getMCPServerOAuthRow(ctx context.Context, q mcpServerQuerier, serverID string) (*MCPServerOAuthRecord, error) {
	var rec MCPServerOAuthRecord
	var grantType string
	var scopesJSON string
	var sealedSecret, sealedRefresh, sealedAccess []byte
	var expiresAt sql.NullString
	err := q.QueryRowContext(ctx, `
		SELECT mcp_server_id, grant_type, token_url, client_id,
			sealed_client_secret, sealed_refresh_token, scopes_json, resource,
			sealed_access_token, access_token_expires_at, updated_at
		FROM mcp_server_oauth
		WHERE mcp_server_id = ?
	`, serverID).Scan(
		&rec.ServerID,
		&grantType,
		&rec.TokenURL,
		&rec.ClientID,
		&sealedSecret,
		&sealedRefresh,
		&scopesJSON,
		&rec.Resource,
		&sealedAccess,
		&expiresAt,
		&rec.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rec.GrantType = MCPOAuthGrantType(grantType)
	rec.SealedClientSecret = append([]byte(nil), sealedSecret...)
	rec.SealedRefreshToken = append([]byte(nil), sealedRefresh...)
	rec.SealedAccessToken = append([]byte(nil), sealedAccess...)
	rec.AccessTokenExpiresAt = expiresAt.String
	if err := json.Unmarshal([]byte(scopesJSON), &rec.Scopes); err != nil {
		return nil, err
	}
	return &rec, nil
}

// GetMCPServerOAuthSummary reads ONLY non-sensitive OAuth fields for display.
func (r *Repository) GetMCPServerOAuthSummary(ctx context.Context, serverID string) (*MCPServerOAuthSummary, error) {
	return getMCPServerOAuthSummaryRow(ctx, r.db, serverID)
}

func getMCPServerOAuthSummaryRow(ctx context.Context, q mcpServerQuerier, serverID string) (*MCPServerOAuthSummary, error) {
	var summary MCPServerOAuthSummary
	var grantType string
	var scopesJSON string
	err := q.QueryRowContext(ctx, `
		SELECT grant_type, token_url, client_id, scopes_json, resource
		FROM mcp_server_oauth
		WHERE mcp_server_id = ?
	`, serverID).Scan(
		&grantType,
		&summary.TokenURL,
		&summary.ClientID,
		&scopesJSON,
		&summary.Resource,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	summary.GrantType = MCPOAuthGrantType(grantType)
	if err := json.Unmarshal([]byte(scopesJSON), &summary.Scopes); err != nil {
		return nil, err
	}
	return &summary, nil
}

func upsertServerOAuthTx(ctx context.Context, tx *sql.Tx, serverID string, oauth *MCPServerOAuthRecord) error {
	if oauth == nil {
		_, err := tx.ExecContext(ctx, `DELETE FROM mcp_server_oauth WHERE mcp_server_id = ?`, serverID)
		return err
	}
	scopes := oauth.Scopes
	if scopes == nil {
		scopes = []string{}
	}
	scopesJSON, err := json.Marshal(scopes)
	if err != nil {
		return err
	}
	updatedAt := now()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO mcp_server_oauth (
			mcp_server_id, grant_type, token_url, client_id,
			sealed_client_secret, sealed_refresh_token, scopes_json, resource,
			sealed_access_token, access_token_expires_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, NULL, NULL, ?)
		ON CONFLICT(mcp_server_id) DO UPDATE SET
			grant_type = excluded.grant_type,
			token_url = excluded.token_url,
			client_id = excluded.client_id,
			sealed_client_secret = excluded.sealed_client_secret,
			sealed_refresh_token = excluded.sealed_refresh_token,
			scopes_json = excluded.scopes_json,
			resource = excluded.resource,
			sealed_access_token = NULL,
			access_token_expires_at = NULL,
			updated_at = excluded.updated_at
	`,
		serverID,
		string(oauth.GrantType),
		oauth.TokenURL,
		oauth.ClientID,
		nullableBytes(oauth.SealedClientSecret),
		nullableBytes(oauth.SealedRefreshToken),
		string(scopesJSON),
		oauth.Resource,
		updatedAt,
	)
	return err
}

// ReplaceMCPServerOAuth atomically sets or clears a remote_url server's OAuth
// client configuration. Setting OAuth clears any static bearer token on the
// same server and resets liveness to unknown.
func (r *Repository) ReplaceMCPServerOAuth(ctx context.Context, serverID string, oauth *MCPServerOAuthRecord) (MCPServerRecord, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return MCPServerRecord{}, err
	}
	defer func() { _ = tx.Rollback() }()

	server, err := mcpServerByID(ctx, tx, serverID)
	if errors.Is(err, sql.ErrNoRows) {
		return MCPServerRecord{}, ErrMCPServerNotFound
	}
	if err != nil {
		return MCPServerRecord{}, err
	}
	if server.Tier == MCPServerTierBundled {
		return MCPServerRecord{}, ErrMCPServerBundled
	}
	if oauth != nil && server.Tier != MCPServerTierRemoteURL {
		return MCPServerRecord{}, ErrMCPServerOAuthTierUnsupported
	}
	if oauth != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE mcp_servers SET sealed_token = NULL WHERE id = ?`, serverID); err != nil {
			return MCPServerRecord{}, err
		}
	}
	if err := upsertServerOAuthTx(ctx, tx, serverID, oauth); err != nil {
		return MCPServerRecord{}, err
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE mcp_server_status SET status = 'unknown', error = '', checked_at = NULL WHERE mcp_server_id = ?
	`, serverID)
	if err != nil {
		return MCPServerRecord{}, err
	}
	if err := expectOneRow(result, "MCP server status not found"); err != nil {
		return MCPServerRecord{}, err
	}
	record, err := mcpServerByID(ctx, tx, serverID)
	if err != nil {
		return MCPServerRecord{}, err
	}
	if err := tx.Commit(); err != nil {
		return MCPServerRecord{}, err
	}
	return record, nil
}

// UpdateMCPServerOAuthTokens stores a freshly obtained sealed access token
// (and an optionally rotated sealed refresh token) ONLY if the OAuth config's
// updated_at timestamp has not changed since the refresh began.
func (r *Repository) UpdateMCPServerOAuthTokens(
	ctx context.Context,
	serverID string,
	expectedUpdatedAt string,
	sealedAccessToken []byte,
	expiresAt string,
	rotatedSealedRefreshToken []byte,
) (bool, error) {
	var result sql.Result
	var err error
	if len(rotatedSealedRefreshToken) > 0 {
		result, err = r.db.ExecContext(ctx, `
			UPDATE mcp_server_oauth
			SET sealed_access_token = ?, access_token_expires_at = ?, sealed_refresh_token = ?
			WHERE mcp_server_id = ? AND updated_at = ?
		`, nullableBytes(sealedAccessToken), nullableString(sql.NullString{String: expiresAt, Valid: expiresAt != ""}), rotatedSealedRefreshToken, serverID, expectedUpdatedAt)
	} else {
		result, err = r.db.ExecContext(ctx, `
			UPDATE mcp_server_oauth
			SET sealed_access_token = ?, access_token_expires_at = ?
			WHERE mcp_server_id = ? AND updated_at = ?
		`, nullableBytes(sealedAccessToken), nullableString(sql.NullString{String: expiresAt, Valid: expiresAt != ""}), serverID, expectedUpdatedAt)
	}
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	return affected == 1, err
}

// ClearMCPServerOAuthAccessToken evicts a cached OAuth access token (for
// example after a 401 on CallTool) conditionally on updated_at so a concurrent
// SetMcpServerOAuthConfig is never disturbed.
func (r *Repository) ClearMCPServerOAuthAccessToken(ctx context.Context, serverID, expectedUpdatedAt string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE mcp_server_oauth
		SET sealed_access_token = NULL, access_token_expires_at = NULL
		WHERE mcp_server_id = ? AND updated_at = ?
	`, serverID, expectedUpdatedAt)
	return err
}

// MCPServerCredentialGeneration returns a deterministic SHA-256 fingerprint of
// a server's endpoint and configured credentials (static bearer, custom
// headers, and OAuth client config — excluding cached access tokens). Inline
// task polling compares this before every tasks/get or tasks/cancel so a
// rotated credential, changed header, or changed endpoint immediately fences
// further traffic.
func (r *Repository) MCPServerCredentialGeneration(ctx context.Context, serverID string) ([32]byte, string, bool, error) {
	var zero [32]byte
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return zero, "", false, err
	}
	defer func() { _ = tx.Rollback() }()

	sum, url, enabled, err := mcpServerCredentialGenerationTx(ctx, tx, serverID)
	if err != nil {
		return zero, "", false, err
	}
	if err := tx.Commit(); err != nil {
		return zero, "", false, err
	}
	return sum, url, enabled, nil
}

func mcpServerCredentialGenerationTx(ctx context.Context, tx *sql.Tx, serverID string) ([32]byte, string, bool, error) {
	var zero [32]byte
	server, err := mcpServerByID(ctx, tx, serverID)
	if errors.Is(err, sql.ErrNoRows) {
		return zero, "", false, ErrMCPServerNotFound
	}
	if err != nil {
		return zero, "", false, err
	}
	headers, err := listMCPServerHeadersRows(ctx, tx, serverID)
	if err != nil {
		return zero, "", false, err
	}
	oauth, err := getMCPServerOAuthRow(ctx, tx, serverID)
	if err != nil {
		return zero, "", false, err
	}

	h := sha256.New()
	writePart := func(label string, b []byte) {
		_, _ = h.Write([]byte(label))
		_, _ = h.Write([]byte{0})
		_, _ = h.Write(b)
		_, _ = h.Write([]byte{0})
	}
	writePart("url", []byte(server.URL))
	writePart("token", server.SealedToken)
	for _, hdr := range headers {
		writePart("hdr:"+strings.ToLower(hdr.Name), hdr.SealedValue)
	}
	if oauth != nil {
		writePart("oauth:grant", []byte(oauth.GrantType))
		writePart("oauth:url", []byte(oauth.TokenURL))
		writePart("oauth:client", []byte(oauth.ClientID))
		writePart("oauth:updated", []byte(oauth.UpdatedAt))
		writePart("oauth:resource", []byte(oauth.Resource))
	}
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return sum, server.URL, server.Enabled, nil
}
