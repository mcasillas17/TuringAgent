package integrations

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/integrations/boundedjson"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	googleOAuthRevokeURL    = "https://oauth2.googleapis.com/revoke"
	notionOAuthAuthURL      = "https://api.notion.com/v1/oauth/authorize"
	notionOAuthTokenURL     = "https://api.notion.com/v1/oauth/token"
	oauthAuthSessionTTL     = 10 * time.Minute
	oauthRandomTokenBytes   = 32
	maxOAuthCodeBytes       = 4096
	maxOAuthStateNonceBytes = 512
)

var forbiddenNativeRedirectSchemes = map[string]struct{}{
	"http":       {},
	"https":      {},
	"javascript": {},
	"data":       {},
	"file":       {},
	"vbscript":   {},
	"blob":       {},
	"about":      {},
}

// OAuthStoredCredential is the sealed credential payload stored inside
// integration_connections.credential_ciphertext for user-owned OAuth
// connections (INT-002). When created via RegisterOAuthClient, RegistrationID
// points back to oauth_client_registrations and ClientSecret is left empty so
// revoking the OAuth client destroys the only stored copy of client_secret.
type OAuthStoredCredential struct {
	RegistrationID string   `json:"registration_id,omitempty"`
	ClientID       string   `json:"client_id"`
	ClientSecret   string   `json:"client_secret,omitempty"`
	AccessToken    string   `json:"access_token,omitempty"`
	RefreshToken   string   `json:"refresh_token,omitempty"`
	ExpiresAt      int64    `json:"expires_at,omitempty"`
	TokenURL       string   `json:"token_url,omitempty"`
	TenantID       string   `json:"tenant_id,omitempty"`
	Scopes         []string `json:"scopes,omitempty"`
}

func (s *Server) resolveActiveOAuthClientSecret(ctx context.Context, registrationID string) (repository.SealedOAuthClientSecret, []byte, error) {
	reg, err := s.repo.GetSealedOAuthClientSecret(ctx, registrationID)
	if err != nil {
		return repository.SealedOAuthClientSecret{}, nil, errors.New("OAuth client registration is revoked or unavailable")
	}
	if len(reg.Ciphertext) == 0 {
		return reg, nil, nil
	}
	if s.sealer == nil {
		return repository.SealedOAuthClientSecret{}, nil, errors.New(unconfiguredReason)
	}
	secret, err := s.sealer.Open(reg.Ciphertext, []byte(reg.RegistrationID+":client_secret"))
	if err != nil {
		return repository.SealedOAuthClientSecret{}, nil, errors.New("OAuth client secret is unreadable; re-register the OAuth client")
	}
	return reg, secret, nil
}

type oauthSlackAuthedUser struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	Scope        string `json:"scope"`
}

type oauthTokenExchangeResponse struct {
	OK           *bool                 `json:"ok,omitempty"`
	AccessToken  string                `json:"access_token"`
	RefreshToken string                `json:"refresh_token"`
	TokenType    string                `json:"token_type"`
	ExpiresIn    int64                 `json:"expires_in"`
	Scope        string                `json:"scope"`
	AuthedUser   *oauthSlackAuthedUser `json:"authed_user,omitempty"`
	Error        string                `json:"error"`
}

// ValidateOAuthRedirectURI enforces RFC 8252 user-owned client redirect rules:
// only loopback http:// (127.0.0.1, ::1, localhost) or an explicit custom
// native URI scheme (for example turing://oauth/callback) is accepted.
func ValidateOAuthRedirectURI(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(trimmed) > 1024 || strings.IndexFunc(trimmed, isForbiddenInCredential) >= 0 || strings.ContainsAny(trimmed, " \t") {
		return errors.New("redirect_uri is invalid")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || !parsed.IsAbs() || parsed.User != nil || parsed.Fragment != "" {
		return errors.New("redirect_uri must be an absolute URI without userinfo or fragment")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme == "http" {
		if parsed.Host == "" {
			return errors.New("loopback redirect_uri requires a host")
		}
		host := strings.ToLower(parsed.Hostname())
		if host != "localhost" {
			ip := net.ParseIP(host)
			if ip == nil || !ip.IsLoopback() {
				return errors.New("http redirect_uri must target loopback (127.0.0.1, ::1, or localhost)")
			}
		}
		return nil
	}
	if _, forbidden := forbiddenNativeRedirectSchemes[scheme]; forbidden {
		return errors.New("redirect_uri must be a loopback http:// URI or a custom native URI scheme")
	}
	if len(scheme) < 2 || scheme[0] < 'a' || scheme[0] > 'z' {
		return errors.New("native redirect_uri scheme is invalid")
	}
	for i := 1; i < len(scheme); i++ {
		c := scheme[i]
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '+' && c != '-' && c != '.' {
			return errors.New("native redirect_uri scheme contains invalid characters")
		}
	}
	if parsed.Host == "" && parsed.Opaque == "" && parsed.Path == "" {
		return errors.New("native redirect_uri must include a host or path")
	}
	return nil
}

func (s *Server) validateOAuthEndpointURL(raw string, allowEmpty bool, requiredCanonical string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		if allowEmpty {
			return "", nil
		}
		return "", errors.New("OAuth endpoint URL is required")
	}
	if len(trimmed) > 1024 || strings.IndexFunc(trimmed, isForbiddenInCredential) >= 0 || strings.ContainsAny(trimmed, " \t") {
		return "", errors.New("OAuth endpoint URL is invalid")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || !parsed.IsAbs() || parsed.Host == "" || parsed.User != nil || parsed.Fragment != "" {
		return "", errors.New("OAuth endpoint URL must be an absolute URL without userinfo or fragment")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "https" {
		if !s.allowCustomOAuthEndpoints || scheme != "http" || !isLoopbackHost(parsed.Hostname()) {
			return "", errors.New("OAuth endpoint URL must use https://")
		}
	}
	if requiredCanonical != "" && !s.allowCustomOAuthEndpoints && trimmed != requiredCanonical {
		return "", fmt.Errorf("OAuth endpoint URL must be %s", requiredCanonical)
	}
	return trimmed, nil
}

func isLoopbackHost(host string) bool {
	lower := strings.ToLower(strings.TrimSpace(host))
	if lower == "localhost" {
		return true
	}
	ip := net.ParseIP(lower)
	return ip != nil && ip.IsLoopback()
}

func defaultOAuthEndpoints(storageKey string) (authURL, tokenURL, revokeURL string, pinned bool) {
	switch storageKey {
	case "google_workspace":
		return googleOAuthAuthURL, googleOAuthTokenURL, googleOAuthRevokeURL, true
	case "notion":
		return notionOAuthAuthURL, notionOAuthTokenURL, "", true
	case "microsoft_365":
		return m365DefaultAuthURL, m365DefaultTokenURL, "", false
	case "slack":
		return slackOAuthAuthURL, slackOAuthTokenURL, slackOAuthRevokeURL, true
	default:
		return "", "", "", false
	}
}

func isOAuthRegistrableProvider(storageKey string) bool {
	switch storageKey {
	case "google_workspace", "notion", "caldav", "microsoft_365", "slack":
		return true
	default:
		return false
	}
}

func (s *Server) RegisterOAuthClient(ctx context.Context, req *turingv1.RegisterOAuthClientRequest) (*turingv1.OAuthClientRegistration, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	entry, known := lookupProvider(req.GetProvider())
	if !known || !isOAuthRegistrableProvider(entry.storageKey) {
		return nil, status.Error(codes.InvalidArgument, "provider does not support OAuth client registrations")
	}
	if s.sealer == nil {
		return nil, status.Error(codes.FailedPrecondition, unconfiguredReason)
	}
	displayName := strings.TrimSpace(req.GetDisplayName())
	clientID := strings.TrimSpace(req.GetClientId())
	if displayName == "" {
		return nil, status.Error(codes.InvalidArgument, "display_name is required")
	}
	if clientID == "" || strings.IndexFunc(clientID, isForbiddenInCredential) >= 0 {
		return nil, status.Error(codes.InvalidArgument, "user-owned OAuth client_id is required")
	}
	if err := ValidateOAuthRedirectURI(req.GetRedirectUri()); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	defAuth, defToken, defRevoke, pinned := defaultOAuthEndpoints(entry.storageKey)
	rawAuth := strings.TrimSpace(req.GetAuthUrl())
	if rawAuth == "" {
		rawAuth = defAuth
	}
	rawToken := strings.TrimSpace(req.GetTokenUrl())
	if rawToken == "" {
		rawToken = defToken
	}
	rawRevoke := strings.TrimSpace(req.GetRevokeUrl())
	if rawRevoke == "" {
		rawRevoke = defRevoke
	}
	var authURL, tokenURL, revokeURL string
	var err error
	if entry.storageKey == "microsoft_365" {
		var authTenant, tokenTenant string
		authURL, authTenant, err = ValidateEntraOAuthEndpoint(rawAuth, "authorize", s.allowCustomOAuthEndpoints)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "auth_url: "+err.Error())
		}
		tokenURL, tokenTenant, err = ValidateEntraOAuthEndpoint(rawToken, "token", s.allowCustomOAuthEndpoints)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "token_url: "+err.Error())
		}
		if authTenant != tokenTenant {
			return nil, status.Error(codes.InvalidArgument, "Microsoft Entra auth_url and token_url must target the same tenant")
		}
		revokeURL, err = s.validateOAuthEndpointURL(rawRevoke, true, "")
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "revoke_url: "+err.Error())
		}
	} else {
		var reqAuth, reqToken, reqRevoke string
		if pinned {
			reqAuth, reqToken, reqRevoke = defAuth, defToken, defRevoke
		}
		authURL, err = s.validateOAuthEndpointURL(rawAuth, false, reqAuth)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "auth_url: "+err.Error())
		}
		tokenURL, err = s.validateOAuthEndpointURL(rawToken, false, reqToken)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "token_url: "+err.Error())
		}
		revokeURL, err = s.validateOAuthEndpointURL(rawRevoke, true, reqRevoke)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "revoke_url: "+err.Error())
		}
	}

	registrationID := ids.New("oauthcli")
	var sealedSecret []byte
	var secretHint string
	clientSecret := strings.TrimSpace(req.GetClientSecret())
	if clientSecret != "" {
		if len(clientSecret) > maxCredentialBytes || strings.IndexFunc(clientSecret, isForbiddenInCredential) >= 0 {
			return nil, status.Error(codes.InvalidArgument, "client_secret is invalid or too long")
		}
		sealedSecret, err = s.sealer.Seal([]byte(clientSecret), []byte(registrationID+":client_secret"))
		if err != nil {
			return nil, status.Error(codes.Internal, "could not store the OAuth client secret")
		}
		secretHint = redact(clientSecret)
	}

	reg, err := s.repo.CreateOAuthClientRegistration(ctx, repository.NewOAuthClientRegistration{
		RegistrationID:         registrationID,
		Provider:               entry.storageKey,
		DisplayName:            displayName,
		ClientID:               clientID,
		ClientSecretCiphertext: sealedSecret,
		ClientSecretHint:       secretHint,
		AuthURL:                authURL,
		TokenURL:               tokenURL,
		RevokeURL:              revokeURL,
		RedirectURI:            strings.TrimSpace(req.GetRedirectUri()),
		Scopes:                 req.GetScopes(),
		ProviderRevokeLimit:    providerRevokeLimit(entry.storageKey),
	})
	if err != nil {
		return nil, oauthClientError(err, "register OAuth client failed")
	}
	s.recordOAuthAudit(ctx, "integration.oauth_client.registered", reg.RegistrationID, map[string]any{
		"provider":    reg.Provider,
		"displayName": reg.DisplayName,
	})
	return s.oauthClientToProto(reg), nil
}

func (s *Server) ListOAuthClients(ctx context.Context, _ *turingv1.ListOAuthClientsRequest) (*turingv1.ListOAuthClientsResponse, error) {
	regs, err := s.repo.ListOAuthClientRegistrations(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list OAuth clients failed")
	}
	out := make([]*turingv1.OAuthClientRegistration, 0, len(regs))
	for _, reg := range regs {
		out = append(out, s.oauthClientToProto(reg))
	}
	return &turingv1.ListOAuthClientsResponse{Registrations: out}, nil
}

func (s *Server) RevokeOAuthClient(ctx context.Context, req *turingv1.RevokeOAuthClientRequest) (*turingv1.OAuthClientRegistration, error) {
	if req == nil || strings.TrimSpace(req.GetRegistrationId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "registration_id is required")
	}
	reg, err := s.repo.RevokeOAuthClientRegistration(ctx, req.GetRegistrationId())
	if err != nil {
		return nil, oauthClientError(err, "revoke OAuth client failed")
	}
	s.recordOAuthAudit(ctx, "integration.oauth_client.revoked", reg.RegistrationID, map[string]any{
		"provider":    reg.Provider,
		"displayName": reg.DisplayName,
	})
	return s.oauthClientToProto(reg), nil
}

func (s *Server) DeleteOAuthClient(ctx context.Context, req *turingv1.DeleteOAuthClientRequest) (*turingv1.DeleteOAuthClientResponse, error) {
	if req == nil || strings.TrimSpace(req.GetRegistrationId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "registration_id is required")
	}
	reg, err := s.repo.GetOAuthClientRegistration(ctx, req.GetRegistrationId())
	if err != nil {
		return nil, oauthClientError(err, "delete OAuth client failed")
	}
	if err := s.repo.DeleteOAuthClientRegistration(ctx, reg.RegistrationID); err != nil {
		return nil, oauthClientError(err, "delete OAuth client failed")
	}
	s.recordOAuthAudit(ctx, "integration.oauth_client.deleted", reg.RegistrationID, map[string]any{
		"provider":    reg.Provider,
		"displayName": reg.DisplayName,
	})
	return &turingv1.DeleteOAuthClientResponse{}, nil
}

func (s *Server) BeginOAuthAuthorization(ctx context.Context, req *turingv1.BeginOAuthAuthorizationRequest) (*turingv1.BeginOAuthAuthorizationResponse, error) {
	if req == nil || strings.TrimSpace(req.GetRegistrationId()) == "" {
		return nil, status.Error(codes.FailedPrecondition, "user-owned OAuth client registration is required before consent")
	}
	// Missing client registration MUST fail before consent (INT-002).
	reg, err := s.repo.GetOAuthClientRegistration(ctx, req.GetRegistrationId())
	if err != nil {
		if errors.Is(err, repository.ErrOAuthClientNotFound) {
			return nil, status.Error(codes.FailedPrecondition, "OAuth client registration not found; register your own OAuth client before consent")
		}
		return nil, oauthClientError(err, "read OAuth client registration failed")
	}
	if reg.Status != repository.OAuthClientStatusActive {
		return nil, status.Error(codes.FailedPrecondition, "OAuth client registration is revoked")
	}
	entry, known := providerByStorageKey(reg.Provider)
	if !known || !entry.supported {
		reason := "tools are not implemented"
		if known && entry.unsupportedReason != "" {
			reason = entry.unsupportedReason
		}
		return nil, status.Errorf(codes.FailedPrecondition, "%s cannot be connected: %s", entry.displayName, reason)
	}
	if !req.GetConsentAcknowledged() {
		return nil, status.Error(codes.PermissionDenied, "starting OAuth authorization requires explicit consent to what it grants")
	}
	if s.sealer == nil {
		return nil, status.Error(codes.FailedPrecondition, unconfiguredReason)
	}
	if err := ValidateOAuthRedirectURI(reg.RedirectURI); err != nil {
		return nil, status.Error(codes.FailedPrecondition, "registered redirect_uri is invalid")
	}

	requestedScopes := req.GetRequestedScopes()
	if len(requestedScopes) == 0 {
		requestedScopes = reg.Scopes
	}
	cleanScopes := normalizeScopeList(requestedScopes)
	if len(cleanScopes) == 0 {
		return nil, status.Error(codes.InvalidArgument, "at least one OAuth scope is required")
	}

	requiresReconsent := false
	connectionID := strings.TrimSpace(req.GetConnectionId())
	displayName := strings.TrimSpace(req.GetDisplayName())
	accountLabel := strings.TrimSpace(req.GetAccountLabel())
	endpoint := strings.TrimSpace(req.GetEndpoint())

	if connectionID != "" {
		existing, err := s.repo.GetConnection(ctx, connectionID)
		if err != nil {
			return nil, connectionError(err, "read target connection failed")
		}
		if existing.Status != repository.ConnectionStatusConnected {
			return nil, status.Error(codes.FailedPrecondition, "cannot rotate or re-consent a revoked connection")
		}
		if existing.Provider != reg.Provider {
			return nil, status.Error(codes.InvalidArgument, "OAuth client registration provider does not match the connection")
		}
		if lc, lcErr := s.repo.GetConnectorLifecycle(ctx, connectionID); lcErr == nil {
			requiresReconsent = scopesWiden(lc.ScopeSnapshot, cleanScopes)
		}
		if displayName == "" {
			displayName = existing.DisplayName
		}
		if accountLabel == "" {
			accountLabel = existing.AccountLabel
		}
		if endpoint == "" {
			endpoint = existing.Endpoint
		}
	} else {
		if displayName == "" {
			return nil, status.Error(codes.InvalidArgument, "display_name is required for a new OAuth connection")
		}
		if entry.storageKey == "microsoft_365" && accountLabel == "" {
			return nil, status.Error(codes.InvalidArgument, "account_label (Microsoft 365 account UPN/email) is required for explicit account identity")
		}
		if entry.storageKey == "caldav" {
			canonical, _, _, epErr := repository.CanonicalCalDAVEndpoint(endpoint)
			if epErr != nil {
				return nil, status.Error(codes.InvalidArgument, "endpoint must be a valid CalDAV HTTPS URL or host")
			}
			endpoint = canonical
		} else {
			endpoint = ""
		}
	}

	verifier, challenge, err := GeneratePKCE()
	if err != nil {
		return nil, status.Error(codes.Internal, "generate PKCE challenge failed")
	}
	state, err := randomURLToken(oauthRandomTokenBytes)
	if err != nil {
		return nil, status.Error(codes.Internal, "generate OAuth state failed")
	}
	nonce, err := randomURLToken(oauthRandomTokenBytes)
	if err != nil {
		return nil, status.Error(codes.Internal, "generate OAuth nonce failed")
	}
	authSessionID := ids.New("oauthsess")
	sealedVerifier, err := s.sealer.Seal([]byte(verifier), []byte(authSessionID+":pkce"))
	zeroBytes([]byte(verifier))
	if err != nil {
		return nil, status.Error(codes.Internal, "seal PKCE verifier failed")
	}

	expiresAt := s.currentTime().Add(oauthAuthSessionTTL)
	if err := s.repo.CreateOAuthAuthSession(ctx, repository.OAuthAuthSession{
		SessionID:              authSessionID,
		RegistrationID:         reg.RegistrationID,
		Provider:               reg.Provider,
		ConnectionID:           connectionID,
		StateHash:              oauthSHA256Hex(state),
		NonceHash:              oauthSHA256Hex(nonce),
		PKCEVerifierCiphertext: sealedVerifier,
		RedirectURI:            reg.RedirectURI,
		RequestedScopes:        cleanScopes,
		DisplayName:            displayName,
		AccountLabel:           accountLabel,
		Endpoint:               endpoint,
		ConsentAcknowledged:    true,
		ExpiresAt:              repository.FormatTimestamp(expiresAt),
	}); err != nil {
		return nil, status.Error(codes.Internal, "create OAuth authorization session failed")
	}

	authURL, err := buildOAuthAuthorizeURL(reg, state, nonce, challenge, cleanScopes)
	if err != nil {
		return nil, status.Error(codes.Internal, "build OAuth authorization URL failed")
	}

	s.recordOAuthAudit(ctx, "integration.oauth.auth_started", authSessionID, map[string]any{
		"registrationId":    reg.RegistrationID,
		"provider":          reg.Provider,
		"requiresReconsent": requiresReconsent,
	})
	return &turingv1.BeginOAuthAuthorizationResponse{
		AuthSessionId:       authSessionID,
		AuthorizationUrl:    authURL,
		State:               state,
		Nonce:               nonce,
		FrozenScopes:        cleanScopes,
		RequiresReconsent:   requiresReconsent,
		ProviderRevokeLimit: reg.ProviderRevokeLimit,
		ExpiresAt:           timestamppb.New(expiresAt),
	}, nil
}

func (s *Server) CompleteOAuthAuthorization(ctx context.Context, req *turingv1.CompleteOAuthAuthorizationRequest) (*turingv1.CompleteOAuthAuthorizationResponse, error) {
	if req == nil || strings.TrimSpace(req.GetAuthSessionId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "auth_session_id is required")
	}
	code := strings.TrimSpace(req.GetCode())
	state := strings.TrimSpace(req.GetState())
	nonce := strings.TrimSpace(req.GetNonce())
	if code == "" || len(code) > maxOAuthCodeBytes || strings.IndexFunc(code, isForbiddenInCredential) >= 0 {
		return nil, status.Error(codes.InvalidArgument, "authorization code is required and must be valid")
	}
	if state == "" || len(state) > maxOAuthStateNonceBytes {
		return nil, status.Error(codes.PermissionDenied, "OAuth state is required")
	}
	if nonce == "" || len(nonce) > maxOAuthStateNonceBytes {
		return nil, status.Error(codes.PermissionDenied, "OAuth nonce is required")
	}
	if s.sealer == nil {
		return nil, status.Error(codes.FailedPrecondition, unconfiguredReason)
	}

	sess, err := s.repo.ConsumeOAuthAuthSession(ctx, req.GetAuthSessionId(), oauthSHA256Hex(state), oauthSHA256Hex(nonce), s.currentTime())
	if err != nil {
		return nil, oauthClientError(err, "verify OAuth authorization session failed")
	}
	reg, err := s.repo.GetSealedOAuthClientSecret(ctx, sess.RegistrationID)
	if err != nil {
		return nil, oauthClientError(err, "read OAuth client registration failed")
	}
	entry, known := providerByStorageKey(reg.Provider)
	if !known || !entry.supported {
		return nil, status.Error(codes.FailedPrecondition, "provider is not supported")
	}

	verifier, err := s.sealer.Open(sess.PKCEVerifierCiphertext, []byte(sess.SessionID+":pkce"))
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, "PKCE verifier could not be unsealed")
	}
	defer zeroBytes(verifier)

	var clientSecret []byte
	if len(reg.Ciphertext) > 0 {
		clientSecret, err = s.sealer.Open(reg.Ciphertext, []byte(reg.RegistrationID+":client_secret"))
		if err != nil {
			return nil, status.Error(codes.FailedPrecondition, "OAuth client secret is unreadable; re-register the OAuth client")
		}
		defer zeroBytes(clientSecret)
	}

	tokenResp, exchangeErr := s.exchangeOAuthCode(ctx, reg, code, string(verifier), string(clientSecret), sess.RedirectURI)
	if exchangeErr != nil {
		return nil, status.Error(codes.Unavailable, exchangeErr.Error())
	}
	defer zeroSecrets([][]byte{[]byte(tokenResp.AccessToken), []byte(tokenResp.RefreshToken)})

	grantedScopeSnapshot := sess.RequestedScopes
	if strings.TrimSpace(tokenResp.Scope) != "" {
		rawParts := strings.FieldsFunc(tokenResp.Scope, func(r rune) bool {
			return r == ',' || unicode.IsSpace(r)
		})
		if parsedScopes := normalizeScopeList(rawParts); len(parsedScopes) > 0 {
			grantedScopeSnapshot = parsedScopes
		}
	}

	var expiresAt int64
	if tokenResp.ExpiresIn > 0 {
		expiresAt = s.currentTime().Unix() + tokenResp.ExpiresIn
	}
	storedTokenURL := reg.TokenURL
	if reg.Provider == "google_workspace" && storedTokenURL != googleOAuthTokenURL {
		// Runtime resolves custom test token URLs via reg.TokenURL/s.googleTokenURL,
		// keeping the sealed credential compatible with ParseGoogleCredential.
		storedTokenURL = ""
	}
	var entraTenant string
	if reg.Provider == "microsoft_365" {
		if _, extractedTenant, tErr := ValidateEntraOAuthEndpoint(reg.TokenURL, "token", s.allowCustomOAuthEndpoints); tErr == nil {
			entraTenant = extractedTenant
		}
	}
	storedCred := OAuthStoredCredential{
		RegistrationID: reg.RegistrationID,
		ClientID:       reg.ClientID,
		AccessToken:    strings.TrimSpace(tokenResp.AccessToken),
		RefreshToken:   strings.TrimSpace(tokenResp.RefreshToken),
		ExpiresAt:      expiresAt,
		TokenURL:       storedTokenURL,
		TenantID:       entraTenant,
		Scopes:         grantedScopeSnapshot,
	}
	credJSON, err := json.Marshal(storedCred)
	if err != nil {
		return nil, status.Error(codes.Internal, "encode OAuth credential failed")
	}
	defer zeroBytes(credJSON)

	// Validate the final credential with the provider's own parser before
	// sealing so authorization can never persist an unusable connection.
	switch reg.Provider {
	case "google_workspace":
		if _, err := ParseGoogleCredential(string(credJSON)); err != nil {
			return nil, status.Error(codes.FailedPrecondition, "OAuth token response is incompatible with Google provider: "+err.Error())
		}
	case "caldav":
		if _, err := parseCalDAVCredentialWithOpts(string(credJSON), sess.AccountLabel, s.allowCustomOAuthEndpoints); err != nil {
			return nil, status.Error(codes.FailedPrecondition, "OAuth token response is incompatible with CalDAV provider: "+err.Error())
		}
	case "notion":
		if _, err := parseNotionCredentialWithOpts(string(credJSON), s.allowCustomOAuthEndpoints); err != nil {
			return nil, status.Error(codes.FailedPrecondition, "OAuth token response is incompatible with Notion provider: "+err.Error())
		}
	case "microsoft_365":
		if _, err := parseM365CredentialWithOpts(string(credJSON), s.allowCustomOAuthEndpoints); err != nil {
			return nil, status.Error(codes.FailedPrecondition, "OAuth token response is incompatible with Microsoft 365 provider: "+err.Error())
		}
	case "slack":
		if _, err := parseSlackAccountCredentialWithOpts(string(credJSON), s.allowCustomOAuthEndpoints); err != nil {
			return nil, status.Error(codes.FailedPrecondition, "OAuth token response is incompatible with Slack account provider: "+err.Error())
		}
	}

	// Recheck that the OAuth client registration was not revoked or deleted
	// while the code exchange was in flight.
	if _, err := s.repo.GetSealedOAuthClientSecret(ctx, sess.RegistrationID); err != nil {
		return nil, oauthClientError(err, "OAuth client registration was revoked during authorization")
	}

	hintSource := storedCred.RefreshToken
	if hintSource == "" {
		hintSource = storedCred.AccessToken
	}
	hint := redact(hintSource)
	grantedDescriptions := append([]string(nil), entry.grants...)
	if entraTenant != "" {
		grantedDescriptions = append(grantedDescriptions, "Entra tenant: "+entraTenant)
	}
	grantedDescriptions = append(grantedDescriptions, "Frozen OAuth scopes: "+strings.Join(grantedScopeSnapshot, ", "))

	var conn repository.Connection
	rotated := false
	if sess.ConnectionID != "" {
		rotated = true
		sealed, sealErr := s.sealer.Seal(credJSON, []byte(sess.ConnectionID))
		if sealErr != nil {
			return nil, status.Error(codes.Internal, "could not store the rotated OAuth credential")
		}
		conn, err = s.repo.ReplaceConnectionCredential(ctx, sess.ConnectionID, sealed, hint, grantedDescriptions, grantedScopeSnapshot, reg.RegistrationID)
		if err != nil {
			return nil, connectionError(err, "rotate OAuth connection failed")
		}
		s.record(ctx, "integration.credential.rotated", conn)
	} else {
		connectionID := ids.New("conn")
		sealed, sealErr := s.sealer.Seal(credJSON, []byte(connectionID))
		if sealErr != nil {
			return nil, status.Error(codes.Internal, "could not store the OAuth credential")
		}
		conn, err = s.repo.CreateConnection(ctx, repository.NewConnection{
			ConnectionID:         connectionID,
			Provider:             reg.Provider,
			DisplayName:          sess.DisplayName,
			AccountLabel:         sess.AccountLabel,
			Endpoint:             sess.Endpoint,
			CredentialCiphertext: sealed,
			CredentialHint:       hint,
			GrantedScopes:        grantedDescriptions,
		})
		if err != nil {
			return nil, connectionError(err, "save OAuth connection failed")
		}
		if _, lcErr := s.repo.UpsertConnectorLifecycle(ctx, repository.UpsertConnectorLifecycleInput{
			ConnectionID:        conn.ConnectionID,
			Provider:            reg.Provider,
			OAuthRegistrationID: reg.RegistrationID,
			ScopeSnapshot:       grantedScopeSnapshot,
			ProviderRevokeLimit: providerRevokeLimit(reg.Provider),
		}); lcErr != nil {
			_ = s.repo.DeleteConnection(ctx, conn.ConnectionID)
			return nil, status.Error(codes.Internal, "initialize OAuth connector lifecycle failed")
		}
		s.record(ctx, "integration.oauth.authorized", conn)
	}

	s.notifyRegistryChanged()
	lc, _ := s.repo.GetConnectorLifecycle(ctx, conn.ConnectionID)
	return &turingv1.CompleteOAuthAuthorizationResponse{
		Connection:          s.toProtoWithLifecycle(conn, &lc),
		Rotated:             rotated,
		ProviderRevokeLimit: providerRevokeLimit(reg.Provider),
	}, nil
}

func (s *Server) RotateConnectionCredential(ctx context.Context, req *turingv1.RotateConnectionCredentialRequest) (*turingv1.RotateConnectionCredentialResponse, error) {
	if req == nil || strings.TrimSpace(req.GetConnectionId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "connection_id is required")
	}
	if s.sealer == nil {
		return nil, status.Error(codes.FailedPrecondition, unconfiguredReason)
	}
	conn, err := s.repo.GetConnection(ctx, req.GetConnectionId())
	if err != nil {
		return nil, connectionError(err, "read connection failed")
	}
	if conn.Status != repository.ConnectionStatusConnected {
		return nil, status.Error(codes.FailedPrecondition, "cannot rotate a revoked connection")
	}
	entry, known := providerByStorageKey(conn.Provider)
	if !known || !entry.supported {
		return nil, status.Error(codes.FailedPrecondition, "provider is not supported")
	}
	lc, err := s.repo.GetConnectorLifecycle(ctx, conn.ConnectionID)
	if err != nil {
		return nil, status.Error(codes.Internal, "read connector lifecycle failed")
	}

	widenedScopes := normalizeScopeList(req.GetWidenedScopes())
	if len(widenedScopes) > 0 && scopesWiden(lc.ScopeSnapshot, widenedScopes) {
		if lc.OAuthRegistrationID != "" {
			return nil, status.Error(codes.FailedPrecondition, "widening OAuth scopes requires fresh consent via BeginOAuthAuthorization")
		}
		if !req.GetConsentAcknowledged() {
			return nil, status.Error(codes.PermissionDenied, "widening connection scopes requires explicit fresh consent")
		}
	}

	rawCred := strings.TrimSpace(req.GetCredential())
	var newPlaintext []byte
	var newHint string
	var newGrantedScopes []string
	var newScopeSnapshot []string

	if rawCred != "" {
		if len(rawCred) > maxCredentialBytes || strings.IndexFunc(rawCred, isForbiddenInCredential) >= 0 {
			return nil, status.Error(codes.InvalidArgument, "credential is invalid or too long")
		}
		switch conn.Provider {
		case "google_workspace":
			if _, err := ParseGoogleCredential(rawCred); err != nil {
				return nil, status.Error(codes.InvalidArgument, err.Error())
			}
		case "caldav":
			if _, err := parseCalDAVCredential(rawCred, conn.AccountLabel); err != nil {
				return nil, status.Error(codes.InvalidArgument, err.Error())
			}
		case "notion":
			if _, err := parseNotionCredential(rawCred); err != nil {
				return nil, status.Error(codes.InvalidArgument, err.Error())
			}
		case "microsoft_365":
			if _, err := parseM365CredentialWithOpts(rawCred, s.allowCustomOAuthEndpoints); err != nil {
				return nil, status.Error(codes.InvalidArgument, err.Error())
			}
		case "slack":
			if _, err := parseSlackAccountCredentialWithOpts(rawCred, s.allowCustomOAuthEndpoints); err != nil {
				return nil, status.Error(codes.InvalidArgument, err.Error())
			}
		}
		newPlaintext = []byte(rawCred)
		newHint = redact(rawCred)
		if len(widenedScopes) > 0 {
			newScopeSnapshot = widenedScopes
			newGrantedScopes = append([]string(nil), entry.grants...)
			if tenantLine := existingEntraTenantGrant(conn.GrantedScopes); tenantLine != "" {
				newGrantedScopes = append(newGrantedScopes, tenantLine)
			}
			newGrantedScopes = append(newGrantedScopes, "Frozen scopes: "+strings.Join(widenedScopes, ", "))
		}
	} else {
		// Refresh-token rotation for OAuth-backed connections.
		sealed, err := s.repo.GetSealedIntegrationCredential(ctx, conn.ConnectionID, conn.Provider)
		if err != nil {
			return nil, connectionError(err, "read connection credential failed")
		}
		currentBytes, err := s.sealer.Open(sealed.Ciphertext, []byte(conn.ConnectionID))
		if err != nil {
			return nil, status.Error(codes.FailedPrecondition, "stored credential is unreadable; reconnect the account")
		}
		defer zeroBytes(currentBytes)

		var oauthCred OAuthStoredCredential
		if err := json.Unmarshal(currentBytes, &oauthCred); err != nil || strings.TrimSpace(oauthCred.RefreshToken) == "" || strings.TrimSpace(oauthCred.ClientID) == "" {
			return nil, status.Error(codes.FailedPrecondition, "connection does not hold a refreshable OAuth token; supply a replacement credential")
		}
		if oauthCred.RegistrationID == "" && lc.OAuthRegistrationID != "" {
			oauthCred.RegistrationID = lc.OAuthRegistrationID
		}
		tokenURL := strings.TrimSpace(oauthCred.TokenURL)
		if tokenURL == "" && conn.Provider == "google_workspace" {
			tokenURL = googleOAuthTokenURL
		}
		if tokenURL == "" && conn.Provider == "notion" {
			tokenURL = notionOAuthTokenURL
		}
		if tokenURL == "" && conn.Provider == "microsoft_365" {
			tenant := oauthCred.TenantID
			if tenant == "" {
				tenant = m365DefaultTenant
			}
			tokenURL = "https://" + m365OAuthHost + "/" + tenant + "/oauth2/v2.0/token"
		}
		if tokenURL == "" && conn.Provider == "slack" {
			tokenURL = slackOAuthTokenURL
		}
		if s.googleTokenURL != "" && conn.Provider == "google_workspace" {
			tokenURL = s.googleTokenURL
		}
		if s.m365TokenURL != "" && conn.Provider == "microsoft_365" {
			tokenURL = s.m365TokenURL
		}
		if s.slackTokenURL != "" && conn.Provider == "slack" {
			tokenURL = s.slackTokenURL
		}
		refreshed, err := s.refreshOAuthToken(ctx, conn.Provider, tokenURL, oauthCred)
		if err != nil {
			return nil, status.Error(codes.Unavailable, err.Error())
		}
		if strings.TrimSpace(refreshed.RefreshToken) != "" {
			oauthCred.RefreshToken = strings.TrimSpace(refreshed.RefreshToken)
		}
		if strings.TrimSpace(refreshed.AccessToken) != "" {
			oauthCred.AccessToken = strings.TrimSpace(refreshed.AccessToken)
		}
		if refreshed.ExpiresIn > 0 {
			oauthCred.ExpiresAt = s.currentTime().Unix() + refreshed.ExpiresIn
		}
		if len(widenedScopes) > 0 {
			// Narrowing scopes during rotation is always permitted and takes
			// effect immediately on the frozen scope snapshot while preserving
			// explicit Entra tenant identity when present.
			oauthCred.Scopes = widenedScopes
			newScopeSnapshot = widenedScopes
			newGrantedScopes = append([]string(nil), entry.grants...)
			if conn.Provider == "microsoft_365" {
				if oauthCred.TenantID != "" {
					newGrantedScopes = append(newGrantedScopes, "Entra tenant: "+oauthCred.TenantID)
				} else if tenantLine := existingEntraTenantGrant(conn.GrantedScopes); tenantLine != "" {
					newGrantedScopes = append(newGrantedScopes, tenantLine)
				}
			}
			newGrantedScopes = append(newGrantedScopes, "Frozen OAuth scopes: "+strings.Join(widenedScopes, ", "))
		}
		encoded, err := json.Marshal(oauthCred)
		if err != nil {
			return nil, status.Error(codes.Internal, "encode rotated OAuth credential failed")
		}
		defer zeroBytes(encoded)
		newPlaintext = encoded
		newHint = redact(oauthCred.RefreshToken)
	}

	sealed, err := s.sealer.Seal(newPlaintext, []byte(conn.ConnectionID))
	zeroBytes(newPlaintext)
	if err != nil {
		return nil, status.Error(codes.Internal, "could not store the rotated credential")
	}
	updated, err := s.repo.ReplaceConnectionCredential(ctx, conn.ConnectionID, sealed, newHint, newGrantedScopes, newScopeSnapshot, lc.OAuthRegistrationID)
	if err != nil {
		return nil, connectionError(err, "rotate connection credential failed")
	}
	s.record(ctx, "integration.credential.rotated", updated)
	s.notifyRegistryChanged()
	updatedLC, _ := s.repo.GetConnectorLifecycle(ctx, updated.ConnectionID)
	return &turingv1.RotateConnectionCredentialResponse{
		Connection:          s.toProtoWithLifecycle(updated, &updatedLC),
		ProviderRevokeLimit: providerRevokeLimit(updated.Provider),
	}, nil
}

func (s *Server) exchangeOAuthCode(
	ctx context.Context,
	reg repository.SealedOAuthClientSecret,
	code string,
	verifier string,
	clientSecret string,
	redirectURI string,
) (oauthTokenExchangeResponse, error) {
	secrets := [][]byte{[]byte(code), []byte(verifier), []byte(clientSecret)}
	client := s.githubClient()

	var req *http.Request
	var err error
	if reg.Provider == "notion" {
		payload, _ := json.Marshal(map[string]string{
			"grant_type":    "authorization_code",
			"code":          code,
			"redirect_uri":  redirectURI,
			"code_verifier": verifier,
		})
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, reg.TokenURL, bytes.NewReader(payload))
		if err != nil {
			return oauthTokenExchangeResponse{}, errors.New("build Notion OAuth token request failed")
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		basic := base64.StdEncoding.EncodeToString([]byte(reg.ClientID + ":" + clientSecret))
		secrets = append(secrets, []byte(basic))
		req.Header.Set("Authorization", "Basic "+basic)
	} else {
		form := url.Values{}
		form.Set("grant_type", "authorization_code")
		form.Set("code", code)
		form.Set("redirect_uri", redirectURI)
		form.Set("code_verifier", verifier)
		form.Set("client_id", reg.ClientID)
		if clientSecret != "" {
			form.Set("client_secret", clientSecret)
		}
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, reg.TokenURL, strings.NewReader(form.Encode()))
		if err != nil {
			return oauthTokenExchangeResponse{}, errors.New("build OAuth token exchange request failed")
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")
	}

	resp, err := client.Do(req)
	if err != nil {
		return oauthTokenExchangeResponse{}, fmt.Errorf("OAuth token exchange failed: %s", redactErrorSecrets(backendegress.RedactRedirectError(err).Error(), secrets))
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return oauthTokenExchangeResponse{}, fmt.Errorf("OAuth token exchange failed with HTTP status %d", resp.StatusCode)
	}
	decoded, err := boundedjson.DecodeValue[oauthTokenExchangeResponse](resp.Body, maxOAuthTokenRespBytes)
	if err != nil {
		return oauthTokenExchangeResponse{}, errors.New("OAuth token exchange returned an invalid response")
	}
	if reg.Provider == "slack" {
		if decoded.OK != nil && !*decoded.OK {
			return oauthTokenExchangeResponse{}, errors.New("slack OAuth token exchange was rejected by Slack")
		}
		if strings.TrimSpace(decoded.AccessToken) == "" && decoded.AuthedUser != nil {
			decoded.AccessToken = decoded.AuthedUser.AccessToken
			if strings.TrimSpace(decoded.RefreshToken) == "" {
				decoded.RefreshToken = decoded.AuthedUser.RefreshToken
			}
			if decoded.ExpiresIn == 0 {
				decoded.ExpiresIn = decoded.AuthedUser.ExpiresIn
			}
			if strings.TrimSpace(decoded.Scope) == "" {
				decoded.Scope = decoded.AuthedUser.Scope
			}
		}
	}
	if strings.TrimSpace(decoded.AccessToken) == "" && strings.TrimSpace(decoded.RefreshToken) == "" {
		return oauthTokenExchangeResponse{}, errors.New("OAuth token exchange returned an invalid response")
	}
	return decoded, nil
}

func (s *Server) refreshOAuthToken(ctx context.Context, provider string, tokenURL string, cred OAuthStoredCredential) (oauthTokenExchangeResponse, error) {
	secrets := [][]byte{[]byte(cred.ClientSecret), []byte(cred.RefreshToken), []byte(cred.AccessToken)}
	defer zeroSecrets(secrets)

	clientSecret := cred.ClientSecret
	effectiveTokenURL := strings.TrimSpace(tokenURL)
	if cred.RegistrationID != "" {
		reg, regSecret, err := s.resolveActiveOAuthClientSecret(ctx, cred.RegistrationID)
		if err != nil {
			return oauthTokenExchangeResponse{}, err
		}
		if len(regSecret) > 0 {
			secrets = append(secrets, regSecret)
			clientSecret = string(regSecret)
		}
		if effectiveTokenURL == "" {
			effectiveTokenURL = reg.TokenURL
		}
	}
	var validatedURL string
	var err error
	if provider == "microsoft_365" {
		validatedURL, _, err = ValidateEntraOAuthEndpoint(effectiveTokenURL, "token", s.allowCustomOAuthEndpoints)
	} else {
		_, pinnedToken, _, pinned := defaultOAuthEndpoints(provider)
		requiredCanonical := ""
		if pinned {
			requiredCanonical = pinnedToken
		}
		validatedURL, err = s.validateOAuthEndpointURL(effectiveTokenURL, false, requiredCanonical)
	}
	if err != nil {
		return oauthTokenExchangeResponse{}, errors.New("OAuth token endpoint is invalid: " + err.Error())
	}

	var req *http.Request
	if provider == "notion" {
		payload, _ := json.Marshal(map[string]string{
			"grant_type":    "refresh_token",
			"refresh_token": cred.RefreshToken,
		})
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, validatedURL, bytes.NewReader(payload))
		if err != nil {
			return oauthTokenExchangeResponse{}, errors.New("build Notion OAuth refresh request failed")
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		basic := base64.StdEncoding.EncodeToString([]byte(cred.ClientID + ":" + clientSecret))
		secrets = append(secrets, []byte(basic))
		req.Header.Set("Authorization", "Basic "+basic)
	} else {
		form := url.Values{}
		form.Set("grant_type", "refresh_token")
		form.Set("client_id", cred.ClientID)
		if clientSecret != "" {
			form.Set("client_secret", clientSecret)
		}
		form.Set("refresh_token", cred.RefreshToken)
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, validatedURL, strings.NewReader(form.Encode()))
		if err != nil {
			return oauthTokenExchangeResponse{}, errors.New("build OAuth refresh request failed")
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")
	}

	resp, err := s.githubClient().Do(req)
	if err != nil {
		return oauthTokenExchangeResponse{}, fmt.Errorf("OAuth token refresh failed: %s", redactErrorSecrets(backendegress.RedactRedirectError(err).Error(), secrets))
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return oauthTokenExchangeResponse{}, fmt.Errorf("OAuth token refresh failed with HTTP status %d", resp.StatusCode)
	}
	decoded, err := boundedjson.DecodeValue[oauthTokenExchangeResponse](resp.Body, maxOAuthTokenRespBytes)
	if err != nil {
		return oauthTokenExchangeResponse{}, errors.New("OAuth token refresh returned an invalid response")
	}
	if provider == "slack" {
		if decoded.OK != nil && !*decoded.OK {
			return oauthTokenExchangeResponse{}, errors.New("slack OAuth token refresh was rejected by Slack")
		}
		if strings.TrimSpace(decoded.AccessToken) == "" && decoded.AuthedUser != nil {
			decoded.AccessToken = decoded.AuthedUser.AccessToken
			if strings.TrimSpace(decoded.RefreshToken) == "" {
				decoded.RefreshToken = decoded.AuthedUser.RefreshToken
			}
			if decoded.ExpiresIn == 0 {
				decoded.ExpiresIn = decoded.AuthedUser.ExpiresIn
			}
		}
	}
	if strings.TrimSpace(decoded.AccessToken) == "" {
		return oauthTokenExchangeResponse{}, errors.New("OAuth token refresh returned an invalid response")
	}
	return decoded, nil
}

// resolveStoredOAuthAccessToken extracts a live OAuth access token or refreshes
// an expired one under a per-connection lock, persisting rotated single-use
// refresh tokens and updated access tokens atomically via CAS so Slack and
// Microsoft 365 connections with token rotation survive past their first refresh.
func (s *Server) resolveStoredOAuthAccessToken(
	ctx context.Context,
	provider string,
	connectionID string,
	defaultTokenURL string,
	cfg *OAuthStoredCredential,
	rawCredential []byte,
	expectedCiphertext *[]byte,
) (accessToken []byte, secrets [][]byte, err error) {
	secrets = [][]byte{append([]byte(nil), rawCredential...)}
	addCredSecrets := func(c *OAuthStoredCredential) {
		if c.ClientSecret != "" {
			secrets = append(secrets, []byte(c.ClientSecret))
		}
		if c.RefreshToken != "" {
			secrets = append(secrets, []byte(c.RefreshToken))
		}
		if c.AccessToken != "" {
			secrets = append(secrets, []byte(c.AccessToken))
		}
	}
	addCredSecrets(cfg)

	nowUnix := s.currentTime().Unix()
	if cfg.AccessToken != "" && (cfg.RefreshToken == "" || (cfg.ExpiresAt > 0 && cfg.ExpiresAt > nowUnix+60)) {
		return []byte(cfg.AccessToken), secrets, nil
	}

	unlock := s.lockConnectionRefresh(connectionID)
	defer unlock()

	// Re-check stored ciphertext under the per-connection lock: if a concurrent
	// call already refreshed and rotated this connection's token, adopt the
	// freshly persisted token instead of re-spending a single-use refresh token.
	activeCfg := *cfg
	if s.repo != nil && s.sealer != nil && expectedCiphertext != nil && len(*expectedCiphertext) > 0 {
		if latest, lErr := s.repo.GetSealedIntegrationCredential(ctx, connectionID, provider); lErr == nil && !bytes.Equal(latest.Ciphertext, *expectedCiphertext) {
			if latestPlain, oErr := s.sealer.Open(latest.Ciphertext, []byte(connectionID)); oErr == nil {
				defer zeroBytes(latestPlain)
				var latestCfg OAuthStoredCredential
				if json.Unmarshal(latestPlain, &latestCfg) == nil && latestCfg.ClientID == cfg.ClientID {
					addCredSecrets(&latestCfg)
					if latestCfg.AccessToken != "" && latestCfg.ExpiresAt > s.currentTime().Unix()+60 {
						*expectedCiphertext = latest.Ciphertext
						return []byte(latestCfg.AccessToken), secrets, nil
					}
					activeCfg = latestCfg
					*expectedCiphertext = latest.Ciphertext
				}
			}
		}
	}

	tokenURL := strings.TrimSpace(activeCfg.TokenURL)
	if tokenURL == "" {
		tokenURL = defaultTokenURL
	}
	if provider == "microsoft_365" && s.m365TokenURL != "" {
		tokenURL = s.m365TokenURL
	}
	if provider == "slack" && s.slackTokenURL != "" {
		tokenURL = s.slackTokenURL
	}
	refreshed, refErr := s.refreshOAuthToken(ctx, provider, tokenURL, activeCfg)
	if refErr != nil {
		zeroSecrets(secrets)
		return nil, nil, refErr
	}
	newAccess := strings.TrimSpace(refreshed.AccessToken)
	tok := []byte(newAccess)
	secrets = append(secrets, tok)
	if newRefresh := strings.TrimSpace(refreshed.RefreshToken); newRefresh != "" {
		secrets = append(secrets, []byte(newRefresh))
		activeCfg.RefreshToken = newRefresh
	}
	activeCfg.AccessToken = newAccess
	if refreshed.ExpiresIn > 0 {
		activeCfg.ExpiresAt = s.currentTime().Unix() + refreshed.ExpiresIn
	}

	// Persist refreshed/rotated OAuth tokens via CAS so single-use refresh
	// tokens (such as Slack token rotation) are never lost.
	if s.repo != nil && s.sealer != nil && expectedCiphertext != nil && len(*expectedCiphertext) > 0 {
		encoded, encErr := json.Marshal(activeCfg)
		if encErr != nil {
			zeroSecrets(secrets)
			return nil, nil, errors.New("encode rotated OAuth credential failed")
		}
		defer zeroBytes(encoded)
		newSealed, sealErr := s.sealer.Seal(encoded, []byte(connectionID))
		if sealErr != nil {
			zeroSecrets(secrets)
			return nil, nil, errors.New("seal rotated OAuth credential failed")
		}
		hintSource := activeCfg.RefreshToken
		if hintSource == "" {
			hintSource = activeCfg.AccessToken
		}
		persisted, casErr := s.repo.PersistRotatedConnectionCredential(
			ctx, connectionID, provider, *expectedCiphertext, newSealed, redact(hintSource),
		)
		if casErr != nil {
			zeroSecrets(secrets)
			return nil, nil, errors.New("persist rotated OAuth credential failed")
		}
		if !persisted {
			zeroSecrets(secrets)
			return nil, nil, errors.New("integration connection changed or was revoked during token refresh")
		}
		*expectedCiphertext = newSealed
	}
	return tok, secrets, nil
}

func existingEntraTenantGrant(grantedScopes []string) string {
	for _, g := range grantedScopes {
		if strings.HasPrefix(g, "Entra tenant: ") {
			return g
		}
	}
	return ""
}

func buildOAuthAuthorizeURL(reg repository.OAuthClientRegistration, state, nonce, challenge string, scopes []string) (string, error) {
	parsed, err := url.Parse(reg.AuthURL)
	if err != nil {
		return "", err
	}
	q := parsed.Query()
	q.Set("response_type", "code")
	q.Set("client_id", reg.ClientID)
	q.Set("redirect_uri", reg.RedirectURI)
	q.Set("state", state)
	q.Set("nonce", nonce)
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	if len(scopes) > 0 {
		if reg.Provider == "slack" {
			// Slack OAuth v2 PKCE desktop redirects only permit user_scope
			// (and tools such as search:read require user tokens).
			q.Set("user_scope", strings.Join(scopes, ","))
		} else {
			q.Set("scope", strings.Join(scopes, " "))
		}
	}
	switch reg.Provider {
	case "google_workspace":
		q.Set("access_type", "offline")
		q.Set("prompt", "consent")
	case "notion":
		q.Set("owner", "user")
	}
	parsed.RawQuery = q.Encode()
	return parsed.String(), nil
}

func (s *Server) oauthClientToProto(reg repository.OAuthClientRegistration) *turingv1.OAuthClientRegistration {
	kind := turingv1.IntegrationProvider_INTEGRATION_PROVIDER_UNSPECIFIED
	if entry, known := providerByStorageKey(reg.Provider); known {
		kind = entry.kind
	}
	st := turingv1.OAuthClientStatus_OAUTH_CLIENT_STATUS_UNSPECIFIED
	switch reg.Status {
	case repository.OAuthClientStatusActive:
		st = turingv1.OAuthClientStatus_OAUTH_CLIENT_STATUS_ACTIVE
	case repository.OAuthClientStatusRevoked:
		st = turingv1.OAuthClientStatus_OAUTH_CLIENT_STATUS_REVOKED
	}
	limit := reg.ProviderRevokeLimit
	if limit == "" {
		limit = providerRevokeLimit(reg.Provider)
	}
	return &turingv1.OAuthClientRegistration{
		RegistrationId:       reg.RegistrationID,
		Provider:             kind,
		DisplayName:          reg.DisplayName,
		ClientId:             reg.ClientID,
		HasClientSecret:      reg.HasClientSecret,
		ClientSecretHint:     reg.ClientSecretHint,
		AuthUrl:              reg.AuthURL,
		TokenUrl:             reg.TokenURL,
		RevokeUrl:            reg.RevokeURL,
		RedirectUri:          reg.RedirectURI,
		Scopes:               append([]string(nil), reg.Scopes...),
		Status:               st,
		CredentialUnreadable: len(reg.ClientSecretHeader) > 0 && (s.sealer == nil || !s.sealer.SealedWithThisKey(reg.ClientSecretHeader)),
		CreatedAt:            parseTimestamp(reg.CreatedAt),
		UpdatedAt:            parseTimestamp(reg.UpdatedAt),
		RevokedAt:            parseTimestamp(reg.RevokedAt),
		ProviderRevokeLimit:  limit,
	}
}

func oauthClientError(err error, fallback string) error {
	switch {
	case errors.Is(err, repository.ErrOAuthClientNotFound), errors.Is(err, repository.ErrOAuthAuthSessionNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, repository.ErrOAuthClientNameTaken):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, repository.ErrOAuthClientAlreadyRevoked),
		errors.Is(err, repository.ErrOAuthAuthSessionExpired),
		errors.Is(err, repository.ErrOAuthAuthSessionConsumed):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, repository.ErrOAuthAuthStateMismatch):
		return status.Error(codes.PermissionDenied, "OAuth state or nonce verification failed")
	case errors.Is(err, repository.ErrOAuthClientInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, fallback)
	}
}

func (s *Server) recordOAuthAudit(ctx context.Context, action, target string, payload map[string]any) {
	if s.audit == nil {
		return
	}
	if err := s.audit.Record(ctx, "", "client", "", action, target, payload); err != nil {
		log.Printf("record %s for %s: %v", action, target, err)
	}
}

func normalizeScopeList(scopes []string) []string {
	clean := make([]string, 0, len(scopes))
	for _, sc := range scopes {
		if trimmed := strings.TrimSpace(sc); trimmed != "" {
			clean = append(clean, trimmed)
		}
	}
	slices.Sort(clean)
	return slices.Compact(clean)
}

func scopesWiden(existing, requested []string) bool {
	if len(requested) == 0 {
		return false
	}
	have := make(map[string]struct{}, len(existing))
	for _, s := range existing {
		have[strings.TrimSpace(s)] = struct{}{}
	}
	for _, want := range requested {
		if _, ok := have[strings.TrimSpace(want)]; !ok {
			return true
		}
	}
	return false
}

func randomURLToken(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func oauthSHA256Hex(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func zeroBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
