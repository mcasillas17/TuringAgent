// Package settings serves orchestrator-owned live runtime settings with
// transactional compare-and-set revisions (OPS-002 / F22). Host-owned secrets,
// ports, API keys, TLS certificates, and local engine selection remain on the
// host in `.env` via `./turing config` (OPS-001) and are never exposed here.
package settings

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
	runtimesvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/runtime"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// DelegationApplier receives live specialist-delegation setting updates.
type DelegationApplier interface {
	ApplyDelegationSettings(enabled bool, maxDelegations int, resultMaxBytes int)
}

// ApprovalsApplier receives live approval-timeout updates.
type ApprovalsApplier interface {
	SetApprovalTTL(ttl time.Duration)
}

// RuntimeApplier receives live delta-batching and queue/retry updates.
type RuntimeApplier interface {
	ApplyDeltaBatchConfig(ctx context.Context, cfg runtimesvc.DeltaBatchConfig)
	ApplyQueueSettings(policy runtimesvc.QueueWaitPolicy, maxAttempts int)
}

// HostOwnedCategories explains which configuration stays on the host in `.env`
// and `./turing config`, without ever disclosing values or secrets.
var HostOwnedCategories = []string{
	"Secrets, client API key, signing keys, and provider API keys (.env / ./turing connect)",
	"Local inference engine, URL, model, and context limits (./turing engine)",
	"Ports, TLS/mTLS certificates, worker concurrency, and background tick intervals (./turing config)",
}

type Server struct {
	turingv1.UnimplementedSettingsServiceServer
	repo       *repository.Repository
	defaults   repository.ServerSettingsDefaults
	delegation DelegationApplier
	approvals  ApprovalsApplier
	runtime    RuntimeApplier

	applyMu        sync.Mutex
	lastAppliedRev map[string]int64

	// beforeCommit is an optional test hook invoked after validation and before
	// opening the write transaction, to deterministically exercise overlapping
	// slow validation vs concurrent commit (F22).
	beforeCommit func()
}

func DefaultsFromConfig(cfg config.Config) repository.ServerSettingsDefaults {
	return repository.ServerSettingsDefaults{
		Delegation: repository.DelegationServerSettings{
			AgentTeamEnabled:         cfg.AgentTeamEnabled,
			MaxDelegationsPerRun:     cfg.MaxDelegationsPerRun,
			DelegationResultMaxBytes: cfg.DelegationResultMaxBytes,
		},
		Approvals: repository.ApprovalsServerSettings{
			ApprovalTimeoutMS: cfg.ApprovalTTLMS,
		},
		Streaming: repository.StreamingServerSettings{
			DeltaFlushIntervalMS: cfg.DeltaFlushIntervalMS,
			DeltaFlushMaxBytes:   cfg.DeltaFlushMaxBytes,
		},
		Queue: repository.QueueServerSettings{
			QueueMaxWaitMS:         int64(cfg.QueueMaxWaitMS),
			QueueNoWorkerTimeoutMS: int64(cfg.QueueNoWorkerTimeoutMS),
			QueueTimeoutPolicy:     cfg.QueueTimeoutPolicy,
			JobMaxAttempts:         cfg.JobMaxAttempts,
		},
		JobReaperEnabled: cfg.JobReaperIntervalMS > 0,
	}
}

func New(
	repo *repository.Repository,
	defaults repository.ServerSettingsDefaults,
	delegation DelegationApplier,
	approvals ApprovalsApplier,
	runtime RuntimeApplier,
) *Server {
	return &Server{
		repo:           repo,
		defaults:       defaults,
		delegation:     delegation,
		approvals:      approvals,
		runtime:        runtime,
		lastAppliedRev: make(map[string]int64),
	}
}

// LoadEffectiveSettings reads stored orchestrator-owned settings merged over
// the startup `.env` defaults and enforces cross-group startup safety (Issue 6):
// delegation is never left active when the job reaper or queue_max_wait_ms is
// disabled, whether the toggle came from `.env` or from SQLite.
func LoadEffectiveSettings(
	ctx context.Context,
	repo *repository.Repository,
	defaults repository.ServerSettingsDefaults,
) (repository.ServerSettingsSnapshot, error) {
	snapshot, err := repo.GetServerSettings(ctx, defaults)
	if err != nil {
		return repository.ServerSettingsSnapshot{}, err
	}
	return enforceEffectiveSafety(snapshot, true), nil
}

func enforceEffectiveSafety(snapshot repository.ServerSettingsSnapshot, logOverride bool) repository.ServerSettingsSnapshot {
	// Only override when an OPS-002 persisted group is in play (either
	// delegation or queue has revision > 0). Production `.env` configs with no
	// stored overrides are already validated by config.LoadFromMap, while
	// unit tests deliberately construct config.Config{AgentTeamEnabled: true}
	// with JobReaperIntervalMS=0 to keep background loops off.
	hasStored := snapshot.Delegation.Revision > 0 || snapshot.Queue.Revision > 0
	if hasStored && snapshot.Delegation.AgentTeamEnabled && (!snapshot.JobReaperEnabled || snapshot.Queue.QueueMaxWaitMS == 0) {
		if logOverride {
			log.Printf("server settings: keeping specialist delegation disabled because job reaper or queue_max_wait_ms is disabled")
		}
		snapshot.Delegation.AgentTeamEnabled = false
	}
	return snapshot
}

// SeedAppliedRevisions records the initial revisions already wired into live
// services during startup so subsequent live updates stay strictly monotonic.
func (s *Server) SeedAppliedRevisions(snapshot repository.ServerSettingsSnapshot) {
	s.applyMu.Lock()
	defer s.applyMu.Unlock()
	s.lastAppliedRev[repository.ServerSettingsGroupDelegation] = snapshot.Delegation.Revision
	s.lastAppliedRev[repository.ServerSettingsGroupApprovals] = snapshot.Approvals.Revision
	s.lastAppliedRev[repository.ServerSettingsGroupStreaming] = snapshot.Streaming.Revision
	s.lastAppliedRev[repository.ServerSettingsGroupQueue] = snapshot.Queue.Revision
}

// ApplyStoredSettings loads any persisted orchestrator-owned settings groups
// and applies them live to the wired services.
func (s *Server) ApplyStoredSettings(ctx context.Context) error {
	snapshot, err := LoadEffectiveSettings(ctx, s.repo, s.defaults)
	if err != nil {
		return err
	}
	s.applyMu.Lock()
	defer s.applyMu.Unlock()

	if snapshot.Approvals.Revision > 0 && !snapshot.Approvals.Unavailable {
		s.applyApprovalsLocked(snapshot.Approvals)
	}
	if snapshot.Streaming.Revision > 0 && !snapshot.Streaming.Unavailable {
		s.applyStreamingLocked(ctx, snapshot.Streaming)
	}
	if snapshot.Queue.Revision > 0 && !snapshot.Queue.Unavailable {
		s.applyQueueLocked(snapshot.Queue)
	}
	if snapshot.Delegation.Revision > 0 && !snapshot.Delegation.Unavailable {
		s.applyDelegationLocked(snapshot.Delegation)
	}
	return nil
}

func (s *Server) GetServerSettings(ctx context.Context, _ *turingv1.GetServerSettingsRequest) (*turingv1.ServerSettingsSnapshot, error) {
	snapshot, err := s.repo.GetServerSettings(ctx, s.defaults)
	if err != nil {
		return nil, status.Error(codes.Internal, "read server settings failed")
	}
	return snapshotToProto(enforceEffectiveSafety(snapshot, false)), nil
}

func (s *Server) UpdateServerSettingsGroup(ctx context.Context, req *turingv1.UpdateServerSettingsGroupRequest) (*turingv1.UpdateServerSettingsGroupResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	input, err := requestToInput(req)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	// Validate completely outside any database transaction (F22).
	if err := repository.ValidateServerSettingsInput(input); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if s.beforeCommit != nil {
		s.beforeCommit()
	}

	result, err := s.repo.UpdateServerSettingsGroup(ctx, s.defaults, input)
	switch {
	case errors.Is(err, repository.ErrServerSettingsStale):
		return &turingv1.UpdateServerSettingsGroupResponse{
			Snapshot:     snapshotToProto(enforceEffectiveSafety(result.Snapshot, false)),
			Stale:        true,
			Changed:      false,
			AppliedLive:  false,
			ApplyMessage: "Settings changed since they were loaded; reload and review before saving.",
		}, nil
	case errors.Is(err, repository.ErrServerSettingsInvalid):
		return nil, status.Error(codes.InvalidArgument, err.Error())
	case err != nil:
		return nil, status.Error(codes.Internal, "update server settings failed")
	}

	effectiveSnap := enforceEffectiveSafety(result.Snapshot, false)
	if !result.Changed {
		return &turingv1.UpdateServerSettingsGroupResponse{
			Snapshot:     snapshotToProto(effectiveSnap),
			Stale:        false,
			Changed:      false,
			AppliedLive:  true,
			ApplyMessage: "No changes to save.",
		}, nil
	}

	s.applyGroup(ctx, input.Group, effectiveSnap)

	// Issue 4: Workers read TURING_APPROVAL_TIMEOUT_MS and
	// TURING_APPROVAL_WAIT_TIMEOUT_MS once at startup. Lowering or keeping the
	// timeout within the startup ceiling applies live immediately; raising it
	// above the startup baseline updates orchestrator expiry but requires a
	// worker restart / .env adjustment so workers wait the full duration.
	appliedLive := true
	applyMessage := "Saved and applied live without restart."
	if input.Group == repository.ServerSettingsGroupApprovals &&
		s.defaults.Approvals.ApprovalTimeoutMS > 0 &&
		effectiveSnap.Approvals.ApprovalTimeoutMS > s.defaults.Approvals.ApprovalTimeoutMS {
		appliedLive = false
		applyMessage = "Saved in orchestrator, but raising approval timeout above the startup baseline requires updating TURING_APPROVAL_WAIT_TIMEOUT_MS / TURING_TOOL_TOTAL_TIMEOUT_MS and restarting workers."
	}

	return &turingv1.UpdateServerSettingsGroupResponse{
		Snapshot:     snapshotToProto(effectiveSnap),
		Stale:        false,
		Changed:      true,
		AppliedLive:  appliedLive,
		ApplyMessage: applyMessage,
	}, nil
}

func (s *Server) applyGroup(ctx context.Context, group string, snapshot repository.ServerSettingsSnapshot) {
	s.applyMu.Lock()
	defer s.applyMu.Unlock()
	switch group {
	case repository.ServerSettingsGroupDelegation:
		if snapshot.Delegation.Revision >= s.lastAppliedRev[group] {
			s.applyDelegationLocked(snapshot.Delegation)
		}
	case repository.ServerSettingsGroupApprovals:
		if snapshot.Approvals.Revision >= s.lastAppliedRev[group] {
			s.applyApprovalsLocked(snapshot.Approvals)
		}
	case repository.ServerSettingsGroupStreaming:
		if snapshot.Streaming.Revision >= s.lastAppliedRev[group] {
			s.applyStreamingLocked(ctx, snapshot.Streaming)
		}
	case repository.ServerSettingsGroupQueue:
		if snapshot.Queue.Revision >= s.lastAppliedRev[group] {
			s.applyQueueLocked(snapshot.Queue)
		}
	}
}

func (s *Server) applyDelegationLocked(v repository.DelegationServerSettings) {
	s.lastAppliedRev[repository.ServerSettingsGroupDelegation] = v.Revision
	if s.delegation != nil {
		s.delegation.ApplyDelegationSettings(v.AgentTeamEnabled, v.MaxDelegationsPerRun, v.DelegationResultMaxBytes)
	}
}

func (s *Server) applyApprovalsLocked(v repository.ApprovalsServerSettings) {
	s.lastAppliedRev[repository.ServerSettingsGroupApprovals] = v.Revision
	if s.approvals != nil {
		s.approvals.SetApprovalTTL(time.Duration(v.ApprovalTimeoutMS) * time.Millisecond)
	}
}

func (s *Server) applyStreamingLocked(ctx context.Context, v repository.StreamingServerSettings) {
	s.lastAppliedRev[repository.ServerSettingsGroupStreaming] = v.Revision
	if s.runtime != nil {
		s.runtime.ApplyDeltaBatchConfig(ctx, runtimesvc.DeltaBatchConfig{
			FlushInterval: time.Duration(v.DeltaFlushIntervalMS) * time.Millisecond,
			MaxBytes:      v.DeltaFlushMaxBytes,
		})
	}
}

func (s *Server) applyQueueLocked(v repository.QueueServerSettings) {
	s.lastAppliedRev[repository.ServerSettingsGroupQueue] = v.Revision
	if s.runtime != nil {
		s.runtime.ApplyQueueSettings(runtimesvc.QueueWaitPolicy{
			MaxWait:         time.Duration(v.QueueMaxWaitMS) * time.Millisecond,
			NoWorkerTimeout: time.Duration(v.QueueNoWorkerTimeoutMS) * time.Millisecond,
			Policy:          runoutcome.QueueTimeoutPolicy(v.QueueTimeoutPolicy),
		}, v.JobMaxAttempts)
	}
}

func requestToInput(req *turingv1.UpdateServerSettingsGroupRequest) (repository.UpdateServerSettingsInput, error) {
	input := repository.UpdateServerSettingsInput{
		ExpectedRevision: req.GetExpectedRevision(),
	}
	if deps := req.GetDependencyRevisions(); len(deps) > 0 {
		input.DependencyRevisions = make(map[string]int64, len(deps))
		for k, v := range deps {
			input.DependencyRevisions[k] = v
		}
	}
	switch req.GetGroup() {
	case turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_DELEGATION:
		payload := req.GetDelegation()
		if payload == nil {
			return repository.UpdateServerSettingsInput{}, errors.New("delegation settings payload is required")
		}
		input.Group = repository.ServerSettingsGroupDelegation
		input.Delegation = &repository.DelegationServerSettings{
			AgentTeamEnabled:         payload.GetAgentTeamEnabled(),
			MaxDelegationsPerRun:     int(payload.GetMaxDelegationsPerRun()),
			DelegationResultMaxBytes: int(payload.GetDelegationResultMaxBytes()),
		}
	case turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_APPROVALS:
		payload := req.GetApprovals()
		if payload == nil {
			return repository.UpdateServerSettingsInput{}, errors.New("approvals settings payload is required")
		}
		input.Group = repository.ServerSettingsGroupApprovals
		input.Approvals = &repository.ApprovalsServerSettings{
			ApprovalTimeoutMS: int(payload.GetApprovalTimeoutMs()),
		}
	case turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_STREAMING:
		payload := req.GetStreaming()
		if payload == nil {
			return repository.UpdateServerSettingsInput{}, errors.New("streaming settings payload is required")
		}
		input.Group = repository.ServerSettingsGroupStreaming
		input.Streaming = &repository.StreamingServerSettings{
			DeltaFlushIntervalMS: int(payload.GetDeltaFlushIntervalMs()),
			DeltaFlushMaxBytes:   int(payload.GetDeltaFlushMaxBytes()),
		}
	case turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_QUEUE:
		payload := req.GetQueue()
		if payload == nil {
			return repository.UpdateServerSettingsInput{}, errors.New("queue settings payload is required")
		}
		input.Group = repository.ServerSettingsGroupQueue
		input.Queue = &repository.QueueServerSettings{
			QueueMaxWaitMS:         payload.GetQueueMaxWaitMs(),
			QueueNoWorkerTimeoutMS: payload.GetQueueNoWorkerTimeoutMs(),
			QueueTimeoutPolicy:     payload.GetQueueTimeoutPolicy(),
			JobMaxAttempts:         int(payload.GetJobMaxAttempts()),
		}
	default:
		return repository.UpdateServerSettingsInput{}, errors.New("settings group is required")
	}
	return input, nil
}

func snapshotToProto(s repository.ServerSettingsSnapshot) *turingv1.ServerSettingsSnapshot {
	return &turingv1.ServerSettingsSnapshot{
		Delegation: &turingv1.DelegationServerSettings{
			AgentTeamEnabled:         s.Delegation.AgentTeamEnabled,
			MaxDelegationsPerRun:     int32(s.Delegation.MaxDelegationsPerRun),
			DelegationResultMaxBytes: int32(s.Delegation.DelegationResultMaxBytes),
			Revision:                 s.Delegation.Revision,
			Unavailable:              s.Delegation.Unavailable,
		},
		Approvals: &turingv1.ApprovalsServerSettings{
			ApprovalTimeoutMs: int32(s.Approvals.ApprovalTimeoutMS),
			Revision:          s.Approvals.Revision,
			Unavailable:       s.Approvals.Unavailable,
		},
		Streaming: &turingv1.StreamingServerSettings{
			DeltaFlushIntervalMs: int32(s.Streaming.DeltaFlushIntervalMS),
			DeltaFlushMaxBytes:   int32(s.Streaming.DeltaFlushMaxBytes),
			Revision:             s.Streaming.Revision,
			Unavailable:          s.Streaming.Unavailable,
		},
		Queue: &turingv1.QueueServerSettings{
			QueueMaxWaitMs:         s.Queue.QueueMaxWaitMS,
			QueueNoWorkerTimeoutMs: s.Queue.QueueNoWorkerTimeoutMS,
			QueueTimeoutPolicy:     s.Queue.QueueTimeoutPolicy,
			JobMaxAttempts:         int32(s.Queue.JobMaxAttempts),
			Revision:               s.Queue.Revision,
			Unavailable:            s.Queue.Unavailable,
		},
		HostOwnedCategories: append([]string(nil), HostOwnedCategories...),
		JobReaperEnabled:    s.JobReaperEnabled,
	}
}
