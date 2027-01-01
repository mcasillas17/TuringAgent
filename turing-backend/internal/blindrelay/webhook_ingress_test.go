package blindrelay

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
	"testing"
	"time"
)

func signTestTeamsJWT(t *testing.T, priv *rsa.PrivateKey, header map[string]any, claims map[string]any) string {
	t.Helper()
	hBytes, err := json.Marshal(header)
	if err != nil {
		t.Fatal(err)
	}
	cBytes, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	signingInput := base64.RawURLEncoding.EncodeToString(hBytes) + "." + base64.RawURLEncoding.EncodeToString(cBytes)
	digest := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestValidateWebhookRouteClosedAllowlist(t *testing.T) {
	for _, tc := range []struct {
		method string
		path   string
		wantOK bool
	}{
		{http.MethodPost, "/webhooks/whatsapp", true},
		{http.MethodPost, "/webhooks/teams", true},
		{http.MethodGet, "/webhooks/whatsapp", false},
		{http.MethodPost, "/webhooks/whatsapp?foo=bar", false},
		{http.MethodPost, "/webhooks/slack", false},
		{http.MethodPost, "/webhooks/../mcp", false},
		{http.MethodPost, "/webhooks/%2e%2e/mcp", false},
		{http.MethodPost, "/mcp", false},
	} {
		err := ValidateWebhookRoute(tc.method, tc.path)
		if (err == nil) != tc.wantOK {
			t.Errorf("ValidateWebhookRoute(%q, %q) err=%v, wantOK=%v", tc.method, tc.path, err, tc.wantOK)
		}
	}
}

func TestValidateTeamsServiceURLAllowlist(t *testing.T) {
	for _, tc := range []struct {
		raw    string
		wantOK bool
	}{
		{"https://smba.trafficmanager.net/amer/", true},
		{"https://smba.trafficmanager.net/emea", true},
		{"https://api.botframework.com/", true},
		{"https://directline.botframework.com/v3", true},
		{"https://state.botframework.azure.us/", true},
		{"https://state.botframework.azure.cn/", true},
		{"http://smba.trafficmanager.net/amer/", false},
		{"https://evil.trafficmanager.net/amer/", false},
		{"https://smba.trafficmanager.net.evil.com/", false},
		{"https://127.0.0.1/amer/", false},
		{"https://smba.trafficmanager.net:8443/amer/", false},
		{"https://user:pass@smba.trafficmanager.net/amer/", false},
		{"https://smba.trafficmanager.net/amer/?x=1", false},
		{"https://smba.trafficmanager.net/amer/../evil", false},
	} {
		_, err := ValidateTeamsServiceURL(tc.raw)
		if (err == nil) != tc.wantOK {
			t.Errorf("ValidateTeamsServiceURL(%q) err=%v, wantOK=%v", tc.raw, err, tc.wantOK)
		}
	}
}

func TestWebhookIngressWhatsAppAndTeamsZeroPlaintextReplayAndTTL(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	nowFn := func() time.Time { return now }

	hubID, err := GenerateIdentity("hub-home")
	if err != nil {
		t.Fatal(err)
	}
	ingressID, err := GenerateIdentity("edge-webhook-1")
	if err != nil {
		t.Fatal(err)
	}

	store, err := NewStore(StoreConfig{
		HubID:                     hubID.ID,
		HubSignPub:                hubID.SignPub,
		MaxQueueDepthPerRecipient: 16,
		MaxEnvelopeTTL:            5 * time.Minute,
		Now:                       nowFn,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RegisterPeer(ingressID.ID, ingressID.SignPub, nil); err != nil {
		t.Fatal(err)
	}
	relaySrv := httptest.NewServer(NewServer(store, ServerOptions{Now: nowFn}).Handler())
	t.Cleanup(relaySrv.Close)

	ingressClient, err := NewClient(ClientOptions{
		BaseURL:               relaySrv.URL,
		Identity:              ingressID,
		AllowInsecureLoopback: true,
		Now:                   nowFn,
	})
	if err != nil {
		t.Fatal(err)
	}
	hubClient, err := NewClient(ClientOptions{
		BaseURL:               relaySrv.URL,
		Identity:              hubID,
		AllowInsecureLoopback: true,
		Now:                   nowFn,
	})
	if err != nil {
		t.Fatal(err)
	}

	rsaPriv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	teamsAppID := "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	verifier, err := NewRS256TeamsJWTVerifier(RS256TeamsJWTVerifierOptions{
		Keys: &StaticTeamsJWKSSource{Keys: map[string]*rsa.PublicKey{"kid-1": &rsaPriv.PublicKey}},
		Now:  nowFn,
	})
	if err != nil {
		t.Fatal(err)
	}

	const waSecret = "meta-app-secret-very-secret-1234"
	const waVerify = "meta-verify-token-9876"

	ingress, err := NewWebhookIngress(WebhookIngressConfig{
		Client:              ingressClient,
		HubPub:              hubID.Public(),
		WhatsAppEnabled:     true,
		WhatsAppAppSecret:   waSecret,
		WhatsAppVerifyToken: waVerify,
		TeamsEnabled:        true,
		TeamsAppID:          teamsAppID,
		TeamsJWTVerifier:    verifier,
		EnvelopeTTL:         2 * time.Minute,
		Now:                 nowFn,
	})
	if err != nil {
		t.Fatal(err)
	}
	handler := ingress.Handler()

	// 1. WhatsApp GET hub.verify_token challenge handshake.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/webhooks/whatsapp?hub.mode=subscribe&hub.verify_token="+waVerify+"&hub.challenge=1158201444", nil)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "1158201444" {
		t.Fatalf("GET challenge = %d %q, want 200 1158201444", rec.Code, rec.Body.String())
	}
	recBad := httptest.NewRecorder()
	handler.ServeHTTP(recBad, httptest.NewRequest(http.MethodGet, "/webhooks/whatsapp?hub.mode=subscribe&hub.verify_token=wrong&hub.challenge=1158201444", nil))
	if recBad.Code != http.StatusForbidden {
		t.Fatalf("bad verify_token status = %d, want 403", recBad.Code)
	}

	// 2. WhatsApp POST rejects bad/missing signature without queuing anything.
	waSecretMessage := "SUPER_SENSITIVE_WHATSAPP_DM_PROSE_9911"
	waBody := []byte(`{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"messages","value":{"messaging_product":"whatsapp","metadata":{"phone_number_id":"106540352242922"},"messages":[{"from":"15551234567","id":"wamid.1","type":"text","text":{"body":"` + waSecretMessage + `"}}]}}]}]}`)
	recBadSig := httptest.NewRecorder()
	reqBadSig := httptest.NewRequest(http.MethodPost, "/webhooks/whatsapp", bytes.NewReader(waBody))
	reqBadSig.Header.Set("X-Hub-Signature-256", "sha256="+strings.Repeat("0", 64))
	handler.ServeHTTP(recBadSig, reqBadSig)
	if recBadSig.Code != http.StatusUnauthorized {
		t.Fatalf("bad WhatsApp sig = %d, want 401", recBadSig.Code)
	}
	if st := store.Status(); st.TotalQueuedEnvelopes != 0 {
		t.Fatalf("queued envelopes after bad sig = %d, want 0", st.TotalQueuedEnvelopes)
	}

	// 3. Valid WhatsApp POST is AEAD-sealed; relay holds zero plaintext!
	waSig := SignWhatsAppPayload(waSecret, waBody)
	recWA := httptest.NewRecorder()
	reqWA := httptest.NewRequest(http.MethodPost, "/webhooks/whatsapp", bytes.NewReader(waBody))
	reqWA.Header.Set("Content-Type", "application/json")
	reqWA.Header.Set("X-Hub-Signature-256", waSig)
	handler.ServeHTTP(recWA, reqWA)
	if recWA.Code != http.StatusOK {
		t.Fatalf("valid WhatsApp POST = %d %s", recWA.Code, recWA.Body.String())
	}

	// Replay of identical signed WhatsApp delivery is deduplicated at edge (queue stays 1).
	recWAReplay := httptest.NewRecorder()
	reqWAReplay := httptest.NewRequest(http.MethodPost, "/webhooks/whatsapp", bytes.NewReader(waBody))
	reqWAReplay.Header.Set("X-Hub-Signature-256", waSig)
	handler.ServeHTTP(recWAReplay, reqWAReplay)
	if recWAReplay.Code != http.StatusOK {
		t.Fatalf("WhatsApp replay = %d", recWAReplay.Code)
	}
	if st := store.Status(); st.TotalQueuedEnvelopes != 1 {
		t.Fatalf("queued envelopes after edge replay = %d, want 1", st.TotalQueuedEnvelopes)
	}

	// Prove blind relay has ZERO plaintext custody of the WhatsApp message!
	store.mu.Lock()
	rawQueued, _ := json.Marshal(store.queues[hubID.ID])
	store.mu.Unlock()
	if bytes.Contains(rawQueued, []byte(waSecretMessage)) || bytes.Contains(rawQueued, []byte("15551234567")) {
		t.Fatal("blind relay store leaked WhatsApp plaintext or phone number!")
	}

	// 4. Teams POST rejects missing/wrong-audience/expired/alg=none JWTs.
	teamsSecretMessage := "SUPER_SENSITIVE_TEAMS_DM_PROSE_7722"
	teamsBody := []byte(`{"type":"message","id":"act-1","channelId":"msteams","serviceUrl":"https://smba.trafficmanager.net/amer/","from":{"aadObjectId":"22222222-2222-2222-2222-222222222222"},"conversation":{"id":"a:1personal","conversationType":"personal"},"channelData":{"tenant":{"id":"11111111-1111-1111-1111-111111111111"}},"text":"` + teamsSecretMessage + `"}`)

	badAudJWT := signTestTeamsJWT(t, rsaPriv,
		map[string]any{"alg": "RS256", "kid": "kid-1"},
		map[string]any{
			"iss":        "https://api.botframework.com",
			"aud":        "wrong-app-id",
			"serviceurl": "https://smba.trafficmanager.net/amer/",
			"exp":        now.Add(10 * time.Minute).Unix(),
		},
	)
	recBadAud := httptest.NewRecorder()
	reqBadAud := httptest.NewRequest(http.MethodPost, "/webhooks/teams", bytes.NewReader(teamsBody))
	reqBadAud.Header.Set("Authorization", "Bearer "+badAudJWT)
	handler.ServeHTTP(recBadAud, reqBadAud)
	if recBadAud.Code != http.StatusUnauthorized {
		t.Fatalf("wrong Teams aud = %d, want 401", recBadAud.Code)
	}

	expiredJWT := signTestTeamsJWT(t, rsaPriv,
		map[string]any{"alg": "RS256", "kid": "kid-1"},
		map[string]any{
			"iss":        "https://api.botframework.com",
			"aud":        teamsAppID,
			"serviceurl": "https://smba.trafficmanager.net/amer/",
			"exp":        now.Add(-10 * time.Minute).Unix(),
		},
	)
	recExp := httptest.NewRecorder()
	reqExp := httptest.NewRequest(http.MethodPost, "/webhooks/teams", bytes.NewReader(teamsBody))
	reqExp.Header.Set("Authorization", "Bearer "+expiredJWT)
	handler.ServeHTTP(recExp, reqExp)
	if recExp.Code != http.StatusUnauthorized {
		t.Fatalf("expired Teams JWT = %d, want 401", recExp.Code)
	}

	// Valid Teams POST is sealed and queued; relay has zero plaintext!
	goodJWT := signTestTeamsJWT(t, rsaPriv,
		map[string]any{"alg": "RS256", "kid": "kid-1"},
		map[string]any{
			"iss":        "https://api.botframework.com",
			"aud":        teamsAppID,
			"serviceurl": "https://smba.trafficmanager.net/amer/",
			"exp":        now.Add(10 * time.Minute).Unix(),
		},
	)
	recTeams := httptest.NewRecorder()
	reqTeams := httptest.NewRequest(http.MethodPost, "/webhooks/teams", bytes.NewReader(teamsBody))
	reqTeams.Header.Set("Authorization", "Bearer "+goodJWT)
	handler.ServeHTTP(recTeams, reqTeams)
	if recTeams.Code != http.StatusOK {
		t.Fatalf("valid Teams POST = %d %s", recTeams.Code, recTeams.Body.String())
	}

	// 5. Home hub decrypts both envelopes cleanly and inspects verified TunnelRequests.
	msgs, err := hubClient.Receive(context.Background(), map[string]PublicIdentity{
		ingressID.ID: ingressID.Public(),
	}, 10)
	if err != nil {
		t.Fatalf("hubClient.Receive: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("received %d messages, want 2", len(msgs))
	}
	env0, err := DecodeTunnelEnvelope(msgs[0].Plaintext, DefaultMaxPayloadBytes)
	if err != nil || env0.Request.Target != TunnelTargetWebhook || env0.Request.Path != "/webhooks/whatsapp" {
		t.Fatalf("env0 = %+v err=%v", env0, err)
	}
	if !bytes.Contains(env0.Request.Body, []byte(waSecretMessage)) {
		t.Fatalf("decrypted WhatsApp payload missing body")
	}
	env1, err := DecodeTunnelEnvelope(msgs[1].Plaintext, DefaultMaxPayloadBytes)
	if err != nil || env1.Request.Target != TunnelTargetWebhook || env1.Request.Path != "/webhooks/teams" {
		t.Fatalf("env1 = %+v err=%v", env1, err)
	}
	if !bytes.Contains(env1.Request.Body, []byte(teamsSecretMessage)) {
		t.Fatalf("decrypted Teams payload missing body")
	}

	// 6. Expired webhook envelope is purged (never retained past TTL).
	waBody2 := []byte(`{"object":"whatsapp_business_account","entry":[{"id":"e2"}]}`)
	reqWA2 := httptest.NewRequest(http.MethodPost, "/webhooks/whatsapp", bytes.NewReader(waBody2))
	reqWA2.Header.Set("X-Hub-Signature-256", SignWhatsAppPayload(waSecret, waBody2))
	recWA2 := httptest.NewRecorder()
	handler.ServeHTTP(recWA2, reqWA2)
	if recWA2.Code != http.StatusOK {
		t.Fatalf("enqueue waBody2 = %d", recWA2.Code)
	}
	now = now.Add(3 * time.Minute)
	if purged := store.PurgeExpired(); purged != 1 {
		t.Fatalf("PurgeExpired = %d, want 1", purged)
	}
	if st := store.Status(); st.TotalQueuedEnvelopes != 0 || st.TotalQueuedBytes != 0 {
		t.Fatalf("expected 0 queued envelopes/bytes after TTL expiry, got %+v", st)
	}
}

func TestBotFrameworkJWKSSourceCachingRotationCooldownAndEndorsements(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	nowFn := func() time.Time { return now }

	key1, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	key2, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	var openIDHits, jwksHits int
	activeKey := key1
	activeKid := "kid-a"
	activeEndorsements := []string{"msteams"}
	failJWKS := false
	var srvURL string

	encodeBigInt := func(n []byte) string { return base64.RawURLEncoding.EncodeToString(n) }
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/openid":
			openIDHits++
			_ = json.NewEncoder(w).Encode(map[string]any{"jwks_uri": srvURL + "/jwks"})
		case "/jwks":
			jwksHits++
			if failJWKS {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			eBytes := []byte{0x01, 0x00, 0x01} // 65537
			_ = json.NewEncoder(w).Encode(map[string]any{
				"keys": []map[string]any{
					{
						"kty":          "RSA",
						"kid":          activeKid,
						"n":            encodeBigInt(activeKey.N.Bytes()),
						"e":            encodeBigInt(eBytes),
						"endorsements": activeEndorsements,
					},
				},
			})
		}
	}))
	t.Cleanup(srv.Close)
	srvURL = srv.URL

	jwks, err := NewBotFrameworkJWKSSource(BotFrameworkJWKSOptions{
		OpenIDConfigURL: srvURL + "/openid",
		HTTPClient:      srv.Client(),
		Now:             nowFn,
	})
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := NewRS256TeamsJWTVerifier(RS256TeamsJWTVerifierOptions{
		Keys: jwks,
		Now:  nowFn,
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. First verify fetches once; repeated verifies use cache (still 1 fetch).
	tok1 := signTestTeamsJWT(t, key1,
		map[string]any{"alg": "RS256", "kid": "kid-a"},
		map[string]any{
			"iss":        "https://api.botframework.com",
			"aud":        "app-1",
			"serviceurl": "https://smba.trafficmanager.net/amer/",
			"exp":        now.Add(10 * time.Minute).Unix(),
		},
	)
	for range 3 {
		if _, err := verifier.Verify(ctx, "Bearer "+tok1, "app-1", "https://smba.trafficmanager.net/amer/"); err != nil {
			t.Fatalf("valid JWT failed: %v", err)
		}
	}
	if jwksHits != 1 {
		t.Fatalf("jwksHits after 3 valid checks = %d, want 1", jwksHits)
	}

	// 2. Flood of 10 unauthenticated requests with random unknown kids triggers ZERO extra fetches during 30s cooldown!
	for i := range 10 {
		badKidTok := signTestTeamsJWT(t, key1,
			map[string]any{"alg": "RS256", "kid": "unknown-kid-" + string(rune('a'+i))},
			map[string]any{
				"iss":        "https://api.botframework.com",
				"aud":        "app-1",
				"serviceurl": "https://smba.trafficmanager.net/amer/",
				"exp":        now.Add(10 * time.Minute).Unix(),
			},
		)
		if _, err := verifier.Verify(ctx, "Bearer "+badKidTok, "app-1", "https://smba.trafficmanager.net/amer/"); err == nil {
			t.Fatalf("expected unknown kid %d to fail", i)
		}
	}
	if jwksHits != 1 {
		t.Fatalf("jwksHits after 10 random kids inside cooldown = %d, want 1", jwksHits)
	}

	// 3. After cooldown + key rotation to key2/kid-b, verify refreshes once and accepts key2.
	activeKey = key2
	activeKid = "kid-b"
	now = now.Add(minTeamsJWKSRefreshInterval + time.Second)
	tok2 := signTestTeamsJWT(t, key2,
		map[string]any{"alg": "RS256", "kid": "kid-b"},
		map[string]any{
			"iss":        "https://api.botframework.com",
			"aud":        "app-1",
			"serviceurl": "https://smba.trafficmanager.net/amer/",
			"exp":        now.Add(10 * time.Minute).Unix(),
		},
	)
	if _, err := verifier.Verify(ctx, "Bearer "+tok2, "app-1", "https://smba.trafficmanager.net/amer/"); err != nil {
		t.Fatalf("rotated key2 failed: %v", err)
	}
	if jwksHits != 2 {
		t.Fatalf("jwksHits after key rotation = %d, want 2", jwksHits)
	}

	// 4. Key without "msteams" endorsement (e.g. directline-only) is refused!
	activeEndorsements = []string{"directline"}
	activeKid = "kid-directline"
	now = now.Add(minTeamsJWKSRefreshInterval + time.Second)
	tokNoEndorse := signTestTeamsJWT(t, key2,
		map[string]any{"alg": "RS256", "kid": "kid-directline"},
		map[string]any{
			"iss":        "https://api.botframework.com",
			"aud":        "app-1",
			"serviceurl": "https://smba.trafficmanager.net/amer/",
			"exp":        now.Add(10 * time.Minute).Unix(),
		},
	)
	if _, err := verifier.Verify(ctx, "Bearer "+tokNoEndorse, "app-1", "https://smba.trafficmanager.net/amer/"); err == nil {
		t.Fatal("expected key without msteams endorsement to be refused")
	}

	// 5. Failed JWKS fetch also respects cooldown (does not hammer on repeated misses).
	failJWKS = true
	now = now.Add(minTeamsJWKSRefreshInterval + time.Second)
	hitsBeforeFail := jwksHits
	for range 5 {
		_, _ = jwks.KeyByID(ctx, "missing-after-fail", false)
	}
	if jwksHits != hitsBeforeFail+1 {
		t.Fatalf("failed JWKS fetches = %d, want exactly 1 during cooldown", jwksHits-hitsBeforeFail)
	}

	// 6. Non-HTTPS jwks_uri returned by an HTTPS OpenID discovery endpoint is refused.
	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"jwks_uri": "http://insecure.example.com/jwks"})
	}))
	t.Cleanup(tlsSrv.Close)
	httpsJWKS, err := NewBotFrameworkJWKSSource(BotFrameworkJWKSOptions{
		OpenIDConfigURL: tlsSrv.URL + "/openid",
		HTTPClient:      tlsSrv.Client(),
		Now:             nowFn,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := httpsJWKS.KeyByID(ctx, "kid-1", false); err == nil {
		t.Fatal("expected non-HTTPS jwks_uri to be refused")
	}
}

func TestRS256TeamsJWTVerifierRejectsAlgConfusionClaimsAndServiceURL(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	otherPriv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := NewRS256TeamsJWTVerifier(RS256TeamsJWTVerifierOptions{
		Keys: &StaticTeamsJWKSSource{Keys: map[string]*rsa.PublicKey{"k1": &priv.PublicKey}},
		Now:  func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}

	const appID = "app-123"
	const goodSvc = "https://smba.trafficmanager.net/amer/"

	cases := []struct {
		name       string
		authHeader string
	}{
		{"missing header", ""},
		{"non-bearer", "Basic abc"},
		{"alg=none", "Bearer " + signTestTeamsJWT(t, priv, map[string]any{"alg": "none", "kid": "k1"}, map[string]any{"iss": "https://api.botframework.com", "aud": appID, "serviceurl": goodSvc, "exp": now.Add(time.Hour).Unix()})},
		{"alg=HS256", "Bearer " + signTestTeamsJWT(t, priv, map[string]any{"alg": "HS256", "kid": "k1"}, map[string]any{"iss": "https://api.botframework.com", "aud": appID, "serviceurl": goodSvc, "exp": now.Add(time.Hour).Unix()})},
		{"wrong signing key", "Bearer " + signTestTeamsJWT(t, otherPriv, map[string]any{"alg": "RS256", "kid": "k1"}, map[string]any{"iss": "https://api.botframework.com", "aud": appID, "serviceurl": goodSvc, "exp": now.Add(time.Hour).Unix()})},
		{"untrusted issuer", "Bearer " + signTestTeamsJWT(t, priv, map[string]any{"alg": "RS256", "kid": "k1"}, map[string]any{"iss": "https://evil.example.com", "aud": appID, "serviceurl": goodSvc, "exp": now.Add(time.Hour).Unix()})},
		{"future nbf", "Bearer " + signTestTeamsJWT(t, priv, map[string]any{"alg": "RS256", "kid": "k1"}, map[string]any{"iss": "https://api.botframework.com", "aud": appID, "serviceurl": goodSvc, "nbf": now.Add(time.Hour).Unix(), "exp": now.Add(2 * time.Hour).Unix()})},
		{"missing serviceurl claim", "Bearer " + signTestTeamsJWT(t, priv, map[string]any{"alg": "RS256", "kid": "k1"}, map[string]any{"iss": "https://api.botframework.com", "aud": appID, "exp": now.Add(time.Hour).Unix()})},
		{"mismatched serviceurl claim", "Bearer " + signTestTeamsJWT(t, priv, map[string]any{"alg": "RS256", "kid": "k1"}, map[string]any{"iss": "https://api.botframework.com", "aud": appID, "serviceurl": "https://smba.trafficmanager.net/emea/", "exp": now.Add(time.Hour).Unix()})},
	}
	for _, tc := range cases {
		if _, err := verifier.Verify(ctx, tc.authHeader, appID, goodSvc); err == nil {
			t.Errorf("%s: expected rejection, got nil", tc.name)
		}
	}
}

func TestWebhookIngressEdgeRetryAfterRelayOutage(t *testing.T) {
	hubID, err := GenerateIdentity("hub-retry")
	if err != nil {
		t.Fatal(err)
	}
	edgeID, err := GenerateIdentity("edge-retry")
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(StoreConfig{HubID: hubID.ID, HubSignPub: hubID.SignPub})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RegisterPeer(edgeID.ID, edgeID.SignPub, nil); err != nil {
		t.Fatal(err)
	}
	realHandler := NewServer(store, ServerOptions{}).Handler()

	failFirst := true
	relaySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failFirst {
			failFirst = false
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"temporary_outage"}`))
			return
		}
		realHandler.ServeHTTP(w, r)
	}))
	t.Cleanup(relaySrv.Close)

	edgeClient, err := NewClient(ClientOptions{
		BaseURL:               relaySrv.URL,
		Identity:              edgeID,
		AllowInsecureLoopback: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	const waSecret = "retry-secret-123456"
	ingress, err := NewWebhookIngress(WebhookIngressConfig{
		Client:              edgeClient,
		HubPub:              hubID.Public(),
		WhatsAppEnabled:     true,
		WhatsAppAppSecret:   waSecret,
		WhatsAppVerifyToken: "verify-123",
	})
	if err != nil {
		t.Fatal(err)
	}

	body := []byte(`{"object":"whatsapp_business_account","entry":[{"id":"retry-1"}]}`)
	sig := SignWhatsAppPayload(waSecret, body)

	// First attempt hits relay 503 -> returns 503 and forgets replay key.
	rec1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodPost, "/webhooks/whatsapp", bytes.NewReader(body))
	req1.Header.Set("X-Hub-Signature-256", sig)
	ingress.Handler().ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusServiceUnavailable {
		t.Fatalf("first attempt = %d, want 503", rec1.Code)
	}

	// Vendor retries identical signed body -> now succeeds and queues 1 envelope!
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/webhooks/whatsapp", bytes.NewReader(body))
	req2.Header.Set("X-Hub-Signature-256", sig)
	ingress.Handler().ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("retry attempt = %d, want 200", rec2.Code)
	}
	if st := store.Status(); st.TotalQueuedEnvelopes != 1 {
		t.Fatalf("queued envelopes after retry = %d, want 1", st.TotalQueuedEnvelopes)
	}
}
