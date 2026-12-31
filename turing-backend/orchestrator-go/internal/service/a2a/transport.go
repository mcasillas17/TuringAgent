package a2a

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

const (
	maxEndpointRunes   = 500
	maxAuthHeaderRunes = 64
	maxCredentialBytes = 4096
)

var forbiddenAuthHeaders = map[string]struct{}{
	"host":              {},
	"content-length":    {},
	"transfer-encoding": {},
	"connection":        {},
	"upgrade":           {},
	"a2a-version":       {},
	"content-type":      {},
	"accept":            {},
	"user-agent":        {},
}

// parseA2AEndpoint enforces strict HTTPS without credentials, query, or
// fragment. A2A peers are remote agents off this machine; plaintext HTTP is
// always rejected.
func parseA2AEndpoint(raw string) (backendegress.Endpoint, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return backendegress.Endpoint{}, errors.New("A2A peer URL is required")
	}
	if utf8.RuneCountInString(trimmed) > maxEndpointRunes {
		return backendegress.Endpoint{}, errors.New("A2A peer URL is too long")
	}
	if strings.IndexFunc(trimmed, unicode.IsControl) >= 0 {
		return backendegress.Endpoint{}, errors.New("A2A peer URL contains control characters")
	}
	endpoint, err := backendegress.ParseKeyedEndpoint(trimmed)
	if err != nil {
		return backendegress.Endpoint{}, errors.New("A2A peer URL must be an absolute HTTPS URL without credentials, query, or fragment")
	}
	if endpoint.Class != backendegress.EndpointHTTPS {
		return backendegress.Endpoint{}, errors.New("A2A peer URL must use HTTPS")
	}
	return endpoint, nil
}

func validateAuthHeader(raw string) (string, error) {
	header := strings.TrimSpace(raw)
	if header == "" {
		return repository.DefaultA2AAPIKeyHeader, nil
	}
	if utf8.RuneCountInString(header) > maxAuthHeaderRunes {
		return "", errors.New("auth header name is too long")
	}
	for _, r := range header {
		if !isHTTPTokenRune(r) {
			return "", errors.New("auth header name contains invalid HTTP header characters")
		}
	}
	if _, forbidden := forbiddenAuthHeaders[strings.ToLower(header)]; forbidden {
		return "", fmt.Errorf("auth header %q is reserved", header)
	}
	return http.CanonicalHeaderKey(header), nil
}

func isHTTPTokenRune(r rune) bool {
	if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
		return true
	}
	switch r {
	case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	}
	return false
}

func validateCredential(secret string) error {
	if secret == "" {
		return errors.New("credential is required for the selected auth scheme")
	}
	if len(secret) > maxCredentialBytes {
		return errors.New("credential is too large")
	}
	if !utf8.ValidString(secret) || strings.IndexFunc(secret, unicode.IsControl) >= 0 {
		return errors.New("credential contains invalid characters")
	}
	return nil
}

func (s *Server) clientFor() *http.Client {
	if s.httpClient != nil {
		client := *s.httpClient
		if client.Timeout <= 0 {
			client.Timeout = 30 * time.Second
		}
		return backendegress.NoRedirectClient(&client)
	}
	s.clientMu.Lock()
	defer s.clientMu.Unlock()
	if s.remoteClient != nil {
		return s.remoteClient
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	resolver := net.DefaultResolver
	transport := &http.Transport{
		Proxy:                 nil,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          32,
		MaxIdleConnsPerHost:   4,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		DialContext: func(ctx context.Context, network string, address string) (net.Conn, error) {
			resolved, err := backendegress.ResolvePublicAddress(ctx, address, resolver.LookupIPAddr)
			if err != nil {
				return nil, err
			}
			return dialer.DialContext(ctx, network, resolved)
		},
	}
	s.remoteClient = backendegress.NoRedirectClient(&http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	})
	return s.remoteClient
}

func readBoundedBody(body io.Reader, maxBytes int64) ([]byte, error) {
	limited := io.LimitReader(body, maxBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("A2A peer response exceeded %d bytes", maxBytes)
	}
	return data, nil
}

func redactSecret(text string, secret []byte) string {
	if len(secret) == 0 || text == "" {
		return text
	}
	raw := string(secret)
	redacted := strings.ReplaceAll(text, raw, "[REDACTED]")
	if escaped := url.QueryEscape(raw); escaped != raw {
		redacted = strings.ReplaceAll(redacted, escaped, "[REDACTED]")
	}
	return redacted
}

func redactError(err error, secret []byte) error {
	if err == nil {
		return nil
	}
	err = backendegress.RedactRedirectError(err)
	if len(secret) == 0 {
		return err
	}
	return errors.New(redactSecret(err.Error(), secret))
}

func credentialHint(secret string) string {
	if secret == "" {
		return ""
	}
	runes := []rune(secret)
	if len(runes) < 8 {
		return "••••••••"
	}
	return "••••" + string(runes[len(runes)-4:])
}

func zeroBytes(buf []byte) {
	for index := range buf {
		buf[index] = 0
	}
}
