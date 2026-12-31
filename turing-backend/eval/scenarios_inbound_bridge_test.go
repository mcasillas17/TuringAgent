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
