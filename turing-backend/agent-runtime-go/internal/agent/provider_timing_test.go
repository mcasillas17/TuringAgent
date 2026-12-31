package agent

import (
	"context"
	"math"
	"sync"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/tools"
)

type timedProvider struct {
	turns [][]llm.StreamEvent
	call  int
}

func (p *timedProvider) ID() string                                         { return "ollama" }
func (p *timedProvider) ContextWindowTokens() int                           { return 32768 }
func (p *timedProvider) MaxOutputTokens() int                               { return 2048 }
func (p *timedProvider) EstimateRequestTokens(llm.ChatRequest) (int, error) { return 10, nil }
func (p *timedProvider) StreamChat(context.Context, llm.ChatRequest) (<-chan llm.StreamEvent, error) {
	turnIdx := p.call
	p.call++
	events := p.turns[turnIdx]
	ch := make(chan llm.StreamEvent, len(events))
	for _, ev := range events {
		ch <- ev
	}
	close(ch)
	return ch, nil
}

type steppingToolLister struct {
	definitions []map[string]any
	onCall      func()
}

func (s *steppingToolLister) ListTools(context.Context) ([]map[string]any, error) {
	return s.definitions, nil
}

func (s *steppingToolLister) CallTool(context.Context, string, map[string]any, ...string) (map[string]any, error) {
	if s.onCall != nil {
		s.onCall()
	}
	return map[string]any{"ok": true}, nil
}

func TestExecuteMeasuresProviderTimingExcludingToolExecution(t *testing.T) {
	var mu sync.Mutex
	base := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	// Scripted Execute() clock observations (single goroutine):
	//  0: turn 0 start            (0ms)
	//  1: turn 0 tool_call event  (+120ms -> TTFT = 120ms)
	//  2: turn 0 completed event  (+200ms -> turn 0 duration = 200ms)
	//     [tool executes and shifts offset by +5000ms]
	//  3: turn 1 start            (+5200ms)
	//  4: turn 1 delta event      (+5250ms)
	//  5: turn 1 completed event  (+5350ms -> turn 1 duration = 150ms)
	offsets := []time.Duration{
		0,
		120 * time.Millisecond,
		200 * time.Millisecond,
		200 * time.Millisecond,
		250 * time.Millisecond,
		350 * time.Millisecond,
	}
	idx := 0
	var toolShift time.Duration
	now := func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		off := offsets[min(idx, len(offsets)-1)]
		idx++
		return base.Add(off + toolShift)
	}

	provider := &timedProvider{
		turns: [][]llm.StreamEvent{
			{
				{Type: "tool_call", ToolCalls: []llm.ToolCall{{ID: "call_1", Name: "system.repeat"}}},
				{Type: "completed", Usage: &llm.TokenUsage{InputTokens: llm.TokenCount(100), OutputTokens: llm.TokenCount(10)}},
			},
			{
				{Type: "delta", Text: "done"},
				{Type: "completed", Usage: &llm.TokenUsage{InputTokens: llm.TokenCount(120), OutputTokens: llm.TokenCount(5)}},
			},
		},
	}

	assistant := NewGeneralAssistant(
		map[turingv1.ModelProvider]llm.Provider{turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA: provider},
		fakeMessageClient{},
		&GeneralAssistantTools{
			SystemMCP: &steppingToolLister{
				definitions: []map[string]any{{"name": "system.repeat"}},
				onCall: func() {
					mu.Lock()
					toolShift += 5 * time.Second
					mu.Unlock()
				},
			},
			Runner: &tools.Runner{PostBeacon: allowToolCall},
		},
	)
	assistant.now = now

	updates := collectUpdates(t, assistant, testJob())
	completed := lastRunCompleted(t, updates)
	timing := completed.GetProviderTiming()
	if timing == nil {
		t.Fatal("expected provider timing on completed run")
	}
	if timing.ProviderDurationMs == nil || timing.GetProviderDurationMs() != 350 {
		t.Fatalf("provider_duration_ms = %d, want 350 (200 + 150, excluding 5000ms tool)", timing.GetProviderDurationMs())
	}
	if timing.FirstTokenMs == nil || timing.GetFirstTokenMs() != 120 {
		t.Fatalf("first_token_ms = %d, want 120 (from first turn)", timing.GetFirstTokenMs())
	}
	if timing.ModelTurns == nil || timing.GetModelTurns() != 2 {
		t.Fatalf("model_turns = %d, want 2", timing.GetModelTurns())
	}
}

func TestRunTimingAccumulatorHandlesEmptyAndOverflow(t *testing.T) {
	var acc runTimingAccumulator
	if acc.reported() != nil {
		t.Fatal("empty timing accumulator reported non-nil")
	}

	base := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	acc.recordFirstToken(base, base.Add(-10*time.Millisecond))
	acc.recordTurnCompleted(base, base.Add(25*time.Millisecond))
	got := acc.reported()
	if got == nil || got.GetFirstTokenMs() != 0 || got.GetProviderDurationMs() != 25 || got.GetModelTurns() != 1 {
		t.Fatalf("timing = %+v, want first=0 duration=25 turns=1", got)
	}

	acc.providerDurationMs = math.MaxInt64 - 5
	acc.recordTurnCompleted(base, base.Add(10*time.Millisecond))
	if acc.reported() != nil {
		t.Fatal("overflowed timing accumulator should return nil")
	}
}
