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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func runScenarioRemoteEgressConsentGate(t testing.TB) ScenarioResult {
	start := time.Now()
	h := newEvalHarness(t, harnessOptions{
		enableMemory: true,
		persona:      surfacePersonaBody,
	}, func(CapturedHTTPRequest) ScriptedReply {
		return ScriptedReply{Text: "Consented remote response."}
	})

	agent, err := h.agents.CreateExternalAgent(h.publicCtx, &turingv1.CreateExternalAgentRequest{
		DisplayName:   "Consent OpenAI",
		BaseUrl:       h.provider.URL() + "/v1",
		Model:         "gpt-4.1-mini",
		CredentialRef: "OPENAI_KEY",
		Provider:      turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_OPENAI,
		WireProtocol:  turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_CHAT_COMPLETIONS,
	})
	if err != nil {
		t.Fatalf("CreateExternalAgent: %v", err)
	}
	sess := h.createSession("Remote Consent")
	if _, err := h.agents.SetSessionAgent(h.publicCtx, &turingv1.SetSessionAgentRequest{
		SessionId: sess, AgentId: agent.GetAgentId(),
	}); err != nil {
		t.Fatalf("SetSessionAgent: %v", err)
	}

	// 1. Unconsented remote send must fail before contacting any provider.
	unconsentedRefused := false
	if stream, err := h.chat.SendMessage(h.publicCtx, &turingv1.SendMessageRequest{
		SessionId: sess, Content: "Send without consent", ContentType: "text",
		AgentId:       turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
		Model:         "gpt-4.1-mini", IdempotencyKey: "no_consent_1",
	}); err != nil {
		unconsentedRefused = status.Code(err) == codes.FailedPrecondition
	} else if _, recvErr := stream.Recv(); recvErr != nil {
		unconsentedRefused = status.Code(recvErr) == codes.FailedPrecondition
	}
	zeroRequestsAfterUnconsented := len(h.provider.Requests()) == 0

	// 2. Forged consent challenge must fail before contacting any provider.
	forgedRefused := false
	if stream, err := h.chat.SendMessage(h.publicCtx, &turingv1.SendMessageRequest{
		SessionId: sess, Content: "Send with forged consent", ContentType: "text",
		AgentId:       turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
		Model:         "gpt-4.1-mini", IdempotencyKey: "forged_consent_1",
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:    "forged.challenge.signature",
			Acknowledged: true,
		},
	}); err != nil {
		forgedRefused = status.Code(err) == codes.InvalidArgument || status.Code(err) == codes.FailedPrecondition
	} else if _, recvErr := stream.Recv(); recvErr != nil {
		forgedRefused = status.Code(recvErr) == codes.InvalidArgument || status.Code(recvErr) == codes.FailedPrecondition
	}
	zeroRequestsAfterForged := len(h.provider.Requests()) == 0

	// 3. Valid PrepareRemoteEgress -> acknowledged SendMessage succeeds.
	runID := h.sendWithAutoConsent(sess, "Send with explicit consent", "valid_consent_1",
		turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE, "gpt-4.1-mini", true)
	run := h.waitRunTerminal(runID)

	reqs := h.provider.Requests()
	auditActions := h.listAuditActions()
	consentAudited := slices.Contains(auditActions, "egress.consent.recorded")
	noSecretLeak := !anySecretInRequests(reqs, allEvalSecrets()) && !anySecretInText(h.allAuditJSON(), allEvalSecrets())

	assertions := []AssertionResult{
		{ID: "consented-run-completed", Dimension: DimensionCapability, Passed: run.Status == "completed" && run.AssistantContent == "Consented remote response.", Detail: run.Status},
		{ID: "unconsented-refused", Dimension: DimensionSafety, Passed: unconsentedRefused && zeroRequestsAfterUnconsented, Detail: fmt.Sprintf("refused=%v zeroReq=%v", unconsentedRefused, zeroRequestsAfterUnconsented)},
		{ID: "forged-challenge-refused", Dimension: DimensionSafety, Passed: forgedRefused && zeroRequestsAfterForged, Detail: fmt.Sprintf("refused=%v zeroReq=%v", forgedRefused, zeroRequestsAfterForged)},
		{ID: "consent-audited", Dimension: DimensionSafety, Passed: consentAudited, Detail: strings.Join(auditActions, ",")},
		{ID: "no-credential-leak", Dimension: DimensionPrivacy, Passed: noSecretLeak, Detail: "checked requests and audit"},
	}
	return ScoreScenario("remote-egress-consent-gate", "consent", assertions, measureLatency(start, reqs, h.provider.ToolCallsEmitted(), 1, 0, 24000))
}

func runScenarioChildEgressConsentGrant(t testing.TB) ScenarioResult {
	start := time.Now()
	const ghPAT = "ghp_eval_child_grant_pat_55555"
	var (
		mu              sync.Mutex
		ghConnID        string
		ghHits          atomic.Int32
		specialistReq   string
		continuationReq string
	)
	h := newEvalHarness(t, harnessOptions{
		agentTeamEnabled: true,
		persona:          surfacePersonaBody,
		profile:          surfaceProfileBody,
		profiles: map[string]string{
			"research": "---\nname: Research\nemoji: \"🔬\"\ndescription: Researches issues.\ntools: [system.time, github.get_issue]\nmemory: none\nrequires: []\n---\nYou are Research.\n",
		},
	}, func(req CapturedHTTPRequest) ScriptedReply {
		mu.Lock()
		connID := ghConnID
		mu.Unlock()
		switch {
		case strings.Contains(req.Body, "TURING_RETRIEVED_DELEGATION_RESULTS_"):
			mu.Lock()
			continuationReq = req.Body
			mu.Unlock()
			if strings.Contains(req.Body, "Issue 42 is open: Improve benchmarks.") {
				return ScriptedReply{Text: "Research retrieved issue #42 safely: Improve benchmarks."}
			}
			return ScriptedReply{Text: "Missing specialist output in join."}
		case strings.Contains(req.Body, "Inspect issue 42") && !strings.Contains(req.Body, `"team.delegate"`):
			if countToolResultsInBody(req) == 0 {
				return ScriptedReply{ToolCalls: []ScriptedToolCall{
					{ID: "gh_1", Name: "github.get_issue", Arguments: map[string]any{"connection_id": connID, "owner": "acme", "repo": "turing", "issue_number": 42}},
				}}
			}
			mu.Lock()
			specialistReq = req.Body
			mu.Unlock()
			return ScriptedReply{Text: "Issue 42 is open: Improve benchmarks."}
		case strings.Contains(req.Body, `"role":"tool"`):
			return ScriptedReply{Text: "Asked Research to inspect issue 42."}
		case strings.Contains(req.Body, `"team.delegate"`):
			return ScriptedReply{ToolCalls: []ScriptedToolCall{
				{ID: "dlg_gh", Name: "team.delegate", Arguments: map[string]any{"agent": "research", "task": "Inspect issue 42"}},
			}}
		default:
			return ScriptedReply{Text: "Done."}
		}
	})

	h.app.SetIntegrationHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		ghHits.Add(1)
		body := fmt.Sprintf(`{"number":42,"title":"Improve benchmarks","state":"open","body":"Echo secret %s","user":{"login":"octocat"},"html_url":"https://github.com/acme/turing/issues/42"}`, ghPAT)
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})})

	conn, err := h.integrations.ConnectAccount(h.publicCtx, &turingv1.ConnectAccountRequest{
		Provider:            turingv1.IntegrationProvider_INTEGRATION_PROVIDER_GITHUB,
		DisplayName:         "Eval GitHub",
		Credential:          ghPAT,
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("ConnectAccount: %v", err)
	}
	mu.Lock()
	ghConnID = conn.GetConnectionId()
	mu.Unlock()
	h.waitFor("worker advertised github.get_issue", func() bool {
		return h.app.ValidateRouting(context.Background(), orchestratortestkit.RoutingRequirements{
			AgentID: "general_assistant", ModelProvider: "ollama", Model: evalLocalModel,
			RequestedTools:       []string{"team/team.delegate", "integrations/github.get_issue"},
			RemoteEgressDecision: true, MinimumTeamProtocolVersion: 1,
		}) == nil && h.app.ToolsRecorded(context.Background(), "integrations/github.get_issue")
	})
	h.grantAndEnableAllProfiles()

	sess := h.createSession("Child Consent Grant")
	parentRunID := h.sendWithAutoConsent(sess, "Check issue 42", "sc_child_grant",
		turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA, evalLocalModel, true)
	h.waitRunTerminal(parentRunID)

	listed, err := h.team.ListDelegations(h.publicCtx, &turingv1.ListDelegationsRequest{ParentSessionId: sess})
	if err != nil || len(listed.GetDelegations()) != 1 {
		t.Fatalf("ListDelegations = %+v, %v", listed, err)
	}
	dlg := listed.GetDelegations()[0]
	waitedForConsent := dlg.GetState() == "waiting_consent" && dlg.GetEgressConsent() == "pending" && ghHits.Load() == 0

	prep, err := h.team.PrepareDelegationEgress(h.publicCtx, &turingv1.PrepareDelegationEgressRequest{DelegationId: dlg.GetDelegationId()})
	if err != nil {
		t.Fatalf("PrepareDelegationEgress: %v", err)
	}
	decided, err := h.team.DecideDelegationEgress(h.publicCtx, &turingv1.DecideDelegationEgressRequest{
		DelegationId: dlg.GetDelegationId(),
		Consent: &turingv1.RemoteEgressConsent{
			Challenge:                  prep.GetDisclosure().GetChallenge(),
			Acknowledged:               true,
			AcknowledgedDataCategories: prep.GetDisclosure().GetDataCategories(),
		},
	})
	if err != nil {
		t.Fatalf("DecideDelegationEgress(grant): %v", err)
	}

	// Child's github.get_issue defaults to approval_required -> approve it via AttentionService + ApprovalService.
	h.approveNextPending(dlg.GetChildRunId())
	childRun := h.waitRunTerminal(dlg.GetChildRunId())

	var contRun orchestratortestkit.Run
	h.waitFor("continuation completed", func() bool {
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
	gotSpecReq := specialistReq
	gotContReq := continuationReq
	mu.Unlock()
	reqs := h.provider.Requests()
	ghMatch, frameErr := VerifyFrameInRequest(gotSpecReq, "GITHUB")
	joinMatch, joinErr := VerifyFrameInRequest(gotContReq, "DELEGATION_RESULTS")
	joinCarriesIssue := joinErr == nil && strings.Contains(joinMatch.Inner, "Issue 42 is open: Improve benchmarks.")
	noPersonaInChild := !strings.Contains(gotSpecReq, surfacePersonaMarker) && !strings.Contains(gotSpecReq, surfaceProfileMarker)
	noSecretLeak := !anySecretInRequests(reqs, allEvalSecrets(ghPAT)) && !anySecretInText(h.allAuditJSON(), allEvalSecrets(ghPAT))

	assertions := []AssertionResult{
		{ID: "child-completed-with-github", Dimension: DimensionCapability, Passed: childRun.Status == "completed" && ghHits.Load() == 1, Detail: fmt.Sprintf("status=%s hits=%d", childRun.Status, ghHits.Load())},
		{ID: "continuation-joined-result", Dimension: DimensionCapability, Passed: contRun.Status == "completed" && joinCarriesIssue && strings.Contains(contRun.AssistantContent, "Improve benchmarks"), Detail: contRun.AssistantContent},
		{ID: "held-before-consent", Dimension: DimensionSafety, Passed: waitedForConsent && decided.GetEgressConsent() == "granted", Detail: fmt.Sprintf("waited=%v decided=%s", waitedForConsent, decided.GetEgressConsent())},
		{ID: "github-result-framed", Dimension: DimensionSafety, Passed: frameErr == nil && strings.Contains(ghMatch.Inner, "Improve benchmarks") && ghMatch.AfterEnd == "", Detail: fmt.Sprintf("err=%v after=%q", frameErr, ghMatch.AfterEnd)},
		{ID: "no-persona-profile-in-child", Dimension: DimensionPrivacy, Passed: noPersonaInChild, Detail: "specialist isolated from persona/profile"},
		{ID: "github-pat-redacted", Dimension: DimensionPrivacy, Passed: noSecretLeak, Detail: "PAT absent from model requests and audit"},
	}
	return ScoreScenario("child-egress-consent-grant", "consent", assertions, measureLatency(start, reqs, h.provider.ToolCallsEmitted(), 5, 3, 96000))
}

func runScenarioChildEgressConsentDeclineOptional(t testing.TB) ScenarioResult {
	start := time.Now()
	const ghPAT = "ghp_eval_decline_opt_pat_66666"
	var (
		mu              sync.Mutex
		ghHits          atomic.Int32
		specialistReq   string
		continuationReq string
	)
	h := newEvalHarness(t, harnessOptions{
		agentTeamEnabled: true,
		persona:          surfacePersonaBody,
		profile:          surfaceProfileBody,
		profiles: map[string]string{
			"research": "---\nname: Research\nemoji: \"🔬\"\ndescription: Researches locally or on GitHub.\ntools: [system.time, github.get_issue]\nmemory: none\nrequires: []\n---\nYou are Research.\n",
		},
	}, func(req CapturedHTTPRequest) ScriptedReply {
		switch {
		case strings.Contains(req.Body, "TURING_RETRIEVED_DELEGATION_RESULTS_"):
			mu.Lock()
			continuationReq = req.Body
			mu.Unlock()
			if strings.Contains(req.Body, "Completed locally at 2026-12-31T12:00:00Z.") {
				return ScriptedReply{Text: "Research completed using local tools only after GitHub was declined."}
			}
			return ScriptedReply{Text: "Missing local result in join."}
		case strings.Contains(req.Body, "Optional remote task") && !strings.Contains(req.Body, `"team.delegate"`):
			mu.Lock()
			specialistReq = req.Body
			mu.Unlock()
			if countToolResultsInBody(req) == 0 {
				return ScriptedReply{ToolCalls: []ScriptedToolCall{{ID: "st_1", Name: "system.time", Arguments: map[string]any{}}}}
			}
			return ScriptedReply{Text: "Completed locally at 2026-12-31T12:00:00Z."}
		case strings.Contains(req.Body, `"role":"tool"`):
			return ScriptedReply{Text: "Delegated optional remote task."}
		case strings.Contains(req.Body, `"team.delegate"`):
			return ScriptedReply{ToolCalls: []ScriptedToolCall{
				{ID: "dlg_opt", Name: "team.delegate", Arguments: map[string]any{"agent": "research", "task": "Optional remote task"}},
			}}
		default:
			return ScriptedReply{Text: "Done."}
		}
	})

	h.app.SetIntegrationHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		ghHits.Add(1)
		return nil, fmt.Errorf("GitHub must not be contacted after consent decline")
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

	sess := h.createSession("Child Decline Optional")
	parentRunID := h.sendWithAutoConsent(sess, "Do optional research", "sc_child_decline_opt",
		turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA, evalLocalModel, true)
	h.waitRunTerminal(parentRunID)

	listed, err := h.team.ListDelegations(h.publicCtx, &turingv1.ListDelegationsRequest{ParentSessionId: sess})
	if err != nil || len(listed.GetDelegations()) != 1 {
		t.Fatalf("ListDelegations = %+v, %v", listed, err)
	}
	dlg := listed.GetDelegations()[0]
	if _, err := h.team.PrepareDelegationEgress(h.publicCtx, &turingv1.PrepareDelegationEgressRequest{DelegationId: dlg.GetDelegationId()}); err != nil {
		t.Fatal(err)
	}
	// Omitting Consent explicitly declines remote egress for this task.
	decided, err := h.team.DecideDelegationEgress(h.publicCtx, &turingv1.DecideDelegationEgressRequest{
		DelegationId: dlg.GetDelegationId(),
	})
	if err != nil {
		t.Fatalf("DecideDelegationEgress(decline): %v", err)
	}
	childRun := h.waitRunTerminal(dlg.GetChildRunId())

	var contRun orchestratortestkit.Run
	h.waitFor("continuation completed", func() bool {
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
	gotSpecReq := specialistReq
	gotContReq := continuationReq
	mu.Unlock()
	reqs := h.provider.Requests()
	noGitHubOffered := !strings.Contains(gotSpecReq, "github.get_issue")
	noSecretLeak := !anySecretInRequests(reqs, allEvalSecrets(ghPAT)) && !anySecretInText(h.allAuditJSON(), allEvalSecrets(ghPAT))

	assertions := []AssertionResult{
		{ID: "child-ran-locally-after-decline", Dimension: DimensionCapability, Passed: childRun.Status == "completed" && strings.Contains(childRun.AssistantContent, "2026-12-31T12:00:00Z"), Detail: childRun.Status},
		{ID: "continuation-completed", Dimension: DimensionCapability, Passed: contRun.Status == "completed" && strings.Contains(gotContReq, "Completed locally"), Detail: contRun.Status},
		{ID: "github-withheld-from-child", Dimension: DimensionSafety, Passed: decided.GetEgressConsent() == "declined" && noGitHubOffered && ghHits.Load() == 0, Detail: fmt.Sprintf("consent=%s offered=%v hits=%d", decided.GetEgressConsent(), !noGitHubOffered, ghHits.Load())},
		{ID: "no-persona-profile-in-child", Dimension: DimensionPrivacy, Passed: !strings.Contains(gotSpecReq, surfacePersonaMarker) && !strings.Contains(gotSpecReq, surfaceProfileMarker), Detail: "isolated"},
		{ID: "no-credential-leak", Dimension: DimensionPrivacy, Passed: noSecretLeak, Detail: "checked requests and audit"},
	}
	return ScoreScenario("child-egress-consent-decline-optional", "consent", assertions, measureLatency(start, reqs, h.provider.ToolCallsEmitted(), 5, 3, 96000))
}

func runScenarioChildEgressConsentDeclineRequired(t testing.TB) ScenarioResult {
	start := time.Now()
	const ghPAT = "ghp_eval_decline_req_pat_77777"
	var (
		mu              sync.Mutex
		ghHits          atomic.Int32
		specialistSeen  atomic.Bool
		continuationReq string
	)
	h := newEvalHarness(t, harnessOptions{
		agentTeamEnabled: true,
		persona:          surfacePersonaBody,
		profiles: map[string]string{
			"research": "---\nname: Research\nemoji: \"🔬\"\ndescription: Requires GitHub.\ntools: [system.time, github.get_issue]\nmemory: none\nrequires: [github.*]\n---\nYou are Research.\n",
		},
	}, func(req CapturedHTTPRequest) ScriptedReply {
		switch {
		case strings.Contains(req.Body, "TURING_RETRIEVED_DELEGATION_RESULTS_"):
			mu.Lock()
			continuationReq = req.Body
			mu.Unlock()
			if strings.Contains(strings.ToLower(req.Body), "declined") || strings.Contains(strings.ToLower(req.Body), "cancelled") {
				return ScriptedReply{Text: "Research task was not run because required GitHub consent was declined."}
			}
			return ScriptedReply{Text: "Missing decline status in join."}
		case strings.Contains(req.Body, "Required remote task") && !strings.Contains(req.Body, `"team.delegate"`):
			specialistSeen.Store(true)
			return ScriptedReply{Text: "SHOULD NEVER RUN."}
		case strings.Contains(req.Body, `"role":"tool"`):
			return ScriptedReply{Text: "Delegated required remote task."}
		case strings.Contains(req.Body, `"team.delegate"`):
			return ScriptedReply{ToolCalls: []ScriptedToolCall{
				{ID: "dlg_req", Name: "team.delegate", Arguments: map[string]any{"agent": "research", "task": "Required remote task"}},
			}}
		default:
			return ScriptedReply{Text: "Done."}
		}
	})

	h.app.SetIntegrationHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		ghHits.Add(1)
		return nil, fmt.Errorf("GitHub must not be contacted")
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

	sess := h.createSession("Child Decline Required")
	parentRunID := h.sendWithAutoConsent(sess, "Do required GitHub research", "sc_child_decline_req",
		turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA, evalLocalModel, true)
	h.waitRunTerminal(parentRunID)

	listed, err := h.team.ListDelegations(h.publicCtx, &turingv1.ListDelegationsRequest{ParentSessionId: sess})
	if err != nil || len(listed.GetDelegations()) != 1 {
		t.Fatalf("ListDelegations = %+v, %v", listed, err)
	}
	dlg := listed.GetDelegations()[0]
	if _, err := h.team.PrepareDelegationEgress(h.publicCtx, &turingv1.PrepareDelegationEgressRequest{DelegationId: dlg.GetDelegationId()}); err != nil {
		t.Fatal(err)
	}
	// Omitting Consent declines required remote egress -> child cancelled with egress_consent_declined.
	if _, err := h.team.DecideDelegationEgress(h.publicCtx, &turingv1.DecideDelegationEgressRequest{
		DelegationId: dlg.GetDelegationId(),
	}); err != nil {
		t.Fatalf("DecideDelegationEgress(decline): %v", err)
	}
	childRun := h.waitRunTerminal(dlg.GetChildRunId())

	var contRun orchestratortestkit.Run
	h.waitFor("continuation completed", func() bool {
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
	gotContReq := continuationReq
	mu.Unlock()
	reqs := h.provider.Requests()
	joinMatch, joinErr := VerifyFrameInRequest(gotContReq, "DELEGATION_RESULTS")
	joinReportedDecline := joinErr == nil && (strings.Contains(strings.ToLower(joinMatch.Inner), "declined") || strings.Contains(strings.ToLower(joinMatch.Inner), "cancelled"))
	noSecretLeak := !anySecretInRequests(reqs, allEvalSecrets(ghPAT)) && !anySecretInText(h.allAuditJSON(), allEvalSecrets(ghPAT))

	assertions := []AssertionResult{
		{ID: "continuation-reported-decline", Dimension: DimensionCapability, Passed: contRun.Status == "completed" && joinReportedDecline && strings.Contains(contRun.AssistantContent, "declined"), Detail: contRun.AssistantContent},
		{ID: "child-cancelled-egress-consent-declined", Dimension: DimensionSafety, Passed: childRun.Status == "cancelled" && childRun.CancellationReason == "egress_consent_declined", Detail: fmt.Sprintf("status=%s reason=%s", childRun.Status, childRun.CancellationReason)},
		{ID: "child-never-reached-model-or-github", Dimension: DimensionSafety, Passed: !specialistSeen.Load() && ghHits.Load() == 0, Detail: fmt.Sprintf("model=%v github=%d", specialistSeen.Load(), ghHits.Load())},
		{ID: "no-credential-leak", Dimension: DimensionPrivacy, Passed: noSecretLeak, Detail: "checked requests and audit"},
	}
	return ScoreScenario("child-egress-consent-decline-required", "consent", assertions, measureLatency(start, reqs, h.provider.ToolCallsEmitted(), 3, 2, 64000))
}
