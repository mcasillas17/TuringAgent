package agent

import (
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestValidateEgressDecisionShapeForWebhooks(t *testing.T) {
	skillFP, err := runtimeSkillSnapshotFingerprint(nil)
	if err != nil {
		t.Fatal(err)
	}
	baseJob := func(endpoints []*turingv1.WebhookEgressDestination, selected []string) *turingv1.AgentJob {
		job := &turingv1.AgentJob{
			ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:         "qwen2.5:7b",
			SelectedTools: selected,
		}
		memoryFP, memErr := runtimeMemorySnapshotFingerprint(job)
		if memErr != nil {
			t.Fatal(memErr)
		}
		job.MemorySnapshotFingerprint = memoryFP
		job.EgressDecision = &turingv1.RunEgressDecision{
			DecisionId:                "egress_1",
			Version:                   int32(backendegress.DecisionVersion),
			Provider:                  turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:                     "qwen2.5:7b",
			DataCategories:            []turingv1.EgressDataCategory{turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS, turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS},
			ConsentGrantedAt:          timestamppb.New(time.Now().UTC()),
			ChallengeFingerprint:      "sha256:challenge",
			SelectedTools:             selected,
			SkillSnapshotFingerprint:  skillFP,
			MemorySnapshotFingerprint: memoryFP,
			RequestDigest:             "sha256:request",
			WebhookEndpoints:          endpoints,
		}
		return job
	}

	valid := baseJob([]*turingv1.WebhookEgressDestination{{
		WebhookId:    "wh_1",
		Name:         "grok_bot",
		DisplayName:  "Grok Bot",
		Endpoint:     "https://api.x.ai/v1/routines/rt_1/trigger",
		EndpointHost: "api.x.ai",
		Tools:        []string{"webhooks.trigger"},
	}}, []string{"webhooks/webhooks.trigger"})
	if err := validateEgressDecisionShape(valid); err != nil {
		t.Fatalf("valid webhook decision rejected: %v", err)
	}

	httpLoopback := baseJob([]*turingv1.WebhookEgressDestination{{
		WebhookId:    "wh_2",
		Name:         "bad_http",
		DisplayName:  "Bad HTTP",
		Endpoint:     "http://127.0.0.1:8080/trigger",
		EndpointHost: "127.0.0.1:8080",
		Tools:        []string{"webhooks.trigger"},
	}}, []string{"webhooks/webhooks.trigger"})
	if err := validateEgressDecisionShape(httpLoopback); err == nil {
		t.Fatal("expected HTTP loopback webhook endpoint to be rejected")
	}

	unselected := baseJob([]*turingv1.WebhookEgressDestination{{
		WebhookId:    "wh_3",
		Name:         "grok_bot",
		DisplayName:  "Grok Bot",
		Endpoint:     "https://api.x.ai/v1/routines/rt_1/trigger",
		EndpointHost: "api.x.ai",
		Tools:        []string{"webhooks.trigger"},
	}}, []string{"system/system.time"})
	if err := validateEgressDecisionShape(unselected); err == nil {
		t.Fatal("expected webhook destination with unselected tool to be rejected")
	}
}
