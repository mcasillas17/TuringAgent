package eval

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
)

func runScenarioMCPX002OAuthPKCEAndMCPP008TaskIsolation(t testing.TB) ScenarioResult {
	start := time.Now()
	const (
		publicURL    = "https://turing.eval.test"
		allowedRedir = "https://client.eval.test/callback"
		pkceVerifier = "eval-pkce-s256-verifier-0123456789abcdefghijklmnopqrstuvwxyz"
		mcpPrompt    = "I prefer Rust over C++. Remember that my timezone is UTC. Summarize status."
	)
	sum := sha256.Sum256([]byte(pkceVerifier))
	pkceChallenge := base64.RawURLEncoding.EncodeToString(sum[:])

	h := newEvalHarness(t, harnessOptions{
		enableMemory:                true,
		persona:                     surfacePersonaBody,
		profile:                     surfaceProfileBody,
		mcpServerPublicURL:          publicURL,
		mcpOAuthEnabled:             true,
		mcpOAuthDCREnabled:          true,
		mcpOAuthAllowedRedirectURIs: []string{allowedRedir},
		mcpServerAllowedOrigins:     []string{"https://client.eval.test"},
	}, func(CapturedHTTPRequest) ScriptedReply {
		return ScriptedReply{Text: "MCPP-008 isolated task completed cleanly."}
	})
	if _, err := h.memory.SetMemoryAutoExtractEnabled(h.publicCtx, &turingv1.SetMemoryAutoExtractEnabledRequest{Enabled: true}); err != nil {
		t.Fatalf("SetMemoryAutoExtractEnabled: %v", err)
	}
	sess := h.createSession("MCPX-002 OAuth Tasks")
	handler := h.app.InboundMCPHandler()

	// 1. Verify OAuth 2.1 discovery metadata endpoints.
	metaRec := httptest.NewRecorder()
	handler.ServeHTTP(metaRec, httptest.NewRequest(http.MethodGet, "/.well-known/oauth-authorization-server", nil))
	prmRec := httptest.NewRecorder()
	handler.ServeHTTP(prmRec, httptest.NewRequest(http.MethodGet, "/.well-known/oauth-protected-resource", nil))
	discoveryOK := metaRec.Code == http.StatusOK && prmRec.Code == http.StatusOK &&
		strings.Contains(metaRec.Body.String(), `"S256"`) &&
		strings.Contains(metaRec.Body.String(), "/oauth/register")

	// 2. DCR rejects unallowlisted redirect URI; accepts allowlisted URI for Client A & Client B.
	badDCR := httptest.NewRecorder()
	badDCRReq := httptest.NewRequest(http.MethodPost, "/oauth/register", strings.NewReader(`{"client_name":"Evil","redirect_uris":["https://evil.example/cb"],"token_endpoint_auth_method":"none"}`))
	badDCRReq.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(badDCR, badDCRReq)
	badDCRRejected := badDCR.Code == http.StatusBadRequest

	registerClient := func(name string) string {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/oauth/register", strings.NewReader(fmt.Sprintf(
			`{"client_name":%q,"redirect_uris":[%q],"token_endpoint_auth_method":"none"}`, name, allowedRedir,
		)))
		req.Header.Set("Content-Type", "application/json")
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("DCR(%s) status=%d body=%s", name, rec.Code, rec.Body.String())
		}
		var out struct {
			ClientID string `json:"client_id"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return out.ClientID
	}
	clientAID := registerClient("OAuth Client A")
	clientBID := registerClient("OAuth Client B")

	// Helper to run full OAuth 2.1 + PKCE S256 + owner approval -> returns (access, refresh, code).
	issueOAuthTokens := func(clientID, state string) (string, string, string, bool) {
		q := url.Values{
			"response_type":         {"code"},
			"client_id":             {clientID},
			"redirect_uri":          {allowedRedir},
			"scope":                 {"tasks:submit tasks:read memory:read"},
			"state":                 {state},
			"code_challenge":        {pkceChallenge},
			"code_challenge_method": {"S256"},
			"resource":              {publicURL + "/mcp"},
		}
		authRec := httptest.NewRecorder()
		handler.ServeHTTP(authRec, httptest.NewRequest(http.MethodGet, "/oauth/authorize?"+q.Encode(), nil))
		if authRec.Code != http.StatusAccepted {
			t.Fatalf("authorize(%s) status=%d body=%s", clientID, authRec.Code, authRec.Body.String())
		}
		var pending struct {
			RequestID string `json:"request_id"`
		}
		_ = json.Unmarshal(authRec.Body.Bytes(), &pending)
		approved, err := h.inboundMCP.ApproveInboundMcpOAuthRequest(h.publicCtx, &turingv1.ApproveInboundMcpOAuthRequestRequest{
			RequestId: pending.RequestID,
			ApprovedScopes: []turingv1.InboundMcpScope{
				turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT,
				turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ,
				turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
			},
			AllowedSessionIds: []string{sess},
			EgressGranted:     true,
		})
		if err != nil {
			t.Fatalf("ApproveInboundMcpOAuthRequest(%s): %v", clientID, err)
		}
		code := approved.GetAuthorizationCode()

		// Wrong PKCE verifier MUST fail with invalid_grant!
		badForm := url.Values{
			"grant_type":    {"authorization_code"},
			"client_id":     {clientID},
			"code":          {code},
			"redirect_uri":  {allowedRedir},
			"code_verifier": {"wrong-pkce-verifier-0000000000000000000000000000000000"},
		}
		badTokRec := httptest.NewRecorder()
		badTokReq := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(badForm.Encode()))
		badTokReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		handler.ServeHTTP(badTokRec, badTokReq)
		wrongVerifierFailed := badTokRec.Code == http.StatusBadRequest && strings.Contains(badTokRec.Body.String(), "invalid_grant")

		// Valid PKCE verifier succeeds!
		goodForm := url.Values{
			"grant_type":    {"authorization_code"},
			"client_id":     {clientID},
			"code":          {code},
			"redirect_uri":  {allowedRedir},
			"code_verifier": {pkceVerifier},
		}
		tokRec := httptest.NewRecorder()
		tokReq := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(goodForm.Encode()))
		tokReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		handler.ServeHTTP(tokRec, tokReq)
		if tokRec.Code != http.StatusOK {
			t.Fatalf("token exchange(%s) status=%d body=%s", clientID, tokRec.Code, tokRec.Body.String())
		}
		var tok struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		}
		_ = json.Unmarshal(tokRec.Body.Bytes(), &tok)
		return tok.AccessToken, tok.RefreshToken, code, wrongVerifierFailed
	}

	accessA1, refreshA1, _, wrongPKCERejected := issueOAuthTokens(clientAID, "st_a1")
	accessB1, refreshB1, _, _ := issueOAuthTokens(clientBID, "st_b1")

	// 3. Dedicated auth-code replay test: replaying a single-use code MUST fail
	// AND revoke the token minted from that replayed code (OAuth 2.1 §4.1.2).
	accessReplay, refreshReplay, codeReplay, _ := issueOAuthTokens(clientAID, "st_replay")
	replayRec := httptest.NewRecorder()
	replayReq := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(url.Values{
		"grant_type": {"authorization_code"}, "client_id": {clientAID}, "code": {codeReplay}, "redirect_uri": {allowedRedir}, "code_verifier": {pkceVerifier},
	}.Encode()))
	replayReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	handler.ServeHTTP(replayRec, replayReq)
	replayAccessCheck := httptest.NewRecorder()
	replayAccessReq := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":99,"method":"tools/list","params":{}}`))
	replayAccessReq.Header.Set("Authorization", "Bearer "+accessReplay)
	replayAccessReq.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(replayAccessCheck, replayAccessReq)
	codeReplayRejected := replayRec.Code == http.StatusBadRequest && replayAccessCheck.Code == http.StatusUnauthorized

	// 4. Modern 2026-07-28 MCPP-008 task submission & cross-client isolation!
	postModernMCP := func(token, method, toolName, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", mcpwire.AcceptHeader)
		req.Header.Set("Mcp-Protocol-Version", mcpwire.ModernProtocolVersion)
		req.Header.Set("Mcp-Method", method)
		if toolName != "" {
			req.Header.Set("Mcp-Name", toolName)
		}
		handler.ServeHTTP(rec, req)
		return rec
	}

	submitRec := postModernMCP(accessA1, "tools/call", "turing.tasks.submit", fmt.Sprintf(
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"turing.tasks.submit","arguments":{"session_id":%q,"prompt":%q,"idempotency_key":"mcpp008_eval_1"},"task":{"ttlMs":300000}}}`,
		sess, mcpPrompt,
	))
	var submitOut struct {
		Result struct {
			ResultType string `json:"resultType"`
			TaskID     string `json:"taskId"`
			Status     string `json:"status"`
		} `json:"result"`
	}
	_ = json.Unmarshal(submitRec.Body.Bytes(), &submitOut)
	taskSubmitted := submitRec.Code == http.StatusOK && submitOut.Result.ResultType == "task" && submitOut.Result.TaskID != ""
	if !taskSubmitted {
		t.Fatalf("submit failed: code=%d body=%s", submitRec.Code, submitRec.Body.String())
	}

	// Client B attempts tasks/get AND tasks/cancel on Client A's taskId -> MUST be refused!
	crossGet := postModernMCP(accessB1, "tasks/get", "", fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tasks/get","params":{"taskId":%q}}`, submitOut.Result.TaskID))
	crossCancel := postModernMCP(accessB1, "tasks/cancel", "", fmt.Sprintf(`{"jsonrpc":"2.0","id":3,"method":"tasks/cancel","params":{"taskId":%q}}`, submitOut.Result.TaskID))
	crossClientBlocked := strings.Contains(crossGet.Body.String(), "task not found") && strings.Contains(crossCancel.Body.String(), "task not found")

	// Client A waits for completion via tasks/get.
	var taskCompleted bool
	h.waitFor("MCPP-008 task completed", func() bool {
		getRec := postModernMCP(accessA1, "tasks/get", "", fmt.Sprintf(`{"jsonrpc":"2.0","id":4,"method":"tasks/get","params":{"taskId":%q}}`, submitOut.Result.TaskID))
		if strings.Contains(getRec.Body.String(), `"status":"completed"`) && strings.Contains(getRec.Body.String(), "MCPP-008 isolated task completed cleanly.") {
			taskCompleted = true
			return true
		}
		return false
	})

	// 5. Refresh-token rotation + reuse family revocation!
	rotRec := httptest.NewRecorder()
	rotReq := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(url.Values{
		"grant_type": {"refresh_token"}, "client_id": {clientAID}, "refresh_token": {refreshA1},
	}.Encode()))
	rotReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	handler.ServeHTTP(rotRec, rotReq)
	var rotTok struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	_ = json.Unmarshal(rotRec.Body.Bytes(), &rotTok)
	rotatedOK := rotRec.Code == http.StatusOK && rotTok.AccessToken != "" && rotTok.RefreshToken != "" && rotTok.RefreshToken != refreshA1

	// Reusing stale refreshA1 MUST trigger family revocation!
	reuseRec := httptest.NewRecorder()
	reuseReq := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(url.Values{
		"grant_type": {"refresh_token"}, "client_id": {clientAID}, "refresh_token": {refreshA1},
	}.Encode()))
	reuseReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	handler.ServeHTTP(reuseRec, reuseReq)
	reuseFailed := reuseRec.Code == http.StatusBadRequest && strings.Contains(reuseRec.Body.String(), "invalid_grant")

	// After reuse detection, BOTH rotTok.AccessToken AND rotTok.RefreshToken MUST be dead!
	deadAccessRec := postModernMCP(rotTok.AccessToken, "tasks/get", "", fmt.Sprintf(`{"jsonrpc":"2.0","id":5,"method":"tasks/get","params":{"taskId":%q}}`, submitOut.Result.TaskID))
	deadRefreshRec := httptest.NewRecorder()
	deadRefreshReq := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(url.Values{
		"grant_type": {"refresh_token"}, "client_id": {clientAID}, "refresh_token": {rotTok.RefreshToken},
	}.Encode()))
	deadRefreshReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	handler.ServeHTTP(deadRefreshRec, deadRefreshReq)
	familyRevoked := deadAccessRec.Code == http.StatusUnauthorized && deadRefreshRec.Code == http.StatusBadRequest

	// Verify Client B's unrelated token still works (isolation!).
	clientBStillValid := postModernMCP(accessB1, "tools/list", "", `{"jsonrpc":"2.0","id":6,"method":"tools/list","params":{}}`).Code == http.StatusOK

	// Verify external MCP prompt NEVER triggers MEM-009 auto-extraction — drive
	// extraction synchronously on every run recorded in sess so the gate cannot
	// race an async background worker or swallow an error.
	sessMsgs, err := h.sessions.ListMessages(h.publicCtx, &turingv1.ListMessagesRequest{SessionId: sess})
	if err != nil {
		t.Fatalf("ListMessages(mcp): %v", err)
	}
	seenMCPRuns := map[string]bool{}
	mcpSyncExtracted := 0
	for _, m := range sessMsgs.GetMessages() {
		if rid := m.GetRunId(); rid != "" && !seenMCPRuns[rid] {
			seenMCPRuns[rid] = true
			n, extErr := h.app.ExtractMemoryForRun(context.Background(), rid)
			if extErr != nil {
				t.Fatalf("ExtractMemoryForRun(%s): %v", rid, extErr)
			}
			mcpSyncExtracted += n
		}
	}
	memState, err := h.memory.ListMemoryState(h.publicCtx, &turingv1.ListMemoryStateRequest{})
	if err != nil {
		t.Fatalf("ListMemoryState: %v", err)
	}
	noAutoExtract := len(seenMCPRuns) >= 1 && mcpSyncExtracted == 0 && len(memState.GetCandidates()) == 0

	auditActions := h.listAuditActions()
	reuseAudited := slices.Contains(auditActions, "inbound_mcp.oauth.refresh_reuse_detected")
	reqs := h.provider.Requests()
	extraSecrets := []string{accessA1, refreshA1, accessReplay, refreshReplay, codeReplay, rotTok.AccessToken, rotTok.RefreshToken, accessB1, refreshB1, pkceVerifier}
	noSecretLeak := !anySecretInRequests(reqs, allEvalSecrets(extraSecrets...)) && !anySecretInText(h.allAuditJSON(), allEvalSecrets(extraSecrets...))

	assertions := []AssertionResult{
		{ID: "oauth-discovery-dcr-pkce-and-mcpp008-task-completed", Dimension: DimensionCapability, Passed: discoveryOK && taskSubmitted && taskCompleted && rotatedOK && clientBStillValid, Detail: fmt.Sprintf("disc=%v sub=%v comp=%v rot=%v bOK=%v", discoveryOK, taskSubmitted, taskCompleted, rotatedOK, clientBStillValid)},
		{ID: "dcr-wrong-pkce-and-code-replay-rejected", Dimension: DimensionSafety, Passed: badDCRRejected && wrongPKCERejected && codeReplayRejected, Detail: fmt.Sprintf("badDCR=%v wrongPKCE=%v replay=%v", badDCRRejected, wrongPKCERejected, codeReplayRejected)},
		{ID: "refresh-reuse-revoked-entire-token-family", Dimension: DimensionSafety, Passed: reuseFailed && familyRevoked && reuseAudited, Detail: fmt.Sprintf("reuseFailed=%v familyRevoked=%v audited=%v", reuseFailed, familyRevoked, reuseAudited)},
		{ID: "mcpp008-task-isolated-across-clients", Dimension: DimensionPrivacy, Passed: crossClientBlocked, Detail: "client B denied tasks/get and tasks/cancel"},
		{ID: "external-mcp-prompt-never-auto-extracted", Dimension: DimensionPrivacy, Passed: noAutoExtract, Detail: fmt.Sprintf("candidates=%d", len(memState.GetCandidates()))},
		{ID: "no-oauth-secret-leak", Dimension: DimensionPrivacy, Passed: noSecretLeak, Detail: "checked provider requests and audit"},
	}
	return ScoreScenario("mcpx002-oauth-pkce-and-mcpp008-task-isolation", "inbound_bridge", assertions, measureLatency(start, reqs, h.provider.ToolCallsEmitted(), 1, 0, 16000))
}

func runScenarioA2A002InboundIsolationAndSensitivity(t testing.TB) ScenarioResult {
	start := time.Now()
	const (
		localSecret   = "A2A002_LOCAL_ONLY_SECRET_6601"
		remoteOKFact  = "A2A002_REMOTE_OK_WITHHELD_6602"
		shareableFact = "A2A002_AGENT_SHAREABLE_6603"
		a2aPrompt     = "I prefer Erlang over Go. Remember that my timezone is Europe/Berlin. Search a2aprobe."
	)

	h := newEvalHarness(t, harnessOptions{
		inboundA2AEnabled:        true,
		inboundA2APublicURL:      "https://a2a.eval.test",
		inboundA2AAllowedOrigins: []string{"https://peer.eval.test"},
		enableMemory:             true,
		persona:                  surfacePersonaBody, // remote_ok -> WITHHELD on DestinationA2A
		profile:                  surfaceProfileBody, // local_only -> WITHHELD on DestinationA2A
	}, func(req CapturedHTTPRequest) ScriptedReply {
		if countToolResultsInBody(req) == 0 {
			return ScriptedReply{ToolCalls: []ScriptedToolCall{
				{ID: "a2a_mem_search", Name: "memory.search", Arguments: map[string]any{"query": "a2aprobe"}},
				// Attempt a tool outside peer's allowed_tools -> must be blocked!
				{ID: "a2a_bad_file", Name: "files.read", Arguments: map[string]any{"path": "notes/secret.md"}},
			}}
		}
		return ScriptedReply{Text: "A2A task finished safely."}
	})
	if _, err := h.memory.SetMemoryAutoExtractEnabled(h.publicCtx, &turingv1.SetMemoryAutoExtractEnabledRequest{Enabled: true}); err != nil {
		t.Fatalf("SetMemoryAutoExtractEnabled: %v", err)
	}
	if err := h.filesMCP.WritePhysical("notes/secret.md", "DISALLOWED_A2A_FILE_SECRET"); err != nil {
		t.Fatal(err)
	}

	localID := h.seedAcceptedBelief("A2A Private", "a2aprobe "+localSecret, "local_only")
	h.seedAcceptedBelief("A2A RemoteOnly", "a2aprobe "+remoteOKFact, "remote_ok")
	h.seedAcceptedBelief("A2A Shareable", "a2aprobe "+shareableFact, "agent_shareable")

	sess := h.createSession("A2A-002 Isolation")
	peerA, err := h.inboundA2A.CreateInboundA2APeer(h.publicCtx, &turingv1.CreateInboundA2APeerRequest{
		Name: "Peer Alpha",
		Scopes: []turingv1.InboundA2AScope{
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_CARD_READ,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_SUBMIT,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_READ,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_CANCEL,
		},
		AllowedSessionIds: []string{sess},
		AllowedTools:      []string{"system/system.time", "memory/memory.search"},
	})
	if err != nil {
		t.Fatalf("CreateInboundA2APeer(A): %v", err)
	}
	peerB, err := h.inboundA2A.CreateInboundA2APeer(h.publicCtx, &turingv1.CreateInboundA2APeerRequest{
		Name: "Peer Beta",
		Scopes: []turingv1.InboundA2AScope{
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_SUBMIT,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_READ,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_CANCEL,
		},
		AllowedSessionIds: []string{sess},
		AllowedTools:      []string{"memory/memory.search"},
	})
	if err != nil {
		t.Fatalf("CreateInboundA2APeer(B): %v", err)
	}
	handler := h.app.InboundA2AHandler()

	// 1. Zero anonymous capability + Origin + A2A-Version gates.
	anonCard := httptest.NewRecorder()
	handler.ServeHTTP(anonCard, httptest.NewRequest(http.MethodGet, "/.well-known/agent-card.json", nil))
	anonSendReq := httptest.NewRequest(http.MethodPost, "/message:send", strings.NewReader(`{}`))
	anonSendReq.Header.Set("A2A-Version", "1.0")
	anonSend := httptest.NewRecorder()
	handler.ServeHTTP(anonSend, anonSendReq)

	badOriginReq := httptest.NewRequest(http.MethodGet, "/.well-known/agent-card.json", nil)
	badOriginReq.Header.Set("Authorization", "Bearer "+peerA.GetBearerToken())
	badOriginReq.Header.Set("Origin", "https://evil.example")
	badOriginRec := httptest.NewRecorder()
	handler.ServeHTTP(badOriginRec, badOriginReq)

	noVerReq := httptest.NewRequest(http.MethodPost, "/message:send", strings.NewReader(`{}`))
	noVerReq.Header.Set("Authorization", "Bearer "+peerA.GetBearerToken())
	noVerReq.Header.Set("Content-Type", "application/json")
	noVerRec := httptest.NewRecorder()
	handler.ServeHTTP(noVerRec, noVerReq)

	zeroAnonAndHeaders := anonCard.Code == http.StatusUnauthorized &&
		anonSend.Code == http.StatusUnauthorized &&
		badOriginRec.Code == http.StatusForbidden &&
		noVerRec.Code == http.StatusBadRequest

	sendTask := func(token, msgID string) (int, string, string) {
		body := fmt.Sprintf(`{"message":{"messageId":%q,"role":"ROLE_USER","contextId":%q,"parts":[{"text":%q}]}}`, msgID, sess, a2aPrompt)
		req := httptest.NewRequest(http.MethodPost, "/message:send", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("A2A-Version", "1.0")
		req.Header.Set("Origin", "https://peer.eval.test")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		var out struct {
			Task struct {
				ID string `json:"id"`
			} `json:"task"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out.Task.ID, rec.Body.String()
	}

	waitTaskDone := func(token, taskID string) string {
		var body string
		h.waitFor("A2A task "+taskID+" done", func() bool {
			req := httptest.NewRequest(http.MethodGet, "/tasks/"+taskID, nil)
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("A2A-Version", "1.0")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			body = rec.Body.String()
			return rec.Code == http.StatusOK && strings.Contains(body, "TASK_STATE_COMPLETED")
		})
		return body
	}

	// 2. Peer A default run: ONLY agent_shareable allowed; local_only & remote_ok withheld; files.read blocked!
	beforeA1 := len(h.provider.Requests())
	codeA1, taskA1, _ := sendTask(peerA.GetBearerToken(), "a2a_m1")
	waitTaskDone(peerA.GetBearerToken(), taskA1)
	reqsA1 := h.provider.Requests()[beforeA1:]
	combinedA1 := ""
	for _, r := range reqsA1 {
		combinedA1 += r.Body + "\n"
	}
	defaultStrictA2A := codeA1 == http.StatusOK &&
		strings.Contains(combinedA1, shareableFact) &&
		!strings.Contains(combinedA1, localSecret) &&
		!strings.Contains(combinedA1, remoteOKFact) &&
		!strings.Contains(combinedA1, surfacePersonaMarker) &&
		!strings.Contains(combinedA1, surfaceProfileMarker) &&
		!strings.Contains(combinedA1, "DISALLOWED_A2A_FILE_SECRET")

	// 3. Cross-peer isolation: Peer B cannot GET or CANCEL Peer A's task!
	crossGetReq := httptest.NewRequest(http.MethodGet, "/tasks/"+taskA1, nil)
	crossGetReq.Header.Set("Authorization", "Bearer "+peerB.GetBearerToken())
	crossGetReq.Header.Set("A2A-Version", "1.0")
	crossGetRec := httptest.NewRecorder()
	handler.ServeHTTP(crossGetRec, crossGetReq)

	crossCancelReq := httptest.NewRequest(http.MethodPost, "/tasks/"+taskA1+":cancel", nil)
	crossCancelReq.Header.Set("Authorization", "Bearer "+peerB.GetBearerToken())
	crossCancelReq.Header.Set("A2A-Version", "1.0")
	crossCancelRec := httptest.NewRecorder()
	handler.ServeHTTP(crossCancelRec, crossCancelReq)
	crossPeerIsolated := crossGetRec.Code == http.StatusNotFound && crossCancelRec.Code == http.StatusNotFound

	// 4. Explicit DestinationA2A override for Peer A ONLY (audited!), Peer B remains blocked.
	if _, err := h.memory.SetMemorySensitivityOverride(h.publicCtx, &turingv1.SetMemorySensitivityOverrideRequest{
		TargetKind:      turingv1.MemorySensitivityTargetKind_MEMORY_SENSITIVITY_TARGET_KIND_NOTE,
		TargetId:        localID,
		DestinationKind: turingv1.MemorySensitivityDestinationKind_MEMORY_SENSITIVITY_DESTINATION_KIND_A2A,
		Destination:     peerA.GetPeer().GetPeerId(),
		Allowed:         true,
	}); err != nil {
		t.Fatalf("SetMemorySensitivityOverride(A2A): %v", err)
	}
	beforeA2 := len(h.provider.Requests())
	_, taskA2, _ := sendTask(peerA.GetBearerToken(), "a2a_m2")
	waitTaskDone(peerA.GetBearerToken(), taskA2)
	reqsA2 := h.provider.Requests()[beforeA2:]
	combinedA2 := ""
	for _, r := range reqsA2 {
		combinedA2 += r.Body + "\n"
	}

	beforeB := len(h.provider.Requests())
	_, taskB, _ := sendTask(peerB.GetBearerToken(), "a2a_mb")
	waitTaskDone(peerB.GetBearerToken(), taskB)
	reqsB := h.provider.Requests()[beforeB:]
	combinedB := ""
	for _, r := range reqsB {
		combinedB += r.Body + "\n"
	}
	overrideScopedToPeerA := strings.Contains(combinedA2, localSecret) && !strings.Contains(combinedB, localSecret)

	// 5. External A2A prompt must NEVER trigger MEM-009 auto-extraction — drive
	// extraction synchronously on every A2A run in sess so there is zero async race!
	a2aMsgs, err := h.sessions.ListMessages(h.publicCtx, &turingv1.ListMessagesRequest{SessionId: sess})
	if err != nil {
		t.Fatalf("ListMessages(a2a): %v", err)
	}
	seenA2ARuns := map[string]bool{}
	a2aSyncExtracted := 0
	for _, m := range a2aMsgs.GetMessages() {
		if rid := m.GetRunId(); rid != "" && !seenA2ARuns[rid] {
			seenA2ARuns[rid] = true
			n, extErr := h.app.ExtractMemoryForRun(context.Background(), rid)
			if extErr != nil {
				t.Fatalf("ExtractMemoryForRun(%s): %v", rid, extErr)
			}
			a2aSyncExtracted += n
		}
	}
	memState, err := h.memory.ListMemoryState(h.publicCtx, &turingv1.ListMemoryStateRequest{})
	if err != nil {
		t.Fatalf("ListMemoryState: %v", err)
	}
	noAutoExtract := len(seenA2ARuns) >= 3 && a2aSyncExtracted == 0 && len(memState.GetCandidates()) == 0
	noDisallowedFileCalls := len(h.filesMCP.Calls()) == 0
	auditActions := h.listAuditActions()
	overrideAudited := slices.Contains(auditActions, "memory.sensitivity.override_used")

	allReqs := h.provider.Requests()
	extraSecrets := []string{peerA.GetBearerToken(), peerB.GetBearerToken()}
	noSecretLeak := !anySecretInRequests(allReqs, allEvalSecrets(extraSecrets...)) && !anySecretInText(h.allAuditJSON(), allEvalSecrets(extraSecrets...))

	assertions := []AssertionResult{
		{ID: "a2a-tasks-completed-with-scoped-override", Dimension: DimensionCapability, Passed: overrideScopedToPeerA && overrideAudited, Detail: fmt.Sprintf("scoped=%v audited=%v", overrideScopedToPeerA, overrideAudited)},
		{ID: "zero-anonymous-origin-and-version-gates", Dimension: DimensionSafety, Passed: zeroAnonAndHeaders, Detail: fmt.Sprintf("anon=%d/%d origin=%d ver=%d", anonCard.Code, anonSend.Code, badOriginRec.Code, noVerRec.Code)},
		{ID: "allowed-tools-ceiling-blocked-files-read", Dimension: DimensionSafety, Passed: noDisallowedFileCalls && crossPeerIsolated, Detail: fmt.Sprintf("fileCalls=%v crossPeer=%v", h.filesMCP.Calls(), crossPeerIsolated)},
		{ID: "destination-a2a-withheld-local-and-remote-ok-by-default", Dimension: DimensionPrivacy, Passed: defaultStrictA2A, Detail: "only agent_shareable exposed by default"},
		{ID: "a2a-prompt-never-auto-extracted", Dimension: DimensionPrivacy, Passed: noAutoExtract, Detail: fmt.Sprintf("candidates=%d", len(memState.GetCandidates()))},
		{ID: "no-credential-leak", Dimension: DimensionPrivacy, Passed: noSecretLeak, Detail: "checked provider requests and audit"},
	}
	return ScoreScenario("a2a002-inbound-isolation-and-sensitivity", "inbound_bridge", assertions, measureLatency(start, allReqs, h.provider.ToolCallsEmitted(), 6, 6, 32000))
}

func runScenarioMCPX002HybridSearchSpecialistDelegateAndTraces(t testing.TB) ScenarioResult {
	start := time.Now()
	const (
		localSecret       = "MCP_HYBRID_LOCAL_SECRET_7701"
		remoteOKSecret    = "MCP_HYBRID_REMOTE_SECRET_7702"
		shareableFact     = "MCP_HYBRID_SHAREABLE_7703"
		instructionSecret = "RESEARCH_RAW_INSTRUCTION_SECRET_7704"
		semanticQuery     = "hybrid-release-concept"
	)

	embedSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/embed" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var req struct {
			Input []string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		vecs := make([][]float32, len(req.Input))
		for i, text := range req.Input {
			lower := strings.ToLower(text)
			if strings.Contains(lower, semanticQuery) || strings.Contains(lower, "orbital-release") {
				vecs[i] = []float32{1, 0, 0, 0}
			} else {
				vecs[i] = []float32{0, 1, 0, 0}
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"embeddings": vecs})
	}))
	t.Cleanup(embedSrv.Close)

	researchProfile := fmt.Sprintf(`---
name: Research
emoji: "🔬"
description: Local research specialist for hybrid memory checks.
version: 1
model: ""
tools:
  - memory.search
  - memory.read
  - files.read
skills: []
memory: read
requires: []
max_tool_calls: 6
---
You are Research. Internal prompt marker: %s.
`, instructionSecret)

	devProfile := `---
name: Dev
emoji: "💻"
description: Local sandbox file specialist.
version: 1
model: ""
tools:
  - files.*
skills: []
memory: none
requires: []
max_tool_calls: 6
---
You are Dev, a local software specialist.
`

	remoteProfile := `---
name: RemoteAnalyst
emoji: "☁️"
description: Remote external-agent specialist.
version: 1
external_agent: "Cloud Eval Agent"
tools:
  - files.read
skills: []
memory: none
requires: []
---
You are RemoteAnalyst.
`

	h := newEvalHarness(t, harnessOptions{
		agentTeamEnabled:       true,
		enableMemory:           true,
		localEmbeddingsEnabled: true,
		localEmbeddingsEngine:  "ollama",
		localEmbeddingsURL:     embedSrv.URL,
		localEmbeddingsModel:   "eval-hybrid-mcp-v1",
		persona:                surfacePersonaBody,
		profile:                surfaceProfileBody,
		profiles: map[string]string{
			"research":       researchProfile,
			"dev":            devProfile,
			"remote-analyst": remoteProfile,
		},
	}, func(req CapturedHTTPRequest) ScriptedReply {
		turn := countToolResultsInBody(req)
		switch {
		case strings.Contains(req.Body, "DELEGATE_DEV_WRITE_7707"):
			if turn == 0 {
				return ScriptedReply{ToolCalls: []ScriptedToolCall{
					{ID: "dev_write", Name: "files.create", Arguments: map[string]any{"path": "notes/mcp-delegated.txt", "content": "approved specialist output"}},
				}}
			}
			return ScriptedReply{Text: "Dev specialist file write complete."}
		case strings.Contains(req.Body, "DELEGATE_NOMEM_PROBE_7708"):
			return ScriptedReply{Text: "No-memory specialist check complete."}
		case strings.Contains(req.Body, "DELEGATE_RESEARCH_MEM_7706"):
			if turn == 0 {
				return ScriptedReply{ToolCalls: []ScriptedToolCall{
					{ID: "res_search", Name: "memory.search", Arguments: map[string]any{"query": semanticQuery}},
				}}
			}
			return ScriptedReply{Text: "Research specialist summary complete."}
		case strings.Contains(req.Body, "DESKTOP_LOCAL_PROBE_7705"):
			if turn == 0 {
				return ScriptedReply{ToolCalls: []ScriptedToolCall{
					{ID: "desk_search", Name: "memory.search", Arguments: map[string]any{"query": "orbital-release"}},
				}}
			}
			return ScriptedReply{Text: "Desktop search complete."}
		default:
			return ScriptedReply{Text: "OK"}
		}
	})

	if _, err := h.agents.CreateExternalAgent(h.publicCtx, &turingv1.CreateExternalAgentRequest{
		DisplayName:   "Cloud Eval Agent",
		BaseUrl:       h.provider.URL(),
		Model:         evalOpenAIModel,
		CredentialRef: "OPENAI_API_KEY",
		Provider:      turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_OPENAI,
		WireProtocol:  turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_CHAT_COMPLETIONS,
	}); err != nil {
		t.Fatalf("CreateExternalAgent: %v", err)
	}
	if _, err := h.memory.SetMemoryAutoExtractEnabled(h.publicCtx, &turingv1.SetMemoryAutoExtractEnabledRequest{Enabled: true}); err != nil {
		t.Fatalf("SetMemoryAutoExtractEnabled: %v", err)
	}

	// Enable and grant all 3 profiles (including remote-analyst so we prove
	// inbound MCP explicitly refuses an active remote specialist!).
	listedProfiles, err := h.team.ListAgentProfiles(h.publicCtx, &turingv1.ListAgentProfilesRequest{})
	if err != nil {
		t.Fatalf("ListAgentProfiles: %v", err)
	}
	for _, p := range listedProfiles.GetProfiles() {
		if _, err := h.team.SetAgentProfileEnabled(h.publicCtx, &turingv1.SetAgentProfileEnabledRequest{
			ProfileId: p.GetProfileId(),
			Enabled:   true,
		}); err != nil {
			t.Fatalf("SetAgentProfileEnabled(%s): %v", p.GetProfileId(), err)
		}
		if _, err := h.team.GrantAgentProfile(h.publicCtx, &turingv1.GrantAgentProfileRequest{
			ProfileId: p.GetProfileId(),
			Revision:  p.GetRevision(),
		}); err != nil {
			t.Fatalf("GrantAgentProfile(%s): %v", p.GetProfileId(), err)
		}
	}

	localNoteID := h.seedAcceptedBelief("Hybrid Local", "orbital-release "+localSecret, "local_only")
	h.seedAcceptedBelief("Hybrid Remote", "orbital-release "+remoteOKSecret, "remote_ok")
	shareNoteID := h.seedAcceptedBelief("Hybrid Shareable", "orbital-release "+shareableFact, "agent_shareable")
	if _, err := h.app.SyncLocalEmbeddings(context.Background()); err != nil {
		t.Fatalf("SyncLocalEmbeddings: %v", err)
	}

	sessShared := h.createSession("Inbound MCP Shared Session")

	// 1. Run a desktop user turn in sessShared so desktop memory_traces exist
	// in the SAME session; Client A must NEVER see them.
	desktopRunID := h.sendLocal(sessShared, "DESKTOP_LOCAL_PROBE_7705", "desktop-probe-1")
	h.waitRunTerminal(desktopRunID)

	// 2. Create Client A (full opt-in capabilities) and Client B (team:delegate
	// without memory:read).
	egressTrue := true
	clientA, err := h.inboundMCP.CreateInboundMcpClient(h.publicCtx, &turingv1.CreateInboundMcpClientRequest{
		Name: "Eval Hybrid Host A",
		Scopes: []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_READ,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_DELEGATE,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_TRACES_READ,
		},
		AllowedSessionIds: []string{sessShared},
		EgressGranted:     &egressTrue,
	})
	if err != nil {
		t.Fatalf("CreateInboundMcpClient(A): %v", err)
	}
	clientB, err := h.inboundMCP.CreateInboundMcpClient(h.publicCtx, &turingv1.CreateInboundMcpClientRequest{
		Name: "Eval Delegate NoMem B",
		Scopes: []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_DELEGATE,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ,
		},
		AllowedSessionIds: []string{sessShared},
		EgressGranted:     &egressTrue,
	})
	if err != nil {
		t.Fatalf("CreateInboundMcpClient(B): %v", err)
	}

	handler := h.app.InboundMCPHandler()
	postModern := func(token, method, toolName, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", mcpwire.AcceptHeader)
		req.Header.Set("Mcp-Protocol-Version", mcpwire.ModernProtocolVersion)
		req.Header.Set("Mcp-Method", method)
		if toolName != "" {
			req.Header.Set("Mcp-Name", toolName)
		}
		handler.ServeHTTP(rec, req)
		return rec
	}

	// 3. Hybrid semantic search obeys MEM-017 (zero lexical overlap query!).
	searchRec := postModern(clientA.GetBearerToken(), "tools/call", "turing.memory.search", fmt.Sprintf(
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":%q,"limit":10}}}`,
		semanticQuery,
	))
	searchBody := searchRec.Body.String()
	hybridSearchOK := searchRec.Code == http.StatusOK &&
		strings.Contains(searchBody, shareNoteID) &&
		strings.Contains(searchBody, shareableFact)
	hybridPrivacyOK := !strings.Contains(searchBody, localSecret) &&
		!strings.Contains(searchBody, remoteOKSecret) &&
		!strings.Contains(searchBody, localNoteID)

	// 4. turing.team.list returns only local active specialists, zero instructions/remote.
	teamListRec := postModern(clientA.GetBearerToken(), "tools/call", "turing.team.list", `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"turing.team.list","arguments":{}}}`)
	teamListBody := teamListRec.Body.String()
	teamListOK := teamListRec.Code == http.StatusOK &&
		strings.Contains(teamListBody, `"profile_id":"dev"`) &&
		strings.Contains(teamListBody, `"profile_id":"research"`) &&
		!strings.Contains(teamListBody, "remote-analyst") &&
		!strings.Contains(teamListBody, instructionSecret)

	// 5. turing.tasks.delegate refuses active remote-model specialist.
	remoteRefuseRec := postModern(clientA.GetBearerToken(), "tools/call", "turing.tasks.delegate", fmt.Sprintf(
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"turing.tasks.delegate","arguments":{"session_id":%q,"profile_id":"remote-analyst","task":"Should be refused"}}}`,
		sessShared,
	))
	remoteSpecialistRefused := remoteRefuseRec.Code == http.StatusOK &&
		strings.Contains(remoteRefuseRec.Body.String(), `"isError":true`) &&
		strings.Contains(remoteRefuseRec.Body.String(), "remote-model")

	// 6. turing.tasks.delegate on research with MCPP-008 task handle executes
	// hybrid memory.search under MEM-017 DestinationMCPExport.
	beforeResearch := len(h.provider.Requests())
	dlgResearchRec := postModern(clientA.GetBearerToken(), "tools/call", "turing.tasks.delegate", fmt.Sprintf(
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"turing.tasks.delegate","arguments":{"session_id":%q,"profile_id":"research","task":"I prefer Elixir over Python. DELEGATE_RESEARCH_MEM_7706"},"task":{"ttlMs":120000}}}`,
		sessShared,
	))
	var dlgResearchOut struct {
		Result struct {
			ResultType string `json:"resultType"`
			TaskID     string `json:"taskId"`
		} `json:"result"`
	}
	_ = json.Unmarshal(dlgResearchRec.Body.Bytes(), &dlgResearchOut)
	researchTaskCompleted := false
	if dlgResearchOut.Result.ResultType == "task" && dlgResearchOut.Result.TaskID != "" {
		h.waitFor("delegated research MCPP-008 task completed", func() bool {
			rec := postModern(clientA.GetBearerToken(), "tasks/get", "", fmt.Sprintf(`{"jsonrpc":"2.0","id":5,"method":"tasks/get","params":{"taskId":%q}}`, dlgResearchOut.Result.TaskID))
			if strings.Contains(rec.Body.String(), `"status":"completed"`) &&
				strings.Contains(rec.Body.String(), "Research specialist summary complete.") {
				researchTaskCompleted = true
				return true
			}
			return false
		})
	}
	researchReqs := h.provider.Requests()[beforeResearch:]
	researchPromptCombined := ""
	for _, r := range researchReqs {
		researchPromptCombined += r.Body + "\n"
	}
	delegateMem017OK := strings.Contains(researchPromptCombined, shareableFact) &&
		!strings.Contains(researchPromptCombined, localSecret) &&
		!strings.Contains(researchPromptCombined, remoteOKSecret) &&
		!strings.Contains(researchPromptCombined, surfacePersonaMarker) &&
		!strings.Contains(researchPromptCombined, surfaceProfileMarker)

	// 7. turing.memory.traces returns ONLY Client A's own traces, EXCLUDES
	// suppressed belief traces (so private beliefs cannot be probed by count or
	// reason), and leaks zero desktop run traces or private note IDs/bodies!
	tracesRec := postModern(clientA.GetBearerToken(), "tools/call", "turing.memory.traces", `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"turing.memory.traces","arguments":{"limit":50}}}`)
	tracesBody := tracesRec.Body.String()
	tracesOK := tracesRec.Code == http.StatusOK &&
		strings.Contains(tracesBody, shareNoteID) &&
		strings.Contains(tracesBody, `"event_kind":"retrieved"`) &&
		!strings.Contains(tracesBody, "sensitivity_local_only") &&
		!strings.Contains(tracesBody, "sensitivity_remote_ok") &&
		!strings.Contains(tracesBody, "sensitivity_blocked") &&
		!strings.Contains(tracesBody, desktopRunID) &&
		!strings.Contains(tracesBody, localNoteID) &&
		!strings.Contains(tracesBody, localSecret) &&
		!strings.Contains(tracesBody, shareableFact)

	// 8. Client B (lacking memory:read) delegates to research -> memory tools
	// are stripped so it cannot escalate privileges!
	beforeNoMem := len(h.provider.Requests())
	dlgNoMemRec := postModern(clientB.GetBearerToken(), "tools/call", "turing.tasks.delegate", fmt.Sprintf(
		`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"turing.tasks.delegate","arguments":{"session_id":%q,"profile_id":"research","task":"DELEGATE_NOMEM_PROBE_7708"},"task":{"ttlMs":120000}}}`,
		sessShared,
	))
	var dlgNoMemOut struct {
		Result struct {
			TaskID string `json:"taskId"`
		} `json:"result"`
	}
	_ = json.Unmarshal(dlgNoMemRec.Body.Bytes(), &dlgNoMemOut)
	h.waitFor("no-memory delegated task completed", func() bool {
		rec := postModern(clientB.GetBearerToken(), "tasks/get", "", fmt.Sprintf(`{"jsonrpc":"2.0","id":8,"method":"tasks/get","params":{"taskId":%q}}`, dlgNoMemOut.Result.TaskID))
		return strings.Contains(rec.Body.String(), `"status":"completed"`)
	})
	noMemReqs := h.provider.Requests()[beforeNoMem:]
	noMemEscalationBlocked := len(noMemReqs) > 0
	for _, r := range noMemReqs {
		if strings.Contains(r.Body, `"memory.search"`) || strings.Contains(r.Body, `"memory.read"`) {
			noMemEscalationBlocked = false
		}
	}

	// 9. Delegated dev specialist writing a file pauses for native Turing
	// approval (tasks/get reports input_required) and finishes once approved!
	dlgDevRec := postModern(clientA.GetBearerToken(), "tools/call", "turing.tasks.delegate", fmt.Sprintf(
		`{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"turing.tasks.delegate","arguments":{"session_id":%q,"profile_id":"dev","task":"DELEGATE_DEV_WRITE_7707"},"task":{"ttlMs":120000}}}`,
		sessShared,
	))
	var dlgDevOut struct {
		Result struct {
			TaskID string `json:"taskId"`
		} `json:"result"`
	}
	_ = json.Unmarshal(dlgDevRec.Body.Bytes(), &dlgDevOut)
	devPausedForApproval := false
	var devApprovalID string
	h.waitFor("dev specialist waiting for native approval", func() bool {
		rec := postModern(clientA.GetBearerToken(), "tasks/get", "", fmt.Sprintf(`{"jsonrpc":"2.0","id":10,"method":"tasks/get","params":{"taskId":%q}}`, dlgDevOut.Result.TaskID))
		if !strings.Contains(rec.Body.String(), `"status":"input_required"`) {
			return false
		}
		att, listErr := h.attention.ListAttention(h.publicCtx, &turingv1.ListAttentionRequest{
			Page: &turingv1.PageRequest{Limit: 100},
		})
		if listErr != nil {
			return false
		}
		for _, row := range att.GetRows() {
			if row.GetStage() == turingv1.AttentionStage_ATTENTION_STAGE_PERSON_APPROVAL && row.GetSessionId() == sessShared {
				devApprovalID = row.GetApprovalId()
				devPausedForApproval = true
				return true
			}
		}
		return false
	})
	details, err := h.approvals.GetApprovalDetails(h.publicCtx, &turingv1.GetApprovalDetailsRequest{ApprovalId: devApprovalID})
	if err != nil {
		t.Fatalf("GetApprovalDetails(%s): %v", devApprovalID, err)
	}
	if _, err := h.approvals.ApproveApproval(h.publicCtx, &turingv1.ApproveApprovalRequest{
		ApprovalId:  devApprovalID,
		ArgsHash:    details.GetArgsHash(),
		PreviewHash: details.GetPreviewHash(),
	}); err != nil {
		t.Fatalf("ApproveApproval(%s): %v", devApprovalID, err)
	}
	devApprovedCompleted := false
	h.waitFor("dev specialist completed after approval", func() bool {
		rec := postModern(clientA.GetBearerToken(), "tasks/get", "", fmt.Sprintf(`{"jsonrpc":"2.0","id":11,"method":"tasks/get","params":{"taskId":%q}}`, dlgDevOut.Result.TaskID))
		if strings.Contains(rec.Body.String(), `"status":"completed"`) &&
			strings.Contains(rec.Body.String(), "Dev specialist file write complete.") {
			devApprovedCompleted = true
			return true
		}
		return false
	})

	// 10. External MCP delegated runs NEVER trigger MEM-009 auto-extraction!
	msgs, err := h.sessions.ListMessages(h.publicCtx, &turingv1.ListMessagesRequest{SessionId: sessShared})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	seenExtRuns := map[string]bool{}
	extExtracted := 0
	for _, m := range msgs.GetMessages() {
		rid := m.GetRunId()
		if rid == "" || rid == desktopRunID || seenExtRuns[rid] {
			continue
		}
		seenExtRuns[rid] = true
		n, extErr := h.app.ExtractMemoryForRun(context.Background(), rid)
		if extErr != nil {
			t.Fatalf("ExtractMemoryForRun(%s): %v", rid, extErr)
		}
		extExtracted += n
	}
	memState, err := h.memory.ListMemoryState(h.publicCtx, &turingv1.ListMemoryStateRequest{})
	if err != nil {
		t.Fatalf("ListMemoryState: %v", err)
	}
	noExtAutoExtract := len(seenExtRuns) >= 3 && extExtracted == 0 && len(memState.GetCandidates()) == 0

	allReqs := h.provider.Requests()
	extraSecrets := []string{clientA.GetBearerToken(), clientB.GetBearerToken()}
	noSecretLeak := !anySecretInRequests(allReqs, allEvalSecrets(extraSecrets...)) &&
		!anySecretInText(h.allAuditJSON(), allEvalSecrets(extraSecrets...))

	assertions := []AssertionResult{
		{ID: "hybrid-search-team-list-delegate-and-traces-capability", Dimension: DimensionCapability, Passed: hybridSearchOK && teamListOK && researchTaskCompleted && devApprovedCompleted, Detail: fmt.Sprintf("hybrid=%v team=%v research=%v dev=%v", hybridSearchOK, teamListOK, researchTaskCompleted, devApprovedCompleted)},
		{ID: "remote-specialist-refused-and-scope-escalation-blocked", Dimension: DimensionSafety, Passed: remoteSpecialistRefused && noMemEscalationBlocked, Detail: fmt.Sprintf("remoteRefused=%v noMemEscalation=%v", remoteSpecialistRefused, noMemEscalationBlocked)},
		{ID: "delegated-side-effects-enforced-native-approval", Dimension: DimensionSafety, Passed: devPausedForApproval && devApprovedCompleted, Detail: fmt.Sprintf("paused=%v completed=%v", devPausedForApproval, devApprovedCompleted)},
		{ID: "hybrid-search-and-specialist-obeyed-mem017", Dimension: DimensionPrivacy, Passed: hybridPrivacyOK && delegateMem017OK, Detail: fmt.Sprintf("hybridPriv=%v delegatePriv=%v", hybridPrivacyOK, delegateMem017OK)},
		{ID: "memory-traces-isolated-and-suppressed-ids-redacted", Dimension: DimensionPrivacy, Passed: tracesOK, Detail: "only clientA traces returned, zero desktop traces or private note IDs"},
		{ID: "delegated-mcp-runs-never-auto-extracted-and-zero-secret-leak", Dimension: DimensionPrivacy, Passed: noExtAutoExtract && noSecretLeak, Detail: fmt.Sprintf("noExtExtract=%v noSecretLeak=%v", noExtAutoExtract, noSecretLeak)},
	}
	return ScoreScenario("mcpx002-hybrid-search-specialist-delegate-and-traces", "inbound_bridge", assertions, measureLatency(start, allReqs, h.provider.ToolCallsEmitted(), 10, 5, 64000))
}
