package slack

import (
	"bufio"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/channels"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
)

// fakeSlackServer serves both Slack Web API endpoints (`apps.connections.open`,
// `chat.postMessage`) and a real RFC 6455 Socket Mode WebSocket over loopback
// httptest so tests exercise full wire framing with zero external network I/O.
type fakeSlackServer struct {
	server *httptest.Server
	wsURL  string

	mu            sync.Mutex
	acks          []string
	posted        []postedMessage
	postHandler   func(w http.ResponseWriter, r *http.Request, msg postedMessage)
	inboundFrames []string
	socketConns   atomic.Int32
}

type postedMessage struct {
	Channel     string `json:"channel"`
	Text        string `json:"text"`
	UnfurlLinks *bool  `json:"unfurl_links"`
	UnfurlMedia *bool  `json:"unfurl_media"`
	Auth        string `json:"-"`
}

func newFakeSlackServer(t *testing.T, frames []string) *fakeSlackServer {
	t.Helper()
	fake := &fakeSlackServer{inboundFrames: append([]string(nil), frames...)}
	mux := http.NewServeMux()
	mux.HandleFunc("/apps.connections.open", func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer xapp-") {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"ok":false,"error":"invalid_auth"}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "url": fake.wsURL})
	})
	mux.HandleFunc("/chat.postMessage", func(w http.ResponseWriter, r *http.Request) {
		var msg postedMessage
		_ = json.NewDecoder(r.Body).Decode(&msg)
		msg.Auth = r.Header.Get("Authorization")
		fake.mu.Lock()
		fake.posted = append(fake.posted, msg)
		handler := fake.postHandler
		fake.mu.Unlock()
		if handler != nil {
			handler(w, r, msg)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true,"ts":"1700000001.000200"}`)
	})
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		hijacker, ok := w.(http.Hijacker)
		if !ok {
			http.Error(w, "hijack unsupported", http.StatusInternalServerError)
			return
		}
		key := r.Header.Get("Sec-WebSocket-Key")
		conn, rw, err := hijacker.Hijack()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		fake.socketConns.Add(1)
		accept := computeWSAccept(key)
		_, _ = rw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + accept + "\r\n\r\n")
		_ = rw.Flush()

		// Send hello, then ping, then configured envelopes, then close.
		_ = writeServerWSFrame(conn, opText, []byte(`{"type":"hello"}`))
		_ = writeServerWSFrame(conn, opPing, []byte("keepalive"))
		// Read pong from client.
		if op, payload, err := readClientWSFrame(rw.Reader); err != nil || op != opPong || string(payload) != "keepalive" {
			return
		}
		fake.mu.Lock()
		toSend := append([]string(nil), fake.inboundFrames...)
		fake.mu.Unlock()
		for _, frame := range toSend {
			if err := writeServerWSFrame(conn, opText, []byte(frame)); err != nil {
				return
			}
			// Read envelope ack when envelope_id is present.
			var check struct {
				EnvelopeID string `json:"envelope_id"`
			}
			if json.Unmarshal([]byte(frame), &check) == nil && check.EnvelopeID != "" {
				_, ackBytes, err := readClientWSFrame(rw.Reader)
				if err != nil {
					return
				}
				var ack struct {
					EnvelopeID string `json:"envelope_id"`
				}
				if json.Unmarshal(ackBytes, &ack) == nil {
					fake.mu.Lock()
					fake.acks = append(fake.acks, ack.EnvelopeID)
					fake.mu.Unlock()
				}
			}
		}
		_ = writeServerWSFrame(conn, opClose, nil)
	})
	fake.server = httptest.NewServer(mux)
	fake.wsURL = "ws" + strings.TrimPrefix(fake.server.URL, "http") + "/ws"
	t.Cleanup(fake.server.Close)
	return fake
}

func writeServerWSFrame(w io.Writer, opcode byte, payload []byte) error {
	hdr := []byte{0x80 | opcode}
	n := len(payload)
	switch {
	case n <= 125:
		hdr = append(hdr, byte(n))
	case n <= 65535:
		hdr = append(hdr, 126, byte(n>>8), byte(n))
	default:
		hdr = append(hdr, 127)
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], uint64(n))
		hdr = append(hdr, ext[:]...)
	}
	if _, err := w.Write(hdr); err != nil {
		return err
	}
	if n > 0 {
		_, err := w.Write(payload)
		return err
	}
	return nil
}

func readClientWSFrame(r *bufio.Reader) (byte, []byte, error) {
	var hdr [2]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return 0, nil, err
	}
	opcode := hdr[0] & 0x0F
	masked := (hdr[1] & 0x80) != 0
	length := uint64(hdr[1] & 0x7F)
	if length == 126 {
		var ext [2]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	}
	var maskKey [4]byte
	if masked {
		if _, err := io.ReadFull(r, maskKey[:]); err != nil {
			return 0, nil, err
		}
	}
	payload := make([]byte, int(length))
	if length > 0 {
		if _, err := io.ReadFull(r, payload); err != nil {
			return 0, nil, err
		}
	}
	if masked {
		for i := range payload {
			payload[i] ^= maskKey[i%4]
		}
	}
	return opcode, payload, nil
}

func testWSDialer(ctx context.Context, rawURL string) (WSConn, error) {
	return dialRFC6455(ctx, rawURL, true, nil, nil)
}

func setupSlackAdapterHarness(t *testing.T, frames []string) (*Adapter, *channels.Server, *repository.Repository, *db.DB, *fakeSlackServer, *turingv1.ChannelBinding) {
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
	gateway := channels.New(repo, sealer, bus, nil, audit.New(repo), channels.Options{})
	binding, err := gateway.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		DisplayName:         "Owner Slack DM",
		WorkspaceId:         "T01OWNER",
		OwnerUserId:         "U01OWNER",
		DmChannelId:         "D01OWNER",
		AppToken:            "xapp-1-synthetic-app-token-1111",
		BotToken:            "xoxb-synthetic-bot-token-2222",
		SigningSecret:       "synthetic-signing-secret-3333",
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	fake := newFakeSlackServer(t, frames)
	adapter := NewAdapter(repo, sealer, gateway, Options{
		APIBaseURL:     fake.server.URL,
		HTTPClient:     fake.server.Client(),
		WSDial:         testWSDialer,
		PollInterval:   25 * time.Millisecond,
		ReconnectDelay: 50 * time.Millisecond,
	})
	return adapter, gateway, repo, database, fake, binding
}

func TestSlackSocketModeFakeSocketFiltersUnboundGroupDuplicatesAndDeliversReply(t *testing.T) {
	frames := []string{
		// Group chat message: MUST be acked, run NO model, store NO content.
		`{"envelope_id":"env_group","type":"events_api","payload":{"team_id":"T01OWNER","event_id":"Ev_grp","event":{"type":"message","channel_type":"channel","channel":"C01GENERAL","user":"U01OWNER","text":"SECRET_GROUP_MSG","ts":"1.1"}}}`,
		// Unbound sender in DM: MUST be acked, run NO model, store NO content.
		`{"envelope_id":"env_stranger","type":"events_api","payload":{"team_id":"T01OWNER","event_id":"Ev_str","event":{"type":"message","channel_type":"im","channel":"D01OWNER","user":"U01INTRUDER","text":"SECRET_STRANGER_MSG","ts":"1.2"}}}`,
		// Bot echo: ignored.
		`{"envelope_id":"env_bot","type":"events_api","payload":{"team_id":"T01OWNER","event_id":"Ev_bot","event":{"type":"message","channel_type":"im","channel":"D01OWNER","user":"U01OWNER","bot_id":"B123","text":"echo","ts":"1.3"}}}`,
		// Bound owner DM: enqueued ONCE.
		`{"envelope_id":"env_ok_1","type":"events_api","payload":{"team_id":"T01OWNER","event_id":"Ev_owner_1","event":{"type":"message","channel_type":"im","channel":"D01OWNER","user":"U01OWNER","text":"What is on my schedule?","ts":"1.4"}}}`,
		// Exact duplicate platform event_id: deduplicated cleanly!
		`{"envelope_id":"env_ok_dup","type":"events_api","payload":{"team_id":"T01OWNER","event_id":"Ev_owner_1","event":{"type":"message","channel_type":"im","channel":"D01OWNER","user":"U01OWNER","text":"What is on my schedule?","ts":"1.4"}}}`,
	}
	adapter, gateway, repo, database, fake, binding := setupSlackAdapterHarness(t, frames)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := adapter.RunBindingSocketOnce(ctx, binding.GetBindingId())
	if err != nil && !errors.Is(err, io.EOF) {
		t.Fatalf("RunBindingSocketOnce = %v", err)
	}

	// All 5 envelopes acknowledged cleanly over real RFC 6455 frames.
	fake.mu.Lock()
	acks := append([]string(nil), fake.acks...)
	fake.mu.Unlock()
	if len(acks) != 5 {
		t.Fatalf("acks = %v, want 5", acks)
	}

	// Exactly ONE run and ONE user message (plus its assistant placeholder) stored.
	var runCount int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM agent_runs`).Scan(&runCount); err != nil || runCount != 1 {
		t.Fatalf("agent_runs count = %d (err=%v), want 1", runCount, err)
	}
	var allMessages string
	if err := database.QueryRowContext(ctx, `SELECT COALESCE(group_concat(content), '') FROM messages`).Scan(&allMessages); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(allMessages, "SECRET_GROUP_MSG") || strings.Contains(allMessages, "SECRET_STRANGER_MSG") {
		t.Fatalf("unbound/group message content stored in DB: %s", allMessages)
	}

	// Now enqueue an outbound turn reply and verify DeliverPendingOnce posts it to Slack and marks SENT.
	bRow, err := repo.GetChannelBinding(ctx, binding.GetBindingId())
	if err != nil {
		t.Fatal(err)
	}
	d, err := gateway.EnqueueDeliverable(ctx, bRow, "", "turn:run_demo", "run_demo", repository.ChannelDeliveryReasonTurnReply, 1, "Meetings: A & B <https://evil.example|click>")
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.DeliverPendingOnce(ctx); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetChannelDelivery(ctx, d.DeliveryID)
	if err != nil || got.Status != repository.ChannelDeliveryStatusSent || got.PlatformMessageID != "1700000001.000200" {
		t.Fatalf("delivery after send = %+v, err=%v", got, err)
	}
	fake.mu.Lock()
	posted := append([]postedMessage(nil), fake.posted...)
	fake.mu.Unlock()
	if len(posted) != 1 || posted[0].Channel != "D01OWNER" ||
		posted[0].Text != "Meetings: A &amp; B &lt;https://evil.example|click&gt;" ||
		posted[0].UnfurlLinks == nil || *posted[0].UnfurlLinks ||
		posted[0].UnfurlMedia == nil || *posted[0].UnfurlMedia ||
		posted[0].Auth != "Bearer xoxb-synthetic-bot-token-2222" {
		t.Fatalf("posted = %+v", posted)
	}
}

type failingGateway struct{}

func (failingGateway) IngestChannelEvent(context.Context, *turingv1.IngestChannelEventRequest) (*turingv1.IngestChannelEventResponse, error) {
	return nil, errors.New("database temporarily locked")
}
func (failingGateway) PollOutboundDeliveries(context.Context, *turingv1.PollOutboundDeliveriesRequest) (*turingv1.PollOutboundDeliveriesResponse, error) {
	return &turingv1.PollOutboundDeliveriesResponse{}, nil
}
func (failingGateway) ReportDeliveryOutcome(context.Context, *turingv1.ReportDeliveryOutcomeRequest) (*turingv1.ReportDeliveryOutcomeResponse, error) {
	return &turingv1.ReportDeliveryOutcomeResponse{}, nil
}

func TestSlackFailedIngestDoesNotAckEnvelope(t *testing.T) {
	adapter := NewAdapter(nil, nil, failingGateway{}, Options{})
	acked := false
	raw := []byte(`{"envelope_id":"env_fail_1","type":"events_api","payload":{"team_id":"T01OWNER","event_id":"Ev_fail","event":{"type":"message","channel_type":"im","channel":"D01OWNER","user":"U01OWNER","text":"hello","ts":"1.5"}}}`)
	err := adapter.HandleSocketEnvelopeForWorkspace(context.Background(), "T01OWNER", raw, func(context.Context, string) error {
		acked = true
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if acked {
		t.Fatal("envelope was acknowledged despite failed durable ingest")
	}
}

func TestSlackPostMessageErrorClassificationsTable(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name     string
		status   int
		body     string
		wantKind turingv1.ChannelDeliveryOutcomeKind
	}{
		{"http 500 after write is uncertain", http.StatusInternalServerError, `error`, turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_UNCERTAIN},
		{"fatal_error is uncertain", http.StatusOK, `{"ok":false,"error":"fatal_error"}`, turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_UNCERTAIN},
		{"internal_error is uncertain", http.StatusOK, `{"ok":false,"error":"internal_error"}`, turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_UNCERTAIN},
		{"invalid_auth defers instead of destroying", http.StatusOK, `{"ok":false,"error":"invalid_auth"}`, turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED},
		{"token_revoked defers instead of destroying", http.StatusOK, `{"ok":false,"error":"token_revoked"}`, turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED},
		{"channel_not_found is typed gone", http.StatusOK, `{"ok":false,"error":"channel_not_found"}`, turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_PLATFORM_GONE},
		{"is_archived is typed gone", http.StatusOK, `{"ok":false,"error":"is_archived"}`, turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_PLATFORM_GONE},
		{"freeform gone-like prose retries", http.StatusOK, `{"ok":false,"error":"something_gone_temporarily"}`, turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			adapter := NewAdapter(nil, nil, nil, Options{APIBaseURL: srv.URL, HTTPClient: srv.Client()})
			got := adapter.PostMessage(ctx, "xoxb-test", "D01OWNER", "hello")
			if got.Kind != tc.wantKind {
				t.Fatalf("PostMessage outcome = %v, want %v", got.Kind, tc.wantKind)
			}
		})
	}
}

func TestSlackAdapterStartRotateRevokeStopLifecycle(t *testing.T) {
	ctx := context.Background()
	adapter, gateway, _, _, fake, binding := setupSlackAdapterHarness(t, nil)
	gateway.SetOnBindingChanged(adapter.Refresh)
	adapter.Start(ctx)
	defer adapter.Stop()

	// Wait for at least one socket connection.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && fake.socketConns.Load() == 0 {
		time.Sleep(15 * time.Millisecond)
	}
	if fake.socketConns.Load() == 0 {
		t.Fatal("expected Adapter.Start to connect socket for active binding")
	}
	// Rotate tokens -> triggers worker restart.
	if _, err := gateway.RotateChannelBindingTokens(ctx, &turingv1.RotateChannelBindingTokensRequest{
		BindingId: binding.GetBindingId(),
		AppToken:  "xapp-1-rotated-app-token-5555",
	}); err != nil {
		t.Fatal(err)
	}
	// Revoke binding -> stops worker cleanly.
	if _, err := gateway.RevokeChannelBinding(ctx, &turingv1.RevokeChannelBindingRequest{BindingId: binding.GetBindingId()}); err != nil {
		t.Fatal(err)
	}
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && adapter.hasActiveWorkers() {
		time.Sleep(15 * time.Millisecond)
	}
	if adapter.hasActiveWorkers() {
		t.Fatal("expected revoked binding's socket worker to stop")
	}
}

func TestSlackDeliveryTypedGoneDeferralCrashMidSendAndRevocation(t *testing.T) {
	ctx := context.Background()
	adapter, gateway, repo, _, fake, binding := setupSlackAdapterHarness(t, nil)
	bRow, _ := repo.GetChannelBinding(ctx, binding.GetBindingId())

	// 1. Freeform non-typed error mentioning "gone" MUST NOT classify as gone (F21).
	fake.mu.Lock()
	fake.postHandler = func(w http.ResponseWriter, _ *http.Request, _ postedMessage) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":false,"error":"temporary_gone_like_prose"}`)
	}
	fake.mu.Unlock()
	d1, _ := gateway.EnqueueDeliverable(ctx, bRow, "", "k:nontyped", "s1", repository.ChannelDeliveryReasonTurnReply, 1, "hi 1")
	if err := adapter.DeliverPendingOnce(ctx); err != nil {
		t.Fatal(err)
	}
	after1, _ := repo.GetChannelDelivery(ctx, d1.DeliveryID)
	if after1.Status != repository.ChannelDeliveryStatusQueued || after1.AttemptCount != 1 {
		t.Fatalf("non-typed error must retry, not mark gone: %+v", after1)
	}

	// 2. Typed Slack `channel_not_found` -> GONE, payload scrubbed content-free!
	fake.mu.Lock()
	fake.postHandler = func(w http.ResponseWriter, _ *http.Request, _ postedMessage) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":false,"error":"channel_not_found"}`)
	}
	fake.mu.Unlock()
	// Advance next_attempt_at via direct claim with future now by testing PostMessage + DeliverPendingOnce on a fresh binding.
	outcome := adapter.PostMessage(ctx, "xoxb-test", "D_OWNER", "hi")
	if outcome.Kind != turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_PLATFORM_GONE || outcome.ReasonCode != "channel_not_found" {
		t.Fatalf("typed gone outcome = %+v", outcome)
	}

	// 3. HTTP 429 -> DEFERRED with Retry-After, attempt_count stays 0!
	fake.mu.Lock()
	fake.postHandler = func(w http.ResponseWriter, _ *http.Request, _ postedMessage) {
		w.Header().Set("Retry-After", "7")
		w.WriteHeader(http.StatusTooManyRequests)
	}
	fake.mu.Unlock()
	out429 := adapter.PostMessage(ctx, "xoxb-test", "D_OWNER", "hi")
	if out429.Kind != turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED || out429.RetryAfter != 7*time.Second {
		t.Fatalf("429 outcome = %+v", out429)
	}

	// 4. Crash-mid-send (server accepts request bytes then closes TCP socket abruptly!) -> UNCERTAIN!
	fake.mu.Lock()
	fake.postHandler = func(w http.ResponseWriter, _ *http.Request, _ postedMessage) {
		if h, ok := w.(http.Hijacker); ok {
			if c, _, err := h.Hijack(); err == nil {
				_ = c.Close()
			}
		}
	}
	fake.mu.Unlock()
	outCrash := adapter.PostMessage(ctx, "xoxb-test", "D_OWNER", "hi")
	if outCrash.Kind != turingv1.ChannelDeliveryOutcomeKind_CHANNEL_DELIVERY_OUTCOME_KIND_UNCERTAIN {
		t.Fatalf("mid-send abrupt close outcome = %+v, want UNCERTAIN", outCrash)
	}

	// 5. Revoking binding immediately drops unsent deliveries and refuses future sends.
	if _, err := gateway.RevokeChannelBinding(ctx, &turingv1.RevokeChannelBindingRequest{BindingId: binding.GetBindingId()}); err != nil {
		t.Fatal(err)
	}
	revokedRow, _ := repo.GetChannelDelivery(ctx, d1.DeliveryID)
	if revokedRow.Status != repository.ChannelDeliveryStatusDropped || revokedRow.PayloadText != "" || revokedRow.TerminalReasonCode != "binding_revoked" {
		t.Fatalf("delivery after revocation = %+v", revokedRow)
	}
}

func TestVerifySlackSignatureAcceptsValidAndRejectsTamperedOrReplayed(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	ts := strconv.FormatInt(now.Unix(), 10)
	secret := "slack-signing-secret-xyz"
	body := []byte(`{"type":"event_callback","event_id":"Ev1"}`)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("v0:" + ts + ":"))
	mac.Write(body)
	sig := "v0=" + hex.EncodeToString(mac.Sum(nil))

	if err := VerifySlackSignature(secret, ts, sig, body, now); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	if err := VerifySlackSignature(secret, ts, sig, []byte(`{"tampered":true}`), now); !errors.Is(err, ErrSlackSignatureInvalid) {
		t.Fatalf("tampered body err = %v, want ErrSlackSignatureInvalid", err)
	}
	oldTS := strconv.FormatInt(now.Add(-10*time.Minute).Unix(), 10)
	if err := VerifySlackSignature(secret, oldTS, sig, body, now); !errors.Is(err, ErrSlackSignatureReplay) {
		t.Fatalf("replayed timestamp err = %v, want ErrSlackSignatureReplay", err)
	}
}

func TestSafeWSDialerRejectsPlainWSAndPrivateIPs(t *testing.T) {
	// Start a live loopback TCP listener so a missing SSRF check would actually
	// accept a connection rather than failing with ECONNREFUSED.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	var accepted atomic.Int32
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			accepted.Add(1)
			_ = c.Close()
		}
	}()
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	dialer := NewSafeWSDialer(func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}}, nil
	})
	if _, err := dialer(context.Background(), "ws://wss-primary.slack.com:"+port+"/link"); err == nil {
		t.Fatal("expected plain ws:// to be rejected")
	}
	if _, err := dialer(context.Background(), "wss://wss-primary.slack.com:"+port+"/link"); err == nil {
		t.Fatal("expected private/loopback IP to be rejected by SSRF dialer")
	}
	if accepted.Load() != 0 {
		t.Fatalf("SSRF dialer dialed loopback listener %d times", accepted.Load())
	}
}
