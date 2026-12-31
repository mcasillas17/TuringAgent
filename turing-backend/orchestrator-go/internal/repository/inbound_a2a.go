package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

const (
	InboundA2APeerStatusActive  = "active"
	InboundA2APeerStatusRevoked = "revoked"

	InboundA2AScopeCardRead    = "card:read"
	InboundA2AScopeTasksSubmit = "tasks:submit"
	InboundA2AScopeTasksRead   = "tasks:read"
	InboundA2AScopeTasksCancel = "tasks:cancel"

	MaxInboundA2APeerNameRunes    = 120
	MaxInboundA2AAllowedSessions  = 64
	MaxInboundA2AAllowedSkills    = 64
	DefaultInboundA2ARateLimitRPM = 30
	MinInboundA2ARateLimitRPM     = 1
	MaxInboundA2ARateLimitRPM     = 600
	DefaultInboundA2AMaxRespBytes = 4096
	MinInboundA2AMaxRespBytes     = 1024
	MaxInboundA2AMaxRespBytes     = 16384
)

var (
	ErrInboundA2APeerNotFound         = errors.New("inbound A2A peer not found")
	ErrInboundA2APeerNameTaken        = errors.New("an inbound A2A peer with that name already exists")
	ErrInboundA2APeerNameInvalid      = errors.New("inbound A2A peer name is invalid")
	ErrInboundA2APeerRevoked          = errors.New("inbound A2A peer is revoked")
	ErrInboundA2AScopeInvalid         = errors.New("inbound A2A scope is invalid")
	ErrInboundA2AAllowedSkillsInvalid = errors.New("allowed skills are invalid")
	ErrInboundA2ARateLimitInvalid     = errors.New("max_requests_per_minute is out of range")
	ErrInboundA2AMaxRespBytesInvalid  = errors.New("max_response_bytes is out of range")
	ErrInboundA2ATaskNotFound         = errors.New("inbound A2A task not found")
)

func ValidInboundA2AScope(scope string) bool {
	switch scope {
	case InboundA2AScopeCardRead,
		InboundA2AScopeTasksSubmit,
		InboundA2AScopeTasksRead,
		InboundA2AScopeTasksCancel:
		return true
	default:
		return false
	}
}

type InboundA2APeer struct {
	PeerID               string
	Name                 string
	TokenHash            string
	TokenHint            string
	Scopes               []string
	AllowedSessionIDs    []string
	AllowedTools         []string
	AllowedSkills        []string
	MaxRequestsPerMinute int
	MaxResponseBytes     int
	Status               string
	RevokedAt            string
	LastUsedAt           string
	CreatedAt            string
	UpdatedAt            string
}

func (p InboundA2APeer) HasScope(scope string) bool {
	return slices.Contains(p.Scopes, scope)
}

func (p InboundA2APeer) AllowsSession(sessionID string) bool {
	return sessionID != "" && slices.Contains(p.AllowedSessionIDs, sessionID)
}

type NewInboundA2APeer struct {
	PeerID               string
	Name                 string
	TokenHash            string
	TokenHint            string
	Scopes               []string
	AllowedSessionIDs    []string
	AllowedTools         []string
	AllowedSkills        []string
	MaxRequestsPerMinute int
	MaxResponseBytes     int
}

type UpdateInboundA2APeerPolicyInput struct {
	Scopes               []string
	AllowedSessionIDs    []string
	AllowedTools         []string
	AllowedSkills        []string
	MaxRequestsPerMinute int
	MaxResponseBytes     int
}

type InboundA2ATask struct {
	TaskID    string
	PeerID    string
	RunID     string
	SessionID string
	MessageID string
	CreatedAt string
	ExpiresAt string
}

func normalizeInboundA2AScopes(scopes []string) ([]string, error) {
	cleaned := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		s := strings.TrimSpace(scope)
		if !ValidInboundA2AScope(s) {
			return nil, ErrInboundA2AScopeInvalid
		}
		cleaned = append(cleaned, s)
	}
	slices.Sort(cleaned)
	return slices.Compact(cleaned), nil
}

func normalizeInboundA2AAllowedSkills(skills []string) ([]string, error) {
	if len(skills) > MaxInboundA2AAllowedSkills {
		return nil, ErrInboundA2AAllowedSkillsInvalid
	}
	cleaned := make([]string, 0, len(skills))
	for _, raw := range skills {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || len(trimmed) > 256 || !utf8.ValidString(trimmed) ||
			strings.HasPrefix(trimmed, "/") || strings.Contains(trimmed, "..") || strings.Contains(trimmed, "\\") {
			return nil, ErrInboundA2AAllowedSkillsInvalid
		}
		for _, r := range trimmed {
			if unicode.IsControl(r) {
				return nil, ErrInboundA2AAllowedSkillsInvalid
			}
		}
		cleaned = append(cleaned, trimmed)
	}
	slices.Sort(cleaned)
	return slices.Compact(cleaned), nil
}

func (r *Repository) CreateInboundA2APeer(ctx context.Context, input NewInboundA2APeer) (InboundA2APeer, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > MaxInboundA2APeerNameRunes {
		return InboundA2APeer{}, ErrInboundA2APeerNameInvalid
	}
	if !strings.HasPrefix(input.TokenHash, "sha256:") {
		return InboundA2APeer{}, errors.New("token hash is required")
	}
	scopes, err := normalizeInboundA2AScopes(input.Scopes)
	if err != nil {
		return InboundA2APeer{}, err
	}
	allowedSessions, err := normalizeInboundMCPAllowedSessions(input.AllowedSessionIDs)
	if err != nil {
		return InboundA2APeer{}, err
	}
	allowedTools, err := NormalizeInboundAllowedTools(input.AllowedTools)
	if err != nil {
		return InboundA2APeer{}, err
	}
	allowedSkills, err := normalizeInboundA2AAllowedSkills(input.AllowedSkills)
	if err != nil {
		return InboundA2APeer{}, err
	}
	rpm := input.MaxRequestsPerMinute
	if rpm == 0 {
		rpm = DefaultInboundA2ARateLimitRPM
	}
	if rpm < MinInboundA2ARateLimitRPM || rpm > MaxInboundA2ARateLimitRPM {
		return InboundA2APeer{}, ErrInboundA2ARateLimitInvalid
	}
	maxResp := input.MaxResponseBytes
	if maxResp == 0 {
		maxResp = DefaultInboundA2AMaxRespBytes
	}
	if maxResp < MinInboundA2AMaxRespBytes || maxResp > MaxInboundA2AMaxRespBytes {
		return InboundA2APeer{}, ErrInboundA2AMaxRespBytesInvalid
	}

	scopesJSON, err := json.Marshal(scopes)
	if err != nil {
		return InboundA2APeer{}, err
	}
	sessionsJSON, err := json.Marshal(allowedSessions)
	if err != nil {
		return InboundA2APeer{}, err
	}
	toolsJSON, err := json.Marshal(allowedTools)
	if err != nil {
		return InboundA2APeer{}, err
	}
	skillsJSON, err := json.Marshal(allowedSkills)
	if err != nil {
		return InboundA2APeer{}, err
	}
	peerID := strings.TrimSpace(input.PeerID)
	if peerID == "" {
		peerID = ids.New("a2ain")
	}
	createdAt := now()
	peer := InboundA2APeer{
		PeerID:               peerID,
		Name:                 name,
		TokenHash:            input.TokenHash,
		TokenHint:            input.TokenHint,
		Scopes:               scopes,
		AllowedSessionIDs:    allowedSessions,
		AllowedTools:         allowedTools,
		AllowedSkills:        allowedSkills,
		MaxRequestsPerMinute: rpm,
		MaxResponseBytes:     maxResp,
		Status:               InboundA2APeerStatusActive,
		CreatedAt:            createdAt,
		UpdatedAt:            createdAt,
	}
	if _, err := r.db.ExecContext(ctx, `
		INSERT INTO inbound_a2a_peers (
			id, name, token_hash, token_hint, scopes_json,
			allowed_session_ids_json, allowed_tools_json, allowed_skills_json,
			max_requests_per_minute, max_response_bytes,
			status, revoked_at, last_used_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'active', NULL, NULL, ?, ?)
	`,
		peer.PeerID, peer.Name, peer.TokenHash, peer.TokenHint, string(scopesJSON),
		string(sessionsJSON), string(toolsJSON), string(skillsJSON),
		peer.MaxRequestsPerMinute, peer.MaxResponseBytes, createdAt, createdAt,
	); err != nil {
		if isUniqueViolation(err) {
			return InboundA2APeer{}, ErrInboundA2APeerNameTaken
		}
		return InboundA2APeer{}, err
	}
	return peer, nil
}

const inboundA2APeerSelectCols = `
	SELECT id, name, token_hash, token_hint, scopes_json,
	       allowed_session_ids_json, allowed_tools_json, allowed_skills_json,
	       max_requests_per_minute, max_response_bytes,
	       status, COALESCE(revoked_at, ''), COALESCE(last_used_at, ''),
	       created_at, updated_at
	FROM inbound_a2a_peers`

func (r *Repository) ListInboundA2APeers(ctx context.Context) ([]InboundA2APeer, error) {
	rows, err := r.db.QueryContext(ctx, inboundA2APeerSelectCols+`
		ORDER BY CASE status WHEN 'active' THEN 0 ELSE 1 END, name COLLATE NOCASE, id
	`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var peers []InboundA2APeer
	for rows.Next() {
		peer, err := scanInboundA2APeer(rows)
		if err != nil {
			return nil, err
		}
		peers = append(peers, peer)
	}
	return peers, rows.Err()
}

func (r *Repository) GetInboundA2APeer(ctx context.Context, peerID string) (InboundA2APeer, error) {
	row := r.db.QueryRowContext(ctx, inboundA2APeerSelectCols+` WHERE id = ?`, peerID)
	peer, err := scanInboundA2APeer(row)
	if errors.Is(err, sql.ErrNoRows) {
		return InboundA2APeer{}, ErrInboundA2APeerNotFound
	}
	return peer, err
}

func (r *Repository) AuthenticateInboundA2APeer(ctx context.Context, tokenHash string) (InboundA2APeer, error) {
	if !strings.HasPrefix(tokenHash, "sha256:") {
		return InboundA2APeer{}, ErrInboundA2APeerNotFound
	}
	row := r.db.QueryRowContext(ctx, inboundA2APeerSelectCols+` WHERE token_hash = ? AND status = 'active'`, tokenHash)
	peer, err := scanInboundA2APeer(row)
	if errors.Is(err, sql.ErrNoRows) {
		return InboundA2APeer{}, ErrInboundA2APeerNotFound
	}
	return peer, err
}

func (r *Repository) TouchInboundA2APeerLastUsed(ctx context.Context, peerID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE inbound_a2a_peers SET last_used_at = ? WHERE id = ? AND status = 'active'
	`, now(), peerID)
	return err
}

func (r *Repository) UpdateInboundA2APeerPolicy(ctx context.Context, peerID string, input UpdateInboundA2APeerPolicyInput) (InboundA2APeer, error) {
	scopes, err := normalizeInboundA2AScopes(input.Scopes)
	if err != nil {
		return InboundA2APeer{}, err
	}
	allowedSessions, err := normalizeInboundMCPAllowedSessions(input.AllowedSessionIDs)
	if err != nil {
		return InboundA2APeer{}, err
	}
	allowedTools, err := NormalizeInboundAllowedTools(input.AllowedTools)
	if err != nil {
		return InboundA2APeer{}, err
	}
	allowedSkills, err := normalizeInboundA2AAllowedSkills(input.AllowedSkills)
	if err != nil {
		return InboundA2APeer{}, err
	}
	rpm := input.MaxRequestsPerMinute
	if rpm == 0 {
		rpm = DefaultInboundA2ARateLimitRPM
	}
	if rpm < MinInboundA2ARateLimitRPM || rpm > MaxInboundA2ARateLimitRPM {
		return InboundA2APeer{}, ErrInboundA2ARateLimitInvalid
	}
	maxResp := input.MaxResponseBytes
	if maxResp == 0 {
		maxResp = DefaultInboundA2AMaxRespBytes
	}
	if maxResp < MinInboundA2AMaxRespBytes || maxResp > MaxInboundA2AMaxRespBytes {
		return InboundA2APeer{}, ErrInboundA2AMaxRespBytesInvalid
	}

	scopesJSON, err := json.Marshal(scopes)
	if err != nil {
		return InboundA2APeer{}, err
	}
	sessionsJSON, err := json.Marshal(allowedSessions)
	if err != nil {
		return InboundA2APeer{}, err
	}
	toolsJSON, err := json.Marshal(allowedTools)
	if err != nil {
		return InboundA2APeer{}, err
	}
	skillsJSON, err := json.Marshal(allowedSkills)
	if err != nil {
		return InboundA2APeer{}, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return InboundA2APeer{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM inbound_a2a_peers WHERE id = ?`, peerID).Scan(&status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return InboundA2APeer{}, ErrInboundA2APeerNotFound
		}
		return InboundA2APeer{}, err
	}
	if status != InboundA2APeerStatusActive {
		return InboundA2APeer{}, ErrInboundA2APeerRevoked
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_a2a_peers
		SET scopes_json = ?, allowed_session_ids_json = ?, allowed_tools_json = ?,
		    allowed_skills_json = ?, max_requests_per_minute = ?, max_response_bytes = ?, updated_at = ?
		WHERE id = ?
	`, string(scopesJSON), string(sessionsJSON), string(toolsJSON), string(skillsJSON), rpm, maxResp, now(), peerID); err != nil {
		return InboundA2APeer{}, err
	}
	if err := tx.Commit(); err != nil {
		return InboundA2APeer{}, err
	}
	return r.GetInboundA2APeer(ctx, peerID)
}

func (r *Repository) RotateInboundA2APeerToken(ctx context.Context, peerID, tokenHash, tokenHint string) (InboundA2APeer, error) {
	if !strings.HasPrefix(tokenHash, "sha256:") {
		return InboundA2APeer{}, errors.New("token hash is required")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return InboundA2APeer{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM inbound_a2a_peers WHERE id = ?`, peerID).Scan(&status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return InboundA2APeer{}, ErrInboundA2APeerNotFound
		}
		return InboundA2APeer{}, err
	}
	if status != InboundA2APeerStatusActive {
		return InboundA2APeer{}, ErrInboundA2APeerRevoked
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_a2a_peers SET token_hash = ?, token_hint = ?, updated_at = ? WHERE id = ?
	`, tokenHash, tokenHint, now(), peerID); err != nil {
		return InboundA2APeer{}, err
	}
	if err := tx.Commit(); err != nil {
		return InboundA2APeer{}, err
	}
	return r.GetInboundA2APeer(ctx, peerID)
}

func (r *Repository) RevokeInboundA2APeer(ctx context.Context, peerID string) (InboundA2APeer, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return InboundA2APeer{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM inbound_a2a_peers WHERE id = ?`, peerID).Scan(&status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return InboundA2APeer{}, ErrInboundA2APeerNotFound
		}
		return InboundA2APeer{}, err
	}
	if status == InboundA2APeerStatusRevoked {
		return InboundA2APeer{}, ErrInboundA2APeerRevoked
	}
	revokedAt := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE inbound_a2a_peers
		SET status = 'revoked', token_hint = '', revoked_at = ?, updated_at = ?
		WHERE id = ?
	`, revokedAt, revokedAt, peerID); err != nil {
		return InboundA2APeer{}, err
	}
	if err := tx.Commit(); err != nil {
		return InboundA2APeer{}, err
	}
	return r.GetInboundA2APeer(ctx, peerID)
}

func (r *Repository) DeleteInboundA2APeer(ctx context.Context, peerID string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM inbound_a2a_peers WHERE id = ?`, peerID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrInboundA2APeerNotFound
	}
	return nil
}

func (r *Repository) CreateOrGetInboundA2ATask(
	ctx context.Context,
	taskID, peerID, runID, sessionID, messageID, expiresAt string,
) (InboundA2ATask, error) {
	createdAt := now()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return InboundA2ATask{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var existing InboundA2ATask
	err = tx.QueryRowContext(ctx, `
		SELECT task_id, peer_id, run_id, session_id, message_id, created_at, expires_at
		FROM inbound_a2a_tasks
		WHERE peer_id = ? AND run_id = ?
	`, peerID, runID).Scan(
		&existing.TaskID, &existing.PeerID, &existing.RunID,
		&existing.SessionID, &existing.MessageID, &existing.CreatedAt, &existing.ExpiresAt,
	)
	if err == nil {
		if err := tx.Commit(); err != nil {
			return InboundA2ATask{}, err
		}
		return existing, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return InboundA2ATask{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO inbound_a2a_tasks (task_id, peer_id, run_id, session_id, message_id, created_at, expires_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, taskID, peerID, runID, sessionID, messageID, createdAt, expiresAt); err != nil {
		return InboundA2ATask{}, err
	}
	if err := tx.Commit(); err != nil {
		return InboundA2ATask{}, err
	}
	return InboundA2ATask{
		TaskID:    taskID,
		PeerID:    peerID,
		RunID:     runID,
		SessionID: sessionID,
		MessageID: messageID,
		CreatedAt: createdAt,
		ExpiresAt: expiresAt,
	}, nil
}

func (r *Repository) GetInboundA2ATaskForPeer(ctx context.Context, peerID, taskID string, at time.Time) (InboundA2ATask, error) {
	if peerID == "" || taskID == "" {
		return InboundA2ATask{}, ErrInboundA2ATaskNotFound
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	var task InboundA2ATask
	err := r.db.QueryRowContext(ctx, `
		SELECT task_id, peer_id, run_id, session_id, message_id, created_at, expires_at
		FROM inbound_a2a_tasks
		WHERE task_id = ? AND peer_id = ?
	`, taskID, peerID).Scan(
		&task.TaskID, &task.PeerID, &task.RunID,
		&task.SessionID, &task.MessageID, &task.CreatedAt, &task.ExpiresAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return InboundA2ATask{}, ErrInboundA2ATaskNotFound
	}
	if err != nil {
		return InboundA2ATask{}, err
	}
	expTime, parseErr := time.Parse(time.RFC3339Nano, task.ExpiresAt)
	if parseErr != nil || !at.Before(expTime) {
		return InboundA2ATask{}, ErrInboundA2ATaskNotFound
	}
	return task, nil
}

func scanInboundA2APeer(scanner interface{ Scan(...any) error }) (InboundA2APeer, error) {
	var peer InboundA2APeer
	var scopesJSON, sessionsJSON, toolsJSON, skillsJSON string
	if err := scanner.Scan(
		&peer.PeerID, &peer.Name, &peer.TokenHash, &peer.TokenHint, &scopesJSON,
		&sessionsJSON, &toolsJSON, &skillsJSON,
		&peer.MaxRequestsPerMinute, &peer.MaxResponseBytes,
		&peer.Status, &peer.RevokedAt, &peer.LastUsedAt,
		&peer.CreatedAt, &peer.UpdatedAt,
	); err != nil {
		return InboundA2APeer{}, err
	}
	if err := json.Unmarshal([]byte(scopesJSON), &peer.Scopes); err != nil {
		return InboundA2APeer{}, err
	}
	if err := json.Unmarshal([]byte(sessionsJSON), &peer.AllowedSessionIDs); err != nil {
		return InboundA2APeer{}, err
	}
	if err := json.Unmarshal([]byte(toolsJSON), &peer.AllowedTools); err != nil {
		return InboundA2APeer{}, err
	}
	if err := json.Unmarshal([]byte(skillsJSON), &peer.AllowedSkills); err != nil {
		return InboundA2APeer{}, err
	}
	return peer, nil
}
