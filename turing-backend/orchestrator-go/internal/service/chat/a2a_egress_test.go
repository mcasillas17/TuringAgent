package chat

import (
	"context"
	"slices"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

func a2aEgressCapabilities() *turingv1.WorkerCapabilities {
	capabilities := defaultChatWorkerCapabilities(false)
	capabilities.Tools = append(capabilities.Tools, &turingv1.DiscoveredTool{
		ServerName: "a2a", ToolName: "a2a.weather", Schema: &structpb.Struct{},
	})
	return capabilities
}

func TestLocalRunWithA2APeerRequiresAndPersistsPerRunEgressConsent(t *testing.T) {
	h := newHarness(t)
	worker := connectChatTestWorker(t, h, a2aEgressCapabilities())
	defer func() { _ = worker.CloseSend() }()
	ctx := h.clientContext()

	peer, err := h.repo.CreateA2APeer(context.Background(), repository.A2APeerRecord{
		Name:            "weather",
		DisplayName:     "Weather Peer",
		BaseURL:         "https://weather.example",
		InterfaceURL:    "https://weather.example/v1",
		EndpointHost:    "weather.example",
		ProtocolVersion: "1.0",
		AuthScheme:      "none",
		Enabled:         true,
		Liveness:        "up",
	})
	if err != nil {
		t.Fatal(err)
	}
	sessionID := h.createSession(t)

	// Send without consent is refused.
	sendReq := &turingv1.SendMessageRequest{
		SessionId:      sessionID,
		Content:        "check weather",
		ContentType:    "text",
		AgentId:        turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:          "llama3.2",
		IdempotencyKey: "idem_a2a_1",
		RequestedTools: []string{"a2a/a2a.weather"},
	}
	stream, err := h.chatClient.SendMessage(ctx, sendReq)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := stream.Recv(); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("unconsented send err = %v, want FailedPrecondition", err)
	}

	// PrepareRemoteEgress discloses the A2A peer and tool categories.
	prepared, err := h.chatClient.PrepareRemoteEgress(ctx, &turingv1.PrepareRemoteEgressRequest{
		SessionId:      sessionID,
		Content:        "check weather",
		ContentType:    "text",
		AgentId:        turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:          "llama3.2",
		IdempotencyKey: "idem_a2a_1",
		RequestedTools: []string{"a2a/a2a.weather"},
	})
	if err != nil {
		t.Fatal(err)
	}
	disclosure := prepared.GetDisclosure()
	if disclosure == nil || len(disclosure.GetA2APeers()) != 1 ||
		disclosure.GetA2APeers()[0].GetPeerId() != peer.PeerID ||
		disclosure.GetA2APeers()[0].GetEndpoint() != "https://weather.example/v1" ||
		disclosure.GetA2APeers()[0].GetToolName() != "a2a.weather" {
		t.Fatalf("disclosure = %+v", disclosure)
	}
	wantCategories := []turingv1.EgressDataCategory{
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS,
	}
	if !slices.Equal(disclosure.GetDataCategories(), wantCategories) {
		t.Fatalf("categories = %v, want %v", disclosure.GetDataCategories(), wantCategories)
	}

	// Send with valid consent succeeds and records A2A peer on the run's egress decision.
	sendReq.RemoteEgressConsent = &turingv1.RemoteEgressConsent{
		Challenge:                  disclosure.GetChallenge(),
		Acknowledged:               true,
		AcknowledgedDataCategories: slices.Clone(disclosure.GetDataCategories()),
	}
	sendCtx, cancelSend := context.WithCancel(ctx)
	defer cancelSend()
	consentedStream, err := h.chatClient.SendMessage(sendCtx, sendReq)
	if err != nil {
		t.Fatal(err)
	}
	firstEvent, err := consentedStream.Recv()
	if err != nil {
		t.Fatal(err)
	}
	cancelSend()
	if firstEvent.GetRunQueued() == nil {
		t.Fatalf("expected RunQueued event, got %+v", firstEvent)
	}
	runID := firstEvent.GetRunQueued().GetRunId()
	allowed, err := h.repo.RunAllowsA2APeer(context.Background(), runID, peer.PeerID, "https://weather.example/v1", "a2a.weather")
	if err != nil || !allowed {
		t.Fatalf("RunAllowsA2APeer = %v, %v; want true", allowed, err)
	}
}
