package events

import (
	"context"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestTUR017PrunedEventsSignalExplicitReplayGapResyncInsteadOfSilentOmission(t *testing.T) {
	h := newEventHarness(t)
	client := turingv1.NewEventServiceClient(h.conn)
	ctx := context.Background()

	session, err := h.repo.CreateSession(ctx, "Replay gap session")
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 5; i++ {
		if _, err := h.repo.AppendEvent(ctx, repository.AppendEventInput{
			SessionID:   session.SessionID,
			TraceID:     "tr_gap",
			Type:        "message.delta",
			PayloadJSON: `{}`,
		}); err != nil {
			t.Fatal(err)
		}
	}

	// Age events 1..3 past the 30-day retention window while keeping 4..5 recent.
	nowTime := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	oldTS := repository.FormatTimestamp(nowTime.Add(-60 * 24 * time.Hour))
	recentTS := repository.FormatTimestamp(nowTime.Add(-1 * time.Hour))
	if _, err := h.repo.CurrentDB().ExecContext(ctx, `
		UPDATE events SET created_at = ? WHERE session_id = ? AND sequence <= 3;
		UPDATE events SET created_at = ? WHERE session_id = ? AND sequence > 3;
	`, oldTS, session.SessionID, recentTS, session.SessionID); err != nil {
		t.Fatal(err)
	}

	rep, err := h.repo.SweepBoundedRetention(ctx, nowTime, repository.RetentionServerSettings{
		EventsDays: 30,
		BatchLimit: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.EventsPruned != 3 {
		t.Fatalf("EventsPruned = %d, want 3", rep.EventsPruned)
	}

	// 1. ListEvents with after_sequence behind pruned watermark MUST set
	// resync_required=true and pruned_through_sequence=3 with empty events.
	listGap, err := client.ListEvents(ctx, &turingv1.ListEventsRequest{
		SessionId:     session.SessionID,
		AfterSequence: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !listGap.GetResyncRequired() || listGap.GetPrunedThroughSequence() != 3 || listGap.GetLatestSequence() != 5 || len(listGap.GetEvents()) != 0 {
		t.Fatalf("ListEvents behind prune: resync=%v pruned=%d latest=%d events=%d",
			listGap.GetResyncRequired(), listGap.GetPrunedThroughSequence(), listGap.GetLatestSequence(), len(listGap.GetEvents()))
	}

	// 2. ListEvents from after_sequence == pruned_through_sequence replays 4..5 with resync_required=false.
	listOK, err := client.ListEvents(ctx, &turingv1.ListEventsRequest{
		SessionId:     session.SessionID,
		AfterSequence: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if listOK.GetResyncRequired() || len(listOK.GetEvents()) != 2 || listOK.GetEvents()[0].GetSequence() != 4 || listOK.GetEvents()[1].GetSequence() != 5 {
		t.Fatalf("ListEvents at prune watermark: resync=%v count=%d", listOK.GetResyncRequired(), len(listOK.GetEvents()))
	}

	// 3. SubscribeSessionEvents with cursor behind pruned watermark MUST fail with FailedPrecondition.
	gapCtx, cancelGap := context.WithTimeout(ctx, time.Second)
	defer cancelGap()
	gapStream, err := client.SubscribeSessionEvents(gapCtx, &turingv1.SubscribeSessionEventsRequest{
		SessionId:     session.SessionID,
		AfterSequence: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := gapStream.Recv(); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("SubscribeSessionEvents behind prune err = %v, want FailedPrecondition", err)
	}

	// 4. SubscribeSessionEvents after resync (cursor == pruned_through_sequence) replays 4 and 5 cleanly.
	okCtx, cancelOK := context.WithTimeout(ctx, time.Second)
	defer cancelOK()
	okStream, err := client.SubscribeSessionEvents(okCtx, &turingv1.SubscribeSessionEventsRequest{
		SessionId:     session.SessionID,
		AfterSequence: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []int64{4, 5} {
		ev, err := okStream.Recv()
		if err != nil {
			t.Fatal(err)
		}
		if ev.GetSequence() != want {
			t.Fatalf("replayed sequence = %d, want %d", ev.GetSequence(), want)
		}
	}
}
