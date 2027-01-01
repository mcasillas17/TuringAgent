package blindrelay

import (
	"context"
	"crypto"
	"crypto/hmac"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

const (
	defaultTeamsOpenIDConfigURL = "https://login.botframework.com/v1/.well-known/openidconfiguration"
	maxTeamsJWTBytes            = 16 * 1024
	maxTeamsJWKSResponseBytes   = 256 * 1024
	defaultTeamsJWTClockSkew    = 5 * time.Minute
	defaultTeamsJWKSCacheTTL    = 12 * time.Hour
	minTeamsJWKSRefreshInterval = 30 * time.Second
	maxWhatsAppChallengeBytes   = 256
)

var (
	ErrWhatsAppSignatureMissing = errors.New("whatsapp X-Hub-Signature-256 header or app secret missing")
	ErrWhatsAppSignatureInvalid = errors.New("whatsapp X-Hub-Signature-256 verification failed")
	ErrWhatsAppChallengeInvalid = errors.New("whatsapp webhook verification challenge failed")

	ErrTeamsJWTMissing    = errors.New("teams authorization bearer token missing")
	ErrTeamsJWTInvalid    = errors.New("teams authorization JWT verification failed")
	ErrTeamsJWTExpired    = errors.New("teams authorization JWT is expired or not yet valid")
	ErrTeamsJWTAudience   = errors.New("teams authorization JWT audience does not match bot app id")
	ErrTeamsJWTIssuer     = errors.New("teams authorization JWT issuer is not trusted")
	ErrTeamsServiceURLBad = errors.New("teams serviceUrl is not an allowed Microsoft Bot Framework HTTPS endpoint")
)

// DefaultTeamsTrustedIssuers is the closed set of official Microsoft Bot
// Framework / Entra v1/v2 issuers permitted for inbound Teams activities.
var DefaultTeamsTrustedIssuers = []string{
	"https://api.botframework.com",
	"https://sts.windows.net/d6d49420-f39b-4df7-a1dc-d59a935871db/",
	"https://login.microsoftonline.com/d6d49420-f39b-4df7-a1dc-d59a935871db/v2.0",
	"https://sts.windows.net/f8cdef31-a31e-4b4a-93e4-5f571e91255a/",
	"https://login.microsoftonline.com/f8cdef31-a31e-4b4a-93e4-5f571e91255a/v2.0",
}

// VerifyWhatsAppSignature verifies Meta WhatsApp Cloud API's
// `X-Hub-Signature-256` header (`sha256=<hex(HMAC-SHA256(appSecret, body))>`)
// in constant time. Never includes appSecret or the expected digest in errors.
func VerifyWhatsAppSignature(appSecret, signatureHeader string, body []byte) error {
	if appSecret == "" || strings.TrimSpace(signatureHeader) == "" {
		return ErrWhatsAppSignatureMissing
	}
	sig := strings.TrimSpace(signatureHeader)
	if !strings.HasPrefix(sig, "sha256=") {
		return ErrWhatsAppSignatureInvalid
	}
	gotHex := strings.TrimPrefix(sig, "sha256=")
	if len(gotHex) != sha256.Size*2 {
		return ErrWhatsAppSignatureInvalid
	}
	gotBytes, err := hex.DecodeString(gotHex)
	if err != nil || len(gotBytes) != sha256.Size {
		return ErrWhatsAppSignatureInvalid
	}
	mac := hmac.New(sha256.New, []byte(appSecret))
	_, _ = mac.Write(body)
	want := mac.Sum(nil)
	if !hmac.Equal(gotBytes, want) {
		return ErrWhatsAppSignatureInvalid
	}
	return nil
}

// SignWhatsAppPayload computes Meta's `X-Hub-Signature-256` header value.
func SignWhatsAppPayload(appSecret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(appSecret))
	_, _ = mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// VerifyWhatsAppChallenge validates Meta's GET subscription handshake
// (`hub.mode=subscribe`, constant-time `hub.verify_token`, safe ASCII
// `hub.challenge`) without echoing HTML/control characters.
func VerifyWhatsAppChallenge(expectedVerifyToken, mode, providedToken, challenge string) (string, error) {
	if expectedVerifyToken == "" || strings.TrimSpace(mode) != "subscribe" {
		return "", ErrWhatsAppChallengeInvalid
	}
	if subtle.ConstantTimeCompare([]byte(providedToken), []byte(expectedVerifyToken)) != 1 {
		return "", ErrWhatsAppChallengeInvalid
	}
	if challenge == "" || len(challenge) > maxWhatsAppChallengeBytes {
		return "", ErrWhatsAppChallengeInvalid
	}
	for i := range len(challenge) {
		c := challenge[i]
		ok := (c >= '0' && c <= '9') ||
			(c >= 'a' && c <= 'z') ||
			(c >= 'A' && c <= 'Z') ||
			c == '-' || c == '_' || c == '.'
		if !ok {
			return "", ErrWhatsAppChallengeInvalid
		}
	}
	return challenge, nil
}

// ValidateTeamsServiceURL enforces strict HTTPS-only pinning against the closed
// allowlist of verified Microsoft Bot Framework connector hosts (CHN-TEAMS-001).
// Returns the canonical normalized base URL (no trailing slash, no query/fragment).
func ValidateTeamsServiceURL(rawURL string) (string, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" || len(trimmed) > 512 || hasControlChars(trimmed) {
		return "", ErrTeamsServiceURLBad
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", ErrTeamsServiceURLBad
	}
	if !strings.EqualFold(parsed.Scheme, "https") {
		return "", ErrTeamsServiceURLBad
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Opaque != "" {
		return "", ErrTeamsServiceURLBad
	}
	if parsed.Port() != "" && parsed.Port() != "443" {
		return "", ErrTeamsServiceURLBad
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	if !isAllowedTeamsServiceHost(host) {
		return "", ErrTeamsServiceURLBad
	}
	if strings.Contains(parsed.Path, "..") || strings.Contains(parsed.Path, "\\") {
		return "", ErrTeamsServiceURLBad
	}
	cleanPath := strings.TrimRight(parsed.Path, "/")
	return "https://" + host + cleanPath, nil
}

func isAllowedTeamsServiceHost(host string) bool {
	if host == "" || net.ParseIP(host) != nil {
		return false
	}
	if host == "smba.trafficmanager.net" || host == "api.botframework.com" {
		return true
	}
	for _, suffix := range []string{".botframework.com", ".botframework.azure.us", ".botframework.azure.cn"} {
		if strings.HasSuffix(host, suffix) {
			prefix := strings.TrimSuffix(host, suffix)
			if isValidSubdomainPrefix(prefix) {
				return true
			}
		}
	}
	return false
}

func isValidSubdomainPrefix(prefix string) bool {
	if prefix == "" || strings.HasPrefix(prefix, ".") || strings.HasSuffix(prefix, ".") {
		return false
	}
	for _, label := range strings.Split(prefix, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := range len(label) {
			c := label[i]
			ok := (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-'
			if !ok {
				return false
			}
		}
	}
	return true
}

// TeamsJWTClaims holds validated claims extracted from a Bot Framework Bearer JWT.
type TeamsJWTClaims struct {
	Issuer     string
	Audience   string
	ServiceURL string
	ExpiresAt  time.Time
	NotBefore  *time.Time
	KeyID      string
}

// TeamsJWTVerifier validates inbound Microsoft Teams Bot Framework Bearer JWTs.
type TeamsJWTVerifier interface {
	Verify(ctx context.Context, authHeader, expectedAppID, activityServiceURL string) (TeamsJWTClaims, error)
}

// TeamsSigningKey pairs an RSA public key with the Bot Framework channel
// endorsements advertised in Microsoft's JWKS document.
type TeamsSigningKey struct {
	PublicKey    *rsa.PublicKey
	Endorsements []string
}

// HasEndorsement reports whether the signing key is endorsed for channelID
// (e.g. "msteams").
func (k TeamsSigningKey) HasEndorsement(channelID string) bool {
	for _, e := range k.Endorsements {
		if e == channelID {
			return true
		}
	}
	return false
}

// TeamsJWKSSource supplies RSA public keys and endorsements by `kid` for RS256
// Bot Framework JWTs.
type TeamsJWKSSource interface {
	KeyByID(ctx context.Context, kid string, forceRefresh bool) (TeamsSigningKey, error)
}

// StaticTeamsJWKSSource resolves RSA public keys from a fixed in-memory map
// (useful for air-gapped fixtures and deterministic unit tests). Entries in
// Keys default to the "msteams" endorsement unless explicitly provided in
// Endorsements.
type StaticTeamsJWKSSource struct {
	Keys         map[string]*rsa.PublicKey
	Endorsements map[string][]string
}

func (s *StaticTeamsJWKSSource) KeyByID(_ context.Context, kid string, _ bool) (TeamsSigningKey, error) {
	if s == nil {
		return TeamsSigningKey{}, ErrTeamsJWTInvalid
	}
	pub, ok := s.Keys[kid]
	if !ok || pub == nil {
		return TeamsSigningKey{}, ErrTeamsJWTInvalid
	}
	var endorsements []string
	if s.Endorsements != nil {
		endorsements = s.Endorsements[kid]
	} else {
		endorsements = []string{"msteams"}
	}
	return TeamsSigningKey{PublicKey: pub, Endorsements: endorsements}, nil
}

// BotFrameworkJWKSSource fetches Microsoft Bot Framework signing keys from its
// HTTPS OpenID discovery document + JWKS endpoint using an SSRF-pinned,
// redirect-refusing HTTP client, single-flight coalescing, and cooldown-bounded
// cache refreshes so unauthenticated requests with random `kid`s cannot trigger
// outbound fetch storms.
type BotFrameworkJWKSSource struct {
	openIDURL  string
	httpClient *http.Client
	cacheTTL   time.Duration
	now        func() time.Time

	mu            sync.Mutex
	keys          map[string]TeamsSigningKey
	fetchedAt     time.Time
	lastRefreshAt time.Time
	refreshInProg chan struct{}
}

type BotFrameworkJWKSOptions struct {
	OpenIDConfigURL string
	HTTPClient      *http.Client
	LookupIP        backendegress.LookupIP
	CacheTTL        time.Duration
	Now             func() time.Time
}

func NewBotFrameworkJWKSSource(opts BotFrameworkJWKSOptions) (*BotFrameworkJWKSSource, error) {
	openIDURL := strings.TrimSpace(opts.OpenIDConfigURL)
	if openIDURL == "" {
		openIDURL = defaultTeamsOpenIDConfigURL
	}
	parsed, err := url.Parse(openIDURL)
	if err != nil || parsed.Host == "" {
		return nil, fmt.Errorf("invalid Teams OpenID config URL")
	}
	httpClient := opts.HTTPClient
	if httpClient == nil {
		if !strings.EqualFold(parsed.Scheme, "https") {
			return nil, fmt.Errorf("teams OpenID config URL must use https://")
		}
		lookupIP := opts.LookupIP
		if lookupIP == nil {
			lookupIP = net.DefaultResolver.LookupIPAddr
		}
		dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
		transport := &http.Transport{
			Proxy:                 nil,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          4,
			IdleConnTimeout:       30 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 10 * time.Second,
			TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				resolved, err := backendegress.ResolvePublicAddress(ctx, addr, lookupIP)
				if err != nil {
					return nil, err
				}
				return dialer.DialContext(ctx, network, resolved)
			},
		}
		httpClient = backendegress.NoRedirectClient(&http.Client{
			Transport: transport,
			Timeout:   15 * time.Second,
		})
	} else {
		httpClient = backendegress.NoRedirectClient(httpClient)
	}
	ttl := opts.CacheTTL
	if ttl <= 0 {
		ttl = defaultTeamsJWKSCacheTTL
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	return &BotFrameworkJWKSSource{
		openIDURL:  openIDURL,
		httpClient: httpClient,
		cacheTTL:   ttl,
		now:        nowFn,
		keys:       make(map[string]TeamsSigningKey),
	}, nil
}

func (s *BotFrameworkJWKSSource) KeyByID(ctx context.Context, kid string, forceRefresh bool) (TeamsSigningKey, error) {
	if kid == "" {
		return TeamsSigningKey{}, ErrTeamsJWTInvalid
	}
	for {
		now := s.now().UTC()
		s.mu.Lock()
		if !forceRefresh && len(s.keys) > 0 && now.Sub(s.fetchedAt) < s.cacheTTL {
			if key, ok := s.keys[kid]; ok && key.PublicKey != nil {
				s.mu.Unlock()
				return key, nil
			}
		}
		// Enforce the refresh cooldown on EVERY cache miss and failed fetch,
		// not only forceRefresh, so unauthenticated requests with random `kid`
		// values cannot trigger outbound JWKS fetch storms.
		if !s.lastRefreshAt.IsZero() && now.Sub(s.lastRefreshAt) < minTeamsJWKSRefreshInterval {
			key, ok := s.keys[kid]
			s.mu.Unlock()
			if ok && key.PublicKey != nil {
				return key, nil
			}
			return TeamsSigningKey{}, ErrTeamsJWTInvalid
		}
		// Single-flight: if another goroutine is already refreshing JWKS, wait
		// for it rather than issuing duplicate outbound requests.
		if waitCh := s.refreshInProg; waitCh != nil {
			s.mu.Unlock()
			select {
			case <-ctx.Done():
				return TeamsSigningKey{}, ErrTeamsJWTInvalid
			case <-waitCh:
				// Re-check cache populated by the completed refresh without
				// forcing another fetch.
				forceRefresh = false
				continue
			}
		}
		// Claim the single-flight refresh slot and stamp lastRefreshAt now so
		// even a failed fetch respects the 30-second cooldown.
		doneCh := make(chan struct{})
		s.refreshInProg = doneCh
		s.lastRefreshAt = now
		s.mu.Unlock()

		keys, err := s.fetchKeys(ctx)
		finishNow := s.now().UTC()

		s.mu.Lock()
		if err == nil {
			s.keys = keys
			s.fetchedAt = finishNow
		}
		s.lastRefreshAt = finishNow
		s.refreshInProg = nil
		close(doneCh)
		key, ok := s.keys[kid]
		s.mu.Unlock()

		if err != nil {
			return TeamsSigningKey{}, err
		}
		if !ok || key.PublicKey == nil {
			return TeamsSigningKey{}, ErrTeamsJWTInvalid
		}
		return key, nil
	}
}

func (s *BotFrameworkJWKSSource) fetchKeys(ctx context.Context) (map[string]TeamsSigningKey, error) {
	var discovery struct {
		JWKSURI string `json:"jwks_uri"`
	}
	if err := s.fetchJSON(ctx, s.openIDURL, &discovery); err != nil {
		return nil, fmt.Errorf("%w: openid discovery failed", ErrTeamsJWTInvalid)
	}
	jwksURI := strings.TrimSpace(discovery.JWKSURI)
	if jwksURI == "" {
		return nil, fmt.Errorf("%w: missing jwks_uri", ErrTeamsJWTInvalid)
	}
	parsedJWKS, err := url.Parse(jwksURI)
	if err != nil || parsedJWKS.Host == "" {
		return nil, fmt.Errorf("%w: invalid jwks_uri", ErrTeamsJWTInvalid)
	}
	// Require HTTPS for JWKS unless the discovery endpoint itself was a test http URL.
	if strings.HasPrefix(strings.ToLower(s.openIDURL), "https://") && !strings.EqualFold(parsedJWKS.Scheme, "https") {
		return nil, fmt.Errorf("%w: non-HTTPS jwks_uri refused", ErrTeamsJWTInvalid)
	}

	var doc struct {
		Keys []struct {
			Kty          string   `json:"kty"`
			Kid          string   `json:"kid"`
			N            string   `json:"n"`
			E            string   `json:"e"`
			Endorsements []string `json:"endorsements"`
		} `json:"keys"`
	}
	if err := s.fetchJSON(ctx, jwksURI, &doc); err != nil {
		return nil, fmt.Errorf("%w: jwks fetch failed", ErrTeamsJWTInvalid)
	}
	out := make(map[string]TeamsSigningKey, len(doc.Keys))
	for _, k := range doc.Keys {
		if k.Kty != "RSA" || k.Kid == "" || k.N == "" || k.E == "" {
			continue
		}
		pub, err := parseRSAPublicKeyJWK(k.N, k.E)
		if err != nil {
			continue
		}
		out[k.Kid] = TeamsSigningKey{
			PublicKey:    pub,
			Endorsements: append([]string(nil), k.Endorsements...),
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: no usable RSA keys in JWKS", ErrTeamsJWTInvalid)
	}
	return out, nil
}

func (s *BotFrameworkJWKSSource) fetchJSON(ctx context.Context, target string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("unexpected HTTP status %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxTeamsJWKSResponseBytes+1))
	if err != nil || len(raw) > maxTeamsJWKSResponseBytes {
		return fmt.Errorf("JWKS response unreadable or too large")
	}
	return json.Unmarshal(raw, out)
}

func parseRSAPublicKeyJWK(nB64, eB64 string) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(nB64)
	if err != nil || len(nBytes) < 256 { // Require >= 2048-bit RSA modulus.
		return nil, errors.New("invalid RSA modulus")
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(eB64)
	if err != nil || len(eBytes) == 0 || len(eBytes) > 8 {
		return nil, errors.New("invalid RSA exponent")
	}
	eVal := new(big.Int).SetBytes(eBytes)
	if !eVal.IsInt64() || eVal.Int64() < 3 || eVal.Int64() > int64(1<<31-1) {
		return nil, errors.New("RSA exponent out of range")
	}
	return &rsa.PublicKey{
		N: new(big.Int).SetBytes(nBytes),
		E: int(eVal.Int64()),
	}, nil
}

// RS256TeamsJWTVerifier verifies Microsoft Bot Framework RS256 Bearer JWTs.
type RS256TeamsJWTVerifier struct {
	keys                  TeamsJWKSSource
	allowedIssuers        map[string]struct{}
	clockSkew             time.Duration
	allowUncheckedService bool // test-only escape hatch; false by default
	now                   func() time.Time
}

type RS256TeamsJWTVerifierOptions struct {
	Keys                         TeamsJWKSSource
	AllowedIssuers               []string
	ClockSkew                    time.Duration
	AllowUncheckedServiceURLTest bool // test-only
	Now                          func() time.Time
}

func NewRS256TeamsJWTVerifier(opts RS256TeamsJWTVerifierOptions) (*RS256TeamsJWTVerifier, error) {
	if opts.Keys == nil {
		return nil, errors.New("teams JWKS key source is required")
	}
	issuers := opts.AllowedIssuers
	if len(issuers) == 0 {
		issuers = DefaultTeamsTrustedIssuers
	}
	allowed := make(map[string]struct{}, len(issuers))
	for _, iss := range issuers {
		trimmed := strings.TrimSpace(iss)
		if trimmed != "" {
			allowed[trimmed] = struct{}{}
		}
	}
	skew := opts.ClockSkew
	if skew <= 0 {
		skew = defaultTeamsJWTClockSkew
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	return &RS256TeamsJWTVerifier{
		keys:                  opts.Keys,
		allowedIssuers:        allowed,
		clockSkew:             skew,
		allowUncheckedService: opts.AllowUncheckedServiceURLTest,
		now:                   nowFn,
	}, nil
}

func (v *RS256TeamsJWTVerifier) Verify(ctx context.Context, authHeader, expectedAppID, activityServiceURL string) (TeamsJWTClaims, error) {
	authHeader = strings.TrimSpace(authHeader)
	if authHeader == "" {
		return TeamsJWTClaims{}, ErrTeamsJWTMissing
	}
	scheme, token, ok := strings.Cut(authHeader, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return TeamsJWTClaims{}, ErrTeamsJWTMissing
	}
	token = strings.TrimSpace(token)
	if token == "" || len(token) > maxTeamsJWTBytes {
		return TeamsJWTClaims{}, ErrTeamsJWTInvalid
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return TeamsJWTClaims{}, ErrTeamsJWTInvalid
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return TeamsJWTClaims{}, ErrTeamsJWTInvalid
	}
	var hdr struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(headerBytes, &hdr); err != nil {
		return TeamsJWTClaims{}, ErrTeamsJWTInvalid
	}
	// Strict algorithm allowlist: refuse "none", "HS256", etc.
	if hdr.Alg != "RS256" || strings.TrimSpace(hdr.Kid) == "" {
		return TeamsJWTClaims{}, ErrTeamsJWTInvalid
	}

	sigBytes, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(sigBytes) == 0 {
		return TeamsJWTClaims{}, ErrTeamsJWTInvalid
	}
	signingInput := parts[0] + "." + parts[1]
	digest := sha256.Sum256([]byte(signingInput))

	signingKey, err := v.keys.KeyByID(ctx, hdr.Kid, false)
	if err != nil || signingKey.PublicKey == nil || rsa.VerifyPKCS1v15(signingKey.PublicKey, crypto.SHA256, digest[:], sigBytes) != nil {
		// Only force-refresh if we had a cached key whose signature failed
		// (same kid rotated); an unknown kid already triggered a cooldown-
		// bounded refresh inside KeyByID(..., false).
		if err == nil && signingKey.PublicKey != nil {
			signingKey, err = v.keys.KeyByID(ctx, hdr.Kid, true)
		}
		if err != nil || signingKey.PublicKey == nil || rsa.VerifyPKCS1v15(signingKey.PublicKey, crypto.SHA256, digest[:], sigBytes) != nil {
			return TeamsJWTClaims{}, ErrTeamsJWTInvalid
		}
	}
	// Microsoft Bot Framework JWKS endorsements authenticate channelId;
	// require the signing key to carry the "msteams" endorsement.
	if !signingKey.HasEndorsement("msteams") {
		return TeamsJWTClaims{}, ErrTeamsJWTInvalid
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return TeamsJWTClaims{}, ErrTeamsJWTInvalid
	}
	var rawClaims struct {
		Iss        string          `json:"iss"`
		Aud        json.RawMessage `json:"aud"`
		Exp        *int64          `json:"exp"`
		Nbf        *int64          `json:"nbf"`
		ServiceURL string          `json:"serviceurl"`
	}
	if err := json.Unmarshal(payloadBytes, &rawClaims); err != nil {
		return TeamsJWTClaims{}, ErrTeamsJWTInvalid
	}

	if _, ok := v.allowedIssuers[strings.TrimSpace(rawClaims.Iss)]; !ok {
		return TeamsJWTClaims{}, ErrTeamsJWTIssuer
	}

	expectedAppID = strings.TrimSpace(expectedAppID)
	if expectedAppID == "" {
		return TeamsJWTClaims{}, ErrTeamsJWTAudience
	}
	matchedAud, err := matchJWTAudience(rawClaims.Aud, expectedAppID)
	if err != nil || matchedAud == "" {
		return TeamsJWTClaims{}, ErrTeamsJWTAudience
	}

	if rawClaims.Exp == nil || *rawClaims.Exp <= 0 {
		return TeamsJWTClaims{}, ErrTeamsJWTExpired
	}
	now := v.now().UTC()
	expTime := time.Unix(*rawClaims.Exp, 0).UTC()
	if now.After(expTime.Add(v.clockSkew)) {
		return TeamsJWTClaims{}, ErrTeamsJWTExpired
	}
	var nbfPtr *time.Time
	if rawClaims.Nbf != nil {
		nbfTime := time.Unix(*rawClaims.Nbf, 0).UTC()
		if now.Add(v.clockSkew).Before(nbfTime) {
			return TeamsJWTClaims{}, ErrTeamsJWTExpired
		}
		nbfPtr = &nbfTime
	}

	// Microsoft Bot Framework requires the JWT's serviceurl claim to be
	// present and match the activity's serviceUrl.
	claimServiceURL := strings.TrimSpace(rawClaims.ServiceURL)
	if claimServiceURL == "" {
		return TeamsJWTClaims{}, ErrTeamsServiceURLBad
	}
	if !v.allowUncheckedService {
		normClaim, err := ValidateTeamsServiceURL(claimServiceURL)
		if err != nil {
			return TeamsJWTClaims{}, ErrTeamsServiceURLBad
		}
		claimServiceURL = normClaim
		if strings.TrimSpace(activityServiceURL) != "" {
			normAct, err := ValidateTeamsServiceURL(activityServiceURL)
			if err != nil || !strings.EqualFold(normClaim, normAct) {
				return TeamsJWTClaims{}, ErrTeamsServiceURLBad
			}
		}
	} else if strings.TrimSpace(activityServiceURL) != "" {
		normClaim := strings.TrimRight(claimServiceURL, "/")
		normAct := strings.TrimRight(strings.TrimSpace(activityServiceURL), "/")
		if !strings.EqualFold(normClaim, normAct) {
			return TeamsJWTClaims{}, ErrTeamsServiceURLBad
		}
		claimServiceURL = normClaim
	}

	return TeamsJWTClaims{
		Issuer:     rawClaims.Iss,
		Audience:   matchedAud,
		ServiceURL: claimServiceURL,
		ExpiresAt:  expTime,
		NotBefore:  nbfPtr,
		KeyID:      hdr.Kid,
	}, nil
}

func matchJWTAudience(raw json.RawMessage, expected string) (string, error) {
	if len(raw) == 0 {
		return "", ErrTeamsJWTAudience
	}
	var single string
	if err := json.Unmarshal(raw, &single); err == nil {
		if subtle.ConstantTimeCompare([]byte(strings.ToLower(strings.TrimSpace(single))), []byte(strings.ToLower(expected))) == 1 {
			return single, nil
		}
		return "", ErrTeamsJWTAudience
	}
	var multi []string
	if err := json.Unmarshal(raw, &multi); err == nil {
		for _, item := range multi {
			if subtle.ConstantTimeCompare([]byte(strings.ToLower(strings.TrimSpace(item))), []byte(strings.ToLower(expected))) == 1 {
				return item, nil
			}
		}
		return "", ErrTeamsJWTAudience
	}
	return "", ErrTeamsJWTAudience
}
