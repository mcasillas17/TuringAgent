package runtime

import (
	"context"
	"slices"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/status"
)

func TestDecodeWorkerCapabilitiesSupportsDistinctLocalEngineIDsOnSameModel(t *testing.T) {
	caps := &turingv1.WorkerCapabilities{
		AgentIds:             []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
		MaxConcurrentRuns:    2,
		DefaultLocalEngineId: "ds4",
		Models: []*turingv1.ModelCapability{
			{
				Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
				Model:            "deepseek-chat",
				MaxContextTokens: 65536,
				Engine:           "ds4",
				EngineId:         "ds4",
				EngineKind:       turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_DS4,
			},
			{
				Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
				Model:            "deepseek-chat",
				MaxContextTokens: 32768,
				Engine:           "Ollama",
				EngineId:         "ollama",
				EngineKind:       turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_OLLAMA,
			},
		},
	}
	decoded, _, err := decodeWorkerCapabilities(caps)
	if err != nil {
		t.Fatalf("decodeWorkerCapabilities rejected distinct local engines on same model: %v", err)
	}
	if len(decoded.models) != 2 || decoded.defaultLocalEngineID != "ds4" {
		t.Fatalf("decoded = %+v", decoded)
	}

	// Duplicate (provider, engine_id, model) must still be rejected.
	dup := &turingv1.WorkerCapabilities{
		AgentIds:          []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
		MaxConcurrentRuns: 1,
		Models: []*turingv1.ModelCapability{
			{Provider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA, Model: "m", EngineId: "ds4", EngineKind: turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_DS4},
			{Provider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA, Model: "m", EngineId: "ds4", EngineKind: turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_DS4},
		},
	}
	if _, _, err := decodeWorkerCapabilities(dup); err == nil {
		t.Fatal("duplicate (provider, engine_id, model) was accepted")
	}

	// Local engine metadata on remote provider must be rejected.
	remoteWithEngine := &turingv1.WorkerCapabilities{
		AgentIds:          []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
		MaxConcurrentRuns: 1,
		Models: []*turingv1.ModelCapability{
			{Provider: turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE, Model: "gpt-4o-mini", EngineId: "ds4"},
		},
	}
	if _, _, err := decodeWorkerCapabilities(remoteWithEngine); err == nil {
		t.Fatal("local engine metadata on remote provider was accepted")
	}
}

func TestMultiLocalEnginesCapabilitiesRoutingAndDefaults(t *testing.T) {
	h := newHarness(t)

	// No worker connected yet: first-class stubs still appear as unavailable.
	offline := h.service.LocalEngines()
	if len(offline) != 2 || offline[0].GetEngineId() != "ollama" || offline[1].GetEngineId() != "ds4" ||
		offline[0].GetAvailable() || offline[1].GetAvailable() || h.service.DefaultLocalEngineID() != "" {
		t.Fatalf("offline LocalEngines = %+v default=%q", offline, h.service.DefaultLocalEngineID())
	}

	// Connect worker serving BOTH ds4 (default) and ollama simultaneously.
	workerCaps := &turingv1.WorkerCapabilities{
		AgentIds:             []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
		MaxConcurrentRuns:    2,
		DefaultLocalEngineId: "ds4",
		Models: []*turingv1.ModelCapability{
			{
				Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
				Model:            "deepseek-chat",
				MaxContextTokens: 65536,
				Engine:           "ds4",
				EngineId:         "ds4",
				EngineKind:       turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_DS4,
				SupportsVision:   true,
			},
			{
				Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
				Model:            "qwen2.5:7b",
				MaxContextTokens: 32768,
				Engine:           "Ollama",
				EngineId:         "ollama",
				EngineKind:       turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_OLLAMA,
			},
		},
	}
	stream := connectWorkerCapabilities(t, h, "worker-multi-local", "reg-multi-local", workerCaps)
	defer func() { _ = stream.CloseSend() }()

	if got := h.service.DefaultLocalEngineID(); got != "ds4" {
		t.Fatalf("DefaultLocalEngineID = %q, want ds4", got)
	}
	engines := h.service.LocalEngines()
	if len(engines) != 2 {
		t.Fatalf("len(LocalEngines) = %d, want 2", len(engines))
	}
	// Default engine ("ds4") sorts first.
	if engines[0].GetEngineId() != "ds4" || !engines[0].GetIsDefault() || !engines[0].GetAvailable() ||
		engines[0].GetDisplayName() != "DS4" || engines[0].GetModel() != "deepseek-chat" || !engines[0].GetSupportsVision() {
		t.Fatalf("engines[0] = %+v", engines[0])
	}
	if engines[1].GetEngineId() != "ollama" || engines[1].GetIsDefault() || !engines[1].GetAvailable() ||
		engines[1].GetDisplayName() != "Ollama" || engines[1].GetModel() != "qwen2.5:7b" {
		t.Fatalf("engines[1] = %+v", engines[1])
	}

	// Default model resolution prefers the default local engine ("ds4") when
	// localEngineID is empty, and respects explicit engine IDs.
	if got := h.service.RoutableDefaultModel("ollama", "qwen2.5:7b"); got != "deepseek-chat" {
		t.Fatalf("RoutableDefaultModel(default=ds4) = %q, want deepseek-chat", got)
	}
	if got := h.service.RoutableDefaultModelForEngine("ollama", "ollama", "qwen2.5:7b"); got != "qwen2.5:7b" {
		t.Fatalf("RoutableDefaultModelForEngine(ollama) = %q, want qwen2.5:7b", got)
	}
	if got := h.service.RoutableDefaultModelForEngine("ollama", "ds4", "qwen2.5:7b"); got != "deepseek-chat" {
		t.Fatalf("RoutableDefaultModelForEngine(ds4) = %q, want deepseek-chat", got)
	}

	// ValidateRouting accepts matching engine+model and rejects missing engine
	// with ROUTING_REQUIREMENT_KIND_LOCAL_ENGINE.
	if err := h.service.ValidateRouting(context.Background(), repository.RoutingRequirements{
		AgentID: "general_assistant", ModelProvider: "ollama", LocalEngineID: "ds4", Model: "deepseek-chat",
	}); err != nil {
		t.Fatalf("ValidateRouting(ds4): %v", err)
	}
	err := h.service.ValidateRouting(context.Background(), repository.RoutingRequirements{
		AgentID: "general_assistant", ModelProvider: "ollama", LocalEngineID: "openai", Model: "custom",
	})
	if err == nil {
		t.Fatal("ValidateRouting(unavailable openai) succeeded, want error")
	}
	detail := routingDetail(err)
	if detail == nil || detail.GetKind() != turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_LOCAL_ENGINE ||
		detail.GetRequested() != "openai" || !slices.Equal(detail.GetAvailable(), []string{"ds4", "ollama"}) {
		t.Fatalf("routing detail = %+v (err=%v), want LOCAL_ENGINE openai available=[ds4 ollama]", detail, status.Convert(err))
	}

	// Mismatched model on valid engine reports ROUTING_REQUIREMENT_KIND_MODEL.
	err = h.service.ValidateRouting(context.Background(), repository.RoutingRequirements{
		AgentID: "general_assistant", ModelProvider: "ollama", LocalEngineID: "ds4", Model: "qwen2.5:7b",
	})
	detail = routingDetail(err)
	if detail == nil || detail.GetKind() != turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_MODEL {
		t.Fatalf("mismatched model detail = %+v, want MODEL", detail)
	}

	// Empty LocalEngineID must NOT match a sidecar engine's model ("qwen2.5:7b"
	// lives on sidecar "ollama", while default engine is "ds4").
	err = h.service.ValidateRouting(context.Background(), repository.RoutingRequirements{
		AgentID: "general_assistant", ModelProvider: "ollama", LocalEngineID: "", Model: "qwen2.5:7b",
	})
	detail = routingDetail(err)
	if detail == nil || detail.GetKind() != turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_MODEL {
		t.Fatalf("unpinned sidecar model detail = %+v, want MODEL refusal", detail)
	}

	// Second worker declaring default "ollama": DefaultLocalEngineID resolves
	// deterministically (lexicographically "ds4" < "ollama").
	secondStream := connectWorkerCapabilities(t, h, "worker-second", "reg-second", &turingv1.WorkerCapabilities{
		AgentIds:             []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
		MaxConcurrentRuns:    1,
		DefaultLocalEngineId: "ollama",
		Models: []*turingv1.ModelCapability{{
			Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:            "qwen2.5:7b",
			MaxContextTokens: 32768,
			Engine:           "Ollama",
			EngineId:         "ollama",
			EngineKind:       turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_OLLAMA,
		}},
	})
	defer func() { _ = secondStream.CloseSend() }()
	if got := h.service.DefaultLocalEngineID(); got != "ds4" {
		t.Fatalf("DefaultLocalEngineID with two workers = %q, want deterministic ds4", got)
	}
}
