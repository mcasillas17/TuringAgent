package reminders

import (
	"context"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type spyHints struct{ count int }

func (s *spyHints) PublishAttentionChanged() { s.count++ }

func TestReminderServiceLifecycleAttentionHintsAndNoUnattendedToolSmuggling(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	if err := db.ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	repo := repository.New(database)
	auto, err := repo.CreateAutomation(ctx, repository.AutomationInput{
		Name:         "Linked summary",
		Prompt:       "Summarize notes",
		Schedule:     repository.Schedule{Kind: repository.ScheduleInterval, Interval: time.Hour},
		Enabled:      false,
		AllowedTools: nil,
	})
	if err != nil {
		t.Fatal(err)
	}

	svc := New(repo)
	hints := &spyHints{}
	svc.SetAttentionHints(hints)
	baseNow := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	svc.SetClock(func() time.Time { return baseNow })

	created, err := svc.CreateReminder(ctx, &turingv1.CreateReminderRequest{
		Title:        "Review release checklist",
		Body:         "Verify rollback script",
		DueAt:        timestamppb.New(baseNow.Add(-time.Minute)),
		Timezone:     "America/New_York",
		AutomationId: auto.AutomationID,
	})
	if err != nil {
		t.Fatalf("CreateReminder: %v", err)
	}
	if created.GetStatus() != turingv1.ReminderStatus_REMINDER_STATUS_PENDING || created.GetStateVersion() != 1 {
		t.Fatalf("created = %+v", created)
	}

	// ProcessDueRemindersDuty marks the reminder due, publishes attention hint,
	// and NEVER creates any agent_runs or jobs for the linked automation!
	if err := svc.ProcessDueRemindersDuty(ctx); err != nil {
		t.Fatalf("ProcessDueRemindersDuty: %v", err)
	}
	if hints.count != 1 {
		t.Fatalf("attention hints = %d, want 1", hints.count)
	}
	var runCount int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM agent_runs`).Scan(&runCount); err != nil {
		t.Fatal(err)
	}
	if runCount != 0 {
		t.Fatalf("reminder must never smuggle or trigger unattended runs, got %d runs", runCount)
	}

	// Snooze by duration_minutes, then complete.
	snoozed, err := svc.SnoozeReminder(ctx, &turingv1.SnoozeReminderRequest{
		ReminderId:      created.GetReminderId(),
		DurationMinutes: 30,
	})
	if err != nil {
		t.Fatalf("SnoozeReminder: %v", err)
	}
	if snoozed.GetStatus() != turingv1.ReminderStatus_REMINDER_STATUS_SNOOZED || snoozed.GetStateVersion() != 2 {
		t.Fatalf("snoozed = %+v", snoozed)
	}
	completed, err := svc.CompleteReminder(ctx, &turingv1.CompleteReminderRequest{
		ReminderId: created.GetReminderId(),
	})
	if err != nil {
		t.Fatalf("CompleteReminder: %v", err)
	}
	if completed.GetStatus() != turingv1.ReminderStatus_REMINDER_STATUS_COMPLETED || completed.GetStateVersion() != 3 {
		t.Fatalf("completed = %+v", completed)
	}
	if hints.count < 3 {
		t.Fatalf("expected attention hints on due, snooze, and complete; got %d", hints.count)
	}

	// Cover GetReminder, ListReminders, UpdateReminder, CancelReminder, DeleteReminder & error codes.
	got, err := svc.GetReminder(ctx, &turingv1.GetReminderRequest{ReminderId: created.GetReminderId()})
	if err != nil || got.GetReminderId() != created.GetReminderId() {
		t.Fatalf("GetReminder = (%+v, %v)", got, err)
	}
	listed, err := svc.ListReminders(ctx, &turingv1.ListRemindersRequest{IncludeTerminal: true, Limit: 10})
	if err != nil || len(listed.GetReminders()) != 1 {
		t.Fatalf("ListReminders = (%+v, %v)", listed, err)
	}
	rem2, err := svc.CreateReminder(ctx, &turingv1.CreateReminderRequest{
		Title:    "Update & cancel test",
		DueAt:    timestamppb.New(baseNow.Add(time.Hour)),
		Timezone: "UTC",
	})
	if err != nil {
		t.Fatal(err)
	}
	updated, err := svc.UpdateReminder(ctx, &turingv1.UpdateReminderRequest{
		ReminderId: rem2.GetReminderId(),
		Title:      "Updated title",
		Timezone:   "UTC",
		DueAt:      timestamppb.New(baseNow.Add(2 * time.Hour)),
	})
	if err != nil || updated.GetTitle() != "Updated title" || updated.GetStateVersion() != 2 {
		t.Fatalf("UpdateReminder = (%+v, %v)", updated, err)
	}
	cancelled, err := svc.CancelReminder(ctx, &turingv1.CancelReminderRequest{ReminderId: rem2.GetReminderId()})
	if err != nil || cancelled.GetStatus() != turingv1.ReminderStatus_REMINDER_STATUS_CANCELLED {
		t.Fatalf("CancelReminder = (%+v, %v)", cancelled, err)
	}
	if _, err := svc.DeleteReminder(ctx, &turingv1.DeleteReminderRequest{ReminderId: rem2.GetReminderId()}); err != nil {
		t.Fatalf("DeleteReminder: %v", err)
	}
	if _, err := svc.GetReminder(ctx, &turingv1.GetReminderRequest{ReminderId: rem2.GetReminderId()}); status.Code(err) != codes.NotFound {
		t.Fatalf("deleted GetReminder code = %v, want NotFound", status.Code(err))
	}
	if _, err := svc.CreateReminder(ctx, &turingv1.CreateReminderRequest{Title: "", Timezone: "UTC"}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("empty title code = %v, want InvalidArgument", status.Code(err))
	}
}
