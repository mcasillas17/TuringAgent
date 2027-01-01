package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

const (
	InboundMCPClientStatusActive  = "active"
	InboundMCPClientStatusRevoked = "revoked"

	InboundMCPSubscriptionStatusActive  = "active"
	InboundMCPSubscriptionStatusRevoked = "revoked"

	InboundMCPAuthModeBearer            = "bearer"
	InboundMCPAuthModeOAuthPublic       = "oauth_public"
	InboundMCPAuthModeOAuthConfidential = "oauth_confidential"

	InboundMCPOAuthRequestPending  = "pending"
	InboundMCPOAuthRequestApproved = "approved"
	InboundMCPOAuthRequestDenied   = "denied"
	InboundMCPOAuthRequestExpired  = "expired"

	InboundMCPScopeMemoryRead       = "memory:read"
	InboundMCPScopeMemoryPropose    = "memory:propose"
	InboundMCPScopeTasksSubmit      = "tasks:submit"
	InboundMCPScopeTasksRead        = "tasks:read"
	InboundMCPScopeEventsSubscribe  = "events:subscribe"
	InboundMCPScopeTeamRead         = "team:read"
	InboundMCPScopeTeamDelegate     = "team:delegate"
	InboundMCPScopeMemoryTracesRead = "memory:traces:read"

	MCPEventRunCompleted        = "run.completed"
	MCPEventDelegationFinished  = "delegation.finished"
	MCPEventAutomationCompleted = "automation.completed"
	MCPEventAttentionChanged    = "attention.changed"

	MaxInboundMCPClientNameRunes         = 120
	MaxInboundMCPAllowedSessions         = 64
	MaxInboundMCPRedirectURIs            = 8
	MaxInboundMCPAllowedTools            = 64
	MaxInboundMCPHostProfileRunes        = 64
	DefaultInboundMCPMaxRespBytes        = 16 * 1024
	MinInboundMCPMaxRespBytes            = 1024
	MaxInboundMCPMaxRespBytes            = 16 * 1024
	MaxEventSubscriptionsPerClient       = 16
	MaxInboundMCPOAuthDCRClients         = 64
	MaxPendingOAuthAuthRequestsPerClient = 8
	MaxPendingOAuthAuthRequestsGlobal    = 64
	UnapprovedOAuthClientTTL             = time.Hour
)

var (
	ErrInboundMCPClientNotFound            = errors.New("inbound MCP client not found")
	ErrInboundMCPClientNameTaken           = errors.New("an inbound MCP client with that name already exists")
	ErrInboundMCPClientNameInvalid         = errors.New("inbound MCP client name is invalid")
	ErrInboundMCPClientRevoked             = errors.New("inbound MCP client is revoked")
	ErrInboundMCPOAuthClientNoStaticBearer = errors.New("OAuth-only inbound MCP clients do not support static bearer token rotation")
	ErrInboundMCPScopeInvalid              = errors.New("inbound MCP scope is invalid")
	ErrInboundMCPAllowedSessionsInvalid    = errors.New("allowed session ids are invalid")
	ErrInboundMCPAllowedToolsInvalid       = errors.New("allowed tools are invalid")
	ErrInboundMCPRedirectURIInvalid        = errors.New("redirect URI is invalid")
	ErrInboundMCPMaxRespBytesInvalid       = errors.New("max_response_bytes is out of range")
	ErrInboundMCPSubscriptionNotFound      = errors.New("inbound MCP event subscription not found")
	ErrInboundMCPSubscriptionCapReached    = errors.New("maximum event subscriptions per client reached")
	ErrInboundMCPEventNameInvalid          = errors.New("unsupported MCP event name")
	ErrInboundMCPOAuthRequestNotFound      = errors.New("inbound MCP OAuth authorization request not found")
	ErrInboundMCPOAuthRequestNotPending    = errors.New("inbound MCP OAuth authorization request is no longer pending")
	ErrInboundMCPOAuthRequestExpired       = errors.New("inbound MCP OAuth authorization request has expired")
	ErrInboundMCPOAuthPendingCapReached    = errors.New("maximum pending OAuth authorization requests reached")
	ErrInboundMCPOAuthCodeInvalid          = errors.New("invalid or expired authorization code")
	ErrInboundMCPOAuthCodeReplayed         = errors.New("authorization code was already used")
	ErrInboundMCPOAuthTokenInvalid         = errors.New("invalid or expired OAuth token")
	ErrInboundMCPOAuthTokenReused          = errors.New("refresh token reuse detected")
	ErrInboundMCPOAuthPKCEFailed           = errors.New("PKCE code_verifier verification failed")
	ErrInboundMCPOAuthClientCapReached     = errors.New("maximum dynamically registered OAuth clients reached")
	ErrInboundMCPTaskNotFound              = errors.New("inbound MCP task not found")
)

func ValidInboundMCPScope(scope string) bool {
	switch scope {
	case InboundMCPScopeMemoryRead,
		InboundMCPScopeMemoryPropose,
		InboundMCPScopeTasksSubmit,
		InboundMCPScopeTasksRead,
		InboundMCPScopeEventsSubscribe,
		InboundMCPScopeTeamRead,
		InboundMCPScopeTeamDelegate,
		InboundMCPScopeMemoryTracesRead:
		return true
	default:
		return false
	}
}

func ValidInboundMCPEventName(name string) bool {
	switch name {
	case MCPEventRunCompleted,
		MCPEventDelegationFinished,
		MCPEventAutomationCompleted,
		MCPEventAttentionChanged:
		return true
	default:
		return false
	}
}

// HashInboundMCPToken returns the canonical SHA-256 digest stored in SQLite.
// Raw bearer tokens are never persisted.
func HashInboundMCPToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return "sha256:" + hex.EncodeToString(sum[:])
}

type InboundMCPClient struct {
	ClientID                string
	Name                    string
	TokenHash               string
	TokenHint               string
	Scopes                  []string
	AllowedSessionIDs       []string
	Status                  string
	RevokedAt               string
	LastUsedAt              string
	CreatedAt               string
	UpdatedAt               string
	ActiveSubscriptionCount int
	AuthMode                string
	RedirectURIs            []string
	OAuthClientSecretHash   string
	EgressGranted           bool
	MaxResponseBytes        int
	AllowedTools            []string
	HostProfile             string
}

func (c InboundMCPClient) HasScope(scope string) bool {
	return slices.Contains(c.Scopes, scope)
}

func (c InboundMCPClient) AllowsSession(sessionID string) bool {
	return sessionID != "" && slices.Contains(c.AllowedSessionIDs, sessionID)
}

func (c InboundMCPClient) AllowsRedirectURI(uri string) bool {
	return uri != "" && slices.Contains(c.RedirectURIs, uri)
}

type NewInboundMCPClient struct {
	ClientID              string
	Name                  string
	TokenHash             string
	TokenHint             string
	Scopes                []string
	AllowedSessionIDs     []string
	AuthMode              string
	RedirectURIs          []string
	OAuthClientSecretHash string
	EgressGranted         *bool
	MaxResponseBytes      int
	AllowedTools          []string
	HostProfile           string
}

type UpdateInboundMCPClientEgressPolicyInput struct {
	EgressGranted       bool
	MaxResponseBytes    int
	AllowedTools        []string
	ReplaceAllowedTools bool
	RedirectURIs        []string
	ReplaceRedirectURIs bool
}

type InboundMCPEventSubscription struct {
	SubscriptionID           string
	ClientID                 string
	EventName                string
	ArgumentsJSON            string
	CallbackURL              string
	SecretCiphertext         []byte
	PreviousSecretCiphertext []byte
	PreviousSecretExpiresAt  string
	Status                   string
	ExpiresAt                string
	VerifiedAt               string
	CreatedAt                string
	UpdatedAt                string
}

type UpsertInboundMCPEventSubscription struct {
	SubscriptionID          string
	ClientID                string
	EventName               string
	ArgumentsJSON           string
	CallbackURL             string
	SecretCiphertext        []byte
	PreviousSecretExpiresAt string
	ExpiresAt               string
	VerifiedAt              string
}

func normalizeInboundMCPScopes(scopes []string) ([]string, error) {
	cleaned := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		s := strings.TrimSpace(scope)
		if !ValidInboundMCPScope(s) {
			return nil, ErrInboundMCPScopeInvalid
		}
		cleaned = append(cleaned, s)
	}
	slices.Sort(cleaned)
	return slices.Compact(cleaned), nil
}

func normalizeInboundMCPAllowedSessions(sessionIDs []string) ([]string, error) {
	if len(sessionIDs) > MaxInboundMCPAllowedSessions {
		return nil, ErrInboundMCPAllowedSessionsInvalid
	}
	cleaned := make([]string, 0, len(sessionIDs))
	for _, raw := range sessionIDs {
		id := strings.TrimSpace(raw)
		if id == "" || len(id) > 256 {
			return nil, ErrInboundMCPAllowedSessionsInvalid
		}
		cleaned = append(cleaned, id)
	}
	slices.Sort(cleaned)
	return slices.Compact(cleaned), nil
}

func (r *Repository) CreateInboundMCPClient(ctx context.Context, input NewInboundMCPClient) (InboundMCPClient, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > MaxInboundMCPClientNameRunes {
		return InboundMCPClient{}, ErrInboundMCPClientNameInvalid
	}
	if strings.TrimSpace(input.TokenHash) == "" {
		return InboundMCPClient{}, errors.New("token hash is required")
	}
	scopes, err := normalizeInboundMCPScopes(input.Scopes)
	if err != nil {
		return InboundMCPClient{}, err
	}
	allowedSessions, err := normalizeInboundMCPAllowedSessions(input.AllowedSessionIDs)
	if err != nil {
		return InboundMCPClient{}, err
	}
	redirectURIs, err := NormalizeOAuthRedirectURIs(input.RedirectURIs)
	if err != nil {
		return InboundMCPClient{}, err
	}
	allowedTools, err := NormalizeInboundAllowedTools(input.AllowedTools)
	if err != nil {
		return InboundMCPClient{}, err
	}
	maxRespBytes := input.MaxResponseBytes
	if maxRespBytes == 0 {
		maxRespBytes = DefaultInboundMCPMaxRespBytes
	}
	if maxRespBytes < MinInboundMCPMaxRespBytes || maxRespBytes > MaxInboundMCPMaxRespBytes {
		return InboundMCPClient{}, ErrInboundMCPMaxRespBytesInvalid
	}
	authMode := strings.TrimSpace(input.AuthMode)
	if authMode == "" {
		if len(redirectURIs) > 0 {
			authMode = InboundMCPAuthModeOAuthPublic
		} else {
			authMode = InboundMCPAuthModeBearer
		}
	}
	switch authMode {
	case InboundMCPAuthModeBearer, InboundMCPAuthModeOAuthPublic, InboundMCPAuthModeOAuthConfidential:
	default:
		return InboundMCPClient{}, errors.New("invalid inbound MCP auth mode")
	}
	// Remote OAuth hosts fail closed on egress until explicitly granted by the
	// owner; legacy local loopback bearer clients created explicitly by the
	// owner keep egress_granted=true unless explicitly set to false.
	egressGranted := len(redirectURIs) == 0 && authMode == InboundMCPAuthModeBearer
	if input.EgressGranted != nil {
		egressGranted = *input.EgressGranted
	}
	hostProfile := strings.TrimSpace(input.HostProfile)
	if utf8.RuneCountInString(hostProfile) > MaxInboundMCPHostProfileRunes {
		return InboundMCPClient{}, ErrInboundMCPClientNameInvalid
	}

	scopesJSON, err := json.Marshal(scopes)
	if err != nil {
		return InboundMCPClient{}, err
	}
	sessionsJSON, err := json.Marshal(allowedSessions)
	if err != nil {
		return InboundMCPClient{}, err
	}
	redirectsJSON, err := json.Marshal(redirectURIs)
	if err != nil {
		return InboundMCPClient{}, err
	}
	toolsJSON, err := json.Marshal(allowedTools)
	if err != nil {
		return InboundMCPClient{}, err
	}
	clientID := strings.TrimSpace(input.ClientID)
	if clientID == "" {
		clientID = ids.New("mcpcli")
	}
	createdAt := now()
	client := InboundMCPClient{
		ClientID:              clientID,
		Name:                  name,
		TokenHash:             input.TokenHash,
		TokenHint:             input.TokenHint,
		Scopes:                scopes,
		AllowedSessionIDs:     allowedSessions,
		Status:                InboundMCPClientStatusActive,
		CreatedAt:             createdAt,
		UpdatedAt:             createdAt,
		AuthMode:              authMode,
		RedirectURIs:          redirectURIs,
		OAuthClientSecretHash: strings.TrimSpace(input.OAuthClientSecretHash),
		EgressGranted:         egressGranted,
		MaxResponseBytes:      maxRespBytes,
		AllowedTools:          allowedTools,
		HostProfile:           hostProfile,
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO inbound_mcp_clients (
			id, name, token_hash, token_hint, scopes_json, allowed_session_ids_json,
			status, revoked_at, last_used_at, created_at, updated_at,
			auth_mode, redirect_uris_json, oauth_client_secret_hash,
			egress_granted, max_response_bytes, allowed_tools_json, host_profile
		) VALUES (?, ?, ?, ?, ?, ?, ?, NULL, NULL, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		client.ClientID, client.Name, client.TokenHash, client.TokenHint,
		string(scopesJSON), string(sessionsJSON),
		client.Status, createdAt, createdAt,
		client.AuthMode, string(redirectsJSON), client.OAuthClientSecretHash,
		boolToInt(client.EgressGranted), client.MaxResponseBytes, string(toolsJSON), client.HostProfile,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return InboundMCPClient{}, ErrInboundMCPClientNameTaken
		}
		return InboundMCPClient{}, err
	}
	return client, nil
}

const inboundMCPClientSelectCols = `
		SELECT c.id, c.name, c.token_hash, c.token_hint, c.scopes_json, c.allowed_session_ids_json,
		       c.status, COALESCE(c.revoked_at, ''), COALESCE(c.last_used_at, ''),
		       c.created_at, c.updated_at,
		       (SELECT COUNT(*) FROM inbound_mcp_event_subscriptions s
		        WHERE s.client_id = c.id AND s.status = 'active'
		          AND (s.expires_at IS NULL OR s.expires_at = '' OR s.expires_at > ?)),
		       c.auth_mode, c.redirect_uris_json, c.oauth_client_secret_hash,
		       c.egress_granted, c.max_response_bytes, c.allowed_tools_json, c.host_profile
		FROM inbound_mcp_clients c`

func (r *Repository) ListInboundMCPClients(ctx context.Context) ([]InboundMCPClient, error) {
	current := now()
	rows, err := r.db.QueryContext(ctx, inboundMCPClientSelectCols+`
		ORDER BY CASE c.status WHEN 'active' THEN 0 ELSE 1 END, c.name COLLATE NOCASE, c.id
	`, current)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var clients []InboundMCPClient
	for rows.Next() {
		client, err := scanInboundMCPClient(rows)
		if err != nil {
			return nil, err
		}
		clients = append(clients, client)
	}
	return clients, rows.Err()
}

func (r *Repository) GetInboundMCPClient(ctx context.Context, clientID string) (InboundMCPClient, error) {
	current := now()
	row := r.db.QueryRowContext(ctx, inboundMCPClientSelectCols+`
		WHERE c.id = ?
	`, current, clientID)
	client, err := scanInboundMCPClient(row)
	if errors.Is(err, sql.ErrNoRows) {
		return InboundMCPClient{}, ErrInboundMCPClientNotFound
	}
	return client, err
}

func (r *Repository) AuthenticateInboundMCPClient(ctx context.Context, tokenHash string) (InboundMCPClient, error) {
	if tokenHash == "" || !strings.HasPrefix(tokenHash, "sha256:") {
		return InboundMCPClient{}, ErrInboundMCPClientNotFound
	}
	current := now()
	row := r.db.QueryRowContext(ctx, inboundMCPClientSelectCols+`
		WHERE c.token_hash = ? AND c.status = 'active'
	`, current, tokenHash)
	client, err := scanInboundMCPClient(row)
	if errors.Is(err, sql.ErrNoRows) {
		return InboundMCPClient{}, ErrInboundMCPClientNotFound
	}
	if err != nil {
		return InboundMCPClient{}, err
	}
	return client, nil
}

func (r *Repository) TouchInboundMCPClientLastUsed(ctx context.Context, clientID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE inbound_mcp_clients SET last_used_at = ? WHERE id = ? AND status = 'active'
	`, now(), clientID)
	return err
}

func (r *Repository) UpdateInboundMCPClientScopes(ctx context.Context, clientID string, scopes []string, allowedSessionIDs []string) (InboundMCPClient, error) {
	cleanScopes, err := normalizeInboundMCPScopes(scopes)
	if err != nil {
		return InboundMCPClient{}, err
	}
	cleanSessions, err := normalizeInboundMCPAllowedSessions(allowedSessionIDs)
	if err != nil {
		return InboundMCPClient{}, err
	}
	scopesJSON, err := json.Marshal(cleanScopes)
	if err != nil {
		return InboundMCPClient{}, err
	}
	sessionsJSON, err := json.Marshal(cleanSessions)
	if err != nil {
		return InboundMCPClient{}, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return InboundMCPClient{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM inbound_mcp_clients WHERE id = ?`, clientID).Scan(&status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return InboundMCPClient{}, ErrInboundMCPClientNotFound
		}
		return InboundMCPClient{}, err
	}
	if status != InboundMCPClientStatusActive {
		return InboundMCPClient{}, ErrInboundMCPClientRevoked
	}
	updatedAt := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_clients
		SET scopes_json = ?, allowed_session_ids_json = ?, updated_at = ?
		WHERE id = ?
	`, string(scopesJSON), string(sessionsJSON), updatedAt, clientID); err != nil {
		return InboundMCPClient{}, err
	}
	// Dropping events:subscribe immediately stops every active subscription
	// owned by this client.
	if !slices.Contains(cleanScopes, InboundMCPScopeEventsSubscribe) {
		if _, err := tx.ExecContext(ctx, `
			UPDATE inbound_mcp_event_subscriptions
			SET status = 'revoked', updated_at = ?
			WHERE client_id = ? AND status = 'active'
		`, updatedAt, clientID); err != nil {
			return InboundMCPClient{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return InboundMCPClient{}, err
	}
	return r.GetInboundMCPClient(ctx, clientID)
}

func (r *Repository) RotateInboundMCPClientToken(ctx context.Context, clientID, tokenHash, tokenHint string) (InboundMCPClient, error) {
	if strings.TrimSpace(tokenHash) == "" {
		return InboundMCPClient{}, errors.New("token hash is required")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return InboundMCPClient{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var status, authMode string
	if err := tx.QueryRowContext(ctx, `SELECT status, auth_mode FROM inbound_mcp_clients WHERE id = ?`, clientID).Scan(&status, &authMode); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return InboundMCPClient{}, ErrInboundMCPClientNotFound
		}
		return InboundMCPClient{}, err
	}
	if status != InboundMCPClientStatusActive {
		return InboundMCPClient{}, ErrInboundMCPClientRevoked
	}
	if authMode != InboundMCPAuthModeBearer {
		return InboundMCPClient{}, ErrInboundMCPOAuthClientNoStaticBearer
	}
	rotatedAt := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_clients
		SET token_hash = ?, token_hint = ?, updated_at = ?
		WHERE id = ?
	`, tokenHash, tokenHint, rotatedAt, clientID); err != nil {
		return InboundMCPClient{}, err
	}
	// Also revoke any OAuth tokens or unconsumed auth codes bound to this
	// client so rotating credentials takes effect across every token type.
	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_oauth_tokens
		SET revoked_at = ?
		WHERE client_id = ? AND revoked_at IS NULL
	`, rotatedAt, clientID); err != nil {
		return InboundMCPClient{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_oauth_auth_codes
		SET consumed_at = ?
		WHERE client_id = ? AND consumed_at IS NULL
	`, rotatedAt, clientID); err != nil {
		return InboundMCPClient{}, err
	}
	if err := tx.Commit(); err != nil {
		return InboundMCPClient{}, err
	}
	return r.GetInboundMCPClient(ctx, clientID)
}

// RevokeInboundMCPClient immediately invalidates the client's bearer token and
// revokes every active MCP Events subscription owned by that client in one
// transaction.
func (r *Repository) RevokeInboundMCPClient(ctx context.Context, clientID string) (InboundMCPClient, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return InboundMCPClient{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM inbound_mcp_clients WHERE id = ?`, clientID).Scan(&status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return InboundMCPClient{}, ErrInboundMCPClientNotFound
		}
		return InboundMCPClient{}, err
	}
	if status == InboundMCPClientStatusRevoked {
		return InboundMCPClient{}, ErrInboundMCPClientRevoked
	}
	revokedAt := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_clients
		SET status = 'revoked', token_hint = '', revoked_at = ?, updated_at = ?
		WHERE id = ?
	`, revokedAt, revokedAt, clientID); err != nil {
		return InboundMCPClient{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_event_subscriptions
		SET status = 'revoked', updated_at = ?
		WHERE client_id = ? AND status = 'active'
	`, revokedAt, clientID); err != nil {
		return InboundMCPClient{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_oauth_tokens
		SET revoked_at = ?
		WHERE client_id = ? AND revoked_at IS NULL
	`, revokedAt, clientID); err != nil {
		return InboundMCPClient{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_oauth_auth_codes
		SET consumed_at = ?
		WHERE client_id = ? AND consumed_at IS NULL
	`, revokedAt, clientID); err != nil {
		return InboundMCPClient{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_oauth_auth_requests
		SET status = 'denied', decided_at = ?, updated_at = ?
		WHERE client_id = ? AND status = 'pending'
	`, revokedAt, revokedAt, clientID); err != nil {
		return InboundMCPClient{}, err
	}
	if err := tx.Commit(); err != nil {
		return InboundMCPClient{}, err
	}
	return r.GetInboundMCPClient(ctx, clientID)
}

func (r *Repository) UpdateInboundMCPClientEgressPolicy(
	ctx context.Context,
	clientID string,
	input UpdateInboundMCPClientEgressPolicyInput,
) (InboundMCPClient, error) {
	if input.MaxResponseBytes != 0 &&
		(input.MaxResponseBytes < MinInboundMCPMaxRespBytes || input.MaxResponseBytes > MaxInboundMCPMaxRespBytes) {
		return InboundMCPClient{}, ErrInboundMCPMaxRespBytesInvalid
	}
	var allowedTools []string
	var err error
	replaceTools := len(input.AllowedTools) > 0 || input.ReplaceAllowedTools
	if replaceTools {
		allowedTools, err = NormalizeInboundAllowedTools(input.AllowedTools)
		if err != nil {
			return InboundMCPClient{}, err
		}
	}
	var redirectURIs []string
	replaceRedirects := len(input.RedirectURIs) > 0 || input.ReplaceRedirectURIs
	if replaceRedirects {
		redirectURIs, err = NormalizeOAuthRedirectURIs(input.RedirectURIs)
		if err != nil {
			return InboundMCPClient{}, err
		}
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return InboundMCPClient{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var status, existingToolsJSON, existingRedirectsJSON string
	var existingMaxResp int
	if err := tx.QueryRowContext(ctx, `
		SELECT status, max_response_bytes, allowed_tools_json, redirect_uris_json
		FROM inbound_mcp_clients WHERE id = ?
	`, clientID).Scan(&status, &existingMaxResp, &existingToolsJSON, &existingRedirectsJSON); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return InboundMCPClient{}, ErrInboundMCPClientNotFound
		}
		return InboundMCPClient{}, err
	}
	if status != InboundMCPClientStatusActive {
		return InboundMCPClient{}, ErrInboundMCPClientRevoked
	}

	maxRespBytes := existingMaxResp
	if input.MaxResponseBytes != 0 {
		maxRespBytes = input.MaxResponseBytes
	}
	toolsJSONStr := existingToolsJSON
	if replaceTools {
		toolsJSON, marshalErr := json.Marshal(allowedTools)
		if marshalErr != nil {
			return InboundMCPClient{}, marshalErr
		}
		toolsJSONStr = string(toolsJSON)
	}
	redirectsJSONStr := existingRedirectsJSON
	if replaceRedirects {
		redirectsJSON, marshalErr := json.Marshal(redirectURIs)
		if marshalErr != nil {
			return InboundMCPClient{}, marshalErr
		}
		redirectsJSONStr = string(redirectsJSON)
	}

	updatedAt := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_clients
		SET egress_granted = ?, max_response_bytes = ?, allowed_tools_json = ?, redirect_uris_json = ?, updated_at = ?
		WHERE id = ?
	`, boolToInt(input.EgressGranted), maxRespBytes, toolsJSONStr, redirectsJSONStr, updatedAt, clientID); err != nil {
		return InboundMCPClient{}, err
	}
	if err := tx.Commit(); err != nil {
		return InboundMCPClient{}, err
	}
	return r.GetInboundMCPClient(ctx, clientID)
}

func (r *Repository) DeleteInboundMCPClient(ctx context.Context, clientID string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM inbound_mcp_clients WHERE id = ?`, clientID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrInboundMCPClientNotFound
	}
	return nil
}

func (r *Repository) UpsertInboundMCPEventSubscription(ctx context.Context, input UpsertInboundMCPEventSubscription) (InboundMCPEventSubscription, error) {
	if !ValidInboundMCPEventName(input.EventName) {
		return InboundMCPEventSubscription{}, ErrInboundMCPEventNameInvalid
	}
	if input.SubscriptionID == "" || input.ClientID == "" || input.CallbackURL == "" || len(input.SecretCiphertext) == 0 {
		return InboundMCPEventSubscription{}, errors.New("subscription id, client id, callback url, and sealed secret are required")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return InboundMCPEventSubscription{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var clientStatus, scopesJSON string
	if err := tx.QueryRowContext(ctx, `
		SELECT status, scopes_json FROM inbound_mcp_clients WHERE id = ?
	`, input.ClientID).Scan(&clientStatus, &scopesJSON); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return InboundMCPEventSubscription{}, ErrInboundMCPClientNotFound
		}
		return InboundMCPEventSubscription{}, err
	}
	if clientStatus != InboundMCPClientStatusActive {
		return InboundMCPEventSubscription{}, ErrInboundMCPClientRevoked
	}
	var scopes []string
	if err := json.Unmarshal([]byte(scopesJSON), &scopes); err != nil || !slices.Contains(scopes, InboundMCPScopeEventsSubscribe) {
		return InboundMCPEventSubscription{}, ErrInboundMCPScopeInvalid
	}

	ts := now()
	if input.VerifiedAt != "" {
		ts = input.VerifiedAt
	}
	// Retire expired subscriptions owned by this client before counting active
	// slots so expired rows never permanently consume the 16-subscription cap.
	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_mcp_event_subscriptions
		SET status = 'revoked', updated_at = ?
		WHERE client_id = ? AND status = 'active'
		  AND expires_at IS NOT NULL AND expires_at <> '' AND expires_at <= ?
	`, ts, input.ClientID, ts); err != nil {
		return InboundMCPEventSubscription{}, err
	}

	var existingID string
	var existingStatus string
	var existingSecret []byte
	var existingPrevSecret []byte
	var existingPrevExpires string
	err = tx.QueryRowContext(ctx, `
		SELECT id, status, secret_ciphertext, previous_secret_ciphertext, COALESCE(previous_secret_expires_at, '')
		FROM inbound_mcp_event_subscriptions
		WHERE id = ?
	`, input.SubscriptionID).Scan(&existingID, &existingStatus, &existingSecret, &existingPrevSecret, &existingPrevExpires)
	exists := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return InboundMCPEventSubscription{}, err
	}

	if !exists || existingStatus != InboundMCPSubscriptionStatusActive {
		var activeCount int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM inbound_mcp_event_subscriptions
			WHERE client_id = ? AND status = 'active'
		`, input.ClientID).Scan(&activeCount); err != nil {
			return InboundMCPEventSubscription{}, err
		}
		if activeCount >= MaxEventSubscriptionsPerClient {
			return InboundMCPEventSubscription{}, ErrInboundMCPSubscriptionCapReached
		}
	}

	if exists {
		var prevSecret []byte
		var prevExpires sql.NullString
		if len(existingSecret) > 0 && input.PreviousSecretExpiresAt != "" {
			prevSecret = existingSecret
			prevExpires = sql.NullString{String: input.PreviousSecretExpiresAt, Valid: true}
		} else if len(existingPrevSecret) > 0 && existingPrevExpires != "" && existingPrevExpires > ts {
			// Refreshing with the same current secret inside an active rotation
			// window preserves the previous key until its grace period ends.
			prevSecret = existingPrevSecret
			prevExpires = sql.NullString{String: existingPrevExpires, Valid: true}
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE inbound_mcp_event_subscriptions
			SET secret_ciphertext = ?,
			    previous_secret_ciphertext = ?,
			    previous_secret_expires_at = ?,
			    status = 'active',
			    expires_at = ?,
			    verified_at = ?,
			    updated_at = ?
			WHERE id = ? AND client_id = ?
		`,
			input.SecretCiphertext, prevSecret, prevExpires,
			nullableText(input.ExpiresAt), input.VerifiedAt, ts,
			input.SubscriptionID, input.ClientID,
		); err != nil {
			return InboundMCPEventSubscription{}, err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO inbound_mcp_event_subscriptions (
				id, client_id, event_name, arguments_json, callback_url,
				secret_ciphertext, previous_secret_ciphertext, previous_secret_expires_at,
				status, expires_at, verified_at, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, NULL, NULL, 'active', ?, ?, ?, ?)
		`,
			input.SubscriptionID, input.ClientID, input.EventName, input.ArgumentsJSON, input.CallbackURL,
			input.SecretCiphertext, nullableText(input.ExpiresAt), input.VerifiedAt, ts, ts,
		); err != nil {
			return InboundMCPEventSubscription{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return InboundMCPEventSubscription{}, err
	}
	return r.GetInboundMCPEventSubscription(ctx, input.SubscriptionID)
}

func (r *Repository) GetInboundMCPEventSubscription(ctx context.Context, subscriptionID string) (InboundMCPEventSubscription, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, client_id, event_name, arguments_json, callback_url,
		       secret_ciphertext, previous_secret_ciphertext, COALESCE(previous_secret_expires_at, ''),
		       status, COALESCE(expires_at, ''), verified_at, created_at, updated_at
		FROM inbound_mcp_event_subscriptions
		WHERE id = ?
	`, subscriptionID)
	sub, err := scanInboundMCPEventSubscription(row)
	if errors.Is(err, sql.ErrNoRows) {
		return InboundMCPEventSubscription{}, ErrInboundMCPSubscriptionNotFound
	}
	return sub, err
}

func (r *Repository) ListInboundMCPEventSubscriptions(ctx context.Context, clientID string) ([]InboundMCPEventSubscription, error) {
	query := `
		SELECT id, client_id, event_name, arguments_json, callback_url,
		       secret_ciphertext, previous_secret_ciphertext, COALESCE(previous_secret_expires_at, ''),
		       status, COALESCE(expires_at, ''), verified_at, created_at, updated_at
		FROM inbound_mcp_event_subscriptions
	`
	var args []any
	if clientID != "" {
		query += ` WHERE client_id = ?`
		args = append(args, clientID)
	}
	query += ` ORDER BY CASE status WHEN 'active' THEN 0 ELSE 1 END, created_at DESC, id`
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var subs []InboundMCPEventSubscription
	for rows.Next() {
		sub, err := scanInboundMCPEventSubscription(rows)
		if err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}
	return subs, rows.Err()
}

type ActiveMCPEventSubscription struct {
	Subscription InboundMCPEventSubscription
	Client       InboundMCPClient
}

// ListActiveEventSubscriptionsForEvent returns every active, non-expired
// subscription for eventName whose owning client is still active and still
// holds events:subscribe.
func (r *Repository) ListActiveEventSubscriptionsForEvent(ctx context.Context, eventName string, at time.Time) ([]ActiveMCPEventSubscription, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT s.id, s.client_id, s.event_name, s.arguments_json, s.callback_url,
		       s.secret_ciphertext, s.previous_secret_ciphertext, COALESCE(s.previous_secret_expires_at, ''),
		       s.status, COALESCE(s.expires_at, ''), s.verified_at, s.created_at, s.updated_at,
		       c.name, c.scopes_json, c.allowed_session_ids_json
		FROM inbound_mcp_event_subscriptions s
		JOIN inbound_mcp_clients c ON c.id = s.client_id
		WHERE s.status = 'active'
		  AND s.event_name = ?
		  AND c.status = 'active'
		  AND c.egress_granted = 1
		ORDER BY s.created_at, s.id
	`, eventName)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []ActiveMCPEventSubscription
	for rows.Next() {
		var sub InboundMCPEventSubscription
		var clientName, scopesJSON, sessionsJSON string
		if err := rows.Scan(
			&sub.SubscriptionID, &sub.ClientID, &sub.EventName, &sub.ArgumentsJSON, &sub.CallbackURL,
			&sub.SecretCiphertext, &sub.PreviousSecretCiphertext, &sub.PreviousSecretExpiresAt,
			&sub.Status, &sub.ExpiresAt, &sub.VerifiedAt, &sub.CreatedAt, &sub.UpdatedAt,
			&clientName, &scopesJSON, &sessionsJSON,
		); err != nil {
			return nil, err
		}
		if sub.ExpiresAt != "" {
			exp, parseErr := time.Parse(time.RFC3339Nano, sub.ExpiresAt)
			if parseErr != nil || !at.Before(exp) {
				continue
			}
		}
		var scopes []string
		if err := json.Unmarshal([]byte(scopesJSON), &scopes); err != nil || !slices.Contains(scopes, InboundMCPScopeEventsSubscribe) {
			continue
		}
		var allowedSessions []string
		if err := json.Unmarshal([]byte(sessionsJSON), &allowedSessions); err != nil {
			continue
		}
		out = append(out, ActiveMCPEventSubscription{
			Subscription: sub,
			Client: InboundMCPClient{
				ClientID:          sub.ClientID,
				Name:              clientName,
				Scopes:            scopes,
				AllowedSessionIDs: allowedSessions,
				Status:            InboundMCPClientStatusActive,
			},
		})
	}
	return out, rows.Err()
}

// InboundMCPEventSubscriptionDeliverable re-checks before a delivery/retry
// attempt that the subscription and its owning client are still active,
// authorized for events:subscribe, and unexpired.
func (r *Repository) InboundMCPEventSubscriptionDeliverable(ctx context.Context, subscriptionID string, at time.Time) (bool, error) {
	var subStatus, expiresAt, clientStatus, scopesJSON string
	var egressGranted int
	err := r.db.QueryRowContext(ctx, `
		SELECT s.status, COALESCE(s.expires_at, ''), c.status, c.scopes_json, c.egress_granted
		FROM inbound_mcp_event_subscriptions s
		JOIN inbound_mcp_clients c ON c.id = s.client_id
		WHERE s.id = ?
	`, subscriptionID).Scan(&subStatus, &expiresAt, &clientStatus, &scopesJSON, &egressGranted)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if subStatus != InboundMCPSubscriptionStatusActive || clientStatus != InboundMCPClientStatusActive || egressGranted != 1 {
		return false, nil
	}
	if expiresAt != "" {
		exp, parseErr := time.Parse(time.RFC3339Nano, expiresAt)
		if parseErr != nil || !at.Before(exp) {
			return false, nil
		}
	}
	var scopes []string
	if err := json.Unmarshal([]byte(scopesJSON), &scopes); err != nil {
		return false, nil
	}
	return slices.Contains(scopes, InboundMCPScopeEventsSubscribe), nil
}

func (r *Repository) RevokeInboundMCPEventSubscription(ctx context.Context, subscriptionID string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE inbound_mcp_event_subscriptions
		SET status = 'revoked', updated_at = ?
		WHERE id = ?
	`, now(), subscriptionID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrInboundMCPSubscriptionNotFound
	}
	return nil
}

func (r *Repository) RevokeInboundMCPEventSubscriptionForClient(ctx context.Context, clientID, subscriptionID string) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE inbound_mcp_event_subscriptions
		SET status = 'revoked', updated_at = ?
		WHERE id = ? AND client_id = ?
	`, now(), subscriptionID, clientID)
	if err != nil {
		return false, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

// CountPendingApprovalsForRun returns how many tool approvals are currently
// waiting on the user for a given run.
func (r *Repository) CountPendingApprovalsForRun(ctx context.Context, runID string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM approvals WHERE run_id = ? AND status = 'pending'
	`, runID).Scan(&count)
	return count, err
}

func scanInboundMCPClient(scanner interface{ Scan(...any) error }) (InboundMCPClient, error) {
	var client InboundMCPClient
	var scopesJSON, sessionsJSON, redirectsJSON, toolsJSON string
	var egressGranted int
	if err := scanner.Scan(
		&client.ClientID, &client.Name, &client.TokenHash, &client.TokenHint,
		&scopesJSON, &sessionsJSON, &client.Status,
		&client.RevokedAt, &client.LastUsedAt,
		&client.CreatedAt, &client.UpdatedAt,
		&client.ActiveSubscriptionCount,
		&client.AuthMode, &redirectsJSON, &client.OAuthClientSecretHash,
		&egressGranted, &client.MaxResponseBytes, &toolsJSON, &client.HostProfile,
	); err != nil {
		return InboundMCPClient{}, err
	}
	if err := json.Unmarshal([]byte(scopesJSON), &client.Scopes); err != nil {
		return InboundMCPClient{}, err
	}
	if err := json.Unmarshal([]byte(sessionsJSON), &client.AllowedSessionIDs); err != nil {
		return InboundMCPClient{}, err
	}
	if err := json.Unmarshal([]byte(redirectsJSON), &client.RedirectURIs); err != nil {
		return InboundMCPClient{}, err
	}
	if err := json.Unmarshal([]byte(toolsJSON), &client.AllowedTools); err != nil {
		return InboundMCPClient{}, err
	}
	client.EgressGranted = egressGranted == 1
	return client, nil
}

func scanInboundMCPEventSubscription(scanner interface{ Scan(...any) error }) (InboundMCPEventSubscription, error) {
	var sub InboundMCPEventSubscription
	if err := scanner.Scan(
		&sub.SubscriptionID, &sub.ClientID, &sub.EventName, &sub.ArgumentsJSON, &sub.CallbackURL,
		&sub.SecretCiphertext, &sub.PreviousSecretCiphertext, &sub.PreviousSecretExpiresAt,
		&sub.Status, &sub.ExpiresAt, &sub.VerifiedAt, &sub.CreatedAt, &sub.UpdatedAt,
	); err != nil {
		return InboundMCPEventSubscription{}, err
	}
	return sub, nil
}
