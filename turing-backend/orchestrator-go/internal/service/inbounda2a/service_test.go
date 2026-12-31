package inbounda2a

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/skillfiles"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type testAudit struct {
	mu      sync.Mutex
	entries []struct {
		action  string
		actorID string
		target  string
		payload map[string]any
	}
}

func (a *testAudit) Record(_ context.Context, _, _, actorID, action, target string, payload map[string]any) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.entries = append(a.entries, struct {
		action  string
		actorID string
		target  string
		payload map[string]any
	}{action, actorID, target, payload})
	return nil
}

func (a *testAudit) allText() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	var b strings.Builder
	for _, e := range a.entries {
		fmt.Fprintf(&b, "%s %s %s %v\n", e.action, e.actorID, e.target, e.payload)
	}
	return b.String()
}

type testDispatcher struct {
	mu        sync.Mutex
	cancelled []string
}

func (d *testDispatcher) DispatchPending(context.Context) error { return nil }
func (d *testDispatcher) ValidateRouting(context.Context, repository.RoutingRequirements) error {
	return nil
}
func (d *testDispatcher) RoutableDefaultModel(_, configured string) string { return configured }
func (d *testDispatcher) CancelRun(_ context.Context, runID, _ string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.cancelled = append(d.cancelled, runID)
}

type a2aFixture struct {
	database   *db.DB
	repo       *repository.Repository
	vault      *memoryfiles.Vault
	audit      *testAudit
	dispatcher *testDispatcher
	server     *Server
	handler    http.Handler
	now        time.Time
}

func newA2AFixture(t *testing.T, allowedOrigins []string) *a2aFixture {
	t.Helper()
	ctx := context.Background()
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}

	skillsRoot := filepath.Join(t.TempDir(), "skills")
	for _, folder := range []string{"ops/allowed-skill", "ops/private-skill"} {
		dir := filepath.Join(skillsRoot, folder)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		name := filepath.Base(folder)
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: "+name+"\ndescription: Test "+name+"\n---\n\nBody of "+name+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	vaultDir := filepath.Join(t.TempDir(), "memory")
	for _, sub := range []string{"inbox", "beliefs"} {
		if err := os.MkdirAll(filepath.Join(vaultDir, sub), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(vaultDir, "persona.md"), []byte("PRIVATE_REMOTE_OK_PERSONA"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vaultDir, "profile.md"), []byte("---\nsensitivity: agent_shareable\n---\n\nSHAREABLE_A2A_PROFILE"), 0o600); err != nil {
		t.Fatal(err)
	}
	vault, err := memoryfiles.Open(vaultDir)
	if err != nil {
		t.Fatal(err)
	}

	repo := repository.New(database)
	repo.SetSkillStore(skillfiles.New(skillsRoot))
	repo.SetMemoryVault(vault)
	if err := repo.ReconcileSkills(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetSkillEnabled(ctx, "ops/allowed-skill", true); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetSkillEnabled(ctx, "ops/private-skill", true); err != nil {
		t.Fatal(err)
	}

	audit := &testAudit{}
	disp := &testDispatcher{}
	bus := events.NewBus(32)
	f := &a2aFixture{
		database:   database,
		repo:       repo,
		vault:      vault,
		audit:      audit,
		dispatcher: disp,
		now:        time.Date(2026, 12, 31, 14, 0, 0, 0, time.UTC),
	}
	f.server = New(repo, bus, disp, audit, Options{
		PublicURL:      "https://turing-a2a.example.ts.net",
		AllowedOrigins: allowedOrigins,
		Now:            func() time.Time { return f.now },
	})
	f.handler = f.server.Handler()
	return f
}

func (f *a2aFixture) do(method, path, token string, headers map[string]string, body string) *httptest.ResponseRecorder {
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	return rec
}

func TestInboundA2AZeroAnonymousCapabilityAuthOriginAndRateLimits(t *testing.T) {
	f := newA2AFixture(t, []string{"https://peer.example.com"})
	ctx := context.Background()

	// Anonymous access is refused on EVERY endpoint including Agent Card.
	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, "/.well-known/agent-card.json"},
		{http.MethodGet, "/v1/card"},
		{http.MethodPost, "/message:send"},
		{http.MethodGet, "/tasks/a2atask_1"},
		{http.MethodPost, "/tasks/a2atask_1:cancel"},
	} {
		hdrs := map[string]string{"A2A-Version": "1.0"}
		rec := f.do(tc.method, tc.path, "", hdrs, "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("anonymous %s %s = %d, want 401", tc.method, tc.path, rec.Code)
		}
	}

	// Zero-scope peer gets 403 on every endpoint.
	created, err := f.server.CreateInboundA2APeer(ctx, &turingv1.CreateInboundA2APeerRequest{
		Name:                 "Zero Scope Peer",
		MaxRequestsPerMinute: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	tok := created.GetBearerToken()
	if rec := f.do(http.MethodGet, "/.well-known/agent-card.json", tok, map[string]string{"A2A-Version": "1.0"}, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("zero-scope card = %d, want 403", rec.Code)
	}

	// Unlisted Origin is rejected with 403.
	if rec := f.do(http.MethodGet, "/.well-known/agent-card.json", tok, map[string]string{
		"A2A-Version": "1.0",
		"Origin":      "https://evil.example.com",
	}, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("disallowed origin = %d, want 403", rec.Code)
	}

	// Unsupported A2A-Version rejected with 400.
	if rec := f.do(http.MethodGet, "/.well-known/agent-card.json", tok, map[string]string{"A2A-Version": "2.0"}, ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("unsupported version = %d, want 400", rec.Code)
	}

	// Rate limit (2 RPM): 1st already ran (card 403), 2nd runs, 3rd returns 429!
	_ = f.do(http.MethodGet, "/v1/card", tok, map[string]string{"A2A-Version": "1.0"}, "")
	rlRec := f.do(http.MethodGet, "/v1/card", tok, map[string]string{"A2A-Version": "1.0"}, "")
	if rlRec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after exceeding peer RPM, got %d", rlRec.Code)
	}

	// Revocation immediately rejects token; rotate after revoke fails with FailedPrecondition.
	if _, err := f.server.RevokeInboundA2APeer(ctx, &turingv1.RevokeInboundA2APeerRequest{PeerId: created.GetPeer().GetPeerId()}); err != nil {
		t.Fatal(err)
	}
	if rec := f.do(http.MethodGet, "/v1/card", tok, map[string]string{"A2A-Version": "1.0"}, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked peer token = %d, want 401", rec.Code)
	}
	if _, err := f.server.RotateInboundA2APeerToken(ctx, &turingv1.RotateInboundA2APeerTokenRequest{PeerId: created.GetPeer().GetPeerId()}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("rotate revoked peer = %v, want FailedPrecondition", err)
	}
}

func TestInboundA2ACardTaskLifecycleIsolationMemoryAndCancel(t *testing.T) {
	f := newA2AFixture(t, nil)
	ctx := context.Background()

	sess, err := f.repo.CreateSession(ctx, "A2A Workspace")
	if err != nil {
		t.Fatal(err)
	}
	peerAResp, err := f.server.CreateInboundA2APeer(ctx, &turingv1.CreateInboundA2APeerRequest{
		Name: "Trusted Peer A",
		Scopes: []turingv1.InboundA2AScope{
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_CARD_READ,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_SUBMIT,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_READ,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_CANCEL,
		},
		AllowedSessionIds:    []string{sess.SessionID},
		AllowedTools:         []string{"files/files.read"},
		AllowedSkills:        []string{"ops/allowed-skill"},
		MaxRequestsPerMinute: 60,
		MaxResponseBytes:     1024,
	})
	if err != nil {
		t.Fatal(err)
	}
	tokA := peerAResp.GetBearerToken()
	peerA := peerAResp.GetPeer()

	peerBResp, err := f.server.CreateInboundA2APeer(ctx, &turingv1.CreateInboundA2APeerRequest{
		Name: "Other Peer B",
		Scopes: []turingv1.InboundA2AScope{
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_READ,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_CANCEL,
		},
		AllowedSessionIds: []string{sess.SessionID},
	})
	if err != nil {
		t.Fatal(err)
	}
	tokB := peerBResp.GetBearerToken()

	hdrs := map[string]string{"A2A-Version": "1.0"}

	// 1. Agent Card exposes ONLY peer's allowed skill, never ops/private-skill.
	cardRec := f.do(http.MethodGet, "/.well-known/agent-card.json", tokA, hdrs, "")
	if cardRec.Code != http.StatusOK || cardRec.Header().Get("A2A-Version") != "1.0" {
		t.Fatalf("card = %d %s", cardRec.Code, cardRec.Body.String())
	}
	if !strings.Contains(cardRec.Body.String(), "ops/allowed-skill") || strings.Contains(cardRec.Body.String(), "ops/private-skill") {
		t.Fatalf("card leaked unpermitted skill or missed allowed skill: %s", cardRec.Body.String())
	}

	// 2. External URL parts are refused (no SSRF).
	urlPartRec := f.do(http.MethodPost, "/message:send", tokA, hdrs, `{
		"message":{"messageId":"m-url","role":"ROLE_USER","parts":[{"url":"https://169.254.169.254/latest/meta-data/"}]}
	}`)
	if urlPartRec.Code != http.StatusBadRequest {
		t.Fatalf("url part = %d, want 400", urlPartRec.Code)
	}

	// 3. Submit valid task -> verifies enforced tools, enforced skills, skipAutomaticRecall, and MEM-017 a2a isolation!
	submitRec := f.do(http.MethodPost, "/message:send", tokA, hdrs, `{
		"message":{"messageId":"msg-1","role":"ROLE_USER","parts":[{"text":"CONFIDENTIAL_PROMPT_TEXT summarize status"}]},
		"configuration":{"acceptedOutputModes":["text/plain"],"returnImmediately":true}
	}`)
	if submitRec.Code != http.StatusOK {
		t.Fatalf("message:send = %d %s", submitRec.Code, submitRec.Body.String())
	}
	var submitResp struct {
		Task struct {
			ID     string `json:"id"`
			Status struct {
				State string `json:"state"`
			} `json:"status"`
		} `json:"task"`
	}
	if err := json.Unmarshal(submitRec.Body.Bytes(), &submitResp); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(submitResp.Task.ID, taskIDPrefix) || submitResp.Task.Status.State != "TASK_STATE_SUBMITTED" {
		t.Fatalf("unexpected submitted task: %+v", submitResp)
	}

	taskRow, err := f.repo.GetInboundA2ATaskForPeer(ctx, peerA.GetPeerId(), submitResp.Task.ID, f.now)
	if err != nil {
		t.Fatal(err)
	}
	memDest, err := f.repo.RunMemoryDestination(ctx, taskRow.RunID)
	if err != nil || memDest.DestinationKind != backendegress.DestinationA2A || memDest.Destination != peerA.GetPeerId() {
		t.Fatalf("RunMemoryDestination = %+v, %v", memDest, err)
	}
	sel, err := f.repo.RunToolSelection(ctx, taskRow.RunID)
	if err != nil || !sel.Enforced || !sel.Allows("files/files.read") || sel.Allows("system/system.time") {
		t.Fatalf("RunToolSelection = %+v, %v", sel, err)
	}
	var payloadJSON string
	if err := f.database.QueryRowContext(ctx, `SELECT payload_json FROM jobs WHERE run_id = ?`, taskRow.RunID).Scan(&payloadJSON); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(payloadJSON, "PRIVATE_REMOTE_OK_PERSONA") || strings.Contains(payloadJSON, "ops/private-skill") {
		t.Fatalf("job payload leaked non-agent_shareable persona or unpermitted skill: %s", payloadJSON)
	}
	if !strings.Contains(payloadJSON, "SHAREABLE_A2A_PROFILE") || !strings.Contains(payloadJSON, "ops/allowed-skill") {
		t.Fatalf("job payload missing agent_shareable profile or allowed skill: %s", payloadJSON)
	}

	// 4. Cross-peer isolation: Peer B gets 404 on GET and :cancel!
	if rec := f.do(http.MethodGet, "/tasks/"+submitResp.Task.ID, tokB, hdrs, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("cross-peer GET = %d, want 404", rec.Code)
	}
	if rec := f.do(http.MethodPost, "/tasks/"+submitResp.Task.ID+":cancel", tokB, hdrs, "{}"); rec.Code != http.StatusNotFound {
		t.Fatalf("cross-peer cancel = %d, want 404", rec.Code)
	}

	// 5. waiting_approval -> TASK_STATE_INPUT_REQUIRED, completed -> bare Task JSON with bounded artifact & peer token redacted!
	if _, err := f.database.ExecContext(ctx, `UPDATE agent_runs SET status = 'waiting_approval' WHERE id = ?`, taskRow.RunID); err != nil {
		t.Fatal(err)
	}
	waitRec := f.do(http.MethodGet, "/tasks/"+submitResp.Task.ID, tokA, hdrs, "")
	if waitRec.Code != http.StatusOK || !strings.Contains(waitRec.Body.String(), "TASK_STATE_INPUT_REQUIRED") {
		t.Fatalf("waiting_approval GET = %d %s", waitRec.Code, waitRec.Body.String())
	}

	if _, err := f.database.ExecContext(ctx, `UPDATE messages SET content = ? WHERE run_id = ? AND role = 'assistant'`, "Echo "+tokA+" "+strings.Repeat("Q", 3000), taskRow.RunID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.database.ExecContext(ctx, `UPDATE agent_runs SET status = 'completed', outcome_reason = 'none' WHERE id = ?`, taskRow.RunID); err != nil {
		t.Fatal(err)
	}
	doneRec := f.do(http.MethodGet, "/tasks/"+submitResp.Task.ID, tokA, hdrs, "")
	if doneRec.Code != http.StatusOK || !strings.Contains(doneRec.Body.String(), "TASK_STATE_COMPLETED") {
		t.Fatalf("completed GET = %d %s", doneRec.Code, doneRec.Body.String())
	}
	if strings.Contains(doneRec.Body.String(), tokA) {
		t.Fatal("completed artifact leaked peer bearer token")
	}
	// Official A2A v1.0 GetTask returns a bare Task JSON object at top level (not wrapped in {"task": ...}).
	var doneTask struct {
		ID        string `json:"id"`
		Artifacts []struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"artifacts"`
	}
	if err := json.Unmarshal(doneRec.Body.Bytes(), &doneTask); err != nil {
		t.Fatal(err)
	}
	if doneTask.ID != submitResp.Task.ID || len(doneTask.Artifacts) != 1 || len(doneTask.Artifacts[0].Parts[0].Text) > 1024 {
		t.Fatalf("bare Task GET invalid or exceeded 1024 byte budget: %+v", doneTask)
	}

	// 6. Identical messageId retry succeeds with same task.id (no 409 from random framing nonce); differing payload returns 409!
	retryRec := f.do(http.MethodPost, "/message:send", tokA, hdrs, `{
		"message":{"messageId":"msg-1","contextId":"ctx-1","role":"ROLE_USER","parts":[{"text":"CONFIDENTIAL_PROMPT_TEXT summarize status","mediaType":"text/plain"}]},
		"configuration":{"acceptedOutputModes":["text/plain"],"returnImmediately":true,"historyLength":5}
	}`)
	if retryRec.Code != http.StatusOK {
		t.Fatalf("identical messageId retry = %d %s; want 200 replay", retryRec.Code, retryRec.Body.String())
	}
	var retryResp struct {
		Task struct {
			ID string `json:"id"`
		} `json:"task"`
	}
	_ = json.Unmarshal(retryRec.Body.Bytes(), &retryResp)
	if retryResp.Task.ID != submitResp.Task.ID {
		t.Fatalf("replayed task id = %q, want %q", retryResp.Task.ID, submitResp.Task.ID)
	}
	conflictRec := f.do(http.MethodPost, "/message:send", tokA, hdrs, `{
		"message":{"messageId":"msg-1","role":"ROLE_USER","parts":[{"text":"DIFFERENT PAYLOAD"}]}
	}`)
	if conflictRec.Code != http.StatusConflict {
		t.Fatalf("conflicting messageId retry = %d, want 409", conflictRec.Code)
	}

	// 7. 24 KiB message is NOT silently cut by framing!
	tailMarker := "END_OF_24K_MESSAGE_MARKER"
	bigText := strings.Repeat("A", 24*1024) + tailMarker
	bigRec := f.do(http.MethodPost, "/message:send", tokA, hdrs, fmt.Sprintf(`{"message":{"messageId":"msg-24k","role":"ROLE_USER","parts":[{"text":%q}]}}`, bigText))
	if bigRec.Code != http.StatusOK {
		t.Fatalf("24 KiB message = %d %s", bigRec.Code, bigRec.Body.String())
	}
	var bigResp struct {
		Task struct {
			ID string `json:"id"`
		} `json:"task"`
	}
	_ = json.Unmarshal(bigRec.Body.Bytes(), &bigResp)
	bigTaskRow, err := f.repo.GetInboundA2ATaskForPeer(ctx, peerA.GetPeerId(), bigResp.Task.ID, f.now)
	if err != nil {
		t.Fatal(err)
	}
	var bigPayloadJSON string
	if err := f.database.QueryRowContext(ctx, `SELECT payload_json FROM jobs WHERE run_id = ?`, bigTaskRow.RunID).Scan(&bigPayloadJSON); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(bigPayloadJSON, tailMarker) {
		t.Fatal("24 KiB A2A message was silently truncated by framing")
	}

	// 8. Blocking mode (returnImmediately: false) waits for completion and returns TASK_STATE_COMPLETED!
	go func() {
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			var rID string
			if err := f.database.QueryRowContext(ctx, `SELECT run_id FROM inbound_a2a_tasks WHERE message_id = 'msg-blocking'`).Scan(&rID); err == nil && rID != "" {
				_, _ = f.database.ExecContext(ctx, `UPDATE messages SET content = 'Blocking answer' WHERE run_id = ? AND role = 'assistant'`, rID)
				_, _ = f.database.ExecContext(ctx, `UPDATE agent_runs SET status = 'completed', outcome_reason = 'none' WHERE id = ?`, rID)
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	blockRec := f.do(http.MethodPost, "/message:send", tokA, hdrs, `{
		"message":{"messageId":"msg-blocking","role":"ROLE_USER","parts":[{"text":"wait for answer"}]},
		"configuration":{"returnImmediately":false}
	}`)
	if blockRec.Code != http.StatusOK || !strings.Contains(blockRec.Body.String(), "TASK_STATE_COMPLETED") || !strings.Contains(blockRec.Body.String(), "Blocking answer") {
		t.Fatalf("blocking send = %d %s", blockRec.Code, blockRec.Body.String())
	}

	// 9. Oversized body (>128 KiB) -> 413; non-allowlisted session -> 403; ambiguous multi-session -> 403.
	hugeBody := fmt.Sprintf(`{"message":{"messageId":"msg-huge","role":"ROLE_USER","parts":[{"text":%q}]}}`, strings.Repeat("B", 130*1024))
	if rec := f.do(http.MethodPost, "/message:send", tokA, hdrs, hugeBody); rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized body = %d, want 413", rec.Code)
	}
	sess2, err := f.repo.CreateSession(ctx, "Second Session")
	if err != nil {
		t.Fatal(err)
	}
	if rec := f.do(http.MethodPost, "/message:send", tokA, hdrs, fmt.Sprintf(`{"message":{"messageId":"msg-disallowed","role":"ROLE_USER","parts":[{"text":"hi"}]},"metadata":{"session_id":%q}}`, sess2.SessionID)); rec.Code != http.StatusForbidden {
		t.Fatalf("disallowed session = %d, want 403", rec.Code)
	}
	if _, err := f.server.UpdateInboundA2APeerPolicy(ctx, &turingv1.UpdateInboundA2APeerPolicyRequest{
		PeerId: peerA.GetPeerId(),
		Scopes: []turingv1.InboundA2AScope{
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_CARD_READ,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_SUBMIT,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_READ,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_CANCEL,
		},
		AllowedSessionIds:    []string{sess.SessionID, sess2.SessionID},
		AllowedTools:         []string{"files/files.read"},
		AllowedSkills:        []string{"ops/allowed-skill"},
		MaxRequestsPerMinute: 60,
		MaxResponseBytes:     1024,
	}); err != nil {
		t.Fatalf("UpdateInboundA2APeerPolicy: %v", err)
	}
	if rec := f.do(http.MethodPost, "/message:send", tokA, hdrs, `{"message":{"messageId":"msg-ambig","role":"ROLE_USER","parts":[{"text":"hi"}]}}`); rec.Code != http.StatusForbidden {
		t.Fatalf("ambiguous session with 2 allowed sessions = %d, want 403", rec.Code)
	}

	// 10. Cancel a queued task -> bare Task with TASK_STATE_CANCELED, abandoned outcome, dispatcher notified.
	submit2Rec := f.do(http.MethodPost, "/message:send", tokA, hdrs, fmt.Sprintf(`{"message":{"messageId":"msg-2","role":"ROLE_USER","parts":[{"text":"cancel me"}]},"metadata":{"session_id":%q}}`, sess.SessionID))
	var submit2Resp struct {
		Task struct {
			ID string `json:"id"`
		} `json:"task"`
	}
	_ = json.Unmarshal(submit2Rec.Body.Bytes(), &submit2Resp)
	task2Row, err := f.repo.GetInboundA2ATaskForPeer(ctx, peerA.GetPeerId(), submit2Resp.Task.ID, f.now)
	if err != nil {
		t.Fatal(err)
	}
	cancelRec := f.do(http.MethodPost, "/tasks/"+submit2Resp.Task.ID+":cancel", tokA, hdrs, "{}")
	if cancelRec.Code != http.StatusOK || !strings.Contains(cancelRec.Body.String(), "TASK_STATE_CANCELED") {
		t.Fatalf("cancel = %d %s", cancelRec.Code, cancelRec.Body.String())
	}
	var cancelBare struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(cancelRec.Body.Bytes(), &cancelBare)
	if cancelBare.ID != submit2Resp.Task.ID {
		t.Fatalf("CancelTask must return bare Task with top-level id, got %s", cancelRec.Body.String())
	}
	run2, err := f.repo.GetRun(ctx, task2Row.RunID)
	if err != nil || run2.Status != "cancelled" || run2.OutcomeReason != string(runoutcome.ReasonAbandoned) {
		t.Fatalf("cancelled run2 = %+v, err=%v", run2, err)
	}
	if len(f.dispatcher.cancelled) != 1 || f.dispatcher.cancelled[0] != task2Row.RunID {
		t.Fatalf("dispatcher.CancelRun = %v, want [%s]", f.dispatcher.cancelled, task2Row.RunID)
	}

	// 11. Rotate token immediately invalidates old token; new token works.
	rot, err := f.server.RotateInboundA2APeerToken(ctx, &turingv1.RotateInboundA2APeerTokenRequest{PeerId: peerA.GetPeerId()})
	if err != nil || rot.GetBearerToken() == "" || rot.GetBearerToken() == tokA {
		t.Fatalf("RotateInboundA2APeerToken = %+v, %v", rot, err)
	}
	if rec := f.do(http.MethodGet, "/v1/card", tokA, hdrs, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("old token after rotation = %d, want 401", rec.Code)
	}
	if rec := f.do(http.MethodGet, "/v1/card", rot.GetBearerToken(), hdrs, ""); rec.Code != http.StatusOK {
		t.Fatalf("new token after rotation = %d, want 200", rec.Code)
	}

	// 12. Revoking a peer mid-request (while body is being read) returns 401 and enqueues nothing!
	midRevokeBody := &revokeOnReadBody{
		data: fmt.Sprintf(`{"message":{"messageId":"msg-mid","role":"ROLE_USER","parts":[{"text":"should not enqueue"}]},"metadata":{"session_id":%q}}`, sess.SessionID),
		onRead: func() {
			_, _ = f.server.RevokeInboundA2APeer(ctx, &turingv1.RevokeInboundA2APeerRequest{PeerId: peerA.GetPeerId()})
		},
	}
	midReq := httptest.NewRequest(http.MethodPost, "/message:send", midRevokeBody)
	midReq.Header.Set("Authorization", "Bearer "+rot.GetBearerToken())
	midReq.Header.Set("Content-Type", "application/json")
	midReq.Header.Set("A2A-Version", "1.0")
	midRec := httptest.NewRecorder()
	f.handler.ServeHTTP(midRec, midReq)
	if midRec.Code != http.StatusUnauthorized {
		t.Fatalf("mid-request peer revocation = %d, want 401", midRec.Code)
	}

	// 13. Audit log never contains prompt text or bearer tokens.
	auditDump := f.audit.allText()
	for _, secret := range []string{"CONFIDENTIAL_PROMPT_TEXT", tokA, tokB, rot.GetBearerToken()} {
		if strings.Contains(auditDump, secret) {
			t.Fatalf("audit leaked sensitive data %q", secret)
		}
	}
}

type revokeOnReadBody struct {
	data   string
	offset int
	fired  bool
	onRead func()
}

func (b *revokeOnReadBody) Read(p []byte) (int, error) {
	if !b.fired {
		b.fired = true
		if b.onRead != nil {
			b.onRead()
		}
	}
	if b.offset >= len(b.data) {
		return 0, io.EOF
	}
	n := copy(p, b.data[b.offset:])
	b.offset += n
	return n, nil
}
