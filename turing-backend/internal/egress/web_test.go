package egress

import (
	"errors"
	"slices"
	"testing"
)

func TestParseDomainRulesNormalizesSortsAndDeduplicates(t *testing.T) {
	got, err := ParseDomainRules(" Docs.Go.Dev., *.Example.COM, docs.go.dev ")
	if err != nil {
		t.Fatalf("ParseDomainRules: %v", err)
	}
	want := []string{"*.example.com", "docs.go.dev"}
	if !slices.Equal(got, want) {
		t.Fatalf("ParseDomainRules = %v, want %v", got, want)
	}
	empty, err := ParseDomainRules("   ")
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty ParseDomainRules = %v, %v", empty, err)
	}
}

func TestParseDomainRulesRejectsMalformedEntries(t *testing.T) {
	for _, invalid := range []string{
		"localhost",
		"127.0.0.1",
		"::1",
		"https://example.com",
		"example.com/path",
		"example.com:443",
		"*",
		"*.com",
		"a.*.example.com",
		"-bad.example.com",
		"bad-.example.com",
		"example.com,,other.com",
		"has space.com",
	} {
		if _, err := ParseDomainRules(invalid); !errors.Is(err, ErrInvalidDomainRule) {
			t.Errorf("ParseDomainRules(%q) err = %v, want ErrInvalidDomainRule", invalid, err)
		}
	}
}

func TestDomainPolicyPrecedenceAndBoundaryMatching(t *testing.T) {
	policy := DomainPolicy{
		Allowed: []string{"docs.go.dev", "*.example.org"},
		Denied:  []string{"secret.docs.go.dev", "blocked.example.org"},
	}

	for _, allowed := range []string{"docs.go.dev", "DOCS.GO.DEV.", "pkg.docs.go.dev", "sub.example.org", "a.b.example.org"} {
		if err := policy.AllowsHost(allowed); err != nil {
			t.Errorf("AllowsHost(%q) = %v, want nil", allowed, err)
		}
	}
	for _, denied := range []string{"secret.docs.go.dev", "sub.secret.docs.go.dev", "blocked.example.org"} {
		if err := policy.AllowsHost(denied); !errors.Is(err, ErrDomainDenied) {
			t.Errorf("AllowsHost(%q) = %v, want ErrDomainDenied", denied, err)
		}
	}
	for _, notAllowed := range []string{"example.org", "evil-docs.go.dev", "other.net", "93.184.216.34", ""} {
		if err := policy.AllowsHost(notAllowed); !errors.Is(err, ErrDomainNotAllowed) {
			t.Errorf("AllowsHost(%q) = %v, want ErrDomainNotAllowed", notAllowed, err)
		}
	}
}

func TestValidateWebDestinationShape(t *testing.T) {
	if err := ValidateWebDestinationShape(
		WebDestinationKindFetch, "Web fetch", "", WebFetchPublicHostLabel,
		[]string{WebToolFetch}, nil, []string{"blocked.example"},
	); err != nil {
		t.Fatalf("valid unrestricted fetch rejected: %v", err)
	}
	if err := ValidateWebDestinationShape(
		WebDestinationKindFetch, "Web fetch", "", WebFetchAllowlistedHostLabel,
		[]string{WebToolFetch}, []string{"docs.go.dev"}, nil,
	); err != nil {
		t.Fatalf("valid allowlisted fetch rejected: %v", err)
	}
	if err := ValidateWebDestinationShape(
		WebDestinationKindSearch, "Web search (Brave)", "https://api.search.brave.com/res/v1/web/search", "api.search.brave.com",
		[]string{WebToolSearch}, nil, nil,
	); err != nil {
		t.Fatalf("valid search destination rejected: %v", err)
	}
	// Plain HTTP loopback is rejected for web search endpoints.
	if err := ValidateWebDestinationShape(
		WebDestinationKindSearch, "Web search", "http://127.0.0.1:8080/search", "127.0.0.1:8080",
		[]string{WebToolSearch}, nil, nil,
	); err == nil {
		t.Fatal("plain HTTP search destination was accepted")
	}
	// Fetch destination carrying wrong host label for allowlist must fail.
	if err := ValidateWebDestinationShape(
		WebDestinationKindFetch, "Web fetch", "", WebFetchPublicHostLabel,
		[]string{WebToolFetch}, []string{"docs.go.dev"}, nil,
	); err == nil {
		t.Fatal("allowlisted fetch destination with unrestricted host label was accepted")
	}
}
