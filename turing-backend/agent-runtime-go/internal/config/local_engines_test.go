package config

import (
	"strings"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
)

func TestLoadFromEnvPrimaryDS4DefaultsAndOverrides(t *testing.T) {
	cfg, err := LoadFromEnv(mapEnv(map[string]string{
		"TURING_RUNTIME_TOKEN": "internal",
		"TURING_LOCAL_ENGINE":  "ds4",
	}))
	if err != nil {
		t.Fatalf("LoadFromEnv(ds4 defaults) failed: %v", err)
	}
	if cfg.LocalEngine != llm.LocalEngineDS4 ||
		cfg.LocalEngineURL != "http://host.docker.internal:8000/v1" ||
		cfg.LocalModel != "deepseek-chat" ||
		cfg.LocalEngineLabel != "ds4" ||
		cfg.DefaultLocalEngineID() != "ds4" {
		t.Fatalf("unexpected ds4 defaults: %+v", cfg)
	}
	if len(cfg.LocalEngines) != 1 || !cfg.LocalEngines[0].IsDefault || cfg.LocalEngines[0].EngineID != "ds4" {
		t.Fatalf("LocalEngines = %+v, want single default ds4", cfg.LocalEngines)
	}
	if cfg.OllamaKeepAlive != "" {
		t.Fatalf("OllamaKeepAlive = %q, want empty when no Ollama engine is configured", cfg.OllamaKeepAlive)
	}

	// Custom API key and DS4-specific fallbacks work when TURING_LOCAL_* is unset.
	cfg, err = LoadFromEnv(mapEnv(map[string]string{
		"TURING_RUNTIME_TOKEN":             "internal",
		"TURING_LOCAL_ENGINE":              "ds4",
		"TURING_DS4_URL":                   "http://127.0.0.1:8080/v1/",
		"TURING_DS4_MODEL":                 "deepseek-v4-flash",
		"TURING_DS4_API_KEY":               "ds4-secret",
		"TURING_DS4_CONTEXT_WINDOW_TOKENS": "65536",
		"TURING_DS4_MAX_OUTPUT_TOKENS":     "4096",
		"TURING_DS4_VISION_ENABLED":        "true",
	}))
	if err != nil {
		t.Fatalf("LoadFromEnv(ds4 overrides) failed: %v", err)
	}
	if cfg.LocalEngineURL != "http://127.0.0.1:8080/v1" ||
		cfg.LocalModel != "deepseek-v4-flash" ||
		cfg.LocalEngineAPIKey != "ds4-secret" ||
		cfg.LocalContextWindowTokens != 65536 ||
		cfg.LocalMaxOutputTokens != 4096 ||
		!cfg.LocalVisionEnabled {
		t.Fatalf("unexpected ds4 overrides: %+v", cfg)
	}
}

func TestLoadFromEnvSideBySideMultiLocalEngines(t *testing.T) {
	t.Run("primary ollama with sidecar ds4", func(t *testing.T) {
		cfg, err := LoadFromEnv(mapEnv(map[string]string{
			"TURING_RUNTIME_TOKEN":             "internal",
			"TURING_LOCAL_ENGINE":              "ollama",
			"TURING_LOCAL_MODEL":               "qwen2.5:7b",
			"TURING_DS4_URL":                   "http://host.docker.internal:8000/v1",
			"TURING_DS4_MODEL":                 "deepseek-chat",
			"TURING_DS4_API_KEY":               "local-ds4-key",
			"TURING_DS4_CONTEXT_WINDOW_TOKENS": "65536",
			"TURING_DS4_MAX_OUTPUT_TOKENS":     "4096",
			"TURING_DS4_VISION_ENABLED":        "true",
		}))
		if err != nil {
			t.Fatalf("LoadFromEnv failed: %v", err)
		}
		if len(cfg.LocalEngines) != 2 {
			t.Fatalf("len(LocalEngines) = %d, want 2", len(cfg.LocalEngines))
		}
		if cfg.LocalEngines[0].EngineID != "ollama" || !cfg.LocalEngines[0].IsDefault {
			t.Fatalf("primary engine = %+v, want default ollama", cfg.LocalEngines[0])
		}
		ds4 := cfg.LocalEngines[1]
		if ds4.EngineID != "ds4" || ds4.IsDefault || ds4.Protocol != llm.LocalEngineDS4 ||
			ds4.URL != "http://host.docker.internal:8000/v1" || ds4.Model != "deepseek-chat" ||
			ds4.APIKey != "local-ds4-key" || ds4.ContextWindowTokens != 65536 ||
			ds4.MaxOutputTokens != 4096 || !ds4.VisionEnabled {
			t.Fatalf("sidecar ds4 = %+v", ds4)
		}
	})

	t.Run("primary ds4 with sidecar ollama", func(t *testing.T) {
		cfg, err := LoadFromEnv(mapEnv(map[string]string{
			"TURING_RUNTIME_TOKEN":                "internal",
			"TURING_LOCAL_ENGINE":                 "ds4",
			"TURING_OLLAMA_URL":                   "http://host.docker.internal:11434",
			"TURING_OLLAMA_MODEL":                 "llama3.2",
			"TURING_OLLAMA_CONTEXT_WINDOW_TOKENS": "16384",
			"TURING_OLLAMA_MAX_OUTPUT_TOKENS":     "1024",
			"TURING_OLLAMA_VISION_ENABLED":        "true",
			"OLLAMA_KEEP_ALIVE":                   "5m",
		}))
		if err != nil {
			t.Fatalf("LoadFromEnv failed: %v", err)
		}
		if len(cfg.LocalEngines) != 2 {
			t.Fatalf("len(LocalEngines) = %d, want 2", len(cfg.LocalEngines))
		}
		if cfg.LocalEngines[0].EngineID != "ds4" || !cfg.LocalEngines[0].IsDefault {
			t.Fatalf("primary engine = %+v, want default ds4", cfg.LocalEngines[0])
		}
		ol := cfg.LocalEngines[1]
		if ol.EngineID != "ollama" || ol.IsDefault || ol.Protocol != llm.LocalEngineOllama ||
			ol.URL != "http://host.docker.internal:11434" || ol.Model != "llama3.2" ||
			ol.ContextWindowTokens != 16384 || ol.MaxOutputTokens != 1024 ||
			!ol.VisionEnabled || ol.OllamaKeepAlive != "5m" {
			t.Fatalf("sidecar ollama = %+v", ol)
		}
	})

	t.Run("primary openai with both sidecar ds4 and ollama", func(t *testing.T) {
		cfg, err := LoadFromEnv(mapEnv(map[string]string{
			"TURING_RUNTIME_TOKEN":    "internal",
			"TURING_LOCAL_ENGINE":     "openai",
			"TURING_LOCAL_ENGINE_URL": "http://host.docker.internal:1234/v1",
			"TURING_LOCAL_MODEL":      "custom-local",
			"TURING_DS4_URL":          "http://host.docker.internal:8000/v1",
			"TURING_OLLAMA_URL":       "http://host.docker.internal:11434",
		}))
		if err != nil {
			t.Fatalf("LoadFromEnv failed: %v", err)
		}
		if len(cfg.LocalEngines) != 3 {
			t.Fatalf("len(LocalEngines) = %d, want 3", len(cfg.LocalEngines))
		}
		if cfg.LocalEngines[0].EngineID != "openai" || cfg.LocalEngines[1].EngineID != "ds4" || cfg.LocalEngines[2].EngineID != "ollama" {
			t.Fatalf("unexpected engine order: %+v", cfg.LocalEngines)
		}
	})
}

func TestLoadFromEnvRefusesNonLocalSidecarAndDS4URLs(t *testing.T) {
	for name, env := range map[string]map[string]string{
		"primary ds4 remote URL": {
			"TURING_RUNTIME_TOKEN":    "internal",
			"TURING_LOCAL_ENGINE":     "ds4",
			"TURING_LOCAL_ENGINE_URL": "https://api.deepseek.com/v1",
		},
		"sidecar ds4 LAN URL": {
			"TURING_RUNTIME_TOKEN": "internal",
			"TURING_LOCAL_ENGINE":  "ollama",
			"TURING_DS4_URL":       "http://192.168.1.50:8000/v1",
		},
		"sidecar ollama remote URL": {
			"TURING_RUNTIME_TOKEN": "internal",
			"TURING_LOCAL_ENGINE":  "ds4",
			"TURING_OLLAMA_URL":    "https://ollama.example.com",
		},
		"invalid OLLAMA_KEEP_ALIVE with sidecar ollama": {
			"TURING_RUNTIME_TOKEN": "internal",
			"TURING_LOCAL_ENGINE":  "ds4",
			"TURING_OLLAMA_URL":    "http://host.docker.internal:11434",
			"OLLAMA_KEEP_ALIVE":    "forever",
		},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := LoadFromEnv(mapEnv(env)); err == nil {
				t.Fatalf("%s: expected error, got nil", name)
			} else if strings.Contains(name, "URL") && !strings.Contains(err.Error(), "localhost") {
				t.Fatalf("%s: error = %v, want local endpoint refusal", name, err)
			}
		})
	}
}
