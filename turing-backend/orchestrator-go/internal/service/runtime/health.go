package runtime

import (
	"context"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/health"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	healthsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/health"
)

// BundledMCPHealthObserver receives bundled MCP discovery and execution
// signals from runtime so service/mcpregistry remains the single owner of
// ComponentMCPFiles and ComponentMCPSystem.
type BundledMCPHealthObserver interface {
	NotifyBundledDiscovery(ctx context.Context, connectedWorkers int)
	RecordBundledToolOutcome(serverName string, succeeded bool, infraFailure bool)
}

// DefaultWorkerStartupGrace bounds how long a freshly started orchestrator
// stays in worker=starting before degrading to no_connected_worker when no
// runtime worker ever connects.
const DefaultWorkerStartupGrace = 30 * time.Second

// AttachHealth claims health.ComponentWorker and health.ComponentLocalEngine
// for the runtime package.
func (s *Server) AttachHealth(tracker *health.Tracker) error {
	if tracker == nil {
		return nil
	}
	workerWriter, err := tracker.Claim(health.ComponentWorker, health.OwnerRuntime, health.ComponentOptions{Required: true})
	if err != nil {
		return err
	}
	engineWriter, err := tracker.Claim(health.ComponentLocalEngine, health.OwnerRuntime, health.ComponentOptions{Required: true})
	if err != nil {
		return err
	}
	s.healthMu.Lock()
	s.workerHealth = workerWriter
	s.localEngineHealth = engineWriter
	if s.healthNow == nil {
		s.healthNow = func() time.Time { return time.Now().UTC() }
	}
	s.healthStartedAt = s.healthNow()
	if s.healthStartupGrace <= 0 {
		s.healthStartupGrace = DefaultWorkerStartupGrace
	}
	s.healthMu.Unlock()
	return nil
}

func (s *Server) currentHealthTime() time.Time {
	s.healthMu.Lock()
	fn := s.healthNow
	s.healthMu.Unlock()
	if fn != nil {
		return fn()
	}
	return time.Now().UTC()
}

// SetBundledMCPHealthObserver registers mcpregistry as the receiver of bundled
// MCP discovery and tool-call outcome signals.
func (s *Server) SetBundledMCPHealthObserver(observer BundledMCPHealthObserver) {
	s.healthMu.Lock()
	s.bundledMCPHealth = observer
	s.healthMu.Unlock()
}

// QueueCapacity returns live connected worker count and concurrency settings
// for HealthService and TelemetryService.
func (s *Server) QueueCapacity() healthsvc.QueueCapacity {
	return healthsvc.QueueCapacity{
		ConnectedWorkers:     int32(s.liveWorkerCount()),
		MaxConcurrentRuns:    int32(s.dispatch.MaxConcurrentRuns),
		AttendedReserveSlots: int32(s.dispatch.AttendedReserveSlots),
	}
}

func (s *Server) liveWorkerCount() int {
	return len(s.liveRoutingCandidates(s.currentHealthTime()))
}

// RefreshHealth recomputes live worker, local_engine, and bundled MCP
// readiness from currently live (non-expired) worker leases. Serialized so a
// late disconnect cannot overwrite a newer connect.
func (s *Server) RefreshHealth(ctx context.Context) {
	s.refreshWorkerHealth(ctx, false)
}

func (s *Server) refreshWorkerHealth(ctx context.Context, onDisconnect bool) {
	s.healthRefreshMu.Lock()
	defer s.healthRefreshMu.Unlock()

	now := s.currentHealthTime()
	candidates := s.liveRoutingCandidates(now)
	connected := len(candidates)
	hasLocalModel := false
	for _, candidate := range candidates {
		for _, model := range candidate.capabilities.models {
			if model.provider == backendegress.LocalProvider {
				hasLocalModel = true
				break
			}
		}
		if hasLocalModel {
			break
		}
	}

	s.healthMu.Lock()
	workerWriter := s.workerHealth
	engineWriter := s.localEngineHealth
	bundled := s.bundledMCPHealth
	if connected > 0 {
		s.seenLiveWorker = true
	}
	seenWorker := s.seenLiveWorker
	graceElapsed := !s.healthStartedAt.IsZero() && s.healthStartupGrace > 0 && !now.Before(s.healthStartedAt.Add(s.healthStartupGrace))
	s.healthMu.Unlock()

	if workerWriter != nil {
		if connected > 0 {
			workerWriter.RecordSuccess(health.Metric{Key: health.MetricConnectedWorkers, Value: int64(connected)})
		} else if onDisconnect || seenWorker || graceElapsed {
			workerWriter.SetDegraded(
				health.ReasonNoConnectedWorker,
				health.RemedyRestartMayFix,
				health.Metric{Key: health.MetricConnectedWorkers, Value: 0},
			)
		}
	}

	if engineWriter != nil && connected > 0 {
		if hasLocalModel {
			// MarkReadyIfStarting + ClearDegraded never clear an active
			// local_engine error (F19: only its own success clears an error).
			engineWriter.ClearDegraded()
			engineWriter.MarkReadyIfStarting()
		} else {
			engineWriter.SetDegraded(health.ReasonLocalModelNotAdvertised, health.RemedyNeedsPerson)
		}
	}

	if bundled != nil {
		bundled.NotifyBundledDiscovery(ctx, connected)
	}
}

func (s *Server) recordWorkerDiscoveryFailed() {
	s.healthMu.Lock()
	workerWriter := s.workerHealth
	s.healthMu.Unlock()
	if workerWriter != nil {
		workerWriter.RecordFailure(health.FailureTransient, health.ReasonWorkerDiscoveryFailed)
	}
}

func (s *Server) recordWorkerLeaseExpired() {
	connected := s.liveWorkerCount()
	s.healthMu.Lock()
	workerWriter := s.workerHealth
	s.healthMu.Unlock()
	if workerWriter != nil && connected == 0 {
		workerWriter.RecordFailure(
			health.FailureTransient,
			health.ReasonWorkerLeaseExpired,
			health.Metric{Key: health.MetricConnectedWorkers, Value: 0},
		)
	}
}

// recordLocalProviderCompleted clears a local_engine error ONLY when the
// completed local run actually invoked the local model (model_turns > 0, or a
// legacy worker without provider_timing that reported token usage). Debug tool
// shortcuts like `/tool system.time` never invoke the model and must never
// clear a local_engine error.
func (s *Server) recordLocalProviderCompleted(run repository.Run, completed *turingv1.RuntimeRunCompleted) {
	if run.ModelProvider != backendegress.LocalProvider || run.ExternalAgentName != "" {
		return
	}
	if !completedInvokedModel(completed) {
		return
	}
	s.healthMu.Lock()
	engineWriter := s.localEngineHealth
	s.healthMu.Unlock()
	if engineWriter != nil {
		engineWriter.RecordSuccess()
	}
}

func completedInvokedModel(completed *turingv1.RuntimeRunCompleted) bool {
	if completed == nil {
		return false
	}
	if timing := completed.GetProviderTiming(); timing != nil {
		return timing.GetModelTurns() > 0
	}
	// Legacy workers predating RunProviderTiming only send TokenUsage on real
	// model runs; debug `/tool` shortcuts emit neither timing nor usage.
	return completed.GetTokenUsage() != nil
}

func (s *Server) recordLocalProviderFailed(run repository.Run, code string) {
	if run.ModelProvider != backendegress.LocalProvider || run.ExternalAgentName != "" {
		return
	}
	s.healthMu.Lock()
	engineWriter := s.localEngineHealth
	s.healthMu.Unlock()
	if engineWriter == nil {
		return
	}
	switch code {
	case "model_auth_failed":
		engineWriter.RecordFailure(
			health.FailureDefinitiveNeedsPerson,
			health.ReasonAuthFailed,
			health.Metric{Key: health.MetricHTTPStatus, Value: 401},
		)
	case "model_provider_unavailable":
		engineWriter.RecordFailure(health.FailureDefinitiveNeedsPerson, health.ReasonProviderUnconfigured)
	case "model_request_failed":
		engineWriter.RecordFailure(health.FailureNeedsPersonAfterThreshold, health.ReasonProviderRequestFailed)
	case "model_timeout":
		engineWriter.RecordFailure(health.FailureTransient, health.ReasonProviderTimeout)
	case "model_unavailable", "model_stream_error", "model_stream_failed", "model_bad_chunk", "model_error":
		engineWriter.RecordFailure(health.FailureTransient, health.ReasonProviderUnavailable)
	}
}

func (s *Server) recordBundledToolOutcome(serverName string, statusValue string, errorCode string) {
	if serverName != "files" && serverName != "system" {
		return
	}
	s.healthMu.Lock()
	bundled := s.bundledMCPHealth
	s.healthMu.Unlock()
	if bundled == nil {
		return
	}
	switch statusValue {
	case "completed":
		bundled.RecordBundledToolOutcome(serverName, true, false)
	case "failed":
		// Only genuine MCP server/transport outages (HTTP 5xx, timeouts,
		// connection refused, dropped streams) count against server health.
		// Ordinary JSON-RPC / tool errors (e.g. missing file or bad arguments)
		// arrive as mcp_call_failed and prove the server is reachable.
		if errorCode == "mcp_transport_failed" {
			bundled.RecordBundledToolOutcome(serverName, false, true)
		}
	}
}

func runProviderTiming(reported *turingv1.RunProviderTiming) *repository.RunProviderTiming {
	if reported == nil {
		return nil
	}
	if reported.ProviderDurationMs == nil && reported.FirstTokenMs == nil && reported.ModelTurns == nil {
		return nil
	}
	timing := &repository.RunProviderTiming{}
	if reported.ProviderDurationMs != nil {
		duration := *reported.ProviderDurationMs
		timing.ProviderDurationMs = &duration
	}
	if reported.FirstTokenMs != nil {
		first := *reported.FirstTokenMs
		timing.FirstTokenMs = &first
	}
	if reported.ModelTurns != nil {
		turns := *reported.ModelTurns
		timing.ModelTurns = &turns
	}
	return timing
}
