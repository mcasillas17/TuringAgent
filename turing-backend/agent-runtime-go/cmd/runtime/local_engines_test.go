package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
)

func TestDiscoverAdvertisedModelsSupportsConcurrentOllamaAndDS4(t *testing.T) {
	ollamaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/show" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"capabilities": []string{"tools", "vision"},
			"model_info":   map[string]any{"qwen2.context_length": 16384},
		})
	}))
	defer ollamaServer.Close()

	ds4Server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{
				"id":                   "deepseek-v4-flash",
				"owned_by":             "ds4.c",
				"context_length":       65536,
				"supported_parameters": []string{"tools", "reasoning_effort"},
			}},
		})
	}))
	defer ds4Server.Close()

	cfg, err := config.LoadFromEnv(func(key string) string {
		return map[string]string{
			"TURING_RUNTIME_TOKEN":             "internal",
			"TURING_LOCAL_ENGINE":              "ollama",
			"TURING_LOCAL_ENGINE_URL":          ollamaServer.URL,
			"TURING_LOCAL_MODEL":               "qwen2.5:7b",
			"TURING_DS4_URL":                   ds4Server.URL + "/v1",
			"TURING_DS4_MODEL":                 "deepseek-v4-flash",
			"TURING_DS4_CONTEXT_WINDOW_TOKENS": "131072",
			"TURING_DS4_MAX_OUTPUT_TOKENS":     "4096",
		}[key]
	})
	if err != nil {
		t.Fatalf("LoadFromEnv: %v", err)
	}

	localProviders, err := buildLocalProviders(cfg, ollamaServer.Client())
	if err != nil {
		t.Fatalf("buildLocalProviders: %v", err)
	}
	if len(localProviders) != 2 || localProviders["ollama"] == nil || localProviders["ds4"] == nil {
		t.Fatalf("localProviders = %+v, want ollama and ds4", localProviders)
	}
	if _, isEgress := localProviders["ds4"].(llm.EgressProvider); isEgress {
		t.Fatal("ds4 provider must not implement EgressProvider")
	}

	models := discoverAdvertisedModels(context.Background(), cfg, ollamaServer.Client())
	if len(models) != 2 {
		t.Fatalf("len(models) = %d, want 2", len(models))
	}
	if models[0].GetEngineId() != "ollama" ||
		models[0].GetEngineKind() != turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_OLLAMA ||
		models[0].GetMaxContextTokens() != 16384 || !models[0].GetSupportsVision() {
		t.Fatalf("ollama model capability = %+v", models[0])
	}
	if models[1].GetEngineId() != "ds4" ||
		models[1].GetEngineKind() != turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_DS4 ||
		models[1].GetMaxContextTokens() != 65536 ||
		!models[1].GetCapabilities().GetReasoning().GetSupported() {
		t.Fatalf("ds4 model capability = %+v", models[1])
	}
}

func TestCheckEngineWorksWithPrimaryDS4Engine(t *testing.T) {
	ds4Server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{{
					"id":             "deepseek-chat",
					"owned_by":       "ds4.c",
					"context_length": 65536,
				}},
			})
		case "/v1/chat/completions":
			var req struct {
				Tools []any `json:"tools"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			w.Header().Set("content-type", "text/event-stream")
			if len(req.Tools) > 0 {
				_, _ = fmt.Fprint(w, `data: {"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"c1","type":"function","function":{"name":"turing_engine_check","arguments":"{\"status\":\"ok\"}"}}]}}]}`+"\n\n")
				_, _ = fmt.Fprint(w, `data: {"choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`+"\n\n")
			} else {
				_, _ = fmt.Fprint(w, `data: {"choices":[{"index":0,"delta":{"content":"ready"},"finish_reason":"stop"}]}`+"\n\n")
			}
			_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
		default:
			http.NotFound(w, r)
		}
	}))
	defer ds4Server.Close()

	var progress bytes.Buffer
	warnings, err := checkEngine([]string{
		"TURING_RUNTIME_TOKEN=internal",
		"TURING_LOCAL_ENGINE=ds4",
		"TURING_LOCAL_ENGINE_URL=" + ds4Server.URL + "/v1",
		"TURING_LOCAL_MODEL=deepseek-chat",
	}, &progress)
	if err != nil {
		t.Fatalf("checkEngine(ds4) failed: %v\nprogress:\n%s", err, progress.String())
	}
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
}
