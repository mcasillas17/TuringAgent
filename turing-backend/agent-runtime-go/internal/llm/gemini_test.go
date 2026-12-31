package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

func TestGeminiRequestHeadersURLSchemaSanitizationAndStreaming(t *testing.T) {
	var capturedPath string
	var capturedQuery string
	var capturedHeaders http.Header
	var capturedBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		capturedQuery = r.URL.RawQuery
		capturedHeaders = r.Header.Clone()
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
			return
		}
		if err := json.Unmarshal(raw, &capturedBody); err != nil {
			t.Errorf("unmarshal body: %v", err)
			return
		}
		w.Header().Set("content-type", "text/event-stream")
		fmt.Fprint(w, `data: {"candidates":[{"content":{"role":"model","parts":[{"text":"internal thought","thought":true},{"text":"Hello "}]}}]}`+"\n\n")
		fmt.Fprint(w, `data: {"candidates":[{"content":{"role":"model","parts":[{"text":"Gemini"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":120,"candidatesTokenCount":15,"thoughtsTokenCount":5,"cachedContentTokenCount":80}}`+"\n\n")
	}))
	t.Cleanup(server.Close)

	inputSchema := map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"path": map[string]any{"type": "string", "additionalProperties": false},
		},
	}

	provider, err := NewGeminiWithLimits(server.URL+"/v1beta", "AIza-test-key", server.Client(), 1048576, 8192)
	if err != nil {
		t.Fatal(err)
	}
	if provider.ID() != "gemini" || provider.EgressEndpoint() != server.URL+"/v1beta" {
		t.Fatalf("identity = %q / %q", provider.ID(), provider.EgressEndpoint())
	}

	events, err := provider.StreamChat(context.Background(), ChatRequest{
		Model: "gemini-2.5-pro",
		Messages: []ChatMessage{
			{Role: "system", Content: "Be exact."},
			{Role: "user", Content: "Hi"},
			{Role: "assistant", Content: "Calling tool.", ToolCalls: []ToolCall{
				{ID: "call_1", Name: "files.read_file", Arguments: map[string]any{"path": "a.txt"}},
			}},
			{Role: "tool", ToolCallID: "call_1", Content: `plain text result`},
		},
		Tools: []ToolDefinition{
			{Name: "files.read_file", Description: "Read file", Parameters: inputSchema},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := collectEvents(events)
	assertEventTypes(t, got, "delta", "delta", "completed")
	if got[0].Text != "Hello " || got[1].Text != "Gemini" {
		t.Fatalf("deltas = %+v", got)
	}
	if got[2].FinishReason != "stop" {
		t.Fatalf("finish reason = %q, want stop", got[2].FinishReason)
	}
	// Output tokens include candidates (15) + thoughts (5) = 20.
	assertTokenUsage(t, got[2].Usage, 120, 20)
	if got[2].Usage.CacheReadTokens == nil || *got[2].Usage.CacheReadTokens != 80 {
		t.Fatalf("cache read tokens = %+v, want 80", got[2].Usage.CacheReadTokens)
	}

	if capturedPath != "/v1beta/models/gemini-2.5-pro:streamGenerateContent" {
		t.Fatalf("path = %q", capturedPath)
	}
	if capturedQuery != "alt=sse" {
		t.Fatalf("query = %q, want alt=sse (never API key)", capturedQuery)
	}
	if capturedHeaders.Get("x-goog-api-key") != "AIza-test-key" {
		t.Fatalf("x-goog-api-key = %q", capturedHeaders.Get("x-goog-api-key"))
	}

	// Ensure schema was sanitized without mutating caller's map.
	if _, stillHas := inputSchema["$schema"]; !stillHas {
		t.Fatal("caller schema was mutated")
	}
	tools := capturedBody["tools"].([]any)
	decls := tools[0].(map[string]any)["functionDeclarations"].([]any)
	params := decls[0].(map[string]any)["parameters"].(map[string]any)
	if _, has := params["$schema"]; has {
		t.Fatalf("Gemini schema still contains $schema: %#v", params)
	}
	if _, has := params["additionalProperties"]; has {
		t.Fatalf("Gemini schema still contains additionalProperties: %#v", params)
	}

	// Verify tool response recovered name from call_1 and wrapped non-JSON string as {"output": ...}.
	contents := capturedBody["contents"].([]any)
	toolTurn := contents[2].(map[string]any)
	respPart := toolTurn["parts"].([]any)[0].(map[string]any)["functionResponse"].(map[string]any)
	if respPart["name"] != decls[0].(map[string]any)["name"] {
		t.Fatalf("functionResponse name = %v, want %v", respPart["name"], decls[0].(map[string]any)["name"])
	}
	if respPart["response"].(map[string]any)["output"] != "plain text result" {
		t.Fatalf("functionResponse response = %#v", respPart["response"])
	}
}

func TestGeminiStreamsFunctionCallsAndSynthesizesMissingIDs(t *testing.T) {
	aliases, err := buildGeminiToolAliases([]ToolDefinition{{Name: "github.list_issues"}})
	if err != nil {
		t.Fatal(err)
	}
	aliased := aliases.byOriginal["github.list_issues"]

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("content-type", "text/event-stream")
		fmt.Fprintf(w, `data: {"candidates":[{"content":{"role":"model","parts":[{"functionCall":{"name":%q,"args":{"state":"open"}}}]},"finishReason":"STOP"}]}`+"\n\n", aliased)
		fmt.Fprint(w, `data: {"usageMetadata":{"promptTokenCount":44,"candidatesTokenCount":9}}`+"\n\n")
	}))
	t.Cleanup(server.Close)

	provider := NewGemini(server.URL, "AIza-key", server.Client())
	events, err := provider.StreamChat(context.Background(), ChatRequest{
		Model:    "models/gemini-2.5-flash",
		Messages: []ChatMessage{{Role: "user", Content: "list issues"}},
		Tools:    []ToolDefinition{{Name: "github.list_issues", Parameters: map[string]any{"type": "object"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := collectEvents(events)
	assertEventTypes(t, got, "tool_call", "completed")
	if len(got[0].ToolCalls) != 1 {
		t.Fatalf("tool calls = %+v, want 1", got[0].ToolCalls)
	}
	call := got[0].ToolCalls[0]
	if call.ID == "" || call.Name != "github.list_issues" || call.Arguments["state"] != "open" {
		t.Fatalf("call = %+v", call)
	}
	if got[1].FinishReason != "tool_calls" {
		t.Fatalf("finish reason = %q, want tool_calls", got[1].FinishReason)
	}
	assertTokenUsage(t, got[1].Usage, 44, 9)
}

func TestGeminiFinishReasonsAndErrorOrigins(t *testing.T) {
	t.Run("MAX_TOKENS maps to length", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("content-type", "text/event-stream")
			fmt.Fprint(w, `data: {"candidates":[{"content":{"parts":[{"text":"cut"}]},"finishReason":"MAX_TOKENS"}]}`+"\n\n")
		}))
		t.Cleanup(server.Close)
		provider := NewGemini(server.URL, "key", server.Client())
		events, err := provider.StreamChat(context.Background(), ChatRequest{Model: "gemini-2.5-pro", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
		if err != nil {
			t.Fatal(err)
		}
		got := collectEvents(events)
		assertEventTypes(t, got, "delta", "completed")
		if got[1].FinishReason != "length" {
			t.Fatalf("finish reason = %q, want length", got[1].FinishReason)
		}
	})

	tests := []struct {
		name       string
		status     int
		body       string
		wantCode   string
		wantOrigin turingv1.FailureOrigin
	}{
		{
			name:       "quota failure array body",
			status:     http.StatusTooManyRequests,
			body:       `[{"error":{"code":429,"message":"quota","status":"RESOURCE_EXHAUSTED","details":[{"@type":"type.googleapis.com/google.rpc.QuotaFailure"}]}}]`,
			wantCode:   "model_quota_exceeded",
			wantOrigin: turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL,
		},
		{
			name:       "rate limit without quota detail",
			status:     http.StatusTooManyRequests,
			body:       `{"error":{"code":429,"message":"rate limit","status":"RESOURCE_EXHAUSTED"}}`,
			wantCode:   "model_unavailable",
			wantOrigin: turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL,
		},
		{
			name:       "unauthenticated",
			status:     http.StatusUnauthorized,
			body:       `{"error":{"code":401,"message":"bad key","status":"UNAUTHENTICATED"}}`,
			wantCode:   "model_auth_failed",
			wantOrigin: turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL,
		},
		{
			name:       "invalid argument",
			status:     http.StatusBadRequest,
			body:       `{"error":{"code":400,"message":"bad model","status":"INVALID_ARGUMENT"}}`,
			wantCode:   "model_request_failed",
			wantOrigin: turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL,
		},
		{
			name:       "malformed function call finish reason",
			status:     http.StatusOK,
			body:       `data: {"candidates":[{"finishReason":"MALFORMED_FUNCTION_CALL"}]}` + "\n\n",
			wantCode:   "model_bad_chunk",
			wantOrigin: turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL,
		},
		{
			name:       "stream EOF before terminal event",
			status:     http.StatusOK,
			body:       `data: {"candidates":[{"content":{"parts":[{"text":"partial"}]}}]}` + "\n\n",
			wantCode:   "model_stream_error",
			wantOrigin: turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			t.Cleanup(server.Close)
			provider := NewGemini(server.URL, "key", server.Client())
			events, err := provider.StreamChat(context.Background(), ChatRequest{Model: "gemini-2.5-pro", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
			if err != nil {
				t.Fatal(err)
			}
			got := collectEvents(events)
			last := got[len(got)-1]
			if last.Type != "error" || last.Code != tc.wantCode || last.Origin != tc.wantOrigin {
				t.Fatalf("events = %+v, want terminal error(%q, %v)", got, tc.wantCode, tc.wantOrigin)
			}
		})
	}
}

func TestGeminiRejectsRedirects(t *testing.T) {
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://user:secret@example.com/gemini?key=leak", http.StatusFound)
	}))
	t.Cleanup(redirect.Close)
	provider := NewGemini(redirect.URL, "AIza-key", redirect.Client())
	_, err := provider.StreamChat(context.Background(), ChatRequest{Model: "gemini-2.5-pro", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
	var blocked *egress.RedirectBlockedError
	if !errors.As(err, &blocked) {
		t.Fatalf("err = %T %v, want RedirectBlockedError", err, err)
	}
	if strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "leak") {
		t.Fatalf("redirect error leaked secret: %v", err)
	}
}

func TestGeminiThoughtSignatureRoundTripAndEmptyTurnDropping(t *testing.T) {
	var secondRequest map[string]any
	turn := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		turn++
		raw, _ := io.ReadAll(r.Body)
		if turn == 2 {
			_ = json.Unmarshal(raw, &secondRequest)
		}
		w.Header().Set("content-type", "text/event-stream")
		if turn == 1 {
			fmt.Fprint(w, `data: {"candidates":[{"content":{"role":"model","parts":[{"functionCall":{"id":"fc_1","name":"ping","args":{}},"thoughtSignature":"sig_opaque_abc123"}]},"finishReason":"STOP"}]}`+"\n\n")
			return
		}
		fmt.Fprint(w, `data: {"candidates":[{"content":{"role":"model","parts":[{"text":"done"}]},"finishReason":"STOP"}]}`+"\n\n")
	}))
	t.Cleanup(server.Close)

	provider := NewGemini(server.URL, "AIza-key", server.Client())
	ev1, err := provider.StreamChat(context.Background(), ChatRequest{
		Model:    "gemini-3-pro",
		Messages: []ChatMessage{{Role: "user", Content: "ping"}},
		Tools:    []ToolDefinition{{Name: "ping", Parameters: map[string]any{"type": "object"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	got1 := collectEvents(ev1)
	assertEventTypes(t, got1, "tool_call", "completed")
	if got1[0].ToolCalls[0].ThoughtSignature != "sig_opaque_abc123" {
		t.Fatalf("ThoughtSignature = %q, want sig_opaque_abc123", got1[0].ToolCalls[0].ThoughtSignature)
	}

	ev2, err := provider.StreamChat(context.Background(), ChatRequest{
		Model: "gemini-3-pro",
		Messages: []ChatMessage{
			{Role: "user", Content: "earlier"},
			{Role: "assistant", Content: ""},
			{Role: "assistant", Content: "   "},
			{Role: "user", Content: "ping"},
			{Role: "assistant", ToolCalls: got1[0].ToolCalls},
			{Role: "tool", ToolCallID: "fc_1", Name: "ping", Content: `{"ok":true}`},
		},
		Tools: []ToolDefinition{{Name: "ping", Parameters: map[string]any{"type": "object"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	collectEvents(ev2)

	contents := secondRequest["contents"].([]any)
	// Empty assistant turns dropped; first two user turns merged -> 3 contents: user, model, user(tool).
	if len(contents) != 3 {
		t.Fatalf("contents len = %d, want 3: %#v", len(contents), contents)
	}
	modelParts := contents[1].(map[string]any)["parts"].([]any)
	if len(modelParts) != 1 || modelParts[0].(map[string]any)["thoughtSignature"] != "sig_opaque_abc123" {
		t.Fatalf("replayed model parts = %#v, want thoughtSignature preserved and no empty text part", modelParts)
	}
}

func TestGeminiSanitizesRichMCPSchemaWithAllowlistAndPreservesPropertyNames(t *testing.T) {
	rich := map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"$defs":                map[string]any{"item": map[string]any{"type": "string"}},
		"type":                 "object",
		"additionalProperties": false,
		"allOf":                []any{map[string]any{"required": []string{"mode"}}},
		"properties": map[string]any{
			// Parameter literally named "additionalProperties" must survive as a property name.
			"additionalProperties": map[string]any{
				"type":             "integer",
				"exclusiveMinimum": 0,
				"minimum":          1,
			},
			"mode": map[string]any{
				"type":  "string",
				"const": "fast",
			},
			"target": map[string]any{
				"oneOf": []any{
					map[string]any{"type": "string", "$ref": "#/$defs/item"},
					map[string]any{"type": "integer"},
				},
			},
		},
	}

	sanitized := sanitizeGeminiSchema(rich)
	for _, forbidden := range []string{"$schema", "$defs", "additionalProperties", "allOf"} {
		if _, present := sanitized[forbidden]; present {
			t.Fatalf("sanitized root schema still has %q: %#v", forbidden, sanitized)
		}
	}
	props := sanitized["properties"].(map[string]any)
	apProp, ok := props["additionalProperties"].(map[string]any)
	if !ok {
		t.Fatalf("property named additionalProperties was stripped: %#v", props)
	}
	if _, hasExcl := apProp["exclusiveMinimum"]; hasExcl || apProp["minimum"] != 1 {
		t.Fatalf("additionalProperties child schema = %#v", apProp)
	}
	modeProp := props["mode"].(map[string]any)
	if _, hasConst := modeProp["const"]; hasConst || len(modeProp["enum"].([]any)) != 1 || modeProp["enum"].([]any)[0] != "fast" {
		t.Fatalf("const conversion failed: %#v", modeProp)
	}
	targetProp := props["target"].(map[string]any)
	anyOf, ok := targetProp["anyOf"].([]any)
	if !ok || len(anyOf) != 2 {
		t.Fatalf("oneOf -> anyOf conversion failed: %#v", targetProp)
	}
	if _, hasRef := anyOf[0].(map[string]any)["$ref"]; hasRef {
		t.Fatalf("$ref survived in anyOf branch: %#v", anyOf[0])
	}
}

func TestGeminiRateLimitVsQuotaDrainTimeoutSafetyAndParallelCalls(t *testing.T) {
	t.Run("per-minute QuotaFailure stays retryable model_unavailable", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, `{"error":{"code":429,"message":"rpm limit","status":"RESOURCE_EXHAUSTED","details":[{"@type":"type.googleapis.com/google.rpc.QuotaFailure","violations":[{"quotaId":"GenerateRequestsPerMinutePerProjectPerModel"}]}]}}`)
		}))
		t.Cleanup(server.Close)
		provider := NewGemini(server.URL, "key", server.Client())
		events, err := provider.StreamChat(context.Background(), ChatRequest{Model: "gemini-2.5-pro", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
		if err != nil {
			t.Fatal(err)
		}
		got := collectEvents(events)
		if len(got) != 1 || got[0].Code != "model_unavailable" {
			t.Fatalf("per-minute QuotaFailure got %+v, want model_unavailable", got)
		}
	})

	t.Run("daily QuotaFailure classifies as model_quota_exceeded", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, `{"error":{"code":429,"message":"rpd exhausted","status":"RESOURCE_EXHAUSTED","details":[{"@type":"type.googleapis.com/google.rpc.QuotaFailure","violations":[{"quotaId":"GenerateRequestsPerDayPerProjectPerModel-FreeTier"}]}]}}`)
		}))
		t.Cleanup(server.Close)
		provider := NewGemini(server.URL, "key", server.Client())
		events, err := provider.StreamChat(context.Background(), ChatRequest{Model: "gemini-2.5-pro", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
		if err != nil {
			t.Fatal(err)
		}
		got := collectEvents(events)
		if len(got) != 1 || got[0].Code != "model_quota_exceeded" {
			t.Fatalf("daily QuotaFailure got %+v, want model_quota_exceeded", got)
		}
	})

	t.Run("promptFeedback block and SAFETY finishReason map to content_filter", func(t *testing.T) {
		for _, body := range []string{
			`data: {"promptFeedback":{"blockReason":"SAFETY"}}` + "\n\n",
			`data: {"candidates":[{"content":{"parts":[{"text":"partial"}]},"finishReason":"SAFETY"}]}` + "\n\n",
		} {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("content-type", "text/event-stream")
				_, _ = io.WriteString(w, body)
			}))
			t.Cleanup(server.Close)
			provider := NewGemini(server.URL, "key", server.Client())
			events, err := provider.StreamChat(context.Background(), ChatRequest{Model: "gemini-2.5-pro", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
			if err != nil {
				t.Fatal(err)
			}
			got := collectEvents(events)
			last := got[len(got)-1]
			if last.Type != "completed" || last.FinishReason != "content_filter" {
				t.Fatalf("got %+v, want completed content_filter", got)
			}
		}
	})

	t.Run("parallel calls succeed and duplicate ID fails", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("content-type", "text/event-stream")
			fmt.Fprint(w, `data: {"candidates":[{"content":{"parts":[{"functionCall":{"id":"c1","name":"a","args":{}}},{"functionCall":{"id":"c2","name":"b","args":{"k":1}}}]},"finishReason":"STOP"}]}`+"\n\n")
		}))
		t.Cleanup(server.Close)
		provider := NewGemini(server.URL, "key", server.Client())
		events, err := provider.StreamChat(context.Background(), ChatRequest{Model: "gemini-2.5-pro", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
		if err != nil {
			t.Fatal(err)
		}
		got := collectEvents(events)
		assertEventTypes(t, got, "tool_call", "completed")
		if len(got[0].ToolCalls) != 2 || got[0].ToolCalls[0].ID != "c1" || got[0].ToolCalls[1].ID != "c2" {
			t.Fatalf("parallel calls = %+v", got[0].ToolCalls)
		}

		dupServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("content-type", "text/event-stream")
			fmt.Fprint(w, `data: {"candidates":[{"content":{"parts":[{"functionCall":{"id":"dup","name":"a","args":{}}},{"functionCall":{"id":"dup","name":"b","args":{}}}]},"finishReason":"STOP"}]}`+"\n\n")
		}))
		t.Cleanup(dupServer.Close)
		dupProvider := NewGemini(dupServer.URL, "key", dupServer.Client())
		dupEvents, err := dupProvider.StreamChat(context.Background(), ChatRequest{Model: "gemini-2.5-pro", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
		if err != nil {
			t.Fatal(err)
		}
		dupGot := collectEvents(dupEvents)
		if len(dupGot) != 1 || dupGot[0].Code != "model_bad_chunk" {
			t.Fatalf("duplicate ID got %+v, want model_bad_chunk", dupGot)
		}
	})

	t.Run("usage drain timeout completes stalled stream", func(t *testing.T) {
		release := make(chan struct{})
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("content-type", "text/event-stream")
			fmt.Fprint(w, `data: {"candidates":[{"content":{"parts":[{"text":"hi"}]},"finishReason":"STOP"}]}`+"\n\n")
			w.(http.Flusher).Flush()
			<-release
		}))
		t.Cleanup(func() {
			close(release)
			server.Close()
		})
		provider := NewGemini(server.URL, "key", server.Client())
		provider.usageDrainTimeout = 30 * time.Millisecond
		events, err := provider.StreamChat(context.Background(), ChatRequest{Model: "gemini-2.5-pro", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
		if err != nil {
			t.Fatal(err)
		}
		got := collectEvents(events)
		assertEventTypes(t, got, "delta", "completed")
		if got[1].FinishReason != "stop" {
			t.Fatalf("finish reason = %q, want stop", got[1].FinishReason)
		}
	})
}
