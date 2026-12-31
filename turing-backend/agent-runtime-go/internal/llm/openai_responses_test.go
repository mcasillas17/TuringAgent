package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

func TestOpenAIResponsesRequestAndTextStream(t *testing.T) {
	var capturedPath string
	var capturedAuth string
	var capturedBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		capturedAuth = r.Header.Get("authorization")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &capturedBody)
		w.Header().Set("content-type", "text/event-stream")
		fmt.Fprint(w, "event: response.created\ndata: {\"type\":\"response.created\",\"response\":{\"id\":\"resp_1\"}}\n\n")
		fmt.Fprint(w, "event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"Hello \"}\n\n")
		fmt.Fprint(w, "event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"Responses\"}\n\n")
		fmt.Fprint(w, "event: response.completed\ndata: {\"type\":\"response.completed\",\"response\":{\"usage\":{\"input_tokens\":88,\"output_tokens\":14,\"input_tokens_details\":{\"cached_tokens\":32}}}}\n\n")
	}))
	t.Cleanup(server.Close)

	provider, err := NewOpenAIResponsesWithLimits(server.URL+"/v1", "sk-openai-test", server.Client(), 128000, 16384)
	if err != nil {
		t.Fatal(err)
	}
	if provider.ID() != "openai_responses" || provider.EgressEndpoint() != server.URL+"/v1" {
		t.Fatalf("identity = %q / %q", provider.ID(), provider.EgressEndpoint())
	}

	events, err := provider.StreamChat(context.Background(), ChatRequest{
		Model: "gpt-6",
		Messages: []ChatMessage{
			{Role: "system", Content: "Be brief."},
			{Role: "user", Content: "Hi"},
		},
		Tools: []ToolDefinition{{Name: "files.read_file", Description: "Read", Parameters: map[string]any{"type": "object"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := collectEvents(events)
	assertEventTypes(t, got, "delta", "delta", "completed")
	if got[0].Text != "Hello " || got[1].Text != "Responses" || got[2].FinishReason != "stop" {
		t.Fatalf("events = %+v", got)
	}
	assertTokenUsage(t, got[2].Usage, 88, 14)
	if got[2].Usage.CacheReadTokens == nil || *got[2].Usage.CacheReadTokens != 32 {
		t.Fatalf("cached tokens = %+v, want 32", got[2].Usage.CacheReadTokens)
	}
	if capturedPath != "/v1/responses" || capturedAuth != "Bearer sk-openai-test" {
		t.Fatalf("path=%q auth=%q", capturedPath, capturedAuth)
	}
	if capturedBody["instructions"] != "Be brief." || capturedBody["max_output_tokens"] != float64(16384) {
		t.Fatalf("body = %#v", capturedBody)
	}
	if storeVal, hasStore := capturedBody["store"]; !hasStore || storeVal != false {
		t.Fatalf("store = %#v (present=%v), want explicit false", storeVal, hasStore)
	}
	// Tools use flat Responses format with explicit strict:false.
	tools := capturedBody["tools"].([]any)
	firstTool := tools[0].(map[string]any)
	if firstTool["type"] != "function" || firstTool["function"] != nil {
		t.Fatalf("expected flat Responses tool definition, got %#v", firstTool)
	}
	if strictVal, hasStrict := firstTool["strict"]; !hasStrict || strictVal != false {
		t.Fatalf("tool strict = %#v (present=%v), want explicit false", strictVal, hasStrict)
	}
}

func TestOpenAIResponsesStreamsFunctionCallsAndIncompleteLength(t *testing.T) {
	aliases, err := buildOpenAIToolAliases([]ToolDefinition{{Name: "system.time"}})
	if err != nil {
		t.Fatal(err)
	}
	aliased := aliases.byOriginal["system.time"]

	t.Run("completed function call", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("content-type", "text/event-stream")
			fmt.Fprintf(w, "event: response.output_item.added\ndata: {\"type\":\"response.output_item.added\",\"output_index\":0,\"item\":{\"type\":\"function_call\",\"id\":\"fc_1\",\"call_id\":\"call_abc\",\"name\":%q}}\n\n", aliased)
			fmt.Fprint(w, "event: response.function_call_arguments.delta\ndata: {\"type\":\"response.function_call_arguments.delta\",\"output_index\":0,\"item_id\":\"fc_1\",\"delta\":\"{\\\"tz\\\":\\\"UTC\\\"}\"}\n\n")
			fmt.Fprint(w, "event: response.function_call_arguments.done\ndata: {\"type\":\"response.function_call_arguments.done\",\"output_index\":0,\"item_id\":\"fc_1\",\"arguments\":\"{\\\"tz\\\":\\\"UTC\\\"}\"}\n\n")
			fmt.Fprint(w, "event: response.completed\ndata: {\"type\":\"response.completed\",\"response\":{\"usage\":{\"input_tokens\":10,\"output_tokens\":5}}}\n\n")
		}))
		t.Cleanup(server.Close)
		provider := NewOpenAIResponses(server.URL, "key", server.Client())
		events, err := provider.StreamChat(context.Background(), ChatRequest{
			Model:    "gpt-6",
			Messages: []ChatMessage{{Role: "user", Content: "time?"}},
			Tools:    []ToolDefinition{{Name: "system.time", Parameters: map[string]any{"type": "object"}}},
		})
		if err != nil {
			t.Fatal(err)
		}
		got := collectEvents(events)
		assertEventTypes(t, got, "tool_call", "completed")
		if len(got[0].ToolCalls) != 1 || got[0].ToolCalls[0].ID != "call_abc" ||
			got[0].ToolCalls[0].Name != "system.time" || got[0].ToolCalls[0].Arguments["tz"] != "UTC" {
			t.Fatalf("tool calls = %+v", got[0].ToolCalls)
		}
		if got[1].FinishReason != "tool_calls" {
			t.Fatalf("finish reason = %q, want tool_calls", got[1].FinishReason)
		}
	})

	t.Run("incomplete max_output_tokens maps to length", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("content-type", "text/event-stream")
			fmt.Fprint(w, "event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"partial\"}\n\n")
			fmt.Fprint(w, "event: response.incomplete\ndata: {\"type\":\"response.incomplete\",\"response\":{\"incomplete_details\":{\"reason\":\"max_output_tokens\"}}}\n\n")
		}))
		t.Cleanup(server.Close)
		provider := NewOpenAIResponses(server.URL, "key", server.Client())
		events, err := provider.StreamChat(context.Background(), ChatRequest{Model: "gpt-6", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
		if err != nil {
			t.Fatal(err)
		}
		got := collectEvents(events)
		assertEventTypes(t, got, "delta", "completed")
		if got[1].FinishReason != "length" {
			t.Fatalf("finish reason = %q, want length", got[1].FinishReason)
		}
	})

	t.Run("response.failed classifies quota error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("content-type", "text/event-stream")
			fmt.Fprint(w, "event: response.failed\ndata: {\"type\":\"response.failed\",\"response\":{\"error\":{\"code\":\"insufficient_quota\",\"message\":\"out of credits\"}}}\n\n")
		}))
		t.Cleanup(server.Close)
		provider := NewOpenAIResponses(server.URL, "key", server.Client())
		events, err := provider.StreamChat(context.Background(), ChatRequest{Model: "gpt-6", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
		if err != nil {
			t.Fatal(err)
		}
		got := collectEvents(events)
		if len(got) != 1 || got[0].Code != "model_quota_exceeded" || got[0].Origin != turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL {
			t.Fatalf("events = %+v", got)
		}
	})

	t.Run("rejects redirects", func(t *testing.T) {
		redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://example.com/v1/responses", http.StatusTemporaryRedirect)
		}))
		t.Cleanup(redirect.Close)
		provider := NewOpenAIResponses(redirect.URL, "key", redirect.Client())
		_, err := provider.StreamChat(context.Background(), ChatRequest{Model: "gpt-6", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
		var blocked *egress.RedirectBlockedError
		if !errors.As(err, &blocked) {
			t.Fatalf("err = %T %v, want RedirectBlockedError", err, err)
		}
	})
}

func TestOpenAIResponsesReplaysToolHistoryAndHandlesEdgeErrors(t *testing.T) {
	t.Run("replays function_call and function_call_output items", func(t *testing.T) {
		var captured map[string]any
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &captured)
			w.Header().Set("content-type", "text/event-stream")
			fmt.Fprint(w, "event: response.completed\ndata: {\"type\":\"response.completed\",\"response\":{}}\n\n")
		}))
		t.Cleanup(server.Close)
		provider := NewOpenAIResponses(server.URL, "key", server.Client())
		events, err := provider.StreamChat(context.Background(), ChatRequest{
			Model: "gpt-6",
			Messages: []ChatMessage{
				{Role: "user", Content: "check"},
				{Role: "assistant", ToolCalls: []ToolCall{{ID: "call_1", Name: "files.read_file", Arguments: map[string]any{"path": "a"}}}},
				{Role: "tool", ToolCallID: "call_1", Name: "files.read_file", Content: `{"ok":true}`},
			},
			Tools: []ToolDefinition{{Name: "files.read_file", Parameters: map[string]any{"type": "object"}}},
		})
		if err != nil {
			t.Fatal(err)
		}
		collectEvents(events)
		input := captured["input"].([]any)
		if len(input) != 3 {
			t.Fatalf("input = %#v, want 3 items", input)
		}
		fc := input[1].(map[string]any)
		fco := input[2].(map[string]any)
		if fc["type"] != "function_call" || fc["call_id"] != "call_1" || fc["arguments"] != `{"path":"a"}` {
			t.Fatalf("function_call item = %#v", fc)
		}
		if fco["type"] != "function_call_output" || fco["call_id"] != "call_1" || fco["output"] != `{"ok":true}` {
			t.Fatalf("function_call_output item = %#v", fco)
		}
	})

	t.Run("incomplete max_output_tokens keeps complete call and drops truncated one", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("content-type", "text/event-stream")
			fmt.Fprint(w, "event: response.output_item.added\ndata: {\"type\":\"response.output_item.added\",\"output_index\":0,\"item\":{\"type\":\"function_call\",\"id\":\"i0\",\"call_id\":\"c0\",\"name\":\"ok\"}}\n\n")
			fmt.Fprint(w, "event: response.function_call_arguments.delta\ndata: {\"type\":\"response.function_call_arguments.delta\",\"output_index\":0,\"item_id\":\"i0\",\"delta\":\"{\\\"x\\\":1}\"}\n\n")
			fmt.Fprint(w, "event: response.function_call_arguments.done\ndata: {\"type\":\"response.function_call_arguments.done\",\"output_index\":0,\"item_id\":\"i0\"}\n\n")
			fmt.Fprint(w, "event: response.output_item.added\ndata: {\"type\":\"response.output_item.added\",\"output_index\":1,\"item\":{\"type\":\"function_call\",\"id\":\"i1\",\"call_id\":\"c1\",\"name\":\"cut\"}}\n\n")
			fmt.Fprint(w, "event: response.function_call_arguments.delta\ndata: {\"type\":\"response.function_call_arguments.delta\",\"output_index\":1,\"item_id\":\"i1\",\"delta\":\"{\\\"broken\\\":\"}\n\n")
			fmt.Fprint(w, "event: response.incomplete\ndata: {\"type\":\"response.incomplete\",\"response\":{\"incomplete_details\":{\"reason\":\"max_output_tokens\"}}}\n\n")
		}))
		t.Cleanup(server.Close)
		provider := NewOpenAIResponses(server.URL, "key", server.Client())
		events, err := provider.StreamChat(context.Background(), ChatRequest{Model: "gpt-6", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
		if err != nil {
			t.Fatal(err)
		}
		got := collectEvents(events)
		assertEventTypes(t, got, "tool_call", "completed")
		if len(got[0].ToolCalls) != 1 || got[0].ToolCalls[0].ID != "c0" {
			t.Fatalf("tool calls = %+v, want only complete c0", got[0].ToolCalls)
		}
		if got[1].FinishReason != "length" {
			t.Fatalf("finish reason = %q, want length", got[1].FinishReason)
		}
	})

	errCases := []struct {
		name       string
		status     int
		body       string
		wantCode   string
		wantOrigin turingv1.FailureOrigin
	}{
		{"http 401", http.StatusUnauthorized, `{}`, "model_auth_failed", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL},
		{"http 400", http.StatusBadRequest, `{}`, "model_request_failed", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL},
		{"http 429 rate limit", http.StatusTooManyRequests, `{"error":{"type":"rate_limit_error","message":"slow down"}}`, "model_unavailable", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL},
		{"http 429 quota", http.StatusTooManyRequests, `{"error":{"code":"insufficient_quota","message":"quota"}}`, "model_quota_exceeded", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL},
		{"sse error event", http.StatusOK, "event: error\ndata: {\"type\":\"error\",\"code\":\"invalid_request_error\",\"message\":\"bad input\"}\n\n", "model_request_failed", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL},
		{"early EOF", http.StatusOK, "event: response.created\ndata: {\"type\":\"response.created\"}\n\n", "model_stream_error", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT},
		{"malformed chunk", http.StatusOK, "event: response.output_text.delta\ndata: {broken\n\n", "model_bad_chunk", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL},
	}
	for _, tc := range errCases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			t.Cleanup(server.Close)
			provider := NewOpenAIResponses(server.URL, "key", server.Client())
			events, err := provider.StreamChat(context.Background(), ChatRequest{Model: "gpt-6", Messages: []ChatMessage{{Role: "user", Content: "hi"}}})
			if err != nil {
				t.Fatal(err)
			}
			got := collectEvents(events)
			if len(got) != 1 || got[0].Code != tc.wantCode || got[0].Origin != tc.wantOrigin {
				t.Fatalf("events = %+v, want (%q, %v)", got, tc.wantCode, tc.wantOrigin)
			}
		})
	}
}
