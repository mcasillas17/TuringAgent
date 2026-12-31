package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/skillfiles"
)

const (
	SkillProposalKindCandidate   = "candidate"
	SkillProposalKindImprovement = "improvement"

	SkillProposalStatusPending    = "pending"
	SkillProposalStatusInstalled  = "installed"
	SkillProposalStatusDiscarded  = "discarded"
	SkillProposalStatusRolledBack = "rolled_back"
	SkillProposalStatusWithdrawn  = "withdrawn"

	MaxSkillProposalsPerRun         = 3
	MaxSkillProposalRationaleRunes  = 1024
	MaxSkillProposalEvidenceRunes   = 1024
	MaxSkillProposalSourceMessages  = 16
	MaxSkillProposalExamples        = 8
	MaxSkillProposalExampleRunes    = 512
	MaxSkillProposalExamplesBytes   = 16384
	MaxSkillProposalReferenceCount  = 16
	MaxSkillProposalRepeatedRunHint = 10000
)

var (
	ErrSkillProposalNotFound        = errors.New("skill proposal not found")
	ErrSkillProposalNotPending      = errors.New("skill proposal is no longer pending")
	ErrSkillProposalNotInstalled    = errors.New("skill proposal is not installed or has no rollback snapshot")
	ErrSkillProposalCapReached      = errors.New("run has reached the maximum number of skill proposals")
	ErrSkillProposalBaseMismatch    = errors.New("base_revision_sha256 does not match the currently installed SKILL.md")
	ErrSkillAlreadyExists           = errors.New("skill already exists; use skills.propose_improvement to propose revisions")
	ErrSkillProposalNoChange        = errors.New("proposed skill content is identical to the currently installed bundle")
	ErrSkillProposalInvalidEvidence = errors.New("source_message_ids must belong to the current conversation")
	ErrSkillProposalInvalidInput    = errors.New("invalid skill proposal input")
)

type SkillRegressionExample struct {
	Input            string `json:"input"`
	ExpectedBehavior string `json:"expectedBehavior"`
	ObservedIssue    string `json:"observedIssue"`
}

type SkillProposal struct {
	ProposalID           string
	Kind                 string
	Status               string
	SkillID              string
	ImportID             string
	BundleHash           string
	BaseRevisionSHA256   string
	BaseBundleHash       string
	SourceSessionID      string
	SourceSessionTitle   string
	SourceRunID          string
	SourceToolCallID     string
	SourceMessageIDs     []string
	Rationale            string
	EvidenceSummary      string
	RepeatedWorkflowRuns int
	RegressionExamples   []SkillRegressionExample
	CapabilityChanged    bool
	AddedRequires        []string
	RemovedRequires      []string
	RollbackID           string
	CreatedAt            string
	CreatedAtNs          int64
	UpdatedAt            string
	ResolvedAt           string
	Staged               *skillfiles.StagedImport
	BaseSkillMD          string
	ProposedSkillMD      string
}

type CreateSkillProposalInput struct {
	Kind                 string
	SkillID              string
	SkillMD              string
	References           map[string]string
	BaseRevisionSHA256   string
	SourceSessionID      string
	SourceRunID          string
	SourceToolCallID     string
	SourceMessageIDs     []string
	Rationale            string
	EvidenceSummary      string
	RepeatedWorkflowRuns int
	RegressionExamples   []SkillRegressionExample
}

// InspectInstalledSkillBundle exposes the confined installed bundle state and
// hashes for a skill ID.
func (r *Repository) InspectInstalledSkillBundle(skillID string) (bool, string, string, map[string][]byte, error) {
	if r.skillStore == nil {
		return false, "", "", nil, nil
	}
	return r.skillStore.InspectInstalledBundle(skillID)
}

// CreateSkillProposal validates a model-proposed skill candidate (SKL-003) or
// improvement proposal (SKL-004), stages its bundle strictly into SKL-002
// quarantine (never active skills/), and records durable provenance in SQLite.
// Returns replayed=true when (SourceRunID, SourceToolCallID) already created a
// proposal.
func (r *Repository) CreateSkillProposal(ctx context.Context, input CreateSkillProposalInput) (SkillProposal, bool, error) {
	if r.skillStore == nil {
		return SkillProposal{}, false, skillfiles.ErrSkillsRootReadOnly
	}
	if input.Kind != SkillProposalKindCandidate && input.Kind != SkillProposalKindImprovement {
		return SkillProposal{}, false, fmt.Errorf("%w: unsupported proposal kind", ErrSkillProposalInvalidInput)
	}
	if strings.TrimSpace(input.SourceSessionID) == "" {
		return SkillProposal{}, false, fmt.Errorf("%w: source_session_id is required", ErrSkillProposalInvalidInput)
	}
	if _, _, err := skillfiles.ValidateSkillID(input.SkillID); err != nil {
		return SkillProposal{}, false, err
	}
	if strings.TrimSpace(input.SkillMD) == "" || !utf8.ValidString(input.SkillMD) {
		return SkillProposal{}, false, fmt.Errorf("%w: SKILL.md content must be non-empty UTF-8", ErrSkillProposalInvalidInput)
	}
	rationale := strings.TrimSpace(input.Rationale)
	if rationale == "" || len([]rune(rationale)) > MaxSkillProposalRationaleRunes {
		return SkillProposal{}, false, fmt.Errorf("%w: rationale is required and must be <= %d characters", ErrSkillProposalInvalidInput, MaxSkillProposalRationaleRunes)
	}
	evidence := strings.TrimSpace(input.EvidenceSummary)
	if len([]rune(evidence)) > MaxSkillProposalEvidenceRunes {
		return SkillProposal{}, false, fmt.Errorf("%w: evidence_summary must be <= %d characters", ErrSkillProposalInvalidInput, MaxSkillProposalEvidenceRunes)
	}
	if input.Kind == SkillProposalKindImprovement && evidence == "" {
		return SkillProposal{}, false, fmt.Errorf("%w: usage_evidence is required for improvement proposals", ErrSkillProposalInvalidInput)
	}
	if input.RepeatedWorkflowRuns < 0 || input.RepeatedWorkflowRuns > MaxSkillProposalRepeatedRunHint {
		return SkillProposal{}, false, fmt.Errorf("%w: repeated_workflow_runs out of range", ErrSkillProposalInvalidInput)
	}
	examples, err := validateRegressionExamples(input.RegressionExamples)
	if err != nil {
		return SkillProposal{}, false, err
	}
	if len(input.References) > MaxSkillProposalReferenceCount {
		return SkillProposal{}, false, fmt.Errorf("%w: at most %d reference files may be proposed", ErrSkillProposalInvalidInput, MaxSkillProposalReferenceCount)
	}

	// Idempotent replay on (source_run_id, source_tool_call_id).
	if input.SourceRunID != "" && input.SourceToolCallID != "" {
		if existing, found, err := r.findSkillProposalByRunToolCall(ctx, input.SourceRunID, input.SourceToolCallID); err != nil {
			return SkillProposal{}, false, err
		} else if found {
			return existing, true, nil
		}
	}

	// Verify per-run cap and source_message_ids provenance in SQLite before touching quarantine.
	sourceMsgIDs, err := r.validateProposalProvenance(ctx, input.SourceSessionID, input.SourceRunID, input.SourceMessageIDs)
	if err != nil {
		return SkillProposal{}, false, err
	}

	exists, installedBundleHash, installedSkillMDHash, installedFiles, err := r.skillStore.InspectInstalledBundle(input.SkillID)
	if err != nil {
		return SkillProposal{}, false, err
	}
	var (
		baseRevisionSHA string
		baseBundleHash  string
		origin          string
		bundleFiles     []skillfiles.BundleFile
	)
	switch input.Kind {
	case SkillProposalKindCandidate:
		if exists {
			return SkillProposal{}, false, ErrSkillAlreadyExists
		}
		origin = "self_authored"
		bundleFiles, err = buildProposedBundleFiles(nil, input.SkillMD, input.References)
		if err != nil {
			return SkillProposal{}, false, err
		}
	case SkillProposalKindImprovement:
		if !exists {
			return SkillProposal{}, false, ErrSkillNotFound
		}
		wantBase := strings.ToLower(strings.TrimSpace(input.BaseRevisionSHA256))
		if len(wantBase) != 64 || wantBase != installedSkillMDHash {
			return SkillProposal{}, false, ErrSkillProposalBaseMismatch
		}
		baseRevisionSHA = wantBase
		baseBundleHash = installedBundleHash
		origin = "improvement_proposal"
		bundleFiles, err = buildProposedBundleFiles(installedFiles, input.SkillMD, input.References)
		if err != nil {
			return SkillProposal{}, false, err
		}
	}

	staged, err := r.skillStore.StageImport(input.SkillID, bundleFiles, "", baseBundleHash, origin)
	if err != nil {
		return SkillProposal{}, false, err
	}
	discardIfCreated := func() {
		if staged.CreatedNew {
			_, _ = r.skillStore.DiscardStaged(staged.ImportID)
		}
	}
	if staged.IdempotentNoChange {
		return SkillProposal{}, false, ErrSkillProposalNoChange
	}
	if len(staged.Preview.UnsupportedContent) > 0 {
		discardIfCreated()
		return SkillProposal{}, false, fmt.Errorf("%w: proposed skill must not include executable or script files", skillfiles.ErrSkillInvalidBundle)
	}

	// If an identical pending proposal for this exact import_id already exists,
	// return it idempotently rather than failing on UNIQUE(import_id).
	if existing, found, err := r.findPendingSkillProposalByImportID(ctx, staged.ImportID); err != nil {
		return SkillProposal{}, false, err
	} else if found {
		return existing, true, nil
	}

	proposalID := ids.New("sklprop_")
	createdTime := time.Now().UTC()
	createdAt := FormatTimestamp(createdTime)
	createdAtNs := createdTime.UnixNano()

	addedRequires := append([]string(nil), staged.Diff.AddedRequires...)
	removedRequires := append([]string(nil), staged.Diff.RemovedRequires...)
	capabilityChanged := len(addedRequires) > 0 || len(removedRequires) > 0

	msgIDsJSON, err := json.Marshal(nonNilStrings(sourceMsgIDs))
	if err != nil {
		discardIfCreated()
		return SkillProposal{}, false, err
	}
	examplesJSON, err := json.Marshal(nonNilExamples(examples))
	if err != nil {
		discardIfCreated()
		return SkillProposal{}, false, err
	}
	addedJSON, err := json.Marshal(nonNilStrings(addedRequires))
	if err != nil {
		discardIfCreated()
		return SkillProposal{}, false, err
	}
	removedJSON, err := json.Marshal(nonNilStrings(removedRequires))
	if err != nil {
		discardIfCreated()
		return SkillProposal{}, false, err
	}

	detached := context.WithoutCancel(ctx)
	tx, err := r.db.BeginTx(detached, nil)
	if err != nil {
		discardIfCreated()
		return SkillProposal{}, false, err
	}
	txClosed := false
	rollbackAndDiscard := func() {
		if !txClosed {
			_ = tx.Rollback()
			txClosed = true
		}
		// Always release the SQLite connection BEFORE touching skillStore.mu
		// so lock order stays strictly skillStore.mu -> DB (never inverted).
		discardIfCreated()
	}
	defer func() {
		if !txClosed {
			_ = tx.Rollback()
		}
	}()

	res, err := tx.ExecContext(detached, `
		INSERT INTO skill_proposals (
			id, proposal_kind, skill_id, import_id, bundle_hash,
			base_revision_sha256, base_bundle_hash,
			source_session_id, source_run_id, source_tool_call_id, source_message_ids_json,
			rationale, evidence_summary, repeated_workflow_runs, regression_examples_json,
			capability_changed, added_requires_json, removed_requires_json,
			status, rollback_id, created_at, created_at_ns, updated_at, resolved_at
		)
		SELECT
			?, ?, ?, ?, ?,
			?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?,
			'pending', '', ?, ?, ?, NULL
		WHERE EXISTS (
			SELECT 1 FROM sessions
			WHERE id = ? AND deletion_state = 'active' AND kind = 'chat'
		)
	`,
		proposalID, input.Kind, input.SkillID, staged.ImportID, staged.BundleHash,
		baseRevisionSHA, baseBundleHash,
		input.SourceSessionID, input.SourceRunID, input.SourceToolCallID, string(msgIDsJSON),
		rationale, evidence, input.RepeatedWorkflowRuns, string(examplesJSON),
		boolToInt(capabilityChanged), string(addedJSON), string(removedJSON),
		createdAt, createdAtNs, createdAt,
		input.SourceSessionID,
	)
	if err != nil {
		rollbackAndDiscard()
		// A concurrent identical proposal may have won UNIQUE(import_id) or
		// UNIQUE(source_run_id, source_tool_call_id); return it idempotently.
		if existing, found, lookupErr := r.findPendingSkillProposalByImportID(detached, staged.ImportID); lookupErr == nil && found {
			return existing, true, nil
		}
		return SkillProposal{}, false, err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		rollbackAndDiscard()
		return SkillProposal{}, false, ErrSessionDeleting
	}

	auditPayload, err := json.Marshal(map[string]any{
		"proposalId":        proposalID,
		"importId":          staged.ImportID,
		"skillId":           input.SkillID,
		"kind":              input.Kind,
		"bundleHash":        staged.BundleHash,
		"capabilityChanged": capabilityChanged,
	})
	if err != nil {
		rollbackAndDiscard()
		return SkillProposal{}, false, err
	}
	if err := recordAuditTx(detached, tx, input.SourceRunID, "runtime", input.SourceRunID, "skill.proposal.created", input.SkillID, string(auditPayload)); err != nil {
		rollbackAndDiscard()
		return SkillProposal{}, false, err
	}
	if err := tx.Commit(); err != nil {
		rollbackAndDiscard()
		return SkillProposal{}, false, err
	}
	txClosed = true
	created, err := r.GetSkillProposal(detached, proposalID)
	return created, false, err
}

// ListSkillProposals lists durable skill proposal summaries filtered optionally
// by status and exact skill_id, newest first. Live quarantine bundles and
// side-by-side diffs are loaded on demand by GetSkillProposal, avoiding large
// list payloads and never acquiring skillStore.mu while holding the SQLite
// connection open.
func (r *Repository) ListSkillProposals(ctx context.Context, statusFilter, skillIDFilter string) ([]SkillProposal, error) {
	var where []string
	var args []any
	if statusFilter != "" {
		where = append(where, `p.status = ?`)
		args = append(args, statusFilter)
	}
	if skillIDFilter != "" {
		where = append(where, `p.skill_id = ?`)
		args = append(args, skillIDFilter)
	}
	query := skillProposalSelectSQL
	if len(where) > 0 {
		query += ` WHERE ` + strings.Join(where, ` AND `)
	}
	query += ` ORDER BY p.created_at_ns DESC, p.id ASC LIMIT 128`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	var out []SkillProposal
	for rows.Next() {
		prop, scanErr := scanSkillProposal(rows)
		if scanErr != nil {
			_ = rows.Close()
			return nil, scanErr
		}
		out = append(out, prop)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	// Rows (and the single DB connection) are now completely closed before
	// checking rollback snapshot presence under skillStore.mu.
	if r.skillStore != nil {
		for i := range out {
			if out[i].RollbackID != "" && !r.skillStore.HasRollback(out[i].RollbackID) {
				out[i].RollbackID = ""
			}
		}
	}
	return out, nil
}

// GetSkillProposal reads one skill proposal by ID and hydrates live quarantine
// review data (diff, findings, raw base & proposed SKILL.md) after releasing
// the SQLite connection.
func (r *Repository) GetSkillProposal(ctx context.Context, proposalID string) (SkillProposal, error) {
	row := r.db.QueryRowContext(ctx, skillProposalSelectSQL+` WHERE p.id = ?`, proposalID)
	prop, err := scanSkillProposal(row)
	if errors.Is(err, sql.ErrNoRows) {
		return SkillProposal{}, ErrSkillProposalNotFound
	}
	if err != nil {
		return SkillProposal{}, err
	}
	r.hydrateSkillProposal(&prop)
	return prop, nil
}

// RunSkillSnapshotAllows reports whether skillID was present and non-withheld
// in runID's frozen queued job skill snapshot.
func (r *Repository) RunSkillSnapshotAllows(ctx context.Context, runID, skillID string) (bool, error) {
	var payloadJSON string
	err := r.db.QueryRowContext(ctx, `
		SELECT payload_json FROM jobs WHERE run_id = ? ORDER BY attempt DESC LIMIT 1
	`, runID).Scan(&payloadJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var payload struct {
		Skills []SkillSnapshot `json:"skills"`
	}
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		return false, nil
	}
	for _, snap := range payload.Skills {
		if snap.SkillID == skillID && !snap.Withheld {
			return true, nil
		}
	}
	return false, nil
}

// AcceptSkillProposal installs a pending self-authored skill candidate or
// improvement proposal through SKL-002's quarantine install path (always
// disabled, zero granted capabilities, reversible rollback snapshot).
func (r *Repository) AcceptSkillProposal(ctx context.Context, proposalID, expectedBundleHash string) (SkillProposal, Skill, string, bool, error) {
	prop, err := r.GetSkillProposal(ctx, proposalID)
	if err != nil {
		return SkillProposal{}, Skill{}, "", false, err
	}
	if prop.Status != SkillProposalStatusPending {
		return SkillProposal{}, Skill{}, "", false, ErrSkillProposalNotPending
	}
	if strings.TrimSpace(expectedBundleHash) == "" || prop.BundleHash != expectedBundleHash {
		return SkillProposal{}, Skill{}, "", false, skillfiles.ErrSkillStaleContent
	}
	if prop.Kind == SkillProposalKindImprovement {
		exists, _, currentSkillMDHash, _, inspectErr := r.InspectInstalledSkillBundle(prop.SkillID)
		if inspectErr != nil {
			return SkillProposal{}, Skill{}, "", false, inspectErr
		}
		if !exists || currentSkillMDHash != prop.BaseRevisionSHA256 {
			return SkillProposal{}, Skill{}, "", false, ErrSkillProposalBaseMismatch
		}
	}

	installedSkill, rollbackID, _, err := r.InstallStagedSkill(ctx, prop.ImportID, expectedBundleHash)
	if err != nil {
		return SkillProposal{}, Skill{}, "", false, err
	}
	requiresRegrant := prop.CapabilityChanged || len(installedSkill.MissingCapabilities) > 0
	if payload, mErr := json.Marshal(map[string]any{
		"proposalId":        prop.ProposalID,
		"importId":          prop.ImportID,
		"skillId":           prop.SkillID,
		"kind":              prop.Kind,
		"rollbackId":        rollbackID,
		"capabilityChanged": prop.CapabilityChanged,
	}); mErr == nil {
		_ = r.recordSkillAudit(ctx, "skill.proposal.accepted", prop.SkillID, string(payload))
	}
	updated, err := r.GetSkillProposal(context.WithoutCancel(ctx), proposalID)
	return updated, installedSkill, rollbackID, requiresRegrant, err
}

// RejectSkillProposal discards a pending skill proposal and removes its
// quarantined bundle without touching active skills/.
func (r *Repository) RejectSkillProposal(ctx context.Context, proposalID string) (SkillProposal, error) {
	prop, err := r.GetSkillProposal(ctx, proposalID)
	if err != nil {
		return SkillProposal{}, err
	}
	if prop.Status != SkillProposalStatusPending {
		return SkillProposal{}, ErrSkillProposalNotPending
	}
	if r.skillStore != nil {
		if _, discardErr := r.skillStore.DiscardStaged(prop.ImportID); discardErr != nil && !errors.Is(discardErr, skillfiles.ErrSkillStagedNotFound) {
			return SkillProposal{}, discardErr
		}
	}
	detached := context.WithoutCancel(ctx)
	tx, err := r.db.BeginTx(detached, nil)
	if err != nil {
		return SkillProposal{}, err
	}
	defer func() { _ = tx.Rollback() }()

	stamp := now()
	res, err := tx.ExecContext(detached, `
		UPDATE skill_proposals
		SET status = 'discarded', resolved_at = ?, updated_at = ?
		WHERE id = ? AND status = 'pending'
	`, stamp, stamp, proposalID)
	if err != nil {
		return SkillProposal{}, err
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return SkillProposal{}, ErrSkillProposalNotPending
	}
	payload, err := json.Marshal(map[string]any{
		"proposalId": prop.ProposalID,
		"importId":   prop.ImportID,
		"skillId":    prop.SkillID,
		"kind":       prop.Kind,
	})
	if err != nil {
		return SkillProposal{}, err
	}
	if err := recordAuditTx(detached, tx, "", "client", "", "skill.proposal.rejected", prop.SkillID, string(payload)); err != nil {
		return SkillProposal{}, err
	}
	if err := tx.Commit(); err != nil {
		return SkillProposal{}, err
	}
	return r.GetSkillProposal(detached, proposalID)
}

// RollbackSkillProposal reverses an installed skill proposal to its preimage
// revision (or removes a newly installed candidate) via SKL-002's rollback
// snapshot, preserving the fail-closed disabled + zero-grants invariant.
func (r *Repository) RollbackSkillProposal(ctx context.Context, proposalID, expectedCurrentBundleHash string) (SkillProposal, Skill, bool, error) {
	prop, err := r.GetSkillProposal(ctx, proposalID)
	if err != nil {
		return SkillProposal{}, Skill{}, false, err
	}
	if prop.Status != SkillProposalStatusInstalled || prop.RollbackID == "" {
		return SkillProposal{}, Skill{}, false, ErrSkillProposalNotInstalled
	}
	wantHash := strings.TrimSpace(expectedCurrentBundleHash)
	if wantHash == "" {
		wantHash = prop.BundleHash
	}
	skill, removed, err := r.RollbackSkillInstall(ctx, prop.RollbackID, wantHash)
	if err != nil {
		return SkillProposal{}, Skill{}, false, err
	}
	if payload, mErr := json.Marshal(map[string]any{
		"proposalId": prop.ProposalID,
		"rollbackId": prop.RollbackID,
		"skillId":    prop.SkillID,
		"removed":    removed,
	}); mErr == nil {
		_ = r.recordSkillAudit(ctx, "skill.proposal.rolled_back", prop.SkillID, string(payload))
	}
	updated, err := r.GetSkillProposal(context.WithoutCancel(ctx), proposalID)
	return updated, skill, removed, err
}

const skillProposalSelectSQL = `
	SELECT p.id, p.proposal_kind, p.status, p.skill_id, p.import_id, p.bundle_hash,
		p.base_revision_sha256, p.base_bundle_hash,
		COALESCE(p.source_session_id, ''), COALESCE(s.title, ''),
		p.source_run_id, p.source_tool_call_id, p.source_message_ids_json,
		p.rationale, p.evidence_summary, p.repeated_workflow_runs, p.regression_examples_json,
		p.capability_changed, p.added_requires_json, p.removed_requires_json,
		p.rollback_id, p.created_at, p.created_at_ns, p.updated_at, COALESCE(p.resolved_at, '')
	FROM skill_proposals p
	LEFT JOIN sessions s ON s.id = p.source_session_id AND s.deletion_state = 'active'`

type skillProposalScanner interface {
	Scan(dest ...any) error
}

func scanSkillProposal(row skillProposalScanner) (SkillProposal, error) {
	var (
		prop           SkillProposal
		msgIDsJSON     string
		examplesJSON   string
		capChanged     int
		addedReqJSON   string
		removedReqJSON string
	)
	if err := row.Scan(
		&prop.ProposalID, &prop.Kind, &prop.Status, &prop.SkillID, &prop.ImportID, &prop.BundleHash,
		&prop.BaseRevisionSHA256, &prop.BaseBundleHash,
		&prop.SourceSessionID, &prop.SourceSessionTitle,
		&prop.SourceRunID, &prop.SourceToolCallID, &msgIDsJSON,
		&prop.Rationale, &prop.EvidenceSummary, &prop.RepeatedWorkflowRuns, &examplesJSON,
		&capChanged, &addedReqJSON, &removedReqJSON,
		&prop.RollbackID, &prop.CreatedAt, &prop.CreatedAtNs, &prop.UpdatedAt, &prop.ResolvedAt,
	); err != nil {
		return SkillProposal{}, err
	}
	prop.CapabilityChanged = capChanged != 0
	_ = json.Unmarshal([]byte(msgIDsJSON), &prop.SourceMessageIDs)
	_ = json.Unmarshal([]byte(examplesJSON), &prop.RegressionExamples)
	_ = json.Unmarshal([]byte(addedReqJSON), &prop.AddedRequires)
	_ = json.Unmarshal([]byte(removedReqJSON), &prop.RemovedRequires)
	return prop, nil
}

func (r *Repository) hydrateSkillProposal(prop *SkillProposal) {
	if r.skillStore == nil {
		return
	}
	if prop.RollbackID != "" && !r.skillStore.HasRollback(prop.RollbackID) {
		prop.RollbackID = ""
	}
	if prop.Status != SkillProposalStatusPending {
		return
	}
	staged, baseMD, proposedMD, err := r.skillStore.GetStagedImport(prop.ImportID)
	if err != nil {
		return
	}
	prop.Staged = &staged
	prop.BaseSkillMD = baseMD
	prop.ProposedSkillMD = proposedMD
}

func (r *Repository) findSkillProposalByRunToolCall(ctx context.Context, runID, toolCallID string) (SkillProposal, bool, error) {
	row := r.db.QueryRowContext(ctx, skillProposalSelectSQL+` WHERE p.source_run_id = ? AND p.source_tool_call_id = ?`, runID, toolCallID)
	prop, err := scanSkillProposal(row)
	if errors.Is(err, sql.ErrNoRows) {
		return SkillProposal{}, false, nil
	}
	if err != nil {
		return SkillProposal{}, false, err
	}
	r.hydrateSkillProposal(&prop)
	return prop, true, nil
}

func (r *Repository) findPendingSkillProposalByImportID(ctx context.Context, importID string) (SkillProposal, bool, error) {
	row := r.db.QueryRowContext(ctx, skillProposalSelectSQL+` WHERE p.import_id = ? AND p.status = 'pending'`, importID)
	prop, err := scanSkillProposal(row)
	if errors.Is(err, sql.ErrNoRows) {
		return SkillProposal{}, false, nil
	}
	if err != nil {
		return SkillProposal{}, false, err
	}
	r.hydrateSkillProposal(&prop)
	return prop, true, nil
}

func (r *Repository) validateProposalProvenance(ctx context.Context, sessionID, runID string, rawMessageIDs []string) ([]string, error) {
	if runID != "" {
		var count int
		if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM skill_proposals WHERE source_run_id = ?`, runID).Scan(&count); err != nil {
			return nil, err
		}
		if count >= MaxSkillProposalsPerRun {
			return nil, ErrSkillProposalCapReached
		}
	}
	if len(rawMessageIDs) == 0 {
		return nil, nil
	}
	if len(rawMessageIDs) > MaxSkillProposalSourceMessages {
		return nil, fmt.Errorf("%w: at most %d source_message_ids allowed", ErrSkillProposalInvalidInput, MaxSkillProposalSourceMessages)
	}
	if sessionID == "" {
		return nil, ErrSkillProposalInvalidEvidence
	}
	cleaned := make([]string, 0, len(rawMessageIDs))
	for _, id := range rawMessageIDs {
		trimmed := strings.TrimSpace(id)
		if trimmed == "" || slices.Contains(cleaned, trimmed) {
			continue
		}
		var belongs bool
		if err := r.db.QueryRowContext(ctx, `
			SELECT EXISTS(SELECT 1 FROM messages WHERE id = ? AND session_id = ?)
		`, trimmed, sessionID).Scan(&belongs); err != nil {
			return nil, err
		}
		if !belongs {
			return nil, ErrSkillProposalInvalidEvidence
		}
		cleaned = append(cleaned, trimmed)
	}
	return cleaned, nil
}

func validateRegressionExamples(raw []SkillRegressionExample) ([]SkillRegressionExample, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	if len(raw) > MaxSkillProposalExamples {
		return nil, fmt.Errorf("%w: at most %d regression_examples allowed", ErrSkillProposalInvalidInput, MaxSkillProposalExamples)
	}
	out := make([]SkillRegressionExample, 0, len(raw))
	for _, ex := range raw {
		in := strings.TrimSpace(ex.Input)
		exp := strings.TrimSpace(ex.ExpectedBehavior)
		obs := strings.TrimSpace(ex.ObservedIssue)
		if in == "" || exp == "" {
			return nil, fmt.Errorf("%w: regression example requires non-empty input and expected_behavior", ErrSkillProposalInvalidInput)
		}
		if len([]rune(in)) > MaxSkillProposalExampleRunes ||
			len([]rune(exp)) > MaxSkillProposalExampleRunes ||
			len([]rune(obs)) > MaxSkillProposalExampleRunes {
			return nil, fmt.Errorf("%w: regression example fields must be <= %d characters", ErrSkillProposalInvalidInput, MaxSkillProposalExampleRunes)
		}
		out = append(out, SkillRegressionExample{
			Input:            in,
			ExpectedBehavior: exp,
			ObservedIssue:    obs,
		})
	}
	encoded, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	if len(encoded) > MaxSkillProposalExamplesBytes {
		return nil, fmt.Errorf("%w: regression_examples JSON exceeds %d bytes", ErrSkillProposalInvalidInput, MaxSkillProposalExamplesBytes)
	}
	return out, nil
}

func buildProposedBundleFiles(existing map[string][]byte, proposedSkillMD string, updatedReferences map[string]string) ([]skillfiles.BundleFile, error) {
	merged := make(map[string][]byte, len(existing)+len(updatedReferences)+1)
	for relPath, content := range existing {
		if relPath == "SKILL.md" {
			continue
		}
		if !strings.HasPrefix(relPath, "references/") {
			continue
		}
		merged[relPath] = append([]byte(nil), content...)
	}
	for relPath, content := range updatedReferences {
		if relPath == "SKILL.md" || !strings.HasPrefix(relPath, "references/") {
			return nil, fmt.Errorf("%w: proposed references may only contain paths under references/", skillfiles.ErrSkillInvalidBundle)
		}
		merged[relPath] = []byte(content)
	}
	merged["SKILL.md"] = []byte(proposedSkillMD)
	files := make([]skillfiles.BundleFile, 0, len(merged))
	for relPath, content := range merged {
		files = append(files, skillfiles.BundleFile{Path: relPath, Content: content})
	}
	return files, nil
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func nonNilExamples(values []SkillRegressionExample) []SkillRegressionExample {
	if values == nil {
		return []SkillRegressionExample{}
	}
	return values
}
