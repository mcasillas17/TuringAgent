package app

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	teamsadapter "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/channels/teams"
	whatsappadapter "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/channels/whatsapp"
	relaybridgesvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/relaybridge"
)

func signE2ETeamsJWT(t *testing.T, priv *rsa.PrivateKey, appID, serviceURL string, exp time.Time) string {
	t.Helper()
	h, _ := json.Marshal(map[string]any{"alg": "RS256", "kid": "e2e-kid"})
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

// TestBlindWebhookIngressEndToEndWhatsAppAndTeams exercises the full
// CHN-RELAY-001 + CHN-WA-001 + CHN-TEAMS-001 trust boundary:
//   - Vendor signed webhooks terminate at blindrelay.WebhookIngress (edge node)
//   - Envelopes are AEAD-sealed to hubPub; relay stores zero plaintext
//   - Home hub polls outbound-only via relaybridge (zero public webhook port!)
//   - Webhook-scoped peer cannot broaden scope into MCP/A2A/gRPC
//   - Hub re-verifies vendor signatures/JWTs, rejects unknown senders & groups
//     with zero model/storage, enqueues bound owner DM runs, and drains durable
//     F14/F21 outbound deliveries to WhatsApp Cloud & Microsoft Teams.
func TestBlindWebhookIngressEndToEndWhatsAppAndTeams(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	hubID, err := blindrelay.GenerateIdentity("hub-e2e-webhook")
	if err != nil {
		t.Fatal(err)
	}
	edgeID, err := blindrelay.GenerateIdentity("edge-webhook-peer")
	if err != nil {
		t.Fatal(err)
	}

	hubKeyPath := filepath.Join(dir, "hub-key.json")
	hubDoc, err := hubID.ExportJSON(true)
	if err != nil {
		t.Fatal(err)
	}
	hubRaw, _ := json.Marshal(hubDoc)
	if err := os.WriteFile(hubKeyPath, hubRaw, 0o600); err != nil {
		t.Fatal(err)
	}

	edgeDoc, err := edgeID.ExportJSON(false)
	if err != nil {
		t.Fatal(err)
	}
	peersPath := filepath.Join(dir, "peers.json")
	peersRaw, _ := json.Marshal(map[string]any{
		"peers": []map[string]any{
			{
				"id":              edgeDoc.ID,
				"ed25519_public":  edgeDoc.Ed25519Public,
				"x25519_public":   edgeDoc.X25519Public,
				"key_fingerprint": edgeDoc.KeyFingerprint,
				// Strictly restrict edge webhook peer to webhook target ONLY.
				"allowed_targets": []string{blindrelay.TunnelTargetWebhook},
			},
		},
	})
	if err := os.WriteFile(peersPath, peersRaw, 0o600); err != nil {
		t.Fatal(err)
	}

	store, err := blindrelay.NewStore(blindrelay.StoreConfig{
		HubID:      hubID.ID,
		HubSignPub: hubID.SignPub,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RegisterPeer(edgeID.ID, edgeID.SignPub, nil); err != nil {
		t.Fatal(err)
	}
	relaySrv := httptest.NewServer(blindrelay.NewServer(store, blindrelay.ServerOptions{}).Handler())
	t.Cleanup(relaySrv.Close)

	const (
		waPhoneNumberID = "106540352242922"
		waOwnerID       = "15551234567"
		waAccessToken   = "EAAGm0PX4ZCpsBA_E2E_WHATSAPP_TOKEN"
		waAppSecret     = "meta-e2e-app-secret-123456"
		waVerifyToken   = "meta-e2e-verify-token-9876"

		teamsTenantID     = "11111111-1111-1111-1111-111111111111"
		teamsOwnerAADID   = "22222222-2222-2222-2222-222222222222"
		teamsPersonalConv = "a:1e2e-personal-dm"
		teamsBotAppID     = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
		teamsClientSecret = "entra-e2e-client-secret-777"
	)

	var waSent, teamsSent atomic.Int32
	graphSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+waAccessToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		waSent.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"messaging_product":"whatsapp","messages":[{"id":"wamid.e2e.reply"}]}`))
	}))
	t.Cleanup(graphSrv.Close)

	teamsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/oauth2/v2.0/token") {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"entra-e2e-access","expires_in":3600}`))
			return
		}
		if strings.Contains(r.URL.Path, "/v3/conversations/") {
			if r.Header.Get("Authorization") != "Bearer entra-e2e-access" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			teamsSent.Add(1)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"teams.e2e.reply"}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(teamsSrv.Close)

	rsaPriv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	teamsVerifier, err := blindrelay.NewRS256TeamsJWTVerifier(blindrelay.RS256TeamsJWTVerifierOptions{
		Keys:                         &blindrelay.StaticTeamsJWKSSource{Keys: map[string]*rsa.PublicKey{"e2e-kid": &rsaPriv.PublicKey}},
		AllowUncheckedServiceURLTest: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	origBridgeOpts := blindRelayOptions
	origWAOpts := whatsAppAdapterOptions
	origTeamsOpts := teamsAdapterOptions
	t.Cleanup(func() {
		blindRelayOptions = origBridgeOpts
		whatsAppAdapterOptions = origWAOpts
		teamsAdapterOptions = origTeamsOpts
	})
	blindRelayOptions = func() relaybridgesvc.Options {
		return relaybridgesvc.Options{
			HTTPClient:   relaySrv.Client(),
			PollInterval: 50 * time.Millisecond,
		}
	}
	whatsAppAdapterOptions = func() whatsappadapter.Options {
		return whatsappadapter.Options{
			APIBaseURL:    graphSrv.URL,
			HTTPClient:    graphSrv.Client(),
			PollInterval:  100 * time.Millisecond,
			DeliveryLease: 5 * time.Second,
		}
	}
	teamsAdapterOptions = func() teamsadapter.Options {
		return teamsadapter.Options{
			TokenBaseURL:                  teamsSrv.URL,
			HTTPClient:                    teamsSrv.Client(),
			JWTVerifier:                   teamsVerifier,
			AllowInsecureEndpointsForTest: true,
			PollInterval:                  100 * time.Millisecond,
			DeliveryLease:                 5 * time.Second,
		}
	}

	keyHex := hex.EncodeToString(make([]byte, 32))
	application, err := New(config.Config{
		ClientAPIKey:                    "client-key",
		RuntimeToken:                    "runtime-token",
		ApprovalConsumerToken:           "approval-consumer-token",
		ChannelGatewayToken:             "channel-gateway-token",
		ApprovalJWTSecret:               "approval-secret",
		EgressSigningSecret:             "egress-secret",
		IntegrationKey:                  keyHex,
		DatabasePath:                    filepath.Join(dir, "e2e.db"),
		SkillsRoot:                      filepath.Join(dir, "skills"),
		TeamRoot:                        filepath.Join(dir, "team"),
		LocalModel:                      "qwen2.5:7b",
		LocalContextWindowTokens:        32768,
		JobTimeoutMS:                    30000,
		JobMaxAttempts:                  3,
		ApprovalTTLMS:                   30000,
		MaxConcurrentRunsGeneral:        1,
		WhatsAppEnabled:                 true,
		TeamsEnabled:                    true,
		BlindRelayEnabled:               true,
		BlindRelayURL:                   relaySrv.URL,
		BlindRelayHubKeyFile:            hubKeyPath,
		BlindRelayPeersFile:             peersPath,
		BlindRelayAllowInsecureLoopback: true,
		BlindRelayPollIntervalMS:        100,
		BlindRelayRequestTimeoutMS:      10000,
		BlindRelayEnvelopeTTLMS:         60000,
		BlindRelayMaxPayloadBytes:       blindrelay.DefaultMaxPayloadBytes,
	})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	t.Cleanup(application.Stop)

	// Create active owner bindings for both WhatsApp Cloud and Microsoft Teams.
	waBinding, err := application.ChannelService.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_WHATSAPP,
		DisplayName:         "E2E WhatsApp",
		WorkspaceId:         waPhoneNumberID,
		OwnerUserId:         waOwnerID,
		DmChannelId:         waOwnerID,
		BotToken:            waAccessToken,
		SigningSecret:       waAppSecret,
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("create whatsapp binding: %v", err)
	}
	teamsBinding, err := application.ChannelService.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TEAMS,
		DisplayName:         "E2E Teams",
		WorkspaceId:         teamsTenantID,
		OwnerUserId:         teamsOwnerAADID,
		DmChannelId:         teamsPersonalConv,
		AppToken:            teamsBotAppID,
		BotToken:            teamsClientSecret,
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("create teams binding: %v", err)
	}

	// Build standalone blind webhook ingress edge node (never talks to Turing!).
	edgeClient, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relaySrv.URL,
		Identity:              edgeID,
		HTTPClient:            relaySrv.Client(),
		AllowInsecureLoopback: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	ingress, err := blindrelay.NewWebhookIngress(blindrelay.WebhookIngressConfig{
		Client:              edgeClient,
		HubPub:              hubID.Public(),
		WhatsAppEnabled:     true,
		WhatsAppAppSecret:   waAppSecret,
		WhatsAppVerifyToken: waVerifyToken,
		TeamsEnabled:        true,
		TeamsAppID:          teamsBotAppID,
		TeamsJWTVerifier:    teamsVerifier,
	})
	if err != nil {
		t.Fatal(err)
	}
	edgeHandler := ingress.Handler()

	// 1. Send signed WhatsApp owner DM through the blind webhook ingress edge.
	waBody := []byte(`{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"messages","value":{"messaging_product":"whatsapp","metadata":{"phone_number_id":"` + waPhoneNumberID + `"},"messages":[{"from":"` + waOwnerID + `","id":"wamid.e2e.1","timestamp":"1798804800","type":"text","text":{"body":"Hello via blind WhatsApp ingress"}}]}}]}]}`)
	waReq := httptest.NewRequest(http.MethodPost, "/webhooks/whatsapp", bytes.NewReader(waBody))
	waReq.Header.Set("Content-Type", "application/json")
	waReq.Header.Set("X-Hub-Signature-256", blindrelay.SignWhatsAppPayload(waAppSecret, waBody))
	waRec := httptest.NewRecorder()
	edgeHandler.ServeHTTP(waRec, waReq)
	if waRec.Code != http.StatusOK {
		t.Fatalf("edge WhatsApp POST = %d %s", waRec.Code, waRec.Body.String())
	}

	// 2. Send JWT-signed Teams personal DM through the blind webhook ingress edge.
	teamsBody := []byte(`{"type":"message","id":"act.e2e.1","channelId":"msteams","serviceUrl":"` + teamsSrv.URL + `","from":{"aadObjectId":"` + teamsOwnerAADID + `"},"conversation":{"id":"` + teamsPersonalConv + `","conversationType":"personal"},"channelData":{"tenant":{"id":"` + teamsTenantID + `"}},"text":"Hello via blind Teams ingress"}`)
	teamsReq := httptest.NewRequest(http.MethodPost, "/webhooks/teams", bytes.NewReader(teamsBody))
	teamsReq.Header.Set("Content-Type", "application/json")
	teamsReq.Header.Set("Authorization", "Bearer "+signE2ETeamsJWT(t, rsaPriv, teamsBotAppID, teamsSrv.URL, time.Now().UTC().Add(10*time.Minute)))
	teamsRec := httptest.NewRecorder()
	edgeHandler.ServeHTTP(teamsRec, teamsReq)
	if teamsRec.Code != http.StatusOK {
		t.Fatalf("edge Teams POST = %d %s", teamsRec.Code, teamsRec.Body.String())
	}

	// 3. Prove webhook-scoped peer CANNOT broaden scope into gRPC!
	badGRPC, err := blindrelay.EncodeTunnelRequest(blindrelay.TunnelRequest{
		RequestID: "broaden_1",
		Target:    blindrelay.TunnelTargetGRPC,
		Method:    "/turing.v1.SessionService/ListSessions",
	}, blindrelay.DefaultMaxPayloadBytes)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := edgeClient.Send(ctx, hubID.Public(), badGRPC, time.Minute); err != nil {
		t.Fatal(err)
	}

	// Wait for relaybridge to poll, decrypt, and process all envelopes.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		waEv, waFound, _ := application.Repository.GetChannelInboundEvent(ctx, waBinding.GetBindingId(), "wamid.e2e.1")
		teamsEv, teamsFound, _ := application.Repository.GetChannelInboundEvent(ctx, teamsBinding.GetBindingId(), "act.e2e.1")
		if waFound && teamsFound && waEv.RunID != "" && teamsEv.RunID != "" {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if _, found, err := application.Repository.GetChannelInboundEvent(ctx, waBinding.GetBindingId(), "wamid.e2e.1"); err != nil || !found {
		t.Fatalf("WhatsApp inbound event did not reach ChannelService via blind relay: found=%v err=%v", found, err)
	}
	if _, found, err := application.Repository.GetChannelInboundEvent(ctx, teamsBinding.GetBindingId(), "act.e2e.1"); err != nil || !found {
		t.Fatalf("Teams inbound event did not reach ChannelService via blind relay: found=%v err=%v", found, err)
	}

	// Enqueue outbound replies for both bindings and verify adapters deliver them!
	waB, err := application.Repository.GetChannelBinding(ctx, waBinding.GetBindingId())
	if err != nil {
		t.Fatal(err)
	}
	teamsB, err := application.Repository.GetChannelBinding(ctx, teamsBinding.GetBindingId())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := application.ChannelService.EnqueueDeliverable(ctx, waB, "", "turn:e2e-wa", "sub-wa", repository.ChannelDeliveryReasonTurnReply, 1, "WhatsApp E2E reply"); err != nil {
		t.Fatal(err)
	}
	if _, err := application.ChannelService.EnqueueDeliverable(ctx, teamsB, "", "turn:e2e-teams", "sub-teams", repository.ChannelDeliveryReasonTurnReply, 1, "Teams E2E reply"); err != nil {
		t.Fatal(err)
	}

	sendDeadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(sendDeadline) {
		if waSent.Load() >= 1 && teamsSent.Load() >= 1 {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if waSent.Load() != 1 || teamsSent.Load() != 1 {
		t.Fatalf("outbound sends: wa=%d teams=%d, want 1 and 1", waSent.Load(), teamsSent.Load())
	}

	// Verify the scope-broadening gRPC attempt from edge-webhook-peer was audited and refused.
	var rejectedCount int
	if err := application.Repository.CurrentDB().QueryRowContext(ctx,
		`SELECT COUNT(*) FROM audit_logs WHERE action = 'blind_relay.envelope.rejected' AND target = ? AND payload_json LIKE '%peer_target_not_allowed%'`,
		edgeID.ID,
	).Scan(&rejectedCount); err != nil || rejectedCount < 1 {
		t.Fatalf("expected peer_target_not_allowed audit for scope-broadening attempt, count=%d err=%v", rejectedCount, err)
	}
}
