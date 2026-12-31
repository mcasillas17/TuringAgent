package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
)

type budgetTestProvider struct {
	window        int
	output        int
	estimateCalls int
}

func (p *budgetTestProvider) ID() string { return "budget-test" }

func (p *budgetTestProvider) ContextWindowTokens() int { return p.window }

func (p *budgetTestProvider) MaxOutputTokens() int { return p.output }

func (p *budgetTestProvider) EstimateRequestTokens(req llm.ChatRequest) (int, error) {
	p.estimateCalls++
	body, err := json.Marshal(req)
	return len(body), err
}

func (p *budgetTestProvider) StreamChat(context.Context, llm.ChatRequest) (<-chan llm.StreamEvent, error) {
	panic("StreamChat must not be called by the context builder")
}

func TestBuildBudgetedContextKeepsMandatoryMessagesAndStableOrder(t *testing.T) {
	provider := &budgetTestProvider{window: 64 * 1024}
	skills := []llm.ChatMessage{
		{Role: "system", Content: "skill index guidance"},
		{Role: "user", Content: "attached skill metadata"},
	}
	recall := llm.ChatMessage{Role: "system", Content: "recalled fact"}
	input := contextInput{
		skills: skills,
		history: []llm.ChatMessage{
			{Role: "user", Content: "old question"},
			{Role: "assistant", Content: "old answer"},
		},
		recall: &recall,
		live:   []llm.ChatMessage{{Role: "user", Content: "current question"}},
	}

	got, err := buildBudgetedContext(provider, "model", input, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []llm.ChatMessage{
		recall,
		skills[0],
		skills[1],
		{Role: "user", Content: "old question"},
		{Role: "assistant", Content: "old answer"},
		{Role: "user", Content: "current question"},
	}
	if !reflect.DeepEqual(got.Request.Messages, want) {
		t.Fatalf("messages = %#v, want %#v", got.Request.Messages, want)
	}
	if got.Estimate > provider.window {
		t.Fatalf("estimate = %d, context window = %d", got.Estimate, provider.window)
	}
	if got.Request.MaxTokens != provider.output {
		t.Fatalf("MaxTokens = %d, want output reservation %d", got.Request.MaxTokens, provider.output)
	}
	if !got.RecallUsed || got.Omissions != (contextOmissions{}) {
		t.Fatalf("budget result = %#v, want recall with no omissions", got)
	}
}

func TestBuildBudgetedContextDefaultOllamaKeepsRecallAndRecentHistoryWithRepresentativeTools(t *testing.T) {
	provider := llm.NewOllama("http://ollama.test", nil)
	recall := llm.ChatMessage{Role: "system", Content: strings.Repeat("recalled material ", 120)}
	history := []llm.ChatMessage{
		{Role: "user", Content: strings.Repeat("older question ", 180)},
		{Role: "assistant", Content: strings.Repeat("older answer ", 180)},
		{Role: "user", Content: strings.Repeat("recent question ", 80)},
		{Role: "assistant", Content: strings.Repeat("recent answer ", 80)},
	}
	tools := make([]llm.ToolDefinition, 8)
	for index := range tools {
		tools[index] = llm.ToolDefinition{
			Name:        fmt.Sprintf("tool_%d", index),
			Description: strings.Repeat("representative tool description ", 8),
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": strings.Repeat("representative schema text ", 8),
					},
				},
			},
		}
	}

	got, err := buildBudgetedContext(provider, "qwen2.5:7b", contextInput{
		recall:  &recall,
		history: history,
		live:    []llm.ChatMessage{{Role: "user", Content: "current question"}},
	}, tools)
	if err != nil {
		t.Fatal(err)
	}
	if !got.RecallUsed || !containsMessageContent(got.Request.Messages, "recalled material") {
		t.Fatalf("default Ollama request omitted recall: %#v", got)
	}
	if !containsMessageContent(got.Request.Messages, "recent question") {
		t.Fatalf("default Ollama request omitted recent history: %#v", got.Request.Messages)
	}
	if got.Estimate+provider.MaxOutputTokens() > provider.ContextWindowTokens() {
		t.Fatalf(
			"prompt upper bound %d + output reserve %d exceeds context %d",
			got.Estimate,
			provider.MaxOutputTokens(),
			provider.ContextWindowTokens(),
		)
	}
}

func TestBuildBudgetedContextReservesOutputTokens(t *testing.T) {
	live := []llm.ChatMessage{{Role: "user", Content: "current"}}
	provider := &budgetTestProvider{window: 4096, output: 512}
	estimate := estimateRequest(t, provider, "model", live, nil)
	provider.window = estimate + provider.output - 16

	_, err := buildBudgetedContext(provider, "model", contextInput{live: live}, nil)
	if !errors.Is(err, errContextBudgetExceeded) {
		t.Fatalf("error = %v, want output reservation to make mandatory context overflow", err)
	}
}

func TestBuildBudgetedContextOmitsOldestCompleteHistoryFirst(t *testing.T) {
	provider := &budgetTestProvider{}
	recall := llm.ChatMessage{Role: "system", Content: "recalled"}
	skills := []llm.ChatMessage{{Role: "system", Content: "skill"}}
	newest := []llm.ChatMessage{
		{Role: "user", Content: "new question"},
		{Role: "assistant", Content: "new answer"},
	}
	live := []llm.ChatMessage{{Role: "user", Content: "current"}}
	provider.window = estimateRequest(t, provider, "model", appendMessages(
		[]llm.ChatMessage{recall, skills[0]},
		newest,
		live,
	), nil)

	got, err := buildBudgetedContext(provider, "model", contextInput{
		skills: skills,
		recall: &recall,
		history: []llm.ChatMessage{
			{Role: "user", Content: strings.Repeat("old question", 20)},
			{Role: "assistant", Content: strings.Repeat("old answer", 20)},
			newest[0],
			newest[1],
		},
		live: live,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if containsMessageContent(got.Request.Messages, "old question") ||
		containsMessageContent(got.Request.Messages, "old answer") {
		t.Fatalf("old history survived: %#v", got.Request.Messages)
	}
	if !containsMessageContent(got.Request.Messages, "new question") ||
		!containsMessageContent(got.Request.Messages, "new answer") {
		t.Fatalf("newest complete turn was not preserved: %#v", got.Request.Messages)
	}
	if got.Omissions.HistoryMessages != 2 {
		t.Fatalf("HistoryMessages = %d, want 2", got.Omissions.HistoryMessages)
	}
}

func TestBuildBudgetedContextKeepsAContiguousHistorySuffix(t *testing.T) {
	provider := &budgetTestProvider{}
	live := []llm.ChatMessage{{Role: "user", Content: "current"}}
	newest := []llm.ChatMessage{
		{Role: "user", Content: "newest question"},
		{Role: "assistant", Content: "newest answer"},
	}
	provider.window = estimateRequest(t, provider, "model", appendMessages(newest, live), nil)

	got, err := buildBudgetedContext(provider, "model", contextInput{
		history: []llm.ChatMessage{
			{Role: "user", Content: "tiny oldest question"},
			{Role: "assistant", Content: "tiny oldest answer"},
			{Role: "user", Content: strings.Repeat("large middle question ", 40)},
			{Role: "assistant", Content: strings.Repeat("large middle answer ", 40)},
			newest[0],
			newest[1],
		},
		live: live,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if containsMessageContent(got.Request.Messages, "tiny oldest") ||
		containsMessageContent(got.Request.Messages, "large middle") {
		t.Fatalf("history is not a contiguous newest suffix: %#v", got.Request.Messages)
	}
	if got.Omissions.HistoryMessages != 4 {
		t.Fatalf("HistoryMessages = %d, want oldest and middle turns omitted (4)", got.Omissions.HistoryMessages)
	}
}

func TestBuildBudgetedContextNeverPartiallyIncludesRecall(t *testing.T) {
	provider := &budgetTestProvider{}
	recall := llm.ChatMessage{Role: "system", Content: strings.Repeat("recalled fact ", 30)}
	live := []llm.ChatMessage{{Role: "user", Content: "current"}}
	provider.window = estimateRequest(t, provider, "model", live, nil)

	got, err := buildBudgetedContext(provider, "model", contextInput{
		recall: &recall,
		live:   live,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if containsMessageContent(got.Request.Messages, "recalled fact") {
		t.Fatalf("partial recall reached the request: %#v", got.Request.Messages)
	}
	if got.RecallUsed || !got.Omissions.RecallOmitted {
		t.Fatalf("budget result = %#v, want wholly omitted recall", got)
	}
}

func TestBuildBudgetedContextOmitsWholeToolDefinitionsInStableOrder(t *testing.T) {
	provider := &budgetTestProvider{}
	live := []llm.ChatMessage{{Role: "user", Content: "use a tool"}}
	tools := []llm.ToolDefinition{
		{
			Name:        "first",
			Description: "first tool",
			Parameters:  map[string]any{"type": "object"},
		},
		{
			Name:        "second",
			Description: strings.Repeat("large schema ", 30),
			Parameters:  map[string]any{"type": "object"},
		},
	}
	provider.window = estimateRequest(t, provider, "model", live, tools[:1])

	got, err := buildBudgetedContext(provider, "model", contextInput{live: live}, tools)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Request.Tools, tools[:1]) {
		t.Fatalf("tools = %#v, want first whole definition only", got.Request.Tools)
	}
	if got.Omissions.ToolDefinitions != 1 {
		t.Fatalf("ToolDefinitions = %d, want 1", got.Omissions.ToolDefinitions)
	}
}

func TestBuildBudgetedContextBoundsToolAdmissionEstimatesLogarithmically(t *testing.T) {
	provider := &budgetTestProvider{window: 512}
	tools := make([]llm.ToolDefinition, 10_000)
	for index := range tools {
		tools[index] = llm.ToolDefinition{
			Name:       fmt.Sprintf("tool_%d", index),
			Parameters: map[string]any{"type": "object"},
		}
	}
	provider.estimateCalls = 0

	_, err := buildBudgetedContext(
		provider,
		"model",
		contextInput{live: []llm.ChatMessage{{Role: "user", Content: "current"}}},
		tools,
	)
	if err != nil {
		t.Fatal(err)
	}
	if provider.estimateCalls > 32 {
		t.Fatalf("request estimates = %d, want logarithmic bounded tool admission", provider.estimateCalls)
	}
}

func TestBuildBudgetedContextKeepsLiveToolCallAndResultTogether(t *testing.T) {
	provider := &budgetTestProvider{window: 64 * 1024}
	live := []llm.ChatMessage{
		{Role: "user", Content: "inspect"},
		{
			Role: "assistant",
			ToolCalls: []llm.ToolCall{{
				ID: "call_1", Name: "files.read", Arguments: map[string]any{"path": "notes.txt"},
			}},
		},
		{Role: "tool", ToolCallID: "call_1", Name: "files.read", Content: `{"content":"value"}`},
	}
	tools := []llm.ToolDefinition{{
		Name:       "files.read",
		Parameters: map[string]any{"type": "object"},
	}}

	got, err := buildBudgetedContext(provider, "model", contextInput{
		live:                      live,
		excludedOptionalToolNames: map[string]struct{}{"files.read": {}},
	}, tools)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Request.Messages, live) {
		t.Fatalf("live protocol changed: %#v", got.Request.Messages)
	}
	if !reflect.DeepEqual(got.Request.Tools, tools) {
		t.Fatalf("referenced tool definition changed: %#v", got.Request.Tools)
	}
}

func TestBuildBudgetedContextFailsWhenLiveProtocolCannotFit(t *testing.T) {
	provider := &budgetTestProvider{window: 1}
	live := []llm.ChatMessage{
		{Role: "user", Content: "inspect"},
		{Role: "assistant", ToolCalls: []llm.ToolCall{{ID: "call_1", Name: "files.read"}}},
		{Role: "tool", ToolCallID: "call_1", Name: "files.read", Content: strings.Repeat("result", 100)},
	}

	_, err := buildBudgetedContext(provider, "model", contextInput{live: live}, nil)
	if !errors.Is(err, errContextBudgetExceeded) {
		t.Fatalf("error = %v, want errContextBudgetExceeded", err)
	}
}

func TestBuildBudgetedContextCompactsOnlyTheLargestUsefulToolResults(t *testing.T) {
	provider := &budgetTestProvider{output: 100}
	smallContent := `{"ok":true}`
	largeContent := strings.Repeat("large result ", 200)
	live := []llm.ChatMessage{
		{Role: "user", Content: strings.Repeat("current context ", 20)},
		{Role: "assistant", ToolCalls: []llm.ToolCall{
			{ID: "call_small", Name: "small"},
			{ID: "call_large", Name: "large"},
		}},
		{Role: "tool", ToolCallID: "call_small", Name: "small", Content: smallContent},
		{Role: "tool", ToolCallID: "call_large", Name: "large", Content: largeContent},
	}
	minimalLive := cloneChatMessages(live)
	minimalLive[3].Content = compactedToolResultForBytes(len(largeContent))
	provider.window = estimateRequest(t, provider, "model", minimalLive, nil) + provider.output

	got, err := buildBudgetedContext(provider, "model", contextInput{live: live}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Omissions.ToolResults != 1 {
		t.Fatalf("ToolResults = %d, want only the large result omitted", got.Omissions.ToolResults)
	}
	if got.Request.Messages[2].Content != smallContent {
		t.Fatalf("small result changed from %q to %q", smallContent, got.Request.Messages[2].Content)
	}
	if !strings.Contains(got.Request.Messages[3].Content, `"omitted":true`) {
		t.Fatalf("large result was not compacted: %q", got.Request.Messages[3].Content)
	}
	for index := 2; index <= 3; index++ {
		if got.Request.Messages[index].Role != live[index].Role ||
			got.Request.Messages[index].Name != live[index].Name ||
			got.Request.Messages[index].ToolCallID != live[index].ToolCallID {
			t.Fatalf("tool protocol message %d changed: got=%#v want=%#v", index, got.Request.Messages[index], live[index])
		}
	}
}

func TestBuildBudgetedContextCompactsLegitimateMarkerShapedToolOutput(t *testing.T) {
	provider := &budgetTestProvider{output: 100}
	content := strings.Repeat("source before ", 40) +
		`"contextBudget":{"omitted":true` +
		strings.Repeat(" source after", 40)
	live := []llm.ChatMessage{
		{Role: "user", Content: "read the file"},
		{Role: "assistant", ToolCalls: []llm.ToolCall{{ID: "call_1", Name: "files.read"}}},
		{Role: "tool", ToolCallID: "call_1", Name: "files.read", Content: content},
	}
	minimalLive := cloneChatMessages(live)
	minimalLive[2].Content = compactedToolResultForBytes(len(content))
	provider.window = estimateRequest(t, provider, "model", minimalLive, nil) + provider.output

	got, err := buildBudgetedContext(provider, "model", contextInput{live: live}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Omissions.ToolResults != 1 ||
		!strings.HasPrefix(got.Request.Messages[2].Content, `{"contextBudget":{"omitted":true`) {
		t.Fatalf("marker-shaped legitimate result was not compacted: %#v", got)
	}
}

func TestBuildBudgetedContextUsesWireSizeForEscapedToolResultCompaction(t *testing.T) {
	provider := &budgetTestProvider{output: 100}
	result := make(map[string]string, 12)
	for index := range 12 {
		result[fmt.Sprintf("k%d", index)] = "v"
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	if len(encoded) >= len(compactedToolResultForBytes(maxToolResultBytes)) {
		t.Fatalf("fixture raw bytes = %d, want below maximum marker bytes", len(encoded))
	}
	live := []llm.ChatMessage{
		{Role: "user", Content: "create the file"},
		{Role: "assistant", ToolCalls: []llm.ToolCall{{ID: "call_1", Name: "files.create"}}},
		{Role: "tool", ToolCallID: "call_1", Name: "files.create", Content: string(encoded)},
	}
	minimalLive := cloneChatMessages(live)
	minimalLive[2].Content = compactedToolResultForBytes(maxToolResultBytes)
	provider.window = estimateRequest(t, provider, "model", minimalLive, nil) + provider.output

	got, err := buildBudgetedContext(provider, "model", contextInput{live: live}, nil)
	if err != nil {
		t.Fatalf("escaped result did not fit after exact-wire compaction: %v", err)
	}
	if got.Omissions.ToolResults != 1 {
		t.Fatalf("ToolResults = %d, want escaped result compacted", got.Omissions.ToolResults)
	}
}

func TestBuildBudgetedContextBoundsHistoryAdmissionEstimatesLogarithmically(t *testing.T) {
	provider := &budgetTestProvider{
		window: llm.MaxContextWindowTokens,
		output: 100,
	}
	history := make([]llm.ChatMessage, 0, 1024)
	for index := range 512 {
		history = append(history,
			llm.ChatMessage{Role: "user", Content: fmt.Sprintf("question %d", index)},
			llm.ChatMessage{Role: "assistant", Content: fmt.Sprintf("answer %d", index)},
		)
	}
	provider.estimateCalls = 0

	got, err := buildBudgetedContext(provider, "model", contextInput{
		history: history,
		live:    []llm.ChatMessage{{Role: "user", Content: "current"}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Omissions.HistoryMessages != 0 {
		t.Fatalf("HistoryMessages = %d, want all history admitted", got.Omissions.HistoryMessages)
	}
	if provider.estimateCalls > 24 {
		t.Fatalf("request estimates = %d, want logarithmic history admission", provider.estimateCalls)
	}
}

func TestBuildBudgetedContextSkipsCompactionEstimatesWhenLiveProtocolFits(t *testing.T) {
	provider := &budgetTestProvider{
		window: llm.MaxContextWindowTokens,
		output: 100,
	}
	live := []llm.ChatMessage{{Role: "user", Content: "current"}}
	for index := range 128 {
		id := fmt.Sprintf("call_%d", index)
		live = append(live,
			llm.ChatMessage{Role: "assistant", ToolCalls: []llm.ToolCall{{
				ID: id, Name: "tool",
			}}},
			llm.ChatMessage{
				Role:       "tool",
				Name:       "tool",
				ToolCallID: id,
				Content:    strings.Repeat("result", 32),
			},
		)
	}
	provider.estimateCalls = 0

	got, err := buildBudgetedContext(provider, "model", contextInput{live: live}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Omissions.ToolResults != 0 {
		t.Fatalf("ToolResults = %d, want none omitted from fitting request", got.Omissions.ToolResults)
	}
	if provider.estimateCalls > 5 {
		t.Fatalf("request estimates = %d, want constant fitting-path estimates", provider.estimateCalls)
	}
}

func TestBuildBudgetedContextRequiresDefinitionsReferencedByLiveProtocol(t *testing.T) {
	provider := &budgetTestProvider{}
	live := []llm.ChatMessage{
		{Role: "user", Content: "inspect"},
		{Role: "assistant", ToolCalls: []llm.ToolCall{{ID: "call_1", Name: "files.read"}}},
		{Role: "tool", ToolCallID: "call_1", Name: "files.read", Content: "result"},
	}
	tools := []llm.ToolDefinition{{
		Name:        "files.read",
		Description: strings.Repeat("required schema ", 20),
		Parameters:  map[string]any{"type": "object"},
	}}
	provider.window = estimateRequest(t, provider, "model", live, nil)

	_, err := buildBudgetedContext(provider, "model", contextInput{live: live}, tools)
	if !errors.Is(err, errContextBudgetExceeded) {
		t.Fatalf("error = %v, want required schema to fail instead of being omitted", err)
	}
}

func TestBuildBudgetedContextIsDeterministic(t *testing.T) {
	provider := &budgetTestProvider{window: 512}
	recall := llm.ChatMessage{Role: "system", Content: strings.Repeat("recall ", 20)}
	input := contextInput{
		recall: &recall,
		history: []llm.ChatMessage{
			{Role: "user", Content: strings.Repeat("old ", 20)},
			{Role: "assistant", Content: strings.Repeat("answer ", 20)},
		},
		live: []llm.ChatMessage{{Role: "user", Content: "current"}},
	}
	tools := []llm.ToolDefinition{
		{Name: "first", Parameters: map[string]any{"type": "object"}},
		{Name: "second", Parameters: map[string]any{"type": "object"}},
	}

	first, firstErr := buildBudgetedContext(provider, "model", input, tools)
	second, secondErr := buildBudgetedContext(provider, "model", input, tools)
	if !reflect.DeepEqual(firstErr, secondErr) || !reflect.DeepEqual(first, second) {
		t.Fatalf("identical inputs differed:\nfirst=%#v / %v\nsecond=%#v / %v", first, firstErr, second, secondErr)
	}
}

func TestContextOmissionsNoticeNamesEveryOmittedCategory(t *testing.T) {
	got := (contextOmissions{
		HistoryMessages: 4,
		RecallOmitted:   true,
		ToolDefinitions: 2,
	}).Notice()
	want := "Context window limit: omitted 4 older conversation messages, recalled material, and 2 tool definitions from this model request."
	if got != want {
		t.Fatalf("notice = %q, want %q", got, want)
	}
}

func TestContextOmissionsNoticeHandlesSingularAndEmpty(t *testing.T) {
	if got := (contextOmissions{}).Notice(); got != "" {
		t.Fatalf("empty omissions notice = %q, want empty", got)
	}
	got := (contextOmissions{HistoryMessages: 1, ToolDefinitions: 1}).Notice()
	want := "Context window limit: omitted 1 older conversation message and 1 tool definition from this model request."
	if got != want {
		t.Fatalf("notice = %q, want %q", got, want)
	}
}

func estimateRequest(t *testing.T, provider llm.Provider, model string, messages []llm.ChatMessage, tools []llm.ToolDefinition) int {
	t.Helper()
	estimate, err := llm.EstimateRequestTokens(provider, llm.ChatRequest{
		Model:     model,
		Messages:  messages,
		MaxTokens: provider.MaxOutputTokens(),
		Tools:     tools,
	})
	if err != nil {
		t.Fatal(err)
	}
	return estimate
}

func appendMessages(groups ...[]llm.ChatMessage) []llm.ChatMessage {
	var messages []llm.ChatMessage
	for _, group := range groups {
		messages = append(messages, group...)
	}
	return messages
}

func containsMessageContent(messages []llm.ChatMessage, content string) bool {
	for _, message := range messages {
		if strings.Contains(message.Content, content) {
			return true
		}
	}
	return false
}

func TestBuildBudgetedContextCalibratedEstimationAvoidsPrematureOmissions(t *testing.T) {
	// A 12,000-byte English conversation + tool schemas inside an 8,192-token
	// window (with 1,024 reserved for output -> 7,168 input budget). Under the
	// old 1-byte = 1-token rule this overflowed and omitted history/tools; with
	// calibrated estimation it fits cleanly with zero omissions across every
	// remote provider.
	history := []llm.ChatMessage{
		{Role: "user", Content: strings.Repeat("Summarize the backend architecture decisions and trade-offs. ", 70)},
		{Role: "assistant", Content: strings.Repeat("The orchestrator owns durable state, approvals, and egress disclosure. ", 70)},
	}
	tools := []llm.ToolDefinition{
		{
			Name:        "files.read_file",
			Description: "Read a text file inside the sandbox directory.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{"type": "string", "description": "Relative sandbox file path."},
				},
			},
		},
	}
	live := []llm.ChatMessage{{Role: "user", Content: "What remains before launch?"}}

	providers := []struct {
		name  string
		model string
		build func() (llm.Provider, error)
	}{
		{
			name:  "OpenAICompatible",
			model: "gpt-6",
			build: func() (llm.Provider, error) {
				return llm.NewOpenAICompatibleWithLimits("https://api.openai.com/v1", "k", nil, 8192, 1024)
			},
		},
		{
			name:  "OpenAIResponses",
			model: "gpt-6",
			build: func() (llm.Provider, error) {
				return llm.NewOpenAIResponsesWithLimits("https://api.openai.com/v1", "k", nil, 8192, 1024)
			},
		},
		{
			name:  "Anthropic",
			model: "claude-sonnet-4-5",
			build: func() (llm.Provider, error) {
				return llm.NewAnthropicWithLimits("https://api.anthropic.com/v1", "k", nil, 8192, 1024)
			},
		},
		{
			name:  "Gemini",
			model: "gemini-2.5-pro",
			build: func() (llm.Provider, error) {
				return llm.NewGeminiWithLimits("https://generativelanguage.googleapis.com/v1beta", "k", nil, 8192, 1024)
			},
		},
	}

	for _, tc := range providers {
		t.Run(tc.name, func(t *testing.T) {
			provider, err := tc.build()
			if err != nil {
				t.Fatal(err)
			}
			got, err := buildBudgetedContext(provider, tc.model, contextInput{
				history: history,
				live:    live,
			}, tools)
			if err != nil {
				t.Fatalf("buildBudgetedContext failed: %v", err)
			}
			if got.Omissions != (contextOmissions{}) {
				t.Fatalf("unexpected omissions with calibrated estimator: %+v (estimate=%d)", got.Omissions, got.Estimate)
			}
			if got.Estimate >= 6000 || got.Estimate <= 2000 {
				t.Fatalf("estimate = %d, want calibrated estimate well inside (2000, 6000)", got.Estimate)
			}
		})
	}
}
