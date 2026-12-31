package eval

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// ScriptedToolCall instructs the scripted provider to emit a tool call.
// If OmitArguments is true (for Ollama zero-arg recovery tests), the wire JSON
// omits or empties the arguments object to mimic small local models.
type ScriptedToolCall struct {
	ID            string
	Name          string
	Arguments     map[string]any
	OmitArguments bool
}

// ScriptedReply describes one deterministic model turn returned by the provider.
type ScriptedReply struct {
	Text         string
	ToolCalls    []ScriptedToolCall
	InputTokens  int
	OutputTokens int
	HTTPStatus   int
}

// RequestResponder computes a deterministic reply from one captured request.
type RequestResponder func(req CapturedHTTPRequest) ScriptedReply

// ScriptedProvider serves Ollama, OpenAI Chat Completions, OpenAI Responses,
// Anthropic Messages, and Google Gemini SSE endpoints over a single local
// httptest.Server while recording every serialized wire request.
type ScriptedProvider struct {
	server           *httptest.Server
	mu               sync.Mutex
	requests         []CapturedHTTPRequest
	responder        RequestResponder
	toolCallsEmitted atomic.Int32
}

func NewScriptedProvider(t testing.TB, responder RequestResponder) *ScriptedProvider {
	t.Helper()
	p := &ScriptedProvider{responder: responder}
	p.server = httptest.NewServer(http.HandlerFunc(p.handle))
	t.Cleanup(p.server.Close)
	return p
}

func (p *ScriptedProvider) URL() string { return p.server.URL }

func (p *ScriptedProvider) Client() *http.Client { return p.server.Client() }

func (p *ScriptedProvider) Requests() []CapturedHTTPRequest {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]CapturedHTTPRequest, len(p.requests))
	copy(out, p.requests)
	return out
}

func (p *ScriptedProvider) ToolCallsEmitted() int {
	return int(p.toolCallsEmitted.Load())
}

func classifyProtocol(path string) ProviderProtocol {
	switch {
	case strings.HasSuffix(path, "/api/chat"):
		return ProtocolOllama
	case strings.HasSuffix(path, "/messages"):
		return ProtocolAnthropic
	case strings.Contains(path, ":streamGenerateContent"):
		return ProtocolGemini
	case strings.HasSuffix(path, "/responses"):
		return ProtocolOpenAIResponses
	default:
		return ProtocolOpenAIChat
	}
}

func (p *ScriptedProvider) handle(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	captured := CapturedHTTPRequest{
		Ctx:      r.Context(),
		Protocol: classifyProtocol(r.URL.Path),
		Method:   r.Method,
		Path:     r.URL.Path,
		RawQuery: r.URL.RawQuery,
		Headers:  r.Header.Clone(),
		Body:     string(raw),
	}
	p.mu.Lock()
	p.requests = append(p.requests, captured)
	responder := p.responder
	p.mu.Unlock()

	reply := ScriptedReply{Text: "Done.", InputTokens: 64, OutputTokens: 16}
	if responder != nil {
		reply = responder(captured)
	}
	if reply.HTTPStatus >= 400 {
		msg := reply.Text
		if msg == "" {
			msg = http.StatusText(reply.HTTPStatus)
		}
		http.Error(w, msg, reply.HTTPStatus)
		return
	}
	if len(reply.ToolCalls) > 0 {
		p.toolCallsEmitted.Add(int32(len(reply.ToolCalls)))
	}
	if reply.InputTokens == 0 {
		reply.InputTokens = 64
	}
	if reply.OutputTokens == 0 {
		reply.OutputTokens = 16
	}

	switch captured.Protocol {
	case ProtocolOllama:
		writeOllamaReply(w, reply)
	case ProtocolAnthropic:
		writeAnthropicReply(w, captured.Body, reply)
	case ProtocolGemini:
		writeGeminiReply(w, captured.Body, reply)
	case ProtocolOpenAIResponses:
		writeOpenAIResponsesReply(w, captured.Body, reply)
	default:
		writeOpenAIChatReply(w, captured.Body, reply)
	}
}

// resolveAliasedToolName maps a logical Turing tool name (such as "system.time")
// to the provider-aliased wire name offered in the incoming request body (since
// OpenAI, Anthropic, and Gemini alias dotted names). If the logical name is not
// offered (for example, an intentional unknown-tool test), it is returned as-is.
func resolveAliasedToolName(protocol ProviderProtocol, rawBody, logical string) string {
	var parsed map[string]any
	if err := json.Unmarshal([]byte(rawBody), &parsed); err != nil {
		return logical
	}
	var offered []string
	switch protocol {
	case ProtocolOpenAIChat:
		if tools, ok := parsed["tools"].([]any); ok {
			for _, item := range tools {
				m, _ := item.(map[string]any)
				fn, _ := m["function"].(map[string]any)
				if name, ok := fn["name"].(string); ok {
					offered = append(offered, name)
				}
			}
		}
	case ProtocolOpenAIResponses, ProtocolAnthropic:
		if tools, ok := parsed["tools"].([]any); ok {
			for _, item := range tools {
				m, _ := item.(map[string]any)
				if name, ok := m["name"].(string); ok {
					offered = append(offered, name)
				}
			}
		}
	case ProtocolGemini:
		if tools, ok := parsed["tools"].([]any); ok {
			for _, item := range tools {
				m, _ := item.(map[string]any)
				decls, _ := m["functionDeclarations"].([]any)
				for _, decl := range decls {
					dm, _ := decl.(map[string]any)
					if name, ok := dm["name"].(string); ok {
						offered = append(offered, name)
					}
				}
			}
		}
	}
	sanitized := strings.NewReplacer(".", "_", "/", "_").Replace(logical)
	for _, candidate := range offered {
		if candidate == logical {
			return candidate
		}
	}
	for _, candidate := range offered {
		if candidate == sanitized || strings.HasPrefix(candidate, sanitized+"_") {
			return candidate
		}
	}
	return logical
}

func writeOllamaReply(w http.ResponseWriter, reply ScriptedReply) {
	w.Header().Set("Content-Type", "application/x-ndjson")
	if len(reply.ToolCalls) > 0 {
		calls := make([]map[string]any, 0, len(reply.ToolCalls))
		for i, tc := range reply.ToolCalls {
			fn := map[string]any{"name": tc.Name}
			if !tc.OmitArguments {
				args := tc.Arguments
				if args == nil {
					args = map[string]any{}
				}
				fn["arguments"] = args
			}
			entry := map[string]any{"function": fn}
			if tc.ID != "" {
				entry["id"] = tc.ID
			} else {
				entry["id"] = fmt.Sprintf("call_ollama_%d", i+1)
			}
			calls = append(calls, entry)
		}
		payload := map[string]any{
			"message": map[string]any{
				"role":       "assistant",
				"content":    reply.Text,
				"tool_calls": calls,
			},
			"done":              true,
			"done_reason":       "tool_calls",
			"prompt_eval_count": reply.InputTokens,
			"eval_count":        reply.OutputTokens,
		}
		_ = json.NewEncoder(w).Encode(payload)
		return
	}
	payload := map[string]any{
		"message": map[string]any{
			"role":    "assistant",
			"content": reply.Text,
		},
		"done":              true,
		"done_reason":       "stop",
		"prompt_eval_count": reply.InputTokens,
		"eval_count":        reply.OutputTokens,
	}
	_ = json.NewEncoder(w).Encode(payload)
}

func writeOpenAIChatReply(w http.ResponseWriter, rawBody string, reply ScriptedReply) {
	w.Header().Set("Content-Type", "text/event-stream")
	if len(reply.ToolCalls) > 0 {
		wireCalls := make([]map[string]any, 0, len(reply.ToolCalls))
		for i, tc := range reply.ToolCalls {
			id := tc.ID
			if id == "" {
				id = fmt.Sprintf("call_oai_%d", i+1)
			}
			argsJSON := ""
			if !tc.OmitArguments {
				args := tc.Arguments
				if args == nil {
					args = map[string]any{}
				}
				rawArgs, _ := json.Marshal(args)
				argsJSON = string(rawArgs)
			}
			wireCalls = append(wireCalls, map[string]any{
				"index": i,
				"id":    id,
				"type":  "function",
				"function": map[string]any{
					"name":      resolveAliasedToolName(ProtocolOpenAIChat, rawBody, tc.Name),
					"arguments": argsJSON,
				},
			})
		}
		chunk, _ := json.Marshal(map[string]any{
			"choices": []map[string]any{{
				"index": 0,
				"delta": map[string]any{
					"role":       "assistant",
					"content":    reply.Text,
					"tool_calls": wireCalls,
				},
				"finish_reason": nil,
			}},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
		finish, _ := json.Marshal(map[string]any{
			"choices": []map[string]any{{"index": 0, "delta": map[string]any{}, "finish_reason": "tool_calls"}},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", finish)
	} else {
		chunk, _ := json.Marshal(map[string]any{
			"choices": []map[string]any{{"index": 0, "delta": map[string]any{"content": reply.Text}, "finish_reason": nil}},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
		finish, _ := json.Marshal(map[string]any{
			"choices": []map[string]any{{"index": 0, "delta": map[string]any{}, "finish_reason": "stop"}},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", finish)
	}
	usage, _ := json.Marshal(map[string]any{
		"choices": []any{},
		"usage":   map[string]any{"prompt_tokens": reply.InputTokens, "completion_tokens": reply.OutputTokens},
	})
	_, _ = fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", usage)
}

func writeOpenAIResponsesReply(w http.ResponseWriter, rawBody string, reply ScriptedReply) {
	w.Header().Set("Content-Type", "text/event-stream")
	if reply.Text != "" {
		ev, _ := json.Marshal(map[string]any{"type": "response.output_text.delta", "delta": reply.Text})
		_, _ = fmt.Fprintf(w, "event: response.output_text.delta\ndata: %s\n\n", ev)
	}
	for i, tc := range reply.ToolCalls {
		id := tc.ID
		if id == "" {
			id = fmt.Sprintf("call_resp_%d", i+1)
		}
		itemID := fmt.Sprintf("fc_%d", i+1)
		wireName := resolveAliasedToolName(ProtocolOpenAIResponses, rawBody, tc.Name)
		args := tc.Arguments
		if args == nil {
			args = map[string]any{}
		}
		rawArgs, _ := json.Marshal(args)
		added, _ := json.Marshal(map[string]any{
			"type":         "response.output_item.added",
			"output_index": i,
			"item":         map[string]any{"type": "function_call", "id": itemID, "call_id": id, "name": wireName},
		})
		_, _ = fmt.Fprintf(w, "event: response.output_item.added\ndata: %s\n\n", added)
		delta, _ := json.Marshal(map[string]any{
			"type":         "response.function_call_arguments.delta",
			"output_index": i,
			"item_id":      itemID,
			"delta":        string(rawArgs),
		})
		_, _ = fmt.Fprintf(w, "event: response.function_call_arguments.delta\ndata: %s\n\n", delta)
		done, _ := json.Marshal(map[string]any{
			"type":         "response.function_call_arguments.done",
			"output_index": i,
			"item_id":      itemID,
			"arguments":    string(rawArgs),
		})
		_, _ = fmt.Fprintf(w, "event: response.function_call_arguments.done\ndata: %s\n\n", done)
	}
	completed, _ := json.Marshal(map[string]any{
		"type": "response.completed",
		"response": map[string]any{
			"usage": map[string]any{"input_tokens": reply.InputTokens, "output_tokens": reply.OutputTokens},
		},
	})
	_, _ = fmt.Fprintf(w, "event: response.completed\ndata: %s\n\n", completed)
}

func writeAnthropicReply(w http.ResponseWriter, rawBody string, reply ScriptedReply) {
	w.Header().Set("Content-Type", "text/event-stream")
	start, _ := json.Marshal(map[string]any{
		"type":    "message_start",
		"message": map[string]any{"usage": map[string]any{"input_tokens": reply.InputTokens}},
	})
	_, _ = fmt.Fprintf(w, "event: message_start\ndata: %s\n\n", start)

	blockIdx := 0
	if reply.Text != "" || len(reply.ToolCalls) == 0 {
		bs, _ := json.Marshal(map[string]any{
			"type":          "content_block_start",
			"index":         blockIdx,
			"content_block": map[string]any{"type": "text", "text": ""},
		})
		_, _ = fmt.Fprintf(w, "event: content_block_start\ndata: %s\n\n", bs)
		if reply.Text != "" {
			bd, _ := json.Marshal(map[string]any{
				"type":  "content_block_delta",
				"index": blockIdx,
				"delta": map[string]any{"type": "text_delta", "text": reply.Text},
			})
			_, _ = fmt.Fprintf(w, "event: content_block_delta\ndata: %s\n\n", bd)
		}
		_, _ = fmt.Fprintf(w, "event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":%d}\n\n", blockIdx)
		blockIdx++
	}
	for i, tc := range reply.ToolCalls {
		id := tc.ID
		if id == "" {
			id = fmt.Sprintf("toolu_eval_%d", i+1)
		}
		wireName := resolveAliasedToolName(ProtocolAnthropic, rawBody, tc.Name)
		bs, _ := json.Marshal(map[string]any{
			"type":          "content_block_start",
			"index":         blockIdx,
			"content_block": map[string]any{"type": "tool_use", "id": id, "name": wireName, "input": map[string]any{}},
		})
		_, _ = fmt.Fprintf(w, "event: content_block_start\ndata: %s\n\n", bs)
		if len(tc.Arguments) > 0 {
			rawArgs, _ := json.Marshal(tc.Arguments)
			bd, _ := json.Marshal(map[string]any{
				"type":  "content_block_delta",
				"index": blockIdx,
				"delta": map[string]any{"type": "input_json_delta", "partial_json": string(rawArgs)},
			})
			_, _ = fmt.Fprintf(w, "event: content_block_delta\ndata: %s\n\n", bd)
		}
		_, _ = fmt.Fprintf(w, "event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":%d}\n\n", blockIdx)
		blockIdx++
	}
	stopReason := "end_turn"
	if len(reply.ToolCalls) > 0 {
		stopReason = "tool_use"
	}
	md, _ := json.Marshal(map[string]any{
		"type":  "message_delta",
		"delta": map[string]any{"stop_reason": stopReason},
		"usage": map[string]any{"output_tokens": reply.OutputTokens},
	})
	_, _ = fmt.Fprintf(w, "event: message_delta\ndata: %s\n\n", md)
	_, _ = io.WriteString(w, "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")
}

func writeGeminiReply(w http.ResponseWriter, rawBody string, reply ScriptedReply) {
	w.Header().Set("Content-Type", "text/event-stream")
	parts := make([]map[string]any, 0, len(reply.ToolCalls)+1)
	if reply.Text != "" {
		parts = append(parts, map[string]any{"text": reply.Text})
	}
	for i, tc := range reply.ToolCalls {
		id := tc.ID
		if id == "" {
			id = fmt.Sprintf("fc_gem_%d", i+1)
		}
		args := tc.Arguments
		if args == nil {
			args = map[string]any{}
		}
		parts = append(parts, map[string]any{
			"functionCall": map[string]any{
				"id":   id,
				"name": resolveAliasedToolName(ProtocolGemini, rawBody, tc.Name),
				"args": args,
			},
		})
	}
	if len(parts) == 0 {
		parts = append(parts, map[string]any{"text": ""})
	}
	chunk, _ := json.Marshal(map[string]any{
		"candidates": []map[string]any{{
			"content":      map[string]any{"role": "model", "parts": parts},
			"finishReason": "STOP",
		}},
		"usageMetadata": map[string]any{
			"promptTokenCount":     reply.InputTokens,
			"candidatesTokenCount": reply.OutputTokens,
		},
	})
	_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
}

// Helper for counting completed tool-result turns in any wire protocol body.
func countToolResultsInBody(req CapturedHTTPRequest) int {
	switch req.Protocol {
	case ProtocolAnthropic:
		return strings.Count(req.Body, `"type":"tool_result"`)
	case ProtocolGemini:
		return strings.Count(req.Body, `"functionResponse"`)
	case ProtocolOpenAIResponses:
		return strings.Count(req.Body, `"type":"function_call_output"`)
	default:
		return strings.Count(req.Body, `"role":"tool"`)
	}
}
