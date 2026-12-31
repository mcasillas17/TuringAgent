package egress

import (
	"errors"
	"net"
	"net/url"
	"path"
	"strconv"
	"strings"
)

const (
	GitHubIntegrationEndpoint     = "https://api.github.com"
	GitHubIntegrationEndpointHost = "api.github.com"
	GmailIntegrationEndpoint      = "https://gmail.googleapis.com"
	GmailIntegrationEndpointHost  = "gmail.googleapis.com"
	NotionIntegrationEndpoint     = "https://api.notion.com"
	NotionIntegrationEndpointHost = "api.notion.com"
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

// CanonicalCalDAVEndpoint normalizes a user-supplied CalDAV server host,
// host:port, or HTTPS base URL to canonical form ("https://<host>[:<port>][<path>]",
// "<host>", "<path>"). Plaintext http://, userinfo, query strings, fragments,
// control characters, and ".." path segments are refused.
func CanonicalCalDAVEndpoint(raw string) (canonicalURL string, host string, basePath string, err error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.ContainsAny(trimmed, " \t\r\n?#\\") {
		return "", "", "", ErrIntegrationEndpointInvalid
	}
	for _, r := range trimmed {
		if r < 0x20 || r == 0x7f {
			return "", "", "", ErrIntegrationEndpointInvalid
		}
	}
	candidate := trimmed
	if !strings.Contains(candidate, "://") {
		candidate = "https://" + candidate
	}
	parsed, parseErr := url.Parse(candidate)
	if parseErr != nil || !parsed.IsAbs() || parsed.Scheme != "https" || parsed.User != nil ||
		parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Host == "" {
		return "", "", "", ErrIntegrationEndpointInvalid
	}
	h := strings.ToLower(strings.TrimSpace(parsed.Hostname()))
	if !IsPlausibleIntegrationHost(h) {
		return "", "", "", ErrIntegrationEndpointInvalid
	}
	portPart := parsed.Port()
	if portPart != "" {
		p, convErr := strconv.Atoi(portPart)
		if convErr != nil || p < 1 || p > 65535 {
			return "", "", "", ErrIntegrationEndpointInvalid
		}
		if p == 443 {
			portPart = ""
		} else {
			portPart = strconv.Itoa(p)
		}
	}
	rawPath := parsed.EscapedPath()
	if strings.Contains(rawPath, "..") || strings.Contains(parsed.Path, "..") {
		return "", "", "", ErrIntegrationEndpointInvalid
	}
	cleanPath := ""
	if rawPath != "" && rawPath != "/" {
		cleanPath = path.Clean("/" + rawPath)
		if cleanPath == "/" {
			cleanPath = ""
		}
	}
	hostPort := h
	if portPart != "" {
		hostPort = net.JoinHostPort(h, portPart)
	}
	canonical := "https://" + hostPort + cleanPath
	return canonical, h, cleanPath, nil
}

// ValidIntegrationEndpointAddress reports whether (endpoint, endpointHost)
// names one canonical, supported integration endpoint (GitHub HTTPS, Gmail
// HTTPS, Notion HTTPS, IMAPS TLS, or canonical CalDAV HTTPS). Shared by both
// the orchestrator and the runtime worker so their egress-decision validation
// never drifts.
func ValidIntegrationEndpointAddress(endpoint, endpointHost string) bool {
	switch {
	case endpoint == GitHubIntegrationEndpoint && endpointHost == GitHubIntegrationEndpointHost:
		return true
	case endpoint == GmailIntegrationEndpoint && endpointHost == GmailIntegrationEndpointHost:
		return true
	case endpoint == NotionIntegrationEndpoint && endpointHost == NotionIntegrationEndpointHost:
		return true
	case strings.HasPrefix(endpoint, "imaps://"):
		raw := strings.TrimPrefix(endpoint, "imaps://")
		canonical, host, _, err := CanonicalIMAPEndpoint(raw)
		return err == nil && canonical == endpoint && host == endpointHost
	case strings.HasPrefix(endpoint, "https://"):
		canonical, host, _, err := CanonicalCalDAVEndpoint(endpoint)
		return err == nil && canonical == endpoint && host == endpointHost
	default:
		return false
	}
}

func integrationProviderForTool(toolName string) string {
	switch {
	case strings.HasPrefix(toolName, "github."):
		return "github"
	case strings.HasPrefix(toolName, "gmail."):
		return "google_workspace"
	case strings.HasPrefix(toolName, "imap."):
		return "imap"
	case strings.HasPrefix(toolName, "caldav."):
		return "caldav"
	case strings.HasPrefix(toolName, "notion."):
		return "notion"
	default:
		return ""
	}
}

// ValidIntegrationEndpointForTools checks both canonical address syntax and
// exact provider parity between the endpoint and every disclosed tool. Shared
// by both the orchestrator and the runtime worker so egress validation never
// drifts and a hosted tool (for example gmail.*) can never bind to an
// arbitrary HTTPS endpoint.
func ValidIntegrationEndpointForTools(endpoint, endpointHost string, tools []string) bool {
	if len(tools) == 0 {
		return false
	}
	provider := integrationProviderForTool(tools[0])
	if provider == "" {
		return false
	}
	for _, tool := range tools[1:] {
		if integrationProviderForTool(tool) != provider {
			return false
		}
	}
	switch provider {
	case "github":
		return endpoint == GitHubIntegrationEndpoint && endpointHost == GitHubIntegrationEndpointHost
	case "google_workspace":
		return endpoint == GmailIntegrationEndpoint && endpointHost == GmailIntegrationEndpointHost
	case "notion":
		return endpoint == NotionIntegrationEndpoint && endpointHost == NotionIntegrationEndpointHost
	case "imap":
		if !strings.HasPrefix(endpoint, "imaps://") {
			return false
		}
		canonical, host, _, err := CanonicalIMAPEndpoint(strings.TrimPrefix(endpoint, "imaps://"))
		return err == nil && canonical == endpoint && host == endpointHost
	case "caldav":
		if !strings.HasPrefix(endpoint, "https://") {
			return false
		}
		canonical, host, _, err := CanonicalCalDAVEndpoint(endpoint)
		return err == nil && canonical == endpoint && host == endpointHost
	default:
		return false
	}
}
