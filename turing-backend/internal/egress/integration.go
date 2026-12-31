package egress

import (
	"errors"
	"net"
	"strconv"
	"strings"
)

const (
	GitHubIntegrationEndpoint     = "https://api.github.com"
	GitHubIntegrationEndpointHost = "api.github.com"
	GmailIntegrationEndpoint      = "https://gmail.googleapis.com"
	GmailIntegrationEndpointHost  = "gmail.googleapis.com"
	DefaultIMAPTLSPort            = 993
)

var ErrIntegrationEndpointInvalid = errors.New("integration endpoint is invalid")

// IsPlausibleIntegrationHost reports whether raw is a syntactically plausible
// host or host:port without schemes, whitespace, paths, userinfo, queries,
// trailing/leading dots, or control characters.
func IsPlausibleIntegrationHost(endpoint string) bool {
	if endpoint == "" {
		return false
	}
	if strings.ContainsAny(endpoint, " \t\r\n/\\?#@") {
		return false
	}
	if strings.Contains(endpoint, "://") {
		return false
	}
	if strings.HasPrefix(endpoint, ".") || strings.HasSuffix(endpoint, ".") || strings.Contains(endpoint, "..") {
		return false
	}
	for _, r := range endpoint {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

// CanonicalIMAPEndpoint normalizes a user-supplied IMAP server host or
// host:port to canonical IMAPS TLS form ("imaps://<host>:<port>", "<host>",
// "<host>:<port>"). Implicit TLS (port 993 by default) is mandatory.
func CanonicalIMAPEndpoint(raw string) (canonicalURL string, host string, hostPort string, err error) {
	trimmed := strings.TrimSpace(raw)
	if !IsPlausibleIntegrationHost(trimmed) {
		return "", "", "", ErrIntegrationEndpointInvalid
	}
	port := DefaultIMAPTLSPort
	h := trimmed
	if strings.Contains(trimmed, ":") {
		parsedHost, parsedPort, splitErr := net.SplitHostPort(trimmed)
		if splitErr != nil || parsedHost == "" || parsedPort == "" {
			return "", "", "", ErrIntegrationEndpointInvalid
		}
		p, convErr := strconv.Atoi(parsedPort)
		if convErr != nil || p < 1 || p > 65535 {
			return "", "", "", ErrIntegrationEndpointInvalid
		}
		h = parsedHost
		port = p
	}
	h = strings.ToLower(strings.TrimSpace(h))
	if !IsPlausibleIntegrationHost(h) {
		return "", "", "", ErrIntegrationEndpointInvalid
	}
	hp := net.JoinHostPort(h, strconv.Itoa(port))
	return "imaps://" + hp, h, hp, nil
}

// ValidIntegrationEndpointAddress reports whether (endpoint, endpointHost)
// names one canonical, supported integration endpoint (GitHub HTTPS, Gmail
// HTTPS, or IMAPS TLS). Shared by both the orchestrator and the runtime worker
// so their egress-decision validation never drifts.
func ValidIntegrationEndpointAddress(endpoint, endpointHost string) bool {
	switch {
	case endpoint == GitHubIntegrationEndpoint && endpointHost == GitHubIntegrationEndpointHost:
		return true
	case endpoint == GmailIntegrationEndpoint && endpointHost == GmailIntegrationEndpointHost:
		return true
	case strings.HasPrefix(endpoint, "imaps://"):
		raw := strings.TrimPrefix(endpoint, "imaps://")
		canonical, host, _, err := CanonicalIMAPEndpoint(raw)
		return err == nil && canonical == endpoint && host == endpointHost
	default:
		return false
	}
}
