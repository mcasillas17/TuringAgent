package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
)

func TestDiscoverLocalCapabilitiesOllamaParsesAndClampsConservatively(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/show" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"capabilities": []string{"completion", "tools", "vision", "thinking"},
			"model_info": map[string]any{
				"qwen2.context_length": 16384,
			},
		})
	}))
	defer srv.Close()

	// Configured 32768 gets clamped conservatively to server-reported 16384.
	got := DiscoverLocalCapabilities(context.Background(), LocalEngineOllama, srv.URL, "", "qwen2.5:7b", 32768, 2048, srv.Client())
	if got.Version != CapabilitySchemaVersion {
		t.Fatalf("version = %d, want %d", got.Version, CapabilitySchemaVersion)
	}
	if got.Source != turingv1.CapabilitySource_CAPABILITY_SOURCE_DISCOVERED {
		t.Fatalf("source = %v, want DISCOVERED", got.Source)
	}
	if got.ContextWindowTokens != 16384 {
		t.Fatalf("context = %d, want 16384", got.ContextWindowTokens)
	}
	if !got.SupportsTools || !got.SupportsNativeUsage || !got.ReasoningSupported {
		t.Fatalf("unexpected capability flags: %+v", got)
	}
	if !slices.Contains(got.Modalities, turingv1.ModelModality_MODEL_MODALITY_VISION) {
		t.Fatalf("modalities = %v, want VISION", got.Modalities)
	}

	// Configured ceiling 8192 is NEVER widened above operator config.
	clamped := DiscoverLocalCapabilities(context.Background(), LocalEngineOllama, srv.URL, "", "qwen2.5:7b", 8192, 1024, srv.Client())
	if clamped.ContextWindowTokens != 8192 {
		t.Fatalf("context widened to %d, want operator ceiling 8192", clamped.ContextWindowTokens)
	}
}

func TestDiscoverLocalCapabilitiesOllamaNoToolsAndErrorFallback(t *testing.T) {
	noToolsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"capabilities": []string{"completion"},
		})
	}))
	defer noToolsSrv.Close()

	got := DiscoverLocalCapabilities(context.Background(), LocalEngineOllama, noToolsSrv.URL, "", "tiny", 8192, 1024, noToolsSrv.Client())
	if got.SupportsTools {
		t.Fatalf("expected SupportsTools=false when Ollama capabilities omit tools")
	}

	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer failSrv.Close()

	fallback := DiscoverLocalCapabilities(context.Background(), LocalEngineOllama, failSrv.URL, "", "tiny", 8192, 1024, failSrv.Client())
	if fallback.Source != turingv1.CapabilitySource_CAPABILITY_SOURCE_FALLBACK {
		t.Fatalf("source = %v, want FALLBACK on HTTP 500", fallback.Source)
	}
	if fallback.ContextWindowTokens != 8192 || fallback.MaxOutputTokens != 1024 {
		t.Fatalf("fallback budgets = %d/%d, want 8192/1024", fallback.ContextWindowTokens, fallback.MaxOutputTokens)
	}
}

func TestProviderReasoningEffortMarshaling(t *testing.T) {
	req := ChatRequest{
		Model:           "test-model",
		Messages:        []ChatMessage{{Role: "user", Content: "solve"}},
		MaxTokens:       4096,
		Temperature:     0.5,
		ReasoningEffort: "medium",
	}

	// OpenAI Responses
	respProvider := NewOpenAIResponses("https://api.openai.com/v1", "k", nil)
	respBody, _, err := respProvider.marshalRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	var respJSON map[string]any
	if err := json.Unmarshal(respBody, &respJSON); err != nil {
		t.Fatal(err)
	}
	if reasoning, _ := respJSON["reasoning"].(map[string]any); reasoning["effort"] != "medium" {
		t.Fatalf("openai responses reasoning = %v, want medium", respJSON["reasoning"])
	}

	// Anthropic Messages (thinking enabled omits temperature)
	anthProvider := NewAnthropic("https://api.anthropic.com", "k", nil)
	anthBody, _, err := anthProvider.marshalRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	var anthJSON map[string]any
	if err := json.Unmarshal(anthBody, &anthJSON); err != nil {
		t.Fatal(err)
	}
	if _, hasTemp := anthJSON["temperature"]; hasTemp {
		t.Fatalf("anthropic request with thinking must omit temperature")
	}
	if thinking, _ := anthJSON["thinking"].(map[string]any); thinking["type"] != "adaptive" {
		t.Fatalf("anthropic thinking = %v, want adaptive", anthJSON["thinking"])
	}
	if outCfg, _ := anthJSON["output_config"].(map[string]any); outCfg["effort"] != "medium" {
		t.Fatalf("anthropic output_config = %v, want effort=medium", anthJSON["output_config"])
	}

	// Gemini
	gemProvider := NewGemini("https://generativelanguage.googleapis.com", "k", nil)
	gemBody, _, err := gemProvider.marshalRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	var gemJSON map[string]any
	if err := json.Unmarshal(gemBody, &gemJSON); err != nil {
		t.Fatal(err)
	}
	genCfg, _ := gemJSON["generationConfig"].(map[string]any)
	if thinkingCfg, _ := genCfg["thinkingConfig"].(map[string]any); thinkingCfg == nil {
		t.Fatalf("gemini thinkingConfig missing: %v", genCfg)
	}

	// Ollama
	ollProvider := NewOllama("http://localhost:11434", nil)
	ollBody, err := ollProvider.marshalRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	var ollJSON map[string]any
	if err := json.Unmarshal(ollBody, &ollJSON); err != nil {
		t.Fatal(err)
	}
	if ollJSON["think"] != true {
		t.Fatalf("ollama think = %v, want true", ollJSON["think"])
	}
}

func TestDiscoverLocalCapabilitiesOpenAICompatibleAndFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" && r.URL.Path != "/models" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"id": "qwen2.5-7b-instruct", "context_length": 16384},
			},
		})
	}))
	defer srv.Close()

	// Clamps discovered context_length conservatively to configured 8192 window.
	caps := DiscoverLocalCapabilities(context.Background(), "openai", srv.URL+"/v1", "k", "qwen2.5-7b-instruct", 8192, 1024, srv.Client())
	if caps.Source != turingv1.CapabilitySource_CAPABILITY_SOURCE_DISCOVERED {
		t.Fatalf("source = %v, want DISCOVERED", caps.Source)
	}
	if caps.ContextWindowTokens != 8192 || caps.MaxOutputTokens != 1024 {
		t.Fatalf("clamped limits = (%d, %d), want (8192, 1024)", caps.ContextWindowTokens, caps.MaxOutputTokens)
	}
	// Smaller discovered context_length lowers the configured ceiling.
	smaller := DiscoverLocalCapabilities(context.Background(), "openai", srv.URL+"/v1", "k", "qwen2.5-7b-instruct", 32768, 2048, srv.Client())
	if smaller.ContextWindowTokens != 16384 {
		t.Fatalf("smaller discovered window = %d, want 16384", smaller.ContextWindowTokens)
	}
	// Unknown model falls back conservatively.
	fallback := DiscoverLocalCapabilities(context.Background(), "openai", srv.URL+"/v1", "k", "absent-model", 8192, 1024, srv.Client())
	if fallback.Source != turingv1.CapabilitySource_CAPABILITY_SOURCE_FALLBACK {
		t.Fatalf("unknown model source = %v, want FALLBACK", fallback.Source)
	}
}
