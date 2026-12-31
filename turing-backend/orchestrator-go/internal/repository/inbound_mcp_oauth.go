package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
)

const (
	InboundMCPOAuthTokenKindAccess  = "access"
	InboundMCPOAuthTokenKindRefresh = "refresh"

	maxOAuthRedirectURIBytes = 512
	maxOAuthChallengeBytes   = 128
	maxOAuthResourceBytes    = 512
	maxOAuthStateBytes       = 512
	maxInboundToolNameBytes  = 256
)

var forbiddenInboundToolServers = map[string]struct{}{
	"integrations": {},
	"web":          {},
	"webhooks":     {},
	"a2a":          {},
	"team":         {},
	"xtools":       {},
}

// NormalizeOAuthRedirectURI validates an exact HTTPS redirect URI with no
// wildcards, userinfo, query parameters, fragments, or control characters.
func NormalizeOAuthRedirectURI(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(trimmed) > maxOAuthRedirectURIBytes || !utf8.ValidString(trimmed) {
		return "", ErrInboundMCPRedirectURIInvalid
	}
	if strings.Contains(trimmed, "*") {
		return "", ErrInboundMCPRedirectURIInvalid
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return "", ErrInboundMCPRedirectURIInvalid
		}
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || !parsed.IsAbs() || !strings.EqualFold(parsed.Scheme, "https") ||
		parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" ||
		parsed.ForceQuery || parsed.Fragment != "" {
		return "", ErrInboundMCPRedirectURIInvalid
	}
	parsed.Scheme = "https"
	parsed.Host = strings.ToLower(parsed.Host)
	return parsed.String(), nil
}

func NormalizeOAuthRedirectURIs(raws []string) ([]string, error) {
	if len(raws) > MaxInboundMCPRedirectURIs {
		return nil, ErrInboundMCPRedirectURIInvalid
	}
	cleaned := make([]string, 0, len(raws))
	for _, raw := range raws {
		uri, err := NormalizeOAuthRedirectURI(raw)
		if err != nil {
			return nil, err
		}
		cleaned = append(cleaned, uri)
	}
	slices.Sort(cleaned)
	return slices.Compact(cleaned), nil
}

// NormalizeInboundAllowedTools validates explicit server/tool allowlists for
// inbound MCP hosts and inbound A2A peers, rejecting remote-egress or recursive
// pseudo-servers fail-closed.
func NormalizeInboundAllowedTools(tools []string) ([]string, error) {
	if len(tools) > MaxInboundMCPAllowedTools {
		return nil, ErrInboundMCPAllowedToolsInvalid
	}
	cleaned := make([]string, 0, len(tools))
	for _, raw := range tools {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || len(trimmed) > maxInboundToolNameBytes || !utf8.ValidString(trimmed) {
			return nil, ErrInboundMCPAllowedToolsInvalid
		}
		for _, r := range trimmed {
			if unicode.IsControl(r) || unicode.IsSpace(r) {
				return nil, ErrInboundMCPAllowedToolsInvalid
			}
		}
		server, tool, ok := strings.Cut(trimmed, "/")
		if !ok || server == "" || tool == "" || strings.Contains(tool, "/") {
			return nil, ErrInboundMCPAllowedToolsInvalid
		}
		if _, blocked := forbiddenInboundToolServers[strings.ToLower(server)]; blocked {
			return nil, ErrInboundMCPAllowedToolsInvalid
		}
		if strings.EqualFold(server, "skills") && strings.HasPrefix(strings.ToLower(tool), "skills.") {
			return nil, ErrInboundMCPAllowedToolsInvalid
		}
		cleaned = append(cleaned, server+"/"+tool)
	}
	slices.Sort(cleaned)
	return slices.Compact(cleaned), nil
}

// HasRemoteMCPServerInTools reports whether any server/tool entry in tools
// names a registered remote_url MCP server (regardless of current enablement
// or tool discovery state), so inbound bridges fail closed against remote
// egress tools even when a remote server is enabled while a run is queued.
func (r *Repository) HasRemoteMCPServerInTools(ctx context.Context, tools []string) (bool, error) {
	checked := make(map[string]struct{}, len(tools))
	for _, entry := range tools {
		serverName, _, ok := strings.Cut(entry, "/")
		if !ok || serverName == "" {
			continue
		}
		key := strings.ToLower(serverName)
		if _, seen := checked[key]; seen {
			continue
		}
		checked[key] = struct{}{}
		var exists bool
		if err := r.db.QueryRowContext(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM mcp_servers
				WHERE LOWER(name) = ? AND tier = 'remote_url'
			)
		`, key).Scan(&exists); err != nil {
			return false, err
		}
		if exists {
			return true, nil
		}
	}
	return false, nil
}

type InboundMCPOAuthAuthRequest struct {
	RequestID           string
	ClientID            string
	ClientName          string
	RedirectURI         string
	RequestedScopes     []string
	ApprovedScopes      []string
	CodeChallenge       string
	CodeChallengeMethod string
	Resource            string
	State               string
	BrowserTokenHash    string
	Status              string
	ExpiresAt           string
	DecidedAt           string
	CreatedAt           string
	UpdatedAt           string
}

type NewInboundMCPOAuthAuthRequest struct {
	RequestID        string
	ClientID         string
	RedirectURI      string
	RequestedScopes  []string
	CodeChallenge    string
	Resource         string
	State            string
	BrowserTokenHash string
	ExpiresAt        string
	Now              time.Time
}

type ApproveInboundMCPOAuthInput struct {
	RequestID           string
	ApprovedScopes      []string
	AllowedSessionIDs   []string
	EgressGranted       bool
	MaxResponseBytes    int
	AllowedTools        []string
	ReplaceAllowedTools bool
	CodeHash            string
	CodeExpiresAt       string
	Now                 time.Time
}

type ConsumeInboundMCPOAuthCodeInput struct {
	CodeHash         string
	ClientID         string
	RedirectURI      string
	Resource         string
	VerifyPKCE       func(codeChallenge string) bool
	AccessTokenID    string
	AccessTokenHash  string
	AccessExpiresAt  string
	RefreshTokenID   string
	RefreshTokenHash string
	RefreshExpiresAt string
	Now              time.Time
}

type IssuedInboundMCPOAuthTokens struct {
	ClientID string
	FamilyID string
	Scopes   []string
	Resource string
}

type RotateInboundMCPOAuthRefreshInput struct {
	RefreshTokenHash    string
	ClientID            string
	RequestedScopes     []string
	NewAccessTokenID    string
	NewAccessTokenHash  string
	NewAccessExpiresAt  string
	NewRefreshTokenID   string
	NewRefreshTokenHash string
	NewRefreshExpiresAt string
	Now                 time.Time
}

type InboundMCPTask struct {
	TaskID    string
	ClientID  string
	RunID     string
	SessionID string
	CreatedAt string
	ExpiresAt string
}

type CancelExternalTaskRunResult struct {
	Accepted     bool
	State        RunState
	Events       []Event
	StoppedTasks []string
}

// purgeStaleUnapprovedOAuthClientsTx reclaims dynamically registered OAuth
// clients that were never approved or used and have outlived
// UnapprovedOAuthClientTTL so unauthenticated DCR callers cannot permanently
// exhaust MaxInboundMCPOAuthDCRClients.
func purgeStaleUnapprovedOAuthClientsTx(ctx context.Context, tx *sql.Tx, at time.Time) error {
	staleCutoff := FormatTimestamp(at.UTC().Add(-UnapprovedOAuthClientTTL))
	current := FormatTimestamp(at.UTC())
	_, err := tx.ExecContext(ctx, `
		DELETE FROM inbound_mcp_clients
		WHERE auth_mode IN ('oauth_public', 'oauth_confidential')
		  AND status = 'active'
		  AND scopes_json = '[]'
		  AND egress_granted = 0
		  AND last_used_at IS NULL
		  AND created_at <= ?
		  AND NOT EXISTS (
		    SELECT 1 FROM inbound_mcp_oauth_tokens t
		    WHERE t.client_id = inbound_mcp_clients.id AND t.revoked_at IS NULL AND t.expires_at > ?
		  )
		  AND NOT EXISTS (
		    SELECT 1 FROM inbound_mcp_oauth_auth_requests r
		    WHERE r.client_id = inbound_mcp_clients.id AND r.status = 'pending' AND r.expires_at > ?
		  )
	`, staleCutoff, current, current)
	return err
}

// CreateInboundMCPOAuthClient registers an OAuth 2.1 client via gated DCR with
// zero scopes, zero permitted sessions, and egress_granted=false until the
// owner approves an authorization request over authenticated public gRPC.
func (r *Repository) CreateInboundMCPOAuthClient(
	ctx context.Context,
	name string,
	authMode string,
	redirectURIs []string,
	clientSecretHash string,
	hostProfile string,
) (InboundMCPClient, error) {
	return r.CreateInboundMCPOAuthClientAt(ctx, name, authMode, redirectURIs, clientSecretHash, hostProfile, time.Now().UTC())
}

func (r *Repository) CreateInboundMCPOAuthClientAt(
	ctx context.Context,
	name string,
	authMode string,
	redirectURIs []string,
	clientSecretHash string,
	hostProfile string,
	at time.Time,
) (InboundMCPClient, error) {
	if at.IsZero() {
		at = time.Now().UTC()
	}
	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" || utf8.RuneCountInString(trimmedName) > MaxInboundMCPClientNameRunes {
		return InboundMCPClient{}, ErrInboundMCPClientNameInvalid
	}
	if authMode != InboundMCPAuthModeOAuthPublic && authMode != InboundMCPAuthModeOAuthConfidential {
		return InboundMCPClient{}, errors.New("invalid OAuth client auth mode")
	}
	if authMode == InboundMCPAuthModeOAuthConfidential && !strings.HasPrefix(clientSecretHash, "sha256:") {
		return InboundMCPClient{}, errors.New("confidential OAuth client requires hashed secret")
	}
	cleanRedirects, err := NormalizeOAuthRedirectURIs(redirectURIs)
	if err != nil || len(cleanRedirects) == 0 {
		return InboundMCPClient{}, ErrInboundMCPRedirectURIInvalid
	}
	cleanProfile := strings.TrimSpace(hostProfile)
	if utf8.RuneCountInString(cleanProfile) > MaxInboundMCPHostProfileRunes {
		return InboundMCPClient{}, ErrInboundMCPClientNameInvalid
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return InboundMCPClient{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := purgeStaleUnapprovedOAuthClientsTx(ctx, tx, at); err != nil {
		return InboundMCPClient{}, err
	}

	var activeOAuthCount int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM inbound_mcp_clients
		WHERE status = 'active' AND auth_mode IN ('oauth_public', 'oauth_confidential')
	`).Scan(&activeOAuthCount); err != nil {
		return InboundMCPClient{}, err
	}
	if activeOAuthCount >= MaxInboundMCPOAuthDCRClients {
		return InboundMCPClient{}, ErrInboundMCPOAuthClientCapReached
	}

	clientID := ids.New("mcpcli")
	// Placeholder non-sha256 token_hash cannot match any static bearer token.
	placeholderHash := "oauth:" + clientID
	// Disambiguate client display name if a DCR caller re-registers the same name.
	storedName := trimmedName
	var nameExists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM inbound_mcp_clients WHERE name = ?`, storedName).Scan(&nameExists); err != nil {
		return InboundMCPClient{}, err
	}
	if nameExists > 0 {
		suffix := " (" + clientID[len(clientID)-6:] + ")"
		maxBase := MaxInboundMCPClientNameRunes - utf8.RuneCountInString(suffix)
		runes := []rune(storedName)
		if len(runes) > maxBase {
			runes = runes[:maxBase]
		}
		storedName = string(runes) + suffix
	}

	redirectsJSON, err := json.Marshal(cleanRedirects)
	if err != nil {
		return InboundMCPClient{}, err
	}
	createdAt := FormatTimestamp(at.UTC())
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO inbound_mcp_clients (
			id, name, token_hash, token_hint, scopes_json, allowed_session_ids_json,
			status, revoked_at, last_used_at, created_at, updated_at,
			auth_mode, redirect_uris_json, oauth_client_secret_hash,
			egress_granted, max_response_bytes, allowed_tools_json, host_profile
		) VALUES (?, ?, ?, '', '[]', '[]', 'active', NULL, NULL, ?, ?, ?, ?, ?, 0, ?, '[]', ?)
	`,
		clientID, storedName, placeholderHash, createdAt, createdAt,
		authMode, string(redirectsJSON), strings.TrimSpace(clientSecretHash),
		DefaultInboundMCPMaxRespBytes, cleanProfile,
	); err != nil {
		if isUniqueViolation(err) {
			return InboundMCPClient{}, ErrInboundMCPClientNameTaken
		}
		return InboundMCPClient{}, err
	}
	if err := tx.Commit(); err != nil {
		return InboundMCPClient{}, err
	}
	return r.GetInboundMCPClient(ctx, clientID)
}

func (r *Repository) CreateInboundMCPOAuthAuthRequest(ctx context.Context, input NewInboundMCPOAuthAuthRequest) (InboundMCPOAuthAuthRequest, error) {
	if strings.TrimSpace(input.ClientID) == "" {
		return InboundMCPOAuthAuthRequest{}, ErrInboundMCPClientNotFound
	}
	cleanRedirect, err := NormalizeOAuthRedirectURI(input.RedirectURI)
	if err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	cleanScopes, err := normalizeInboundMCPScopes(input.RequestedScopes)
	if err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	challenge := strings.TrimSpace(input.CodeChallenge)
	if len(challenge) < 43 || len(challenge) > maxOAuthChallengeBytes {
		return InboundMCPOAuthAuthRequest{}, ErrInboundMCPOAuthPKCEFailed
	}
	if len(input.Resource) > maxOAuthResourceBytes || len(input.State) > maxOAuthStateBytes {
		return InboundMCPOAuthAuthRequest{}, errors.New("OAuth authorize parameters exceed bounds")
	}
	scopesJSON, err := json.Marshal(cleanScopes)
	if err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	requestID := strings.TrimSpace(input.RequestID)
	if requestID == "" {
		requestID = ids.New("mcpauth")
	}
	at := input.Now
	if at.IsZero() {
		at = time.Now().UTC()
	}
	createdAt := FormatTimestamp(at.UTC())
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var clientStatus, clientName, redirectsJSON string
	if err := tx.QueryRowContext(ctx, `
		SELECT status, name, redirect_uris_json FROM inbound_mcp_clients WHERE id = ?
	`, input.ClientID).Scan(&clientStatus, &clientName, &redirectsJSON); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return InboundMCPOAuthAuthRequest{}, ErrInboundMCPClientNotFound
		}
		return InboundMCPOAuthAuthRequest{}, err
	}
	if clientStatus != InboundMCPClientStatusActive {
		return InboundMCPOAuthAuthRequest{}, ErrInboundMCPClientRevoked
	}
	var allowedRedirects []string
	if err := json.Unmarshal([]byte(redirectsJSON), &allowedRedirects); err != nil || !slices.Contains(allowedRedirects, cleanRedirect) {
		return InboundMCPOAuthAuthRequest{}, ErrInboundMCPRedirectURIInvalid
	}

	// Expire stale pending requests before enforcing per-client and global
	// pending caps so unauthenticated /oauth/authorize callers cannot flood
	// SQLite or hide legitimate owner approvals.
	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_oauth_auth_requests
		SET status = 'expired', updated_at = ?
		WHERE status = 'pending' AND expires_at <= ?
	`, createdAt, createdAt); err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	var clientPending, globalPending int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM inbound_mcp_oauth_auth_requests
		WHERE client_id = ? AND status = 'pending'
	`, input.ClientID).Scan(&clientPending); err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	if clientPending >= MaxPendingOAuthAuthRequestsPerClient {
		return InboundMCPOAuthAuthRequest{}, ErrInboundMCPOAuthPendingCapReached
	}
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM inbound_mcp_oauth_auth_requests
		WHERE status = 'pending'
	`).Scan(&globalPending); err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	if globalPending >= MaxPendingOAuthAuthRequestsGlobal {
		return InboundMCPOAuthAuthRequest{}, ErrInboundMCPOAuthPendingCapReached
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO inbound_mcp_oauth_auth_requests (
			id, client_id, redirect_uri, requested_scopes_json, approved_scopes_json,
			code_challenge, code_challenge_method, resource, state, browser_token_hash,
			status, expires_at, decided_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, '[]', ?, 'S256', ?, ?, ?, 'pending', ?, NULL, ?, ?)
	`,
		requestID, input.ClientID, cleanRedirect, string(scopesJSON),
		challenge, strings.TrimSpace(input.Resource), input.State, strings.TrimSpace(input.BrowserTokenHash),
		input.ExpiresAt, createdAt, createdAt,
	); err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	if err := tx.Commit(); err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	return r.GetInboundMCPOAuthAuthRequest(ctx, requestID)
}

func (r *Repository) GetInboundMCPOAuthAuthRequest(ctx context.Context, requestID string) (InboundMCPOAuthAuthRequest, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT req.id, req.client_id, c.name, req.redirect_uri,
		       req.requested_scopes_json, req.approved_scopes_json,
		       req.code_challenge, req.code_challenge_method, req.resource, req.state,
		       req.browser_token_hash, req.status, req.expires_at,
		       COALESCE(req.decided_at, ''), req.created_at, req.updated_at
		FROM inbound_mcp_oauth_auth_requests req
		JOIN inbound_mcp_clients c ON c.id = req.client_id
		WHERE req.id = ?
	`, requestID)
	rec, err := scanInboundMCPOAuthAuthRequest(row)
	if errors.Is(err, sql.ErrNoRows) {
		return InboundMCPOAuthAuthRequest{}, ErrInboundMCPOAuthRequestNotFound
	}
	return rec, err
}

func (r *Repository) ListInboundMCPOAuthAuthRequests(ctx context.Context, clientID string, at time.Time) ([]InboundMCPOAuthAuthRequest, error) {
	current := FormatTimestamp(at.UTC())
	// Lazily transition expired pending rows before listing.
	_, _ = r.db.ExecContext(ctx, `
		UPDATE inbound_mcp_oauth_auth_requests
		SET status = 'expired', updated_at = ?
		WHERE status = 'pending' AND expires_at <= ?
	`, current, current)

	query := `
		SELECT req.id, req.client_id, c.name, req.redirect_uri,
		       req.requested_scopes_json, req.approved_scopes_json,
		       req.code_challenge, req.code_challenge_method, req.resource, req.state,
		       req.browser_token_hash, req.status, req.expires_at,
		       COALESCE(req.decided_at, ''), req.created_at, req.updated_at
		FROM inbound_mcp_oauth_auth_requests req
		JOIN inbound_mcp_clients c ON c.id = req.client_id
	`
	var args []any
	if clientID != "" {
		query += ` WHERE req.client_id = ?`
		args = append(args, clientID)
	}
	query += ` ORDER BY CASE req.status WHEN 'pending' THEN 0 ELSE 1 END, req.created_at DESC, req.id LIMIT 100`
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []InboundMCPOAuthAuthRequest
	for rows.Next() {
		rec, err := scanInboundMCPOAuthAuthRequest(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *Repository) ApproveInboundMCPOAuthAuthRequest(ctx context.Context, input ApproveInboundMCPOAuthInput) (InboundMCPOAuthAuthRequest, error) {
	if !strings.HasPrefix(input.CodeHash, "sha256:") {
		return InboundMCPOAuthAuthRequest{}, errors.New("authorization code hash is required")
	}
	approvedScopes, err := normalizeInboundMCPScopes(input.ApprovedScopes)
	if err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	allowedSessions, err := normalizeInboundMCPAllowedSessions(input.AllowedSessionIDs)
	if err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	if input.MaxResponseBytes != 0 &&
		(input.MaxResponseBytes < MinInboundMCPMaxRespBytes || input.MaxResponseBytes > MaxInboundMCPMaxRespBytes) {
		return InboundMCPOAuthAuthRequest{}, ErrInboundMCPMaxRespBytesInvalid
	}
	var allowedTools []string
	replaceTools := len(input.AllowedTools) > 0 || input.ReplaceAllowedTools
	if replaceTools {
		allowedTools, err = NormalizeInboundAllowedTools(input.AllowedTools)
		if err != nil {
			return InboundMCPOAuthAuthRequest{}, err
		}
	}
	scopesJSON, err := json.Marshal(approvedScopes)
	if err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	sessionsJSON, err := json.Marshal(allowedSessions)
	if err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	at := input.Now
	if at.IsZero() {
		at = time.Now().UTC()
	}
	ts := FormatTimestamp(at.UTC())

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		clientID, clientStatus, redirectURI, codeChallenge, resource, reqStatus, expiresAt string
		existingMaxResp                                                                    int
		existingToolsJSON                                                                  string
	)
	if err := tx.QueryRowContext(ctx, `
		SELECT req.client_id, c.status, req.redirect_uri, req.code_challenge, req.resource, req.status, req.expires_at,
		       c.max_response_bytes, c.allowed_tools_json
		FROM inbound_mcp_oauth_auth_requests req
		JOIN inbound_mcp_clients c ON c.id = req.client_id
		WHERE req.id = ?
	`, input.RequestID).Scan(
		&clientID, &clientStatus, &redirectURI, &codeChallenge, &resource, &reqStatus, &expiresAt,
		&existingMaxResp, &existingToolsJSON,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return InboundMCPOAuthAuthRequest{}, ErrInboundMCPOAuthRequestNotFound
		}
		return InboundMCPOAuthAuthRequest{}, err
	}
	if clientStatus != InboundMCPClientStatusActive {
		return InboundMCPOAuthAuthRequest{}, ErrInboundMCPClientRevoked
	}
	if reqStatus != InboundMCPOAuthRequestPending {
		return InboundMCPOAuthAuthRequest{}, ErrInboundMCPOAuthRequestNotPending
	}
	expTime, parseErr := time.Parse(time.RFC3339Nano, expiresAt)
	if parseErr != nil || !at.Before(expTime) {
		_, _ = tx.ExecContext(ctx, `
			UPDATE inbound_mcp_oauth_auth_requests SET status = 'expired', updated_at = ? WHERE id = ?
		`, ts, input.RequestID)
		_ = tx.Commit()
		return InboundMCPOAuthAuthRequest{}, ErrInboundMCPOAuthRequestExpired
	}

	maxRespBytes := existingMaxResp
	if input.MaxResponseBytes != 0 {
		maxRespBytes = input.MaxResponseBytes
	}
	toolsJSONStr := existingToolsJSON
	if replaceTools {
		toolsJSON, marshalErr := json.Marshal(allowedTools)
		if marshalErr != nil {
			return InboundMCPOAuthAuthRequest{}, marshalErr
		}
		toolsJSONStr = string(toolsJSON)
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_clients
		SET scopes_json = ?, allowed_session_ids_json = ?, egress_granted = ?,
		    max_response_bytes = ?, allowed_tools_json = ?, updated_at = ?
		WHERE id = ?
	`, string(scopesJSON), string(sessionsJSON), boolToInt(input.EgressGranted),
		maxRespBytes, toolsJSONStr, ts, clientID); err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	if !slices.Contains(approvedScopes, InboundMCPScopeEventsSubscribe) || !input.EgressGranted {
		if _, err := tx.ExecContext(ctx, `
			UPDATE inbound_mcp_event_subscriptions
			SET status = 'revoked', updated_at = ?
			WHERE client_id = ? AND status = 'active'
		`, ts, clientID); err != nil {
			return InboundMCPOAuthAuthRequest{}, err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_oauth_auth_requests
		SET status = 'approved', approved_scopes_json = ?, decided_at = ?, updated_at = ?
		WHERE id = ?
	`, string(scopesJSON), ts, ts, input.RequestID); err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	familyID := ids.New("mcpfam")
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO inbound_mcp_oauth_auth_codes (
			code_hash, request_id, client_id, redirect_uri, code_challenge,
			resource, scopes_json, family_id, expires_at, consumed_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, ?)
	`, input.CodeHash, input.RequestID, clientID, redirectURI, codeChallenge,
		resource, string(scopesJSON), familyID, input.CodeExpiresAt, ts); err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	if err := tx.Commit(); err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	return r.GetInboundMCPOAuthAuthRequest(ctx, input.RequestID)
}

func (r *Repository) DenyInboundMCPOAuthAuthRequest(ctx context.Context, requestID string, at time.Time) (InboundMCPOAuthAuthRequest, error) {
	if at.IsZero() {
		at = time.Now().UTC()
	}
	ts := FormatTimestamp(at.UTC())
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var reqStatus string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM inbound_mcp_oauth_auth_requests WHERE id = ?`, requestID).Scan(&reqStatus); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return InboundMCPOAuthAuthRequest{}, ErrInboundMCPOAuthRequestNotFound
		}
		return InboundMCPOAuthAuthRequest{}, err
	}
	if reqStatus != InboundMCPOAuthRequestPending {
		return InboundMCPOAuthAuthRequest{}, ErrInboundMCPOAuthRequestNotPending
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_oauth_auth_requests
		SET status = 'denied', decided_at = ?, updated_at = ?
		WHERE id = ?
	`, ts, ts, requestID); err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	if err := tx.Commit(); err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	return r.GetInboundMCPOAuthAuthRequest(ctx, requestID)
}

// ConsumeInboundMCPOAuthAuthCodeAndIssueTokens exchanges a single-use OAuth 2.1
// authorization code with mandatory PKCE S256 verification for a fresh access +
// rotating refresh token pair. Replaying an already-consumed code revokes the
// entire grant family immediately and commits that revocation.
func (r *Repository) ConsumeInboundMCPOAuthAuthCodeAndIssueTokens(
	ctx context.Context,
	input ConsumeInboundMCPOAuthCodeInput,
) (IssuedInboundMCPOAuthTokens, error) {
	if !strings.HasPrefix(input.CodeHash, "sha256:") || input.VerifyPKCE == nil {
		return IssuedInboundMCPOAuthTokens{}, ErrInboundMCPOAuthCodeInvalid
	}
	at := input.Now
	if at.IsZero() {
		at = time.Now().UTC()
	}
	ts := FormatTimestamp(at.UTC())

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return IssuedInboundMCPOAuthTokens{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		clientID, clientStatus, clientScopesJSON string
		redirectURI, codeChallenge, resource     string
		scopesJSON, familyID, expiresAt          string
		consumedAt                               sql.NullString
	)
	if err := tx.QueryRowContext(ctx, `
		SELECT ac.client_id, c.status, c.scopes_json, ac.redirect_uri, ac.code_challenge,
		       ac.resource, ac.scopes_json, ac.family_id, ac.expires_at, ac.consumed_at
		FROM inbound_mcp_oauth_auth_codes ac
		JOIN inbound_mcp_clients c ON c.id = ac.client_id
		WHERE ac.code_hash = ?
	`, input.CodeHash).Scan(
		&clientID, &clientStatus, &clientScopesJSON, &redirectURI, &codeChallenge,
		&resource, &scopesJSON, &familyID, &expiresAt, &consumedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return IssuedInboundMCPOAuthTokens{}, ErrInboundMCPOAuthCodeInvalid
		}
		return IssuedInboundMCPOAuthTokens{}, err
	}

	if consumedAt.Valid {
		// OAuth 2.1 §4.1.2: authorization code replay revokes all tokens issued
		// from that authorization grant.
		if _, revErr := tx.ExecContext(ctx, `
			UPDATE inbound_mcp_oauth_tokens
			SET revoked_at = ?
			WHERE family_id = ? AND revoked_at IS NULL
		`, ts, familyID); revErr != nil {
			return IssuedInboundMCPOAuthTokens{}, revErr
		}
		if commitErr := tx.Commit(); commitErr != nil {
			return IssuedInboundMCPOAuthTokens{}, commitErr
		}
		return IssuedInboundMCPOAuthTokens{}, ErrInboundMCPOAuthCodeReplayed
	}

	if clientStatus != InboundMCPClientStatusActive || clientID != input.ClientID || redirectURI != input.RedirectURI {
		return IssuedInboundMCPOAuthTokens{}, ErrInboundMCPOAuthCodeInvalid
	}
	if resource != "" && input.Resource != "" && resource != input.Resource {
		return IssuedInboundMCPOAuthTokens{}, ErrInboundMCPOAuthCodeInvalid
	}
	expTime, parseErr := time.Parse(time.RFC3339Nano, expiresAt)
	if parseErr != nil || !at.Before(expTime) {
		return IssuedInboundMCPOAuthTokens{}, ErrInboundMCPOAuthCodeInvalid
	}
	if !input.VerifyPKCE(codeChallenge) {
		return IssuedInboundMCPOAuthTokens{}, ErrInboundMCPOAuthPKCEFailed
	}

	var codeScopes, clientScopes []string
	if err := json.Unmarshal([]byte(scopesJSON), &codeScopes); err != nil {
		return IssuedInboundMCPOAuthTokens{}, err
	}
	if err := json.Unmarshal([]byte(clientScopesJSON), &clientScopes); err != nil {
		return IssuedInboundMCPOAuthTokens{}, err
	}
	effectiveScopes := intersectScopes(codeScopes, clientScopes)
	effectiveJSON, err := json.Marshal(effectiveScopes)
	if err != nil {
		return IssuedInboundMCPOAuthTokens{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_oauth_auth_codes SET consumed_at = ? WHERE code_hash = ? AND consumed_at IS NULL
	`, ts, input.CodeHash); err != nil {
		return IssuedInboundMCPOAuthTokens{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO inbound_mcp_oauth_tokens (
			id, client_id, family_id, token_kind, token_hash, scopes_json, resource,
			expires_at, revoked_at, replaced_by_id, created_at, last_used_at
		) VALUES (?, ?, ?, 'access', ?, ?, ?, ?, NULL, NULL, ?, NULL)
	`, input.AccessTokenID, clientID, familyID, input.AccessTokenHash, string(effectiveJSON), resource, input.AccessExpiresAt, ts); err != nil {
		return IssuedInboundMCPOAuthTokens{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO inbound_mcp_oauth_tokens (
			id, client_id, family_id, token_kind, token_hash, scopes_json, resource,
			expires_at, revoked_at, replaced_by_id, created_at, last_used_at
		) VALUES (?, ?, ?, 'refresh', ?, ?, ?, ?, NULL, NULL, ?, NULL)
	`, input.RefreshTokenID, clientID, familyID, input.RefreshTokenHash, string(effectiveJSON), resource, input.RefreshExpiresAt, ts); err != nil {
		return IssuedInboundMCPOAuthTokens{}, err
	}
	if err := tx.Commit(); err != nil {
		return IssuedInboundMCPOAuthTokens{}, err
	}
	return IssuedInboundMCPOAuthTokens{
		ClientID: clientID,
		FamilyID: familyID,
		Scopes:   effectiveScopes,
		Resource: resource,
	}, nil
}

// RotateInboundMCPOAuthRefreshToken rotates a single-use refresh token into a
// new access + refresh pair in the same family. Reuse of an already-rotated or
// revoked refresh token revokes the entire token family immediately.
func (r *Repository) RotateInboundMCPOAuthRefreshToken(
	ctx context.Context,
	input RotateInboundMCPOAuthRefreshInput,
) (IssuedInboundMCPOAuthTokens, error) {
	if !strings.HasPrefix(input.RefreshTokenHash, "sha256:") {
		return IssuedInboundMCPOAuthTokens{}, ErrInboundMCPOAuthTokenInvalid
	}
	at := input.Now
	if at.IsZero() {
		at = time.Now().UTC()
	}
	ts := FormatTimestamp(at.UTC())

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return IssuedInboundMCPOAuthTokens{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		tokenID, clientID, clientStatus, clientScopesJSON string
		familyID, tokenKind, scopesJSON, resource         string
		expiresAt                                         string
		revokedAt, replacedByID                           sql.NullString
	)
	if err := tx.QueryRowContext(ctx, `
		SELECT t.id, t.client_id, c.status, c.scopes_json,
		       t.family_id, t.token_kind, t.scopes_json, t.resource,
		       t.expires_at, t.revoked_at, t.replaced_by_id
		FROM inbound_mcp_oauth_tokens t
		JOIN inbound_mcp_clients c ON c.id = t.client_id
		WHERE t.token_hash = ?
	`, input.RefreshTokenHash).Scan(
		&tokenID, &clientID, &clientStatus, &clientScopesJSON,
		&familyID, &tokenKind, &scopesJSON, &resource,
		&expiresAt, &revokedAt, &replacedByID,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return IssuedInboundMCPOAuthTokens{}, ErrInboundMCPOAuthTokenInvalid
		}
		return IssuedInboundMCPOAuthTokens{}, err
	}
	if tokenKind != InboundMCPOAuthTokenKindRefresh || clientID != input.ClientID {
		return IssuedInboundMCPOAuthTokens{}, ErrInboundMCPOAuthTokenInvalid
	}
	if replacedByID.Valid || revokedAt.Valid {
		// OAuth 2.1 §4.3.1: refresh token reuse revokes the entire token family.
		if _, revErr := tx.ExecContext(ctx, `
			UPDATE inbound_mcp_oauth_tokens
			SET revoked_at = ?
			WHERE family_id = ? AND revoked_at IS NULL
		`, ts, familyID); revErr != nil {
			return IssuedInboundMCPOAuthTokens{}, revErr
		}
		if commitErr := tx.Commit(); commitErr != nil {
			return IssuedInboundMCPOAuthTokens{}, commitErr
		}
		return IssuedInboundMCPOAuthTokens{}, ErrInboundMCPOAuthTokenReused
	}
	if clientStatus != InboundMCPClientStatusActive {
		return IssuedInboundMCPOAuthTokens{}, ErrInboundMCPClientRevoked
	}
	expTime, parseErr := time.Parse(time.RFC3339Nano, expiresAt)
	if parseErr != nil || !at.Before(expTime) {
		return IssuedInboundMCPOAuthTokens{}, ErrInboundMCPOAuthTokenInvalid
	}

	var tokenScopes, clientScopes []string
	if err := json.Unmarshal([]byte(scopesJSON), &tokenScopes); err != nil {
		return IssuedInboundMCPOAuthTokens{}, err
	}
	if err := json.Unmarshal([]byte(clientScopesJSON), &clientScopes); err != nil {
		return IssuedInboundMCPOAuthTokens{}, err
	}
	effectiveScopes := intersectScopes(tokenScopes, clientScopes)
	if len(input.RequestedScopes) > 0 {
		requested, err := normalizeInboundMCPScopes(input.RequestedScopes)
		if err != nil {
			return IssuedInboundMCPOAuthTokens{}, err
		}
		// Requested scopes must not exceed previously granted or current scopes.
		for _, reqScope := range requested {
			if !slices.Contains(effectiveScopes, reqScope) {
				return IssuedInboundMCPOAuthTokens{}, ErrInboundMCPScopeInvalid
			}
		}
		effectiveScopes = requested
	}
	effectiveJSON, err := json.Marshal(effectiveScopes)
	if err != nil {
		return IssuedInboundMCPOAuthTokens{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_oauth_tokens
		SET revoked_at = ?, replaced_by_id = ?, last_used_at = ?
		WHERE id = ? AND revoked_at IS NULL
	`, ts, input.NewRefreshTokenID, ts, tokenID); err != nil {
		return IssuedInboundMCPOAuthTokens{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO inbound_mcp_oauth_tokens (
			id, client_id, family_id, token_kind, token_hash, scopes_json, resource,
			expires_at, revoked_at, replaced_by_id, created_at, last_used_at
		) VALUES (?, ?, ?, 'access', ?, ?, ?, ?, NULL, NULL, ?, NULL)
	`, input.NewAccessTokenID, clientID, familyID, input.NewAccessTokenHash, string(effectiveJSON), resource, input.NewAccessExpiresAt, ts); err != nil {
		return IssuedInboundMCPOAuthTokens{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO inbound_mcp_oauth_tokens (
			id, client_id, family_id, token_kind, token_hash, scopes_json, resource,
			expires_at, revoked_at, replaced_by_id, created_at, last_used_at
		) VALUES (?, ?, ?, 'refresh', ?, ?, ?, ?, NULL, NULL, ?, NULL)
	`, input.NewRefreshTokenID, clientID, familyID, input.NewRefreshTokenHash, string(effectiveJSON), resource, input.NewRefreshExpiresAt, ts); err != nil {
		return IssuedInboundMCPOAuthTokens{}, err
	}
	if err := tx.Commit(); err != nil {
		return IssuedInboundMCPOAuthTokens{}, err
	}
	return IssuedInboundMCPOAuthTokens{
		ClientID: clientID,
		FamilyID: familyID,
		Scopes:   effectiveScopes,
		Resource: resource,
	}, nil
}

// RevokeInboundMCPOAuthToken revokes an OAuth access token (or an entire token
// family when revoking a refresh token) owned by clientID.
func (r *Repository) RevokeInboundMCPOAuthToken(ctx context.Context, clientID, tokenHash string, at time.Time) (string, bool, error) {
	if !strings.HasPrefix(tokenHash, "sha256:") {
		return "", false, nil
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	ts := FormatTimestamp(at.UTC())
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", false, err
	}
	defer func() { _ = tx.Rollback() }()

	var tokenID, ownerID, familyID, kind string
	err = tx.QueryRowContext(ctx, `
		SELECT id, client_id, family_id, token_kind
		FROM inbound_mcp_oauth_tokens
		WHERE token_hash = ?
	`, tokenHash).Scan(&tokenID, &ownerID, &familyID, &kind)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if clientID != "" && ownerID != clientID {
		return "", false, nil
	}
	if kind == InboundMCPOAuthTokenKindRefresh {
		if _, err := tx.ExecContext(ctx, `
			UPDATE inbound_mcp_oauth_tokens SET revoked_at = ? WHERE family_id = ? AND revoked_at IS NULL
		`, ts, familyID); err != nil {
			return "", false, err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `
			UPDATE inbound_mcp_oauth_tokens SET revoked_at = ? WHERE id = ? AND revoked_at IS NULL
		`, ts, tokenID); err != nil {
			return "", false, err
		}
	}
	if err := tx.Commit(); err != nil {
		return "", false, err
	}
	return familyID, true, nil
}

// AuthenticateInboundMCPToken resolves either a static bearer token on
// inbound_mcp_clients OR an active, unexpired OAuth 2.1 access token on
// inbound_mcp_oauth_tokens. For OAuth tokens, the returned client carries the
// intersection of the token's granted scopes and the client's live scopes so
// owner scope narrowing takes effect immediately.
func (r *Repository) AuthenticateInboundMCPToken(ctx context.Context, tokenHash string, at time.Time) (InboundMCPClient, string, error) {
	if !strings.HasPrefix(tokenHash, "sha256:") {
		return InboundMCPClient{}, "", ErrInboundMCPClientNotFound
	}
	if client, err := r.AuthenticateInboundMCPClient(ctx, tokenHash); err == nil {
		return client, "", nil
	} else if !errors.Is(err, ErrInboundMCPClientNotFound) {
		return InboundMCPClient{}, "", err
	}

	if at.IsZero() {
		at = time.Now().UTC()
	}
	var tokenID, clientID, tokenScopesJSON, expiresAt string
	err := r.db.QueryRowContext(ctx, `
		SELECT t.id, t.client_id, t.scopes_json, t.expires_at
		FROM inbound_mcp_oauth_tokens t
		JOIN inbound_mcp_clients c ON c.id = t.client_id
		WHERE t.token_hash = ?
		  AND t.token_kind = 'access'
		  AND t.revoked_at IS NULL
		  AND c.status = 'active'
	`, tokenHash).Scan(&tokenID, &clientID, &tokenScopesJSON, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return InboundMCPClient{}, "", ErrInboundMCPClientNotFound
	}
	if err != nil {
		return InboundMCPClient{}, "", err
	}
	expTime, parseErr := time.Parse(time.RFC3339Nano, expiresAt)
	if parseErr != nil || !at.Before(expTime) {
		return InboundMCPClient{}, "", ErrInboundMCPClientNotFound
	}
	client, err := r.GetInboundMCPClient(ctx, clientID)
	if err != nil {
		return InboundMCPClient{}, "", err
	}
	if client.Status != InboundMCPClientStatusActive {
		return InboundMCPClient{}, "", ErrInboundMCPClientNotFound
	}
	var tokenScopes []string
	if err := json.Unmarshal([]byte(tokenScopesJSON), &tokenScopes); err != nil {
		return InboundMCPClient{}, "", err
	}
	client.Scopes = intersectScopes(client.Scopes, tokenScopes)
	return client, tokenID, nil
}

func (r *Repository) TouchInboundMCPOAuthTokenLastUsed(ctx context.Context, tokenID string) error {
	if tokenID == "" {
		return nil
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE inbound_mcp_oauth_tokens SET last_used_at = ? WHERE id = ? AND revoked_at IS NULL
	`, now(), tokenID)
	return err
}

// CreateOrGetInboundMCPTask binds an opaque task handle to (clientID, runID)
// idempotently so replayed submits return the same handle.
func (r *Repository) CreateOrGetInboundMCPTask(
	ctx context.Context,
	taskID, clientID, runID, sessionID, expiresAt string,
) (InboundMCPTask, error) {
	createdAt := now()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return InboundMCPTask{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var existing InboundMCPTask
	err = tx.QueryRowContext(ctx, `
		SELECT task_id, client_id, run_id, session_id, created_at, expires_at
		FROM inbound_mcp_tasks
		WHERE client_id = ? AND run_id = ?
	`, clientID, runID).Scan(
		&existing.TaskID, &existing.ClientID, &existing.RunID,
		&existing.SessionID, &existing.CreatedAt, &existing.ExpiresAt,
	)
	if err == nil {
		if err := tx.Commit(); err != nil {
			return InboundMCPTask{}, err
		}
		return existing, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return InboundMCPTask{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO inbound_mcp_tasks (task_id, client_id, run_id, session_id, created_at, expires_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, taskID, clientID, runID, sessionID, createdAt, expiresAt); err != nil {
		return InboundMCPTask{}, err
	}
	if err := tx.Commit(); err != nil {
		return InboundMCPTask{}, err
	}
	return InboundMCPTask{
		TaskID:    taskID,
		ClientID:  clientID,
		RunID:     runID,
		SessionID: sessionID,
		CreatedAt: createdAt,
		ExpiresAt: expiresAt,
	}, nil
}

// GetInboundMCPTaskForClient resolves an opaque task handle strictly within
// the owning client's scope and expiry window.
func (r *Repository) GetInboundMCPTaskForClient(ctx context.Context, clientID, taskID string, at time.Time) (InboundMCPTask, error) {
	if clientID == "" || taskID == "" {
		return InboundMCPTask{}, ErrInboundMCPTaskNotFound
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	var task InboundMCPTask
	err := r.db.QueryRowContext(ctx, `
		SELECT task_id, client_id, run_id, session_id, created_at, expires_at
		FROM inbound_mcp_tasks
		WHERE task_id = ? AND client_id = ?
	`, taskID, clientID).Scan(
		&task.TaskID, &task.ClientID, &task.RunID,
		&task.SessionID, &task.CreatedAt, &task.ExpiresAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return InboundMCPTask{}, ErrInboundMCPTaskNotFound
	}
	if err != nil {
		return InboundMCPTask{}, err
	}
	expTime, parseErr := time.Parse(time.RFC3339Nano, task.ExpiresAt)
	if parseErr != nil || !at.Before(expTime) {
		return InboundMCPTask{}, ErrInboundMCPTaskNotFound
	}
	return task, nil
}

// CancelExternalTaskRun cancels a run started by an external inbound MCP host
// or inbound A2A peer using runoutcome.AbandonedCancellation() (never claiming
// direct desktop user intent). Already-terminal runs return Accepted=false.
func (r *Repository) CancelExternalTaskRun(
	ctx context.Context,
	sessionID, runID, actorType, actorID, auditAction string,
) (CancelExternalTaskRunResult, error) {
	unlock, err := lockSessionDecision(ctx, sessionID)
	if err != nil {
		return CancelExternalTaskRunResult{}, err
	}
	defer unlock()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return CancelExternalTaskRunResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	row, _, err := visibleCancellationRunTx(ctx, tx, sessionID, runID)
	if err != nil {
		return CancelExternalTaskRunResult{}, err
	}
	res := CancelExternalTaskRunResult{State: row.state()}
	if !isTerminalLifecycle(row.lifecycle) {
		transition, err := cancelRunTx(ctx, tx, CancelRunInput{
			RunID:              runID,
			AssistantMessageID: row.assistantMessageID,
			resolveVersionInTx: true,
			Cancellation:       runoutcome.AbandonedCancellation(),
		})
		if err != nil {
			return CancelExternalTaskRunResult{}, err
		}
		res.Accepted = true
		res.State = transition.State
		res.Events = transition.Events
		res.StoppedTasks = transition.StoppedTasks
		if auditAction != "" {
			if err := recordAuditTx(ctx, tx, runID, actorType, actorID, auditAction, runID, `{"status":"cancelled"}`); err != nil {
				return CancelExternalTaskRunResult{}, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return CancelExternalTaskRunResult{}, err
	}
	return res, nil
}

// PurgeExpiredInboundBridgeState removes expired OAuth auth requests/codes/tokens
// and expired inbound MCP/A2A task handles. Safe to run periodically on the
// maintenance loop.
func (r *Repository) PurgeExpiredInboundBridgeState(ctx context.Context, at time.Time) error {
	if at.IsZero() {
		at = time.Now().UTC()
	}
	cutoff := FormatTimestamp(at.UTC())
	// Keep recently revoked/consumed rows for 24h so refresh-token reuse and
	// auth-code replay detection remain active over their replay window.
	gcCutoff := FormatTimestamp(at.UTC().Add(-24 * time.Hour))

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_oauth_auth_requests
		SET status = 'expired', updated_at = ?
		WHERE status = 'pending' AND expires_at <= ?
	`, cutoff, cutoff); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM inbound_mcp_oauth_auth_codes
		WHERE expires_at <= ? AND (consumed_at IS NULL OR consumed_at <= ?)
	`, gcCutoff, gcCutoff); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM inbound_mcp_oauth_tokens
		WHERE expires_at <= ? AND (revoked_at IS NULL OR revoked_at <= ?)
	`, gcCutoff, gcCutoff); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM inbound_mcp_oauth_auth_requests
		WHERE status <> 'pending' AND expires_at <= ?
	`, gcCutoff); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM inbound_mcp_tasks WHERE expires_at <= ?
	`, cutoff); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM inbound_a2a_tasks WHERE expires_at <= ?
	`, cutoff); err != nil {
		return err
	}
	if err := purgeStaleUnapprovedOAuthClientsTx(ctx, tx, at); err != nil {
		return err
	}
	return tx.Commit()
}

func intersectScopes(a, b []string) []string {
	out := make([]string, 0, min(len(a), len(b)))
	for _, item := range a {
		if slices.Contains(b, item) {
			out = append(out, item)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func scanInboundMCPOAuthAuthRequest(scanner interface{ Scan(...any) error }) (InboundMCPOAuthAuthRequest, error) {
	var rec InboundMCPOAuthAuthRequest
	var reqScopesJSON, appScopesJSON string
	if err := scanner.Scan(
		&rec.RequestID, &rec.ClientID, &rec.ClientName, &rec.RedirectURI,
		&reqScopesJSON, &appScopesJSON,
		&rec.CodeChallenge, &rec.CodeChallengeMethod, &rec.Resource, &rec.State,
		&rec.BrowserTokenHash, &rec.Status, &rec.ExpiresAt,
		&rec.DecidedAt, &rec.CreatedAt, &rec.UpdatedAt,
	); err != nil {
		return InboundMCPOAuthAuthRequest{}, fmt.Errorf("scan OAuth auth request: %w", err)
	}
	if err := json.Unmarshal([]byte(reqScopesJSON), &rec.RequestedScopes); err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	if err := json.Unmarshal([]byte(appScopesJSON), &rec.ApprovedScopes); err != nil {
		return InboundMCPOAuthAuthRequest{}, err
	}
	return rec, nil
}
