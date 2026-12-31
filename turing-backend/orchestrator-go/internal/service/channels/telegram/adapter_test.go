package telegram

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/channels"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
)

const testTelegramBotToken = "123456789:AABBCCDDEEFFGGHHIIJJKKLLMMNNOOPPQQR"

func newTestTelegramStack(t *testing.T, nowFn func() time.Time) (*channels.Server, *repository.Repository, *db.DB, *secretbox.Sealer, *events.Bus) {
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
	return srv, repo, database, sealer, bus
}

func TestTelegramAdapterFiltersGroupUnboundMediaDeduplicatesAndDeliversReply(t *testing.T) {
	ctx := context.Background()
	srv, repo, database, sealer, _ := newTestTelegramStack(t, nil)

	binding, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
		DisplayName:         "Owner Telegram DM",
		OwnerUserId:         "555001",
		DmChannelId:         "555001",
		BotToken:            testTelegramBotToken,
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("CreateChannelBinding: %v", err)
	}

	const groupSecret = "NEVER_STORE_GROUP_MESSAGE_TEXT"
	const supergroupSecret = "NEVER_STORE_SUPERGROUP_MESSAGE_TEXT"
	const channelSecret = "NEVER_STORE_CHANNEL_POST_TEXT"
	const strangerSecret = "NEVER_STORE_STRANGER_DM_TEXT"
	const mediaCaptionSecret = "NEVER_STORE_MEDIA_CAPTION_TEXT"

	var sentMu sync.Mutex
	var sentBodies []map[string]any
	var getFileCalled atomic.Bool
	var pollCount atomic.Int32

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bot" + testTelegramBotToken + "/getUpdates":
			n := pollCount.Add(1)
			w.Header().Set("Content-Type", "application/json")
			if n == 1 {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"ok": true,
					"result": []map[string]any{
						// 1. Group chat -> rejected, zero storage.
						{"update_id": 100, "message": map[string]any{
							"message_id": 1, "from": map[string]any{"id": 555001, "is_bot": false},
							"chat": map[string]any{"id": -100999, "type": "group"}, "text": groupSecret,
						}},
						// 2. Supergroup -> rejected, zero storage.
						{"update_id": 101, "message": map[string]any{
							"message_id": 2, "from": map[string]any{"id": 555001, "is_bot": false},
							"chat": map[string]any{"id": -100888, "type": "supergroup"}, "text": supergroupSecret,
						}},
						// 3. Broadcast channel -> rejected, zero storage.
						{"update_id": 102, "message": map[string]any{
							"message_id": 3, "from": map[string]any{"id": 555001, "is_bot": false},
							"chat": map[string]any{"id": -100777, "type": "channel"}, "text": channelSecret,
						}},
						// 4. Unbound sender private DM -> rejected, zero storage.
						{"update_id": 103, "message": map[string]any{
							"message_id": 4, "from": map[string]any{"id": 999999, "is_bot": false},
							"chat": map[string]any{"id": 999999, "type": "private"}, "text": strangerSecret,
						}},
						// 5. Bot echo -> ignored cleanly.
						{"update_id": 104, "message": map[string]any{
							"message_id": 5, "from": map[string]any{"id": 555001, "is_bot": true},
							"chat": map[string]any{"id": 555001, "type": "private"}, "text": "bot echo",
						}},
						// 6. Media-only message with caption -> never calls getFile, stores nothing.
						{"update_id": 105, "message": map[string]any{
							"message_id": 6, "from": map[string]any{"id": 555001, "is_bot": false},
							"chat":  map[string]any{"id": 555001, "type": "private"},
							"photo": []map[string]any{{"file_id": "file123"}}, "caption": mediaCaptionSecret,
						}},
						// 7. Legitimate paired owner DM -> enqueued!
						{"update_id": 106, "message": map[string]any{
							"message_id": 7, "from": map[string]any{"id": 555001, "is_bot": false},
							"chat": map[string]any{"id": 555001, "type": "private"}, "text": "Hello Turing from Telegram",
						}},
					},
				})
				return
			}
			// Poll 2 simulates Telegram redelivering update_id 106 after restart (offset=0).
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": true,
				"result": []map[string]any{
					{"update_id": 106, "message": map[string]any{
						"message_id": 7, "from": map[string]any{"id": 555001, "is_bot": false},
						"chat": map[string]any{"id": 555001, "type": "private"}, "text": "Hello Turing from Telegram",
					}},
				},
			})
		case "/bot" + testTelegramBotToken + "/sendMessage":
			raw, _ := io.ReadAll(r.Body)
			var payload map[string]any
			_ = json.Unmarshal(raw, &payload)
			sentMu.Lock()
			sentBodies = append(sentBodies, payload)
			sentMu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok":     true,
				"result": map[string]any{"message_id": 4242},
			})
		default:
			if strings.Contains(r.URL.Path, "getFile") {
				getFileCalled.Store(true)
			}
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	adapter := NewAdapter(repo, sealer, channels.NewInternalServer(srv), Options{
		APIBaseURL:      ts.URL,
		HTTPClient:      ts.Client(),
		LongPollTimeout: 1,
	})

	nextOffset, err := adapter.PollBindingOnce(ctx, binding.GetBindingId(), 0)
	if err != nil {
		t.Fatalf("PollBindingOnce #1: %v", err)
	}
	if nextOffset != 107 {
		t.Fatalf("nextOffset = %d, want 107", nextOffset)
	}
	if getFileCalled.Load() {
		t.Fatalf("adapter unexpectedly called getFile for media attachment")
	}

	// Simulate restart (offset=0) with duplicate update_id 106 -> deduplicated!
	if _, err := adapter.PollBindingOnce(ctx, binding.GetBindingId(), 0); err != nil {
		t.Fatalf("PollBindingOnce #2 (duplicate): %v", err)
	}

	// Verify ONLY the 1 legitimate owner DM run was created and ZERO forbidden strings were persisted.
	var runCount int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM agent_runs WHERE session_id = ?`, binding.GetSessionId()).Scan(&runCount); err != nil || runCount != 1 {
		t.Fatalf("agent_runs count = %d, want 1 (err=%v)", runCount, err)
	}
	for _, forbidden := range []string{groupSecret, supergroupSecret, channelSecret, strangerSecret, mediaCaptionSecret} {
		var msgHits, auditHits int
		_ = database.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE content LIKE ?`, "%"+forbidden+"%").Scan(&msgHits)
		_ = database.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE payload_json LIKE ?`, "%"+forbidden+"%").Scan(&auditHits)
		if msgHits > 0 || auditHits > 0 {
			t.Fatalf("forbidden content %q leaked into storage (messages=%d audit=%d)", forbidden, msgHits, auditHits)
		}
	}

	// Verify MEM-017 DestinationChannel, recall_enabled=0, and non-extractable channel origin!
	var runID string
	if err := database.QueryRowContext(ctx, `SELECT id FROM agent_runs WHERE session_id = ?`, binding.GetSessionId()).Scan(&runID); err != nil {
		t.Fatal(err)
	}
	dest, err := repo.RunMemoryDestination(ctx, runID)
	if err != nil {
		t.Fatalf("RunMemoryDestination: %v", err)
	}
	if dest.DestinationKind != backendegress.DestinationChannel || dest.Destination != "telegram:telegram:555001" {
		t.Fatalf("RunMemoryDestination = %+v, want channel/telegram:telegram:555001", dest)
	}
	sessMem, err := repo.GetSessionMemorySettings(ctx, binding.GetSessionId())
	if err != nil || sessMem.Control.RecallEnabled == nil || *sessMem.Control.RecallEnabled {
		t.Fatalf("expected recall_enabled=false default on telegram session, got %+v err=%v", sessMem, err)
	}
	// Mark run completed and confirm LoadUserExtractionEvidence excludes channel-originated runs!
	if _, err := database.ExecContext(ctx, `UPDATE agent_runs SET status = 'completed' WHERE id = ?`, runID); err != nil {
		t.Fatal(err)
	}
	if _, eligible, err := repo.LoadUserExtractionEvidence(ctx, runID); err != nil || eligible {
		t.Fatalf("channel-originated run must NOT be eligible for auto memory extraction: eligible=%v err=%v", eligible, err)
	}

	// Enqueue reply and verify outbound delivery via sendMessage (plain text, link previews disabled).
	repoBinding, err := repo.GetChannelBinding(ctx, binding.GetBindingId())
	if err != nil {
		t.Fatal(err)
	}
	deliv, err := srv.EnqueueDeliverable(ctx, repoBinding, runID, "turn:"+runID, runID, repository.ChannelDeliveryReasonTurnReply, 1, "Reply with <b>no html injection</b>")
	if err != nil {
		t.Fatalf("EnqueueDeliverable: %v", err)
	}
	if err := adapter.DeliverPendingOnce(ctx); err != nil {
		t.Fatalf("DeliverPendingOnce: %v", err)
	}
	updated, err := repo.GetChannelDelivery(ctx, deliv.DeliveryID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != repository.ChannelDeliveryStatusSent || updated.PlatformMessageID != "4242" {
		t.Fatalf("delivery after send = %+v, want sent/4242", updated)
	}
	sentMu.Lock()
	defer sentMu.Unlock()
	if len(sentBodies) != 1 {
		t.Fatalf("sentBodies = %d, want 1", len(sentBodies))
	}
	if _, hasParseMode := sentBodies[0]["parse_mode"]; hasParseMode {
		t.Fatalf("parse_mode must be omitted for plain-text safety: %+v", sentBodies[0])
	}
	if sentBodies[0]["disable_web_page_preview"] != true {
		t.Fatalf("expected disable_web_page_preview=true: %+v", sentBodies[0])
	}
}

func TestTelegramAdapterCrashMidSendRecoveryAndImmediateRevocation(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	srv, repo, _, sealer, _ := newTestTelegramStack(t, clock)
	binding, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
		DisplayName:         "Crash Test DM",
		OwnerUserId:         "777001",
		DmChannelId:         "777001",
		BotToken:            testTelegramBotToken,
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	repoBinding, _ := repo.GetChannelBinding(ctx, binding.GetBindingId())

	// 1. Mid-send connection drop AFTER request bytes are written -> visibly UNCERTAIN (never replayed).
	var sendAttempts atomic.Int32
	dropServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sendAttempts.Add(1)
		_, _ = io.ReadAll(r.Body)
		if hj, ok := w.(http.Hijacker); ok {
			conn, _, err := hj.Hijack()
			if err == nil {
				_ = conn.Close()
				return
			}
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer dropServer.Close()

	adapter := NewAdapter(repo, sealer, channels.NewInternalServer(srv), Options{
		APIBaseURL:    dropServer.URL,
		HTTPClient:    dropServer.Client(),
		DeliveryLease: 10 * time.Second,
		Now:           clock,
	})

	d1, err := srv.EnqueueDeliverable(ctx, repoBinding, "", "turn:crash1", "crash1", repository.ChannelDeliveryReasonTurnReply, 1, "Maybe delivered")
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.DeliverPendingOnce(ctx); err != nil {
		t.Fatal(err)
	}
	got1, _ := repo.GetChannelDelivery(ctx, d1.DeliveryID)
	if got1.Status != repository.ChannelDeliveryStatusUncertain {
		t.Fatalf("mid-send drop status = %q, want uncertain", got1.Status)
	}
	// A second drain must NEVER replay the uncertain delivery!
	if err := adapter.DeliverPendingOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if sendAttempts.Load() != 1 {
		t.Fatalf("sendAttempts = %d, want 1 (uncertain must never be replayed)", sendAttempts.Load())
	}

	// 2. Process crash after claiming a lease -> RecoverExpiredDeliveries marks it uncertain without replay.
	d2, err := srv.EnqueueDeliverable(ctx, repoBinding, "", "turn:lease-expire", "lease-expire", repository.ChannelDeliveryReasonTurnReply, 1, "In-flight when crashed")
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := repo.ClaimOutboundChannelDeliveries(ctx, repository.ChannelPlatformTelegram, 1, 10*time.Second, now)
	if err != nil || len(claimed) != 1 || claimed[0].Delivery.DeliveryID != d2.DeliveryID {
		t.Fatalf("ClaimOutboundChannelDeliveries = (%+v, %v)", claimed, err)
	}
	now = now.Add(15 * time.Second)
	if err := srv.RecoverExpiredDeliveries(ctx); err != nil {
		t.Fatal(err)
	}
	got2, _ := repo.GetChannelDelivery(ctx, d2.DeliveryID)
	if got2.Status != repository.ChannelDeliveryStatusUncertain {
		t.Fatalf("expired in-flight lease status = %q, want uncertain", got2.Status)
	}

	// 3. Immediate revocation: revoking binding stops delivery and drops queued payloads content-free.
	d3, err := srv.EnqueueDeliverable(ctx, repoBinding, "", "turn:before-revoke", "before-revoke", repository.ChannelDeliveryReasonTurnReply, 1, "Do not send after revoke")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := srv.RevokeChannelBinding(ctx, &turingv1.RevokeChannelBindingRequest{BindingId: binding.GetBindingId()}); err != nil {
		t.Fatal(err)
	}
	got3, _ := repo.GetChannelDelivery(ctx, d3.DeliveryID)
	if got3.Status != repository.ChannelDeliveryStatusDropped || got3.PayloadText != "" {
		t.Fatalf("revoked delivery = %+v, want content-free dropped", got3)
	}
	// PollBindingOnce refuses revoked binding immediately.
	if _, err := adapter.PollBindingOnce(ctx, binding.GetBindingId(), 0); err == nil {
		t.Fatalf("expected PollBindingOnce to fail on revoked binding")
	}
}

func TestTelegramAdapterTokenRedactionOutageBackoffAndTypedGone(t *testing.T) {
	ctx := context.Background()
	srv, repo, _, sealer, _ := newTestTelegramStack(t, nil)

	// 1. Token redaction on transport errors (where net/http url.Error includes full URL with /bot<TOKEN>/...).
	closedSrv := httptest.NewServer(http.NotFoundHandler())
	closedURL := closedSrv.URL
	closedSrv.Close()

	adapter := NewAdapter(repo, sealer, channels.NewInternalServer(srv), Options{
		APIBaseURL:       closedURL,
		HTTPClient:       &http.Client{Timeout: 2 * time.Second},
		InitialBackoff:   50 * time.Millisecond,
		MaxOutageBackoff: 200 * time.Millisecond,
	})
	_, err := adapter.GetUpdates(ctx, testTelegramBotToken, 0, 1)
	if err == nil {
		t.Fatal("expected GetUpdates error against closed server")
	}
	if strings.Contains(err.Error(), testTelegramBotToken) || strings.Contains(err.Error(), "AABBCCDDEE") {
		t.Fatalf("GetUpdates error leaked Telegram bot token: %q", err.Error())
	}

	// 2. Production client (HTTPClient==nil) refuses insecure http:// URLs.
	prodAdapter := NewAdapter(repo, sealer, channels.NewInternalServer(srv), Options{
		APIBaseURL: "http://api.telegram.org",
	})
	if _, err := prodAdapter.GetUpdates(ctx, testTelegramBotToken, 0, 1); err == nil || !strings.Contains(err.Error(), "https") {
		t.Fatalf("expected https refusal in production mode, got %v", err)
	}

	// 3. Typed Telegram error classification: 429 -> DEFERRED, 401 -> DEFERRED (recoverable on rotation), 403 blocked -> GONE.
	var mode atomic.Int32
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch mode.Load() {
		case 1:
			w.WriteHeader(http.StatusTooManyRequests)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": false, "error_code": 429, "description": "Too Many Requests: retry after 12",
				"parameters": map[string]any{"retry_after": 12},
			})
		case 2:
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": false, "error_code": 401, "description": "Unauthorized",
			})
		case 3:
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": false, "error_code": 403, "description": "Forbidden: bot was blocked by the user",
			})
		}
	}))
	defer apiSrv.Close()

	testAdapter := NewAdapter(repo, sealer, channels.NewInternalServer(srv), Options{
		APIBaseURL:       apiSrv.URL,
		HTTPClient:       apiSrv.Client(),
		InitialBackoff:   50 * time.Millisecond,
		MaxOutageBackoff: 150 * time.Millisecond,
	})

	mode.Store(1)
	o429 := testAdapter.SendMessage(ctx, testTelegramBotToken, 555001, "hi")
	if o429.Kind != turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED || o429.RetryAfter != 12*time.Second {
		t.Fatalf("429 outcome = %+v, want DEFERRED/12s", o429)
	}

	mode.Store(2)
	o401 := testAdapter.SendMessage(ctx, testTelegramBotToken, 555001, "hi")
	if o401.Kind != turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED || o401.ReasonCode != "invalid_bot_token" {
		t.Fatalf("401 outcome = %+v, want DEFERRED/invalid_bot_token (not gone!)", o401)
	}

	mode.Store(3)
	o403 := testAdapter.SendMessage(ctx, testTelegramBotToken, 555001, "hi")
	if o403.Kind != turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_PLATFORM_GONE || o403.ReasonCode != "bot_blocked_by_user" {
		t.Fatalf("403 blocked outcome = %+v, want PLATFORM_GONE/bot_blocked_by_user", o403)
	}

	// 4. Bounded outage backoff caps cleanly at MaxOutageBackoff.
	b1 := testAdapter.recordPollFailure("chb-1", "poll_failed", 0)
	b2 := testAdapter.recordPollFailure("chb-1", "poll_failed", 0)
	b3 := testAdapter.recordPollFailure("chb-1", "poll_failed", 0)
	if b1 != 50*time.Millisecond || b2 != 100*time.Millisecond || b3 != 150*time.Millisecond {
		t.Fatalf("backoff sequence = (%s, %s, %s), want (50ms, 100ms, 150ms)", b1, b2, b3)
	}
	if st := testAdapter.OutageStatus("chb-1"); st.ConsecutiveFailures != 3 || st.CurrentBackoff != 150*time.Millisecond {
		t.Fatalf("OutageStatus = %+v, want 3/150ms", st)
	}
	testAdapter.recordPollSuccess("chb-1")
	if st := testAdapter.OutageStatus("chb-1"); st.ConsecutiveFailures != 0 {
		t.Fatalf("OutageStatus after recovery = %+v, want 0 failures", st)
	}
	if st := testAdapter.sendTimeout(); st >= testAdapter.deliveryLease {
		t.Fatalf("sendTimeout (%s) must stay strictly below deliveryLease (%s)", st, testAdapter.deliveryLease)
	}
}

type failingGateway struct {
	inner     GatewayClient
	failOnID  string
	callCount atomic.Int32
}

func (f *failingGateway) IngestChannelEvent(ctx context.Context, req *turingv1.IngestChannelEventRequest) (*turingv1.IngestChannelEventResponse, error) {
	f.callCount.Add(1)
	if req.GetPlatformEventId() == f.failOnID {
		return nil, context.DeadlineExceeded
	}
	return f.inner.IngestChannelEvent(ctx, req)
}

func (f *failingGateway) PollOutboundDeliveries(ctx context.Context, req *turingv1.PollOutboundDeliveriesRequest) (*turingv1.PollOutboundDeliveriesResponse, error) {
	return f.inner.PollOutboundDeliveries(ctx, req)
}

func (f *failingGateway) ReportDeliveryOutcome(ctx context.Context, req *turingv1.ReportDeliveryOutcomeRequest) (*turingv1.ReportDeliveryOutcomeResponse, error) {
	return f.inner.ReportDeliveryOutcome(ctx, req)
}

func TestTelegramAdapterOversizedBacklogRateLimitOffsetHoldAndLiveWorkerLifecycle(t *testing.T) {
	ctx := context.Background()

	t.Run("oversized stranger backlog shrinks limit down to 1 and still ingests owner message", func(t *testing.T) {
		srv, repo, database, sealer, _ := newTestTelegramStack(t, nil)
		binding, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
			Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
			DisplayName:         "Adaptive Limit DM",
			OwnerUserId:         "600001",
			DmChannelId:         "600001",
			BotToken:            testTelegramBotToken,
			ConsentAcknowledged: true,
		})
		if err != nil {
			t.Fatal(err)
		}

		// Queue 4 large stranger updates + 1 owner update. With MaxUpdatesRespBytes=2048,
		// a batch of 5 exceeds the cap, while limit=1 fits each update cleanly!
		allUpdates := []map[string]any{
			{"update_id": 201, "message": map[string]any{"message_id": 1, "from": map[string]any{"id": 999, "is_bot": false}, "chat": map[string]any{"id": 999, "type": "private"}, "text": strings.Repeat("X", 800)}},
			{"update_id": 202, "message": map[string]any{"message_id": 2, "from": map[string]any{"id": 999, "is_bot": false}, "chat": map[string]any{"id": 999, "type": "private"}, "text": strings.Repeat("Y", 800)}},
			{"update_id": 203, "message": map[string]any{"message_id": 3, "from": map[string]any{"id": 999, "is_bot": false}, "chat": map[string]any{"id": 999, "type": "private"}, "text": strings.Repeat("Z", 800)}},
			{"update_id": 204, "message": map[string]any{"message_id": 4, "from": map[string]any{"id": 600001, "is_bot": false}, "chat": map[string]any{"id": 600001, "type": "private"}, "text": "Owner gets through!"}},
		}
		var sawShrunkLimit atomic.Bool
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Offset int64 `json:"offset"`
				Limit  int   `json:"limit"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.Limit < maxUpdatesPerPoll {
				sawShrunkLimit.Store(true)
			}
			var batch []map[string]any
			for _, u := range allUpdates {
				id := int64(u["update_id"].(int))
				if id >= body.Offset {
					batch = append(batch, u)
					if len(batch) >= body.Limit {
						break
					}
				}
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": batch})
		}))
		defer ts.Close()

		adapter := NewAdapter(repo, sealer, channels.NewInternalServer(srv), Options{
			APIBaseURL:          ts.URL,
			HTTPClient:          ts.Client(),
			LongPollTimeout:     1,
			MaxUpdatesRespBytes: 2048,
		})
		var offset int64
		for range 5 {
			next, err := adapter.PollBindingOnce(ctx, binding.GetBindingId(), offset)
			if err != nil {
				t.Fatalf("PollBindingOnce(offset=%d): %v", offset, err)
			}
			offset = next
			if offset > 204 {
				break
			}
		}
		if !sawShrunkLimit.Load() {
			t.Fatal("expected adaptive limit halving to occur on oversized batch")
		}
		if offset != 205 {
			t.Fatalf("final offset = %d, want 205", offset)
		}
		var runs int
		if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM agent_runs WHERE session_id = ?`, binding.GetSessionId()).Scan(&runs); err != nil || runs != 1 {
			t.Fatalf("owner run count = %d (err=%v), want 1", runs, err)
		}
	})

	t.Run("offset is held on failing gateway and on inbound rate_limited backlog", func(t *testing.T) {
		now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
		clock := func() time.Time { return now }

		database, err := db.Open(":memory:")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = database.Close() }()
		if err := db.ApplyMigrations(ctx, database); err != nil {
			t.Fatal(err)
		}
		repo := repository.New(database)
		sealer, _ := secretbox.New(make([]byte, secretbox.KeySize))
		srv := channels.New(repo, sealer, events.NewBus(16), nil, audit.New(repo), channels.Options{
			InboundRateLimit:  2,
			InboundRateWindow: time.Minute,
			Now:               clock,
		})
		binding, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
			Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
			DisplayName:         "Backlog DM",
			OwnerUserId:         "600002",
			DmChannelId:         "600002",
			BotToken:            testTelegramBotToken,
			ConsentAcknowledged: true,
		})
		if err != nil {
			t.Fatal(err)
		}

		// 3 owner updates arrive at once with InboundRateLimit=2.
		updates := []map[string]any{
			{"update_id": 301, "message": map[string]any{"message_id": 1, "from": map[string]any{"id": 600002, "is_bot": false}, "chat": map[string]any{"id": 600002, "type": "private"}, "text": "msg 1"}},
			{"update_id": 302, "message": map[string]any{"message_id": 2, "from": map[string]any{"id": 600002, "is_bot": false}, "chat": map[string]any{"id": 600002, "type": "private"}, "text": "msg 2"}},
			{"update_id": 303, "message": map[string]any{"message_id": 3, "from": map[string]any{"id": 600002, "is_bot": false}, "chat": map[string]any{"id": 600002, "type": "private"}, "text": "msg 3"}},
		}
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Offset int64 `json:"offset"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			var batch []map[string]any
			for _, u := range updates {
				if int64(u["update_id"].(int)) >= body.Offset {
					batch = append(batch, u)
				}
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": batch})
		}))
		defer ts.Close()

		// First test transient gateway failure on update 302 -> offset holds at 302!
		fg := &failingGateway{inner: channels.NewInternalServer(srv), failOnID: "tg:302"}
		failAdapter := NewAdapter(repo, sealer, fg, Options{APIBaseURL: ts.URL, HTTPClient: ts.Client(), LongPollTimeout: 1, Now: clock})
		heldOffset, err := failAdapter.PollBindingOnce(ctx, binding.GetBindingId(), 0)
		if err == nil || heldOffset != 302 {
			t.Fatalf("transient ingest failure returned (offset=%d, err=%v), want (302, err)", heldOffset, err)
		}

		// Now switch to healthy gateway: 302 succeeds (2nd in window), 303 hits rate_limited -> offset holds at 303!
		okAdapter := NewAdapter(repo, sealer, channels.NewInternalServer(srv), Options{APIBaseURL: ts.URL, HTTPClient: ts.Client(), LongPollTimeout: 1, Now: clock})
		heldRateOffset, err := okAdapter.PollBindingOnce(ctx, binding.GetBindingId(), heldOffset)
		if err == nil || heldRateOffset != 303 {
			t.Fatalf("rate-limited backlog returned (offset=%d, err=%v), want (303, err)", heldRateOffset, err)
		}

		// Advance clock past rate-limit window -> 303 is ingested cleanly with zero message loss!
		now = now.Add(2 * time.Minute)
		finalOffset, err := okAdapter.PollBindingOnce(ctx, binding.GetBindingId(), heldRateOffset)
		if err != nil || finalOffset != 304 {
			t.Fatalf("post-window PollBindingOnce = (%d, %v), want (304, nil)", finalOffset, err)
		}
		var runs int
		if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM agent_runs WHERE session_id = ?`, binding.GetSessionId()).Scan(&runs); err != nil || runs != 3 {
			t.Fatalf("total ingested runs = %d (err=%v), want all 3 messages preserved", runs, err)
		}
	})

	t.Run("Start worker handles live polling, idle offset reset, token rotation, revocation, and clean Stop", func(t *testing.T) {
		var nowMu sync.Mutex
		now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
		clock := func() time.Time {
			nowMu.Lock()
			defer nowMu.Unlock()
			return now
		}

		srv, repo, database, sealer, _ := newTestTelegramStack(t, clock)
		const token1 = "700001000:AAAA1111BBBB2222CCCC3333DDDD4444"
		const token2 = "700001000:ZZZZ9999YYYY8888XXXX7777WWWW6666"

		binding, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
			Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
			DisplayName:         "Live Worker DM",
			OwnerUserId:         "700001",
			DmChannelId:         "700001",
			BotToken:            token1,
			ConsentAcknowledged: true,
		})
		if err != nil {
			t.Fatal(err)
		}

		var stage atomic.Int32
		var sawOffset5001 atomic.Bool
		var sawRotatedToken atomic.Bool
		var sawResetLowerID atomic.Bool
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Offset int64 `json:"offset"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			w.Header().Set("Content-Type", "application/json")
			if body.Offset == 5001 {
				sawOffset5001.Store(true)
			}
			if strings.Contains(r.URL.Path, token2) {
				sawRotatedToken.Store(true)
			}
			switch stage.Load() {
			case 0:
				stage.Store(1)
				_ = json.NewEncoder(w).Encode(map[string]any{
					"ok": true,
					"result": []map[string]any{
						{"update_id": 5000, "message": map[string]any{
							"message_id": 1, "from": map[string]any{"id": 700001, "is_bot": false},
							"chat": map[string]any{"id": 700001, "type": "private"}, "text": "initial live turn",
						}},
					},
				})
				return
			case 2:
				// After idle reset, offset drops back to 0 so lower update_id=42 is delivered!
				if body.Offset == 0 {
					stage.Store(3)
					sawResetLowerID.Store(true)
					_ = json.NewEncoder(w).Encode(map[string]any{
						"ok": true,
						"result": []map[string]any{
							{"update_id": 42, "message": map[string]any{
								"message_id": 2, "from": map[string]any{"id": 700001, "is_bot": false},
								"chat": map[string]any{"id": 700001, "type": "private"}, "text": "post-idle lower update_id",
							}},
						},
					})
					return
				}
			}
			time.Sleep(10 * time.Millisecond)
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": []any{}})
		}))
		defer ts.Close()

		adapter := NewAdapter(repo, sealer, channels.NewInternalServer(srv), Options{
			APIBaseURL:            ts.URL,
			HTTPClient:            ts.Client(),
			LongPollTimeout:       1,
			PollInterval:          20 * time.Millisecond,
			InitialBackoff:        10 * time.Millisecond,
			IdleOffsetResetWindow: time.Hour,
			Now:                   clock,
		})
		srv.AddOnBindingChanged(adapter.Refresh)
		adapter.Start(ctx)
		defer adapter.Stop()

		waitFor := func(desc string, cond func() bool) {
			t.Helper()
			deadline := time.Now().Add(3 * time.Second)
			for time.Now().Before(deadline) {
				if cond() {
					return
				}
				time.Sleep(15 * time.Millisecond)
			}
			t.Fatalf("timed out waiting for %s", desc)
		}

		// 1. Wait until initial live update is ingested AND the next poll sends offset=5001
		// (proving runBindingLoop has recorded lastUpdateAt at T0).
		waitFor("initial live turn and offset=5001", func() bool {
			var n int
			_ = database.QueryRowContext(ctx, `SELECT COUNT(*) FROM agent_runs WHERE session_id = ?`, binding.GetSessionId()).Scan(&n)
			return n == 1 && sawOffset5001.Load()
		})

		// 2. Set stage=2 first, then advance clock past IdleOffsetResetWindow so the
		// next poll resets offset to 0 and ingests lower update_id (42 < 5000).
		stage.Store(2)
		nowMu.Lock()
		now = now.Add(2 * time.Hour)
		nowMu.Unlock()
		waitFor("idle offset reset + lower update_id ingest", func() bool {
			var n int
			_ = database.QueryRowContext(ctx, `SELECT COUNT(*) FROM agent_runs WHERE session_id = ?`, binding.GetSessionId()).Scan(&n)
			return sawResetLowerID.Load() && n == 2
		})

		// 3. Rotate bot token -> supervisor restarts worker with token2.
		if _, err := srv.RotateChannelBindingTokens(ctx, &turingv1.RotateChannelBindingTokensRequest{
			BindingId: binding.GetBindingId(),
			BotToken:  token2,
		}); err != nil {
			t.Fatalf("RotateChannelBindingTokens: %v", err)
		}
		waitFor("rotated token polling", sawRotatedToken.Load)

		// 4. Revoke binding -> supervisor stops worker cleanly.
		if _, err := srv.RevokeChannelBinding(ctx, &turingv1.RevokeChannelBindingRequest{BindingId: binding.GetBindingId()}); err != nil {
			t.Fatalf("RevokeChannelBinding: %v", err)
		}
		waitFor("worker stopped after revocation", func() bool { return !adapter.hasActiveWorkers() })
	})
}
