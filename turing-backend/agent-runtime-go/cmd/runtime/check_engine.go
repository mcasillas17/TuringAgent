package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/servicecmd"
)

// The probe's whole input. It is fixed text and no user data.
const (
	probeToolName   = "turing_engine_check"
	streamPrompt    = "Reply with the single word: ready"
	toolPrompt      = `Call the turing_engine_check tool with status "ok". Do not answer with text.`
	streamMaxTokens = 64
	toolMaxTokens   = 256
)

const (
	stepCount       = 4
	maxListingBytes = 4 << 20
	maxDetailRunes  = 200
	aliasNote       = "TURING_LOCAL_MODEL is not listed; treating it as an alias"
)

// What a step may take. The completions get far longer than the listings
// because a large model may still be loading when the first one arrives. They
// are variables so a test can shorten them.
var (
	listingTimeout    = 10 * time.Second
	completionTimeout = 300 * time.Second
)

// failure is a step's refusal: what was wrong, and what to change.
type failure struct{ reason, fix string }

func (f failure) Error() string { return f.reason + "; " + f.fix }

// engineProbe is the configured local engine, as the four steps see it.
type engineProbe struct {
	engine              string
	baseURL             string
	apiKey              string
	model               string
	contextWindowTokens int
	client              *http.Client
	provider            llm.Provider
}

// checkEngine proves the configured local engine is usable for Turing in four
// steps, stopping at the first that fails. Unlike check-config it reaches the
// network, but only the engine: it never dials the orchestrator.
func checkEngine(environ []string, progress io.Writer) ([]string, error) {
	env := servicecmd.EnvMap(environ)
	cfg, err := config.LoadFromEnv(func(key string) string { return env[key] })
	if err != nil {
		return nil, err
	}
	client := newEngineClient()
	defer client.CloseIdleConnections()
	provider, err := newLocalProvider(cfg, client)
	if err != nil {
		return nil, err
	}
	probe := &engineProbe{
		engine:              cfg.LocalEngine,
		baseURL:             strings.TrimRight(cfg.LocalEngineURL, "/"),
		apiKey:              cfg.LocalEngineAPIKey,
		model:               cfg.LocalModel,
		contextWindowTokens: cfg.LocalContextWindowTokens,
		client:              backendegress.NoRedirectClient(client),
		provider:            provider,
	}
	steps := []struct {
		name    string
		timeout time.Duration
		run     func(context.Context) (string, error)
	}{
		{"reachable", listingTimeout, probe.reachable},
		{"model present", listingTimeout, probe.modelPresent},
		{"streaming", completionTimeout, probe.streaming},
		{"tool calling", completionTimeout, probe.toolCalling},
	}
	for i, step := range steps {
		ctx, cancel := context.WithTimeout(context.Background(), step.timeout)
		note, err := step.run(ctx)
		cancel()
		if err != nil {
			return nil, fmt.Errorf("step %d/%d (%s) failed: %w", i+1, stepCount, step.name, err)
		}
		if note != "" {
			note = " (" + note + ")"
		}
		_, _ = fmt.Fprintf(progress, "%d/%d %s: ok%s\n", i+1, stepCount, step.name, note)
	}
	return cfg.DeprecatedKeys, nil
}

// newEngineClient reaches the engine directly: a proxy configured for the
// container's other traffic must not stand between the runtime and an engine
// on this machine. The worker's local provider uses it too (workerClients). It
// has no client-wide timeout, since a completion is bounded by its own
// context: a check step's, or a run's.
func newEngineClient() *http.Client {
	transport := &http.Transport{}
	if base, ok := http.DefaultTransport.(*http.Transport); ok {
		transport = base.Clone()
	}
	transport.Proxy = nil
	return &http.Client{Transport: transport}
}

// reachable asks the engine to answer at all.
func (p *engineProbe) reachable(ctx context.Context) (string, error) {
	path := "/models"
	if p.engine == llm.LocalEngineOllama {
		path = "/api/version"
	}
	_, err := p.get(ctx, path)
	return "", err
}

// modelPresent checks the engine lists TURING_LOCAL_MODEL.
func (p *engineProbe) modelPresent(ctx context.Context) (string, error) {
	path := "/models"
	if p.engine == llm.LocalEngineOllama {
		path = "/api/tags"
	}
	body, err := p.get(ctx, path)
	if err != nil {
		return "", err
	}
	models, err := listedModels(p.engine, body)
	if err != nil {
		return "", failure{
			reason: fmt.Sprintf("the engine's model list is not in the %q format", p.engine),
			fix:    "check that TURING_LOCAL_ENGINE matches the server at TURING_LOCAL_ENGINE_URL",
		}
	}
	names := make([]string, len(models))
	for i, model := range models {
		names[i] = model.name
	}
	listed, alias := modelListed(p.engine, p.model, names)
	if !listed && !alias {
		if p.engine == llm.LocalEngineOllama {
			return "", failure{
				reason: fmt.Sprintf("the model %q is not installed in Ollama", p.model),
				fix:    fmt.Sprintf("run ollama pull %s, or set TURING_LOCAL_MODEL to a model ollama list shows", p.model),
			}
		}
		return "", failure{
			reason: "the engine lists no models",
			fix:    "load a model in the server and run the check again, or check TURING_LOCAL_ENGINE_URL",
		}
	}
	var notes []string
	if alias {
		notes = append(notes, aliasNote)
	}
	if p.engine == llm.LocalEngineOpenAI || p.engine == llm.LocalEngineDS4 {
		if serverCtx := reportedContextLength(models, p.model, listed); serverCtx > 0 && p.contextWindowTokens > serverCtx {
			notes = append(notes, fmt.Sprintf(
				"server context_length is %d, below TURING_LOCAL_CONTEXT_WINDOW_TOKENS=%d; lower TURING_LOCAL_CONTEXT_WINDOW_TOKENS or start the server with a larger context",
				serverCtx, p.contextWindowTokens,
			))
		}
	}
	return strings.Join(notes, "; "), nil
}

// streaming asks for one short completion and needs text and a clean finish.
func (p *engineProbe) streaming(ctx context.Context) (string, error) {
	events, err := p.provider.StreamChat(ctx, llm.ChatRequest{
		Model:     p.model,
		Messages:  []llm.ChatMessage{{Role: "user", Content: streamPrompt}},
		MaxTokens: streamMaxTokens,
	})
	if err != nil {
		return "", p.unreachable(err, completionTimeout)
	}
	text := false
	for event := range events {
		switch event.Type {
		case "delta":
			text = text || strings.TrimSpace(event.Text) != ""
		case "error":
			return "", p.streamFailure(event, "see the engine's log for the cause, and check that TURING_LOCAL_MODEL is a model it can load")
		case "completed":
			if !text {
				return "", failure{
					reason: "the model streamed no text (only reasoning, or nothing)",
					fix:    "use a model or alias that answers directly, not one that only thinks within the token limit",
				}
			}
			return "", nil
		}
	}
	return "", p.streamEnded(ctx, completionTimeout)
}

// toolCalling offers one tool and needs the model to call it, which is what
// turns an engine that speaks the API into one usable for Turing.
func (p *engineProbe) toolCalling(ctx context.Context) (string, error) {
	events, err := p.provider.StreamChat(ctx, llm.ChatRequest{
		Model:     p.model,
		Messages:  []llm.ChatMessage{{Role: "user", Content: toolPrompt}},
		MaxTokens: toolMaxTokens,
		Tools: []llm.ToolDefinition{{
			Name:        probeToolName,
			Description: "Confirms that tool calling works.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"status": map[string]any{"type": "string", "enum": []string{"ok"}},
				},
				"required": []string{"status"},
			},
		}},
	})
	if err != nil {
		return "", p.unreachable(err, completionTimeout)
	}
	var calls []llm.ToolCall
	for event := range events {
		switch event.Type {
		case "tool_call":
			calls = append(calls, event.ToolCalls...)
		case "error":
			return "", p.streamFailure(event, "see the engine's log; the server may be refusing tool definitions or the model's call")
		case "completed":
			calls = append(calls, event.ToolCalls...)
			return "", p.toolCallFailure(calls)
		}
	}
	return "", p.streamEnded(ctx, completionTimeout)
}

// toolCallFailure judges the calls the model made: nil when any call names the
// probe's tool with parsed arguments, whatever else was called beside it.
func (p *engineProbe) toolCallFailure(calls []llm.ToolCall) error {
	other := ""
	unparsed := false
	for _, call := range calls {
		switch {
		case call.Name != probeToolName:
			if other == "" {
				other = call.Name
			}
		case call.Arguments != nil:
			return nil
		default:
			unparsed = true
		}
	}
	if unparsed {
		return failure{
			reason: "the tool call's arguments did not parse as a JSON object",
			fix:    "the server's tool-call parsing is not working; check its tool-calling option, or use another model",
		}
	}
	if len(calls) == 0 {
		return failure{
			reason: "the model or server does not do tool calling: it answered in text instead of calling the tool",
			fix:    "set TURING_LOCAL_MODEL to a model with tool support, and enable tool calling in the server if it has an option for it",
		}
	}
	return failure{
		reason: fmt.Sprintf("the model called %q instead of %s", p.serverText(other), probeToolName),
		fix:    "this model does not follow tool definitions reliably; set TURING_LOCAL_MODEL to another",
	}
}

// get is a listing request, which carries the API key when one is set.
func (p *engineProbe) get(ctx context.Context, path string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+path, nil)
	if err != nil {
		return nil, p.unreachable(err, listingTimeout)
	}
	if p.apiKey != "" {
		request.Header.Set("Authorization", "Bearer "+p.apiKey)
	}
	response, err := p.client.Do(request)
	if err != nil {
		return nil, p.unreachable(backendegress.RedactRedirectError(err), listingTimeout)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, p.refused(path, response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxListingBytes))
	if err != nil {
		return nil, p.unreachable(err, listingTimeout)
	}
	return body, nil
}

func (p *engineProbe) unreachable(err error, limit time.Duration) failure {
	if errors.Is(err, context.DeadlineExceeded) {
		return p.timedOut(limit)
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		err = urlErr.Err
	}
	return failure{
		reason: fmt.Sprintf("cannot reach the engine at %s: %s", p.baseURL, p.serverText(err.Error())),
		fix:    "start the engine, and check that TURING_LOCAL_ENGINE_URL is an address the runtime container can reach",
	}
}

func (p *engineProbe) timedOut(limit time.Duration) failure {
	return failure{
		reason: fmt.Sprintf("no complete answer from %s within %s", p.baseURL, limit),
		fix:    "the engine may be busy or still loading the model; run the check again once it is ready, or check TURING_LOCAL_ENGINE_URL",
	}
}

func (p *engineProbe) refused(path string, status int) failure {
	if status != http.StatusUnauthorized && status != http.StatusForbidden {
		return failure{
			reason: fmt.Sprintf("the engine answered %d to %s", status, path),
			fix:    "check that TURING_LOCAL_ENGINE matches the server, that TURING_LOCAL_ENGINE_URL is its address, and that it is healthy",
		}
	}
	switch {
	case p.engine != llm.LocalEngineOpenAI && p.engine != llm.LocalEngineDS4:
		return failure{
			reason: fmt.Sprintf("the engine answered %d, which Ollama itself does not", status),
			fix:    "check that TURING_LOCAL_ENGINE_URL points at Ollama, or set TURING_LOCAL_ENGINE=openai (or ds4) and TURING_LOCAL_ENGINE_API_KEY for a server that needs a key",
		}
	case p.apiKey == "":
		return failure{
			reason: fmt.Sprintf("the engine answered %d: it wants an API key", status),
			fix:    "set TURING_LOCAL_ENGINE_API_KEY to the key the server expects",
		}
	default:
		return failure{
			reason: fmt.Sprintf("the engine answered %d: it refused the API key", status),
			fix:    "correct TURING_LOCAL_ENGINE_API_KEY",
		}
	}
}

// streamFailure reports an error event, which the provider has classified:
// its code is the provider's own, its message the server's, so both go
// through serverText.
func (p *engineProbe) streamFailure(event llm.StreamEvent, fix string) failure {
	reason := "the engine's stream failed with " + p.serverText(event.Code)
	if message := p.serverText(event.Message); message != "" {
		reason += ": " + message
	}
	if event.Code == "model_auth_failed" {
		fix = "set TURING_LOCAL_ENGINE_API_KEY to the key the engine expects"
	}
	return failure{reason: reason, fix: fix}
}

// streamEnded explains a stream that closed with neither a completion nor an
// error: the step's deadline, or a server that hung up.
func (p *engineProbe) streamEnded(ctx context.Context, limit time.Duration) failure {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return p.timedOut(limit)
	}
	return failure{
		reason: "the stream ended before the engine finished its answer",
		fix:    "see the engine's log for the cause",
	}
}

type listedModel struct {
	name          string
	contextLength int
}

// listedModels is the model entries an engine's listing reports: /api/tags for
// Ollama, /models for an OpenAI-compatible server (including optional
// context_length metadata such as ds4-server reports).
func listedModels(engine string, body []byte) ([]listedModel, error) {
	if engine == llm.LocalEngineOllama {
		var listing struct {
			Models []struct {
				Name string `json:"name"`
			} `json:"models"`
		}
		if err := json.Unmarshal(body, &listing); err != nil {
			return nil, err
		}
		models := make([]listedModel, 0, len(listing.Models))
		for _, model := range listing.Models {
			models = append(models, listedModel{name: model.Name})
		}
		return models, nil
	}
	var listing struct {
		Data []struct {
			ID            string          `json:"id"`
			ContextLength json.RawMessage `json:"context_length"`
			TopProvider   json.RawMessage `json:"top_provider"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &listing); err != nil {
		return nil, err
	}
	models := make([]listedModel, 0, len(listing.Data))
	for _, model := range listing.Data {
		ctxLen := positiveJSONInt(model.ContextLength)
		if ctxLen == 0 {
			ctxLen = topProviderContextLength(model.TopProvider)
		}
		models = append(models, listedModel{name: model.ID, contextLength: ctxLen})
	}
	return models, nil
}

// topProviderContextLength extracts top_provider.context_length leniently so a
// server sending a non-object top_provider never breaks step 2's format check.
func topProviderContextLength(raw json.RawMessage) int {
	if len(raw) == 0 {
		return 0
	}
	var top struct {
		ContextLength json.RawMessage `json:"context_length"`
	}
	if err := json.Unmarshal(raw, &top); err != nil {
		return 0
	}
	return positiveJSONInt(top.ContextLength)
}

// positiveJSONInt parses an optional positive JSON integer leniently, returning
// 0 for absent, null, negative, fractional, or non-numeric values so quirky
// server metadata never breaks step 2's format validation.
func positiveJSONInt(raw json.RawMessage) int {
	if len(raw) == 0 {
		return 0
	}
	var value int
	if err := json.Unmarshal(raw, &value); err != nil || value <= 0 {
		return 0
	}
	return value
}

// reportedContextLength returns the server's reported context_length for target:
// the matching model's value when listed, or the largest reported value when
// target is an unlisted alias and every listed entry reports a positive
// context_length. Using the maximum avoids guessing on heterogeneous servers
// while still warning when every listed model is smaller than the configured
// window (and matches the shared ctx_size ds4-server reports on every alias).
func reportedContextLength(models []listedModel, target string, listed bool) int {
	if listed {
		for _, model := range models {
			if model.name == target {
				return model.contextLength
			}
		}
		return 0
	}
	maximum := 0
	for _, model := range models {
		if model.contextLength <= 0 {
			return 0
		}
		if model.contextLength > maximum {
			maximum = model.contextLength
		}
	}
	return maximum
}

// modelListed says whether the engine lists model. Ollama also lists an
// untagged name by its :latest tag. An OpenAI-compatible server's names are
// its own aliases, so a model it does not list still counts as an alias while
// it lists anything at all; an empty list is neither.
func modelListed(engine, model string, names []string) (listed bool, alias bool) {
	if slices.Contains(names, model) {
		return true, false
	}
	if engine == llm.LocalEngineOllama {
		untagged := !strings.Contains(model[strings.LastIndex(model, "/")+1:], ":")
		return untagged && slices.Contains(names, model+":latest"), false
	}
	return false, len(names) > 0
}

// serverText makes text that came from the engine safe to print. An engine
// can echo the request back, so the configured API key is redacted first,
// before oneLine can fold its spaces or cut it short and leave part of it.
func (p *engineProbe) serverText(text string) string {
	if p.apiKey != "" {
		text = strings.ReplaceAll(text, p.apiKey, "[redacted]")
	}
	return oneLine(text, maxDetailRunes)
}

// oneLine makes text a server sent safe to print in one line: control
// characters become spaces, runs of space collapse, and a long text is cut.
func oneLine(text string, limit int) string {
	text = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, text)), " ")
	if runes := []rune(text); len(runes) > limit {
		return string(runes[:limit]) + "…"
	}
	return text
}
