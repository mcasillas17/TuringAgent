package chat

import (
	"context"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestWebhookEgressDisclosureAndConsentBinding(t *testing.T) {
	h := newHarness(t)
	capabilities := defaultChatWorkerCapabilities(false)
	capabilities.Tools = append(capabilities.Tools, &turingv1.DiscoveredTool{
		ServerName: "webhooks", ToolName: "webhooks.trigger", Schema: &structpb.Struct{},
	})
	worker := connectChatTestWorker(t, h, capabilities)
	defer func() { _ = worker.CloseSend() }()

	if _, err := h.repo.CreateOutboundWebhook(context.Background(), repository.NewOutboundWebhook{
		WebhookID:            "wh_chat_1",
		Name:                 "grok_routine",
		DisplayName:          "Grok Daily",
		Endpoint:             "https://api.x.ai/v1/routines/rt_1/trigger",
		AuthMode:             repository.WebhookAuthModeBearer,
		CredentialCiphertext: []byte{1, 2, 3, 4, 5, 6},
		CredentialHint:       "••••••••1234",
		GrantedScopes:        []string{"Send JSON payloads via HTTPS POST"},
	}); err != nil {
		t.Fatal(err)
	}

	sessionID := h.createSession(t)
	// Unconsented local run with active webhook tool is refused.
	stream, err := h.chatClient.SendMessage(h.clientContext(), &turingv1.SendMessageRequest{
		SessionId:      sessionID,
		Content:        "trigger grok",
		ContentType:    "text",
		AgentId:        turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:          "llama3.2",
		IdempotencyKey: "webhook_unconsented",
		RequestedTools: []string{"webhooks/webhooks.trigger"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := stream.Recv(); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("unconsented webhook send = %v, want FailedPrecondition", err)
	}

	// PrepareRemoteEgress discloses the webhook destination and required categories.
	prepared, err := h.chatClient.PrepareRemoteEgress(h.clientContext(), &turingv1.PrepareRemoteEgressRequest{
		SessionId:      sessionID,
		Content:        "trigger grok",
		ContentType:    "text",
		AgentId:        turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:          "llama3.2",
		IdempotencyKey: "webhook_consented",
		RequestedTools: []string{"webhooks/webhooks.trigger"},
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress: %v", err)
	}
	disclosure := prepared.GetDisclosure()
	if disclosure == nil || len(disclosure.GetWebhookEndpoints()) != 1 {
		t.Fatalf("disclosure = %+v, want 1 webhook endpoint", disclosure)
	}
	wh := disclosure.GetWebhookEndpoints()[0]
	if wh.GetWebhookId() != "wh_chat_1" || wh.GetName() != "grok_routine" || wh.GetEndpointHost() != "api.x.ai" {
		t.Fatalf("unexpected webhook disclosure: %+v", wh)
	}

	// Consented send enqueues and persists the webhook egress decision.
	consentedStream, err := h.chatClient.SendMessage(h.clientContext(), &turingv1.SendMessageRequest{
		SessionId:      sessionID,
		Content:        "trigger grok",
		ContentType:    "text",
		AgentId:        turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:          "llama3.2",
		IdempotencyKey: "webhook_consented",
		RequestedTools: []string{"webhooks/webhooks.trigger"},
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  disclosure.GetChallenge(),
			AcknowledgedDataCategories: disclosure.GetDataCategories(),
			Acknowledged:               true,
		},
	})
	if err != nil {
		t.Fatalf("SendMessage(consented): %v", err)
	}
	first, err := consentedStream.Recv()
	if err != nil {
		t.Fatalf("Recv RunQueued: %v", err)
	}
	runID := first.GetRunId()
	allowed, err := h.repo.RunAllowsWebhook(context.Background(), runID, "wh_chat_1", "https://api.x.ai/v1/routines/rt_1/trigger", "webhooks.trigger")
	if err != nil || !allowed {
		t.Fatalf("RunAllowsWebhook = %v, %v; want true", allowed, err)
	}
}
