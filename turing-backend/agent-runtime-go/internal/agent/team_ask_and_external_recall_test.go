package agent

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/tools"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestRuntimeAdvertisesOffersAndDispatchesTeamAskForSpecialists(t *testing.T) {
	askSchema, err := structpb.NewStruct(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"agent": map[string]any{"type": "string", "enum": []any{"helper"}},
			"task":  map[string]any{"type": "string"},
		},
		"required": []any{"agent", "task"},
	})
	if err != nil {
		t.Fatal(err)
	}
	team := &fakeTeam{descriptors: []*turingv1.TeamToolDescriptor{{
		ToolName:    "team.ask",
		Description: "Ask a peer specialist.",
		Policy:      turingv1.ToolPolicy_TOOL_POLICY_SAFE,
		Enabled:     true,
		Schema:      askSchema,
	}}}
	var beacons []*turingv1.ToolCallBeacon
	runner := &tools.Runner{
		PostBeacon: func(ctx context.Context, beacon *turingv1.ToolCallBeacon) (*turingv1.ToolPolicyDecision, error) {
			beacons = append(beacons, beacon)
			return allowToolCall(ctx, beacon)
		},
	}
	provider := &queuedProvider{responses: [][]llm.StreamEvent{
		{{
			Type: "tool_call",
			ToolCalls: []llm.ToolCall{{
				ID: "ask_call_1", Name: "team.ask",
				Arguments: map[string]any{"agent": "helper", "task": "Check clock"},
			}},
		}},
		finalAnswer(),
	}}
	toolset, _ := teamToolset(runner, team)
	assistant := NewGeneralAssistant(
		map[turingv1.ModelProvider]llm.Provider{turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA: provider},
		fakeMessageClient{},
		toolset,
	)

	// Worker advertises BOTH team/team.delegate and team/team.ask.
	advertised, err := assistant.AdvertisedTools(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	hasDelegate := slices.ContainsFunc(advertised, func(d *turingv1.DiscoveredTool) bool {
		return d.GetServerName() == "team" && d.GetToolName() == "team.delegate"
	})
	hasAsk := slices.ContainsFunc(advertised, func(d *turingv1.DiscoveredTool) bool {
		return d.GetServerName() == "team" && d.GetToolName() == "team.ask"
	})
	if !hasDelegate || !hasAsk {
		t.Fatalf("advertised delegate=%v ask=%v; want both true", hasDelegate, hasAsk)
	}

	// Specialist job carrying team/team.ask discovers and dispatches it via CallTeamTool.
	job := testJob()
	job.AgentProfile = &turingv1.AgentProfileSnapshot{ProfileId: "dev", DisplayName: "Dev", Instructions: "You are Dev."}
	job.EnforceSelectedTools = true
	job.SelectedTools = []string{"team/team.ask"}
	job.AssignmentAttemptId = "att_ask_1"

	updates := collectUpdates(t, assistant, job)
	if updates[len(updates)-1].GetRunCompleted() == nil {
		t.Fatalf("terminal = %+v, want completed", updates[len(updates)-1])
	}
	if len(team.calls) != 1 || team.calls[0].GetToolName() != "team.ask" ||
		team.calls[0].GetAssignmentAttemptId() != "att_ask_1" ||
		team.calls[0].GetToolCallId() != "ask_call_1" {
		t.Fatalf("CallTeamTool calls = %+v, want 1 team.ask call", team.calls)
	}
	if len(beacons) == 0 || beacons[0].GetServerName() != "team" || beacons[0].GetToolName() != "team.ask" {
		t.Fatalf("beacons = %+v, want team/team.ask beacon", beacons)
	}
}

func TestRuntimeExternalAgentRecallRequiresExplicitFlagAndDecisionBinding(t *testing.T) {
	skillFP, err := runtimeSkillSnapshotFingerprint(nil)
	if err != nil {
		t.Fatal(err)
	}
	memFP, err := backendegress.MemorySnapshotFingerprint(backendegress.MemorySnapshot{
		PersonaWithheld: true,
		ProfileWithheld: true,
	}.Canonical())
	if err != nil {
		t.Fatal(err)
	}

	buildJob := func(allowRecall bool, decisionRecall bool, includeRecallCategory bool) *turingv1.AgentJob {
		cats := []turingv1.EgressDataCategory{
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CURRENT_MESSAGE,
			turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY,
		}
		if includeRecallCategory {
			cats = append(cats, turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL)
		}
		return &turingv1.AgentJob{
			JobId:                     "job_ext_recall",
			RunId:                     "run_ext_recall",
			SessionId:                 "sess_ext_recall",
			UserMessageId:             "msg_u",
			AssistantMessageId:        "msg_a",
			AgentId:                   turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
			ModelProvider:             turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
			Model:                     "claude-sonnet-4-5",
			UserText:                  "What did we discuss earlier?",
			PinnedPersona:             &turingv1.PinnedPersonaSnapshot{Withheld: true},
			PinnedProfile:             &turingv1.PinnedProfileSnapshot{Withheld: true},
			MemorySnapshotFingerprint: memFP,
			AllowExternalAgentRecall:  allowRecall,
			ExternalAgent: &turingv1.ExternalAgentTarget{
				AgentId:       "agent_claude",
				DisplayName:   "Claude",
				BaseUrl:       "https://api.anthropic.com/v1",
				CredentialRef: "ANTHROPIC_KEY",
			},
			EgressDecision: &turingv1.RunEgressDecision{
				DecisionId:                "dec_ext_recall",
				Version:                   int32(backendegress.DecisionVersion),
				Provider:                  turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
				Model:                     "claude-sonnet-4-5",
				Endpoint:                  "https://api.anthropic.com/v1",
				EndpointHost:              "api.anthropic.com",
				ExternalAgentId:           "agent_claude",
				ExternalCredentialRefHash: backendegress.HashCredentialReference("ANTHROPIC_KEY"),
				DataCategories:            cats,
				ConsentGrantedAt:          timestamppb.New(time.Now().UTC()),
				ChallengeFingerprint:      "fp",
				RequestDigest:             "dig",
				SkillSnapshotFingerprint:  skillFP,
				MemorySnapshotFingerprint: memFP,
				RecallApplicable:          decisionRecall,
			},
		}
	}

	// 1. Valid opt-in: AllowExternalAgentRecall=true + decision RecallApplicable=true + category present -> passes!
	if err := validateEgressDecisionShape(buildJob(true, true, true)); err != nil {
		t.Fatalf("valid opt-in external recall rejected: %v", err)
	}

	// 2. Mismatched: AllowExternalAgentRecall=true without decision RecallApplicable -> FAILS CLOSED!
	if err := validateEgressDecisionShape(buildJob(true, false, false)); err == nil {
		t.Fatal("expected failure when AllowExternalAgentRecall=true but decision.RecallApplicable=false")
	}

	// 3. Mismatched: AllowExternalAgentRecall=true with RecallApplicable=true but missing category -> FAILS CLOSED!
	if err := validateEgressDecisionShape(buildJob(true, true, false)); err == nil || !strings.Contains(err.Error(), "CROSS_SESSION_RECALL") {
		t.Fatalf("expected missing CROSS_SESSION_RECALL error, got %v", err)
	}

	// 4. Default off: AllowExternalAgentRecall=false with decision.RecallApplicable=true -> FAILS CLOSED!
	if err := validateEgressDecisionShape(buildJob(false, true, true)); err == nil {
		t.Fatal("expected failure when AllowExternalAgentRecall=false but decision.RecallApplicable=true")
	}

	// 5. prepareRecallForRun returns non-nil ONLY when opt-in + decision both agree.
	recaller := &fakeRecaller{block: llm.ChatMessage{Role: "user", Content: "Recalled snippet"}, ok: true}
	assistant := NewGeneralAssistant(nil, fakeMessageClient{}, &GeneralAssistantTools{Recall: recaller})
	if fn := assistant.prepareRecallForRun(context.Background(), buildJob(false, false, false)); fn != nil {
		t.Fatal("expected nil recall for default external-agent job")
	}
	if fn := assistant.prepareRecallForRun(context.Background(), buildJob(true, false, false)); fn != nil {
		t.Fatal("expected nil recall when egress decision did not acknowledge recall")
	}
	if fn := assistant.prepareRecallForRun(context.Background(), buildJob(true, true, true)); fn == nil {
		t.Fatal("expected active recall for explicitly consented external-agent job")
	}
}
