package repository

import (
	"context"
	"strings"
	"testing"
)

func TestScrubLegacyEventPayloadsBoundedAndIdempotent(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	repo := New(database)
	session, err := repo.CreateSession(ctx, "Legacy scrub")
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	type seededRow struct {
		eventType string
		payload   string
		wantScrub bool
		eventID   string
	}
	rows := []seededRow{
		{eventType: "system", payload: `{"secret":"sk-system-secret","token":"tok_1"}`, wantScrub: true},
		{eventType: "SYSTEM", payload: `{"apiKey":"upper-system-secret"}`, wantScrub: true},
		{eventType: "TURING_EVENT_TYPE_SYSTEM", payload: `{"password":"prefixed-system-secret"}`, wantScrub: true},
		{eventType: "error", payload: `{"message":"provider stack","authorization":"Bearer err-secret"}`, wantScrub: true},
		{eventType: "TURING_EVENT_TYPE_ERROR", payload: `not-even-json-secret-blob`, wantScrub: true},
		{eventType: "legacy.unknown.debug", payload: `{"dump":"` + strings.Repeat("S", 32*1024) + `"}`, wantScrub: true},
		{eventType: "", payload: `{"blankTypeSecret":"leak"}`, wantScrub: true},
		// Already clean legacy rows should not be counted as scrubbed.
		{eventType: "system", payload: `{}`, wantScrub: false},
		// Known durable rows — including aliased spellings — must be preserved at rest.
		{eventType: "message.delta", payload: `{"messageId":"msg_1","delta":"hello"}`, wantScrub: false},
		{eventType: "agent.run.step", payload: `{"note":"Using material recalled from earlier conversations"}`, wantScrub: false},
		{eventType: "AGENT_RUN_STARTED", payload: `{"jobId":"job_1","runState":{"runId":"run_1","stateVersion":1}}`, wantScrub: false},
		{eventType: "session.updated", payload: `{"title":"Keep me","status":"active","updatedAt":"2026-08-20T00:00:00Z"}`, wantScrub: false},
	}

	for i := range rows {
		ev, err := repo.AppendEvent(ctx, AppendEventInput{
			SessionID:   session.SessionID,
			TraceID:     "trace_scrub",
			Type:        rows[i].eventType,
			PayloadJSON: rows[i].payload,
		})
		if err != nil {
			t.Fatalf("AppendEvent(%q): %v", rows[i].eventType, err)
		}
		rows[i].eventID = ev.EventID
	}

	// Drive bounded passes (batchSize=2, maxScrubbed=3) over 7 targets: 3 + 3 + 1.
	first, err := repo.ScrubLegacyEventPayloadsWithBounds(ctx, 2, 3)
	if err != nil {
		t.Fatalf("first scrub pass: %v", err)
	}
	if first.Scrubbed != 3 || !first.HasMore || first.Batches != 2 {
		t.Fatalf("first pass = %+v, want Scrubbed=3 Batches=2 HasMore=true", first)
	}

	second, err := repo.ScrubLegacyEventPayloadsWithBounds(ctx, 2, 3)
	if err != nil {
		t.Fatalf("second scrub pass: %v", err)
	}
	if second.Scrubbed != 3 || !second.HasMore || second.Batches != 2 {
		t.Fatalf("second pass = %+v, want Scrubbed=3 Batches=2 HasMore=true", second)
	}

	third, err := repo.ScrubLegacyEventPayloadsWithBounds(ctx, 2, 3)
	if err != nil {
		t.Fatalf("third scrub pass: %v", err)
	}
	if third.Scrubbed != 1 || third.HasMore || third.Batches != 1 {
		t.Fatalf("third pass = %+v, want Scrubbed=1 Batches=1 HasMore=false", third)
	}

	// Idempotency: a fourth pass must touch zero rows.
	fourth, err := repo.ScrubLegacyEventPayloads(ctx)
	if err != nil {
		t.Fatalf("fourth scrub pass: %v", err)
	}
	if fourth.Scrubbed != 0 || fourth.HasMore || fourth.Batches != 0 {
		t.Fatalf("fourth pass = %+v, want zero work", fourth)
	}

	for _, row := range rows {
		var stored string
		if err := database.QueryRowContext(ctx, `SELECT payload_json FROM events WHERE id = ?`, row.eventID).Scan(&stored); err != nil {
			t.Fatalf("select event %s: %v", row.eventID, err)
		}
		if row.wantScrub {
			if stored != "{}" {
				t.Fatalf("legacy %q row still holds %q, want {}", row.eventType, stored)
			}
			continue
		}
		if stored != row.payload {
			t.Fatalf("preserved %q row changed from %q to %q", row.eventType, row.payload, stored)
		}
	}
}
