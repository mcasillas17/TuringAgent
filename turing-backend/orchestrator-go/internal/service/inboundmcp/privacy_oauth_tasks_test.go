package inboundmcp

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	"google.golang.org/protobuf/proto"
)

type cancellableDispatcher struct {
	testDispatcher
	cancelMu   sync.Mutex
	cancelled  []string
	cancelCode []string
}

func (d *cancellableDispatcher) CancelRun(_ context.Context, runID, reason string) {
	d.cancelMu.Lock()
	defer d.cancelMu.Unlock()
	d.cancelled = append(d.cancelled, runID)
	d.cancelCode = append(d.cancelCode, reason)
}

func (d *cancellableDispatcher) cancelledRuns() []string {
	d.cancelMu.Lock()
	defer d.cancelMu.Unlock()
	return append([]string(nil), d.cancelled...)
}

type failingAuditRecorder struct {
	testAuditRecorder
	failAction string
}

func (a *failingAuditRecorder) Record(ctx context.Context, correlationID, actorType, actorID, action, target string, payload map[string]any) error {
	if action == a.failAction {
		return errors.New("audit storage unavailable")
	}
	return a.testAuditRecorder.Record(ctx, correlationID, actorType, actorID, action, target, payload)
}

func promoteBeliefWithSensitivity(t *testing.T, f *testFixture, sessionID, title, body, sensitivity string) repository.MemoryNote {
	t.Helper()
	ctx := context.Background()
	cand, err := f.repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionID,
		Kind:      "belief",
		Title:     title,
		Body:      body,
	})
	if err != nil {
		t.Fatalf("CreateMemoryCandidate(%s): %v", title, err)
	}
	note, err := f.repo.PromoteMemoryCandidate(ctx, repository.MemoryCandidateDecision{
		CandidateID:           cand.CandidateID,
		ExpectedCandidateHash: cand.ContentHash,
	})
	if err != nil {
		t.Fatalf("PromoteMemoryCandidate(%s): %v", title, err)
	}
	if sensitivity != "" && sensitivity != backendegress.SensitivityLocalOnly {
		note, err = f.repo.SetMemoryNoteSensitivity(ctx, note.NoteID, sensitivity)
		if err != nil {
			t.Fatalf("SetMemoryNoteSensitivity(%s): %v", sensitivity, err)
		}
	}
	return note
}

func TestInboundMCPMemoryPrivacyEnforcesMEM017SensitivityOverridesAndMEM008Tiers(t *testing.T) {
	f := newTestFixture(t, nil)
	ctx := context.Background()

	sess, err := f.repo.CreateSession(ctx, "Privacy Chat")
	if err != nil {
		t.Fatal(err)
	}
	clientA, tokenA := f.createClient(t, "Host A", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_PROPOSE,
	}, []string{sess.SessionID})
	_, tokenB := f.createClient(t, "Host B", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
	}, nil)

	localNote := promoteBeliefWithSensitivity(t, f, sess.SessionID, "Local Secret", "privacymarker LOCAL_ONLY_BODY_SECRET", backendegress.SensitivityLocalOnly)
	remoteNote := promoteBeliefWithSensitivity(t, f, sess.SessionID, "Remote Only", "privacymarker REMOTE_OK_BODY_SECRET", backendegress.SensitivityRemoteOK)
	shareNote := promoteBeliefWithSensitivity(t, f, sess.SessionID, "Shareable", "privacymarker AGENT_SHAREABLE_BODY", backendegress.SensitivityAgentShareable)

	// 1. Default policy: ONLY agent_shareable is visible to mcp_export.
	searchA := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"privacymarker","limit":10}}}`))
	if searchA["isError"] != false {
		t.Fatalf("searchA failed: %v", searchA)
	}
	items := searchA["structuredContent"].(map[string]any)["results"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["belief_id"] != shareNote.NoteID {
		t.Fatalf("expected only agent_shareable note %s, got %#v", shareNote.NoteID, items)
	}
	searchText := searchA["content"].([]any)[0].(map[string]any)["text"].(string)
	for _, secret := range []string{"LOCAL_ONLY_BODY_SECRET", "REMOTE_OK_BODY_SECRET"} {
		if strings.Contains(searchText, secret) {
			t.Fatalf("search leaked restricted memory %q", secret)
		}
	}

	// Direct read of local_only and remote_ok fails closed with identical "belief not found" message.
	missingRead := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":"mem_nonexistent"}}}`))
	missingMsg := missingRead["content"].([]any)[0].(map[string]any)["text"].(string)
	for _, blockedID := range []string{localNote.NoteID, remoteNote.NoteID} {
		res := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":%q}}}`, blockedID)))
		if res["isError"] != true {
			t.Fatalf("expected refusal reading restricted belief %s, got %v", blockedID, res)
		}
		gotMsg := res["content"].([]any)[0].(map[string]any)["text"].(string)
		if gotMsg != missingMsg {
			t.Fatalf("existence oracle: blocked read message %q != missing message %q", gotMsg, missingMsg)
		}
	}
	if f.audit.hasAction("memory.sensitivity.override_used") {
		t.Fatal("override_used must not be audited when no override was used")
	}

	// 2. Explicit DENY override for clientA on shareNote blocks clientA but not clientB.
	if _, err := f.repo.SetMemorySensitivityOverride(ctx,
		repository.MemorySensitivityTargetNote, shareNote.NoteID,
		backendegress.DestinationMCPExport, clientA.GetClientId(), false,
	); err != nil {
		t.Fatal(err)
	}
	deniedReadA := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":%q}}}`, shareNote.NoteID)))
	if deniedReadA["isError"] != true {
		t.Fatalf("expected deny override to block clientA, got %v", deniedReadA)
	}
	allowedReadB := mustRPCResult(t, f.postMCP(t, "/mcp", tokenB, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":%q}}}`, shareNote.NoteID)))
	if allowedReadB["isError"] != false {
		t.Fatalf("expected clientB to still read shareNote, got %v", allowedReadB)
	}

	// 3. Explicit ALLOW override for clientA on localNote discloses to clientA ONLY and audits content-free.
	if _, err := f.repo.SetMemorySensitivityOverride(ctx,
		repository.MemorySensitivityTargetNote, localNote.NoteID,
		backendegress.DestinationMCPExport, clientA.GetClientId(), true,
	); err != nil {
		t.Fatal(err)
	}
	overrideSearchA := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"privacymarker","limit":10}}}`))
	overrideItemsA := overrideSearchA["structuredContent"].(map[string]any)["results"].([]any)
	if len(overrideItemsA) != 1 || overrideItemsA[0].(map[string]any)["belief_id"] != localNote.NoteID {
		t.Fatalf("expected only overridden localNote for clientA, got %#v", overrideItemsA)
	}
	overrideReadA := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":%q}}}`, localNote.NoteID)))
	if overrideReadA["isError"] != false || !strings.Contains(overrideReadA["structuredContent"].(map[string]any)["content"].(string), "LOCAL_ONLY_BODY_SECRET") {
		t.Fatalf("expected overridden read for clientA to succeed: %v", overrideReadA)
	}
	// clientB must STILL NOT see localNote.
	blockedReadB := mustRPCResult(t, f.postMCP(t, "/mcp", tokenB, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":%q}}}`, localNote.NoteID)))
	if blockedReadB["isError"] != true {
		t.Fatalf("clientB must not inherit clientA's override: %v", blockedReadB)
	}

	// Verify content-free override audit rows (for both search and read).
	var overrideAudits int
	for _, entry := range f.audit.snapshot() {
		if entry.action == "memory.sensitivity.override_used" {
			overrideAudits++
			if entry.target != localNote.NoteID || entry.payload["destinationKind"] != backendegress.DestinationMCPExport || entry.payload["destination"] != clientA.GetClientId() {
				t.Fatalf("unexpected override audit entry: %+v", entry)
			}
		}
	}
	if overrideAudits != 2 {
		t.Fatalf("expected 2 memory.sensitivity.override_used audit rows (search + read), got %d", overrideAudits)
	}
	if strings.Contains(f.audit.allText(), "LOCAL_ONLY_BODY_SECRET") || strings.Contains(f.audit.allText(), "privacymarker") {
		t.Fatal("override audit leaked private memory content or query")
	}

	// 4. Audit failure fails closed without disclosing overridden note (BOTH read AND search).
	failAudit := &failingAuditRecorder{failAction: "memory.sensitivity.override_used"}
	strictServer := New(f.repo, f.vault, f.bus, f.dispatcher, f.sealer, failAudit, Options{Now: f.clock.Now})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(fmt.Sprintf(`{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":%q}}}`, localNote.NoteID)))
	req.Header.Set("Authorization", "Bearer "+tokenA)
	req.Header.Set("Content-Type", "application/json")
	strictServer.Handler().ServeHTTP(rec, req)
	failRes := mustRPCResult(t, rec)
	if failRes["isError"] != true || strings.Contains(rec.Body.String(), "LOCAL_ONLY_BODY_SECRET") {
		t.Fatalf("override audit failure on read must fail closed without disclosure: %s", rec.Body.String())
	}

	searchFailRec := httptest.NewRecorder()
	searchFailReq := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":90,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"privacymarker"}}}`))
	searchFailReq.Header.Set("Authorization", "Bearer "+tokenA)
	searchFailReq.Header.Set("Content-Type", "application/json")
	strictServer.Handler().ServeHTTP(searchFailRec, searchFailReq)
	searchFailRes := mustRPCResult(t, searchFailRec)
	if searchFailRes["isError"] != true || strings.Contains(searchFailRec.Body.String(), "LOCAL_ONLY_BODY_SECRET") {
		t.Fatalf("override audit failure on search must fail closed without disclosure: %s", searchFailRec.Body.String())
	}

	// 5. MEM-008: belief per-tier toggle disables search, read, and belief propose while master memory stays ON.
	if _, err := f.repo.SetMemoryTierEnabled(ctx, repository.MemoryTierBelief, false); err != nil {
		t.Fatal(err)
	}
	tierOffSearch := mustRPCResult(t, f.postMCP(t, "/mcp", tokenB, nil, `{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"privacymarker"}}}`))
	if tierOffSearch["isError"] != true {
		t.Fatalf("belief tier off must block search: %v", tierOffSearch)
	}
	tierOffRead := mustRPCResult(t, f.postMCP(t, "/mcp", tokenB, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":11,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":%q}}}`, shareNote.NoteID)))
	if tierOffRead["isError"] != true {
		t.Fatalf("belief tier off must block read: %v", tierOffRead)
	}
	tierOffProposeBelief := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, `{"jsonrpc":"2.0","id":12,"method":"tools/call","params":{"name":"turing.memory.propose","arguments":{"title":"Blocked","body":"Should fail","kind":"belief"}}}`))
	if tierOffProposeBelief["isError"] != true {
		t.Fatalf("belief tier off must block belief propose: %v", tierOffProposeBelief)
	}
	// Profile tier is still ON -> profile_edit proposal still succeeds.
	tierOnProposeProfile := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, `{"jsonrpc":"2.0","id":13,"method":"tools/call","params":{"name":"turing.memory.propose","arguments":{"title":"Profile Note","body":"Still allowed","kind":"profile_edit"}}}`))
	if tierOnProposeProfile["isError"] != false {
		t.Fatalf("profile_edit propose should succeed when only belief tier is off: %v", tierOnProposeProfile)
	}
	// Re-enable belief tier, disable belief on sess -> session-anchored belief proposal refused.
	if _, err := f.repo.SetMemoryTierEnabled(ctx, repository.MemoryTierBelief, true); err != nil {
		t.Fatal(err)
	}
	falseVal := false
	if _, err := f.repo.SetSessionMemorySettings(ctx, sess.SessionID, repository.MemoryControl{BeliefEnabled: &falseVal}); err != nil {
		t.Fatal(err)
	}
	sessOffPropose := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":14,"method":"tools/call","params":{"name":"turing.memory.propose","arguments":{"title":"Session Off","body":"Blocked","kind":"belief","session_id":%q}}}`, sess.SessionID)))
	if sessOffPropose["isError"] != true {
		t.Fatalf("session belief disabled must block session-anchored belief propose: %v", sessOffPropose)
	}
}

func pkceS256(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func TestOAuth21PKCEDCRApprovalRotationAndEgressBudget(t *testing.T) {
	f := newTestFixture(t, nil)
	ctx := context.Background()

	sess, err := f.repo.CreateSession(ctx, "Remote Host Session")
	if err != nil {
		t.Fatal(err)
	}
	shareNote := promoteBeliefWithSensitivity(t, f, sess.SessionID, "Budget Note", "budgettoken "+strings.Repeat("x", 3000), backendegress.SensitivityAgentShareable)

	const publicURL = "https://turing-mcp.example.ts.net"
	const claudeRedirect = "https://claude.ai/api/mcp/auth_callback"
	const googleRedirect = "https://vertexaisearch.cloud.google.com/oauth-redirect"

	srv := New(f.repo, f.vault, f.bus, f.dispatcher, f.sealer, f.audit, Options{
		PublicURL:                publicURL,
		OAuthEnabled:             true,
		OAuthDCREnabled:          true,
		OAuthAllowedRedirectURIs: []string{claudeRedirect, googleRedirect},
		DCRRateLimitPerMinute:    3,
		Now:                      f.clock.Now,
	})
	handler := srv.Handler()

	// 1. RFC 9728 Protected Resource Metadata + RFC 8414 Authorization Server Metadata + WWW-Authenticate hint.
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/.well-known/oauth-protected-resource", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), publicURL+"/mcp") {
		t.Fatalf("protected resource metadata = %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/.well-known/oauth-authorization-server", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"S256"`) || !strings.Contains(rec.Body.String(), publicURL+"/oauth/register") {
		t.Fatalf("auth server metadata = %d %s", rec.Code, rec.Body.String())
	}
	unauthRec := httptest.NewRecorder()
	handler.ServeHTTP(unauthRec, httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{}`)))
	if unauthRec.Code != http.StatusUnauthorized || !strings.Contains(unauthRec.Header().Get("WWW-Authenticate"), `resource_metadata="`+publicURL+`/.well-known/oauth-protected-resource"`) {
		t.Fatalf("WWW-Authenticate = %q (code=%d)", unauthRec.Header().Get("WWW-Authenticate"), unauthRec.Code)
	}

	// 2. Gated DCR rejects unallowlisted redirect URI and registers allowlisted Claude Duet & Gemini Spark.
	badDCR := httptest.NewRequest(http.MethodPost, "/oauth/register", strings.NewReader(`{"client_name":"Evil","redirect_uris":["https://evil.example/cb"]}`))
	badDCR.Header.Set("Content-Type", "application/json")
	badDCRRec := httptest.NewRecorder()
	handler.ServeHTTP(badDCRRec, badDCR)
	if badDCRRec.Code != http.StatusBadRequest || !strings.Contains(badDCRRec.Body.String(), "invalid_redirect_uri") {
		t.Fatalf("unallowlisted DCR = %d %s", badDCRRec.Code, badDCRRec.Body.String())
	}

	dcrReq := httptest.NewRequest(http.MethodPost, "/oauth/register", strings.NewReader(fmt.Sprintf(`{"client_name":"Claude Duet","redirect_uris":[%q],"token_endpoint_auth_method":"none"}`, claudeRedirect)))
	dcrReq.Header.Set("Content-Type", "application/json")
	dcrRec := httptest.NewRecorder()
	handler.ServeHTTP(dcrRec, dcrReq)
	if dcrRec.Code != http.StatusCreated {
		t.Fatalf("Claude DCR = %d %s", dcrRec.Code, dcrRec.Body.String())
	}
	var dcrResp map[string]any
	if err := json.Unmarshal(dcrRec.Body.Bytes(), &dcrResp); err != nil {
		t.Fatal(err)
	}
	clientID := dcrResp["client_id"].(string)

	// Confidential Gemini Spark DCR client.
	sparkReq := httptest.NewRequest(http.MethodPost, "/oauth/register", strings.NewReader(fmt.Sprintf(`{"client_name":"Gemini Spark","redirect_uris":[%q],"token_endpoint_auth_method":"client_secret_basic"}`, googleRedirect)))
	sparkReq.Header.Set("Content-Type", "application/json")
	sparkRec := httptest.NewRecorder()
	handler.ServeHTTP(sparkRec, sparkReq)
	if sparkRec.Code != http.StatusCreated {
		t.Fatalf("Spark DCR = %d %s", sparkRec.Code, sparkRec.Body.String())
	}
	var sparkResp map[string]any
	_ = json.Unmarshal(sparkRec.Body.Bytes(), &sparkResp)
	if sparkResp["client_secret"] == "" {
		t.Fatal("confidential DCR client missing client_secret")
	}
	// Rate limit kicks in on 4th DCR request within 1 minute (limit=3; 3 already ran: Evil + Claude + Spark).
	rlReq := httptest.NewRequest(http.MethodPost, "/oauth/register", strings.NewReader(fmt.Sprintf(`{"client_name":"Burst","redirect_uris":[%q]}`, claudeRedirect)))
	rlReq.Header.Set("Content-Type", "application/json")
	rlRec := httptest.NewRecorder()
	handler.ServeHTTP(rlRec, rlReq)
	if rlRec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on DCR burst, got %d", rlRec.Code)
	}

	// 3. /oauth/authorize rejects plain PKCE and creates pending owner-approval request for S256.
	verifier := "abcdefghijklmnopqrstuvwxyz0123456789-._~ABCD1234"
	challenge := pkceS256(verifier)

	plainAuth := httptest.NewRecorder()
	handler.ServeHTTP(plainAuth, httptest.NewRequest(http.MethodGet,
		"/oauth/authorize?response_type=code&client_id="+url.QueryEscape(clientID)+
			"&redirect_uri="+url.QueryEscape(claudeRedirect)+
			"&code_challenge="+url.QueryEscape(challenge)+"&code_challenge_method=plain&state=s1", nil))
	if plainAuth.Code != http.StatusFound || !strings.Contains(plainAuth.Header().Get("Location"), "error=invalid_request") {
		t.Fatalf("plain PKCE should redirect with invalid_request, got %d %q", plainAuth.Code, plainAuth.Header().Get("Location"))
	}

	authRec := httptest.NewRecorder()
	handler.ServeHTTP(authRec, httptest.NewRequest(http.MethodGet,
		"/oauth/authorize?response_type=code&client_id="+url.QueryEscape(clientID)+
			"&redirect_uri="+url.QueryEscape(claudeRedirect)+
			"&code_challenge="+url.QueryEscape(challenge)+"&code_challenge_method=S256"+
			"&scope="+url.QueryEscape("memory:read tasks:submit tasks:read")+
			"&resource="+url.QueryEscape(publicURL+"/mcp")+"&state=xyz-state", nil))
	if authRec.Code != http.StatusAccepted {
		t.Fatalf("/oauth/authorize = %d %s", authRec.Code, authRec.Body.String())
	}
	var authBody map[string]any
	_ = json.Unmarshal(authRec.Body.Bytes(), &authBody)
	requestID := authBody["request_id"].(string)
	cookies := authRec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected browser session cookie on /oauth/authorize")
	}

	// Owner sees pending request via authenticated gRPC and approves with egress_granted=false first to test fail-closed egress gate!
	listed, err := srv.ListInboundMcpOAuthRequests(ctx, &turingv1.ListInboundMcpOAuthRequestsRequest{ClientId: clientID})
	if err != nil || len(listed.GetRequests()) != 1 || listed.GetRequests()[0].GetStatus() != turingv1.InboundMcpOAuthRequestStatus_INBOUND_MCP_OAUTH_REQUEST_STATUS_PENDING {
		t.Fatalf("ListInboundMcpOAuthRequests = %+v, %v", listed, err)
	}
	approved, err := srv.ApproveInboundMcpOAuthRequest(ctx, &turingv1.ApproveInboundMcpOAuthRequestRequest{
		RequestId: requestID,
		ApprovedScopes: []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ,
		},
		AllowedSessionIds: []string{sess.SessionID},
		EgressGranted:     false, // deliberately NOT granting egress yet!
		MaxResponseBytes:  1024,
	})
	if err != nil || approved.GetAuthorizationCode() == "" {
		t.Fatalf("ApproveInboundMcpOAuthRequest = %+v, %v", approved, err)
	}

	// Browser resume redirects ONCE with code + state, then returns 410 Gone on second attempt.
	resumeReq := httptest.NewRequest(http.MethodGet, "/oauth/authorize/resume?request_id="+url.QueryEscape(requestID), nil)
	resumeReq.AddCookie(cookies[0])
	resumeRec := httptest.NewRecorder()
	handler.ServeHTTP(resumeRec, resumeReq)
	if resumeRec.Code != http.StatusFound || !strings.Contains(resumeRec.Header().Get("Location"), "code="+approved.GetAuthorizationCode()) || !strings.Contains(resumeRec.Header().Get("Location"), "state=xyz-state") {
		t.Fatalf("resume = %d loc=%q", resumeRec.Code, resumeRec.Header().Get("Location"))
	}
	resumeRec2 := httptest.NewRecorder()
	handler.ServeHTTP(resumeRec2, resumeReq)
	if resumeRec2.Code != http.StatusGone {
		t.Fatalf("second resume = %d, want 410 Gone", resumeRec2.Code)
	}

	// 4. /oauth/token rejects wrong PKCE verifier, accepts exact S256 verifier.
	postForm := func(path string, vals url.Values) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(vals.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	badPKCE := postForm("/oauth/token", url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {clientID},
		"code":          {approved.GetAuthorizationCode()},
		"redirect_uri":  {claudeRedirect},
		"code_verifier": {"WRONG_VERIFIER_0123456789abcdefghijklmnopqrstuvwxyz"},
	})
	if badPKCE.Code != http.StatusBadRequest {
		t.Fatalf("wrong PKCE verifier = %d %s", badPKCE.Code, badPKCE.Body.String())
	}

	tokRec := postForm("/oauth/token", url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {clientID},
		"code":          {approved.GetAuthorizationCode()},
		"redirect_uri":  {claudeRedirect},
		"code_verifier": {verifier},
		"resource":      {publicURL + "/mcp"},
	})
	if tokRec.Code != http.StatusOK {
		t.Fatalf("token exchange = %d %s", tokRec.Code, tokRec.Body.String())
	}
	var tokResp map[string]any
	_ = json.Unmarshal(tokRec.Body.Bytes(), &tokResp)
	access1 := tokResp["access_token"].(string)
	refresh1 := tokResp["refresh_token"].(string)

	// 5. Per-host egress_granted=false blocks tools/call with -32003!
	callMCP := func(token, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	mustRPCError(t, callMCP(access1, fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":%q}}}`, shareNote.NoteID)), rpcErrForbidden)

	// Grant egress with strict 1024-byte response budget! Also verify omitting
	// redirect_uris preserves existing redirect_uris and >16384 budget is rejected.
	if _, err := srv.UpdateInboundMcpClientEgressPolicy(ctx, &turingv1.UpdateInboundMcpClientEgressPolicyRequest{
		ClientId:         clientID,
		EgressGranted:    true,
		MaxResponseBytes: 32768,
	}); err == nil {
		t.Fatal("expected max_response_bytes > 16384 to be rejected")
	}
	updatedPolicy, err := srv.UpdateInboundMcpClientEgressPolicy(ctx, &turingv1.UpdateInboundMcpClientEgressPolicyRequest{
		ClientId:         clientID,
		EgressGranted:    true,
		MaxResponseBytes: 1024,
		AllowedTools:     []string{"files/files.read"},
	})
	if err != nil {
		t.Fatalf("UpdateInboundMcpClientEgressPolicy: %v", err)
	}
	if len(updatedPolicy.GetRedirectUris()) != 1 || updatedPolicy.GetRedirectUris()[0] != claudeRedirect {
		t.Fatalf("omitting redirect_uris must preserve existing redirect_uris, got %v", updatedPolicy.GetRedirectUris())
	}
	// Updating egress again without passing allowed_tools must preserve allowed_tools!
	preserved, err := srv.UpdateInboundMcpClientEgressPolicy(ctx, &turingv1.UpdateInboundMcpClientEgressPolicyRequest{
		ClientId:      clientID,
		EgressGranted: true,
	})
	if err != nil || len(preserved.GetAllowedTools()) != 1 || preserved.GetAllowedTools()[0] != "files/files.read" || preserved.GetMaxResponseBytes() != 1024 {
		t.Fatalf("omitting allowed_tools/max_response_bytes must preserve them, got %+v err=%v", preserved, err)
	}

	budgetRes := mustRPCResult(t, callMCP(access1, fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":%q}}}`, shareNote.NoteID)))
	if budgetRes["isError"] != false {
		t.Fatalf("read with egress granted failed: %v", budgetRes)
	}
	// Verify TOTAL encoded tool result (both content[].text and structuredContent) fits <= 1024 bytes!
	totalEncoded := marshalCompactJSON(budgetRes)
	if len(totalEncoded) > 1024 || budgetRes["structuredContent"].(map[string]any)["truncated"] != true {
		t.Fatalf("total response budget 1024 not enforced: totalLen=%d truncated=%v", len(totalEncoded), budgetRes["structuredContent"].(map[string]any)["truncated"])
	}

	// Turning OAuth OFF must immediately reject existing OAuth access tokens!
	disabledOAuthSrv := New(f.repo, f.vault, f.bus, f.dispatcher, f.sealer, f.audit, Options{
		OAuthEnabled: false,
		Now:          f.clock.Now,
	})
	disabledReq := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":20,"method":"ping"}`))
	disabledReq.Header.Set("Authorization", "Bearer "+access1)
	disabledReq.Header.Set("Content-Type", "application/json")
	disabledRec := httptest.NewRecorder()
	disabledOAuthSrv.Handler().ServeHTTP(disabledRec, disabledReq)
	if disabledRec.Code != http.StatusUnauthorized {
		t.Fatalf("OAuth access token must be rejected when OAuthEnabled=false, got %d", disabledRec.Code)
	}

	// RotateInboundMcpClientToken must refuse OAuth-only clients rather than minting a static bearer.
	if _, err := srv.RotateInboundMcpClientToken(ctx, &turingv1.RotateInboundMcpClientTokenRequest{ClientId: clientID}); err == nil {
		t.Fatal("expected RotateInboundMcpClientToken to refuse OAuth-only client")
	}

	// 6. Refresh token rotation + reuse detection revokes entire token family!
	refRec := postForm("/oauth/token", url.Values{
		"grant_type":    {"refresh_token"},
		"client_id":     {clientID},
		"refresh_token": {refresh1},
	})
	if refRec.Code != http.StatusOK {
		t.Fatalf("refresh exchange = %d %s", refRec.Code, refRec.Body.String())
	}
	var refResp map[string]any
	_ = json.Unmarshal(refRec.Body.Bytes(), &refResp)
	access2 := refResp["access_token"].(string)

	// Verify real token_refreshed writer emits grant="refresh_token" and familyId projected by AuditService.
	var sawRefreshed bool
	refAuditSrv := audit.New(f.repo)
	for _, rec := range f.audit.snapshot() {
		if rec.action == "inbound_mcp.oauth.token_refreshed" {
			sawRefreshed = true
			if err := refAuditSrv.Record(ctx, "", rec.actorType, rec.actorID, rec.action, rec.target, rec.payload); err != nil {
				t.Fatal(err)
			}
		}
	}
	if !sawRefreshed {
		t.Fatal("expected inbound_mcp.oauth.token_refreshed audit entry")
	}
	refAct := "inbound_mcp.oauth.token_refreshed"
	refListed, err := refAuditSrv.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{Action: &refAct})
	if err != nil || len(refListed.GetEntries()) != 1 {
		t.Fatalf("ListAuditEntries(token_refreshed) = (%d, %v), want 1", len(refListed.GetEntries()), err)
	}
	if p := refListed.GetEntries()[0].GetPayload(); p.GetMethod() != "refresh_token" || p.GetTokenId() == "" {
		t.Fatalf("token_refreshed projected payload = %+v, want method=refresh_token and non-empty token_id", p)
	}

	// Reusing refresh1 revokes access2 immediately!
	reuseRec := postForm("/oauth/token", url.Values{
		"grant_type":    {"refresh_token"},
		"client_id":     {clientID},
		"refresh_token": {refresh1},
	})
	if reuseRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on refresh token reuse, got %d", reuseRec.Code)
	}
	if !f.audit.hasAction("inbound_mcp.oauth.refresh_reuse_detected") {
		t.Fatal("expected inbound_mcp.oauth.refresh_reuse_detected audit row")
	}
	revokedCall := callMCP(access2, `{"jsonrpc":"2.0","id":3,"method":"ping"}`)
	if revokedCall.Code != http.StatusUnauthorized {
		t.Fatalf("access2 must fail with 401 after family revocation, got %d", revokedCall.Code)
	}

	// Audit log must NEVER contain any raw OAuth secret, auth code, verifier, or token.
	auditDump := f.audit.allText()
	for _, secret := range []string{approved.GetAuthorizationCode(), verifier, access1, refresh1, access2, sparkResp["client_secret"].(string)} {
		if strings.Contains(auditDump, secret) {
			t.Fatalf("OAuth secret leaked into audit log")
		}
	}
}

func TestMCPP008InlineTasksServerMappingLifecycleIsolationAndCancel(t *testing.T) {
	f := newTestFixture(t, nil)
	ctx := context.Background()
	disp := &cancellableDispatcher{}
	srv := New(f.repo, f.vault, f.bus, disp, f.sealer, f.audit, Options{Now: f.clock.Now})
	f.server = srv
	f.handler = srv.Handler()

	sess, err := f.repo.CreateSession(ctx, "MCPP-008 Session")
	if err != nil {
		t.Fatal(err)
	}
	clientAResp, err := srv.CreateInboundMcpClient(ctx, &turingv1.CreateInboundMcpClientRequest{
		Name: "Host A",
		Scopes: []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ,
		},
		AllowedSessionIds: []string{sess.SessionID},
		EgressGranted:     proto.Bool(true),
		MaxResponseBytes:  1024,
	})
	if err != nil {
		t.Fatal(err)
	}
	tokenA := clientAResp.GetBearerToken()

	clientBResp, err := srv.CreateInboundMcpClient(ctx, &turingv1.CreateInboundMcpClientRequest{
		Name: "Host B",
		Scopes: []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ,
		},
		AllowedSessionIds: []string{sess.SessionID},
		EgressGranted:     proto.Bool(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	tokenB := clientBResp.GetBearerToken()

	modernHeaders := func(method, name string) map[string]string {
		h := map[string]string{
			"Mcp-Protocol-Version": ProtocolVersionModern,
			"Mcp-Method":           method,
		}
		if name != "" {
			h["Mcp-Name"] = name
		}
		return h
	}

	// 1. server/discover advertises io.modelcontextprotocol/tasks and tools/list advertises optional taskSupport.
	discRes := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, modernHeaders("server/discover", ""), `{"jsonrpc":"2.0","id":1,"method":"server/discover"}`))
	exts := discRes["capabilities"].(map[string]any)["extensions"].(map[string]any)
	if _, ok := exts[mcpwire.TasksExtensionKey]; !ok {
		t.Fatalf("server/discover missing tasks extension: %#v", discRes["capabilities"])
	}
	listRes := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, modernHeaders("tools/list", ""), `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	foundTaskSupport := false
	for _, rawTool := range listRes["tools"].([]any) {
		tool := rawTool.(map[string]any)
		if tool["name"] == toolTasksSubmit {
			if exec, ok := tool["execution"].(map[string]any); ok && exec["taskSupport"] == "optional" {
				foundTaskSupport = true
			}
		}
	}
	if !foundTaskSupport {
		t.Fatalf("turing.tasks.submit missing execution.taskSupport=optional: %#v", listRes["tools"])
	}

	// 2. Submit in 2026-07-28 task mode -> returns flat resultType="task" parseable by mcpwire.ParseTaskCreateResult!
	submitBody := fmt.Sprintf(`{
		"jsonrpc":"2.0","id":3,"method":"tools/call",
		"params":{
			"name":"turing.tasks.submit",
			"arguments":{"session_id":%q,"prompt":"summarize local notes","idempotency_key":"k1"},
			"task":{"ttlMs":300000}
		}
	}`, sess.SessionID)
	createRaw := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, modernHeaders("tools/call", toolTasksSubmit), submitBody))
	createdTask, err := mcpwire.ParseTaskCreateResult(createRaw)
	if err != nil {
		t.Fatalf("mcpwire.ParseTaskCreateResult failed: %v (raw=%#v)", err, createRaw)
	}
	if createdTask.Status != mcpwire.TaskStatusWorking || !strings.HasPrefix(createdTask.TaskID, mcpTaskIDPrefix) {
		t.Fatalf("unexpected created task: %+v", createdTask)
	}

	// Idempotent replay returns the EXACT same opaque taskId.
	replayRaw := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, modernHeaders("tools/call", toolTasksSubmit), submitBody))
	replayedTask, err := mcpwire.ParseTaskCreateResult(replayRaw)
	if err != nil || replayedTask.TaskID != createdTask.TaskID {
		t.Fatalf("replayed taskId = %q (err=%v), want %q", replayedTask.TaskID, err, createdTask.TaskID)
	}

	// Verify run has MEM-017 mcp_export destination attached!
	taskRow, err := f.repo.GetInboundMCPTaskForClient(ctx, clientAResp.GetClient().GetClientId(), createdTask.TaskID, f.clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	memDest, err := f.repo.RunMemoryDestination(ctx, taskRow.RunID)
	if err != nil || memDest.DestinationKind != backendegress.DestinationMCPExport || memDest.Destination != clientAResp.GetClient().GetClientId() {
		t.Fatalf("submitted task RunMemoryDestination = %+v, %v", memDest, err)
	}

	// 3. Cross-client isolation: Host B CANNOT read or cancel Host A's task!
	mustRPCError(t, f.postMCP(t, "/mcp", tokenB, modernHeaders("tasks/get", ""), fmt.Sprintf(`{"jsonrpc":"2.0","id":4,"method":"tasks/get","params":{"taskId":%q}}`, createdTask.TaskID)), rpcErrInvalidParams)
	mustRPCError(t, f.postMCP(t, "/mcp", tokenB, modernHeaders("tasks/cancel", ""), fmt.Sprintf(`{"jsonrpc":"2.0","id":5,"method":"tasks/cancel","params":{"taskId":%q}}`, createdTask.TaskID)), rpcErrInvalidParams)

	// 4. tasks/get tracks waiting_approval -> input_required, then completed -> bounded inline result!
	if _, err := f.database.ExecContext(ctx, `UPDATE agent_runs SET status = 'waiting_approval' WHERE id = ?`, taskRow.RunID); err != nil {
		t.Fatal(err)
	}
	waitRaw := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, modernHeaders("tasks/get", ""), fmt.Sprintf(`{"jsonrpc":"2.0","id":6,"method":"tasks/get","params":{"taskId":%q}}`, createdTask.TaskID)))
	waitState, err := mcpwire.ParseTaskGetResult(waitRaw)
	if err != nil || waitState.Status != mcpwire.TaskStatusInputRequired {
		t.Fatalf("waiting_approval state = %+v, err=%v", waitState, err)
	}

	longOutput := strings.Repeat("Z", 3000)
	if _, err := f.database.ExecContext(ctx, `UPDATE messages SET content = ? WHERE run_id = ? AND role = 'assistant'`, longOutput, taskRow.RunID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.database.ExecContext(ctx, `UPDATE agent_runs SET status = 'completed', outcome_reason = 'none' WHERE id = ?`, taskRow.RunID); err != nil {
		t.Fatal(err)
	}
	doneRaw := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, modernHeaders("tasks/get", ""), fmt.Sprintf(`{"jsonrpc":"2.0","id":7,"method":"tasks/get","params":{"taskId":%q}}`, createdTask.TaskID)))
	doneState, err := mcpwire.ParseTaskGetResult(doneRaw)
	if err != nil || doneState.Status != mcpwire.TaskStatusCompleted || doneState.Result == nil {
		t.Fatalf("completed task state = %+v, err=%v", doneState, err)
	}
	doneText := doneState.Result["content"].([]any)[0].(map[string]any)["text"].(string)
	if len(doneText) > 1024 {
		t.Fatalf("completed inline result exceeded client 1024 budget: len=%d", len(doneText))
	}

	// 5. Submit a second task and cancel via tasks/cancel -> cancels run as abandoned & notifies dispatcher!
	submit2 := fmt.Sprintf(`{
		"jsonrpc":"2.0","id":8,"method":"tools/call",
		"params":{
			"name":"turing.tasks.submit",
			"arguments":{"session_id":%q,"prompt":"cancellable task"},
			"_meta":{"io.modelcontextprotocol/clientCapabilities":{"extensions":{"io.modelcontextprotocol/tasks":{}}}}
		}
	}`, sess.SessionID)
	task2, err := mcpwire.ParseTaskCreateResult(mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, modernHeaders("tools/call", toolTasksSubmit), submit2)))
	if err != nil {
		t.Fatalf("ParseTaskCreateResult(2): %v", err)
	}
	task2Row, err := f.repo.GetInboundMCPTaskForClient(ctx, clientAResp.GetClient().GetClientId(), task2.TaskID, f.clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	cancelRaw := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, modernHeaders("tasks/cancel", ""), fmt.Sprintf(`{"jsonrpc":"2.0","id":9,"method":"tasks/cancel","params":{"taskId":%q}}`, task2.TaskID)))
	cancelState, err := mcpwire.ParseTaskGetResult(cancelRaw)
	if err != nil || cancelState.Status != mcpwire.TaskStatusCancelled {
		t.Fatalf("cancelState = %+v, err=%v", cancelState, err)
	}
	run2, err := f.repo.GetRun(ctx, task2Row.RunID)
	if err != nil || run2.Status != "cancelled" || run2.OutcomeReason != string(runoutcome.ReasonAbandoned) {
		t.Fatalf("cancelled run2 = %+v, err=%v; want cancelled/abandoned", run2, err)
	}
	if got := disp.cancelledRuns(); len(got) != 1 || got[0] != task2Row.RunID {
		t.Fatalf("dispatcher.CancelRun calls = %v, want [%s]", got, task2Row.RunID)
	}
}

func TestOAuthConfidentialAuthRevokeResumeExpiryCapsAndToolAllowlists(t *testing.T) {
	f := newTestFixture(t, nil)
	ctx := context.Background()

	sess, err := f.repo.CreateSession(ctx, "OAuth Edge Cases")
	if err != nil {
		t.Fatal(err)
	}
	const publicURL = "https://turing-mcp.example.ts.net"
	const googleRedirect = "https://vertexaisearch.cloud.google.com/oauth-redirect"

	srv := New(f.repo, f.vault, f.bus, f.dispatcher, f.sealer, f.audit, Options{
		PublicURL:                   publicURL,
		OAuthEnabled:                true,
		OAuthDCREnabled:             true,
		OAuthAllowedRedirectURIs:    []string{googleRedirect},
		OAuthAccessTokenTTL:         10 * time.Minute,
		OAuthRefreshTokenTTL:        20 * time.Minute,
		OAuthAuthRequestTTL:         5 * time.Minute,
		OAuthAuthCodeTTL:            2 * time.Minute,
		DCRRateLimitPerMinute:       100,
		AuthorizeRateLimitPerMinute: 20,
		Now:                         f.clock.Now,
	})
	handler := srv.Handler()

	// 1. Register a confidential client via DCR.
	regReq := httptest.NewRequest(http.MethodPost, "/oauth/register", strings.NewReader(fmt.Sprintf(`{"client_name":"Gemini Spark","redirect_uris":[%q],"token_endpoint_auth_method":"client_secret_basic"}`, googleRedirect)))
	regReq.Header.Set("Content-Type", "application/json")
	regRec := httptest.NewRecorder()
	handler.ServeHTTP(regRec, regReq)
	if regRec.Code != http.StatusCreated {
		t.Fatalf("confidential DCR = %d %s", regRec.Code, regRec.Body.String())
	}
	var regResp map[string]any
	_ = json.Unmarshal(regRec.Body.Bytes(), &regResp)
	confID := regResp["client_id"].(string)
	confSecret := regResp["client_secret"].(string)

	// Start an auth request and test resume error cases (missing/wrong cookie, denied, expired).
	verifier := "0123456789abcdefghijklmnopqrstuvwxyz-._~ABCDEFGH"
	challenge := pkceS256(verifier)
	startAuth := func(cid, st string) (string, *http.Cookie, *httptest.ResponseRecorder) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet,
			"/oauth/authorize?response_type=code&client_id="+url.QueryEscape(cid)+
				"&redirect_uri="+url.QueryEscape(googleRedirect)+
				"&code_challenge="+url.QueryEscape(challenge)+"&code_challenge_method=S256&scope=memory:read+tasks:submit+tasks:read+events:subscribe&state="+url.QueryEscape(st), nil))
		var b map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &b)
		reqID, _ := b["request_id"].(string)
		var c *http.Cookie
		if cookies := rec.Result().Cookies(); len(cookies) > 0 {
			c = cookies[0]
		}
		return reqID, c, rec
	}

	denyID, denyCookie, denyStart := startAuth(confID, "deny-st")
	if denyStart.Code != http.StatusAccepted {
		t.Fatalf("startAuth = %d", denyStart.Code)
	}
	// Missing cookie -> 401; wrong cookie -> 401.
	noCookieRec := httptest.NewRecorder()
	handler.ServeHTTP(noCookieRec, httptest.NewRequest(http.MethodGet, "/oauth/authorize/resume?request_id="+url.QueryEscape(denyID), nil))
	if noCookieRec.Code != http.StatusUnauthorized {
		t.Fatalf("resume without cookie = %d, want 401", noCookieRec.Code)
	}
	wrongCookieReq := httptest.NewRequest(http.MethodGet, "/oauth/authorize/resume?request_id="+url.QueryEscape(denyID), nil)
	wrongCookieReq.AddCookie(&http.Cookie{Name: oauthBrowserCookie, Value: "mcpbr_wrong"})
	wrongCookieRec := httptest.NewRecorder()
	handler.ServeHTTP(wrongCookieRec, wrongCookieReq)
	if wrongCookieRec.Code != http.StatusUnauthorized {
		t.Fatalf("resume with wrong cookie = %d, want 401", wrongCookieRec.Code)
	}

	// Owner denies -> resume redirects with error=access_denied.
	if _, err := srv.DenyInboundMcpOAuthRequest(ctx, &turingv1.DenyInboundMcpOAuthRequestRequest{RequestId: denyID}); err != nil {
		t.Fatal(err)
	}
	deniedResumeReq := httptest.NewRequest(http.MethodGet, "/oauth/authorize/resume?request_id="+url.QueryEscape(denyID), nil)
	deniedResumeReq.AddCookie(denyCookie)
	deniedResumeRec := httptest.NewRecorder()
	handler.ServeHTTP(deniedResumeRec, deniedResumeReq)
	if deniedResumeRec.Code != http.StatusFound || !strings.Contains(deniedResumeRec.Header().Get("Location"), "error=access_denied") {
		t.Fatalf("denied resume = %d loc=%q", deniedResumeRec.Code, deniedResumeRec.Header().Get("Location"))
	}

	// Expired auth request -> resume redirects with access_denied.
	expReqID, expCookie, _ := startAuth(confID, "exp-st")
	f.clock.Advance(6 * time.Minute)
	expResumeReq := httptest.NewRequest(http.MethodGet, "/oauth/authorize/resume?request_id="+url.QueryEscape(expReqID), nil)
	expResumeReq.AddCookie(expCookie)
	expResumeRec := httptest.NewRecorder()
	handler.ServeHTTP(expResumeRec, expResumeReq)
	if expResumeRec.Code != http.StatusFound || !strings.Contains(expResumeRec.Header().Get("Location"), "error=access_denied") {
		t.Fatalf("expired resume = %d loc=%q", expResumeRec.Code, expResumeRec.Header().Get("Location"))
	}

	// 2. Confidential client auth checks on /oauth/token (missing, wrong, conflicting, valid Basic).
	okReqID, _, _ := startAuth(confID, "ok-st")
	okApproved, err := srv.ApproveInboundMcpOAuthRequest(ctx, &turingv1.ApproveInboundMcpOAuthRequestRequest{
		RequestId: okReqID,
		ApprovedScopes: []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
		},
		AllowedSessionIds: []string{sess.SessionID},
		AllowedTools:      []string{"files/files.read"},
		EgressGranted:     true,
	})
	if err != nil {
		t.Fatal(err)
	}
	postToken := func(basicUser, basicPass string, vals url.Values) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(vals.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if basicUser != "" {
			req.SetBasicAuth(basicUser, basicPass)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	baseCodeVals := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {okApproved.GetAuthorizationCode()},
		"redirect_uri":  {googleRedirect},
		"code_verifier": {verifier},
	}
	// Missing secret -> 401.
	missingSec := url.Values{"grant_type": {"authorization_code"}, "client_id": {confID}, "code": {okApproved.GetAuthorizationCode()}, "redirect_uri": {googleRedirect}, "code_verifier": {verifier}}
	if rec := postToken("", "", missingSec); rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing confidential secret = %d, want 401", rec.Code)
	}
	// Wrong secret -> 401.
	if rec := postToken(confID, "tmcps_wrong", baseCodeVals); rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong confidential secret = %d, want 401", rec.Code)
	}
	// Duplicated auth (both Basic AND body client_secret) -> 401.
	dupVals := url.Values{"grant_type": {"authorization_code"}, "code": {okApproved.GetAuthorizationCode()}, "redirect_uri": {googleRedirect}, "code_verifier": {verifier}, "client_secret": {confSecret}}
	if rec := postToken(confID, confSecret, dupVals); rec.Code != http.StatusUnauthorized {
		t.Fatalf("duplicated client secret = %d, want 401", rec.Code)
	}
	// Valid HTTP Basic succeeds!
	tokRec := postToken(confID, confSecret, baseCodeVals)
	if tokRec.Code != http.StatusOK {
		t.Fatalf("valid confidential Basic token exchange = %d %s", tokRec.Code, tokRec.Body.String())
	}
	var tokResp map[string]any
	_ = json.Unmarshal(tokRec.Body.Bytes(), &tokResp)
	accTok := tokResp["access_token"].(string)
	refTok := tokResp["refresh_token"].(string)

	// 3. Submit task with client allowed_tools enforced (files/files.read ONLY!).
	callWith := func(token, body string, extra map[string]string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		for k, v := range extra {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	subRec := callWith(accTok, fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"turing.tasks.submit","arguments":{"session_id":%q,"prompt":"check tools"},"task":{}}}`, sess.SessionID), map[string]string{
		"Mcp-Protocol-Version": ProtocolVersionModern,
		"Mcp-Method":           "tools/call",
		"Mcp-Name":             toolTasksSubmit,
	})
	taskCreated, err := mcpwire.ParseTaskCreateResult(mustRPCResult(t, subRec))
	if err != nil {
		t.Fatal(err)
	}
	taskRow, err := f.repo.GetInboundMCPTaskForClient(ctx, confID, taskCreated.TaskID, f.clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	sel, err := f.repo.RunToolSelection(ctx, taskRow.RunID)
	if err != nil || !sel.Enforced || !sel.Allows("files/files.read") || sel.Allows("system/system.time") {
		t.Fatalf("allowed_tools not enforced on MCP task run: %+v, err=%v", sel, err)
	}

	// Register a remote MCP server and verify allowed_tools referencing it is refused at submit time!
	if _, err := f.repo.RegisterMCPServer(ctx, repository.ImportedMCPServer{
		Name: "remote-demo",
		URL:  "https://remote-mcp.example.com/mcp",
		Tier: repository.MCPServerTierRemoteURL,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := srv.UpdateInboundMcpClientEgressPolicy(ctx, &turingv1.UpdateInboundMcpClientEgressPolicyRequest{
		ClientId:            confID,
		EgressGranted:       true,
		AllowedTools:        []string{"remote-demo/remote.tool"},
		ReplaceAllowedTools: true,
	}); err != nil {
		t.Fatal(err)
	}
	remoteRefused := mustRPCResult(t, callWith(accTok, fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"turing.tasks.submit","arguments":{"session_id":%q,"prompt":"try remote tool"}}}`, sess.SessionID), nil))
	if remoteRefused["isError"] != true {
		t.Fatalf("expected refusal when allowed_tools names a remote MCP server, got %v", remoteRefused)
	}

	// 4. Setting egress_granted=false blocks tasks/get, tasks/cancel, and events/subscribe!
	if _, err := srv.UpdateInboundMcpClientEgressPolicy(ctx, &turingv1.UpdateInboundMcpClientEgressPolicyRequest{
		ClientId:      confID,
		EgressGranted: false,
	}); err != nil {
		t.Fatal(err)
	}
	mustRPCError(t, callWith(accTok, fmt.Sprintf(`{"jsonrpc":"2.0","id":3,"method":"tasks/get","params":{"taskId":%q}}`, taskCreated.TaskID), map[string]string{
		"Mcp-Protocol-Version": ProtocolVersionModern, "Mcp-Method": "tasks/get",
	}), rpcErrForbidden)
	mustRPCError(t, callWith(accTok, fmt.Sprintf(`{"jsonrpc":"2.0","id":4,"method":"tasks/cancel","params":{"taskId":%q}}`, taskCreated.TaskID), map[string]string{
		"Mcp-Protocol-Version": ProtocolVersionModern, "Mcp-Method": "tasks/cancel",
	}), rpcErrForbidden)
	mustRPCError(t, callWith(accTok, `{"jsonrpc":"2.0","id":5,"method":"events/subscribe","params":{"name":"attention.changed","delivery":{"type":"webhook","url":"https://cb.example/hook","secret":"whsec_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}}}`, nil), rpcErrForbidden)

	// 5. /oauth/revoke: another client cannot revoke confID's token; confID revoking refresh token revokes access token too!
	otherClient, _ := f.createClient(t, "Other Static", nil, nil)
	revokePost := func(user, pass string, vals url.Values) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/oauth/revoke", strings.NewReader(vals.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if user != "" {
			req.SetBasicAuth(user, pass)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	_ = revokePost("", "", url.Values{"client_id": {otherClient.GetClientId()}, "token": {accTok}})
	if rec := callWith(accTok, `{"jsonrpc":"2.0","id":6,"method":"ping"}`, nil); rec.Code != http.StatusOK {
		t.Fatalf("cross-client /oauth/revoke must not revoke another client's token, got %d", rec.Code)
	}
	if rec := revokePost(confID, confSecret, url.Values{"token": {refTok}}); rec.Code != http.StatusOK {
		t.Fatalf("/oauth/revoke = %d, want 200", rec.Code)
	}
	if rec := callWith(accTok, `{"jsonrpc":"2.0","id":7,"method":"ping"}`, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("revoking refresh token must revoke access token in same family, got %d", rec.Code)
	}
	// Verify real token_revoked writer emits familyId projected by AuditService.
	var sawRevoked bool
	auditSrv := audit.New(f.repo)
	for _, rec := range f.audit.snapshot() {
		if rec.action == "inbound_mcp.oauth.token_revoked" {
			sawRevoked = true
			if err := auditSrv.Record(ctx, "", rec.actorType, rec.actorID, rec.action, rec.target, rec.payload); err != nil {
				t.Fatal(err)
			}
		}
	}
	if !sawRevoked {
		t.Fatal("expected inbound_mcp.oauth.token_revoked audit entry")
	}
	revAct := "inbound_mcp.oauth.token_revoked"
	listed, err := auditSrv.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{Action: &revAct})
	if err != nil || len(listed.GetEntries()) != 1 {
		t.Fatalf("ListAuditEntries(token_revoked) = (%d, %v), want 1", len(listed.GetEntries()), err)
	}
	if p := listed.GetEntries()[0].GetPayload(); p.GetTokenId() == "" {
		t.Fatalf("token_revoked projected payload missing familyId -> token_id: %+v", p)
	}

	// 6. Per-client pending auth request cap (8) + PurgeExpired reclaiming stale unapproved DCR clients!
	for i := range repository.MaxPendingOAuthAuthRequestsPerClient {
		_, _, rec := startAuth(confID, fmt.Sprintf("cap-%d", i))
		if rec.Code != http.StatusAccepted {
			t.Fatalf("pending auth request %d = %d, want 202", i, rec.Code)
		}
	}
	_, _, capRec := startAuth(confID, "cap-overflow")
	if capRec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 when exceeding per-client pending cap, got %d %s", capRec.Code, capRec.Body.String())
	}

	// Create a stale unapproved DCR client, advance clock >1h, and verify PurgeExpired reclaims it!
	staleClient, err := f.repo.CreateInboundMCPOAuthClientAt(ctx, "Abandoned DCR", repository.InboundMCPAuthModeOAuthPublic, []string{googleRedirect}, "", "gemini_spark", f.clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	f.clock.Advance(2 * time.Hour)
	if err := srv.PurgeExpired(ctx); err != nil {
		t.Fatalf("PurgeExpired: %v", err)
	}
	if _, err := f.repo.GetInboundMCPClient(ctx, staleClient.ClientID); !errors.Is(err, repository.ErrInboundMCPClientNotFound) {
		t.Fatalf("expected stale unapproved DCR client to be purged, got err=%v", err)
	}
	// Approved confID must NOT be purged!
	if _, err := f.repo.GetInboundMCPClient(ctx, confID); err != nil {
		t.Fatalf("approved OAuth client was mistakenly purged: %v", err)
	}
}
