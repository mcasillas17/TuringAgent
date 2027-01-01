package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/xtools"
)

const (
	XToolServerName             = "xtools"
	XToolStatusPendingReview    = "pending_review"
	XToolStatusApproved         = "approved"
	XToolStatusRejected         = "rejected"
	XToolOriginUser             = "user"
	XToolOriginModel            = "model"
	XToolRevisionActionApproved = "approved"
	XToolRevisionActionRollback = "rolled_back"
	MaxXToolCandidates          = 128
)

var (
	ErrXToolCandidateNotFound  = errors.New("tool candidate not found")
	ErrXToolCandidateNameTaken = errors.New("a tool candidate with that name already exists")
	ErrXToolCandidateLimit     = errors.New("maximum number of custom tool candidates reached")
	ErrXToolHashMismatch       = errors.New("source_sha256 does not match the current candidate revision")
	ErrXToolNotApproved        = errors.New("tool candidate must be approved at its current source_sha256 before enabling")
	ErrXToolRevisionNotFound   = errors.New("tool candidate revision not found")
	ErrXToolRollbackNoOp       = errors.New("tool candidate is already approved at the requested revision")
)

type XToolCandidate struct {
	CandidateID             string
	Name                    string
	DisplayName             string
	Description             string
	Runtime                 string
	InputSchemaJSON         string
	SourceCode              string
	SourceSHA256            string
	DeclaredEnv             []string
	TimeoutMS               int
	MaxOutputBytes          int
	ScanFindings            []xtools.ScanFinding
	Status                  string
	Enabled                 bool
	ApprovedSourceSHA256    string
	ApprovedAt              sql.NullString
	RejectedAt              sql.NullString
	RejectionReason         string
	Origin                  string
	ProposedBySessionID     sql.NullString
	ProposedByRunID         sql.NullString
	PreviousSourceCode      string
	PreviousSourceSHA256    string
	CreatedAt               string
	CreatedAtNS             int64
	UpdatedAt               string
	LastTestSourceSHA256    string
	LastTestPassed          bool
	LastTestPassedCount     int
	LastTestFailedCount     int
	LastTestExitCode        int
	LastTestDurationMS      int64
	LastTestOutputPreview   string
	LastTestSandboxMode     string
	LastTestNetworkIsolated bool
	LastTestAt              sql.NullString
	RevisionCount           int
}

type XToolRevision struct {
	RevisionID               string
	CandidateID              string
	RevisionNumber           int
	SourceSHA256             string
	ManifestJSON             string
	DisplayName              string
	Description              string
	Runtime                  string
	InputSchemaJSON          string
	SourceCode               string
	DeclaredEnv              []string
	TimeoutMS                int
	MaxOutputBytes           int
	ScanFindings             []xtools.ScanFinding
	Action                   string
	ActorType                string
	ActorID                  string
	RolledBackFromRevisionID string
	CreatedAt                string
	CreatedAtNS              int64
}

type RecordXToolCandidateTestInput struct {
	CandidateID       string
	SourceSHA256      string
	ExpectedUpdatedAt string
	Passed            bool
	PassedCount       int
	FailedCount       int
	ExitCode          int
	DurationMS        int64
	OutputPreview     string
	SandboxMode       string
	NetworkIsolated   bool
}

type RollbackXToolCandidateInput struct {
	CandidateID                 string
	TargetRevisionID            string
	ExpectedCurrentSourceSHA256 string
	ActorType                   string
	ActorID                     string
	MaxTimeoutMS                int
	MaxOutputBytes              int
	ValidateRuntime             func(rt xtools.Runtime) error
}

// ToolName returns the canonical pseudo-server tool name ("xtools.<name>").
func (c XToolCandidate) ToolName() string {
	return XToolServerName + "." + c.Name
}

type NewXToolCandidate struct {
	CandidateID         string
	Name                string
	DisplayName         string
	Description         string
	Runtime             string
	InputSchemaJSON     string
	SourceCode          string
	SourceSHA256        string
	DeclaredEnv         []string
	TimeoutMS           int
	MaxOutputBytes      int
	ScanFindings        []xtools.ScanFinding
	Origin              string
	ProposedBySessionID string
	ProposedByRunID     string
}

type UpdateXToolCandidateInput struct {
	CandidateID     string
	DisplayName     string
	Description     string
	Runtime         string
	InputSchemaJSON string
	SourceCode      string
	SourceSHA256    string
	DeclaredEnv     []string
	TimeoutMS       int
	MaxOutputBytes  int
	ScanFindings    []xtools.ScanFinding
}

const xtoolCandidateSelectColumns = `
	id, name, display_name, description, runtime, input_schema_json,
	source_code, source_sha256, declared_env_json, timeout_ms, max_output_bytes,
	scan_findings_json, status, enabled, approved_source_sha256,
	approved_at, rejected_at, rejection_reason, origin,
	proposed_by_session_id, proposed_by_run_id,
	previous_source_code, previous_source_sha256,
	created_at, created_at_ns, updated_at,
	last_test_source_sha256, last_test_passed, last_test_passed_count,
	last_test_failed_count, last_test_exit_code, last_test_duration_ms,
	last_test_output_preview, last_test_sandbox_mode, last_test_network_isolated,
	last_test_at,
	(SELECT COUNT(*) FROM xtool_revisions r WHERE r.candidate_id = xtool_candidates.id)`

const xtoolRevisionSelectColumns = `
	id, candidate_id, revision_number, source_sha256, manifest_json,
	display_name, description, runtime, input_schema_json, source_code,
	declared_env_json, timeout_ms, max_output_bytes, scan_findings_json,
	action, actor_type, actor_id, rolled_back_from_revision_id,
	created_at, created_at_ns`

// CreateXToolCandidate stages an inert, disabled, pending_review tool draft.
// It NEVER auto-approves or auto-enables a candidate.
func (r *Repository) CreateXToolCandidate(ctx context.Context, input NewXToolCandidate) (XToolCandidate, error) {
	id := strings.TrimSpace(input.CandidateID)
	if id == "" {
		id = ids.New("xtc")
	}
	origin := input.Origin
	if origin == "" {
		origin = XToolOriginUser
	}
	envJSON, err := json.Marshal(nonNilStrings(input.DeclaredEnv))
	if err != nil {
		return XToolCandidate{}, err
	}
	findingsJSON, err := json.Marshal(nonNilScanFindings(input.ScanFindings))
	if err != nil {
		return XToolCandidate{}, err
	}
	ts := time.Now().UTC()
	timestamp := FormatTimestamp(ts)
	createdNS := ts.UnixNano()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return XToolCandidate{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM xtool_candidates`).Scan(&count); err != nil {
		return XToolCandidate{}, err
	}
	if count >= MaxXToolCandidates {
		return XToolCandidate{}, ErrXToolCandidateLimit
	}

	var sessionRef, runRef sql.NullString
	if strings.TrimSpace(input.ProposedBySessionID) != "" {
		sessionRef = sql.NullString{String: strings.TrimSpace(input.ProposedBySessionID), Valid: true}
	}
	if strings.TrimSpace(input.ProposedByRunID) != "" {
		runRef = sql.NullString{String: strings.TrimSpace(input.ProposedByRunID), Valid: true}
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO xtool_candidates (
			id, name, display_name, description, runtime, input_schema_json,
			source_code, source_sha256, declared_env_json, timeout_ms, max_output_bytes,
			scan_findings_json, status, enabled, approved_source_sha256,
			origin, proposed_by_session_id, proposed_by_run_id,
			previous_source_code, previous_source_sha256,
			created_at, created_at_ns, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'pending_review', 0, '', ?, ?, ?, '', '', ?, ?, ?)
	`, id, input.Name, input.DisplayName, input.Description, input.Runtime, input.InputSchemaJSON,
		input.SourceCode, input.SourceSHA256, string(envJSON), input.TimeoutMS, input.MaxOutputBytes,
		string(findingsJSON), origin, sessionRef, runRef, timestamp, createdNS, timestamp)
	if err != nil {
		if isUniqueConstraint(err) {
			return XToolCandidate{}, ErrXToolCandidateNameTaken
		}
		return XToolCandidate{}, err
	}
	candidate, err := scanXToolCandidateRow(tx.QueryRowContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates WHERE id = ?`, id))
	if err != nil {
		return XToolCandidate{}, err
	}
	if err := tx.Commit(); err != nil {
		return XToolCandidate{}, err
	}
	return candidate, nil
}

// UpdateXToolCandidate edits an existing candidate and ALWAYS invalidates any
// prior approval, disables execution, and resets status to pending_review so
// the owner must inspect and approve the new revision before running it.
func (r *Repository) UpdateXToolCandidate(ctx context.Context, input UpdateXToolCandidateInput) (XToolCandidate, error) {
	envJSON, err := json.Marshal(nonNilStrings(input.DeclaredEnv))
	if err != nil {
		return XToolCandidate{}, err
	}
	findingsJSON, err := json.Marshal(nonNilScanFindings(input.ScanFindings))
	if err != nil {
		return XToolCandidate{}, err
	}
	timestamp := now()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return XToolCandidate{}, err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := scanXToolCandidateRow(tx.QueryRowContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates WHERE id = ?`, input.CandidateID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return XToolCandidate{}, ErrXToolCandidateNotFound
		}
		return XToolCandidate{}, err
	}

	prevCode := current.PreviousSourceCode
	prevHash := current.PreviousSourceSHA256
	if current.SourceCode != input.SourceCode {
		prevCode = current.SourceCode
		prevHash = current.SourceSHA256
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE xtool_candidates
		SET display_name = ?,
			description = ?,
			runtime = ?,
			input_schema_json = ?,
			source_code = ?,
			source_sha256 = ?,
			declared_env_json = ?,
			timeout_ms = ?,
			max_output_bytes = ?,
			scan_findings_json = ?,
			status = 'pending_review',
			enabled = 0,
			approved_source_sha256 = '',
			approved_at = NULL,
			rejected_at = NULL,
			rejection_reason = '',
			previous_source_code = ?,
			previous_source_sha256 = ?,
			last_test_source_sha256 = '',
			last_test_passed = 0,
			last_test_passed_count = 0,
			last_test_failed_count = 0,
			last_test_exit_code = 0,
			last_test_duration_ms = 0,
			last_test_output_preview = '',
			last_test_sandbox_mode = '',
			last_test_network_isolated = 0,
			last_test_at = NULL,
			updated_at = ?
		WHERE id = ?
	`, input.DisplayName, input.Description, input.Runtime, input.InputSchemaJSON,
		input.SourceCode, input.SourceSHA256, string(envJSON), input.TimeoutMS, input.MaxOutputBytes,
		string(findingsJSON), prevCode, prevHash, timestamp, input.CandidateID); err != nil {
		return XToolCandidate{}, err
	}

	updated, err := scanXToolCandidateRow(tx.QueryRowContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates WHERE id = ?`, input.CandidateID))
	if err != nil {
		return XToolCandidate{}, err
	}
	if err := tx.Commit(); err != nil {
		return XToolCandidate{}, err
	}
	return updated, nil
}

func (r *Repository) ListXToolCandidates(ctx context.Context) ([]XToolCandidate, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates ORDER BY created_at_ns DESC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanXToolCandidateRows(rows)
}

func (r *Repository) ListEnabledApprovedXToolCandidates(ctx context.Context) ([]XToolCandidate, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+`
		FROM xtool_candidates
		WHERE status = 'approved'
			AND enabled = 1
			AND approved_source_sha256 = source_sha256
		ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanXToolCandidateRows(rows)
}

func (r *Repository) GetXToolCandidate(ctx context.Context, id string) (XToolCandidate, error) {
	candidate, err := scanXToolCandidateRow(r.db.QueryRowContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return XToolCandidate{}, ErrXToolCandidateNotFound
	}
	return candidate, err
}

func (r *Repository) GetXToolCandidateByName(ctx context.Context, name string) (XToolCandidate, error) {
	candidate, err := scanXToolCandidateRow(r.db.QueryRowContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates WHERE name = ?`, strings.ToLower(strings.TrimSpace(name))))
	if errors.Is(err, sql.ErrNoRows) {
		return XToolCandidate{}, ErrXToolCandidateNotFound
	}
	return candidate, err
}

func (r *Repository) GetXToolCandidateByToolName(ctx context.Context, toolName string) (XToolCandidate, error) {
	prefix := XToolServerName + "."
	if !strings.HasPrefix(toolName, prefix) {
		return XToolCandidate{}, ErrXToolCandidateNotFound
	}
	return r.GetXToolCandidateByName(ctx, strings.TrimPrefix(toolName, prefix))
}

// ApproveXToolCandidate records owner approval bound to exact source_sha256
// and appends an immutable snapshot row into xtool_revisions within the same
// transaction. Approval never auto-enables the tool.
func (r *Repository) ApproveXToolCandidate(ctx context.Context, id, expectedSHA256, actorType, actorID string) (XToolCandidate, error) {
	ts := time.Now().UTC()
	timestamp := FormatTimestamp(ts)
	actorType = strings.TrimSpace(actorType)
	if actorType == "" {
		actorType = "client"
	}
	actorID = strings.TrimSpace(actorID)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return XToolCandidate{}, err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := scanXToolCandidateRow(tx.QueryRowContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates WHERE id = ?`, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return XToolCandidate{}, ErrXToolCandidateNotFound
		}
		return XToolCandidate{}, err
	}
	if !xtools.EqualSHA256(current.SourceSHA256, expectedSHA256) {
		return XToolCandidate{}, ErrXToolHashMismatch
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE xtool_candidates
		SET status = 'approved',
			approved_source_sha256 = source_sha256,
			approved_at = ?,
			rejected_at = NULL,
			rejection_reason = '',
			updated_at = ?
		WHERE id = ?
	`, timestamp, timestamp, id); err != nil {
		return XToolCandidate{}, err
	}

	manifestJSON, err := marshalXToolRevisionManifest(current)
	if err != nil {
		return XToolCandidate{}, err
	}
	// Skip duplicate revision insertion only if the candidate was already
	// approved at this exact source hash and manifest at its latest revision.
	var latestHash, latestManifest string
	latestErr := tx.QueryRowContext(ctx, `
		SELECT source_sha256, manifest_json
		FROM xtool_revisions
		WHERE candidate_id = ?
		ORDER BY revision_number DESC, id ASC
		LIMIT 1
	`, id).Scan(&latestHash, &latestManifest)
	alreadyRecorded := latestErr == nil &&
		current.Status == XToolStatusApproved &&
		xtools.EqualSHA256(current.ApprovedSourceSHA256, current.SourceSHA256) &&
		xtools.EqualSHA256(latestHash, current.SourceSHA256) &&
		manifestsEqual(latestManifest, manifestJSON)
	if !alreadyRecorded {
		if _, err := insertXToolRevisionTx(ctx, tx, current, manifestJSON, XToolRevisionActionApproved, actorType, actorID, "", timestamp, ts.UnixNano()); err != nil {
			return XToolCandidate{}, err
		}
	}

	updated, err := scanXToolCandidateRow(tx.QueryRowContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates WHERE id = ?`, id))
	if err != nil {
		return XToolCandidate{}, err
	}
	if err := tx.Commit(); err != nil {
		return XToolCandidate{}, err
	}
	return updated, nil
}

// RecordXToolCandidateTest persists a bounded sandbox test summary bound
// strictly to the candidate's exact source_sha256 and updated_at revision. Any
// concurrent source or settings edit fails closed with ErrXToolHashMismatch so
// stale test results never attach to a modified candidate.
func (r *Repository) RecordXToolCandidateTest(ctx context.Context, input RecordXToolCandidateTestInput) (XToolCandidate, error) {
	timestamp := now()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return XToolCandidate{}, err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := scanXToolCandidateRow(tx.QueryRowContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates WHERE id = ?`, input.CandidateID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return XToolCandidate{}, ErrXToolCandidateNotFound
		}
		return XToolCandidate{}, err
	}
	if !xtools.EqualSHA256(current.SourceSHA256, input.SourceSHA256) {
		return XToolCandidate{}, ErrXToolHashMismatch
	}
	if input.ExpectedUpdatedAt != "" && current.UpdatedAt != input.ExpectedUpdatedAt {
		return XToolCandidate{}, ErrXToolHashMismatch
	}
	passedInt := 0
	if input.Passed {
		passedInt = 1
	}
	netIsoInt := 0
	if input.NetworkIsolated {
		netIsoInt = 1
	}
	durationMS := input.DurationMS
	if durationMS < 0 {
		durationMS = 0
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE xtool_candidates
		SET last_test_source_sha256 = ?,
			last_test_passed = ?,
			last_test_passed_count = ?,
			last_test_failed_count = ?,
			last_test_exit_code = ?,
			last_test_duration_ms = ?,
			last_test_output_preview = ?,
			last_test_sandbox_mode = ?,
			last_test_network_isolated = ?,
			last_test_at = ?,
			updated_at = ?
		WHERE id = ? AND source_sha256 = ? AND updated_at = ?
	`, input.SourceSHA256, passedInt, input.PassedCount, input.FailedCount,
		input.ExitCode, durationMS, input.OutputPreview, input.SandboxMode,
		netIsoInt, timestamp, timestamp, input.CandidateID, input.SourceSHA256, current.UpdatedAt); err != nil {
		return XToolCandidate{}, err
	}
	updated, err := scanXToolCandidateRow(tx.QueryRowContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates WHERE id = ?`, input.CandidateID))
	if err != nil {
		return XToolCandidate{}, err
	}
	if err := tx.Commit(); err != nil {
		return XToolCandidate{}, err
	}
	return updated, nil
}

const (
	defaultXToolRevisionListLimit = 25
	maxXToolRevisionListLimit     = 50
	maxXToolRevisionListBytes     = 2 * 1024 * 1024 // stays safely under 4 MiB gRPC message cap
)

// ListXToolRevisions returns a bounded slice of the immutable approved /
// rolled-back revision history for candidateID, newest first, plus whether
// older revisions remain beyond the returned page.
func (r *Repository) ListXToolRevisions(ctx context.Context, candidateID string, limit int) ([]XToolRevision, bool, error) {
	var exists int
	if err := r.db.QueryRowContext(ctx, `SELECT 1 FROM xtool_candidates WHERE id = ?`, candidateID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, ErrXToolCandidateNotFound
		}
		return nil, false, err
	}
	if limit <= 0 {
		limit = defaultXToolRevisionListLimit
	}
	if limit > maxXToolRevisionListLimit {
		limit = maxXToolRevisionListLimit
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+xtoolRevisionSelectColumns+`
		FROM xtool_revisions
		WHERE candidate_id = ?
		ORDER BY revision_number DESC, id ASC
		LIMIT ?`, candidateID, limit+1)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = rows.Close() }()
	all, err := scanXToolRevisionRows(rows)
	if err != nil {
		return nil, false, err
	}
	hasMore := false
	if len(all) > limit {
		hasMore = true
		all = all[:limit]
	}
	bounded := make([]XToolRevision, 0, len(all))
	var byteBudget int
	for _, rev := range all {
		est := len(rev.SourceCode) + len(rev.InputSchemaJSON) + len(rev.ManifestJSON) + len(rev.Description) + 512
		if len(bounded) > 0 && byteBudget+est > maxXToolRevisionListBytes {
			hasMore = true
			break
		}
		byteBudget += est
		bounded = append(bounded, rev)
	}
	return bounded, hasMore, nil
}

// RollbackXToolCandidate atomically restores a prior immutable revision using
// compare-and-set on expectedCurrentSourceSHA256, refuses no-op rollbacks to
// the already-current approved revision, keeps enabled=0 (safe disabled
// default), clears any prior test summary, and appends a new immutable
// 'rolled_back' revision without rewriting history.
func (r *Repository) RollbackXToolCandidate(ctx context.Context, input RollbackXToolCandidateInput) (XToolCandidate, XToolRevision, error) {
	ts := time.Now().UTC()
	timestamp := FormatTimestamp(ts)
	actorType := strings.TrimSpace(input.ActorType)
	if actorType == "" {
		actorType = "client"
	}
	actorID := strings.TrimSpace(input.ActorID)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return XToolCandidate{}, XToolRevision{}, err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := scanXToolCandidateRow(tx.QueryRowContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates WHERE id = ?`, input.CandidateID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return XToolCandidate{}, XToolRevision{}, ErrXToolCandidateNotFound
		}
		return XToolCandidate{}, XToolRevision{}, err
	}
	if !xtools.EqualSHA256(current.SourceSHA256, input.ExpectedCurrentSourceSHA256) {
		return XToolCandidate{}, XToolRevision{}, ErrXToolHashMismatch
	}

	target, err := scanXToolRevisionRow(tx.QueryRowContext(ctx,
		`SELECT `+xtoolRevisionSelectColumns+` FROM xtool_revisions WHERE id = ? AND candidate_id = ?`,
		input.TargetRevisionID, input.CandidateID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return XToolCandidate{}, XToolRevision{}, ErrXToolRevisionNotFound
		}
		return XToolCandidate{}, XToolRevision{}, err
	}
	if !xtools.EqualSHA256(xtools.SourceSHA256(target.SourceCode), target.SourceSHA256) {
		return XToolCandidate{}, XToolRevision{}, ErrXToolHashMismatch
	}
	currentManifest, err := marshalXToolRevisionManifest(current)
	if err != nil {
		return XToolCandidate{}, XToolRevision{}, err
	}
	if current.Status == XToolStatusApproved &&
		xtools.EqualSHA256(current.ApprovedSourceSHA256, target.SourceSHA256) &&
		xtools.EqualSHA256(current.SourceSHA256, target.SourceSHA256) &&
		manifestsEqual(currentManifest, target.ManifestJSON) {
		return XToolCandidate{}, XToolRevision{}, ErrXToolRollbackNoOp
	}
	rt, err := xtools.ValidateRuntime(target.Runtime)
	if err != nil {
		return XToolCandidate{}, XToolRevision{}, err
	}
	if input.ValidateRuntime != nil {
		if err := input.ValidateRuntime(rt); err != nil {
			return XToolCandidate{}, XToolRevision{}, err
		}
	}
	validatedEnv, err := xtools.ValidateDeclaredEnv(target.DeclaredEnv)
	if err != nil {
		return XToolCandidate{}, XToolRevision{}, err
	}
	timeoutMS, err := xtools.ClampTimeoutMS(target.TimeoutMS, input.MaxTimeoutMS)
	if err != nil {
		return XToolCandidate{}, XToolRevision{}, err
	}
	maxOutputBytes, err := xtools.ClampMaxOutputBytes(target.MaxOutputBytes, input.MaxOutputBytes)
	if err != nil {
		return XToolCandidate{}, XToolRevision{}, err
	}
	findings := xtools.ScanSource(rt, target.SourceCode)
	envJSON, err := json.Marshal(nonNilStrings(validatedEnv))
	if err != nil {
		return XToolCandidate{}, XToolRevision{}, err
	}
	findingsJSON, err := json.Marshal(nonNilScanFindings(findings))
	if err != nil {
		return XToolCandidate{}, XToolRevision{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE xtool_candidates
		SET display_name = ?,
			description = ?,
			runtime = ?,
			input_schema_json = ?,
			source_code = ?,
			source_sha256 = ?,
			declared_env_json = ?,
			timeout_ms = ?,
			max_output_bytes = ?,
			scan_findings_json = ?,
			status = 'approved',
			enabled = 0,
			approved_source_sha256 = ?,
			approved_at = ?,
			rejected_at = NULL,
			rejection_reason = '',
			previous_source_code = ?,
			previous_source_sha256 = ?,
			last_test_source_sha256 = '',
			last_test_passed = 0,
			last_test_passed_count = 0,
			last_test_failed_count = 0,
			last_test_exit_code = 0,
			last_test_duration_ms = 0,
			last_test_output_preview = '',
			last_test_sandbox_mode = '',
			last_test_network_isolated = 0,
			last_test_at = NULL,
			updated_at = ?
		WHERE id = ? AND source_sha256 = ?
	`, target.DisplayName, target.Description, string(rt), target.InputSchemaJSON,
		target.SourceCode, target.SourceSHA256, string(envJSON), timeoutMS, maxOutputBytes,
		string(findingsJSON), target.SourceSHA256, timestamp,
		current.SourceCode, current.SourceSHA256, timestamp,
		input.CandidateID, current.SourceSHA256); err != nil {
		return XToolCandidate{}, XToolRevision{}, err
	}

	restored, err := scanXToolCandidateRow(tx.QueryRowContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates WHERE id = ?`, input.CandidateID))
	if err != nil {
		return XToolCandidate{}, XToolRevision{}, err
	}
	manifestJSON, err := marshalXToolRevisionManifest(restored)
	if err != nil {
		return XToolCandidate{}, XToolRevision{}, err
	}
	appliedRev, err := insertXToolRevisionTx(ctx, tx, restored, manifestJSON, XToolRevisionActionRollback, actorType, actorID, target.RevisionID, timestamp, ts.UnixNano())
	if err != nil {
		return XToolCandidate{}, XToolRevision{}, err
	}
	// Re-read candidate so RevisionCount reflects the newly appended revision.
	restored, err = scanXToolCandidateRow(tx.QueryRowContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates WHERE id = ?`, input.CandidateID))
	if err != nil {
		return XToolCandidate{}, XToolRevision{}, err
	}
	if err := tx.Commit(); err != nil {
		return XToolCandidate{}, XToolRevision{}, err
	}
	return restored, appliedRev, nil
}

func marshalXToolRevisionManifest(c XToolCandidate) (string, error) {
	raw, err := json.Marshal(map[string]any{
		"name":              c.Name,
		"display_name":      c.DisplayName,
		"description":       c.Description,
		"runtime":           c.Runtime,
		"input_schema_json": c.InputSchemaJSON,
		"declared_env":      nonNilStrings(c.DeclaredEnv),
		"timeout_ms":        c.TimeoutMS,
		"max_output_bytes":  c.MaxOutputBytes,
		"source_sha256":     c.SourceSHA256,
	})
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func manifestsEqual(a, b string) bool {
	if a == b {
		return true
	}
	var ma, mb map[string]any
	if err := json.Unmarshal([]byte(a), &ma); err != nil {
		return false
	}
	if err := json.Unmarshal([]byte(b), &mb); err != nil {
		return false
	}
	return reflect.DeepEqual(ma, mb)
}

func insertXToolRevisionTx(
	ctx context.Context,
	tx *sql.Tx,
	c XToolCandidate,
	manifestJSON, action, actorType, actorID, rolledBackFromID, timestamp string,
	createdNS int64,
) (XToolRevision, error) {
	var nextNum int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(revision_number), 0) + 1 FROM xtool_revisions WHERE candidate_id = ?`,
		c.CandidateID).Scan(&nextNum); err != nil {
		return XToolRevision{}, err
	}
	envJSON, err := json.Marshal(nonNilStrings(c.DeclaredEnv))
	if err != nil {
		return XToolRevision{}, err
	}
	findingsJSON, err := json.Marshal(nonNilScanFindings(c.ScanFindings))
	if err != nil {
		return XToolRevision{}, err
	}
	revID := ids.New("xtr")
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO xtool_revisions (
			id, candidate_id, revision_number, source_sha256, manifest_json,
			display_name, description, runtime, input_schema_json, source_code,
			declared_env_json, timeout_ms, max_output_bytes, scan_findings_json,
			action, actor_type, actor_id, rolled_back_from_revision_id,
			created_at, created_at_ns
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, revID, c.CandidateID, nextNum, c.SourceSHA256, manifestJSON,
		c.DisplayName, c.Description, c.Runtime, c.InputSchemaJSON, c.SourceCode,
		string(envJSON), c.TimeoutMS, c.MaxOutputBytes, string(findingsJSON),
		action, actorType, actorID, rolledBackFromID, timestamp, createdNS); err != nil {
		return XToolRevision{}, err
	}
	return scanXToolRevisionRow(tx.QueryRowContext(ctx,
		`SELECT `+xtoolRevisionSelectColumns+` FROM xtool_revisions WHERE id = ?`, revID))
}

// RejectXToolCandidate marks a candidate rejected, clears approval, and
// disables execution.
func (r *Repository) RejectXToolCandidate(ctx context.Context, id, expectedSHA256, reason string) (XToolCandidate, error) {
	timestamp := now()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return XToolCandidate{}, err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := scanXToolCandidateRow(tx.QueryRowContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates WHERE id = ?`, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return XToolCandidate{}, ErrXToolCandidateNotFound
		}
		return XToolCandidate{}, err
	}
	if strings.TrimSpace(expectedSHA256) != "" && !xtools.EqualSHA256(current.SourceSHA256, expectedSHA256) {
		return XToolCandidate{}, ErrXToolHashMismatch
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE xtool_candidates
		SET status = 'rejected',
			enabled = 0,
			approved_source_sha256 = '',
			approved_at = NULL,
			rejected_at = ?,
			rejection_reason = ?,
			updated_at = ?
		WHERE id = ?
	`, timestamp, strings.TrimSpace(reason), timestamp, id); err != nil {
		return XToolCandidate{}, err
	}
	updated, err := scanXToolCandidateRow(tx.QueryRowContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates WHERE id = ?`, id))
	if err != nil {
		return XToolCandidate{}, err
	}
	if err := tx.Commit(); err != nil {
		return XToolCandidate{}, err
	}
	return updated, nil
}

// SetXToolCandidateEnabled toggles enablement. Enabling fails closed unless
// the candidate is approved at its current source_sha256 AND matches
// expectedSHA256.
func (r *Repository) SetXToolCandidateEnabled(ctx context.Context, id string, enabled bool, expectedSHA256 string) (XToolCandidate, error) {
	timestamp := now()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return XToolCandidate{}, err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := scanXToolCandidateRow(tx.QueryRowContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates WHERE id = ?`, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return XToolCandidate{}, ErrXToolCandidateNotFound
		}
		return XToolCandidate{}, err
	}
	if enabled {
		if current.Status != XToolStatusApproved || !xtools.EqualSHA256(current.ApprovedSourceSHA256, current.SourceSHA256) {
			return XToolCandidate{}, ErrXToolNotApproved
		}
		if !xtools.EqualSHA256(current.SourceSHA256, expectedSHA256) {
			return XToolCandidate{}, ErrXToolHashMismatch
		}
	}
	enabledInt := 0
	if enabled {
		enabledInt = 1
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE xtool_candidates
		SET enabled = ?, updated_at = ?
		WHERE id = ?
	`, enabledInt, timestamp, id); err != nil {
		return XToolCandidate{}, err
	}
	updated, err := scanXToolCandidateRow(tx.QueryRowContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates WHERE id = ?`, id))
	if err != nil {
		return XToolCandidate{}, err
	}
	if err := tx.Commit(); err != nil {
		return XToolCandidate{}, err
	}
	return updated, nil
}

func (r *Repository) DeleteXToolCandidate(ctx context.Context, id string) (XToolCandidate, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return XToolCandidate{}, err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := scanXToolCandidateRow(tx.QueryRowContext(ctx,
		`SELECT `+xtoolCandidateSelectColumns+` FROM xtool_candidates WHERE id = ?`, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return XToolCandidate{}, ErrXToolCandidateNotFound
		}
		return XToolCandidate{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM xtool_candidates WHERE id = ?`, id); err != nil {
		return XToolCandidate{}, err
	}
	if err := tx.Commit(); err != nil {
		return XToolCandidate{}, err
	}
	return current, nil
}

// XToolDispatchActive verifies the run and its session are still active and
// the tool's policy matches expectedPolicy right before executing a tool.
func (r *Repository) XToolDispatchActive(ctx context.Context, runID, toolName, expectedPolicy string) (bool, error) {
	return pseudoServerDispatchActive(ctx, r.db, XToolServerName, runID, toolName, expectedPolicy)
}

// RunSessionID returns the owning session id for an existing run.
func (r *Repository) RunSessionID(ctx context.Context, runID string) (string, error) {
	var sessionID string
	err := r.db.QueryRowContext(ctx, `SELECT session_id FROM agent_runs WHERE id = ?`, runID).Scan(&sessionID)
	return sessionID, err
}

func scanXToolCandidateRow(row rowScanner) (XToolCandidate, error) {
	var c XToolCandidate
	var envJSON, findingsJSON string
	var enabledInt, lastTestPassedInt, lastTestNetIsoInt int
	if err := row.Scan(
		&c.CandidateID, &c.Name, &c.DisplayName, &c.Description, &c.Runtime, &c.InputSchemaJSON,
		&c.SourceCode, &c.SourceSHA256, &envJSON, &c.TimeoutMS, &c.MaxOutputBytes,
		&findingsJSON, &c.Status, &enabledInt, &c.ApprovedSourceSHA256,
		&c.ApprovedAt, &c.RejectedAt, &c.RejectionReason, &c.Origin,
		&c.ProposedBySessionID, &c.ProposedByRunID,
		&c.PreviousSourceCode, &c.PreviousSourceSHA256,
		&c.CreatedAt, &c.CreatedAtNS, &c.UpdatedAt,
		&c.LastTestSourceSHA256, &lastTestPassedInt, &c.LastTestPassedCount,
		&c.LastTestFailedCount, &c.LastTestExitCode, &c.LastTestDurationMS,
		&c.LastTestOutputPreview, &c.LastTestSandboxMode, &lastTestNetIsoInt,
		&c.LastTestAt, &c.RevisionCount,
	); err != nil {
		return XToolCandidate{}, err
	}
	c.Enabled = enabledInt == 1
	c.LastTestPassed = lastTestPassedInt == 1
	c.LastTestNetworkIsolated = lastTestNetIsoInt == 1
	if err := json.Unmarshal([]byte(envJSON), &c.DeclaredEnv); err != nil {
		c.DeclaredEnv = nil
	}
	if err := json.Unmarshal([]byte(findingsJSON), &c.ScanFindings); err != nil {
		c.ScanFindings = nil
	}
	return c, nil
}

func scanXToolCandidateRows(rows *sql.Rows) ([]XToolCandidate, error) {
	result := make([]XToolCandidate, 0)
	for rows.Next() {
		c, err := scanXToolCandidateRow(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, rows.Err()
}

func scanXToolRevisionRow(row rowScanner) (XToolRevision, error) {
	var rev XToolRevision
	var envJSON, findingsJSON string
	if err := row.Scan(
		&rev.RevisionID, &rev.CandidateID, &rev.RevisionNumber, &rev.SourceSHA256, &rev.ManifestJSON,
		&rev.DisplayName, &rev.Description, &rev.Runtime, &rev.InputSchemaJSON, &rev.SourceCode,
		&envJSON, &rev.TimeoutMS, &rev.MaxOutputBytes, &findingsJSON,
		&rev.Action, &rev.ActorType, &rev.ActorID, &rev.RolledBackFromRevisionID,
		&rev.CreatedAt, &rev.CreatedAtNS,
	); err != nil {
		return XToolRevision{}, err
	}
	if err := json.Unmarshal([]byte(envJSON), &rev.DeclaredEnv); err != nil {
		rev.DeclaredEnv = nil
	}
	if err := json.Unmarshal([]byte(findingsJSON), &rev.ScanFindings); err != nil {
		rev.ScanFindings = nil
	}
	return rev, nil
}

func scanXToolRevisionRows(rows *sql.Rows) ([]XToolRevision, error) {
	result := make([]XToolRevision, 0)
	for rows.Next() {
		rev, err := scanXToolRevisionRow(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, rev)
	}
	return result, rows.Err()
}

func nonNilScanFindings(in []xtools.ScanFinding) []xtools.ScanFinding {
	if len(in) == 0 {
		return []xtools.ScanFinding{}
	}
	return in
}

func isUniqueConstraint(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "unique")
}
