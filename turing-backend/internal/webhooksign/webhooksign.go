package webhooksign

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

const (
	// SecretPrefix is the Standard Webhooks signing secret prefix required by
	// OpenAI MCP Events and Grok Standard Webhooks targets.
	SecretPrefix = "whsec_"
	// MinSecretBytes and MaxSecretBytes bound the decoded HMAC key size per the
	// OpenAI MCP Events / Standard Webhooks specification (24–64 bytes).
	MinSecretBytes = 24
	MaxSecretBytes = 64
	// MaxEventPayloadBytes is the hard 256 KiB payload ceiling per OpenAI's
	// MCP Events specification.
	MaxEventPayloadBytes = 256 * 1024
)

var (
	ErrInvalidSecret     = errors.New("webhook signing secret must use whsec_<base64> encoding 24 to 64 bytes")
	ErrInvalidWebhookURL = errors.New("webhook URL must be an absolute public HTTPS URL without credentials or a fragment")
)

// ParseSecret validates and decodes a Standard Webhooks signing secret
// ("whsec_<base64>") whose decoded key length is between 24 and 64 bytes.
func ParseSecret(raw string) ([]byte, error) {
	if !strings.HasPrefix(raw, SecretPrefix) {
		return nil, ErrInvalidSecret
	}
	encoded := strings.TrimPrefix(raw, SecretPrefix)
	if encoded == "" || strings.IndexFunc(encoded, unicode.IsSpace) >= 0 {
		return nil, ErrInvalidSecret
	}
	key, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || len(key) < MinSecretBytes || len(key) > MaxSecretBytes {
		ZeroBytes(key)
		return nil, ErrInvalidSecret
	}
	return key, nil
}

// Sign computes one Standard Webhooks v1 HMAC-SHA256 signature header value:
// "v1,<base64(HMAC-SHA256(key, id + '.' + timestamp + '.' + body))>".
func Sign(key []byte, webhookID string, timestampUnix int64, body []byte) string {
	timestamp := strconv.FormatInt(timestampUnix, 10)
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(webhookID))
	mac.Write([]byte{'.'})
	mac.Write([]byte(timestamp))
	mac.Write([]byte{'.'})
	mac.Write(body)
	return "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// SignMultiple formats space-separated v1 signatures for key rotation windows.
func SignMultiple(keys [][]byte, webhookID string, timestampUnix int64, body []byte) string {
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		if len(key) == 0 {
			continue
		}
		parts = append(parts, Sign(key, webhookID, timestampUnix, body))
	}
	return strings.Join(parts, " ")
}

// Verify checks whether signatureHeader contains a valid Standard Webhooks v1
// signature for (webhookID, timestampUnix, body) under key using constant-time
// MAC comparison.
func Verify(key []byte, webhookID string, timestampUnix int64, body []byte, signatureHeader string) bool {
	if len(key) == 0 || webhookID == "" || strings.TrimSpace(signatureHeader) == "" {
		return false
	}
	timestamp := strconv.FormatInt(timestampUnix, 10)
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(webhookID))
	mac.Write([]byte{'.'})
	mac.Write([]byte(timestamp))
	mac.Write([]byte{'.'})
	mac.Write(body)
	expected := mac.Sum(nil)

	for _, token := range strings.Fields(signatureHeader) {
		if !strings.HasPrefix(token, "v1,") {
			continue
		}
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(token, "v1,"))
		if err != nil {
			continue
		}
		if hmac.Equal(decoded, expected) {
			return true
		}
	}
	return false
}

// ParsedWebhookURL holds canonicalized HTTPS webhook destination components.
type ParsedWebhookURL struct {
	Canonical       string
	Host            string
	RedactedDisplay string
}

// ParseWebhookURL validates that raw is an absolute HTTPS URL without userinfo,
// fragment, control characters, or a non-public IP literal. When allowQuery is
// false (registered outbound webhook targets), query strings are also refused
// and Canonical/Host match egress.ParseKeyedEndpoint identically.
func ParseWebhookURL(raw string, allowQuery bool) (ParsedWebhookURL, error) {
	if raw == "" || raw != strings.TrimSpace(raw) {
		return ParsedWebhookURL{}, ErrInvalidWebhookURL
	}
	for _, r := range raw {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return ParsedWebhookURL{}, ErrInvalidWebhookURL
		}
	}
	if strings.Contains(raw, "#") {
		return ParsedWebhookURL{}, ErrInvalidWebhookURL
	}
	if !allowQuery {
		endpoint, err := backendegress.ParseKeyedEndpoint(raw)
		if err != nil || endpoint.Class != backendegress.EndpointHTTPS {
			return ParsedWebhookURL{}, ErrInvalidWebhookURL
		}
		parsed, err := url.Parse(endpoint.Canonical)
		if err != nil || !hostnameAllowedPublic(parsed.Hostname()) {
			return ParsedWebhookURL{}, ErrInvalidWebhookURL
		}
		return ParsedWebhookURL{
			Canonical:       endpoint.Canonical,
			Host:            endpoint.Host,
			RedactedDisplay: endpoint.Canonical,
		}, nil
	}

	parsed, err := url.Parse(raw)
	if err != nil || parsed.Opaque != "" || !parsed.IsAbs() || parsed.Hostname() == "" ||
		parsed.User != nil || parsed.Fragment != "" {
		return ParsedWebhookURL{}, ErrInvalidWebhookURL
	}
	if !strings.EqualFold(parsed.Scheme, "https") {
		return ParsedWebhookURL{}, ErrInvalidWebhookURL
	}
	hostname := strings.ToLower(parsed.Hostname())
	if !hostnameAllowedPublic(hostname) {
		return ParsedWebhookURL{}, ErrInvalidWebhookURL
	}
	hostForURL := hostname
	if addr, parseErr := netip.ParseAddr(hostname); parseErr == nil {
		addr = addr.Unmap()
		hostname = addr.String()
		hostForURL = hostname
		if addr.Is6() {
			hostForURL = "[" + hostname + "]"
		}
	} else if strings.Contains(hostname, ":") {
		return ParsedWebhookURL{}, ErrInvalidWebhookURL
	}
	port := parsed.Port()
	if port != "" {
		number, parseErr := strconv.Atoi(port)
		if parseErr != nil || number <= 0 || number > 65535 {
			return ParsedWebhookURL{}, ErrInvalidWebhookURL
		}
		if number != 443 {
			hostForURL += ":" + strconv.Itoa(number)
		}
	}
	redactedPath := parsed.Path
	redactedRawPath := parsed.RawPath
	if redactedPath == "/" {
		redactedPath = ""
		redactedRawPath = ""
	}
	redactedURL := &url.URL{
		Scheme:  "https",
		Host:    hostForURL,
		Path:    redactedPath,
		RawPath: redactedRawPath,
	}
	redacted := redactedURL.String()
	if redacted == "https:" {
		return ParsedWebhookURL{}, ErrInvalidWebhookURL
	}
	canonicalURL := &url.URL{
		Scheme:     "https",
		Host:       hostForURL,
		Path:       redactedPath,
		RawPath:    redactedRawPath,
		RawQuery:   parsed.RawQuery,
		ForceQuery: parsed.ForceQuery,
	}
	canonical := canonicalURL.String()
	return ParsedWebhookURL{
		Canonical:       canonical,
		Host:            hostForURL,
		RedactedDisplay: redacted,
	}, nil
}

func hostnameAllowedPublic(hostname string) bool {
	lower := strings.ToLower(strings.TrimSpace(hostname))
	if lower == "" || lower == "localhost" || strings.HasSuffix(lower, ".localhost") {
		return false
	}
	if addr, err := netip.ParseAddr(lower); err == nil {
		return backendegress.IsPublicIP(net.IP(addr.Unmap().AsSlice()))
	}
	return true
}

// NewSafeHTTPClient builds an outbound webhook HTTP client that disables
// proxies, resolves and verifies every DNS answer is a public IP immediately
// before dialing that exact IP (preventing DNS rebinding while preserving TLS
// hostname verification), and refuses all HTTP redirects.
func NewSafeHTTPClient(lookup backendegress.LookupIP, timeout time.Duration) *http.Client {
	if lookup == nil {
		lookup = net.DefaultResolver.LookupIPAddr
	}
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	dialer := &net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		Proxy:                 nil,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          16,
		MaxIdleConnsPerHost:   4,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: timeout,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			resolved, err := backendegress.ResolvePublicAddress(ctx, address, lookup)
			if err != nil {
				return nil, err
			}
			return dialer.DialContext(ctx, network, resolved)
		},
	}
	return backendegress.NoRedirectClient(&http.Client{
		Transport: transport,
		Timeout:   timeout,
	})
}

// ZeroBytes overwrites sensitive byte slices in place.
func ZeroBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// RedactSecretBytes scrubs every occurrence of secret (and, for whsec_ secrets,
// its base64 body) in raw in place using length-preserving newlines.
func RedactSecretBytes(raw, secret []byte) {
	if len(raw) == 0 || len(secret) == 0 {
		return
	}
	scrubSlice(raw, secret)
	if bytes.HasPrefix(secret, []byte(SecretPrefix)) {
		if suffix := secret[len(SecretPrefix):]; len(suffix) > 0 {
			scrubSlice(raw, suffix)
		}
	}
}

func scrubSlice(raw, needle []byte) {
	if len(needle) == 0 {
		return
	}
	replacement := bytes.Repeat([]byte{'\n'}, len(needle))
	for offset := 0; offset < len(raw); {
		idx := bytes.Index(raw[offset:], needle)
		if idx < 0 {
			return
		}
		idx += offset
		copy(raw[idx:idx+len(needle)], replacement)
		offset = idx + len(needle)
	}
}

// RedactError removes any occurrence of secret (and its whsec_ suffix) from err
// after normalizing redirect errors.
func RedactError(err error, secret string) error {
	if err == nil {
		return nil
	}
	err = backendegress.RedactRedirectError(err)
	if secret == "" {
		return err
	}
	msg := err.Error()
	changed := false
	if strings.Contains(msg, secret) {
		msg = strings.ReplaceAll(msg, secret, "[REDACTED]")
		changed = true
	}
	if strings.HasPrefix(secret, SecretPrefix) {
		suffix := strings.TrimPrefix(secret, SecretPrefix)
		if suffix != "" && strings.Contains(msg, suffix) {
			msg = strings.ReplaceAll(msg, suffix, "[REDACTED]")
			changed = true
		}
	}
	if !changed {
		return err
	}
	return errors.New(msg)
}
