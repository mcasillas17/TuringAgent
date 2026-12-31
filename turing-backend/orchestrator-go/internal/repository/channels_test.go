package repository

import (
	"context"
	"errors"
	"testing"
	"time"
)

func setupChannelBindingFixture(t *testing.T, repo *Repository, suffix string) ChannelBinding {
	t.Helper()
	ctx := context.Background()
	session, err := repo.CreateSession(ctx, "Slack DM "+suffix)
	if err != nil {
		t.Fatal(err)
	}
	binding, err := repo.CreateChannelBinding(ctx, NewChannelBinding{
		BindingID:            "chb_" + suffix,
		Platform:             ChannelPlatformSlack,
		DisplayName:          "Slack DM " + suffix,
		WorkspaceID:          "T" + suffix,
		OwnerUserID:          "U" + suffix,
		DMChannelID:          "D" + suffix,
		SessionID:            session.SessionID,
		AppTokenCiphertext:   []byte("01234app-cipher"),
		AppTokenHint:         "••••app1",
		BotTokenCiphertext:   []byte("01234bot-cipher"),
		BotTokenHint:         "••••bot1",
		AllowPointerFallback: true,
		ScopeSnapshotJSON:    MarshalChannelScopeSnapshot(ChannelPlatformSlack, "T"+suffix, "U"+suffix, "D"+suffix),
	})
	if err != nil {
		t.Fatal(err)
	}
	return binding
}

func TestChannelDeliveryGenerationFenceProtectsNewerPayload(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	repo := New(database)
	binding := setupChannelBindingFixture(t, repo, "gen1")
	base := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)

	first, err := repo.EnqueueChannelDelivery(ctx, EnqueueChannelDeliveryInput{
		BindingID:    binding.BindingID,
		DeliveryKey:  "reminder:rem_1",
		SubjectID:    "rem_1",
		Reason:       ChannelDeliveryReasonDueReminder,
		StateVersion: 1,
		PayloadText:  "Old reminder text",
		Now:          base,
	})
	if err != nil || !first.Inserted || first.Delivery.Generation != 1 {
		t.Fatalf("first enqueue = %+v, err = %v", first, err)
	}

	claimed, err := repo.ClaimOutboundChannelDeliveries(ctx, ChannelPlatformSlack, 10, time.Minute, base)
	if err != nil || len(claimed) != 1 {
		t.Fatalf("claim = %+v, err = %v", claimed, err)
	}

	// A newer state version replaces the in-flight payload and bumps generation.
	replaced, err := repo.EnqueueChannelDelivery(ctx, EnqueueChannelDeliveryInput{
		BindingID:    binding.BindingID,
		DeliveryKey:  "reminder:rem_1",
		SubjectID:    "rem_1",
		Reason:       ChannelDeliveryReasonDueReminder,
		StateVersion: 2,
		PayloadText:  "Newer reminder text",
		Now:          base.Add(time.Second),
	})
	if err != nil || !replaced.Replaced || replaced.Delivery.Generation != 2 || replaced.Delivery.Status != ChannelDeliveryStatusQueued {
		t.Fatalf("replaced = %+v, err = %v", replaced, err)
	}

	// The older in-flight attempt finishes and reports SENT against generation 1.
	// It must NOT overwrite or clear generation 2's payload.
	stale, err := repo.ReportChannelDeliveryOutcome(ctx, ReportChannelDeliveryOutcomeInput{
		DeliveryID:        claimed[0].Delivery.DeliveryID,
		Generation:        1,
		ClaimToken:        claimed[0].ClaimToken,
		Outcome:           ChannelDeliveryOutcomeSent,
		PlatformMessageID: "1700000000.000100",
		Now:               base.Add(2 * time.Second),
	})
	if err != nil || !stale.StaleGeneration {
		t.Fatalf("stale report = %+v, err = %v; want StaleGeneration=true", stale, err)
	}
	if stale.Delivery.Generation != 2 || stale.Delivery.Status != ChannelDeliveryStatusQueued || stale.Delivery.PayloadText != "Newer reminder text" {
		t.Fatalf("stale attempt mutated newer generation: %+v", stale.Delivery)
	}
}

func TestChannelDeliveryDeferralDoesNotCountAsFailure(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	repo := New(database)
	binding := setupChannelBindingFixture(t, repo, "defer1")
	base := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)

	enq, err := repo.EnqueueChannelDelivery(ctx, EnqueueChannelDeliveryInput{
		BindingID:   binding.BindingID,
		DeliveryKey: "turn:run_1",
		SubjectID:   "run_1",
		Reason:      ChannelDeliveryReasonTurnReply,
		PayloadText: "Hello owner",
		Now:         base,
	})
	if err != nil {
		t.Fatal(err)
	}
	for i := range 5 {
		nowAt := base.Add(time.Duration(i*10) * time.Second)
		claimed, err := repo.ClaimOutboundChannelDeliveries(ctx, ChannelPlatformSlack, 10, time.Minute, nowAt)
		if err != nil || len(claimed) != 1 {
			t.Fatalf("deferral round %d claim = %d, err = %v", i, len(claimed), err)
		}
		res, err := repo.ReportChannelDeliveryOutcome(ctx, ReportChannelDeliveryOutcomeInput{
			DeliveryID: enq.Delivery.DeliveryID,
			Generation: claimed[0].Delivery.Generation,
			ClaimToken: claimed[0].ClaimToken,
			Outcome:    ChannelDeliveryOutcomeDeferred,
			RetryAfter: 5 * time.Second,
			Now:        nowAt,
		})
		if err != nil {
			t.Fatal(err)
		}
		if res.Delivery.Status != ChannelDeliveryStatusDeferred || res.Delivery.AttemptCount != 0 {
			t.Fatalf("after deferral %d: status=%s attempts=%d, want deferred/0", i, res.Delivery.Status, res.Delivery.AttemptCount)
		}
	}
}

func TestChannelDeliveryPerConversationOrderingAndThreeFailureRelease(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	repo := New(database)
	bindingA := setupChannelBindingFixture(t, repo, "ordA")
	bindingB := setupChannelBindingFixture(t, repo, "ordB")
	base := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)

	firstA, err := repo.EnqueueChannelDelivery(ctx, EnqueueChannelDeliveryInput{
		BindingID: bindingA.BindingID, DeliveryKey: "k1", SubjectID: "r1",
		Reason: ChannelDeliveryReasonTurnReply, PayloadText: "A1", Now: base,
	})
	if err != nil {
		t.Fatal(err)
	}
	secondA, err := repo.EnqueueChannelDelivery(ctx, EnqueueChannelDeliveryInput{
		BindingID: bindingA.BindingID, DeliveryKey: "k2", SubjectID: "r2",
		Reason: ChannelDeliveryReasonTurnReply, PayloadText: "A2", Now: base.Add(time.Second),
	})
	if err != nil {
		t.Fatal(err)
	}
	firstB, err := repo.EnqueueChannelDelivery(ctx, EnqueueChannelDeliveryInput{
		BindingID: bindingB.BindingID, DeliveryKey: "k1", SubjectID: "rb1",
		Reason: ChannelDeliveryReasonTurnReply, PayloadText: "B1", Now: base.Add(2 * time.Second),
	})
	if err != nil {
		t.Fatal(err)
	}

	// Polling claims A1 and B1 concurrently (B never waits on A), and never claims A2 before A1.
	claimed, err := repo.ClaimOutboundChannelDeliveries(ctx, ChannelPlatformSlack, 10, time.Minute, base.Add(3*time.Second))
	if err != nil || len(claimed) != 2 {
		t.Fatalf("claimed = %d, err = %v; want 2 (A1 and B1)", len(claimed), err)
	}
	if claimed[0].Delivery.DeliveryID != firstA.Delivery.DeliveryID || claimed[1].Delivery.DeliveryID != firstB.Delivery.DeliveryID {
		t.Fatalf("unexpected claimed order: %s, %s", claimed[0].Delivery.DeliveryID, claimed[1].Delivery.DeliveryID)
	}
	// Mark B1 sent.
	if _, err := repo.ReportChannelDeliveryOutcome(ctx, ReportChannelDeliveryOutcomeInput{
		DeliveryID: firstB.Delivery.DeliveryID, Generation: 1, ClaimToken: claimed[1].ClaimToken,
		Outcome: ChannelDeliveryOutcomeSent, PlatformMessageID: "ts_b1", Now: base.Add(4 * time.Second),
	}); err != nil {
		t.Fatal(err)
	}

	// Fail A1 twice: A2 must still wait behind A1.
	claimToken := claimed[0].ClaimToken
	for attempt := 1; attempt <= 3; attempt++ {
		nowAt := base.Add(time.Duration(attempt*60) * time.Second)
		if attempt > 1 {
			nextClaim, err := repo.ClaimOutboundChannelDeliveries(ctx, ChannelPlatformSlack, 10, time.Minute, nowAt)
			if err != nil || len(nextClaim) != 1 || nextClaim[0].Delivery.DeliveryID != firstA.Delivery.DeliveryID {
				t.Fatalf("attempt %d claim = %+v, err = %v; want only A1", attempt, nextClaim, err)
			}
			claimToken = nextClaim[0].ClaimToken
		}
		res, err := repo.ReportChannelDeliveryOutcome(ctx, ReportChannelDeliveryOutcomeInput{
			DeliveryID: firstA.Delivery.DeliveryID, Generation: 1, ClaimToken: claimToken,
			Outcome: ChannelDeliveryOutcomeRetryableFailure, RetryAfter: time.Second, Now: nowAt,
		})
		if err != nil {
			t.Fatal(err)
		}
		if attempt < 3 && res.Delivery.Status != ChannelDeliveryStatusQueued {
			t.Fatalf("attempt %d status = %s, want queued", attempt, res.Delivery.Status)
		}
		if attempt == 3 {
			if res.Delivery.Status != ChannelDeliveryStatusDropped || res.Delivery.PayloadText != "" || res.Delivery.TerminalReasonCode != "max_attempts_exhausted" {
				t.Fatalf("3rd failure must drop content-free: %+v", res.Delivery)
			}
		}
	}

	// After A1's 3rd failure, A2 is released!
	released, err := repo.ClaimOutboundChannelDeliveries(ctx, ChannelPlatformSlack, 10, time.Minute, base.Add(5*time.Minute))
	if err != nil || len(released) != 1 || released[0].Delivery.DeliveryID != secondA.Delivery.DeliveryID {
		t.Fatalf("released = %+v, err = %v; want A2", released, err)
	}
}

func TestChannelDeliveryTypedGoneCrashMidSendUncertainAndNoRequeue(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	repo := New(database)
	binding := setupChannelBindingFixture(t, repo, "term1")
	base := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)

	goneEnq, err := repo.EnqueueChannelDelivery(ctx, EnqueueChannelDeliveryInput{
		BindingID: binding.BindingID, DeliveryKey: "gone:1", SubjectID: "r1",
		Reason: ChannelDeliveryReasonTurnReply, PayloadText: "secret reply", Now: base,
	})
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := repo.ClaimOutboundChannelDeliveries(ctx, ChannelPlatformSlack, 10, time.Minute, base)
	if err != nil || len(claimed) != 1 {
		t.Fatalf("claim = %+v, err = %v", claimed, err)
	}
	goneRes, err := repo.ReportChannelDeliveryOutcome(ctx, ReportChannelDeliveryOutcomeInput{
		DeliveryID: goneEnq.Delivery.DeliveryID, Generation: 1, ClaimToken: claimed[0].ClaimToken,
		Outcome: ChannelDeliveryOutcomePlatformGone, ReasonCode: "channel_not_found", Now: base.Add(time.Second),
	})
	if err != nil {
		t.Fatal(err)
	}
	if goneRes.Delivery.Status != ChannelDeliveryStatusGone || goneRes.Delivery.PayloadText != "" || goneRes.Delivery.TerminalReasonCode != "channel_not_found" {
		t.Fatalf("gone = %+v", goneRes.Delivery)
	}
	// Attempting to re-enqueue the same key (even with higher state_version) must NEVER re-queue a gone/dropped record.
	reEnq, err := repo.EnqueueChannelDelivery(ctx, EnqueueChannelDeliveryInput{
		BindingID: binding.BindingID, DeliveryKey: "gone:1", SubjectID: "r1",
		Reason: ChannelDeliveryReasonTurnReply, StateVersion: 2, PayloadText: "try again", Now: base.Add(2 * time.Second),
	})
	if err != nil || !reEnq.AlreadyTerminal || reEnq.Delivery.Status != ChannelDeliveryStatusGone {
		t.Fatalf("gone row must never be re-queued: %+v, err=%v", reEnq, err)
	}

	// Crash-mid-send: an expired in_flight claim transitions to uncertain and is never replayed.
	uncertainEnq, err := repo.EnqueueChannelDelivery(ctx, EnqueueChannelDeliveryInput{
		BindingID: binding.BindingID, DeliveryKey: "crash:1", SubjectID: "r2",
		Reason: ChannelDeliveryReasonUsableResult, PayloadText: "result body", Now: base.Add(3 * time.Second),
	})
	if err != nil {
		t.Fatal(err)
	}
	claimed2, err := repo.ClaimOutboundChannelDeliveries(ctx, ChannelPlatformSlack, 10, 10*time.Second, base.Add(3*time.Second))
	if err != nil || len(claimed2) != 1 {
		t.Fatalf("claim2 = %+v, err = %v", claimed2, err)
	}
	recovered, err := repo.RecoverExpiredInFlightChannelDeliveries(ctx, base.Add(30*time.Second))
	if err != nil || recovered != 1 {
		t.Fatalf("recovered = %d, err = %v; want 1", recovered, err)
	}
	got, err := repo.GetChannelDelivery(ctx, uncertainEnq.Delivery.DeliveryID)
	if err != nil || got.Status != ChannelDeliveryStatusUncertain || got.TerminalReasonCode != "crash_mid_send_uncertain" {
		t.Fatalf("after crash-mid-send recovery: %+v, err=%v", got, err)
	}
	// Never replayed on subsequent poll!
	repolled, err := repo.ClaimOutboundChannelDeliveries(ctx, ChannelPlatformSlack, 10, time.Minute, base.Add(time.Minute))
	if err != nil || len(repolled) != 0 {
		t.Fatalf("uncertain delivery was replayed: %+v, err=%v", repolled, err)
	}
}

func TestChannelDeliveryRejectsInvalidReasonsAndRevokeDropsUnsent(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	repo := New(database)
	binding := setupChannelBindingFixture(t, repo, "rev1")

	if _, err := repo.EnqueueChannelDelivery(ctx, EnqueueChannelDeliveryInput{
		BindingID: binding.BindingID, DeliveryKey: "bad:1", SubjectID: "r1",
		Reason: "progress", PayloadText: "working...",
	}); !errors.Is(err, ErrChannelDeliveryReasonInvalid) {
		t.Fatalf("invalid reason err = %v, want ErrChannelDeliveryReasonInvalid", err)
	}

	queued, err := repo.EnqueueChannelDelivery(ctx, EnqueueChannelDeliveryInput{
		BindingID: binding.BindingID, DeliveryKey: "ok:1", SubjectID: "r1",
		Reason: ChannelDeliveryReasonTurnReply, PayloadText: "pending reply",
	})
	if err != nil {
		t.Fatal(err)
	}
	revoked, err := repo.RevokeChannelBinding(ctx, binding.BindingID)
	if err != nil || revoked.Status != ChannelBindingStatusRevoked || revoked.AppTokenHint != "" || revoked.BotTokenHint != "" {
		t.Fatalf("revoked = %+v, err = %v", revoked, err)
	}
	if _, err := repo.GetSealedChannelBindingTokens(ctx, binding.BindingID); !errors.Is(err, ErrChannelBindingRevoked) {
		t.Fatalf("sealed read after revoke = %v, want ErrChannelBindingRevoked", err)
	}
	after, err := repo.GetChannelDelivery(ctx, queued.Delivery.DeliveryID)
	if err != nil || after.Status != ChannelDeliveryStatusDropped || after.PayloadText != "" || after.TerminalReasonCode != "binding_revoked" {
		t.Fatalf("unsent delivery after revoke = %+v, err = %v", after, err)
	}
}

func TestChannelDeliveryRevokeDuringInFlightRetryDropsInsteadOfRequeuing(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	repo := New(database)
	binding := setupChannelBindingFixture(t, repo, "revflight")
	base := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)

	enq, err := repo.EnqueueChannelDelivery(ctx, EnqueueChannelDeliveryInput{
		BindingID: binding.BindingID, DeliveryKey: "k:inflight", SubjectID: "r1",
		Reason: ChannelDeliveryReasonTurnReply, PayloadText: "sensitive reply", Now: base,
	})
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := repo.ClaimOutboundChannelDeliveries(ctx, ChannelPlatformSlack, 1, time.Minute, base)
	if err != nil || len(claimed) != 1 {
		t.Fatalf("claim = %+v, err = %v", claimed, err)
	}
	// Owner revokes binding while the send attempt is in flight.
	if _, err := repo.RevokeChannelBinding(ctx, binding.BindingID); err != nil {
		t.Fatal(err)
	}
	// In-flight attempt then reports a retryable failure: must drop content-free, NEVER requeue!
	res, err := repo.ReportChannelDeliveryOutcome(ctx, ReportChannelDeliveryOutcomeInput{
		DeliveryID: enq.Delivery.DeliveryID, Generation: 1, ClaimToken: claimed[0].ClaimToken,
		Outcome: ChannelDeliveryOutcomeRetryableFailure, ReasonCode: "net_err", Now: base.Add(time.Second),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Delivery.Status != ChannelDeliveryStatusDropped || res.Delivery.PayloadText != "" || res.Delivery.TerminalReasonCode != "binding_revoked" {
		t.Fatalf("in-flight retry after revoke = %+v, want content-free dropped(binding_revoked)", res.Delivery)
	}
}

func TestChannelDeliveryOversizeNewerVersionWithdrawsOlderQueuedVersion(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	repo := New(database)
	binding := setupChannelBindingFixture(t, repo, "overver")
	base := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)

	v1, err := repo.EnqueueChannelDelivery(ctx, EnqueueChannelDeliveryInput{
		BindingID: binding.BindingID, DeliveryKey: "rem:1", SubjectID: "rem_1",
		Reason: ChannelDeliveryReasonDueReminder, StateVersion: 1, PayloadText: "v1 short", Now: base,
	})
	if err != nil || v1.Delivery.Generation != 1 {
		t.Fatalf("v1 = %+v, err=%v", v1, err)
	}
	v2, err := repo.RecordDroppedChannelDelivery(ctx, RecordDroppedChannelDeliveryInput{
		BindingID: binding.BindingID, DeliveryKey: "rem:1", SubjectID: "rem_1",
		Reason: ChannelDeliveryReasonDueReminder, StateVersion: 2, TerminalReasonCode: "payload_oversize_refused", Now: base.Add(time.Second),
	})
	if err != nil {
		t.Fatal(err)
	}
	if v2.Status != ChannelDeliveryStatusDropped || v2.StateVersion != 2 || v2.Generation != 2 || v2.PayloadText != "" {
		t.Fatalf("v2 oversize drop = %+v, want dropped v2 gen=2 empty payload", v2)
	}
	claimed, err := repo.ClaimOutboundChannelDeliveries(ctx, ChannelPlatformSlack, 10, time.Minute, base.Add(2*time.Second))
	if err != nil || len(claimed) != 0 {
		t.Fatalf("withdrawn v1 was still claimed: %+v", claimed)
	}
}
