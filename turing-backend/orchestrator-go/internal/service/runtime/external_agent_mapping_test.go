package runtime

import (
	"reflect"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

// mapJob is the only place the destination crosses from storage into the
// message the worker receives. Without a test here, dropping one line would
// silently answer every routed conversation locally while the rest of the
// suite stays green — which is the worst possible failure for this feature,
// because the user was told their message went elsewhere.
func TestMapJobCarriesTheRoutedAgentToTheWorker(t *testing.T) {
	job := mapJob(repository.Job{
		JobID:     "job_1",
		RunID:     "run_1",
		SessionID: "sess_1",
		UserText:  "hello",
		ExternalAgent: &repository.ExternalAgentTarget{
			AgentID:             "agent_claude",
			DisplayName:         "Claude",
			BaseURL:             "https://api.anthropic.com/v1",
			CredentialRef:       "claude",
			Provider:            "anthropic",
			WireProtocol:        "anthropic_messages",
			ContextWindowTokens: 200000,
			MaxOutputTokens:     8192,
		},
		EgressDecision: &repository.RunEgressDecision{
			DecisionID: "egress_1", Version: repository.RunEgressDecisionVersion, Provider: "openai_compatible",
			Model: "claude-sonnet-4", Endpoint: "https://api.anthropic.com/v1",
			EndpointHost: "api.anthropic.com",
			DataCategories: []string{
				"EGRESS_DATA_CATEGORY_CURRENT_MESSAGE",
				"EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY",
			},
			SelectedTools:             []string{"system/system.time"},
			ConsentGrantedAt:          "2026-08-20T01:02:03.000000000Z",
			ChallengeFingerprint:      "fingerprint_1",
			RequestDigest:             "request_digest_1",
			ExternalCredentialRefHash: "credential-ref-hash",
		},
		SelectedTools: []string{"system/system.time"},
	})

	target := job.GetExternalAgent()
	if target == nil {
		t.Fatal("external agent = nil, want the routed destination")
	}
	if target.GetDisplayName() != "Claude" ||
		target.GetAgentId() != "agent_claude" ||
		target.GetBaseUrl() != "https://api.anthropic.com/v1" ||
		target.GetCredentialRef() != "claude" ||
		target.GetProvider() != turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_ANTHROPIC ||
		target.GetWireProtocol() != turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_ANTHROPIC_MESSAGES ||
		target.GetContextWindowTokens() != 200000 ||
		target.GetMaxOutputTokens() != 8192 {
		t.Fatalf("target = %+v, want the routed agent verbatim", target)
	}
	decision := job.GetEgressDecision()
	if decision.GetDecisionId() != "egress_1" ||
		decision.GetProvider() != turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE ||
		decision.GetEndpoint() != "https://api.anthropic.com/v1" ||
		!reflect.DeepEqual(job.GetSelectedTools(), []string{"system/system.time"}) {
		t.Fatalf("egress mapping = decision %+v tools %v", decision, job.GetSelectedTools())
	}
}

// Legacy queued jobs predate provider, wireProtocol, and token budget fields on
// ExternalAgentTarget. Empty strings must map to UNSPECIFIED rather than AUTO
// so the worker can distinguish an unset legacy job from an explicit AUTO job.
func TestMapJobLeavesLegacyExternalAgentTargetFieldsUnspecified(t *testing.T) {
	job := mapJob(repository.Job{
		JobID: "job_legacy",
		ExternalAgent: &repository.ExternalAgentTarget{
			AgentID:       "agent_legacy",
			DisplayName:   "Legacy",
			BaseURL:       "https://api.openai.com/v1",
			CredentialRef: "openai",
		},
	})

	target := job.GetExternalAgent()
	if target == nil {
		t.Fatal("external agent = nil, want legacy target")
	}
	if target.GetProvider() != turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_UNSPECIFIED ||
		target.GetWireProtocol() != turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_UNSPECIFIED ||
		target.GetContextWindowTokens() != 0 ||
		target.GetMaxOutputTokens() != 0 {
		t.Fatalf("legacy target = provider %v protocol %v context %d maxOutput %d, want UNSPECIFIED / UNSPECIFIED / 0 / 0",
			target.GetProvider(), target.GetWireProtocol(), target.GetContextWindowTokens(), target.GetMaxOutputTokens())
	}
}

func TestMapJobMapsEveryExternalAgentProviderAndWireProtocol(t *testing.T) {
	providerCases := []struct {
		raw  string
		want turingv1.ExternalAgentProvider
	}{
		{"anthropic", turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_ANTHROPIC},
		{"openai", turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_OPENAI},
		{"google", turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_GOOGLE},
		{"xai", turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_XAI},
		{"other", turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_OTHER},
		{"future", turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_UNSPECIFIED},
	}
	for _, tc := range providerCases {
		job := mapJob(repository.Job{
			ExternalAgent: &repository.ExternalAgentTarget{Provider: tc.raw},
		})
		if got := job.GetExternalAgent().GetProvider(); got != tc.want {
			t.Fatalf("provider %q mapped to %v, want %v", tc.raw, got, tc.want)
		}
	}

	protocolCases := []struct {
		raw  string
		want turingv1.ExternalAgentWireProtocol
	}{
		{"auto", turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_AUTO},
		{"openai_chat_completions", turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_CHAT_COMPLETIONS},
		{"openai_responses", turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_RESPONSES},
		{"anthropic_messages", turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_ANTHROPIC_MESSAGES},
		{"google_gemini", turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_GOOGLE_GEMINI},
		{"future", turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_UNSPECIFIED},
	}
	for _, tc := range protocolCases {
		job := mapJob(repository.Job{
			ExternalAgent: &repository.ExternalAgentTarget{WireProtocol: tc.raw},
		})
		if got := job.GetExternalAgent().GetWireProtocol(); got != tc.want {
			t.Fatalf("wire protocol %q mapped to %v, want %v", tc.raw, got, tc.want)
		}
	}
}

// nil must stay nil. An empty target would look like a routed run pointing at
// no endpoint, which fails worse than an unrouted one.
func TestMapJobSendsNoAgentForAnUnroutedConversation(t *testing.T) {
	job := mapJob(repository.Job{JobID: "job_1", UserText: "hello"})

	if job.GetExternalAgent() != nil {
		t.Fatalf("external agent = %+v, want nil", job.GetExternalAgent())
	}
}
