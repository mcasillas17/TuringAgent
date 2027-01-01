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

func TestTelegramChannelBindingValidationRotationAndMultiListenerCallbacks(t *testing.T) {
	srv, repo, _, _ := newTestChannelServer(t, Options{})
	ctx := context.Background()

	var listener1, listener2 int
	srv.AddOnBindingChanged(func() { listener1++ })
	srv.AddOnBindingChanged(func() { listener2++ })

	const validToken1 = "112233445:AAABBBCCCDDDEEEFFFGGGHHHIIIJJJKKK1111"
	const validToken2 = "112233445:ZZZYYYXXXWWWVVVUUUTTTSSSRRRQQQPPP9999"

	// Negative chat ID (group/supergroup/channel) must be refused at bind time.
	if _, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
		DisplayName:         "Bad Group",
		OwnerUserId:         "123456",
		DmChannelId:         "-100123456",
		BotToken:            validToken1,
		ConsentAcknowledged: true,
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("negative chat_id err = %v, want InvalidArgument", err)
	}

	// Mismatched owner_user_id and dm_channel_id must be refused for Telegram private chats.
	if _, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
		DisplayName:         "Mismatched IDs",
		OwnerUserId:         "123456",
		DmChannelId:         "654321",
		BotToken:            validToken1,
		ConsentAcknowledged: true,
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("mismatched owner/chat id err = %v, want InvalidArgument", err)
	}

	// Malformed bot token or unexpected app_token must be refused.
	if _, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
		DisplayName:         "Bad Token",
		OwnerUserId:         "123456",
		DmChannelId:         "123456",
		BotToken:            "not-a-telegram-token",
		ConsentAcknowledged: true,
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bad bot_token err = %v, want InvalidArgument", err)
	}
	if _, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
		DisplayName:         "Unexpected App Token",
		OwnerUserId:         "123456",
		DmChannelId:         "123456",
		AppToken:            "xapp-unexpected",
		BotToken:            validToken1,
		ConsentAcknowledged: true,
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("unexpected app_token err = %v, want InvalidArgument", err)
	}

	// Valid Telegram DM binding succeeds, normalizes workspace_id="telegram", and fires both listeners.
	created, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
		DisplayName:         "Owner Telegram",
		OwnerUserId:         "123456",
		DmChannelId:         "123456",
		BotToken:            validToken1,
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("CreateChannelBinding(telegram): %v", err)
	}
	if created.GetPlatform() != turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM ||
		created.GetWorkspaceId() != repository.ChannelWorkspaceTelegram ||
		created.GetAppTokenHint() != "" || !strings.HasSuffix(created.GetBotTokenHint(), "1111") {
		t.Fatalf("unexpected telegram binding: %+v", created)
	}
	if listener1 != 1 || listener2 != 1 {
		t.Fatalf("listeners = (%d, %d), want (1, 1)", listener1, listener2)
	}

	// Second active binding sharing the same Telegram bot ID must be refused to prevent 409 polling conflicts.
	if _, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
		DisplayName:         "Competing Bot Poller",
		OwnerUserId:         "999888",
		DmChannelId:         "999888",
		BotToken:            validToken1,
		ConsentAcknowledged: true,
	}); status.Code(err) != codes.AlreadyExists {
		t.Fatalf("duplicate telegram bot_id err = %v, want AlreadyExists", err)
	}

	// Telegram UTF-16 payload ceiling (4096 code units): 2000 CJK chars (6000 UTF-8 bytes, 2000 UTF-16 units)
	// and 2048 surrogate-pair emojis (4096 UTF-16 units) send in full; 2049 emojis (4098 UTF-16 units) become a pointer!
	repoBinding, err := repo.GetChannelBinding(ctx, created.GetBindingId())
	if err != nil {
		t.Fatal(err)
	}
	cjkOK := strings.Repeat("你", 2000)
	dCJK, err := srv.EnqueueDeliverable(ctx, repoBinding, "", "tg:cjk-ok", "cjk-ok", repository.ChannelDeliveryReasonTurnReply, 1, cjkOK)
	if err != nil || dCJK.IsPointerOnly {
		t.Fatalf("2000 CJK chars should NOT become pointer: %+v err=%v", dCJK, err)
	}
	emojiAtLimit := strings.Repeat("🚀", 2048) // 4096 UTF-16 code units
	dEmojiOK, err := srv.EnqueueDeliverable(ctx, repoBinding, "", "tg:emoji-4096", "emoji-4096", repository.ChannelDeliveryReasonTurnReply, 1, emojiAtLimit)
	if err != nil || dEmojiOK.IsPointerOnly {
		t.Fatalf("4096 UTF-16 units should NOT become pointer: %+v err=%v", dEmojiOK, err)
	}
	emojiOverLimit := strings.Repeat("🚀", 2049) // 4098 UTF-16 code units
	dEmojiPtr, err := srv.EnqueueDeliverable(ctx, repoBinding, "", "tg:emoji-4098", "emoji-4098", repository.ChannelDeliveryReasonTurnReply, 1, emojiOverLimit)
	if err != nil || !dEmojiPtr.IsPointerOnly {
		t.Fatalf("4098 UTF-16 units MUST become pointer fallback: %+v err=%v", dEmojiPtr, err)
	}

	// Rotation rejects app_token on Telegram, accepts bot_token rotation.
	if _, err := srv.RotateChannelBindingTokens(ctx, &turingv1.RotateChannelBindingTokensRequest{
		BindingId: created.GetBindingId(),
		AppToken:  "xapp-nope",
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("rotate app_token on telegram = %v, want InvalidArgument", err)
	}
	rotated, err := srv.RotateChannelBindingTokens(ctx, &turingv1.RotateChannelBindingTokensRequest{
		BindingId: created.GetBindingId(),
		BotToken:  validToken2,
	})
	if err != nil || !strings.HasSuffix(rotated.GetBotTokenHint(), "9999") {
		t.Fatalf("rotated telegram binding = %+v, err=%v", rotated, err)
	}

	// Rotating to a different bot ID must update scope_snapshot_json so the
	// one-poller-per-bot guard blocks the new bot ID and releases the old one.
	const botBToken = "999888777:ZZZZyyyyXXXXwwwwVVVVuuuu1111"
	if _, err := srv.RotateChannelBindingTokens(ctx, &turingv1.RotateChannelBindingTokensRequest{
		BindingId: created.GetBindingId(),
		BotToken:  botBToken,
	}); err != nil {
		t.Fatalf("rotate to bot B: %v", err)
	}
	if _, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
		DisplayName:         "Conflict Bot B",
		OwnerUserId:         "789012",
		DmChannelId:         "789012",
		BotToken:            botBToken,
		ConsentAcknowledged: true,
	}); status.Code(err) != codes.AlreadyExists {
		t.Fatalf("second binding on rotated bot B = %v, want AlreadyExists", err)
	}
	secondOnOldBot, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
		DisplayName:         "Reused Old Bot A",
		OwnerUserId:         "789012",
		DmChannelId:         "789012",
		BotToken:            validToken2,
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("second binding on freed old bot A failed: %v", err)
	}
	if _, err := srv.DeleteChannelBinding(ctx, &turingv1.DeleteChannelBindingRequest{
		BindingId: secondOnOldBot.GetBindingId(),
	}); err != nil {
		t.Fatalf("cleanup second telegram binding: %v", err)
	}

	// Remote-routed session refuses channel turn (requires native TUR-003 consent).
	extAgent, err := repo.CreateExternalAgent(ctx, repository.ExternalAgentInput{
		DisplayName: "remote-test", Provider: "openai", BaseURL: "https://api.openai.com/v1", Model: "gpt-4o", CredentialRef: "OPENAI_API_KEY",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetSessionAgent(ctx, created.GetSessionId(), extAgent.AgentID); err != nil {
		t.Fatal(err)
	}
	blocked, err := srv.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_TELEGRAM,
		WorkspaceId:     repository.ChannelWorkspaceTelegram,
		SenderUserId:    "123456",
		ChannelId:       "123456",
		ChannelType:     "private",
		PlatformEventId: "tg:9001",
		MessageText:     "Must not silently route remotely",
	})
	if err != nil || blocked.GetRejectionReason() != "remote_model_requires_native_consent" {
		t.Fatalf("remote-routed telegram turn = %+v, err=%v, want remote_model_requires_native_consent", blocked, err)
	}
}

func TestWhatsAppAndTeamsBindingValidationIngestAndRotation(t *testing.T) {
	ctx := context.Background()
	srv, repo, database, _ := newTestChannelServer(t, Options{})

	// WhatsApp refuses missing app secret, unexpected app_token, and mismatched DM IDs.
	if _, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_WHATSAPP,
		DisplayName:         "Bad WA",
		WorkspaceId:         "106540352242922",
		OwnerUserId:         "15551234567",
		DmChannelId:         "15551234567",
		BotToken:            "EAAGm0PX4ZCpsBA1234567890abcdef",
		ConsentAcknowledged: true,
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("whatsapp missing signing_secret = %v, want InvalidArgument", err)
	}
	if _, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_WHATSAPP,
		DisplayName:         "Bad WA App",
		WorkspaceId:         "106540352242922",
		OwnerUserId:         "15551234567",
		DmChannelId:         "15551234567",
		AppToken:            "unexpected",
		BotToken:            "EAAGm0PX4ZCpsBA1234567890abcdef",
		SigningSecret:       "meta-app-secret-1234567890",
		ConsentAcknowledged: true,
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("whatsapp with app_token = %v, want InvalidArgument", err)
	}

	waBinding, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_WHATSAPP,
		DisplayName:         "Owner WhatsApp",
		WorkspaceId:         "106540352242922",
		OwnerUserId:         "15551234567",
		DmChannelId:         "15551234567",
		BotToken:            "EAAGm0PX4ZCpsBA1234567890abcdef",
		SigningSecret:       "meta-app-secret-1234567890",
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("create whatsapp binding: %v", err)
	}
	if waBinding.GetPlatform() != turingv1.ChannelPlatform_CHANNEL_PLATFORM_WHATSAPP || waBinding.GetSigningSecretHint() == "" {
		t.Fatalf("whatsapp binding = %+v", waBinding)
	}

	// Unknown WhatsApp number runs NO model and stores NO content.
	waRejected, err := srv.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_WHATSAPP,
		WorkspaceId:     "106540352242922",
		SenderUserId:    "15559998888",
		ChannelId:       "15559998888",
		ChannelType:     "dm",
		PlatformEventId: "wamid.unknown",
		MessageText:     "STRANGER_WHATSAPP_MESSAGE",
	})
	if err != nil || waRejected.GetStatus() != turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_REJECTED || waRejected.GetRejectionReason() != "unbound_sender_or_channel" {
		t.Fatalf("unknown whatsapp sender = %+v err=%v", waRejected, err)
	}
	var msgCount int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE content LIKE '%STRANGER_WHATSAPP_MESSAGE%'`).Scan(&msgCount); err != nil || msgCount != 0 {
		t.Fatalf("unknown whatsapp message stored: count=%d err=%v", msgCount, err)
	}

	// Bound WhatsApp owner DM enqueues once and deduplicates retries.
	waOK, err := srv.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_WHATSAPP,
		WorkspaceId:     "106540352242922",
		SenderUserId:    "15551234567",
		ChannelId:       "15551234567",
		ChannelType:     "dm",
		PlatformEventId: "wamid.owner1",
		MessageText:     "Hello via WhatsApp",
	})
	if err != nil || waOK.GetStatus() != turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_ENQUEUED {
		t.Fatalf("bound whatsapp ingest = %+v err=%v", waOK, err)
	}
	waDup, err := srv.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_WHATSAPP,
		WorkspaceId:     "106540352242922",
		SenderUserId:    "15551234567",
		ChannelId:       "15551234567",
		ChannelType:     "dm",
		PlatformEventId: "wamid.owner1",
		MessageText:     "Hello via WhatsApp",
	})
	if err != nil || waDup.GetStatus() != turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_DUPLICATE {
		t.Fatalf("duplicate whatsapp ingest = %+v err=%v", waDup, err)
	}
	if _, found, err := repo.LatestChannelInboundEventTime(ctx, waBinding.GetBindingId()); err != nil || !found {
		t.Fatalf("LatestChannelInboundEventTime found=%v err=%v", found, err)
	}

	// Rotate WhatsApp tokens cleanly.
	waRotated, err := srv.RotateChannelBindingTokens(ctx, &turingv1.RotateChannelBindingTokensRequest{
		BindingId:     waBinding.GetBindingId(),
		BotToken:      "EAAGm0PX4ZCpsBA9999999999zzzz",
		SigningSecret: "meta-app-secret-rotated-9999",
	})
	if err != nil || !strings.HasSuffix(waRotated.GetBotTokenHint(), "zzzz") || !strings.HasSuffix(waRotated.GetSigningSecretHint(), "9999") {
		t.Fatalf("whatsapp rotate = %+v err=%v", waRotated, err)
	}

	// Teams refuses channel thread IDs (@thread.tacv2) and signing secrets.
	if _, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TEAMS,
		DisplayName:         "Bad Teams Channel",
		WorkspaceId:         "11111111-1111-1111-1111-111111111111",
		OwnerUserId:         "22222222-2222-2222-2222-222222222222",
		DmChannelId:         "19:abc123@thread.tacv2",
		AppToken:            "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
		BotToken:            "entra-client-secret-123456",
		ConsentAcknowledged: true,
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("teams channel thread id = %v, want InvalidArgument", err)
	}

	teamsBinding, err := srv.CreateChannelBinding(ctx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_TEAMS,
		DisplayName:         "Owner Teams DM",
		WorkspaceId:         "11111111-1111-1111-1111-111111111111",
		OwnerUserId:         "22222222-2222-2222-2222-222222222222",
		DmChannelId:         "a:1personalconversationid",
		AppToken:            "AAAAAAAA-BBBB-CCCC-DDDD-EEEEEEEEEEEE",
		BotToken:            "entra-client-secret-123456",
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("create teams binding: %v", err)
	}

	// Teams channel/group event runs NO model and stores NO content.
	teamsGroup, err := srv.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_TEAMS,
		WorkspaceId:     "11111111-1111-1111-1111-111111111111",
		SenderUserId:    "22222222-2222-2222-2222-222222222222",
		ChannelId:       "a:1personalconversationid",
		ChannelType:     "channel",
		PlatformEventId: "act-group-1",
		MessageText:     "TEAMS_CHANNEL_NOISE_999",
	})
	if err != nil || teamsGroup.GetRejectionReason() != "group_chat_not_allowed" {
		t.Fatalf("teams channel event = %+v err=%v", teamsGroup, err)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE content LIKE '%TEAMS_CHANNEL_NOISE_999%'`).Scan(&msgCount); err != nil || msgCount != 0 {
		t.Fatalf("teams channel noise stored: count=%d err=%v", msgCount, err)
	}

	// Bound Teams 1:1 personal DM enqueues with normalized UUIDs.
	teamsOK, err := srv.IngestChannelEvent(ctx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_TEAMS,
		WorkspaceId:     "11111111-1111-1111-1111-111111111111",
		SenderUserId:    "22222222-2222-2222-2222-222222222222",
		ChannelId:       "a:1personalconversationid",
		ChannelType:     "personal",
		PlatformEventId: "act-personal-1",
		MessageText:     "Hello via Teams",
	})
	if err != nil || teamsOK.GetStatus() != turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_ENQUEUED {
		t.Fatalf("bound teams ingest = %+v err=%v", teamsOK, err)
	}

	// Rotate Teams Entra client secret cleanly.
	teamsRotated, err := srv.RotateChannelBindingTokens(ctx, &turingv1.RotateChannelBindingTokensRequest{
		BindingId: teamsBinding.GetBindingId(),
		BotToken:  "entra-client-secret-rotated-7777",
	})
	if err != nil || !strings.HasSuffix(teamsRotated.GetBotTokenHint(), "7777") {
		t.Fatalf("teams rotate = %+v err=%v", teamsRotated, err)
	}
}
