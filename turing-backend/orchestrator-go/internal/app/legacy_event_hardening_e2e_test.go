package app

import (
	"context"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
)

func TestLegacyEventPayloadsScrubbedAndHardenedAcrossRestart(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "turing.db")
	const clientKey = "test-client-key"
	cfg := config.Config{
		ClientAPIKey:          clientKey,
		RuntimeToken:          "runtime-token",
		ApprovalConsumerToken: "approval-consumer-token",
		ApprovalJWTSecret:     "approval-jwt-secret",
		EgressSigningSecret:   "egress-signing-secret",
		DatabasePath:          dbPath,
		SkillsRoot:            filepath.Join(t.TempDir(), "skills"),
		TeamRoot:              filepath.Join(t.TempDir(), "team"),
		LocalModel:            "qwen2.5:7b",
		JobTimeoutMS:          300000,
		JobMaxAttempts:        3,
		ApprovalTTLMS:         65000,
	}

	first, err := New(cfg)
	if err != nil {
		t.Fatalf("first app.New: %v", err)
	}
	session, err := first.Repository.CreateSession(ctx, "Restart hardening")
	if err != nil {
		first.Stop()
		t.Fatalf("CreateSession: %v", err)
	}

	secrets := []string{
		"sk-legacy-system-secret-111",
		"sk-legacy-error-secret-222",
		"sk-legacy-unknown-secret-333",
		"sk-legacy-malformed-secret-444",
		"sk-injected-extra-on-delta-555",
	}
	legacyRows := []repository.AppendEventInput{
		{SessionID: session.SessionID, TraceID: "tr_1", Type: "system", PayloadJSON: `{"token":"` + secrets[0] + `","message":"internal"}`},
		{SessionID: session.SessionID, TraceID: "tr_1", Type: "TURING_EVENT_TYPE_ERROR", PayloadJSON: `{"error":"` + secrets[1] + `","stack":"trace"}`},
		{SessionID: session.SessionID, TraceID: "tr_1", Type: "legacy.unknown.event", PayloadJSON: `{"dump":"` + secrets[2] + `"}`},
		{SessionID: session.SessionID, TraceID: "tr_1", Type: "error", PayloadJSON: `malformed ` + secrets[3]},
	}
	var legacyIDs []string
	for _, row := range legacyRows {
		ev, err := first.Repository.AppendEvent(ctx, row)
		if err != nil {
			first.Stop()
			t.Fatalf("AppendEvent(%q): %v", row.Type, err)
		}
		legacyIDs = append(legacyIDs, ev.EventID)
	}
	allowedDelta, err := first.Repository.AppendEvent(ctx, repository.AppendEventInput{
		SessionID:   session.SessionID,
		TraceID:     "tr_1",
		Type:        "message.delta",
		PayloadJSON: `{"messageId":"msg_asst","delta":"safe text","secret":"` + secrets[4] + `"}`,
	})
	if err != nil {
		first.Stop()
		t.Fatalf("AppendEvent(message.delta): %v", err)
	}
	allowedNotice, err := first.Repository.AppendEvent(ctx, repository.AppendEventInput{
		SessionID:   session.SessionID,
		TraceID:     "tr_1",
		Type:        "agent.run.step",
		PayloadJSON: `{"note":"Using material recalled from earlier conversations","secret":"` + secrets[4] + `"}`,
	})
	if err != nil {
		first.Stop()
		t.Fatalf("AppendEvent(agent.run.step): %v", err)
	}
	first.Stop()

	// Restart on the same database file: startup scrub must erase legacy system,
	// error, and unknown rows at rest, and public reads must enforce allowlists.
	restarted, err := New(cfg)
	if err != nil {
		t.Fatalf("restarted app.New: %v", err)
	}
	defer restarted.Stop()

	for _, id := range legacyIDs {
		var stored string
		if err := restarted.database.QueryRowContext(ctx, `SELECT payload_json FROM events WHERE id = ?`, id).Scan(&stored); err != nil {
			t.Fatalf("select scrubbed event %s: %v", id, err)
		}
		if stored != "{}" {
			t.Fatalf("event %s was not scrubbed at rest on restart: %q", id, stored)
		}
	}

	lis := bufconn.Listen(1024 * 1024)
	go func() {
		_ = restarted.PublicServer.Serve(lis)
	}()
	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return lis.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("dial restarted public server: %v", err)
	}
	defer func() { _ = conn.Close() }()
	conn.Connect()

	authCtx := metadata.NewOutgoingContext(ctx, metadata.Pairs("authorization", "Bearer "+clientKey))
	eventClient := turingv1.NewEventServiceClient(conn)

	// Verify ListEvents.
	listed, err := eventClient.ListEvents(authCtx, &turingv1.ListEventsRequest{SessionId: session.SessionID, Limit: 500})
	if err != nil {
		t.Fatalf("ListEvents after restart: %v", err)
	}
	var sawDelta, sawNotice bool
	for _, ev := range listed.GetEvents() {
		for _, secret := range secrets {
			if strings.Contains(ev.String(), secret) {
				t.Fatalf("ListEvents after restart leaked %q: %s", secret, ev.String())
			}
		}
		switch ev.GetEventId() {
		case allowedDelta.EventID:
			sawDelta = true
			if got := ev.GetPayload().GetFields()["delta"].GetStringValue(); got != "safe text" {
				t.Fatalf("delta = %q, want safe text", got)
			}
			if got := ev.GetPayload().GetFields()["messageId"].GetStringValue(); got != "msg_asst" {
				t.Fatalf("messageId = %q, want msg_asst", got)
			}
		case allowedNotice.EventID:
			sawNotice = true
			if got := ev.GetPayload().GetFields()["note"].GetStringValue(); got != "Using material recalled from earlier conversations" {
				t.Fatalf("note = %q, want allowlisted recall notice", got)
			}
		}
	}
	if !sawDelta || !sawNotice {
		t.Fatalf("missing allowlisted events after restart: sawDelta=%v sawNotice=%v", sawDelta, sawNotice)
	}

	// Verify SubscribeSessionEvents replay after restart.
	subCtx, cancel := context.WithTimeout(authCtx, 5*time.Second)
	defer cancel()
	stream, err := eventClient.SubscribeSessionEvents(subCtx, &turingv1.SubscribeSessionEventsRequest{SessionId: session.SessionID})
	if err != nil {
		t.Fatalf("SubscribeSessionEvents after restart: %v", err)
	}
	for i := 0; i < len(listed.GetEvents()); i++ {
		ev, err := stream.Recv()
		if err != nil {
			t.Fatalf("SubscribeSessionEvents recv %d: %v", i, err)
		}
		for _, secret := range secrets {
			if strings.Contains(ev.String(), secret) {
				t.Fatalf("SubscribeSessionEvents after restart leaked %q: %s", secret, ev.String())
			}
		}
	}
}

func TestLegacyEventScrubMaintenanceContinuationDrainsOverflow(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "turing.db")
	cfg := config.Config{
		ClientAPIKey:          "maint-client-key",
		RuntimeToken:          "maint-runtime-token",
		ApprovalConsumerToken: "maint-approval-token",
		ApprovalJWTSecret:     "maint-jwt-secret",
		EgressSigningSecret:   "maint-egress-secret",
		DatabasePath:          dbPath,
		SkillsRoot:            filepath.Join(t.TempDir(), "skills"),
		TeamRoot:              filepath.Join(t.TempDir(), "team"),
		LocalModel:            "qwen2.5:7b",
		JobTimeoutMS:          300000,
		JobMaxAttempts:        3,
		ApprovalTTLMS:         65000,
	}

	// Seed 5 legacy rows across system, error, and unknown types.
	seeder, err := New(cfg)
	if err != nil {
		t.Fatalf("seeder app.New: %v", err)
	}
	session, err := seeder.Repository.CreateSession(ctx, "Overflow scrub")
	if err != nil {
		seeder.Stop()
		t.Fatalf("CreateSession: %v", err)
	}
	for i, evType := range []string{"system", "error", "legacy.one", "SYSTEM", "legacy.two"} {
		if _, err := seeder.Repository.AppendEvent(ctx, repository.AppendEventInput{
			SessionID:   session.SessionID,
			TraceID:     "tr_overflow",
			Type:        evType,
			PayloadJSON: `{"secret":"overflow-secret-` + string(rune('a'+i)) + `"}`,
		}); err != nil {
			seeder.Stop()
			t.Fatalf("AppendEvent %d: %v", i, err)
		}
	}
	seeder.Stop()

	// Lower the per-pass bound to 2 and control the maintenance clock.
	prevMax := legacyEventScrubMaxRows
	prevTicks := maintenanceTicks
	legacyEventScrubMaxRows = 2
	ticks := make(chan time.Time)
	maintenanceTicks = func(time.Duration) (<-chan time.Time, func()) {
		return ticks, func() {}
	}
	t.Cleanup(func() {
		legacyEventScrubMaxRows = prevMax
		maintenanceTicks = prevTicks
	})

	restarted, err := New(cfg)
	if err != nil {
		t.Fatalf("restarted app.New: %v", err)
	}
	defer restarted.Stop()

	countUnscrubbed := func() int {
		t.Helper()
		var n int
		if err := restarted.database.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM events WHERE session_id = ? AND payload_json <> '{}'`,
			session.SessionID,
		).Scan(&n); err != nil {
			t.Fatalf("count unscrubbed: %v", err)
		}
		return n
	}

	// Startup pass should scrub exactly 2 of the 5 legacy rows (leaving 3).
	if got := countUnscrubbed(); got != 3 {
		t.Fatalf("unscrubbed after bounded startup = %d, want 3", got)
	}

	// Two maintenance ticks should drain the remaining 3 rows (2 + 1).
	for tickNum, wantRemaining := range []int{1, 0} {
		ticks <- time.Now()
		deadline := time.Now().Add(2 * time.Second)
		for countUnscrubbed() != wantRemaining {
			if time.Now().After(deadline) {
				t.Fatalf("after maintenance tick %d: unscrubbed = %d, want %d", tickNum+1, countUnscrubbed(), wantRemaining)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
}
