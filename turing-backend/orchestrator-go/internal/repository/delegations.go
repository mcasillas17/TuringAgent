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
	ErrDelegationPolicyChanged           = errors.New("the team tool policy changed before the delegation was created")
	ErrDelegationProfileChanged          = errors.New("the specialist was disabled or regranted before the delegation was created")
	ErrDelegationCapReached              = errors.New("this run has delegated as many tasks as it may")
	ErrDelegationCycleDetected           = errors.New("this request would form a specialist cycle")
	ErrDelegationDepthExceeded           = errors.New("brokered specialist request depth limit reached")
	ErrDelegationBudgetExceeded          = errors.New("this conversation turn has reached its specialist request budget")
	ErrDelegationFlowTaintBlocked        = errors.New("private-to-egress flow denied: this specialist holds sensitive local context and cannot ask an egress-capable specialist")
	ErrDelegationExternalLocalOnly       = errors.New("external-agent conversations may delegate only to local-only specialists")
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

// Delegation is one task a Turing run (or a peer specialist via team.ask)
// handed to a specialist.
type Delegation struct {
	ID                  string
	ParentSessionID     string
	ParentRunID         string
	ChildSessionID      string
	ChildRunID          string
	ProfileID           string
	AskedByDelegationID string
	RootRunID           string
	Depth               int
	// ArgsHash is the approvals' hash of the call's arguments; a retried call
	// must match it.
	ArgsHash string
	// State is the child run's status, with recovering shown as running. A
	// delegation keeps no state of its own.
	State string
	// HandoffState is '', 'pending', 'ready', or 'failed'.
	HandoffState string
}

// ParentDelegationInfo describes the calling run's position in a delegation
// tree (or whether it is a root chat turn).
type ParentDelegationInfo struct {
	IsDelegation       bool
	DelegationID       string
	ProfileID          string
	DisplayName        string
	Emoji              string
	RootSessionID      string
	RootRunID          string
	Depth              int
	AncestorProfileIDs []string
	IsRemote           bool
	// RootExternalAgent is true when the root chat turn owning this delegation
	// tree is routed to a remote ExternalAgent. Both team.delegate and any
	// transitive team.ask inside such a tree must stay strictly local-only.
	RootExternalAgent bool
}

// ParentDelegationContext inspects runID to determine whether it is a root chat
// turn or a specialist delegation run, along with its root session/run, depth,
// and ancestor profile chain (for cycle detection).
func (r *Repository) ParentDelegationContext(ctx context.Context, runID string) (ParentDelegationInfo, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return ParentDelegationInfo{}, err
	}
	defer func() { _ = tx.Rollback() }()
	info, err := parentDelegationContextTx(ctx, tx, runID)
	if err != nil {
		return ParentDelegationInfo{}, err
	}
	return info, tx.Commit()
}

func parentDelegationContextTx(ctx context.Context, q txQuerier, runID string) (ParentDelegationInfo, error) {
	var sessionID, sessionKind, provider, externalHost string
	var hasExternalJob bool
	err := q.QueryRowContext(ctx, `
		SELECT r.session_id, s.kind, r.model_provider, COALESCE(r.external_agent_host, ''),
			COALESCE(json_type(j.payload_json, '$.externalAgent'), 'null') = 'object'
		FROM agent_runs r
		JOIN sessions s ON s.id = r.session_id
		LEFT JOIN jobs j ON j.run_id = r.id
		WHERE r.id = ?`, runID).Scan(&sessionID, &sessionKind, &provider, &externalHost, &hasExternalJob)
	if err != nil {
		return ParentDelegationInfo{}, err
	}
	isRemote := provider == "openai_compatible" || strings.TrimSpace(externalHost) != "" || hasExternalJob
	isExtAgent := hasExternalJob || strings.TrimSpace(externalHost) != ""
	if sessionKind == "chat" {
		return ParentDelegationInfo{
			IsDelegation:      false,
			RootSessionID:     sessionID,
			RootRunID:         runID,
			Depth:             0,
			IsRemote:          isRemote,
			RootExternalAgent: isExtAgent,
		}, nil
	}
	// Only an initial specialist run (d.child_run_id = runID) can broker
	// team.ask; a specialist continuation run (d.result_run_id = runID) cannot.
	var info ParentDelegationInfo
	var rootExtHost string
	var rootHasExtJob bool
	err = q.QueryRowContext(ctx, `
		SELECT d.id, d.profile_id,
			COALESCE(json_extract(j.payload_json, '$.agentProfile.displayName'), d.profile_id),
			COALESCE(json_extract(j.payload_json, '$.agentProfile.emoji'), ''),
			d.parent_session_id,
			d.root_run_id,
			d.depth,
			COALESCE(root_run.external_agent_host, ''),
			COALESCE(json_type(root_job.payload_json, '$.externalAgent'), 'null') = 'object'
		FROM delegations d
		LEFT JOIN jobs j ON j.run_id = d.child_run_id
		LEFT JOIN agent_runs root_run ON root_run.id = d.root_run_id
		LEFT JOIN jobs root_job ON root_job.run_id = d.root_run_id
		WHERE d.child_run_id = ?`, runID).Scan(
		&info.DelegationID, &info.ProfileID, &info.DisplayName, &info.Emoji,
		&info.RootSessionID, &info.RootRunID, &info.Depth,
		&rootExtHost, &rootHasExtJob,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return ParentDelegationInfo{
			IsDelegation:      false,
			RootSessionID:     sessionID,
			RootRunID:         runID,
			Depth:             0,
			IsRemote:          isRemote,
			RootExternalAgent: isExtAgent,
		}, nil
	}
	if err != nil {
		return ParentDelegationInfo{}, err
	}
	info.IsDelegation = true
	info.IsRemote = isRemote
	info.RootExternalAgent = rootHasExtJob || strings.TrimSpace(rootExtHost) != ""

	rows, err := q.QueryContext(ctx, `
		WITH RECURSIVE anc(id, asked_by_delegation_id, profile_id) AS (
			SELECT id, asked_by_delegation_id, profile_id
			FROM delegations WHERE id = ?
			UNION ALL
			SELECT d.id, d.asked_by_delegation_id, d.profile_id
			FROM delegations d JOIN anc ON d.id = anc.asked_by_delegation_id
		)
		SELECT profile_id FROM anc`, info.DelegationID)
	if err != nil {
		return ParentDelegationInfo{}, err
	}
	for rows.Next() {
		var pid string
		if err := rows.Scan(&pid); err != nil {
			return ParentDelegationInfo{}, errors.Join(err, rows.Close())
		}
		if pid != "" && !slices.Contains(info.AncestorProfileIDs, pid) {
			info.AncestorProfileIDs = append(info.AncestorProfileIDs, pid)
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return ParentDelegationInfo{}, err
	}
	return info, nil
}

// TreeDelegationCount is the total number of delegations across one root chat
// turn's entire delegation tree (team.delegate + all brokered team.ask hops).
// Uses idx_delegations_root_run directly.
func (r *Repository) TreeDelegationCount(ctx context.Context, rootRunID string) (int, error) {
	return treeDelegationCount(ctx, r.db, rootRunID)
}

func treeDelegationCount(ctx context.Context, q rowQuerier, rootRunID string) (int, error) {
	var count int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM delegations WHERE root_run_id = ?`, rootRunID).Scan(&count)
	return count, err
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
			LEFT JOIN sessions root_session ON root_session.id = session.parent_session_id
			JOIN jobs job ON job.run_id = run.id
			WHERE run.id = ? AND ? <> '' AND run.execution_attempt_id = ?
				AND run.execution_active = 1 AND run.status = 'running'
				AND job.status = 'in_progress' AND job.assignment_attempt_id = ?
				AND session.deletion_state = 'active'
				AND (root_session.id IS NULL OR root_session.deletion_state = 'active')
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
	var askedBy sql.NullString
	err := q.QueryRowContext(ctx, `
		SELECT d.id, d.parent_session_id, d.parent_run_id, d.child_session_id, d.child_run_id,
			d.profile_id, d.asked_by_delegation_id, d.root_run_id,
			d.depth, d.args_hash, run.status, d.egress_consent, d.handoff_state
		FROM delegations d JOIN agent_runs run ON run.id = COALESCE(d.result_run_id, d.child_run_id)
		WHERE d.parent_run_id = ? AND d.parent_tool_call_id = ?`, parentRunID, toolCallID,
	).Scan(&delegation.ID, &delegation.ParentSessionID, &delegation.ParentRunID, &delegation.ChildSessionID,
		&delegation.ChildRunID, &delegation.ProfileID, &askedBy, &delegation.RootRunID,
		&delegation.Depth, &delegation.ArgsHash, &delegation.State,
		&consent, &delegation.HandoffState)
	if errors.Is(err, sql.ErrNoRows) {
		return Delegation{}, false, nil
	}
	if err != nil {
		return Delegation{}, false, err
	}
	if askedBy.Valid {
		delegation.AskedByDelegationID = askedBy.String
	}
	delegation.State = displayedState(delegation.State, consent)
	return delegation, true, nil
}

// CreateDelegationInput is one admitted team.delegate or team.ask call, with
// the child the service resolved for it.
type CreateDelegationInput struct {
	ParentRunID         string
	AssignmentAttemptID string
	ToolCallID          string
	// ToolName is "team.delegate" (default when empty) or "team.ask".
	ToolName string
	ArgsHash string
	// Policy is the team tool policy the call was admitted under.
	Policy     string
	MaxPerRun  int
	MaxDepth   int
	MaxPerTree int
	// Profile is the specialist as the child will run, at the roster's
	// revision.
	Profile       AgentProfileSnapshot
	SkillPatterns []string
	// ModelProvider and Model are the child's route, as the service
	// validated it. ExternalAgent is set when the specialist targets a
	// configured remote ExternalAgent; such a task always starts waiting for
	// explicit per-task egress consent and cannot run without it.
	ModelProvider      string
	Model              string
	ExternalAgent      *ExternalAgentTarget
	FrozenCapabilities *ProviderCapabilityRecord
	SelectedTools      []string
	// ChildTeamRoster and ChildTeamContinuation are frozen onto the child job
	// when the child is a local specialist whose profile declares team.ask and
	// depth < MaxDepth. Empty for every other child.
	ChildTeamRoster       []TeamRosterEntry
	ChildTeamContinuation TeamContinuation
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
	toolName := input.ToolName
	if toolName == "" {
		toolName = "team.delegate"
	}
	maxDepth := input.MaxDepth
	if maxDepth <= 0 {
		maxDepth = backendegress.DefaultMaxDelegationDepth
	}
	maxPerTree := input.MaxPerTree
	if maxPerTree <= 0 {
		maxPerTree = max(backendegress.DefaultMaxDelegationsPerTree, input.MaxPerRun)
	}
	if active, err := pseudoServerDispatchActive(ctx, tx, "team", input.ParentRunID, toolName, input.Policy); err != nil {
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

	parentInfo, err := parentDelegationContextTx(ctx, tx, input.ParentRunID)
	if err != nil {
		return CreateDelegationResult{}, err
	}
	parentSessionID := parentInfo.RootSessionID
	rootRunID := parentInfo.RootRunID
	depth := 1
	askedByDelegationID := ""
	if toolName == "team.ask" {
		if !parentInfo.IsDelegation || parentInfo.IsRemote {
			return CreateDelegationResult{}, ErrDelegationPolicyChanged
		}
		if slices.Contains(parentInfo.AncestorProfileIDs, input.Profile.ProfileID) {
			return CreateDelegationResult{}, ErrDelegationCycleDetected
		}
		depth = parentInfo.Depth + 1
		if depth > maxDepth {
			return CreateDelegationResult{}, ErrDelegationDepthExceeded
		}
		askedByDelegationID = parentInfo.DelegationID
	} else if parentInfo.IsDelegation {
		return CreateDelegationResult{}, ErrDelegationPolicyChanged
	}
	if treeCount, err := treeDelegationCount(ctx, tx, rootRunID); err != nil {
		return CreateDelegationResult{}, err
	} else if treeCount >= maxPerTree {
		return CreateDelegationResult{}, ErrDelegationBudgetExceeded
	}
	var rootTraceID string
	if err := tx.QueryRowContext(ctx, `SELECT trace_id FROM agent_runs WHERE id = ?`, rootRunID).
		Scan(&rootTraceID); err != nil {
		return CreateDelegationResult{}, err
	}
	parentTaints, err := effectiveRunFlowTaintsTx(ctx, tx, input.ParentRunID)
	if err != nil {
		return CreateDelegationResult{}, err
	}
	brief := input.Brief
	if input.IncludeUserMessage && toolName == "team.delegate" {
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
	targetHasEgress := len(egressTools) > 0 || externalTarget != nil
	if toolName == "team.ask" && len(parentTaints) > 0 && targetHasEgress {
		return CreateDelegationResult{}, ErrDelegationFlowTaintBlocked
	}
	if parentInfo.RootExternalAgent && targetHasEgress {
		return CreateDelegationResult{}, ErrDelegationExternalLocalOnly
	}
	childTaints := slices.Clone(parentTaints)
	if len(handoffFiles) > 0 {
		childTaints = append(childTaints, backendegress.FlowTaintLocalSandboxFiles)
	}
	childTaints = normalizeFlowTaintLabels(childTaints)
	if childTaints == nil {
		childTaints = []string{}
	}
	childTaintsJSON, err := json.Marshal(childTaints)
	if err != nil {
		return CreateDelegationResult{}, err
	}
	needsConsent := targetHasEgress
	egressRequired := externalTarget != nil || (len(egressTools) > 0 && input.EgressRequired)
	consent, state := "", lifecycleQueued
	if needsConsent {
		consent, state = egressConsentPending, DelegationWaitingConsent
	}
	delegation := Delegation{
		ID:                  ids.New("dlg"),
		ParentSessionID:     parentSessionID,
		ParentRunID:         input.ParentRunID,
		ChildSessionID:      ids.New("sess"),
		ChildRunID:          ids.New("run"),
		ProfileID:           input.Profile.ProfileID,
		AskedByDelegationID: askedByDelegationID,
		RootRunID:           rootRunID,
		Depth:               depth,
		ArgsHash:            input.ArgsHash,
		State:               state,
		HandoffState:        handoffState,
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
	// Specialists at max depth or on a remote ExternalAgent cannot broker
	// team.ask; strip it fail-closed before freezing selectedTools.
	if externalTarget != nil || depth >= maxDepth || len(input.ChildTeamRoster) == 0 {
		childSelectedTools = slices.DeleteFunc(childSelectedTools, func(t string) bool { return t == TeamAskTool })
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
	if externalTarget == nil && depth < maxDepth && len(input.ChildTeamRoster) > 0 && slices.Contains(childSelectedTools, TeamAskTool) {
		childPayload["teamRoster"] = input.ChildTeamRoster
		// Freeze the specialist's own local non-team, non-egress continuation
		// tools so its continuation after peer asks never widens authority.
		contTools := make([]string, 0, len(childSelectedTools))
		for _, tool := range childSelectedTools {
			if tool == TeamAskTool || tool == TeamDelegateTool {
				continue
			}
			contTools = append(contTools, tool)
		}
		cont := input.ChildTeamContinuation
		cont.Tools = contTools
		childPayload["teamContinuation"] = cont
	}
	queuedEvent, err := insertQueuedRunTx(ctx, tx, queuedRun{
		runID: delegation.ChildRunID, sessionID: delegation.ChildSessionID, anchor: anchor,
		modelProvider: input.ModelProvider, model: input.Model,
		externalAgentName: externalAgentName, externalAgentHost: externalAgentHost,
		frozenCapabilities: input.FrozenCapabilities,
		payload:            childPayload,
	})
	if err != nil {
		return CreateDelegationResult{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO delegations (
			id, parent_session_id, parent_run_id, parent_tool_call_id, child_session_id, child_run_id,
			profile_id, profile_revision, args_hash, created_at, task,
			egress_tools_json, egress_consent, egress_required,
			handoff_files_json, handoff_state,
			asked_by_delegation_id, root_run_id, depth, taint_labels_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		delegation.ID, parentSessionID, input.ParentRunID, input.ToolCallID, delegation.ChildSessionID,
		delegation.ChildRunID, profile.ProfileID, profile.Revision, input.ArgsHash, anchor.CreatedAt, input.Task,
		string(egressToolsJSON), consent, egressRequired,
		string(handoffFilesJSON), handoffState,
		nullableText(askedByDelegationID), rootRunID, depth, string(childTaintsJSON)); err != nil {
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
	summary := "Asked " + title
	if askedByDelegationID != "" {
		summary = specialistName(parentInfo.Emoji, parentInfo.DisplayName) + " asked " + title
	}
	startedStepSummary := delegationStepSummary(DelegationRecord{
		State:        delegation.State,
		HandoffState: handoffState,
		HandoffFiles: handoffFiles,
		EgressTools:  egressTools,
		ExternalAgentID: func() string {
			if externalTarget != nil {
				return externalTarget.AgentID
			}
			return ""
		}(),
	})
	startedMap := map[string]any{
		"delegationId":   delegation.ID,
		"parentRunId":    input.ParentRunID,
		"rootRunId":      rootRunID,
		"childRunId":     delegation.ChildRunID,
		"activeRunId":    delegation.ChildRunID,
		"childSessionId": delegation.ChildSessionID,
		"profileId":      profile.ProfileID,
		"displayName":    profile.DisplayName,
		"emoji":          profile.Emoji,
		"state":          delegation.State,
		"summary":        summary,
		"stepSummary":    startedStepSummary,
		"traceId":        rootTraceID,
		"task":           input.Task,
		"selectedTools":  append([]string{}, childSelectedTools...),
		"handoffFiles":   append([]string{}, handoffFiles...),
		"handoffState":   handoffState,
		"toolCallCount":  0,
		"egressTools":    append([]string{}, egressTools...),
		"egressConsent":  consent,
		"egressRequired": egressRequired,
		"model":          input.Model,
		"depth":          depth,
	}
	if askedByDelegationID != "" {
		startedMap["askedByDelegationId"] = askedByDelegationID
		startedMap["askedByProfileId"] = parentInfo.ProfileID
		startedMap["askedByDisplayName"] = parentInfo.DisplayName
		startedMap["askedByEmoji"] = parentInfo.Emoji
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
	started, err := appendRunEventTx(ctx, tx, parentSessionID, rootRunID, rootTraceID,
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
	_, err := r.CompleteDelegationHandoffWithEvents(ctx, delegationID, childSessionID, childRunID, artifactIDs)
	return err
}

// CompleteDelegationHandoffWithEvents finalizes the child's handoff manifest
// rows, transitions handoff_state from 'pending' to 'ready', and appends a
// delegation.updated event on the parent stream so live viewers observe the
// ready handoff state immediately (AGT-003).
func (r *Repository) CompleteDelegationHandoffWithEvents(ctx context.Context, delegationID, childSessionID, childRunID string, artifactIDs []string) ([]Event, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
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
		return nil, ErrSessionDeleting
	}
	if err != nil {
		return nil, err
	}
	if parentState != "active" || childState != "active" {
		return nil, ErrSessionDeleting
	}
	finalizedAt := now()
	for _, artifactID := range artifactIDs {
		if _, err := tx.ExecContext(ctx, `
			UPDATE sandbox_artifacts
			SET state = ?, finalized_at = COALESCE(finalized_at, ?)
			WHERE id = ? AND session_id = ? AND run_id = ?`,
			SandboxArtifactStateReady, finalizedAt, artifactID, childSessionID, childRunID); err != nil {
			return nil, err
		}
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE delegations SET handoff_state = ? WHERE id = ? AND handoff_state = ?`,
		DelegationHandoffStateReady, delegationID, DelegationHandoffStatePending)
	if err != nil {
		return nil, err
	}
	var updatedEvents []Event
	if affected, err := res.RowsAffected(); err == nil && affected > 0 {
		updatedEvents, err = reportDelegationTx(ctx, tx, childRunID, finalizedAt)
		if err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return updatedEvents, nil
}

// MaxStaleHandoffBatch bounds how many stranded pending handoffs one sweep
// transaction fails, keeping write transactions short.
const MaxStaleHandoffBatch = 100

// StaleHandoffFailure identifies one stranded pending handoff failed by
// FailStalePendingDelegationHandoffs so the team service can record a
// content-free AUD-001 team.handoff.failed audit entry.
type StaleHandoffFailure struct {
	DelegationID string
	ParentRunID  string
	ChildRunID   string
	ProfileID    string
}

// StaleHandoffBatch reports what FailStalePendingDelegationHandoffs ended.
type StaleHandoffBatch struct {
	Failed             []string
	Failures           []StaleHandoffFailure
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
		SELECT d.id, d.parent_run_id, d.child_run_id, d.profile_id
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
	var items []StaleHandoffFailure
	for rows.Next() {
		var s StaleHandoffFailure
		if err := rows.Scan(&s.DelegationID, &s.ParentRunID, &s.ChildRunID, &s.ProfileID); err != nil {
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
			DelegationHandoffStateFailed, item.DelegationID, DelegationHandoffStatePending); err != nil {
			return StaleHandoffBatch{}, err
		}
		result, err := failRunTx(ctx, tx, FailRunInput{
			RunID:              item.ChildRunID,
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
		batch.Failed = append(batch.Failed, item.ChildRunID)
		batch.Failures = append(batch.Failures, item)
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
	continuesRunID     string
	unattended         bool
	frozenCapabilities *ProviderCapabilityRecord
	payload            map[string]any
}

// insertQueuedRunTx writes a queued general-assistant run anchored on its
// message, its job, and its queued event.
func insertQueuedRunTx(ctx context.Context, tx *sql.Tx, run queuedRun) (Event, error) {
	_, event, err := insertQueuedRunWithJobTx(ctx, tx, run)
	return event, err
}

func insertQueuedRunWithJobTx(ctx context.Context, tx *sql.Tx, run queuedRun) (string, Event, error) {
	createdAtNanos, err := persisttime.ParseCanonical(run.anchor.CreatedAt)
	if err != nil {
		return "", Event{}, err
	}
	frozenCapabilitiesJSON, err := marshalProviderCapabilitiesJSON(run.frozenCapabilities)
	if err != nil {
		return "", Event{}, err
	}
	traceID := ids.New("trace")
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO agent_runs (id, session_id, user_message_id, assistant_message_id, agent_id, trace_id, status,
			model_provider, model_name, external_agent_name, external_agent_host, created_at, state_version,
			state_updated_at, outcome_reason, assistant_content_sha256, queued_since_ns, continues_run_id, frozen_capabilities_json)
		VALUES (?, ?, ?, ?, 'general_assistant', ?, 'queued', ?, ?, ?, ?, ?, 1, ?, 'none', ?, ?, ?, ?)`,
		run.runID, run.sessionID, run.anchor.MessageID, run.anchor.PlaceholderID, traceID,
		run.modelProvider, run.model, run.externalAgentName, run.externalAgentHost,
		run.anchor.CreatedAt, run.anchor.CreatedAt,
		emptyAssistantContentSHA256, createdAtNanos.UnixNano(), nullableText(run.continuesRunID), frozenCapabilitiesJSON); err != nil {
		return "", Event{}, err
	}
	queuedRow, err := readRunRow(ctx, tx, run.runID)
	if err != nil {
		return "", Event{}, err
	}
	if err := validateRunCorrelationLink(queuedRow.link()); err != nil {
		return "", Event{}, err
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
	if run.frozenCapabilities != nil {
		payload["frozenCapabilities"] = run.frozenCapabilities
	}
	for key, value := range run.payload {
		payload[key] = value
	}
	jobPayload, err := json.Marshal(payload)
	if err != nil {
		return "", Event{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO jobs (id, run_id, agent_id, status, payload_json, unattended, created_at, created_at_ns)
		VALUES (?, ?, 'general_assistant', 'pending', ?, ?, ?, ?)`,
		jobID, run.runID, string(jobPayload), boolToInt(run.unattended), run.anchor.CreatedAt, run.anchor.created.UnixNano()); err != nil {
		return "", Event{}, err
	}
	queuedPayload, err := marshalRunStatePayload(map[string]any{
		"runId": run.runID, "jobId": jobID, "status": "queued", "agentId": "general_assistant",
	}, queuedRow.state())
	if err != nil {
		return "", Event{}, err
	}
	queuedEvent, err := appendRunEventTx(ctx, tx, run.sessionID, run.runID, traceID, "agent.run.queued", queuedPayload, run.anchor.CreatedAt)
	if err != nil {
		return "", Event{}, err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE messages SET event_sequence = ? WHERE id IN (?, ?)`,
		queuedEvent.Sequence, run.anchor.MessageID, run.anchor.PlaceholderID,
	); err != nil {
		return "", Event{}, err
	}
	return jobID, queuedEvent, nil
}
