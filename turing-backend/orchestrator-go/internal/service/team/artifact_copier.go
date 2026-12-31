package team

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
)

// ArtifactCopyFile names one file to copy read-only between two session
// namespaces in mcp-files.
type ArtifactCopyFile struct {
	LogicalPath        string `json:"logicalPath"`
	TargetLogicalPath  string `json:"targetLogicalPath,omitempty"`
	SourcePhysicalPath string `json:"sourcePhysicalPath"`
}

// ArtifactCopyRequest asks mcp-files to copy one or more parent/child session
// files read-only into targetSessionID/targetRunID.
type ArtifactCopyRequest struct {
	SourceSessionID string             `json:"sourceSessionId"`
	TargetSessionID string             `json:"targetSessionId"`
	TargetRunID     string             `json:"targetRunId"`
	Files           []ArtifactCopyFile `json:"files"`
}

// ArtifactCopier copies sandbox artifacts between two session namespaces.
type ArtifactCopier interface {
	CopySessionArtifacts(ctx context.Context, req ArtifactCopyRequest) error
}

// ArtifactCleaner optionally removes a session namespace when a concurrent
// session withdrawal raced an in-flight artifact copy. mcpArtifactCopier
// implements it so copies that landed after cleanup are removed immediately.
type ArtifactCleaner interface {
	CleanupSessionArtifacts(ctx context.Context, sessionID string, lifecycleVersion int64) error
}

type mcpArtifactCopier struct {
	endpoint string
	token    string
	client   *http.Client
}

// NewMCPArtifactCopier calls mcp-files' authenticated /internal/artifact-copy
// endpoint using the dedicated internal admin token.
func NewMCPArtifactCopier(endpoint, token string, client *http.Client) ArtifactCopier {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	return &mcpArtifactCopier{
		endpoint: endpoint,
		token:    token,
		client:   client,
	}
}

func (c *mcpArtifactCopier) CopySessionArtifacts(ctx context.Context, req ArtifactCopyRequest) error {
	if c.endpoint == "" || c.token == "" {
		return errors.New("MCP artifact handoff is not configured")
	}
	if len(req.Files) == 0 {
		return nil
	}
	body, err := json.Marshal(req)
	if err != nil {
		return err
	}
	copyURL := strings.TrimSuffix(c.endpoint, "/mcp") + "/internal/artifact-copy"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, copyURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("content-type", "application/json")
	request.Header.Set("authorization", "Bearer "+c.token)
	response, err := c.client.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return errors.New("MCP artifact copy failed")
	}
	var result struct {
		Copied []map[string]any `json:"copied"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 64*1024)).Decode(&result); err != nil {
		return errors.New("MCP artifact copy returned an invalid response")
	}
	if len(result.Copied) != len(req.Files) {
		return errors.New("MCP artifact copy returned an incomplete file count")
	}
	return nil
}

func (c *mcpArtifactCopier) CleanupSessionArtifacts(ctx context.Context, sessionID string, lifecycleVersion int64) error {
	if c.endpoint == "" || c.token == "" {
		return errors.New("MCP artifact cleanup is not configured")
	}
	if lifecycleVersion < 1 {
		lifecycleVersion = 1
	}
	body, err := json.Marshal(map[string]any{
		"sessionId":        sessionID,
		"lifecycleVersion": lifecycleVersion,
	})
	if err != nil {
		return err
	}
	cleanupURL := strings.TrimSuffix(c.endpoint, "/mcp") + "/internal/session-cleanup"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, cleanupURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("content-type", "application/json")
	request.Header.Set("authorization", "Bearer "+c.token)
	response, err := c.client.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return errors.New("MCP post-race artifact cleanup failed")
	}
	return nil
}

func (s *Server) cleanupRacedSessionCopy(ctx context.Context, sessionID string, lifecycleVersion int64) {
	cleaner, ok := s.artifactCopier.(ArtifactCleaner)
	if !ok || sessionID == "" {
		return
	}
	cleanCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := cleaner.CleanupSessionArtifacts(cleanCtx, sessionID, max(lifecycleVersion, 1)); err != nil {
		log.Printf("team: cleanup raced sandbox copy for withdrawn session %s: %v", sessionID, err)
	}
}

// SetArtifactCopier wires the mcp-files internal copier used for parent <->
// child sandbox artifact handoff.
func (s *Server) SetArtifactCopier(copier ArtifactCopier) { s.artifactCopier = copier }

// PrepareContinuationArtifacts promotes any finalized child-authored sandbox
// files into the parent continuation run's workspace (read-only under
// delegations/<delegation_id>/<path>) with full sandbox_artifacts tracking
// before the continuation job is sent to a worker.
func (s *Server) PrepareContinuationArtifacts(ctx context.Context, job repository.Job) error {
	if job.ContinuesRunID == "" || s.artifactCopier == nil {
		return nil
	}
	copies, generation, err := s.repo.ContinuationReturnHandoffs(ctx, job.SessionID, job.RunID, job.ContinuesRunID)
	if err != nil {
		return err
	}
	if len(copies) == 0 {
		return nil
	}
	bySource := make(map[string][]repository.DelegationArtifactCopy)
	for _, item := range copies {
		bySource[item.SourceSessionID] = append(bySource[item.SourceSessionID], item)
	}
	sourceIDs := make([]string, 0, len(bySource))
	for id := range bySource {
		sourceIDs = append(sourceIDs, id)
	}
	sort.Strings(sourceIDs)
	for _, sourceID := range sourceIDs {
		group := bySource[sourceID]
		files := make([]ArtifactCopyFile, 0, len(group))
		for _, item := range group {
			files = append(files, ArtifactCopyFile{
				LogicalPath:        item.LogicalPath,
				TargetLogicalPath:  item.TargetLogicalPath,
				SourcePhysicalPath: item.SourcePhysicalPath,
			})
		}
		if err := s.artifactCopier.CopySessionArtifacts(ctx, ArtifactCopyRequest{
			SourceSessionID: sourceID,
			TargetSessionID: job.SessionID,
			TargetRunID:     job.RunID,
			Files:           files,
		}); err != nil {
			return err
		}
		// Re-check withdrawal after the HTTP copy returns: if DeleteSession
		// cleaned up the parent namespace while the copy was in flight, wipe
		// the recreated files immediately.
		state, stateErr := s.repo.SessionWithdrawalState(ctx, job.SessionID)
		if errors.Is(stateErr, repository.ErrSessionNotFound) {
			s.cleanupRacedSessionCopy(ctx, job.SessionID, max(generation+1, 1))
			return repository.ErrSessionDeleting
		}
		if stateErr != nil {
			return stateErr
		}
		if !state.Active || state.DeletionGeneration != generation {
			s.cleanupRacedSessionCopy(ctx, job.SessionID, max(state.DeletionGeneration, 1))
			return repository.ErrSessionDeleting
		}
		for _, item := range group {
			if _, err := s.repo.FinalizeSandboxArtifact(ctx, repository.FinalizeSandboxArtifactInput{
				ArtifactID:  item.ArtifactID,
				SessionID:   job.SessionID,
				RunID:       job.RunID,
				LogicalPath: item.TargetLogicalPath,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

// FailStalePendingHandoffs sweeps delegated tasks left at handoff_state =
// 'pending' after their parent run stopped actively executing (for example
// across an orchestrator restart), so interrupted copies never strand a child
// until TURING_QUEUE_MAX_WAIT_MS expires.
func (s *Server) FailStalePendingHandoffs(ctx context.Context) error {
	for {
		batch, err := s.repo.FailStalePendingDelegationHandoffs(ctx)
		if err != nil {
			return err
		}
		if s.events != nil {
			for _, event := range batch.Events {
				s.events.Publish(events.FromRepositoryEvent(event))
			}
		}
		if s.audit != nil {
			for _, failed := range batch.Failures {
				auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
				if _, auditErr := s.audit.RecordForExistingRun(auditCtx, failed.ParentRunID, "system", failed.ParentRunID, "team.handoff.failed", failed.DelegationID, map[string]any{
					"serverName":  serverName,
					"toolName":    delegateToolName,
					"displayName": failed.ProfileID,
					"phase":       "parent_to_child",
					"status":      repository.DelegationHandoffStateFailed,
					"requestId":   failed.ChildRunID,
					"reason":      "stale_handoff_recovered",
				}); auditErr != nil {
					log.Printf("team: record stale handoff failure audit for %s: %v", failed.DelegationID, auditErr)
				}
				cancel()
			}
		}
		for _, contRunID := range batch.ContinuationRunIDs {
			s.nudgeDispatch(ctx, contRunID)
		}
		if len(batch.Failed) < repository.MaxStaleHandoffBatch {
			return nil
		}
	}
}
