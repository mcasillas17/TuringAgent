package chat

import (
	"context"
	"slices"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	mcpregistrysvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/mcpregistry"
	websvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/web"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

func webEgressCapabilities() *turingv1.WorkerCapabilities {
	capabilities := defaultChatWorkerCapabilities(false)
	capabilities.Tools = append(capabilities.Tools,
		&turingv1.DiscoveredTool{ServerName: "web", ToolName: "web.fetch", Schema: &structpb.Struct{}},
		&turingv1.DiscoveredTool{ServerName: "web", ToolName: "web.search", Schema: &structpb.Struct{}},
	)
	return capabilities
}

func TestMainChatWebEgressPrepareConsentBindAndDriftRefusal(t *testing.T) {
	h := newHarness(t)
	worker := connectChatTestWorker(t, h, webEgressCapabilities())
	defer func() { _ = worker.CloseSend() }()

	searchProvider, err := websvc.NewSearchProvider(websvc.ProviderBrave, "", "test-brave-secret")
	if err != nil {
		t.Fatal(err)
	}
	webSrv := websvc.New(h.repo, websvc.Options{
		Enabled:        true,
		SearchProvider: searchProvider,
		AllowedDomains: []string{"docs.go.dev"},
		DeniedDomains:  []string{"internal.docs.go.dev"},
	})
	h.service.SetWebEgressResolver(webSrv.WebDestinationsForTools)

	sessionID := h.createSession(t)
	prepareReq := &turingv1.PrepareRemoteEgressRequest{
		SessionId:      sessionID,
		Content:        "search Go release notes",
		ContentType:    "text",
		AgentId:        turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:          "llama3.2",
		IdempotencyKey: "web_chat_1",
		RequestedTools: []string{"web/web.fetch", "web/web.search"},
	}

	// 1. PrepareRemoteEgress discloses both web destinations and TOOL_ARGUMENTS/TOOL_RESULTS.
	prepResp, err := h.chatClient.PrepareRemoteEgress(h.clientContext(), prepareReq)
	if err != nil {
		t.Fatalf("PrepareRemoteEgress: %v", err)
	}
	disclosure := prepResp.GetDisclosure()
	if disclosure == nil {
		t.Fatal("expected non-nil disclosure when web tools are selected on a local model")
	}
	if got := len(disclosure.GetWebDestinations()); got != 2 {
		t.Fatalf("web destinations = %+v, want 2", disclosure.GetWebDestinations())
	}
	fetchDest := disclosure.GetWebDestinations()[0]
	searchDest := disclosure.GetWebDestinations()[1]
	if fetchDest.GetKind() != backendegress.WebDestinationKindFetch ||
		!slices.Equal(fetchDest.GetAllowedDomains(), []string{"docs.go.dev"}) ||
		!slices.Equal(fetchDest.GetDeniedDomains(), []string{"internal.docs.go.dev"}) {
		t.Fatalf("fetch destination = %+v", fetchDest)
	}
	if searchDest.GetKind() != backendegress.WebDestinationKindSearch ||
		searchDest.GetEndpoint() != websvc.DefaultBraveEndpoint ||
		searchDest.GetEndpointHost() != "api.search.brave.com" {
		t.Fatalf("search destination = %+v", searchDest)
	}
	if !slices.Equal(disclosure.GetDataCategories(), []turingv1.EgressDataCategory{
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS,
	}) {
		t.Fatalf("categories = %v, want TOOL_ARGUMENTS + TOOL_RESULTS", disclosure.GetDataCategories())
	}

	// 2. Sending without consent fails closed.
	unconsentedStream, err := h.chatClient.SendMessage(h.clientContext(), &turingv1.SendMessageRequest{
		SessionId:      sessionID,
		Content:        prepareReq.Content,
		ContentType:    "text",
		AgentId:        prepareReq.AgentId,
		ModelProvider:  prepareReq.ModelProvider,
		Model:          prepareReq.Model,
		IdempotencyKey: "web_chat_unconsented",
		RequestedTools: prepareReq.RequestedTools,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, recvErr := unconsentedStream.Recv(); status.Code(recvErr) != codes.FailedPrecondition {
		t.Fatalf("unconsented send err = %v, want FailedPrecondition", recvErr)
	}

	// 3. Domain policy drift between Prepare and Send refuses the stale challenge.
	driftedWebSrv := websvc.New(h.repo, websvc.Options{
		Enabled:        true,
		SearchProvider: searchProvider,
		AllowedDomains: []string{"example.org"},
	})
	h.service.SetWebEgressResolver(driftedWebSrv.WebDestinationsForTools)
	driftStream, err := h.chatClient.SendMessage(h.clientContext(), &turingv1.SendMessageRequest{
		SessionId:      sessionID,
		Content:        prepareReq.Content,
		ContentType:    "text",
		AgentId:        prepareReq.AgentId,
		ModelProvider:  prepareReq.ModelProvider,
		Model:          prepareReq.Model,
		IdempotencyKey: prepareReq.IdempotencyKey,
		RequestedTools: prepareReq.RequestedTools,
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  disclosure.GetChallenge(),
			Acknowledged:               true,
			AcknowledgedDataCategories: slices.Clone(disclosure.GetDataCategories()),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, recvErr := driftStream.Recv(); status.Code(recvErr) != codes.FailedPrecondition || !strings.Contains(recvErr.Error(), "changed") {
		t.Fatalf("drifted send err = %v, want FailedPrecondition mentioning change", recvErr)
	}

	// 4. Restoring matching policy allows the consented send and persists RunEgressDecision.WebDestinations.
	h.service.SetWebEgressResolver(webSrv.WebDestinationsForTools)
	sendCtx, cancelSend := context.WithCancel(h.clientContext())
	defer cancelSend()
	consentedStream, err := h.chatClient.SendMessage(sendCtx, &turingv1.SendMessageRequest{
		SessionId:      sessionID,
		Content:        prepareReq.Content,
		ContentType:    "text",
		AgentId:        prepareReq.AgentId,
		ModelProvider:  prepareReq.ModelProvider,
		Model:          prepareReq.Model,
		IdempotencyKey: prepareReq.IdempotencyKey,
		RequestedTools: prepareReq.RequestedTools,
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  disclosure.GetChallenge(),
			Acknowledged:               true,
			AcknowledgedDataCategories: slices.Clone(disclosure.GetDataCategories()),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	firstEvent, err := consentedStream.Recv()
	if err != nil {
		t.Fatalf("consented stream first event err = %v", err)
	}
	runID := firstEvent.GetRunId()
	cancelSend()

	decision, err := h.repo.GetRunEgressDecision(context.Background(), runID)
	if err != nil {
		t.Fatalf("GetRunEgressDecision: %v", err)
	}
	if len(decision.WebDestinations) != 2 {
		t.Fatalf("persisted WebDestinations = %+v, want 2", decision.WebDestinations)
	}
	allowed, err := h.repo.RunAllowsWeb(context.Background(), runID, backendegress.WebDestinationKindFetch, "", websvc.ToolFetch, []string{"docs.go.dev"}, []string{"internal.docs.go.dev"})
	if err != nil || !allowed {
		t.Fatalf("RunAllowsWeb(fetch) = %v, %v; want true", allowed, err)
	}
	allowedSearch, err := h.repo.RunAllowsWeb(context.Background(), runID, backendegress.WebDestinationKindSearch, websvc.DefaultBraveEndpoint, websvc.ToolSearch, nil, nil)
	if err != nil || !allowedSearch {
		t.Fatalf("RunAllowsWeb(search) = %v, %v; want true", allowedSearch, err)
	}

	// 5. Disabling both web tools removes web destinations from the next disclosure (restores local no-consent path).
	policySvc := mcpregistrysvc.New(h.repo, nil, nil)
	policySvc.SetRegistryChangeNotifier(h.runtime)
	for _, tool := range []string{"web.fetch", "web.search"} {
		if _, err := policySvc.UpdateToolPolicyByName(context.Background(), &turingv1.UpdateToolPolicyByNameRequest{
			ServerName: "web", ToolName: tool, Policy: turingv1.ToolPolicy_TOOL_POLICY_DISABLED,
		}); err != nil {
			t.Fatal(err)
		}
	}
	prepareReq.IdempotencyKey = "web_chat_after_disable"
	prepareReq.RequestedTools = []string{"system/system.time"}
	afterDisable, err := h.chatClient.PrepareRemoteEgress(h.clientContext(), prepareReq)
	if err != nil {
		t.Fatal(err)
	}
	if afterDisable.GetDisclosure() != nil {
		t.Fatalf("after disabling web tools, disclosure = %+v, want nil (local path)", afterDisable.GetDisclosure())
	}
}
