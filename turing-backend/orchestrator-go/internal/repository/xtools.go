package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/xtools"
)

const (
	XToolServerName          = "xtools"
	XToolStatusPendingReview = "pending_review"
	XToolStatusApproved      = "approved"
	XToolStatusRejected      = "rejected"
	XToolOriginUser          = "user"
	XToolOriginModel         = "model"
	MaxXToolCandidates       = 128
)

var (
	ErrXToolCandidateNotFound  = errors.New("tool candidate not found")
	ErrXToolCandidateNameTaken = errors.New("a tool candidate with that name already exists")
	ErrXToolCandidateLimit     = errors.New("maximum number of custom tool candidates reached")
	ErrXToolHashMismatch       = errors.New("source_sha256 does not match the current candidate revision")
	ErrXToolNotApproved        = errors.New("tool candidate must be approved at its current source_sha256 before enabling")
)

type XToolCandidate struct {
	CandidateID          string
	Name                 string
	DisplayName          string
	Description          string
	Runtime              string
	InputSchemaJSON      string
	SourceCode           string
	SourceSHA256         string
	DeclaredEnv          []string
	TimeoutMS            int
	MaxOutputBytes       int
	ScanFindings         []xtools.ScanFinding
	Status               string
	Enabled              bool
	ApprovedSourceSHA256 string
	ApprovedAt           sql.NullString
	RejectedAt           sql.NullString
	RejectionReason      string
	Origin               string
	ProposedBySessionID  sql.NullString
	ProposedByRunID      sql.NullString
	PreviousSourceCode   string
	PreviousSourceSHA256 string
	CreatedAt            string
	CreatedAtNS          int64
	UpdatedAt            string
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
	created_at, created_at_ns, updated_at`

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

// ApproveXToolCandidate records owner approval bound to exact source_sha256.
// Per XTOOL-002 acceptance, approval does not auto-enable the tool.
func (r *Repository) ApproveXToolCandidate(ctx context.Context, id, expectedSHA256 string) (XToolCandidate, error) {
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
	var enabledInt int
	if err := row.Scan(
		&c.CandidateID, &c.Name, &c.DisplayName, &c.Description, &c.Runtime, &c.InputSchemaJSON,
		&c.SourceCode, &c.SourceSHA256, &envJSON, &c.TimeoutMS, &c.MaxOutputBytes,
		&findingsJSON, &c.Status, &enabledInt, &c.ApprovedSourceSHA256,
		&c.ApprovedAt, &c.RejectedAt, &c.RejectionReason, &c.Origin,
		&c.ProposedBySessionID, &c.ProposedByRunID,
		&c.PreviousSourceCode, &c.PreviousSourceSHA256,
		&c.CreatedAt, &c.CreatedAtNS, &c.UpdatedAt,
	); err != nil {
		return XToolCandidate{}, err
	}
	c.Enabled = enabledInt == 1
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

func nonNilScanFindings(in []xtools.ScanFinding) []xtools.ScanFinding {
	if len(in) == 0 {
		return []xtools.ScanFinding{}
	}
	return in
}

func isUniqueConstraint(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "unique")
}
