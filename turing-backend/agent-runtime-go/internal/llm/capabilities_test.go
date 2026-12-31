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
	if !fallback.SupportsNativeUsage {
		t.Fatalf("local OpenAI conservative fallback SupportsNativeUsage = false, want true")
	}
}

func TestConservativeCapabilitiesReportsNativeUsageForLocalOpenAI(t *testing.T) {
	caps := ConservativeCapabilities(LocalEngineOpenAI, 32768, 2048)
	if !caps.SupportsNativeUsage {
		t.Fatalf("ConservativeCapabilities(%q).SupportsNativeUsage = false, want true", LocalEngineOpenAI)
	}
}

func TestDiscoverLocalCapabilitiesDS4AliasAndMetadata(t *testing.T) {
	ds4Server := func(t *testing.T, body string) *httptest.Server {
		t.Helper()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(body))
		}))
		t.Cleanup(srv.Close)
		return srv
	}

	ds4DeepSeekPayload := `{"object":"list","data":[` +
		`{"id":"deepseek-v4-flash","owned_by":"ds4.c","context_length":8192,` +
		`"architecture":{"input_modalities":["text","image"],"output_modalities":["text"]},` +
		`"top_provider":{"context_length":8192,"max_completion_tokens":1024},` +
		`"supported_parameters":["tools","max_tokens","reasoning_effort"]},` +
		`{"id":"deepseek-v4-pro","owned_by":"ds4.c","context_length":8192,` +
		`"architecture":{"input_modalities":["text","image"],"output_modalities":["text"]},` +
		`"top_provider":{"context_length":8192,"max_completion_tokens":1024},` +
		`"supported_parameters":["tools","max_tokens","reasoning_effort"]}]}`

	t.Run("ds4 thinking model discovers context, max output, vision, tools, and reasoning", func(t *testing.T) {
		srv := ds4Server(t, ds4DeepSeekPayload)
		got := DiscoverLocalCapabilities(context.Background(), LocalEngineOpenAI, srv.URL+"/v1", "", "deepseek-v4-flash", 32768, 2048, srv.Client())
		if got.Source != turingv1.CapabilitySource_CAPABILITY_SOURCE_DISCOVERED {
			t.Fatalf("source = %v, want DISCOVERED", got.Source)
		}
		if got.ContextWindowTokens != 8192 || got.MaxOutputTokens != 1024 {
			t.Fatalf("limits = (%d, %d), want (8192, 1024)", got.ContextWindowTokens, got.MaxOutputTokens)
		}
		if !got.SupportsNativeUsage || !got.SupportsTools || !got.ReasoningSupported {
			t.Fatalf("flags = %+v, want nativeUsage=true tools=true reasoning=true", got)
		}
		if !slices.Contains(got.Modalities, turingv1.ModelModality_MODEL_MODALITY_VISION) {
			t.Fatalf("modalities = %v, want VISION", got.Modalities)
		}
		wantEfforts := []turingv1.ReasoningEffort{
			turingv1.ReasoningEffort_REASONING_EFFORT_LOW,
			turingv1.ReasoningEffort_REASONING_EFFORT_MEDIUM,
			turingv1.ReasoningEffort_REASONING_EFFORT_HIGH,
		}
		if !slices.Equal(got.ReasoningEfforts, wantEfforts) {
			t.Fatalf("reasoning efforts = %v, want %v", got.ReasoningEfforts, wantEfforts)
		}
	})

	t.Run("ds4 non-thinking aliases discover metadata but suppress reasoning", func(t *testing.T) {
		srv := ds4Server(t, ds4DeepSeekPayload)
		for _, alias := range []string{"deepseek-chat", "qwen4-35b-a3b-chat", "mistral-5-nano-no-think", "glm-5.3-flash-nothink"} {
			got := DiscoverLocalCapabilities(context.Background(), LocalEngineOpenAI, srv.URL+"/v1", "", alias, 32768, 2048, srv.Client())
			if got.Source != turingv1.CapabilitySource_CAPABILITY_SOURCE_DISCOVERED {
				t.Fatalf("%s: source = %v, want DISCOVERED", alias, got.Source)
			}
			if got.ContextWindowTokens != 8192 || got.MaxOutputTokens != 1024 || !got.SupportsTools {
				t.Fatalf("%s: unexpected caps %+v", alias, got)
			}
			if got.ReasoningSupported || len(got.ReasoningEfforts) != 0 {
				t.Fatalf("%s: non-thinking alias must not advertise reasoning: %+v", alias, got)
			}
		}
	})

	t.Run("exact model match beats ds4 entries[0] fallback", func(t *testing.T) {
		srv := ds4Server(t, `{"object":"list","data":[`+
			`{"id":"first","owned_by":"ds4.c","context_length":32768},`+
			`{"id":"second","owned_by":"ds4.c","context_length":4096}]}`)
		got := DiscoverLocalCapabilities(context.Background(), LocalEngineOpenAI, srv.URL+"/v1", "", "second", 32768, 2048, srv.Client())
		if got.ContextWindowTokens != 4096 {
			t.Fatalf("context = %d, want exact match 4096", got.ContextWindowTokens)
		}
	})

	t.Run("smallest positive context wins and max output re-clamps below context", func(t *testing.T) {
		srv := ds4Server(t, `{"object":"list","data":[`+
			`{"id":"m","context_length":32768,"top_provider":{"context_length":1024,"max_completion_tokens":1024}}]}`)
		got := DiscoverLocalCapabilities(context.Background(), LocalEngineOpenAI, srv.URL+"/v1", "", "m", 32768, 2048, srv.Client())
		if got.ContextWindowTokens != 1024 || got.MaxOutputTokens != 256 {
			t.Fatalf("limits = (%d, %d), want (1024, 256)", got.ContextWindowTokens, got.MaxOutputTokens)
		}
	})

	t.Run("text-only entry without tools or reasoning_effort sets conservative flags and never widens max output", func(t *testing.T) {
		srv := ds4Server(t, `{"object":"list","data":[`+
			`{"id":"qwen4-35b-a3b-chat","owned_by":"ds4.c",`+
			`"architecture":{"input_modalities":["text"]},`+
			`"top_provider":{"context_length":16384,"max_completion_tokens":8192},`+
			`"supported_parameters":["max_tokens","temperature"]}]}`)

		got := DiscoverLocalCapabilities(context.Background(), LocalEngineOpenAI, srv.URL+"/v1", "", "qwen4-35b-a3b-chat", 32768, 2048, srv.Client())
		if got.Source != turingv1.CapabilitySource_CAPABILITY_SOURCE_DISCOVERED {
			t.Fatalf("source = %v, want DISCOVERED", got.Source)
		}
		if got.ContextWindowTokens != 16384 || got.MaxOutputTokens != 2048 {
			t.Fatalf("limits = (%d, %d), want (16384, 2048)", got.ContextWindowTokens, got.MaxOutputTokens)
		}
		if got.SupportsTools || got.ReasoningSupported {
			t.Fatalf("flags = %+v, want tools=false reasoning=false", got)
		}
		if slices.Contains(got.Modalities, turingv1.ModelModality_MODEL_MODALITY_VISION) {
			t.Fatalf("modalities = %v, want text-only", got.Modalities)
		}
	})

	t.Run("malformed optional metadata and empty supported_parameters do not break discovery", func(t *testing.T) {
		srv := ds4Server(t, `{"object":"list","data":[`+
			`{"id":"local-m","owned_by":42,"context_length":"32k","max_model_len":12288,`+
			`"top_provider":"bad","architecture":[],"supported_parameters":[]}]}`)

		got := DiscoverLocalCapabilities(context.Background(), LocalEngineOpenAI, srv.URL+"/v1", "", "local-m", 32768, 2048, srv.Client())
		if got.Source != turingv1.CapabilitySource_CAPABILITY_SOURCE_DISCOVERED || got.ContextWindowTokens != 12288 || !got.SupportsTools {
			t.Fatalf("got = %+v, want DISCOVERED with max_model_len 12288 and fallback SupportsTools=true", got)
		}
	})

	t.Run("empty data list and mixed owners fall back conservatively", func(t *testing.T) {
		for name, body := range map[string]string{
			"empty data": `{"object":"list","data":[]}`,
			"mixed owners": `{"object":"list","data":[` +
				`{"id":"deepseek-v4-flash","owned_by":"ds4.c","context_length":8192},` +
				`{"id":"other","owned_by":"vllm","context_length":32768}]}`,
		} {
			t.Run(name, func(t *testing.T) {
				srv := ds4Server(t, body)
				got := DiscoverLocalCapabilities(context.Background(), LocalEngineOpenAI, srv.URL+"/v1", "", "deepseek-chat", 32768, 2048, srv.Client())
				if got.Source != turingv1.CapabilitySource_CAPABILITY_SOURCE_FALLBACK {
					t.Fatalf("source = %v, want FALLBACK", got.Source)
				}
			})
		}
	})
}
