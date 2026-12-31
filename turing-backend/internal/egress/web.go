package egress

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// WebServerName is the orchestrator-owned pseudo-server for web.search and web.fetch.
	WebServerName = "web"
	WebToolSearch = "web.search"
	WebToolFetch  = "web.fetch"

	WebDestinationKindFetch  = "fetch"
	WebDestinationKindSearch = "search"

	WebSearchProviderBrave   = "brave"
	WebSearchProviderTavily  = "tavily"
	WebSearchProviderGeneric = "generic"

	DefaultBraveSearchEndpoint  = "https://api.search.brave.com/res/v1/web/search"
	DefaultTavilySearchEndpoint = "https://api.tavily.com/search"

	WebFetchPublicHostLabel      = "public HTTPS"
	WebFetchAllowlistedHostLabel = "public HTTPS (allowlisted)"

	MaxWebDestinations          = 8
	MaxWebDestinationEntryBytes = 2048
	MaxWebDisplayNameRunes      = 64
	MaxWebDomainRules           = 64
	MaxWebSearchAPIKeyBytes     = 4096
)

var (
	ErrInvalidDomainRule = errors.New("invalid web domain rule")
	ErrDomainDenied      = errors.New("target domain is blocked by the web denylist")
	ErrDomainNotAllowed  = errors.New("target domain is not permitted by the web allowlist")
)

// DomainPolicy governs which public HTTPS hosts web.fetch may reach.
// Denied always takes precedence over Allowed. An empty Allowed list allows
// any public HTTPS host not matched by Denied.
type DomainPolicy struct {
	Allowed []string
	Denied  []string
}

// ParseDomainRules parses a comma-separated list of domain rules into a
// canonical sorted, deduplicated slice.
func ParseDomainRules(raw string) ([]string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	parts := strings.Split(trimmed, ",")
	rules := make([]string, 0, len(parts))
	for _, part := range parts {
		rule, err := NormalizeDomainRule(part)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	slices.Sort(rules)
	rules = slices.Compact(rules)
	if len(rules) > MaxWebDomainRules {
		return nil, fmt.Errorf("%w: at most %d domain rules are supported", ErrInvalidDomainRule, MaxWebDomainRules)
	}
	return rules, nil
}

// NormalizeDomainRule validates and canonicalizes one domain rule:
//   - "example.com" matches example.com and any subdomain (*.example.com)
//   - "*.example.com" matches subdomains of example.com only
//
// IP literals, schemes, paths, ports, spaces, and single-label hosts are refused.
func NormalizeDomainRule(raw string) (string, error) {
	rule := strings.ToLower(strings.TrimSpace(raw))
	rule = strings.TrimSuffix(rule, ".")
	if rule == "" {
		return "", fmt.Errorf("%w: empty entry", ErrInvalidDomainRule)
	}
	wildcard := false
	host := rule
	if strings.HasPrefix(rule, "*.") {
		wildcard = true
		host = rule[2:]
	}
	if err := validateDomainName(host); err != nil {
		return "", fmt.Errorf("%w %q: %v", ErrInvalidDomainRule, raw, err)
	}
	if wildcard {
		return "*." + host, nil
	}
	return host, nil
}

func validateDomainName(host string) error {
	if host == "" || len(host) > 253 {
		return errors.New("hostname length is out of range")
	}
	if _, err := netip.ParseAddr(host); err == nil {
		return errors.New("IP literals are not valid domain rules")
	}
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return errors.New("domain rule must include at least two labels")
	}
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 {
			return errors.New("domain label length is out of range")
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return errors.New("domain label cannot start or end with a hyphen")
		}
		for i := 0; i < len(label); i++ {
			ch := label[i]
			isLower := ch >= 'a' && ch <= 'z'
			isDigit := ch >= '0' && ch <= '9'
			if !isLower && !isDigit && ch != '-' {
				return errors.New("domain label contains an invalid character")
			}
		}
	}
	return nil
}

// AllowsHost checks whether rawHost is permitted by the policy.
func (p DomainPolicy) AllowsHost(rawHost string) error {
	host := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(rawHost)), ".")
	if host == "" {
		return ErrDomainNotAllowed
	}
	for _, rule := range p.Denied {
		if matchDomainRule(rule, host) {
			return ErrDomainDenied
		}
	}
	if len(p.Allowed) == 0 {
		return nil
	}
	if _, err := netip.ParseAddr(host); err == nil {
		return ErrDomainNotAllowed
	}
	for _, rule := range p.Allowed {
		if matchDomainRule(rule, host) {
			return nil
		}
	}
	return ErrDomainNotAllowed
}

func matchDomainRule(rule, host string) bool {
	if strings.HasPrefix(rule, "*.") {
		suffix := rule[1:] // ".example.com"
		return len(host) > len(suffix) && strings.HasSuffix(host, suffix)
	}
	return host == rule || strings.HasSuffix(host, "."+rule)
}

// ParseHTTPSKeyedEndpoint validates a strict HTTPS-only credentialed endpoint
// (refusing plain HTTP even on loopback, userinfo, query, and fragment).
func ParseHTTPSKeyedEndpoint(raw string) (Endpoint, error) {
	endpoint, err := ParseKeyedEndpoint(raw)
	if err != nil {
		return Endpoint{}, err
	}
	if endpoint.Class != EndpointHTTPS {
		return Endpoint{}, errors.New("web endpoint must use HTTPS")
	}
	return endpoint, nil
}

// ValidateWebDestinationShape verifies that one web egress destination is in
// canonical form. Both the orchestrator (challenge & repository) and the
// runtime (decision verification) use this single rule so they cannot drift.
func ValidateWebDestinationShape(
	kind string,
	displayName string,
	endpoint string,
	endpointHost string,
	tools []string,
	allowedDomains []string,
	deniedDomains []string,
) error {
	if displayName == "" || utf8.RuneCountInString(displayName) > MaxWebDisplayNameRunes {
		return errors.New("web destination display name is invalid")
	}
	for _, r := range displayName {
		if unicode.IsControl(r) {
			return errors.New("web destination display name contains control characters")
		}
	}
	if len(tools) == 0 || !slices.IsSorted(tools) {
		return errors.New("web destination tools are invalid")
	}
	for i, tool := range tools {
		if tool == "" || (i > 0 && tools[i-1] == tool) {
			return errors.New("web destination tools contain empty or duplicate entries")
		}
	}
	if err := validateCanonicalDomainRules(allowedDomains); err != nil {
		return err
	}
	if err := validateCanonicalDomainRules(deniedDomains); err != nil {
		return err
	}
	switch kind {
	case WebDestinationKindFetch:
		if !slices.Equal(tools, []string{WebToolFetch}) {
			return errors.New("web fetch destination must cover web.fetch only")
		}
		if endpoint != "" {
			return errors.New("web fetch destination must not name a single endpoint")
		}
		wantHost := WebFetchPublicHostLabel
		if len(allowedDomains) > 0 {
			wantHost = WebFetchAllowlistedHostLabel
		}
		if endpointHost != wantHost {
			return errors.New("web fetch destination host label is invalid")
		}
		return nil
	case WebDestinationKindSearch:
		if !slices.Equal(tools, []string{WebToolSearch}) {
			return errors.New("web search destination must cover web.search only")
		}
		parsed, err := ParseHTTPSKeyedEndpoint(endpoint)
		if err != nil || parsed.Canonical != endpoint || parsed.Host != endpointHost {
			return errors.New("web search destination endpoint must be a canonical HTTPS URL")
		}
		if len(allowedDomains) != 0 || len(deniedDomains) != 0 {
			return errors.New("web search destination must not carry fetch domain lists")
		}
		return nil
	default:
		return errors.New("unknown web destination kind")
	}
}

func validateCanonicalDomainRules(rules []string) error {
	if len(rules) > MaxWebDomainRules {
		return errors.New("too many web domain rules")
	}
	for i, rule := range rules {
		canonical, err := NormalizeDomainRule(rule)
		if err != nil || canonical != rule {
			return errors.New("web domain rule is not canonical")
		}
		if i > 0 && rules[i-1] >= rule {
			return errors.New("web domain rules are unsorted or duplicated")
		}
	}
	return nil
}

// ValidateWebSearchConfig is the single source of truth used by both startup
// config loading and web.NewSearchProvider. It enforces strict HTTPS-only
// search endpoints, valid provider choices, and control-character-free keys.
func ValidateWebSearchConfig(provider, endpointOverride, apiKey string) (canonicalProvider string, endpoint Endpoint, trimmedKey string, err error) {
	canonicalProvider = strings.ToLower(strings.TrimSpace(provider))
	endpointOverride = strings.TrimSpace(endpointOverride)
	trimmedKey = strings.TrimSpace(apiKey)

	if trimmedKey != "" {
		if len(trimmedKey) > MaxWebSearchAPIKeyBytes {
			return "", Endpoint{}, "", errors.New("TURING_WEB_SEARCH_API_KEY is too long")
		}
		if strings.IndexFunc(trimmedKey, unicode.IsControl) >= 0 {
			return "", Endpoint{}, "", errors.New("TURING_WEB_SEARCH_API_KEY contains invalid control characters")
		}
	}

	if canonicalProvider == "" {
		if endpointOverride != "" || trimmedKey != "" {
			return "", Endpoint{}, "", errors.New("TURING_WEB_SEARCH_PROVIDER must be set when TURING_WEB_SEARCH_ENDPOINT or TURING_WEB_SEARCH_API_KEY is configured")
		}
		return "", Endpoint{}, "", nil
	}

	var rawEndpoint string
	switch canonicalProvider {
	case WebSearchProviderBrave:
		if trimmedKey == "" {
			return "", Endpoint{}, "", errors.New(`TURING_WEB_SEARCH_API_KEY is required when TURING_WEB_SEARCH_PROVIDER is "brave"`)
		}
		rawEndpoint = DefaultBraveSearchEndpoint
		if endpointOverride != "" {
			rawEndpoint = endpointOverride
		}
	case WebSearchProviderTavily:
		if trimmedKey == "" {
			return "", Endpoint{}, "", errors.New(`TURING_WEB_SEARCH_API_KEY is required when TURING_WEB_SEARCH_PROVIDER is "tavily"`)
		}
		rawEndpoint = DefaultTavilySearchEndpoint
		if endpointOverride != "" {
			rawEndpoint = endpointOverride
		}
	case WebSearchProviderGeneric:
		if endpointOverride == "" {
			return "", Endpoint{}, "", errors.New(`TURING_WEB_SEARCH_ENDPOINT is required when TURING_WEB_SEARCH_PROVIDER is "generic"`)
		}
		rawEndpoint = endpointOverride
	default:
		return "", Endpoint{}, "", fmt.Errorf("TURING_WEB_SEARCH_PROVIDER must be %q, %q, or %q",
			WebSearchProviderBrave, WebSearchProviderTavily, WebSearchProviderGeneric)
	}

	parsed, parseErr := ParseHTTPSKeyedEndpoint(rawEndpoint)
	if parseErr != nil {
		return "", Endpoint{}, "", fmt.Errorf("TURING_WEB_SEARCH_ENDPOINT: %w", parseErr)
	}
	return canonicalProvider, parsed, trimmedKey, nil
}

// ValidateWebFetchDestinationSize ensures the combined TURING_WEB_ALLOWED_DOMAINS
// and TURING_WEB_DENIED_DOMAINS fit inside a signed WebEgressDestination entry
// so a configuration accepted at startup can never fail consent preparation.
func ValidateWebFetchDestinationSize(allowedDomains, deniedDomains []string) error {
	hostLabel := WebFetchPublicHostLabel
	displayName := "Web fetch"
	if len(allowedDomains) > 0 {
		hostLabel = WebFetchAllowlistedHostLabel
		displayName = "Web fetch (allowlisted domains)"
	}
	encoded, err := json.Marshal(struct {
		Kind           string   `json:"kind"`
		DisplayName    string   `json:"display_name"`
		Endpoint       string   `json:"endpoint"`
		EndpointHost   string   `json:"endpoint_host"`
		Tools          []string `json:"tools"`
		AllowedDomains []string `json:"allowed_domains,omitempty"`
		DeniedDomains  []string `json:"denied_domains,omitempty"`
	}{
		Kind:           WebDestinationKindFetch,
		DisplayName:    displayName,
		Endpoint:       "",
		EndpointHost:   hostLabel,
		Tools:          []string{WebToolFetch},
		AllowedDomains: allowedDomains,
		DeniedDomains:  deniedDomains,
	})
	if err != nil {
		return err
	}
	if len(encoded) > MaxWebDestinationEntryBytes {
		return fmt.Errorf(
			"TURING_WEB_ALLOWED_DOMAINS and TURING_WEB_DENIED_DOMAINS together exceed the %d-byte egress disclosure limit (%d bytes); shorten or reduce the domain lists",
			MaxWebDestinationEntryBytes, len(encoded),
		)
	}
	return nil
}
