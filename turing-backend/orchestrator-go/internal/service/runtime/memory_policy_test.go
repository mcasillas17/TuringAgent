package runtime

import (
	"context"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestBeforeBeaconDeniesMemoryToolWhenRunMemoryPolicyDisablesBeliefTier(t *testing.T) {
	h := newHarness(t)
	h.seedPseudoTools(t)
	ctx := context.Background()

	session, err := h.repo.CreateSession(ctx, "No memory")
	if err != nil {
		t.Fatal(err)
	}
	f := false
	queued, err := h.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "hi", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "llama3.2",
		MemoryControl: &repository.MemoryControl{BeliefEnabled: &f},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.repo.MarkRunRunning(ctx, queued.RunID); err != nil {
		t.Fatal(err)
	}
	args, err := structpb.NewStruct(map[string]any{"query": "plans"})
	if err != nil {
		t.Fatal(err)
	}
	decision, err := h.service.handleToolBeacon(ctx, &turingv1.ToolCallBeacon{
		RunId: queued.RunID, TraceId: queued.TraceID, ToolCallId: "call_mem_disabled",
		AgentId:    turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ServerName: "memory", ToolName: "memory.search",
		Phase: turingv1.ToolCallPhase_TOOL_CALL_PHASE_BEFORE, Args: args,
	})
	if err != nil {
		t.Fatalf("handleToolBeacon: %v", err)
	}
	if decision.GetDecision() != turingv1.ToolPolicyDecision_DECISION_DENY ||
		decision.GetReason() != "memory_tier_disabled" {
		t.Fatalf("decision = %+v, want DENY memory_tier_disabled", decision)
	}
}

func TestBeforeBeaconAllowsAllowlistedReadOnlyMemoryToolForAutomation(t *testing.T) {
	h := newHarness(t)
	h.seedPseudoTools(t)
	ctx := context.Background()

	fire := h.fireAutomation(t, "Memory reader", []repository.AutomationTool{
		{ServerName: "memory", ToolName: "memory.search"},
	})
	decision, err := h.service.handleToolBeacon(ctx, automationToolBeacon(fire, "call_mem_ok",
		repository.AutomationTool{ServerName: "memory", ToolName: "memory.search"},
		map[string]any{"query": "plans"},
	))
	if err != nil {
		t.Fatalf("handleToolBeacon: %v", err)
	}
	if decision.GetDecision() != turingv1.ToolPolicyDecision_DECISION_ALLOW {
		t.Fatalf("decision = %+v, want ALLOW for allowlisted memory.search", decision)
	}
}
