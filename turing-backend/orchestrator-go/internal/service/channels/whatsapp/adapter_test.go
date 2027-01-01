package whatsapp

import (
	"bytes"
	"context"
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

func setupWhatsAppTest(t *testing.T, graphHandler http.HandlerFunc, nowFn func() time.Time) (*Adapter, *channels.Server, *repository.Repository, *db.DB, string, string, string) {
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
	repo := repository.New(database)
	sealer, err := secretbox.New(make([]byte, secretbox.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	bus := events.NewBus(64)
	srv := channels.New(repo, sealer, bus, nil, audit.New(repo), channels.Options{Now: nowFn})

	const (
		phoneNumberID = "106540352242922"
		ownerWAID     = "15551234567"
		accessToken   = "EAAGm0PX4ZCpsBA_SECRET_WHATSAPP_TOKEN_12345"
		appSecret     = "meta-whatsapp-app-secret-567890"
	)

	created, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_WHATSAPP,
		DisplayName:         "Owner WhatsApp",
		WorkspaceId:         phoneNumberID,
		OwnerUserId:         ownerWAID,
		DmChannelId:         ownerWAID,
		BotToken:            accessToken,
		SigningSecret:       appSecret,
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("create whatsapp binding: %v", err)
	}

	graphSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if graphHandler != nil {
			graphHandler(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"messaging_product":"whatsapp","messages":[{"id":"wamid.out.1"}]}`))
	}))
	t.Cleanup(graphSrv.Close)

	adapter := NewAdapter(repo, sealer, channels.NewInternalServer(srv), Options{
		APIBaseURL:    graphSrv.URL,
		HTTPClient:    graphSrv.Client(),
		DeliveryLease: 5 * time.Second,
		Now:           nowFn,
	})
	return adapter, srv, repo, database, created.GetBindingId(), accessToken, appSecret
}

func TestWhatsAppWebhookSignatureUnboundGroupStatusMediaAndIdempotency(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	adapter, _, _, database, bindingID, _, appSecret := setupWhatsAppTest(t, nil, func() time.Time { return now })
	ctx := context.Background()
	handler := adapter.WebhookHandler()

	// 1. Missing or invalid X-Hub-Signature-256 is refused 401 with zero runs/messages.
	raw := []byte(`{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"messages","value":{"messaging_product":"whatsapp","metadata":{"phone_number_id":"106540352242922"},"messages":[{"from":"15551234567","id":"wamid.1","timestamp":"1798804800","type":"text","text":{"body":"Hello Turing"}}]}}]}]}`)
	recBad := httptest.NewRecorder()
	reqBad := httptest.NewRequest(http.MethodPost, "/webhooks/whatsapp", bytes.NewReader(raw))
	reqBad.Header.Set("X-Hub-Signature-256", "sha256="+strings.Repeat("a", 64))
	handler.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusUnauthorized {
		t.Fatalf("bad signature = %d, want 401", recBad.Code)
	}

	// 2. Unknown number, group message, status callback, and image media run NO model and store NO content.
	noisePayload := []byte(`{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"messages","value":{"messaging_product":"whatsapp","metadata":{"phone_number_id":"106540352242922"},"statuses":[{"id":"wamid.st1","status":"delivered","recipient_id":"15551234567"}],"messages":[{"from":"15559990000","id":"wamid.stranger","timestamp":"1798804800","type":"text","text":{"body":"STRANGER_SECRET"}},{"from":"15551234567","id":"wamid.group","group_id":"grp-1","timestamp":"1798804800","type":"text","text":{"body":"GROUP_SECRET"}},{"from":"15551234567","id":"wamid.img","timestamp":"1798804800","type":"image"}]}}]}]}`)
	recNoise := httptest.NewRecorder()
	reqNoise := httptest.NewRequest(http.MethodPost, "/webhooks/whatsapp", bytes.NewReader(noisePayload))
	reqNoise.Header.Set("X-Hub-Signature-256", blindrelay.SignWhatsAppPayload(appSecret, noisePayload))
	handler.ServeHTTP(recNoise, reqNoise)
	if recNoise.Code != http.StatusOK {
		t.Fatalf("noise webhook = %d", recNoise.Code)
	}
	var runCount, msgCount int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM agent_runs`).Scan(&runCount); err != nil || runCount != 0 {
		t.Fatalf("expected 0 runs from noise/unknown/group/media, got %d err=%v", runCount, err)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE content LIKE '%STRANGER_SECRET%' OR content LIKE '%GROUP_SECRET%'`).Scan(&msgCount); err != nil || msgCount != 0 {
		t.Fatalf("expected 0 stored noise messages, got %d err=%v", msgCount, err)
	}

	// 3. Valid owner DM enqueues once and deduplicates retries by wamid.
	sig := blindrelay.SignWhatsAppPayload(appSecret, raw)
	for range 2 {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/webhooks/whatsapp", bytes.NewReader(raw))
		req.Header.Set("X-Hub-Signature-256", sig)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("valid webhook = %d %s", rec.Code, rec.Body.String())
		}
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM agent_runs`).Scan(&runCount); err != nil || runCount != 1 {
		t.Fatalf("expected exactly 1 run after duplicate webhook, got %d err=%v", runCount, err)
	}

	// Verify binding stayed active and recorded inbound event.
	var inboundCount int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM channel_inbound_events WHERE binding_id = ?`, bindingID).Scan(&inboundCount); err != nil || inboundCount != 1 {
		t.Fatalf("inbound event count = %d, want 1", inboundCount)
	}
}

func TestWhatsAppDelivery24HourWindowCrashMidSendAndTokenRedaction(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	var mode atomic.Int32 // 0=ok, 1=500 after write (uncertain), 2=131030 gone, 3=131047 window expired
	var sawAuth atomic.Value
	var sawPayload atomic.Value

	adapter, srv, repo, _, bindingID, accessToken, appSecret := setupWhatsAppTest(t, func(w http.ResponseWriter, r *http.Request) {
		sawAuth.Store(r.Header.Get("Authorization"))
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		sawPayload.Store(body)

		switch mode.Load() {
		case 1:
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`{"error":{"message":"upstream crash","code":502}}`))
		case 2:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"message":"Recipient cannot be sender","code":131021}}`))
		case 3:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"message":"Re-engagement message","code":131047}}`))
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"messaging_product":"whatsapp","messages":[{"id":"wamid.sent.42"}]}`))
		}
	}, func() time.Time { return now })
	ctx := context.Background()

	// Seed an inbound message at T=0 so the 24-hour window is open.
	raw := []byte(`{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"messages","value":{"messaging_product":"whatsapp","metadata":{"phone_number_id":"106540352242922"},"messages":[{"from":"15551234567","id":"wamid.open","timestamp":"1798804800","type":"text","text":{"body":"Open window"}}]}}]}]}`)
	req := httptest.NewRequest(http.MethodPost, "/webhooks/whatsapp", bytes.NewReader(raw))
	req.Header.Set("X-Hub-Signature-256", blindrelay.SignWhatsAppPayload(appSecret, raw))
	adapter.WebhookHandler().ServeHTTP(httptest.NewRecorder(), req)

	binding, err := repo.GetChannelBinding(ctx, bindingID)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Inside 24h window: plain text sends cleanly with Bearer token.
	d1, err := srv.EnqueueDeliverable(ctx, binding, "", "turn:1", "sub-1", repository.ChannelDeliveryReasonTurnReply, 1, "Reply inside 24h window")
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.DeliverPendingOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if gotAuth, _ := sawAuth.Load().(string); gotAuth != "Bearer "+accessToken {
		t.Fatalf("Graph API Authorization = %q, want Bearer token", gotAuth)
	}
	list, err := repo.ListChannelDeliveries(ctx, bindingID, 10)
	if err != nil || len(list) != 1 || list[0].DeliveryID != d1.DeliveryID || list[0].Status != repository.ChannelDeliveryStatusSent || list[0].PlatformMessageID != "wamid.sent.42" {
		t.Fatalf("delivery 1 after send = %+v err=%v", list, err)
	}

	// 2. Crash mid-send (HTTP 502 after request write) marks UNCERTAIN and never silently replays!
	mode.Store(1)
	d2, err := srv.EnqueueDeliverable(ctx, binding, "", "turn:2", "sub-2", repository.ChannelDeliveryReasonTurnReply, 1, "Uncertain reply")
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.DeliverPendingOnce(ctx); err != nil {
		t.Fatal(err)
	}
	list, _ = repo.ListChannelDeliveries(ctx, bindingID, 10)
	foundUncertain := false
	for _, item := range list {
		if item.DeliveryID == d2.DeliveryID && item.Status == repository.ChannelDeliveryStatusUncertain {
			foundUncertain = true
		}
	}
	if !foundUncertain {
		t.Fatalf("expected d2 to be UNCERTAIN after post-write 502, got %+v", list)
	}

	// 3. Typed gone (131021 recipient_is_sender) becomes content-free GONE.
	mode.Store(2)
	d3, err := srv.EnqueueDeliverable(ctx, binding, "", "turn:3", "sub-3", repository.ChannelDeliveryReasonTurnReply, 1, "Gone reply secret")
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.DeliverPendingOnce(ctx); err != nil {
		t.Fatal(err)
	}
	list, _ = repo.ListChannelDeliveries(ctx, bindingID, 10)
	foundGone := false
	for _, item := range list {
		if item.DeliveryID == d3.DeliveryID && item.Status == repository.ChannelDeliveryStatusGone && item.PayloadText == "" && item.TerminalReasonCode == "whatsapp_recipient_is_sender" {
			foundGone = true
		}
	}
	if !foundGone {
		t.Fatalf("expected d3 to be content-free GONE, got %+v", list)
	}

	// 4. Advance clock past 24 hours: delivery defers honestly without calling Graph API!
	mode.Store(0)
	sawPayload.Store(map[string]any{})
	now = now.Add(25 * time.Hour)
	d4, err := srv.EnqueueDeliverable(ctx, binding, "", "rem:4", "sub-4", repository.ChannelDeliveryReasonDueReminder, 1, "Reminder outside 24h window")
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.DeliverPendingOnce(ctx); err != nil {
		t.Fatal(err)
	}
	list, _ = repo.ListChannelDeliveries(ctx, bindingID, 10)
	foundDeferred := false
	for _, item := range list {
		if item.DeliveryID == d4.DeliveryID &&
			item.Status == repository.ChannelDeliveryStatusDeferred &&
			item.AttemptCount == 0 &&
			item.NextAttemptAt == repository.FormatTimestamp(now.Add(windowExpiredBackoff)) {
			foundDeferred = true
		}
	}
	if !foundDeferred {
		t.Fatalf("expected d4 to defer for 5m with 0 failed attempts past 24h, got %+v", list)
	}
	if p, _ := sawPayload.Load().(map[string]any); len(p) != 0 {
		t.Fatalf("expected zero Graph API call while 24h window expired, got %+v", p)
	}

	// 4b. Owner messages again -> 24h window reopens AND deferred d4 wakes immediately (without waiting 5m)!
	reopenRaw := []byte(`{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"messages","value":{"messaging_product":"whatsapp","metadata":{"phone_number_id":"106540352242922"},"messages":[{"from":"15551234567","id":"wamid.reopen","timestamp":"1798895000","type":"text","text":{"body":"Reopen window"}}]}}]}]}`)
	reopenReq := httptest.NewRequest(http.MethodPost, "/webhooks/whatsapp", bytes.NewReader(reopenRaw))
	reopenReq.Header.Set("X-Hub-Signature-256", blindrelay.SignWhatsAppPayload(appSecret, reopenRaw))
	adapter.WebhookHandler().ServeHTTP(httptest.NewRecorder(), reopenReq)
	if err := adapter.DeliverPendingOnce(ctx); err != nil {
		t.Fatal(err)
	}
	list, _ = repo.ListChannelDeliveries(ctx, bindingID, 10)
	d4Sent := false
	for _, item := range list {
		if item.DeliveryID == d4.DeliveryID && item.Status == repository.ChannelDeliveryStatusSent {
			d4Sent = true
		}
	}
	if !d4Sent {
		t.Fatalf("expected d4 to send immediately after owner reopened 24h window, got %+v", list)
	}

	// 4c. Asynchronous Meta statuses[].status="failed" reconciles a sent delivery to content-free dropped!
	failStatusRaw := []byte(`{"object":"whatsapp_business_account","entry":[{"changes":[{"field":"messages","value":{"messaging_product":"whatsapp","metadata":{"phone_number_id":"106540352242922"},"statuses":[{"id":"wamid.sent.42","status":"failed","recipient_id":"15551234567","errors":[{"code":131026,"title":"Message undeliverable"}]}]}}]}]}`)
	failStatusReq := httptest.NewRequest(http.MethodPost, "/webhooks/whatsapp", bytes.NewReader(failStatusRaw))
	failStatusReq.Header.Set("X-Hub-Signature-256", blindrelay.SignWhatsAppPayload(appSecret, failStatusRaw))
	adapter.WebhookHandler().ServeHTTP(httptest.NewRecorder(), failStatusReq)
	list, _ = repo.ListChannelDeliveries(ctx, bindingID, 10)
	d1Reconciled := false
	for _, item := range list {
		if item.DeliveryID == d1.DeliveryID &&
			item.Status == repository.ChannelDeliveryStatusDropped &&
			item.PayloadText == "" &&
			item.TerminalReasonCode == "whatsapp_status_failed_131026" {
			d1Reconciled = true
		}
	}
	if !d1Reconciled {
		t.Fatalf("expected failed status callback to reconcile d1 to content-free dropped, got %+v", list)
	}

	// 5. Token redaction never leaves raw secrets behind.
	redacted := RedactAccessToken("failed calling with "+accessToken+" and "+appSecret, accessToken, appSecret)
	if strings.Contains(redacted, accessToken) || strings.Contains(redacted, appSecret) {
		t.Fatalf("RedactAccessToken leaked secret: %q", redacted)
	}
}

func TestWhatsAppFailClosedWithoutInboundAndErrorClassification(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	var graphCalls atomic.Int32
	adapter, srv, repo, _, bindingID, _, _ := setupWhatsAppTest(t, func(w http.ResponseWriter, r *http.Request) {
		graphCalls.Add(1)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"messaging_product":"whatsapp","messages":[{"id":"wamid.should.not.send"}]}`))
	}, func() time.Time { return now })
	ctx := context.Background()

	binding, err := repo.GetChannelBinding(ctx, bindingID)
	if err != nil {
		t.Fatal(err)
	}
	// Fresh binding with NO inbound owner message must fail CLOSED (defer without calling Graph API).
	d, err := srv.EnqueueDeliverable(ctx, binding, "", "rem:fresh", "sub-fresh", repository.ChannelDeliveryReasonDueReminder, 1, "Unsolicited reminder")
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.DeliverPendingOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if graphCalls.Load() != 0 {
		t.Fatalf("expected 0 Graph calls on fresh binding without inbound window, got %d", graphCalls.Load())
	}
	list, _ := repo.ListChannelDeliveries(ctx, bindingID, 5)
	if len(list) != 1 || list[0].DeliveryID != d.DeliveryID || list[0].Status != repository.ChannelDeliveryStatusDeferred {
		t.Fatalf("expected deferred delivery on fresh binding, got %+v", list)
	}

	// Verify Meta Graph API error classification covers every fixable, throttled, and gone code.
	for _, tc := range []struct {
		code       int
		wantKind   turingv1.ChannelDeliveryOutcomeKind
		wantReason string
	}{
		{190, turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED, "invalid_access_token"},
		{131047, turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED, "whatsapp_window_expired"},
		{131030, turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED, "whatsapp_recipient_not_allowed"},
		{133010, turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED, "whatsapp_account_not_registered"},
		{131056, turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED, "whatsapp_rate_limit_131056"},
		{130429, turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED, "whatsapp_rate_limit_130429"},
		{131051, turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE, "whatsapp_unsupported_message_type"},
		{131021, turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_PLATFORM_GONE, "whatsapp_recipient_is_sender"},
	} {
		got := classifyGraphError(tc.code, "10")
		if got.Kind != tc.wantKind || got.ReasonCode != tc.wantReason {
			t.Errorf("classifyGraphError(%d) = (%v, %q), want (%v, %q)", tc.code, got.Kind, got.ReasonCode, tc.wantKind, tc.wantReason)
		}
	}
}
