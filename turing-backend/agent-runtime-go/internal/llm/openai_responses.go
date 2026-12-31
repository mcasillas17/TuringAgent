package llm

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

// OpenAIResponses speaks the OpenAI Responses API (/v1/responses) with SSE
// streaming, flat function tool declarations, function_call /
// function_call_output items, cached input token accounting, and redirect
// refusal.
type OpenAIResponses struct {
	baseURL             string
	apiKey              string
	client              *http.Client
	contextWindowTokens int
	maxOutputTokens     int
}

var (
	_ Provider       = (*OpenAIResponses)(nil)
	_ EgressProvider = (*OpenAIResponses)(nil)
)

func NewOpenAIResponses(baseURL string, apiKey string, client *http.Client) *OpenAIResponses {
	if client == nil {
		client = http.DefaultClient
	}
	return &OpenAIResponses{
		baseURL:             strings.TrimRight(baseURL, "/"),
		apiKey:              apiKey,
		client:              egress.NoRedirectClient(client),
		contextWindowTokens: DefaultContextWindowTokens,
		maxOutputTokens:     DefaultMaxOutputTokens,
	}
}

func NewOpenAIResponsesWithLimits(
	baseURL string,
	apiKey string,
	client *http.Client,
	contextWindowTokens int,
	maxOutputTokens int,
) (*OpenAIResponses, error) {
	if err := ValidateContextLimits(contextWindowTokens, maxOutputTokens); err != nil {
		return nil, err
	}
	provider := NewOpenAIResponses(baseURL, apiKey, client)
	provider.contextWindowTokens = contextWindowTokens
	provider.maxOutputTokens = maxOutputTokens
	return provider, nil
}

func (p *OpenAIResponses) ID() string { return "openai_responses" }

func (p *OpenAIResponses) EgressEndpoint() string { return p.baseURL }

func (p *OpenAIResponses) ContextWindowTokens() int { return p.contextWindowTokens }

func (p *OpenAIResponses) MaxOutputTokens() int { return p.maxOutputTokens }

func (p *OpenAIResponses) responsesURL() string {
	if strings.HasSuffix(p.baseURL, "/responses") {
		return p.baseURL
	}
	return p.baseURL + "/responses"
}

func (p *OpenAIResponses) EstimateRequestTokens(req ChatRequest) (int, error) {
	imageCount := countMessageImages(req.Messages)
	body, _, err := p.marshalRequest(stripMessageImages(req))
	if err != nil {
		return 0, err
	}
	return EstimateWireTokens(body) + imageCount*estimatedTokensPerImage, nil
}

func (p *OpenAIResponses) StreamChat(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error) {
	rawBody, aliases, err := p.marshalRequest(req)
	if err != nil {
		return nil, err
	}
	body, err := marshalProviderRequest("OpenAI Responses", func() ([]byte, error) {
		return rawBody, nil
	})
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.responsesURL(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("content-type", "application/json")
	httpReq.Header.Set("accept", "text/event-stream")
	if p.apiKey != "" {
		httpReq.Header.Set("authorization", "Bearer "+p.apiKey)
	}

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, egress.RedactRedirectError(err)
	}

	out := make(chan StreamEvent)
	go func() {
		defer close(out)
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			code := providerHTTPErrorCode(resp.StatusCode)
			if resp.StatusCode == http.StatusTooManyRequests {
				errBody, readErr := io.ReadAll(io.LimitReader(resp.Body, int64(maxOpenAIHTTPErrorBodyBytes)+1))
				if readErr == nil && len(errBody) <= maxOpenAIHTTPErrorBodyBytes && isOpenAIQuotaErrorBody(errBody) {
					code = "model_quota_exceeded"
				}
			}
			sendStreamEvent(ctx, out, providerError(code, fmt.Sprintf("OpenAI Responses provider returned %d", resp.StatusCode)))
			return
		}

		scanner := newSSEScanner(resp.Body)
		state := newOpenAIResponsesStreamState(aliases.byAlias)
		for {
			ev, ok, err := scanner.Next()
			if err != nil {
				if ctx.Err() == nil {
					code := "model_stream_error"
					if isSSEBadChunkError(err) {
						code = "model_bad_chunk"
					}
					sendStreamEvent(ctx, out, providerError(code, err.Error()))
				}
				return
			}
			if !ok {
				break
			}
			trimmed := strings.TrimSpace(ev.Data)
			if trimmed == "" || trimmed == "[DONE]" {
				continue
			}
			events, done, parseErr := parseOpenAIResponsesEvent(ev.Event, []byte(trimmed), state)
			if parseErr != nil {
				sendStreamEvent(ctx, out, providerError("model_bad_chunk", parseErr.Error()))
				return
			}
			for _, streamEv := range events {
				if !sendStreamEvent(ctx, out, streamEv) {
					return
				}
			}
			if done {
				return
			}
		}

		if ctx.Err() != nil {
			return
		}
		message := "OpenAI Responses stream ended before a terminal event"
		if len(state.toolCalls) > 0 {
			message += fmt.Sprintf(" with %d unfinished tool call(s)", len(state.toolCalls))
		}
		sendStreamEvent(ctx, out, providerError("model_stream_error", message))
	}()
	return out, nil
}

type openAIResponsesTool struct {
	Type        string         `json:"type"`
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters"`
	Strict      bool           `json:"strict"`
}

type openAIResponsesReasoning struct {
	Effort string `json:"effort"`
}

type openAIResponsesRequest struct {
	Model           string                    `json:"model"`
	Stream          bool                      `json:"stream"`
	Store           bool                      `json:"store"`
	MaxOutputTokens int                       `json:"max_output_tokens,omitempty"`
	Temperature     *float64                  `json:"temperature,omitempty"`
	Instructions    string                    `json:"instructions,omitempty"`
	Input           []any                     `json:"input"`
	Tools           []openAIResponsesTool     `json:"tools,omitempty"`
	Reasoning       *openAIResponsesReasoning `json:"reasoning,omitempty"`
}

func (p *OpenAIResponses) marshalRequest(req ChatRequest) ([]byte, openAIToolAliases, error) {
	aliases, err := buildOpenAIToolAliases(req.Tools)
	if err != nil {
		return nil, openAIToolAliases{}, err
	}
	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = p.maxOutputTokens
	}

	var instructions []string
	input := make([]any, 0, len(req.Messages))
	for _, msg := range req.Messages {
		switch msg.Role {
		case "system":
			if msg.Content != "" {
				instructions = append(instructions, msg.Content)
			}
		case "user":
			var content any = msg.Content
			if len(msg.Images) > 0 {
				parts := make([]map[string]any, 0, len(msg.Images)+1)
				if msg.Content != "" {
					parts = append(parts, map[string]any{
						"type": "input_text",
						"text": msg.Content,
					})
				}
				for _, img := range msg.Images {
					parts = append(parts, map[string]any{
						"type":      "input_image",
						"image_url": "data:" + img.MIMEType + ";base64," + base64.StdEncoding.EncodeToString(img.Data),
					})
				}
				content = parts
			}
			input = append(input, map[string]any{
				"type":    "message",
				"role":    "user",
				"content": content,
			})
		case "assistant":
			if msg.Content != "" || len(msg.ToolCalls) == 0 {
				input = append(input, map[string]any{
					"type":    "message",
					"role":    "assistant",
					"content": msg.Content,
				})
			}
			for _, call := range msg.ToolCalls {
				args := call.Arguments
				if args == nil {
					args = map[string]any{}
				}
				encoded, err := json.Marshal(args)
				if err != nil {
					return nil, openAIToolAliases{}, err
				}
				name := call.Name
				if alias, ok := aliases.byOriginal[name]; ok {
					name = alias
				}
				input = append(input, map[string]any{
					"type":      "function_call",
					"call_id":   call.ID,
					"name":      name,
					"arguments": string(encoded),
				})
			}
		case "tool":
			input = append(input, map[string]any{
				"type":    "function_call_output",
				"call_id": msg.ToolCallID,
				"output":  msg.Content,
			})
		default:
			input = append(input, map[string]any{
				"type":    "message",
				"role":    "user",
				"content": msg.Content,
			})
		}
	}

	var tools []openAIResponsesTool
	if len(req.Tools) > 0 {
		tools = make([]openAIResponsesTool, 0, len(req.Tools))
		for _, def := range req.Tools {
			params := def.Parameters
			if params == nil {
				params = map[string]any{"type": "object"}
			}
			name := def.Name
			if alias, ok := aliases.byOriginal[name]; ok {
				name = alias
			}
			tools = append(tools, openAIResponsesTool{
				Type:        "function",
				Name:        name,
				Description: def.Description,
				Parameters:  params,
			})
		}
	}

	wireReq := openAIResponsesRequest{
		Model:           req.Model,
		Stream:          true,
		MaxOutputTokens: maxTokens,
		Instructions:    strings.Join(instructions, "\n\n"),
		Input:           input,
		Tools:           tools,
	}
	if req.Temperature != 0 {
		temp := req.Temperature
		wireReq.Temperature = &temp
	}
	if effort := normalizedReasoningEffort(req.ReasoningEffort); effort != "" {
		wireReq.Reasoning = &openAIResponsesReasoning{Effort: effort}
	}
	body, err := json.Marshal(wireReq)
	return body, aliases, err
}

type openAIResponsesToolCall struct {
	itemID    string
	callID    string
	name      string
	arguments strings.Builder
	complete  bool
}

type openAIResponsesStreamState struct {
	toolCalls       map[int]*openAIResponsesToolCall
	indexByItemID   map[string]int
	argumentBytes   int
	identifierBytes int
	toolAliases     map[string]string
	usage           *TokenUsage
}

func newOpenAIResponsesStreamState(toolAliases map[string]string) *openAIResponsesStreamState {
	return &openAIResponsesStreamState{
		toolCalls:     make(map[int]*openAIResponsesToolCall),
		indexByItemID: make(map[string]int),
		toolAliases:   toolAliases,
	}
}

type openAIResponsesUsage struct {
	InputTokens        *int64 `json:"input_tokens"`
	OutputTokens       *int64 `json:"output_tokens"`
	InputTokensDetails *struct {
		CachedTokens *int64 `json:"cached_tokens"`
	} `json:"input_tokens_details"`
}

func (state *openAIResponsesStreamState) absorbUsage(raw json.RawMessage) {
	if len(raw) == 0 || string(raw) == "null" {
		return
	}
	var u openAIResponsesUsage
	if err := json.Unmarshal(raw, &u); err != nil {
		return
	}
	input := nonNegativeTokenCount(u.InputTokens)
	output := nonNegativeTokenCount(u.OutputTokens)
	var cached *int64
	if u.InputTokensDetails != nil {
		cached = nonNegativeTokenCount(u.InputTokensDetails.CachedTokens)
	}
	if input == nil && output == nil {
		return
	}
	if state.usage == nil {
		state.usage = &TokenUsage{}
	}
	if input != nil {
		state.usage.InputTokens = input
	}
	if output != nil {
		state.usage.OutputTokens = output
	}
	if cached != nil {
		state.usage.CacheReadTokens = cached
	}
}

type openAIResponsesEvent struct {
	Type        string          `json:"type"`
	OutputIndex *int            `json:"output_index"`
	ItemID      string          `json:"item_id"`
	Delta       json.RawMessage `json:"delta"`
	Arguments   *string         `json:"arguments"`
	Item        json.RawMessage `json:"item"`
	Response    json.RawMessage `json:"response"`
	Error       json.RawMessage `json:"error"`
	Message     string          `json:"message"`
	Code        json.RawMessage `json:"code"`
}

func parseOpenAIResponsesEvent(eventHeader string, data []byte, state *openAIResponsesStreamState) ([]StreamEvent, bool, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var ev openAIResponsesEvent
	if err := dec.Decode(&ev); err != nil {
		return nil, false, err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			err = fmt.Errorf("multiple JSON values")
		}
		return nil, false, fmt.Errorf("malformed OpenAI Responses chunk: %w", err)
	}

	kind := ev.Type
	if kind == "" {
		kind = eventHeader
	}
	switch kind {
	case "response.output_text.delta":
		var text string
		if err := json.Unmarshal(ev.Delta, &text); err != nil {
			return nil, false, fmt.Errorf("malformed output_text.delta: %w", err)
		}
		if text != "" {
			return []StreamEvent{{Type: "delta", Text: text}}, false, nil
		}
		return nil, false, nil

	case "response.output_item.added":
		if ev.OutputIndex == nil || *ev.OutputIndex < 0 {
			return nil, false, fmt.Errorf("output_item.added missing valid output_index")
		}
		if err := state.upsertFunctionCallItem(*ev.OutputIndex, ev.Item, false); err != nil {
			return nil, false, err
		}
		return nil, false, nil

	case "response.function_call_arguments.delta":
		var frag string
		if err := json.Unmarshal(ev.Delta, &frag); err != nil {
			return nil, false, fmt.Errorf("malformed function_call_arguments.delta: %w", err)
		}
		call, err := state.lookupToolCall(ev.OutputIndex, ev.ItemID)
		if err != nil {
			return nil, false, err
		}
		if err := state.appendCallArguments(call, frag); err != nil {
			return nil, false, err
		}
		return nil, false, nil

	case "response.function_call_arguments.done":
		call, err := state.lookupToolCall(ev.OutputIndex, ev.ItemID)
		if err != nil {
			return nil, false, err
		}
		if ev.Arguments != nil && call.arguments.Len() == 0 && *ev.Arguments != "" {
			if err := state.appendCallArguments(call, *ev.Arguments); err != nil {
				return nil, false, err
			}
		}
		call.complete = true
		return nil, false, nil

	case "response.output_item.done":
		if ev.OutputIndex == nil || *ev.OutputIndex < 0 {
			return nil, false, fmt.Errorf("output_item.done missing valid output_index")
		}
		if err := state.upsertFunctionCallItem(*ev.OutputIndex, ev.Item, true); err != nil {
			return nil, false, err
		}
		return nil, false, nil

	case "response.completed":
		var resp struct {
			Usage json.RawMessage `json:"usage"`
		}
		if len(ev.Response) > 0 && string(ev.Response) != "null" {
			if err := json.Unmarshal(ev.Response, &resp); err != nil {
				return nil, false, fmt.Errorf("malformed response.completed: %w", err)
			}
			state.absorbUsage(resp.Usage)
		}
		events := make([]StreamEvent, 0, 2)
		reason := "stop"
		if len(state.toolCalls) > 0 {
			calls, err := finalizeOpenAIResponsesToolCalls(state, false)
			if err != nil {
				return nil, false, err
			}
			events = append(events, StreamEvent{Type: "tool_call", ToolCalls: calls})
			reason = "tool_calls"
		}
		events = append(events, StreamEvent{
			Type:         "completed",
			FinishReason: reason,
			Usage:        state.usage,
		})
		return events, true, nil

	case "response.incomplete":
		var resp struct {
			Usage             json.RawMessage `json:"usage"`
			IncompleteDetails *struct {
				Reason string `json:"reason"`
			} `json:"incomplete_details"`
		}
		if len(ev.Response) > 0 && string(ev.Response) != "null" {
			if err := json.Unmarshal(ev.Response, &resp); err != nil {
				return nil, false, fmt.Errorf("malformed response.incomplete: %w", err)
			}
			state.absorbUsage(resp.Usage)
		}
		reason := "stop"
		if resp.IncompleteDetails != nil {
			switch resp.IncompleteDetails.Reason {
			case "max_output_tokens":
				reason = "length"
			case "content_filter":
				reason = "content_filter"
			case "":
				reason = "stop"
			default:
				reason = resp.IncompleteDetails.Reason
			}
		}
		events := make([]StreamEvent, 0, 2)
		if reason == "length" && len(state.toolCalls) > 0 {
			calls, err := finalizeOpenAIResponsesToolCalls(state, true)
			if err != nil {
				return nil, false, err
			}
			if len(calls) > 0 {
				events = append(events, StreamEvent{Type: "tool_call", ToolCalls: calls})
			}
		} else if len(state.toolCalls) > 0 {
			return nil, false, fmt.Errorf("response.incomplete (%s) received with unfinished tool calls", reason)
		}
		events = append(events, StreamEvent{
			Type:         "completed",
			FinishReason: reason,
			Usage:        state.usage,
		})
		return events, true, nil

	case "response.failed":
		var resp struct {
			Error json.RawMessage `json:"error"`
		}
		if len(ev.Response) > 0 && string(ev.Response) != "null" {
			if err := json.Unmarshal(ev.Response, &resp); err != nil {
				return nil, false, fmt.Errorf("malformed response.failed: %w", err)
			}
		}
		if len(resp.Error) > 0 && string(resp.Error) != "null" {
			errEv, err := parseOpenAIErrorEnvelope(resp.Error)
			if err != nil {
				return nil, false, err
			}
			return []StreamEvent{errEv}, true, nil
		}
		return []StreamEvent{providerError("model_error", "OpenAI Responses failed without error details")}, true, nil

	case "error":
		if len(ev.Error) > 0 && string(ev.Error) != "null" {
			errEv, err := parseOpenAIErrorEnvelope(ev.Error)
			if err != nil {
				return nil, false, err
			}
			return []StreamEvent{errEv}, true, nil
		}
		if strings.TrimSpace(ev.Message) != "" {
			codeStr, err := openAIErrorString(ev.Code, "code")
			if err != nil {
				return nil, false, err
			}
			msg := "OpenAI Responses provider error"
			if codeStr != "" {
				msg += fmt.Sprintf(" (%s)", codeStr)
			}
			msg += ": " + ev.Message
			return []StreamEvent{providerError(classifyOpenAIError("", codeStr), msg)}, true, nil
		}
		return nil, false, fmt.Errorf("malformed OpenAI Responses error event")

	default:
		// Ignore benign lifecycle events (response.created, response.in_progress,
		// content_part.added/done, output_text.done, reasoning deltas, etc.).
		return nil, false, nil
	}
}

func (state *openAIResponsesStreamState) upsertFunctionCallItem(index int, rawItem json.RawMessage, done bool) error {
	if len(rawItem) == 0 || string(rawItem) == "null" {
		return nil
	}
	var item struct {
		Type      string `json:"type"`
		ID        string `json:"id"`
		CallID    string `json:"call_id"`
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	}
	if err := json.Unmarshal(rawItem, &item); err != nil {
		return fmt.Errorf("malformed output item: %w", err)
	}
	if item.Type != "function_call" {
		return nil
	}
	call := state.toolCalls[index]
	if call == nil {
		if len(state.toolCalls) >= maxOpenAIToolCalls {
			return fmt.Errorf("tool call count exceeds %d", maxOpenAIToolCalls)
		}
		call = &openAIResponsesToolCall{}
		state.toolCalls[index] = call
	}
	if item.ID != "" {
		call.itemID = item.ID
		state.indexByItemID[item.ID] = index
	}
	if item.CallID != "" {
		if call.callID != "" && call.callID != item.CallID {
			return fmt.Errorf("function_call %d conflicting call_id %q after %q", index, item.CallID, call.callID)
		}
		idBytes := state.identifierBytes - len(call.callID) + len(item.CallID)
		if idBytes > maxOpenAIToolCallAggregateIdentifierBytes {
			return fmt.Errorf("tool call ID and name bytes exceed %d", maxOpenAIToolCallAggregateIdentifierBytes)
		}
		state.identifierBytes = idBytes
		call.callID = item.CallID
	}
	if item.Name != "" {
		if call.name != "" && call.name != item.Name {
			return fmt.Errorf("function_call %d conflicting name %q after %q", index, item.Name, call.name)
		}
		idBytes := state.identifierBytes - len(call.name) + len(item.Name)
		if idBytes > maxOpenAIToolCallAggregateIdentifierBytes {
			return fmt.Errorf("tool call ID and name bytes exceed %d", maxOpenAIToolCallAggregateIdentifierBytes)
		}
		state.identifierBytes = idBytes
		call.name = item.Name
	}
	if item.Arguments != "" && call.arguments.Len() == 0 {
		if err := state.appendCallArguments(call, item.Arguments); err != nil {
			return err
		}
	}
	if done {
		call.complete = true
	}
	return nil
}

func (state *openAIResponsesStreamState) lookupToolCall(outputIndex *int, itemID string) (*openAIResponsesToolCall, error) {
	if outputIndex != nil {
		if call := state.toolCalls[*outputIndex]; call != nil {
			return call, nil
		}
	}
	if itemID != "" {
		if idx, ok := state.indexByItemID[itemID]; ok {
			if call := state.toolCalls[idx]; call != nil {
				return call, nil
			}
		}
	}
	return nil, fmt.Errorf("function_call arguments received for unknown output item")
}

func (state *openAIResponsesStreamState) appendCallArguments(call *openAIResponsesToolCall, frag string) error {
	fragLen := len(frag)
	if fragLen > maxOpenAIToolCallArgumentBytes-call.arguments.Len() {
		return fmt.Errorf("function_call arguments exceed %d bytes", maxOpenAIToolCallArgumentBytes)
	}
	if fragLen > maxOpenAIToolCallAggregateArgumentBytes-state.argumentBytes {
		return fmt.Errorf("aggregate function_call arguments exceed %d bytes", maxOpenAIToolCallAggregateArgumentBytes)
	}
	call.arguments.WriteString(frag)
	state.argumentBytes += fragLen
	return nil
}

func finalizeOpenAIResponsesToolCalls(state *openAIResponsesStreamState, completeOnly bool) ([]ToolCall, error) {
	indices := make([]int, 0, len(state.toolCalls))
	for index := range state.toolCalls {
		indices = append(indices, index)
	}
	sort.Ints(indices)

	calls := make([]ToolCall, 0, len(indices))
	ids := make(map[string]struct{}, len(indices))
	for _, index := range indices {
		raw := state.toolCalls[index]
		if completeOnly && !raw.complete {
			continue
		}
		if raw.callID == "" {
			return nil, fmt.Errorf("function_call %d missing call_id", index)
		}
		if _, dup := ids[raw.callID]; dup {
			return nil, fmt.Errorf("function_call %d duplicate call_id %q", index, raw.callID)
		}
		if raw.name == "" {
			return nil, fmt.Errorf("function_call %d missing name", index)
		}
		name := raw.name
		if original, ok := state.toolAliases[name]; ok {
			name = original
		}
		args := map[string]any{}
		if raw.arguments.Len() > 0 {
			dec := json.NewDecoder(strings.NewReader(raw.arguments.String()))
			dec.UseNumber()
			var decoded any
			if err := dec.Decode(&decoded); err != nil {
				if completeOnly {
					continue
				}
				return nil, fmt.Errorf("function_call %d arguments malformed: %w", index, err)
			}
			if err := dec.Decode(&struct{}{}); err != io.EOF {
				if completeOnly {
					continue
				}
				if err == nil {
					err = fmt.Errorf("multiple JSON values")
				}
				return nil, fmt.Errorf("function_call %d arguments malformed: %w", index, err)
			}
			obj, ok := decoded.(map[string]any)
			if !ok {
				if completeOnly {
					continue
				}
				return nil, fmt.Errorf("function_call %d arguments must be a JSON object", index)
			}
			args = obj
		}
		ids[raw.callID] = struct{}{}
		calls = append(calls, ToolCall{ID: raw.callID, Name: name, Arguments: args})
	}
	return calls, nil
}
