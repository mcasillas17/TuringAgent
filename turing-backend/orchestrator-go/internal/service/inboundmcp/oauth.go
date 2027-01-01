package inboundmcp

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"html"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

const (
	maxOAuthBodyBytes   = 16 * 1024
	oauthBrowserCookie  = "turing_mcp_oauth"
	maxOAuthStateLength = 512
)

var allInboundMCPScopes = []string{
	repository.InboundMCPScopeMemoryRead,
	repository.InboundMCPScopeMemoryPropose,
	repository.InboundMCPScopeTasksSubmit,
	repository.InboundMCPScopeTasksRead,
	repository.InboundMCPScopeEventsSubscribe,
	repository.InboundMCPScopeTeamRead,
	repository.InboundMCPScopeTeamDelegate,
	repository.InboundMCPScopeMemoryTracesRead,
}

func (s *Server) handleOAuthProtectedResource(w http.ResponseWriter, r *http.Request) {
	if !s.oauthEnabled {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeOAuthJSON(w, http.StatusOK, map[string]any{
		"resource":                 s.publicURL + "/mcp",
		"authorization_servers":    []string{s.publicURL},
		"bearer_methods_supported": []string{"header"},
		"scopes_supported":         append([]string(nil), allInboundMCPScopes...),
	})
}

func (s *Server) handleOAuthAuthorizationServer(w http.ResponseWriter, r *http.Request) {
	if !s.oauthEnabled {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	doc := map[string]any{
		"issuer":                                s.publicURL,
		"authorization_endpoint":                s.publicURL + "/oauth/authorize",
		"token_endpoint":                        s.publicURL + "/oauth/token",
		"revocation_endpoint":                   s.publicURL + "/oauth/revoke",
		"response_types_supported":              []string{"code"},
		"grant_types_supported":                 []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":      []string{"S256"},
		"token_endpoint_auth_methods_supported": []string{"none", "client_secret_post", "client_secret_basic"},
		"scopes_supported":                      append([]string(nil), allInboundMCPScopes...),
	}
	if s.oauthDCREnabled {
		doc["registration_endpoint"] = s.publicURL + "/oauth/register"
	}
	writeOAuthJSON(w, http.StatusOK, doc)
}

func (s *Server) checkOAuthOrigin(w http.ResponseWriter, r *http.Request) bool {
	if origins := r.Header.Values("Origin"); len(origins) > 0 {
		if len(origins) != 1 || !s.isAllowedOrigin(origins[0]) {
			s.record(r.Context(), "", "mcp", "", "inbound_mcp.origin.rejected", r.URL.Path, map[string]any{
				"method": r.Method,
				"reason": "origin_not_allowed",
				"origin": sanitizeAuditString(origins[0], 256),
			})
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return false
		}
	}
	return true
}

func (s *Server) handleOAuthRegister(w http.ResponseWriter, r *http.Request) {
	if !s.oauthEnabled || !s.oauthDCREnabled {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.checkOAuthOrigin(w, r) {
		return
	}
	if !s.allowDCRRequest(s.now().UTC()) {
		s.record(r.Context(), "", "mcp", "", "inbound_mcp.oauth.dcr_rejected", "/oauth/register", map[string]any{
			"reason": "rate_limited",
		})
		w.Header().Set("Retry-After", "60")
		writeOAuthError(w, http.StatusTooManyRequests, "temporarily_unavailable", "dynamic client registration rate limit exceeded")
		return
	}
	if !hasJSONContentType(r.Header.Get("Content-Type")) {
		writeOAuthError(w, http.StatusUnsupportedMediaType, "invalid_client_metadata", "Content-Type must be application/json")
		return
	}
	body, err := readBoundedHTTPBody(r, maxOAuthBodyBytes)
	if err != nil {
		writeOAuthError(w, http.StatusRequestEntityTooLarge, "invalid_client_metadata", "registration payload exceeds limit")
		return
	}
	var raw struct {
		ClientName              string   `json:"client_name"`
		RedirectURIs            []string `json:"redirect_uris"`
		GrantTypes              []string `json:"grant_types"`
		ResponseTypes           []string `json:"response_types"`
		TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
		Scope                   string   `json:"scope"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		writeOAuthError(w, http.StatusBadRequest, "invalid_client_metadata", "invalid JSON registration payload")
		return
	}
	if strings.TrimSpace(raw.ClientName) == "" {
		writeOAuthError(w, http.StatusBadRequest, "invalid_client_metadata", "client_name is required")
		return
	}
	if len(raw.RedirectURIs) == 0 || len(raw.RedirectURIs) > repository.MaxInboundMCPRedirectURIs {
		writeOAuthError(w, http.StatusBadRequest, "invalid_redirect_uri", "redirect_uris must contain 1..8 allowlisted HTTPS URIs")
		return
	}
	normalizedRedirects := make([]string, 0, len(raw.RedirectURIs))
	for _, uri := range raw.RedirectURIs {
		canonical, normErr := repository.NormalizeOAuthRedirectURI(uri)
		if normErr != nil {
			s.record(r.Context(), "", "mcp", "", "inbound_mcp.oauth.dcr_rejected", "/oauth/register", map[string]any{
				"reason": "invalid_redirect_uri",
			})
			writeOAuthError(w, http.StatusBadRequest, "invalid_redirect_uri", "redirect URI must be a canonical HTTPS URI")
			return
		}
		if _, allowed := s.oauthAllowedRedirectURIs[canonical]; !allowed {
			s.record(r.Context(), "", "mcp", "", "inbound_mcp.oauth.dcr_rejected", "/oauth/register", map[string]any{
				"reason":       "redirect_uri_not_allowlisted",
				"redirectHost": callbackHost(canonical),
			})
			writeOAuthError(w, http.StatusBadRequest, "invalid_redirect_uri", "redirect URI is not in TURING_MCP_OAUTH_ALLOWED_REDIRECT_URIS")
			return
		}
		normalizedRedirects = append(normalizedRedirects, canonical)
	}
	for _, gt := range raw.GrantTypes {
		if gt != "authorization_code" && gt != "refresh_token" {
			writeOAuthError(w, http.StatusBadRequest, "invalid_client_metadata", "unsupported grant_type")
			return
		}
	}
	if len(raw.ResponseTypes) > 0 && (len(raw.ResponseTypes) != 1 || raw.ResponseTypes[0] != "code") {
		writeOAuthError(w, http.StatusBadRequest, "invalid_client_metadata", "only response_types=[\"code\"] is supported")
		return
	}
	if strings.TrimSpace(raw.Scope) != "" {
		if _, scopeErr := parseSpaceDelimitedScopes(raw.Scope); scopeErr != nil {
			writeOAuthError(w, http.StatusBadRequest, "invalid_client_metadata", "requested scope contains unsupported value")
			return
		}
	}

	authMethod := strings.TrimSpace(raw.TokenEndpointAuthMethod)
	if authMethod == "" {
		authMethod = "none"
	}
	var authMode, clientSecret, clientSecretHash string
	switch authMethod {
	case "none":
		authMode = repository.InboundMCPAuthModeOAuthPublic
	case "client_secret_post", "client_secret_basic":
		authMode = repository.InboundMCPAuthModeOAuthConfidential
		secret, mintErr := mintPrefixedToken(oauthClientSecretPrefix, bearerTokenEntropyBytes)
		if mintErr != nil {
			writeOAuthError(w, http.StatusInternalServerError, "server_error", "could not mint client secret")
			return
		}
		clientSecret = secret
		clientSecretHash = repository.HashInboundMCPToken(secret)
	default:
		writeOAuthError(w, http.StatusBadRequest, "invalid_client_metadata", "unsupported token_endpoint_auth_method")
		return
	}

	hostProfile := inferHostProfile(normalizedRedirects)
	client, err := s.repo.CreateInboundMCPOAuthClientAt(
		r.Context(),
		raw.ClientName,
		authMode,
		normalizedRedirects,
		clientSecretHash,
		hostProfile,
		s.now().UTC(),
	)
	if err != nil {
		if errors.Is(err, repository.ErrInboundMCPOAuthClientCapReached) {
			writeOAuthError(w, http.StatusTooManyRequests, "invalid_client_metadata", "maximum dynamically registered OAuth clients reached")
			return
		}
		writeOAuthError(w, http.StatusBadRequest, "invalid_client_metadata", "could not register OAuth client")
		return
	}

	s.record(r.Context(), "", "mcp", client.ClientID, "inbound_mcp.oauth.client_registered", client.ClientID, map[string]any{
		"name":             client.Name,
		"authMode":         client.AuthMode,
		"hostProfile":      client.HostProfile,
		"redirectUriCount": len(client.RedirectURIs),
	})

	resp := map[string]any{
		"client_id":                  client.ClientID,
		"client_name":                client.Name,
		"redirect_uris":              client.RedirectURIs,
		"grant_types":                []string{"authorization_code", "refresh_token"},
		"response_types":             []string{"code"},
		"token_endpoint_auth_method": authMethod,
		"client_id_issued_at":        s.now().UTC().Unix(),
	}
	if clientSecret != "" {
		resp["client_secret"] = clientSecret
		resp["client_secret_expires_at"] = 0
	}
	writeOAuthJSON(w, http.StatusCreated, resp)
}

func (s *Server) handleOAuthAuthorize(w http.ResponseWriter, r *http.Request) {
	if !s.oauthEnabled {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	now := s.now().UTC()
	if !s.allowAuthorizeRequest(now) {
		s.record(r.Context(), "", "mcp", "", "inbound_mcp.oauth.authorize_rate_limited", "/oauth/authorize", map[string]any{
			"reason": "rate_limited",
		})
		w.Header().Set("Retry-After", "60")
		writeOAuthError(w, http.StatusTooManyRequests, "temporarily_unavailable", "authorization request rate limit exceeded")
		return
	}
	q := r.URL.Query()
	clientID := strings.TrimSpace(q.Get("client_id"))
	redirectURI := strings.TrimSpace(q.Get("redirect_uri"))
	responseType := strings.TrimSpace(q.Get("response_type"))
	codeChallenge := strings.TrimSpace(q.Get("code_challenge"))
	codeChallengeMethod := strings.TrimSpace(q.Get("code_challenge_method"))
	state := q.Get("state")
	resource := strings.TrimSpace(q.Get("resource"))
	scopeRaw := strings.TrimSpace(q.Get("scope"))

	// Validate client_id and redirect_uri FIRST; never redirect errors to an
	// unvalidated redirect_uri (RFC 6749 §4.1.2.1).
	if clientID == "" || redirectURI == "" {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "client_id and redirect_uri are required")
		return
	}
	canonicalRedirect, err := repository.NormalizeOAuthRedirectURI(redirectURI)
	if err != nil {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "redirect_uri must be a canonical HTTPS URI")
		return
	}
	client, err := s.repo.GetInboundMCPClient(r.Context(), clientID)
	if err != nil || client.Status != repository.InboundMCPClientStatusActive || !client.AllowsRedirectURI(canonicalRedirect) {
		writeOAuthError(w, http.StatusBadRequest, "invalid_client", "unknown client or unregistered redirect_uri")
		return
	}
	if len(s.oauthAllowedRedirectURIs) > 0 && client.AuthMode != repository.InboundMCPAuthModeBearer {
		if _, ok := s.oauthAllowedRedirectURIs[canonicalRedirect]; !ok {
			writeOAuthError(w, http.StatusBadRequest, "invalid_request", "redirect_uri is not allowlisted")
			return
		}
	}
	if len(state) > maxOAuthStateLength || containsControlRune(state) {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "state parameter is invalid")
		return
	}
	if responseType != "code" {
		redirectOAuthError(w, r, canonicalRedirect, "unsupported_response_type", "only response_type=code is supported", state)
		return
	}
	if codeChallengeMethod != "S256" || !validatePKCECodeChallenge(codeChallenge) {
		redirectOAuthError(w, r, canonicalRedirect, "invalid_request", "PKCE S256 code_challenge is required", state)
		return
	}
	canonicalResource := ""
	if resource != "" {
		canonicalResource, err = s.validateOAuthResource(resource)
		if err != nil {
			redirectOAuthError(w, r, canonicalRedirect, "invalid_target", "resource does not match this MCP server", state)
			return
		}
	}
	requestedScopes, scopeErr := parseSpaceDelimitedScopes(scopeRaw)
	if scopeErr != nil {
		redirectOAuthError(w, r, canonicalRedirect, "invalid_scope", "unsupported scope requested", state)
		return
	}

	browserToken, err := mintPrefixedToken("mcpbr_", 24)
	if err != nil {
		writeOAuthError(w, http.StatusInternalServerError, "server_error", "could not initialize authorization request")
		return
	}
	authReq, err := s.repo.CreateInboundMCPOAuthAuthRequest(r.Context(), repository.NewInboundMCPOAuthAuthRequest{
		ClientID:         client.ClientID,
		RedirectURI:      canonicalRedirect,
		RequestedScopes:  requestedScopes,
		CodeChallenge:    codeChallenge,
		Resource:         canonicalResource,
		State:            state,
		BrowserTokenHash: repository.HashInboundMCPToken(browserToken),
		ExpiresAt:        repository.FormatTimestamp(now.Add(s.oauthAuthRequestTTL)),
		Now:              now,
	})
	if err != nil {
		if errors.Is(err, repository.ErrInboundMCPOAuthPendingCapReached) {
			w.Header().Set("Retry-After", "60")
			writeOAuthError(w, http.StatusTooManyRequests, "temporarily_unavailable", "too many pending authorization requests")
			return
		}
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "could not create authorization request")
		return
	}

	s.record(r.Context(), "", "mcp", client.ClientID, "inbound_mcp.oauth.authorize_requested", authReq.RequestID, map[string]any{
		"clientId":        client.ClientID,
		"requestedScopes": stringSliceToAny(requestedScopes),
		"redirectHost":    callbackHost(canonicalRedirect),
	})

	http.SetCookie(w, &http.Cookie{
		Name:     oauthBrowserCookie,
		Value:    browserToken,
		Path:     "/oauth/authorize",
		HttpOnly: true,
		Secure:   strings.HasPrefix(s.publicURL, "https://"),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(s.oauthAuthRequestTTL.Seconds()),
	})

	resumeURL := s.publicURL + "/oauth/authorize/resume?request_id=" + url.QueryEscape(authReq.RequestID)
	accept := r.Header.Get("Accept")
	if strings.Contains(accept, "text/html") && !strings.Contains(accept, "application/json") {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'none'")
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, "<!doctype html><html><body><h1>Owner Approval Required</h1><p>Approve OAuth request <code>"+
			html.EscapeString(authReq.RequestID)+"</code> for client <strong>"+html.EscapeString(client.Name)+
			"</strong> in Turing, then reload <a href=\""+html.EscapeString(resumeURL)+"\">resume</a>.</p></body></html>")
		return
	}

	writeOAuthJSON(w, http.StatusAccepted, map[string]any{
		"status":           "pending_owner_approval",
		"request_id":       authReq.RequestID,
		"client_id":        client.ClientID,
		"client_name":      client.Name,
		"requested_scopes": requestedScopes,
		"expires_at":       authReq.ExpiresAt,
		"resume_url":       resumeURL,
	})
}

func (s *Server) handleOAuthAuthorizeResume(w http.ResponseWriter, r *http.Request) {
	if !s.oauthEnabled {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	requestID := strings.TrimSpace(r.URL.Query().Get("request_id"))
	if requestID == "" {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "request_id is required")
		return
	}
	cookie, err := r.Cookie(oauthBrowserCookie)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		writeOAuthError(w, http.StatusUnauthorized, "access_denied", "missing authorization session cookie")
		return
	}
	authReq, err := s.repo.GetInboundMCPOAuthAuthRequest(r.Context(), requestID)
	if err != nil {
		writeOAuthError(w, http.StatusNotFound, "invalid_request", "authorization request not found")
		return
	}
	presentedHash := repository.HashInboundMCPToken(cookie.Value)
	if authReq.BrowserTokenHash == "" || subtle.ConstantTimeCompare([]byte(presentedHash), []byte(authReq.BrowserTokenHash)) != 1 {
		writeOAuthError(w, http.StatusUnauthorized, "access_denied", "invalid authorization session cookie")
		return
	}

	now := s.now().UTC()
	expTime, parseErr := time.Parse(time.RFC3339Nano, authReq.ExpiresAt)
	if authReq.Status == repository.InboundMCPOAuthRequestPending && (parseErr != nil || !now.Before(expTime)) {
		redirectOAuthError(w, r, authReq.RedirectURI, "access_denied", "authorization request expired", authReq.State)
		return
	}
	switch authReq.Status {
	case repository.InboundMCPOAuthRequestPending:
		writeOAuthJSON(w, http.StatusAccepted, map[string]any{
			"status":     "pending_owner_approval",
			"request_id": authReq.RequestID,
		})
	case repository.InboundMCPOAuthRequestDenied, repository.InboundMCPOAuthRequestExpired:
		redirectOAuthError(w, r, authReq.RedirectURI, "access_denied", "owner denied authorization request", authReq.State)
	case repository.InboundMCPOAuthRequestApproved:
		handoff, ok := s.popOAuthHandoff(requestID, presentedHash, now)
		if !ok {
			writeOAuthError(w, http.StatusGone, "invalid_grant", "authorization code handoff already completed or expired")
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Pragma", "no-cache")
		http.Redirect(w, r, buildOAuthCallbackURL(handoff.redirectURI, handoff.code, handoff.state), http.StatusFound)
	default:
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "unknown authorization state")
	}
}

func (s *Server) handleOAuthToken(w http.ResponseWriter, r *http.Request) {
	if !s.oauthEnabled {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.checkOAuthOrigin(w, r) {
		return
	}
	if !hasFormContentType(r.Header.Get("Content-Type")) {
		writeOAuthError(w, http.StatusUnsupportedMediaType, "invalid_request", "Content-Type must be application/x-www-form-urlencoded")
		return
	}
	body, err := readBoundedHTTPBody(r, maxOAuthBodyBytes)
	if err != nil {
		writeOAuthError(w, http.StatusRequestEntityTooLarge, "invalid_request", "token request exceeds size limit")
		return
	}
	form, err := url.ParseQuery(string(body))
	if err != nil {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "malformed form body")
		return
	}

	client, authErr := s.authenticateOAuthClient(r, form)
	if authErr != nil {
		s.record(r.Context(), "", "mcp", "", "inbound_mcp.oauth.token_rejected", "/oauth/token", map[string]any{
			"reason": authErr.errorCode,
		})
		w.Header().Set("WWW-Authenticate", `Basic realm="turing-mcp-oauth"`)
		writeOAuthError(w, http.StatusUnauthorized, authErr.errorCode, authErr.description)
		return
	}

	grantType := strings.TrimSpace(form.Get("grant_type"))
	switch grantType {
	case "authorization_code":
		s.handleOAuthAuthorizationCodeGrant(w, r, client, form)
	case "refresh_token":
		s.handleOAuthRefreshTokenGrant(w, r, client, form)
	default:
		writeOAuthError(w, http.StatusBadRequest, "unsupported_grant_type", "only authorization_code and refresh_token grants are supported")
	}
}

func (s *Server) handleOAuthAuthorizationCodeGrant(w http.ResponseWriter, r *http.Request, client repository.InboundMCPClient, form url.Values) {
	code := strings.TrimSpace(form.Get("code"))
	redirectURI := strings.TrimSpace(form.Get("redirect_uri"))
	codeVerifier := strings.TrimSpace(form.Get("code_verifier"))
	resourceRaw := strings.TrimSpace(form.Get("resource"))

	if code == "" || redirectURI == "" || codeVerifier == "" {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "code, redirect_uri, and code_verifier are required")
		return
	}
	canonicalRedirect, err := repository.NormalizeOAuthRedirectURI(redirectURI)
	if err != nil {
		writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "invalid redirect_uri")
		return
	}
	if !validatePKCECodeVerifier(codeVerifier) {
		writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "invalid PKCE code_verifier format")
		return
	}
	canonicalResource := ""
	if resourceRaw != "" {
		canonicalResource, err = s.validateOAuthResource(resourceRaw)
		if err != nil {
			writeOAuthError(w, http.StatusBadRequest, "invalid_target", "resource does not match this MCP server")
			return
		}
	}

	accessToken, err := mintPrefixedToken(oauthAccessTokenPrefix, bearerTokenEntropyBytes)
	if err != nil {
		writeOAuthError(w, http.StatusInternalServerError, "server_error", "could not mint access token")
		return
	}
	refreshToken, err := mintPrefixedToken(oauthRefreshTokenPrefix, bearerTokenEntropyBytes)
	if err != nil {
		writeOAuthError(w, http.StatusInternalServerError, "server_error", "could not mint refresh token")
		return
	}
	now := s.now().UTC()
	issued, err := s.repo.ConsumeInboundMCPOAuthAuthCodeAndIssueTokens(r.Context(), repository.ConsumeInboundMCPOAuthCodeInput{
		CodeHash:         repository.HashInboundMCPToken(code),
		ClientID:         client.ClientID,
		RedirectURI:      canonicalRedirect,
		Resource:         canonicalResource,
		VerifyPKCE:       func(challenge string) bool { return verifyPKCES256(codeVerifier, challenge) },
		AccessTokenID:    ids.New("mcpat"),
		AccessTokenHash:  repository.HashInboundMCPToken(accessToken),
		AccessExpiresAt:  repository.FormatTimestamp(now.Add(s.oauthAccessTokenTTL)),
		RefreshTokenID:   ids.New("mcprt"),
		RefreshTokenHash: repository.HashInboundMCPToken(refreshToken),
		RefreshExpiresAt: repository.FormatTimestamp(now.Add(s.oauthRefreshTokenTTL)),
		Now:              now,
	})
	if err != nil {
		reason := "invalid_grant"
		if errors.Is(err, repository.ErrInboundMCPOAuthCodeReplayed) {
			reason = "code_replayed_family_revoked"
		} else if errors.Is(err, repository.ErrInboundMCPOAuthPKCEFailed) {
			reason = "pkce_verification_failed"
		}
		s.record(r.Context(), "", "mcp", client.ClientID, "inbound_mcp.oauth.token_rejected", "/oauth/token", map[string]any{
			"clientId": client.ClientID,
			"grant":    "authorization_code",
			"reason":   reason,
		})
		writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "authorization code exchange failed")
		return
	}

	s.record(r.Context(), "", "mcp", client.ClientID, "inbound_mcp.oauth.token_issued", client.ClientID, map[string]any{
		"clientId": client.ClientID,
		"grant":    "authorization_code",
		"familyId": issued.FamilyID,
		"scopes":   stringSliceToAny(issued.Scopes),
	})
	writeOAuthJSON(w, http.StatusOK, map[string]any{
		"access_token":  accessToken,
		"token_type":    "Bearer",
		"expires_in":    int(s.oauthAccessTokenTTL.Seconds()),
		"refresh_token": refreshToken,
		"scope":         strings.Join(issued.Scopes, " "),
	})
}

func (s *Server) handleOAuthRefreshTokenGrant(w http.ResponseWriter, r *http.Request, client repository.InboundMCPClient, form url.Values) {
	refreshToken := strings.TrimSpace(form.Get("refresh_token"))
	if refreshToken == "" {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "refresh_token is required")
		return
	}
	var requestedScopes []string
	if rawScope := strings.TrimSpace(form.Get("scope")); rawScope != "" {
		parsed, err := parseSpaceDelimitedScopes(rawScope)
		if err != nil {
			writeOAuthError(w, http.StatusBadRequest, "invalid_scope", "unsupported scope requested")
			return
		}
		requestedScopes = parsed
	}

	newAccessToken, err := mintPrefixedToken(oauthAccessTokenPrefix, bearerTokenEntropyBytes)
	if err != nil {
		writeOAuthError(w, http.StatusInternalServerError, "server_error", "could not mint access token")
		return
	}
	newRefreshToken, err := mintPrefixedToken(oauthRefreshTokenPrefix, bearerTokenEntropyBytes)
	if err != nil {
		writeOAuthError(w, http.StatusInternalServerError, "server_error", "could not mint refresh token")
		return
	}
	now := s.now().UTC()
	refreshed, err := s.repo.RotateInboundMCPOAuthRefreshToken(r.Context(), repository.RotateInboundMCPOAuthRefreshInput{
		RefreshTokenHash:    repository.HashInboundMCPToken(refreshToken),
		ClientID:            client.ClientID,
		RequestedScopes:     requestedScopes,
		NewAccessTokenID:    ids.New("mcpat"),
		NewAccessTokenHash:  repository.HashInboundMCPToken(newAccessToken),
		NewAccessExpiresAt:  repository.FormatTimestamp(now.Add(s.oauthAccessTokenTTL)),
		NewRefreshTokenID:   ids.New("mcprt"),
		NewRefreshTokenHash: repository.HashInboundMCPToken(newRefreshToken),
		NewRefreshExpiresAt: repository.FormatTimestamp(now.Add(s.oauthRefreshTokenTTL)),
		Now:                 now,
	})
	if err != nil {
		if errors.Is(err, repository.ErrInboundMCPScopeInvalid) {
			writeOAuthError(w, http.StatusBadRequest, "invalid_scope", "requested scope exceeds granted scopes")
			return
		}
		action := "inbound_mcp.oauth.token_rejected"
		reason := "invalid_refresh_token"
		if errors.Is(err, repository.ErrInboundMCPOAuthTokenReused) {
			action = "inbound_mcp.oauth.refresh_reuse_detected"
			reason = "refresh_reuse_family_revoked"
		}
		s.record(r.Context(), "", "mcp", client.ClientID, action, client.ClientID, map[string]any{
			"clientId": client.ClientID,
			"grant":    "refresh_token",
			"reason":   reason,
		})
		writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "refresh token exchange failed")
		return
	}

	s.record(r.Context(), "", "mcp", client.ClientID, "inbound_mcp.oauth.token_refreshed", client.ClientID, map[string]any{
		"clientId": client.ClientID,
		"grant":    "refresh_token",
		"familyId": refreshed.FamilyID,
		"scopes":   stringSliceToAny(refreshed.Scopes),
	})
	writeOAuthJSON(w, http.StatusOK, map[string]any{
		"access_token":  newAccessToken,
		"token_type":    "Bearer",
		"expires_in":    int(s.oauthAccessTokenTTL.Seconds()),
		"refresh_token": newRefreshToken,
		"scope":         strings.Join(refreshed.Scopes, " "),
	})
}

func (s *Server) handleOAuthRevoke(w http.ResponseWriter, r *http.Request) {
	if !s.oauthEnabled {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.checkOAuthOrigin(w, r) {
		return
	}
	if !hasFormContentType(r.Header.Get("Content-Type")) {
		writeOAuthError(w, http.StatusUnsupportedMediaType, "invalid_request", "Content-Type must be application/x-www-form-urlencoded")
		return
	}
	body, err := readBoundedHTTPBody(r, maxOAuthBodyBytes)
	if err != nil {
		writeOAuthError(w, http.StatusRequestEntityTooLarge, "invalid_request", "revocation request exceeds size limit")
		return
	}
	form, err := url.ParseQuery(string(body))
	if err != nil {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "malformed form body")
		return
	}
	client, authErr := s.authenticateOAuthClient(r, form)
	if authErr != nil {
		w.Header().Set("WWW-Authenticate", `Basic realm="turing-mcp-oauth"`)
		writeOAuthError(w, http.StatusUnauthorized, authErr.errorCode, authErr.description)
		return
	}
	token := strings.TrimSpace(form.Get("token"))
	if token != "" {
		familyID, revoked, revErr := s.repo.RevokeInboundMCPOAuthToken(r.Context(), client.ClientID, repository.HashInboundMCPToken(token), s.now().UTC())
		if revErr == nil && revoked {
			payload := map[string]any{
				"clientId": client.ClientID,
			}
			if familyID != "" {
				payload["familyId"] = familyID
			}
			s.record(r.Context(), "", "mcp", client.ClientID, "inbound_mcp.oauth.token_revoked", client.ClientID, payload)
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
}

type oauthClientAuthError struct {
	errorCode   string
	description string
}

func (s *Server) authenticateOAuthClient(r *http.Request, form url.Values) (repository.InboundMCPClient, *oauthClientAuthError) {
	var clientID, clientSecret string
	hasBasic := false
	if basicUser, basicPass, ok := r.BasicAuth(); ok {
		hasBasic = true
		if unescaped, err := url.QueryUnescape(basicUser); err == nil {
			clientID = strings.TrimSpace(unescaped)
		} else {
			clientID = strings.TrimSpace(basicUser)
		}
		if unescaped, err := url.QueryUnescape(basicPass); err == nil {
			clientSecret = unescaped
		} else {
			clientSecret = basicPass
		}
	}
	formClientID := strings.TrimSpace(form.Get("client_id"))
	formSecret := form.Get("client_secret")
	if hasBasic && formClientID != "" && formClientID != clientID {
		return repository.InboundMCPClient{}, &oauthClientAuthError{"invalid_client", "conflicting client_id in Basic auth and body"}
	}
	if !hasBasic {
		clientID = formClientID
		clientSecret = formSecret
	} else if formSecret != "" {
		return repository.InboundMCPClient{}, &oauthClientAuthError{"invalid_client", "multiple client authentication methods provided"}
	}
	if clientID == "" {
		return repository.InboundMCPClient{}, &oauthClientAuthError{"invalid_client", "client_id is required"}
	}
	client, err := s.repo.GetInboundMCPClient(r.Context(), clientID)
	if err != nil || client.Status != repository.InboundMCPClientStatusActive {
		return repository.InboundMCPClient{}, &oauthClientAuthError{"invalid_client", "unknown or revoked client"}
	}
	if client.AuthMode == repository.InboundMCPAuthModeOAuthConfidential {
		if clientSecret == "" || client.OAuthClientSecretHash == "" {
			return repository.InboundMCPClient{}, &oauthClientAuthError{"invalid_client", "client_secret is required"}
		}
		presented := repository.HashInboundMCPToken(clientSecret)
		if subtle.ConstantTimeCompare([]byte(presented), []byte(client.OAuthClientSecretHash)) != 1 {
			return repository.InboundMCPClient{}, &oauthClientAuthError{"invalid_client", "invalid client credentials"}
		}
	} else if clientSecret != "" {
		return repository.InboundMCPClient{}, &oauthClientAuthError{"invalid_client", "public client must not present client_secret"}
	}
	return client, nil
}

func (s *Server) validateOAuthResource(raw string) (string, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(raw), "/")
	if trimmed == s.publicURL || trimmed == s.publicURL+"/mcp" {
		return trimmed, nil
	}
	return "", errors.New("resource mismatch")
}

func (s *Server) allowDCRRequest(now time.Time) bool {
	s.dcrRateMu.Lock()
	defer s.dcrRateMu.Unlock()
	cutoff := now.Add(-time.Minute)
	kept := s.dcrRateTimes[:0]
	for _, ts := range s.dcrRateTimes {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= s.dcrRateLimitPerMinute {
		s.dcrRateTimes = kept
		return false
	}
	s.dcrRateTimes = append(kept, now)
	return true
}

func (s *Server) allowAuthorizeRequest(now time.Time) bool {
	s.authRateMu.Lock()
	defer s.authRateMu.Unlock()
	cutoff := now.Add(-time.Minute)
	kept := s.authRateTimes[:0]
	for _, ts := range s.authRateTimes {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= s.authorizeRateLimitPerMinute {
		s.authRateTimes = kept
		return false
	}
	s.authRateTimes = append(kept, now)
	return true
}

func (s *Server) storeOAuthHandoff(requestID string, handoff oauthBrowserHandoff, now time.Time) {
	s.oauthHandoffMu.Lock()
	defer s.oauthHandoffMu.Unlock()
	for k, v := range s.oauthHandoffs {
		if !now.Before(v.expiresAt) {
			delete(s.oauthHandoffs, k)
		}
	}
	if len(s.oauthHandoffs) >= maxOAuthHandoffEntries {
		for k := range s.oauthHandoffs {
			delete(s.oauthHandoffs, k)
			break
		}
	}
	s.oauthHandoffs[requestID] = handoff
}

func (s *Server) popOAuthHandoff(requestID, browserTokenHash string, now time.Time) (oauthBrowserHandoff, bool) {
	s.oauthHandoffMu.Lock()
	defer s.oauthHandoffMu.Unlock()
	handoff, ok := s.oauthHandoffs[requestID]
	if !ok {
		return oauthBrowserHandoff{}, false
	}
	if !now.Before(handoff.expiresAt) {
		delete(s.oauthHandoffs, requestID)
		return oauthBrowserHandoff{}, false
	}
	if subtle.ConstantTimeCompare([]byte(browserTokenHash), []byte(handoff.browserTokenHash)) != 1 {
		return oauthBrowserHandoff{}, false
	}
	delete(s.oauthHandoffs, requestID)
	return handoff, true
}

func (s *Server) deleteOAuthHandoff(requestID string) {
	s.oauthHandoffMu.Lock()
	defer s.oauthHandoffMu.Unlock()
	delete(s.oauthHandoffs, requestID)
}

func (s *Server) purgeExpiredOAuthHandoffs(now time.Time) {
	s.oauthHandoffMu.Lock()
	defer s.oauthHandoffMu.Unlock()
	for k, v := range s.oauthHandoffs {
		if !now.Before(v.expiresAt) {
			delete(s.oauthHandoffs, k)
		}
	}
}

func validatePKCECodeChallenge(challenge string) bool {
	if len(challenge) < 43 || len(challenge) > 128 {
		return false
	}
	for i := 0; i < len(challenge); i++ {
		c := challenge[i]
		isAlphaNum := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
		if !isAlphaNum && c != '-' && c != '_' {
			return false
		}
	}
	return true
}

func validatePKCECodeVerifier(verifier string) bool {
	if len(verifier) < 43 || len(verifier) > 128 {
		return false
	}
	for i := 0; i < len(verifier); i++ {
		c := verifier[i]
		isAlphaNum := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
		if !isAlphaNum && c != '-' && c != '.' && c != '_' && c != '~' {
			return false
		}
	}
	return true
}

func verifyPKCES256(verifier, challenge string) bool {
	if !validatePKCECodeVerifier(verifier) || !validatePKCECodeChallenge(challenge) {
		return false
	}
	sum := sha256.Sum256([]byte(verifier))
	computed := base64.RawURLEncoding.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(computed), []byte(challenge)) == 1
}

func parseSpaceDelimitedScopes(raw string) ([]string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return []string{}, nil
	}
	parts := strings.Fields(trimmed)
	for _, p := range parts {
		if !repository.ValidInboundMCPScope(p) {
			return nil, repository.ErrInboundMCPScopeInvalid
		}
	}
	return parts, nil
}

func buildOAuthCallbackURL(redirectURI, code, state string) string {
	parsed, err := url.Parse(redirectURI)
	if err != nil {
		return redirectURI
	}
	q := parsed.Query()
	q.Set("code", code)
	if state != "" {
		q.Set("state", state)
	}
	parsed.RawQuery = q.Encode()
	return parsed.String()
}

func redirectOAuthError(w http.ResponseWriter, r *http.Request, redirectURI, code, description, state string) {
	parsed, err := url.Parse(redirectURI)
	if err != nil {
		writeOAuthError(w, http.StatusBadRequest, code, description)
		return
	}
	q := parsed.Query()
	q.Set("error", code)
	if description != "" {
		q.Set("error_description", description)
	}
	if state != "" {
		q.Set("state", state)
	}
	parsed.RawQuery = q.Encode()
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, parsed.String(), http.StatusFound)
}

func writeOAuthJSON(w http.ResponseWriter, statusCode int, payload map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	data, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, "encode response failed", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(statusCode)
	_, _ = w.Write(data)
}

func writeOAuthError(w http.ResponseWriter, statusCode int, code, description string) {
	writeOAuthJSON(w, statusCode, map[string]any{
		"error":             code,
		"error_description": description,
	})
}

func hasFormContentType(header string) bool {
	if strings.TrimSpace(header) == "" {
		return false
	}
	mediaType, _, err := mime.ParseMediaType(header)
	if err != nil {
		return false
	}
	return mediaType == "application/x-www-form-urlencoded"
}

func readBoundedHTTPBody(r *http.Request, maxBytes int64) ([]byte, error) {
	if r.ContentLength > maxBytes {
		return nil, errors.New("body too large")
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > maxBytes {
		return nil, errors.New("body too large")
	}
	return body, nil
}

func containsControlRune(s string) bool {
	for _, r := range s {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

func inferHostProfile(redirectURIs []string) string {
	for _, uri := range redirectURIs {
		host := callbackHost(uri)
		switch {
		case host == "claude.ai" || strings.HasSuffix(host, ".claude.ai"):
			return "claude_duet"
		case host == "vertexaisearch.cloud.google.com" || strings.HasSuffix(host, ".google.com"):
			return "gemini_spark"
		case host == "chatgpt.com" || strings.HasSuffix(host, ".openai.com"):
			return "openai_dots"
		case host == "grok.com" || strings.HasSuffix(host, ".x.ai"):
			return "grok_bot"
		}
	}
	return "custom"
}
