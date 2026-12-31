package repository

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/attention"
)

func TestPRS001DeterministicIANATimezoneAndDSTResolution(t *testing.T) {
	// Reject Local and invalid zones so host OS timezone cannot leak in.
	if _, _, err := LoadReminderLocation("Local"); !errors.Is(err, ErrReminderTimezoneInvalid) {
		t.Fatalf("Local timezone err = %v, want ErrReminderTimezoneInvalid", err)
	}
	if _, _, err := LoadReminderLocation("Mars/Olympus_Mons"); !errors.Is(err, ErrReminderTimezoneInvalid) {
		t.Fatalf("invalid timezone err = %v, want ErrReminderTimezoneInvalid", err)
	}

	_, ny, err := LoadReminderLocation("America/New_York")
	if err != nil {
		t.Fatalf("load America/New_York: %v", err)
	}

	// Spring-forward gap: 2026-03-08 02:30 in America/New_York does not exist;
	// forward-shift by EST (-05:00) resolves deterministically to 07:30:00Z (03:30 EDT).
	springUTC, springWall, err := ResolveReminderWallTime("2026-03-08T02:30:00", ny)
	if err != nil {
		t.Fatalf("spring-forward resolve failed: %v", err)
	}
	wantSpring := time.Date(2026, 3, 8, 7, 30, 0, 0, time.UTC)
	if !springUTC.Equal(wantSpring) || springWall != "2026-03-08T02:30:00" {
		t.Fatalf("spring-forward = (%s, %q), want (%s, 2026-03-08T02:30:00)", springUTC, springWall, wantSpring)
	}

	// Fall-back fold: 2026-11-01 01:30 occurs twice in America/New_York;
	// deterministically picks FIRST occurrence (EDT -04:00 -> 05:30:00Z).
	fallUTC, _, err := ResolveReminderWallTime("2026-11-01T01:30:00", ny)
	if err != nil {
		t.Fatalf("fall-back resolve failed: %v", err)
	}
	wantFall := time.Date(2026, 11, 1, 5, 30, 0, 0, time.UTC)
	if !fallUTC.Equal(wantFall) {
		t.Fatalf("fall-back = %s, want first occurrence %s", fallUTC, wantFall)
	}

	// Timezone change with preserve_wall_time=true vs false.
	ctx := context.Background()
	repo := New(openTestDB(t))
	rem, err := repo.CreateReminder(ctx, CreateReminderInput{
		Title:        "Standup",
		Timezone:     "America/New_York",
		LocalDueWall: "2026-07-15T09:00:00",
	})
	if err != nil {
		t.Fatal(err)
	}
	// July in NY is EDT (-04:00) -> 13:00Z.
	if rem.DueAt != FormatTimestamp(time.Date(2026, 7, 15, 13, 0, 0, 0, time.UTC)) {
		t.Fatalf("initial NY due_at = %s, want 13:00Z", rem.DueAt)
	}
	// Move to America/Los_Angeles keeping wall clock 09:00 -> PDT (-07:00) -> 16:00Z!
	reanchored, err := repo.UpdateReminder(ctx, rem.ReminderID, UpdateReminderInput{
		Timezone:         "America/Los_Angeles",
		PreserveWallTime: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if reanchored.DueAt != FormatTimestamp(time.Date(2026, 7, 15, 16, 0, 0, 0, time.UTC)) ||
		reanchored.LocalDueWall != "2026-07-15T09:00:00" || reanchored.StateVersion != 2 {
		t.Fatalf("preserve_wall_time update = %+v, want 16:00Z wall 09:00 v2", reanchored)
	}
	// Change back to UTC with preserve_wall_time=false -> exact UTC instant 16:00Z preserved, wall becomes 16:00.
	sameInstant, err := repo.UpdateReminder(ctx, rem.ReminderID, UpdateReminderInput{
		Timezone:         "UTC",
		PreserveWallTime: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if sameInstant.DueAt != FormatTimestamp(time.Date(2026, 7, 15, 16, 0, 0, 0, time.UTC)) ||
		sameInstant.LocalDueWall != "2026-07-15T16:00:00" || sameInstant.StateVersion != 3 {
		t.Fatalf("preserve instant update = %+v, want 16:00Z wall 16:00 v3", sameInstant)
	}
}

func TestPRS001AtMostOnceDeliveryPerStateVersionQuietFenceMissedVisibilityAndWithdrawal(t *testing.T) {
	ctx := context.Background()
	repo := New(openTestDB(t))

	sess, err := repo.CreateSession(ctx, "slack-dm")
	if err != nil {
		t.Fatal(err)
	}
	binding, err := repo.CreateChannelBinding(ctx, NewChannelBinding{
		BindingID:            "chb_rem_test",
		Platform:             ChannelPlatformSlack,
		DisplayName:          "Owner DM",
		WorkspaceID:          "T123",
		OwnerUserID:          "U123",
		DMChannelID:          "D123",
		SessionID:            sess.SessionID,
		AppTokenCiphertext:   []byte("app"),
		BotTokenCiphertext:   []byte("bot"),
		AllowPointerFallback: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. Quiet switch fences unattended channel delivery and surfaces missed
	// reminder visibly in AttentionService Needs-you!
	if _, _, err := repo.SetUnattendedQuiet(ctx, true, 0); err != nil {
		t.Fatal(err)
	}
	due1 := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	remQuiet, err := repo.CreateReminder(ctx, CreateReminderInput{
		Title:            "Pay quarterly taxes",
		Body:             "Submit form before noon.",
		DueAt:            &due1,
		Timezone:         "UTC",
		ChannelBindingID: binding.BindingID,
	})
	if err != nil {
		t.Fatal(err)
	}
	outQuiet, err := repo.ProcessNextDueReminder(ctx, due1.Add(time.Minute), 3000)
	if err != nil {
		t.Fatal(err)
	}
	if !outQuiet.Found || !outQuiet.QuietFenced || outQuiet.ChannelEnqueued ||
		outQuiet.Reminder.Status != ReminderStatusDue ||
		outQuiet.Reminder.DeliveryStatus != ReminderDeliverySkippedQuiet {
		t.Fatalf("unexpected quiet-fenced outcome: %+v", outQuiet)
	}
	deliveries, err := repo.ListChannelDeliveries(ctx, binding.BindingID, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(deliveries) != 0 {
		t.Fatalf("quiet-fenced reminder must enqueue 0 channel deliveries, got %d", len(deliveries))
	}
	attnPage, err := repo.ListAttention(ctx, AttentionQuery{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(attnPage.Rows) != 1 || attnPage.Rows[0].Kind != attention.KindReminder ||
		attnPage.Rows[0].ReminderID != remQuiet.ReminderID ||
		attnPage.Rows[0].ReminderDeliveryStatus != ReminderDeliverySkippedQuiet {
		t.Fatalf("expected skipped_quiet reminder in Needs-you, got %+v", attnPage.Rows)
	}
	// Completing removes it from Needs-you.
	if _, err := repo.CompleteReminder(ctx, remQuiet.ReminderID); err != nil {
		t.Fatal(err)
	}
	attnAfterComplete, err := repo.ListAttention(ctx, AttentionQuery{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(attnAfterComplete.Rows) != 0 {
		t.Fatalf("completed reminder still in Needs-you: %+v", attnAfterComplete.Rows)
	}

	// 2. Turn quiet off and drain so normal unattended channel delivery runs.
	if _, _, err := repo.SetUnattendedQuiet(ctx, false, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.DrainUnattendedQuiet(ctx); err != nil {
		t.Fatal(err)
	}
	due2 := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	remChan, err := repo.CreateReminder(ctx, CreateReminderInput{
		Title:            "Rotate API keys",
		Body:             "Check staging first.",
		DueAt:            &due2,
		Timezone:         "UTC",
		ChannelBindingID: binding.BindingID,
	})
	if err != nil {
		t.Fatal(err)
	}
	out1, err := repo.ProcessNextDueReminder(ctx, due2.Add(time.Minute), 3000)
	if err != nil {
		t.Fatal(err)
	}
	if !out1.Found || !out1.ChannelEnqueued || out1.Reminder.Status != ReminderStatusDelivered ||
		out1.Reminder.LastDeliveredVersion != 1 {
		t.Fatalf("unexpected channel delivery outcome: %+v", out1)
	}
	// Calling ProcessNextDueReminder again sends NOTHING (at-most-once per state_version).
	out2, err := repo.ProcessNextDueReminder(ctx, due2.Add(2*time.Minute), 3000)
	if err != nil {
		t.Fatal(err)
	}
	if out2.Found {
		t.Fatalf("expected no second delivery for same state_version, got %+v", out2)
	}

	// 3. F14.3: Snoozing bumps state_version and withdraws the unsent queued delivery!
	snoozeTo := due2.Add(30 * time.Minute)
	snoozed, err := repo.SnoozeReminder(ctx, remChan.ReminderID, snoozeTo, due2.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if snoozed.StateVersion != 2 || snoozed.Status != ReminderStatusSnoozed {
		t.Fatalf("snoozed = %+v, want v2 snoozed", snoozed)
	}
	deliveries, err = repo.ListChannelDeliveries(ctx, binding.BindingID, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(deliveries) != 1 || deliveries[0].Status != ChannelDeliveryStatusDropped ||
		deliveries[0].PayloadText != "" || deliveries[0].TerminalReasonCode != "reminder_snoozed" {
		t.Fatalf("snooze must withdraw unsent delivery as content-free dropped: %+v", deliveries)
	}

	// 4. When snoozed v2 becomes due, it sends ONCE at state_version=2; if the
	// platform reports `gone`, the reminder resurfaces as status='due',
	// delivery_status='missed' in Needs-you!
	outV2, err := repo.ProcessNextDueReminder(ctx, snoozeTo.Add(time.Minute), 3000)
	if err != nil {
		t.Fatal(err)
	}
	if !outV2.ChannelEnqueued || outV2.Reminder.LastDeliveredVersion != 2 {
		t.Fatalf("snoozed v2 outcome = %+v, want v2 enqueued", outV2)
	}
	claimed, err := repo.ClaimOutboundChannelDeliveries(ctx, ChannelPlatformSlack, 10, time.Minute, snoozeTo.Add(time.Minute))
	if err != nil || len(claimed) != 1 {
		t.Fatalf("ClaimOutboundChannelDeliveries = (%d, %v), want 1", len(claimed), err)
	}
	if _, err := repo.ReportChannelDeliveryOutcome(ctx, ReportChannelDeliveryOutcomeInput{
		DeliveryID: claimed[0].Delivery.DeliveryID,
		Generation: claimed[0].Delivery.Generation,
		ClaimToken: claimed[0].ClaimToken,
		Outcome:    ChannelDeliveryOutcomePlatformGone,
		ReasonCode: "channel_not_found",
		Now:        snoozeTo.Add(2 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	missed, err := repo.GetReminder(ctx, remChan.ReminderID)
	if err != nil {
		t.Fatal(err)
	}
	if missed.Status != ReminderStatusDue || missed.DeliveryStatus != ReminderDeliveryMissed || missed.DeliveryReasonCode != "channel_not_found" {
		t.Fatalf("platform gone must surface missed reminder visibly: %+v", missed)
	}
	attnMissed, err := repo.ListAttention(ctx, AttentionQuery{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(attnMissed.Rows) != 1 || attnMissed.Rows[0].ReminderID != remChan.ReminderID || attnMissed.Rows[0].ReminderDeliveryStatus != ReminderDeliveryMissed {
		t.Fatalf("missed reminder absent from Needs-you: %+v", attnMissed.Rows)
	}
}

func TestPRS001InFlightWithdrawalVersionedLedgerBindingDeleteOversizeAndTelegramLimits(t *testing.T) {
	ctx := context.Background()
	repo := New(openTestDB(t))

	sess, err := repo.CreateSession(ctx, "Reminder channel")
	if err != nil {
		t.Fatal(err)
	}
	slackBinding, err := repo.CreateChannelBinding(ctx, NewChannelBinding{
		BindingID:            "bind-rem-1",
		Platform:             ChannelPlatformSlack,
		DisplayName:          "Slack DM",
		WorkspaceID:          "T1",
		OwnerUserID:          "U1",
		DMChannelID:          "D1",
		SessionID:            sess.SessionID,
		AppTokenCiphertext:   []byte("a"),
		BotTokenCiphertext:   []byte("b"),
		AllowPointerFallback: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	baseNow := time.Date(2026, 12, 31, 14, 0, 0, 0, time.UTC)

	// 1. In-flight delivery is withdrawn and generation-fenced on CompleteReminder
	// so a racing retryable failure never requeues it.
	rem1, err := repo.CreateReminder(ctx, CreateReminderInput{
		Title:            "In-flight withdraw test",
		DueAt:            &baseNow,
		Timezone:         "UTC",
		ChannelBindingID: slackBinding.BindingID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ProcessNextDueReminder(ctx, baseNow.Add(time.Minute), 0); err != nil {
		t.Fatal(err)
	}
	claimed, err := repo.ClaimOutboundChannelDeliveries(ctx, ChannelPlatformSlack, 10, time.Minute, baseNow.Add(time.Minute))
	if err != nil || len(claimed) != 1 {
		t.Fatalf("claim = (%d, %v), want 1", len(claimed), err)
	}
	if _, err := repo.CompleteReminder(ctx, rem1.ReminderID); err != nil {
		t.Fatal(err)
	}
	staleRes, err := repo.ReportChannelDeliveryOutcome(ctx, ReportChannelDeliveryOutcomeInput{
		DeliveryID: claimed[0].Delivery.DeliveryID,
		Generation: claimed[0].Delivery.Generation,
		ClaimToken: claimed[0].ClaimToken,
		Outcome:    ChannelDeliveryOutcomeRetryableFailure,
		ReasonCode: "network_timeout",
		Now:        baseNow.Add(2 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !staleRes.StaleGeneration || staleRes.Delivery.Status != ChannelDeliveryStatusDropped {
		t.Fatalf("expected stale generation fenced on withdrawn in_flight delivery, got %+v", staleRes)
	}

	// 2. Terminal immutability + date bound (< 2260 prevents int64 UnixNano overflow).
	if _, err := repo.SnoozeReminder(ctx, rem1.ReminderID, baseNow.Add(time.Hour), baseNow); !errors.Is(err, ErrReminderTerminalImmutable) {
		t.Fatalf("snooze completed err = %v, want ErrReminderTerminalImmutable", err)
	}
	overflowDue := time.Date(2265, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := repo.CreateReminder(ctx, CreateReminderInput{
		Title:    "Far future overflow",
		DueAt:    &overflowDue,
		Timezone: "UTC",
	}); !errors.Is(err, ErrReminderDueInvalid) {
		t.Fatalf("year 2265 err = %v, want ErrReminderDueInvalid", err)
	}

	// 3. F14.3 versioned delivery key: snoozing after v1 was SENT keeps v1's
	// sent record and platform_message_id intact when v2 is later queued!
	rem2, err := repo.CreateReminder(ctx, CreateReminderInput{
		Title:            "Preserve v1 sent record",
		DueAt:            &baseNow,
		Timezone:         "UTC",
		ChannelBindingID: slackBinding.BindingID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ProcessNextDueReminder(ctx, baseNow.Add(time.Minute), 0); err != nil {
		t.Fatal(err)
	}
	claimedV1, err := repo.ClaimOutboundChannelDeliveries(ctx, ChannelPlatformSlack, 10, time.Minute, baseNow.Add(time.Minute))
	if err != nil || len(claimedV1) != 1 {
		t.Fatalf("claim v1 = (%d, %v)", len(claimedV1), err)
	}
	if _, err := repo.ReportChannelDeliveryOutcome(ctx, ReportChannelDeliveryOutcomeInput{
		DeliveryID:        claimedV1[0].Delivery.DeliveryID,
		Generation:        claimedV1[0].Delivery.Generation,
		ClaimToken:        claimedV1[0].ClaimToken,
		Outcome:           ChannelDeliveryOutcomeSent,
		PlatformMessageID: "slack-ts-v1",
		Now:               baseNow.Add(2 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	snoozeAt := baseNow.Add(2 * time.Hour)
	if _, err := repo.SnoozeReminder(ctx, rem2.ReminderID, snoozeAt, baseNow.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ProcessNextDueReminder(ctx, snoozeAt.Add(time.Minute), 0); err != nil {
		t.Fatal(err)
	}
	allDels, err := repo.ListChannelDeliveries(ctx, slackBinding.BindingID, 20)
	if err != nil {
		t.Fatal(err)
	}
	var sawV1Sent, sawV2Queued bool
	for _, d := range allDels {
		if d.SubjectID == rem2.ReminderID && d.StateVersion == 1 && d.Status == ChannelDeliveryStatusSent && d.PlatformMessageID == "slack-ts-v1" {
			sawV1Sent = true
		}
		if d.SubjectID == rem2.ReminderID && d.StateVersion == 2 && d.Status == ChannelDeliveryStatusQueued {
			sawV2Queued = true
		}
	}
	if !sawV1Sent || !sawV2Queued {
		t.Fatalf("expected both v1 sent record preserved and v2 queued: %+v", allDels)
	}

	// 4. Crash-mid-send uncertain & expiry surface missed reminder in Needs-you.
	claimedV2, err := repo.ClaimOutboundChannelDeliveries(ctx, ChannelPlatformSlack, 10, time.Minute, snoozeAt.Add(time.Minute))
	if err != nil || len(claimedV2) != 1 {
		t.Fatalf("claim v2 = (%d, %v)", len(claimedV2), err)
	}
	if _, err := repo.RecoverExpiredInFlightChannelDeliveries(ctx, snoozeAt.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	rem2AfterCrash, err := repo.GetReminder(ctx, rem2.ReminderID)
	if err != nil {
		t.Fatal(err)
	}
	if rem2AfterCrash.Status != ReminderStatusDue || rem2AfterCrash.DeliveryStatus != ReminderDeliveryMissed {
		t.Fatalf("crash-mid-send must surface missed reminder: %+v", rem2AfterCrash)
	}

	// 5. F14.4 oversize pointer vs refusal + Telegram 4096 UTF-16 limit parity.
	sessTG, err := repo.CreateSession(ctx, "Telegram channel")
	if err != nil {
		t.Fatal(err)
	}
	tgBinding, err := repo.CreateChannelBinding(ctx, NewChannelBinding{
		BindingID:            "bind-rem-tg",
		Platform:             ChannelPlatformTelegram,
		DisplayName:          "Telegram DM",
		WorkspaceID:          ChannelWorkspaceTelegram,
		OwnerUserID:          "1001",
		DMChannelID:          "1001",
		SessionID:            sessTG.SessionID,
		BotTokenCiphertext:   []byte("tg-bot"),
		AllowPointerFallback: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	remTG3500, err := repo.CreateReminder(ctx, CreateReminderInput{
		Title:            "Telegram 3500-char valid",
		Body:             strings.Repeat("a", 3400),
		DueAt:            &baseNow,
		Timezone:         "UTC",
		ChannelBindingID: tgBinding.BindingID,
	})
	if err != nil {
		t.Fatal(err)
	}
	outTG3500, err := repo.ProcessNextDueReminder(ctx, baseNow.Add(time.Minute), 0)
	if err != nil {
		t.Fatal(err)
	}
	if !outTG3500.ChannelEnqueued || outTG3500.Reminder.DeliveryStatus != ReminderDeliveryQueued {
		t.Fatalf("3500-char Telegram reminder must NOT be refused at 3000 bytes: %+v", outTG3500)
	}
	// 2,100 emoji runes fit inside maxReminderBodyRunes (4000) while occupying
	// 4,200 UTF-16 code units (> Telegram's 4,096 UTF-16 limit).
	remTG4200, err := repo.CreateReminder(ctx, CreateReminderInput{
		Title:            "Telegram oversize refusal",
		Body:             strings.Repeat("😀", 2100),
		DueAt:            &baseNow,
		Timezone:         "UTC",
		ChannelBindingID: tgBinding.BindingID,
	})
	if err != nil {
		t.Fatal(err)
	}
	outTG4200, err := repo.ProcessNextDueReminder(ctx, baseNow.Add(time.Minute), 0)
	if err != nil {
		t.Fatal(err)
	}
	if outTG4200.Reminder.Status != ReminderStatusDue || outTG4200.Reminder.DeliveryStatus != ReminderDeliveryRefused {
		t.Fatalf("4200 UTF-16 Telegram reminder with AllowPointerFallback=false must be refused: %+v", outTG4200)
	}
	_ = remTG4200

	// Oversize Slack reminder with AllowPointerFallback=true queues a pointer-only message.
	remSlackPtr, err := repo.CreateReminder(ctx, CreateReminderInput{
		Title:            "Slack oversize pointer",
		Body:             strings.Repeat("x", 3100),
		DueAt:            &baseNow,
		Timezone:         "UTC",
		ChannelBindingID: slackBinding.BindingID,
	})
	if err != nil {
		t.Fatal(err)
	}
	outSlackPtr, err := repo.ProcessNextDueReminder(ctx, baseNow.Add(time.Minute), 0)
	if err != nil {
		t.Fatal(err)
	}
	if !outSlackPtr.ChannelEnqueued || outSlackPtr.Reminder.DeliveryStatus != ReminderDeliveryQueued {
		t.Fatalf("oversize Slack reminder with pointer fallback must enqueue pointer: %+v", outSlackPtr)
	}
	slackDels, err := repo.ListChannelDeliveries(ctx, slackBinding.BindingID, 20)
	if err != nil {
		t.Fatal(err)
	}
	var sawPointer bool
	for _, d := range slackDels {
		if d.SubjectID == remSlackPtr.ReminderID && d.IsPointerOnly {
			sawPointer = true
		}
	}
	if !sawPointer {
		t.Fatalf("expected IsPointerOnly delivery for oversize Slack reminder: %+v", slackDels)
	}

	// 6. Deleting a channel binding surfaces queued reminder as missed in Needs-you.
	if err := repo.DeleteChannelBinding(ctx, tgBinding.BindingID); err != nil {
		t.Fatal(err)
	}
	afterDel, err := repo.GetReminder(ctx, remTG3500.ReminderID)
	if err != nil {
		t.Fatal(err)
	}
	if afterDel.Status != ReminderStatusDue || afterDel.DeliveryStatus != ReminderDeliveryMissed || afterDel.DeliveryReasonCode != "channel_binding_deleted" {
		t.Fatalf("deleting binding must surface queued reminder as missed: %+v", afterDel)
	}

	// 7. Cancel & Delete lifecycle.
	cancelled, err := repo.CancelReminder(ctx, afterDel.ReminderID)
	if err != nil || cancelled.Status != ReminderStatusCancelled {
		t.Fatalf("CancelReminder = (%+v, %v)", cancelled, err)
	}
	if err := repo.DeleteReminder(ctx, cancelled.ReminderID); err != nil {
		t.Fatalf("DeleteReminder: %v", err)
	}
	if _, err := repo.GetReminder(ctx, cancelled.ReminderID); !errors.Is(err, ErrReminderNotFound) {
		t.Fatalf("deleted reminder GetReminder err = %v, want ErrReminderNotFound", err)
	}
}
