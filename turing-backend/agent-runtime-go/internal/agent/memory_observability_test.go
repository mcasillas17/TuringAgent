package agent

import (
	"context"
	"sync"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/memory"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/tools"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

type recordingTraceReporter struct {
	mu       sync.Mutex
	requests []*turingv1.RecordMemoryTracesRequest
}

func (r *recordingTraceReporter) RecordMemoryTraces(_ context.Context, req *turingv1.RecordMemoryTracesRequest) (*turingv1.RecordMemoryTracesResponse, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests = append(r.requests, req)
	return &turingv1.RecordMemoryTracesResponse{RecordedCount: int32(len(req.GetTraces()))}, nil
}

type recordingEvidenceReporter struct {
	mu       sync.Mutex
	requests []*turingv1.RecordToolEvidenceRequest
}

func (r *recordingEvidenceReporter) RecordToolEvidence(_ context.Context, req *turingv1.RecordToolEvidenceRequest) (*turingv1.RecordToolEvidenceResponse, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests = append(r.requests, req)
	return &turingv1.RecordToolEvidenceResponse{EvidenceId: "toolev_test", Recorded: true}, nil
}

type staticContextualRecaller struct {
	opts     memory.RecallRunOptions
	excerpts []memory.Excerpt
}

func (r *staticContextualRecaller) PrepareRecall(context.Context, string, string) func(context.Context, []llm.ChatMessage) (llm.ChatMessage, bool) {
	return func(context.Context, []llm.ChatMessage) (llm.ChatMessage, bool) { return llm.ChatMessage{}, false }
}

func (r *staticContextualRecaller) PrepareRecallWithRun(
	_ context.Context,
	_ string,
	_ string,
	opts memory.RecallRunOptions,
) func(context.Context, []llm.ChatMessage) (llm.ChatMessage, []memory.Excerpt, bool) {
	r.opts = opts
	return func(context.Context, []llm.ChatMessage) (llm.ChatMessage, []memory.Excerpt, bool) {
		block, ok := memory.Render(r.excerpts)
		return block, r.excerpts, ok
	}
}

type obsToolServer struct {
	tools    []map[string]any
	callFunc func(ctx context.Context, name string, args map[string]any) (map[string]any, error)
}

func (s *obsToolServer) ListTools(context.Context) ([]map[string]any, error) {
	return s.tools, nil
}

func (s *obsToolServer) CallTool(ctx context.Context, name string, args map[string]any, _ ...string) (map[string]any, error) {
	return s.callFunc(ctx, name, args)
}

type obsProvider struct {
	window int
	output int
	stream func(ctx context.Context, req llm.ChatRequest) (<-chan llm.StreamEvent, error)
}

func (p *obsProvider) ID() string               { return "ollama" }
func (p *obsProvider) ContextWindowTokens() int { return p.window }
func (p *obsProvider) MaxOutputTokens() int     { return p.output }
func (p *obsProvider) EstimateRequestTokens(req llm.ChatRequest) (int, error) {
	total := 0
	for _, m := range req.Messages {
		total += len(m.Content)/4 + 8
	}
	return total, nil
}
func (p *obsProvider) StreamChat(ctx context.Context, req llm.ChatRequest) (<-chan llm.StreamEvent, error) {
	return p.stream(ctx, req)
}

func TestGeneralAssistantReportsInjectedRecallTracesAndFilesReadEvidence(t *testing.T) {
	traceReporter := &recordingTraceReporter{}
	evidenceReporter := &recordingEvidenceReporter{}
	recaller := &staticContextualRecaller{
		excerpts: []memory.Excerpt{
			{
				MessageID:     "msg_prev_1",
				SessionID:     "sess_prev",
				Role:          "user",
				ContentType:   "text",
				Content:       "Previous discussion about deployments",
				CreatedAt:     time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
				PrimarySource: "lexical",
				Score:         14.0,
			},
			{
				MessageID:     "toolev_prev_1",
				SessionID:     "sess_prev",
				Role:          "tool",
				ContentType:   backendegress.ToolEvidenceContentType,
				Content:       "Fetched release checklist",
				CreatedAt:     time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC),
				PrimarySource: "tool_evidence",
				Score:         11.0,
				ToolEvidence: &memory.ToolEvidenceMeta{
					EvidenceID:  "toolev_prev_1",
					ServerName:  "web",
					ToolName:    "web.fetch",
					SourceLabel: "https://example.test/release",
					TrustClass:  backendegress.TrustClassExternalToolEvidence,
				},
			},
		},
	}

	filesMCP := &obsToolServer{
		tools: []map[string]any{
			{"name": "files.read", "description": "Read a file", "inputSchema": map[string]any{"type": "object"}},
			{"name": "files.update", "description": "Update a file", "inputSchema": map[string]any{"type": "object"}},
		},
		callFunc: func(_ context.Context, name string, args map[string]any) (map[string]any, error) {
			if name == "files.read" {
				if args["path"] == ".env" {
					return map[string]any{"content": "OPENAI_API_KEY=never_store"}, nil
				}
				return map[string]any{"content": "Sandbox readme contents for evidence capture"}, nil
			}
			return map[string]any{"ok": true}, nil
		},
	}

	turn := 0
	provider := &obsProvider{
		window: 32768,
		output: 1024,
		stream: func(_ context.Context, _ llm.ChatRequest) (<-chan llm.StreamEvent, error) {
			turn++
			ch := make(chan llm.StreamEvent, 3)
			if turn == 1 {
				ch <- llm.StreamEvent{
					Type: "tool_call",
					ToolCalls: []llm.ToolCall{
						{ID: "call_read", Name: "files.read", Arguments: map[string]any{"path": "README.md"}},
						{ID: "call_env", Name: "files.read", Arguments: map[string]any{"path": ".env"}},
						{ID: "call_upd", Name: "files.update", Arguments: map[string]any{"path": "README.md", "content": "x"}},
					},
				}
				ch <- llm.StreamEvent{Type: "completed", FinishReason: "tool_calls"}
			} else {
				ch <- llm.StreamEvent{Type: "delta", Text: "Done."}
				ch <- llm.StreamEvent{Type: "completed", FinishReason: "stop"}
			}
			close(ch)
			return ch, nil
		},
	}

	runner := &tools.Runner{
		PostBeacon: func(_ context.Context, beacon *turingv1.ToolCallBeacon) (*turingv1.ToolPolicyDecision, error) {
			return &turingv1.ToolPolicyDecision{
				Decision:   turingv1.ToolPolicyDecision_DECISION_ALLOW,
				ToolCallId: beacon.GetToolCallId(),
				Phase:      beacon.GetPhase(),
			}, nil
		},
	}

	assistant := NewGeneralAssistant(
		map[turingv1.ModelProvider]llm.Provider{
			turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA: provider,
		},
		&fakeMessageClient{},
		&GeneralAssistantTools{
			FilesMCP:     filesMCP,
			Runner:       runner,
			Recall:       recaller,
			MemoryTraces: traceReporter,
			ToolEvidence: evidenceReporter,
		},
	)

	job := &turingv1.AgentJob{
		RunId:              "run_obs_rt_1",
		SessionId:          "sess_now",
		TraceId:            "trace_obs_1",
		AgentId:            turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider:      turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:              "qwen2.5:7b",
		UserText:           "Check deployment readme",
		AssistantMessageId: "msg_asst_1",
		PinnedPersona: &turingv1.PinnedPersonaSnapshot{
			PersonaId: "persona.md",
			Body:      "Be concise.",
		},
		PinnedProfile: &turingv1.PinnedProfileSnapshot{
			ProfileId: "profile.md",
			Body:      "Lives in Seattle.",
		},
	}

	if err := assistant.Execute(context.Background(), job, func(*turingv1.RuntimeUpdate) error { return nil }); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if !recaller.opts.AllowToolEvidence || recaller.opts.RunID != "run_obs_rt_1" {
		t.Fatalf("recaller opts = %+v, want AllowToolEvidence=true and RunID=run_obs_rt_1", recaller.opts)
	}

	// Verify injected traces reported for pinned persona + profile AND recalled message + tool evidence.
	if len(traceReporter.requests) != 1 || len(traceReporter.requests[0].GetTraces()) != 4 {
		t.Fatalf("traceReporter requests = %+v, want 1 request with 4 injected traces", traceReporter.requests)
	}
	traces := traceReporter.requests[0].GetTraces()
	if traces[0].GetEventKind() != turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_INJECTED || traces[0].GetReason() != "pinned_persona" || traces[0].GetTargetTier() != "persona" {
		t.Fatalf("trace[0] = %+v, want injected pinned_persona", traces[0])
	}
	if traces[1].GetEventKind() != turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_INJECTED || traces[1].GetReason() != "pinned_profile" || traces[1].GetTargetTier() != "profile" {
		t.Fatalf("trace[1] = %+v, want injected pinned_profile", traces[1])
	}
	if traces[2].GetEventKind() != turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_INJECTED || traces[2].GetMessageId() != "msg_prev_1" {
		t.Fatalf("trace[2] = %+v, want injected msg_prev_1", traces[2])
	}
	if traces[3].GetEventKind() != turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_INJECTED || traces[3].GetToolEvidenceId() != "toolev_prev_1" {
		t.Fatalf("trace[3] = %+v, want injected toolev_prev_1", traces[3])
	}

	// Verify ONLY files.read on README.md was reported — NEVER .env or files.update!
	if len(evidenceReporter.requests) != 1 {
		t.Fatalf("evidenceReporter requests = %d, want 1 (files.read README.md only)", len(evidenceReporter.requests))
	}
	evReq := evidenceReporter.requests[0]
	if evReq.GetServerName() != "files" || evReq.GetToolName() != "files.read" || evReq.GetSourceLabel() != "files:README.md" || evReq.GetToolCallId() == "" {
		t.Fatalf("unexpected RecordToolEvidenceRequest: %+v", evReq)
	}
}

func TestAllowToolEvidenceRecallDeniesRemoteRunsByDefault(t *testing.T) {
	localJob := &turingv1.AgentJob{
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
	}
	if !allowToolEvidenceRecall(localJob) {
		t.Fatal("local job should allow tool evidence recall")
	}
	remoteJob := &turingv1.AgentJob{
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
		EgressDecision: &turingv1.RunEgressDecision{
			DataCategories: []turingv1.EgressDataCategory{
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CURRENT_MESSAGE,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL,
			},
		},
	}
	if allowToolEvidenceRecall(remoteJob) {
		t.Fatal("remote job without explicit tool_evidence permission must deny tool evidence recall")
	}
	externalJob := &turingv1.AgentJob{
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		ExternalAgent: &turingv1.ExternalAgentTarget{DisplayName: "Claude"},
	}
	if allowToolEvidenceRecall(externalJob) {
		t.Fatal("external agent job must deny tool evidence recall by default")
	}
}

func TestGeneralAssistantReportsContextBudgetOmissionTraces(t *testing.T) {
	cases := []struct {
		name      string
		persona   *turingv1.PinnedPersonaSnapshot
		profile   *turingv1.PinnedProfileSnapshot
		wantTiers []string
	}{
		{
			name: "persona only",
			persona: &turingv1.PinnedPersonaSnapshot{
				PersonaId: "persona.md",
				Body:      "Oversized persona " + string(make([]byte, 800)),
			},
			wantTiers: []string{"persona"},
		},
		{
			name: "profile only",
			profile: &turingv1.PinnedProfileSnapshot{
				ProfileId: "profile.md",
				Body:      "Oversized profile " + string(make([]byte, 800)),
			},
			wantTiers: []string{"profile"},
		},
		{
			name: "both persona and profile",
			persona: &turingv1.PinnedPersonaSnapshot{
				PersonaId: "persona.md",
				Body:      "Oversized persona " + string(make([]byte, 500)),
			},
			profile: &turingv1.PinnedProfileSnapshot{
				ProfileId: "profile.md",
				Body:      "Oversized profile " + string(make([]byte, 500)),
			},
			wantTiers: []string{"persona", "profile"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			traceReporter := &recordingTraceReporter{}
			provider := &obsProvider{
				window: 120,
				output: 40,
				stream: func(_ context.Context, _ llm.ChatRequest) (<-chan llm.StreamEvent, error) {
					ch := make(chan llm.StreamEvent, 2)
					ch <- llm.StreamEvent{Type: "delta", Text: "ok"}
					ch <- llm.StreamEvent{Type: "completed", FinishReason: "stop"}
					close(ch)
					return ch, nil
				},
			}
			assistant := NewGeneralAssistant(
				map[turingv1.ModelProvider]llm.Provider{
					turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA: provider,
				},
				&fakeMessageClient{},
				&GeneralAssistantTools{MemoryTraces: traceReporter},
			)
			job := &turingv1.AgentJob{
				RunId:              "run_budget_" + tc.name,
				SessionId:          "sess_budget",
				TraceId:            "trace_budget",
				AgentId:            turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
				ModelProvider:      turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
				Model:              "qwen2.5:7b",
				UserText:           "hello",
				AssistantMessageId: "msg_a",
				PinnedPersona:      tc.persona,
				PinnedProfile:      tc.profile,
			}
			if err := assistant.Execute(context.Background(), job, func(*turingv1.RuntimeUpdate) error { return nil }); err != nil {
				t.Fatalf("Execute: %v", err)
			}
			if len(traceReporter.requests) != 1 || len(traceReporter.requests[0].GetTraces()) != len(tc.wantTiers) {
				t.Fatalf("traceReporter requests = %+v, want %d omitted traces for %v", traceReporter.requests, len(tc.wantTiers), tc.wantTiers)
			}
			for i, wantTier := range tc.wantTiers {
				tr := traceReporter.requests[0].GetTraces()[i]
				if tr.GetEventKind() != turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_SUPPRESSED ||
					tr.GetReason() != "context_budget_omitted" ||
					tr.GetTargetTier() != wantTier {
					t.Fatalf("trace[%d] = %+v, want suppressed context_budget_omitted tier=%s", i, tr, wantTier)
				}
			}
		})
	}
}
