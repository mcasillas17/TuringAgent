package llm

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

const (
	maxGeminiHTTPErrorBodyBytes              = maxStreamTokenBytes
	maxGeminiToolCalls                       = 128
	maxGeminiToolCallArgumentBytes           = maxStreamTokenBytes
	maxGeminiToolCallAggregateArgumentBytes  = maxStreamTokenBytes
	maxGeminiToolCallAggregateIdentifierSize = 64 * 1024
	defaultGeminiUsageDrainTimeout           = 2 * time.Second
)

// Gemini speaks the native Google Gemini GenerateContent API
// (:streamGenerateContent?alt=sse) with x-goog-api-key header authentication,
// native functionCall/functionResponse parts, usageMetadata accounting, and
// redirect refusal.
type Gemini struct {
	baseURL             string
	apiKey              string
	client              *http.Client
	contextWindowTokens int
	maxOutputTokens     int
	usageDrainTimeout   time.Duration
}

var (
	_ Provider       = (*Gemini)(nil)
	_ EgressProvider = (*Gemini)(nil)
)

func NewGemini(baseURL string, apiKey string, client *http.Client) *Gemini {
	if client == nil {
		client = http.DefaultClient
	}
	return &Gemini{
		baseURL:             strings.TrimRight(baseURL, "/"),
		apiKey:              apiKey,
		client:              egress.NoRedirectClient(client),
		contextWindowTokens: DefaultContextWindowTokens,
		maxOutputTokens:     DefaultMaxOutputTokens,
		usageDrainTimeout:   defaultGeminiUsageDrainTimeout,
	}
}

func NewGeminiWithLimits(
	baseURL string,
	apiKey string,
	client *http.Client,
	contextWindowTokens int,
	maxOutputTokens int,
) (*Gemini, error) {
	if err := ValidateContextLimits(contextWindowTokens, maxOutputTokens); err != nil {
		return nil, err
	}
	provider := NewGemini(baseURL, apiKey, client)
	provider.contextWindowTokens = contextWindowTokens
	provider.maxOutputTokens = maxOutputTokens
	return provider, nil
}

func (p *Gemini) ID() string { return "gemini" }

func (p *Gemini) EgressEndpoint() string { return p.baseURL }

func (p *Gemini) ContextWindowTokens() int { return p.contextWindowTokens }

func (p *Gemini) MaxOutputTokens() int { return p.maxOutputTokens }

func (p *Gemini) streamURL(model string) string {
	trimmed := strings.TrimPrefix(strings.TrimSpace(model), "models/")
	escaped := url.PathEscape(trimmed)
	prefix := p.baseURL
	if !hasAPIVersionSuffix(prefix) {
		prefix += "/v1beta"
	}
	return prefix + "/models/" + escaped + ":streamGenerateContent?alt=sse"
}

func (p *Gemini) EstimateRequestTokens(req ChatRequest) (int, error) {
	imageCount := countMessageImages(req.Messages)
	body, _, err := p.marshalRequest(stripMessageImages(req))
	if err != nil {
		return 0, err
	}
	return EstimateWireTokens(body) + imageCount*estimatedTokensPerImage, nil
}

func (p *Gemini) StreamChat(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error) {
	rawBody, aliases, err := p.marshalRequest(req)
	if err != nil {
		return nil, err
	}
	body, err := marshalProviderRequest("Gemini", func() ([]byte, error) {
		return rawBody, nil
	})
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.streamURL(req.Model), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("content-type", "application/json")
	httpReq.Header.Set("accept", "text/event-stream")
	if p.apiKey != "" {
		// Always pass via header, never query string, so credentials never
		// enter URL logs or error strings.
		httpReq.Header.Set("x-goog-api-key", p.apiKey)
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
			code, msg := parseGeminiHTTPError(resp.StatusCode, resp.Body)
			sendStreamEvent(ctx, out, providerError(code, msg))
			return
		}

		scanner := newSSEScanner(resp.Body)
		state := newGeminiStreamState(aliases.byAlias)
		var drainDeadline *time.Timer
		defer func() {
			if drainDeadline != nil {
				drainDeadline.Stop()
			}
		}()

		emitCompletion := func() {
			reason := state.finishReason
			if len(state.toolCalls) > 0 && reason == "stop" {
				reason = "tool_calls"
			}
			if len(state.toolCalls) > 0 {
				if !sendStreamEvent(ctx, out, StreamEvent{Type: "tool_call", ToolCalls: state.toolCalls}) {
					return
				}
			}
			sendStreamEvent(ctx, out, StreamEvent{
				Type:         "completed",
				FinishReason: reason,
				Usage:        state.tokenUsage(),
			})
		}

		for {
			ev, ok, err := scanner.Next()
			if err != nil {
				if state.finished {
					emitCompletion()
					return
				}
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
			if state.finished {
				state.absorbUsageFromChunk([]byte(trimmed))
				continue
			}
			events, terminalErr, fatalErr := parseGeminiChunk([]byte(trimmed), state)
			if fatalErr != nil {
				sendStreamEvent(ctx, out, providerError("model_bad_chunk", fatalErr.Error()))
				return
			}
			if terminalErr != nil {
				sendStreamEvent(ctx, out, *terminalErr)
				return
			}
			for _, streamEv := range events {
				if !sendStreamEvent(ctx, out, streamEv) {
					return
				}
			}
			if state.finished {
				if deadline, hasDeadline := ctx.Deadline(); hasDeadline && time.Until(deadline) <= p.usageDrainTimeout {
					emitCompletion()
					return
				}
				if drainDeadline == nil {
					drainDeadline = time.AfterFunc(p.usageDrainTimeout, func() {
						_ = resp.Body.Close()
					})
				}
			}
		}

		if state.finished {
			emitCompletion()
			return
		}
		if ctx.Err() != nil {
			return
		}
		message := "Gemini stream ended before a terminal event"
		if len(state.toolCalls) > 0 {
			message += fmt.Sprintf(" with %d unfinished tool call(s)", len(state.toolCalls))
		}
		sendStreamEvent(ctx, out, providerError("model_stream_error", message))
	}()
	return out, nil
}

type geminiInlineData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

type geminiPart struct {
	Text             string                  `json:"text,omitempty"`
	InlineData       *geminiInlineData       `json:"inlineData,omitempty"`
	FunctionCall     *geminiFunctionCall     `json:"functionCall,omitempty"`
	FunctionResponse *geminiFunctionResponse `json:"functionResponse,omitempty"`
	ThoughtSignature string                  `json:"thoughtSignature,omitempty"`
}

type geminiFunctionCall struct {
	ID   string         `json:"id,omitempty"`
	Name string         `json:"name"`
	Args map[string]any `json:"args,omitempty"`
}

type geminiFunctionResponse struct {
	ID       string         `json:"id,omitempty"`
	Name     string         `json:"name"`
	Response map[string]any `json:"response"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiFunctionDeclaration struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

type geminiTool struct {
	FunctionDeclarations []geminiFunctionDeclaration `json:"functionDeclarations"`
}

type geminiThinkingConfig struct {
	ThinkingBudget int `json:"thinkingBudget,omitempty"`
}

type geminiGenerationConfig struct {
	MaxOutputTokens int                   `json:"maxOutputTokens,omitempty"`
	Temperature     *float64              `json:"temperature,omitempty"`
	ThinkingConfig  *geminiThinkingConfig `json:"thinkingConfig,omitempty"`
}

type geminiRequest struct {
	SystemInstruction *geminiContent          `json:"systemInstruction,omitempty"`
	Contents          []geminiContent         `json:"contents"`
	Tools             []geminiTool            `json:"tools,omitempty"`
	GenerationConfig  *geminiGenerationConfig `json:"generationConfig,omitempty"`
}

func (p *Gemini) marshalRequest(req ChatRequest) ([]byte, openAIToolAliases, error) {
	aliases, err := buildGeminiToolAliases(req.Tools)
	if err != nil {
		return nil, openAIToolAliases{}, err
	}
	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = p.maxOutputTokens
	}

	var systemParts []geminiPart
	var contents []geminiContent
	callIDToName := make(map[string]string)

	appendParts := func(role string, parts []geminiPart) {
		if len(parts) == 0 {
			return
		}
		if len(contents) > 0 && contents[len(contents)-1].Role == role {
			contents[len(contents)-1].Parts = append(contents[len(contents)-1].Parts, parts...)
			return
		}
		contents = append(contents, geminiContent{Role: role, Parts: parts})
	}

	for _, msg := range req.Messages {
		switch msg.Role {
		case "system":
			if strings.TrimSpace(msg.Content) != "" {
				systemParts = append(systemParts, geminiPart{Text: msg.Content})
			}
		case "user":
			parts := make([]geminiPart, 0, len(msg.Images)+1)
			if strings.TrimSpace(msg.Content) != "" {
				parts = append(parts, geminiPart{Text: msg.Content})
			}
			for _, img := range msg.Images {
				parts = append(parts, geminiPart{
					InlineData: &geminiInlineData{
						MimeType: img.MIMEType,
						Data:     base64.StdEncoding.EncodeToString(img.Data),
					},
				})
			}
			appendParts("user", parts)
		case "assistant":
			parts := make([]geminiPart, 0, 1+len(msg.ToolCalls))
			if strings.TrimSpace(msg.Content) != "" {
				parts = append(parts, geminiPart{Text: msg.Content})
			}
			for _, call := range msg.ToolCalls {
				args := call.Arguments
				if args == nil {
					args = map[string]any{}
				}
				name := call.Name
				if alias, ok := aliases.byOriginal[name]; ok {
					name = alias
				}
				if call.ID != "" {
					callIDToName[call.ID] = name
				}
				parts = append(parts, geminiPart{
					FunctionCall: &geminiFunctionCall{
						ID:   call.ID,
						Name: name,
						Args: args,
					},
					ThoughtSignature: call.ThoughtSignature,
				})
			}
			appendParts("model", parts)
		case "tool":
			name := msg.Name
			if alias, ok := aliases.byOriginal[name]; ok {
				name = alias
			} else if name == "" && msg.ToolCallID != "" {
				name = callIDToName[msg.ToolCallID]
			}
			if name == "" {
				name = "tool"
			}
			appendParts("user", []geminiPart{{
				FunctionResponse: &geminiFunctionResponse{
					ID:       msg.ToolCallID,
					Name:     name,
					Response: geminiFunctionResponseObject(msg.Content),
				},
			}})
		default:
			if strings.TrimSpace(msg.Content) != "" {
				appendParts("user", []geminiPart{{Text: msg.Content}})
			}
		}
	}

	wireReq := geminiRequest{
		Contents: contents,
		GenerationConfig: &geminiGenerationConfig{
			MaxOutputTokens: maxTokens,
		},
	}
	if req.Temperature != 0 {
		temp := req.Temperature
		wireReq.GenerationConfig.Temperature = &temp
	}
	if budget := reasoningBudgetTokens(req.ReasoningEffort, maxTokens); budget > 0 {
		wireReq.GenerationConfig.ThinkingConfig = &geminiThinkingConfig{ThinkingBudget: budget}
	}
	if len(systemParts) > 0 {
		wireReq.SystemInstruction = &geminiContent{Parts: systemParts}
	}
	if len(req.Tools) > 0 {
		decls := make([]geminiFunctionDeclaration, 0, len(req.Tools))
		for _, def := range req.Tools {
			name := def.Name
			if alias, ok := aliases.byOriginal[name]; ok {
				name = alias
			}
			var params map[string]any
			if len(def.Parameters) > 0 {
				params = sanitizeGeminiSchema(def.Parameters)
			}
			decls = append(decls, geminiFunctionDeclaration{
				Name:        name,
				Description: def.Description,
				Parameters:  params,
			})
		}
		wireReq.Tools = []geminiTool{{FunctionDeclarations: decls}}
	}

	body, err := json.Marshal(wireReq)
	return body, aliases, err
}

// geminiFunctionResponseObject wraps tool output as a JSON object as required
// by Gemini's FunctionResponse.response protobuf Struct field.
func geminiFunctionResponseObject(content string) map[string]any {
	trimmed := strings.TrimSpace(content)
	if strings.HasPrefix(trimmed, "{") {
		dec := json.NewDecoder(strings.NewReader(trimmed))
		dec.UseNumber()
		var decoded any
		if err := dec.Decode(&decoded); err == nil {
			if err := dec.Decode(&struct{}{}); err == io.EOF {
				if obj, ok := decoded.(map[string]any); ok {
					return obj
				}
			}
		}
	}
	return map[string]any{"output": content}
}

// geminiAllowedSchemaKeys is the OpenAPI 3.0 Schema subset accepted by Gemini's
// FunctionDeclaration.parameters protobuf message across v1 and v1beta.
// Any JSON Schema keyword outside this set (such as $schema, $defs, $ref,
// additionalProperties, allOf, not, exclusiveMinimum, uniqueItems, prefixItems)
// is dropped so one rich MCP tool schema cannot break all Gemini calls.
var geminiAllowedSchemaKeys = map[string]struct{}{
	"type":             {},
	"format":           {},
	"title":            {},
	"description":      {},
	"nullable":         {},
	"enum":             {},
	"maxItems":         {},
	"minItems":         {},
	"required":         {},
	"minProperties":    {},
	"maxProperties":    {},
	"minLength":        {},
	"maxLength":        {},
	"pattern":          {},
	"example":          {},
	"propertyOrdering": {},
	"default":          {},
	"minimum":          {},
	"maximum":          {},
}

func sanitizeGeminiSchema(schema map[string]any) map[string]any {
	if schema == nil {
		return nil
	}
	out := make(map[string]any, len(schema))
	for k, v := range schema {
		switch k {
		case "properties":
			// Map keys inside "properties" are parameter names, not schema
			// keywords; keep every parameter name and sanitize its value schema.
			if props, ok := v.(map[string]any); ok {
				copied := make(map[string]any, len(props))
				for propName, propSchema := range props {
					if child, isMap := propSchema.(map[string]any); isMap {
						copied[propName] = sanitizeGeminiSchema(child)
					} else {
						copied[propName] = propSchema
					}
				}
				out["properties"] = copied
			}
		case "items":
			if child, ok := v.(map[string]any); ok {
				out["items"] = sanitizeGeminiSchema(child)
			}
		case "anyOf":
			if list, ok := v.([]any); ok {
				out["anyOf"] = sanitizeGeminiSchemaList(list)
			}
		case "oneOf":
			if _, hasAnyOf := schema["anyOf"]; !hasAnyOf {
				if list, ok := v.([]any); ok {
					out["anyOf"] = sanitizeGeminiSchemaList(list)
				}
			}
		case "const":
			if _, hasEnum := schema["enum"]; !hasEnum {
				out["enum"] = []any{v}
			}
		default:
			if _, allowed := geminiAllowedSchemaKeys[k]; allowed {
				out[k] = cloneGeminiPrimitive(v)
			}
		}
	}
	if _, hasType := out["type"]; !hasType {
		if _, hasProps := out["properties"]; hasProps {
			out["type"] = "object"
		}
	}
	return out
}

func sanitizeGeminiSchemaList(list []any) []any {
	copied := make([]any, 0, len(list))
	for _, elem := range list {
		if child, ok := elem.(map[string]any); ok {
			copied = append(copied, sanitizeGeminiSchema(child))
		}
	}
	return copied
}

func cloneGeminiPrimitive(v any) any {
	switch typed := v.(type) {
	case []any:
		copied := make([]any, len(typed))
		for i, elem := range typed {
			copied[i] = cloneGeminiPrimitive(elem)
		}
		return copied
	case []string:
		copied := make([]string, len(typed))
		copy(copied, typed)
		return copied
	default:
		return v
	}
}

func buildGeminiToolAliases(definitions []ToolDefinition) (openAIToolAliases, error) {
	return buildToolAliases(definitions, "Gemini", isGeminiFunctionName, geminiToolAlias)
}

func isGeminiNameStart(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || b == '_'
}

func isGeminiFunctionName(name string) bool {
	if len(name) == 0 || len(name) > 64 {
		return false
	}
	if !isGeminiNameStart(name[0]) {
		return false
	}
	for i := 1; i < len(name); i++ {
		c := name[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '-' {
			continue
		}
		return false
	}
	return true
}

func geminiToolAlias(original string, attempt int) string {
	prefix := sanitizeOpenAIToolName(original)
	if len(prefix) == 0 || !isGeminiNameStart(prefix[0]) {
		prefix = "t_" + prefix
	}
	hashInput := original
	if attempt > 0 {
		hashInput = fmt.Sprintf("%s#%d", original, attempt)
	}
	sum := sha256.Sum256([]byte(hashInput))
	const suffixLength = 12
	suffix := fmt.Sprintf("%x", sum[:])[:suffixLength]
	const maxPrefixLength = 64 - 1 - suffixLength
	if len(prefix) > maxPrefixLength {
		prefix = prefix[:maxPrefixLength]
	}
	return prefix + "_" + suffix
}

type geminiStreamState struct {
	toolCalls       []ToolCall
	toolCallIDs     map[string]struct{}
	argumentBytes   int
	identifierBytes int
	toolAliases     map[string]string
	finishReason    string
	finished        bool
	promptTokens    *int64
	candidateTokens *int64
	thoughtsTokens  *int64
	cachedTokens    *int64
}

func newGeminiStreamState(toolAliases map[string]string) *geminiStreamState {
	return &geminiStreamState{
		toolCallIDs: make(map[string]struct{}),
		toolAliases: toolAliases,
	}
}

type geminiUsageMetadata struct {
	PromptTokenCount        *int64 `json:"promptTokenCount"`
	CandidatesTokenCount    *int64 `json:"candidatesTokenCount"`
	ThoughtsTokenCount      *int64 `json:"thoughtsTokenCount"`
	CachedContentTokenCount *int64 `json:"cachedContentTokenCount"`
}

func (state *geminiStreamState) absorbUsage(raw json.RawMessage) {
	if len(raw) == 0 || string(raw) == "null" {
		return
	}
	var u geminiUsageMetadata
	if err := json.Unmarshal(raw, &u); err != nil {
		return
	}
	if v := nonNegativeTokenCount(u.PromptTokenCount); v != nil {
		state.promptTokens = v
	}
	if v := nonNegativeTokenCount(u.CandidatesTokenCount); v != nil {
		state.candidateTokens = v
	}
	if v := nonNegativeTokenCount(u.ThoughtsTokenCount); v != nil {
		state.thoughtsTokens = v
	}
	if v := nonNegativeTokenCount(u.CachedContentTokenCount); v != nil {
		state.cachedTokens = v
	}
}

func (state *geminiStreamState) absorbUsageFromChunk(data []byte) {
	var env struct {
		UsageMetadata json.RawMessage `json:"usageMetadata"`
	}
	if err := json.Unmarshal(data, &env); err != nil {
		return
	}
	state.absorbUsage(env.UsageMetadata)
}

func (state *geminiStreamState) tokenUsage() *TokenUsage {
	var usage TokenUsage
	usage.InputTokens = state.promptTokens
	usage.CacheReadTokens = state.cachedTokens
	if state.candidateTokens != nil || state.thoughtsTokens != nil {
		var outTotal *int64
		ok := true
		outTotal, ok = addNonNegativeTokenCount(outTotal, state.candidateTokens, ok)
		outTotal, ok = addNonNegativeTokenCount(outTotal, state.thoughtsTokens, ok)
		if ok {
			usage.OutputTokens = outTotal
		}
	}
	if !usage.Reported() {
		return nil
	}
	return &usage
}

type geminiQuotaViolation struct {
	QuotaID string `json:"quotaId"`
}

type geminiErrorDetail struct {
	Type       string                 `json:"@type"`
	Reason     string                 `json:"reason"`
	Violations []geminiQuotaViolation `json:"violations"`
}

type geminiErrorBody struct {
	Code    int                 `json:"code"`
	Message string              `json:"message"`
	Status  string              `json:"status"`
	Details []geminiErrorDetail `json:"details"`
}

type geminiStreamChunk struct {
	Candidates     json.RawMessage `json:"candidates"`
	UsageMetadata  json.RawMessage `json:"usageMetadata"`
	PromptFeedback json.RawMessage `json:"promptFeedback"`
	Error          json.RawMessage `json:"error"`
}

func parseGeminiChunk(data []byte, state *geminiStreamState) ([]StreamEvent, *StreamEvent, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var chunk geminiStreamChunk
	if err := dec.Decode(&chunk); err != nil {
		return nil, nil, err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			err = fmt.Errorf("multiple JSON values")
		}
		return nil, nil, fmt.Errorf("malformed Gemini chunk: %w", err)
	}

	state.absorbUsage(chunk.UsageMetadata)

	if len(chunk.Error) > 0 && string(chunk.Error) != "null" {
		var errBody geminiErrorBody
		if err := json.Unmarshal(chunk.Error, &errBody); err != nil || strings.TrimSpace(errBody.Message) == "" {
			return nil, nil, fmt.Errorf("malformed Gemini error envelope")
		}
		code := classifyGeminiError(errBody.Code, errBody.Status, errBody.Details)
		msg := "Gemini provider error"
		if errBody.Status != "" {
			msg += fmt.Sprintf(" (%s)", errBody.Status)
		}
		msg += ": " + errBody.Message
		ev := providerError(code, msg)
		return nil, &ev, nil
	}

	var candidates []struct {
		Content *struct {
			Parts []struct {
				Text             string `json:"text"`
				Thought          bool   `json:"thought"`
				ThoughtSignature string `json:"thoughtSignature"`
				FunctionCall     *struct {
					ID   string          `json:"id"`
					Name string          `json:"name"`
					Args json.RawMessage `json:"args"`
				} `json:"functionCall"`
			} `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	}
	if len(chunk.Candidates) > 0 && string(chunk.Candidates) != "null" {
		if err := json.Unmarshal(chunk.Candidates, &candidates); err != nil {
			return nil, nil, fmt.Errorf("malformed Gemini candidates: %w", err)
		}
	}

	if len(candidates) == 0 {
		if len(chunk.PromptFeedback) > 0 && string(chunk.PromptFeedback) != "null" {
			var fb struct {
				BlockReason string `json:"blockReason"`
			}
			if err := json.Unmarshal(chunk.PromptFeedback, &fb); err == nil && fb.BlockReason != "" {
				state.finishReason = "content_filter"
				state.finished = true
			}
		}
		return nil, nil, nil
	}

	cand := candidates[0]
	events := make([]StreamEvent, 0, 2)
	if cand.Content != nil {
		for _, part := range cand.Content.Parts {
			if part.Thought {
				continue
			}
			if part.Text != "" {
				events = append(events, StreamEvent{Type: "delta", Text: part.Text})
			}
			if part.FunctionCall != nil {
				if len(state.toolCalls) >= maxGeminiToolCalls {
					return nil, nil, fmt.Errorf("tool call count exceeds %d", maxGeminiToolCalls)
				}
				fc := part.FunctionCall
				if fc.Name == "" {
					return nil, nil, fmt.Errorf("Gemini functionCall missing name")
				}
				callID := fc.ID
				if callID == "" {
					for seq := len(state.toolCalls) + 1; ; seq++ {
						candidateID := fmt.Sprintf("gemini_call_%d", seq)
						if _, dup := state.toolCallIDs[candidateID]; !dup {
							callID = candidateID
							break
						}
					}
				} else if _, dup := state.toolCallIDs[callID]; dup {
					return nil, nil, fmt.Errorf("duplicate Gemini functionCall ID %q", callID)
				}

				idBytes := state.identifierBytes + len(callID) + len(fc.Name) + len(part.ThoughtSignature)
				if idBytes > maxGeminiToolCallAggregateIdentifierSize {
					return nil, nil, fmt.Errorf("tool call ID, name and signature bytes exceed %d", maxGeminiToolCallAggregateIdentifierSize)
				}

				args := map[string]any{}
				if len(fc.Args) > 0 && string(fc.Args) != "null" {
					if len(fc.Args) > maxGeminiToolCallArgumentBytes {
						return nil, nil, fmt.Errorf("Gemini functionCall arguments exceed %d bytes", maxGeminiToolCallArgumentBytes)
					}
					if len(fc.Args) > maxGeminiToolCallAggregateArgumentBytes-state.argumentBytes {
						return nil, nil, fmt.Errorf("aggregate Gemini functionCall arguments exceed %d bytes", maxGeminiToolCallAggregateArgumentBytes)
					}
					argDec := json.NewDecoder(bytes.NewReader(fc.Args))
					argDec.UseNumber()
					var decoded any
					if err := argDec.Decode(&decoded); err != nil {
						return nil, nil, fmt.Errorf("Gemini functionCall arguments malformed: %w", err)
					}
					obj, ok := decoded.(map[string]any)
					if !ok {
						return nil, nil, fmt.Errorf("Gemini functionCall arguments must be a JSON object")
					}
					args = obj
					state.argumentBytes += len(fc.Args)
				}

				name := fc.Name
				if original, ok := state.toolAliases[name]; ok {
					name = original
				}
				state.identifierBytes = idBytes
				state.toolCallIDs[callID] = struct{}{}
				state.toolCalls = append(state.toolCalls, ToolCall{
					ID:               callID,
					Name:             name,
					Arguments:        args,
					ThoughtSignature: part.ThoughtSignature,
				})
			}
		}
	}

	if cand.FinishReason != "" && cand.FinishReason != "FINISH_REASON_UNSPECIFIED" {
		if cand.FinishReason == "MALFORMED_FUNCTION_CALL" {
			return nil, nil, fmt.Errorf("Gemini reported MALFORMED_FUNCTION_CALL")
		}
		state.finishReason = mapGeminiFinishReason(cand.FinishReason)
		state.finished = true
	}
	return events, nil, nil
}

func mapGeminiFinishReason(reason string) string {
	switch reason {
	case "STOP":
		return "stop"
	case "MAX_TOKENS":
		return "length"
	case "SAFETY", "RECITATION", "BLOCKLIST", "PROHIBITED_CONTENT", "SPII", "IMAGE_SAFETY":
		return "content_filter"
	default:
		return strings.ToLower(reason)
	}
}

func parseGeminiHTTPError(status int, body io.Reader) (string, string) {
	fallbackCode := providerHTTPErrorCode(status)
	fallbackMsg := fmt.Sprintf("Gemini provider returned %d", status)
	data, err := io.ReadAll(io.LimitReader(body, int64(maxGeminiHTTPErrorBodyBytes)+1))
	if err != nil || len(data) == 0 || len(data) > maxGeminiHTTPErrorBodyBytes {
		return fallbackCode, fallbackMsg
	}

	var errBody *geminiErrorBody
	var single struct {
		Error *geminiErrorBody `json:"error"`
	}
	if err := json.Unmarshal(data, &single); err == nil && single.Error != nil {
		errBody = single.Error
	} else {
		var list []struct {
			Error *geminiErrorBody `json:"error"`
		}
		if err := json.Unmarshal(data, &list); err == nil && len(list) > 0 && list[0].Error != nil {
			errBody = list[0].Error
		}
	}
	if errBody == nil {
		return fallbackCode, fallbackMsg
	}
	code := classifyGeminiError(status, errBody.Status, errBody.Details)
	if code == "model_error" {
		code = fallbackCode
	}
	if strings.TrimSpace(errBody.Message) != "" {
		return code, fmt.Sprintf("Gemini provider returned %d (%s): %s", status, errBody.Status, errBody.Message)
	}
	return code, fallbackMsg
}

func classifyGeminiError(httpStatus int, statusName string, details []geminiErrorDetail) string {
	for _, detail := range details {
		if strings.EqualFold(detail.Reason, "BILLING_DISABLED") ||
			strings.EqualFold(detail.Reason, "QUOTA_EXCEEDED") {
			return "model_quota_exceeded"
		}
		if strings.Contains(detail.Type, "QuotaFailure") {
			// Google emits QuotaFailure for both transient per-minute/per-second
			// rate limits and exhausted daily/billing quotas. Keep transient
			// per-minute/per-second limits retryable as model_unavailable.
			if isGeminiTransientRateLimit(detail.Violations) {
				return "model_unavailable"
			}
			return "model_quota_exceeded"
		}
	}
	switch strings.ToUpper(strings.TrimSpace(statusName)) {
	case "UNAUTHENTICATED", "PERMISSION_DENIED":
		return "model_auth_failed"
	case "INVALID_ARGUMENT", "NOT_FOUND", "FAILED_PRECONDITION", "OUT_OF_RANGE":
		return "model_request_failed"
	case "RESOURCE_EXHAUSTED", "UNAVAILABLE", "INTERNAL", "DEADLINE_EXCEEDED", "ABORTED":
		return "model_unavailable"
	}
	if httpStatus >= 400 && httpStatus < 600 {
		return providerHTTPErrorCode(httpStatus)
	}
	return "model_error"
}

func isGeminiTransientRateLimit(violations []geminiQuotaViolation) bool {
	if len(violations) == 0 {
		return false
	}
	for _, v := range violations {
		id := strings.ToLower(v.QuotaID)
		if !strings.Contains(id, "perminute") &&
			!strings.Contains(id, "persecond") &&
			!strings.Contains(id, "requestspermin") &&
			!strings.Contains(id, "tokenspermin") {
			return false
		}
	}
	return true
}
