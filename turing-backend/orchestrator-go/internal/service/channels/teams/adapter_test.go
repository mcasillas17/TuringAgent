package teams

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/channels"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
)

func signTeamsTestJWT(t *testing.T, priv *rsa.PrivateKey, appID, serviceURL string, exp time.Time) string {
	t.Helper()
	h, _ := json.Marshal(map[string]any{"alg": "RS256", "kid": "teams-kid-1"})
	c, _ := json.Marshal(map[string]any{
		"iss":        "https://api.botframework.com",
		"aud":        appID,
		"serviceurl": serviceURL,
		"exp":        exp.Unix(),
	})
	input := base64.RawURLEncoding.EncodeToString(h) + "." + base64.RawURLEncoding.EncodeToString(c)
	sum := sha256.Sum256([]byte(input))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return input + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestTeamsWebhookBindingTenantInstallZeroModelAndDeliveryLifecycle(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	nowFn := func() time.Time { return now }

	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	repo := repository.New(database)
	sealer, err := secretbox.New(make([]byte, secretbox.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	bus := events.NewBus(64)
	srv := channels.New(repo, sealer, bus, nil, audit.New(repo), channels.Options{Now: nowFn})

	const (
		tenantID     = "11111111-1111-1111-1111-111111111111"
		ownerAADID   = "22222222-2222-2222-2222-222222222222"
		personalConv = "a:1personal-owner-dm"
		botAppID     = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
		clientSecret = "entra-client-secret-topsecret-999"
	)

	created, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TEAMS,
		DisplayName:         "Owner Teams DM",
		WorkspaceId:         tenantID,
		OwnerUserId:         ownerAADID,
		DmChannelId:         personalConv,
		AppToken:            botAppID,
		BotToken:            clientSecret,
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("create teams binding: %v", err)
	}

	var tokenCalls atomic.Int32
	var sendMode atomic.Int32 // 0=201 sent, 1=500 uncertain, 2=404 ConversationNotFound gone
	var sawBearer atomic.Value

	entraAndConnector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/oauth2/v2.0/token") {
			if !strings.Contains(r.URL.Path, tenantID) {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_ = r.ParseForm()
			if r.FormValue("client_id") != botAppID || r.FormValue("client_secret") != clientSecret {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			tokenCalls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"entra-access-tok-xyz","expires_in":3600}`))
			return
		}
		if strings.Contains(r.URL.Path, "/v3/conversations/") {
			sawBearer.Store(r.Header.Get("Authorization"))
			switch sendMode.Load() {
			case 1:
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":{"code":"ServiceError","message":"crash"}}`))
			case 2:
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"error":{"code":"ConversationNotFound","message":"gone"}}`))
			default:
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"teams-act-out-1"}`))
			}
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(entraAndConnector.Close)

	rsaPriv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	jwtVerifier, err := blindrelay.NewRS256TeamsJWTVerifier(blindrelay.RS256TeamsJWTVerifierOptions{
		Keys:                         &blindrelay.StaticTeamsJWKSSource{Keys: map[string]*rsa.PublicKey{"teams-kid-1": &rsaPriv.PublicKey}},
		AllowUncheckedServiceURLTest: true,
		Now:                          nowFn,
	})
	if err != nil {
		t.Fatal(err)
	}

	adapter := NewAdapter(repo, sealer, channels.NewInternalServer(srv), Options{
		TokenBaseURL:                  entraAndConnector.URL,
		HTTPClient:                    entraAndConnector.Client(),
		JWTVerifier:                   jwtVerifier,
		AllowInsecureEndpointsForTest: true,
		DeliveryLease:                 5 * time.Second,
		Now:                           nowFn,
	})
	handler := adapter.WebhookHandler()
	validJWT := signTeamsTestJWT(t, rsaPriv, botAppID, entraAndConnector.URL, now.Add(10*time.Minute))

	// 1. Tenant installation (installationUpdate) grants NOTHING and runs NO model.
	installBody := []byte(`{"type":"installationUpdate","action":"add","id":"inst-1","channelId":"msteams","serviceUrl":"` + entraAndConnector.URL + `","channelData":{"tenant":{"id":"` + tenantID + `"}}}`)
	recInstall := httptest.NewRecorder()
	reqInstall := httptest.NewRequest(http.MethodPost, "/webhooks/teams", bytes.NewReader(installBody))
	reqInstall.Header.Set("Authorization", "Bearer "+validJWT)
	handler.ServeHTTP(recInstall, reqInstall)
	if recInstall.Code != http.StatusOK {
		t.Fatalf("installationUpdate = %d", recInstall.Code)
	}

	// 2. Team channel message, groupChat message, and unknown Entra user run NO model and store NO content.
	for _, tc := range []struct {
		name string
		body string
	}{
		{
			name: "team channel",
			body: `{"type":"message","id":"act-ch","channelId":"msteams","serviceUrl":"` + entraAndConnector.URL + `","from":{"aadObjectId":"` + ownerAADID + `"},"conversation":{"id":"19:abc@thread.tacv2","conversationType":"channel","isGroup":true},"channelData":{"tenant":{"id":"` + tenantID + `"}},"text":"CHANNEL_NOISE_SECRET"}`,
		},
		{
			name: "group chat",
			body: `{"type":"message","id":"act-grp","channelId":"msteams","serviceUrl":"` + entraAndConnector.URL + `","from":{"aadObjectId":"` + ownerAADID + `"},"conversation":{"id":"19:grp@thread.v2","conversationType":"groupChat","isGroup":true},"channelData":{"tenant":{"id":"` + tenantID + `"}},"text":"GROUP_NOISE_SECRET"}`,
		},
		{
			name: "unknown tenant user",
			body: `{"type":"message","id":"act-stranger","channelId":"msteams","serviceUrl":"` + entraAndConnector.URL + `","from":{"aadObjectId":"99999999-9999-9999-9999-999999999999"},"conversation":{"id":"` + personalConv + `","conversationType":"personal"},"channelData":{"tenant":{"id":"` + tenantID + `"}},"text":"STRANGER_USER_SECRET"}`,
		},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/webhooks/teams", strings.NewReader(tc.body))
		req.Header.Set("Authorization", "Bearer "+validJWT)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d %s", tc.name, rec.Code, rec.Body.String())
		}
	}

	var runCount, msgCount int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM agent_runs`).Scan(&runCount); err != nil || runCount != 0 {
		t.Fatalf("expected 0 runs from install/channel/group/stranger, got %d", runCount)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE content LIKE '%SECRET%'`).Scan(&msgCount); err != nil || msgCount != 0 {
		t.Fatalf("expected 0 stored messages from noise, got %d", msgCount)
	}

	// 3. Missing JWT is refused 401.
	personalBody := []byte(`{"type":"message","id":"act-owner-1","channelId":"msteams","serviceUrl":"` + entraAndConnector.URL + `","from":{"aadObjectId":"` + ownerAADID + `"},"conversation":{"id":"` + personalConv + `","conversationType":"personal"},"channelData":{"tenant":{"id":"` + tenantID + `"}},"text":"Hello Turing from Teams"}`)
	recNoAuth := httptest.NewRecorder()
	handler.ServeHTTP(recNoAuth, httptest.NewRequest(http.MethodPost, "/webhooks/teams", bytes.NewReader(personalBody)))
	if recNoAuth.Code != http.StatusUnauthorized {
		t.Fatalf("missing JWT = %d, want 401", recNoAuth.Code)
	}

	// 4. Valid bound 1:1 personal DM enqueues once, deduplicates retries, and pins serviceUrl!
	for range 2 {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/webhooks/teams", bytes.NewReader(personalBody))
		req.Header.Set("Authorization", "Bearer "+validJWT)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("valid Teams DM = %d %s", rec.Code, rec.Body.String())
		}
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM agent_runs`).Scan(&runCount); err != nil || runCount != 1 {
		t.Fatalf("expected 1 run after duplicate activity, got %d", runCount)
	}

	binding, err := repo.GetChannelBinding(ctx, created.GetBindingId())
	if err != nil {
		t.Fatal(err)
	}
	if gotURL := pinnedServiceURLFromScope(binding.ScopeSnapshotJSON); gotURL != entraAndConnector.URL {
		t.Fatalf("pinned serviceUrl = %q, want %q", gotURL, entraAndConnector.URL)
	}

	// 5. Outbound delivery fetches single-tenant Entra OAuth token, caches it, and sends to pinned serviceUrl.
	d1, err := srv.EnqueueDeliverable(ctx, binding, "", "turn:t1", "sub-t1", repository.ChannelDeliveryReasonTurnReply, 1, "Teams reply 1")
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.DeliverPendingOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if gotAuth, _ := sawBearer.Load().(string); gotAuth != "Bearer entra-access-tok-xyz" {
		t.Fatalf("Bot Connector Authorization = %q, want Bearer entra-access-tok-xyz", gotAuth)
	}
	if tokenCalls.Load() != 1 {
		t.Fatalf("Entra token calls = %d, want 1", tokenCalls.Load())
	}
	deliveries, _ := repo.ListChannelDeliveries(ctx, binding.BindingID, 10)
	if len(deliveries) != 1 || deliveries[0].DeliveryID != d1.DeliveryID || deliveries[0].Status != repository.ChannelDeliveryStatusSent || deliveries[0].PlatformMessageID != "teams-act-out-1" {
		t.Fatalf("d1 after send = %+v", deliveries)
	}

	// 6. Crash mid-send (HTTP 500 after write) -> UNCERTAIN; token reused from cache!
	sendMode.Store(1)
	d2, err := srv.EnqueueDeliverable(ctx, binding, "", "turn:t2", "sub-t2", repository.ChannelDeliveryReasonTurnReply, 1, "Teams uncertain reply")
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.DeliverPendingOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if tokenCalls.Load() != 1 {
		t.Fatalf("expected cached Entra token reuse, got %d token calls", tokenCalls.Load())
	}
	deliveries, _ = repo.ListChannelDeliveries(ctx, binding.BindingID, 10)
	foundUncertain := false
	for _, item := range deliveries {
		if item.DeliveryID == d2.DeliveryID && item.Status == repository.ChannelDeliveryStatusUncertain {
			foundUncertain = true
		}
	}
	if !foundUncertain {
		t.Fatalf("expected d2 UNCERTAIN, got %+v", deliveries)
	}

	// 7. Typed gone (ConversationNotFound) -> content-free GONE.
	sendMode.Store(2)
	d3, err := srv.EnqueueDeliverable(ctx, binding, "", "turn:t3", "sub-t3", repository.ChannelDeliveryReasonTurnReply, 1, "Gone secret prose")
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.DeliverPendingOnce(ctx); err != nil {
		t.Fatal(err)
	}
	deliveries, _ = repo.ListChannelDeliveries(ctx, binding.BindingID, 10)
	foundGone := false
	for _, item := range deliveries {
		if item.DeliveryID == d3.DeliveryID && item.Status == repository.ChannelDeliveryStatusGone && item.PayloadText == "" && item.TerminalReasonCode == "teams_conversation_not_found" {
			foundGone = true
		}
	}
	if !foundGone {
		t.Fatalf("expected d3 content-free GONE, got %+v", deliveries)
	}
}

func TestTeamsAdaptiveCardLimitsAndProductionServiceURLPinning(t *testing.T) {
	// Valid read-only Adaptive Card passes.
	okCard := []byte(`{"type":"AdaptiveCard","version":"1.5","body":[{"type":"TextBlock","text":"Result ready in Turing."}]}`)
	if err := ValidateAdaptiveCardPayload(okCard); err != nil {
		t.Fatalf("valid card rejected: %v", err)
	}
	// Interactive Action.Submit / Action.Execute refused (approvals stay in native app).
	interactiveCard := []byte(`{"type":"AdaptiveCard","version":"1.5","actions":[{"type":"Action.Submit","title":"Approve"}]}`)
	if err := ValidateAdaptiveCardPayload(interactiveCard); err == nil {
		t.Fatal("expected Action.Submit card to be refused")
	}
	// Oversized (>28 KiB) Adaptive Card refused.
	huge := []byte(`{"type":"AdaptiveCard","body":[{"type":"TextBlock","text":"` + strings.Repeat("x", MaxTeamsAdaptiveCardBytes+10) + `"}]}`)
	if err := ValidateAdaptiveCardPayload(huge); err == nil {
		t.Fatal("expected oversized Adaptive Card to be refused")
	}

	// Production adapter rejects attacker-controlled serviceUrl and builds a
	// real non-nil RS256 Teams JWT verifier by default.
	adapter := NewAdapter(nil, nil, nil, Options{})
	if adapter.jwtVerifier == nil {
		t.Fatal("expected production NewAdapter(Options{}) to wire a default RS256 Teams JWT verifier")
	}
	if _, err := adapter.validateServiceURL("https://evil.example.com/"); err == nil {
		t.Fatal("expected untrusted serviceUrl to be refused")
	}
	if got, err := adapter.validateServiceURL("https://smba.trafficmanager.net/amer/"); err != nil || got != "https://smba.trafficmanager.net/amer" {
		t.Fatalf("trusted serviceUrl = (%q, %v)", got, err)
	}
}

func TestTeamsFailClosedNilVerifierUnpinnedWakeAndTokenEviction(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	nowFn := func() time.Time { return now }

	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	repo := repository.New(database)
	sealer, err := secretbox.New(make([]byte, secretbox.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	srv := channels.New(repo, sealer, events.NewBus(16), nil, audit.New(repo), channels.Options{Now: nowFn})

	// 1. Fail closed 503 if jwtVerifier is nil (even in test mode).
	nilVerifierAdapter := NewAdapter(repo, sealer, channels.NewInternalServer(srv), Options{
		AllowInsecureEndpointsForTest: true,
		JWTVerifier:                   nil,
	})
	rec503 := httptest.NewRecorder()
	nilVerifierAdapter.WebhookHandler().ServeHTTP(rec503, httptest.NewRequest(http.MethodPost, "/webhooks/teams", strings.NewReader(`{}`)))
	if rec503.Code != http.StatusServiceUnavailable {
		t.Fatalf("nil jwtVerifier status = %d, want 503", rec503.Code)
	}

	const (
		tenantID     = "11111111-1111-1111-1111-111111111111"
		ownerAADID   = "22222222-2222-2222-2222-222222222222"
		personalConv = "a:1unpinned-dm"
		botAppID     = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
		clientSecret = "entra-secret-test-999"
	)
	created, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TEAMS,
		DisplayName:         "Unpinned Teams DM",
		WorkspaceId:         tenantID,
		OwnerUserId:         ownerAADID,
		DmChannelId:         personalConv,
		AppToken:            botAppID,
		BotToken:            clientSecret,
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	var tokenFetches atomic.Int32
	var connectorStatus atomic.Int32 // 0=201, 401=unauth, 429=rate, 403=forbidden
	var rejectToken atomic.Bool
	mockSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/oauth2/v2.0/token") {
			tokenFetches.Add(1)
			if rejectToken.Load() {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"tok-fresh","expires_in":3600}`))
			return
		}
		switch connectorStatus.Load() {
		case 401:
			w.WriteHeader(http.StatusUnauthorized)
		case 429:
			w.Header().Set("Retry-After", "5")
			w.WriteHeader(http.StatusTooManyRequests)
		case 403:
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":{"code":"Forbidden","message":"denied"}}`))
		default:
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"act-sent-after-pin"}`))
		}
	}))
	t.Cleanup(mockSrv.Close)

	rsaPriv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	jwtVerifier, err := blindrelay.NewRS256TeamsJWTVerifier(blindrelay.RS256TeamsJWTVerifierOptions{
		Keys:                         &blindrelay.StaticTeamsJWKSSource{Keys: map[string]*rsa.PublicKey{"teams-kid-1": &rsaPriv.PublicKey}},
		AllowUncheckedServiceURLTest: true,
		Now:                          nowFn,
	})
	if err != nil {
		t.Fatal(err)
	}
	adapter := NewAdapter(repo, sealer, channels.NewInternalServer(srv), Options{
		TokenBaseURL:                  mockSrv.URL,
		HTTPClient:                    mockSrv.Client(),
		JWTVerifier:                   jwtVerifier,
		AllowInsecureEndpointsForTest: true,
		DeliveryLease:                 5 * time.Second,
		Now:                           nowFn,
	})

	binding, err := repo.GetChannelBinding(ctx, created.GetBindingId())
	if err != nil {
		t.Fatal(err)
	}

	// 2. Unpinned serviceUrl defers cleanly (60s backoff) without hitting Entra or Bot Connector.
	d, err := srv.EnqueueDeliverable(ctx, binding, "", "rem:unpinned", "sub-1", repository.ChannelDeliveryReasonDueReminder, 1, "Waiting for pin")
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.DeliverPendingOnce(ctx); err != nil {
		t.Fatal(err)
	}
	list, _ := repo.ListChannelDeliveries(ctx, binding.BindingID, 5)
	if len(list) != 1 || list[0].Status != repository.ChannelDeliveryStatusDeferred || tokenFetches.Load() != 0 {
		t.Fatalf("expected deferred unpinned delivery with 0 token fetches, got list=%+v fetches=%d", list, tokenFetches.Load())
	}

	// 3. Verified personal DM pins serviceUrl AND immediately wakes the deferred delivery (without waiting 60s)!
	dmBody := []byte(`{"type":"message","id":"act-pin","channelId":"msteams","serviceUrl":"` + mockSrv.URL + `","from":{"aadObjectId":"` + ownerAADID + `"},"conversation":{"id":"` + personalConv + `","conversationType":"personal"},"channelData":{"tenant":{"id":"` + tenantID + `"}},"text":"Pin my serviceUrl"}`)
	dmReq := httptest.NewRequest(http.MethodPost, "/webhooks/teams", bytes.NewReader(dmBody))
	dmReq.Header.Set("Authorization", "Bearer "+signTeamsTestJWT(t, rsaPriv, botAppID, mockSrv.URL, now.Add(10*time.Minute)))
	adapter.WebhookHandler().ServeHTTP(httptest.NewRecorder(), dmReq)

	if err := adapter.DeliverPendingOnce(ctx); err != nil {
		t.Fatal(err)
	}
	list, _ = repo.ListChannelDeliveries(ctx, binding.BindingID, 5)
	if len(list) != 1 || list[0].DeliveryID != d.DeliveryID || list[0].Status != repository.ChannelDeliveryStatusSent {
		t.Fatalf("expected deferred delivery to send immediately after pinning serviceUrl, got %+v", list)
	}

	// 4. Connector 401 evicts cached Entra token -> next attempt re-fetches from Entra!
	connectorStatus.Store(401)
	binding, _ = repo.GetChannelBinding(ctx, binding.BindingID)
	d2, _ := srv.EnqueueDeliverable(ctx, binding, "", "turn:evict", "sub-2", repository.ChannelDeliveryReasonTurnReply, 1, "Trigger 401")
	_ = adapter.DeliverPendingOnce(ctx)
	connectorStatus.Store(0)
	now = now.Add(2 * time.Minute)
	_ = adapter.DeliverPendingOnce(ctx)
	if tokenFetches.Load() != 2 {
		t.Fatalf("expected 401 to evict cached token and trigger 2nd Entra fetch, got %d", tokenFetches.Load())
	}
	list, _ = repo.ListChannelDeliveries(ctx, binding.BindingID, 5)
	d2Sent := false
	for _, item := range list {
		if item.DeliveryID == d2.DeliveryID && item.Status == repository.ChannelDeliveryStatusSent {
			d2Sent = true
		}
	}
	if !d2Sent {
		t.Fatalf("expected d2 to send after token re-fetch, got %+v", list)
	}

	// 5. Verify 429, 403, rejected Entra credentials, and SendAdaptiveCard enforcement.
	connectorStatus.Store(429)
	if out := adapter.SendMessage(ctx, mockSrv.URL, "tok", personalConv, "hi"); out.Kind != turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED || out.ReasonCode != "http_429" {
		t.Fatalf("429 outcome = %+v", out)
	}
	connectorStatus.Store(403)
	if out := adapter.SendMessage(ctx, mockSrv.URL, "tok", personalConv, "hi"); out.Kind != turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED || out.ReasonCode != "http_403_forbidden" {
		t.Fatalf("403 outcome = %+v", out)
	}
	if out := adapter.SendAdaptiveCard(ctx, mockSrv.URL, "tok", personalConv, []byte(`{"type":"AdaptiveCard","actions":[{"type":"Action.Execute"}]}`)); out.ReasonCode != "invalid_adaptive_card" {
		t.Fatalf("interactive adaptive card outcome = %+v", out)
	}
	rejectToken.Store(true)
	adapter.evictToken(binding.BindingID)
	if _, err := adapter.getOrFetchEntraToken(ctx, binding.BindingID, binding.UpdatedAt, tenantID, botAppID, clientSecret); err != errEntraInvalidCredentials {
		t.Fatalf("rejected Entra credentials err = %v, want errEntraInvalidCredentials", err)
	}
}
