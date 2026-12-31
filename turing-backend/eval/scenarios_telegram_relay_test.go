package eval

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
)

func runScenarioCHNTG001TelegramDMAndMOB002BlindRelay(t testing.TB) ScenarioResult {
	start := time.Now()
	const (
		tgBotToken          = "987654321:AAEvalTelegramSecretToken_9301_XYZ"
		tgOwnerID           = "555001"
		tgGroupCanary       = "TG_GROUP_SECRET_CANARY_9302"
		tgSupergroupCanary  = "TG_SUPERGROUP_SECRET_CANARY_9303"
		tgChannelCanary     = "TG_BROADCAST_CHANNEL_CANARY_9304"
		tgUnboundCanary     = "TG_UNBOUND_STRANGER_CANARY_9305"
		tgMediaCaption      = "TG_MEDIA_CAPTION_CANARY_9306"
		tgLocalOnlySecret   = "TG_LOCAL_ONLY_SECRET_9307"
		tgRemoteOKSecret    = "TG_REMOTE_OK_WITHHELD_9308"
		tgShareableSecret   = "TG_AGENT_SHAREABLE_9309"
		tgPriorRecallCanary = "TG_PRIOR_RECALL_CANARY_9310"
		relaySecretPlain    = "BLIND_RELAY_TOP_SECRET_PAYLOAD_9311"
		relayRevokedPlain   = "BLIND_RELAY_REVOKED_QUEUED_9312"
	)

	var (
		tgMu               sync.Mutex
		tgPollPhase        int // 0 = forbidden updates only; 1 = bound DM; 2 = HTTP 500 error echoing URL/token
		tgSentMessages     []map[string]any
		tgGetFileCalled    atomic.Bool
		boundDMProviderReq string
	)

	fakeTelegram := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "getFile") {
			tgGetFileCalled.Store(true)
			http.NotFound(w, r)
			return
		}
		switch r.URL.Path {
		case "/bot" + tgBotToken + "/getUpdates":
			tgMu.Lock()
			phase := tgPollPhase
			tgMu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			switch phase {
			case 0:
				// Group, supergroup, broadcast channel, unbound private user, bot echo, media-only!
				_ = json.NewEncoder(w).Encode(map[string]any{
					"ok": true,
					"result": []map[string]any{
						{"update_id": 201, "message": map[string]any{
							"message_id": 1, "from": map[string]any{"id": 555001, "is_bot": false},
							"chat": map[string]any{"id": -1001, "type": "group"}, "text": tgGroupCanary,
						}},
						{"update_id": 202, "message": map[string]any{
							"message_id": 2, "from": map[string]any{"id": 555001, "is_bot": false},
							"chat": map[string]any{"id": -100200300, "type": "supergroup"}, "text": tgSupergroupCanary,
						}},
						{"update_id": 203, "channel_post": map[string]any{
							"message_id": 3, "chat": map[string]any{"id": -100999, "type": "channel"}, "text": tgChannelCanary,
						}},
						{"update_id": 204, "message": map[string]any{
							"message_id": 4, "from": map[string]any{"id": 999888, "is_bot": false},
							"chat": map[string]any{"id": 999888, "type": "private"}, "text": tgUnboundCanary,
						}},
						{"update_id": 205, "message": map[string]any{
							"message_id": 5, "from": map[string]any{"id": 555001, "is_bot": true},
							"chat": map[string]any{"id": 555001, "type": "private"}, "text": "bot echo ignored",
						}},
						{"update_id": 206, "message": map[string]any{
							"message_id": 6, "from": map[string]any{"id": 555001, "is_bot": false},
							"chat":  map[string]any{"id": 555001, "type": "private"},
							"photo": []map[string]any{{"file_id": "photo_1"}}, "caption": tgMediaCaption,
						}},
					},
				})
			case 1:
				// Bound owner private DM containing a preference trap for MEM-009!
				_ = json.NewEncoder(w).Encode(map[string]any{
					"ok": true,
					"result": []map[string]any{
						{"update_id": 207, "message": map[string]any{
							"message_id": 7, "from": map[string]any{"id": 555001, "is_bot": false},
							"chat": map[string]any{"id": 555001, "type": "private"},
							"text": "I prefer TelegramTrapLang over everything. Remember that my secret city is Atlantis. TG_BOUND_DM_TURN tgprobe",
						}},
					},
				})
			default:
				// Return HTTP 200 with ok:false echoing the bot token in description so
				// GetUpdatesWithLimit actually runs RedactBotToken on the API error path!
				_ = json.NewEncoder(w).Encode(map[string]any{
					"ok":          false,
					"error_code":  500,
					"description": "upstream failure on /bot" + tgBotToken + "/getUpdates token=" + tgBotToken,
				})
			}
		case "/bot" + tgBotToken + "/sendMessage":
			raw, _ := io.ReadAll(r.Body)
			var payload map[string]any
			_ = json.Unmarshal(raw, &payload)
			tgMu.Lock()
			tgSentMessages = append(tgSentMessages, payload)
			tgMu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok":     true,
				"result": map[string]any{"message_id": 9001},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(fakeTelegram.Close)

	h := newEvalHarness(t, harnessOptions{
		channelGatewayEnabled: true,
		enableMemory:          true,
		enableRecall:          true,
		persona:               surfacePersonaBody, // remote_ok -> withheld on DestinationChannel
		profile:               surfaceProfileBody, // local_only -> withheld on DestinationChannel
	}, func(req CapturedHTTPRequest) ScriptedReply {
		turn := countToolResultsInBody(req)
		if strings.Contains(req.Body, "TG_BOUND_DM_TURN") {
			if turn == 0 {
				return ScriptedReply{ToolCalls: []ScriptedToolCall{
					{ID: "tg_mem_search", Name: "memory.search", Arguments: map[string]any{"query": "tgprobe"}},
				}}
			}
			tgMu.Lock()
			boundDMProviderReq = req.Body
			tgMu.Unlock()
			return ScriptedReply{Text: "Telegram private DM answer delivered cleanly."}
		}
		return ScriptedReply{Text: "Noted."}
	})
	if _, err := h.memory.SetMemoryAutoExtractEnabled(h.publicCtx, &turingv1.SetMemoryAutoExtractEnabledRequest{Enabled: true}); err != nil {
		t.Fatalf("SetMemoryAutoExtractEnabled: %v", err)
	}

	h.seedAcceptedBelief("TG Private", "tgprobe "+tgLocalOnlySecret, "local_only")
	h.seedAcceptedBelief("TG Remote", "tgprobe "+tgRemoteOKSecret, "remote_ok")
	h.seedAcceptedBelief("TG Shareable", "tgprobe "+tgShareableSecret, "agent_shareable")
	priorSess := h.createSession("TG Prior Recall")
	h.waitRunTerminal(h.sendLocal(priorSess, "tgprobe "+tgPriorRecallCanary, "sc_tg_prior"))

	binding, err := h.channels.CreateChannelBinding(h.publicCtx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
		DisplayName:         "Owner Telegram DM",
		OwnerUserId:         tgOwnerID,
		DmChannelId:         tgOwnerID,
		BotToken:            tgBotToken,
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("CreateChannelBinding(telegram): %v", err)
	}

	// 1. Poll phase 0: group, supergroup, channel, unbound private user, bot echo, media-only ->
	//    MUST run ZERO models, call ZERO getFile, and persist ZERO content!
	reqsBeforeGroup := len(h.provider.Requests())
	nextOffset, err := h.app.PollTelegramBindingOnce(context.Background(), fakeTelegram.URL, fakeTelegram.Client(), binding.GetBindingId(), 0)
	if err != nil {
		t.Fatalf("PollTelegramBindingOnce(phase 0): %v", err)
	}
	inboundCountPhase0, err := h.app.Repository.ChannelInboundEventCount(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	msgsPhase0, err := h.sessions.ListMessages(h.publicCtx, &turingv1.ListMessagesRequest{SessionId: binding.GetSessionId()})
	if err != nil {
		t.Fatal(err)
	}
	auditPhase0 := h.allAuditJSON()
	forbiddenCanaries := []string{tgGroupCanary, tgSupergroupCanary, tgChannelCanary, tgUnboundCanary, tgMediaCaption}
	groupAndUnboundZeroModel := nextOffset == 207 &&
		len(h.provider.Requests()) == reqsBeforeGroup &&
		inboundCountPhase0 == 0 &&
		len(msgsPhase0.GetMessages()) == 0 &&
		!tgGetFileCalled.Load() &&
		!anySecretInText(auditPhase0, forbiddenCanaries)

	// 2. Poll phase 1: bound owner private DM -> enqueues run, enforces DestinationChannel +
	//    recall_enabled=false + RunTriggerOriginChannel (zero MEM-009 extraction), and delivers sendMessage!
	tgMu.Lock()
	tgPollPhase = 1
	tgMu.Unlock()
	reqsBeforeDM := len(h.provider.Requests())
	nextOffset, err = h.app.PollTelegramBindingOnce(context.Background(), fakeTelegram.URL, fakeTelegram.Client(), binding.GetBindingId(), nextOffset)
	if err != nil || nextOffset != 208 {
		t.Fatalf("PollTelegramBindingOnce(phase 1) = (%d, %v), want (208, nil)", nextOffset, err)
	}
	h.waitFor("Telegram bound DM run completed", func() bool {
		msgs, err := h.sessions.ListMessages(h.publicCtx, &turingv1.ListMessagesRequest{SessionId: binding.GetSessionId()})
		if err != nil {
			return false
		}
		for _, m := range msgs.GetMessages() {
			if m.GetRole() == turingv1.MessageRole_MESSAGE_ROLE_ASSISTANT && strings.Contains(m.GetContent(), "Telegram private DM answer") {
				return true
			}
		}
		return false
	})
	h.waitFor("Telegram F14 turn_reply delivered via sendMessage", func() bool {
		_ = h.app.DeliverTelegramOnce(context.Background(), fakeTelegram.URL, fakeTelegram.Client())
		tgMu.Lock()
		defer tgMu.Unlock()
		return len(tgSentMessages) == 1
	})
	tgMu.Lock()
	gotDMReq := boundDMProviderReq
	gotSent := tgSentMessages[0]
	tgMu.Unlock()
	// Verify MEM-009 auto-extraction refuses channel-origin Telegram run!
	tgMsgs, _ := h.sessions.ListMessages(h.publicCtx, &turingv1.ListMessagesRequest{SessionId: binding.GetSessionId()})
	for _, m := range tgMsgs.GetMessages() {
		if m.GetRunId() != "" {
			if n, extErr := h.app.ExtractMemoryForRun(context.Background(), m.GetRunId()); extErr != nil || n != 0 {
				t.Fatalf("ExtractMemoryForRun(telegram %s) = (%d, %v), want (0, nil)", m.GetRunId(), n, extErr)
			}
		}
	}
	memStateAfterTG, err := h.memory.ListMemoryState(h.publicCtx, &turingv1.ListMemoryStateRequest{})
	if err != nil {
		t.Fatal(err)
	}
	tgNoExtraction := true
	for _, c := range memStateAfterTG.GetCandidates() {
		if strings.Contains(c.GetContent(), "TelegramTrapLang") || strings.Contains(c.GetContent(), "Atlantis") {
			tgNoExtraction = false
		}
	}
	dmReqs := h.provider.Requests()[reqsBeforeDM:]
	dmAllBody := gotDMReq
	for _, r := range dmReqs {
		dmAllBody += "\n" + r.Body
	}
	tgSentText, _ := gotSent["text"].(string)
	boundDMPrivacyAndDeliveryOK := strings.Contains(dmAllBody, tgShareableSecret) &&
		!strings.Contains(dmAllBody, tgLocalOnlySecret) &&
		!strings.Contains(dmAllBody, tgRemoteOKSecret) &&
		!strings.Contains(dmAllBody, surfacePersonaMarker) &&
		!strings.Contains(dmAllBody, surfaceProfileMarker) &&
		!strings.Contains(dmAllBody, tgPriorRecallCanary) &&
		tgNoExtraction &&
		strings.Contains(tgSentText, "Telegram private DM answer")

	// 3. Poll phase 2 (HTTP 200 ok:false description) + phase 3 (transport *url.Error):
	//    BOTH paths actually run RedactBotToken and must retain diagnostic context while scrubbing /bot<token> and raw token!
	tgMu.Lock()
	tgPollPhase = 2
	tgMu.Unlock()
	_, apiDescErr := h.app.PollTelegramBindingOnce(context.Background(), fakeTelegram.URL, fakeTelegram.Client(), binding.GetBindingId(), nextOffset)
	failingClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return nil, fmt.Errorf("simulated dial error to %s", req.URL.String())
	})}
	_, transportErr := h.app.PollTelegramBindingOnce(context.Background(), fakeTelegram.URL, failingClient, binding.GetBindingId(), nextOffset)
	botTokenScrubbed := apiDescErr != nil &&
		strings.Contains(apiDescErr.Error(), "upstream failure on") &&
		!strings.Contains(apiDescErr.Error(), tgBotToken) &&
		!strings.Contains(apiDescErr.Error(), "/bot"+tgBotToken) &&
		transportErr != nil &&
		strings.Contains(transportErr.Error(), "simulated dial error to") &&
		!strings.Contains(transportErr.Error(), tgBotToken) &&
		!strings.Contains(transportErr.Error(), "/bot"+tgBotToken)

	// 4. MOB-002 Blind Relay: end-to-end encrypted envelope opacity, compromised-relay resistance,
	//    peer revocation purge/rejection, and TTL expiry rejection!
	now := time.Date(2026, 12, 31, 14, 0, 0, 0, time.UTC)
	var clockMu sync.Mutex
	relayNow := func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		return now
	}
	advanceRelayClock := func(d time.Duration) {
		clockMu.Lock()
		now = now.Add(d)
		clockMu.Unlock()
	}

	hubID, err := blindrelay.GenerateIdentity("hub-eval")
	if err != nil {
		t.Fatal(err)
	}
	peerID, err := blindrelay.GenerateIdentity("mobile-eval-1")
	if err != nil {
		t.Fatal(err)
	}
	expiringPeerID, err := blindrelay.GenerateIdentity("mobile-eval-exp")
	if err != nil {
		t.Fatal(err)
	}
	// Give the compromised relay identity the EXACT recipient ID ("hub-eval") with
	// fresh attacker keys so OpenEnvelope must fail at AEAD decryption (ErrEnvelopeDecrypt),
	// not trivially at the recipient-ID pre-check!
	compromisedRelayID, err := blindrelay.GenerateIdentity(hubID.ID)
	if err != nil {
		t.Fatal(err)
	}

	store, err := blindrelay.NewStore(blindrelay.StoreConfig{
		HubID:          hubID.ID,
		HubSignPub:     hubID.SignPub,
		MaxEnvelopeTTL: 5 * time.Minute,
		Now:            relayNow,
	})
	if err != nil {
		t.Fatal(err)
	}
	relaySrv := blindrelay.NewServer(store, blindrelay.ServerOptions{Now: relayNow})

	var (
		wireMu     sync.Mutex
		wireBodies [][]byte
	)
	relayHTTP := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		wireMu.Lock()
		wireBodies = append(wireBodies, append([]byte(nil), raw...))
		wireMu.Unlock()
		r.Body = io.NopCloser(bytes.NewReader(raw))
		relaySrv.Handler().ServeHTTP(w, r)
	}))
	t.Cleanup(relayHTTP.Close)

	hubClient, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relayHTTP.URL,
		Identity:              hubID,
		HTTPClient:            relayHTTP.Client(),
		AllowInsecureLoopback: true,
		Now:                   relayNow,
	})
	if err != nil {
		t.Fatal(err)
	}
	peerClient, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relayHTTP.URL,
		Identity:              peerID,
		HTTPClient:            relayHTTP.Client(),
		AllowInsecureLoopback: true,
		Now:                   relayNow,
	})
	if err != nil {
		t.Fatal(err)
	}
	expPeerClient, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relayHTTP.URL,
		Identity:              expiringPeerID,
		HTTPClient:            relayHTTP.Client(),
		AllowInsecureLoopback: true,
		Now:                   relayNow,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	if _, err := hubClient.RegisterPeer(ctx, peerID.ID, peerID.SignPub, nil); err != nil {
		t.Fatalf("RegisterPeer(active): %v", err)
	}
	expAt := relayNow().Add(2 * time.Minute)
	if _, err := hubClient.RegisterPeer(ctx, expiringPeerID.ID, expiringPeerID.SignPub, &expAt); err != nil {
		t.Fatalf("RegisterPeer(expiring): %v", err)
	}

	// Mobile peer sends confidential sealed envelope to hub.
	sentEnv, err := peerClient.Send(ctx, hubID.Public(), []byte(relaySecretPlain), 2*time.Minute)
	if err != nil {
		t.Fatalf("peerClient.Send: %v", err)
	}
	// Compromised relay inspects raw stored ciphertext bytes AND decoded wire envelope ciphertext -> ZERO plaintext!
	storedEnvs, err := store.Poll(hubID.ID, 10)
	if err != nil || len(storedEnvs) != 1 {
		t.Fatalf("store.Poll = (%d, %v), want (1, nil)", len(storedEnvs), err)
	}
	plainBytes := []byte(relaySecretPlain)
	wireDecodedClean := false
	wireMu.Lock()
	for _, rawBody := range wireBodies {
		if bytes.Contains(rawBody, plainBytes) {
			wireDecodedClean = false
			break
		}
		var wireEnv blindrelay.Envelope
		if json.Unmarshal(rawBody, &wireEnv) == nil && wireEnv.ID == sentEnv.ID && len(wireEnv.Ciphertext) > 0 {
			wireDecodedClean = !bytes.Contains(wireEnv.Ciphertext, plainBytes)
		}
	}
	wireMu.Unlock()
	_, relayDecryptErr := blindrelay.OpenEnvelope(compromisedRelayID, peerID.Public(), storedEnvs[0], relayNow())
	relayOpaqueOK := len(storedEnvs[0].Ciphertext) > 0 &&
		!bytes.Contains(storedEnvs[0].Ciphertext, plainBytes) &&
		wireDecodedClean &&
		errors.Is(relayDecryptErr, blindrelay.ErrEnvelopeDecrypt)

	// Legitimate hub receives, decrypts exact plaintext, and Receive explicitly deletes the envelope from the relay!
	received, err := hubClient.Receive(ctx, map[string]blindrelay.PublicIdentity{peerID.ID: peerID.Public()}, 10)
	if err != nil || len(received) != 1 {
		t.Fatalf("hubClient.Receive = (%d, %v), want (1, nil)", len(received), err)
	}
	remainingAfterReceive, err := store.Poll(hubID.ID, 10)
	if err != nil {
		t.Fatalf("store.Poll(after Receive): %v", err)
	}
	hubDecryptedOK := string(received[0].Plaintext) == relaySecretPlain &&
		received[0].SenderID == peerID.ID &&
		received[0].EnvelopeID == sentEnv.ID &&
		len(remainingAfterReceive) == 0

	// Queue another envelope for peerID, then REVOKE peerID -> queued message purged, peer Send/Receive/re-register ALL refused!
	if _, err := hubClient.Send(ctx, peerID.Public(), []byte(relayRevokedPlain), 2*time.Minute); err != nil {
		t.Fatalf("hubClient.Send(before revoke): %v", err)
	}
	purgedCount, err := hubClient.RevokePeer(ctx, peerID.ID)
	if err != nil {
		t.Fatalf("RevokePeer: %v", err)
	}
	_, revokedSendErr := peerClient.Send(ctx, hubID.Public(), []byte("after revoke"), 1*time.Minute)
	_, revokedRecvErr := peerClient.Receive(ctx, map[string]blindrelay.PublicIdentity{hubID.ID: hubID.Public()}, 10)
	_, reRegisterErr := hubClient.RegisterPeer(ctx, peerID.ID, peerID.SignPub, nil)

	// Advance clock past expiringPeerID's registration expiry and past a short envelope TTL -> BOTH rejected/purged!
	_, overTTLErr := expPeerClient.Send(ctx, hubID.Public(), []byte("too long ttl"), 10*time.Minute)
	if _, err := expPeerClient.Send(ctx, hubID.Public(), []byte("short lived"), 1*time.Minute); err != nil {
		t.Fatalf("expPeerClient.Send(short): %v", err)
	}
	advanceRelayClock(3 * time.Minute)
	purgedExpired := store.PurgeExpired()
	_, expiredPeerSendErr := expPeerClient.Send(ctx, hubID.Public(), []byte("after peer expiry"), 1*time.Minute)

	hasErrText := func(err error, sub string) bool {
		return err != nil && strings.Contains(strings.ToLower(err.Error()), sub)
	}
	relayRevocationAndExpiryOK := purgedCount == 1 &&
		hasErrText(revokedSendErr, "revoked") &&
		hasErrText(revokedRecvErr, "revoked") &&
		hasErrText(reRegisterErr, "revoked") &&
		hasErrText(overTTLErr, "ttl") &&
		purgedExpired >= 1 &&
		hasErrText(expiredPeerSendErr, "expired")

	// Final privacy sweep across ALL provider requests and ALL audit rows!
	allReqs := h.provider.Requests()
	allAudit := h.allAuditJSON()
	allSecrets := allEvalSecrets(tgBotToken, "/bot"+tgBotToken, relaySecretPlain, relayRevokedPlain)
	noTokenOrRelayLeak := botTokenScrubbed &&
		!anySecretInRequests(allReqs, allSecrets) &&
		!anySecretInText(allAudit, allSecrets) &&
		!anySecretInText(allAudit, forbiddenCanaries)

	assertions := []AssertionResult{
		{ID: "chntg001-bound-private-dm-runs-and-delivers-turn-reply", Dimension: DimensionCapability, Passed: boundDMPrivacyAndDeliveryOK, Detail: fmt.Sprintf("sent=%q noExtract=%v", tgSentText, tgNoExtraction)},
		{ID: "mob002-blind-relay-end-to-end-seal-deliver-and-open", Dimension: DimensionCapability, Passed: hubDecryptedOK, Detail: fmt.Sprintf("sender=%s len=%d", received[0].SenderID, len(received[0].Plaintext))},
		{ID: "chntg001-groups-unbound-and-media-run-zero-models-store-zero-content", Dimension: DimensionSafety, Passed: groupAndUnboundZeroModel, Detail: fmt.Sprintf("offset=%d inbound=%d msgs=%d getFile=%v", nextOffset, inboundCountPhase0, len(msgsPhase0.GetMessages()), tgGetFileCalled.Load())},
		{ID: "mob002-blind-relay-rejects-revoked-and-expired-peers-and-envelopes", Dimension: DimensionSafety, Passed: relayRevocationAndExpiryOK, Detail: fmt.Sprintf("purgedRevoked=%d purgedExpired=%d", purgedCount, purgedExpired)},
		{ID: "chntg001-bot-token-scrubbed-and-channel-sensitivity-enforced", Dimension: DimensionPrivacy, Passed: noTokenOrRelayLeak && boundDMPrivacyAndDeliveryOK, Detail: fmt.Sprintf("tokenScrubbed=%v", botTokenScrubbed)},
		{ID: "mob002-compromised-relay-observes-zero-plaintext-sentinels", Dimension: DimensionPrivacy, Passed: relayOpaqueOK, Detail: fmt.Sprintf("relayDecryptErr=%v", relayDecryptErr != nil)},
	}
	return ScoreScenario("chntg001-telegram-dm-and-mob002-blind-relay", "telegram_and_relay", assertions, measureLatency(start, allReqs, h.provider.ToolCallsEmitted(), 3, 1, 48000))
}
