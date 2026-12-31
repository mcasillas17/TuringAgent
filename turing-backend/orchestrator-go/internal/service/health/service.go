// Package health serves HealthService: live structured per-component readiness,
// explicit remediation classification, queue pressure, and build/schema version.
package health

import (
	"context"
	"math"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	internalhealth "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/health"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// QueueCapacity summarizes live worker concurrency configuration and count.
type QueueCapacity struct {
	ConnectedWorkers     int32
	MaxConcurrentRuns    int32
	AttendedReserveSlots int32
}

// QueueCapacitySource is satisfied by service/runtime to report live worker
// capacity without coupling health or telemetry to runtime internals.
type QueueCapacitySource interface {
	QueueCapacity() QueueCapacity
}

// HealthRefresher is optionally implemented by QueueCapacitySource (runtime)
// so HealthService.Check observes live worker lease expiration and startup
// grace even when the background reaper is disabled.
type HealthRefresher interface {
	RefreshHealth(ctx context.Context)
}

// Server serves public HealthService RPCs.
type Server struct {
	turingv1.UnimplementedHealthServiceServer

	tracker       *internalhealth.Tracker
	repo          *repository.Repository
	capacity      QueueCapacitySource
	schemaVersion string
	now           func() time.Time
}

// New builds a HealthService server backed by tracker and repo.
func New(tracker *internalhealth.Tracker, repo *repository.Repository, capacity QueueCapacitySource, schemaVersion string) *Server {
	return &Server{
		tracker:       tracker,
		repo:          repo,
		capacity:      capacity,
		schemaVersion: schemaVersion,
		now:           func() time.Time { return time.Now().UTC() },
	}
}

// NewWithClock builds a HealthService server with a fixed clock for tests.
func NewWithClock(tracker *internalhealth.Tracker, repo *repository.Repository, capacity QueueCapacitySource, schemaVersion string, now func() time.Time) *Server {
	s := New(tracker, repo, capacity, schemaVersion)
	if now != nil {
		s.now = now
	}
	return s
}

func (s *Server) Check(ctx context.Context, _ *turingv1.HealthCheckRequest) (*turingv1.HealthCheckResponse, error) {
	if s.repo != nil {
		// Probe through repository's sole claimed ComponentDatabase writer so
		// closed or unavailable SQLite immediately participates in readiness.
		_ = s.repo.ProbeDatabaseHealth(ctx)
	}
	if refresher, ok := s.capacity.(HealthRefresher); ok {
		// Refresh live worker lease & startup-grace state so Check never
		// reports a hung or never-connected worker as healthy.
		refresher.RefreshHealth(ctx)
	}
	if s.tracker == nil {
		return &turingv1.HealthCheckResponse{
			Ok:        true,
			Readiness: turingv1.ReadinessStatus_READINESS_STATUS_READY,
			CheckedAt: timestamppb.New(s.now()),
		}, nil
	}

	snap := s.tracker.Snapshot()
	resp := &turingv1.HealthCheckResponse{
		Ok:         snap.OK,
		Readiness:  readinessToProto(snap.Readiness),
		Components: componentsToProto(snap.Components),
		CheckedAt:  timestamppb.New(snap.CheckedAt),
	}

	// Best-effort live queue pressure: if the database is down, still return
	// the structured component health report so the operator sees why.
	if s.repo != nil {
		if pressure, err := s.repo.QueuePressure(ctx, s.now()); err == nil {
			var capSnapshot QueueCapacity
			if s.capacity != nil {
				capSnapshot = s.capacity.QueueCapacity()
			}
			resp.QueuePressure = QueuePressureToProto(pressure, capSnapshot)
		}
	}
	return resp, nil
}

func (s *Server) Version(context.Context, *turingv1.VersionRequest) (*turingv1.VersionResponse, error) {
	return &turingv1.VersionResponse{Version: "1.0.0-go", SchemaVersion: s.schemaVersion}, nil
}

// QueuePressureToProto converts repository queue metrics plus live worker
// capacity into the shared wire representation used by HealthService and
// TelemetryService.
func QueuePressureToProto(pressure repository.QueuePressure, capacity QueueCapacity) *turingv1.QueuePressure {
	return &turingv1.QueuePressure{
		QueuedTotal:          pressure.QueuedTotal,
		QueuedAttended:       pressure.QueuedAttended,
		QueuedUnattended:     pressure.QueuedUnattended,
		InFlightRuns:         pressure.InFlightRuns,
		WaitingApprovalRuns:  pressure.WaitingApprovalRuns,
		UnroutableQueued:     pressure.UnroutableQueued,
		OldestQueuedAgeMs:    pressure.OldestQueuedAgeMs,
		MaxConcurrentRuns:    capacity.MaxConcurrentRuns,
		AttendedReserveSlots: capacity.AttendedReserveSlots,
		ConnectedWorkers:     capacity.ConnectedWorkers,
	}
}

func readinessToProto(readiness internalhealth.Readiness) turingv1.ReadinessStatus {
	switch readiness {
	case internalhealth.ReadinessReady:
		return turingv1.ReadinessStatus_READINESS_STATUS_READY
	case internalhealth.ReadinessStarting:
		return turingv1.ReadinessStatus_READINESS_STATUS_STARTING
	case internalhealth.ReadinessDegraded:
		return turingv1.ReadinessStatus_READINESS_STATUS_DEGRADED
	case internalhealth.ReadinessUnhealthy:
		return turingv1.ReadinessStatus_READINESS_STATUS_UNHEALTHY
	default:
		return turingv1.ReadinessStatus_READINESS_STATUS_UNSPECIFIED
	}
}

func stateToProto(state internalhealth.State) turingv1.ComponentHealthState {
	switch state {
	case internalhealth.StateStarting:
		return turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_STARTING
	case internalhealth.StateReady:
		return turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_READY
	case internalhealth.StatePaused:
		return turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_PAUSED
	case internalhealth.StateDegraded:
		return turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_DEGRADED
	case internalhealth.StateError:
		return turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_ERROR
	default:
		return turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_UNSPECIFIED
	}
}

func remedyToProto(remedy internalhealth.Remedy) turingv1.HealthRemediation {
	switch remedy {
	case internalhealth.RemedyNone:
		return turingv1.HealthRemediation_HEALTH_REMEDIATION_NONE
	case internalhealth.RemedyRestartMayFix:
		return turingv1.HealthRemediation_HEALTH_REMEDIATION_RESTART_MAY_FIX
	case internalhealth.RemedyNeedsPerson:
		return turingv1.HealthRemediation_HEALTH_REMEDIATION_NEEDS_PERSON
	default:
		return turingv1.HealthRemediation_HEALTH_REMEDIATION_UNSPECIFIED
	}
}

func componentsToProto(components []internalhealth.ComponentSnapshot) []*turingv1.ComponentHealth {
	out := make([]*turingv1.ComponentHealth, 0, len(components))
	for _, comp := range components {
		failures := comp.ConsecutiveFailures
		if failures > math.MaxInt32 {
			failures = math.MaxInt32
		}
		metrics := make([]*turingv1.ComponentMetric, 0, len(comp.Metrics))
		for _, m := range comp.Metrics {
			metrics = append(metrics, &turingv1.ComponentMetric{
				Key:   string(m.Key),
				Value: m.Value,
			})
		}
		var updatedAt *timestamppb.Timestamp
		if !comp.UpdatedAt.IsZero() {
			updatedAt = timestamppb.New(comp.UpdatedAt)
		}
		out = append(out, &turingv1.ComponentHealth{
			Id:                  string(comp.ID),
			Required:            comp.Required,
			State:               stateToProto(comp.State),
			Remediation:         remedyToProto(comp.Remedy),
			ReasonCode:          string(comp.ReasonCode),
			Summary:             comp.Summary,
			ConsecutiveFailures: int32(failures),
			Metrics:             metrics,
			UpdatedAt:           updatedAt,
		})
	}
	return out
}
