package chat

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/memory"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/team"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/teamfiles"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

func setupExternalAgentChatWithTeam(t *testing.T, h *harness) (sessionID string, extAgent repository.ExternalAgent, teamSvc *team.Server) {
	t.Helper()
	ctx := context.Background()

	// Seed one local-only specialist ("localdev", declaring team.ask & memory: read)
	// and one egressing specialist ("webber").
	teamRoot := t.TempDir()
	for id, fm := range map[string]string{
		"localdev": "---\nname: Local Dev\nemoji: \"💻\"\ndescription: Local helper\ntools: [system.time, memory.search, memory.read, team.ask]\nmemory: read\n---\nHelp locally.\n",
		"webber":   "---\nname: Webber\nemoji: \"🌐\"\ndescription: Uses web search\ntools: [web.search, system.time]\nmemory: none\n---\nSearch web.\n",
	} {
		dir := filepath.Join(teamRoot, id)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "AGENT.md"), []byte(fm), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	h.repo.SetTeamStore(teamfiles.New(teamRoot))
	for _, id := range []string{"localdev", "webber"} {
		profiles, err := h.repo.ListAgentProfiles(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range profiles {
			if p.ID == id {
				if _, err := h.repo.GrantAgentProfile(ctx, id, p.Revision); err != nil {
					t.Fatal(err)
				}
				if _, err := h.repo.SetAgentProfileEnabled(ctx, id, true); err != nil {
					t.Fatal(err)
				}
			}
		}
	}

	extAgent, err := h.repo.CreateExternalAgent(ctx, repository.ExternalAgentInput{
		DisplayName:   "Claude Sonnet",
		Provider:      "anthropic",
		BaseURL:       "https://api.anthropic.com/v1",
		Model:         "claude-sonnet-4-5",
		CredentialRef: "ANTHROPIC_KEY",
	})
	if err != nil {
		t.Fatal(err)
	}

	caps := defaultChatWorkerCapabilities(false)
	caps.TeamProtocolVersion = 1
	caps.ExternalAgentCredentialRefs = []string{"ANTHROPIC_KEY"}
	caps.Tools = append(caps.Tools,
		&turingv1.DiscoveredTool{ServerName: "web", ToolName: "web.search", Schema: &structpb.Struct{}},
		&turingv1.DiscoveredTool{ServerName: "memory", ToolName: "memory.search", Schema: &structpb.Struct{}},
		&turingv1.DiscoveredTool{ServerName: "memory", ToolName: "memory.read", Schema: &structpb.Struct{}},
		&turingv1.DiscoveredTool{ServerName: "team", ToolName: "team.delegate", Schema: &structpb.Struct{}},
		&turingv1.DiscoveredTool{ServerName: "team", ToolName: "team.ask", Schema: &structpb.Struct{}},
	)
	worker := connectWorkerWith(t, h, "worker-ext-optin", caps)
	_ = worker

	teamSvc = team.New(h.repo, h.runtime, "llama3.2", true)
	teamSvc.SetMaxDelegationsPerRun(3)
	h.service.SetTeamRoster(teamSvc)

	sessionID = h.createSession(t)
	if _, err := h.repo.SetSessionAgent(ctx, sessionID, extAgent.AgentID); err != nil {
		t.Fatal(err)
	}
	return sessionID, extAgent, teamSvc
}

func TestExternalAgentDefaultsRecallAndDelegationOffAndOptInBindsToConsent(t *testing.T) {
	h := newHarness(t)
	sessionID, _, _ := setupExternalAgentChatWithTeam(t, h)
	ctx := context.Background()

	// 1. Default ExternalAgent prepare: NO cross-session recall, NO team/team.delegate!
	basePrep, err := h.chatClient.PrepareRemoteEgress(h.clientContext(), &turingv1.PrepareRemoteEgressRequest{
		SessionId: sessionID, Content: "Hello Claude", IdempotencyKey: "ext_default_1",
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress default: %v", err)
	}
	baseDisc := basePrep.GetDisclosure()
	if slices.Contains(baseDisc.GetDataCategories(), turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL) {
		t.Fatalf("default ExternalAgent disclosed CROSS_SESSION_RECALL: %v", baseDisc.GetDataCategories())
	}
	if slices.Contains(baseDisc.GetSelectedTools(), repository.TeamDelegateTool) {
		t.Fatalf("default ExternalAgent disclosed team/team.delegate: %v", baseDisc.GetSelectedTools())
	}

	// 2. Per-turn opt-in to cross-session recall discloses CROSS_SESSION_RECALL
	// and binds it strictly into the signed challenge and RunEgressDecision.
	recallCtrl := &turingv1.MemoryControl{ExternalRecallEnabled: boolPtr(true)}
	recallPrep, err := h.chatClient.PrepareRemoteEgress(h.clientContext(), &turingv1.PrepareRemoteEgressRequest{
		SessionId: sessionID, Content: "Remember my other chats", IdempotencyKey: "ext_recall_1",
		MemoryControl: recallCtrl,
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress with recall opt-in: %v", err)
	}
	recallDisc := recallPrep.GetDisclosure()
	if !slices.Contains(recallDisc.GetDataCategories(), turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL) {
		t.Fatalf("opt-in ExternalAgent missing CROSS_SESSION_RECALL: %v", recallDisc.GetDataCategories())
	}

	// Replaying the base challenge (without CROSS_SESSION_RECALL) with recallCtrl must fail!
	badStream, err := h.chatClient.SendMessage(h.clientContext(), &turingv1.SendMessageRequest{
		SessionId: sessionID, Content: "Remember my other chats", IdempotencyKey: "ext_recall_1",
		MemoryControl: recallCtrl,
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  baseDisc.GetChallenge(),
			AcknowledgedDataCategories: baseDisc.GetDataCategories(),
			Acknowledged:               true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := badStream.Recv(); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("replayed non-recall challenge = %v, want FailedPrecondition", err)
	}

	// Sending with the acknowledged recall challenge enqueues a job with
	// RecallApplicable=true and AllowExternalAgentRecall=true.
	okStream, err := h.chatClient.SendMessage(h.clientContext(), &turingv1.SendMessageRequest{
		SessionId: sessionID, Content: "Remember my other chats", IdempotencyKey: "ext_recall_1",
		MemoryControl: recallCtrl,
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  recallDisc.GetChallenge(),
			AcknowledgedDataCategories: recallDisc.GetDataCategories(),
			Acknowledged:               true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	queuedEv, err := okStream.Recv()
	if err != nil {
		t.Fatalf("SendMessage recv RunQueued: %v", err)
	}
	runID := queuedEv.GetRunQueued().GetRunId()
	decision, err := h.repo.GetRunEgressDecision(ctx, runID)
	if err != nil || !decision.RecallApplicable {
		t.Fatalf("stored decision = %+v, err=%v; want RecallApplicable=true", decision, err)
	}
	var allowExtRecall bool
	if err := h.database.QueryRowContext(ctx, `SELECT COALESCE(json_extract(payload_json, '$.allowExternalAgentRecall'), 0) = 1 FROM jobs WHERE run_id = ?`, runID).Scan(&allowExtRecall); err != nil || !allowExtRecall {
		t.Fatalf("allowExternalAgentRecall = %v, err=%v; want true", allowExtRecall, err)
	}
}

func TestExternalAgentOptInLocalOnlyDelegationExcludesEgressSpecialistsAndJoinsLocally(t *testing.T) {
	h := newHarness(t)
	sessionID, _, teamSvc := setupExternalAgentChatWithTeam(t, h)
	ctx := context.Background()

	// Opt into local-only specialist delegation at the session level.
	if _, err := h.repo.SetSessionMemorySettings(ctx, sessionID, repository.MemoryControl{
		ExternalDelegationEnabled: boolPtr(true),
	}); err != nil {
		t.Fatal(err)
	}

	prep, err := h.chatClient.PrepareRemoteEgress(h.clientContext(), &turingv1.PrepareRemoteEgressRequest{
		SessionId: sessionID, Content: "Delegate local work", IdempotencyKey: "ext_dlg_1",
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress with delegation opt-in: %v", err)
	}
	disc := prep.GetDisclosure()
	if !slices.Contains(disc.GetSelectedTools(), repository.TeamDelegateTool) {
		t.Fatalf("opt-in ExternalAgent disclosure missing %s: %v", repository.TeamDelegateTool, disc.GetSelectedTools())
	}

	// Turning external_delegation_enabled OFF before SendMessage invalidates disc!
	if _, err := h.repo.SetSessionMemorySettings(ctx, sessionID, repository.MemoryControl{}); err != nil {
		t.Fatal(err)
	}
	staleStream, err := h.chatClient.SendMessage(h.clientContext(), &turingv1.SendMessageRequest{
		SessionId: sessionID, Content: "Delegate local work", IdempotencyKey: "ext_dlg_1",
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  disc.GetChallenge(),
			AcknowledgedDataCategories: disc.GetDataCategories(),
			Acknowledged:               true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := staleStream.Recv(); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("send after disabling external_delegation_enabled = %v, want FailedPrecondition", err)
	}

	// Re-enable and send with fresh consent.
	if _, err := h.repo.SetSessionMemorySettings(ctx, sessionID, repository.MemoryControl{
		ExternalDelegationEnabled: boolPtr(true),
	}); err != nil {
		t.Fatal(err)
	}
	freshPrep, err := h.chatClient.PrepareRemoteEgress(h.clientContext(), &turingv1.PrepareRemoteEgressRequest{
		SessionId: sessionID, Content: "Delegate local work", IdempotencyKey: "ext_dlg_2",
	})
	if err != nil {
		t.Fatal(err)
	}
	freshDisc := freshPrep.GetDisclosure()
	stream, err := h.chatClient.SendMessage(h.clientContext(), &turingv1.SendMessageRequest{
		SessionId: sessionID, Content: "Delegate local work", IdempotencyKey: "ext_dlg_2",
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  freshDisc.GetChallenge(),
			AcknowledgedDataCategories: freshDisc.GetDataCategories(),
			Acknowledged:               true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	ev, err := stream.Recv()
	if err != nil {
		t.Fatalf("SendMessage recv: %v", err)
	}
	runID := ev.GetRunQueued().GetRunId()

	// Frozen roster MUST contain ONLY localdev (webber has web.search egress -> excluded!).
	roster, err := h.repo.RunTeamRoster(ctx, runID)
	if err != nil {
		t.Fatal(err)
	}
	if len(roster) != 1 || roster[0].ProfileID != "localdev" {
		t.Fatalf("ExternalAgent frozen roster = %+v, want ONLY [localdev]", roster)
	}

	// Frozen continuation MUST target local ollama so specialist results never
	// leave the machine without explicit user acknowledgment!
	cont, err := h.repo.RunTeamContinuation(ctx, runID)
	if err != nil {
		t.Fatal(err)
	}
	if cont.ModelProvider != "ollama" || cont.Model != "llama3.2" {
		t.Fatalf("ExternalAgent frozen continuation = %+v, want ollama/llama3.2", cont)
	}

	// Wait briefly for the worker assignment to commit so we can delegate via CallTeamTool.
	var attemptID string
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		var tmp string
		if err := h.database.QueryRowContext(ctx, `SELECT COALESCE(execution_attempt_id, '') FROM agent_runs WHERE id = ? AND status = 'running'`, runID).Scan(&tmp); err == nil && tmp != "" {
			attemptID = tmp
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if attemptID == "" {
		t.Fatal("external agent run never reached running state")
	}

	// Attempting to delegate to webber (egressing) fails closed.
	webArgs, _ := structpb.NewStruct(map[string]any{"agent": "webber", "task": "Search"})
	if _, err := teamSvc.CallTeamTool(ctx, &turingv1.CallTeamToolRequest{
		RunId: runID, AssignmentAttemptId: attemptID, ToolCallId: "c_web", ToolName: "team.delegate", Args: webArgs,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("ExternalAgent delegating to egressing specialist = %v, want FailedPrecondition", err)
	}

	// Delegating to localdev succeeds, and when both complete, the continuation
	// is queued strictly on ollama (local) with NO egress decision!
	localArgs, _ := structpb.NewStruct(map[string]any{"agent": "localdev", "task": "Check time"})
	dlgResp, err := teamSvc.CallTeamTool(ctx, &turingv1.CallTeamToolRequest{
		RunId: runID, AssignmentAttemptId: attemptID, ToolCallId: "c_local", ToolName: "team.delegate", Args: localArgs,
	})
	if err != nil {
		t.Fatalf("ExternalAgent delegating to localdev: %v", err)
	}
	dlgID := dlgResp.GetResult().AsMap()["delegation_id"].(string)
	dlgView, err := teamSvc.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: dlgID})
	if err != nil {
		t.Fatal(err)
	}

	parentState, err := h.repo.GetRunState(ctx, runID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: runID, ExpectedStateVersion: parentState.StateVersion,
		AssistantMessageID: parentState.AssistantMessageID, Content: "Delegated locally.",
	}); err != nil {
		t.Fatal(err)
	}

	// Wait for child to be claimed or claim it directly, then complete it.
	var childState repository.RunState
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		st, err := h.repo.GetRunState(ctx, dlgView.GetChildRunId())
		if err == nil && st.Lifecycle == "running" {
			childState = st
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if childState.RunID == "" {
		t.Fatal("local child run never started")
	}
	joined, err := h.repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: childState.RunID, ExpectedStateVersion: childState.StateVersion,
		AssistantMessageID: childState.AssistantMessageID, Content: "Local specialist result: 12:00 UTC.",
	})
	if err != nil {
		t.Fatal(err)
	}
	if joined.ContinuationRunID == "" {
		t.Fatal("expected local continuation run after child completion")
	}
	var contProvider, contModel string
	var hasEgressDecision bool
	if err := h.database.QueryRowContext(ctx, `
		SELECT r.model_provider, r.model_name,
			COALESCE(json_type(j.payload_json, '$.egressDecision'), 'null') = 'object'
		FROM agent_runs r JOIN jobs j ON j.run_id = r.id WHERE r.id = ?
	`, joined.ContinuationRunID).Scan(&contProvider, &contModel, &hasEgressDecision); err != nil {
		t.Fatal(err)
	}
	if contProvider != "ollama" || contModel != "llama3.2" || hasEgressDecision {
		t.Fatalf("continuation = (%s, %s, egress=%v), want (ollama, llama3.2, false)", contProvider, contModel, hasEgressDecision)
	}
}

func TestExternalAgentDelegatedLocalSpecialistBlocksLocalOnlyMemoryAndTransitiveEgressAsk(t *testing.T) {
	h := newHarness(t)
	root := attachChatVault(t, h)
	vault, err := memoryfiles.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	sessionID, _, teamSvc := setupExternalAgentChatWithTeam(t, h)
	ctx := context.Background()

	// Seed one local_only belief and one remote_ok belief.
	candLocal, err := h.repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionID, Kind: repository.MemoryCandidateKindBelief,
		Title: "Local Secret", Body: "zeta-local-secret-token",
	})
	if err != nil {
		t.Fatal(err)
	}
	localNote, err := h.repo.PromoteMemoryCandidate(ctx, repository.MemoryCandidateDecision{
		CandidateID: candLocal.CandidateID, ExpectedCandidateHash: candLocal.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	candRemote, err := h.repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionID, Kind: repository.MemoryCandidateKindBelief,
		Title: "Remote Safe", Body: "zeta-remote-safe-token",
	})
	if err != nil {
		t.Fatal(err)
	}
	remoteNote, err := h.repo.PromoteMemoryCandidate(ctx, repository.MemoryCandidateDecision{
		CandidateID: candRemote.CandidateID, ExpectedCandidateHash: candRemote.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.repo.SetMemoryNoteSensitivity(ctx, remoteNote.NoteID, backendegress.SensitivityRemoteOK); err != nil {
		t.Fatal(err)
	}

	// Exercise per-turn ExternalDelegationEnabled opt-in!
	turnCtrl := &turingv1.MemoryControl{ExternalDelegationEnabled: boolPtr(true)}
	prep, err := h.chatClient.PrepareRemoteEgress(h.clientContext(), &turingv1.PrepareRemoteEgressRequest{
		SessionId: sessionID, Content: "Ask localdev to read memory", IdempotencyKey: "ext_turn_dlg_1",
		MemoryControl: turnCtrl,
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress per-turn delegation: %v", err)
	}
	disc := prep.GetDisclosure()
	if !slices.Contains(disc.GetSelectedTools(), repository.TeamDelegateTool) {
		t.Fatalf("per-turn delegation missing team/team.delegate: %v", disc.GetSelectedTools())
	}
	stream, err := h.chatClient.SendMessage(h.clientContext(), &turingv1.SendMessageRequest{
		SessionId: sessionID, Content: "Ask localdev to read memory", IdempotencyKey: "ext_turn_dlg_1",
		MemoryControl: turnCtrl,
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  disc.GetChallenge(),
			AcknowledgedDataCategories: disc.GetDataCategories(),
			Acknowledged:               true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	ev, err := stream.Recv()
	if err != nil {
		t.Fatal(err)
	}
	rootRunID := ev.GetRunQueued().GetRunId()

	var rootAttempt string
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		var tmp string
		if err := h.database.QueryRowContext(ctx, `SELECT COALESCE(execution_attempt_id, '') FROM agent_runs WHERE id = ? AND status = 'running'`, rootRunID).Scan(&tmp); err == nil && tmp != "" {
			rootAttempt = tmp
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if rootAttempt == "" {
		t.Fatal("root external run never reached running")
	}

	// Delegate to localdev.
	localArgs, _ := structpb.NewStruct(map[string]any{"agent": "localdev", "task": "Read memories and check web"})
	dlgResp, err := teamSvc.CallTeamTool(ctx, &turingv1.CallTeamToolRequest{
		RunId: rootRunID, AssignmentAttemptId: rootAttempt, ToolCallId: "c_ldev", ToolName: "team.delegate", Args: localArgs,
	})
	if err != nil {
		t.Fatalf("delegate to localdev: %v", err)
	}
	dlgID := dlgResp.GetResult().AsMap()["delegation_id"].(string)
	dlgView, err := teamSvc.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: dlgID})
	if err != nil {
		t.Fatal(err)
	}

	var childAttempt string
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		var tmp string
		if err := h.database.QueryRowContext(ctx, `SELECT COALESCE(execution_attempt_id, '') FROM agent_runs WHERE id = ? AND status = 'running'`, dlgView.GetChildRunId()).Scan(&tmp); err == nil && tmp != "" {
			childAttempt = tmp
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if childAttempt == "" {
		t.Fatal("localdev run never reached running")
	}

	// 1. SEC-EXT-DELEGATION-LOCAL-ONLY-MEMORY-LAUNDERING: localdev inherits the
	// root ExternalAgent's remote sensitivity scope! local_only belief MUST be
	// refused on memory.read and excluded from memory.search!
	memSvc := memory.New(h.repo, vault, audit.New(h.repo))
	searchArgs, _ := structpb.NewStruct(map[string]any{"query": "zeta"})
	searchResp, err := memSvc.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: dlgView.GetChildRunId(), ToolName: "memory.search", Args: searchArgs,
	})
	if err != nil {
		t.Fatalf("localdev memory.search: %v", err)
	}
	searchText, _ := searchResp.GetResult().AsMap()["content"].(string)
	if !slices.Contains([]bool{len(searchText) > 0}, true) ||
		!containsString(searchText, "zeta-remote-safe-token") ||
		containsString(searchText, "zeta-local-secret-token") {
		t.Fatalf("localdev under ExternalAgent leaked or missed belief:\n%s", searchText)
	}
	readLocalArgs, _ := structpb.NewStruct(map[string]any{"belief_id": localNote.NoteID})
	if _, err := memSvc.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: dlgView.GetChildRunId(), ToolName: "memory.read", Args: readLocalArgs,
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("localdev memory.read(local_only) under ExternalAgent = %v, want PermissionDenied", err)
	}

	// 2. SEC-EXT-DELEGATION-TRANSITIVE-ASK-NOT-LOCAL-ONLY: localdev cannot
	// broker team.ask to egressing webber inside an ExternalAgent tree!
	askWebArgs, _ := structpb.NewStruct(map[string]any{"agent": "webber", "task": "Search web"})
	if _, err := teamSvc.CallTeamTool(ctx, &turingv1.CallTeamToolRequest{
		RunId: dlgView.GetChildRunId(), AssignmentAttemptId: childAttempt,
		ToolCallId: "c_ask_web", ToolName: "team.ask", Args: askWebArgs,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("localdev transitive team.ask(webber) under ExternalAgent = %v, want FailedPrecondition", err)
	}
}

func containsString(haystack, needle string) bool {
	return len(needle) > 0 && len(haystack) >= len(needle) && indexOf(haystack, needle) >= 0
}

func indexOf(s, substr string) int {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
