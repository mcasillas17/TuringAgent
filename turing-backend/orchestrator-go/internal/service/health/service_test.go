package health

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	internalhealth "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/health"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

type stubCapacity struct {
	cap QueueCapacity
}

func (s stubCapacity) QueueCapacity() QueueCapacity { return s.cap }

func newHealthTestRepo(t *testing.T) (*repository.Repository, *db.DB) {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "health.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(context.Background(), database); err != nil {
		t.Fatal(err)
	}
	return repository.New(database), database
}

func TestCheckReturnsStructuredComponentsQueuePressureAndDegradesWhenDBCloses(t *testing.T) {
	ctx := context.Background()
	repo, database := newHealthTestRepo(t)
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	tracker := internalhealth.NewTrackerWithClock(func() time.Time { return now })
	if err := repo.ClaimDatabaseHealth(tracker); err != nil {
		t.Fatal(err)
	}
	workerWriter, err := tracker.Claim(internalhealth.ComponentWorker, internalhealth.OwnerRuntime, internalhealth.ComponentOptions{Required: true})
	if err != nil {
		t.Fatal(err)
	}
	workerWriter.RecordSuccess(internalhealth.Metric{Key: internalhealth.MetricConnectedWorkers, Value: 1})

	srv := NewWithClock(tracker, repo, stubCapacity{cap: QueueCapacity{
		ConnectedWorkers: 1, MaxConcurrentRuns: 4, AttendedReserveSlots: 1,
	}}, "0045", func() time.Time { return now })

	resp, err := srv.Check(ctx, &turingv1.HealthCheckRequest{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !resp.GetOk() || resp.GetReadiness() != turingv1.ReadinessStatus_READINESS_STATUS_READY {
		t.Fatalf("healthy check = ok:%v readiness:%v, want true READY", resp.GetOk(), resp.GetReadiness())
	}
	if len(resp.GetComponents()) != 2 {
		t.Fatalf("components = %d, want 2", len(resp.GetComponents()))
	}
	qp := resp.GetQueuePressure()
	if qp == nil || qp.GetConnectedWorkers() != 1 || qp.GetMaxConcurrentRuns() != 4 || qp.GetAttendedReserveSlots() != 1 {
		t.Fatalf("queue_pressure = %+v", qp)
	}

	// Closing the database must NOT fail Check with codes.Internal; it must
	// still return the structured component report naming database error + restart_may_fix.
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}
	down, err := srv.Check(ctx, &turingv1.HealthCheckRequest{})
	if err != nil {
		t.Fatalf("Check on closed DB returned RPC error %v, want structured unhealthy response", err)
	}
	if down.GetOk() || down.GetReadiness() != turingv1.ReadinessStatus_READINESS_STATUS_UNHEALTHY {
		t.Fatalf("closed DB check = ok:%v readiness:%v, want false UNHEALTHY", down.GetOk(), down.GetReadiness())
	}
	if down.GetQueuePressure() != nil {
		t.Fatalf("expected nil queue_pressure when DB is closed, got %+v", down.GetQueuePressure())
	}
	dbComp := down.GetComponents()[0]
	if dbComp.GetId() != "database" || dbComp.GetState() != turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_ERROR ||
		dbComp.GetRemediation() != turingv1.HealthRemediation_HEALTH_REMEDIATION_RESTART_MAY_FIX {
		t.Fatalf("database component = %+v, want error restart_may_fix", dbComp)
	}
	if strings.Contains(dbComp.GetSummary(), "sql:") {
		t.Fatalf("raw sql error leaked into summary: %q", dbComp.GetSummary())
	}
}
