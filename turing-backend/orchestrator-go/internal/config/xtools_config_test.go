package config

import (
	"strings"
	"testing"
)

func baseValidConfigMap() map[string]string {
	return map[string]string{
		"TURING_CLIENT_API_KEY":          "client-key",
		"TURING_RUNTIME_TOKEN":           "runtime-token",
		"TURING_APPROVAL_CONSUMER_TOKEN": "approval-consumer-token",
		"TURING_MCP_FILES_CLEANUP_TOKEN": "cleanup-token",
		"MCP_FILES_ENABLED":              "true",
		"TURING_APPROVAL_JWT_SECRET":     "jwt-secret",
		"TURING_EGRESS_SIGNING_SECRET":   "egress-secret",
		"TURING_CURSOR_HMAC_SECRET":      strings.Repeat("ab", 32),
	}
}

func TestXToolsConfigDefaultsAndValidation(t *testing.T) {
	cfg, err := LoadFromMap(baseValidConfigMap())
	if err != nil {
		t.Fatalf("LoadFromMap defaults: %v", err)
	}
	if cfg.XToolsEnabled || cfg.XToolsTimeoutMS != 10000 || cfg.XToolsMaxOutputBytes != 16384 || cfg.XToolsWorkspaceRoot != "" {
		t.Fatalf("unexpected xtools defaults: enabled=%v timeout=%d maxOut=%d root=%q",
			cfg.XToolsEnabled, cfg.XToolsTimeoutMS, cfg.XToolsMaxOutputBytes, cfg.XToolsWorkspaceRoot)
	}

	// Out-of-range timeout / output / relative workspace root fail closed.
	for name, patch := range map[string]map[string]string{
		"timeout-low":       {"TURING_XTOOLS_TIMEOUT_MS": "500"},
		"timeout-high":      {"TURING_XTOOLS_TIMEOUT_MS": "60001"},
		"output-low":        {"TURING_XTOOLS_MAX_OUTPUT_BYTES": "512"},
		"output-high":       {"TURING_XTOOLS_MAX_OUTPUT_BYTES": "70000"},
		"workspace-rel":     {"TURING_XTOOLS_WORKSPACE_ROOT": "relative/path"},
		"workspace-root":    {"TURING_XTOOLS_WORKSPACE_ROOT": "/"},
		"workspace-unclean": {"TURING_XTOOLS_WORKSPACE_ROOT": "/tmp/../var"},
	} {
		t.Run(name, func(t *testing.T) {
			env := baseValidConfigMap()
			for k, v := range patch {
				env[k] = v
			}
			if _, err := LoadFromMap(env); err == nil {
				t.Fatalf("LoadFromMap accepted invalid xtools config %s", name)
			}
		})
	}
}
