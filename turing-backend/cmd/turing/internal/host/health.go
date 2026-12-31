package host

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// ErrUnauthenticated means the orchestrator is up and refused the key: the one
// in .env is not the one it started with.
var ErrUnauthenticated = errors.New("the orchestrator did not accept the app key")

var healthTimeout = 3 * time.Second

// ComponentMetric is one bounded numeric detail reported on a component.
type ComponentMetric struct {
	Key   string
	Value int64
}

// ComponentHealth is one dependency's structured readiness and remediation
// returned by HealthService.Check.
type ComponentHealth struct {
	ID                  string
	Required            bool
	State               string
	Remediation         string
	ReasonCode          string
	Summary             string
	ConsecutiveFailures int32
	Metrics             []ComponentMetric
}

// QueuePressure is the orchestrator's live queue and concurrency snapshot.
type QueuePressure struct {
	QueuedTotal          int64
	QueuedAttended       int64
	QueuedUnattended     int64
	InFlightRuns         int64
	WaitingApprovalRuns  int64
	UnroutableQueued     int64
	OldestQueuedAgeMs    *int64
	MaxConcurrentRuns    int32
	AttendedReserveSlots int32
	ConnectedWorkers     int32
}

// HealthReport is the structured response from HealthService.Check.
type HealthReport struct {
	OK         bool
	Readiness  string
	Components []ComponentHealth
	Queue      *QueuePressure
}

// FetchHealth queries HealthService.Check on 127.0.0.1:port with key as a
// bearer token and returns the full structured health report, even when OK is
// false so callers such as ./turing status can explain what is degraded.
func FetchHealth(ctx context.Context, port int, key string) (HealthReport, error) {
	conn, err := grpc.NewClient(net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return HealthReport{}, fmt.Errorf("could not reach the orchestrator on port %d: %w", port, err)
	}
	defer func() { _ = conn.Close() }()

	ctx, cancel := context.WithTimeout(ctx, healthTimeout)
	defer cancel()
	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+key)
	response, err := turingv1.NewHealthServiceClient(conn).Check(ctx, &turingv1.HealthCheckRequest{})
	if status.Code(err) == codes.Unauthenticated {
		return HealthReport{}, ErrUnauthenticated
	}
	if err != nil {
		return HealthReport{}, fmt.Errorf("the orchestrator did not answer on port %d: %w", port, err)
	}
	return healthReportFromProto(response), nil
}

// CheckHealth asks the orchestrator on 127.0.0.1:port whether it is fully
// healthy (`ok == true`), the way the app does: plain gRPC, with the key as a
// bearer token.
func CheckHealth(ctx context.Context, port int, key string) error {
	report, err := FetchHealth(ctx, port, key)
	if err != nil {
		return err
	}
	if !report.OK {
		if report.Readiness != "" {
			return fmt.Errorf("the orchestrator on port %d reports it is not healthy (%s)", port, report.Readiness)
		}
		return fmt.Errorf("the orchestrator on port %d reports it is not healthy", port)
	}
	return nil
}

// CheckOrchestratorReachable verifies that the orchestrator answers on
// 127.0.0.1:port, accepts key, and its own database component is not in error.
// Unlike CheckHealth, it does not fail because a downstream component such as
// local_engine still holds a sticky error from before a config fix (for
// example `./turing config set TURING_LOCAL_ENGINE_API_KEY`, which restarts
// only the runtime and proves the engine afterwards with engine check).
func CheckOrchestratorReachable(ctx context.Context, port int, key string) error {
	report, err := FetchHealth(ctx, port, key)
	if err != nil {
		return err
	}
	// Legacy orchestrators that return only bare ok (no components) still fail
	// when ok is false.
	if len(report.Components) == 0 {
		if !report.OK {
			return fmt.Errorf("the orchestrator on port %d reports it is not healthy", port)
		}
		return nil
	}
	for _, comp := range report.Components {
		if comp.ID == "database" && comp.State == "error" {
			return fmt.Errorf("the orchestrator database on port %d is in error (%s)", port, comp.ReasonCode)
		}
	}
	return nil
}

func healthReportFromProto(resp *turingv1.HealthCheckResponse) HealthReport {
	report := HealthReport{
		OK:        resp.GetOk(),
		Readiness: readinessLabel(resp.GetReadiness()),
	}
	for _, comp := range resp.GetComponents() {
		metrics := make([]ComponentMetric, 0, len(comp.GetMetrics()))
		for _, m := range comp.GetMetrics() {
			metrics = append(metrics, ComponentMetric{Key: m.GetKey(), Value: m.GetValue()})
		}
		report.Components = append(report.Components, ComponentHealth{
			ID:                  comp.GetId(),
			Required:            comp.GetRequired(),
			State:               componentStateLabel(comp.GetState()),
			Remediation:         remediationLabel(comp.GetRemediation()),
			ReasonCode:          comp.GetReasonCode(),
			Summary:             comp.GetSummary(),
			ConsecutiveFailures: comp.GetConsecutiveFailures(),
			Metrics:             metrics,
		})
	}
	if qp := resp.GetQueuePressure(); qp != nil {
		var oldest *int64
		if qp.OldestQueuedAgeMs != nil {
			v := qp.GetOldestQueuedAgeMs()
			oldest = &v
		}
		report.Queue = &QueuePressure{
			QueuedTotal:          qp.GetQueuedTotal(),
			QueuedAttended:       qp.GetQueuedAttended(),
			QueuedUnattended:     qp.GetQueuedUnattended(),
			InFlightRuns:         qp.GetInFlightRuns(),
			WaitingApprovalRuns:  qp.GetWaitingApprovalRuns(),
			UnroutableQueued:     qp.GetUnroutableQueued(),
			OldestQueuedAgeMs:    oldest,
			MaxConcurrentRuns:    qp.GetMaxConcurrentRuns(),
			AttendedReserveSlots: qp.GetAttendedReserveSlots(),
			ConnectedWorkers:     qp.GetConnectedWorkers(),
		}
	}
	return report
}

func readinessLabel(r turingv1.ReadinessStatus) string {
	switch r {
	case turingv1.ReadinessStatus_READINESS_STATUS_READY:
		return "ready"
	case turingv1.ReadinessStatus_READINESS_STATUS_STARTING:
		return "starting"
	case turingv1.ReadinessStatus_READINESS_STATUS_DEGRADED:
		return "degraded"
	case turingv1.ReadinessStatus_READINESS_STATUS_UNHEALTHY:
		return "unhealthy"
	default:
		return ""
	}
}

func componentStateLabel(s turingv1.ComponentHealthState) string {
	switch s {
	case turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_STARTING:
		return "starting"
	case turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_READY:
		return "ready"
	case turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_PAUSED:
		return "paused"
	case turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_DEGRADED:
		return "degraded"
	case turingv1.ComponentHealthState_COMPONENT_HEALTH_STATE_ERROR:
		return "error"
	default:
		return "unknown"
	}
}

func remediationLabel(r turingv1.HealthRemediation) string {
	switch r {
	case turingv1.HealthRemediation_HEALTH_REMEDIATION_NONE:
		return "none"
	case turingv1.HealthRemediation_HEALTH_REMEDIATION_RESTART_MAY_FIX:
		return "restart_may_fix"
	case turingv1.HealthRemediation_HEALTH_REMEDIATION_NEEDS_PERSON:
		return "needs_person"
	default:
		return ""
	}
}
