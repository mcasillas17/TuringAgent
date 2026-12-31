package config

import (
	"slices"
	"strings"
	"testing"
)

func baseValidEnv() map[string]string {
	return map[string]string{
		"TURING_CLIENT_API_KEY":          "client-key",
		"TURING_RUNTIME_TOKEN":           "runtime-token",
		"TURING_APPROVAL_CONSUMER_TOKEN": "approval-consumer-token",
		"MCP_FILES_ENABLED":              "true",
		"TURING_APPROVAL_JWT_SECRET":     "approval-jwt-secret",
		"TURING_EGRESS_SIGNING_SECRET":   "egress-signing-secret",
		"TURING_CURSOR_HMAC_SECRET":      strings.Repeat("a", 64),
	}
}

func TestLoadFromMapWebConfigDefaultsAndValidation(t *testing.T) {
	// Defaults: web disabled, no search provider, 1 MiB response cap, 15s timeout.
	cfg, err := LoadFromMap(baseValidEnv())
	if err != nil {
		t.Fatalf("defaults failed: %v", err)
	}
	if cfg.WebEnabled || cfg.WebSearchProvider != "" || cfg.WebMaxResponseBytes != defaultWebMaxResponseBytes || cfg.WebTimeoutMS != defaultWebTimeoutMS {
		t.Fatalf("unexpected web defaults: %+v", cfg)
	}

	// Valid full web config.
	env := baseValidEnv()
	env["TURING_WEB_ENABLED"] = "true"
	env["TURING_WEB_SEARCH_PROVIDER"] = "brave"
	env["TURING_WEB_SEARCH_ENDPOINT"] = "https://search.example.com/api"
	env["TURING_WEB_SEARCH_API_KEY"] = "secret-key"
	env["TURING_WEB_ALLOWED_DOMAINS"] = "Docs.Go.Dev, *.Example.ORG"
	env["TURING_WEB_DENIED_DOMAINS"] = "bad.example.org"
	env["TURING_WEB_MAX_RESPONSE_BYTES"] = "524288"
	env["TURING_WEB_TIMEOUT_MS"] = "10000"
	cfg, err = LoadFromMap(env)
	if err != nil {
		t.Fatalf("valid web config failed: %v", err)
	}
	if !cfg.WebEnabled || cfg.WebSearchProvider != "brave" || cfg.WebMaxResponseBytes != 524288 || cfg.WebTimeoutMS != 10000 ||
		!slices.Equal(cfg.WebAllowedDomains, []string{"*.example.org", "docs.go.dev"}) ||
		!slices.Equal(cfg.WebDeniedDomains, []string{"bad.example.org"}) {
		t.Fatalf("unexpected parsed web config: %+v", cfg)
	}

	// Invalid cases must fail closed at startup.
	badCases := []struct {
		name string
		set  map[string]string
	}{
		{"invalid bool", map[string]string{"TURING_WEB_ENABLED": "yes"}},
		{"unknown provider", map[string]string{"TURING_WEB_SEARCH_PROVIDER": "duckduckgo"}},
		{"brave missing key", map[string]string{"TURING_WEB_SEARCH_PROVIDER": "brave"}},
		{"tavily missing key", map[string]string{"TURING_WEB_SEARCH_PROVIDER": "tavily"}},
		{"generic missing endpoint", map[string]string{"TURING_WEB_SEARCH_PROVIDER": "generic"}},
		{"generic plain http", map[string]string{"TURING_WEB_SEARCH_PROVIDER": "generic", "TURING_WEB_SEARCH_ENDPOINT": "http://127.0.0.1:8080/search"}},
		{"key without provider", map[string]string{"TURING_WEB_SEARCH_API_KEY": "secret"}},
		{"endpoint without provider", map[string]string{"TURING_WEB_SEARCH_ENDPOINT": "https://search.example/api"}},
		{"newline in api key", map[string]string{"TURING_WEB_SEARCH_PROVIDER": "brave", "TURING_WEB_SEARCH_API_KEY": "abc\ndef"}},
		{"bad allowed domain", map[string]string{"TURING_WEB_ALLOWED_DOMAINS": "127.0.0.1"}},
		{"bad denied domain", map[string]string{"TURING_WEB_DENIED_DOMAINS": "https://bad.example"}},
		{"zero max bytes", map[string]string{"TURING_WEB_MAX_RESPONSE_BYTES": "0"}},
		{"excess max bytes", map[string]string{"TURING_WEB_MAX_RESPONSE_BYTES": "99999999"}},
		{"zero timeout", map[string]string{"TURING_WEB_TIMEOUT_MS": "0"}},
		{"excess timeout", map[string]string{"TURING_WEB_TIMEOUT_MS": "999999"}},
		{"domain lists exceed disclosure cap", map[string]string{
			"TURING_WEB_ALLOWED_DOMAINS": func() string {
				rules := make([]string, 64)
				for i := range rules {
					rules[i] = "long-subdomain-name-" + string(rune('a'+i%26)) + string(rune('a'+i/26)) + ".example.org"
				}
				return strings.Join(rules, ",")
			}(),
		}},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			e := baseValidEnv()
			for k, v := range tc.set {
				e[k] = v
			}
			if _, err := LoadFromMap(e); err == nil {
				t.Fatalf("LoadFromMap accepted invalid web config %q", tc.name)
			}
		})
	}
}
