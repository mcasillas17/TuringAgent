package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/mcp"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/tools"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestValidateEgressDecisionAcceptsAndGuardsA2APeers(t *testing.T) {
	skillFP, err := backendegress.SkillSnapshotFingerprint(nil)
	if err != nil {
		t.Fatal(err)
	}
	baseJob := func() *turingv1.AgentJob {
		job := &turingv1.AgentJob{
			ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:         "qwen2.5:7b",
			SelectedTools: []string{"a2a/a2a.weather"},
			EgressDecision: &turingv1.RunEgressDecision{
				DecisionId:               "egress_a2a",
				Version:                  int32(backendegress.DecisionVersion),
				Provider:                 turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
				Model:                    "qwen2.5:7b",
				ChallengeFingerprint:     "fp",
				RequestDigest:            "dig",
				SkillSnapshotFingerprint: skillFP,
				ConsentGrantedAt:         timestamppb.Now(),
				SelectedTools:            []string{"a2a/a2a.weather"},
				DataCategories: []turingv1.EgressDataCategory{
					turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
					turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS,
				},
				A2APeers: []*turingv1.A2APeerEgressDestination{{
					PeerId:       "a2a_1",
					PeerName:     "weather",
					DisplayName:  "Weather Peer",
					Endpoint:     "https://weather.example/v1",
					EndpointHost: "weather.example",
					ToolName:     "a2a.weather",
				}},
			},
		}
		bindRuntimeMemory(job)
		return job
	}

	if err := validateEgressDecisionShape(baseJob()); err != nil {
		t.Fatalf("valid A2A egress decision rejected: %v", err)
	}

	// Non-HTTPS A2A destination must be rejected.
	insecure := baseJob()
	insecure.EgressDecision.A2APeers[0].Endpoint = "http://127.0.0.1:8080/v1"
	insecure.EgressDecision.A2APeers[0].EndpointHost = "127.0.0.1:8080"
	if err := validateEgressDecisionShape(insecure); err == nil {
		t.Fatal("expected non-HTTPS A2A peer endpoint to be rejected")
	}

	// Unselected A2A tool must be rejected.
	unselected := baseJob()
	unselected.EgressDecision.A2APeers[0].ToolName = "a2a.other"
	if err := validateEgressDecisionShape(unselected); err == nil {
		t.Fatal("expected unselected A2A peer tool to be rejected")
	}
}

func TestRemoteSpecialistJobExecutesAgainstExternalAgentWithProfileInstructions(t *testing.T) {
	var capturedBody string
	var gotAuth string
	remoteSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		raw, _ := json.Marshal(payload)
		capturedBody = string(raw)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"Remote specialist answer\"},\"finish_reason\":null}]}\n\n"))
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n"))
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer remoteSrv.Close()

	skillFP, err := backendegress.SkillSnapshotFingerprint(nil)
	if err != nil {
		t.Fatal(err)
	}
	job := &turingv1.AgentJob{
		JobId:                "job_remote_spec",
		RunId:                "run_remote_spec",
		SessionId:            "sess_child",
		UserMessageId:        "msg_brief",
		AssistantMessageId:   "msg_reply",
		ModelProvider:        turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
		Model:                "claude-sonnet-4-5",
		UserText:             "Analyze this diff",
		SelectedTools:        []string{},
		EnforceSelectedTools: true,
		SkipAutomaticRecall:  true,
		PinnedPersona:        &turingv1.PinnedPersonaSnapshot{Withheld: true, Body: "SECRET_TURING_PERSONA"},
		PinnedProfile:        &turingv1.PinnedProfileSnapshot{Withheld: true, Body: "SECRET_USER_PROFILE"},
		AgentProfile: &turingv1.AgentProfileSnapshot{
			ProfileId:    "analyst",
			Revision:     "rev_1",
			DisplayName:  "Cloud Analyst",
			Emoji:        "☁️",
			Instructions: "You are Cloud Analyst. Return a concise bullet list.",
		},
		ExternalAgent: &turingv1.ExternalAgentTarget{
			AgentId:       "agent_claude",
			DisplayName:   "Claude Sonnet",
			BaseUrl:       remoteSrv.URL,
			CredentialRef: "ANTHROPIC_KEY",
		},
		EgressDecision: &turingv1.RunEgressDecision{
			DecisionId:                "egress_child",
			Version:                   int32(backendegress.DecisionVersion),
			Provider:                  turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
			Model:                     "claude-sonnet-4-5",
			Endpoint:                  remoteSrv.URL,
			EndpointHost:              strings.TrimPrefix(remoteSrv.URL, "http://"),
			ExternalAgentId:           "agent_claude",
			ExternalCredentialRefHash: backendegress.HashCredentialReference("ANTHROPIC_KEY"),
			ChallengeFingerprint:      "fp",
			RequestDigest:             "dig",
			SkillSnapshotFingerprint:  skillFP,
			ConsentGrantedAt:          timestamppb.Now(),
			SelectedTools:             []string{},
			DataCategories: []turingv1.EgressDataCategory{
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CURRENT_MESSAGE,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY,
			},
		},
	}
	bindRuntimeMemory(job)

	assistant := NewGeneralAssistant(map[turingv1.ModelProvider]llm.Provider{}, fakeMessageClient{}, nil)
	assistant.SetExternalAgentProvider(NewExternalAgentProviderFunc(
		map[string]string{"ANTHROPIC_KEY": "sk-test-anthropic"},
		8192, 512, remoteSrv.Client(),
	))

	updates := collectUpdates(t, assistant, job)
	completed := updates[len(updates)-1].GetRunCompleted()
	if completed == nil || completed.GetContent() != "Remote specialist answer" {
		t.Fatalf("updates = %+v, want completed remote specialist answer", updates)
	}
	if gotAuth != "Bearer sk-test-anthropic" {
		t.Fatalf("Authorization = %q, want Bearer sk-test-anthropic", gotAuth)
	}
	if !strings.Contains(capturedBody, "You are Cloud Analyst.") ||
		strings.Contains(capturedBody, "SECRET_TURING_PERSONA") ||
		strings.Contains(capturedBody, "SECRET_USER_PROFILE") {
		t.Fatalf("captured remote model request violated specialist isolation: %s", capturedBody)
	}
}

func TestValidateEgressDecisionRemoteSpecialistWithMemoryToolsSelected(t *testing.T) {
	skillFP, err := backendegress.SkillSnapshotFingerprint(nil)
	if err != nil {
		t.Fatal(err)
	}
	job := &turingv1.AgentJob{
		ModelProvider:        turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
		Model:                "claude-sonnet-4-5",
		SelectedTools:        []string{"memory/memory.search"},
		EnforceSelectedTools: true,
		SkipAutomaticRecall:  true,
		PinnedPersona:        &turingv1.PinnedPersonaSnapshot{Withheld: true},
		PinnedProfile:        &turingv1.PinnedProfileSnapshot{Withheld: true},
		AgentProfile:         &turingv1.AgentProfileSnapshot{ProfileId: "analyst", Revision: "r1", Instructions: "Analyze"},
		ExternalAgent: &turingv1.ExternalAgentTarget{
			AgentId: "agent_claude", DisplayName: "Claude", BaseUrl: "https://api.anthropic.com/v1", CredentialRef: "ANTHROPIC_KEY",
		},
		EgressDecision: &turingv1.RunEgressDecision{
			DecisionId:                "egress_mem",
			Version:                   int32(backendegress.DecisionVersion),
			Provider:                  turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
			Model:                     "claude-sonnet-4-5",
			Endpoint:                  "https://api.anthropic.com/v1",
			EndpointHost:              "api.anthropic.com",
			ExternalAgentId:           "agent_claude",
			ExternalCredentialRefHash: backendegress.HashCredentialReference("ANTHROPIC_KEY"),
			ChallengeFingerprint:      "fp",
			RequestDigest:             "dig",
			SkillSnapshotFingerprint:  skillFP,
			MemoryProfileApplicable:   true,
			ConsentGrantedAt:          timestamppb.Now(),
			SelectedTools:             []string{"memory/memory.search"},
			DataCategories: []turingv1.EgressDataCategory{
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CURRENT_MESSAGE,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_MEMORY_PROFILE,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_SCHEMAS,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS,
			},
		},
	}
	bindRuntimeMemory(job)
	if err := validateEgressDecisionShape(job); err != nil {
		t.Fatalf("remote specialist with memory tool rejected: %v", err)
	}
}

type fakeA2ARPC struct {
	lastReq *turingv1.CallA2AToolRequest
}

func (f *fakeA2ARPC) ListA2ATools(context.Context) (*turingv1.ListA2AToolsResponse, error) {
	schema, _ := structpb.NewStruct(map[string]any{
		"type":       "object",
		"required":   []any{"message"},
		"properties": map[string]any{"message": map[string]any{"type": "string"}},
	})
	return &turingv1.ListA2AToolsResponse{
		Tools: []*turingv1.A2AToolDescriptor{{
			ToolName:    "a2a.weather",
			Description: "Peer weather tool",
			Schema:      schema,
			Policy:      turingv1.ToolPolicy_TOOL_POLICY_SAFE,
			PeerId:      "a2a_1",
			PeerName:    "weather",
		}},
	}, nil
}

func (f *fakeA2ARPC) CallA2ATool(_ context.Context, req *turingv1.CallA2AToolRequest) (*turingv1.CallA2AToolResponse, error) {
	f.lastReq = req
	result, _ := structpb.NewStruct(map[string]any{"peer": "weather", "state": "completed", "content": "Sunny 72F"})
	return &turingv1.CallA2AToolResponse{Result: result}, nil
}

func TestGeneralAssistantDiscoversAndCallsA2AToolWithAttemptFencing(t *testing.T) {
	rpc := &fakeA2ARPC{}
	callCount := 0
	provider := &callbackProvider{stream: func(_ context.Context, req llm.ChatRequest) []llm.StreamEvent {
		callCount++
		if callCount == 1 {
			return []llm.StreamEvent{
				{Type: "tool_call", ToolCalls: []llm.ToolCall{{
					ID: "tc_a2a_1", Name: "a2a.weather", Arguments: map[string]any{"message": "Forecast?"},
				}}},
				{Type: "completed", FinishReason: "tool_calls"},
			}
		}
		return []llm.StreamEvent{
			{Type: "delta", Text: "It is Sunny 72F."},
			{Type: "completed", FinishReason: "stop"},
		}
	}}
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
		map[turingv1.ModelProvider]llm.Provider{turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA: provider},
		fakeMessageClient{},
		&GeneralAssistantTools{
			Runner: runner,
			A2ATools: func(context.Context) (ToolLister, error) {
				return mcp.NewA2AClient(rpc), nil
			},
		},
	)
	job := testJob()
	job.AssignmentAttemptId = "attempt_a2a_99"
	job.SelectedTools = []string{"a2a/a2a.weather"}
	job.EnforceSelectedTools = true

	updates := collectUpdates(t, assistant, job)
	if updates[len(updates)-1].GetRunCompleted() == nil {
		t.Fatalf("expected run completed, got %+v", updates[len(updates)-1])
	}
	if rpc.lastReq == nil || rpc.lastReq.GetAssignmentAttemptId() != "attempt_a2a_99" ||
		rpc.lastReq.GetToolCallId() != "tc_a2a_1" || rpc.lastReq.GetToolName() != "a2a.weather" {
		t.Fatalf("CallA2ATool req = %+v, want fenced attempt_a2a_99 + tc_a2a_1", rpc.lastReq)
	}
}

type callbackProvider struct {
	stream func(context.Context, llm.ChatRequest) []llm.StreamEvent
}

func (*callbackProvider) ID() string               { return "ollama" }
func (*callbackProvider) ContextWindowTokens() int { return llm.DefaultContextWindowTokens }
func (*callbackProvider) MaxOutputTokens() int     { return llm.DefaultMaxOutputTokens }
func (*callbackProvider) EstimateRequestTokens(req llm.ChatRequest) (int, error) {
	return estimateTestProviderRequest(req)
}

func (p *callbackProvider) StreamChat(ctx context.Context, req llm.ChatRequest) (<-chan llm.StreamEvent, error) {
	ch := make(chan llm.StreamEvent, 8)
	for _, ev := range p.stream(ctx, req) {
		ch <- ev
	}
	close(ch)
	return ch, nil
}
