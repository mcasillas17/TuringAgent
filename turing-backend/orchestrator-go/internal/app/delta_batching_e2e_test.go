package app

import (
	"context"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/structpb"
)

func dialAppServers(t *testing.T, application *App) (*grpc.ClientConn, *grpc.ClientConn) {
	t.Helper()
	pubLis := bufconn.Listen(1024 * 1024)
	intLis := bufconn.Listen(1024 * 1024)
	go func() { _ = application.PublicServer.Serve(pubLis) }()
	go func() { _ = application.InternalServer.Serve(intLis) }()

	pubConn, err := grpc.NewClient("passthrough:///pub",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return pubLis.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("dial public: %v", err)
	}
	intConn, err := grpc.NewClient("passthrough:///int",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return intLis.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		_ = pubConn.Close()
		t.Fatalf("dial internal: %v", err)
	}
	pubConn.Connect()
	intConn.Connect()
	t.Cleanup(func() {
		_ = pubConn.Close()
		_ = intConn.Close()
	})
	return pubConn, intConn
}

func TestDeltaBatching1000FragmentsReopensByteIdenticalAndCancelFlushes(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	dbPath := filepath.Join(t.TempDir(), "turing.db")
	const (
		clientKey    = "delta-client-key"
		runtimeToken = "delta-runtime-token"
	)
	cfg := config.Config{
		ClientAPIKey:          clientKey,
		RuntimeToken:          runtimeToken,
		ApprovalConsumerToken: "delta-approval-token",
		ApprovalJWTSecret:     "delta-jwt-secret",
		EgressSigningSecret:   "delta-egress-secret",
		DatabasePath:          dbPath,
		SkillsRoot:            filepath.Join(t.TempDir(), "skills"),
		TeamRoot:              filepath.Join(t.TempDir(), "team"),
		LocalModel:            "qwen2.5:7b",
		JobTimeoutMS:          300000,
		JobMaxAttempts:        3,
		ApprovalTTLMS:         65000,
		DeltaFlushIntervalMS:  500,
		DeltaFlushMaxBytes:    2048,
	}

	first, err := New(cfg)
	if err != nil {
		t.Fatalf("first app.New: %v", err)
	}
	pubConn, intConn := dialAppServers(t, first)
	pubCtx := metadata.NewOutgoingContext(ctx, metadata.Pairs("authorization", "Bearer "+clientKey))
	intCtx := metadata.NewOutgoingContext(ctx, metadata.Pairs("authorization", "Bearer "+runtimeToken))

	sessionClient := turingv1.NewSessionServiceClient(pubConn)
	chatClient := turingv1.NewChatServiceClient(pubConn)
	runtimeClient := turingv1.NewRuntimeServiceClient(intConn)

	// Connect worker.
	workerStream, err := runtimeClient.ConnectWorker(intCtx)
	if err != nil {
		first.Stop()
		t.Fatalf("ConnectWorker: %v", err)
	}
	if err := workerStream.Send(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_WorkerReady{
			WorkerReady: &turingv1.RuntimeWorkerReady{
				WorkerId:            "worker-e2e-delta",
				AgentId:             turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
				MaxConcurrentRuns:   1,
				RegistrationId:      "reg_e2e_delta",
				ToolDiscoveryStatus: turingv1.ToolDiscoveryStatus_TOOL_DISCOVERY_STATUS_COMPLETE,
				Capabilities: &turingv1.WorkerCapabilities{
					Models: []*turingv1.ModelCapability{{
						Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
						Model:            "qwen2.5:7b",
						MaxContextTokens: 8192,
					}},
					AgentIds:          []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
					MaxConcurrentRuns: 1,
				},
			},
		},
	}); err != nil {
		first.Stop()
		t.Fatalf("WorkerReady: %v", err)
	}
	accepted, err := workerStream.Recv()
	if err != nil || accepted.GetWorkerAccepted() == nil {
		first.Stop()
		t.Fatalf("WorkerAccepted = %+v, err = %v", accepted, err)
	}

	// Part A: 1,000 streamed fragments -> bounded writes -> byte-identical after restart.
	sessA, err := sessionClient.CreateSession(pubCtx, &turingv1.CreateSessionRequest{Title: "Batch 1000"})
	if err != nil {
		first.Stop()
		t.Fatalf("CreateSession A: %v", err)
	}
	chatStreamA, err := chatClient.SendMessage(pubCtx, &turingv1.SendMessageRequest{
		SessionId:     sessA.GetSessionId(),
		Content:       "stream 1000 fragments",
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:         "qwen2.5:7b",
	})
	if err != nil {
		first.Stop()
		t.Fatalf("SendMessage A: %v", err)
	}
	assignedCmdA, err := workerStream.Recv()
	if err != nil || assignedCmdA.GetRunAssigned() == nil {
		first.Stop()
		t.Fatalf("RunAssigned A = %+v, err = %v", assignedCmdA, err)
	}
	jobA := assignedCmdA.GetRunAssigned()

	var wantA strings.Builder
	for i := range 1000 {
		frag := fmt.Sprintf("frag-%04d ✨ ", i)
		wantA.WriteString(frag)
		payload, _ := structpb.NewStruct(map[string]any{
			"messageId": jobA.GetAssistantMessageId(),
			"delta":     frag,
		})
		if err := workerStream.Send(&turingv1.RuntimeUpdate{
			Update: &turingv1.RuntimeUpdate_Event{
				Event: &turingv1.TuringEvent{
					RunId:   jobA.GetRunId(),
					Type:    turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA,
					Payload: payload,
				},
			},
		}); err != nil {
			first.Stop()
			t.Fatalf("send fragment %d: %v", i, err)
		}
	}
	if err := workerStream.Send(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_RunCompleted{
			RunCompleted: &turingv1.RuntimeRunCompleted{
				RunId:                jobA.GetRunId(),
				AssistantMessageId:   jobA.GetAssistantMessageId(),
				Content:              wantA.String(),
				ExpectedStateVersion: jobA.GetExpectedStateVersion(),
			},
		},
	}); err != nil {
		first.Stop()
		t.Fatalf("RunCompleted A: %v", err)
	}

	var liveJoinedA strings.Builder
	var liveCompletedA bool
	for !liveCompletedA {
		ev, err := chatStreamA.Recv()
		if err != nil {
			first.Stop()
			t.Fatalf("chatStreamA.Recv: %v", err)
		}
		if td := ev.GetTokenDelta(); td != nil {
			liveJoinedA.WriteString(td.GetDelta())
		}
		if ev.GetRunCompleted() != nil {
			liveCompletedA = true
		}
	}
	if liveJoinedA.String() != wantA.String() {
		first.Stop()
		t.Fatalf("live streamed text mismatch: len=%d want=%d", liveJoinedA.Len(), wantA.Len())
	}

	// Part B: buffered deltas flushed cleanly before explicit CancelRun.
	sessB, err := sessionClient.CreateSession(pubCtx, &turingv1.CreateSessionRequest{Title: "Cancel flush"})
	if err != nil {
		first.Stop()
		t.Fatalf("CreateSession B: %v", err)
	}
	chatStreamB, err := chatClient.SendMessage(pubCtx, &turingv1.SendMessageRequest{
		SessionId:     sessB.GetSessionId(),
		Content:       "cancel mid-stream",
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:         "qwen2.5:7b",
	})
	if err != nil {
		first.Stop()
		t.Fatalf("SendMessage B: %v", err)
	}
	queuedB, err := chatStreamB.Recv()
	if err != nil || queuedB.GetRunQueued() == nil {
		first.Stop()
		t.Fatalf("RunQueued B = %+v, err = %v", queuedB, err)
	}
	assignedCmdB, err := workerStream.Recv()
	if err != nil || assignedCmdB.GetRunAssigned() == nil {
		first.Stop()
		t.Fatalf("RunAssigned B = %+v, err = %v", assignedCmdB, err)
	}
	jobB := assignedCmdB.GetRunAssigned()

	for _, frag := range []string{"Buffered ", "before ", "cancel!"} {
		payload, _ := structpb.NewStruct(map[string]any{
			"messageId": jobB.GetAssistantMessageId(),
			"delta":     frag,
		})
		if err := workerStream.Send(&turingv1.RuntimeUpdate{
			Update: &turingv1.RuntimeUpdate_Event{
				Event: &turingv1.TuringEvent{
					RunId:   jobB.GetRunId(),
					Type:    turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA,
					Payload: payload,
				},
			},
		}); err != nil {
			first.Stop()
			t.Fatalf("send B delta: %v", err)
		}
	}
	const wantCancelText = "Buffered before cancel!"
	deadline := time.Now().Add(2 * time.Second)
	for first.RuntimeService.BufferedDeltaBytes(jobB.GetRunId()) < len(wantCancelText) {
		if time.Now().After(deadline) {
			first.Stop()
			t.Fatalf("buffered delta bytes = %d, want %d", first.RuntimeService.BufferedDeltaBytes(jobB.GetRunId()), len(wantCancelText))
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancelResp, err := chatClient.CancelRun(pubCtx, &turingv1.CancelRunRequest{
		SessionId:      sessB.GetSessionId(),
		RunId:          jobB.GetRunId(),
		IdempotencyKey: "cancel-flush-key-1",
	})
	if err != nil || cancelResp.GetResult() != turingv1.CancelRunResult_CANCEL_RUN_RESULT_ACCEPTED {
		first.Stop()
		t.Fatalf("CancelRun = %+v, err = %v", cancelResp, err)
	}
	// Acknowledge cancellation cleanly before shutdown.
	cancelCmd, err := workerStream.Recv()
	if err != nil || cancelCmd.GetRunCancelled() == nil {
		first.Stop()
		t.Fatalf("expected RunCancelled command, got %+v, err = %v", cancelCmd, err)
	}
	_ = workerStream.Send(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_RunCancelledAck{
			RunCancelledAck: &turingv1.RuntimeCancelledAck{
				RunId:                jobB.GetRunId(),
				ObservedStateVersion: cancelCmd.GetRunCancelled().GetStateVersion(),
			},
		},
	})
	_ = workerStream.CloseSend()
	first.Stop()

	// Reopen a fresh App on the exact same SQLite file and verify both runs.
	restarted, err := New(cfg)
	if err != nil {
		t.Fatalf("restarted app.New: %v", err)
	}
	defer restarted.Stop()
	rePubConn, _ := dialAppServers(t, restarted)
	reEvents := turingv1.NewEventServiceClient(rePubConn)
	reSessions := turingv1.NewSessionServiceClient(rePubConn)

	// Verify Run A: bounded SQLite delta rows & byte-identical replay + persisted message.
	listedA, err := reEvents.ListEvents(pubCtx, &turingv1.ListEventsRequest{
		SessionId: sessA.GetSessionId(),
		Limit:     500,
	})
	if err != nil {
		t.Fatalf("ListEvents A after restart: %v", err)
	}
	var (
		deltaRowsA int
		replayedA  strings.Builder
	)
	for _, ev := range listedA.GetEvents() {
		if ev.GetType() == turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA {
			deltaRowsA++
			replayedA.WriteString(ev.GetPayload().GetFields()["delta"].GetStringValue())
		}
	}
	if deltaRowsA == 0 || deltaRowsA >= 50 {
		t.Fatalf("reopened Run A had %d message.delta rows for 1,000 fragments, want bounded (< 50)", deltaRowsA)
	}
	if replayedA.String() != wantA.String() {
		t.Fatalf("reopened Run A replayed length = %d, want %d (byte mismatch)", replayedA.Len(), wantA.Len())
	}
	msgsA, err := reSessions.ListMessages(pubCtx, &turingv1.ListMessagesRequest{SessionId: sessA.GetSessionId()})
	if err != nil {
		t.Fatalf("ListMessages A: %v", err)
	}
	var foundAssistantA bool
	for _, msg := range msgsA.GetMessages() {
		if msg.GetMessageId() == jobA.GetAssistantMessageId() {
			foundAssistantA = true
			if msg.GetContent() != wantA.String() {
				t.Fatalf("persisted assistant message mismatch: len=%d want=%d", len(msg.GetContent()), wantA.Len())
			}
		}
	}
	if !foundAssistantA {
		t.Fatal("assistant message missing after restart")
	}

	// Verify Run B: buffered deltas flushed before agent.run.cancelled and survived restart.
	listedB, err := reEvents.ListEvents(pubCtx, &turingv1.ListEventsRequest{
		SessionId: sessB.GetSessionId(),
		Limit:     500,
	})
	if err != nil {
		t.Fatalf("ListEvents B after restart: %v", err)
	}
	var (
		replayedB  strings.Builder
		lastDeltaB int64
		cancelledB int64
	)
	for _, ev := range listedB.GetEvents() {
		switch ev.GetType() {
		case turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA:
			replayedB.WriteString(ev.GetPayload().GetFields()["delta"].GetStringValue())
			lastDeltaB = ev.GetSequence()
		case turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_CANCELLED:
			cancelledB = ev.GetSequence()
		}
	}
	if replayedB.String() != wantCancelText {
		t.Fatalf("cancelled run replayed text = %q, want %q", replayedB.String(), wantCancelText)
	}
	if lastDeltaB == 0 || cancelledB == 0 || lastDeltaB >= cancelledB {
		t.Fatalf("cancelled run ordering violated: lastDelta=%d cancelled=%d", lastDeltaB, cancelledB)
	}
	// Also confirm SubscribeSessionEvents replay after restart produces byte-identical Run A output.
	subCtx, cancelSub := context.WithTimeout(pubCtx, 5*time.Second)
	defer cancelSub()
	subA, err := reEvents.SubscribeSessionEvents(subCtx, &turingv1.SubscribeSessionEventsRequest{
		SessionId: sessA.GetSessionId(),
	})
	if err != nil {
		t.Fatalf("SubscribeSessionEvents A after restart: %v", err)
	}
	var subJoinedA strings.Builder
	for range listedA.GetEvents() {
		ev, err := subA.Recv()
		if err != nil {
			t.Fatalf("SubscribeSessionEvents A recv: %v", err)
		}
		if ev.GetType() == turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA {
			subJoinedA.WriteString(ev.GetPayload().GetFields()["delta"].GetStringValue())
		}
	}
	if subJoinedA.String() != wantA.String() {
		t.Fatalf("reopened SubscribeSessionEvents Run A mismatch: len=%d want=%d", subJoinedA.Len(), wantA.Len())
	}
	if _, err := reEvents.ListEvents(pubCtx, &turingv1.ListEventsRequest{SessionId: "missing"}); status.Code(err) != codes.NotFound {
		t.Fatalf("sanity check NotFound err = %v", err)
	}
}

func TestDeltaBatchingAbandonmentFlushesBufferedText(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	const (
		clientKey    = "abandon-client-key"
		runtimeToken = "abandon-runtime-token"
	)
	application, err := New(config.Config{
		ClientAPIKey:          clientKey,
		RuntimeToken:          runtimeToken,
		ApprovalConsumerToken: "abandon-approval-token",
		ApprovalJWTSecret:     "abandon-jwt-secret",
		EgressSigningSecret:   "abandon-egress-secret",
		DatabasePath:          filepath.Join(t.TempDir(), "turing.db"),
		SkillsRoot:            filepath.Join(t.TempDir(), "skills"),
		TeamRoot:              filepath.Join(t.TempDir(), "team"),
		LocalModel:            "qwen2.5:7b",
		JobTimeoutMS:          300000,
		JobMaxAttempts:        3,
		ApprovalTTLMS:         65000,
		DeltaFlushIntervalMS:  5000,
		DeltaFlushMaxBytes:    64 * 1024,
	})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	defer application.Stop()

	pubConn, intConn := dialAppServers(t, application)
	pubCtx := metadata.NewOutgoingContext(ctx, metadata.Pairs("authorization", "Bearer "+clientKey))
	intCtx := metadata.NewOutgoingContext(ctx, metadata.Pairs("authorization", "Bearer "+runtimeToken))

	sessionClient := turingv1.NewSessionServiceClient(pubConn)
	chatClient := turingv1.NewChatServiceClient(pubConn)
	eventClient := turingv1.NewEventServiceClient(pubConn)
	runtimeClient := turingv1.NewRuntimeServiceClient(intConn)

	workerStream, err := runtimeClient.ConnectWorker(intCtx)
	if err != nil {
		t.Fatalf("ConnectWorker: %v", err)
	}
	defer func() { _ = workerStream.CloseSend() }()
	if err := workerStream.Send(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_WorkerReady{
			WorkerReady: &turingv1.RuntimeWorkerReady{
				WorkerId:            "worker-abandon-flush",
				AgentId:             turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
				MaxConcurrentRuns:   1,
				RegistrationId:      "reg_abandon_flush",
				ToolDiscoveryStatus: turingv1.ToolDiscoveryStatus_TOOL_DISCOVERY_STATUS_COMPLETE,
				Capabilities: &turingv1.WorkerCapabilities{
					Models: []*turingv1.ModelCapability{{
						Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
						Model:            "qwen2.5:7b",
						MaxContextTokens: 8192,
					}},
					AgentIds:          []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
					MaxConcurrentRuns: 1,
				},
			},
		},
	}); err != nil {
		t.Fatalf("WorkerReady: %v", err)
	}
	if cmd, err := workerStream.Recv(); err != nil || cmd.GetWorkerAccepted() == nil {
		t.Fatalf("WorkerAccepted = %+v, err = %v", cmd, err)
	}

	sess, err := sessionClient.CreateSession(pubCtx, &turingv1.CreateSessionRequest{Title: "Abandon flush"})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	// Send without IdempotencyKey so client stream disconnect abandons the run.
	streamCtx, cancelStream := context.WithCancel(pubCtx)
	chatStream, err := chatClient.SendMessage(streamCtx, &turingv1.SendMessageRequest{
		SessionId:     sess.GetSessionId(),
		Content:       "disconnect mid-stream",
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:         "qwen2.5:7b",
	})
	if err != nil {
		cancelStream()
		t.Fatalf("SendMessage: %v", err)
	}
	if ev, err := chatStream.Recv(); err != nil || ev.GetRunQueued() == nil {
		cancelStream()
		t.Fatalf("RunQueued = %+v, err = %v", ev, err)
	}
	assignedCmd, err := workerStream.Recv()
	if err != nil || assignedCmd.GetRunAssigned() == nil {
		cancelStream()
		t.Fatalf("RunAssigned = %+v, err = %v", assignedCmd, err)
	}
	job := assignedCmd.GetRunAssigned()

	const wantText = "buffered before client abandon"
	payload, _ := structpb.NewStruct(map[string]any{
		"messageId": job.GetAssistantMessageId(),
		"delta":     wantText,
	})
	if err := workerStream.Send(&turingv1.RuntimeUpdate{
		Update: &turingv1.RuntimeUpdate_Event{
			Event: &turingv1.TuringEvent{
				RunId:   job.GetRunId(),
				Type:    turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA,
				Payload: payload,
			},
		},
	}); err != nil {
		cancelStream()
		t.Fatalf("send delta: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for application.RuntimeService.BufferedDeltaBytes(job.GetRunId()) < len(wantText) {
		if time.Now().After(deadline) {
			cancelStream()
			t.Fatalf("buffered bytes = %d, want %d", application.RuntimeService.BufferedDeltaBytes(job.GetRunId()), len(wantText))
		}
		time.Sleep(5 * time.Millisecond)
	}

	// Disconnect client stream -> triggers ChatService.cancelRun -> BeginRunTerminalFlush + abandonRun.
	cancelStream()
	deadline = time.Now().Add(5 * time.Second)
	for {
		run, err := application.Repository.GetRun(ctx, job.GetRunId())
		if err != nil {
			t.Fatalf("GetRun: %v", err)
		}
		if run.Status == "cancelled" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("run status = %q, want cancelled after client disconnect", run.Status)
		}
		time.Sleep(10 * time.Millisecond)
	}

	listed, err := eventClient.ListEvents(pubCtx, &turingv1.ListEventsRequest{SessionId: sess.GetSessionId(), Limit: 100})
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}
	var (
		joined    strings.Builder
		deltaSeq  int64
		cancelSeq int64
	)
	for _, ev := range listed.GetEvents() {
		switch ev.GetType() {
		case turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA:
			joined.WriteString(ev.GetPayload().GetFields()["delta"].GetStringValue())
			deltaSeq = ev.GetSequence()
		case turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_CANCELLED:
			cancelSeq = ev.GetSequence()
		}
	}
	if joined.String() != wantText {
		t.Fatalf("abandoned run text = %q, want %q", joined.String(), wantText)
	}
	if deltaSeq == 0 || cancelSeq == 0 || deltaSeq >= cancelSeq {
		t.Fatalf("abandoned run ordering violated: deltaSeq=%d cancelSeq=%d", deltaSeq, cancelSeq)
	}
}
