package channels

import (
	"context"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	memorysvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/memory"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func newTestChannelServer(t *testing.T, opts Options) (*Server, *repository.Repository, *db.DB, *events.Bus) {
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
	srv := New(repo, sealer, bus, nil, audit.New(repo), opts)
	return srv, repo, database, bus
}

func TestChannelFacetsEnforcePublicInternalSplit(t *testing.T) {
	srv, _, _, _ := newTestChannelServer(t, Options{})
	ctx := context.Background()
	pub := NewPublicServer(srv)
	internal := NewInternalServer(srv)

	if _, err := pub.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("public IngestChannelEvent = %v, want PermissionDenied", err)
	}
	if _, err := pub.PollOutboundDeliveries(ctx, &turingv1.PollOutboundDeliveriesRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("public PollOutboundDeliveries = %v, want PermissionDenied", err)
	}
	if _, err := pub.ReportDeliveryOutcome(ctx, &turingv1.ReportDeliveryOutcomeRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("public ReportDeliveryOutcome = %v, want PermissionDenied", err)
	}
	if _, err := internal.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal CreateChannelBinding = %v, want PermissionDenied", err)
	}
	if _, err := internal.ListChannelBindings(ctx, &turingv1.ListChannelBindingsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal ListChannelBindings = %v, want PermissionDenied", err)
	}
	if _, err := internal.RevokeChannelBinding(ctx, &turingv1.RevokeChannelBindingRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal RevokeChannelBinding = %v, want PermissionDenied", err)
	}
}

func TestCreateChannelBindingRefusesGroupChannelsAndMissingConsent(t *testing.T) {
	srv, _, _, _ := newTestChannelServer(t, Options{})
	ctx := context.Background()

	_, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		DisplayName:         "Slack DM",
		WorkspaceId:         "T12345",
		OwnerUserId:         "U12345",
		DmChannelId:         "D12345",
		AppToken:            "xapp-1-test-token-1234",
		BotToken:            "xoxb-test-bot-token-5678",
		ConsentAcknowledged: false,
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("missing consent err = %v, want PermissionDenied", err)
	}

	_, err = srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		DisplayName:         "Group Channel",
		WorkspaceId:         "T12345",
		OwnerUserId:         "U12345",
		DmChannelId:         "C99999",
		AppToken:            "xapp-1-test-token-1234",
		BotToken:            "xoxb-test-bot-token-5678",
		ConsentAcknowledged: true,
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("group channel binding err = %v, want InvalidArgument", err)
	}
}

func TestIngestRefusesGroupAndUnboundWithoutStoringContentAndDeduplicatesBoundDM(t *testing.T) {
	srv, repo, database, _ := newTestChannelServer(t, Options{})
	ctx := context.Background()

	binding, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		DisplayName:         "Owner Slack DM",
		WorkspaceId:         "T11111",
		OwnerUserId:         "U11111",
		DmChannelId:         "D11111",
		AppToken:            "xapp-1-secret-app-9999",
		BotToken:            "xoxb-secret-bot-8888",
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	const groupSecret = "TOP_SECRET_GROUP_TEXT_NEVER_STORE"
	const strangerSecret = "STRANGER_DM_TEXT_NEVER_STORE"

	// 1. Group chat rejected with zero storage.
	resp, err := srv.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		WorkspaceId:     "T11111",
		SenderUserId:    "U11111",
		ChannelId:       "C22222",
		ChannelType:     "channel",
		PlatformEventId: "Ev_group_1",
		MessageText:     groupSecret,
	})
	if err != nil || resp.GetStatus() != turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_REJECTED || resp.GetRejectionReason() != "group_chat_not_allowed" {
		t.Fatalf("group ingest = %+v, err = %v", resp, err)
	}

	// 2. Unbound sender in a DM rejected with zero storage.
	resp, err = srv.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		WorkspaceId:     "T11111",
		SenderUserId:    "U99999",
		ChannelId:       "D11111",
		ChannelType:     "im",
		PlatformEventId: "Ev_stranger_1",
		MessageText:     strangerSecret,
	})
	if err != nil || resp.GetStatus() != turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_REJECTED || resp.GetRejectionReason() != "unbound_sender_or_channel" {
		t.Fatalf("unbound ingest = %+v, err = %v", resp, err)
	}

	for _, table := range []string{"messages", "agent_runs", "channel_inbound_events"} {
		var count int
		if err := database.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table).Scan(&count); err != nil || count != 0 {
			t.Fatalf("%s count = %d (err=%v), want 0 after rejected traffic", table, count, err)
		}
	}
	var auditPayloads string
	if err := database.QueryRowContext(ctx, "SELECT COALESCE(group_concat(payload_json), '') FROM audit_logs").Scan(&auditPayloads); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(auditPayloads, groupSecret) || strings.Contains(auditPayloads, strangerSecret) {
		t.Fatalf("rejected message text leaked into audit_logs: %s", auditPayloads)
	}

	// 3. Bound owner DM enqueues a run and deduplicates retries by event_id.
	first, err := srv.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		WorkspaceId:     "T11111",
		SenderUserId:    "U11111",
		ChannelId:       "D11111",
		ChannelType:     "im",
		PlatformEventId: "Ev_owner_1",
		MessageText:     "Summarize my day",
	})
	if err != nil || first.GetStatus() != turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_ENQUEUED || first.GetRunId() == "" || first.GetSessionId() != binding.GetSessionId() {
		t.Fatalf("owner ingest = %+v, err = %v", first, err)
	}

	dup, err := srv.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		WorkspaceId:     "T11111",
		SenderUserId:    "U11111",
		ChannelId:       "D11111",
		ChannelType:     "im",
		PlatformEventId: "Ev_owner_1",
		MessageText:     "Summarize my day",
	})
	if err != nil || dup.GetStatus() != turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_DUPLICATE || dup.GetRunId() != first.GetRunId() {
		t.Fatalf("duplicate ingest = %+v, err = %v", dup, err)
	}

	// 4. A later message is a NEW run (F4 / CHN-002).
	second, err := srv.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		WorkspaceId:     "T11111",
		SenderUserId:    "U11111",
		ChannelId:       "D11111",
		ChannelType:     "im",
		PlatformEventId: "Ev_owner_2",
		MessageText:     "Follow-up question",
	})
	if err != nil || second.GetStatus() != turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_ENQUEUED || second.GetRunId() == first.GetRunId() {
		t.Fatalf("second ingest = %+v, err = %v", second, err)
	}

	// 5. Verify MEM-017 DestinationChannel is resolved for the channel run!
	dest, err := repo.RunMemoryDestination(ctx, first.GetRunId())
	if err != nil {
		t.Fatal(err)
	}
	if dest.DestinationKind != "channel" || dest.Destination != "slack:T11111:D11111" {
		t.Fatalf("RunMemoryDestination = %+v, want channel slack:T11111:D11111", dest)
	}
}

func TestOversizeDeliverableUsesPointerOrContentFreeDropAndProgressSendsNothing(t *testing.T) {
	srv, repo, _, bus := newTestChannelServer(t, Options{MaxPayloadBytes: 64})
	ctx := context.Background()

	bindingPtr, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform: turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK, DisplayName: "Pointer DM",
		WorkspaceId: "T11111", OwnerUserId: "U11111", DmChannelId: "D11111",
		AppToken: "xapp-1-token-aaaa", BotToken: "xoxb-token-bbbb", ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	bindingRefuse, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform: turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK, DisplayName: "Strict DM",
		WorkspaceId: "T22222", OwnerUserId: "U22222", DmChannelId: "D22222",
		AppToken: "xapp-1-token-cccc", BotToken: "xoxb-token-dddd", ConsentAcknowledged: true,
		DisablePointerFallback: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	bPtr, _ := repo.GetChannelBinding(ctx, bindingPtr.GetBindingId())
	bRef, _ := repo.GetChannelBinding(ctx, bindingRefuse.GetBindingId())

	longText := strings.Repeat("word ", 40)
	dPtr, err := srv.EnqueueDeliverable(ctx, bPtr, "run_1", "turn:run_1", "run_1", repository.ChannelDeliveryReasonTurnReply, 1, longText)
	if err != nil || !dPtr.IsPointerOnly || dPtr.Status != repository.ChannelDeliveryStatusQueued {
		t.Fatalf("pointer deliverable = %+v, err = %v", dPtr, err)
	}
	if strings.Contains(dPtr.PayloadText, "word word") {
		t.Fatalf("pointer fallback must not silently truncate original content: %q", dPtr.PayloadText)
	}

	dRef, err := srv.EnqueueDeliverable(ctx, bRef, "run_2", "turn:run_2", "run_2", repository.ChannelDeliveryReasonTurnReply, 1, longText)
	if err != nil || dRef.Status != repository.ChannelDeliveryStatusDropped || dRef.PayloadText != "" || dRef.TerminalReasonCode != "payload_oversize_refused" {
		t.Fatalf("refused oversize deliverable = %+v, err = %v", dRef, err)
	}

	// Start watcher and blast progress / started / retrying / queued / token events: MUST send NOTHING!
	srv.StartWatcher()
	t.Cleanup(srv.StopWatcher)
	for _, evType := range []string{"agent.run.queued", "agent.run.started", "agent.run.running", "token.delta", "tool.call.before", "agent.run.retrying"} {
		bus.Publish(events.Event{SessionID: bPtr.SessionID, RunID: "run_noise", Type: evType, PayloadJSON: `{}`})
	}
	// Publish approval.requested for a channel-originated run -> MUST produce one actionable_obligation!
	ingested, err := srv.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		WorkspaceId:     "T11111",
		SenderUserId:    "U11111",
		ChannelId:       "D11111",
		ChannelType:     "im",
		PlatformEventId: "Ev_watch_1",
		MessageText:     "Run a tool",
	})
	if err != nil || ingested.GetStatus() != turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_ENQUEUED {
		t.Fatalf("ingest for watcher = %+v, err = %v", ingested, err)
	}
	bus.Publish(events.Event{EventID: "ev_appr_1", SessionID: bPtr.SessionID, RunID: ingested.GetRunId(), Type: "approval.requested", PayloadJSON: `{}`})

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		list, err := repo.ListChannelDeliveries(ctx, bPtr.BindingID, 20)
		if err != nil {
			t.Fatal(err)
		}
		if len(list) == 2 { // 1 from dPtr + 1 from approval.requested; ZERO from noise!
			var foundApproval bool
			for _, d := range list {
				if d.Reason == repository.ChannelDeliveryReasonActionableObligation {
					foundApproval = true
				}
			}
			if !foundApproval {
				t.Fatalf("expected actionable_obligation delivery, got %+v", list)
			}
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	list, _ := repo.ListChannelDeliveries(ctx, bPtr.BindingID, 20)
	t.Fatalf("expected 2 deliveries (pointer + approval obligation, zero progress noise), got %d: %+v", len(list), list)
}

func TestWatcherIgnoresNativeRunsAndReconcilesCompletedChannelRunsAfterRestart(t *testing.T) {
	srv, repo, database, bus := newTestChannelServer(t, Options{})
	ctx := context.Background()

	// Create a session and enqueue a pre-binding native run BEFORE binding.
	sess, err := repo.CreateSession(ctx, "Shared Session")
	if err != nil {
		t.Fatal(err)
	}
	nativeRun, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: sess.SessionID, Content: "Native desktop turn", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	binding, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform: turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK, DisplayName: "Shared DM",
		WorkspaceId: "T77777", OwnerUserId: "U77777", DmChannelId: "D77777",
		SessionId: sess.SessionID,
		AppToken:  "xapp-1-token-7777", BotToken: "xoxb-token-7777", ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Mark native run completed and publish on bus while watcher is active: MUST NOT post to Slack!
	if _, err := database.ExecContext(ctx, `UPDATE messages SET content = 'PRIVATE_NATIVE_REPLY' WHERE id = ?`, nativeRun.AssistantMessageID); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `UPDATE agent_runs SET status = 'completed' WHERE id = ?`, nativeRun.RunID); err != nil {
		t.Fatal(err)
	}
	srv.StartWatcher()
	bus.Publish(events.Event{SessionID: sess.SessionID, RunID: nativeRun.RunID, Type: "agent.run.completed", PayloadJSON: `{}`})
	time.Sleep(80 * time.Millisecond)
	srv.StopWatcher()

	if list, err := repo.ListChannelDeliveries(ctx, binding.GetBindingId(), 10); err != nil || len(list) != 0 {
		t.Fatalf("native run was leaked to Slack ledger: %+v, err=%v", list, err)
	}

	// Now ingest a Slack turn, simulate crash/restart where run completes WITHOUT watcher running,
	// and verify ReconcileCompletedChannelRuns recovers the reply durably!
	chanTurn, err := srv.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
		Platform: turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK, WorkspaceId: "T77777",
		SenderUserId: "U77777", ChannelId: "D77777", ChannelType: "im",
		PlatformEventId: "Ev_crash_recover_1", MessageText: "From Slack",
	})
	if err != nil || chanTurn.GetStatus() != turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_ENQUEUED {
		t.Fatalf("chanTurn = %+v, err=%v", chanTurn, err)
	}
	runRow, err := repo.GetRun(ctx, chanTurn.GetRunId())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `UPDATE messages SET content = 'Recovered Slack reply!' WHERE id = ?`, runRow.AssistantMessageID); err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `UPDATE agent_runs SET status = 'completed' WHERE id = ?`, chanTurn.GetRunId()); err != nil {
		t.Fatal(err)
	}
	if err := srv.ReconcileCompletedChannelRuns(ctx); err != nil {
		t.Fatal(err)
	}
	list, err := repo.ListChannelDeliveries(ctx, binding.GetBindingId(), 10)
	if err != nil || len(list) != 1 || list[0].PayloadText != "Recovered Slack reply!" || list[0].Reason != repository.ChannelDeliveryReasonTurnReply {
		t.Fatalf("reconciled deliveries = %+v, err=%v", list, err)
	}
}

func TestChannelRejectionsRotationAndBoundedAudit(t *testing.T) {
	srv, repo, database, _ := newTestChannelServer(t, Options{InboundRateLimit: 2, InboundRateWindow: time.Minute})
	ctx := context.Background()

	binding, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform: turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK, DisplayName: "Rate DM",
		WorkspaceId: "T88888", OwnerUserId: "U88888", DmChannelId: "D88888",
		AppToken: "xapp-1-old-token-1111", BotToken: "xoxb-old-token-2222", ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	rotated, err := srv.RotateChannelBindingTokens(ctx, &turingv1.RotateChannelBindingTokensRequest{
		BindingId: binding.GetBindingId(),
		AppToken:  "xapp-1-new-token-9999",
		BotToken:  "xoxb-new-token-8888",
	})
	if err != nil || !strings.HasSuffix(rotated.GetAppTokenHint(), "9999") || !strings.HasSuffix(rotated.GetBotTokenHint(), "8888") {
		t.Fatalf("rotated = %+v, err=%v", rotated, err)
	}

	// Oversize message rejected without storage.
	over, err := srv.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
		Platform: turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK, WorkspaceId: "T88888",
		SenderUserId: "U88888", ChannelId: "D88888", ChannelType: "im",
		PlatformEventId: "Ev_big", MessageText: strings.Repeat("a", maxInboundChannelTextBytes+1),
	})
	if err != nil || over.GetRejectionReason() != "message_too_large" {
		t.Fatalf("oversize = %+v, err=%v", over, err)
	}

	// Per-binding inbound rate limit triggers on 3rd message within window.
	for i := range 3 {
		resp, err := srv.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
			Platform: turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK, WorkspaceId: "T88888",
			SenderUserId: "U88888", ChannelId: "D88888", ChannelType: "im",
			PlatformEventId: "Ev_rate_" + string(rune('a'+i)), MessageText: "ping",
		})
		if err != nil {
			t.Fatal(err)
		}
		if i < 2 && resp.GetStatus() != turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_ENQUEUED {
			t.Fatalf("msg %d = %+v, want ENQUEUED", i, resp)
		}
		if i == 2 && resp.GetRejectionReason() != "rate_limited" {
			t.Fatalf("msg 2 = %+v, want rate_limited", resp)
		}
	}

	// Burst of 30 unbound messages must be audit-rate-limited (<= 5 rows) so audit_logs cannot grow unbounded.
	for i := range 30 {
		_, _ = srv.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
			Platform: turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK, WorkspaceId: "T88888",
			SenderUserId: "U99999", ChannelId: "D88888", ChannelType: "im",
			PlatformEventId: "Ev_spam_" + string(rune('a'+i)), MessageText: "spam",
		})
	}
	var spamAudits int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE action = 'channel.inbound.rejected' AND payload_json LIKE '%unbound_sender_or_channel%'`).Scan(&spamAudits); err != nil {
		t.Fatal(err)
	}
	if spamAudits > rejectAuditRateLimit {
		t.Fatalf("spam rejection audit count = %d, want <= %d", spamAudits, rejectAuditRateLimit)
	}
	_ = repo
}

func TestIngestedChannelTurnIsFencedFromMEM009AutoExtraction(t *testing.T) {
	srv, repo, database, _ := newTestChannelServer(t, Options{})
	ctx := context.Background()

	vaultDir := t.TempDir()
	vault, err := memoryfiles.Open(vaultDir)
	if err != nil {
		t.Fatal(err)
	}
	repo.SetMemoryVault(vault)
	memSrv := memorysvc.New(repo, vault, audit.New(repo))
	if _, err := memSrv.SetMemoryAutoExtractEnabled(ctx, &turingv1.SetMemoryAutoExtractEnabledRequest{Enabled: true}); err != nil {
		t.Fatal(err)
	}

	binding, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		DisplayName:         "Privacy Fence DM",
		WorkspaceId:         "T99999",
		OwnerUserId:         "U99999",
		DmChannelId:         "D99999",
		AppToken:            "xapp-1-fence-token-1111",
		BotToken:            "xoxb-fence-token-2222",
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	resp, err := srv.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		WorkspaceId:     "T99999",
		SenderUserId:    "U99999",
		ChannelId:       "D99999",
		ChannelType:     "im",
		PlatformEventId: "Ev_mem009_fence",
		MessageText:     "I prefer Slack-only-preference. Remember that my timezone is Europe/Berlin.",
	})
	if err != nil || resp.GetStatus() != turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_ENQUEUED {
		t.Fatalf("IngestChannelEvent = (%+v, %v), want ENQUEUED", resp, err)
	}

	var storedTriggerOrigin, jobPayload string
	if err := database.QueryRowContext(ctx, `
		SELECT r.trigger_origin, j.payload_json
		FROM agent_runs r
		JOIN jobs j ON j.run_id = r.id
		WHERE r.id = ?
	`, resp.GetRunId()).Scan(&storedTriggerOrigin, &jobPayload); err != nil {
		t.Fatalf("inspect enqueued channel run: %v", err)
	}
	if storedTriggerOrigin == repository.RunTriggerOriginChat {
		t.Fatalf("channel run trigger_origin = %q, must not be %q", storedTriggerOrigin, repository.RunTriggerOriginChat)
	}
	if !strings.Contains(jobPayload, `"triggerOrigin":"channel"`) {
		t.Fatalf("channel job payload missing triggerOrigin=channel: %s", jobPayload)
	}

	runRow, err := repo.GetRun(ctx, resp.GetRunId())
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkRunRunning(ctx, resp.GetRunId()); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID:                resp.GetRunId(),
		AssistantMessageID:   runRow.AssistantMessageID,
		Content:              "Got it.",
		ExpectedStateVersion: 2,
	}); err != nil {
		t.Fatal(err)
	}

	if created, err := memSrv.ExtractRunSync(ctx, resp.GetRunId()); err != nil || created != 0 {
		t.Fatalf("ExtractRunSync on Slack DM turn = (%d, %v), want (0, nil)", created, err)
	}
	cands, err := repo.ListMemoryCandidates(ctx, repository.MemoryCandidateQuery{
		SessionID: binding.GetSessionId(),
		Limit:     10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(cands) != 0 {
		t.Fatalf("Slack DM turn silently produced %d memory candidates: %+v", len(cands), cands)
	}
}
