package tests

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	runtimetestkit "github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/testkit"
	orchestratortestkit "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/testkit"
	"github.com/mcasillas17/TuringAgent/turing-backend/testsupport/approvalfixture"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
)

func multiSlotClientCtx(ctx context.Context) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+integrationClientKey)
}

func startLocalTurn(
	t *testing.T,
	ctx context.Context,
	chat turingv1.ChatServiceClient,
	sessionID string,
	content string,
) (string, turingv1.ChatService_SendMessageClient) {
	t.Helper()
	stream, err := chat.SendMessage(ctx, &turingv1.SendMessageRequest{
		SessionId:     sessionID,
		Content:       content,
		ContentType:   "text",
		AgentId:       turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:         "fake-local",
	})
	if err != nil {
		t.Fatalf("SendMessage(%s): %v", content, err)
	}
	first, err := stream.Recv()
	if err != nil {
		t.Fatalf("SendMessage(%s) first Recv: %v", content, err)
	}
	if first.GetRunId() == "" {
		t.Fatalf("SendMessage(%s) first event had empty run_id: %+v", content, first)
	}
	return first.GetRunId(), stream
}

func drainStreamAsync(stream turingv1.ChatService_SendMessageClient) {
	go func() {
		for {
			event, err := stream.Recv()
			if err != nil {
				return
			}
			if event.GetRunCompleted() != nil || event.GetRunFailed() != nil || event.GetRunCancelled() != nil {
				return
			}
		}
	}()
}

func waitForApprovalRequestedOnStream(stream turingv1.ChatService_SendMessageClient) (string, error) {
	for {
		event, err := stream.Recv()
		if err != nil {
			return "", fmt.Errorf("Recv waiting for approval_requested: %w", err)
		}
		if req := event.GetApprovalRequested(); req != nil && req.GetApprovalId() != "" {
			drainStreamAsync(stream)
			return req.GetApprovalId(), nil
		}
		if persisted := event.GetPersistedEvent(); persisted != nil &&
			persisted.Type == turingv1.TuringEventType_TURING_EVENT_TYPE_APPROVAL_REQUESTED {
			if id := stringField(persisted.Payload, "approvalId"); id != "" {
				drainStreamAsync(stream)
				return id, nil
			}
		}
		if event.GetRunFailed() != nil || event.GetRunCancelled() != nil || event.GetRunCompleted() != nil {
			return "", fmt.Errorf("run ended before approval_requested: %+v", event)
		}
	}
}

// TestMultiSlotGRPCConcurrencyApprovalsAndCancel exercises real end-to-end
// multi-slot execution across concurrency 2, 4, and 8 over loopback gRPC and
// file-backed WAL SQLite:
//   - parallel attended sessions executing concurrently up to all N slots;
//   - strict per-session turn order (sequential turns in the same session never overlap);
//   - concurrent tool approvals waiting and resuming simultaneously across slots;
//   - explicit CancelRun while sibling runs keep executing without disruption.
//
// (app.New's AttendedReserveSlots wiring under automation load is verified
// directly by TestAppNewWiresAttendedReserveSlotsToRuntimeDispatch in internal/app.)
func TestMultiSlotGRPCConcurrencyApprovalsAndCancel(t *testing.T) {
	for _, concurrency := range []int{2, 4, 8} {
		t.Run(fmt.Sprintf("concurrency_%d", concurrency), func(t *testing.T) {
			runMultiSlotGRPCScenario(t, concurrency)
		})
	}
}

func runMultiSlotGRPCScenario(t *testing.T, concurrency int) {
	t.Helper()
	reserve := 1
	dbPath := filepath.Join(t.TempDir(), fmt.Sprintf("multislot-%d.db", concurrency))

	filesMCP := newFakeMCPServer("files", integrationFilesToken)
	filesMCP.enableCreateToolWithApprovalValidation()
	systemMCP := newFakeMCPServer("system", integrationSystemToken)
	systemMCP.enableTimeTool()
	t.Cleanup(filesMCP.server.Close)
	t.Cleanup(systemMCP.server.Close)

	model := newMultiSlotFakeOllama(concurrency)
	modelServer := httptest.NewServer(model)
	t.Cleanup(modelServer.Close)

	app, err := orchestratortestkit.NewApp(orchestratortestkit.Config{
		ClientAPIKey:             integrationClientKey,
		RuntimeToken:             integrationRuntimeToken,
		ApprovalConsumerToken:    integrationApprovalConsumerToken,
		FilesMCPEnabled:          true,
		ApprovalJWTSecret:        integrationApprovalKey,
		EgressSigningSecret:      "multislot-egress-signing-key",
		DatabasePath:             dbPath,
		LocalModel:               "fake-local",
		OpenAIBaseURL:            modelServer.URL,
		OpenAIModel:              "unused",
		MaxConcurrentRunsGeneral: concurrency,
		AttendedReserveSlots:     reserve,
		MaxToolCallsPerRun:       10,
		ApprovalTTLMS:            30000,
		QueueMaxWaitMS:           60000,
		JobReaperIntervalMS:      1000,
	})
	if err != nil {
		t.Fatal(err)
	}
	publicLis := bufconn.Listen(4 * 1024 * 1024)
	internalLis := bufconn.Listen(4 * 1024 * 1024)
	approvalfixture.Endpoint(t, app)
	go serveBufconn(app.PublicServer, publicLis)
	go serveBufconn(app.InternalServer, internalLis)
	t.Cleanup(func() {
		app.Stop()
		_ = publicLis.Close()
		_ = internalLis.Close()
	})

	publicConn := dialBufconn(t, publicLis)
	internalConn := dialBufconn(t, internalLis)
	chat := turingv1.NewChatServiceClient(publicConn)
	sessions := turingv1.NewSessionServiceClient(publicConn)
	approvals := reviewingApprovalClient{ApprovalServiceClient: turingv1.NewApprovalServiceClient(publicConn)}
	filesMCP.approvalClient = turingv1.NewApprovalServiceClient(internalConn)

	workerCtx, stopWorker := context.WithCancel(context.Background())
	workerDone := make(chan error, 1)
	go func() {
		workerDone <- runtimetestkit.RunWorker(workerCtx, runtimetestkit.WorkerConfig{
			Conn:               internalConn,
			RuntimeToken:       integrationRuntimeToken,
			WorkerID:           fmt.Sprintf("worker-e2e-%d", concurrency),
			MaxConcurrentRuns:  concurrency,
			MaxToolCallsPerRun: 10,
			ApprovalTimeout:    30 * time.Second,
			OpenAIBaseURL:      modelServer.URL,
			OpenAIAPIKey:       integrationOpenAIKey,
			OpenAIModel:        "unused",
			OllamaBaseURL:      modelServer.URL,
			LocalModel:         "fake-local",
			MCPSystemBaseURL:   systemMCP.server.URL,
			MCPFilesBaseURL:    filesMCP.server.URL,
			MCPSystemToken:     integrationSystemToken,
			MCPFilesToken:      integrationFilesToken,
		})
	}()
	t.Cleanup(func() {
		stopWorker()
		<-workerDone
	})

	// Wait for worker registration to become live.
	deadline := time.Now().Add(10 * time.Second)
	for {
		if err := app.ValidateRuntimeRoute(context.Background(), "general_assistant", "ollama", "fake-local"); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("runtime worker never registered local route")
		}
		time.Sleep(10 * time.Millisecond)
	}

	baseCtx, cancelAll := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelAll()
	ctx := multiSlotClientCtx(baseCtx)

	// 1) Prove true N-way parallelism across N distinct sessions using an in-flight barrier.
	parallelRuns := make([]string, concurrency)
	for i := range concurrency {
		sess, err := sessions.CreateSession(ctx, &turingv1.CreateSessionRequest{Title: fmt.Sprintf("Parallel-%d-%d", concurrency, i)})
		if err != nil {
			t.Fatal(err)
		}
		runID, stream := startLocalTurn(t, ctx, chat, sess.SessionId, fmt.Sprintf("BARRIER_TURN_%d", i))
		drainStreamAsync(stream)
		parallelRuns[i] = runID
	}
	waitForAllRunsStatus(t, app.Repository, parallelRuns, "completed", 15*time.Second)
	if peak := model.maxBarrierInFlight.Load(); int(peak) < concurrency {
		t.Fatalf("peak parallel in-flight runs = %d, want %d", peak, concurrency)
	}

	// 2) Prove strict per-session turn order: 3 sequential turns in one session never overlap.
	orderedSess, err := sessions.CreateSession(ctx, &turingv1.CreateSessionRequest{Title: "Ordered"})
	if err != nil {
		t.Fatal(err)
	}
	orderedRuns := make([]string, 3)
	for i := range 3 {
		runID, stream := startLocalTurn(t, ctx, chat, orderedSess.SessionId, fmt.Sprintf("ORDERED_TURN_%d", i))
		drainStreamAsync(stream)
		orderedRuns[i] = runID
	}
	waitForAllRunsStatus(t, app.Repository, orderedRuns, "completed", 15*time.Second)
	if got := model.orderedTrace(); !slices.Equal(got, []string{"ORDERED_TURN_0", "ORDERED_TURN_1", "ORDERED_TURN_2"}) {
		t.Fatalf("same-session execution order = %v, want [ORDERED_TURN_0 ORDERED_TURN_1 ORDERED_TURN_2]", got)
	}
	if model.orderedOverlap.Load() != 0 {
		t.Fatalf("same-session overlaps = %d, want 0", model.orderedOverlap.Load())
	}

	// 3) Prove concurrent tool approvals + explicit CancelRun across active slots.
	approvalRuns := make([]string, min(concurrency, 2))
	approvalStreams := make([]turingv1.ChatService_SendMessageClient, len(approvalRuns))
	for i := range approvalRuns {
		sess, err := sessions.CreateSession(ctx, &turingv1.CreateSessionRequest{Title: fmt.Sprintf("Approval-%d", i)})
		if err != nil {
			t.Fatal(err)
		}
		runID, stream := startLocalTurn(t, ctx, chat, sess.SessionId, fmt.Sprintf("APPROVAL_CREATE_%d", i))
		approvalRuns[i] = runID
		approvalStreams[i] = stream
	}

	// Wait until all approval runs emit approval_requested concurrently!
	pendingIDs := make([]string, len(approvalRuns))
	waitErrs := make(chan error, len(approvalRuns))
	var waitApprovalWG sync.WaitGroup
	for i, stream := range approvalStreams {
		waitApprovalWG.Add(1)
		go func(idx int, s turingv1.ChatService_SendMessageClient) {
			defer waitApprovalWG.Done()
			id, err := waitForApprovalRequestedOnStream(s)
			if err != nil {
				waitErrs <- err
				return
			}
			pendingIDs[idx] = id
		}(i, stream)
	}
	waitApprovalWG.Wait()
	close(waitErrs)
	for err := range waitErrs {
		t.Fatal(err)
	}

	// Approve all pending approvals concurrently from separate goroutines!
	var approveWG sync.WaitGroup
	approveErrs := make(chan error, len(pendingIDs))
	for _, id := range pendingIDs {
		approveWG.Add(1)
		go func(approvalID string) {
			defer approveWG.Done()
			_, err := approvals.ApproveApproval(ctx, &turingv1.ApproveApprovalRequest{
				ApprovalId: approvalID,
				Comment:    "concurrent approval",
			})
			if err != nil {
				approveErrs <- err
			}
		}(id)
	}
	approveWG.Wait()
	close(approveErrs)
	for err := range approveErrs {
		t.Fatalf("concurrent ApproveApproval failed: %v", err)
	}
	waitForAllRunsStatus(t, app.Repository, approvalRuns, "completed", 15*time.Second)

	// Explicit cancellation of a running slow request while a sibling request completes.
	cancelSess, err := sessions.CreateSession(ctx, &turingv1.CreateSessionRequest{Title: "CancelMe"})
	if err != nil {
		t.Fatal(err)
	}
	siblingSess, err := sessions.CreateSession(ctx, &turingv1.CreateSessionRequest{Title: "SiblingFast"})
	if err != nil {
		t.Fatal(err)
	}
	cancelRunID, cancelStream := startLocalTurn(t, ctx, chat, cancelSess.SessionId, "HOLD_UNTIL_CANCEL")
	drainStreamAsync(cancelStream)
	select {
	case <-model.holdEntered:
	case <-time.After(10 * time.Second):
		t.Fatal("HOLD_UNTIL_CANCEL never entered model handler")
	}
	siblingRunID, siblingStream := startLocalTurn(t, ctx, chat, siblingSess.SessionId, "QUICK_SIBLING")
	drainStreamAsync(siblingStream)
	// Sibling finishes WHILE HOLD_UNTIL_CANCEL is still occupying slot 1!
	waitForAllRunsStatus(t, app.Repository, []string{siblingRunID}, "completed", 10*time.Second)

	cancelStart := time.Now()
	if _, err := chat.CancelRun(ctx, &turingv1.CancelRunRequest{
		SessionId:      cancelSess.SessionId,
		RunId:          cancelRunID,
		IdempotencyKey: fmt.Sprintf("cancel-multislot-%d", concurrency),
	}); err != nil {
		t.Fatalf("CancelRun: %v", err)
	}
	waitForRunStatusAndInactive(t, app.Repository, cancelRunID, "cancelled", 10*time.Second)
	cancelLatency := time.Since(cancelStart)
	t.Logf("e2e gRPC multi-slot [concurrency=%d reserve=%d]: peakParallel=%d cancelEndToEnd=%s", concurrency, reserve, model.maxBarrierInFlight.Load(), cancelLatency)
}

// TestMultiSlotGRPCParallelDelegationJoinAndContinuation proves end-to-end
// parallel specialist execution from ONE parent turn at concurrency 4:
// Turing delegates 3 children in a single turn -> the fake Ollama server holds
// all 3 children at a barrier so they MUST run concurrently -> all 3 finish
// simultaneously -> exactly one join + continuation run delivers the combined
// answer to the owner.
func TestMultiSlotGRPCParallelDelegationJoinAndContinuation(t *testing.T) {
	const concurrency = 4
	const reserve = 1
	const childCount = 3

	teamDir := filepath.Join(t.TempDir(), "team")
	profileDir := filepath.Join(teamDir, "research")
	if err := os.MkdirAll(profileDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profileDir, "AGENT.md"), []byte(
		"---\nname: Research\nemoji: \"🔬\"\ndescription: Looks things up\ntools: [skills_list]\nmemory: none\n---\nYou research.\n",
	), 0o600); err != nil {
		t.Fatal(err)
	}

	model := newParallelDelegationOllama(childCount)
	modelServer := httptest.NewServer(model)
	t.Cleanup(modelServer.Close)

	dbPath := filepath.Join(t.TempDir(), "parallel-delegation.db")
	app, err := orchestratortestkit.NewApp(orchestratortestkit.Config{
		ClientAPIKey:             integrationClientKey,
		RuntimeToken:             integrationRuntimeToken,
		ApprovalConsumerToken:    integrationApprovalConsumerToken,
		FilesMCPEnabled:          true,
		ApprovalJWTSecret:        integrationApprovalKey,
		EgressSigningSecret:      "delegation-egress-signing-key",
		DatabasePath:             dbPath,
		LocalModel:               "fake-local",
		OpenAIBaseURL:            modelServer.URL,
		OpenAIModel:              "unused",
		TeamRoot:                 teamDir,
		AgentTeamEnabled:         true,
		MaxDelegationsPerRun:     childCount,
		MaxConcurrentRunsGeneral: concurrency,
		AttendedReserveSlots:     reserve,
		MaxToolCallsPerRun:       10,
		ApprovalTTLMS:            30000,
		QueueMaxWaitMS:           60000,
		JobReaperIntervalMS:      1000,
	})
	if err != nil {
		t.Fatal(err)
	}
	publicLis := bufconn.Listen(4 * 1024 * 1024)
	internalLis := bufconn.Listen(4 * 1024 * 1024)
	go serveBufconn(app.PublicServer, publicLis)
	go serveBufconn(app.InternalServer, internalLis)
	t.Cleanup(func() {
		app.Stop()
		_ = publicLis.Close()
		_ = internalLis.Close()
	})

	publicConn := dialBufconn(t, publicLis)
	internalConn := dialBufconn(t, internalLis)
	chat := turingv1.NewChatServiceClient(publicConn)
	sessions := turingv1.NewSessionServiceClient(publicConn)
	team := turingv1.NewTeamServiceClient(publicConn)

	workerCtx, stopWorker := context.WithCancel(context.Background())
	workerDone := make(chan error, 1)
	go func() {
		workerDone <- runtimetestkit.RunWorker(workerCtx, runtimetestkit.WorkerConfig{
			Conn:               internalConn,
			RuntimeToken:       integrationRuntimeToken,
			WorkerID:           "worker-parallel-team",
			MaxConcurrentRuns:  concurrency,
			MaxToolCallsPerRun: 10,
			OpenAIBaseURL:      modelServer.URL,
			OpenAIAPIKey:       integrationOpenAIKey,
			OpenAIModel:        "unused",
			OllamaBaseURL:      modelServer.URL,
			LocalModel:         "fake-local",
		})
	}()
	t.Cleanup(func() {
		stopWorker()
		<-workerDone
	})

	deadline := time.Now().Add(10 * time.Second)
	for {
		if err := app.ValidateRuntimeRoute(context.Background(), "general_assistant", "ollama", "fake-local"); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("team runtime worker never registered")
		}
		time.Sleep(10 * time.Millisecond)
	}

	baseCtx, cancelAll := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelAll()
	ctx := multiSlotClientCtx(baseCtx)
	profiles, err := team.ListAgentProfiles(ctx, &turingv1.ListAgentProfilesRequest{})
	if err != nil || len(profiles.GetProfiles()) != 1 {
		t.Fatalf("ListAgentProfiles = %+v, %v", profiles, err)
	}
	if _, err := team.GrantAgentProfile(ctx, &turingv1.GrantAgentProfileRequest{
		ProfileId: "research", Revision: profiles.GetProfiles()[0].GetRevision(),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := team.SetAgentProfileEnabled(ctx, &turingv1.SetAgentProfileEnabledRequest{
		ProfileId: "research", Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	// Mark team.delegate safe so all 3 delegations dispatch immediately.
	if _, err := turingv1.NewMcpRegistryServiceClient(publicConn).UpdateToolPolicyByName(ctx, &turingv1.UpdateToolPolicyByNameRequest{
		ServerName: "team", ToolName: "team.delegate", Policy: turingv1.ToolPolicy_TOOL_POLICY_SAFE,
	}); err != nil {
		t.Fatal(err)
	}

	sess, err := sessions.CreateSession(ctx, &turingv1.CreateSessionRequest{Title: "Parallel Team"})
	if err != nil {
		t.Fatal(err)
	}
	_, parentStream := startLocalTurn(t, ctx, chat, sess.SessionId, "Run three parallel research checks.")
	drainStreamAsync(parentStream)

	// Wait until the continuation message appears and completes in the parent session.
	deadline = time.Now().Add(20 * time.Second)
	for {
		msgs, err := sessions.ListMessages(ctx, &turingv1.ListMessagesRequest{SessionId: sess.SessionId})
		if err != nil {
			t.Fatal(err)
		}
		var joinCount int
		var sawContinuation bool
		for _, m := range msgs.GetMessages() {
			if m.GetContentType() == "delegation_results" {
				joinCount++
			}
			if m.GetRole() == turingv1.MessageRole_MESSAGE_ROLE_ASSISTANT && strings.Contains(m.GetContent(), "Combined all 3 parallel results") {
				sawContinuation = true
			}
		}
		if sawContinuation {
			if joinCount != 1 {
				t.Fatalf("delegation_results messages = %d, want exactly 1", joinCount)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for parallel delegation continuation; peakChildParallel=%d continuationCalls=%d",
				model.maxChildInFlight.Load(), model.continuationCalls.Load())
		}
		time.Sleep(20 * time.Millisecond)
	}

	if peak := model.maxChildInFlight.Load(); int(peak) < childCount {
		t.Fatalf("peak parallel specialist children = %d, want %d (proving true parallel child execution)", peak, childCount)
	}
	if contCalls := model.continuationCalls.Load(); contCalls != 1 {
		t.Fatalf("continuation model calls = %d, want exactly 1", contCalls)
	}
}

func TestAppNewRejectsInvalidAttendedReserveSlots(t *testing.T) {
	for _, tc := range []struct {
		name    string
		maxRuns int
		reserve int
	}{
		{name: "negative reserve", maxRuns: 4, reserve: -1},
		{name: "reserve equals concurrency 1", maxRuns: 1, reserve: 1},
		{name: "reserve equals concurrency 4", maxRuns: 4, reserve: 4},
		{name: "reserve exceeds concurrency", maxRuns: 2, reserve: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app, err := orchestratortestkit.NewApp(orchestratortestkit.Config{
				ClientAPIKey:             integrationClientKey,
				RuntimeToken:             integrationRuntimeToken,
				ApprovalConsumerToken:    integrationApprovalConsumerToken,
				ApprovalJWTSecret:        integrationApprovalKey,
				EgressSigningSecret:      "reserve-validation-signing-key",
				DatabasePath:             filepath.Join(t.TempDir(), "invalid-reserve.db"),
				LocalModel:               "fake-local",
				MaxConcurrentRunsGeneral: tc.maxRuns,
				AttendedReserveSlots:     tc.reserve,
			})
			if err == nil {
				app.Stop()
				t.Fatalf("NewApp(maxRuns=%d, reserve=%d) succeeded, want error", tc.maxRuns, tc.reserve)
			}
			if !strings.Contains(err.Error(), "TURING_ATTENDED_RESERVE_SLOTS") {
				t.Fatalf("error = %v, want TURING_ATTENDED_RESERVE_SLOTS validation error", err)
			}
		})
	}
}

func waitForAllRunsStatus(t *testing.T, repo *orchestratortestkit.Repository, runIDs []string, wantStatus string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		allDone := true
		for _, id := range runIDs {
			run, err := repo.GetRun(context.Background(), id)
			if err != nil {
				t.Fatalf("GetRun(%s): %v", id, err)
			}
			if run.Status != wantStatus {
				if run.Status == "failed" || run.Status == "cancelled" {
					t.Fatalf("run %s entered unexpected terminal status %q (want %q)", id, run.Status, wantStatus)
				}
				allDone = false
				break
			}
		}
		if allDone {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %d runs to reach %q", len(runIDs), wantStatus)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func waitForRunStatusAndInactive(t *testing.T, repo *orchestratortestkit.Repository, runID string, wantStatus string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		run, err := repo.GetRun(context.Background(), runID)
		if err != nil {
			t.Fatalf("GetRun(%s): %v", runID, err)
		}
		if run.Status == wantStatus && !run.ExecutionActive {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("run %s = status %q active=%v, want %q inactive", runID, run.Status, run.ExecutionActive, wantStatus)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

type multiSlotFakeOllama struct {
	barrierTarget      int
	barrierMu          sync.Mutex
	barrierArrived     int
	barrierRelease     chan struct{}
	barrierInFlight    atomic.Int32
	maxBarrierInFlight atomic.Int32

	orderedMu       sync.Mutex
	orderedInFlight int
	orderedHistory  []string
	orderedOverlap  atomic.Int32

	holdOnce    sync.Once
	holdEntered chan struct{}
}

func newMultiSlotFakeOllama(barrierTarget int) *multiSlotFakeOllama {
	return &multiSlotFakeOllama{
		barrierTarget:  barrierTarget,
		barrierRelease: make(chan struct{}),
		holdEntered:    make(chan struct{}),
	}
}

func (f *multiSlotFakeOllama) orderedTrace() []string {
	f.orderedMu.Lock()
	defer f.orderedMu.Unlock()
	return slices.Clone(f.orderedHistory)
}

func (f *multiSlotFakeOllama) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	req := string(body)
	w.Header().Set("Content-Type", "application/x-ndjson")

	switch {
	case strings.Contains(req, "BARRIER_TURN_"):
		cur := f.barrierInFlight.Add(1)
		for {
			prev := f.maxBarrierInFlight.Load()
			if cur <= prev || f.maxBarrierInFlight.CompareAndSwap(prev, cur) {
				break
			}
		}
		f.barrierMu.Lock()
		f.barrierArrived++
		if f.barrierArrived >= f.barrierTarget {
			select {
			case <-f.barrierRelease:
			default:
				close(f.barrierRelease)
			}
		}
		f.barrierMu.Unlock()
		select {
		case <-f.barrierRelease:
		case <-r.Context().Done():
			f.barrierInFlight.Add(-1)
			return
		case <-time.After(10 * time.Second):
		}
		f.barrierInFlight.Add(-1)
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":"parallel ok"},"done":true,"done_reason":"stop"}`+"\n")

	case strings.Contains(req, "ORDERED_TURN_"):
		tag := "ORDERED_TURN_0"
		if strings.Contains(req, "ORDERED_TURN_2") {
			tag = "ORDERED_TURN_2"
		} else if strings.Contains(req, "ORDERED_TURN_1") {
			tag = "ORDERED_TURN_1"
		}
		f.orderedMu.Lock()
		f.orderedInFlight++
		if f.orderedInFlight > 1 {
			f.orderedOverlap.Add(1)
		}
		f.orderedHistory = append(f.orderedHistory, tag)
		f.orderedMu.Unlock()
		time.Sleep(15 * time.Millisecond)
		f.orderedMu.Lock()
		f.orderedInFlight--
		f.orderedMu.Unlock()
		_, _ = io.WriteString(w, fmt.Sprintf(`{"message":{"role":"assistant","content":"done %s"},"done":true,"done_reason":"stop"}`+"\n", tag))

	case strings.Contains(req, "APPROVAL_CREATE_") && strings.Contains(req, `"role":"tool"`):
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":"file created"},"done":true,"done_reason":"stop"}`+"\n")

	case strings.Contains(req, "APPROVAL_CREATE_"):
		fileName := "note_0.txt"
		if strings.Contains(req, "APPROVAL_CREATE_1") {
			fileName = "note_1.txt"
		}
		_, _ = io.WriteString(w, fmt.Sprintf(
			`{"message":{"role":"assistant","content":"","tool_calls":[{"function":{"name":"files.create","arguments":{"path":%q,"content":"hello"}}}]},"done":true,"done_reason":"tool_calls"}`+"\n",
			fileName,
		))

	case strings.Contains(req, "HOLD_UNTIL_CANCEL"):
		f.holdOnce.Do(func() { close(f.holdEntered) })
		<-r.Context().Done()

	default:
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":"quick ok"},"done":true,"done_reason":"stop"}`+"\n")
	}
}

type parallelDelegationOllama struct {
	targetChildren    int
	mu                sync.Mutex
	arrived           int
	releaseChildren   chan struct{}
	childInFlight     atomic.Int32
	maxChildInFlight  atomic.Int32
	continuationCalls atomic.Int32
}

func newParallelDelegationOllama(targetChildren int) *parallelDelegationOllama {
	return &parallelDelegationOllama{
		targetChildren:  targetChildren,
		releaseChildren: make(chan struct{}),
	}
}

func (f *parallelDelegationOllama) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	req := string(body)
	w.Header().Set("Content-Type", "application/x-ndjson")

	switch {
	case strings.Contains(req, "TURING_RETRIEVED_DELEGATION_RESULTS"):
		f.continuationCalls.Add(1)
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":"Combined all 3 parallel results."},"done":true,"done_reason":"stop"}`+"\n")

	case strings.Contains(req, "Parallel child task") && !strings.Contains(req, `"team.delegate"`):
		// Hold every specialist child at a barrier until all targetChildren are
		// simultaneously in-flight, proving true multi-slot parallel execution
		// and simultaneous child terminalization!
		cur := f.childInFlight.Add(1)
		for {
			prev := f.maxChildInFlight.Load()
			if cur <= prev || f.maxChildInFlight.CompareAndSwap(prev, cur) {
				break
			}
		}
		f.mu.Lock()
		f.arrived++
		if f.arrived >= f.targetChildren {
			select {
			case <-f.releaseChildren:
			default:
				close(f.releaseChildren)
			}
		}
		f.mu.Unlock()
		select {
		case <-f.releaseChildren:
		case <-r.Context().Done():
			f.childInFlight.Add(-1)
			return
		case <-time.After(10 * time.Second):
		}
		f.childInFlight.Add(-1)
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":"Specialist findings ready."},"done":true,"done_reason":"stop"}`+"\n")

	case strings.Contains(req, `"role":"tool"`):
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":"Delegated all 3 parallel research checks."},"done":true,"done_reason":"stop"}`+"\n")

	case strings.Contains(req, `"team.delegate"`):
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":"","tool_calls":[`+
			`{"function":{"name":"team.delegate","arguments":{"agent":"research","task":"Parallel child task 1"}}},`+
			`{"function":{"name":"team.delegate","arguments":{"agent":"research","task":"Parallel child task 2"}}},`+
			`{"function":{"name":"team.delegate","arguments":{"agent":"research","task":"Parallel child task 3"}}}`+
			`]},"done":true,"done_reason":"tool_calls"}`+"\n")

	default:
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":"ok"},"done":true,"done_reason":"stop"}`+"\n")
	}
}
