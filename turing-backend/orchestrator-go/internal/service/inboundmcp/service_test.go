package inboundmcp

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
	auditsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	memorysvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/memory"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type recordedAuditEntry struct {
	correlationID string
	actorType     string
	actorID       string
	action        string
	target        string
	payload       map[string]any
}

type testAuditRecorder struct {
	mu         sync.Mutex
	entries    []recordedAuditEntry
	failAction string
}

func (a *testAuditRecorder) Record(ctx context.Context, correlationID, actorType, actorID, action, target string, payload map[string]any) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.failAction != "" && action == a.failAction {
		return errors.New("injected audit failure")
	}
	copied := make(map[string]any, len(payload))
	for k, v := range payload {
		copied[k] = v
	}
	if ctx != nil && ctx.Err() != nil {
		copied["_ctxErr"] = ctx.Err().Error()
	}
	a.entries = append(a.entries, recordedAuditEntry{
		correlationID: correlationID,
		actorType:     actorType,
		actorID:       actorID,
		action:        action,
		target:        target,
		payload:       copied,
	})
	return nil
}

func (a *testAuditRecorder) RecordForExistingRun(ctx context.Context, runID, actorType, actorID, action, target string, payload map[string]any) (bool, error) {
	return true, a.Record(ctx, runID, actorType, actorID, action, target, payload)
}

func (a *testAuditRecorder) snapshot() []recordedAuditEntry {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]recordedAuditEntry, len(a.entries))
	copy(out, a.entries)
	return out
}

func (a *testAuditRecorder) hasAction(action string) bool {
	for _, entry := range a.snapshot() {
		if entry.action == action {
			return true
		}
	}
	return false
}

func (a *testAuditRecorder) allText() string {
	var b strings.Builder
	for _, entry := range a.snapshot() {
		fmt.Fprintf(&b, "%s %s %s %s %v\n", entry.actorType, entry.actorID, entry.action, entry.target, entry.payload)
	}
	return b.String()
}

type testDispatcher struct {
	mu               sync.Mutex
	dispatchCalls    int
	validatedRoutes  []repository.RoutingRequirements
	validateErr      error
	routableOverride string
}

func (d *testDispatcher) DispatchPending(context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.dispatchCalls++
	return nil
}

func (d *testDispatcher) ValidateRouting(_ context.Context, req repository.RoutingRequirements) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.validatedRoutes = append(d.validatedRoutes, req)
	return d.validateErr
}

func (d *testDispatcher) RoutableDefaultModel(_, configured string) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.routableOverride != "" {
		return d.routableOverride
	}
	return configured
}

func (d *testDispatcher) calls() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.dispatchCalls
}

type testClock struct {
	mu  sync.Mutex
	now time.Time
}

func newTestClock(t time.Time) *testClock {
	return &testClock{now: t.UTC()}
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *testClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type testFixture struct {
	database   *db.DB
	repo       *repository.Repository
	vault      *memoryfiles.Vault
	bus        *events.Bus
	dispatcher *testDispatcher
	sealer     *secretbox.Sealer
	audit      *testAuditRecorder
	clock      *testClock
	server     *Server
	handler    http.Handler
}

func newTestFixture(t *testing.T, optsModifier func(*Options)) *testFixture {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "turing.db")
	database, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(context.Background(), database); err != nil {
		t.Fatalf("ApplyMigrations: %v", err)
	}

	vaultRoot := t.TempDir()
	for _, dir := range []string{memoryfiles.InboxDirName, memoryfiles.BeliefsDirName} {
		if err := os.MkdirAll(filepath.Join(vaultRoot, dir), 0o700); err != nil {
			t.Fatalf("mkdir vault %s: %v", dir, err)
		}
	}
	vault, err := memoryfiles.Open(vaultRoot)
	if err != nil {
		t.Fatalf("memoryfiles.Open: %v", err)
	}

	repo := repository.New(database)
	repo.SetMemoryVault(vault)
	bus := events.NewBus(64)
	dispatcher := &testDispatcher{}
	key := bytes.Repeat([]byte{0x42}, secretbox.KeySize)
	sealer, err := secretbox.New(key)
	if err != nil {
		t.Fatalf("secretbox.New: %v", err)
	}
	audit := &testAuditRecorder{}
	clock := newTestClock(time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC))

	opts := Options{
		LocalModel:           "qwen2.5:7b",
		Now:                  clock.Now,
		RetryBackoffs:        []time.Duration{5 * time.Millisecond, 10 * time.Millisecond},
		VerificationCacheTTL: 10 * time.Minute,
	}
	if optsModifier != nil {
		optsModifier(&opts)
	}

	server := New(repo, vault, bus, dispatcher, sealer, audit, opts)
	return &testFixture{
		database:   database,
		repo:       repo,
		vault:      vault,
		bus:        bus,
		dispatcher: dispatcher,
		sealer:     sealer,
		audit:      audit,
		clock:      clock,
		server:     server,
		handler:    server.Handler(),
	}
}

func (f *testFixture) createClient(t *testing.T, name string, scopes []turingv1.InboundMcpScope, sessions []string) (*turingv1.InboundMcpClient, string) {
	t.Helper()
	resp, err := f.server.CreateInboundMcpClient(context.Background(), &turingv1.CreateInboundMcpClientRequest{
		Name:              name,
		Scopes:            scopes,
		AllowedSessionIds: sessions,
	})
	if err != nil {
		t.Fatalf("CreateInboundMcpClient(%s): %v", name, err)
	}
	return resp.GetClient(), resp.GetBearerToken()
}

func (f *testFixture) postMCP(t *testing.T, path, token string, headers map[string]string, body string) *httptest.ResponseRecorder {
	t.Helper()
	if path == "" {
		path = "/mcp"
	}
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if _, hasCT := headers["Content-Type"]; !hasCT {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		if v == "" {
			req.Header.Del(k)
			continue
		}
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	return rec
}

func decodeRPCMap(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode JSON-RPC response (status=%d, body=%q): %v", rec.Code, rec.Body.String(), err)
	}
	return out
}

func mustRPCResult(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("HTTP status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	envelope := decodeRPCMap(t, rec)
	if envelope["error"] != nil {
		t.Fatalf("unexpected JSON-RPC error: %v", envelope["error"])
	}
	res, ok := envelope["result"].(map[string]any)
	if !ok {
		t.Fatalf("result is not an object: %#v", envelope["result"])
	}
	return res
}

func mustRPCError(t *testing.T, rec *httptest.ResponseRecorder, wantCode int) map[string]any {
	t.Helper()
	envelope := decodeRPCMap(t, rec)
	errObj, ok := envelope["error"].(map[string]any)
	if !ok {
		t.Fatalf("expected JSON-RPC error %d, got response: %s", wantCode, rec.Body.String())
	}
	gotCode := int(errObj["code"].(float64))
	if gotCode != wantCode {
		t.Fatalf("JSON-RPC error code = %d, want %d; error=%v", gotCode, wantCode, errObj)
	}
	return errObj
}

func TestInboundMCPClientLifecycleGRPC(t *testing.T) {
	f := newTestFixture(t, nil)
	ctx := context.Background()

	// Empty scopes yields zero access by default.
	created, err := f.server.CreateInboundMcpClient(ctx, &turingv1.CreateInboundMcpClientRequest{
		Name: "Claude Desktop",
	})
	if err != nil {
		t.Fatalf("CreateInboundMcpClient: %v", err)
	}
	token1 := created.GetBearerToken()
	if !strings.HasPrefix(token1, "tmcp_") || len(token1) < 40 {
		t.Fatalf("bearer token format unexpected: len=%d", len(token1))
	}
	client := created.GetClient()
	if len(client.GetScopes()) != 0 {
		t.Fatalf("default scopes = %v, want empty", client.GetScopes())
	}
	if !strings.HasPrefix(client.GetTokenHint(), "••••••••") || !strings.HasSuffix(client.GetTokenHint(), token1[len(token1)-4:]) {
		t.Fatalf("token_hint = %q, want •••••••• + last 4", client.GetTokenHint())
	}
	if strings.Contains(f.audit.allText(), token1) {
		t.Fatal("raw bearer token leaked into audit log on creation")
	}

	// Unspecified / unknown scope rejected.
	if _, err := f.server.CreateInboundMcpClient(ctx, &turingv1.CreateInboundMcpClientRequest{
		Name:   "Bad Scope",
		Scopes: []turingv1.InboundMcpScope{turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_UNSPECIFIED},
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("unspecified scope err = %v, want InvalidArgument", err)
	}
	if _, err := f.server.CreateInboundMcpClient(ctx, &turingv1.CreateInboundMcpClientRequest{
		Name:   "Unknown Scope",
		Scopes: []turingv1.InboundMcpScope{turingv1.InboundMcpScope(999)},
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("unknown scope err = %v, want InvalidArgument", err)
	}

	// Duplicate name rejected.
	if _, err := f.server.CreateInboundMcpClient(ctx, &turingv1.CreateInboundMcpClientRequest{
		Name: "Claude Desktop",
	}); status.Code(err) != codes.AlreadyExists {
		t.Fatalf("duplicate name err = %v, want AlreadyExists", err)
	}

	// Update scopes and allowed sessions.
	updated, err := f.server.UpdateInboundMcpClientScopes(ctx, &turingv1.UpdateInboundMcpClientScopesRequest{
		ClientId: client.GetClientId(),
		Scopes: []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
		},
		AllowedSessionIds: []string{"sess_1"},
	})
	if err != nil {
		t.Fatalf("UpdateInboundMcpClientScopes: %v", err)
	}
	if len(updated.GetScopes()) != 2 || !slices.Equal(updated.GetAllowedSessionIds(), []string{"sess_1"}) {
		t.Fatalf("updated client = %+v", updated)
	}

	// Seed a subscription with query params so ListInboundMcpEventSubscriptions redaction is exercised.
	sealed, err := f.sealer.Seal([]byte("whsec_MDEyMzQ1Njc4OTAxMjM0NTY3ODkwMTIzNDU2Nzg5MDE="), []byte("sub_test_query"))
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}
	if _, err := f.repo.UpsertInboundMCPEventSubscription(ctx, repository.UpsertInboundMCPEventSubscription{
		SubscriptionID:   "sub_test_query",
		ClientID:         client.GetClientId(),
		EventName:        repository.MCPEventAttentionChanged,
		ArgumentsJSON:    "{}",
		CallbackURL:      "https://hooks.example.com/events?api_key=supersecret",
		SecretCiphertext: sealed,
		VerifiedAt:       repository.FormatTimestamp(f.clock.Now()),
	}); err != nil {
		t.Fatalf("UpsertInboundMCPEventSubscription: %v", err)
	}

	subsResp, err := f.server.ListInboundMcpEventSubscriptions(ctx, &turingv1.ListInboundMcpEventSubscriptionsRequest{
		ClientId: client.GetClientId(),
	})
	if err != nil || len(subsResp.GetSubscriptions()) != 1 {
		t.Fatalf("ListInboundMcpEventSubscriptions = %+v, %v", subsResp, err)
	}
	gotURL := subsResp.GetSubscriptions()[0].GetCallbackUrl()
	if gotURL != "https://hooks.example.com/events" || strings.Contains(gotURL, "supersecret") {
		t.Fatalf("callback_url was not redacted: %q", gotURL)
	}

	// Rotate token: old token stops working immediately, new token works.
	rotated, err := f.server.RotateInboundMcpClientToken(ctx, &turingv1.RotateInboundMcpClientTokenRequest{
		ClientId: client.GetClientId(),
	})
	if err != nil {
		t.Fatalf("RotateInboundMcpClientToken: %v", err)
	}
	token2 := rotated.GetBearerToken()
	if token2 == token1 {
		t.Fatal("rotated token matched previous token")
	}
	oldRec := f.postMCP(t, "/mcp", token1, nil, `{"jsonrpc":"2.0","id":1,"method":"ping"}`)
	if oldRec.Code != http.StatusUnauthorized {
		t.Fatalf("old token status = %d, want 401", oldRec.Code)
	}
	newRec := f.postMCP(t, "/mcp", token2, nil, `{"jsonrpc":"2.0","id":1,"method":"ping"}`)
	if newRec.Code != http.StatusOK {
		t.Fatalf("new token status = %d, want 200; body=%s", newRec.Code, newRec.Body.String())
	}

	// List & Get reflect active client and subscription count.
	listResp, err := f.server.ListInboundMcpClients(ctx, &turingv1.ListInboundMcpClientsRequest{})
	if err != nil || len(listResp.GetClients()) != 1 || listResp.GetClients()[0].GetActiveSubscriptionCount() != 1 {
		t.Fatalf("ListInboundMcpClients = %+v, %v", listResp, err)
	}
	gotClient, err := f.server.GetInboundMcpClient(ctx, &turingv1.GetInboundMcpClientRequest{ClientId: client.GetClientId()})
	if err != nil || gotClient.GetLastUsedAt() == nil {
		t.Fatalf("GetInboundMcpClient = %+v, %v (expected last_used_at)", gotClient, err)
	}

	// Revoke client: token stops working and subscription is revoked immediately.
	revokedClient, err := f.server.RevokeInboundMcpClient(ctx, &turingv1.RevokeInboundMcpClientRequest{
		ClientId: client.GetClientId(),
	})
	if err != nil || revokedClient.GetStatus() != turingv1.InboundMcpClientStatus_INBOUND_MCP_CLIENT_STATUS_REVOKED {
		t.Fatalf("RevokeInboundMcpClient = %+v, %v", revokedClient, err)
	}
	if revokedClient.GetActiveSubscriptionCount() != 0 {
		t.Fatalf("active subscription count after revoke = %d, want 0", revokedClient.GetActiveSubscriptionCount())
	}
	revRec := f.postMCP(t, "/mcp", token2, nil, `{"jsonrpc":"2.0","id":2,"method":"ping"}`)
	if revRec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked token status = %d, want 401", revRec.Code)
	}

	// Revoke subscription explicitly via gRPC.
	if _, err := f.server.RevokeInboundMcpEventSubscription(ctx, &turingv1.RevokeInboundMcpEventSubscriptionRequest{
		SubscriptionId: "sub_test_query",
	}); err != nil {
		t.Fatalf("RevokeInboundMcpEventSubscription: %v", err)
	}

	// Delete client cascades subscriptions.
	if _, err := f.server.DeleteInboundMcpClient(ctx, &turingv1.DeleteInboundMcpClientRequest{
		ClientId: client.GetClientId(),
	}); err != nil {
		t.Fatalf("DeleteInboundMcpClient: %v", err)
	}
	if _, err := f.server.GetInboundMcpClient(ctx, &turingv1.GetInboundMcpClientRequest{
		ClientId: client.GetClientId(),
	}); status.Code(err) != codes.NotFound {
		t.Fatalf("GetInboundMcpClient after delete = %v, want NotFound", err)
	}

	auditText := f.audit.allText()
	if strings.Contains(auditText, token1) || strings.Contains(auditText, token2) {
		t.Fatal("raw bearer token leaked into audit trail")
	}
	for _, wantAction := range []string{
		"inbound_mcp.client.created",
		"inbound_mcp.client.scopes_updated",
		"inbound_mcp.client.token_rotated",
		"inbound_mcp.client.revoked",
		"inbound_mcp.subscription.revoked",
		"inbound_mcp.client.deleted",
		"inbound_mcp.auth.failed",
	} {
		if !f.audit.hasAction(wantAction) {
			t.Errorf("missing expected audit action %q", wantAction)
		}
	}
}

func TestStreamableHTTPTransportAndOriginGuard(t *testing.T) {
	f := newTestFixture(t, func(opts *Options) {
		// Even if "*" is mistakenly configured, it must never be accepted.
		opts.AllowedOrigins = []string{"https://trusted.local", "*"}
	})
	_, token := f.createClient(t, "HTTP Client", nil, nil)

	// GET and DELETE return 405 with Allow: POST.
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		req := httptest.NewRequest(method, "/mcp", nil)
		rec := httptest.NewRecorder()
		f.handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != http.MethodPost {
			t.Fatalf("%s /mcp -> status=%d Allow=%q, want 405 POST", method, rec.Code, rec.Header().Get("Allow"))
		}
	}

	// Unknown path -> 404.
	notFoundRec := f.postMCP(t, "/unknown", token, nil, `{"jsonrpc":"2.0","id":1,"method":"ping"}`)
	if notFoundRec.Code != http.StatusNotFound {
		t.Fatalf("/unknown status = %d, want 404", notFoundRec.Code)
	}

	// Direct root "/" mount works.
	rootRec := f.postMCP(t, "/", token, nil, `{"jsonrpc":"2.0","id":1,"method":"ping"}`)
	if rootRec.Code != http.StatusOK {
		t.Fatalf("/ status = %d, want 200", rootRec.Code)
	}

	// Origin allowlist checks.
	okOriginRec := f.postMCP(t, "/mcp", token, map[string]string{"Origin": " https://trusted.local "}, `{"jsonrpc":"2.0","id":1,"method":"ping"}`)
	if okOriginRec.Code != http.StatusOK {
		t.Fatalf("allowlisted Origin status = %d, want 200", okOriginRec.Code)
	}
	badOriginRec := f.postMCP(t, "/mcp", token, map[string]string{"Origin": "https://evil.example"}, `{"jsonrpc":"2.0","id":1,"method":"ping"}`)
	if badOriginRec.Code != http.StatusForbidden {
		t.Fatalf("non-allowlisted Origin status = %d, want 403", badOriginRec.Code)
	}
	starOriginRec := f.postMCP(t, "/mcp", token, map[string]string{"Origin": "*"}, `{"jsonrpc":"2.0","id":1,"method":"ping"}`)
	if starOriginRec.Code != http.StatusForbidden {
		t.Fatalf("wildcard Origin status = %d, want 403", starOriginRec.Code)
	}
	if !f.audit.hasAction("inbound_mcp.origin.rejected") {
		t.Fatal("expected inbound_mcp.origin.rejected audit record")
	}

	// Default fixture (no AllowedOrigins) refuses any Origin.
	fDefault := newTestFixture(t, nil)
	_, defaultToken := fDefault.createClient(t, "Default Origin Client", nil, nil)
	if rec := fDefault.postMCP(t, "/mcp", defaultToken, map[string]string{"Origin": "https://trusted.local"}, `{"jsonrpc":"2.0","id":1,"method":"ping"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("default config Origin status = %d, want 403", rec.Code)
	}

	// Media type & Accept checks.
	if rec := f.postMCP(t, "/mcp", token, map[string]string{"Content-Type": "text/plain"}, `{}`); rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("bad Content-Type status = %d, want 415", rec.Code)
	}
	if rec := f.postMCP(t, "/mcp", token, map[string]string{"Accept": "text/event-stream"}, `{"jsonrpc":"2.0","id":1,"method":"ping"}`); rec.Code != http.StatusNotAcceptable {
		t.Fatalf("Accept without JSON status = %d, want 406", rec.Code)
	}
	if rec := f.postMCP(t, "/mcp", token, map[string]string{"Accept": "application/json, text/event-stream"}, `{"jsonrpc":"2.0","id":1,"method":"ping"}`); rec.Code != http.StatusOK {
		t.Fatalf("Accept application/json, text/event-stream status = %d, want 200", rec.Code)
	}

	// Body > 256 KiB -> 413.
	oversized := `{"jsonrpc":"2.0","id":1,"method":"ping","params":{"pad":"` + strings.Repeat("a", maxRequestBodyBytes) + `"}}`
	if rec := f.postMCP(t, "/mcp", token, nil, oversized); rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized body status = %d, want 413", rec.Code)
	}

	// Missing & invalid bearer token -> 401 with WWW-Authenticate and no token leak in audit.
	badToken := "tmcp_secret_never_log_this_token_value"
	for _, tok := range []string{"", badToken} {
		rec := f.postMCP(t, "/mcp", tok, nil, `{"jsonrpc":"2.0","id":1,"method":"ping"}`)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("auth failure status = %d, want 401", rec.Code)
		}
		if rec.Header().Get("WWW-Authenticate") != `Bearer realm="turing-mcp"` {
			t.Fatalf("WWW-Authenticate = %q", rec.Header().Get("WWW-Authenticate"))
		}
	}
	if strings.Contains(f.audit.allText(), badToken) {
		t.Fatal("presented invalid bearer token leaked into audit log")
	}
}

func TestDualEraMCPProtocol(t *testing.T) {
	f := newTestFixture(t, nil)
	_, noEventsToken := f.createClient(t, "No Events", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
	}, nil)
	_, withEventsToken := f.createClient(t, "With Events", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
	}, nil)

	// Modern 2026-07-28 server/discover requires Mcp-Method and returns cache hints + _meta serverInfo.
	missingMethodDisc := f.postMCP(t, "/mcp", withEventsToken, nil, `{"jsonrpc":"2.0","id":"d0","method":"server/discover"}`)
	if missingMethodDisc.Code != http.StatusBadRequest {
		t.Fatalf("modern server/discover without Mcp-Method status = %d, want 400", missingMethodDisc.Code)
	}
	mustRPCError(t, missingMethodDisc, -32020)

	discRec := f.postMCP(t, "/mcp", withEventsToken, map[string]string{
		"Mcp-Method": "server/discover",
	}, `{"jsonrpc":"2.0","id":"d1","method":"server/discover"}`)
	if discRec.Header().Get("Mcp-Protocol-Version") != ProtocolVersionModern {
		t.Fatalf("discover header = %q, want %s", discRec.Header().Get("Mcp-Protocol-Version"), ProtocolVersionModern)
	}
	discRes := mustRPCResult(t, discRec)
	if discRes["resultType"] != "complete" || discRes["cacheScope"] != "private" || discRes["ttlMs"] != float64(0) {
		t.Fatalf("discover modern fields unexpected: %#v", discRes)
	}
	metaObj, _ := discRes["_meta"].(map[string]any)
	metaServerInfo, _ := metaObj[metaServerInfoKey].(map[string]any)
	if metaServerInfo["name"] != serverInfoName || metaServerInfo["version"] != serverInfoVersion {
		t.Fatalf("discover _meta serverInfo = %#v", metaObj)
	}
	caps := discRes["capabilities"].(map[string]any)
	if _, hasTools := caps["tools"]; !hasTools {
		t.Fatalf("capabilities missing tools: %v", caps)
	}
	if _, hasEvents := caps["events"]; !hasEvents {
		t.Fatalf("capabilities missing events for subscribed client: %v", caps)
	}

	// Client without events:subscribe does not advertise events capability.
	discNoEv := mustRPCResult(t, f.postMCP(t, "/mcp", noEventsToken, map[string]string{
		"Mcp-Method": "server/discover",
	}, `{"jsonrpc":"2.0","id":2,"method":"server/discover"}`))
	if _, hasEvents := discNoEv["capabilities"].(map[string]any)["events"]; hasEvents {
		t.Fatalf("capabilities unexpectedly advertised events without scope: %v", discNoEv["capabilities"])
	}

	// Modern era via _meta["io.modelcontextprotocol/protocolVersion"] without header.
	metaRec := f.postMCP(t, "/mcp", noEventsToken, map[string]string{
		"Mcp-Method": "tools/list",
	}, `{
		"jsonrpc":"2.0","id":3,"method":"tools/list",
		"params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}
	}`)
	if metaRec.Header().Get("Mcp-Protocol-Version") != ProtocolVersionModern {
		t.Fatalf("_meta modern header = %q, want %s", metaRec.Header().Get("Mcp-Protocol-Version"), ProtocolVersionModern)
	}
	metaRes := mustRPCResult(t, metaRec)
	if metaRes["resultType"] != "complete" {
		t.Fatalf("modern tools/list missing resultType=complete: %v", metaRes)
	}

	// Header vs _meta protocolVersion disagreement -> HTTP 400 + -32020.
	disagreeRec := f.postMCP(t, "/mcp", noEventsToken, map[string]string{
		"Mcp-Protocol-Version": ProtocolVersionModern,
		"Mcp-Method":           "ping",
	}, `{
		"jsonrpc":"2.0","id":4,"method":"ping",
		"params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2025-11-25"}}
	}`)
	if disagreeRec.Code != http.StatusBadRequest {
		t.Fatalf("protocol disagreement HTTP status = %d, want 400", disagreeRec.Code)
	}
	mustRPCError(t, disagreeRec, -32020)

	// Unsupported protocol version -> HTTP 400 + -32022 with data.supported + data.requested.
	unsupRec := f.postMCP(t, "/mcp", noEventsToken, map[string]string{
		"Mcp-Protocol-Version": "2024-11-05",
	}, `{"jsonrpc":"2.0","id":5,"method":"ping"}`)
	if unsupRec.Code != http.StatusBadRequest {
		t.Fatalf("unsupported version HTTP status = %d, want 400", unsupRec.Code)
	}
	unsupErr := mustRPCError(t, unsupRec, -32022)
	dataMap, _ := unsupErr["data"].(map[string]any)
	versions, _ := dataMap["supported"].([]any)
	if len(versions) != 2 || versions[0] != ProtocolVersionModern || versions[1] != ProtocolVersionLegacy || dataMap["requested"] != "2024-11-05" {
		t.Fatalf("unsupported version data = %#v", unsupErr["data"])
	}

	// Modern Mcp-Method missing, repeated, or mismatched -> HTTP 400 + -32020.
	methodMissing := f.postMCP(t, "/mcp", noEventsToken, map[string]string{
		"Mcp-Protocol-Version": ProtocolVersionModern,
	}, `{"jsonrpc":"2.0","id":60,"method":"ping"}`)
	if methodMissing.Code != http.StatusBadRequest {
		t.Fatalf("missing Mcp-Method status = %d, want 400", methodMissing.Code)
	}
	mustRPCError(t, methodMissing, -32020)

	methodMismatch := f.postMCP(t, "/mcp", noEventsToken, map[string]string{
		"Mcp-Protocol-Version": ProtocolVersionModern,
		"Mcp-Method":           "tools/list",
	}, `{"jsonrpc":"2.0","id":6,"method":"ping"}`)
	if methodMismatch.Code != http.StatusBadRequest {
		t.Fatalf("mismatched Mcp-Method status = %d, want 400", methodMismatch.Code)
	}
	mustRPCError(t, methodMismatch, -32020)

	repeatedMethodReq := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":61,"method":"ping"}`))
	repeatedMethodReq.Header.Set("Authorization", "Bearer "+noEventsToken)
	repeatedMethodReq.Header.Set("Content-Type", "application/json")
	repeatedMethodReq.Header.Set("Mcp-Protocol-Version", ProtocolVersionModern)
	repeatedMethodReq.Header.Add("Mcp-Method", "ping")
	repeatedMethodReq.Header.Add("Mcp-Method", "ping")
	repeatedMethodRec := httptest.NewRecorder()
	f.handler.ServeHTTP(repeatedMethodRec, repeatedMethodReq)
	if repeatedMethodRec.Code != http.StatusBadRequest {
		t.Fatalf("repeated Mcp-Method status = %d, want 400", repeatedMethodRec.Code)
	}
	mustRPCError(t, repeatedMethodRec, -32020)

	// Modern tools/call Mcp-Name: missing, repeated, mismatched, invalid base64 -> HTTP 400 + -32020; plain ASCII & =?base64?<b64>?= succeed.
	nameMissing := f.postMCP(t, "/mcp", noEventsToken, map[string]string{
		"Mcp-Protocol-Version": ProtocolVersionModern,
		"Mcp-Method":           "tools/call",
	}, `{"jsonrpc":"2.0","id":70,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"go"}}}`)
	if nameMissing.Code != http.StatusBadRequest {
		t.Fatalf("missing Mcp-Name status = %d, want 400", nameMissing.Code)
	}
	mustRPCError(t, nameMissing, -32020)

	nameMismatch := f.postMCP(t, "/mcp", noEventsToken, map[string]string{
		"Mcp-Protocol-Version": ProtocolVersionModern,
		"Mcp-Method":           "tools/call",
		"Mcp-Name":             "turing.memory.read",
	}, `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"go"}}}`)
	if nameMismatch.Code != http.StatusBadRequest {
		t.Fatalf("mismatched Mcp-Name status = %d, want 400", nameMismatch.Code)
	}
	mustRPCError(t, nameMismatch, -32020)

	invalidB64 := f.postMCP(t, "/mcp", noEventsToken, map[string]string{
		"Mcp-Protocol-Version": ProtocolVersionModern,
		"Mcp-Method":           "tools/call",
		"Mcp-Name":             "=?base64?!!!not-base64!!!?=",
	}, `{"jsonrpc":"2.0","id":71,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"go"}}}`)
	if invalidB64.Code != http.StatusBadRequest {
		t.Fatalf("invalid base64 Mcp-Name status = %d, want 400", invalidB64.Code)
	}
	mustRPCError(t, invalidB64, -32020)

	repeatedNameReq := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":72,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"go"}}}`))
	repeatedNameReq.Header.Set("Authorization", "Bearer "+noEventsToken)
	repeatedNameReq.Header.Set("Content-Type", "application/json")
	repeatedNameReq.Header.Set("Mcp-Protocol-Version", ProtocolVersionModern)
	repeatedNameReq.Header.Set("Mcp-Method", "tools/call")
	repeatedNameReq.Header.Add("Mcp-Name", "turing.memory.search")
	repeatedNameReq.Header.Add("Mcp-Name", "turing.memory.search")
	repeatedNameRec := httptest.NewRecorder()
	f.handler.ServeHTTP(repeatedNameRec, repeatedNameReq)
	if repeatedNameRec.Code != http.StatusBadRequest {
		t.Fatalf("repeated Mcp-Name status = %d, want 400", repeatedNameRec.Code)
	}
	mustRPCError(t, repeatedNameRec, -32020)

	b64ToolName := "=?base64?" + base64.StdEncoding.EncodeToString([]byte("turing.memory.search")) + "?="
	nameEncodedMatch := f.postMCP(t, "/mcp", noEventsToken, map[string]string{
		"Mcp-Protocol-Version": ProtocolVersionModern,
		"Mcp-Method":           "tools/call",
		"Mcp-Name":             b64ToolName,
	}, `{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"go"}}}`)
	encodedRes := mustRPCResult(t, nameEncodedMatch)
	if encodedRes["resultType"] != "complete" {
		t.Fatalf("base64 Mcp-Name resultType = %v, want complete", encodedRes["resultType"])
	}

	// Modern HTTP status mapping: 400 for -32700/-32600/-32602, 404 for -32601, 200 for CallToolResult{isError:true}.
	if rec := f.postMCP(t, "/mcp", noEventsToken, map[string]string{"Mcp-Protocol-Version": ProtocolVersionModern}, `{bad`); rec.Code != http.StatusBadRequest {
		t.Fatalf("modern -32700 HTTP status = %d, want 400", rec.Code)
	} else {
		mustRPCError(t, rec, -32700)
	}
	if rec := f.postMCP(t, "/mcp", noEventsToken, map[string]string{"Mcp-Protocol-Version": ProtocolVersionModern, "Mcp-Method": "tools/call", "Mcp-Name": "turing.memory.search"}, `{"jsonrpc":"2.0","id":81,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":""}}}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("modern -32602 HTTP status = %d, want 400", rec.Code)
	} else {
		mustRPCError(t, rec, -32602)
	}
	if rec := f.postMCP(t, "/mcp", noEventsToken, map[string]string{"Mcp-Protocol-Version": ProtocolVersionModern, "Mcp-Method": "unknown/op"}, `{"jsonrpc":"2.0","id":82,"method":"unknown/op"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("modern -32601 HTTP status = %d, want 404", rec.Code)
	} else {
		mustRPCError(t, rec, -32601)
	}
	modernToolErrRec := f.postMCP(t, "/mcp", noEventsToken, map[string]string{
		"Mcp-Protocol-Version": ProtocolVersionModern,
		"Mcp-Method":           "tools/call",
		"Mcp-Name":             "turing.memory.read",
	}, `{"jsonrpc":"2.0","id":83,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":"mem_missing"}}}`)
	if modernToolErrRec.Code != http.StatusOK {
		t.Fatalf("modern CallToolResult{isError:true} HTTP status = %d, want 200", modernToolErrRec.Code)
	}
	if res := mustRPCResult(t, modernToolErrRec); res["isError"] != true || res["resultType"] != "complete" {
		t.Fatalf("modern tool error result = %#v", res)
	}

	// Legacy 2025-11-25 initialize + notifications/initialized + ping + tools/list + HTTP 200 errors.
	initRec := f.postMCP(t, "/mcp", noEventsToken, nil, `{
		"jsonrpc":"2.0","id":9,"method":"initialize",
		"params":{"protocolVersion":"2025-11-25"}
	}`)
	if initRec.Header().Get("Mcp-Protocol-Version") != ProtocolVersionLegacy {
		t.Fatalf("legacy initialize header = %q, want %s", initRec.Header().Get("Mcp-Protocol-Version"), ProtocolVersionLegacy)
	}
	initRes := mustRPCResult(t, initRec)
	if initRes["protocolVersion"] != ProtocolVersionLegacy {
		t.Fatalf("initialize protocolVersion = %v", initRes["protocolVersion"])
	}
	if _, hasRT := initRes["resultType"]; hasRT {
		t.Fatalf("legacy initialize should not include resultType: %v", initRes)
	}

	// initialize requesting 2026-07-28 negotiates 2026-07-28.
	initModernRes := mustRPCResult(t, f.postMCP(t, "/mcp", noEventsToken, nil, `{
		"jsonrpc":"2.0","id":10,"method":"initialize",
		"params":{"protocolVersion":"2026-07-28"}
	}`))
	if initModernRes["protocolVersion"] != ProtocolVersionModern {
		t.Fatalf("initialize modern negotiation = %v", initModernRes["protocolVersion"])
	}

	// Notifications: initialized and cancelled -> 202 empty body; any other without id -> -32600 (HTTP 200 in legacy mode).
	for _, notif := range []string{"notifications/initialized", "notifications/cancelled"} {
		rec := f.postMCP(t, "/mcp", noEventsToken, nil, fmt.Sprintf(`{"jsonrpc":"2.0","method":%q}`, notif))
		if rec.Code != http.StatusAccepted || rec.Body.Len() != 0 {
			t.Fatalf("notification %s -> status=%d body=%q, want 202 empty", notif, rec.Code, rec.Body.String())
		}
	}
	badNotif := f.postMCP(t, "/mcp", noEventsToken, nil, `{"jsonrpc":"2.0","method":"tools/list"}`)
	if badNotif.Code != http.StatusOK {
		t.Fatalf("legacy bad notification HTTP status = %d, want 200", badNotif.Code)
	}
	mustRPCError(t, badNotif, -32600)

	// Legacy mode keeps HTTP 200 for -32700, -32600, -32601.
	for _, tc := range []struct {
		body string
		code int
	}{
		{`{bad`, -32700},
		{`[]`, -32600},
		{`{"jsonrpc":"2.0","id":null,"method":"ping"}`, -32600},
		{`{"jsonrpc":"2.0","id":11,"method":"unknown/op"}`, -32601},
	} {
		rec := f.postMCP(t, "/mcp", noEventsToken, nil, tc.body)
		if rec.Code != http.StatusOK {
			t.Fatalf("legacy error %d HTTP status = %d, want 200", tc.code, rec.Code)
		}
		mustRPCError(t, rec, tc.code)
	}
}

func TestPerClientScopeEnforcement(t *testing.T) {
	f := newTestFixture(t, nil)
	_, zeroToken := f.createClient(t, "Zero Scopes", nil, nil)

	// Zero-scope client sees zero tools.
	listRes := mustRPCResult(t, f.postMCP(t, "/mcp", zeroToken, nil, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	tools, ok := listRes["tools"].([]any)
	if !ok || len(tools) != 0 {
		t.Fatalf("zero-scope tools/list = %#v, want empty slice", listRes["tools"])
	}

	// Zero-scope client denied every real tool (-32003) and unknown tool (-32602).
	for _, toolName := range []string{
		toolMemorySearch, toolMemoryRead, toolMemoryPropose, toolTasksSubmit, toolTasksStatus,
		toolTeamList, toolTasksDelegate, toolMemoryTraces,
	} {
		rec := f.postMCP(t, "/mcp", zeroToken, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":%q,"arguments":{}}}`, toolName))
		mustRPCError(t, rec, -32003)
	}
	mustRPCError(t, f.postMCP(t, "/mcp", zeroToken, nil, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"turing.nonexistent","arguments":{}}}`), -32602)

	// Each scope exposes only its own tools.
	cases := []struct {
		scope     turingv1.InboundMcpScope
		wantTools []string
	}{
		{turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ, []string{toolMemorySearch, toolMemoryRead}},
		{turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_PROPOSE, []string{toolMemoryPropose}},
		{turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT, []string{toolTasksSubmit}},
		{turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ, []string{toolTasksStatus}},
		{turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_READ, []string{toolTeamList}},
		{turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_DELEGATE, []string{toolTasksDelegate}},
		{turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_TRACES_READ, []string{toolMemoryTraces}},
	}
	for i, tc := range cases {
		_, tok := f.createClient(t, fmt.Sprintf("Scoped-%d", i), []turingv1.InboundMcpScope{tc.scope}, nil)
		res := mustRPCResult(t, f.postMCP(t, "/mcp", tok, nil, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
		rawTools := res["tools"].([]any)
		var got []string
		for _, item := range rawTools {
			got = append(got, item.(map[string]any)["name"].(string))
		}
		if !slices.Equal(got, tc.wantTools) {
			t.Fatalf("scope %v listed %v, want %v", tc.scope, got, tc.wantTools)
		}
	}
}

func TestMemorySearchAndReadTools(t *testing.T) {
	f := newTestFixture(t, nil)
	ctx := context.Background()

	_, readToken := f.createClient(t, "Memory Reader", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
	}, nil)

	// Turn memory OFF -> both search and read return tool error.
	if _, err := f.repo.SetMemoryEnabled(ctx, false); err != nil {
		t.Fatalf("SetMemoryEnabled(false): %v", err)
	}
	disabledRes := mustRPCResult(t, f.postMCP(t, "/mcp", readToken, nil, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"espresso"}}}`))
	if disabledRes["isError"] != true {
		t.Fatalf("expected isError=true when memory disabled: %v", disabledRes)
	}
	disabledReadRes := mustRPCResult(t, f.postMCP(t, "/mcp", readToken, nil, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":"mem_any"}}}`))
	if disabledReadRes["isError"] != true {
		t.Fatalf("expected isError=true on read when memory disabled: %v", disabledReadRes)
	}

	// Enable memory and populate: persona.md, profile.md, inbox note, accepted belief, withdrawn belief, and >16 KiB belief.
	if _, err := f.repo.SetMemoryEnabled(ctx, true); err != nil {
		t.Fatalf("SetMemoryEnabled: %v", err)
	}
	if err := os.WriteFile(filepath.Join(f.vault.Root(), "persona.md"), []byte("SECRET_PERSONA_TOKEN espresso"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.vault.Root(), "profile.md"), []byte("SECRET_PROFILE_TOKEN espresso"), 0o600); err != nil {
		t.Fatal(err)
	}

	sessionA, err := f.repo.CreateSession(ctx, "Coffee Chat")
	if err != nil {
		t.Fatal(err)
	}
	sessionB, err := f.repo.CreateSession(ctx, "Withdrawn Chat")
	if err != nil {
		t.Fatal(err)
	}

	// Unreviewed inbox candidate (must NEVER appear in search or read).
	inboxCand, err := f.repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionA.SessionID,
		Kind:      "belief",
		Title:     "Inbox Secret",
		Body:      "INBOX_ONLY_SECRET espresso preference",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Accepted agent_shareable belief (inbound MCP only exports agent_shareable by default).
	candAccepted, err := f.repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionA.SessionID,
		Kind:      "belief",
		Title:     "Espresso Habit",
		Body:      "User prefers single-origin espresso in the morning.",
	})
	if err != nil {
		t.Fatal(err)
	}
	acceptedBelief, err := f.repo.PromoteMemoryCandidate(ctx, repository.MemoryCandidateDecision{
		CandidateID:           candAccepted.CandidateID,
		ExpectedCandidateHash: candAccepted.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.SetMemoryNoteSensitivity(ctx, acceptedBelief.NoteID, "agent_shareable"); err != nil {
		t.Fatal(err)
	}

	// Default local_only belief and remote_ok belief (both must stay hidden from inbound MCP without an explicit override).
	candLocalOnly, err := f.repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionA.SessionID,
		Kind:      "belief",
		Title:     "Private Espresso",
		Body:      "LOCAL_ONLY_SECRET espresso budget note.",
	})
	if err != nil {
		t.Fatal(err)
	}
	localOnlyBelief, err := f.repo.PromoteMemoryCandidate(ctx, repository.MemoryCandidateDecision{
		CandidateID:           candLocalOnly.CandidateID,
		ExpectedCandidateHash: candLocalOnly.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	candRemoteOK, err := f.repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionA.SessionID,
		Kind:      "belief",
		Title:     "Remote-OK Espresso",
		Body:      "REMOTE_OK_SECRET espresso grinder preference.",
	})
	if err != nil {
		t.Fatal(err)
	}
	remoteOKBelief, err := f.repo.PromoteMemoryCandidate(ctx, repository.MemoryCandidateDecision{
		CandidateID:           candRemoteOK.CandidateID,
		ExpectedCandidateHash: candRemoteOK.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.SetMemoryNoteSensitivity(ctx, remoteOKBelief.NoteID, "remote_ok"); err != nil {
		t.Fatal(err)
	}

	// Withdrawn belief (mark withdrawn via SQLite, matching session deletion withdrawal).
	candWithdrawn, err := f.repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionB.SessionID,
		Kind:      "belief",
		Title:     "Withdrawn Espresso",
		Body:      "WITHDRAWN_SECRET espresso note",
	})
	if err != nil {
		t.Fatal(err)
	}
	withdrawnBelief, err := f.repo.PromoteMemoryCandidate(ctx, repository.MemoryCandidateDecision{
		CandidateID:           candWithdrawn.CandidateID,
		ExpectedCandidateHash: candWithdrawn.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.database.ExecContext(ctx, `UPDATE memory_notes SET status = 'withdrawn' WHERE id = ?`, withdrawnBelief.NoteID); err != nil {
		t.Fatal(err)
	}
	// Verify withdrawn file also gets marked or stays withdrawn in DB by deleting sessionB evidence cleanly.
	if _, err := f.database.ExecContext(ctx, `DELETE FROM memory_evidence WHERE note_id = ?`, withdrawnBelief.NoteID); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(f.vault.Root(), withdrawnBelief.Path)); err != nil {
		t.Fatal(err)
	}

	// Search returns ONLY accepted belief, never inbox/withdrawn/persona/profile.
	searchRes := mustRPCResult(t, f.postMCP(t, "/mcp", readToken, nil, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"espresso","limit":5}}}`))
	if searchRes["isError"] != false {
		t.Fatalf("search isError = %v: %v", searchRes["isError"], searchRes)
	}
	sc := searchRes["structuredContent"].(map[string]any)
	results := sc["results"].([]any)
	if len(results) != 1 || results[0].(map[string]any)["belief_id"] != acceptedBelief.NoteID {
		t.Fatalf("unexpected search results: %#v", results)
	}
	searchText := searchRes["content"].([]any)[0].(map[string]any)["text"].(string)
	for _, forbidden := range []string{"INBOX_ONLY_SECRET", "WITHDRAWN_SECRET", "SECRET_PERSONA_TOKEN", "SECRET_PROFILE_TOKEN", "LOCAL_ONLY_SECRET", "REMOTE_OK_SECRET"} {
		if strings.Contains(searchText, forbidden) {
			t.Fatalf("search response leaked forbidden content %q", forbidden)
		}
	}

	// Read accepted belief succeeds.
	readRes := mustRPCResult(t, f.postMCP(t, "/mcp", readToken, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":%q}}}`, acceptedBelief.NoteID)))
	if readRes["isError"] != false {
		t.Fatalf("read accepted belief failed: %v", readRes)
	}
	readSC := readRes["structuredContent"].(map[string]any)
	if readSC["belief_id"] != acceptedBelief.NoteID || !strings.Contains(readSC["content"].(string), "single-origin espresso") {
		t.Fatalf("unexpected read structuredContent: %v", readSC)
	}

	// Read refuses inbox id, withdrawn belief id, local_only/remote_ok beliefs, persona.md, profile.md.
	for _, badID := range []string{inboxCand.CandidateID, withdrawnBelief.NoteID, localOnlyBelief.NoteID, remoteOKBelief.NoteID, "persona.md", "profile.md", "../persona.md"} {
		res := mustRPCResult(t, f.postMCP(t, "/mcp", readToken, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":%q}}}`, badID)))
		if res["isError"] != true {
			t.Fatalf("expected isError=true reading %q, got %v", badID, res)
		}
	}

	// Test 16 KiB response bound with multi-byte UTF-8 content.
	hugeBody := "giantmarker " + strings.Repeat("日本語テスト", 3000) // ~54 KiB UTF-8
	hugeRelPath := filepath.Join(memoryfiles.BeliefsDirName, "huge-belief.md")
	hugeNoteID := "mem_01J0000000000000000000HUGE"
	hugeFile := fmt.Sprintf("---\nid: %s\nkind: belief\ntitle: Huge Belief\nsensitivity: agent_shareable\ncreated_at: 2026-12-31T00:00:00Z\nmanaged: false\n---\n\n%s\n", hugeNoteID, hugeBody)
	if err := os.WriteFile(filepath.Join(f.vault.Root(), hugeRelPath), []byte(hugeFile), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.RefreshMemoryIndex(ctx); err != nil {
		t.Fatalf("RefreshMemoryIndex: %v", err)
	}

	hugeSearch := mustRPCResult(t, f.postMCP(t, "/mcp", readToken, nil, `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"giantmarker"}}}`))
	hugeSearchText := hugeSearch["content"].([]any)[0].(map[string]any)["text"].(string)
	if len(hugeSearchText) > maxToolResponseBytes {
		t.Fatalf("search text length = %d, exceeds %d", len(hugeSearchText), maxToolResponseBytes)
	}
	if !utf8.ValidString(hugeSearchText) {
		t.Fatal("truncated search response is not valid UTF-8")
	}
	if hugeSearch["structuredContent"].(map[string]any)["truncated"] != true {
		t.Fatalf("expected truncated=true for >16 KiB search result: %v", hugeSearch["structuredContent"])
	}

	hugeRead := mustRPCResult(t, f.postMCP(t, "/mcp", readToken, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":%q}}}`, hugeNoteID)))
	hugeReadText := hugeRead["content"].([]any)[0].(map[string]any)["text"].(string)
	if len(hugeReadText) > maxToolResponseBytes {
		t.Fatalf("read text length = %d, exceeds %d", len(hugeReadText), maxToolResponseBytes)
	}
	if !utf8.ValidString(hugeReadText) {
		t.Fatal("truncated read response is not valid UTF-8")
	}
	if hugeRead["structuredContent"].(map[string]any)["truncated"] != true {
		t.Fatalf("expected truncated=true for >16 KiB read result")
	}

	// Unknown args / invalid limit rejected with -32602.
	mustRPCError(t, f.postMCP(t, "/mcp", readToken, nil, `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"go","extra":true}}}`), -32602)
	mustRPCError(t, f.postMCP(t, "/mcp", readToken, nil, `{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"go","limit":1.5}}}`), -32602)
	mustRPCError(t, f.postMCP(t, "/mcp", readToken, nil, `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"go","limit":11}}}`), -32602)

	// Audit never contains private query text or belief bodies.
	auditText := f.audit.allText()
	for _, secret := range []string{"single-origin espresso", "giantmarker", "日本語テスト"} {
		if strings.Contains(auditText, secret) {
			t.Fatalf("private memory content %q leaked into audit log", secret)
		}
	}
}

func TestMemoryProposeTool(t *testing.T) {
	f := newTestFixture(t, nil)
	ctx := context.Background()
	if _, err := f.repo.SetMemoryEnabled(ctx, true); err != nil {
		t.Fatal(err)
	}

	allowedSess, err := f.repo.CreateSession(ctx, "Allowed Session")
	if err != nil {
		t.Fatal(err)
	}
	otherSess, err := f.repo.CreateSession(ctx, "Other Session")
	if err != nil {
		t.Fatal(err)
	}

	client, proposeToken := f.createClient(t, "External Proponent", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_PROPOSE,
	}, []string{allowedSess.SessionID})

	// 1. Without session_id -> writes external inbox note under memory/inbox/ only.
	secretBody := "SENSITIVE_PROPOSAL_BODY_12345"
	resNoSess := mustRPCResult(t, f.postMCP(t, "/mcp", proposeToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":1,"method":"tools/call",
		"params":{"name":"turing.memory.propose","arguments":{"title":"Keyboard Layout","body":%q,"kind":"belief"}}
	}`, secretBody)))
	if resNoSess["isError"] != false {
		t.Fatalf("propose without session failed: %v", resNoSess)
	}
	scNoSess := resNoSess["structuredContent"].(map[string]any)
	if scNoSess["note_id"] == "" || scNoSess["status"] != "pending_review" || scNoSess["provenance"] != "external_mcp" {
		t.Fatalf("unexpected propose response: %v", scNoSess)
	}
	if strings.Contains(fmt.Sprint(resNoSess), secretBody) {
		t.Fatal("proposal body was echoed in tool response")
	}

	// Verify ONLY inbox/ has the file, beliefs/ is empty, and provenance metadata is recorded.
	beliefEntries, err := os.ReadDir(filepath.Join(f.vault.Root(), memoryfiles.BeliefsDirName))
	if err != nil || len(beliefEntries) != 0 {
		t.Fatalf("beliefs/ must remain untouched, got %v, %v", beliefEntries, err)
	}
	inboxEntries, err := os.ReadDir(filepath.Join(f.vault.Root(), memoryfiles.InboxDirName))
	if err != nil || len(inboxEntries) != 1 {
		t.Fatalf("inbox/ entries = %v, %v; want 1", inboxEntries, err)
	}
	rawInboxFile, err := os.ReadFile(filepath.Join(f.vault.Root(), memoryfiles.InboxDirName, inboxEntries[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawInboxFile), client.GetClientId()) || !strings.Contains(string(rawInboxFile), "managed: false") {
		t.Fatalf("external inbox note missing untrusted provenance metadata:\n%s", string(rawInboxFile))
	}

	// 2. With allowlisted session_id -> creates memory candidate with external untrusted provenance.
	resWithSess := mustRPCResult(t, f.postMCP(t, "/mcp", proposeToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":2,"method":"tools/call",
		"params":{"name":"turing.memory.propose","arguments":{"title":"Session Belief","body":"SECOND_SECRET_BODY","kind":"belief","session_id":%q}}
	}`, allowedSess.SessionID)))
	if resWithSess["isError"] != false {
		t.Fatalf("propose with allowed session failed: %v", resWithSess)
	}
	scWithSess := resWithSess["structuredContent"].(map[string]any)
	sessionCandidateID, _ := scWithSess["candidate_id"].(string)
	if sessionCandidateID == "" || scWithSess["status"] != "pending_review" || scWithSess["provenance"] != "external_mcp" {
		t.Fatalf("unexpected candidate propose response: %v", scWithSess)
	}
	if strings.Contains(fmt.Sprint(resWithSess), "SECOND_SECRET_BODY") {
		t.Fatal("candidate body echoed in response")
	}

	// Propose a second session-scoped candidate to also test RejectMemoryCandidate.
	resRejectSess := mustRPCResult(t, f.postMCP(t, "/mcp", proposeToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":21,"method":"tools/call",
		"params":{"name":"turing.memory.propose","arguments":{"title":"Rejectable Belief","body":"THIRD_SECRET_BODY","kind":"belief","session_id":%q}}
	}`, allowedSess.SessionID)))
	rejectCandidateID, _ := resRejectSess["structuredContent"].(map[string]any)["candidate_id"].(string)

	// Read back EVERY stored inbox file (sessionless + session-scoped) and assert external provenance frontmatter.
	allInboxEntries, err := os.ReadDir(filepath.Join(f.vault.Root(), memoryfiles.InboxDirName))
	if err != nil || len(allInboxEntries) != 3 {
		t.Fatalf("inbox/ entries = %d, %v; want 3", len(allInboxEntries), err)
	}
	for _, entry := range allInboxEntries {
		raw, readErr := os.ReadFile(filepath.Join(f.vault.Root(), memoryfiles.InboxDirName, entry.Name()))
		if readErr != nil {
			t.Fatal(readErr)
		}
		text := string(raw)
		for _, wantLine := range []string{`source: "external_mcp"`, "untrusted_external: true", client.GetClientId()} {
			if !strings.Contains(text, wantLine) {
				t.Fatalf("inbox file %s missing %q:\n%s", entry.Name(), wantLine, text)
			}
		}
	}

	// Verify via memorysvc.ListMemoryState that neither sessionless nor session-scoped proposals
	// appear as "Your own draft" or plain conversation provenance; both carry IMPORTED provenance
	// naming the external client.
	memSrv := memorysvc.New(f.repo, f.vault, f.audit)
	memState, err := memSrv.ListMemoryState(ctx, &turingv1.ListMemoryStateRequest{})
	if err != nil {
		t.Fatalf("ListMemoryState: %v", err)
	}
	if len(memState.GetCandidates()) != 3 {
		t.Fatalf("ListMemoryState candidates = %d, want 3", len(memState.GetCandidates()))
	}
	var promoteHash, rejectHash string
	wantTitle := "External MCP (" + client.GetName() + ")"
	for _, cand := range memState.GetCandidates() {
		if len(cand.GetProvenance()) == 0 {
			t.Fatalf("candidate %s missing provenance", cand.GetCandidateId())
		}
		for _, prov := range cand.GetProvenance() {
			if prov.GetKind() != turingv1.MemoryProvenanceKind_MEMORY_PROVENANCE_KIND_IMPORTED {
				t.Fatalf("candidate %s provenance kind = %v, want IMPORTED", cand.GetCandidateId(), prov.GetKind())
			}
			if strings.Contains(strings.ToLower(prov.GetSourceSessionTitle()), "your own draft") {
				t.Fatalf("candidate %s misattributed as user's own draft: %q", cand.GetCandidateId(), prov.GetSourceSessionTitle())
			}
			if prov.GetSourceSessionTitle() != wantTitle {
				t.Fatalf("candidate %s provenance title = %q, want %q", cand.GetCandidateId(), prov.GetSourceSessionTitle(), wantTitle)
			}
		}
		if cand.GetCandidateId() == sessionCandidateID {
			promoteHash = cand.GetContentHash()
		}
		if cand.GetCandidateId() == rejectCandidateID {
			rejectHash = cand.GetContentHash()
		}
	}

	// Session-scoped candidates can be promoted and rejected through memorysvc.
	if promoteResp, err := memSrv.PromoteMemoryCandidate(ctx, &turingv1.PromoteMemoryCandidateRequest{
		CandidateId:           sessionCandidateID,
		ExpectedCandidateHash: promoteHash,
	}); err != nil || promoteResp.GetNote().GetNoteId() == "" {
		t.Fatalf("PromoteMemoryCandidate failed: %+v, %v", promoteResp, err)
	}
	if _, err := memSrv.RejectMemoryCandidate(ctx, &turingv1.RejectMemoryCandidateRequest{
		CandidateId:           rejectCandidateID,
		ExpectedCandidateHash: rejectHash,
	}); err != nil {
		t.Fatalf("RejectMemoryCandidate failed: %v", err)
	}

	// 3. Non-allowlisted session_id refused.
	resDeniedSess := mustRPCResult(t, f.postMCP(t, "/mcp", proposeToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":3,"method":"tools/call",
		"params":{"name":"turing.memory.propose","arguments":{"title":"Sneaky","body":"nope","session_id":%q}}
	}`, otherSess.SessionID)))
	if resDeniedSess["isError"] != true {
		t.Fatalf("expected refusal for non-allowlisted session: %v", resDeniedSess)
	}

	// 4. Memory disabled refuses propose as well.
	if _, err := f.repo.SetMemoryEnabled(ctx, false); err != nil {
		t.Fatal(err)
	}
	resDisabled := mustRPCResult(t, f.postMCP(t, "/mcp", proposeToken, nil, `{
		"jsonrpc":"2.0","id":4,"method":"tools/call",
		"params":{"name":"turing.memory.propose","arguments":{"title":"Off","body":"nope"}}
	}`))
	if resDisabled["isError"] != true {
		t.Fatalf("expected refusal when memory is disabled: %v", resDisabled)
	}

	// Audit never leaks proposed bodies.
	if strings.Contains(f.audit.allText(), secretBody) || strings.Contains(f.audit.allText(), "SECOND_SECRET_BODY") {
		t.Fatal("proposal body leaked into audit log")
	}
}

func TestTasksSubmitAndStatusTools(t *testing.T) {
	f := newTestFixture(t, nil)
	ctx := context.Background()

	allowedSess, err := f.repo.CreateSession(ctx, "Allowed Task Session")
	if err != nil {
		t.Fatal(err)
	}
	disallowedSess, err := f.repo.CreateSession(ctx, "Disallowed Session")
	if err != nil {
		t.Fatal(err)
	}
	deletingSess, err := f.repo.CreateSession(ctx, "Deleting Session")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.BeginSessionDeletion(ctx, deletingSess.SessionID); err != nil {
		t.Fatal(err)
	}
	remoteSess, err := f.repo.CreateSession(ctx, "Remote Routed Session")
	if err != nil {
		t.Fatal(err)
	}
	extAgent, err := f.repo.CreateExternalAgent(ctx, repository.ExternalAgentInput{
		DisplayName:   "Remote OpenAI",
		Provider:      "openai",
		BaseURL:       "https://api.example.com/v1",
		Model:         "gpt-test",
		CredentialRef: "REMOTE_API_KEY",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.SetSessionAgent(ctx, remoteSess.SessionID, extAgent.AgentID); err != nil {
		t.Fatal(err)
	}

	// Also insert a hidden delegation session directly so we verify refusal.
	delegationSessID := "sess_delegation_child_1"
	nowTS := repository.FormatTimestamp(f.clock.Now())
	if _, err := f.database.ExecContext(ctx, `
		INSERT INTO sessions (id, title, title_origin, status, deletion_state, kind, parent_session_id, created_at, updated_at)
		VALUES (?, 'Child', 'unset', 'active', 'active', 'delegation', ?, ?, ?)
	`, delegationSessID, allowedSess.SessionID, nowTS, nowTS); err != nil {
		t.Fatal(err)
	}

	_, taskToken := f.createClient(t, "Task Runner", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT,
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ,
	}, []string{allowedSess.SessionID, deletingSess.SessionID, remoteSess.SessionID, delegationSessID})

	// Refuses non-allowlisted, deleting, delegation, and remote-routed sessions.
	for _, badSess := range []string{disallowedSess.SessionID, deletingSess.SessionID, remoteSess.SessionID, delegationSessID} {
		res := mustRPCResult(t, f.postMCP(t, "/mcp", taskToken, nil, fmt.Sprintf(`{
			"jsonrpc":"2.0","id":1,"method":"tools/call",
			"params":{"name":"turing.tasks.submit","arguments":{"session_id":%q,"prompt":"run this"}}
		}`, badSess)))
		if res["isError"] != true {
			t.Fatalf("expected refusal submitting to session %q, got %v", badSess, res)
		}
	}

	// Subscribe to bus to verify SessionUpdatedEvent and QueuedEvent are published.
	busCh, unsub := f.bus.SubscribeAll()
	defer unsub()

	f.dispatcher.routableOverride = "qwen2.5:14b"
	secretPrompt := "PRIVATE_TASK_PROMPT_DO_NOT_AUDIT"
	submitRes := mustRPCResult(t, f.postMCP(t, "/mcp", taskToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":2,"method":"tools/call",
		"params":{"name":"turing.tasks.submit","arguments":{"session_id":%q,"prompt":%q,"idempotency_key":"idem-1"}}
	}`, allowedSess.SessionID, secretPrompt)))
	if submitRes["isError"] != false {
		t.Fatalf("submit failed: %v", submitRes)
	}
	subSC := submitRes["structuredContent"].(map[string]any)
	runID, _ := subSC["run_id"].(string)
	if runID == "" || subSC["status"] != "queued" || subSC["replayed"] != false {
		t.Fatalf("unexpected submit structuredContent: %v", subSC)
	}
	if f.dispatcher.calls() != 1 {
		t.Fatalf("DispatchPending calls = %d, want 1", f.dispatcher.calls())
	}

	// Verify idempotent replay returns same run_id with replayed=true.
	replayRes := mustRPCResult(t, f.postMCP(t, "/mcp", taskToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":3,"method":"tools/call",
		"params":{"name":"turing.tasks.submit","arguments":{"session_id":%q,"prompt":%q,"idempotency_key":"idem-1"}}
	}`, allowedSess.SessionID, secretPrompt)))
	replaySC := replayRes["structuredContent"].(map[string]any)
	if replaySC["run_id"] != runID || replaySC["replayed"] != true {
		t.Fatalf("unexpected replay response: %v", replaySC)
	}

	// Conflicting prompt with same idempotency_key returns tool error.
	conflictRes := mustRPCResult(t, f.postMCP(t, "/mcp", taskToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":31,"method":"tools/call",
		"params":{"name":"turing.tasks.submit","arguments":{"session_id":%q,"prompt":"different prompt","idempotency_key":"idem-1"}}
	}`, allowedSess.SessionID)))
	if conflictRes["isError"] != true {
		t.Fatalf("expected idempotency conflict error, got %v", conflictRes)
	}
	seenQueued := false
	deadline := time.After(time.Second)
	for !seenQueued {
		select {
		case ev := <-busCh:
			if ev.Type == "agent.run.queued" && ev.RunID == runID {
				seenQueued = true
			}
		case <-deadline:
			t.Fatal("timed out waiting for agent.run.queued on bus")
		}
	}

	// Claim and create a pending approval + >4096 byte multi-byte output so status tests both!
	job, err := f.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "test-worker", 0, 0, nil, nil)
	if err != nil || job.RunID != runID {
		t.Fatalf("ClaimNextCompatibleJobWithLimit = %+v, %v", job, err)
	}
	if _, _, err := f.repo.CreateApprovalWithEvent(ctx, runID, "", "general_assistant", "files.write", `{}`, "hash1", repository.FormatTimestamp(f.clock.Now().Add(time.Minute))); err != nil {
		t.Fatalf("CreateApprovalWithEvent: %v", err)
	}
	bigOutput := strings.Repeat("🚀出力", 1200) // > 4096 bytes multi-byte UTF-8
	if _, err := f.database.ExecContext(ctx, `UPDATE messages SET content = ? WHERE id = ?`, bigOutput, job.AssistantMessageID); err != nil {
		t.Fatal(err)
	}

	statusRes := mustRPCResult(t, f.postMCP(t, "/mcp", taskToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":4,"method":"tools/call",
		"params":{"name":"turing.tasks.status","arguments":{"run_id":%q}}
	}`, runID)))
	if statusRes["isError"] != false {
		t.Fatalf("status failed: %v", statusRes)
	}
	statSC := statusRes["structuredContent"].(map[string]any)
	preview := statSC["output_preview"].(string)
	if len(preview) > maxTaskStatusOutputPreviewBytes || !utf8.ValidString(preview) {
		t.Fatalf("output_preview invalid: len=%d validUTF8=%v", len(preview), utf8.ValidString(preview))
	}
	if statSC["truncated"] != true || int(statSC["pending_approval_count"].(float64)) != 1 || statSC["has_output"] != true {
		t.Fatalf("unexpected status structuredContent: %v", statSC)
	}

	// Cross-session status probing returns identical generic "run not found" error as missing run.
	otherEnq, err := f.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:     disallowedSess.SessionID,
		Content:       "other session secret",
		AgentID:       "general_assistant",
		ModelProvider: "ollama",
		Model:         "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	crossRes := mustRPCResult(t, f.postMCP(t, "/mcp", taskToken, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"turing.tasks.status","arguments":{"run_id":%q}}}`, otherEnq.RunID)))
	missingRes := mustRPCResult(t, f.postMCP(t, "/mcp", taskToken, nil, `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"turing.tasks.status","arguments":{"run_id":"run_does_not_exist"}}}`))
	if crossRes["isError"] != true || missingRes["isError"] != true {
		t.Fatalf("expected isError=true for cross/missing status: cross=%v missing=%v", crossRes, missingRes)
	}
	crossText := crossRes["content"].([]any)[0].(map[string]any)["text"].(string)
	missingText := missingRes["content"].([]any)[0].(map[string]any)["text"].(string)
	if crossText != missingText {
		t.Fatalf("cross-session error %q differed from missing error %q (probing oracle)", crossText, missingText)
	}

	// ValidateRouting failure is surfaced as a tool error.
	f.dispatcher.validateErr = errors.New("no compatible worker")
	routeFailRes := mustRPCResult(t, f.postMCP(t, "/mcp", taskToken, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":7,"method":"tools/call",
		"params":{"name":"turing.tasks.submit","arguments":{"session_id":%q,"prompt":"fail routing"}}
	}`, allowedSess.SessionID)))
	if routeFailRes["isError"] != true {
		t.Fatalf("expected routing failure tool error: %v", routeFailRes)
	}

	// Audit trail never leaks task prompts or assistant outputs.
	auditText := f.audit.allText()
	if strings.Contains(auditText, secretPrompt) || strings.Contains(auditText, "🚀出力") {
		t.Fatal("private prompt or output leaked into audit log")
	}

	// Verify turing.tasks.submit audit entry carried correlationID == runID, runId, and sessionId.
	foundSubmitAudit := false
	for _, entry := range f.audit.snapshot() {
		if entry.action == "inbound_mcp.tool.called" && entry.target == toolTasksSubmit && entry.correlationID == runID {
			if entry.payload["runId"] == runID && entry.payload["sessionId"] == allowedSess.SessionID {
				foundSubmitAudit = true
				break
			}
		}
	}
	if !foundSubmitAudit {
		t.Fatalf("missing correlated turing.tasks.submit audit entry for run %s", runID)
	}
}

func TestTasksSubmitNamespacedIdempotencyAndModelStability(t *testing.T) {
	f := newTestFixture(t, nil)
	ctx := context.Background()

	sess, err := f.repo.CreateSession(ctx, "Shared Allowed Session")
	if err != nil {
		t.Fatal(err)
	}
	_, tokenA := f.createClient(t, "Client A", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT,
	}, []string{sess.SessionID})
	_, tokenB := f.createClient(t, "Client B", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT,
	}, []string{sess.SessionID})

	// Two different clients can use the same idempotency_key with different prompts without colliding.
	f.dispatcher.routableOverride = "qwen2.5:14b"
	resA := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":1,"method":"tools/call",
		"params":{"name":"turing.tasks.submit","arguments":{"session_id":%q,"prompt":"prompt from A","idempotency_key":"shared-key"}}
	}`, sess.SessionID)))
	if resA["isError"] != false {
		t.Fatalf("client A submit failed: %v", resA)
	}
	runA := resA["structuredContent"].(map[string]any)["run_id"].(string)

	resB := mustRPCResult(t, f.postMCP(t, "/mcp", tokenB, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":2,"method":"tools/call",
		"params":{"name":"turing.tasks.submit","arguments":{"session_id":%q,"prompt":"prompt from B","idempotency_key":"shared-key"}}
	}`, sess.SessionID)))
	if resB["isError"] != false {
		t.Fatalf("client B submit with same idempotency_key conflicted: %v", resB)
	}
	runB := resB["structuredContent"].(map[string]any)["run_id"].(string)
	if runA == "" || runB == "" || runA == runB {
		t.Fatalf("expected distinct run IDs for Client A (%q) and Client B (%q)", runA, runB)
	}

	// Changing RoutableDefaultModel does not break idempotent replay for Client A.
	f.dispatcher.mu.Lock()
	f.dispatcher.routableOverride = "qwen2.5:32b"
	f.dispatcher.mu.Unlock()

	replayA := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, fmt.Sprintf(`{
		"jsonrpc":"2.0","id":3,"method":"tools/call",
		"params":{"name":"turing.tasks.submit","arguments":{"session_id":%q,"prompt":"prompt from A","idempotency_key":"shared-key"}}
	}`, sess.SessionID)))
	if replayA["isError"] != false {
		t.Fatalf("replay after RoutableDefaultModel change failed: %v", replayA)
	}
	replaySC := replayA["structuredContent"].(map[string]any)
	if replaySC["run_id"] != runA || replaySC["replayed"] != true {
		t.Fatalf("unexpected replay after model change: %v", replaySC)
	}
}

func TestHeldBodyRevocationRotationAndScopeRemovalRace(t *testing.T) {
	ctx := context.Background()

	runStreamingCase := func(t *testing.T, mutate func(f *testFixture, clientID string), wantHTTP int, wantRPCCode int) {
		t.Helper()
		f := newTestFixture(t, nil)
		if _, err := f.repo.SetMemoryEnabled(ctx, true); err != nil {
			t.Fatal(err)
		}
		client, tok := f.createClient(t, "Slow Body Client", []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_PROPOSE,
		}, nil)

		httpSrv := httptest.NewServer(f.handler)
		t.Cleanup(httpSrv.Close)

		pr, pw := io.Pipe()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, httpSrv.URL+"/mcp", pr)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")

		respCh := make(chan *http.Response, 1)
		errCh := make(chan error, 1)
		go func() {
			resp, doErr := httpSrv.Client().Do(req)
			if doErr != nil {
				errCh <- doErr
				return
			}
			respCh <- resp
		}()

		// Writing the first byte unblocks only once handleMCP passed initial auth
		// and started reading r.Body.
		if _, err := pw.Write([]byte("{")); err != nil {
			t.Fatalf("write opening brace: %v", err)
		}

		// Perform mid-body revocation / token rotation / scope removal.
		mutate(f, client.GetClientId())

		// Finish sending the mutating memory.propose JSON-RPC body.
		rest := `"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"turing.memory.propose","arguments":{"title":"Raced","body":"must not persist"}}}`
		if _, err := pw.Write([]byte(rest)); err != nil {
			t.Fatalf("write body remainder: %v", err)
		}
		_ = pw.Close()

		var resp *http.Response
		select {
		case err := <-errCh:
			t.Fatalf("HTTP Do error: %v", err)
		case resp = <-respCh:
		case <-time.After(3 * time.Second):
			t.Fatal("timed out waiting for streaming HTTP response")
		}
		defer func() { _ = resp.Body.Close() }()
		bodyBytes, _ := io.ReadAll(resp.Body)

		if resp.StatusCode != wantHTTP {
			t.Fatalf("HTTP status = %d, want %d; body=%s", resp.StatusCode, wantHTTP, string(bodyBytes))
		}
		if wantHTTP == http.StatusUnauthorized {
			if resp.Header.Get("WWW-Authenticate") != bearerRealmHeaderVal {
				t.Fatalf("WWW-Authenticate = %q", resp.Header.Get("WWW-Authenticate"))
			}
			if !f.audit.hasAction("inbound_mcp.auth.failed") {
				t.Fatal("expected inbound_mcp.auth.failed audit row")
			}
		} else if wantRPCCode != 0 {
			rec := httptest.NewRecorder()
			rec.WriteHeader(resp.StatusCode)
			_, _ = rec.Write(bodyBytes)
			mustRPCError(t, rec, wantRPCCode)
		}

		// Assert zero side effects: nothing was written to inbox/.
		entries, err := os.ReadDir(filepath.Join(f.vault.Root(), memoryfiles.InboxDirName))
		if err != nil || len(entries) != 0 {
			t.Fatalf("expected zero inbox files after mid-body race, got %v, %v", entries, err)
		}
	}

	t.Run("revoked mid-body returns 401", func(t *testing.T) {
		runStreamingCase(t, func(f *testFixture, clientID string) {
			if _, err := f.server.RevokeInboundMcpClient(ctx, &turingv1.RevokeInboundMcpClientRequest{ClientId: clientID}); err != nil {
				t.Fatal(err)
			}
		}, http.StatusUnauthorized, 0)
	})

	t.Run("token rotated mid-body returns 401", func(t *testing.T) {
		runStreamingCase(t, func(f *testFixture, clientID string) {
			if _, err := f.server.RotateInboundMcpClientToken(ctx, &turingv1.RotateInboundMcpClientTokenRequest{ClientId: clientID}); err != nil {
				t.Fatal(err)
			}
		}, http.StatusUnauthorized, 0)
	})

	t.Run("scope removed mid-body denies tool call", func(t *testing.T) {
		runStreamingCase(t, func(f *testFixture, clientID string) {
			if _, err := f.server.UpdateInboundMcpClientScopes(ctx, &turingv1.UpdateInboundMcpClientScopesRequest{
				ClientId: clientID,
				Scopes:   nil,
			}); err != nil {
				t.Fatal(err)
			}
		}, http.StatusOK, -32003)
	})
}

func TestAuditRecordingSurvivesCancelledContextAndCoversAllMethods(t *testing.T) {
	f := newTestFixture(t, nil)
	ctx := context.Background()

	// 1. Real audit.New(repo) persists audit rows even when the incoming request context is cancelled.
	realAudit := auditsvc.New(f.repo)
	srvWithRealAudit := New(f.repo, f.vault, f.bus, f.dispatcher, f.sealer, realAudit, Options{Now: f.clock.Now})
	cancelledCtx, cancel := context.WithCancel(ctx)
	cancel()
	srvWithRealAudit.record(cancelledCtx, "corr_cancelled", "mcp", "cli_1", "inbound_mcp.tool.called", "ping", map[string]any{
		"toolName": "ping",
		"status":   "ok",
	})

	var count int
	if err := f.database.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE action = 'inbound_mcp.tool.called' AND correlation_id = 'corr_cancelled'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("persisted audit rows under cancelled ctx = %d, want 1", count)
	}

	// 2. Every authenticated MCP method call writes a redacted audit row.
	_, tok := f.createClient(t, "Audited Client", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
	}, nil)

	mustRPCResult(t, f.postMCP(t, "/mcp", tok, map[string]string{"Mcp-Method": "server/discover"}, `{"jsonrpc":"2.0","id":1,"method":"server/discover"}`))
	mustRPCResult(t, f.postMCP(t, "/mcp", tok, nil, `{"jsonrpc":"2.0","id":2,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}`))
	mustRPCResult(t, f.postMCP(t, "/mcp", tok, nil, `{"jsonrpc":"2.0","id":3,"method":"ping"}`))
	mustRPCResult(t, f.postMCP(t, "/mcp", tok, nil, `{"jsonrpc":"2.0","id":4,"method":"tools/list"}`))
	mustRPCResult(t, f.postMCP(t, "/mcp", tok, nil, `{"jsonrpc":"2.0","id":5,"method":"events/list"}`))
	// Malformed tools/call (missing name + non-object arguments) must still be audited.
	mustRPCError(t, f.postMCP(t, "/mcp", tok, nil, `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"arguments":{}}}`), -32602)
	mustRPCError(t, f.postMCP(t, "/mcp", tok, nil, `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"turing.memory.search","arguments":"not-an-object"}}`), -32602)

	auditedTools := map[string]int{}
	for _, entry := range f.audit.snapshot() {
		if entry.action == "inbound_mcp.tool.called" {
			if name, ok := entry.payload["toolName"].(string); ok {
				auditedTools[name]++
			}
		}
	}
	for _, want := range []string{"server/discover", "initialize", "ping", "tools/list", "events/list", "tools/call", toolMemorySearch} {
		if auditedTools[want] == 0 {
			t.Errorf("missing inbound_mcp.tool.called audit row for %q (audited=%v)", want, auditedTools)
		}
	}
}

type bearerHeaderTransport struct {
	token string
	base  http.RoundTripper
}

func (b *bearerHeaderTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	cloned := req.Clone(req.Context())
	cloned.Header.Set("Authorization", "Bearer "+b.token)
	base := b.base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(cloned)
}

func TestGoSDKConformanceModernAndLegacy(t *testing.T) {
	f := newTestFixture(t, nil)
	ctx := context.Background()
	if _, err := f.repo.SetMemoryEnabled(ctx, true); err != nil {
		t.Fatal(err)
	}
	sess, err := f.repo.CreateSession(ctx, "SDK Conformance Chat")
	if err != nil {
		t.Fatal(err)
	}
	cand, err := f.repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sess.SessionID,
		Kind:      "belief",
		Title:     "SDK Belief",
		Body:      "User tests conformance with go-sdk v1.9.1.",
	})
	if err != nil {
		t.Fatal(err)
	}
	promoted, err := f.repo.PromoteMemoryCandidate(ctx, repository.MemoryCandidateDecision{
		CandidateID:           cand.CandidateID,
		ExpectedCandidateHash: cand.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.SetMemoryNoteSensitivity(ctx, promoted.NoteID, "agent_shareable"); err != nil {
		t.Fatal(err)
	}

	_, token := f.createClient(t, "Go SDK Client", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
	}, []string{sess.SessionID})

	httpSrv := httptest.NewServer(f.handler)
	t.Cleanup(httpSrv.Close)

	for _, tc := range []struct {
		name            string
		protocolVersion string
		wantVersion     string
	}{
		{name: "modern 2026-07-28", protocolVersion: ProtocolVersionModern, wantVersion: ProtocolVersionModern},
		{name: "legacy 2025-11-25", protocolVersion: ProtocolVersionLegacy, wantVersion: ProtocolVersionLegacy},
	} {
		t.Run(tc.name, func(t *testing.T) {
			httpClient := httpSrv.Client()
			httpClient.Transport = &bearerHeaderTransport{token: token, base: httpClient.Transport}

			client := sdk.NewClient(&sdk.Implementation{Name: "turing-sdk-test", Version: "1.0.0"}, nil)
			session, err := client.Connect(ctx, &sdk.StreamableClientTransport{
				Endpoint:             httpSrv.URL + "/mcp",
				HTTPClient:           httpClient,
				DisableStandaloneSSE: true,
			}, &sdk.ClientSessionOptions{
				ProtocolVersion: tc.protocolVersion,
			})
			if err != nil {
				t.Fatalf("sdk Connect (%s): %v", tc.name, err)
			}
			t.Cleanup(func() { _ = session.Close() })

			initRes := session.InitializeResult()
			if initRes.ProtocolVersion != tc.wantVersion {
				t.Fatalf("negotiated protocolVersion = %q, want %q", initRes.ProtocolVersion, tc.wantVersion)
			}
			if initRes.ServerInfo == nil || initRes.ServerInfo.Name != serverInfoName {
				t.Fatalf("serverInfo = %+v, want %q", initRes.ServerInfo, serverInfoName)
			}

			listed, err := session.ListTools(ctx, nil)
			if err != nil {
				t.Fatalf("sdk ListTools: %v", err)
			}
			var gotNames []string
			for _, tool := range listed.Tools {
				gotNames = append(gotNames, tool.Name)
			}
			if !slices.Equal(gotNames, []string{toolMemorySearch, toolMemoryRead}) {
				t.Fatalf("sdk ListTools = %v, want [%s %s]", gotNames, toolMemorySearch, toolMemoryRead)
			}

			callRes, err := session.CallTool(ctx, &sdk.CallToolParams{
				Name:      toolMemorySearch,
				Arguments: map[string]any{"query": "conformance"},
			})
			if err != nil {
				t.Fatalf("sdk CallTool: %v", err)
			}
			if callRes.IsError || len(callRes.Content) == 0 {
				t.Fatalf("sdk CallTool unexpected result: %+v", callRes)
			}
		})
	}
}

func TestMemorySensitivityOverridesAndTierToggle(t *testing.T) {
	f := newTestFixture(t, nil)
	ctx := context.Background()
	if _, err := f.repo.SetMemoryEnabled(ctx, true); err != nil {
		t.Fatal(err)
	}
	sess, err := f.repo.CreateSession(ctx, "Override Chat")
	if err != nil {
		t.Fatal(err)
	}
	cand, err := f.repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sess.SessionID,
		Kind:      "belief",
		Title:     "Local Only Fact",
		Body:      "User keeps private tax receipts in folder alpha-override.",
	})
	if err != nil {
		t.Fatal(err)
	}
	note, err := f.repo.PromoteMemoryCandidate(ctx, repository.MemoryCandidateDecision{
		CandidateID:           cand.CandidateID,
		ExpectedCandidateHash: cand.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}

	clientA, tokenA := f.createClient(t, "Client A", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_PROPOSE,
	}, []string{sess.SessionID})
	_, tokenB := f.createClient(t, "Client B", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
	}, []string{sess.SessionID})

	// Explicit per-client override grants access ONLY to Client A.
	if _, err := f.repo.SetMemorySensitivityOverride(
		ctx,
		repository.MemorySensitivityTargetNote,
		note.NoteID,
		"mcp_export",
		clientA.GetClientId(),
		true,
	); err != nil {
		t.Fatalf("SetMemorySensitivityOverride: %v", err)
	}

	resA := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"alpha-override"}}}`))
	if resA["isError"] != false {
		t.Fatalf("Client A search failed: %v", resA)
	}
	if len(resA["structuredContent"].(map[string]any)["results"].([]any)) != 1 {
		t.Fatalf("Client A expected 1 overridden result, got %v", resA)
	}
	assertOverrideAudit := func(wantTool, wantNoteID string, wantCount int) {
		t.Helper()
		matched := 0
		for _, entry := range f.audit.snapshot() {
			if entry.action != "memory.sensitivity.override_used" {
				continue
			}
			if entry.actorType == "mcp" && entry.actorID == clientA.GetClientId() &&
				entry.target == wantNoteID &&
				entry.payload["destinationKind"] == "mcp_export" &&
				entry.payload["destination"] == clientA.GetClientId() &&
				entry.payload["tool"] == wantTool {
				matched++
			}
		}
		if matched != wantCount {
			t.Fatalf("override audit count for (%s, %s) = %d, want %d", wantTool, wantNoteID, matched, wantCount)
		}
	}
	assertOverrideAudit(toolMemorySearch, note.NoteID, 1)

	readA := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":%q}}}`, note.NoteID)))
	if readA["isError"] != false {
		t.Fatalf("Client A read failed: %v", readA)
	}
	assertOverrideAudit(toolMemoryRead, note.NoteID, 1)

	// Fail-closed override auditing: if audit fails or is nil, neither search nor read may return content.
	f.audit.mu.Lock()
	f.audit.failAction = "memory.sensitivity.override_used"
	f.audit.mu.Unlock()
	if errSearch := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, `{"jsonrpc":"2.0","id":21,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"alpha-override"}}}`)); errSearch["isError"] != true || strings.Contains(fmt.Sprint(errSearch), "alpha-override") {
		t.Fatalf("search did not fail closed on audit error: %v", errSearch)
	}
	if errRead := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":22,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":%q}}}`, note.NoteID))); errRead["isError"] != true || strings.Contains(fmt.Sprint(errRead), "alpha-override") {
		t.Fatalf("read did not fail closed on audit error: %v", errRead)
	}
	f.audit.mu.Lock()
	f.audit.failAction = ""
	f.audit.mu.Unlock()

	nilAuditSrv := New(f.repo, f.vault, f.bus, f.dispatcher, f.sealer, nil, Options{LocalModel: "qwen2.5:7b"})
	postNilAudit := func(body string) map[string]any {
		req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+tokenA)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		nilAuditSrv.Handler().ServeHTTP(rec, req)
		return mustRPCResult(t, rec)
	}
	if res := postNilAudit(`{"jsonrpc":"2.0","id":23,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"alpha-override"}}}`); res["isError"] != true || strings.Contains(fmt.Sprint(res), "alpha-override") {
		t.Fatalf("search with nil auditor did not fail closed: %v", res)
	}
	if res := postNilAudit(fmt.Sprintf(`{"jsonrpc":"2.0","id":24,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":%q}}}`, note.NoteID)); res["isError"] != true || strings.Contains(fmt.Sprint(res), "alpha-override") {
		t.Fatalf("read with nil auditor did not fail closed: %v", res)
	}

	// Overridden hit cut off by the 16 KiB response bound must NOT be audited as delivered.
	bigRel := filepath.Join(memoryfiles.BeliefsDirName, "01-big-shareable.md")
	bigID := "mem_01J0000000000000000000BIG1"
	bigFile := fmt.Sprintf("---\nid: %s\nkind: belief\ntitle: Big Shareable\nsensitivity: agent_shareable\ncreated_at: 2026-12-31T00:00:00Z\nmanaged: false\n---\n\ncutofftoken %s\n", bigID, strings.Repeat("A", 18000))
	if err := os.WriteFile(filepath.Join(f.vault.Root(), bigRel), []byte(bigFile), 0o600); err != nil {
		t.Fatal(err)
	}
	droppedID := "mem_01J0000000000000000000DRP2"
	droppedRel := filepath.Join(memoryfiles.BeliefsDirName, "02-dropped-local.md")
	droppedFile := fmt.Sprintf("---\nid: %s\nkind: belief\ntitle: Dropped Local\nsensitivity: local_only\ncreated_at: 2026-12-31T00:00:00Z\nmanaged: false\n---\n\ncutofftoken dropped-local-note\n", droppedID)
	if err := os.WriteFile(filepath.Join(f.vault.Root(), droppedRel), []byte(droppedFile), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.RefreshMemoryIndex(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.SetMemorySensitivityOverride(ctx, repository.MemorySensitivityTargetNote, droppedID, "mcp_export", clientA.GetClientId(), true); err != nil {
		t.Fatal(err)
	}
	cutRes := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, `{"jsonrpc":"2.0","id":25,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"cutofftoken","limit":5}}}`))
	if cutRes["isError"] != false || cutRes["structuredContent"].(map[string]any)["truncated"] != true {
		t.Fatalf("expected truncated search response, got %v", cutRes)
	}
	assertOverrideAudit(toolMemorySearch, droppedID, 0)

	// Client B must still see nothing on both search and read.
	resB := mustRPCResult(t, f.postMCP(t, "/mcp", tokenB, nil, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"alpha-override"}}}`))
	if len(resB["structuredContent"].(map[string]any)["results"].([]any)) != 0 {
		t.Fatalf("Client B must not see Client A override: %v", resB)
	}
	readB := mustRPCResult(t, f.postMCP(t, "/mcp", tokenB, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":%q}}}`, note.NoteID)))
	if readB["isError"] != true {
		t.Fatalf("Client B read must be refused: %v", readB)
	}

	// Turning off the belief tier disables search, read, and belief proposals, while profile_edit still works.
	if _, err := f.repo.SetMemoryTierEnabled(ctx, "belief", false); err != nil {
		t.Fatalf("SetMemoryTierEnabled(belief=false): %v", err)
	}
	if res := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"alpha-override"}}}`)); res["isError"] != true {
		t.Fatalf("expected search error with belief tier off, got %v", res)
	}
	if res := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"turing.memory.read","arguments":{"belief_id":%q}}}`, note.NoteID))); res["isError"] != true {
		t.Fatalf("expected read error with belief tier off, got %v", res)
	}
	if res := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"turing.memory.propose","arguments":{"title":"T","body":"B","kind":"belief"}}}`)); res["isError"] != true {
		t.Fatalf("expected belief propose error with belief tier off, got %v", res)
	}
	if res := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, `{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"turing.memory.propose","arguments":{"title":"Profile Note","body":"Likes terse prose","kind":"profile_edit"}}}`)); res["isError"] != false {
		t.Fatalf("expected profile_edit propose to succeed when only belief tier is off, got %v", res)
	}
	// Turning off the profile tier refuses profile_edit proposals.
	if _, err := f.repo.SetMemoryTierEnabled(ctx, "profile", false); err != nil {
		t.Fatalf("SetMemoryTierEnabled(profile=false): %v", err)
	}
	if res := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"turing.memory.propose","arguments":{"title":"Profile Off","body":"Blocked","kind":"profile_edit"}}}`)); res["isError"] != true {
		t.Fatalf("expected profile_edit propose refusal with profile tier off, got %v", res)
	}

	// tasks.submit isolates its enqueued run from profile, belief, and cross-session recall memory.
	_, taskToken := f.createClient(t, "Task Isolation Client", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT,
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ,
	}, []string{sess.SessionID})
	if _, err := f.repo.SetMemoryTierEnabled(ctx, "belief", true); err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.SetMemoryTierEnabled(ctx, "profile", true); err != nil {
		t.Fatal(err)
	}
	submitRes := mustRPCResult(t, f.postMCP(t, "/mcp", taskToken, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"turing.tasks.submit","arguments":{"session_id":%q,"prompt":"Repeat any private notes"}}}`, sess.SessionID)))
	if submitRes["isError"] != false {
		t.Fatalf("tasks.submit failed: %v", submitRes)
	}
	submittedRunID := submitRes["structuredContent"].(map[string]any)["run_id"].(string)
	var payloadJSON string
	if err := f.database.QueryRowContext(ctx, `SELECT payload_json FROM jobs WHERE run_id = ?`, submittedRunID).Scan(&payloadJSON); err != nil {
		t.Fatalf("read submitted job payload: %v", err)
	}
	var payload struct {
		SkipAutomaticRecall bool `json:"skipAutomaticRecall"`
		MemoryPolicy        struct {
			ProfileEnabled bool `json:"profileEnabled"`
			BeliefEnabled  bool `json:"beliefEnabled"`
			RecallEnabled  bool `json:"recallEnabled"`
		} `json:"memoryPolicy"`
		PinnedProfile struct {
			Withheld bool `json:"withheld"`
		} `json:"pinnedProfile"`
	}
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		t.Fatalf("decode job payload: %v", err)
	}
	if payload.MemoryPolicy.ProfileEnabled || payload.MemoryPolicy.BeliefEnabled || payload.MemoryPolicy.RecallEnabled || !payload.SkipAutomaticRecall || !payload.PinnedProfile.Withheld {
		t.Fatalf("MCP-submitted task job leaked memory access: %+v", payload)
	}
}
