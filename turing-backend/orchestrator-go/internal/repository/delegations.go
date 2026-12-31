package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/persisttime"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/teamfiles"
)

const (
	DelegationHandoffStatePending = "pending"
	DelegationHandoffStateReady   = "ready"
	DelegationHandoffStateFailed  = "failed"
)

var (
	ErrDelegationArgumentsChanged        = errors.New("this tool call already delegated a task with other arguments")
	ErrDelegationPolicyChanged           = errors.New("the team.delegate policy changed before the delegation was created")
	ErrDelegationProfileChanged          = errors.New("the specialist was disabled or regranted before the delegation was created")
	ErrDelegationCapReached              = errors.New("this run has delegated as many tasks as it may")
	ErrTeamNameCollision                 = errors.New("the team name is taken")
	ErrDelegationHandoffArtifactNotFound = errors.New("sandbox file was not created in this conversation")
)

// DelegationArtifactCopy describes one planned or reserved read-only sandbox
// copy between a parent chat session and a delegated child session.
type DelegationArtifactCopy struct {
	ArtifactID         string
	SourceSessionID    string
	LogicalPath        string
	TargetLogicalPath  string
	SourcePhysicalPath string
	TargetPhysicalPath string
}

// Delegation is one task a Turing run handed to a specialist.
type Delegation struct {
	ID              string
	ParentSessionID string
	ParentRunID     string
	ChildSessionID  string
	ChildRunID      string
	ProfileID       string
	// ArgsHash is the approvals' hash of the call's arguments; a retried call
	// must match it.
	ArgsHash string
	// State is the child run's status, with recovering shown as running. A
	// delegation keeps no state of its own.
	State string
	// HandoffState is '', 'pending', 'ready', or 'failed'.
	HandoffState string
}

// ParentSessionForRun returns the session_id owning runID.
func (r *Repository) ParentSessionForRun(ctx context.Context, runID string) (string, error) {
	var sessionID string
	err := r.db.QueryRowContext(ctx, `SELECT session_id FROM agent_runs WHERE id = ?`, runID).Scan(&sessionID)
	return sessionID, err
}

// DelegationCount is how many tasks a run has delegated so far.
func (r *Repository) DelegationCount(ctx context.Context, runID string) (int, error) {
	return delegationCount(ctx, r.db, runID)
}

func delegationCount(ctx context.Context, q rowQuerier, runID string) (int, error) {
	var count int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM delegations WHERE parent_run_id = ?`, runID).Scan(&count)
	return count, err
}

// DelegationAssignmentCurrent reports whether attemptID still owns the run:
// running, executing, its job in progress under the same attempt, and its
// conversation not being deleted. A worker that was fenced, reassigned or is
// recovering cannot delegate.
func (r *Repository) DelegationAssignmentCurrent(ctx context.Context, runID, attemptID string) (bool, error) {
	return delegationAssignmentCurrent(ctx, r.db, runID, attemptID)
}

func delegationAssignmentCurrent(ctx context.Context, q rowQuerier, runID, attemptID string) (bool, error) {
	var current bool
	err := q.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM agent_runs run
			JOIN sessions session ON session.id = run.session_id
			JOIN jobs job ON job.run_id = run.id
			WHERE run.id = ? AND ? <> '' AND run.execution_attempt_id = ?
				AND run.execution_active = 1 AND run.status = 'running'
				AND job.status = 'in_progress' AND job.assignment_attempt_id = ?
				AND session.deletion_state = 'active'
		)`, runID, attemptID, attemptID, attemptID).Scan(&current)
	return current, err
}

// DelegationForToolCall is the delegation one tool call already created.
func (r *Repository) DelegationForToolCall(ctx context.Context, parentRunID, toolCallID string) (Delegation, bool, error) {
	return delegationForToolCall(ctx, r.db, parentRunID, toolCallID)
}

func delegationForToolCall(ctx context.Context, q rowQuerier, parentRunID, toolCallID string) (Delegation, bool, error) {
	var delegation Delegation
	var consent string
	err := q.QueryRowContext(ctx, `
		SELECT d.id, d.parent_session_id, d.parent_run_id, d.child_session_id, d.child_run_id,
			d.profile_id, d.args_hash, run.status, d.egress_consent, d.handoff_state
		FROM delegations d JOIN agent_runs run ON run.id = d.child_run_id
		WHERE d.parent_run_id = ? AND d.parent_tool_call_id = ?`, parentRunID, toolCallID,
	).Scan(&delegation.ID, &delegation.ParentSessionID, &delegation.ParentRunID, &delegation.ChildSessionID,
		&delegation.ChildRunID, &delegation.ProfileID, &delegation.ArgsHash, &delegation.State,
		&consent, &delegation.HandoffState)
	if errors.Is(err, sql.ErrNoRows) {
		return Delegation{}, false, nil
	}
	if err != nil {
		return Delegation{}, false, err
	}
	delegation.State = displayedState(delegation.State, consent)
	return delegation, true, nil
}

// CreateDelegationInput is one admitted team.delegate call, with the child
// the service resolved for it.
type CreateDelegationInput struct {
	ParentRunID         string
	AssignmentAttemptID string
	ToolCallID          string
	ArgsHash            string
	// Policy is the team.delegate policy the call was admitted under.
	Policy    string
	MaxPerRun int
	// Profile is the specialist as the child will run, at the roster's
	// revision.
	Profile       AgentProfileSnapshot
	SkillPatterns []string
	// ModelProvider and Model are the child's route, as the service
	// validated it. ExternalAgent is set when the specialist targets a
	// configured remote ExternalAgent; such a task always starts waiting for
	// explicit per-task egress consent and cannot run without it.
	ModelProvider string
	Model         string
	ExternalAgent *ExternalAgentTarget
	SelectedTools []string
	// Brief is the framed task: the child's first message and its live turn.
	Brief string
	// Task is the task as the model wrote it, kept for the delegation's card.
	Task string
	// EgressTools are tools that leave the machine which the child may use
	// only once the user consents for this task. Until they decide, its run
	// waits and no worker can claim it. EgressRequired says the specialist's
	// requires is met only by them (or the specialist uses a remote model),
	// so declining ends the task.
	EgressTools    []string
	EgressRequired bool
	// IncludeUserMessage, when true, appends the parent run's own owner-authored
	// triggering chat message as a separate bounded OWNER_REQUEST data frame
	// below Brief (F24). Non-owner anchors are silently omitted.
	IncludeUserMessage bool
	// HandoffFiles are normalized relative sandbox paths owned by the parent
	// session to copy read-only into the child's run workspace.
	HandoffFiles []string
}

type CreateDelegationResult struct {
	Delegation Delegation
	// Replayed means the call had already created Delegation; nothing new
	// was written.
	Replayed bool
	// Events are the child's queued event and the parent's
	// delegation.started, for publishing after the commit.
	Events []Event
	// HandoffCopies lists the reserved child sandbox copies to execute via
	// mcp-files before calling CompleteDelegationHandoff.
	HandoffCopies []DelegationArtifactCopy
}

// CreateDelegation writes one delegation in a single transaction. It first
// reads again everything the database holds that an approval wait could
// outlast: the caller's assignment, an earlier result for the same tool call,
// the admitted policy, the profile's enablement and grant, a `team` name
// collision and the per-run cap. Any change refuses the call and writes
// nothing.
func (r *Repository) CreateDelegation(ctx context.Context, input CreateDelegationInput) (CreateDelegationResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return CreateDelegationResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if current, err := delegationAssignmentCurrent(ctx, tx, input.ParentRunID, input.AssignmentAttemptID); err != nil {
		return CreateDelegationResult{}, err
	} else if !current {
		return CreateDelegationResult{}, ErrAssignmentFenced
	}
	if existing, found, err := delegationForToolCall(ctx, tx, input.ParentRunID, input.ToolCallID); err != nil {
		return CreateDelegationResult{}, err
	} else if found {
		if existing.ArgsHash != input.ArgsHash {
			return CreateDelegationResult{}, ErrDelegationArgumentsChanged
		}
		return CreateDelegationResult{Delegation: existing, Replayed: true}, nil
	}
	if active, err := pseudoServerDispatchActive(ctx, tx, "team", input.ParentRunID, "team.delegate", input.Policy); err != nil {
		return CreateDelegationResult{}, err
	} else if !active {
		return CreateDelegationResult{}, ErrDelegationPolicyChanged
	}
	var granted bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM agent_profile_settings
			WHERE profile_id = ? AND enabled = 1 AND granted_revision = ?)`,
		input.Profile.ProfileID, input.Profile.Revision).Scan(&granted); err != nil {
		return CreateDelegationResult{}, err
	}
	if !granted {
		return CreateDelegationResult{}, ErrDelegationProfileChanged
	}
	if collision, err := teamNameCollision(ctx, tx); err != nil {
		return CreateDelegationResult{}, err
	} else if collision != "" {
		return CreateDelegationResult{}, fmt.Errorf("%w: %s", ErrTeamNameCollision, collision)
	}
	if delegated, err := delegationCount(ctx, tx, input.ParentRunID); err != nil {
		return CreateDelegationResult{}, err
	} else if delegated >= input.MaxPerRun {
		return CreateDelegationResult{}, ErrDelegationCapReached
	}
	var parentSessionID, parentTraceID string
	if err := tx.QueryRowContext(ctx, `SELECT session_id, trace_id FROM agent_runs WHERE id = ?`, input.ParentRunID).
		Scan(&parentSessionID, &parentTraceID); err != nil {
		return CreateDelegationResult{}, err
	}
	brief := input.Brief
	if input.IncludeUserMessage {
		ownerMessage, ok, err := parentOwnerTriggerMessageTx(ctx, tx, input.ParentRunID)
		if err != nil {
			return CreateDelegationResult{}, err
		}
		if ok && strings.TrimSpace(ownerMessage) != "" {
			ownerFrame, err := backendegress.FrameOwnerRequest(ownerMessage)
			if err != nil {
				return CreateDelegationResult{}, err
			}
			brief += "\n\n" + ownerFrame
		}
	}
	type resolvedHandoff struct {
		logicalPath        string
		sourcePhysicalPath string
	}
	handoffFiles := make([]string, 0, len(input.HandoffFiles))
	resolvedHandoffs := make([]resolvedHandoff, 0, len(input.HandoffFiles))
	for _, rawPath := range input.HandoffFiles {
		clean := path.Clean("/" + rawPath)[1:]
		source, err := latestOwnedSandboxArtifactTx(ctx, tx, parentSessionID, clean)
		if errors.Is(err, ErrSandboxArtifactNotFound) {
			return CreateDelegationResult{}, fmt.Errorf("%w: %s", ErrDelegationHandoffArtifactNotFound, clean)
		}
		if err != nil {
			return CreateDelegationResult{}, err
		}
		handoffFiles = append(handoffFiles, clean)
		resolvedHandoffs = append(resolvedHandoffs, resolvedHandoff{
			logicalPath:        clean,
			sourcePhysicalPath: source.PhysicalPath,
		})
	}
	handoffFilesJSON, err := json.Marshal(handoffFiles)
	if err != nil {
		return CreateDelegationResult{}, err
	}
	handoffState := ""
	if len(handoffFiles) > 0 {
		handoffState = DelegationHandoffStatePending
	}
	var childSkills []SkillSnapshot
	if len(input.SkillPatterns) > 0 {
		skills, err := r.enabledSkillSnapshotsReadOnlyTx(ctx, tx)
		if err != nil {
			return CreateDelegationResult{}, err
		}
		for _, skill := range skills {
			if !skill.Withheld && teamfiles.MatchAny(input.SkillPatterns, skill.SkillID) {
				childSkills = append(childSkills, skill)
			}
		}
	}

	egressTools := slices.Clone(input.EgressTools)
	slices.Sort(egressTools)
	egressTools = slices.Compact(egressTools)
	egressToolsJSON, err := json.Marshal(append([]string{}, egressTools...))
	if err != nil {
		return CreateDelegationResult{}, err
	}
	var externalTarget *ExternalAgentTarget
	var externalAgentName, externalAgentHost string
	if input.ExternalAgent != nil {
		copied := *input.ExternalAgent
		externalTarget = &copied
		externalAgentName = copied.DisplayName
		externalAgentHost = ExternalAgentEndpointHost(copied.BaseURL)
	}
	needsConsent := len(egressTools) > 0 || externalTarget != nil
	egressRequired := externalTarget != nil || (len(egressTools) > 0 && input.EgressRequired)
	consent, state := "", lifecycleQueued
	if needsConsent {
		consent, state = egressConsentPending, DelegationWaitingConsent
	}
	delegation := Delegation{
		ID:              ids.New("dlg"),
		ParentSessionID: parentSessionID,
		ParentRunID:     input.ParentRunID,
		ChildSessionID:  ids.New("sess"),
		ChildRunID:      ids.New("run"),
		ProfileID:       input.Profile.ProfileID,
		ArgsHash:        input.ArgsHash,
		State:           state,
		HandoffState:    handoffState,
	}
	sessionCreatedAt := now()
	title := strings.TrimSpace(input.Profile.Emoji + " " + input.Profile.DisplayName)
	// Hidden from every chat surface by its kind; titled from the profile,
	// never by a model, and announced by no session.updated.
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO sessions (id, kind, parent_session_id, title, title_origin, created_at, updated_at)
		VALUES (?, 'delegation', ?, ?, 'explicit', ?, ?)`,
		delegation.ChildSessionID, parentSessionID, title, sessionCreatedAt, sessionCreatedAt); err != nil {
		return CreateDelegationResult{}, err
	}
	anchor, err := insertSessionAnchorTx(ctx, tx, delegation.ChildSessionID, delegation.ChildRunID,
		"user", backendegress.DelegationBriefContentType, brief)
	if err != nil {
		return CreateDelegationResult{}, err
	}
	// Inherit the parent run's frozen memory policy so session or turn memory
	// disables cannot be bypassed by delegating to a specialist with memory
	// access. Specialists never receive persona, profile, or recall; only
	// belief/propose memory tools are gated on the parent's policy.
	var parentMemoryPolicyRaw sql.NullString
	if err := tx.QueryRowContext(ctx, `
		SELECT json_extract(payload_json, '$.memoryPolicy')
		FROM jobs WHERE run_id = ?`, input.ParentRunID).Scan(&parentMemoryPolicyRaw); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return CreateDelegationResult{}, err
	}
	childSelectedTools := slices.Clone(input.SelectedTools)
	var childMemoryPolicy *EffectiveMemoryPolicy
	if parentMemoryPolicyRaw.Valid && parentMemoryPolicyRaw.String != "" && parentMemoryPolicyRaw.String != "null" {
		var parentPolicy EffectiveMemoryPolicy
		if err := json.Unmarshal([]byte(parentMemoryPolicyRaw.String), &parentPolicy); err != nil {
			return CreateDelegationResult{}, err
		}
		inherited := EffectiveMemoryPolicy{
			Persona: false,
			Profile: false,
			Belief:  parentPolicy.Belief,
			Recall:  false,
		}
		childMemoryPolicy = &inherited
		filtered := make([]string, 0, len(childSelectedTools))
		for _, tool := range childSelectedTools {
			if backendegress.IsMemoryToolName(tool) {
				_, toolName, _ := strings.Cut(tool, "/")
				if !parentPolicy.AllowsMemoryTool(toolName) {
					continue
				}
			}
			filtered = append(filtered, tool)
		}
		childSelectedTools = filtered
	}
	// A specialist never receives the user's persona or profile: Turing owns
	// their identity and voice. Both are frozen as withheld.
	memoryPreimage := MemoryEgressSnapshot{}.Preimage(childSelectedTools)
	memoryFingerprint, err := backendegress.MemorySnapshotFingerprint(memoryPreimage)
	if err != nil {
		return CreateDelegationResult{}, err
	}
	profile := input.Profile
	childPayload := map[string]any{
		"userText":                       brief,
		"requestedTools":                 childSelectedTools,
		"requiredContextTokens":          0,
		"minimumWorkerMaxConcurrentRuns": 0,
		"skills":                         childSkills,
		"externalAgent":                  externalTarget,
		"egressDecision":                 nil,
		"selectedTools":                  childSelectedTools,
		"pinnedPersona":                  pinnedPersonaSnapshot(memoryPreimage),
		"pinnedProfile":                  pinnedProfileSnapshot(memoryPreimage),
		"memorySnapshotFingerprint":      memoryFingerprint,
		"agentProfile":                   &profile,
		"enforceSelectedTools":           true,
		"skipAutomaticRecall":            true,
		// Only a worker that honors the specialist-job contract may run
		// it; an older one would run it as Turing with every tool.
		"minimumTeamProtocolVersion": 1,
	}
	if childMemoryPolicy != nil {
		childPayload["memoryPolicy"] = *childMemoryPolicy
	}
	queuedEvent, err := insertQueuedRunTx(ctx, tx, queuedRun{
		runID: delegation.ChildRunID, sessionID: delegation.ChildSessionID, anchor: anchor,
		modelProvider: input.ModelProvider, model: input.Model,
		externalAgentName: externalAgentName, externalAgentHost: externalAgentHost,
		payload: childPayload,
	})
	if err != nil {
		return CreateDelegationResult{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO delegations (
			id, parent_session_id, parent_run_id, parent_tool_call_id, child_session_id, child_run_id,
			profile_id, profile_revision, args_hash, created_at, task,
			egress_tools_json, egress_consent, egress_required,
			handoff_files_json, handoff_state
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		delegation.ID, parentSessionID, input.ParentRunID, input.ToolCallID, delegation.ChildSessionID,
		delegation.ChildRunID, profile.ProfileID, profile.Revision, input.ArgsHash, anchor.CreatedAt, input.Task,
		string(egressToolsJSON), consent, egressRequired,
		string(handoffFilesJSON), handoffState); err != nil {
		return CreateDelegationResult{}, err
	}
	handoffCopies := make([]DelegationArtifactCopy, 0, len(resolvedHandoffs))
	for _, item := range resolvedHandoffs {
		targetPhysical := OwnedSandboxPath(delegation.ChildSessionID, delegation.ChildRunID, item.logicalPath)
		reserved, _, err := reserveSandboxArtifactTx(ctx, tx, ReserveSandboxArtifactInput{
			SessionID:          delegation.ChildSessionID,
			RunID:              delegation.ChildRunID,
			LogicalPath:        item.logicalPath,
			PhysicalPath:       targetPhysical,
			DeletionGeneration: 0,
		})
		if err != nil {
			return CreateDelegationResult{}, err
		}
		handoffCopies = append(handoffCopies, DelegationArtifactCopy{
			ArtifactID:         reserved.ArtifactID,
			SourceSessionID:    parentSessionID,
			LogicalPath:        item.logicalPath,
			TargetLogicalPath:  item.logicalPath,
			SourcePhysicalPath: item.sourcePhysicalPath,
			TargetPhysicalPath: targetPhysical,
		})
	}
	startedMap := map[string]any{
		"delegationId":   delegation.ID,
		"parentRunId":    input.ParentRunID,
		"childRunId":     delegation.ChildRunID,
		"childSessionId": delegation.ChildSessionID,
		"profileId":      profile.ProfileID,
		"displayName":    profile.DisplayName,
		"emoji":          profile.Emoji,
		"state":          delegation.State,
		"summary":        "Asked " + title,
		"task":           input.Task,
		"egressTools":    append([]string{}, egressTools...),
		"egressConsent":  consent,
		"egressRequired": egressRequired,
		"model":          input.Model,
	}
	if externalTarget != nil {
		startedMap["externalAgentId"] = externalTarget.AgentID
		startedMap["externalAgentName"] = externalTarget.DisplayName
		startedMap["externalAgentEndpointHost"] = externalAgentHost
	}
	startedPayload, err := json.Marshal(startedMap)
	if err != nil {
		return CreateDelegationResult{}, err
	}
	started, err := appendRunEventTx(ctx, tx, parentSessionID, input.ParentRunID, parentTraceID,
		"delegation.started", string(startedPayload), anchor.CreatedAt)
	if err != nil {
		return CreateDelegationResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return CreateDelegationResult{}, err
	}
	return CreateDelegationResult{
		Delegation:    delegation,
		Events:        []Event{queuedEvent, started},
		HandoffCopies: handoffCopies,
	}, nil
}

// parentOwnerTriggerMessageTx returns the owner's own triggering text message
// for parentRunID, and false for every non-owner anchor (continuations,
// unattended automations, non-chat sessions, non-user or non-text rows). It
// never searches earlier messages (F24).
func parentOwnerTriggerMessageTx(ctx context.Context, q rowQuerier, parentRunID string) (string, bool, error) {
	var content string
	err := q.QueryRowContext(ctx, `
		SELECT msg.content
		FROM agent_runs run
		JOIN sessions s ON s.id = run.session_id
		JOIN messages msg ON msg.id = run.user_message_id
		JOIN jobs j ON j.run_id = run.id
		WHERE run.id = ?
			AND s.kind = 'chat'
			AND s.deletion_state = 'active'
			AND run.continues_run_id IS NULL
			AND j.unattended = 0
			AND NOT EXISTS (SELECT 1 FROM automation_runs ar WHERE ar.run_id = run.id)
			AND msg.role = 'user'
			AND msg.content_type = 'text'`, parentRunID).Scan(&content)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return content, true, nil
}

// DelegationHandoffCopies resolves the pending parent->child sandbox copies
// for delegationID so an interrupted CallTeamTool replay can finish copying
// idempotently.
func (r *Repository) DelegationHandoffCopies(ctx context.Context, delegationID string) ([]DelegationArtifactCopy, error) {
	var parentSessionID, childSessionID, childRunID, filesJSON string
	if err := r.db.QueryRowContext(ctx, `
		SELECT parent_session_id, child_session_id, child_run_id, handoff_files_json
		FROM delegations WHERE id = ?`, delegationID,
	).Scan(&parentSessionID, &childSessionID, &childRunID, &filesJSON); err != nil {
		return nil, err
	}
	var logicalPaths []string
	if err := json.Unmarshal([]byte(filesJSON), &logicalPaths); err != nil {
		return nil, err
	}
	copies := make([]DelegationArtifactCopy, 0, len(logicalPaths))
	for _, logicalPath := range logicalPaths {
		clean := path.Clean("/" + logicalPath)[1:]
		source, err := latestOwnedSandboxArtifactTx(ctx, r.db, parentSessionID, clean)
		if err != nil {
			return nil, err
		}
		targetPhysical := OwnedSandboxPath(childSessionID, childRunID, clean)
		target, err := sandboxArtifactByPath(ctx, r.db, childSessionID, childRunID, targetPhysical)
		if err != nil {
			return nil, err
		}
		copies = append(copies, DelegationArtifactCopy{
			ArtifactID:         target.ArtifactID,
			SourceSessionID:    parentSessionID,
			LogicalPath:        clean,
			TargetLogicalPath:  clean,
			SourcePhysicalPath: source.PhysicalPath,
			TargetPhysicalPath: targetPhysical,
		})
	}
	return copies, nil
}

// CompleteDelegationHandoff marks a delegation's reserved child sandbox
// artifacts ready and lifts the handoff claim fence in one transaction. It
// re-checks that both the parent and child sessions are still active so a
// withdrawal that started during the file copy is noticed immediately.
func (r *Repository) CompleteDelegationHandoff(ctx context.Context, delegationID, childSessionID, childRunID string, artifactIDs []string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var parentState, childState string
	err = tx.QueryRowContext(ctx, `
		SELECT parent.deletion_state, child.deletion_state
		FROM delegations d
		JOIN sessions parent ON parent.id = d.parent_session_id
		JOIN sessions child ON child.id = d.child_session_id
		WHERE d.id = ? AND d.child_session_id = ?`,
		delegationID, childSessionID,
	).Scan(&parentState, &childState)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrSessionDeleting
	}
	if err != nil {
		return err
	}
	if parentState != "active" || childState != "active" {
		return ErrSessionDeleting
	}
	finalizedAt := now()
	for _, artifactID := range artifactIDs {
		if _, err := tx.ExecContext(ctx, `
			UPDATE sandbox_artifacts
			SET state = ?, finalized_at = COALESCE(finalized_at, ?)
			WHERE id = ? AND session_id = ? AND run_id = ?`,
			SandboxArtifactStateReady, finalizedAt, artifactID, childSessionID, childRunID); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE delegations SET handoff_state = ? WHERE id = ? AND handoff_state = ?`,
		DelegationHandoffStateReady, delegationID, DelegationHandoffStatePending); err != nil {
		return err
	}
	return tx.Commit()
}

// MaxStaleHandoffBatch bounds how many stranded pending handoffs one sweep
// transaction fails, keeping write transactions short.
const MaxStaleHandoffBatch = 100

// StaleHandoffBatch reports what FailStalePendingDelegationHandoffs ended.
type StaleHandoffBatch struct {
	Failed             []string
	Events             []Event
	ContinuationRunIDs []string
}

// FailStalePendingDelegationHandoffs fails queued children whose parent->child
// artifact handoff was left 'pending' after the parent stopped actively
// running (for example across an orchestrator restart or worker disconnect).
// Live CallTeamTool copies hold parent.status = 'running' and
// parent.execution_active = 1, so this sweep never races an in-flight copy.
func (r *Repository) FailStalePendingDelegationHandoffs(ctx context.Context) (StaleHandoffBatch, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return StaleHandoffBatch{}, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `
		SELECT d.id, d.child_run_id
		FROM delegations d
		JOIN agent_runs child ON child.id = d.child_run_id
		JOIN agent_runs parent ON parent.id = d.parent_run_id
		WHERE d.handoff_state = ?
			AND child.status = 'queued'
			AND (parent.status <> 'running' OR parent.execution_active = 0)
		ORDER BY d.created_at, d.id
		LIMIT ?`, DelegationHandoffStatePending, MaxStaleHandoffBatch)
	if err != nil {
		return StaleHandoffBatch{}, err
	}
	type stale struct{ delegationID, childRunID string }
	var items []stale
	for rows.Next() {
		var s stale
		if err := rows.Scan(&s.delegationID, &s.childRunID); err != nil {
			return StaleHandoffBatch{}, errors.Join(err, rows.Close())
		}
		items = append(items, s)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return StaleHandoffBatch{}, err
	}

	var batch StaleHandoffBatch
	for _, item := range items {
		if _, err := tx.ExecContext(ctx, `
			UPDATE delegations SET handoff_state = ? WHERE id = ? AND handoff_state = ?`,
			DelegationHandoffStateFailed, item.delegationID, DelegationHandoffStatePending); err != nil {
			return StaleHandoffBatch{}, err
		}
		result, err := failRunTx(ctx, tx, FailRunInput{
			RunID:              item.childRunID,
			Failure:            runoutcome.ArtifactHandoffFailedFailure(),
			allowedFrom:        []string{lifecycleQueued},
			resolveVersionInTx: true,
		})
		if errors.Is(err, ErrRunNotFailable) {
			continue
		}
		if err != nil {
			return StaleHandoffBatch{}, err
		}
		batch.Failed = append(batch.Failed, item.childRunID)
		batch.Events = append(batch.Events, result.Events...)
		batch.Events = append(batch.Events, result.Delegation...)
		if result.ContinuationRunID != "" {
			batch.ContinuationRunIDs = append(batch.ContinuationRunIDs, result.ContinuationRunID)
		}
	}
	if err := tx.Commit(); err != nil {
		return StaleHandoffBatch{}, err
	}
	return batch, nil
}

// FailDelegationHandoff marks a pending handoff failed and fails its queued
// child run so the parent turn cannot hang on an unclaimable child. The child's
// sandbox_artifacts reservations remain intact so session deletion cleans up
// any partial copies on disk.
func (r *Repository) FailDelegationHandoff(ctx context.Context, delegationID, childRunID string) (RunTransitionResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return RunTransitionResult{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		UPDATE delegations SET handoff_state = ? WHERE id = ? AND handoff_state = ?`,
		DelegationHandoffStateFailed, delegationID, DelegationHandoffStatePending); err != nil {
		return RunTransitionResult{}, err
	}
	result, err := failRunTx(ctx, tx, FailRunInput{
		RunID:              childRunID,
		Failure:            runoutcome.ArtifactHandoffFailedFailure(),
		allowedFrom:        []string{lifecycleQueued},
		resolveVersionInTx: true,
	})
	if errors.Is(err, ErrRunNotFailable) {
		if commitErr := tx.Commit(); commitErr != nil {
			return RunTransitionResult{}, commitErr
		}
		return RunTransitionResult{}, nil
	}
	if err != nil {
		return RunTransitionResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return RunTransitionResult{}, err
	}
	return result, nil
}

// sessionAnchor is the message a run is anchored on and the empty assistant
// placeholder its reply fills.
type sessionAnchor struct {
	MessageID     string
	PlaceholderID string
	CreatedAt     string
	created       time.Time
}

// insertSessionAnchorTx writes an orchestrator-authored anchor message and
// its placeholder at the end of a session, and moves the session's activity
// time to the anchor. Unlike a user turn it derives no title, does no routing
// or egress work, and publishes nothing; the placeholder is always an empty
// assistant text message.
func insertSessionAnchorTx(ctx context.Context, tx *sql.Tx, sessionID, runID, role, contentType, content string) (sessionAnchor, error) {
	next, created, err := nextMessageSlotTx(ctx, tx, sessionID, time.Now().UTC())
	if err != nil {
		return sessionAnchor{}, err
	}
	anchor := sessionAnchor{MessageID: ids.New("msg"), PlaceholderID: ids.New("msg"), CreatedAt: FormatTimestamp(created), created: created}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		anchor.MessageID, sessionID, role, content, contentType, next, anchor.CreatedAt); err != nil {
		return sessionAnchor{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, run_id, role, content, content_type, sequence, created_at)
		VALUES (?, ?, ?, 'assistant', '', 'text', ?, ?)`,
		anchor.PlaceholderID, sessionID, runID, next+1, FormatTimestamp(created.Add(time.Nanosecond))); err != nil {
		return sessionAnchor{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE sessions SET updated_at = ? WHERE id = ?`, anchor.CreatedAt, sessionID); err != nil {
		return sessionAnchor{}, err
	}
	return anchor, nil
}

// queuedRun is a run the orchestrator queues on its own anchor rather than a
// user turn's.
type queuedRun struct {
	runID, sessionID                     string
	anchor                               sessionAnchor
	modelProvider, model                 string
	externalAgentName, externalAgentHost string
	// continuesRunID names the run a continuation answers for; empty for
	// every other run.
	continuesRunID string
	payload        map[string]any
}

// insertQueuedRunTx writes a queued general-assistant run anchored on its
// message, its job, and its queued event.
func insertQueuedRunTx(ctx context.Context, tx *sql.Tx, run queuedRun) (Event, error) {
	createdAtNanos, err := persisttime.ParseCanonical(run.anchor.CreatedAt)
	if err != nil {
		return Event{}, err
	}
	traceID := ids.New("trace")
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO agent_runs (id, session_id, user_message_id, assistant_message_id, agent_id, trace_id, status,
			model_provider, model_name, external_agent_name, external_agent_host, created_at, state_version,
			state_updated_at, outcome_reason, assistant_content_sha256, queued_since_ns, continues_run_id)
		VALUES (?, ?, ?, ?, 'general_assistant', ?, 'queued', ?, ?, ?, ?, ?, 1, ?, 'none', ?, ?, ?)`,
		run.runID, run.sessionID, run.anchor.MessageID, run.anchor.PlaceholderID, traceID,
		run.modelProvider, run.model, run.externalAgentName, run.externalAgentHost,
		run.anchor.CreatedAt, run.anchor.CreatedAt,
		emptyAssistantContentSHA256, createdAtNanos.UnixNano(), nullableText(run.continuesRunID)); err != nil {
		return Event{}, err
	}
	queuedRow, err := readRunRow(ctx, tx, run.runID)
	if err != nil {
		return Event{}, err
	}
	if err := validateRunCorrelationLink(queuedRow.link()); err != nil {
		return Event{}, err
	}
	jobID := ids.New("job")
	payload := map[string]any{
		"sessionId":          run.sessionID,
		"userMessageId":      run.anchor.MessageID,
		"assistantMessageId": run.anchor.PlaceholderID,
		"traceId":            traceID,
		"modelProvider":      run.modelProvider,
		"model":              run.model,
	}
	for key, value := range run.payload {
		payload[key] = value
	}
	jobPayload, err := json.Marshal(payload)
	if err != nil {
		return Event{}, err
	}
	// A child or a continuation is attended (RunUnattended), so its job keeps
	// the unattended column's default.
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO jobs (id, run_id, agent_id, status, payload_json, created_at, created_at_ns)
		VALUES (?, ?, 'general_assistant', 'pending', ?, ?, ?)`,
		jobID, run.runID, string(jobPayload), run.anchor.CreatedAt, run.anchor.created.UnixNano()); err != nil {
		return Event{}, err
	}
	queuedPayload, err := marshalRunStatePayload(map[string]any{
		"runId": run.runID, "jobId": jobID, "status": "queued", "agentId": "general_assistant",
	}, queuedRow.state())
	if err != nil {
		return Event{}, err
	}
	return appendRunEventTx(ctx, tx, run.sessionID, run.runID, traceID, "agent.run.queued", queuedPayload, run.anchor.CreatedAt)
}
