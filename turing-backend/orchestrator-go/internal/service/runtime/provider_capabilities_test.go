package runtime

import (
	"context"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestPROV002PreEnqueueValidationRejectsUnsupportedCapabilitiesBeforePersistence(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)

	// Register a worker whose model is text-only, no tool calling, no reasoning,
	// 8192 context, 1024 max output.
	registerWorkerCapabilities(t, h, "worker-cap-1", "reg-cap-1", &turingv1.WorkerCapabilities{
		Models: []*turingv1.ModelCapability{{
			Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:            "tiny-text",
			MaxContextTokens: 8192,
			Capabilities: &turingv1.ProviderCapabilityRecord{
				Version:             1,
				Source:              turingv1.CapabilitySource_CAPABILITY_SOURCE_DISCOVERED,
				ContextWindowTokens: 8192,
				MaxOutputTokens:     1024,
				SupportedModalities: []turingv1.ModelModality{turingv1.ModelModality_MODEL_MODALITY_TEXT},
				SupportsTools:       false,
				SupportsNativeUsage: true,
				Reasoning:           &turingv1.ReasoningCapability{Supported: false},
			},
		}},
		AgentIds:          []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
		Tools:             []*turingv1.DiscoveredTool{{ServerName: "system", ToolName: "system.time", Schema: &structpb.Struct{}}},
		MaxConcurrentRuns: 1,
	})

	sess, err := h.repo.CreateSession(ctx, "cap-test")
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		mutate   func(*repository.EnqueueUserMessageInput)
		wantKind turingv1.RoutingRequirementKind
	}{
		{
			name: "unsupported vision modality",
			mutate: func(in *repository.EnqueueUserMessageInput) {
				in.RequiredModalities = []string{repository.ModalityVision}
			},
			wantKind: turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_MODALITY,
		},
		{
			name: "unsupported tool calling",
			mutate: func(in *repository.EnqueueUserMessageInput) {
				in.RequestedTools = []string{"system/system.time"}
			},
			wantKind: turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_TOOL_CALLING,
		},
		{
			name: "unsupported reasoning effort",
			mutate: func(in *repository.EnqueueUserMessageInput) {
				in.ReasoningEffort = repository.ReasoningEffortHigh
			},
			wantKind: turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_REASONING,
		},
		{
			name: "unsupported max output tokens",
			mutate: func(in *repository.EnqueueUserMessageInput) {
				in.RequiredMaxOutputTokens = 2048
			},
			wantKind: turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_MAX_OUTPUT,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := repository.EnqueueUserMessageInput{
				SessionID:           sess.SessionID,
				Content:             "hello",
				AgentID:             "general_assistant",
				ModelProvider:       "ollama",
				Model:               "tiny-text",
				ValidateRouting:     h.service.ValidateRouting,
				ResolveCapabilities: h.service.ResolveRouteCapabilities,
			}
			tc.mutate(&in)
			_, err := h.repo.EnqueueUserMessage(ctx, in)
			if err == nil {
				t.Fatalf("expected pre-enqueue failure for %s", tc.name)
			}
			if status.Code(err) != codes.FailedPrecondition {
				t.Fatalf("code = %v, want FailedPrecondition (err=%v)", status.Code(err), err)
			}
			detail := routingUnavailableDetail(t, err)
			if detail.GetKind() != tc.wantKind {
				t.Fatalf("detail.Kind = %v, want %v", detail.GetKind(), tc.wantKind)
			}
		})
	}

	// Zero messages or runs were persisted because every failure happened before enqueue.
	msgs, err := h.repo.ListMessages(ctx, sess.SessionID, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 0 {
		t.Fatalf("expected 0 persisted messages after failed pre-enqueue checks, got %d", len(msgs))
	}
}

func TestPROV002FrozenCapabilitySnapshotSurvivesLaterCapabilityRefresh(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)

	registerWorkerCapabilities(t, h, "worker-freeze-1", "reg-freeze-1", &turingv1.WorkerCapabilities{
		Models: []*turingv1.ModelCapability{{
			Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:            "qwen2.5:7b",
			MaxContextTokens: 16384,
			Capabilities: &turingv1.ProviderCapabilityRecord{
				Version:             1,
				Source:              turingv1.CapabilitySource_CAPABILITY_SOURCE_DISCOVERED,
				ContextWindowTokens: 16384,
				MaxOutputTokens:     1024,
				SupportedModalities: []turingv1.ModelModality{
					turingv1.ModelModality_MODEL_MODALITY_TEXT,
					turingv1.ModelModality_MODEL_MODALITY_VISION,
				},
				SupportsTools:       true,
				SupportsNativeUsage: true,
				Reasoning: &turingv1.ReasoningCapability{
					Supported:        true,
					SupportedEfforts: []turingv1.ReasoningEffort{turingv1.ReasoningEffort_REASONING_EFFORT_LOW},
				},
			},
		}},
		AgentIds:          []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
		MaxConcurrentRuns: 1,
	})

	sess, err := h.repo.CreateSession(ctx, "freeze-test")
	if err != nil {
		t.Fatal(err)
	}
	enqueued, err := h.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:           sess.SessionID,
		Content:             "frozen run",
		AgentID:             "general_assistant",
		ModelProvider:       "ollama",
		Model:               "qwen2.5:7b",
		RequiredModalities:  []string{repository.ModalityVision},
		ReasoningEffort:     repository.ReasoningEffortLow,
		ValidateRouting:     h.service.ValidateRouting,
		ResolveCapabilities: h.service.ResolveRouteCapabilities,
	})
	if err != nil {
		t.Fatalf("EnqueueUserMessage failed: %v", err)
	}

	worker := h.service.registeredWorker("worker-freeze-1")
	if worker == nil {
		t.Fatal("worker-freeze-1 not registered")
	}

	// Simulate a later worker capability refresh raising context/output limits
	// and changing source to config while the job is still queued.
	if err := h.service.replaceWorkerCapabilities(ctx, "worker-freeze-1", worker, &turingv1.RuntimeWorkerCapabilitiesUpdated{
		WorkerId:       "worker-freeze-1",
		RegistrationId: worker.registrationID,
		Capabilities: &turingv1.WorkerCapabilities{
			Models: []*turingv1.ModelCapability{{
				Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
				Model:            "qwen2.5:7b",
				MaxContextTokens: 65536,
				Capabilities: &turingv1.ProviderCapabilityRecord{
					Version:             1,
					Source:              turingv1.CapabilitySource_CAPABILITY_SOURCE_CONFIG,
					ContextWindowTokens: 65536,
					MaxOutputTokens:     4096,
					SupportedModalities: []turingv1.ModelModality{
						turingv1.ModelModality_MODEL_MODALITY_TEXT,
						turingv1.ModelModality_MODEL_MODALITY_VISION,
					},
					SupportsTools:       true,
					SupportsNativeUsage: true,
					Reasoning: &turingv1.ReasoningCapability{
						Supported:        true,
						SupportedEfforts: []turingv1.ReasoningEffort{turingv1.ReasoningEffort_REASONING_EFFORT_LOW, turingv1.ReasoningEffort_REASONING_EFFORT_HIGH},
					},
				},
			}},
			AgentIds:          []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
			MaxConcurrentRuns: 1,
		},
	}); err != nil {
		t.Fatalf("replaceWorkerCapabilities failed: %v", err)
	}

	// Claiming the queued job delivers the EXACT frozen capability snapshot from
	// enqueue (16384/1024/discovered), NOT the refreshed 65536/4096/config one.
	claimed, err := h.repo.ClaimNextCompatibleJobWithLimit(
		ctx,
		"general_assistant",
		"worker-freeze-1",
		1,
		h.service.dispatch.LeaseDuration,
		repositoryRoutingCapabilities(worker.capabilities),
		func(route repository.RoutingRequirements) bool {
			return workerCapabilitiesSupportRoute(worker.capabilities, route)
		},
	)
	if err != nil {
		t.Fatalf("claim failed: %v", err)
	}
	if claimed.RunID != enqueued.RunID {
		t.Fatalf("claimed run %q, want %q", claimed.RunID, enqueued.RunID)
	}
	if claimed.FrozenCapabilities == nil {
		t.Fatal("expected FrozenCapabilities on claimed job")
	}
	if claimed.FrozenCapabilities.ContextWindowTokens != 16384 ||
		claimed.FrozenCapabilities.MaxOutputTokens != 1024 ||
		claimed.FrozenCapabilities.Source != repository.CapabilitySourceDiscovered {
		t.Fatalf("frozen capabilities were mutated by refresh: %+v", claimed.FrozenCapabilities)
	}
	protoJob := mapJob(claimed)
	if protoJob.GetFrozenCapabilities().GetContextWindowTokens() != 16384 ||
		protoJob.GetFrozenCapabilities().GetMaxOutputTokens() != 1024 ||
		protoJob.GetReasoningEffort() != turingv1.ReasoningEffort_REASONING_EFFORT_LOW {
		t.Fatalf("mapped AgentJob frozen capabilities mismatch: caps=%+v effort=%v",
			protoJob.GetFrozenCapabilities(), protoJob.GetReasoningEffort())
	}
}

func TestPROV002ExternalAgentPreEnqueueValidationAndFrozenCapabilities(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)

	registerWorkerCapabilities(t, h, "worker-ext-1", "reg-ext-1", &turingv1.WorkerCapabilities{
		AgentIds:                    []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
		ExternalAgentCredentialRefs: []string{"claude"},
		SupportsExternalAgents:      true,
		RemoteEgressDecisionVersion: int32(backendegress.DecisionVersion),
		MaxConcurrentRuns:           1,
	})

	ext, err := h.repo.CreateExternalAgent(ctx, repository.ExternalAgentInput{
		DisplayName:         "Claude Text Only",
		Provider:            "anthropic",
		BaseURL:             "https://api.anthropic.com",
		Model:               "claude-3-5-sonnet",
		CredentialRef:       "claude",
		WireProtocol:        "anthropic_messages",
		ContextWindowTokens: 100000,
		MaxOutputTokens:     4096,
		Capabilities: &repository.ProviderCapabilityRecord{
			Version:             1,
			Source:              repository.CapabilitySourceConfig,
			ContextWindowTokens: 100000,
			MaxOutputTokens:     4096,
			SupportedModalities: []string{repository.ModalityText},
			SupportsTools:       false,
			SupportsNativeUsage: true,
			Reasoning:           repository.ReasoningCapability{Supported: false},
		},
	})
	if err != nil {
		t.Fatalf("CreateExternalAgent: %v", err)
	}
	sess, err := h.repo.CreateSession(ctx, "ext-cap-test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.repo.SetSessionAgent(ctx, sess.SessionID, ext.AgentID); err != nil {
		t.Fatal(err)
	}

	// Unsupported vision modality fails BEFORE enqueue on the ExternalAgent route.
	_, err = h.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:           sess.SessionID,
		Content:             "look at image",
		AgentID:             "general_assistant",
		ModelProvider:       "ollama",
		Model:               "ignored",
		RequiredModalities:  []string{repository.ModalityVision},
		ValidateRouting:     h.service.ValidateRouting,
		ResolveCapabilities: h.service.ResolveRouteCapabilities,
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("code = %v, want FailedPrecondition (err=%v)", status.Code(err), err)
	}
	if detail := routingUnavailableDetail(t, err); detail.GetKind() != turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_MODALITY {
		t.Fatalf("kind = %v, want MODALITY", detail.GetKind())
	}

	// PROV-002: A supports_tools=false ExternalAgent MUST receive empty
	// EgressToolNames so plain-text chats succeed, while explicit RequestedTools
	// still fails pre-enqueue with TOOL_CALLING.
	effCaps := repository.EffectiveExternalAgentCapabilities(ext)
	extRoute := repository.RoutingRequirements{
		AgentID:                    "general_assistant",
		ModelProvider:              "openai_compatible",
		Model:                      ext.Model,
		ExternalAgent:              true,
		ExternalAgentCredentialRef: ext.CredentialRef,
		ExternalAgentCapabilities:  effCaps.Clone(),
	}
	if tools := h.service.EgressToolNames(extRoute); len(tools) != 0 {
		t.Fatalf("supports_tools=false ExternalAgent EgressToolNames = %v, want empty", tools)
	}
	if err := h.service.ValidateRouting(ctx, extRoute); err != nil {
		t.Fatalf("plain-text chat on supports_tools=false ExternalAgent should validate cleanly: %v", err)
	}

	// Editing an ExternalAgent without specifying capabilities preserves its
	// previously declared capabilities while synchronizing updated token limits.
	updated, err := h.repo.UpdateExternalAgent(ctx, ext.AgentID, repository.ExternalAgentInput{
		DisplayName:         "Claude Text Only Renamed",
		Provider:            ext.Provider,
		BaseURL:             ext.BaseURL,
		Model:               ext.Model,
		CredentialRef:       ext.CredentialRef,
		WireProtocol:        ext.WireProtocol,
		ContextWindowTokens: 64000,
		MaxOutputTokens:     2048,
	})
	if err != nil {
		t.Fatalf("UpdateExternalAgent: %v", err)
	}
	if updated.Capabilities == nil || updated.Capabilities.SupportsTools ||
		updated.Capabilities.ContextWindowTokens != 64000 || updated.Capabilities.MaxOutputTokens != 2048 {
		t.Fatalf("UpdateExternalAgent did not preserve/sync declared capabilities: %+v", updated.Capabilities)
	}

	// Clearing max_output_tokens to 0 (and lowering context_window_tokens below
	// the old max_output_tokens) must synchronize 0 cleanly without invalidating
	// or wiping declared Capabilities!
	clearedOne, err := h.repo.UpdateExternalAgent(ctx, ext.AgentID, repository.ExternalAgentInput{
		DisplayName:         updated.DisplayName,
		Provider:            ext.Provider,
		BaseURL:             ext.BaseURL,
		Model:               ext.Model,
		CredentialRef:       ext.CredentialRef,
		WireProtocol:        ext.WireProtocol,
		ContextWindowTokens: 1024,
		MaxOutputTokens:     0,
	})
	if err != nil {
		t.Fatalf("UpdateExternalAgent clear max_output_tokens: %v", err)
	}
	if clearedOne.Capabilities == nil || clearedOne.Capabilities.SupportsTools ||
		clearedOne.Capabilities.ContextWindowTokens != 1024 || clearedOne.Capabilities.MaxOutputTokens != 0 {
		t.Fatalf("clearing max_output_tokens left stale/wiped capabilities: %+v", clearedOne.Capabilities)
	}
	clearedBoth, err := h.repo.UpdateExternalAgent(ctx, ext.AgentID, repository.ExternalAgentInput{
		DisplayName:         updated.DisplayName,
		Provider:            ext.Provider,
		BaseURL:             ext.BaseURL,
		Model:               ext.Model,
		CredentialRef:       ext.CredentialRef,
		WireProtocol:        ext.WireProtocol,
		ContextWindowTokens: 0,
		MaxOutputTokens:     0,
	})
	if err != nil {
		t.Fatalf("UpdateExternalAgent clear both limits: %v", err)
	}
	if clearedBoth.Capabilities == nil || clearedBoth.Capabilities.SupportsTools ||
		clearedBoth.Capabilities.ContextWindowTokens != 0 || clearedBoth.Capabilities.MaxOutputTokens != 0 {
		t.Fatalf("clearing both limits left stale/wiped capabilities: %+v", clearedBoth.Capabilities)
	}
}

func TestPROV002MultiWorkerIntersectionAndAutomationCapabilityFreeze(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)

	emptySchema, err := structpb.NewStruct(map[string]any{"type": "object"})
	if err != nil {
		t.Fatal(err)
	}
	// Two workers serve the same local model with different capability ceilings;
	// ResolveRouteCapabilities must take their conservative intersection.
	registerWorkerCapabilities(t, h, "worker-cap-a", "reg-a", &turingv1.WorkerCapabilities{
		Models: []*turingv1.ModelCapability{{
			Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:            "qwen2.5:7b",
			MaxContextTokens: 32768,
			Capabilities: &turingv1.ProviderCapabilityRecord{
				Version:             1,
				Source:              turingv1.CapabilitySource_CAPABILITY_SOURCE_DISCOVERED,
				ContextWindowTokens: 32768,
				MaxOutputTokens:     4096,
				SupportedModalities: []turingv1.ModelModality{
					turingv1.ModelModality_MODEL_MODALITY_TEXT,
					turingv1.ModelModality_MODEL_MODALITY_VISION,
				},
				SupportsTools:       true,
				SupportsNativeUsage: true,
				Reasoning:           &turingv1.ReasoningCapability{Supported: true, SupportedEfforts: []turingv1.ReasoningEffort{turingv1.ReasoningEffort_REASONING_EFFORT_LOW, turingv1.ReasoningEffort_REASONING_EFFORT_HIGH}},
			},
		}},
		AgentIds:          []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
		Tools:             []*turingv1.DiscoveredTool{{ServerName: "system", ToolName: "system.time", Schema: emptySchema}},
		MaxConcurrentRuns: 1,
	})
	registerWorkerCapabilities(t, h, "worker-cap-b", "reg-b", &turingv1.WorkerCapabilities{
		Models: []*turingv1.ModelCapability{{
			Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:            "qwen2.5:7b",
			MaxContextTokens: 16384,
			Capabilities: &turingv1.ProviderCapabilityRecord{
				Version:             1,
				Source:              turingv1.CapabilitySource_CAPABILITY_SOURCE_CONFIG,
				ContextWindowTokens: 16384,
				MaxOutputTokens:     1024,
				SupportedModalities: []turingv1.ModelModality{turingv1.ModelModality_MODEL_MODALITY_TEXT},
				SupportsTools:       false,
				SupportsNativeUsage: true,
				Reasoning:           &turingv1.ReasoningCapability{Supported: false},
			},
		}},
		AgentIds:          []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
		Tools:             []*turingv1.DiscoveredTool{{ServerName: "system", ToolName: "system.time", Schema: emptySchema}},
		MaxConcurrentRuns: 1,
	})

	route := repository.RoutingRequirements{
		AgentID:       "general_assistant",
		ModelProvider: "ollama",
		Model:         "qwen2.5:7b",
	}
	inter := h.service.ResolveRouteCapabilities(route)
	if inter == nil || inter.ContextWindowTokens != 16384 || inter.MaxOutputTokens != 1024 ||
		inter.SupportsTools || inter.Reasoning.Supported || len(inter.SupportedModalities) != 1 {
		t.Fatalf("conservative intersection = %+v, want 16384/1024/tools=false/reasoning=false/[text]", inter)
	}
	if tools := h.service.EgressToolNames(route); len(tools) != 0 {
		t.Fatalf("intersection with supports_tools=false must yield empty EgressToolNames, got %v", tools)
	}

	// Automation enqueue path also freezes capabilities onto agent_runs & jobs.
	auto, err := h.repo.CreateAutomation(ctx, repository.AutomationInput{
		Name:     "Frozen caps auto",
		Prompt:   "Check status",
		Schedule: repository.Schedule{Kind: repository.ScheduleInterval, Interval: time.Hour},
		Enabled:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	fire, found, err := h.repo.ClaimDueAutomation(ctx, time.Now().UTC().Add(2*time.Hour), repository.AutomationRunDefaults{
		AgentID:             "general_assistant",
		ModelProvider:       "ollama",
		Model:               "qwen2.5:7b",
		ValidateRouting:     h.service.ValidateRouting,
		ResolveCapabilities: h.service.ResolveRouteCapabilities,
	})
	if err != nil || !found || fire.RunID == "" || fire.AutomationID != auto.AutomationID {
		t.Fatalf("ClaimDueAutomation = (%+v, %v, %v)", fire, found, err)
	}
	claimedAuto, err := h.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-cap-b", 1, time.Minute, nil, nil)
	if err != nil {
		t.Fatalf("claim automation job: %v", err)
	}
	if claimedAuto.RunID != fire.RunID || claimedAuto.FrozenCapabilities == nil ||
		claimedAuto.FrozenCapabilities.ContextWindowTokens != 16384 || claimedAuto.FrozenCapabilities.MaxOutputTokens != 1024 {
		t.Fatalf("automation job did not carry frozen capabilities snapshot: %+v", claimedAuto.FrozenCapabilities)
	}
}
