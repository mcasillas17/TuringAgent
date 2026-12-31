package agent

import (
	"context"
	"errors"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
)

func TestCompleteHistoryUnitsNeverSplitsToolCallResultProtocolGroups(t *testing.T) {
	history := []llm.ChatMessage{
		{MessageID: "m1", Sequence: 1, Role: "user", Content: "check time"},
		{
			MessageID: "m2", Sequence: 2, Role: "assistant", Content: "",
			ToolCalls: []llm.ToolCall{{ID: "call-1", Name: "system.time"}, {ID: "call-2", Name: "system.env"}},
		},
		{MessageID: "m3", Sequence: 3, Role: "tool", ToolCallID: "call-1", Name: "system.time", Content: "12:00"},
		{MessageID: "m4", Sequence: 4, Role: "tool", ToolCallID: "call-2", Name: "system.env", Content: "ok"},
		{
			MessageID: "m5", Sequence: 5, Role: "assistant", Content: "",
			ToolCalls: []llm.ToolCall{{ID: "call-3", Name: "files.read"}},
		},
		{MessageID: "m6", Sequence: 6, Role: "tool", ToolCallID: "call-3", Name: "files.read", Content: "data"},
		{MessageID: "m7", Sequence: 7, Role: "assistant", Content: "All done."},
		{MessageID: "m8", Sequence: 8, Role: "user", Content: "thanks"},
		{MessageID: "m9", Sequence: 9, Role: "assistant", Content: "welcome"},
	}

	units := completeHistoryUnits(history)
	if len(units) != 2 {
		t.Fatalf("len(units) = %d, want 2 (entire multi-round tool protocol group stays atomic)", len(units))
	}
	if len(units[0]) != 7 {
		t.Fatalf("len(units[0]) = %d, want 7 (m1..m7)", len(units[0]))
	}
	if len(units[1]) != 2 {
		t.Fatalf("len(units[1]) = %d, want 2 (m8..m9)", len(units[1]))
	}
}

type summaryFakeMessages struct {
	messages []llm.ChatMessage
	stored   *turingv1.SessionSummary
	savedReq *turingv1.SaveSessionSummaryRequest
	saveErr  error
}

func (f *summaryFakeMessages) FetchMessages(_ context.Context, _ string, _ string) ([]llm.ChatMessage, error) {
	return append([]llm.ChatMessage(nil), f.messages...), nil
}

func (f *summaryFakeMessages) FetchLatestSessionSummary(_ context.Context, _ string, _ string) (*turingv1.SessionSummary, error) {
	return f.stored, nil
}

func (f *summaryFakeMessages) SaveSessionSummary(_ context.Context, req *turingv1.SaveSessionSummaryRequest) (*turingv1.SessionSummary, error) {
	if f.saveErr != nil {
		return nil, f.saveErr
	}
	f.savedReq = req
	f.stored = &turingv1.SessionSummary{
		SummaryId:        "sum-1",
		SessionId:        req.GetSessionId(),
		UpToSequence:     req.GetUpToSequence(),
		UpToMessageId:    req.GetUpToMessageId(),
		SummaryText:      req.GetSummaryText(),
		SourceMessageIds: append([]string(nil), req.GetSourceMessageIds()...),
		EstimatedTokens:  req.GetEstimatedTokens(),
	}
	return f.stored, nil
}

type summaryScriptedProvider struct {
	window   int
	output   int
	requests []llm.ChatRequest
	handler  func(callIndex int, req llm.ChatRequest) ([]llm.StreamEvent, error)
}

func (p *summaryScriptedProvider) ID() string               { return "ollama" }
func (p *summaryScriptedProvider) ContextWindowTokens() int { return p.window }
func (p *summaryScriptedProvider) MaxOutputTokens() int     { return p.output }
func (p *summaryScriptedProvider) EstimateRequestTokens(req llm.ChatRequest) (int, error) {
	total := 16
	for _, m := range req.Messages {
		total += len(m.Content)/2 + 8
	}
	return total, nil
}
func (p *summaryScriptedProvider) StreamChat(_ context.Context, req llm.ChatRequest) (<-chan llm.StreamEvent, error) {
	idx := len(p.requests)
	p.requests = append(p.requests, req)
	events, err := p.handler(idx, req)
	if err != nil {
		return nil, err
	}
	ch := make(chan llm.StreamEvent, len(events))
	for _, ev := range events {
		ch <- ev
	}
	close(ch)
	return ch, nil
}

func TestMEM014TokenAwareCompactionPersistsSourceLinkedSummaryAndFallsBackSafely(t *testing.T) {
	// Multiple realistic turns that exceed a tight 900-token PROV-002 frozen
	// window when combined, while the omitted oldest turn fits in full inside
	// the summarization budget (never truncating unseen messages).
	longHistory := []llm.ChatMessage{
		{MessageID: "m1", Sequence: 1, Role: "user", Content: strings.Repeat("alpha project requirement ", 18)},
		{MessageID: "m2", Sequence: 2, Role: "assistant", Content: strings.Repeat("acknowledged requirement ", 18)},
		{MessageID: "m3", Sequence: 3, Role: "user", Content: strings.Repeat("beta milestone checklist ", 12)},
		{MessageID: "m4", Sequence: 4, Role: "assistant", Content: strings.Repeat("confirmed milestone plan ", 12)},
	}

	t.Run("compacts omitted turns and persists source-linked summary", func(t *testing.T) {
		msgClient := &summaryFakeMessages{messages: longHistory}
		provider := &summaryScriptedProvider{
			window: 900,
			output: 200,
			handler: func(callIndex int, req llm.ChatRequest) ([]llm.StreamEvent, error) {
				if callIndex == 0 {
					// Compaction call: produce compact factual summary.
					return []llm.StreamEvent{
						{Type: "delta", Text: "User shared alpha project requirements."},
						{Type: "completed", FinishReason: "stop"},
					}, nil
				}
				return []llm.StreamEvent{
					{Type: "delta", Text: "Final grounded answer."},
					{Type: "completed", FinishReason: "stop"},
				}, nil
			},
		}
		assistant := NewGeneralAssistant(map[turingv1.ModelProvider]llm.Provider{
			turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA: provider,
		}, msgClient, nil)

		var completed *turingv1.RuntimeRunCompleted
		var compactedNotice bool
		err := assistant.Execute(context.Background(), &turingv1.AgentJob{
			RunId:               "run-1",
			SessionId:           "sess-1",
			UserMessageId:       "m5",
			AssistantMessageId:  "m6",
			AssignmentAttemptId: "att-1",
			ModelProvider:       turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:               "qwen2.5:7b",
			UserText:            "what did we agree on?",
			FrozenCapabilities: &turingv1.ProviderCapabilityRecord{
				Version:             1,
				ContextWindowTokens: 900,
				MaxOutputTokens:     200,
				SupportsTools:       true,
			},
		}, func(update *turingv1.RuntimeUpdate) error {
			if c := update.GetRunCompleted(); c != nil {
				completed = c
			}
			if ev := update.GetEvent(); ev != nil && ev.GetType() == turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_STEP {
				if ev.GetPayload().AsMap()["reason"] == "context_compacted" {
					compactedNotice = true
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if completed == nil || completed.GetContent() != "Final grounded answer." {
			t.Fatalf("unexpected completion: %+v", completed)
		}
		if !compactedNotice {
			t.Fatal("expected context_compacted run step notice")
		}
		if msgClient.savedReq == nil {
			t.Fatal("expected SaveSessionSummary call")
		}
		if msgClient.savedReq.GetUpToSequence() != 2 || msgClient.savedReq.GetUpToMessageId() != "m2" {
			t.Fatalf("saved summary boundary = (%d, %q), want (2, m2)", msgClient.savedReq.GetUpToSequence(), msgClient.savedReq.GetUpToMessageId())
		}
		if len(msgClient.savedReq.GetSourceMessageIds()) != 2 {
			t.Fatalf("saved source_message_ids = %v, want [m1 m2]", msgClient.savedReq.GetSourceMessageIds())
		}
		if len(provider.requests) != 2 {
			t.Fatalf("provider calls = %d, want 2 (1 summary + 1 answer)", len(provider.requests))
		}
		finalReq := provider.requests[1]
		sawFramedSummary := false
		for _, m := range finalReq.Messages {
			if strings.Contains(m.Content, "TURING_RETRIEVED_SESSION_SUMMARY_") &&
				strings.Contains(m.Content, "User shared alpha project requirements.") {
				sawFramedSummary = true
			}
		}
		if !sawFramedSummary {
			t.Fatalf("final request did not include framed session summary: %+v", finalReq.Messages)
		}
	})

	t.Run("summary failure falls back safely to sliding-window truncation without failing the run", func(t *testing.T) {
		msgClient := &summaryFakeMessages{messages: longHistory}
		provider := &summaryScriptedProvider{
			window: 900,
			output: 200,
			handler: func(callIndex int, _ llm.ChatRequest) ([]llm.StreamEvent, error) {
				if callIndex == 0 {
					return nil, errors.New("simulated summary timeout")
				}
				return []llm.StreamEvent{
					{Type: "delta", Text: "Answer via sliding window fallback."},
					{Type: "completed", FinishReason: "stop"},
				}, nil
			},
		}
		assistant := NewGeneralAssistant(map[turingv1.ModelProvider]llm.Provider{
			turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA: provider,
		}, msgClient, nil)

		var completed *turingv1.RuntimeRunCompleted
		var sawBudgetNotice bool
		err := assistant.Execute(context.Background(), &turingv1.AgentJob{
			RunId:              "run-2",
			SessionId:          "sess-1",
			UserMessageId:      "m5",
			AssistantMessageId: "m6",
			ModelProvider:      turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:              "qwen2.5:7b",
			UserText:           "still answer me",
		}, func(update *turingv1.RuntimeUpdate) error {
			if c := update.GetRunCompleted(); c != nil {
				completed = c
			}
			if ev := update.GetEvent(); ev != nil && ev.GetType() == turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_STEP {
				if ev.GetPayload().AsMap()["reason"] == "context_budget" {
					sawBudgetNotice = true
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("Execute failed on summary fallback: %v", err)
		}
		if completed == nil || completed.GetContent() != "Answer via sliding window fallback." {
			t.Fatalf("unexpected completion: %+v", completed)
		}
		if !sawBudgetNotice {
			t.Fatal("expected context_budget notice on sliding-window fallback")
		}
		if msgClient.savedReq != nil {
			t.Fatal("must not persist summary when summarization failed")
		}
	})
}

type summaryEgressScriptedProvider struct {
	*summaryScriptedProvider
	endpoint string
}

func (p *summaryEgressScriptedProvider) ID() string             { return "openai_compatible" }
func (p *summaryEgressScriptedProvider) EgressEndpoint() string { return p.endpoint }

func int64Ptr(v int64) *int64 { return &v }

func TestMEM014CompactionNeverCitesUnseenUnitsRejectsLengthAndTracksUsageAndBackoff(t *testing.T) {
	// Three omitted turns: unit 1 fits inside the 700-token summarizer input
	// budget, while unit 1 + unit 2 exceeds 700 tokens. Compaction MUST only
	// cite unit 1 in source_message_ids/up_to_sequence and leave unit 2
	// uncovered rather than silently dropping unseen turns.
	history := []llm.ChatMessage{
		{MessageID: "m1", Sequence: 1, Role: "user", Content: strings.Repeat("turn one detail ", 26)},
		{MessageID: "m2", Sequence: 2, Role: "assistant", Content: strings.Repeat("turn one answer ", 26)},
		{MessageID: "m3", Sequence: 3, Role: "user", Content: strings.Repeat("turn two detail ", 26)},
		{MessageID: "m4", Sequence: 4, Role: "assistant", Content: strings.Repeat("turn two answer ", 26)},
		{MessageID: "m5", Sequence: 5, Role: "user", Content: strings.Repeat("recent context ", 14)},
		{MessageID: "m6", Sequence: 6, Role: "assistant", Content: strings.Repeat("recent reply!! ", 14)},
	}

	t.Run("cites only units that fit completely in summarizer prompt and sums usage", func(t *testing.T) {
		msgClient := &summaryFakeMessages{messages: history}
		provider := &summaryScriptedProvider{
			window: 900,
			output: 200,
			handler: func(callIndex int, _ llm.ChatRequest) ([]llm.StreamEvent, error) {
				if callIndex == 0 {
					return []llm.StreamEvent{
						{Type: "delta", Text: "Summary of turn one only."},
						{
							Type:         "completed",
							FinishReason: "stop",
							Usage:        &llm.TokenUsage{InputTokens: int64Ptr(320), OutputTokens: int64Ptr(18)},
						},
					}, nil
				}
				return []llm.StreamEvent{
					{Type: "delta", Text: "Grounded response."},
					{
						Type:         "completed",
						FinishReason: "stop",
						Usage:        &llm.TokenUsage{InputTokens: int64Ptr(210), OutputTokens: int64Ptr(12)},
					},
				}, nil
			},
		}
		assistant := NewGeneralAssistant(map[turingv1.ModelProvider]llm.Provider{
			turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA: provider,
		}, msgClient, nil)

		var completed *turingv1.RuntimeRunCompleted
		err := assistant.Execute(context.Background(), &turingv1.AgentJob{
			RunId:               "run-partial",
			SessionId:           "sess-partial",
			UserMessageId:       "m7",
			AssistantMessageId:  "m8",
			AssignmentAttemptId: "att-1",
			ModelProvider:       turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:               "qwen2.5:7b",
			UserText:            "continue",
		}, func(update *turingv1.RuntimeUpdate) error {
			if c := update.GetRunCompleted(); c != nil {
				completed = c
			}
			return nil
		})
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if msgClient.savedReq == nil {
			t.Fatal("expected SaveSessionSummary for turn 1")
		}
		if msgClient.savedReq.GetUpToSequence() != 2 || msgClient.savedReq.GetUpToMessageId() != "m2" {
			t.Fatalf("saved boundary = (%d, %q), want (2, m2) without unseen m3/m4",
				msgClient.savedReq.GetUpToSequence(), msgClient.savedReq.GetUpToMessageId())
		}
		if len(msgClient.savedReq.GetSourceMessageIds()) != 2 {
			t.Fatalf("saved source_message_ids = %v, want only [m1 m2]", msgClient.savedReq.GetSourceMessageIds())
		}
		// Compaction tokens MUST be included in reported run usage (320+210=530, 18+12=30).
		if completed == nil || completed.GetTokenUsage().GetInputTokens() != 530 || completed.GetTokenUsage().GetOutputTokens() != 30 {
			t.Fatalf("reported token usage = %+v, want input=530 output=30", completed.GetTokenUsage())
		}
	})

	t.Run("rejects finish_reason=length truncated summary and backs off next turn", func(t *testing.T) {
		msgClient := &summaryFakeMessages{messages: history}
		provider := &summaryScriptedProvider{
			window: 900,
			output: 200,
			handler: func(callIndex int, _ llm.ChatRequest) ([]llm.StreamEvent, error) {
				if callIndex == 0 {
					return []llm.StreamEvent{
						{Type: "delta", Text: "Cut off mid-sentence..."},
						{
							Type:         "completed",
							FinishReason: "length",
							Usage:        &llm.TokenUsage{InputTokens: int64Ptr(300), OutputTokens: int64Ptr(128)},
						},
					}, nil
				}
				return []llm.StreamEvent{
					{Type: "delta", Text: "Direct answer."},
					{Type: "completed", FinishReason: "stop", Usage: &llm.TokenUsage{InputTokens: int64Ptr(100), OutputTokens: int64Ptr(10)}},
				}, nil
			},
		}
		assistant := NewGeneralAssistant(map[turingv1.ModelProvider]llm.Provider{
			turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA: provider,
		}, msgClient, nil)

		var completed *turingv1.RuntimeRunCompleted
		if err := assistant.Execute(context.Background(), &turingv1.AgentJob{
			RunId:              "run-len-1",
			SessionId:          "sess-backoff",
			UserMessageId:      "m7",
			AssistantMessageId: "m8",
			ModelProvider:      turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:              "qwen2.5:7b",
			UserText:           "hello",
		}, func(update *turingv1.RuntimeUpdate) error {
			if c := update.GetRunCompleted(); c != nil {
				completed = c
			}
			return nil
		}); err != nil {
			t.Fatalf("Execute 1 failed: %v", err)
		}
		if msgClient.savedReq != nil {
			t.Fatal("truncated summary (finish_reason=length) must not be saved")
		}
		if completed.GetTokenUsage().GetInputTokens() != 400 {
			t.Fatalf("rejected compaction usage must still be accounted: %+v", completed.GetTokenUsage())
		}
		// Second immediate turn in the same session respects backoff (only 1 call: final answer).
		callsBefore := len(provider.requests)
		if err := assistant.Execute(context.Background(), &turingv1.AgentJob{
			RunId:              "run-len-2",
			SessionId:          "sess-backoff",
			UserMessageId:      "m9",
			AssistantMessageId: "m10",
			ModelProvider:      turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:              "qwen2.5:7b",
			UserText:           "hello again",
		}, func(*turingv1.RuntimeUpdate) error { return nil }); err != nil {
			t.Fatalf("Execute 2 failed: %v", err)
		}
		if got := len(provider.requests) - callsBefore; got != 1 {
			t.Fatalf("expected 1 model call during backoff, got %d", got)
		}
	})

	t.Run("save failure falls back safely without failing the run", func(t *testing.T) {
		msgClient := &summaryFakeMessages{messages: history, saveErr: errors.New("rpc unavailable")}
		provider := &summaryScriptedProvider{
			window: 900,
			output: 200,
			handler: func(callIndex int, _ llm.ChatRequest) ([]llm.StreamEvent, error) {
				if callIndex == 0 {
					return []llm.StreamEvent{{Type: "delta", Text: "Good summary."}, {Type: "completed", FinishReason: "stop"}}, nil
				}
				return []llm.StreamEvent{{Type: "delta", Text: "Completed despite save error."}, {Type: "completed", FinishReason: "stop"}}, nil
			},
		}
		assistant := NewGeneralAssistant(map[turingv1.ModelProvider]llm.Provider{
			turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA: provider,
		}, msgClient, nil)
		var completed *turingv1.RuntimeRunCompleted
		if err := assistant.Execute(context.Background(), &turingv1.AgentJob{
			RunId:              "run-save-err",
			SessionId:          "sess-save-err",
			UserMessageId:      "m7",
			AssistantMessageId: "m8",
			ModelProvider:      turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:              "qwen2.5:7b",
			UserText:           "go",
		}, func(update *turingv1.RuntimeUpdate) error {
			if c := update.GetRunCompleted(); c != nil {
				completed = c
			}
			return nil
		}); err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if completed == nil || completed.GetContent() != "Completed despite save error." {
			t.Fatalf("unexpected completion: %+v", completed)
		}
	})
}

func TestMEM014StoredSummaryUsedAndRestoresRawHistoryWhenTooLargeForModel(t *testing.T) {
	history := []llm.ChatMessage{
		{MessageID: "m1", Sequence: 1, Role: "user", Content: "early user note"},
		{MessageID: "m2", Sequence: 2, Role: "assistant", Content: "early assistant reply"},
		{MessageID: "m3", Sequence: 3, Role: "user", Content: "latest question"},
		{MessageID: "m4", Sequence: 4, Role: "assistant", Content: "latest reply"},
	}

	t.Run("loads fitting stored summary and strips covered turns", func(t *testing.T) {
		msgClient := &summaryFakeMessages{
			messages: history,
			stored: &turingv1.SessionSummary{
				SummaryId:        "sum-existing",
				SessionId:        "sess-1",
				UpToSequence:     2,
				UpToMessageId:    "m2",
				SummaryText:      "Concise earlier summary.",
				SourceMessageIds: []string{"m1", "m2"},
			},
		}
		provider := &summaryScriptedProvider{
			window: 1200,
			output: 200,
			handler: func(_ int, _ llm.ChatRequest) ([]llm.StreamEvent, error) {
				return []llm.StreamEvent{{Type: "delta", Text: "ok"}, {Type: "completed", FinishReason: "stop"}}, nil
			},
		}
		assistant := NewGeneralAssistant(map[turingv1.ModelProvider]llm.Provider{
			turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA: provider,
		}, msgClient, nil)
		if err := assistant.Execute(context.Background(), &turingv1.AgentJob{
			RunId:              "run-stored-fit",
			SessionId:          "sess-1",
			UserMessageId:      "m5",
			AssistantMessageId: "m6",
			ModelProvider:      turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:              "qwen2.5:7b",
			UserText:           "next",
		}, func(*turingv1.RuntimeUpdate) error { return nil }); err != nil {
			t.Fatalf("Execute: %v", err)
		}
		if len(provider.requests) != 1 {
			t.Fatalf("requests = %d, want 1", len(provider.requests))
		}
		var sawSummary, sawM1, sawM3 bool
		for _, m := range provider.requests[0].Messages {
			if strings.Contains(m.Content, "Concise earlier summary.") {
				sawSummary = true
			}
			if strings.Contains(m.Content, "early user note") {
				sawM1 = true
			}
			if strings.Contains(m.Content, "latest question") {
				sawM3 = true
			}
		}
		if !sawSummary || sawM1 || !sawM3 {
			t.Fatalf("stored summary prompt mismatch: sawSummary=%v sawM1=%v sawM3=%v", sawSummary, sawM1, sawM3)
		}
	})

	t.Run("restores raw history when stored summary does not fit smaller model window", func(t *testing.T) {
		msgClient := &summaryFakeMessages{
			messages: history,
			stored: &turingv1.SessionSummary{
				SummaryId:        "sum-huge",
				SessionId:        "sess-2",
				UpToSequence:     2,
				UpToMessageId:    "m2",
				SummaryText:      strings.Repeat("oversized summary text ", 120),
				SourceMessageIds: []string{"m1", "m2"},
			},
		}
		provider := &summaryScriptedProvider{
			window: 600,
			output: 100,
			handler: func(_ int, _ llm.ChatRequest) ([]llm.StreamEvent, error) {
				return []llm.StreamEvent{{Type: "delta", Text: "ok"}, {Type: "completed", FinishReason: "stop"}}, nil
			},
		}
		assistant := NewGeneralAssistant(map[turingv1.ModelProvider]llm.Provider{
			turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA: provider,
		}, msgClient, nil)
		if err := assistant.Execute(context.Background(), &turingv1.AgentJob{
			RunId:              "run-stored-nofit",
			SessionId:          "sess-2",
			UserMessageId:      "m5",
			AssistantMessageId: "m6",
			ModelProvider:      turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:              "qwen2.5:7b",
			UserText:           "next",
		}, func(*turingv1.RuntimeUpdate) error { return nil }); err != nil {
			t.Fatalf("Execute: %v", err)
		}
		var sawM1 bool
		for _, m := range provider.requests[0].Messages {
			if strings.Contains(m.Content, "early user note") {
				sawM1 = true
			}
		}
		if !sawM1 {
			t.Fatalf("expected raw history m1 to be restored when oversized stored summary did not fit: %+v", provider.requests[0].Messages)
		}
	})
}

func TestMEM014RemoteSummaryRequiresConversationHistoryConsent(t *testing.T) {
	remote := &summaryEgressScriptedProvider{
		summaryScriptedProvider: &summaryScriptedProvider{window: 900, output: 200},
		endpoint:                "https://api.example.com/v1",
	}
	if canSummarizeWithProvider(&turingv1.AgentJob{}, remote) {
		t.Fatal("remote provider without EgressDecision must not summarize")
	}
	if canSummarizeWithProvider(&turingv1.AgentJob{
		EgressDecision: &turingv1.RunEgressDecision{
			DataCategories: []turingv1.EgressDataCategory{turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CURRENT_MESSAGE},
		},
	}, remote) {
		t.Fatal("remote provider without CONVERSATION_HISTORY consent must not summarize")
	}
	if !canSummarizeWithProvider(&turingv1.AgentJob{
		EgressDecision: &turingv1.RunEgressDecision{
			DataCategories: []turingv1.EgressDataCategory{turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY},
		},
	}, remote) {
		t.Fatal("remote provider with CONVERSATION_HISTORY consent should be allowed to summarize")
	}
}

func TestPROV002ApplyFrozenCapabilitiesOverridesLiveProviderLimits(t *testing.T) {
	live := &summaryScriptedProvider{window: 8192, output: 1024}
	wrapped := applyFrozenCapabilities(live, &turingv1.ProviderCapabilityRecord{
		Version:             1,
		ContextWindowTokens: 2048,
		MaxOutputTokens:     256,
		SupportsTools:       false,
	})
	if wrapped.ContextWindowTokens() != 2048 || wrapped.MaxOutputTokens() != 256 {
		t.Fatalf("frozen limits = (%d, %d), want (2048, 256)", wrapped.ContextWindowTokens(), wrapped.MaxOutputTokens())
	}
	// Remote EgressProvider identity must be preserved across wrapping.
	remoteLive := &summaryEgressScriptedProvider{summaryScriptedProvider: live, endpoint: "https://api.example.com/v1"}
	remoteWrapped := applyFrozenCapabilities(remoteLive, &turingv1.ProviderCapabilityRecord{
		Version:             1,
		ContextWindowTokens: 4096,
		MaxOutputTokens:     512,
	})
	eg, ok := remoteWrapped.(llm.EgressProvider)
	if !ok || eg.EgressEndpoint() != "https://api.example.com/v1" {
		t.Fatalf("wrapped EgressProvider lost endpoint: ok=%v", ok)
	}
}

type pagedSummaryMessages struct {
	all      []llm.ChatMessage
	stored   *turingv1.SessionSummary
	savedReq *turingv1.SaveSessionSummaryRequest
	pageSize int
}

func (p *pagedSummaryMessages) FetchMessages(_ context.Context, _ string, beforeMessageID string) ([]llm.ChatMessage, error) {
	end := len(p.all)
	if beforeMessageID != "" {
		for i, m := range p.all {
			if m.MessageID == beforeMessageID {
				end = i
				break
			}
		}
	}
	start := max(0, end-p.pageSize)
	return append([]llm.ChatMessage(nil), p.all[start:end]...), nil
}

func (p *pagedSummaryMessages) FetchLatestSessionSummary(_ context.Context, _ string, _ string) (*turingv1.SessionSummary, error) {
	return p.stored, nil
}

func (p *pagedSummaryMessages) SaveSessionSummary(_ context.Context, req *turingv1.SaveSessionSummaryRequest) (*turingv1.SessionSummary, error) {
	p.savedReq = req
	return &turingv1.SessionSummary{SummaryId: "sum-new", UpToSequence: req.GetUpToSequence()}, nil
}

func TestMEM014SummaryGapPagingAndUnreachableGapPrevention(t *testing.T) {
	// 80 messages total; stored summary covers 1..10; initial FetchMessages
	// returns only the latest 50 (31..80).
	makeMessages := func(n int) []llm.ChatMessage {
		out := make([]llm.ChatMessage, 0, n)
		for i := 1; i <= n; i++ {
			role := "user"
			if i%2 == 0 {
				role = "assistant"
			}
			out = append(out, llm.ChatMessage{
				MessageID: "m" + string(rune('0'+i/100)) + string(rune('0'+(i/10)%10)) + string(rune('0'+i%10)),
				Sequence:  int64(i),
				Role:      role,
				Content:   "short turn content",
			})
		}
		return out
	}

	t.Run("pages backward across 50-message boundary to connect cleanly to stored summary", func(t *testing.T) {
		all := makeMessages(80)
		client := &pagedSummaryMessages{
			all:      all,
			pageSize: 50,
			stored: &turingv1.SessionSummary{
				SummaryId:        "sum-10",
				SessionId:        "sess-gap",
				UpToSequence:     10,
				UpToMessageId:    all[9].MessageID,
				SummaryText:      "Summary through 10.",
				SourceMessageIds: []string{all[0].MessageID, all[9].MessageID},
			},
		}
		assistant := NewGeneralAssistant(nil, client, nil)
		initial := all[30:] // sequences 31..80
		summary, remaining, gap := assistant.loadSessionSummary(context.Background(), &turingv1.AgentJob{
			SessionId:     "sess-gap",
			UserMessageId: "m081",
		}, initial)
		if summary == nil || gap != 0 {
			t.Fatalf("expected clean paged bridge with gap=0, got summary=%v gap=%d", summary != nil, gap)
		}
		if len(remaining) != 70 || remaining[0].Sequence != 11 || remaining[len(remaining)-1].Sequence != 80 {
			t.Fatalf("remaining len=%d range=[%d..%d], want 70 [11..80]", len(remaining), remaining[0].Sequence, remaining[len(remaining)-1].Sequence)
		}
	})

	t.Run("reports omission and refuses compaction across unreachable gap", func(t *testing.T) {
		// Simulate >250 messages (300 total) after up_to_sequence=10 so even 4
		// backward pages (250 messages: 51..300) cannot bridge down to 11.
		all := makeMessages(300)
		client := &pagedSummaryMessages{
			all:      all,
			pageSize: 50,
			stored: &turingv1.SessionSummary{
				SummaryId:        "sum-10",
				SessionId:        "sess-huge-gap",
				UpToSequence:     10,
				UpToMessageId:    all[9].MessageID,
				SummaryText:      "Summary through 10.",
				SourceMessageIds: []string{all[0].MessageID, all[9].MessageID},
			},
		}
		provider := &summaryScriptedProvider{
			window: 900,
			output: 200,
			handler: func(_ int, _ llm.ChatRequest) ([]llm.StreamEvent, error) {
				return []llm.StreamEvent{{Type: "delta", Text: "answered"}, {Type: "completed", FinishReason: "stop"}}, nil
			},
		}
		assistant := NewGeneralAssistant(map[turingv1.ModelProvider]llm.Provider{
			turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA: provider,
		}, client, nil)
		var sawBudgetNotice bool
		if err := assistant.Execute(context.Background(), &turingv1.AgentJob{
			RunId:              "run-huge-gap",
			SessionId:          "sess-huge-gap",
			UserMessageId:      "m301",
			AssistantMessageId: "m302",
			ModelProvider:      turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:              "qwen2.5:7b",
			UserText:           "hello",
		}, func(update *turingv1.RuntimeUpdate) error {
			if ev := update.GetEvent(); ev != nil && ev.GetType() == turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_STEP {
				if ev.GetPayload().AsMap()["reason"] == "context_budget" {
					sawBudgetNotice = true
				}
			}
			return nil
		}); err != nil {
			t.Fatalf("Execute: %v", err)
		}
		if client.savedReq != nil {
			t.Fatalf("must NOT advance SaveSessionSummary across unreachable gap: %+v", client.savedReq)
		}
		if !sawBudgetNotice {
			t.Fatal("expected context_budget omission notice for unreachable summary gap")
		}
	})
}
