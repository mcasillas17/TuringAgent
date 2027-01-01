package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/approvals"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/teamfiles"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

// ApprovalEnforcer consumes the approval an approval-gated delegation depends
// on. The orchestrator creates the child, so the check happens on this side.
type ApprovalEnforcer interface {
	ConsumeApprovalForThirdParty(ctx context.Context, approvalID string, runID string, serverName string, serverID string, toolName string, args map[string]any) error
}

// EventPublisher delivers committed events to live subscribers.
type EventPublisher interface {
	Publish(events.Event)
}

// AuditRecorder persists content-free run-scoped team audit records.
type AuditRecorder interface {
	RecordForExistingRun(ctx context.Context, runID, actorType, actorID, action, target string, payload map[string]any) (bool, error)
}

func (s *Server) SetApprovalEnforcer(enforcer ApprovalEnforcer) { s.approvals = enforcer }
func (s *Server) SetEventPublisher(publisher EventPublisher)    { s.events = publisher }
func (s *Server) SetAuditRecorder(recorder AuditRecorder)       { s.audit = recorder }
func (s *Server) SetMaxDelegationsPerRun(limit int) {
	s.settingsMu.Lock()
	s.maxDelegationsPerRun = limit
	s.settingsMu.Unlock()
}

func (s *Server) SetMaxDelegationDepth(limit int) {
	s.settingsMu.Lock()
	s.maxDelegationDepth = limit
	s.settingsMu.Unlock()
}

func (s *Server) SetMaxDelegationsPerTree(limit int) {
	s.settingsMu.Lock()
	s.maxDelegationsPerTree = limit
	s.settingsMu.Unlock()
}

func (s *Server) SetDelegationResultMaxBytes(limit int) {
	s.settingsMu.Lock()
	s.delegationResultMaxBytes = limit
	s.settingsMu.Unlock()
}

// CallTeamTool delegates one task (team.delegate from Turing, or brokered
// team.ask from an active local specialist) for the run executing it.
//
// The gates run in the order of CallMemoryTool: who is calling, then whether
// this call already delegated, then what the run and the specialist allow,
// then the policy and its approval, then everything again immediately before
// the effect, because an approval wait can outlast any of it. The run names
// itself; the team, the specialist and the child's tools all come from the
// orchestrator's own tables and the roster frozen onto the run's job.
func (s *Server) CallTeamTool(ctx context.Context, req *turingv1.CallTeamToolRequest) (*turingv1.CallTeamToolResponse, error) {
	if req.GetRunId() == "" || req.GetAssignmentAttemptId() == "" || req.GetToolCallId() == "" || req.GetArgs() == nil {
		return nil, status.Error(codes.InvalidArgument, "run_id, assignment_attempt_id, tool_call_id and args are required")
	}
	toolName := req.GetToolName()
	if toolName != delegateToolName && toolName != askToolName {
		return nil, status.Error(codes.NotFound, "team tool not found")
	}
	runID, args := req.GetRunId(), req.GetArgs().AsMap()
	// The hash approvals bind to, so a replay is checked against the same
	// canonical form an approval was granted over.
	argsHash, err := approvals.ArgumentsHash(args)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%s arguments are not valid JSON", toolName)
	}

	current, err := s.repo.DelegationAssignmentCurrent(ctx, runID, req.GetAssignmentAttemptId())
	if err != nil {
		return nil, status.Error(codes.Internal, "read run assignment failed")
	}
	if !current {
		return nil, status.Error(codes.FailedPrecondition, "this run no longer holds its assignment")
	}
	// A retry of a call that already delegated answers with what it created,
	// whatever has changed since, and spends nothing. If a prior attempt died
	// while its sandbox file handoff was still pending, finish the idempotent
	// copy before returning.
	if existing, found, err := s.repo.DelegationForToolCall(ctx, runID, req.GetToolCallId()); err != nil {
		return nil, status.Error(codes.Internal, "read delegation failed")
	} else if found {
		if existing.ArgsHash != argsHash {
			return nil, status.Error(codes.FailedPrecondition, repository.ErrDelegationArgumentsChanged.Error())
		}
		switch existing.HandoffState {
		case repository.DelegationHandoffStatePending:
			copies, err := s.repo.DelegationHandoffCopies(ctx, existing.ID)
			if err != nil {
				return nil, status.Error(codes.Internal, "resolve pending sandbox handoff failed")
			}
			if err := s.completeParentHandoff(ctx, existing, copies, nil); err != nil {
				return nil, err
			}
			s.nudgeDispatch(ctx, existing.ChildRunID)
		case repository.DelegationHandoffStateFailed:
			return nil, status.Error(codes.FailedPrecondition, "sandbox file handoff failed for this delegation")
		}
		return delegationResult(existing)
	}

	admit := s.admitDelegation
	if toolName == askToolName {
		admit = s.admitAsk
	}
	child, err := admit(ctx, runID, args)
	if err != nil {
		return nil, err
	}

	// An unregistered tool reads as no policy, and is refused with a
	// disabled one.
	policy, _, err := s.repo.PseudoServerToolPolicy(ctx, serverName, toolName)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "read %s policy failed", toolName)
	}
	switch policy {
	case "safe":
	case "approval_required":
		if s.approvals == nil {
			return nil, status.Error(codes.FailedPrecondition, "caller-side approval enforcement is not configured")
		}
		// "team" is a pseudo-server with no mcp_servers row, so its tool
		// calls record no server ID and the empty one is the one that
		// matches.
		if err := s.approvals.ConsumeApprovalForThirdParty(ctx, req.GetApprovalId(), runID, serverName, "", toolName, args); err != nil {
			return nil, err
		}
	default:
		return nil, status.Errorf(codes.FailedPrecondition, "%s is disabled or unregistered", toolName)
	}

	// Resolved again now: the profile file and the live workers are not in
	// the database, so the creating transaction cannot read them. What the
	// database holds it reads again itself.
	if child, err = admit(ctx, runID, args); err != nil {
		return nil, err
	}
	child.AssignmentAttemptID = req.GetAssignmentAttemptId()
	child.ToolCallID = req.GetToolCallId()
	child.ToolName = toolName
	child.ArgsHash = argsHash
	child.Policy = policy
	created, err := s.repo.CreateDelegation(ctx, child)
	switch {
	case errors.Is(err, repository.ErrAssignmentFenced):
		return nil, status.Error(codes.FailedPrecondition, "this run no longer holds its assignment")
	case errors.Is(err, repository.ErrDelegationArgumentsChanged), errors.Is(err, repository.ErrDelegationPolicyChanged),
		errors.Is(err, repository.ErrDelegationProfileChanged), errors.Is(err, repository.ErrDelegationCapReached),
		errors.Is(err, repository.ErrDelegationCycleDetected), errors.Is(err, repository.ErrDelegationDepthExceeded),
		errors.Is(err, repository.ErrDelegationBudgetExceeded), errors.Is(err, repository.ErrDelegationFlowTaintBlocked),
		errors.Is(err, repository.ErrDelegationExternalLocalOnly),
		errors.Is(err, repository.ErrTeamNameCollision), errors.Is(err, repository.ErrDelegationHandoffArtifactNotFound):
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	case err != nil:
		return nil, status.Error(codes.Internal, "create delegation failed")
	}
	if !created.Replayed && s.audit != nil {
		auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		actorID := created.Delegation.ParentRunID
		action := delegateToolName
		if toolName == askToolName {
			actorID = created.Delegation.AskedByDelegationID
			action = askToolName
		}
		phase := "delegated"
		if len(created.HandoffCopies) > 0 {
			phase = "handoff_pending"
		}
		auditPayload := map[string]any{
			"serverName":  serverName,
			"toolName":    toolName,
			"displayName": created.Delegation.ProfileID,
			"status":      created.Delegation.State,
			"phase":       phase,
			"requestId":   created.Delegation.ChildRunID,
		}
		if len(child.SelectedTools) > 0 {
			auditPayload["scopes"] = boundedAuditScopes(child.SelectedTools)
		}
		if _, err := s.audit.RecordForExistingRun(auditCtx, runID, "runtime", actorID, action, created.Delegation.ID, auditPayload); err != nil {
			log.Printf("team: record %s audit for %s: %v", action, created.Delegation.ID, err)
		}
		cancel()
	}
	if len(created.HandoffCopies) > 0 {
		if err := s.completeParentHandoff(ctx, created.Delegation, created.HandoffCopies, created.Events); err != nil {
			return nil, err
		}
		created.Events = nil
	} else if created.Replayed && created.Delegation.HandoffState == repository.DelegationHandoffStatePending {
		copies, err := s.repo.DelegationHandoffCopies(ctx, created.Delegation.ID)
		if err != nil {
			return nil, status.Error(codes.Internal, "resolve pending sandbox handoff failed")
		}
		if err := s.completeParentHandoff(ctx, created.Delegation, copies, nil); err != nil {
			return nil, err
		}
	} else if created.Replayed && created.Delegation.HandoffState == repository.DelegationHandoffStateFailed {
		return nil, status.Error(codes.FailedPrecondition, "sandbox file handoff failed for this delegation")
	}
	if s.events != nil {
		for _, event := range created.Events {
			s.events.Publish(events.FromRepositoryEvent(event))
		}
	}
	s.nudgeDispatch(ctx, created.Delegation.ChildRunID)
	return delegationResult(created.Delegation)
}

func boundedAuditScopes(tools []string) []any {
	const maxScopes = 16
	const maxScopeBytes = 64
	out := make([]any, 0, min(len(tools), maxScopes))
	for _, tool := range tools {
		if len(out) >= maxScopes {
			break
		}
		if tool == "" || len(tool) > maxScopeBytes {
			continue
		}
		out = append(out, tool)
	}
	return out
}

func (s *Server) nudgeDispatch(ctx context.Context, childRunID string) {
	if s.routes == nil {
		return
	}
	// The child is durable either way; this only lets a free worker claim it
	// now instead of at the next dispatch. Both are idempotent.
	if err := s.routes.DispatchPending(context.WithoutCancel(ctx)); err != nil {
		log.Printf("team: dispatch delegated run %s: %v", childRunID, err)
	}
	if err := s.routes.RefreshPendingRoutingState(context.WithoutCancel(ctx), "delegation enqueued"); err != nil {
		log.Printf("team: refresh routing state for delegated run %s: %v", childRunID, err)
	}
}

// completeParentHandoff copies the reserved parent sandbox files read-only into
// the child workspace via mcp-files and finalizes the child's manifest rows.
// On failure, it fails the queued child run (keeping the child's manifest
// reservations so session deletion removes any partial copy) and publishes all
// committed events.
func (s *Server) completeParentHandoff(
	ctx context.Context,
	delegation repository.Delegation,
	copies []repository.DelegationArtifactCopy,
	createdEvents []repository.Event,
) error {
	if s.artifactCopier == nil {
		return status.Error(codes.FailedPrecondition, "sandbox file handoff is not configured")
	}
	files := make([]ArtifactCopyFile, 0, len(copies))
	artifactIDs := make([]string, 0, len(copies))
	for _, item := range copies {
		files = append(files, ArtifactCopyFile{
			LogicalPath:        item.LogicalPath,
			TargetLogicalPath:  item.TargetLogicalPath,
			SourcePhysicalPath: item.SourcePhysicalPath,
		})
		artifactIDs = append(artifactIDs, item.ArtifactID)
	}
	failAndPublish := func() {
		failed, failErr := s.repo.FailDelegationHandoff(context.WithoutCancel(ctx), delegation.ID, delegation.ChildRunID)
		if failErr != nil {
			log.Printf("team: fail handoff for delegation %s: %v", delegation.ID, failErr)
		}
		if s.events != nil {
			for _, event := range createdEvents {
				s.events.Publish(events.FromRepositoryEvent(event))
			}
			for _, event := range failed.Events {
				s.events.Publish(events.FromRepositoryEvent(event))
			}
			for _, event := range failed.Delegation {
				s.events.Publish(events.FromRepositoryEvent(event))
			}
		}
		if failed.ContinuationRunID != "" {
			s.nudgeDispatch(ctx, failed.ContinuationRunID)
		}
		if s.audit != nil {
			auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			if _, err := s.audit.RecordForExistingRun(auditCtx, delegation.ParentRunID, "runtime", delegation.ParentRunID, "team.handoff.failed", delegation.ID, map[string]any{
				"serverName":  serverName,
				"toolName":    delegateToolName,
				"displayName": delegation.ProfileID,
				"phase":       "parent_to_child",
				"status":      repository.DelegationHandoffStateFailed,
				"requestId":   delegation.ChildRunID,
				"reason":      "artifact_copy_failed",
			}); err != nil {
				log.Printf("team: record team.handoff.failed audit for %s: %v", delegation.ID, err)
			}
			cancel()
		}
	}
	if err := s.artifactCopier.CopySessionArtifacts(ctx, ArtifactCopyRequest{
		SourceSessionID: delegation.ParentSessionID,
		TargetSessionID: delegation.ChildSessionID,
		TargetRunID:     delegation.ChildRunID,
		Files:           files,
	}); err != nil {
		failAndPublish()
		return status.Error(codes.FailedPrecondition, "failed to copy sandbox files into the specialist's workspace")
	}
	handoffEvents, err := s.repo.CompleteDelegationHandoffWithEvents(
		context.WithoutCancel(ctx),
		delegation.ID,
		delegation.ChildSessionID,
		delegation.ChildRunID,
		artifactIDs,
	)
	if err != nil {
		if errors.Is(err, repository.ErrSessionDeleting) {
			// A concurrent session deletion raced the HTTP copy: immediately
			// remove any files that landed in the child's namespace so nothing
			// survives withdrawal.
			var generation int64 = 1
			if state, stateErr := s.repo.SessionWithdrawalState(context.WithoutCancel(ctx), delegation.ChildSessionID); stateErr == nil && state.DeletionGeneration > 0 {
				generation = state.DeletionGeneration
			}
			s.cleanupRacedSessionCopy(ctx, delegation.ChildSessionID, generation)
			return status.Error(codes.FailedPrecondition, "session is being deleted")
		}
		failAndPublish()
		return status.Error(codes.Internal, "finalize sandbox file handoff failed")
	}
	if s.events != nil {
		for _, event := range createdEvents {
			s.events.Publish(events.FromRepositoryEvent(event))
		}
		for _, event := range handoffEvents {
			s.events.Publish(events.FromRepositoryEvent(event))
		}
	}
	if s.audit != nil {
		auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		if _, err := s.audit.RecordForExistingRun(auditCtx, delegation.ParentRunID, "runtime", delegation.ParentRunID, "team.handoff.completed", delegation.ID, map[string]any{
			"serverName":  serverName,
			"toolName":    delegateToolName,
			"displayName": delegation.ProfileID,
			"phase":       "parent_to_child",
			"status":      repository.DelegationHandoffStateReady,
			"requestId":   delegation.ChildRunID,
		}); err != nil {
			log.Printf("team: record team.handoff.completed audit for %s: %v", delegation.ID, err)
		}
		cancel()
	}
	return nil
}

// admitDelegation runs the read-only gates and resolves the child the call
// would create: the specialist as the run's roster froze it, its model and
// tools as they resolve now, and the framed brief.
func (s *Server) admitDelegation(ctx context.Context, runID string, args map[string]any) (repository.CreateDelegationInput, error) {
	if !s.Enabled() {
		return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition, "the team is turned off")
	}
	parsed, err := delegationArguments(args)
	if err != nil {
		return repository.CreateDelegationInput{}, status.Error(codes.InvalidArgument, err.Error())
	}
	parentInfo, err := s.repo.ParentDelegationContext(ctx, runID)
	if err != nil {
		return repository.CreateDelegationInput{}, status.Error(codes.Internal, "read parent delegation context failed")
	}
	if parentInfo.IsDelegation {
		return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition, "specialists must use team.ask rather than team.delegate")
	}
	child, err := s.resolveChild(ctx, runID, parentInfo, parsed.agent, 1, nil, parsed.files, false)
	if err != nil {
		return repository.CreateDelegationInput{}, err
	}
	brief, err := backendegress.FrameDelegationBriefWithFiles(parsed.task, parsed.briefContext, parsed.files)
	if err != nil {
		return repository.CreateDelegationInput{}, status.Error(codes.Internal, "frame the brief failed")
	}
	child.ToolName = delegateToolName
	child.Brief = brief
	child.Task = parsed.task
	child.IncludeUserMessage = parsed.includeUserMessage
	child.HandoffFiles = parsed.files
	return child, nil
}

// admitAsk enforces AGT-004 invariants for a brokered team.ask call from one
// active local specialist to another active specialist: no self-calls or
// ancestor cycles, bounded depth and tree budget, fail-closed private-to-egress
// flow taint enforcement, and strict zero privilege widening.
func (s *Server) admitAsk(ctx context.Context, runID string, args map[string]any) (repository.CreateDelegationInput, error) {
	if !s.Enabled() {
		return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition, "the team is turned off")
	}
	parsed, err := askArguments(args)
	if err != nil {
		return repository.CreateDelegationInput{}, status.Error(codes.InvalidArgument, err.Error())
	}
	parentInfo, err := s.repo.ParentDelegationContext(ctx, runID)
	if err != nil {
		return repository.CreateDelegationInput{}, status.Error(codes.Internal, "read specialist delegation context failed")
	}
	if !parentInfo.IsDelegation {
		return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition, "team.ask is available only to active specialists")
	}
	if parentInfo.IsRemote {
		return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition, "remote specialists cannot broker peer requests")
	}
	selection, err := s.repo.RunToolSelection(ctx, runID)
	if err != nil {
		return repository.CreateDelegationInput{}, status.Error(codes.Internal, "read run tool selection failed")
	}
	if !selection.Allows(repository.TeamAskTool) {
		return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition, "team.ask is not selected for this specialist run")
	}
	// Cycle checks run before roster lookup so self-calls and ancestor cycles
	// always produce a clear cycle refusal.
	if parsed.agent == parentInfo.ProfileID {
		return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition, "a specialist cannot ask itself: "+repository.ErrDelegationCycleDetected.Error())
	}
	if slices.Contains(parentInfo.AncestorProfileIDs, parsed.agent) {
		return repository.CreateDelegationInput{}, status.Errorf(codes.FailedPrecondition, "cannot ask %s: %s", parsed.agent, repository.ErrDelegationCycleDetected.Error())
	}
	nextDepth := parentInfo.Depth + 1
	if nextDepth > s.effectiveMaxDelegationDepth() {
		return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition, repository.ErrDelegationDepthExceeded.Error())
	}
	child, err := s.resolveChild(ctx, runID, parentInfo, parsed.agent, nextDepth, parentInfo.AncestorProfileIDs, nil, true)
	if err != nil {
		return repository.CreateDelegationInput{}, err
	}
	requesterName := strings.TrimSpace(parentInfo.Emoji + " " + parentInfo.DisplayName)
	brief, err := backendegress.FrameBrokeredRequestBrief(requesterName, parsed.task, parsed.briefContext)
	if err != nil {
		return repository.CreateDelegationInput{}, status.Error(codes.Internal, "frame the brokered request brief failed")
	}
	child.ToolName = askToolName
	child.Brief = brief
	child.Task = parsed.task
	return child, nil
}

// resolveChild validates the per-run cap, tree budget, frozen roster entry,
// live profile revision, flow-taint and ExternalAgent local-only bounds,
// child peer roster, and child route shared by team.delegate and team.ask.
func (s *Server) resolveChild(
	ctx context.Context,
	runID string,
	parentInfo repository.ParentDelegationInfo,
	agent string,
	nextDepth int,
	ancestors []string,
	handoffFiles []string,
	enforceFlowTaint bool,
) (repository.CreateDelegationInput, error) {
	delegated, err := s.repo.DelegationCount(ctx, runID)
	if err != nil {
		return repository.CreateDelegationInput{}, status.Error(codes.Internal, "read delegations failed")
	}
	maxDelegations := s.MaxDelegationsPerRun()
	if delegated >= maxDelegations {
		return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition, repository.ErrDelegationCapReached.Error())
	}
	maxPerTree := s.effectiveMaxDelegationsPerTree()
	treeCount, err := s.repo.TreeDelegationCount(ctx, parentInfo.RootRunID)
	if err != nil {
		return repository.CreateDelegationInput{}, status.Error(codes.Internal, "read delegation tree count failed")
	}
	if treeCount >= maxPerTree {
		return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition, repository.ErrDelegationBudgetExceeded.Error())
	}

	roster, err := s.repo.RunTeamRoster(ctx, runID)
	if err != nil {
		return repository.CreateDelegationInput{}, status.Error(codes.Internal, "read run roster failed")
	}
	index := slices.IndexFunc(roster, func(entry repository.TeamRosterEntry) bool { return entry.ProfileID == agent })
	if index < 0 {
		return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition, "that specialist is not on this run's team")
	}
	entry := roster[index]
	profile, resolved, found, err := s.resolveProfile(ctx, agent)
	if err != nil {
		return repository.CreateDelegationInput{}, status.Error(codes.Internal, "resolve team profiles failed")
	}
	if !found {
		return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition, fmt.Sprintf("%s is no longer on the team", entry.Name))
	}
	// A `team` name collision, the profile's enablement, its grant and its
	// requires all land in its state.
	if resolved.GetState() != turingv1.AgentProfileState_AGENT_PROFILE_STATE_ACTIVE {
		reason := "it is not active"
		if reasons := resolved.GetUnavailableReasons(); len(reasons) > 0 {
			reason = strings.Join(reasons, "; ")
		}
		return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition, fmt.Sprintf("%s is not available: %s", entry.Name, reason))
	}
	if resolved.GetRevision() != entry.Revision {
		return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition, fmt.Sprintf("%s changed since this run was offered it", entry.Name))
	}

	consentTools := resolved.GetConsentTools()
	targetHasEgress := profile.ExternalAgent != "" || len(consentTools) > 0 || entry.HasEgress
	if parentInfo.RootExternalAgent && targetHasEgress {
		return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition, repository.ErrDelegationExternalLocalOnly.Error())
	}
	if enforceFlowTaint {
		// Fail-closed flow/taint gate: a specialist holding local_only memory
		// or sensitive local context (direct or inherited from an ancestor)
		// may never broker a request to an egress-capable specialist.
		taints, err := s.repo.EffectiveRunFlowTaints(ctx, runID)
		if err != nil {
			return repository.CreateDelegationInput{}, status.Error(codes.Internal, "read specialist flow taint failed")
		}
		if len(taints) > 0 && targetHasEgress {
			return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition, repository.ErrDelegationFlowTaintBlocked.Error())
		}
	}

	tools := slices.Clone(resolved.GetResolvedTools())
	if len(handoffFiles) > 0 {
		if err := s.validateFileHandoff(ctx, runID, entry.Name, tools, handoffFiles); err != nil {
			return repository.CreateDelegationInput{}, err
		}
	}
	maxDepth := s.effectiveMaxDelegationDepth()
	var childRoster []repository.TeamRosterEntry
	var childContinuation repository.TeamContinuation
	if profile.ExternalAgent == "" && slices.Contains(tools, repository.TeamAskTool) {
		if nextDepth < maxDepth {
			excluded := append(slices.Clone(ancestors), profile.ID)
			peers, err := s.peerRosterExcluding(ctx, excluded, parentInfo.RootExternalAgent)
			if err != nil {
				return repository.CreateDelegationInput{}, status.Error(codes.Internal, "resolve peer roster failed")
			}
			if len(peers) > 0 {
				childRoster = peers
				childContinuation = repository.TeamContinuation{ResultMaxBytes: s.DelegationResultMaxBytes()}
			} else {
				tools = slices.DeleteFunc(tools, func(t string) bool { return t == repository.TeamAskTool })
			}
		} else {
			tools = slices.DeleteFunc(tools, func(t string) bool { return t == repository.TeamAskTool })
		}
	}

	// The profile is active, so each requires pattern is met; one met only by
	// a tool behind consent is one declining leaves the task without.
	required := false
	for _, pattern := range profile.Requires {
		if !slices.ContainsFunc(tools, func(tool string) bool { return teamfiles.MatchRequirement(pattern, toolPart(tool)) }) {
			required = true
		}
	}
	modelProvider := childProvider
	modelName := resolved.GetResolvedModel()
	var externalTarget *repository.ExternalAgentTarget
	var frozenCaps *repository.ProviderCapabilityRecord
	if profile.ExternalAgent != "" {
		extAgent, err := s.repo.ResolveExternalAgent(ctx, profile.ExternalAgent)
		if err != nil {
			if errors.Is(err, repository.ErrExternalAgentNotFound) {
				return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition,
					fmt.Sprintf("%s targets external agent %q which is no longer configured", entry.Name, profile.ExternalAgent))
			}
			return repository.CreateDelegationInput{}, status.Error(codes.Internal, "resolve external agent failed")
		}
		if extAgent.AgentID != resolved.GetResolvedExternalAgentId() || extAgent.Model != resolved.GetResolvedModel() {
			return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition,
				fmt.Sprintf("%s's external agent changed while resolving the task", entry.Name))
		}
		if _, parseErr := backendegress.ParseKeyedEndpoint(extAgent.BaseURL); parseErr != nil {
			return repository.CreateDelegationInput{}, status.Error(codes.FailedPrecondition,
				fmt.Sprintf("%s's external agent endpoint is insecure", entry.Name))
		}
		modelProvider = childRemoteProvider
		modelName = extAgent.Model
		externalTarget = &repository.ExternalAgentTarget{
			AgentID:             extAgent.AgentID,
			DisplayName:         extAgent.DisplayName,
			BaseURL:             extAgent.BaseURL,
			CredentialRef:       extAgent.CredentialRef,
			Provider:            extAgent.Provider,
			WireProtocol:        extAgent.WireProtocol,
			ContextWindowTokens: extAgent.ContextWindowTokens,
			MaxOutputTokens:     extAgent.MaxOutputTokens,
		}
		effCaps := repository.EffectiveExternalAgentCapabilities(extAgent)
		frozenCaps = effCaps.Clone()
		// Declining consent for a remote-model specialist always cancels the task.
		required = true
		allTools := append(slices.Clone(tools), consentTools...)
		slices.Sort(allTools)
		allTools = slices.Compact(allTools)
		route := remoteChildRoute(extAgent)
		route.RequestedTools = allTools
		route.SelectedTools = allTools
		route.ExternalAgentCapabilities = frozenCaps
		if err := s.routes.ValidateRouting(ctx, route); err != nil {
			return repository.CreateDelegationInput{}, err
		}
	} else {
		// A child no worker could claim is never queued just to wait out the
		// queue bound: its whole route has to be served now.
		childRoute := repository.RoutingRequirements{
			AgentID: childAgentID, ModelProvider: childProvider, Model: modelName,
			RequestedTools: tools, SelectedTools: tools, MinimumTeamProtocolVersion: 1,
		}
		if err := s.routes.ValidateRouting(ctx, childRoute); err != nil {
			return repository.CreateDelegationInput{}, err
		}
		if capResolver, ok := s.routes.(interface {
			ResolveRouteCapabilities(repository.RoutingRequirements) *repository.ProviderCapabilityRecord
		}); ok {
			frozenCaps = capResolver.ResolveRouteCapabilities(childRoute)
		}
	}
	return repository.CreateDelegationInput{
		ParentRunID: runID,
		MaxPerRun:   maxDelegations,
		MaxDepth:    maxDepth,
		MaxPerTree:  maxPerTree,
		Profile: repository.AgentProfileSnapshot{
			ProfileID: profile.ID, Revision: entry.Revision, DisplayName: profile.Name, Emoji: profile.Emoji,
			Instructions: profile.Instructions, MaxToolCalls: profile.MaxToolCalls,
			MaxToolIterations: profile.MaxToolIterations,
		},
		SkillPatterns:         profile.Skills,
		ModelProvider:         modelProvider,
		Model:                 modelName,
		ExternalAgent:         externalTarget,
		FrozenCapabilities:    frozenCaps,
		SelectedTools:         tools,
		ChildTeamRoster:       childRoster,
		ChildTeamContinuation: childContinuation,
		EgressTools:           consentTools,
		EgressRequired:        required,
	}, nil
}

func askArguments(args map[string]any) (parsedDelegationArgs, error) {
	for name := range args {
		switch name {
		case "agent", "task", "context":
		default:
			return parsedDelegationArgs{}, errors.New("team.ask takes only these arguments: agent, task, context")
		}
	}
	agent, ok := args["agent"].(string)
	if !ok || agent == "" {
		return parsedDelegationArgs{}, errors.New("agent must name a peer specialist on the team")
	}
	task, ok := args["task"].(string)
	if !ok || strings.TrimSpace(task) == "" {
		return parsedDelegationArgs{}, errors.New("task is required")
	}
	if len(task) > backendegress.DelegationBriefMaxTaskBytes {
		return parsedDelegationArgs{}, fmt.Errorf("task is at most %d bytes of UTF-8", backendegress.DelegationBriefMaxTaskBytes)
	}
	var briefContext string
	if raw, present := args["context"]; present {
		if briefContext, ok = raw.(string); !ok {
			return parsedDelegationArgs{}, errors.New("context must be text")
		}
	}
	if len(briefContext) > backendegress.DelegationBriefMaxContextBytes {
		return parsedDelegationArgs{}, fmt.Errorf("context is at most %d bytes of UTF-8", backendegress.DelegationBriefMaxContextBytes)
	}
	return parsedDelegationArgs{agent: agent, task: task, briefContext: briefContext}, nil
}

func (s *Server) validateFileHandoff(ctx context.Context, runID, specialistName string, specialistTools, files []string) error {
	if s.artifactCopier == nil {
		return status.Error(codes.FailedPrecondition, "sandbox file handoff is not configured")
	}
	if !specialistHasFileReadTool(specialistTools) {
		return status.Error(codes.FailedPrecondition, fmt.Sprintf("%s has no sandbox file-reading tool", specialistName))
	}
	policy, enabled, found, err := s.repo.GetToolPolicy(ctx, "files", "files.read")
	if err != nil {
		return status.Error(codes.Internal, "read files.read policy failed")
	}
	if found && (!enabled || policy == "disabled") {
		return status.Error(codes.FailedPrecondition, "files.read is disabled")
	}
	selection, err := s.repo.RunToolSelection(ctx, runID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return status.Error(codes.Internal, "read parent tool selection failed")
	}
	if err == nil && !selection.Allows("files/files.read") {
		return status.Error(codes.FailedPrecondition, "this run may not read sandbox files")
	}
	parentSessionID, err := s.repo.ParentSessionForRun(ctx, runID)
	if err != nil {
		return status.Error(codes.Internal, "read parent session failed")
	}
	for _, file := range files {
		if _, err := s.repo.LatestOwnedSandboxArtifact(ctx, parentSessionID, file); errors.Is(err, repository.ErrSandboxArtifactNotFound) {
			return status.Errorf(codes.FailedPrecondition, "%s: %s", repository.ErrDelegationHandoffArtifactNotFound.Error(), file)
		} else if err != nil {
			return status.Error(codes.Internal, "inspect parent sandbox artifacts failed")
		}
	}
	return nil
}

func specialistHasFileReadTool(tools []string) bool {
	for _, tool := range tools {
		switch tool {
		case "files/files.read", "files/files.list", "files/files.search":
			return true
		}
	}
	return false
}

type parsedDelegationArgs struct {
	agent              string
	task               string
	briefContext       string
	files              []string
	includeUserMessage bool
}

// delegationArguments refuses anything team.delegate does not declare. The
// messages are this package's own words, never the caller's bytes.
func delegationArguments(args map[string]any) (parsedDelegationArgs, error) {
	for name := range args {
		switch name {
		case "agent", "task", "context", "files", "include_user_message":
		default:
			return parsedDelegationArgs{}, errors.New("team.delegate takes only these arguments: agent, task, context, files, include_user_message")
		}
	}
	agent, ok := args["agent"].(string)
	if !ok || agent == "" {
		return parsedDelegationArgs{}, errors.New("agent must name a specialist on the team")
	}
	task, ok := args["task"].(string)
	if !ok || strings.TrimSpace(task) == "" {
		return parsedDelegationArgs{}, errors.New("task is required")
	}
	if len(task) > backendegress.DelegationBriefMaxTaskBytes {
		return parsedDelegationArgs{}, fmt.Errorf("task is at most %d bytes of UTF-8", backendegress.DelegationBriefMaxTaskBytes)
	}
	var briefContext string
	if raw, present := args["context"]; present {
		if briefContext, ok = raw.(string); !ok {
			return parsedDelegationArgs{}, errors.New("context must be text")
		}
	}
	if len(briefContext) > backendegress.DelegationBriefMaxContextBytes {
		return parsedDelegationArgs{}, fmt.Errorf("context is at most %d bytes of UTF-8", backendegress.DelegationBriefMaxContextBytes)
	}
	var includeUserMessage bool
	if raw, present := args["include_user_message"]; present {
		if includeUserMessage, ok = raw.(bool); !ok {
			return parsedDelegationArgs{}, errors.New("include_user_message must be true or false")
		}
	}
	var files []string
	if raw, present := args["files"]; present {
		items, ok := raw.([]any)
		if !ok {
			return parsedDelegationArgs{}, errors.New("files must be a list of relative sandbox file paths")
		}
		if len(items) > backendegress.DelegationHandoffMaxFiles {
			return parsedDelegationArgs{}, fmt.Errorf("files may name at most %d paths", backendegress.DelegationHandoffMaxFiles)
		}
		seen := make(map[string]struct{}, len(items))
		files = make([]string, 0, len(items))
		for _, item := range items {
			rawPath, ok := item.(string)
			if !ok {
				return parsedDelegationArgs{}, errors.New("each entry in files must be a string path")
			}
			clean, err := normalizeHandoffPath(rawPath)
			if err != nil {
				return parsedDelegationArgs{}, err
			}
			key := strings.ToLower(clean)
			if _, dup := seen[key]; dup {
				return parsedDelegationArgs{}, errors.New("files must not contain duplicate paths")
			}
			seen[key] = struct{}{}
			files = append(files, clean)
		}
	}
	return parsedDelegationArgs{
		agent:              agent,
		task:               task,
		briefContext:       briefContext,
		files:              files,
		includeUserMessage: includeUserMessage,
	}, nil
}

func normalizeHandoffPath(raw string) (string, error) {
	if raw == "" || !utf8.ValidString(raw) {
		return "", errors.New("each file path must be non-empty UTF-8 text")
	}
	if len(raw) > backendegress.DelegationHandoffMaxPathBytes {
		return "", fmt.Errorf("each file path is at most %d bytes", backendegress.DelegationHandoffMaxPathBytes)
	}
	if strings.ContainsAny(raw, "\x00\\") || strings.IndexFunc(raw, unicode.IsControl) >= 0 {
		return "", errors.New("file path contains invalid characters")
	}
	if strings.HasPrefix(raw, "/") {
		return "", errors.New("file path must be relative to the sandbox")
	}
	parts := strings.Split(raw, "/")
	for _, part := range parts {
		if part == ".." {
			return "", errors.New("file path must not traverse outside the sandbox")
		}
		if strings.HasPrefix(part, ".turing-create-") || strings.HasPrefix(part, ".turing-update-") {
			return "", errors.New("file path must not name internal staging files")
		}
	}
	clean := path.Clean("/" + raw)[1:]
	if clean == "" || clean == "." {
		return "", errors.New("file path must name a file")
	}
	first, _, _ := strings.Cut(clean, "/")
	if strings.EqualFold(first, "sessions") {
		return "", errors.New("file path must not name server-managed session storage")
	}
	// Reserve room for sessions/<sid>/runs/<rid>/files/ (5 components, <=64 total matching mcp-files safe_fs.go).
	if len(strings.Split(clean, "/"))+5 > 64 {
		return "", errors.New("file path is nested too deeply for sandbox storage")
	}
	return clean, nil
}

func delegationResult(delegation repository.Delegation) (*turingv1.CallTeamToolResponse, error) {
	result, err := structpb.NewStruct(map[string]any{
		"delegation_id": delegation.ID, "agent": delegation.ProfileID, "state": delegation.State,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "build delegation result failed")
	}
	return &turingv1.CallTeamToolResponse{Result: result}, nil
}
