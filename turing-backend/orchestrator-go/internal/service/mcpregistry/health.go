package mcpregistry

import (
	"context"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/health"
)

// AttachHealth claims health.ComponentMCPFiles and health.ComponentMCPSystem
// for the mcpregistry package. When filesConfigured is false, mcp_files is
// marked paused by the owner's configuration rather than required.
func (s *Server) AttachHealth(tracker *health.Tracker, filesConfigured bool) error {
	if tracker == nil {
		return nil
	}
	filesWriter, err := tracker.Claim(health.ComponentMCPFiles, health.OwnerMCPRegistry, health.ComponentOptions{Required: filesConfigured})
	if err != nil {
		return err
	}
	systemWriter, err := tracker.Claim(health.ComponentMCPSystem, health.OwnerMCPRegistry, health.ComponentOptions{Required: true})
	if err != nil {
		return err
	}
	s.healthMu.Lock()
	s.filesHealth = filesWriter
	s.systemHealth = systemWriter
	s.filesConfigured = filesConfigured
	s.healthMu.Unlock()
	if !filesConfigured {
		filesWriter.SetPaused(true, health.ReasonOwnerDisabled)
	}
	return nil
}

// NotifyBundledDiscovery refreshes mcp_files and mcp_system health after a
// runtime worker connects, updates capabilities, or disconnects.
func (s *Server) NotifyBundledDiscovery(ctx context.Context, connectedWorkers int) {
	s.healthMu.Lock()
	filesWriter := s.filesHealth
	systemWriter := s.systemHealth
	filesConfigured := s.filesConfigured
	if connectedWorkers > 0 {
		s.seenWorker = true
	}
	seenWorker := s.seenWorker
	s.healthMu.Unlock()

	if filesWriter == nil && systemWriter == nil {
		return
	}
	rows, err := s.repo.BundledMCPServerHealth(ctx)
	if err != nil {
		return
	}
	byName := make(map[string]struct {
		enabled      bool
		presentTools int64
		totalTools   int64
		enabledTools int64
	}, len(rows))
	for _, row := range rows {
		byName[row.Name] = struct {
			enabled      bool
			presentTools int64
			totalTools   int64
			enabledTools int64
		}{
			enabled:      row.Enabled,
			presentTools: row.PresentToolCount,
			totalTools:   row.TotalToolCount,
			enabledTools: row.EnabledToolCount,
		}
	}

	update := func(writer *health.Writer, name string, configured bool) {
		if writer == nil {
			return
		}
		if !configured {
			writer.SetPaused(true, health.ReasonOwnerDisabled)
			return
		}
		info, ok := byName[name]
		// Bundled servers cannot be disabled as a whole; owners disable
		// individual tools instead. When every known tool on the server has
		// been disabled by the owner, report paused (never degraded/restart).
		if ok && (!info.enabled || (info.totalTools > 0 && info.enabledTools == 0)) {
			writer.ClearDegraded()
			writer.SetPaused(true, health.ReasonOwnerDisabled)
			return
		}
		writer.SetPaused(false, "")
		if connectedWorkers > 0 && info.presentTools > 0 {
			// Worker lifecycle events only inspect stored discovery rows and
			// never contact the MCP server directly, so they must never clear
			// an active MCP error (F19: cleared only by the server's own success).
			writer.ClearDegraded(health.Metric{Key: health.MetricDiscoveredTools, Value: info.presentTools})
			writer.MarkReadyIfStarting(health.Metric{Key: health.MetricDiscoveredTools, Value: info.presentTools})
			return
		}
		if connectedWorkers > 0 || seenWorker {
			writer.SetDegraded(
				health.ReasonToolsUnavailable,
				health.RemedyRestartMayFix,
				health.Metric{Key: health.MetricDiscoveredTools, Value: info.presentTools},
			)
		}
	}

	update(filesWriter, "files", filesConfigured)
	update(systemWriter, "system", true)
}

// RecordBundledToolOutcome records an executed bundled MCP tool call's success
// or transport/infrastructure failure against its claimed component writer.
func (s *Server) RecordBundledToolOutcome(serverName string, succeeded bool, infraFailure bool) {
	s.healthMu.Lock()
	var writer *health.Writer
	switch serverName {
	case "files":
		if s.filesConfigured {
			writer = s.filesHealth
		}
	case "system":
		writer = s.systemHealth
	}
	s.healthMu.Unlock()
	if writer == nil {
		return
	}
	if succeeded {
		writer.RecordSuccess()
		return
	}
	if infraFailure {
		writer.RecordFailure(health.FailureTransient, health.ReasonToolInfrastructureFailure)
	}
}
