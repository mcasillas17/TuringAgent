package config

import (
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
)

func TestLoadFromEnvRequiresSecretsAndDefaultsPorts(t *testing.T) {
	env := requiredEnv()
	cfg, err := LoadFromMap(env)
	if err != nil {
		t.Fatalf("LoadFromMap returned error: %v", err)
	}
	if cfg.PublicPort != 3000 || cfg.InternalPort != 3001 {
		t.Fatalf("ports = %d/%d, want 3000/3001", cfg.PublicPort, cfg.InternalPort)
	}
	if cfg.LocalModel != "qwen2.5:7b" {
		t.Fatalf("LocalModel = %q", cfg.LocalModel)
	}
	if cfg.MCPServerEnabled || cfg.MCPServerPort != 3002 || len(cfg.MCPServerAllowedOrigins) != 0 {
		t.Fatalf("MCP server defaults = enabled:%v port:%d origins:%v", cfg.MCPServerEnabled, cfg.MCPServerPort, cfg.MCPServerAllowedOrigins)
	}
	if cfg.DeltaFlushIntervalMS != defaultDeltaFlushIntervalMS || cfg.DeltaFlushMaxBytes != defaultDeltaFlushMaxBytes {
		t.Fatalf("delta flush defaults = %dms / %dB, want %dms / %dB",
			cfg.DeltaFlushIntervalMS, cfg.DeltaFlushMaxBytes, defaultDeltaFlushIntervalMS, defaultDeltaFlushMaxBytes)
	}
	if cfg.MCPOAuthEnabled || cfg.MCPOAuthDCREnabled || cfg.MCPServerPublicURL != "" || len(cfg.MCPOAuthAllowedRedirectURIs) != 0 {
		t.Fatalf("MCP OAuth defaults must be disabled/empty: %+v", cfg)
	}
	if cfg.InboundA2AEnabled || cfg.InboundA2APort != 3003 || cfg.InboundA2APublicURL != "" || len(cfg.InboundA2AAllowedOrigins) != 0 {
		t.Fatalf("Inbound A2A defaults must be disabled/3003/empty: %+v", cfg)
	}
	if cfg.LocalEmbeddingsEnabled || cfg.LocalEmbeddingsEngine != "ollama" ||
		cfg.LocalEmbeddingsURL != "http://host.docker.internal:11434" ||
		cfg.LocalEmbeddingsModel != "nomic-embed-text" || cfg.LocalEmbeddingsTimeoutMS != 1500 {
		t.Fatalf("unexpected local embeddings defaults: %+v", cfg)
	}
	if cfg.SessionSummariesEnabled {
		t.Fatal("SessionSummariesEnabled default must be false")
	}
}

func TestLoadFromMapValidatesSessionSummariesEnabled(t *testing.T) {
	env := requiredEnv()
	env["TURING_SESSION_SUMMARIES_ENABLED"] = "true"
	cfg, err := LoadFromMap(env)
	if err != nil || !cfg.SessionSummariesEnabled {
		t.Fatalf("LoadFromMap(true) = (%v, %v), want true/nil", cfg.SessionSummariesEnabled, err)
	}
	env["TURING_SESSION_SUMMARIES_ENABLED"] = "maybe"
	if _, err := LoadFromMap(env); err == nil {
		t.Fatal("expected invalid TURING_SESSION_SUMMARIES_ENABLED to fail")
	}
}

func TestLoadFromMapValidatesDeltaFlushSettings(t *testing.T) {
	t.Run("explicit custom bounds", func(t *testing.T) {
		env := requiredEnv()
		env["TURING_DELTA_FLUSH_INTERVAL_MS"] = "120"
		env["TURING_DELTA_FLUSH_MAX_BYTES"] = "8192"
		cfg, err := LoadFromMap(env)
		if err != nil {
			t.Fatalf("LoadFromMap: %v", err)
		}
		if cfg.DeltaFlushIntervalMS != 120 || cfg.DeltaFlushMaxBytes != 8192 {
			t.Fatalf("delta flush = %dms / %dB, want 120ms / 8192B", cfg.DeltaFlushIntervalMS, cfg.DeltaFlushMaxBytes)
		}
	})

	t.Run("zero disables coalescing", func(t *testing.T) {
		env := requiredEnv()
		env["TURING_DELTA_FLUSH_INTERVAL_MS"] = "0"
		env["TURING_DELTA_FLUSH_MAX_BYTES"] = "0"
		cfg, err := LoadFromMap(env)
		if err != nil {
			t.Fatalf("LoadFromMap: %v", err)
		}
		if cfg.DeltaFlushIntervalMS != 0 || cfg.DeltaFlushMaxBytes != 0 {
			t.Fatalf("delta flush = %dms / %dB, want 0 / 0", cfg.DeltaFlushIntervalMS, cfg.DeltaFlushMaxBytes)
		}
	})

	for name, mutate := range map[string]func(map[string]string){
		"negative interval": func(env map[string]string) {
			env["TURING_DELTA_FLUSH_INTERVAL_MS"] = "-1"
		},
		"interval above max": func(env map[string]string) {
			env["TURING_DELTA_FLUSH_INTERVAL_MS"] = strconv.Itoa(maxDeltaFlushIntervalMS + 1)
		},
		"non-integer interval": func(env map[string]string) {
			env["TURING_DELTA_FLUSH_INTERVAL_MS"] = "50ms"
		},
		"negative max bytes": func(env map[string]string) {
			env["TURING_DELTA_FLUSH_MAX_BYTES"] = "-10"
		},
		"max bytes above max": func(env map[string]string) {
			env["TURING_DELTA_FLUSH_MAX_BYTES"] = strconv.Itoa(maxDeltaFlushMaxBytes + 1)
		},
		"non-integer max bytes": func(env map[string]string) {
			env["TURING_DELTA_FLUSH_MAX_BYTES"] = "4kb"
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := requiredEnv()
			mutate(env)
			if _, err := LoadFromMap(env); err == nil {
				t.Fatalf("%s: expected error", name)
			}
		})
	}
}

func TestLoadFromMapValidatesOAuthAndInboundA2ASettings(t *testing.T) {
	t.Run("valid OAuth with gated DCR and Inbound A2A", func(t *testing.T) {
		env := requiredEnv()
		env["TURING_MCP_SERVER_ENABLED"] = "true"
		env["TURING_MCP_SERVER_PUBLIC_URL"] = "https://MCP.Example.ts.net/"
		env["TURING_MCP_OAUTH_ENABLED"] = "true"
		env["TURING_MCP_OAUTH_DCR_ENABLED"] = "true"
		env["TURING_MCP_OAUTH_ALLOWED_REDIRECT_URIS"] = "https://claude.ai/api/mcp/auth_callback, https://vertexaisearch.cloud.google.com/oauth-redirect"
		env["TURING_INBOUND_A2A_ENABLED"] = "true"
		env["TURING_INBOUND_A2A_PORT"] = "3004"
		env["TURING_INBOUND_A2A_PUBLIC_URL"] = "https://A2A.Example.ts.net/"
		env["TURING_INBOUND_A2A_ALLOWED_ORIGINS"] = "https://Peer.Example.com"
		cfg, err := LoadFromMap(env)
		if err != nil {
			t.Fatalf("LoadFromMap: %v", err)
		}
		if !cfg.MCPOAuthEnabled || !cfg.MCPOAuthDCREnabled || cfg.MCPServerPublicURL != "https://mcp.example.ts.net" || len(cfg.MCPOAuthAllowedRedirectURIs) != 2 {
			t.Fatalf("unexpected OAuth config: %+v", cfg)
		}
		if !cfg.InboundA2AEnabled || cfg.InboundA2APort != 3004 || cfg.InboundA2APublicURL != "https://a2a.example.ts.net" || len(cfg.InboundA2AAllowedOrigins) != 1 {
			t.Fatalf("unexpected A2A config: %+v", cfg)
		}
	})

	for name, mutate := range map[string]func(map[string]string){
		"oauth without mcp server enabled": func(env map[string]string) {
			env["TURING_MCP_OAUTH_ENABLED"] = "true"
			env["TURING_MCP_SERVER_PUBLIC_URL"] = "https://mcp.example.com"
		},
		"oauth without public url": func(env map[string]string) {
			env["TURING_MCP_SERVER_ENABLED"] = "true"
			env["TURING_MCP_OAUTH_ENABLED"] = "true"
		},
		"oauth public url http refused": func(env map[string]string) {
			env["TURING_MCP_SERVER_ENABLED"] = "true"
			env["TURING_MCP_OAUTH_ENABLED"] = "true"
			env["TURING_MCP_SERVER_PUBLIC_URL"] = "http://mcp.example.com"
		},
		"oauth public url path prefix refused": func(env map[string]string) {
			env["TURING_MCP_SERVER_ENABLED"] = "true"
			env["TURING_MCP_OAUTH_ENABLED"] = "true"
			env["TURING_MCP_SERVER_PUBLIC_URL"] = "https://mcp.example.com/turing"
		},
		"dcr without oauth enabled": func(env map[string]string) {
			env["TURING_MCP_OAUTH_DCR_ENABLED"] = "true"
			env["TURING_MCP_OAUTH_ALLOWED_REDIRECT_URIS"] = "https://claude.ai/api/mcp/auth_callback"
		},
		"dcr without redirect allowlist": func(env map[string]string) {
			env["TURING_MCP_SERVER_ENABLED"] = "true"
			env["TURING_MCP_SERVER_PUBLIC_URL"] = "https://mcp.example.com"
			env["TURING_MCP_OAUTH_ENABLED"] = "true"
			env["TURING_MCP_OAUTH_DCR_ENABLED"] = "true"
		},
		"dcr wildcard redirect refused": func(env map[string]string) {
			env["TURING_MCP_OAUTH_ALLOWED_REDIRECT_URIS"] = "https://*.claude.ai/cb"
		},
		"dcr http redirect refused": func(env map[string]string) {
			env["TURING_MCP_OAUTH_ALLOWED_REDIRECT_URIS"] = "http://claude.ai/cb"
		},
		"inbound a2a port collision with mcp server": func(env map[string]string) {
			env["TURING_MCP_SERVER_ENABLED"] = "true"
			env["TURING_MCP_SERVER_PORT"] = "3002"
			env["TURING_INBOUND_A2A_ENABLED"] = "true"
			env["TURING_INBOUND_A2A_PORT"] = "3002"
		},
		"inbound a2a public url http refused": func(env map[string]string) {
			env["TURING_INBOUND_A2A_PUBLIC_URL"] = "http://a2a.example.com"
		},
		"inbound a2a wildcard origin refused": func(env map[string]string) {
			env["TURING_INBOUND_A2A_ALLOWED_ORIGINS"] = "*"
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := requiredEnv()
			mutate(env)
			if _, err := LoadFromMap(env); err == nil {
				t.Fatalf("%s: expected error", name)
			}
		})
	}
}

func TestLoadFromMapValidatesLocalEmbeddingsSettings(t *testing.T) {
	t.Run("valid enabled openai local embeddings", func(t *testing.T) {
		env := requiredEnv()
		env["TURING_LOCAL_EMBEDDINGS_ENABLED"] = "true"
		env["TURING_LOCAL_EMBEDDINGS_ENGINE"] = "openai"
		env["TURING_LOCAL_EMBEDDINGS_URL"] = "http://127.0.0.1:8000/v1"
		env["TURING_LOCAL_EMBEDDINGS_MODEL"] = "bge-m3"
		env["TURING_LOCAL_EMBEDDINGS_TIMEOUT_MS"] = "2500"
		cfg, err := LoadFromMap(env)
		if err != nil {
			t.Fatalf("LoadFromMap: %v", err)
		}
		if !cfg.LocalEmbeddingsEnabled || cfg.LocalEmbeddingsEngine != "openai" ||
			cfg.LocalEmbeddingsURL != "http://127.0.0.1:8000/v1" ||
			cfg.LocalEmbeddingsModel != "bge-m3" || cfg.LocalEmbeddingsTimeoutMS != 2500 {
			t.Fatalf("unexpected config: %+v", cfg)
		}
	})

	for name, mutate := range map[string]func(map[string]string){
		"remote url rejected": func(env map[string]string) {
			env["TURING_LOCAL_EMBEDDINGS_ENABLED"] = "true"
			env["TURING_LOCAL_EMBEDDINGS_URL"] = "https://api.openai.com/v1"
		},
		"invalid engine": func(env map[string]string) {
			env["TURING_LOCAL_EMBEDDINGS_ENGINE"] = "remote"
		},
		"openai enabled missing url": func(env map[string]string) {
			env["TURING_LOCAL_EMBEDDINGS_ENABLED"] = "true"
			env["TURING_LOCAL_EMBEDDINGS_ENGINE"] = "openai"
			env["TURING_LOCAL_EMBEDDINGS_MODEL"] = "bge-m3"
		},
		"openai enabled missing model": func(env map[string]string) {
			env["TURING_LOCAL_EMBEDDINGS_ENABLED"] = "true"
			env["TURING_LOCAL_EMBEDDINGS_ENGINE"] = "openai"
			env["TURING_LOCAL_EMBEDDINGS_URL"] = "http://127.0.0.1:8000/v1"
		},
		"timeout too low": func(env map[string]string) {
			env["TURING_LOCAL_EMBEDDINGS_TIMEOUT_MS"] = "50"
		},
		"timeout too high": func(env map[string]string) {
			env["TURING_LOCAL_EMBEDDINGS_TIMEOUT_MS"] = "40000"
		},
		"invalid enabled bool": func(env map[string]string) {
			env["TURING_LOCAL_EMBEDDINGS_ENABLED"] = "1"
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := requiredEnv()
			mutate(env)
			if _, err := LoadFromMap(env); err == nil {
				t.Fatalf("%s: expected validation error", name)
			}
		})
	}
}

func TestLoadFromMapValidatesInboundMCPServerSettings(t *testing.T) {
	t.Run("valid enabled config with explicit origins", func(t *testing.T) {
		env := requiredEnv()
		env["TURING_MCP_SERVER_ENABLED"] = "true"
		env["TURING_MCP_SERVER_PORT"] = "3099"
		env["TURING_MCP_SERVER_ALLOWED_ORIGINS"] = "https://Relay.Example.com, http://127.0.0.1:8080, https://relay.example.com"
		cfg, err := LoadFromMap(env)
		if err != nil {
			t.Fatalf("LoadFromMap: %v", err)
		}
		if !cfg.MCPServerEnabled || cfg.MCPServerPort != 3099 || len(cfg.MCPServerAllowedOrigins) != 2 ||
			cfg.MCPServerAllowedOrigins[0] != "https://relay.example.com" ||
			cfg.MCPServerAllowedOrigins[1] != "http://127.0.0.1:8080" {
			t.Fatalf("unexpected MCP server config: %+v", cfg)
		}
	})

	for name, mutate := range map[string]func(map[string]string){
		"port collision with public": func(env map[string]string) {
			env["TURING_MCP_SERVER_ENABLED"] = "true"
			env["TURING_MCP_SERVER_PORT"] = "3000"
		},
		"port collision with internal": func(env map[string]string) {
			env["TURING_MCP_SERVER_ENABLED"] = "true"
			env["TURING_MCP_SERVER_PORT"] = "3001"
		},
		"port out of range": func(env map[string]string) {
			env["TURING_MCP_SERVER_PORT"] = "70000"
		},
		"wildcard origin": func(env map[string]string) {
			env["TURING_MCP_SERVER_ALLOWED_ORIGINS"] = "*"
		},
		"origin with path": func(env map[string]string) {
			env["TURING_MCP_SERVER_ALLOWED_ORIGINS"] = "https://example.com/mcp"
		},
		"invalid enabled boolean": func(env map[string]string) {
			env["TURING_MCP_SERVER_ENABLED"] = "yes"
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := requiredEnv()
			mutate(env)
			if _, err := LoadFromMap(env); err == nil {
				t.Fatalf("%s: expected error", name)
			}
		})
	}
}

func TestLoadFromEnvRejectsInvalidInteger(t *testing.T) {
	env := requiredEnv()
	env["ORCHESTRATOR_PUBLIC_PORT"] = "abc"

	_, err := LoadFromMap(env)
	if err == nil {
		t.Fatal("expected invalid integer error")
	}
}

func TestLoadFromEnvUsesApprovalTTL(t *testing.T) {
	env := requiredEnv()
	env["TURING_APPROVAL_TIMEOUT_MS"] = "75000"

	cfg, err := LoadFromMap(env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ApprovalTTLMS != 75000 {
		t.Fatalf("ApprovalTTLMS = %d, want 75000", cfg.ApprovalTTLMS)
	}
}

func TestLoadFromMapRejectsPlaintextKeyedRemoteEndpoint(t *testing.T) {
	env := requiredEnv()
	env["OPENAI_ENABLED"] = "true"
	env["OPENAI_BASE_URL"] = "http://host.docker.internal:8080/v1"

	_, err := LoadFromMap(env)
	if err == nil || !strings.Contains(err.Error(), "OPENAI_BASE_URL") {
		t.Fatalf("LoadFromMap error = %v, want keyed endpoint rejection", err)
	}
}

func TestLoadFromMapRequiresRemoteEgressSigningSecret(t *testing.T) {
	env := requiredEnv()
	delete(env, "TURING_EGRESS_SIGNING_SECRET")
	_, err := LoadFromMap(env)
	if err == nil || !strings.Contains(err.Error(), "TURING_EGRESS_SIGNING_SECRET") {
		t.Fatalf("LoadFromMap error = %v, want signing secret requirement", err)
	}
}

func TestLoadFromMapCanonicalizesKeyedEndpoint(t *testing.T) {
	env := requiredEnv()
	env["OPENAI_ENABLED"] = "true"
	env["OPENAI_BASE_URL"] = "HTTPS://Example.COM:443/v1/"

	cfg, err := LoadFromMap(env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OpenAIBaseURL != "https://example.com/v1" {
		t.Fatalf("OpenAIBaseURL = %q", cfg.OpenAIBaseURL)
	}
}

func TestLoadFromMapRejectsCredentialBearingDisabledEndpoint(t *testing.T) {
	env := requiredEnv()
	env["OPENAI_BASE_URL"] = "https://user:secret@example.com/v1"
	_, err := LoadFromMap(env)
	if err == nil || !strings.Contains(err.Error(), "OPENAI_BASE_URL") {
		t.Fatalf("LoadFromMap error = %v, want credential-bearing endpoint rejection", err)
	}

}

func TestLoadFromMapValidatesMaxConcurrentRunsWithinRuntimeBound(t *testing.T) {
	base := requiredEnv()
	for _, value := range []string{"0", "129", "2147483648"} {
		t.Run(value, func(t *testing.T) {
			env := make(map[string]string, len(base)+1)
			for key, item := range base {
				env[key] = item
			}
			env["TURING_MAX_CONCURRENT_RUNS_GENERAL"] = value
			_, err := LoadFromMap(env)
			if err == nil || !strings.Contains(err.Error(), "TURING_MAX_CONCURRENT_RUNS_GENERAL") {
				t.Fatalf("LoadFromMap max concurrent %s error = %v, want bounded validation", value, err)
			}
		})
	}
}

func TestLoadFromMapDefaultsAndValidatesAttendedReserveSlots(t *testing.T) {
	t.Run("defaults by concurrency", func(t *testing.T) {
		for _, tc := range []struct {
			maxRuns string
			want    int
		}{
			{maxRuns: "", want: 0},
			{maxRuns: "1", want: 0},
			{maxRuns: "2", want: 1},
			{maxRuns: "4", want: 1},
			{maxRuns: "8", want: 1},
		} {
			env := requiredEnv()
			if tc.maxRuns != "" {
				env["TURING_MAX_CONCURRENT_RUNS_GENERAL"] = tc.maxRuns
			}
			cfg, err := LoadFromMap(env)
			if err != nil {
				t.Fatalf("maxRuns=%q: LoadFromMap = %v", tc.maxRuns, err)
			}
			if cfg.AttendedReserveSlots != tc.want {
				t.Fatalf("maxRuns=%q: AttendedReserveSlots = %d, want %d", tc.maxRuns, cfg.AttendedReserveSlots, tc.want)
			}
		}
	})

	t.Run("explicit valid overrides", func(t *testing.T) {
		for _, tc := range []struct {
			maxRuns string
			reserve string
			want    int
		}{
			{maxRuns: "1", reserve: "0", want: 0},
			{maxRuns: "2", reserve: "0", want: 0},
			{maxRuns: "4", reserve: "2", want: 2},
			{maxRuns: "8", reserve: "7", want: 7},
		} {
			env := requiredEnv()
			env["TURING_MAX_CONCURRENT_RUNS_GENERAL"] = tc.maxRuns
			env["TURING_ATTENDED_RESERVE_SLOTS"] = tc.reserve
			cfg, err := LoadFromMap(env)
			if err != nil {
				t.Fatalf("maxRuns=%s reserve=%s: LoadFromMap = %v", tc.maxRuns, tc.reserve, err)
			}
			if cfg.AttendedReserveSlots != tc.want {
				t.Fatalf("maxRuns=%s reserve=%s: AttendedReserveSlots = %d, want %d", tc.maxRuns, tc.reserve, cfg.AttendedReserveSlots, tc.want)
			}
		}
	})

	t.Run("rejects out-of-range and malformed values", func(t *testing.T) {
		for _, tc := range []struct {
			maxRuns string
			reserve string
		}{
			{maxRuns: "1", reserve: "1"},
			{maxRuns: "2", reserve: "2"},
			{maxRuns: "4", reserve: "5"},
			{maxRuns: "4", reserve: "-1"},
			{maxRuns: "4", reserve: "abc"},
		} {
			env := requiredEnv()
			env["TURING_MAX_CONCURRENT_RUNS_GENERAL"] = tc.maxRuns
			env["TURING_ATTENDED_RESERVE_SLOTS"] = tc.reserve
			_, err := LoadFromMap(env)
			if err == nil || !strings.Contains(err.Error(), "TURING_ATTENDED_RESERVE_SLOTS") {
				t.Fatalf("maxRuns=%s reserve=%s: LoadFromMap error = %v, want TURING_ATTENDED_RESERVE_SLOTS validation error", tc.maxRuns, tc.reserve, err)
			}
		}
	})
}

func TestLoadFromMapValidatesJobMaxAttemptsWithinNoticeBound(t *testing.T) {
	env := requiredEnv()
	if _, err := LoadFromMap(env); err != nil {
		t.Fatalf("LoadFromMap default TURING_JOB_MAX_ATTEMPTS: %v", err)
	}

	env["TURING_JOB_MAX_ATTEMPTS"] = strconv.Itoa(runoutcome.MaxNoticeAttempts)
	if _, err := LoadFromMap(env); err != nil {
		t.Fatalf("LoadFromMap TURING_JOB_MAX_ATTEMPTS=%d: %v", runoutcome.MaxNoticeAttempts, err)
	}

	env["TURING_JOB_MAX_ATTEMPTS"] = strconv.Itoa(runoutcome.MaxNoticeAttempts + 1)
	_, err := LoadFromMap(env)
	if err == nil || !strings.Contains(err.Error(), "TURING_JOB_MAX_ATTEMPTS") {
		t.Fatalf("LoadFromMap TURING_JOB_MAX_ATTEMPTS=%d error = %v, want bounded validation", runoutcome.MaxNoticeAttempts+1, err)
	}

	env["TURING_JOB_MAX_ATTEMPTS"] = "0"
	_, err = LoadFromMap(env)
	if err == nil || !strings.Contains(err.Error(), "TURING_JOB_MAX_ATTEMPTS") {
		t.Fatalf("LoadFromMap TURING_JOB_MAX_ATTEMPTS=0 error = %v, want bounded validation", err)
	}
}

func TestLoadFromMapLoadsBoundedAdvertisedContextLimits(t *testing.T) {
	env := requiredEnv()
	env["OLLAMA_CONTEXT_WINDOW_TOKENS"] = "32768"
	env["OPENAI_CONTEXT_WINDOW_TOKENS"] = "128000"
	cfg, err := LoadFromMap(env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LocalContextWindowTokens != 32768 || cfg.OpenAIContextWindowTokens != 128000 {
		t.Fatalf("context limits = %d/%d", cfg.LocalContextWindowTokens, cfg.OpenAIContextWindowTokens)
	}
	env["OLLAMA_CONTEXT_WINDOW_TOKENS"] = "16777217"
	if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "OLLAMA_CONTEXT_WINDOW_TOKENS") {
		t.Fatalf("oversized context limit error = %v", err)
	}
}

func TestLoadFromMapRejectsZeroSharedRuntimeSettings(t *testing.T) {
	base := requiredEnv()
	for _, name := range []string{
		"TURING_JOB_TIMEOUT_MS",
		"TURING_MAX_TOOL_CALLS_PER_RUN",
	} {
		t.Run(name, func(t *testing.T) {
			env := cloneEnv(base)
			env[name] = "0"
			_, err := LoadFromMap(env)
			if err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("LoadFromMap %s=0 error = %v, want positive-value validation", name, err)
			}
		})
	}
}

func TestLoadFromMapRejectsSharedRuntimeDurationsOutsideTimeRange(t *testing.T) {
	base := requiredEnv()
	tooLarge := strconv.FormatInt(int64(math.MaxInt64/int64(time.Millisecond))+1, 10)
	for _, name := range []string{
		"TURING_JOB_TIMEOUT_MS",
	} {
		t.Run(name, func(t *testing.T) {
			env := cloneEnv(base)
			env[name] = tooLarge
			_, err := LoadFromMap(env)
			if err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("LoadFromMap %s=%s error = %v, want duration range validation", name, tooLarge, err)
			}
		})
	}
}

func requiredEnv() map[string]string {
	return map[string]string{
		"TURING_CLIENT_API_KEY":          "client-key",
		"TURING_RUNTIME_TOKEN":           "runtime-token",
		"TURING_APPROVAL_CONSUMER_TOKEN": "approval-consumer-token",
		"MCP_FILES_ENABLED":              "true",
		"TURING_APPROVAL_JWT_SECRET":     "approval-secret",
		"TURING_EGRESS_SIGNING_SECRET":   "egress-secret",
		"TURING_CURSOR_HMAC_SECRET":      strings.Repeat("ab", 32),
	}
}

func TestLoadFromMapRequiresCursorHMACSecret(t *testing.T) {
	env := requiredEnv()
	delete(env, "TURING_CURSOR_HMAC_SECRET")

	_, err := LoadFromMap(env)
	if err == nil || !strings.Contains(err.Error(), "TURING_CURSOR_HMAC_SECRET") {
		t.Fatalf("LoadFromMap error = %v, want missing cursor secret", err)
	}
}

func TestLoadFromMapValidatesCursorHMACSecret(t *testing.T) {
	for _, value := range []string{
		"not-hex",
		strings.Repeat("a", 63),
		strings.Repeat("A", 64),
		strings.Repeat("ab", 33),
	} {
		t.Run(value, func(t *testing.T) {
			env := requiredEnv()
			env["TURING_CURSOR_HMAC_SECRET"] = value
			_, err := LoadFromMap(env)
			if err == nil || !strings.Contains(err.Error(), "TURING_CURSOR_HMAC_SECRET") {
				t.Fatalf("LoadFromMap cursor secret %q error = %v", value, err)
			}
		})
	}

	env := requiredEnv()
	env["TURING_CURSOR_HMAC_SECRET"] = strings.Repeat("ab", 32)
	cfg, err := LoadFromMap(env)
	if err != nil {
		t.Fatalf("LoadFromMap valid cursor secret: %v", err)
	}
	var want [32]byte
	for i := range want {
		want[i] = 0xab
	}
	if cfg.CursorHMACKey != want {
		t.Fatalf("CursorHMACKey = %x, want %x", cfg.CursorHMACKey, want)
	}
}

func cloneEnv(source map[string]string) map[string]string {
	cloned := make(map[string]string, len(source))
	for key, value := range source {
		cloned[key] = value
	}
	return cloned
}

// A shared token would let a compromised approval consumer (mcp-files)
// present the runtime's own token and reach RuntimeService/SessionService —
// exactly the privilege escalation TUR-006 removes. This must fail at
// startup, not be discovered as an authorization bug later.
func TestLoadFromMapRejectsEqualRuntimeAndApprovalConsumerTokens(t *testing.T) {
	env := requiredEnv()
	env["TURING_APPROVAL_CONSUMER_TOKEN"] = env["TURING_RUNTIME_TOKEN"]
	_, err := LoadFromMap(env)
	if err == nil {
		t.Fatal("LoadFromMap accepted equal runtime and approval-consumer tokens")
	}
	if !strings.Contains(err.Error(), "TURING_RUNTIME_TOKEN") || !strings.Contains(err.Error(), "TURING_APPROVAL_CONSUMER_TOKEN") {
		t.Fatalf("error = %v, want it to name both variables", err)
	}
}

func TestLoadFromMapRequiresRuntimeAndApprovalConsumerTokens(t *testing.T) {
	for _, name := range []string{"TURING_RUNTIME_TOKEN", "TURING_APPROVAL_CONSUMER_TOKEN"} {
		t.Run(name, func(t *testing.T) {
			env := requiredEnv()
			delete(env, name)
			_, err := LoadFromMap(env)
			if err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("LoadFromMap without %s error = %v, want it named", name, err)
			}
		})
	}
}

func TestLoadFromMapValidatesChannelGatewayTokenAndSlackSocketMode(t *testing.T) {
	env := requiredEnv()
	env["TURING_CHANNEL_GATEWAY_TOKEN"] = env["TURING_RUNTIME_TOKEN"]
	if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "TURING_CHANNEL_GATEWAY_TOKEN") {
		t.Fatalf("equal channel-gateway and runtime token err = %v, want error", err)
	}

	env = requiredEnv()
	env["TURING_CHANNEL_GATEWAY_TOKEN"] = env["TURING_APPROVAL_CONSUMER_TOKEN"]
	if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "TURING_CHANNEL_GATEWAY_TOKEN") {
		t.Fatalf("equal channel-gateway and approval-consumer token err = %v, want error", err)
	}

	env = requiredEnv()
	env["TURING_SLACK_SOCKET_MODE_ENABLED"] = "true"
	delete(env, "TURING_INTEGRATION_KEY")
	if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "TURING_INTEGRATION_KEY") {
		t.Fatalf("slack socket mode without integration key err = %v, want error", err)
	}

	env = requiredEnv()
	env["TURING_TELEGRAM_POLLING_ENABLED"] = "true"
	delete(env, "TURING_INTEGRATION_KEY")
	if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "TURING_INTEGRATION_KEY") {
		t.Fatalf("telegram polling without integration key err = %v, want error", err)
	}

	env = requiredEnv()
	env["TURING_WHATSAPP_ENABLED"] = "true"
	delete(env, "TURING_INTEGRATION_KEY")
	if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "TURING_INTEGRATION_KEY") {
		t.Fatalf("whatsapp without integration key err = %v, want error", err)
	}

	env = requiredEnv()
	env["TURING_TEAMS_ENABLED"] = "true"
	delete(env, "TURING_INTEGRATION_KEY")
	if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "TURING_INTEGRATION_KEY") {
		t.Fatalf("teams without integration key err = %v, want error", err)
	}

	env = requiredEnv()
	env["TURING_CHANNEL_GATEWAY_TOKEN"] = "distinct-channel-gateway-token"
	env["TURING_SLACK_SOCKET_MODE_ENABLED"] = "true"
	env["TURING_TELEGRAM_POLLING_ENABLED"] = "true"
	env["TURING_WHATSAPP_ENABLED"] = "true"
	env["TURING_TEAMS_ENABLED"] = "true"
	env["TURING_INTEGRATION_KEY"] = strings.Repeat("ab", 32)
	cfg, err := LoadFromMap(env)
	if err != nil {
		t.Fatalf("valid channel config failed: %v", err)
	}
	if cfg.ChannelGatewayToken != "distinct-channel-gateway-token" ||
		!cfg.SlackSocketModeEnabled || !cfg.TelegramPollingEnabled ||
		!cfg.WhatsAppEnabled || !cfg.TeamsEnabled {
		t.Fatalf("parsed channel config = %+v", cfg)
	}
}

// MCP_FILES_ENABLED replaces MCP_FILES_TOKEN_GENERAL as the orchestrator's
// only signal for whether mcp-files is provisioned: the orchestrator never
// calls mcp-files itself, so it must never hold that bearer token, only
// whether Compose considers it configured.
func TestLoadFromMapRequiresExplicitFilesMCPEnabled(t *testing.T) {
	env := requiredEnv()
	delete(env, "MCP_FILES_ENABLED")
	if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "MCP_FILES_ENABLED") {
		t.Fatalf("LoadFromMap without MCP_FILES_ENABLED error = %v, want it named", err)
	}

	env = requiredEnv()
	env["MCP_FILES_ENABLED"] = "yes"
	if _, err := LoadFromMap(env); err == nil {
		t.Fatal("LoadFromMap accepted a non-boolean MCP_FILES_ENABLED")
	}

	env = requiredEnv()
	env["MCP_FILES_ENABLED"] = "false"
	cfg, err := LoadFromMap(env)
	if err != nil {
		t.Fatalf("LoadFromMap rejected MCP_FILES_ENABLED=false: %v", err)
	}
	if cfg.FilesMCPEnabled {
		t.Fatal("FilesMCPEnabled = true, want false")
	}
}

// OPENAI_ENABLED is optional (default false, matching the previous optional
// OPENAI_API_KEY), but any set value must be an explicit boolean.
func TestLoadFromMapParsesOptionalOpenAIEnabled(t *testing.T) {
	cfg, err := LoadFromMap(requiredEnv())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OpenAIEnabled {
		t.Fatal("OpenAIEnabled defaulted to true with OPENAI_ENABLED unset")
	}

	env := requiredEnv()
	env["OPENAI_ENABLED"] = "true"
	cfg, err = LoadFromMap(env)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.OpenAIEnabled {
		t.Fatal("OpenAIEnabled = false, want true")
	}

	env = requiredEnv()
	env["OPENAI_ENABLED"] = "1"
	if _, err := LoadFromMap(env); err == nil {
		t.Fatal("LoadFromMap accepted a non-boolean OPENAI_ENABLED")
	}
}

// Delegation stays off unless the install turns it on, and a value that is
// not an explicit boolean fails startup rather than guessing either way.
func TestLoadFromMapParsesAgentTeamEnabled(t *testing.T) {
	cfg, err := LoadFromMap(requiredEnv())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AgentTeamEnabled {
		t.Fatal("AgentTeamEnabled defaulted to true with TURING_AGENT_TEAM_ENABLED unset")
	}

	env := requiredEnv()
	env["TURING_AGENT_TEAM_ENABLED"] = "true"
	cfg, err = LoadFromMap(env)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.AgentTeamEnabled {
		t.Fatal("AgentTeamEnabled = false, want true")
	}

	env = requiredEnv()
	env["TURING_AGENT_TEAM_ENABLED"] = "yes"
	if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "TURING_AGENT_TEAM_ENABLED") {
		t.Fatalf("LoadFromMap(yes) error = %v, want one naming TURING_AGENT_TEAM_ENABLED", err)
	}
}

// A task waiting for the user's consent is held only by the claim, so the
// queue bound, applied by the recovery loop, is all that ends one nobody
// answers; with the team on neither may be switched off.
func TestLoadFromMapRefusesAnUnboundedQueueWithTheTeamOn(t *testing.T) {
	for _, name := range []string{"TURING_QUEUE_MAX_WAIT_MS", "TURING_JOB_REAPER_INTERVAL_MS"} {
		env := requiredEnv()
		env["TURING_AGENT_TEAM_ENABLED"] = "true"
		env[name] = "0"
		if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), name) {
			t.Fatalf("LoadFromMap(%s=0) error = %v, want one naming it", name, err)
		}
		env["TURING_AGENT_TEAM_ENABLED"] = "false"
		if _, err := LoadFromMap(env); err != nil {
			t.Fatalf("%s=0 with the team off was refused: %v", name, err)
		}
	}
}

func TestLoadFromMapParsesMaxDelegationsPerRun(t *testing.T) {
	cfg, err := LoadFromMap(requiredEnv())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MaxDelegationsPerRun != 3 {
		t.Fatalf("MaxDelegationsPerRun = %d, want the default 3", cfg.MaxDelegationsPerRun)
	}
	env := requiredEnv()
	env["TURING_MAX_DELEGATIONS_PER_RUN"] = "5"
	if cfg, err = LoadFromMap(env); err != nil || cfg.MaxDelegationsPerRun != 5 {
		t.Fatalf("MaxDelegationsPerRun = %d, %v; want 5", cfg.MaxDelegationsPerRun, err)
	}
	for _, invalid := range []string{"0", "-1", "three"} {
		env["TURING_MAX_DELEGATIONS_PER_RUN"] = invalid
		if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "TURING_MAX_DELEGATIONS_PER_RUN") {
			t.Fatalf("LoadFromMap(%q) error = %v, want one naming TURING_MAX_DELEGATIONS_PER_RUN", invalid, err)
		}
	}
}

func TestLoadFromMapParsesDelegationResultMaxBytes(t *testing.T) {
	cfg, err := LoadFromMap(requiredEnv())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DelegationResultMaxBytes != 8192 {
		t.Fatalf("DelegationResultMaxBytes = %d, want the default 8192", cfg.DelegationResultMaxBytes)
	}
	env := requiredEnv()
	env["TURING_DELEGATION_RESULT_MAX_BYTES"] = "4096"
	if cfg, err = LoadFromMap(env); err != nil || cfg.DelegationResultMaxBytes != 4096 {
		t.Fatalf("DelegationResultMaxBytes = %d, %v; want 4096", cfg.DelegationResultMaxBytes, err)
	}
	for _, invalid := range []string{"0", "-1", "eight"} {
		env["TURING_DELEGATION_RESULT_MAX_BYTES"] = invalid
		if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "TURING_DELEGATION_RESULT_MAX_BYTES") {
			t.Fatalf("LoadFromMap(%q) error = %v, want one naming TURING_DELEGATION_RESULT_MAX_BYTES", invalid, err)
		}
	}
}

// Every specialist's result, cut to its cap, has to fit in the one frame a
// join is shown to a model in, so that the per-result cut is the only cut. A
// product that would not fit is refused rather than cut silently.
func TestLoadFromMapRefusesDelegationResultsThatCannotFitOneFrame(t *testing.T) {
	for _, test := range []struct {
		maxDelegations, resultMaxBytes string
		fits                           bool
	}{
		{"3", "8192", true},
		{"7", "8192", true}, // 7 × 9 KiB + 1 KiB is exactly 64 KiB
		{"8", "8192", false},
		{"3", "20000", true},
		{"3", "21000", false},
		// Values that would overflow a naive product are refused, not wrapped
		// into a pass.
		{"3", "9223372036854775807", false},
		{"9223372036854775807", "1", false},
	} {
		env := requiredEnv()
		env["TURING_MAX_DELEGATIONS_PER_RUN"] = test.maxDelegations
		env["TURING_DELEGATION_RESULT_MAX_BYTES"] = test.resultMaxBytes
		_, err := LoadFromMap(env)
		if test.fits && err != nil {
			t.Fatalf("%s × %s: %v, want it accepted", test.maxDelegations, test.resultMaxBytes, err)
		}
		if !test.fits && (err == nil || !strings.Contains(err.Error(), "TURING_DELEGATION_RESULT_MAX_BYTES") ||
			!strings.Contains(err.Error(), "TURING_MAX_DELEGATIONS_PER_RUN")) {
			t.Fatalf("%s × %s: err = %v, want a refusal naming both settings", test.maxDelegations, test.resultMaxBytes, err)
		}
	}
}

// The orchestrator's Config type must never carry OPENAI_API_KEY or
// MCP_SYSTEM_TOKEN_GENERAL/MCP_FILES_TOKEN_GENERAL: those secrets belong only
// to the processes that actually call OpenAI or the MCP servers. Setting them
// here must have no effect and must not be required.
func TestLoadFromMapNeverRequiresOrCarriesRemovedProviderSecrets(t *testing.T) {
	cfg, err := LoadFromMap(requiredEnv())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OpenAIEnabled {
		t.Fatal("OpenAIEnabled = true without OPENAI_ENABLED or OPENAI_API_KEY set")
	}

	env := requiredEnv()
	env["OPENAI_API_KEY"] = "sk-should-not-be-read"
	env["MCP_SYSTEM_TOKEN_GENERAL"] = "system-token-should-not-be-read"
	env["MCP_FILES_TOKEN_GENERAL"] = "files-token-should-not-be-read"
	cfg, err = LoadFromMap(env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OpenAIEnabled {
		t.Fatal("setting OPENAI_API_KEY alone must not enable OpenAI; only OPENAI_ENABLED may")
	}
}

// The integration key is optional: an existing install that has never run the
// updated init.sh still starts, and only connecting an account is refused.
func TestLoadFromMapLeavesTheIntegrationKeyOptional(t *testing.T) {
	cfg, err := LoadFromMap(baseIntegrationEnv(nil))
	if err != nil {
		t.Fatalf("LoadFromMap returned error: %v", err)
	}
	if cfg.IntegrationKey != "" {
		t.Fatalf("IntegrationKey = %q, want empty", cfg.IntegrationKey)
	}
}

func TestLoadFromMapDefaultsAndOverridesSkillsRoot(t *testing.T) {
	cfg, err := LoadFromMap(requiredEnv())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SkillsRoot != "/skills" {
		t.Fatalf("SkillsRoot = %q, want /skills", cfg.SkillsRoot)
	}
	env := requiredEnv()
	env["SKILLS_ROOT"] = "/tmp/test-skills"
	cfg, err = LoadFromMap(env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SkillsRoot != "/tmp/test-skills" {
		t.Fatalf("SkillsRoot = %q", cfg.SkillsRoot)
	}
	env["SKILLS_ROOT"] = "relative/skills"
	if _, err := LoadFromMap(env); err == nil {
		t.Fatal("relative SKILLS_ROOT was accepted")
	}
}

func TestLoadFromMapDefaultsAndOverridesTeamRoot(t *testing.T) {
	cfg, err := LoadFromMap(requiredEnv())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TeamRoot != "/team" {
		t.Fatalf("TeamRoot = %q, want /team", cfg.TeamRoot)
	}
	env := requiredEnv()
	env["TEAM_ROOT"] = "/tmp/test-team"
	cfg, err = LoadFromMap(env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TeamRoot != "/tmp/test-team" {
		t.Fatalf("TeamRoot = %q", cfg.TeamRoot)
	}
	for _, invalid := range []string{"relative/team", "/tmp/../team", "/tmp/team/"} {
		env["TEAM_ROOT"] = invalid
		if _, err := LoadFromMap(env); err == nil {
			t.Fatalf("TEAM_ROOT %q was accepted", invalid)
		}
	}
}

// A key that is present but the wrong shape fails at startup, not while
// somebody is pasting a token into the connect dialog.
func TestLoadFromMapRejectsAMalformedIntegrationKey(t *testing.T) {
	for _, bad := range []string{"not-hex", strings.Repeat("a", 32), strings.Repeat("a", 63)} {
		_, err := LoadFromMap(baseIntegrationEnv(map[string]string{"TURING_INTEGRATION_KEY": bad}))
		if err == nil {
			t.Fatalf("LoadFromMap accepted TURING_INTEGRATION_KEY = %q", bad)
		}
		if !strings.Contains(err.Error(), "TURING_INTEGRATION_KEY") {
			t.Fatalf("error = %v, want it to name the variable", err)
		}
	}

	cfg, err := LoadFromMap(baseIntegrationEnv(map[string]string{
		"TURING_INTEGRATION_KEY": strings.Repeat("ab", 32),
	}))
	if err != nil {
		t.Fatalf("LoadFromMap rejected a valid key: %v", err)
	}
	if cfg.IntegrationKey != strings.Repeat("ab", 32) {
		t.Fatalf("IntegrationKey = %q, want it carried through", cfg.IntegrationKey)
	}
}

func baseIntegrationEnv(extra map[string]string) map[string]string {
	env := map[string]string{
		"TURING_CLIENT_API_KEY":          "client-key",
		"TURING_RUNTIME_TOKEN":           "runtime-token",
		"TURING_APPROVAL_CONSUMER_TOKEN": "approval-consumer-token",
		"MCP_FILES_ENABLED":              "true",
		"TURING_APPROVAL_JWT_SECRET":     "approval-secret",
		"TURING_EGRESS_SIGNING_SECRET":   "egress-secret",
		"TURING_CURSOR_HMAC_SECRET":      strings.Repeat("ab", 32),
	}
	for key, value := range extra {
		env[key] = value
	}
	return env
}

// The scheduler is the one thing in this process that creates work nobody
// asked for, so "off" has to be expressible and has to be the literal 0.
func TestAutomationTickDefaultsAndAcceptsZeroAsOff(t *testing.T) {
	cfg, err := LoadFromMap(requiredEnv())
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.AutomationTickMS != 30000 {
		t.Fatalf("default automation tick = %d, want 30000", cfg.AutomationTickMS)
	}

	env := requiredEnv()
	env["TURING_AUTOMATION_TICK_MS"] = "0"
	cfg, err = LoadFromMap(env)
	if err != nil {
		t.Fatalf("load with tick 0: %v", err)
	}
	if cfg.AutomationTickMS != 0 {
		t.Fatalf("automation tick = %d, want 0 to mean off", cfg.AutomationTickMS)
	}

	env = requiredEnv()
	env["TURING_AUTOMATION_TICK_MS"] = "soon"
	if _, err := LoadFromMap(env); err == nil {
		t.Fatal("a non-integer automation tick was accepted")
	}

	env = requiredEnv()
	env["TURING_AUTOMATION_TICK_MS"] = "-1"
	if _, err := LoadFromMap(env); err == nil {
		t.Fatal("a negative automation tick was accepted")
	}
}

// The vault mounts in the SKILLS_ROOT mold: one name, one variable, and a
// clean absolute path or nothing. The old MEMORY_VAULT_ROOT spelling is gone
// rather than aliased — an install that still sets it must be told by the
// default landing on /memory, not silently obeyed at a second name.
func TestLoadFromMapDefaultsAndOverridesMemoryRoot(t *testing.T) {
	cfg, err := LoadFromMap(requiredEnv())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MemoryRoot != "/memory" {
		t.Fatalf("MemoryRoot = %q, want /memory", cfg.MemoryRoot)
	}

	env := requiredEnv()
	env["MEMORY_ROOT"] = "/srv/test-memory"
	cfg, err = LoadFromMap(env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MemoryRoot != "/srv/test-memory" {
		t.Fatalf("MemoryRoot = %q, want the absolute override", cfg.MemoryRoot)
	}

	for _, bad := range []string{"relative/memory", "memory", "", "/srv/../memory", "/srv/memory/", "/srv//memory", "/srv/./memory"} {
		env := requiredEnv()
		env["MEMORY_ROOT"] = bad
		cfg, err := LoadFromMap(env)
		if bad == "" {
			// An explicitly empty value is the unset case: the default stands.
			if err != nil || cfg.MemoryRoot != "/memory" {
				t.Fatalf("empty MEMORY_ROOT = %q err=%v, want the /memory default", cfg.MemoryRoot, err)
			}
			continue
		}
		if err == nil {
			t.Fatalf("LoadFromMap accepted MEMORY_ROOT = %q", bad)
		}
		if !strings.Contains(err.Error(), "MEMORY_ROOT") {
			t.Fatalf("error = %v, want it to name MEMORY_ROOT", err)
		}
	}
}

// MEMORY_VAULT_ROOT is not a second spelling of the same setting; it is not a
// setting at all.
func TestLoadFromMapIgnoresTheRetiredMemoryVaultRootVariable(t *testing.T) {
	env := requiredEnv()
	env["MEMORY_VAULT_ROOT"] = "/somewhere/else"
	cfg, err := LoadFromMap(env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MemoryRoot != "/memory" {
		t.Fatalf("MemoryRoot = %q, want the retired variable to have no effect", cfg.MemoryRoot)
	}
}

// TUR-010's bounds. Zero is legal and turns a bound off, which is why they use
// the nonnegative parser rather than the positive one every other duration
// uses — and why that has to be pinned rather than assumed.
func TestLoadFromMapReadsQueueWaitPolicy(t *testing.T) {
	env := requiredEnv()
	cfg, err := LoadFromMap(env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.QueueMaxWaitMS != defaultQueueMaxWaitMS {
		t.Fatalf("default TURING_QUEUE_MAX_WAIT_MS = %d, want %d", cfg.QueueMaxWaitMS, defaultQueueMaxWaitMS)
	}
	if cfg.QueueNoWorkerTimeoutMS != defaultQueueNoWorkerTimeoutMS {
		t.Fatalf("default TURING_QUEUE_NO_WORKER_TIMEOUT_MS = %d, want %d",
			cfg.QueueNoWorkerTimeoutMS, defaultQueueNoWorkerTimeoutMS)
	}
	if cfg.QueueTimeoutPolicy != string(runoutcome.QueueTimeoutPolicyFail) {
		t.Fatalf("default TURING_QUEUE_TIMEOUT_POLICY = %q, want %q",
			cfg.QueueTimeoutPolicy, runoutcome.QueueTimeoutPolicyFail)
	}

	env["TURING_QUEUE_MAX_WAIT_MS"] = "0"
	env["TURING_QUEUE_NO_WORKER_TIMEOUT_MS"] = "0"
	env["TURING_QUEUE_TIMEOUT_POLICY"] = string(runoutcome.QueueTimeoutPolicyCancel)
	cfg, err = LoadFromMap(env)
	if err != nil {
		t.Fatalf("zero bounds were refused: %v", err)
	}
	if cfg.QueueMaxWaitMS != 0 || cfg.QueueNoWorkerTimeoutMS != 0 {
		t.Fatalf("disabled bounds = %d/%d, want 0/0", cfg.QueueMaxWaitMS, cfg.QueueNoWorkerTimeoutMS)
	}
	if cfg.QueueTimeoutPolicy != string(runoutcome.QueueTimeoutPolicyCancel) {
		t.Fatalf("policy = %q, want %q", cfg.QueueTimeoutPolicy, runoutcome.QueueTimeoutPolicyCancel)
	}
}

func TestLoadFromMapRejectsUnusableQueueWaitPolicy(t *testing.T) {
	for name, value := range map[string]string{
		"TURING_QUEUE_MAX_WAIT_MS":          strconv.Itoa(maxQueueWaitMS + 1),
		"TURING_QUEUE_NO_WORKER_TIMEOUT_MS": strconv.Itoa(maxQueueWaitMS + 1),
		"TURING_QUEUE_TIMEOUT_POLICY":       "pause",
	} {
		env := requiredEnv()
		env[name] = value
		if _, err := LoadFromMap(env); err == nil {
			t.Fatalf("LoadFromMap accepted %s = %q", name, value)
		} else if !strings.Contains(err.Error(), name) {
			t.Fatalf("error for %s = %v, want it to name the variable", name, err)
		}
	}
	// A negative bound is not "off"; the shared integer parser refuses it.
	env := requiredEnv()
	env["TURING_QUEUE_MAX_WAIT_MS"] = "-1"
	if _, err := LoadFromMap(env); err == nil {
		t.Fatal("LoadFromMap accepted a negative queue bound")
	}
}

func TestLoadFromMapReadsTheLocalModel(t *testing.T) {
	load := func(extra map[string]string) Config {
		t.Helper()
		env := requiredEnv()
		for key, value := range extra {
			env[key] = value
		}
		cfg, err := LoadFromMap(env)
		if err != nil {
			t.Fatal(err)
		}
		return cfg
	}
	for name, extra := range map[string]map[string]string{
		"default": {},
		"empty":   {"TURING_LOCAL_MODEL": "", "OLLAMA_MODEL": "", "TURING_LOCAL_CONTEXT_WINDOW_TOKENS": "", "OLLAMA_CONTEXT_WINDOW_TOKENS": ""},
	} {
		if cfg := load(extra); cfg.LocalModel != "qwen2.5:7b" || cfg.LocalContextWindowTokens != 32768 || len(cfg.DeprecatedKeys) != 0 {
			t.Fatalf("%s: local model = %q/%d, deprecated %q", name, cfg.LocalModel, cfg.LocalContextWindowTokens, cfg.DeprecatedKeys)
		}
	}
	cfg := load(map[string]string{"OLLAMA_MODEL": "llama3.2", "OLLAMA_CONTEXT_WINDOW_TOKENS": "16384"})
	want := []string{
		"OLLAMA_MODEL is deprecated; set TURING_LOCAL_MODEL instead",
		"OLLAMA_CONTEXT_WINDOW_TOKENS is deprecated; set TURING_LOCAL_CONTEXT_WINDOW_TOKENS instead",
	}
	if cfg.LocalModel != "llama3.2" || cfg.LocalContextWindowTokens != 16384 || strings.Join(cfg.DeprecatedKeys, "|") != strings.Join(want, "|") {
		t.Fatalf("old names: %q/%d, deprecated %q", cfg.LocalModel, cfg.LocalContextWindowTokens, cfg.DeprecatedKeys)
	}
	cfg = load(map[string]string{
		"OLLAMA_MODEL": "llama3.2", "TURING_LOCAL_MODEL": "deepseek-chat",
		"OLLAMA_CONTEXT_WINDOW_TOKENS": "16384", "TURING_LOCAL_CONTEXT_WINDOW_TOKENS": "65536",
	})
	if cfg.LocalModel != "deepseek-chat" || cfg.LocalContextWindowTokens != 65536 || len(cfg.DeprecatedKeys) != 0 {
		t.Fatalf("both names: %q/%d, deprecated %q", cfg.LocalModel, cfg.LocalContextWindowTokens, cfg.DeprecatedKeys)
	}
	env := requiredEnv()
	env["TURING_LOCAL_CONTEXT_WINDOW_TOKENS"] = "16777217"
	if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "TURING_LOCAL_CONTEXT_WINDOW_TOKENS") {
		t.Fatalf("oversized window error = %v, want one naming the key read", err)
	}
}

func TestLoadFromMapParsesMCPClientEraAndTasksFlag(t *testing.T) {
	cfg, err := LoadFromMap(requiredEnv())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MCPClientEra != "legacy" || cfg.MCPTasksEnabled {
		t.Fatalf("defaults = (%q, %v), want (legacy, false)", cfg.MCPClientEra, cfg.MCPTasksEnabled)
	}

	env := requiredEnv()
	env["TURING_MCP_CLIENT_ERA"] = "dual"
	env["TURING_MCP_TASKS_ENABLED"] = "true"
	env["TURING_INTEGRATION_KEY"] = strings.Repeat("ab", 32)
	cfg, err = LoadFromMap(env)
	if err != nil || cfg.MCPClientEra != "dual" || !cfg.MCPTasksEnabled {
		t.Fatalf("dual+tasks+key = (%q, %v, %v)", cfg.MCPClientEra, cfg.MCPTasksEnabled, err)
	}

	// TURING_MCP_TASKS_ENABLED requires TURING_INTEGRATION_KEY so task handles stay sealed.
	env = requiredEnv()
	env["TURING_MCP_CLIENT_ERA"] = "dual"
	env["TURING_MCP_TASKS_ENABLED"] = "true"
	env["TURING_INTEGRATION_KEY"] = ""
	if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "TURING_INTEGRATION_KEY") {
		t.Fatalf("tasks without integration key error = %v, want refusal naming TURING_INTEGRATION_KEY", err)
	}

	// TURING_MCP_TASKS_ENABLED requires dual era.
	env = requiredEnv()
	env["TURING_MCP_CLIENT_ERA"] = "legacy"
	env["TURING_MCP_TASKS_ENABLED"] = "true"
	env["TURING_INTEGRATION_KEY"] = strings.Repeat("ab", 32)
	if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "TURING_MCP_TASKS_ENABLED") {
		t.Fatalf("tasks with legacy era error = %v, want refusal", err)
	}

	// Invalid era refused.
	env = requiredEnv()
	env["TURING_MCP_CLIENT_ERA"] = "modern"
	if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "TURING_MCP_CLIENT_ERA") {
		t.Fatalf("invalid era error = %v, want refusal", err)
	}

	// TURING_MCP_DEFERRED_RESULTS_ENABLED defaults false with 30m timeout.
	if cfg.MCPDeferredResultsEnabled || cfg.MCPDeferredTimeoutMS != 30*60*1000 {
		t.Fatalf("deferred defaults = (%v, %d), want (false, %d)", cfg.MCPDeferredResultsEnabled, cfg.MCPDeferredTimeoutMS, 30*60*1000)
	}

	// Deferred results require TURING_MCP_TASKS_ENABLED=true.
	env = requiredEnv()
	env["TURING_MCP_CLIENT_ERA"] = "dual"
	env["TURING_INTEGRATION_KEY"] = strings.Repeat("ab", 32)
	env["TURING_MCP_DEFERRED_RESULTS_ENABLED"] = "true"
	if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "TURING_MCP_DEFERRED_RESULTS_ENABLED") {
		t.Fatalf("deferred without tasks error = %v, want refusal", err)
	}

	// Deferred results + tasks + dual + key succeeds, and respects bounds up to 24h.
	env["TURING_MCP_TASKS_ENABLED"] = "true"
	env["TURING_MCP_DEFERRED_TIMEOUT_MS"] = "86400000"
	cfg, err = LoadFromMap(env)
	if err != nil || !cfg.MCPDeferredResultsEnabled || cfg.MCPDeferredTimeoutMS != 86400000 {
		t.Fatalf("deferred valid config = (%v, %d, %v)", cfg.MCPDeferredResultsEnabled, cfg.MCPDeferredTimeoutMS, err)
	}
	if cfg.MCPElicitationEnabled {
		t.Fatalf("TURING_MCP_ELICITATION_ENABLED should default to false")
	}

	// TURING_MCP_ELICITATION_ENABLED requires dual era and TURING_INTEGRATION_KEY.
	envElicit := requiredEnv()
	envElicit["TURING_MCP_ELICITATION_ENABLED"] = "true"
	envElicit["TURING_INTEGRATION_KEY"] = strings.Repeat("ab", 32)
	if _, err := LoadFromMap(envElicit); err == nil || !strings.Contains(err.Error(), "TURING_MCP_ELICITATION_ENABLED") {
		t.Fatalf("elicitation with legacy era error = %v, want refusal", err)
	}
	envElicit = requiredEnv()
	envElicit["TURING_MCP_CLIENT_ERA"] = "dual"
	envElicit["TURING_MCP_ELICITATION_ENABLED"] = "true"
	if _, err := LoadFromMap(envElicit); err == nil || !strings.Contains(err.Error(), "TURING_INTEGRATION_KEY") {
		t.Fatalf("elicitation without integration key error = %v, want refusal", err)
	}
	envElicit["TURING_INTEGRATION_KEY"] = strings.Repeat("ab", 32)
	cfgElicit, err := LoadFromMap(envElicit)
	if err != nil || !cfgElicit.MCPElicitationEnabled || cfgElicit.MCPURLElicitationEnabled {
		t.Fatalf("elicitation valid config = (%v, %v, %v), want (true, false, nil)", cfgElicit.MCPElicitationEnabled, cfgElicit.MCPURLElicitationEnabled, err)
	}

	// TURING_MCP_URL_ELICITATION_ENABLED requires TURING_MCP_ELICITATION_ENABLED=true.
	envURLElicit := requiredEnv()
	envURLElicit["TURING_MCP_CLIENT_ERA"] = "dual"
	envURLElicit["TURING_INTEGRATION_KEY"] = strings.Repeat("ab", 32)
	envURLElicit["TURING_MCP_URL_ELICITATION_ENABLED"] = "true"
	if _, err := LoadFromMap(envURLElicit); err == nil || !strings.Contains(err.Error(), "TURING_MCP_URL_ELICITATION_ENABLED") {
		t.Fatalf("url elicitation without form elicitation error = %v, want refusal", err)
	}
	envURLElicit["TURING_MCP_ELICITATION_ENABLED"] = "true"
	cfgURLElicit, err := LoadFromMap(envURLElicit)
	if err != nil || !cfgURLElicit.MCPElicitationEnabled || !cfgURLElicit.MCPURLElicitationEnabled {
		t.Fatalf("url elicitation valid config = (%v, %v, %v), want (true, true, nil)", cfgURLElicit.MCPElicitationEnabled, cfgURLElicit.MCPURLElicitationEnabled, err)
	}

	// Above 24h refused.
	env["TURING_MCP_DEFERRED_TIMEOUT_MS"] = "86400001"
	if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "TURING_MCP_DEFERRED_TIMEOUT_MS") {
		t.Fatalf("deferred timeout >24h error = %v, want refusal", err)
	}
}

func TestLoadFromMapValidatesToolEvidencePolicy(t *testing.T) {
	cfg, err := LoadFromMap(requiredEnv())
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.ToolEvidenceAllowlist) != 4 || cfg.ToolEvidenceMaxBytes != 8192 {
		t.Fatalf("defaults = (%v, %d), want 4 default tools and 8192 bytes", cfg.ToolEvidenceAllowlist, cfg.ToolEvidenceMaxBytes)
	}

	env := requiredEnv()
	env["TURING_TOOL_EVIDENCE_ALLOWLIST"] = "web.fetch, files/files.read"
	env["TURING_TOOL_EVIDENCE_MAX_BYTES"] = "4096"
	cfg, err = LoadFromMap(env)
	if err != nil {
		t.Fatalf("valid custom allowlist: %v", err)
	}
	if len(cfg.ToolEvidenceAllowlist) != 2 || cfg.ToolEvidenceMaxBytes != 4096 {
		t.Fatalf("custom = (%v, %d), want 2 tools and 4096 bytes", cfg.ToolEvidenceAllowlist, cfg.ToolEvidenceMaxBytes)
	}

	env["TURING_TOOL_EVIDENCE_ALLOWLIST"] = "none"
	cfg, err = LoadFromMap(env)
	if err != nil || len(cfg.ToolEvidenceAllowlist) != 0 {
		t.Fatalf("none allowlist = (%v, %v), want empty slice", cfg.ToolEvidenceAllowlist, err)
	}

	for _, bad := range []string{"files/files.update", "integrations/gmail.get_message", "memory/memory.remember"} {
		env := requiredEnv()
		env["TURING_TOOL_EVIDENCE_ALLOWLIST"] = bad
		if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "TURING_TOOL_EVIDENCE_ALLOWLIST") {
			t.Fatalf("accepted forbidden allowlist %q: err=%v", bad, err)
		}
	}

	env = requiredEnv()
	env["TURING_TOOL_EVIDENCE_MAX_BYTES"] = "16385"
	if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), "TURING_TOOL_EVIDENCE_MAX_BYTES") {
		t.Fatalf("accepted oversized TURING_TOOL_EVIDENCE_MAX_BYTES: err=%v", err)
	}
}
