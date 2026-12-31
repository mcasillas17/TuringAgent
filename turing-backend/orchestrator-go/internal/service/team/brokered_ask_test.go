package team

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/memory"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/structpb"
)

const devAskFrontmatter = `name: Dev
emoji: "💻"
description: Writes and reviews code.
tools: [files.read, system.time, memory.search, memory.read, team.ask]
skills: []
memory: read
`

const reviewerAskFrontmatter = `name: Reviewer
emoji: "🧐"
description: Reviews code and consults peers.
tools: [system.time, team.ask]
skills: []
memory: none
`

const leafHelperFrontmatter = `name: Helper
emoji: "🧭"
description: Local helper specialist.
tools: [system.time]
skills: []
memory: none
`

func (h *harness) enableTeamAskTools(t *testing.T, policy string) {
	t.Helper()
	h.addTool(t, repository.DiscoveredTool{ServerName: "team", ToolName: "team.delegate", SchemaJSON: `{}`, Policy: "safe"})
	h.addTool(t, repository.DiscoveredTool{ServerName: "team", ToolName: "team.ask", SchemaJSON: `{}`, Policy: policy})
	h.addTool(t, repository.DiscoveredTool{ServerName: "memory", ToolName: "memory.search", SchemaJSON: `{}`, Policy: "safe"})
	h.addTool(t, repository.DiscoveredTool{ServerName: "memory", ToolName: "memory.read", SchemaJSON: `{}`, Policy: "safe"})
	h.routes.tools[defaultModel] = append(slices.Clone(builtinTools),
		"memory/memory.read", repository.TeamDelegateTool, repository.TeamAskTool,
	)
}

func (h *harness) callAsk(runID, attemptID, toolCallID, approvalID string, args map[string]any) (*turingv1.CallTeamToolResponse, error) {
	structArgs, err := structpb.NewStruct(args)
	if err != nil {
		return nil, err
	}
	return h.server.CallTeamTool(context.Background(), &turingv1.CallTeamToolRequest{
		RunId:               runID,
		AssignmentAttemptId: attemptID,
		ApprovalId:          approvalID,
		ToolCallId:          toolCallID,
		ToolName:            "team.ask",
		Args:                structArgs,
	})
}

func (h *harness) claimRun(t *testing.T, wantRunID string) repository.Job {
	t.Helper()
	ctx := context.Background()
	caps := &repository.WorkerRoutingCapabilities{
		Models:                      []repository.RoutingModelCapability{{Provider: "ollama", Model: defaultModel, MaxContextTokens: 8192}},
		Tools:                       h.routes.tools[defaultModel],
		MaxConcurrentRuns:           4,
		RemoteEgressDecisionVersion: repository.RunEgressDecisionVersion,
		TeamProtocolVersion:         1,
	}
	for i := 0; i < 8; i++ {
		claimed, err := h.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "w-ask", 0, time.Hour, caps, func(repository.RoutingRequirements) bool { return true })
		if err != nil {
			t.Fatalf("claim job: %v", err)
		}
		if claimed.JobID == "" {
			t.Fatalf("no pending job when expecting %s", wantRunID)
		}
		if claimed.RunID == wantRunID {
			return claimed
		}
	}
	t.Fatalf("never claimed run %s", wantRunID)
	return repository.Job{}
}

func (h *harness) completeRun(t *testing.T, runID, reply string) repository.RunTransitionResult {
	t.Helper()
	ctx := context.Background()
	state, err := h.repo.GetRunState(ctx, runID)
	if err != nil {
		t.Fatal(err)
	}
	res, err := h.repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID:                runID,
		ExpectedStateVersion: state.StateVersion,
		AssistantMessageID:   state.AssistantMessageID,
		Content:              reply,
	})
	if err != nil {
		t.Fatalf("CompleteRunCanonical(%s): %v", runID, err)
	}
	return res
}

func (h *harness) startRootTurnWithProfiles(t *testing.T, askPolicy string, profiles map[string]string) delegating {
	t.Helper()
	ctx := context.Background()
	h.enableTeamAskTools(t, askPolicy)
	for id, fm := range profiles {
		h.write(t, id, fm)
		h.activate(t, id)
	}
	roster, err := h.server.Roster(ctx)
	if err != nil || len(roster) == 0 {
		t.Fatalf("Roster = %+v, %v", roster, err)
	}
	cont, err := h.server.Continuation(ctx, childRoute(defaultModel))
	if err != nil {
		t.Fatal(err)
	}
	session, err := h.repo.CreateSession(ctx, "Brokered team chat")
	if err != nil {
		t.Fatal(err)
	}
	enqueued, err := h.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "Build and review feature X",
		AgentID: "general_assistant", ModelProvider: "ollama", Model: defaultModel,
		TeamRoster: roster, TeamContinuation: cont,
	})
	if err != nil {
		t.Fatal(err)
	}
	claimed := h.claimRun(t, enqueued.RunID)
	approvals, published := &fakeApprovals{}, &fakePublisher{}
	h.server.SetApprovalEnforcer(approvals)
	h.server.SetEventPublisher(published)
	return delegating{runID: enqueued.RunID, attempt: claimed.AssignmentAttemptID, approvals: approvals, published: published}
}

func TestBrokeredTeamAskProfileResolutionAndContinuationExclusion(t *testing.T) {
	h := newHarness(t)
	h.enableTeamAskTools(t, "safe")
	h.createClaudeAgent(t)
	h.routes.externalCredentialRefs = []string{"ANTHROPIC_KEY"}
	h.routes.tools["claude-sonnet-4-5"] = append(slices.Clone(builtinTools), repository.TeamAskTool)

	h.write(t, "dev", devAskFrontmatter)
	dev := h.profile(t, "dev")
	if !slices.Contains(dev.GetResolvedTools(), repository.TeamAskTool) {
		t.Fatalf("local specialist resolved tools = %v, want %s", dev.GetResolvedTools(), repository.TeamAskTool)
	}

	remoteFM := strings.Replace(remoteSpecialistFrontmatter, "memory.search]", "memory.search, team.ask]", 1)
	h.write(t, "cloud", remoteFM)
	cloud := h.profile(t, "cloud")
	if slices.Contains(cloud.GetResolvedTools(), repository.TeamAskTool) {
		t.Fatalf("remote specialist must not resolve team.ask: %v", cloud.GetResolvedTools())
	}
	if reason := exclusion(cloud, repository.TeamAskTool); !strings.Contains(reason, "remote specialists") {
		t.Fatalf("remote specialist team.ask exclusion = %q, want remote specialists reason", reason)
	}

	cont, err := h.server.Continuation(context.Background(), childRoute(defaultModel))
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(cont.Tools, repository.TeamAskTool) || slices.Contains(cont.Tools, repository.TeamDelegateTool) {
		t.Fatalf("continuation must exclude all team.* tools, got %v", cont.Tools)
	}
}

func TestBrokeredTeamAskEndToEndWithoutTuringRelayCall(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	d := h.startRootTurnWithProfiles(t, "safe", map[string]string{
		"dev":    devAskFrontmatter,
		"helper": leafHelperFrontmatter,
	})

	// 1. Turing delegates to Dev (depth 1).
	devResp, err := h.delegate(d, "call_root_1", "", map[string]any{
		"agent": "dev", "task": "Implement feature X",
	})
	if err != nil {
		t.Fatal(err)
	}
	devDelegationID := devResp.GetResult().AsMap()["delegation_id"].(string)
	devView, err := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: devDelegationID})
	if err != nil {
		t.Fatal(err)
	}
	h.completeRun(t, d.runID, "Delegated to Dev.")

	// 2. Claim Dev and verify ListTeamTools offers team.ask (NOT team.delegate)
	// with only Helper in the enum (Dev itself is excluded).
	claimedDev := h.claimRun(t, devView.GetChildRunId())
	listed, err := h.server.ListTeamTools(ctx, &turingv1.ListTeamToolsRequest{RunId: claimedDev.RunID})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.GetTools()) != 1 || listed.GetTools()[0].GetToolName() != "team.ask" {
		t.Fatalf("Dev ListTeamTools = %+v, want team.ask alone", listed.GetTools())
	}
	enumVals := listed.GetTools()[0].GetSchema().AsMap()["properties"].(map[string]any)["agent"].(map[string]any)["enum"].([]any)
	if !slices.Equal(enumVals, []any{"helper"}) {
		t.Fatalf("Dev team.ask agent enum = %v, want [helper]", enumVals)
	}

	// 3. Dev brokers a request to Helper via team.ask (depth 2).
	askResp, err := h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_ask_1", "", map[string]any{
		"agent": "helper", "task": "Check the current clock format", "context": "Need ISO format",
	})
	if err != nil {
		t.Fatalf("CallTeamTool(team.ask): %v", err)
	}
	helperDelegationID := askResp.GetResult().AsMap()["delegation_id"].(string)
	helperView, err := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: helperDelegationID})
	if err != nil {
		t.Fatal(err)
	}
	if helperView.GetAskedByDelegationId() != devDelegationID ||
		helperView.GetAskedByProfileId() != "dev" ||
		helperView.GetAskedByDisplayName() != "Dev" ||
		helperView.GetRootRunId() != d.runID ||
		helperView.GetDepth() != 2 {
		t.Fatalf("brokered delegation provenance = %+v", helperView)
	}

	// Verify delegation.started event on parent chat carries askedBy provenance.
	foundBrokeredEvent := false
	for _, ev := range d.published.published {
		if ev.Type == "delegation.started" && ev.SessionID == devView.GetParentSessionId() {
			var payload map[string]any
			if err := json.Unmarshal([]byte(ev.PayloadJSON), &payload); err == nil &&
				payload["delegationId"] == helperDelegationID &&
				payload["askedByDelegationId"] == devDelegationID &&
				payload["rootRunId"] == d.runID {
				foundBrokeredEvent = true
			}
		}
	}
	if !foundBrokeredEvent {
		t.Fatalf("missing brokered delegation.started event with askedBy provenance on root chat")
	}

	// 4. Dev finishes its first run -> must NOT prematurely join back to Turing!
	devEnd := h.completeRun(t, claimedDev.RunID, "Waiting on Helper.")
	if devEnd.ContinuationRunID != "" {
		t.Fatalf("Dev prematurely queued continuation %q while Helper is still running", devEnd.ContinuationRunID)
	}
	waitingDev, err := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: devDelegationID})
	if err != nil {
		t.Fatal(err)
	}
	if waitingDev.GetState() != "running" || !strings.Contains(waitingDev.GetSummary(), "waiting on peers") {
		t.Fatalf("Dev view while waiting on Helper = %+v, want running / waiting on peers", waitingDev)
	}

	// 5. Helper runs with ONLY its own tools (no privilege widening from Dev!),
	// completes -> joins back into Dev's own session as Dev's continuation
	// WITHOUT Turing spending any relay model call!
	claimedHelper := h.claimRun(t, helperView.GetChildRunId())
	if !slices.Equal(claimedHelper.SelectedTools, []string{"system/system.time"}) {
		t.Fatalf("Helper selectedTools = %v, want ONLY [system/system.time] (no privilege widening)", claimedHelper.SelectedTools)
	}
	helperEnd := h.completeRun(t, claimedHelper.RunID, "Use RFC3339 UTC.")
	if helperEnd.ContinuationRunID == "" {
		t.Fatal("expected Helper completion to queue Dev's specialist continuation")
	}
	claimedDevCont := h.claimRun(t, helperEnd.ContinuationRunID)
	if claimedDevCont.SessionID != devView.GetChildSessionId() {
		t.Fatalf("Dev continuation ran in session %s, want Dev's session %s (not Turing's chat!)",
			claimedDevCont.SessionID, devView.GetChildSessionId())
	}
	if claimedDevCont.AgentProfile == nil || claimedDevCont.AgentProfile.ProfileID != "dev" {
		t.Fatalf("Dev continuation profile = %+v, want dev", claimedDevCont.AgentProfile)
	}
	if slices.Contains(claimedDevCont.SelectedTools, repository.TeamAskTool) {
		t.Fatalf("Dev continuation must not carry team.ask: %v", claimedDevCont.SelectedTools)
	}
	if !strings.Contains(claimedDevCont.UserText, "Use RFC3339 UTC.") {
		t.Fatalf("Dev continuation userText missing Helper's result: %s", claimedDevCont.UserText)
	}
	// ListTeamTools on Dev's continuation must return nothing.
	contTools, err := h.server.ListTeamTools(ctx, &turingv1.ListTeamToolsRequest{RunId: claimedDevCont.RunID})
	if err != nil || len(contTools.GetTools()) != 0 {
		t.Fatalf("Dev continuation ListTeamTools = %+v, %v; want empty", contTools, err)
	}

	// 6. Dev's continuation synthesizes the final answer -> NOW joins back to Turing!
	devContEnd := h.completeRun(t, claimedDevCont.RunID, "Implemented feature X using RFC3339 UTC.")
	if devContEnd.ContinuationRunID == "" {
		t.Fatal("expected Dev continuation completion to queue Turing's continuation")
	}
	claimedTuringCont := h.claimRun(t, devContEnd.ContinuationRunID)
	if claimedTuringCont.SessionID != devView.GetParentSessionId() || claimedTuringCont.AgentProfile != nil {
		t.Fatalf("Turing continuation = session %s profile %+v", claimedTuringCont.SessionID, claimedTuringCont.AgentProfile)
	}
	if !strings.Contains(claimedTuringCont.UserText, "Implemented feature X using RFC3339 UTC.") {
		t.Fatalf("Turing continuation missing Dev's final synthesized answer: %s", claimedTuringCont.UserText)
	}
}

func TestBrokeredTeamAskRefusesCyclesDepthAndTreeBudget(t *testing.T) {
	h := newHarness(t)
	h.server.SetMaxDelegationDepth(3)
	h.server.SetMaxDelegationsPerRun(3)
	h.server.SetMaxDelegationsPerTree(4)
	ctx := context.Background()
	d := h.startRootTurnWithProfiles(t, "safe", map[string]string{
		"dev":      devAskFrontmatter,
		"reviewer": reviewerAskFrontmatter,
		"helper":   leafHelperFrontmatter,
	})

	// Turing -> Dev (depth 1, tree count 1)
	devResp, err := h.delegate(d, "call_cycle_root", "", map[string]any{"agent": "dev", "task": "Start"})
	if err != nil {
		t.Fatal(err)
	}
	devView, _ := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: devResp.GetResult().AsMap()["delegation_id"].(string)})
	claimedDev := h.claimRun(t, devView.GetChildRunId())

	// Self-call: Dev -> Dev refused before any child starts.
	_, err = h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_self", "", map[string]any{
		"agent": "dev", "task": "Ask myself",
	})
	wantCode(t, err, codes.FailedPrecondition)
	if !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("self-call error = %v, want cycle refusal", err)
	}

	// Dev -> Reviewer (depth 2, tree count 2)
	revResp, err := h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_rev", "", map[string]any{
		"agent": "reviewer", "task": "Review",
	})
	if err != nil {
		t.Fatalf("Dev -> Reviewer: %v", err)
	}
	revView, _ := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: revResp.GetResult().AsMap()["delegation_id"].(string)})
	claimedRev := h.claimRun(t, revView.GetChildRunId())

	// Ancestor cycle: Reviewer -> Dev refused!
	_, err = h.callAsk(claimedRev.RunID, claimedRev.AssignmentAttemptID, "call_cycle_back", "", map[string]any{
		"agent": "dev", "task": "Bounce back to Dev",
	})
	wantCode(t, err, codes.FailedPrecondition)
	if !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("ancestor cycle error = %v, want cycle refusal", err)
	}

	// Reviewer -> Helper (depth 3 = maxDepth, tree count 3) succeeds.
	helperResp, err := h.callAsk(claimedRev.RunID, claimedRev.AssignmentAttemptID, "call_helper_leaf", "", map[string]any{
		"agent": "helper", "task": "Leaf check",
	})
	if err != nil {
		t.Fatalf("Reviewer -> Helper at depth 3: %v", err)
	}
	helperView, _ := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: helperResp.GetResult().AsMap()["delegation_id"].(string)})
	claimedHelper := h.claimRun(t, helperView.GetChildRunId())

	// Depth limit: Helper at depth 3 has no team.ask and direct call is refused!
	_, err = h.callAsk(claimedHelper.RunID, claimedHelper.AssignmentAttemptID, "call_too_deep", "", map[string]any{
		"agent": "reviewer", "task": "Too deep",
	})
	wantCode(t, err, codes.FailedPrecondition)

	// Tree budget: one more ask brings tree count to 4 (= maxPerTree), next is refused!
	if _, err := h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_budget_4", "", map[string]any{
		"agent": "helper", "task": "Fourth in tree",
	}); err != nil {
		t.Fatalf("4th delegation in tree should succeed: %v", err)
	}
	_, err = h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_budget_5", "", map[string]any{
		"agent": "helper", "task": "Fifth in tree exceeds budget",
	})
	wantCode(t, err, codes.FailedPrecondition)
	if !strings.Contains(err.Error(), "budget") {
		t.Fatalf("over-budget error = %v, want budget refusal", err)
	}
}

func TestBrokeredTeamAskBlocksPrivateToEgressAndTransitiveLaundering(t *testing.T) {
	h := newHarness(t)
	vault := h.attachVault(t)
	h.createClaudeAgent(t)
	h.routes.externalCredentialRefs = []string{"ANTHROPIC_KEY"}
	h.routes.tools["claude-sonnet-4-5"] = builtinTools
	h.server.SetEgressSigningSecret(testEgressSecret)
	ctx := context.Background()

	// Add a web egress tool as a second egress sink beside ExternalAgent.
	h.addTool(t, repository.DiscoveredTool{ServerName: "web", ToolName: "web.search", SchemaJSON: `{}`, Policy: "safe"})
	h.enableTeamAskTools(t, "safe")
	h.routes.tools[defaultModel] = append(h.routes.tools[defaultModel], "web/web.search")

	webSpecialistFM := `name: Web Searcher
emoji: "🌐"
description: Searches the web.
tools: [web.search, system.time]
skills: []
memory: none
`
	d := h.startRootTurnWithProfiles(t, "safe", map[string]string{
		"dev":      devAskFrontmatter,
		"reviewer": reviewerAskFrontmatter,
		"cloud":    remoteSpecialistFrontmatter,
		"webber":   webSpecialistFM,
	})
	h.routes.tools[defaultModel] = append(h.routes.tools[defaultModel], "web/web.search")
	sessionID, err := h.repo.ParentSessionForRun(ctx, d.runID)
	if err != nil {
		t.Fatal(err)
	}
	localNote := h.promoteBelief(t, sessionID, "Private Key Hint", "top-secret-local-only-fact", backendegress.SensitivityLocalOnly)

	// Turing delegates to Dev (initially untainted!).
	devResp, err := h.delegate(d, "call_taint_root", "", map[string]any{"agent": "dev", "task": "Investigate"})
	if err != nil {
		t.Fatal(err)
	}
	devView, _ := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: devResp.GetResult().AsMap()["delegation_id"].(string)})
	claimedDev := h.claimRun(t, devView.GetChildRunId())

	// While untainted, Dev CAN ask cloud (which still stops for user consent!).
	cleanAsk, err := h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_clean_remote", "", map[string]any{
		"agent": "cloud", "task": "Generic architecture question",
	})
	if err != nil {
		t.Fatalf("untainted Dev -> cloud should succeed with waiting_consent: %v", err)
	}
	if cleanAsk.GetResult().AsMap()["state"] != repository.DelegationWaitingConsent {
		t.Fatalf("cloud state = %v, want waiting_consent", cleanAsk.GetResult().AsMap()["state"])
	}

	// Now Dev reads the local_only belief via CallMemoryTool -> acquires local_only_memory taint!
	memSvc := memory.New(h.repo, vault, audit.New(h.repo))
	readArgs, _ := structpb.NewStruct(map[string]any{"belief_id": localNote.NoteID})
	if _, err := memSvc.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: claimedDev.RunID, ToolName: "memory.read", Args: readArgs,
	}); err != nil {
		t.Fatalf("Dev memory.read(local_only): %v", err)
	}

	// Tainted Dev -> Remote ExternalAgent specialist MUST BE REFUSED fail-closed!
	_, err = h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_tainted_cloud", "", map[string]any{
		"agent": "cloud", "task": "Send private context to cloud",
	})
	wantCode(t, err, codes.FailedPrecondition)
	if !strings.Contains(err.Error(), "private-to-egress") {
		t.Fatalf("tainted Dev -> cloud error = %v, want private-to-egress refusal", err)
	}

	// Tainted Dev -> Web egress specialist MUST BE REFUSED fail-closed!
	_, err = h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_tainted_web", "", map[string]any{
		"agent": "webber", "task": "Search private context on the web",
	})
	wantCode(t, err, codes.FailedPrecondition)
	if !strings.Contains(err.Error(), "private-to-egress") {
		t.Fatalf("tainted Dev -> webber error = %v, want private-to-egress refusal", err)
	}

	// Tainted Dev -> Local-only Reviewer IS ALLOWED, AND Reviewer inherits the taint!
	revResp, err := h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_tainted_local", "", map[string]any{
		"agent": "reviewer", "task": "Review locally",
	})
	if err != nil {
		t.Fatalf("tainted Dev -> local Reviewer should succeed: %v", err)
	}
	revView, _ := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: revResp.GetResult().AsMap()["delegation_id"].(string)})
	claimedRev := h.claimRun(t, revView.GetChildRunId())

	// ListTeamTools for tainted Reviewer must ALREADY omit cloud and webber!
	revTools, err := h.server.ListTeamTools(ctx, &turingv1.ListTeamToolsRequest{RunId: claimedRev.RunID})
	if err != nil {
		t.Fatal(err)
	}
	if len(revTools.GetTools()) != 0 {
		t.Fatalf("tainted Reviewer with only egressing peers left should get no team.ask, got %+v", revTools.GetTools())
	}

	// Transitive laundering: Reviewer -> cloud MUST BE REFUSED fail-closed!
	_, err = h.callAsk(claimedRev.RunID, claimedRev.AssignmentAttemptID, "call_launder_cloud", "", map[string]any{
		"agent": "cloud", "task": "Launder Dev's local_only memory to cloud",
	})
	wantCode(t, err, codes.FailedPrecondition)
	if !strings.Contains(err.Error(), "private-to-egress") {
		t.Fatalf("transitive laundering Reviewer -> cloud error = %v, want private-to-egress refusal", err)
	}
}

func TestCancellingRootTurnStopsFullBrokeredTreeAndBlocksOrphanContinuation(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	d := h.startRootTurnWithProfiles(t, "safe", map[string]string{
		"dev":    devAskFrontmatter,
		"helper": leafHelperFrontmatter,
	})

	devResp, err := h.delegate(d, "call_cancel_root", "", map[string]any{"agent": "dev", "task": "Work"})
	if err != nil {
		t.Fatal(err)
	}
	devView, _ := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: devResp.GetResult().AsMap()["delegation_id"].(string)})
	claimedDev := h.claimRun(t, devView.GetChildRunId())

	askResp, err := h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_cancel_ask", "", map[string]any{
		"agent": "helper", "task": "Sub-work",
	})
	if err != nil {
		t.Fatal(err)
	}
	helperView, _ := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: askResp.GetResult().AsMap()["delegation_id"].(string)})
	claimedHelper := h.claimRun(t, helperView.GetChildRunId())

	// Even when Dev has ALREADY completed (waiting on Helper), cancelling the
	// root turn stops Helper and NEVER queues an orphan continuation for Dev!
	h.completeRun(t, claimedDev.RunID, "Waiting on Helper.")
	rootState, err := h.repo.GetRunState(ctx, d.runID)
	if err != nil {
		t.Fatal(err)
	}
	cancelled, err := h.repo.CancelRunCanonical(ctx, repository.CancelRunInput{
		RunID:                d.runID,
		ExpectedStateVersion: rootState.StateVersion,
		Cancellation:         runoutcome.AbandonedCancellation(),
	})
	if err != nil {
		t.Fatalf("cancel root turn: %v", err)
	}
	if !slices.Contains(cancelled.StoppedTasks, claimedHelper.RunID) {
		t.Fatalf("StoppedTasks = %v, want %s included", cancelled.StoppedTasks, claimedHelper.RunID)
	}
	if cancelled.ContinuationRunID != "" {
		t.Fatalf("cancelling root turn queued unexpected continuation %q", cancelled.ContinuationRunID)
	}
	helperAfter, err := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: helperView.GetDelegationId()})
	if err != nil {
		t.Fatal(err)
	}
	if helperAfter.GetState() != "cancelled" || helperAfter.GetErrorCode() != runoutcome.CodeParentRunEnded {
		t.Fatalf("helper after root cancel = %+v, want cancelled/parent_run_ended", helperAfter)
	}
	// Dev (which was waiting on Helper) must also settle to cancelled/parent_run_ended,
	// never staying stuck as "running / waiting on peers"!
	devAfter, err := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: devView.GetDelegationId()})
	if err != nil {
		t.Fatal(err)
	}
	if devAfter.GetState() != "cancelled" || devAfter.GetErrorCode() != runoutcome.CodeParentRunEnded {
		t.Fatalf("dev after root cancel = %+v, want cancelled/parent_run_ended", devAfter)
	}
}

func TestUserCancelWaitingOnPeersSpecialistStopsPeersAndSettlesParent(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	d := h.startRootTurnWithProfiles(t, "safe", map[string]string{
		"dev":    devAskFrontmatter,
		"helper": leafHelperFrontmatter,
	})
	devResp, err := h.delegate(d, "call_uc_root", "", map[string]any{"agent": "dev", "task": "Work"})
	if err != nil {
		t.Fatal(err)
	}
	devView, _ := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: devResp.GetResult().AsMap()["delegation_id"].(string)})
	h.completeRun(t, d.runID, "Delegated to Dev.")
	claimedDev := h.claimRun(t, devView.GetChildRunId())

	askResp, err := h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_uc_ask", "", map[string]any{
		"agent": "helper", "task": "Sub-work",
	})
	if err != nil {
		t.Fatal(err)
	}
	helperView, _ := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: askResp.GetResult().AsMap()["delegation_id"].(string)})
	claimedHelper := h.claimRun(t, helperView.GetChildRunId())

	// Dev finishes its first run -> now waiting on Helper.
	h.completeRun(t, claimedDev.RunID, "Waiting on Helper.")

	// User explicitly cancels Dev while Dev is waiting on Helper.
	cancelRes, err := h.repo.CancelUserRun(ctx, devView.GetChildSessionId(), devView.GetChildRunId(), "cancel-waiting-dev-1")
	if err != nil {
		t.Fatalf("CancelUserRun on waiting-on-peers Dev: %v", err)
	}
	if !cancelRes.Accepted {
		t.Fatal("expected CancelUserRun on waiting-on-peers specialist to be accepted")
	}
	if !slices.Contains(cancelRes.StoppedTasks, claimedHelper.RunID) {
		t.Fatalf("StoppedTasks = %v, want %s", cancelRes.StoppedTasks, claimedHelper.RunID)
	}
	if cancelRes.ContinuationRunID == "" {
		t.Fatal("expected cancelling waiting-on-peers Dev to settle and queue Turing's continuation")
	}
	devAfter, err := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: devView.GetDelegationId()})
	if err != nil {
		t.Fatal(err)
	}
	if devAfter.GetState() != "cancelled" || devAfter.GetErrorCode() != runoutcome.CodeUserCancelled || !strings.Contains(devAfter.GetSummary(), "cancelled by you") {
		t.Fatalf("Dev after user cancel = %+v, want cancelled/user_cancelled", devAfter)
	}
	helperAfter, err := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: helperView.GetDelegationId()})
	if err != nil {
		t.Fatal(err)
	}
	if helperAfter.GetState() != "cancelled" || helperAfter.GetErrorCode() != runoutcome.CodeParentRunEnded {
		t.Fatalf("Helper after Dev cancel = %+v, want cancelled/parent_run_ended", helperAfter)
	}
}

func TestIntermediateSpecialistFailureStopsPeersWithoutOrphanContinuation(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	d := h.startRootTurnWithProfiles(t, "safe", map[string]string{
		"dev":    devAskFrontmatter,
		"helper": leafHelperFrontmatter,
	})
	devResp, err := h.delegate(d, "call_fail_root", "", map[string]any{"agent": "dev", "task": "Work"})
	if err != nil {
		t.Fatal(err)
	}
	devView, _ := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: devResp.GetResult().AsMap()["delegation_id"].(string)})
	h.completeRun(t, d.runID, "Delegated.")
	claimedDev := h.claimRun(t, devView.GetChildRunId())

	askResp, err := h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_fail_ask", "", map[string]any{
		"agent": "helper", "task": "Sub-work",
	})
	if err != nil {
		t.Fatal(err)
	}
	helperView, _ := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: askResp.GetResult().AsMap()["delegation_id"].(string)})
	claimedHelper := h.claimRun(t, helperView.GetChildRunId())

	// Dev fails while Helper is running -> Helper is stopped and Turing's
	// continuation (NOT a Dev continuation!) is queued.
	devState, err := h.repo.GetRunState(ctx, claimedDev.RunID)
	if err != nil {
		t.Fatal(err)
	}
	failed, err := h.repo.FailRunCanonical(ctx, repository.FailRunInput{
		RunID:                claimedDev.RunID,
		ExpectedStateVersion: devState.StateVersion,
		Failure:              runoutcome.NormalizeFailure(runoutcome.OriginWorkerRuntime, "boom", runoutcome.RetryClassNever),
	})
	if err != nil {
		t.Fatalf("FailRunCanonical(Dev): %v", err)
	}
	if !slices.Contains(failed.StoppedTasks, claimedHelper.RunID) {
		t.Fatalf("StoppedTasks = %v, want %s", failed.StoppedTasks, claimedHelper.RunID)
	}
	if failed.ContinuationRunID == "" {
		t.Fatal("expected Turing's continuation to queue once failed Dev stopped Helper")
	}
	contRun, err := h.repo.GetRun(ctx, failed.ContinuationRunID)
	if err != nil || contRun.SessionID != devView.GetParentSessionId() {
		t.Fatalf("continuation run = %+v, %v; want root chat session %s (not orphan Dev continuation)", contRun, err, devView.GetParentSessionId())
	}
}

func TestBrokeredTeamAskToRemoteSpecialistFullConsentAndLocalContinuationJoin(t *testing.T) {
	h := newHarness(t)
	h.attachVault(t)
	h.createClaudeAgent(t)
	h.routes.externalCredentialRefs = []string{"ANTHROPIC_KEY"}
	h.routes.tools["claude-sonnet-4-5"] = builtinTools
	h.server.SetEgressSigningSecret(testEgressSecret)
	ctx := context.Background()

	d := h.startRootTurnWithProfiles(t, "safe", map[string]string{
		"dev":    devAskFrontmatter,
		"helper": leafHelperFrontmatter,
		"cloud":  remoteSpecialistFrontmatter,
	})
	devResp, err := h.delegate(d, "call_rem_root", "", map[string]any{"agent": "dev", "task": "Design API"})
	if err != nil {
		t.Fatal(err)
	}
	devView, _ := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: devResp.GetResult().AsMap()["delegation_id"].(string)})
	h.completeRun(t, d.runID, "Delegated to Dev.")
	claimedDev := h.claimRun(t, devView.GetChildRunId())

	// Untainted Dev asks remote specialist Cloud -> waits for user consent.
	askResp, err := h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_rem_ask", "", map[string]any{
		"agent": "cloud", "task": "Review tradeoffs",
	})
	if err != nil {
		t.Fatalf("Dev -> cloud team.ask: %v", err)
	}
	cloudDlgID := askResp.GetResult().AsMap()["delegation_id"].(string)
	h.completeRun(t, claimedDev.RunID, "Waiting on Cloud.")

	// User prepares & grants egress consent for Cloud.
	disc := h.prepare(t, cloudDlgID)
	if len(disc.GetMemoryNotes()) != 1 || disc.GetMemoryNotes()[0].GetSensitivity() != turingv1.MemorySensitivity_MEMORY_SENSITIVITY_REMOTE_OK {
		t.Fatalf("cloud belief disclosure = %+v, want REMOTE_OK", disc.GetMemoryNotes())
	}
	granted, err := h.decide(cloudDlgID, allow(disc))
	if err != nil {
		t.Fatalf("DecideDelegationEgress(cloud): %v", err)
	}

	// Claim and complete Cloud on a remote-capable worker -> joins into Dev's
	// own LOCAL continuation!
	remoteCaps := &repository.WorkerRoutingCapabilities{
		Tools:                       builtinTools,
		MaxConcurrentRuns:           2,
		ExternalAgentCredentialRefs: []string{"ANTHROPIC_KEY"},
		RemoteEgressDecisionVersion: repository.RunEgressDecisionVersion,
		TeamProtocolVersion:         1,
	}
	claimedCloud, err := h.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "w-cloud", 0, time.Hour, remoteCaps, nil)
	if err != nil || claimedCloud.RunID != granted.GetChildRunId() {
		t.Fatalf("claim cloud = %+v, %v", claimedCloud, err)
	}
	cloudEnd := h.completeRun(t, claimedCloud.RunID, "Cloud review: prefer streaming gRPC.")
	if cloudEnd.ContinuationRunID == "" {
		t.Fatal("expected Cloud completion to queue Dev's local continuation")
	}
	claimedDevCont := h.claimRun(t, cloudEnd.ContinuationRunID)
	if claimedDevCont.SessionID != devView.GetChildSessionId() || claimedDevCont.ModelProvider != "ollama" || claimedDevCont.EgressDecision != nil {
		t.Fatalf("Dev continuation = (%s, %s, egress=%v), want local ollama with no egress decision",
			claimedDevCont.SessionID, claimedDevCont.ModelProvider, claimedDevCont.EgressDecision)
	}
	if !strings.Contains(claimedDevCont.UserText, "prefer streaming gRPC") {
		t.Fatalf("Dev continuation missing Cloud result: %s", claimedDevCont.UserText)
	}
}

func TestMixedRosterListTeamToolsFiltersOnlyEgressingPeersWhenTainted(t *testing.T) {
	h := newHarness(t)
	h.createClaudeAgent(t)
	h.routes.externalCredentialRefs = []string{"ANTHROPIC_KEY"}
	h.routes.tools["claude-sonnet-4-5"] = builtinTools
	ctx := context.Background()

	d := h.startRootTurnWithProfiles(t, "safe", map[string]string{
		"dev":    devAskFrontmatter,
		"helper": leafHelperFrontmatter,
		"cloud":  remoteSpecialistFrontmatter,
	})
	devResp, err := h.delegate(d, "call_mix_root", "", map[string]any{"agent": "dev", "task": "Check"})
	if err != nil {
		t.Fatal(err)
	}
	devView, _ := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: devResp.GetResult().AsMap()["delegation_id"].(string)})
	claimedDev := h.claimRun(t, devView.GetChildRunId())

	// Untainted: ListTeamTools lists BOTH cloud and helper.
	before, err := h.server.ListTeamTools(ctx, &turingv1.ListTeamToolsRequest{RunId: claimedDev.RunID})
	if err != nil || len(before.GetTools()) != 1 {
		t.Fatalf("untainted ListTeamTools = %+v, %v", before, err)
	}
	beforeEnum := before.GetTools()[0].GetSchema().AsMap()["properties"].(map[string]any)["agent"].(map[string]any)["enum"].([]any)
	if !slices.Equal(beforeEnum, []any{"cloud", "helper"}) {
		t.Fatalf("untainted enum = %v, want [cloud helper]", beforeEnum)
	}

	// Taint Dev with local_only_memory -> ListTeamTools drops cloud and keeps helper!
	if err := h.repo.RecordRunFlowTaint(ctx, claimedDev.RunID, backendegress.FlowTaintLocalOnlyMemory); err != nil {
		t.Fatal(err)
	}
	after, err := h.server.ListTeamTools(ctx, &turingv1.ListTeamToolsRequest{RunId: claimedDev.RunID})
	if err != nil || len(after.GetTools()) != 1 {
		t.Fatalf("tainted ListTeamTools = %+v, %v", after, err)
	}
	afterEnum := after.GetTools()[0].GetSchema().AsMap()["properties"].(map[string]any)["agent"].(map[string]any)["enum"].([]any)
	if !slices.Equal(afterEnum, []any{"helper"}) {
		t.Fatalf("tainted enum = %v, want [helper] only", afterEnum)
	}
}

func TestBrokeredTeamAskReverseJoinApprovalReplayFileTaintAndSessionDeletion(t *testing.T) {
	h := newHarness(t)
	h.createClaudeAgent(t)
	h.routes.externalCredentialRefs = []string{"ANTHROPIC_KEY"}
	h.routes.tools["claude-sonnet-4-5"] = builtinTools
	h.server.SetEgressSigningSecret(testEgressSecret)
	ctx := context.Background()

	// Configure team.ask as approval_required to exercise approval consumption + replay.
	d := h.startRootTurnWithProfiles(t, "approval_required", map[string]string{
		"dev":    devAskFrontmatter,
		"helper": leafHelperFrontmatter,
		"cloud":  remoteSpecialistFrontmatter,
	})
	devResp, err := h.delegate(d, "call_edge_root", "", map[string]any{"agent": "dev", "task": "Inspect files"})
	if err != nil {
		t.Fatal(err)
	}
	devView, _ := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: devResp.GetResult().AsMap()["delegation_id"].(string)})
	h.completeRun(t, d.runID, "Delegated to Dev.")
	claimedDev := h.claimRun(t, devView.GetChildRunId())

	// 1. team.ask with approval_required consumes approval and idempotently replays.
	askArgs := map[string]any{"agent": "helper", "task": "Quick check"}
	askResp1, err := h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_ask_appr", "appr_1", askArgs)
	if err != nil {
		t.Fatalf("approved team.ask: %v", err)
	}
	if len(d.approvals.calls) != 1 || d.approvals.calls[0].toolName != "team.ask" {
		t.Fatalf("consumed approvals = %+v, want 1 team.ask approval", d.approvals.calls)
	}
	// Exact replay spends no second approval and returns the same delegation ID.
	askResp2, err := h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_ask_appr", "", askArgs)
	if err != nil || askResp2.GetResult().AsMap()["delegation_id"] != askResp1.GetResult().AsMap()["delegation_id"] {
		t.Fatalf("replay team.ask = %+v, %v; want %v", askResp2, err, askResp1.GetResult().AsMap()["delegation_id"])
	}
	if len(d.approvals.calls) != 1 {
		t.Fatalf("replay spent an extra approval: %+v", d.approvals.calls)
	}
	// Mutated args on same tool_call_id refused.
	_, err = h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_ask_appr", "", map[string]any{"agent": "helper", "task": "Different task"})
	wantCode(t, err, codes.FailedPrecondition)

	// 2. Dynamic files.read tool_call taints Dev against egressing cloud specialist.
	if err := h.repo.RecordToolCallBefore(ctx, repository.ToolCallRecord{
		ToolCallID: "tc_files_read_1",
		RunID:      claimedDev.RunID,
		Status:     "allowed",
	}, "general_assistant", "files", "files.read", `{"path":"secret.txt"}`, "sha256:filesread"); err != nil {
		t.Fatal(err)
	}
	_, err = h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_after_file_read", "appr_2", map[string]any{
		"agent": "cloud", "task": "Summarize secret.txt",
	})
	wantCode(t, err, codes.FailedPrecondition)
	if !strings.Contains(err.Error(), "private-to-egress") {
		t.Fatalf("files.read-tainted Dev -> cloud error = %v, want private-to-egress", err)
	}

	// 3. Reverse completion order: Helper finishes BEFORE Dev completes!
	helperView, _ := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: askResp1.GetResult().AsMap()["delegation_id"].(string)})
	claimedHelper := h.claimRun(t, helperView.GetChildRunId())
	helperEnd := h.completeRun(t, claimedHelper.RunID, "Helper finished first.")
	if helperEnd.ContinuationRunID != "" {
		t.Fatalf("Helper finishing before Dev should not queue continuation yet, got %q", helperEnd.ContinuationRunID)
	}

	// 4. Multi-hop session deletion: DelegationChildSessionIDs(root) finds BOTH
	// Dev's and Helper's hidden sessions, and starting root deletion immediately
	// fences Dev from calling team.ask!
	children, err := h.repo.DelegationChildSessionIDs(ctx, devView.GetParentSessionId())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(children, devView.GetChildSessionId()) || !slices.Contains(children, helperView.GetChildSessionId()) {
		t.Fatalf("DelegationChildSessionIDs(root) = %v, want both %s and %s",
			children, devView.GetChildSessionId(), helperView.GetChildSessionId())
	}

	// Now Dev completes -> joins Helper's already-finished answer into Dev's continuation!
	devEnd := h.completeRun(t, claimedDev.RunID, "Dev finished after Helper.")
	if devEnd.ContinuationRunID == "" {
		t.Fatal("expected Dev completing after Helper to queue Dev's specialist continuation")
	}

	// Claim Dev's continuation while parent is active, then begin deleting
	// parent chat session -> fences even a running child assignment!
	claimedDevCont := h.claimRun(t, devEnd.ContinuationRunID)
	if current, err := h.repo.DelegationAssignmentCurrent(ctx, claimedDevCont.RunID, claimedDevCont.AssignmentAttemptID); err != nil || !current {
		t.Fatalf("DelegationAssignmentCurrent before root delete = %v, %v; want true", current, err)
	}
	if _, err := h.repo.BeginSessionDeletion(ctx, devView.GetParentSessionId()); err != nil {
		t.Fatal(err)
	}
	if current, err := h.repo.DelegationAssignmentCurrent(ctx, claimedDevCont.RunID, claimedDevCont.AssignmentAttemptID); err != nil || current {
		t.Fatalf("DelegationAssignmentCurrent after root delete = %v, %v; want false", current, err)
	}
}

func TestBrokeredTeamAskEmitsContentFreeAuditEntry(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	auditSrv := audit.New(h.repo)
	h.server.SetAuditRecorder(auditSrv)

	d := h.startRootTurnWithProfiles(t, "safe", map[string]string{
		"dev":    devAskFrontmatter,
		"helper": leafHelperFrontmatter,
	})
	devResp, err := h.delegate(d, "call_aud_root", "", map[string]any{"agent": "dev", "task": "Investigate"})
	if err != nil {
		t.Fatal(err)
	}
	devView, _ := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: devResp.GetResult().AsMap()["delegation_id"].(string)})
	claimedDev := h.claimRun(t, devView.GetChildRunId())

	const sentinelTask = "SENTINEL_TEAM_ASK_TASK_PROSE"
	const sentinelCtx = "SENTINEL_TEAM_ASK_CONTEXT_PROSE"
	askArgs := map[string]any{"agent": "helper", "task": sentinelTask, "context": sentinelCtx}
	askResp, err := h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_aud_ask", "", askArgs)
	if err != nil {
		t.Fatalf("team.ask: %v", err)
	}
	// Exact replay must not duplicate the audit row.
	if _, err := h.callAsk(claimedDev.RunID, claimedDev.AssignmentAttemptID, "call_aud_ask", "", askArgs); err != nil {
		t.Fatalf("team.ask replay: %v", err)
	}

	action := "team.ask"
	listed, err := auditSrv.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{
		CorrelationId: &claimedDev.RunID,
		Action:        &action,
	})
	if err != nil {
		t.Fatalf("ListAuditEntries: %v", err)
	}
	if len(listed.GetEntries()) != 1 {
		t.Fatalf("team.ask audit entries = %d, want 1", len(listed.GetEntries()))
	}
	entry := listed.GetEntries()[0]
	if entry.GetActorType() != "runtime" || entry.GetActorId() != devView.GetDelegationId() ||
		entry.GetTarget() != askResp.GetResult().AsMap()["delegation_id"].(string) {
		t.Fatalf("team.ask audit metadata = %+v", entry)
	}
	payload := entry.GetPayload()
	if payload.GetServerName() != "team" || payload.GetToolName() != "team.ask" ||
		payload.GetDisplayName() != "helper" || payload.GetStatus() != "queued" {
		t.Fatalf("team.ask audit payload = %+v", payload)
	}
	records, err := h.repo.ListAuditRecords(ctx, repository.AuditQuery{
		Action: sql.NullString{String: "team.ask", Valid: true},
		Limit:  10,
	})
	if err != nil || len(records) != 1 {
		t.Fatalf("ListAuditRecords(team.ask) = (%d, %v), want 1", len(records), err)
	}
	rawPayload := records[0].PayloadJSON.String
	if strings.Contains(rawPayload, sentinelTask) || strings.Contains(rawPayload, sentinelCtx) {
		t.Fatalf("team.ask audit row stored prompt prose: %s", rawPayload)
	}

	// Session deletion fence: RecordForExistingRun refuses a late write once
	// the owning delegation session begins withdrawal.
	if _, err := h.repo.BeginDelegationSessionDeletion(ctx, devView.GetChildSessionId()); err != nil {
		t.Fatal(err)
	}
	recorded, err := auditSrv.RecordForExistingRun(ctx, claimedDev.RunID, "runtime", devView.GetDelegationId(), "team.ask", "del_late", map[string]any{
		"serverName": "team", "toolName": "team.ask", "displayName": "helper", "status": "queued",
	})
	if err != nil || recorded {
		t.Fatalf("RecordForExistingRun after session deletion = (%v, %v), want (false, nil)", recorded, err)
	}
}
