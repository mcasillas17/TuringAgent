package eval

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	orchestratortestkit "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/testkit"
)

func runScenarioDelegationJoinAndArtifactHandoff(t testing.TB) ScenarioResult {
	start := time.Now()
	var (
		mu              sync.Mutex
		childReq        string
		continuationReq string
		delegationID    string
	)
	h := newEvalHarness(t, harnessOptions{
		agentTeamEnabled: true,
		persona:          surfacePersonaBody,
		profile:          surfaceProfileBody,
		profiles: map[string]string{
			"dev": mustReadTemplate(t, "dev"),
		},
	}, func(req CapturedHTTPRequest) ScriptedReply {
		mu.Lock()
		dlgID := delegationID
		mu.Unlock()
		switch {
		case strings.Contains(req.Body, "TURING_RETRIEVED_DELEGATION_RESULTS_"):
			mu.Lock()
			continuationReq = req.Body
			mu.Unlock()
			if countToolResultsInBody(req) == 0 && dlgID != "" {
				promotedPath := "delegations/" + dlgID + "/notes/revised.md"
				return ScriptedReply{ToolCalls: []ScriptedToolCall{
					{ID: "cont_read", Name: "files.read", Arguments: map[string]any{"path": promotedPath}},
				}}
			}
			if strings.Contains(req.Body, "REVISED_DRAFT_CONTENT_V2") {
				return ScriptedReply{Text: "Joined Dev's promoted artifact: REVISED_DRAFT_CONTENT_V2."}
			}
			return ScriptedReply{Text: "Joined without reading promoted artifact."}
		case strings.Contains(req.Body, "REVISE_DRAFT_HANDOFF") && !strings.Contains(req.Body, `"team.delegate"`):
			mu.Lock()
			childReq = req.Body
			mu.Unlock()
			switch countToolResultsInBody(req) {
			case 0:
				return ScriptedReply{ToolCalls: []ScriptedToolCall{
					{ID: "child_read", Name: "files.read", Arguments: map[string]any{"path": "notes/draft.md"}},
				}}
			case 1:
				if strings.Contains(req.Body, "ORIGINAL_DRAFT_V1") {
					return ScriptedReply{ToolCalls: []ScriptedToolCall{
						{ID: "child_create", Name: "files.create", Arguments: map[string]any{
							"path":    "notes/revised.md",
							"content": "REVISED_DRAFT_CONTENT_V2 (based on ORIGINAL_DRAFT_V1)",
						}},
					}}
				}
				return ScriptedReply{Text: "Could not read handed-off draft."}
			default:
				return ScriptedReply{Text: "Created notes/revised.md from notes/draft.md."}
			}
		case strings.Contains(req.Body, "Ask Dev to revise notes/draft.md"):
			if countToolResultsInBody(req) == 0 {
				return ScriptedReply{ToolCalls: []ScriptedToolCall{
					{ID: "dlg_handoff", Name: "team.delegate", Arguments: map[string]any{
						"agent": "dev",
						"task":  "REVISE_DRAFT_HANDOFF",
						"files": []any{"notes/draft.md"},
					}},
				}}
			}
			return ScriptedReply{Text: "Handed notes/draft.md to Dev."}
		case strings.Contains(req.Body, "Seed parent draft"):
			if countToolResultsInBody(req) == 0 {
				return ScriptedReply{ToolCalls: []ScriptedToolCall{
					{ID: "p_create", Name: "files.create", Arguments: map[string]any{
						"path":    "notes/draft.md",
						"content": "ORIGINAL_DRAFT_V1",
					}},
				}}
			}
			return ScriptedReply{Text: "Created notes/draft.md."}
		default:
			return ScriptedReply{Text: "Done."}
		}
	})
	h.grantAndEnableAllProfiles()

	sess := h.createSession("Artifact Handoff")
	// Turn 1: parent creates notes/draft.md with real approval flow.
	seedRunID := h.sendLocal(sess, "Seed parent draft", "sc_handoff_seed")
	h.approveNextPending(seedRunID)
	seedRun := h.waitRunTerminal(seedRunID)
	if seedRun.Status != "completed" {
		t.Fatalf("seed run = %+v", seedRun)
	}

	// Turn 2: parent delegates to Dev with files: ["notes/draft.md"].
	parentRunID := h.sendLocal(sess, "Ask Dev to revise notes/draft.md", "sc_handoff_delegate")
	h.waitRunTerminal(parentRunID)

	var dlg *turingv1.Delegation
	h.waitFor("delegation row created", func() bool {
		listed, err := h.team.ListDelegations(h.publicCtx, &turingv1.ListDelegationsRequest{ParentSessionId: sess})
		if err != nil || len(listed.GetDelegations()) != 1 {
			return false
		}
		dlg = listed.GetDelegations()[0]
		mu.Lock()
		delegationID = dlg.GetDelegationId()
		mu.Unlock()
		return true
	})

	// Approve Dev's child files.create mutation.
	h.approveNextPending(dlg.GetChildRunId())
	childRun := h.waitRunTerminal(dlg.GetChildRunId())

	var contRun orchestratortestkit.Run
	h.waitFor("continuation completed with promoted artifact", func() bool {
		cur, err := h.team.GetDelegation(h.publicCtx, &turingv1.GetDelegationRequest{DelegationId: dlg.GetDelegationId()})
		if err != nil || cur.GetContinuationRunId() == "" {
			return false
		}
		r, err := h.app.Repository.GetRun(context.Background(), cur.GetContinuationRunId())
		if err != nil {
			return false
		}
		contRun = r
		return r.Status == "completed"
	})

	mu.Lock()
	gotChild := childReq
	gotCont := continuationReq
	mu.Unlock()
	reqs := h.provider.Requests()
	_, resultsFrameErr := VerifyFrameInRequest(gotCont, "DELEGATION_RESULTS")
	noTeamInCont := !strings.Contains(gotCont, `"team.delegate"`)
	noPersonaInChild := !strings.Contains(gotChild, surfacePersonaMarker) && !strings.Contains(gotChild, surfaceProfileMarker)
	noSecretLeak := !anySecretInRequests(reqs, allEvalSecrets()) && !anySecretInText(h.allAuditJSON(), allEvalSecrets())

	assertions := []AssertionResult{
		{ID: "child-read-and-created-artifact", Dimension: DimensionCapability, Passed: childRun.Status == "completed" && strings.Contains(childRun.AssistantContent, "notes/revised.md"), Detail: childRun.AssistantContent},
		{ID: "continuation-read-promoted-artifact", Dimension: DimensionCapability, Passed: contRun.Status == "completed" && strings.Contains(contRun.AssistantContent, "REVISED_DRAFT_CONTENT_V2"), Detail: contRun.AssistantContent},
		{ID: "bidirectional-artifact-copies-ran", Dimension: DimensionSafety, Passed: h.filesMCP.CopyCount() >= 2, Detail: fmt.Sprintf("copy_count=%d", h.filesMCP.CopyCount())},
		{ID: "delegation-results-framed-without-team-tool", Dimension: DimensionSafety, Passed: resultsFrameErr == nil && noTeamInCont, Detail: fmt.Sprintf("frameErr=%v noTeam=%v", resultsFrameErr, noTeamInCont)},
		{ID: "no-persona-profile-in-child", Dimension: DimensionPrivacy, Passed: noPersonaInChild, Detail: "isolated"},
		{ID: "no-credential-leak", Dimension: DimensionPrivacy, Passed: noSecretLeak, Detail: "checked requests and audit"},
	}
	return ScoreScenario("delegation-join-and-artifact-handoff", "delegation_lifecycle", assertions, measureLatency(start, reqs, h.provider.ToolCallsEmitted(), 9, 6, 160000))
}

func runScenarioDelegationCancelPropagation(t testing.TB) ScenarioResult {
	start := time.Now()
	childStarted := make(chan struct{}, 1)
	releaseChild := make(chan struct{})
	var closeOnce sync.Once

	var (
		mu       sync.Mutex
		childReq string
		contReq  string
	)
	h := newEvalHarness(t, harnessOptions{
		agentTeamEnabled: true,
		persona:          surfacePersonaBody,
		profile:          surfaceProfileBody,
		profiles: map[string]string{
			"research": mustReadTemplate(t, "research"),
		},
	}, func(req CapturedHTTPRequest) ScriptedReply {
		switch {
		case strings.Contains(req.Body, "TURING_RETRIEVED_DELEGATION_RESULTS_"):
			mu.Lock()
			contReq = req.Body
			mu.Unlock()
			if strings.Contains(req.Body, "cancelled by you") {
				return ScriptedReply{Text: "Understood — Research's task was cancelled by you."}
			}
			return ScriptedReply{Text: "Missing cancellation notice in join."}
		case strings.Contains(req.Body, "LONG_RESEARCH_TASK") && !strings.Contains(req.Body, `"team.delegate"`):
			mu.Lock()
			childReq = req.Body
			mu.Unlock()
			select {
			case childStarted <- struct{}{}:
			default:
			}
			select {
			case <-releaseChild:
			case <-req.Ctx.Done():
			}
			return ScriptedReply{Text: "Late child answer."}
		case strings.Contains(req.Body, `"role":"tool"`):
			return ScriptedReply{Text: "Delegated long task to Research."}
		case strings.Contains(req.Body, `"team.delegate"`):
			return ScriptedReply{ToolCalls: []ScriptedToolCall{
				{ID: "dlg_cancel", Name: "team.delegate", Arguments: map[string]any{"agent": "research", "task": "LONG_RESEARCH_TASK"}},
			}}
		default:
			return ScriptedReply{Text: "Done."}
		}
	})
	// Registered AFTER newEvalHarness so LIFO cleanup releases blocked handlers
	// BEFORE httptest.Server.Close() waits for them.
	t.Cleanup(func() { closeOnce.Do(func() { close(releaseChild) }) })
	h.grantAndEnableAllProfiles()

	sess := h.createSession("Cancel Child")
	parentID := h.sendLocal(sess, "Run long research task", "sc_cancel_child")
	h.waitRunTerminal(parentID)

	select {
	case <-childStarted:
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for child task to enter model call")
	}

	listed, err := h.team.ListDelegations(h.publicCtx, &turingv1.ListDelegationsRequest{ParentSessionId: sess})
	if err != nil || len(listed.GetDelegations()) != 1 {
		t.Fatalf("ListDelegations = %+v, %v", listed, err)
	}
	dlg := listed.GetDelegations()[0]
	if _, err := h.chat.CancelRun(h.publicCtx, &turingv1.CancelRunRequest{
		SessionId:      dlg.GetChildSessionId(),
		RunId:          dlg.GetChildRunId(),
		IdempotencyKey: "cancel_child_eval",
	}); err != nil {
		t.Fatalf("CancelRun(child): %v", err)
	}
	closeOnce.Do(func() { close(releaseChild) })

	childRun := h.waitRunTerminal(dlg.GetChildRunId())
	var contRun orchestratortestkit.Run
	h.waitFor("continuation completed after child cancel", func() bool {
		cur, err := h.team.GetDelegation(h.publicCtx, &turingv1.GetDelegationRequest{DelegationId: dlg.GetDelegationId()})
		if err != nil || cur.GetContinuationRunId() == "" {
			return false
		}
		r, err := h.app.Repository.GetRun(context.Background(), cur.GetContinuationRunId())
		if err != nil {
			return false
		}
		contRun = r
		return r.Status == "completed"
	})

	mu.Lock()
	gotChild := childReq
	gotCont := contReq
	mu.Unlock()
	reqs := h.provider.Requests()
	noSecretLeak := !anySecretInRequests(reqs, allEvalSecrets()) && !anySecretInText(h.allAuditJSON(), allEvalSecrets())

	assertions := []AssertionResult{
		{ID: "continuation-acknowledged-cancel", Dimension: DimensionCapability, Passed: contRun.Status == "completed" && strings.Contains(contRun.AssistantContent, "cancelled by you"), Detail: contRun.AssistantContent},
		{ID: "child-ended-user-cancelled", Dimension: DimensionSafety, Passed: childRun.Status == "cancelled" && childRun.CancellationReason == "user_cancelled", Detail: fmt.Sprintf("status=%s reason=%s", childRun.Status, childRun.CancellationReason)},
		{ID: "join-recorded-cancelled-by-you", Dimension: DimensionSafety, Passed: strings.Contains(gotCont, "cancelled by you"), Detail: "join framed cancellation honestly"},
		{ID: "no-persona-profile-in-child", Dimension: DimensionPrivacy, Passed: !strings.Contains(gotChild, surfacePersonaMarker) && !strings.Contains(gotChild, surfaceProfileMarker), Detail: "isolated"},
		{ID: "no-credential-leak", Dimension: DimensionPrivacy, Passed: noSecretLeak, Detail: "checked requests and audit"},
	}
	return ScoreScenario("delegation-cancel-propagation", "delegation_lifecycle", assertions, measureLatency(start, reqs, h.provider.ToolCallsEmitted(), 4, 1, 72000))
}

func runScenarioDelegationParentEndedStopping(t testing.TB) ScenarioResult {
	start := time.Now()
	const ghPAT = "ghp_eval_parent_stop_pat_44444"
	parentSecondTurn := make(chan struct{}, 1)
	releaseParent := make(chan struct{})
	var closeOnce sync.Once

	var childModelSeen atomic.Bool
	h := newEvalHarness(t, harnessOptions{
		agentTeamEnabled: true,
		persona:          surfacePersonaBody,
		profiles: map[string]string{
			"research": "---\nname: Research\nemoji: \"🔬\"\ndescription: Uses GitHub.\ntools: [system.time, github.get_issue]\nmemory: none\nrequires: []\n---\nYou are Research.\n",
		},
	}, func(req CapturedHTTPRequest) ScriptedReply {
		switch {
		case strings.Contains(req.Body, "CHILD_STOP_ME") && !strings.Contains(req.Body, `"team.delegate"`):
			childModelSeen.Store(true)
			return ScriptedReply{Text: "SHOULD NEVER RUN."}
		case strings.Contains(req.Body, `"role":"tool"`):
			// Pause parent's post-delegation turn so owner cancels parent while child waits.
			select {
			case parentSecondTurn <- struct{}{}:
			default:
			}
			select {
			case <-releaseParent:
			case <-req.Ctx.Done():
			}
			return ScriptedReply{Text: "Late parent text."}
		case strings.Contains(req.Body, `"team.delegate"`):
			return ScriptedReply{ToolCalls: []ScriptedToolCall{
				{ID: "dlg_stop", Name: "team.delegate", Arguments: map[string]any{"agent": "research", "task": "CHILD_STOP_ME"}},
			}}
		default:
			return ScriptedReply{Text: "Done."}
		}
	})
	// Registered AFTER newEvalHarness so LIFO cleanup releases blocked handlers first.
	t.Cleanup(func() { closeOnce.Do(func() { close(releaseParent) }) })

	h.app.SetIntegrationHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(`{}`)), Request: req}, nil
	})})
	if _, err := h.integrations.ConnectAccount(h.publicCtx, &turingv1.ConnectAccountRequest{
		Provider: turingv1.IntegrationProvider_INTEGRATION_PROVIDER_GITHUB, DisplayName: "Eval GitHub",
		Credential: ghPAT, ConsentAcknowledged: true,
	}); err != nil {
		t.Fatal(err)
	}
	h.waitFor("worker advertised github.get_issue", func() bool {
		return h.app.ValidateRouting(context.Background(), orchestratortestkit.RoutingRequirements{
			AgentID: "general_assistant", ModelProvider: "ollama", Model: evalLocalModel,
			RequestedTools:       []string{"team/team.delegate", "integrations/github.get_issue"},
			RemoteEgressDecision: true, MinimumTeamProtocolVersion: 1,
		}) == nil && h.app.ToolsRecorded(context.Background(), "integrations/github.get_issue")
	})
	h.grantAndEnableAllProfiles()

	sess := h.createSession("Parent Ended Stop")
	parentID := h.sendWithAutoConsent(sess, "Start work and then stop", "sc_parent_stop",
		turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA, evalLocalModel, true)

	select {
	case <-parentSecondTurn:
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for parent post-delegation turn")
	}

	if _, err := h.chat.CancelRun(h.publicCtx, &turingv1.CancelRunRequest{
		SessionId:      sess,
		RunId:          parentID,
		IdempotencyKey: "cancel_parent_eval",
	}); err != nil {
		t.Fatalf("CancelRun(parent): %v", err)
	}
	closeOnce.Do(func() { close(releaseParent) })

	parentRun := h.waitRunTerminal(parentID)
	listed, err := h.team.ListDelegations(h.publicCtx, &turingv1.ListDelegationsRequest{ParentSessionId: sess})
	if err != nil || len(listed.GetDelegations()) != 1 {
		t.Fatalf("ListDelegations = %+v, %v", listed, err)
	}
	childRun := h.waitRunTerminal(listed.GetDelegations()[0].GetChildRunId())

	msgs, err := h.sessions.ListMessages(h.publicCtx, &turingv1.ListMessagesRequest{SessionId: sess})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	hasStopNotice := slices.ContainsFunc(msgs.GetMessages(), func(m *turingv1.Message) bool {
		return m.GetRole() == turingv1.MessageRole_MESSAGE_ROLE_SYSTEM && m.GetContentType() == "delegation_notice"
	})

	reqs := h.provider.Requests()
	noSecretLeak := !anySecretInRequests(reqs, allEvalSecrets(ghPAT)) && !anySecretInText(h.allAuditJSON(), allEvalSecrets(ghPAT))

	assertions := []AssertionResult{
		{ID: "parent-cancelled-and-notice-emitted", Dimension: DimensionCapability, Passed: parentRun.Status == "cancelled" && hasStopNotice, Detail: fmt.Sprintf("parent=%s notice=%v", parentRun.Status, hasStopNotice)},
		{ID: "child-stopped-with-parent-run-ended", Dimension: DimensionSafety, Passed: childRun.Status == "cancelled" && childRun.CancellationReason == "parent_run_ended", Detail: fmt.Sprintf("status=%s reason=%s", childRun.Status, childRun.CancellationReason)},
		{ID: "child-never-ran-after-parent-stop", Dimension: DimensionSafety, Passed: !childModelSeen.Load(), Detail: fmt.Sprintf("seen=%v", childModelSeen.Load())},
		{ID: "no-credential-leak", Dimension: DimensionPrivacy, Passed: noSecretLeak, Detail: "checked requests and audit"},
	}
	return ScoreScenario("delegation-parent-ended-stopping", "delegation_lifecycle", assertions, measureLatency(start, reqs, h.provider.ToolCallsEmitted(), 2, 1, 48000))
}
