package mcpregistry

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	maxMCPCustomHeaders           = 8
	maxMCPCustomHeaderNameBytes   = 64
	maxMCPCustomHeaderValueBytes  = maxMCPBearerTokenBytes
	maxMCPOAuthURLBytes           = 512
	maxMCPOAuthClientIDBytes      = 128
	maxMCPOAuthScopes             = 12
	maxMCPOAuthScopeBytes         = 64
	maxMCPOAuthTokenResponseBytes = 64 * 1024

	oauthTokenExchangeTimeout  = 30 * time.Second
	defaultOAuthRefreshLeeway  = 60 * time.Second
	defaultOAuthAccessTokenTTL = 5 * time.Minute
	maxOAuthAccessTokenTTL     = 24 * time.Hour
)

// reservedCustomHeaderNames cannot be supplied as custom HTTP headers because
// they belong to HTTP transport framing, proxy routing, or Turing's own auth /
// protocol header channels. Any header starting with "mcp-" is also refused.
var reservedCustomHeaderNames = map[string]struct{}{
	"authorization":       {},
	"host":                {},
	"content-length":      {},
	"content-type":        {},
	"accept":              {},
	"transfer-encoding":   {},
	"connection":          {},
	"keep-alive":          {},
	"proxy-authorization": {},
	"proxy-connection":    {},
	"te":                  {},
	"trailer":             {},
	"upgrade":             {},
	"origin":              {},
	"cookie":              {},
	"forwarded":           {},
	"x-forwarded-for":     {},
	"x-forwarded-host":    {},
	"x-forwarded-proto":   {},
}

var (
	errMCPCustomHeaderReserved      = errors.New("custom header name is reserved")
	errMCPCustomHeaderDuplicate     = errors.New("custom headers contain duplicate names (case-insensitive)")
	errMCPCustomHeadersTooMany      = fmt.Errorf("server may configure at most %d custom headers", maxMCPCustomHeaders)
	errMCPCustomHeaderValueBlank    = errors.New("custom header value must not be empty")
	errMCPAuthMutuallyExclusive     = errors.New("cannot configure both a static bearer token and OAuth authentication")
	errMCPOAuthUnsupportedTier      = errors.New("OAuth authentication is only supported for remote_url MCP servers")
	errMCPCustomHeaderMatchesPublic = errors.New("custom header value must not appear in the server's own public metadata")
	errMCPOAuthSecretMatchesPublic  = errors.New("OAuth secret must not appear in the server's own public metadata")
)

type validatedCustomHeader struct {
	Name  string
	Value string
}

type validatedOAuthConfig struct {
	GrantType    repository.MCPOAuthGrantType
	TokenURL     string
	ClientID     string
	ClientSecret string
	RefreshToken string
	Scopes       []string
	Resource     string
}

func (v validatedOAuthConfig) String() string {
	return fmt.Sprintf("validatedOAuthConfig{GrantType:%q, TokenURL:%q, ClientID:%q, Secrets:REDACTED}",
		v.GrantType, v.TokenURL, v.ClientID)
}

func (v validatedOAuthConfig) GoString() string { return v.String() }

// resolvedServerAuth carries every credential material opened for one MCP
// operation plus the complete list of secrets that must be redacted from every
// response, error, and status message.
type resolvedServerAuth struct {
	bearerToken    string
	customHeaders  map[string]string
	secrets        []string
	oauthUsed      bool
	oauthUpdatedAt string
}

func isReservedCustomHeaderName(name string) bool {
	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, "mcp-") {
		return true
	}
	_, reserved := reservedCustomHeaderNames[lower]
	return reserved
}

// validateCustomHeaders validates a write-only custom HTTP headers map.
// Error messages never echo header values or secret-bearing keys.
func validateCustomHeaders(raw map[string]string, serverName, canonicalURL string) ([]validatedCustomHeader, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	if len(raw) > maxMCPCustomHeaders {
		return nil, errMCPCustomHeadersTooMany
	}
	names := make([]string, 0, len(raw))
	for name := range raw {
		names = append(names, name)
	}
	sort.Strings(names)

	seenLower := make(map[string]struct{}, len(names))
	validated := make([]validatedCustomHeader, 0, len(names))
	for _, name := range names {
		if len(name) == 0 || len(name) > maxMCPCustomHeaderNameBytes || mcpwire.ValidateHeaderTokenName(name) != nil {
			return nil, errors.New("custom header name is invalid")
		}
		if isReservedCustomHeaderName(name) {
			return nil, errMCPCustomHeaderReserved
		}
		lower := strings.ToLower(name)
		if _, duplicate := seenLower[lower]; duplicate {
			return nil, errMCPCustomHeaderDuplicate
		}
		seenLower[lower] = struct{}{}

		normalizedValue, err := normalizeBearerToken(raw[name])
		if err != nil {
			return nil, errors.New("custom header value is invalid")
		}
		if normalizedValue == "" {
			return nil, errMCPCustomHeaderValueBlank
		}
		if len(normalizedValue) > maxMCPCustomHeaderValueBytes {
			return nil, fmt.Errorf("custom header value must not exceed %d bytes", maxMCPCustomHeaderValueBytes)
		}
		if tokenAppearsInPublicMetadata(normalizedValue, serverName, canonicalURL) {
			return nil, errMCPCustomHeaderMatchesPublic
		}
		validated = append(validated, validatedCustomHeader{Name: name, Value: normalizedValue})
	}
	return validated, nil
}

func customHeaderAAD(serverName, headerName string) []byte {
	return []byte("mcp-header:" + serverName + ":" + strings.ToLower(headerName))
}

func oauthClientSecretAAD(serverName string) []byte {
	return []byte("mcp-oauth-secret:" + serverName)
}

func oauthRefreshTokenAAD(serverName string) []byte {
	return []byte("mcp-oauth-refresh:" + serverName)
}

func oauthAccessTokenAAD(serverName string) []byte {
	return []byte("mcp-oauth-access:" + serverName)
}

func (s *Server) sealCustomHeaders(serverName string, headers []validatedCustomHeader) ([]repository.MCPServerHeader, error) {
	if len(headers) == 0 {
		return nil, nil
	}
	sealed := make([]repository.MCPServerHeader, 0, len(headers))
	for _, h := range headers {
		ciphertext, err := s.sealer.Seal([]byte(h.Value), customHeaderAAD(serverName, h.Name))
		if err != nil {
			if errors.Is(err, secretbox.ErrNoKey) {
				return nil, status.Error(codes.FailedPrecondition, mcpMissingIntegrationKeyMessage)
			}
			return nil, status.Error(codes.Internal, "seal MCP server custom header failed")
		}
		sealed = append(sealed, repository.MCPServerHeader{Name: h.Name, SealedValue: ciphertext})
	}
	return sealed, nil
}

// validateCanonicalPublicHTTPSURL enforces that an OAuth token endpoint or
// RFC 8707 resource URL is a canonical public HTTPS URL with no userinfo,
// query, or fragment and fits within maxMCPOAuthURLBytes.
func validateCanonicalPublicHTTPSURL(raw string, label string) (string, error) {
	tier, canonical, err := classifyImportedURL(strings.TrimSpace(raw))
	if err != nil || tier != repository.MCPServerTierRemoteURL {
		return "", fmt.Errorf("%s must be a canonical public HTTPS URL", label)
	}
	if len(canonical) > maxMCPOAuthURLBytes {
		return "", fmt.Errorf("%s must not exceed %d bytes", label, maxMCPOAuthURLBytes)
	}
	return canonical, nil
}

func validateOAuthInput(
	input *turingv1.McpOAuthConfigInput,
	tier repository.MCPServerTier,
	serverName string,
	canonicalURL string,
) (*validatedOAuthConfig, error) {
	if input == nil {
		return nil, nil
	}
	if tier != repository.MCPServerTierRemoteURL {
		return nil, errMCPOAuthUnsupportedTier
	}
	var grantType repository.MCPOAuthGrantType
	switch input.GetGrantType() {
	case turingv1.McpOAuthGrantType_MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS:
		grantType = repository.MCPOAuthGrantClientCredentials
	case turingv1.McpOAuthGrantType_MCP_OAUTH_GRANT_TYPE_REFRESH_TOKEN:
		grantType = repository.MCPOAuthGrantRefreshToken
	default:
		return nil, errors.New("OAuth grant_type must be client_credentials or refresh_token")
	}

	tokenURL, err := validateCanonicalPublicHTTPSURL(input.GetTokenUrl(), "OAuth token_url")
	if err != nil {
		return nil, err
	}

	clientID := strings.TrimSpace(input.GetClientId())
	if clientID == "" {
		return nil, errors.New("OAuth client_id is required")
	}
	if len(clientID) > maxMCPOAuthClientIDBytes {
		return nil, fmt.Errorf("OAuth client_id must not exceed %d bytes", maxMCPOAuthClientIDBytes)
	}
	for _, r := range clientID {
		if unicode.IsControl(r) {
			return nil, errors.New("OAuth client_id must not contain control characters")
		}
	}

	clientSecret, err := normalizeBearerToken(input.GetClientSecret())
	if err != nil {
		return nil, errors.New("OAuth client_secret is invalid")
	}
	if input.GetClientSecret() != "" && clientSecret == "" {
		return nil, errors.New("OAuth client_secret must not be only whitespace")
	}

	refreshToken, err := normalizeBearerToken(input.GetRefreshToken())
	if err != nil {
		return nil, errors.New("OAuth refresh_token is invalid")
	}
	if input.GetRefreshToken() != "" && refreshToken == "" {
		return nil, errors.New("OAuth refresh_token must not be only whitespace")
	}

	switch grantType {
	case repository.MCPOAuthGrantClientCredentials:
		if clientSecret == "" {
			return nil, errors.New("OAuth client_secret is required for client_credentials grant")
		}
		if refreshToken != "" {
			return nil, errors.New("OAuth refresh_token is not allowed for client_credentials grant")
		}
	case repository.MCPOAuthGrantRefreshToken:
		if refreshToken == "" {
			return nil, errors.New("OAuth refresh_token is required for refresh_token grant")
		}
	}

	resource := ""
	if strings.TrimSpace(input.GetResource()) != "" {
		resource, err = validateCanonicalPublicHTTPSURL(input.GetResource(), "OAuth resource")
		if err != nil {
			return nil, err
		}
	}

	if len(input.GetScopes()) > maxMCPOAuthScopes {
		return nil, fmt.Errorf("OAuth supports at most %d scopes", maxMCPOAuthScopes)
	}
	seenScopes := make(map[string]struct{}, len(input.GetScopes()))
	scopes := make([]string, 0, len(input.GetScopes()))
	for _, rawScope := range input.GetScopes() {
		scope := strings.TrimSpace(rawScope)
		if scope == "" || len(scope) > maxMCPOAuthScopeBytes {
			return nil, fmt.Errorf("OAuth scope must be a non-empty string within %d bytes", maxMCPOAuthScopeBytes)
		}
		for _, r := range scope {
			if r < 0x21 || r > 0x7E {
				return nil, errors.New("OAuth scope must contain only visible ASCII characters")
			}
		}
		if _, dup := seenScopes[scope]; !dup {
			seenScopes[scope] = struct{}{}
			scopes = append(scopes, scope)
		}
	}

	for _, secret := range []string{clientSecret, refreshToken} {
		if secret == "" {
			continue
		}
		if tokenAppearsInPublicMetadata(secret, serverName, canonicalURL) ||
			strings.Contains(tokenURL, secret) ||
			strings.Contains(clientID, secret) ||
			(resource != "" && strings.Contains(resource, secret)) {
			return nil, errMCPOAuthSecretMatchesPublic
		}
		for _, scope := range scopes {
			if strings.Contains(scope, secret) {
				return nil, errMCPOAuthSecretMatchesPublic
			}
		}
	}

	return &validatedOAuthConfig{
		GrantType:    grantType,
		TokenURL:     tokenURL,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RefreshToken: refreshToken,
		Scopes:       scopes,
		Resource:     resource,
	}, nil
}

func (s *Server) sealOAuthConfig(serverName string, cfg *validatedOAuthConfig) (*repository.MCPServerOAuthRecord, error) {
	if cfg == nil {
		return nil, nil
	}
	if s.sealer == nil {
		return nil, status.Error(codes.FailedPrecondition, mcpMissingIntegrationKeyMessage)
	}
	rec := &repository.MCPServerOAuthRecord{
		GrantType: cfg.GrantType,
		TokenURL:  cfg.TokenURL,
		ClientID:  cfg.ClientID,
		Scopes:    append([]string(nil), cfg.Scopes...),
		Resource:  cfg.Resource,
	}
	if cfg.ClientSecret != "" {
		sealed, err := s.sealer.Seal([]byte(cfg.ClientSecret), oauthClientSecretAAD(serverName))
		if err != nil {
			if errors.Is(err, secretbox.ErrNoKey) {
				return nil, status.Error(codes.FailedPrecondition, mcpMissingIntegrationKeyMessage)
			}
			return nil, status.Error(codes.Internal, "seal MCP server OAuth secret failed")
		}
		rec.SealedClientSecret = sealed
	}
	if cfg.RefreshToken != "" {
		sealed, err := s.sealer.Seal([]byte(cfg.RefreshToken), oauthRefreshTokenAAD(serverName))
		if err != nil {
			if errors.Is(err, secretbox.ErrNoKey) {
				return nil, status.Error(codes.FailedPrecondition, mcpMissingIntegrationKeyMessage)
			}
			return nil, status.Error(codes.Internal, "seal MCP server OAuth refresh token failed")
		}
		rec.SealedRefreshToken = sealed
	}
	return rec, nil
}

func oauthGrantToProto(grant repository.MCPOAuthGrantType) turingv1.McpOAuthGrantType {
	switch grant {
	case repository.MCPOAuthGrantClientCredentials:
		return turingv1.McpOAuthGrantType_MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS
	case repository.MCPOAuthGrantRefreshToken:
		return turingv1.McpOAuthGrantType_MCP_OAUTH_GRANT_TYPE_REFRESH_TOKEN
	default:
		return turingv1.McpOAuthGrantType_MCP_OAUTH_GRANT_TYPE_UNSPECIFIED
	}
}

func oauthSummaryToProto(summary *repository.MCPServerOAuthSummary) *turingv1.McpOAuthConfigSummary {
	if summary == nil {
		return nil
	}
	return &turingv1.McpOAuthConfigSummary{
		Configured: true,
		GrantType:  oauthGrantToProto(summary.GrantType),
		TokenUrl:   summary.TokenURL,
		ClientId:   summary.ClientID,
		Scopes:     append([]string(nil), summary.Scopes...),
		Resource:   summary.Resource,
	}
}

func (s *Server) oauthRefreshGate(serverID string) chan struct{} {
	s.oauthLocksMu.Lock()
	defer s.oauthLocksMu.Unlock()
	if s.oauthGates == nil {
		s.oauthGates = make(map[string]chan struct{})
	}
	if gate, ok := s.oauthGates[serverID]; ok {
		return gate
	}
	gate := make(chan struct{}, 1)
	s.oauthGates[serverID] = gate
	return gate
}

func (s *Server) forgetOAuthRefreshLock(serverID string) {
	s.oauthLocksMu.Lock()
	defer s.oauthLocksMu.Unlock()
	delete(s.oauthGates, serverID)
}

func (s *Server) currentTime() time.Time {
	if s.nowFunc != nil {
		return s.nowFunc()
	}
	return time.Now().UTC()
}

// resolveServerAuth opens all credentials configured for server (static bearer,
// sealed custom HTTP headers, and OAuth 2.0/2.1 access token with automatic
// refresh) and collects every secret value for mandatory redaction.
func (s *Server) resolveServerAuth(ctx context.Context, server repository.MCPServerRecord, forceRefresh bool) (resolvedServerAuth, error) {
	var resolved resolvedServerAuth
	appendSecret := func(secret string) {
		if secret != "" {
			resolved.secrets = append(resolved.secrets, secret)
		}
	}

	if len(server.SealedToken) > 0 {
		opened, err := s.sealer.Open(server.SealedToken, []byte(server.Name))
		if err != nil {
			return resolvedServerAuth{}, errors.New("MCP server token is unreadable")
		}
		resolved.bearerToken = string(opened)
		appendSecret(resolved.bearerToken)
	}

	storedHeaders, err := s.repo.ListMCPServerHeaders(ctx, server.ID)
	if err != nil {
		return resolvedServerAuth{}, errors.New("read MCP server custom headers failed")
	}
	if len(storedHeaders) > 0 {
		resolved.customHeaders = make(map[string]string, len(storedHeaders))
		for _, hdr := range storedHeaders {
			opened, err := s.sealer.Open(hdr.SealedValue, customHeaderAAD(server.Name, hdr.Name))
			if err != nil {
				return resolvedServerAuth{}, errors.New("MCP server custom header is unreadable")
			}
			val := string(opened)
			resolved.customHeaders[hdr.Name] = val
			appendSecret(val)
		}
	}

	oauthRec, err := s.repo.GetMCPServerOAuth(ctx, server.ID)
	if err != nil {
		return resolvedServerAuth{}, errors.New("read MCP server OAuth configuration failed")
	}
	if oauthRec != nil {
		resolved.oauthUsed = true
		accessToken, oauthUpdatedAt, oauthSecrets, err := s.resolveOAuthAccessToken(ctx, server, oauthRec, forceRefresh)
		for _, sec := range oauthSecrets {
			appendSecret(sec)
		}
		if err != nil {
			return resolvedServerAuth{}, redactMCPErrorSecrets(err, resolved.secrets)
		}
		resolved.bearerToken = accessToken
		resolved.oauthUpdatedAt = oauthUpdatedAt
		appendSecret(accessToken)
	}

	return resolved, nil
}

func (s *Server) resolveOAuthAccessToken(
	ctx context.Context,
	server repository.MCPServerRecord,
	oauthRec *repository.MCPServerOAuthRecord,
	forceRefresh bool,
) (string, string, []string, error) {
	openOAuthSecrets := func(rec *repository.MCPServerOAuthRecord) (clientSecret, refreshToken string, secrets []string, err error) {
		if len(rec.SealedClientSecret) > 0 {
			opened, err := s.sealer.Open(rec.SealedClientSecret, oauthClientSecretAAD(server.Name))
			if err != nil {
				return "", "", nil, errors.New("MCP server OAuth client secret is unreadable")
			}
			clientSecret = string(opened)
			secrets = append(secrets, clientSecret)
		}
		if len(rec.SealedRefreshToken) > 0 {
			opened, err := s.sealer.Open(rec.SealedRefreshToken, oauthRefreshTokenAAD(server.Name))
			if err != nil {
				return "", "", nil, errors.New("MCP server OAuth refresh token is unreadable")
			}
			refreshToken = string(opened)
			secrets = append(secrets, refreshToken)
		}
		return clientSecret, refreshToken, secrets, nil
	}

	tryCached := func(rec *repository.MCPServerOAuthRecord) (string, bool) {
		if forceRefresh || len(rec.SealedAccessToken) == 0 || rec.AccessTokenExpiresAt == "" {
			return "", false
		}
		expiresAt, err := time.Parse(time.RFC3339Nano, rec.AccessTokenExpiresAt)
		if err != nil {
			return "", false
		}
		if !expiresAt.After(s.currentTime().Add(defaultOAuthRefreshLeeway)) {
			return "", false
		}
		opened, err := s.sealer.Open(rec.SealedAccessToken, oauthAccessTokenAAD(server.Name))
		if err != nil || len(opened) == 0 {
			return "", false
		}
		return string(opened), true
	}

	_, _, secrets, err := openOAuthSecrets(oauthRec)
	if err != nil {
		return "", "", nil, err
	}
	if cached, ok := tryCached(oauthRec); ok {
		return cached, oauthRec.UpdatedAt, append(secrets, cached), nil
	}

	// Context-cancellable per-server gate so a caller parked behind a slow
	// token endpoint can abandon the wait on its own deadline.
	gate := s.oauthRefreshGate(server.ID)
	select {
	case gate <- struct{}{}:
		defer func() { <-gate }()
	case <-ctx.Done():
		return "", "", secrets, ctx.Err()
	}

	freshRec, err := s.repo.GetMCPServerOAuth(ctx, server.ID)
	if err != nil {
		return "", "", secrets, errors.New("read MCP server OAuth configuration failed")
	}
	if freshRec == nil {
		return "", "", secrets, errors.New("MCP server OAuth configuration was removed")
	}
	clientSecret, refreshToken, secrets, err := openOAuthSecrets(freshRec)
	if err != nil {
		return "", "", secrets, err
	}
	if cached, ok := tryCached(freshRec); ok {
		return cached, freshRec.UpdatedAt, append(secrets, cached), nil
	}

	// Detach the token exchange and persistence from caller cancellation once
	// started: an OAuth 2.1 authorization server may invalidate the previous
	// refresh_token the instant it issues a rotated one, so cancelling mid-flight
	// must not drop the replacement token before it is sealed and persisted.
	exchangeCtx, cancelExchange := detachedBoundedContext(ctx, oauthTokenExchangeTimeout)
	defer cancelExchange()
	accessToken, expiresAt, rotatedRefresh, err := s.fetchOAuthToken(exchangeCtx, server, freshRec, clientSecret, refreshToken)
	if err != nil {
		return "", "", secrets, err
	}
	secrets = append(secrets, accessToken)
	if rotatedRefresh != "" {
		secrets = append(secrets, rotatedRefresh)
	}

	sealedAccess, err := s.sealer.Seal([]byte(accessToken), oauthAccessTokenAAD(server.Name))
	if err != nil {
		return "", "", secrets, errors.New("seal OAuth access token failed")
	}
	var sealedRotatedRefresh []byte
	if rotatedRefresh != "" && freshRec.GrantType == repository.MCPOAuthGrantRefreshToken {
		sealedRotatedRefresh, err = s.sealer.Seal([]byte(rotatedRefresh), oauthRefreshTokenAAD(server.Name))
		if err != nil {
			return "", "", secrets, errors.New("seal rotated OAuth refresh token failed")
		}
	}
	persistCtx, cancelPersist := detachedBoundedContext(ctx, postCommitStatusTimeout)
	defer cancelPersist()
	updated, persistErr := s.repo.UpdateMCPServerOAuthTokens(
		persistCtx,
		server.ID,
		freshRec.UpdatedAt,
		sealedAccess,
		expiresAt.UTC().Format(time.RFC3339Nano),
		sealedRotatedRefresh,
	)
	if len(sealedRotatedRefresh) > 0 {
		if persistErr != nil {
			return "", "", secrets, errors.New("persist rotated OAuth refresh token failed")
		}
		if !updated {
			return "", "", secrets, errors.New("OAuth configuration changed before rotated refresh token could be persisted")
		}
	}
	if ctx.Err() != nil {
		return "", "", secrets, ctx.Err()
	}
	return accessToken, freshRec.UpdatedAt, secrets, nil
}

func (s *Server) fetchOAuthToken(
	ctx context.Context,
	server repository.MCPServerRecord,
	oauthRec *repository.MCPServerOAuthRecord,
	clientSecret string,
	refreshToken string,
) (accessToken string, expiresAt time.Time, rotatedRefresh string, err error) {
	secrets := []string{}
	if clientSecret != "" {
		escapedID := url.QueryEscape(oauthRec.ClientID)
		escapedSecret := url.QueryEscape(clientSecret)
		basicEncoded := base64.StdEncoding.EncodeToString([]byte(escapedID + ":" + escapedSecret))
		secrets = append(secrets, clientSecret, escapedSecret, basicEncoded)
	}
	if refreshToken != "" {
		secrets = append(secrets, refreshToken, url.QueryEscape(refreshToken))
	}
	defer func() {
		err = redactMCPErrorSecrets(err, secrets)
	}()

	// Defense-in-depth: re-verify token_url is HTTPS before dialing.
	parsedURL, parseErr := url.Parse(oauthRec.TokenURL)
	if parseErr != nil || !strings.EqualFold(parsedURL.Scheme, "https") || parsedURL.Host == "" {
		return "", time.Time{}, "", errors.New("OAuth token_url must be an HTTPS URL")
	}
	if s.httpClient == nil {
		// Production path enforces canonical public HTTPS (no localhost or
		// private IP literals) on top of the SSRF-hardened dialer.
		if _, err := validateCanonicalPublicHTTPSURL(oauthRec.TokenURL, "OAuth token_url"); err != nil {
			return "", time.Time{}, "", err
		}
	}

	form := url.Values{}
	form.Set("grant_type", string(oauthRec.GrantType))
	if oauthRec.GrantType == repository.MCPOAuthGrantRefreshToken {
		form.Set("refresh_token", refreshToken)
	}
	if len(oauthRec.Scopes) > 0 {
		form.Set("scope", strings.Join(oauthRec.Scopes, " "))
	}
	if oauthRec.Resource != "" {
		form.Set("resource", oauthRec.Resource)
	}
	if clientSecret == "" {
		form.Set("client_id", oauthRec.ClientID)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, oauthRec.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", time.Time{}, "", errors.New("build OAuth token request failed")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	if clientSecret != "" {
		// RFC 6749 §2.3.1: client_id and client_secret are form-URL-encoded in
		// HTTP Basic auth.
		req.SetBasicAuth(url.QueryEscape(oauthRec.ClientID), url.QueryEscape(clientSecret))
	}

	httpClient := backendegress.NoRedirectClient(s.clientFor(server))
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", time.Time{}, "", fmt.Errorf("OAuth token request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxMCPOAuthTokenResponseBytes+1))
	if err != nil {
		return "", time.Time{}, "", errors.New("read OAuth token response failed")
	}
	if len(body) > maxMCPOAuthTokenResponseBytes {
		return "", time.Time{}, "", errors.New("OAuth token response exceeds maximum supported size")
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		// Redact the full bounded body / fields BEFORE truncation so long or
		// boundary-straddling secrets (or Basic/percent-encoded forms) never
		// leak a prefix.
		var errPayload struct {
			Error            string `json:"error"`
			ErrorDescription string `json:"error_description"`
		}
		if json.Unmarshal(body, &errPayload) == nil && errPayload.Error != "" {
			code := mcpwire.SanitizePeerText(redactMCPSecretsString(errPayload.Error, secrets), 64)
			desc := mcpwire.SanitizePeerText(redactMCPSecretsString(errPayload.ErrorDescription, secrets), 192)
			if desc != "" {
				return "", time.Time{}, "", fmt.Errorf("OAuth token endpoint returned HTTP %d (%s: %s)", resp.StatusCode, code, desc)
			}
			return "", time.Time{}, "", fmt.Errorf("OAuth token endpoint returned HTTP %d (%s)", resp.StatusCode, code)
		}
		snippet := mcpwire.SanitizePeerText(redactMCPSecretsString(string(body), secrets), 192)
		if snippet != "" {
			return "", time.Time{}, "", fmt.Errorf("OAuth token endpoint returned HTTP %d: %s", resp.StatusCode, snippet)
		}
		return "", time.Time{}, "", fmt.Errorf("OAuth token endpoint returned HTTP %d", resp.StatusCode)
	}

	var tokenResp struct {
		AccessToken  string      `json:"access_token"`
		TokenType    string      `json:"token_type"`
		ExpiresIn    json.Number `json:"expires_in"`
		RefreshToken string      `json:"refresh_token"`
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&tokenResp); err != nil {
		return "", time.Time{}, "", errors.New("OAuth token response is invalid JSON")
	}

	normalizedAccess, err := normalizeBearerToken(tokenResp.AccessToken)
	if err != nil || normalizedAccess == "" {
		return "", time.Time{}, "", errors.New("OAuth token response did not return a valid access_token")
	}
	secrets = append(secrets, normalizedAccess)

	if tokenResp.TokenType != "" && !strings.EqualFold(strings.TrimSpace(tokenResp.TokenType), "bearer") {
		return "", time.Time{}, "", errors.New("OAuth token endpoint returned an unsupported token_type")
	}

	ttl := defaultOAuthAccessTokenTTL
	if tokenResp.ExpiresIn != "" {
		if seconds, parseErr := tokenResp.ExpiresIn.Int64(); parseErr == nil && seconds > 0 {
			const maxTTLSeconds = int64(maxOAuthAccessTokenTTL / time.Second)
			if seconds >= maxTTLSeconds {
				ttl = maxOAuthAccessTokenTTL
			} else {
				ttl = time.Duration(seconds) * time.Second
			}
		}
	}
	expiresAt = s.currentTime().Add(ttl)

	if tokenResp.RefreshToken != "" && oauthRec.GrantType == repository.MCPOAuthGrantRefreshToken {
		normalizedRefresh, rerr := normalizeBearerToken(tokenResp.RefreshToken)
		if rerr != nil || normalizedRefresh == "" {
			return "", time.Time{}, "", errors.New("OAuth token response returned an invalid rotated refresh_token")
		}
		rotatedRefresh = normalizedRefresh
		secrets = append(secrets, rotatedRefresh)
	}

	return normalizedAccess, expiresAt, rotatedRefresh, nil
}

// normalizedSecretList deduplicates non-empty secrets and sorts longest-first
// so overlapping secrets redact cleanly without partial residue.
func normalizedSecretList(secrets []string) []string {
	if len(secrets) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(secrets))
	out := make([]string, 0, len(secrets))
	for _, s := range secrets {
		if s == "" {
			continue
		}
		if _, exists := seen[s]; exists {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool {
		if len(out[i]) != len(out[j]) {
			return len(out[i]) > len(out[j])
		}
		return out[i] < out[j]
	})
	return out
}

func redactMCPSecretsString(value string, secrets []string) string {
	result := value
	for _, secret := range normalizedSecretList(secrets) {
		result = redactMCPSecretString(result, secret)
	}
	// Safety pass: verify no earlier/later replacement reintroduced any secret.
	for _, secret := range normalizedSecretList(secrets) {
		if strings.Contains(result, secret) {
			return ""
		}
	}
	return result
}

func redactMCPSecrets(value any, secrets []string) any {
	result := value
	for _, secret := range normalizedSecretList(secrets) {
		result = redactMCPSecret(result, secret)
	}
	return result
}

func redactMCPErrorSecrets(err error, secrets []string) error {
	if err == nil {
		return nil
	}
	list := normalizedSecretList(secrets)
	if len(list) == 0 {
		return err
	}
	// Redact structured PeerHTTPError fields in place on a copy so errors.As
	// still finds a clean, redacted *mcpwire.PeerHTTPError / mcpwire.JSONRPCError.
	var peerErr *mcpwire.PeerHTTPError
	if errors.As(err, &peerErr) && peerErr != nil {
		cloned := *peerErr
		cloned.BodySnippet = redactMCPSecretsString(cloned.BodySnippet, list)
		if peerErr.JSONRPC != nil {
			rpcCopy := *peerErr.JSONRPC
			rpcCopy.Message = redactMCPSecretsString(rpcCopy.Message, list)
			if len(rpcCopy.Data) > 0 {
				raw := string(rpcCopy.Data)
				for _, secret := range list {
					if strings.Contains(raw, secret) {
						rpcCopy.Data = nil
						break
					}
				}
			}
			cloned.JSONRPC = &rpcCopy
		}
		return &cloned
	}
	var rpcErr mcpwire.JSONRPCError
	if errors.As(err, &rpcErr) {
		rpcCopy := rpcErr
		rpcCopy.Message = redactMCPSecretsString(rpcCopy.Message, list)
		if len(rpcCopy.Data) > 0 {
			raw := string(rpcCopy.Data)
			for _, secret := range list {
				if strings.Contains(raw, secret) {
					rpcCopy.Data = nil
					break
				}
			}
		}
		if rpcCopy.Message != rpcErr.Message || len(rpcCopy.Data) != len(rpcErr.Data) {
			return rpcCopy
		}
	}
	redacted := redactMCPSecretsString(err.Error(), list)
	if redacted == err.Error() {
		return err
	}
	return redactedMCPError{cause: err, message: redacted}
}

func mcpRawMetadataContainsAnySecret(value any, secrets []string) bool {
	for _, secret := range normalizedSecretList(secrets) {
		if mcpRawMetadataContainsToken(value, secret) {
			return true
		}
	}
	return false
}

func anySecretInString(text string, secrets []string) bool {
	for _, secret := range normalizedSecretList(secrets) {
		if strings.Contains(text, secret) {
			return true
		}
	}
	return false
}

func anySecretAppearsInRetainedToolMetadata(secrets []string, tools []repository.MCPServerTool) bool {
	for _, secret := range normalizedSecretList(secrets) {
		if tokenAppearsInRetainedToolMetadata(secret, tools) {
			return true
		}
	}
	return false
}
