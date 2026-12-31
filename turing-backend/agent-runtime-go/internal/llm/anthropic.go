package llm

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

const (
	defaultAnthropicVersion                     = "2023-06-01"
	maxAnthropicHTTPErrorBodyBytes              = maxStreamTokenBytes
	maxAnthropicToolCalls                       = 128
	maxAnthropicToolCallArgumentBytes           = maxStreamTokenBytes
	maxAnthropicToolCallAggregateArgumentBytes  = maxStreamTokenBytes
	maxAnthropicToolCallAggregateIdentifierSize = 64 * 1024
)

// Anthropic speaks the native Anthropic Messages API (/v1/messages) with SSE
// streaming, native tool_use/tool_result blocks, prompt caching breakpoints,
// cache token accounting, and redirect refusal.
type Anthropic struct {
	baseURL             string
	apiKey              string
	version             string
	client              *http.Client
	contextWindowTokens int
	maxOutputTokens     int
}

var (
	_ Provider       = (*Anthropic)(nil)
	_ EgressProvider = (*Anthropic)(nil)
)

func NewAnthropic(baseURL string, apiKey string, client *http.Client) *Anthropic {
	if client == nil {
		client = http.DefaultClient
	}
	return &Anthropic{
		baseURL:             strings.TrimRight(baseURL, "/"),
		apiKey:              apiKey,
		version:             defaultAnthropicVersion,
		client:              egress.NoRedirectClient(client),
		contextWindowTokens: DefaultContextWindowTokens,
		maxOutputTokens:     DefaultMaxOutputTokens,
	}
}

func NewAnthropicWithLimits(
	baseURL string,
	apiKey string,
	client *http.Client,
	contextWindowTokens int,
	maxOutputTokens int,
) (*Anthropic, error) {
	if err := ValidateContextLimits(contextWindowTokens, maxOutputTokens); err != nil {
		return nil, err
	}
	provider := NewAnthropic(baseURL, apiKey, client)
	provider.contextWindowTokens = contextWindowTokens
	provider.maxOutputTokens = maxOutputTokens
	return provider, nil
}

func (p *Anthropic) ID() string { return "anthropic" }

func (p *Anthropic) EgressEndpoint() string { return p.baseURL }

func (p *Anthropic) ContextWindowTokens() int { return p.contextWindowTokens }

func (p *Anthropic) MaxOutputTokens() int { return p.maxOutputTokens }

func (p *Anthropic) messagesURL() string {
	if strings.HasSuffix(p.baseURL, "/messages") {
		return p.baseURL
	}
	if hasAPIVersionSuffix(p.baseURL) {
		return p.baseURL + "/messages"
	}
	return p.baseURL + "/v1/messages"
}

func (p *Anthropic) EstimateRequestTokens(req ChatRequest) (int, error) {
	imageCount := countMessageImages(req.Messages)
	body, _, err := p.marshalRequest(stripMessageImages(req))
	if err != nil {
		return 0, err
	}
	return EstimateWireTokens(body) + imageCount*estimatedTokensPerImage, nil
}

func (p *Anthropic) StreamChat(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error) {
	rawBody, aliases, err := p.marshalRequest(req)
	if err != nil {
		return nil, err
	}
	body, err := marshalProviderRequest("Anthropic", func() ([]byte, error) {
		return rawBody, nil
	})
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.messagesURL(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("content-type", "application/json")
	httpReq.Header.Set("accept", "text/event-stream")
	httpReq.Header.Set("anthropic-version", p.version)
	if p.apiKey != "" {
		httpReq.Header.Set("x-api-key", p.apiKey)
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
			code, msg := parseAnthropicHTTPError(resp.StatusCode, resp.Body)
			sendStreamEvent(ctx, out, providerError(code, msg))
			return
		}

		scanner := newSSEScanner(resp.Body)
		state := newAnthropicStreamState(aliases.byAlias)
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
			if trimmed == "" {
				continue
			}
			events, done, parseErr := parseAnthropicEvent(ev.Event, []byte(trimmed), state)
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
		message := "Anthropic stream ended before message_stop"
		if len(state.toolCalls) > 0 {
			message += fmt.Sprintf(" with %d unfinished tool call(s)", len(state.toolCalls))
		}
		sendStreamEvent(ctx, out, providerError("model_stream_error", message))
	}()
	return out, nil
}

type anthropicCacheControl struct {
	Type string `json:"type"`
}

type anthropicSystemBlock struct {
	Type         string                 `json:"type"`
	Text         string                 `json:"text"`
	CacheControl *anthropicCacheControl `json:"cache_control,omitempty"`
}

type anthropicTool struct {
	Name         string                 `json:"name"`
	Description  string                 `json:"description,omitempty"`
	InputSchema  map[string]any         `json:"input_schema"`
	CacheControl *anthropicCacheControl `json:"cache_control,omitempty"`
}

type anthropicImageSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

type anthropicContentBlock struct {
	Type   string                `json:"type"`
	Text   string                `json:"text,omitempty"`
	Source *anthropicImageSource `json:"source,omitempty"`
	ID     string                `json:"id,omitempty"`
	Name   string                `json:"name,omitempty"`
	// Input uses json.RawMessage so an empty JSON object "{}" (two bytes) is
	// always emitted on tool_use blocks while nil is omitted on text and
	// tool_result blocks. Using map[string]any with omitempty would drop "{}"
	// and cause Anthropic to return HTTP 400 for zero-argument tools.
	Input        json.RawMessage        `json:"input,omitempty"`
	ToolUseID    string                 `json:"tool_use_id,omitempty"`
	Content      *string                `json:"content,omitempty"`
	CacheControl *anthropicCacheControl `json:"cache_control,omitempty"`
}

type anthropicMessage struct {
	Role    string                  `json:"role"`
	Content []anthropicContentBlock `json:"content"`
}

type anthropicThinkingConfig struct {
	Type string `json:"type"`
}

type anthropicOutputConfig struct {
	Effort string `json:"effort"`
}

type anthropicMessagesRequest struct {
	Model        string                   `json:"model"`
	MaxTokens    int                      `json:"max_tokens"`
	Stream       bool                     `json:"stream"`
	Temperature  *float64                 `json:"temperature,omitempty"`
	Thinking     *anthropicThinkingConfig `json:"thinking,omitempty"`
	OutputConfig *anthropicOutputConfig   `json:"output_config,omitempty"`
	System       []anthropicSystemBlock   `json:"system,omitempty"`
	Tools        []anthropicTool          `json:"tools,omitempty"`
	Messages     []anthropicMessage       `json:"messages"`
}

func (p *Anthropic) marshalRequest(req ChatRequest) ([]byte, openAIToolAliases, error) {
	aliases, err := buildOpenAIToolAliases(req.Tools)
	if err != nil {
		return nil, openAIToolAliases{}, err
	}
	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = p.maxOutputTokens
	}

	var system []anthropicSystemBlock
	var messages []anthropicMessage
	appendBlocks := func(role string, blocks []anthropicContentBlock) {
		if len(blocks) == 0 {
			return
		}
		if len(messages) > 0 && messages[len(messages)-1].Role == role {
			messages[len(messages)-1].Content = append(messages[len(messages)-1].Content, blocks...)
			return
		}
		messages = append(messages, anthropicMessage{Role: role, Content: blocks})
	}

	for _, msg := range req.Messages {
		switch msg.Role {
		case "system":
			if strings.TrimSpace(msg.Content) != "" {
				system = append(system, anthropicSystemBlock{Type: "text", Text: msg.Content})
			}
		case "user":
			blocks := make([]anthropicContentBlock, 0, len(msg.Images)+1)
			for _, img := range msg.Images {
				blocks = append(blocks, anthropicContentBlock{
					Type: "image",
					Source: &anthropicImageSource{
						Type:      "base64",
						MediaType: img.MIMEType,
						Data:      base64.StdEncoding.EncodeToString(img.Data),
					},
				})
			}
			if strings.TrimSpace(msg.Content) != "" {
				blocks = append(blocks, anthropicContentBlock{Type: "text", Text: msg.Content})
			}
			appendBlocks("user", blocks)
		case "assistant":
			blocks := make([]anthropicContentBlock, 0, 1+len(msg.ToolCalls))
			if strings.TrimSpace(msg.Content) != "" {
				blocks = append(blocks, anthropicContentBlock{Type: "text", Text: msg.Content})
			}
			for _, call := range msg.ToolCalls {
				args := call.Arguments
				if args == nil {
					args = map[string]any{}
				}
				encodedArgs, err := json.Marshal(args)
				if err != nil {
					return nil, openAIToolAliases{}, err
				}
				name := call.Name
				if alias, ok := aliases.byOriginal[name]; ok {
					name = alias
				}
				blocks = append(blocks, anthropicContentBlock{
					Type:  "tool_use",
					ID:    call.ID,
					Name:  name,
					Input: encodedArgs,
				})
			}
			appendBlocks("assistant", blocks)
		case "tool":
			content := msg.Content
			appendBlocks("user", []anthropicContentBlock{{
				Type:      "tool_result",
				ToolUseID: msg.ToolCallID,
				Content:   &content,
			}})
		default:
			if strings.TrimSpace(msg.Content) != "" {
				appendBlocks("user", []anthropicContentBlock{{Type: "text", Text: msg.Content}})
			}
		}
	}

	// Prompt caching breakpoints (up to 3 total, within Anthropic's 4-breakpoint limit):
	// 1. Last tool definition (caches tool schemas across turns)
	// 2. Last system block (caches system prompt + persona/skills across turns)
	// 3. Last non-empty block of the second-to-last user turn (caches stable history prefix)
	tools := anthropicTools(req.Tools, aliases.byOriginal)
	if len(tools) > 0 {
		tools[len(tools)-1].CacheControl = &anthropicCacheControl{Type: "ephemeral"}
	}
	if len(system) > 0 {
		system[len(system)-1].CacheControl = &anthropicCacheControl{Type: "ephemeral"}
	}
	markAnthropicHistoryCacheBreakpoint(messages)

	wireReq := anthropicMessagesRequest{
		Model:     req.Model,
		MaxTokens: maxTokens,
		Stream:    true,
		System:    system,
		Tools:     tools,
		Messages:  messages,
	}
	if effort := strings.TrimSpace(strings.ToLower(req.ReasoningEffort)); effort != "" {
		wireReq.Thinking = &anthropicThinkingConfig{Type: "adaptive"}
		wireReq.OutputConfig = &anthropicOutputConfig{Effort: effort}
	} else if req.Temperature != 0 {
		temp := req.Temperature
		wireReq.Temperature = &temp
	}
	body, err := json.Marshal(wireReq)
	return body, aliases, err
}

func markAnthropicHistoryCacheBreakpoint(messages []anthropicMessage) {
	userIndices := make([]int, 0, len(messages))
	for i, msg := range messages {
		if msg.Role == "user" {
			userIndices = append(userIndices, i)
		}
	}
	if len(userIndices) < 2 {
		return
	}
	target := &messages[userIndices[len(userIndices)-2]]
	for i := len(target.Content) - 1; i >= 0; i-- {
		block := &target.Content[i]
		if block.Type == "tool_result" || (block.Type == "text" && block.Text != "") {
			block.CacheControl = &anthropicCacheControl{Type: "ephemeral"}
			return
		}
	}
}

func anthropicTools(definitions []ToolDefinition, aliases map[string]string) []anthropicTool {
	if len(definitions) == 0 {
		return nil
	}
	tools := make([]anthropicTool, 0, len(definitions))
	for _, definition := range definitions {
		schema := make(map[string]any, len(definition.Parameters)+1)
		for k, v := range definition.Parameters {
			schema[k] = v
		}
		if _, hasType := schema["type"]; !hasType {
			schema["type"] = "object"
		}
		name := definition.Name
		if alias, ok := aliases[name]; ok {
			name = alias
		}
		tools = append(tools, anthropicTool{
			Name:        name,
			Description: definition.Description,
			InputSchema: schema,
		})
	}
	return tools
}

type anthropicStreamToolCall struct {
	id          string
	name        string
	initial     map[string]any
	partialJSON strings.Builder
	sawDelta    bool
	stopped     bool
}

type anthropicStreamState struct {
	toolCalls       map[int]*anthropicStreamToolCall
	ignoredBlocks   map[int]struct{}
	argumentBytes   int
	identifierBytes int
	toolAliases     map[string]string
	stopReason      string
	sawStopReason   bool
	baseInput       *int64
	cacheCreate     *int64
	cacheRead       *int64
	output          *int64
}

func newAnthropicStreamState(toolAliases map[string]string) *anthropicStreamState {
	return &anthropicStreamState{
		toolCalls:     make(map[int]*anthropicStreamToolCall),
		ignoredBlocks: make(map[int]struct{}),
		toolAliases:   toolAliases,
	}
}

type anthropicWireUsage struct {
	InputTokens              *int64 `json:"input_tokens"`
	OutputTokens             *int64 `json:"output_tokens"`
	CacheCreationInputTokens *int64 `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     *int64 `json:"cache_read_input_tokens"`
}

func (state *anthropicStreamState) absorbUsage(raw json.RawMessage) {
	if len(raw) == 0 || string(raw) == "null" {
		return
	}
	var u anthropicWireUsage
	if err := json.Unmarshal(raw, &u); err != nil {
		return
	}
	if v := nonNegativeTokenCount(u.InputTokens); v != nil {
		state.baseInput = v
	}
	if v := nonNegativeTokenCount(u.CacheCreationInputTokens); v != nil {
		state.cacheCreate = v
	}
	if v := nonNegativeTokenCount(u.CacheReadInputTokens); v != nil {
		state.cacheRead = v
	}
	if v := nonNegativeTokenCount(u.OutputTokens); v != nil {
		state.output = v
	}
}

func (state *anthropicStreamState) tokenUsage() *TokenUsage {
	var usage TokenUsage
	if state.baseInput != nil || state.cacheCreate != nil || state.cacheRead != nil {
		var total *int64
		ok := true
		total, ok = addNonNegativeTokenCount(total, state.baseInput, ok)
		total, ok = addNonNegativeTokenCount(total, state.cacheCreate, ok)
		total, ok = addNonNegativeTokenCount(total, state.cacheRead, ok)
		if ok {
			usage.InputTokens = total
		}
		usage.CacheCreationTokens = state.cacheCreate
		usage.CacheReadTokens = state.cacheRead
	}
	usage.OutputTokens = state.output
	if !usage.Reported() {
		return nil
	}
	return &usage
}

func addNonNegativeTokenCount(total *int64, delta *int64, ok bool) (*int64, bool) {
	if !ok || delta == nil {
		return total, ok
	}
	if total == nil {
		return TokenCount(*delta), true
	}
	if *total > math.MaxInt64-*delta {
		return nil, false
	}
	return TokenCount(*total + *delta), true
}

type anthropicSSEEnvelope struct {
	Type         string          `json:"type"`
	Index        *int            `json:"index"`
	Message      json.RawMessage `json:"message"`
	ContentBlock json.RawMessage `json:"content_block"`
	Delta        json.RawMessage `json:"delta"`
	Usage        json.RawMessage `json:"usage"`
	Error        json.RawMessage `json:"error"`
}

func parseAnthropicEvent(eventHeader string, data []byte, state *anthropicStreamState) ([]StreamEvent, bool, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var env anthropicSSEEnvelope
	if err := decoder.Decode(&env); err != nil {
		return nil, false, err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			err = fmt.Errorf("multiple JSON values")
		}
		return nil, false, fmt.Errorf("malformed Anthropic chunk: %w", err)
	}

	kind := env.Type
	if kind == "" {
		kind = eventHeader
	}
	switch kind {
	case "ping":
		return nil, false, nil

	case "message_start":
		if len(env.Message) > 0 && string(env.Message) != "null" {
			var msg struct {
				Usage json.RawMessage `json:"usage"`
			}
			if err := json.Unmarshal(env.Message, &msg); err != nil {
				return nil, false, fmt.Errorf("malformed message_start: %w", err)
			}
			state.absorbUsage(msg.Usage)
		}
		return nil, false, nil

	case "content_block_start":
		if env.Index == nil || *env.Index < 0 {
			return nil, false, fmt.Errorf("content_block_start missing valid index")
		}
		index := *env.Index
		var block struct {
			Type  string          `json:"type"`
			Text  string          `json:"text"`
			ID    string          `json:"id"`
			Name  string          `json:"name"`
			Input json.RawMessage `json:"input"`
		}
		if err := json.Unmarshal(env.ContentBlock, &block); err != nil {
			return nil, false, fmt.Errorf("malformed content_block: %w", err)
		}
		switch block.Type {
		case "text":
			if block.Text != "" {
				return []StreamEvent{{Type: "delta", Text: block.Text}}, false, nil
			}
			return nil, false, nil
		case "tool_use":
			if _, exists := state.toolCalls[index]; exists {
				return nil, false, fmt.Errorf("duplicate tool_use block index %d", index)
			}
			if len(state.toolCalls) >= maxAnthropicToolCalls {
				return nil, false, fmt.Errorf("tool call count exceeds %d", maxAnthropicToolCalls)
			}
			if block.ID == "" || block.Name == "" {
				return nil, false, fmt.Errorf("tool_use block %d missing id or name", index)
			}
			idBytes := state.identifierBytes + len(block.ID) + len(block.Name)
			if idBytes > maxAnthropicToolCallAggregateIdentifierSize {
				return nil, false, fmt.Errorf("tool call ID and name bytes exceed %d", maxAnthropicToolCallAggregateIdentifierSize)
			}
			var initial map[string]any
			if len(block.Input) > 0 && string(block.Input) != "null" {
				if len(block.Input) > maxAnthropicToolCallArgumentBytes ||
					len(block.Input) > maxAnthropicToolCallAggregateArgumentBytes-state.argumentBytes {
					return nil, false, fmt.Errorf("tool_use block %d input exceeds size limit", index)
				}
				dec := json.NewDecoder(bytes.NewReader(block.Input))
				dec.UseNumber()
				var decoded any
				if err := dec.Decode(&decoded); err != nil {
					return nil, false, fmt.Errorf("tool_use block %d input malformed: %w", index, err)
				}
				obj, ok := decoded.(map[string]any)
				if !ok {
					return nil, false, fmt.Errorf("tool_use block %d input must be a JSON object", index)
				}
				initial = obj
			}
			state.identifierBytes = idBytes
			state.toolCalls[index] = &anthropicStreamToolCall{
				id:      block.ID,
				name:    block.Name,
				initial: initial,
			}
			return nil, false, nil
		case "thinking", "redacted_thinking":
			state.ignoredBlocks[index] = struct{}{}
			return nil, false, nil
		default:
			state.ignoredBlocks[index] = struct{}{}
			return nil, false, nil
		}

	case "content_block_delta":
		if env.Index == nil || *env.Index < 0 {
			return nil, false, fmt.Errorf("content_block_delta missing valid index")
		}
		index := *env.Index
		if _, ignored := state.ignoredBlocks[index]; ignored {
			return nil, false, nil
		}
		var delta struct {
			Type        string `json:"type"`
			Text        string `json:"text"`
			PartialJSON string `json:"partial_json"`
		}
		if err := json.Unmarshal(env.Delta, &delta); err != nil {
			return nil, false, fmt.Errorf("malformed content_block_delta: %w", err)
		}
		switch delta.Type {
		case "text_delta":
			if delta.Text != "" {
				return []StreamEvent{{Type: "delta", Text: delta.Text}}, false, nil
			}
			return nil, false, nil
		case "input_json_delta":
			call := state.toolCalls[index]
			if call == nil {
				return nil, false, fmt.Errorf("input_json_delta for unknown tool_use index %d", index)
			}
			fragLen := len(delta.PartialJSON)
			if fragLen > maxAnthropicToolCallArgumentBytes-call.partialJSON.Len() {
				return nil, false, fmt.Errorf("tool call %d arguments exceed %d bytes", index, maxAnthropicToolCallArgumentBytes)
			}
			if fragLen > maxAnthropicToolCallAggregateArgumentBytes-state.argumentBytes {
				return nil, false, fmt.Errorf("aggregate tool arguments exceed %d bytes", maxAnthropicToolCallAggregateArgumentBytes)
			}
			call.partialJSON.WriteString(delta.PartialJSON)
			call.sawDelta = true
			state.argumentBytes += fragLen
			return nil, false, nil
		case "thinking_delta", "signature_delta":
			return nil, false, nil
		default:
			return nil, false, nil
		}

	case "content_block_stop":
		if env.Index != nil {
			if call := state.toolCalls[*env.Index]; call != nil {
				call.stopped = true
			}
		}
		return nil, false, nil

	case "message_delta":
		state.absorbUsage(env.Usage)
		if len(env.Delta) > 0 && string(env.Delta) != "null" {
			var delta struct {
				StopReason *string `json:"stop_reason"`
			}
			if err := json.Unmarshal(env.Delta, &delta); err != nil {
				return nil, false, fmt.Errorf("malformed message_delta: %w", err)
			}
			if delta.StopReason != nil {
				state.stopReason = mapAnthropicStopReason(*delta.StopReason)
				state.sawStopReason = true
			}
		}
		return nil, false, nil

	case "message_stop":
		reason := state.stopReason
		if !state.sawStopReason || reason == "" {
			reason = "stop"
		}
		events := make([]StreamEvent, 0, 2)
		switch {
		case reason == "tool_calls":
			if len(state.toolCalls) == 0 {
				return nil, false, fmt.Errorf("stop_reason tool_use received without any tool_use blocks")
			}
			calls, err := finalizeAnthropicToolCalls(state, false)
			if err != nil {
				return nil, false, err
			}
			events = append(events, StreamEvent{Type: "tool_call", ToolCalls: calls})
		case reason == "length" && len(state.toolCalls) > 0:
			calls, err := finalizeAnthropicToolCalls(state, true)
			if err != nil {
				return nil, false, err
			}
			if len(calls) > 0 {
				events = append(events, StreamEvent{Type: "tool_call", ToolCalls: calls})
			}
		case len(state.toolCalls) > 0:
			return nil, false, fmt.Errorf("stop_reason %q received with unfinished tool_use blocks", reason)
		}
		events = append(events, StreamEvent{
			Type:         "completed",
			FinishReason: reason,
			Usage:        state.tokenUsage(),
		})
		return events, true, nil

	case "error":
		ev, err := parseAnthropicErrorObject(env.Error)
		if err != nil {
			return nil, false, err
		}
		return []StreamEvent{ev}, true, nil

	default:
		// Anthropic's API versioning policy allows new SSE event types to be
		// introduced additively; ignore unrecognized events gracefully.
		return nil, false, nil
	}
}

func finalizeAnthropicToolCalls(state *anthropicStreamState, completeOnly bool) ([]ToolCall, error) {
	indices := make([]int, 0, len(state.toolCalls))
	for index := range state.toolCalls {
		indices = append(indices, index)
	}
	sort.Ints(indices)

	calls := make([]ToolCall, 0, len(indices))
	ids := make(map[string]struct{}, len(indices))
	for _, index := range indices {
		raw := state.toolCalls[index]
		if completeOnly && !raw.stopped {
			continue
		}
		if _, dup := ids[raw.id]; dup {
			return nil, fmt.Errorf("tool_use block %d has duplicate ID %q", index, raw.id)
		}
		name := raw.name
		if original, ok := state.toolAliases[name]; ok {
			name = original
		}
		args := map[string]any{}
		if raw.sawDelta && raw.partialJSON.Len() > 0 {
			dec := json.NewDecoder(strings.NewReader(raw.partialJSON.String()))
			dec.UseNumber()
			var decoded any
			if err := dec.Decode(&decoded); err != nil {
				if completeOnly {
					continue
				}
				return nil, fmt.Errorf("tool_use block %d arguments malformed: %w", index, err)
			}
			if err := dec.Decode(&struct{}{}); err != io.EOF {
				if completeOnly {
					continue
				}
				if err == nil {
					err = fmt.Errorf("multiple JSON values")
				}
				return nil, fmt.Errorf("tool_use block %d arguments malformed: %w", index, err)
			}
			obj, ok := decoded.(map[string]any)
			if !ok {
				if completeOnly {
					continue
				}
				return nil, fmt.Errorf("tool_use block %d arguments must be a JSON object", index)
			}
			args = obj
		} else if raw.initial != nil {
			args = raw.initial
		}
		ids[raw.id] = struct{}{}
		calls = append(calls, ToolCall{ID: raw.id, Name: name, Arguments: args})
	}
	return calls, nil
}

func mapAnthropicStopReason(reason string) string {
	switch reason {
	case "end_turn", "stop_sequence", "pause_turn":
		return "stop"
	case "max_tokens", "model_context_window_exceeded":
		return "length"
	case "tool_use":
		return "tool_calls"
	case "refusal":
		return "content_filter"
	default:
		return reason
	}
}

func parseAnthropicErrorObject(raw json.RawMessage) (StreamEvent, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return StreamEvent{}, fmt.Errorf("malformed Anthropic error event: missing error object")
	}
	var payload struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return StreamEvent{}, fmt.Errorf("malformed Anthropic error event: %w", err)
	}
	if strings.TrimSpace(payload.Message) == "" {
		return StreamEvent{}, fmt.Errorf("malformed Anthropic error event: missing message")
	}
	msg := "Anthropic provider error"
	if payload.Type != "" {
		msg += fmt.Sprintf(" (%s)", payload.Type)
	}
	msg += ": " + payload.Message
	return providerError(classifyAnthropicError(payload.Type), msg), nil
}

func parseAnthropicHTTPError(status int, body io.Reader) (string, string) {
	fallbackCode := providerHTTPErrorCode(status)
	fallbackMsg := fmt.Sprintf("Anthropic provider returned %d", status)
	data, err := io.ReadAll(io.LimitReader(body, int64(maxAnthropicHTTPErrorBodyBytes)+1))
	if err != nil || len(data) == 0 || len(data) > maxAnthropicHTTPErrorBodyBytes {
		return fallbackCode, fallbackMsg
	}
	var env struct {
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(data, &env); err != nil || env.Error.Type == "" {
		return fallbackCode, fallbackMsg
	}
	code := classifyAnthropicError(env.Error.Type)
	if code == "model_error" {
		code = fallbackCode
	}
	if strings.TrimSpace(env.Error.Message) != "" {
		return code, fmt.Sprintf("Anthropic provider returned %d (%s): %s", status, env.Error.Type, env.Error.Message)
	}
	return code, fallbackMsg
}

func classifyAnthropicError(errorType string) string {
	switch strings.ToLower(strings.TrimSpace(errorType)) {
	case "billing_error":
		return "model_quota_exceeded"
	case "authentication_error", "permission_error":
		return "model_auth_failed"
	case "invalid_request_error", "not_found_error", "request_too_large":
		return "model_request_failed"
	case "rate_limit_error", "overloaded_error", "api_error":
		return "model_unavailable"
	default:
		return "model_error"
	}
}

// hasAPIVersionSuffix reports whether baseURL's final path segment is a version
// tag like v1, v1beta, v1alpha, or v2.
func hasAPIVersionSuffix(baseURL string) bool {
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return false
	}
	path := strings.TrimRight(parsed.Path, "/")
	if path == "" {
		return false
	}
	segment := path
	if idx := strings.LastIndexByte(path, '/'); idx >= 0 {
		segment = path[idx+1:]
	}
	if len(segment) < 2 || (segment[0] != 'v' && segment[0] != 'V') {
		return false
	}
	if segment[1] < '0' || segment[1] > '9' {
		return false
	}
	i := 1
	for i < len(segment) && segment[i] >= '0' && segment[i] <= '9' {
		i++
	}
	for i < len(segment) {
		c := segment[i]
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') {
			return false
		}
		i++
	}
	return true
}
