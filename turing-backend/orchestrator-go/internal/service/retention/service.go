// Package retention owns the TUR-017 bounded retention maintenance duty and
// content-free observability counters. Defaults preserve all data (0 days on
// every category); pruning runs only when explicitly enabled via SettingsService.
package retention

import (
	"context"
	"sync"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

// Summary holds cumulative content-free observability metrics for bounded
// retention sweeps executed since process startup.
type Summary struct {
	TotalSweeps              int64
	EventsPruned             int64
	AuditPruned              int64
	ToolResultsCompacted     int64
	RejectedCandidatesPruned int64
	ChannelEnvelopesPruned   int64
	TrashPruned              int64
	LastSweepAt              string
	LastSweepDurationMS      int64
}

// Service executes bounded retention sweeps on maintenance.Loop and surfaces
// live policy updates and content-free metrics to SettingsService.
type Service struct {
	repo *repository.Repository
	now  func() time.Time

	mu      sync.RWMutex
	policy  repository.RetentionServerSettings
	summary Summary
}

func New(repo *repository.Repository, initial repository.RetentionServerSettings) *Service {
	if initial.BatchLimit <= 0 {
		initial.BatchLimit = repository.DefaultRetentionBatchLimit
	}
	return &Service{
		repo:   repo,
		now:    func() time.Time { return time.Now().UTC() },
		policy: initial,
	}
}

func (s *Service) SetClock(now func() time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if now == nil {
		s.now = func() time.Time { return time.Now().UTC() }
		return
	}
	s.now = now
}

// ApplyRetentionSettings updates the live policy immediately without restart
// (called by SettingsService on OPS-002 commit).
func (s *Service) ApplyRetentionSettings(policy repository.RetentionServerSettings) {
	if policy.BatchLimit <= 0 {
		policy.BatchLimit = repository.DefaultRetentionBatchLimit
	}
	s.mu.Lock()
	s.policy = policy
	s.mu.Unlock()
}

// Policy returns the currently active retention settings.
func (s *Service) Policy() repository.RetentionServerSettings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.policy
}

// RetentionSummary returns cumulative content-free observability counters.
func (s *Service) RetentionSummary() Summary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.summary
}

// SweepDuty is registered on maintenance.Loop in app.New. When all retention
// day limits are 0 (default), it performs no database writes and exits at once.
func (s *Service) SweepDuty(ctx context.Context) error {
	s.mu.RLock()
	policy := s.policy
	nowFn := s.now
	s.mu.RUnlock()

	if !policy.AnyEnabled() || s.repo == nil {
		return nil
	}
	report, err := s.repo.SweepBoundedRetention(ctx, nowFn(), policy)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.summary.TotalSweeps++
	s.summary.EventsPruned += report.EventsPruned
	s.summary.AuditPruned += report.AuditPruned
	s.summary.ToolResultsCompacted += report.ToolResultsCompacted
	s.summary.RejectedCandidatesPruned += report.RejectedCandidatesPruned
	s.summary.ChannelEnvelopesPruned += report.ChannelEnvelopesPruned
	s.summary.TrashPruned += report.TrashPruned
	s.summary.LastSweepAt = repository.FormatTimestamp(report.SweptAt)
	s.summary.LastSweepDurationMS = report.Duration.Milliseconds()
	s.mu.Unlock()
	return nil
}
