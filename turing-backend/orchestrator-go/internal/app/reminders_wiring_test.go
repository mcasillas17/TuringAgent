package app

import (
	"context"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestAppRegistersReminderServicePublicOnlyAndProcessesDueOnMaintenance(t *testing.T) {
	ticks := make(chan time.Time, 1)
	prevTicks := maintenanceTicks
	maintenanceTicks = func(time.Duration) (<-chan time.Time, func()) {
		return ticks, func() {}
	}
	t.Cleanup(func() { maintenanceTicks = prevTicks })

	application := newTestApp(t)
	if _, ok := application.PublicServer.GetServiceInfo()["turing.v1.ReminderService"]; !ok {
		t.Fatal("public server missing turing.v1.ReminderService")
	}
	if _, ok := application.InternalServer.GetServiceInfo()["turing.v1.ReminderService"]; ok {
		t.Fatal("internal server must not register turing.v1.ReminderService")
	}

	ctx := context.Background()
	dueAt := time.Now().UTC().Add(-time.Minute)
	rem, err := application.ReminderService.CreateReminder(ctx, &turingv1.CreateReminderRequest{
		Title:    "Confirm backup",
		Timezone: "UTC",
		DueAt:    timestamppb.New(dueAt),
	})
	if err != nil {
		t.Fatalf("CreateReminder: %v", err)
	}
	ticks <- time.Now().UTC()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		got, err := application.ReminderService.GetReminder(ctx, &turingv1.GetReminderRequest{ReminderId: rem.GetReminderId()})
		if err == nil && got.GetStatus() == turingv1.ReminderStatus_REMINDER_STATUS_DUE {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("maintenance loop did not process due reminder within 3s")
}
