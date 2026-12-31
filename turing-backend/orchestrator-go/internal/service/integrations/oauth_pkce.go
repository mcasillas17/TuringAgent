package integrations

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/integrations/boundedjson"
)

const (
	googleOAuthAuthURL      = "https://accounts.google.com/o/oauth2/v2/auth"
	googleOAuthTokenURL     = "https://oauth2.googleapis.com/token"
	maxOAuthTokenRespBytes  = 64 * 1024
	pkceVerifierRandomBytes = 32
)

// GoogleOAuthClientConfig is a user-owned OAuth 2.0 client registration +
// refresh token (INT-002). Turing never operates a multi-tenant OAuth broker.
type GoogleOAuthClientConfig struct {
	ClientID     string   `json:"client_id"`
	ClientSecret string   `json:"client_secret"`
	RefreshToken string   `json:"refresh_token"`
	TokenURL     string   `json:"token_url,omitempty"`
	Scopes       []string `json:"scopes,omitempty"`
}

type parsedGoogleCredential struct {
	directBearer string
	oauth        *GoogleOAuthClientConfig
}

// ParseGoogleCredential validates a Google Workspace credential before sealing
// or dispatch. It accepts either:
//   - a single-line JSON object representing a user-owned OAuth client
//     registration (`client_id`, `client_secret`, `refresh_token`), or
//   - a raw OAuth bearer access token.
//
// Missing client registration fields fail before consent/storage (INT-002).
func ParseGoogleCredential(raw string) (parsedGoogleCredential, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return parsedGoogleCredential{}, errors.New("google OAuth credential is required")
	}
	if strings.HasPrefix(trimmed, "{") {
		dec := json.NewDecoder(strings.NewReader(trimmed))
		dec.DisallowUnknownFields()
		var cfg GoogleOAuthClientConfig
		if err := dec.Decode(&cfg); err != nil || dec.More() {
			return parsedGoogleCredential{}, errors.New("google OAuth client JSON is malformed")
		}
		cfg.ClientID = strings.TrimSpace(cfg.ClientID)
		cfg.ClientSecret = strings.TrimSpace(cfg.ClientSecret)
		cfg.RefreshToken = strings.TrimSpace(cfg.RefreshToken)
		cfg.TokenURL = strings.TrimSpace(cfg.TokenURL)
		if cfg.ClientID == "" || cfg.ClientSecret == "" || cfg.RefreshToken == "" {
			return parsedGoogleCredential{}, errors.New("user-owned Google OAuth JSON requires client_id, client_secret, and refresh_token")
		}
		if cfg.TokenURL != "" && cfg.TokenURL != googleOAuthTokenURL {
			return parsedGoogleCredential{}, errors.New("google OAuth token_url must be " + googleOAuthTokenURL)
		}
		return parsedGoogleCredential{oauth: &cfg}, nil
	}
	if strings.ContainsAny(trimmed, " \t") {
		return parsedGoogleCredential{}, errors.New("google OAuth bearer token must not contain whitespace")
	}
	return parsedGoogleCredential{directBearer: trimmed}, nil
}

// GeneratePKCE mints a high-entropy RFC 7636 PKCE verifier and S256 challenge.
func GeneratePKCE() (verifier string, challenge string, err error) {
	raw := make([]byte, pkceVerifierRandomBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", "", err
	}
	verifier = base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(sum[:])
	return verifier, challenge, nil
}

// BuildGoogleLoopbackAuthURL builds a user-owned PKCE S256 Google OAuth
// authorization URL bound to an explicit loopback redirect URI, state, and nonce
// (INT-002). Missing client registration fails before any consent URL is built.
func BuildGoogleLoopbackAuthURL(clientID, redirectURI, state, nonce, codeChallenge string, scopes []string) (string, error) {
	clientID = strings.TrimSpace(clientID)
	redirectURI = strings.TrimSpace(redirectURI)
	state = strings.TrimSpace(state)
	nonce = strings.TrimSpace(nonce)
	codeChallenge = strings.TrimSpace(codeChallenge)
	if clientID == "" {
		return "", errors.New("user-owned OAuth client_id is required")
	}
	if state == "" || nonce == "" || codeChallenge == "" {
		return "", errors.New("state, nonce, and PKCE code_challenge are required")
	}
	if len(scopes) == 0 {
		return "", errors.New("at least one explicit OAuth scope is required")
	}
	parsed, err := url.Parse(redirectURI)
	if err != nil || !parsed.IsAbs() || parsed.Scheme != "http" || parsed.Host == "" {
		return "", errors.New("redirect_uri must be a loopback http:// URI")
	}
	host := parsed.Hostname()
	if host != "localhost" {
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return "", errors.New("redirect_uri must target loopback (127.0.0.1, ::1, or localhost)")
		}
	}
	q := url.Values{}
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("response_type", "code")
	q.Set("scope", strings.Join(scopes, " "))
	q.Set("access_type", "offline")
	q.Set("prompt", "consent")
	q.Set("state", state)
	q.Set("nonce", nonce)
	q.Set("code_challenge", codeChallenge)
	q.Set("code_challenge_method", "S256")
	return googleOAuthAuthURL + "?" + q.Encode(), nil
}

type googleTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
	Scope       string `json:"scope"`
	Error       string `json:"error"`
}

// resolveGoogleAccessToken extracts or refreshes a short-lived Google OAuth
// access token and returns every secret slice that must be redacted and zeroed.
func (s *Server) resolveGoogleAccessToken(
	ctx context.Context,
	client *http.Client,
	rawCredential []byte,
) (accessToken []byte, secrets [][]byte, err error) {
	parsed, parseErr := ParseGoogleCredential(string(rawCredential))
	if parseErr != nil {
		return nil, nil, parseErr
	}
	if parsed.oauth == nil {
		tok := []byte(parsed.directBearer)
		return tok, [][]byte{tok}, nil
	}
	cfg := parsed.oauth
	tokenEndpoint := googleOAuthTokenURL
	if s.googleTokenURL != "" {
		tokenEndpoint = s.googleTokenURL
	}
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("client_id", cfg.ClientID)
	form.Set("client_secret", cfg.ClientSecret)
	form.Set("refresh_token", cfg.RefreshToken)

	req, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, tokenEndpoint, bytes.NewBufferString(form.Encode()))
	if reqErr != nil {
		return nil, nil, errors.New("build Google OAuth refresh request failed")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	secrets = [][]byte{
		append([]byte(nil), rawCredential...),
		[]byte(cfg.ClientSecret),
		[]byte(cfg.RefreshToken),
	}
	resp, doErr := client.Do(req)
	if doErr != nil {
		zeroSecrets(secrets)
		return nil, nil, fmt.Errorf("google OAuth token refresh failed: %s", redactErrorSecrets(backendegress.RedactRedirectError(doErr).Error(), secrets))
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		zeroSecrets(secrets)
		return nil, nil, fmt.Errorf("google OAuth token refresh failed with HTTP status %d", resp.StatusCode)
	}
	decoded, decErr := boundedjson.DecodeValue[googleTokenResponse](resp.Body, maxOAuthTokenRespBytes)
	if decErr != nil || strings.TrimSpace(decoded.AccessToken) == "" {
		zeroSecrets(secrets)
		return nil, nil, errors.New("google OAuth token refresh returned an invalid response")
	}
	tok := []byte(strings.TrimSpace(decoded.AccessToken))
	secrets = append(secrets, tok)
	return tok, secrets, nil
}

func zeroSecrets(secrets [][]byte) {
	for _, secret := range secrets {
		for i := range secret {
			secret[i] = 0
		}
	}
}

func redactErrorSecrets(message string, secrets [][]byte) string {
	out := message
	for _, secret := range secrets {
		if len(secret) == 0 {
			continue
		}
		out = strings.ReplaceAll(out, string(secret), "[redacted]")
	}
	return out
}
