package chat

import (
	"context"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	websvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/web"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestChatServiceLocalEngineValidationAndConsentFreePreflight(t *testing.T) {
	h := newHarness(t)
	sess, err := h.repo.CreateSession(h.ctx, "Local engine chat")
	if err != nil {
		t.Fatal(err)
	}

	// Connect a worker advertising both ollama and ds4.
	stream := connectWorkerWithCapabilities(t, h, "worker-multi", &turingv1.WorkerCapabilities{
		AgentIds:             []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
		MaxConcurrentRuns:    2,
		DefaultLocalEngineId: "ollama",
		Models: []*turingv1.ModelCapability{
			{
				Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
				Model:            "qwen2.5:7b",
				MaxContextTokens: 32768,
				Engine:           "Ollama",
				EngineId:         "ollama",
				EngineKind:       turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_OLLAMA,
			},
			{
				Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
				Model:            "deepseek-chat",
				MaxContextTokens: 65536,
				Engine:           "ds4",
				EngineId:         "ds4",
				EngineKind:       turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_DS4,
			},
		},
	})
	defer func() { _ = stream.CloseSend() }()

	// Reject local_engine_id combined with remote provider.
	if _, err := h.chatClient.PrepareRemoteEgress(h.ctx, &turingv1.PrepareRemoteEgressRequest{
		SessionId:     sess.SessionID,
		Content:       "hello",
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
		LocalEngineId: "ds4",
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("PrepareRemoteEgress(remote + local_engine_id) = %v, want InvalidArgument", err)
	}

	// Pin session to ds4: PrepareRemoteEgress returns nil disclosure (consent-free!).
	if err := h.repo.SetSessionLocalEngine(h.ctx, sess.SessionID, "ds4"); err != nil {
		t.Fatal(err)
	}
	resp, err := h.chatClient.PrepareRemoteEgress(h.ctx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sess.SessionID,
		Content:   "hello ds4",
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress(ds4) failed: %v", err)
	}
	if resp.GetDisclosure() != nil {
		t.Fatalf("expected nil disclosure for local ds4 run, got %+v", resp.GetDisclosure())
	}

	// Requesting an unavailable local_engine_id fails BEFORE enqueue.
	if _, err := h.chatClient.PrepareRemoteEgress(h.ctx, &turingv1.PrepareRemoteEgressRequest{
		SessionId:     sess.SessionID,
		Content:       "hello missing",
		LocalEngineId: "openai",
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("PrepareRemoteEgress(missing engine) = %v, want FailedPrecondition", err)
	}

	// Verify session_local_engine = "ds4" causes EnqueueUserMessage via SendMessage
	// to pick model "deepseek-chat" and freeze localEngineId = "ds4" on the job.
	sendStream, err := h.chatClient.SendMessage(h.ctx, &turingv1.SendMessageRequest{
		SessionId:      sess.SessionID,
		Content:        "run on ds4",
		IdempotencyKey: "ds4-key-1",
	})
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	firstEvt, err := sendStream.Recv()
	if err != nil {
		t.Fatalf("SendMessage Recv: %v", err)
	}
	runID := firstEvt.GetRunId()
	if runID == "" {
		t.Fatalf("expected queued event with run_id, got %+v", firstEvt)
	}
	var modelProvider, modelName string
	if err := h.database.QueryRowContext(h.ctx,
		`SELECT model_provider, model_name FROM agent_runs WHERE id = ?`, runID,
	).Scan(&modelProvider, &modelName); err != nil {
		t.Fatalf("query agent_runs: %v", err)
	}
	if modelProvider != "ollama" || modelName != "deepseek-chat" {
		t.Fatalf("run provider/model = %q/%q, want ollama/deepseek-chat", modelProvider, modelName)
	}
	var storedEngineID string
	if err := h.database.QueryRowContext(h.ctx,
		`SELECT COALESCE(json_extract(payload_json, '$.localEngineId'), '') FROM jobs WHERE run_id = ?`, runID,
	).Scan(&storedEngineID); err != nil {
		t.Fatalf("query job localEngineId: %v", err)
	}
	if storedEngineID != "ds4" {
		t.Fatalf("job payload localEngineId = %q, want ds4", storedEngineID)
	}

	// Switching the session's local engine after commit must NOT break an
	// identical idempotent retry of the same SendMessage call.
	if err := h.repo.SetSessionLocalEngine(h.ctx, sess.SessionID, "ollama"); err != nil {
		t.Fatal(err)
	}
	retryStream, err := h.chatClient.SendMessage(h.ctx, &turingv1.SendMessageRequest{
		SessionId:      sess.SessionID,
		Content:        "run on ds4",
		IdempotencyKey: "ds4-key-1",
	})
	if err != nil {
		t.Fatalf("idempotent retry SendMessage: %v", err)
	}
	retryEvt, err := retryStream.Recv()
	if err != nil {
		t.Fatalf("idempotent retry Recv: %v", err)
	}
	if retryEvt.GetRunId() != runID {
		t.Fatalf("idempotent retry run_id = %q, want replayed %q", retryEvt.GetRunId(), runID)
	}

	// Pin session back to ds4 and wire a web egress destination: even on local
	// ds4, remote tool egress MUST still require PrepareRemoteEgress disclosure!
	if err := h.repo.SetSessionLocalEngine(h.ctx, sess.SessionID, "ds4"); err != nil {
		t.Fatal(err)
	}
	webSrv := websvc.New(h.repo, websvc.Options{
		Enabled:        true,
		AllowedDomains: []string{"example.com"},
	})
	h.service.SetWebEgressResolver(webSrv.WebDestinationsForTools)
	h.service.egress.SigningSecret = "test-signing-secret"
	// Reconnect a decision-capable worker advertising ds4 + web/web.fetch.
	egressStream := connectWorkerWithCapabilities(t, h, "worker-multi-egress", &turingv1.WorkerCapabilities{
		AgentIds:                    []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
		MaxConcurrentRuns:           2,
		DefaultLocalEngineId:        "ollama",
		RemoteEgressDecisionVersion: repository.RunEgressDecisionVersion,
		Tools: []*turingv1.DiscoveredTool{
			{ServerName: "web", ToolName: "web.fetch", Schema: &structpb.Struct{}},
		},
		Models: []*turingv1.ModelCapability{
			{
				Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
				Model:            "qwen2.5:7b",
				MaxContextTokens: 32768,
				Engine:           "Ollama",
				EngineId:         "ollama",
				EngineKind:       turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_OLLAMA,
			},
			{
				Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
				Model:            "deepseek-chat",
				MaxContextTokens: 65536,
				Engine:           "ds4",
				EngineId:         "ds4",
				EngineKind:       turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_DS4,
			},
		},
	})
	defer func() { _ = egressStream.CloseSend() }()
	remoteToolPreflight, err := h.chatClient.PrepareRemoteEgress(h.ctx, &turingv1.PrepareRemoteEgressRequest{
		SessionId:      sess.SessionID,
		Content:        "fetch example.com",
		RequestedTools: []string{"web/web.fetch"},
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress(ds4 + web egress): %v", err)
	}
	if remoteToolPreflight.GetDisclosure() == nil ||
		remoteToolPreflight.GetDisclosure().GetProvider() != turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA ||
		remoteToolPreflight.GetDisclosure().GetModel() != "deepseek-chat" ||
		len(remoteToolPreflight.GetDisclosure().GetWebDestinations()) != 1 {
		t.Fatalf("unexpected disclosure for ds4 + remote tool: %+v", remoteToolPreflight.GetDisclosure())
	}
}

func connectWorkerWithCapabilities(t *testing.T, h *harness, workerID string, caps *turingv1.WorkerCapabilities) turingv1.RuntimeService_ConnectWorkerClient {
	t.Helper()
	runtimeClient := turingv1.NewRuntimeServiceClient(h.conn)
	stream, err := runtimeClient.ConnectWorker(context.Background())
	if err != nil {
		t.Fatalf("ConnectWorker: %v", err)
	}
	if err := stream.Send(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_WorkerReady{
			WorkerReady: &turingv1.RuntimeWorkerReady{
				WorkerId:            workerID,
				AgentId:             turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
				MaxConcurrentRuns:   caps.GetMaxConcurrentRuns(),
				ToolDiscoveryStatus: turingv1.ToolDiscoveryStatus_TOOL_DISCOVERY_STATUS_COMPLETE,
				RegistrationId:      "reg-" + workerID,
				Capabilities:        caps,
			},
		},
	}); err != nil {
		t.Fatalf("Send WorkerReady: %v", err)
	}
	cmd, err := stream.Recv()
	if err != nil || cmd.GetWorkerAccepted() == nil {
		t.Fatalf("WorkerAccepted = %+v, err=%v", cmd, err)
	}
	return stream
}

var _ repository.RoutingRequirements
