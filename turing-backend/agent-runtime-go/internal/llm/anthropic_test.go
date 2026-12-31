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

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

func TestAnthropicRequestHeadersURLPromptCachingAndMessageMerging(t *testing.T) {
	var capturedPath string
	var capturedHeaders http.Header
	var capturedBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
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
		fmt.Fprint(w, "event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"usage\":{\"input_tokens\":10,\"cache_creation_input_tokens\":50,\"cache_read_input_tokens\":100}}}\n\n")
		fmt.Fprint(w, "event: ping\ndata: {\"type\":\"ping\"}\n\n")
		fmt.Fprint(w, "event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"thinking\",\"thinking\":\"\"}}\n\n")
		fmt.Fprint(w, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"thinking_delta\",\"thinking\":\"secret\"}}\n\n")
		fmt.Fprint(w, "event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":0}\n\n")
		fmt.Fprint(w, "event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":1,\"content_block\":{\"type\":\"text\",\"text\":\"\"}}\n\n")
		fmt.Fprint(w, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":1,\"delta\":{\"type\":\"text_delta\",\"text\":\"Hello \"}}\n\n")
		fmt.Fprint(w, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":1,\"delta\":{\"type\":\"text_delta\",\"text\":\"Claude\"}}\n\n")
		fmt.Fprint(w, "event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":1}\n\n")
		fmt.Fprint(w, "event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"},\"usage\":{\"output_tokens\":22}}\n\n")
		fmt.Fprint(w, "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")
	}))
	t.Cleanup(server.Close)

	provider, err := NewAnthropicWithLimits(server.URL+"/v1", "sk-ant-test", server.Client(), 200000, 4096)
	if err != nil {
		t.Fatal(err)
	}
	if provider.ID() != "anthropic" || provider.EgressEndpoint() != server.URL+"/v1" {
		t.Fatalf("identity = %q / %q", provider.ID(), provider.EgressEndpoint())
	}

	events, err := provider.StreamChat(context.Background(), ChatRequest{
		Model: "claude-sonnet-4-5",
		Messages: []ChatMessage{
			{Role: "system", Content: "You are Turing."},
			{Role: "user", Content: "First question"},
			{Role: "assistant", Content: "Checking...", ToolCalls: []ToolCall{
				{ID: "tu_1", Name: "files.read_file", Arguments: map[string]any{"path": "a.txt"}},
				{ID: "tu_2", Name: "system.time", Arguments: map[string]any{}},
			}},
			{Role: "tool", ToolCallID: "tu_1", Name: "files.read_file", Content: `{"text":"alpha"}`},
			{Role: "tool", ToolCallID: "tu_2", Name: "system.time", Content: `{"utc":"2026-01-01"}`},
			{Role: "assistant", Content: "Got both."},
			{Role: "user", Content: "Second question"},
		},
		Tools: []ToolDefinition{
			{Name: "files.read_file", Description: "Read file", Parameters: map[string]any{"type": "object"}},
			{Name: "system.time", Description: "Get time"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := collectEvents(events)
	assertEventTypes(t, got, "delta", "delta", "completed")
	if got[0].Text != "Hello " || got[1].Text != "Claude" {
		t.Fatalf("deltas = %+v", got)
	}
	if got[2].FinishReason != "stop" {
		t.Fatalf("finish reason = %q, want stop", got[2].FinishReason)
	}
	// Total input = 10 + 50 + 100 = 160; cache stats preserved.
	assertTokenUsage(t, got[2].Usage, 160, 22)
	if got[2].Usage.CacheCreationTokens == nil || *got[2].Usage.CacheCreationTokens != 50 {
		t.Fatalf("cache creation = %+v, want 50", got[2].Usage.CacheCreationTokens)
	}
	if got[2].Usage.CacheReadTokens == nil || *got[2].Usage.CacheReadTokens != 100 {
		t.Fatalf("cache read = %+v, want 100", got[2].Usage.CacheReadTokens)
	}

	if capturedPath != "/v1/messages" {
		t.Fatalf("path = %q, want /v1/messages", capturedPath)
	}
	if capturedHeaders.Get("x-api-key") != "sk-ant-test" ||
		capturedHeaders.Get("anthropic-version") != defaultAnthropicVersion {
		t.Fatalf("headers = %+v", capturedHeaders)
	}
	if capturedHeaders.Get("authorization") != "" {
		t.Fatalf("unexpected authorization header on native Anthropic request")
	}

	// Verify system extracted with cache_control.
	systemBlocks, _ := capturedBody["system"].([]any)
	if len(systemBlocks) != 1 {
		t.Fatalf("system = %#v, want 1 block", capturedBody["system"])
	}
	if systemBlocks[0].(map[string]any)["cache_control"] == nil {
		t.Fatalf("system block missing cache_control: %#v", systemBlocks[0])
	}

	// Verify tools aliased and last tool carries cache_control.
	tools, _ := capturedBody["tools"].([]any)
	if len(tools) != 2 {
		t.Fatalf("tools = %#v, want 2", capturedBody["tools"])
	}
	if tools[1].(map[string]any)["cache_control"] == nil {
		t.Fatalf("last tool missing cache_control: %#v", tools[1])
	}
	if !isOpenAIFunctionName(tools[0].(map[string]any)["name"].(string)) {
		t.Fatalf("tool name not aliased to valid Anthropic pattern: %#v", tools[0])
	}

	// Verify parallel tool results merged into one user message with 2 tool_result blocks
	// and second-to-last user turn carries cache_control.
	msgs, _ := capturedBody["messages"].([]any)
	if len(msgs) != 5 {
		t.Fatalf("messages len = %d, want 5 (user, assistant, merged tool user, assistant, user): %#v", len(msgs), msgs)
	}
	// Verify zero-argument tool_use explicitly includes "input":{} on the wire.
	assistantTurn := msgs[1].(map[string]any)
	assistantBlocks := assistantTurn["content"].([]any)
	zeroArgToolUse := assistantBlocks[2].(map[string]any)
	if zeroArgToolUse["type"] != "tool_use" {
		t.Fatalf("expected tool_use block, got %#v", zeroArgToolUse)
	}
	zeroArgInput, hasInput := zeroArgToolUse["input"].(map[string]any)
	if !hasInput || len(zeroArgInput) != 0 {
		t.Fatalf("zero-arg tool_use input = %#v (present=%v), want empty JSON object {}", zeroArgToolUse["input"], hasInput)
	}

	toolUser := msgs[2].(map[string]any)
	if toolUser["role"] != "user" {
		t.Fatalf("merged tool role = %v, want user", toolUser["role"])
	}
	toolBlocks := toolUser["content"].([]any)
	if len(toolBlocks) != 2 {
		t.Fatalf("merged tool_result blocks = %d, want 2", len(toolBlocks))
	}
	if toolBlocks[1].(map[string]any)["cache_control"] == nil {
		t.Fatalf("second-to-last user turn missing history cache_control: %#v", toolBlocks[1])
	}
}

func TestAnthropicStreamsToolUseAndUnaliasesNames(t *testing.T) {
	aliases, err := buildOpenAIToolAliases([]ToolDefinition{{Name: "files.read_file"}})
	if err != nil {
		t.Fatal(err)
	}
	aliased := aliases.byOriginal["files.read_file"]

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "text/event-stream")
		fmt.Fprint(w, "event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"text\",\"text\":\"\"}}\n\n")
		fmt.Fprint(w, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"Reading file.\"}}\n\n")
		fmt.Fprint(w, "event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":0}\n\n")
		fmt.Fprintf(w, "event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":1,\"content_block\":{\"type\":\"tool_use\",\"id\":\"toolu_01\",\"name\":%q,\"input\":{}}}\n\n", aliased)
		fmt.Fprint(w, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":1,\"delta\":{\"type\":\"input_json_delta\",\"partial_json\":\"{\\\"path\\\":\"}}\n\n")
		fmt.Fprint(w, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":1,\"delta\":{\"type\":\"input_json_delta\",\"partial_json\":\"\\\"notes.md\\\"}\"}}\n\n")
		fmt.Fprint(w, "event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":1}\n\n")
		fmt.Fprint(w, "event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":2,\"content_block\":{\"type\":\"tool_use\",\"id\":\"toolu_02\",\"name\":\"ping\",\"input\":{}}}\n\n")
		fmt.Fprint(w, "event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":2}\n\n")
		fmt.Fprint(w, "event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"tool_use\"},\"usage\":{\"output_tokens\":35}}\n\n")
		fmt.Fprint(w, "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")
	}))
	t.Cleanup(server.Close)

	provider := NewAnthropic(server.URL, "sk-ant-test", server.Client())
	events, err := provider.StreamChat(context.Background(), ChatRequest{
		Model:    "claude-sonnet-4-5",
		Messages: []ChatMessage{{Role: "user", Content: "read"}},
		Tools: []ToolDefinition{
			{Name: "files.read_file", Parameters: map[string]any{"type": "object"}},
			{Name: "ping", Parameters: map[string]any{"type": "object"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := collectEvents(events)
	assertEventTypes(t, got, "delta", "tool_call", "completed")
	if len(got[1].ToolCalls) != 2 {
		t.Fatalf("tool calls = %+v, want 2", got[1].ToolCalls)
	}
	if got[1].ToolCalls[0].ID != "toolu_01" ||
		got[1].ToolCalls[0].Name != "files.read_file" ||
		got[1].ToolCalls[0].Arguments["path"] != "notes.md" {
		t.Fatalf("first tool call = %+v", got[1].ToolCalls[0])
	}
	if got[1].ToolCalls[1].ID != "toolu_02" || got[1].ToolCalls[1].Name != "ping" || len(got[1].ToolCalls[1].Arguments) != 0 {
		t.Fatalf("second tool call = %+v", got[1].ToolCalls[1])
	}
	if got[2].FinishReason != "tool_calls" {
		t.Fatalf("finish reason = %q, want tool_calls", got[2].FinishReason)
	}
}

func TestAnthropicMaxTokensMapsToLengthAndDiscardsTruncatedToolCall(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("content-type", "text/event-stream")
		fmt.Fprint(w, "event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"tool_use\",\"id\":\"tu_done\",\"name\":\"ok\",\"input\":{}}}\n\n")
		fmt.Fprint(w, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"input_json_delta\",\"partial_json\":\"{\\\"a\\\":1}\"}}\n\n")
		fmt.Fprint(w, "event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":0}\n\n")
		fmt.Fprint(w, "event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":1,\"content_block\":{\"type\":\"tool_use\",\"id\":\"tu_cut\",\"name\":\"cut\",\"input\":{}}}\n\n")
		fmt.Fprint(w, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":1,\"delta\":{\"type\":\"input_json_delta\",\"partial_json\":\"{\\\"broken\\\":\"}}\n\n")
		fmt.Fprint(w, "event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"max_tokens\"},\"usage\":{\"output_tokens\":512}}\n\n")
		fmt.Fprint(w, "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")
	}))
	t.Cleanup(server.Close)

	provider := NewAnthropic(server.URL, "sk-ant-test", server.Client())
	events, err := provider.StreamChat(context.Background(), ChatRequest{
		Model:    "claude-sonnet-4-5",
		Messages: []ChatMessage{{Role: "user", Content: "go"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := collectEvents(events)
	assertEventTypes(t, got, "tool_call", "completed")
	if len(got[0].ToolCalls) != 1 || got[0].ToolCalls[0].ID != "tu_done" {
		t.Fatalf("tool calls = %+v, want only completed tu_done", got[0].ToolCalls)
	}
	if got[1].FinishReason != "length" {
		t.Fatalf("finish reason = %q, want length", got[1].FinishReason)
	}
}

func TestAnthropicErrorClassificationAndOrigins(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		body       string
		wantCode   string
		wantOrigin turingv1.FailureOrigin
	}{
		{
			name:       "http billing error",
			status:     http.StatusBadRequest,
			body:       `{"type":"error","error":{"type":"billing_error","message":"credit balance too low"}}`,
			wantCode:   "model_quota_exceeded",
			wantOrigin: turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL,
		},
		{
			name:       "http auth error",
			status:     http.StatusUnauthorized,
			body:       `{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`,
			wantCode:   "model_auth_failed",
			wantOrigin: turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL,
		},
		{
			name:       "http overloaded 529",
			status:     529,
			body:       `{"type":"error","error":{"type":"overloaded_error","message":"overloaded"}}`,
			wantCode:   "model_unavailable",
			wantOrigin: turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL,
		},
		{
			name:       "sse stream error event",
			status:     http.StatusOK,
			body:       "event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"rate_limit_error\",\"message\":\"slow down\"}}\n\n",
			wantCode:   "model_unavailable",
			wantOrigin: turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL,
		},
		{
			name:       "truncated stream",
			status:     http.StatusOK,
			body:       "event: message_start\ndata: {\"type\":\"message_start\",\"message\":{}}\n\n",
			wantCode:   "model_stream_error",
			wantOrigin: turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT,
		},
		{
			name:       "malformed json",
			status:     http.StatusOK,
			body:       "event: content_block_delta\ndata: {broken\n\n",
			wantCode:   "model_bad_chunk",
			wantOrigin: turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			t.Cleanup(server.Close)

			provider := NewAnthropic(server.URL, "sk-ant-test", server.Client())
			events, err := provider.StreamChat(context.Background(), ChatRequest{
				Model:    "claude-sonnet-4-5",
				Messages: []ChatMessage{{Role: "user", Content: "hi"}},
			})
			if err != nil {
				t.Fatal(err)
			}
			got := collectEvents(events)
			if len(got) != 1 || got[0].Type != "error" || got[0].Code != tc.wantCode || got[0].Origin != tc.wantOrigin {
				t.Fatalf("events = %+v, want error(%q, %v)", got, tc.wantCode, tc.wantOrigin)
			}
		})
	}
}

func TestAnthropicRejectsRedirectsAndRedactsSecrets(t *testing.T) {
	t.Run("does not follow redirect target", func(t *testing.T) {
		var targetCalled bool
		target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			targetCalled = true
		}))
		t.Cleanup(target.Close)
		redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target.URL+"/v1/messages", http.StatusTemporaryRedirect)
		}))
		t.Cleanup(redirect.Close)

		provider := NewAnthropic(redirect.URL, "sk-ant-test", redirect.Client())
		_, err := provider.StreamChat(context.Background(), ChatRequest{
			Model:    "claude-sonnet-4-5",
			Messages: []ChatMessage{{Role: "user", Content: "hi"}},
		})
		var blocked *egress.RedirectBlockedError
		if !errors.As(err, &blocked) {
			t.Fatalf("err = %T %v, want RedirectBlockedError", err, err)
		}
		if targetCalled {
			t.Fatal("redirect target was called")
		}
	})

	t.Run("redacts redirect target secrets", func(t *testing.T) {
		redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://user:secret@example.com/v1/messages?token=leak", http.StatusTemporaryRedirect)
		}))
		t.Cleanup(redirect.Close)

		provider := NewAnthropic(redirect.URL, "sk-ant-test", redirect.Client())
		_, err := provider.StreamChat(context.Background(), ChatRequest{
			Model:    "claude-sonnet-4-5",
			Messages: []ChatMessage{{Role: "user", Content: "hi"}},
		})
		var blocked *egress.RedirectBlockedError
		if !errors.As(err, &blocked) {
			t.Fatalf("err = %T %v, want RedirectBlockedError", err, err)
		}
		for _, secret := range []string{"user", "secret", "token", "leak"} {
			if strings.Contains(err.Error(), secret) {
				t.Fatalf("redirect error leaked %q: %v", secret, err)
			}
		}
	})
}

func TestAnthropicDropsEmptyAssistantTurnsAndHandlesAdditionalStopReasonsAndEvents(t *testing.T) {
	t.Run("drops empty and whitespace-only assistant turns", func(t *testing.T) {
		var captured map[string]any
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &captured)
			w.Header().Set("content-type", "text/event-stream")
			fmt.Fprint(w, "event: future_additive_event\ndata: {\"type\":\"future_additive_event\",\"extra\":1}\n\n")
			fmt.Fprint(w, "event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"text\",\"text\":\"\"}}\n\n")
			fmt.Fprint(w, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"ok\"}}\n\n")
			fmt.Fprint(w, "event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":0}\n\n")
			fmt.Fprint(w, "event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"model_context_window_exceeded\"}}\n\n")
			fmt.Fprint(w, "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")
		}))
		t.Cleanup(server.Close)

		provider := NewAnthropic(server.URL, "sk-ant", server.Client())
		events, err := provider.StreamChat(context.Background(), ChatRequest{
			Model: "claude-sonnet-4-5",
			Messages: []ChatMessage{
				{Role: "system", Content: "   "},
				{Role: "user", Content: "earlier prompt"},
				{Role: "assistant", Content: ""},
				{Role: "assistant", Content: "   \n\t "},
				{Role: "user", Content: "follow-up prompt"},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		got := collectEvents(events)
		assertEventTypes(t, got, "delta", "completed")
		if got[1].FinishReason != "length" {
			t.Fatalf("model_context_window_exceeded mapped to %q, want length", got[1].FinishReason)
		}
		// Blank system dropped; empty assistant turns dropped so the two user
		// turns merge cleanly into one valid user message with two text blocks.
		if _, hasSys := captured["system"]; hasSys {
			t.Fatalf("whitespace-only system prompt serialized: %#v", captured["system"])
		}
		msgs := captured["messages"].([]any)
		if len(msgs) != 1 || msgs[0].(map[string]any)["role"] != "user" {
			t.Fatalf("messages = %#v, want 1 merged user message", msgs)
		}
		blocks := msgs[0].(map[string]any)["content"].([]any)
		if len(blocks) != 2 {
			t.Fatalf("merged user blocks = %#v, want 2", blocks)
		}
	})

	for _, tc := range []struct {
		raw  string
		want string
	}{
		{raw: "refusal", want: "content_filter"},
		{raw: "pause_turn", want: "stop"},
	} {
		t.Run("stop_reason "+tc.raw, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("content-type", "text/event-stream")
				fmt.Fprintf(w, "event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":%q}}\n\n", tc.raw)
				fmt.Fprint(w, "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")
			}))
			t.Cleanup(server.Close)
			provider := NewAnthropic(server.URL, "sk-ant", server.Client())
			events, err := provider.StreamChat(context.Background(), ChatRequest{
				Model:    "claude-sonnet-4-5",
				Messages: []ChatMessage{{Role: "user", Content: "hi"}},
			})
			if err != nil {
				t.Fatal(err)
			}
			got := collectEvents(events)
			assertEventTypes(t, got, "completed")
			if got[0].FinishReason != tc.want {
				t.Fatalf("finish reason = %q, want %q", got[0].FinishReason, tc.want)
			}
		})
	}
}
