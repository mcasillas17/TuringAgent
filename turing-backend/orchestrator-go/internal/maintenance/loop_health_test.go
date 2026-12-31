package maintenance

import (
	"context"
	"errors"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/health"
)

func TestLoopTickHealthThresholdAndRecovery(t *testing.T) {
	tracker := health.NewTracker()
	loop := New()
	if err := loop.AttachHealth(tracker); err != nil {
		t.Fatal(err)
	}

	var dutyErr error
	loop.Register("flaky duty", func(context.Context) error { return dutyErr })

	// Clean tick keeps maintenance ready.
	loop.Tick(context.Background())
	if got := tracker.Snapshot().Components[0]; got.State != health.StateReady {
		t.Fatalf("clean tick = %+v, want ready", got)
	}

	// Two failing ticks stay ready; third enters error restart_may_fix with failed_duties=1.
	dutyErr = errors.New("temporary storage hiccup")
	loop.Tick(context.Background())
	loop.Tick(context.Background())
	if got := tracker.Snapshot().Components[0]; got.State != health.StateReady || got.ConsecutiveFailures != 2 {
		t.Fatalf("after 2 failing ticks = %+v, want ready streak 2", got)
	}
	loop.Tick(context.Background())
	got := tracker.Snapshot().Components[0]
	if got.State != health.StateError || got.Remedy != health.RemedyRestartMayFix ||
		got.ReasonCode != health.ReasonMaintenanceDutyFailed ||
		len(got.Metrics) != 1 || got.Metrics[0].Key != health.MetricFailedDuties || got.Metrics[0].Value != 1 {
		t.Fatalf("after 3 failing ticks = %+v, want error restart_may_fix failed_duties=1", got)
	}

	// Next clean tick clears the error back to ready.
	dutyErr = nil
	loop.Tick(context.Background())
	if got := tracker.Snapshot().Components[0]; got.State != health.StateReady || got.ConsecutiveFailures != 0 {
		t.Fatalf("after clean recovery tick = %+v, want ready streak 0", got)
	}
}
