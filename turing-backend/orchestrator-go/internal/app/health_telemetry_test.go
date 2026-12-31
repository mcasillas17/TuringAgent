package app

import (
	"context"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/structpb"
)

func findProtoComponent(t *testing.T, resp *turingv1.HealthCheckResponse, id string) *turingv1.ComponentHealth {
	t.Helper()
	for _, comp := range resp.GetComponents() {
		if comp.GetId() == id {
			return comp
		}
	}
	t.Fatalf("component %q not found in %+v", id, resp.GetComponents())
	return nil
}

func TestAppStructuredHealthLifecycleQuietAndProviderUsageTiming(t *testing.T) {
	application, err := New(config.Config{
		ClientAPIKey:          "client",
		RuntimeToken:          "internal",
		ApprovalConsumerToken: "internal-approval-consumer",
		ApprovalJWTSecret:     "approval-secret",
		DatabasePath:          t.TempDir() + "/turing.db",
		LocalModel:            "qwen2.5:7b",
		OpenAIModel:           "gpt-4o-mini",
		JobTimeoutMS:          30000,
		AutomationTickMS:      60000,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(application.Stop)
	publicConn := newBufconnClient(t, application.PublicServer)
	internalConn := newBufconnClient(t, application.InternalServer)

	clientCtx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer client"))
	runtimeCtx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer internal"))

	healthClient := turingv1.NewHealthServiceClient(publicConn)
	autoClient := turingv1.NewAutomationServiceClient(publicConn)
	telemetryClient := turingv1.NewTelemetryServiceClient(publicConn)
	chatClient := turingv1.NewChatServiceClient(publicConn)
	sessionClient := turingv1.NewSessionServiceClient(publicConn)
	runtimeClient := turingv1.NewRuntimeServiceClient(internalConn)

	// 1. Fresh app before any worker connects: database ready, worker starting -> ok:true, STARTING.
	initial, err := healthClient.Check(clientCtx, &turingv1.HealthCheckRequest{})
	if err != nil {
		t.Fatalf("initial Check: %v", err)
	}
	if !initial.GetOk() || initial.GetReadiness() != turingv1.ReadinessStatus_READINESS_STATUS_STARTING {
		t.Fatalf("initial readiness = ok:%v readiness:%v, want ok:true STARTING", initial.GetOk(), initial.GetReadiness())
	}
	if got := findProtoComponent(t, initial, "database").GetState(); got != turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_READY {
		t.Fatalf("database state = %v, want READY", got)
	}
	if got := findProtoComponent(t, initial, "worker").GetState(); got != turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_STARTING {
		t.Fatalf("worker state = %v, want STARTING", got)
	}

	// 2. Owner toggles quiet switch: scheduler becomes PAUSED (owner_quiet) immediately.
	if _, err := autoClient.SetUnattendedQuiet(clientCtx, &turingv1.SetUnattendedQuietRequest{Quiet: true, Revision: 0}); err != nil {
		t.Fatalf("SetUnattendedQuiet: %v", err)
	}
	afterQuiet, err := healthClient.Check(clientCtx, &turingv1.HealthCheckRequest{})
	if err != nil {
		t.Fatal(err)
	}
	sched := findProtoComponent(t, afterQuiet, "scheduler")
	if sched.GetState() != turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_PAUSED ||
		sched.GetReasonCode() != "owner_quiet" ||
		sched.GetRemediation() != turingv1.HealthRemediation_HEALTH_REMEDIATION_NONE {
		t.Fatalf("scheduler after quiet = %+v, want PAUSED owner_quiet NONE", sched)
	}

	// 3. Connect a worker advertising local model + bundled system tool.
	workerCtx, cancelWorker := context.WithCancel(runtimeCtx)
	stream, err := runtimeClient.ConnectWorker(workerCtx)
	if err != nil {
		t.Fatalf("ConnectWorker: %v", err)
	}
	if err := stream.Send(&turingv1.RuntimeUpdate{Update: &turingv1.RuntimeUpdate_WorkerReady{
		WorkerReady: &turingv1.RuntimeWorkerReady{
			WorkerId:            "worker-tur014",
			RegistrationId:      "reg-tur014-1",
			AgentId:             turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
			ToolDiscoveryStatus: turingv1.ToolDiscoveryStatus_TOOL_DISCOVERY_STATUS_COMPLETE,
			Capabilities: &turingv1.WorkerCapabilities{
				MaxConcurrentRuns: 1,
				AgentIds:          []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
				Models: []*turingv1.ModelCapability{{
					Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
					Model:            "qwen2.5:7b",
					MaxContextTokens: 32768,
				}},
				Tools: []*turingv1.DiscoveredTool{
					{ServerName: "system", ToolName: "system.time", Schema: &structpb.Struct{}},
				},
			},
		},
	}}); err != nil {
		t.Fatalf("send worker ready: %v", err)
	}
	accepted, err := stream.Recv()
	if err != nil || accepted.GetWorkerAccepted() == nil {
		t.Fatalf("worker accepted = %v, %v", accepted, err)
	}

	readyResp, err := healthClient.Check(clientCtx, &turingv1.HealthCheckRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if !readyResp.GetOk() || readyResp.GetReadiness() != turingv1.ReadinessStatus_READINESS_STATUS_READY {
		t.Fatalf("after worker connect = ok:%v readiness:%v components:%+v", readyResp.GetOk(), readyResp.GetReadiness(), readyResp.GetComponents())
	}
	if readyResp.GetQueuePressure().GetConnectedWorkers() != 1 {
		t.Fatalf("connected_workers = %d, want 1", readyResp.GetQueuePressure().GetConnectedWorkers())
	}

	// 4. Local provider auth failure (401) with peer sentinel -> immediate ERROR needs_person, no sentinel leak.
	sess, err := sessionClient.CreateSession(clientCtx, &turingv1.CreateSessionRequest{Title: "Health Check"})
	if err != nil {
		t.Fatal(err)
	}
	sendStream1, err := chatClient.SendMessage(clientCtx, &turingv1.SendMessageRequest{
		SessionId: sess.GetSessionId(), Content: "fail auth", ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = sendStream1.Recv() // accepted
	cmd1, err := stream.Recv()
	if err != nil || cmd1.GetRunAssigned() == nil {
		t.Fatalf("first assignment = %v, %v", cmd1, err)
	}
	const peerSentinel = "RAW_PROVIDER_SENTINEL_SECRET_401"
	if err := stream.Send(&turingv1.RuntimeUpdate{Update: &turingv1.RuntimeUpdate_RunFailed{
		RunFailed: &turingv1.RuntimeRunFailed{
			RunId:               cmd1.GetRunAssigned().GetRunId(),
			Code:                "model_auth_failed",
			Message:             peerSentinel,
			FailureOrigin:       turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_PROTOCOL,
			AutomaticRetryClass: turingv1.AutomaticRetryClass_AUTOMATIC_RETRY_CLASS_NEVER,
		},
	}}); err != nil {
		t.Fatal(err)
	}
	// Wait for local_engine error to commit.
	deadline := time.Now().Add(3 * time.Second)
	var authResp *turingv1.HealthCheckResponse
	for time.Now().Before(deadline) {
		authResp, err = healthClient.Check(clientCtx, &turingv1.HealthCheckRequest{})
		if err == nil && findProtoComponent(t, authResp, "local_engine").GetState() == turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_ERROR {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	engineComp := findProtoComponent(t, authResp, "local_engine")
	if engineComp.GetState() != turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_ERROR ||
		engineComp.GetRemediation() != turingv1.HealthRemediation_HEALTH_REMEDIATION_NEEDS_PERSON ||
		authResp.GetOk() || authResp.GetReadiness() != turingv1.ReadinessStatus_READINESS_STATUS_UNHEALTHY {
		t.Fatalf("after 401 = engine:%+v overall:ok=%v readiness=%v", engineComp, authResp.GetOk(), authResp.GetReadiness())
	}
	if strings.Contains(authResp.String(), peerSentinel) {
		t.Fatalf("peer sentinel leaked into health response: %s", authResp.String())
	}

	// 5. Subsequent local run completes with cache tokens & provider timing -> clears error & surfaces in telemetry.
	sendStream2, err := chatClient.SendMessage(clientCtx, &turingv1.SendMessageRequest{
		SessionId: sess.GetSessionId(), Content: "succeed", ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = sendStream2.Recv()
	cmd2, err := stream.Recv()
	if err != nil || cmd2.GetRunAssigned() == nil {
		t.Fatalf("second assignment = %v, %v", cmd2, err)
	}
	in, out, cRead, cWrite := int64(200), int64(50), int64(150), int64(40)
	dur, ttft := int64(620), int64(95)
	turns := int32(1)
	if err := stream.Send(&turingv1.RuntimeUpdate{Update: &turingv1.RuntimeUpdate_RunCompleted{
		RunCompleted: &turingv1.RuntimeRunCompleted{
			RunId:              cmd2.GetRunAssigned().GetRunId(),
			AssistantMessageId: cmd2.GetRunAssigned().GetAssistantMessageId(),
			Content:            "all clear",
			TokenUsage: &turingv1.RunTokenUsage{
				InputTokens:         &in,
				OutputTokens:        &out,
				CacheReadTokens:     &cRead,
				CacheCreationTokens: &cWrite,
			},
			ProviderTiming: &turingv1.RunProviderTiming{
				ProviderDurationMs: &dur,
				FirstTokenMs:       &ttft,
				ModelTurns:         &turns,
			},
		},
	}}); err != nil {
		t.Fatal(err)
	}

	deadline = time.Now().Add(3 * time.Second)
	var recovered *turingv1.HealthCheckResponse
	for time.Now().Before(deadline) {
		recovered, err = healthClient.Check(clientCtx, &turingv1.HealthCheckRequest{})
		if err == nil && recovered.GetReadiness() == turingv1.ReadinessStatus_READINESS_STATUS_READY {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !recovered.GetOk() || recovered.GetReadiness() != turingv1.ReadinessStatus_READINESS_STATUS_READY {
		t.Fatalf("after recovery = ok:%v readiness:%v", recovered.GetOk(), recovered.GetReadiness())
	}

	tel, err := telemetryClient.GetTelemetrySummary(clientCtx, &turingv1.GetTelemetrySummaryRequest{WindowDays: 7})
	if err != nil {
		t.Fatalf("GetTelemetrySummary: %v", err)
	}
	if tel.GetTokens().GetProvenance() != turingv1.UsageProvenance_USAGE_PROVENANCE_PROVIDER_REPORTED {
		t.Fatalf("provenance = %v, want PROVIDER_REPORTED", tel.GetTokens().GetProvenance())
	}
	if tel.GetTokens().GetCacheReadTokens() != 150 || tel.GetTokens().GetCacheCreationTokens() != 40 {
		t.Fatalf("cache tokens = %+v, want 150 / 40", tel.GetTokens())
	}
	if tel.GetRuns().GetAverageProviderDurationMs() != 620 || tel.GetRuns().GetAverageFirstTokenMs() != 95 {
		t.Fatalf("provider timings = %+v, want 620 / 95", tel.GetRuns())
	}
	if tel.GetQueuePressure() == nil || tel.GetQueuePressure().GetConnectedWorkers() != 1 {
		t.Fatalf("telemetry queue_pressure = %+v", tel.GetQueuePressure())
	}

	// 6. Disconnecting the only worker degrades readiness for unavailable required dependency.
	cancelWorker()
	deadline = time.Now().Add(3 * time.Second)
	var disconnected *turingv1.HealthCheckResponse
	for time.Now().Before(deadline) {
		disconnected, err = healthClient.Check(clientCtx, &turingv1.HealthCheckRequest{})
		if err == nil && !disconnected.GetOk() {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if disconnected.GetOk() || disconnected.GetReadiness() != turingv1.ReadinessStatus_READINESS_STATUS_DEGRADED {
		t.Fatalf("after worker disconnect = ok:%v readiness:%v", disconnected.GetOk(), disconnected.GetReadiness())
	}
	if w := findProtoComponent(t, disconnected, "worker"); w.GetState() != turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_DEGRADED ||
		w.GetRemediation() != turingv1.HealthRemediation_HEALTH_REMEDIATION_RESTART_MAY_FIX {
		t.Fatalf("worker after disconnect = %+v, want DEGRADED RESTART_MAY_FIX", w)
	}
}
