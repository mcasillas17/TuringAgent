package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

const (
	maxAgentHarnessNameRunes = 120
)

var (
	ErrAgentHarnessNotFound               = errors.New("agent harness not found")
	ErrAgentHarnessNameTaken              = errors.New("an agent harness with that name already exists")
	ErrAgentHarnessNameEmpty              = errors.New("agent harness name is required")
	ErrAgentHarnessNameTooLong            = errors.New("agent harness name is too long")
	ErrAgentHarnessNameInvalid            = errors.New("agent harness name contains invalid characters")
	ErrAgentHarnessVendorInvalid          = errors.New("agent harness vendor is unsupported")
	ErrAgentHarnessTransportInvalid       = errors.New("agent harness transport is unsupported")
	ErrAgentHarnessVendorTransportInvalid = errors.New("agent harness vendor does not support the selected transport")
	ErrAgentHarnessProfileIDInvalid       = errors.New("agent harness profile_id is invalid")
	ErrAgentHarnessModelOverrideInvalid   = errors.New("agent harness model_override is invalid")
	ErrAgentHarnessGovernanceModeInvalid  = errors.New("agent harness governance_mode is unsupported")
	ErrAgentHarnessDisabled               = errors.New("agent harness is disabled")
	ErrAgentHarnessAttachmentsUnsupported = errors.New("agent harness runs do not support file, image, or audio attachments")
)

// AgentHarness is one user-managed external coding/agent harness entry backed
// by a host-configured profile_id advertised by a connected worker.
type AgentHarness struct {
	HarnessID              string
	DisplayName            string
	Vendor                 string
	Transport              string
	ProfileID              string
	ModelOverride          string
	GovernanceMode         string
	TuringMCPBridgeEnabled bool
	EphemeralSessionMode   bool
	Enabled                bool
	CreatedAt              string
	UpdatedAt              string
}

// AgentHarnessInput carries caller-supplied fields for create or update.
type AgentHarnessInput struct {
	DisplayName            string
	Vendor                 string
	Transport              string
	ProfileID              string
	ModelOverride          string
	GovernanceMode         string
	TuringMCPBridgeEnabled bool
	EphemeralSessionMode   bool
	Enabled                bool
}

// AgentHarnessTarget is frozen into jobs.payload_json at enqueue time so later
// edits or deletions cannot redirect an already-consented queued run.
type AgentHarnessTarget struct {
	HarnessID              string `json:"harnessId"`
	DisplayName            string `json:"displayName"`
	Vendor                 string `json:"vendor"`
	Transport              string `json:"transport"`
	ProfileID              string `json:"profileId"`
	ModelOverride          string `json:"modelOverride,omitempty"`
	GovernanceMode         string `json:"governanceMode"`
	TuringMCPBridgeEnabled bool   `json:"turingMcpBridgeEnabled"`
	EphemeralSessionMode   bool   `json:"ephemeralSessionMode"`
	RemoteEndpointHost     string `json:"remoteEndpointHost,omitempty"`
}

// ApplyToRouting copies the frozen harness target's routing fields onto req.
func (t *AgentHarnessTarget) ApplyToRouting(req *RoutingRequirements) {
	if req == nil || t == nil {
		return
	}
	req.AgentHarness = true
	req.AgentHarnessID = t.HarnessID
	req.AgentHarnessVendor = t.Vendor
	req.AgentHarnessTransport = t.Transport
	req.AgentHarnessProfileID = t.ProfileID
	req.AgentHarnessGovernanceMode = t.GovernanceMode
	req.AgentHarnessMCPBridgeEnabled = t.TuringMCPBridgeEnabled
	req.AgentHarnessRemoteEndpointHost = t.RemoteEndpointHost
}

// AdvertisedHarnessProfile is the capability metadata one live worker reports
// for a single host-configured harness profile (never commands or secrets).
type AdvertisedHarnessProfile struct {
	ProfileID             string
	Vendor                string
	Transport             string
	DisplayName           string
	DefaultModel          string
	SupportsTuringMCPOnly bool
	EndpointHost          string
	SupportsMCPBridge     bool
}

const agentHarnessColumns = `harness_id, display_name, vendor, transport, profile_id, model_override, governance_mode, turing_mcp_bridge_enabled, ephemeral_session_mode, enabled, created_at, updated_at`

func scanAgentHarness(row scanRow) (AgentHarness, error) {
	var h AgentHarness
	var mcpBridge, ephemeral, enabled int
	err := row.Scan(
		&h.HarnessID,
		&h.DisplayName,
		&h.Vendor,
		&h.Transport,
		&h.ProfileID,
		&h.ModelOverride,
		&h.GovernanceMode,
		&mcpBridge,
		&ephemeral,
		&enabled,
		&h.CreatedAt,
		&h.UpdatedAt,
	)
	if err == nil {
		h.TuringMCPBridgeEnabled = mcpBridge != 0
		h.EphemeralSessionMode = ephemeral != 0
		h.Enabled = enabled != 0
	}
	return h, err
}

func validateAgentHarnessInput(input AgentHarnessInput) (AgentHarnessInput, error) {
	cleaned := AgentHarnessInput{
		DisplayName:            strings.TrimSpace(input.DisplayName),
		Vendor:                 strings.TrimSpace(strings.ToLower(input.Vendor)),
		Transport:              strings.TrimSpace(strings.ToLower(input.Transport)),
		ProfileID:              strings.TrimSpace(input.ProfileID),
		ModelOverride:          strings.TrimSpace(input.ModelOverride),
		GovernanceMode:         strings.TrimSpace(strings.ToLower(input.GovernanceMode)),
		TuringMCPBridgeEnabled: input.TuringMCPBridgeEnabled,
		EphemeralSessionMode:   input.EphemeralSessionMode,
		Enabled:                input.Enabled,
	}
	if cleaned.GovernanceMode == "" {
		cleaned.GovernanceMode = backendegress.HarnessGovernanceTuringMCPOnly
	}
	if cleaned.DisplayName == "" {
		return AgentHarnessInput{}, ErrAgentHarnessNameEmpty
	}
	if !utf8.ValidString(cleaned.DisplayName) {
		return AgentHarnessInput{}, ErrAgentHarnessNameInvalid
	}
	for _, r := range cleaned.DisplayName {
		if r == 0 || unicode.IsControl(r) {
			return AgentHarnessInput{}, ErrAgentHarnessNameInvalid
		}
	}
	if len([]rune(cleaned.DisplayName)) > maxAgentHarnessNameRunes {
		return AgentHarnessInput{}, ErrAgentHarnessNameTooLong
	}
	if !backendegress.ValidHarnessVendor(cleaned.Vendor) {
		return AgentHarnessInput{}, ErrAgentHarnessVendorInvalid
	}
	if !backendegress.ValidHarnessTransport(cleaned.Transport) {
		return AgentHarnessInput{}, ErrAgentHarnessTransportInvalid
	}
	if !backendegress.ValidHarnessVendorTransport(cleaned.Vendor, cleaned.Transport) {
		return AgentHarnessInput{}, ErrAgentHarnessVendorTransportInvalid
	}
	if err := backendegress.ValidateHarnessProfileID(cleaned.ProfileID); err != nil {
		return AgentHarnessInput{}, ErrAgentHarnessProfileIDInvalid
	}
	if err := backendegress.ValidateHarnessModelOverride(cleaned.ModelOverride); err != nil {
		return AgentHarnessInput{}, ErrAgentHarnessModelOverrideInvalid
	}
	if !backendegress.ValidHarnessGovernanceMode(cleaned.GovernanceMode) {
		return AgentHarnessInput{}, ErrAgentHarnessGovernanceModeInvalid
	}
	return cleaned, nil
}

func (r *Repository) CreateAgentHarness(ctx context.Context, input AgentHarnessInput) (AgentHarness, error) {
	cleaned, err := validateAgentHarnessInput(input)
	if err != nil {
		return AgentHarness{}, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return AgentHarness{}, err
	}
	defer func() { _ = tx.Rollback() }()

	createdAt := now()
	h := AgentHarness{
		HarnessID:              ids.New("harness"),
		DisplayName:            cleaned.DisplayName,
		Vendor:                 cleaned.Vendor,
		Transport:              cleaned.Transport,
		ProfileID:              cleaned.ProfileID,
		ModelOverride:          cleaned.ModelOverride,
		GovernanceMode:         cleaned.GovernanceMode,
		TuringMCPBridgeEnabled: cleaned.TuringMCPBridgeEnabled,
		EphemeralSessionMode:   cleaned.EphemeralSessionMode,
		Enabled:                cleaned.Enabled,
		CreatedAt:              createdAt,
		UpdatedAt:              createdAt,
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO agent_harnesses (
			harness_id, display_name, vendor, transport, profile_id, model_override,
			governance_mode, turing_mcp_bridge_enabled, ephemeral_session_mode, enabled,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		h.HarnessID, h.DisplayName, h.Vendor, h.Transport, h.ProfileID, h.ModelOverride,
		h.GovernanceMode, boolToInt(h.TuringMCPBridgeEnabled), boolToInt(h.EphemeralSessionMode), boolToInt(h.Enabled),
		h.CreatedAt, h.UpdatedAt,
	); err != nil {
		if isUniqueViolation(err) {
			return AgentHarness{}, ErrAgentHarnessNameTaken
		}
		return AgentHarness{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "agent_harness.created", h.HarnessID, auditPayload(map[string]any{
		"vendor":         h.Vendor,
		"transport":      h.Transport,
		"profileId":      h.ProfileID,
		"governanceMode": h.GovernanceMode,
		"enabled":        h.Enabled,
	})); err != nil {
		return AgentHarness{}, err
	}
	if err := tx.Commit(); err != nil {
		return AgentHarness{}, err
	}
	return h, nil
}

func (r *Repository) UpdateAgentHarness(ctx context.Context, harnessID string, input AgentHarnessInput) (AgentHarness, error) {
	cleaned, err := validateAgentHarnessInput(input)
	if err != nil {
		return AgentHarness{}, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return AgentHarness{}, err
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.ExecContext(ctx, `
		UPDATE agent_harnesses
		SET display_name = ?, vendor = ?, transport = ?, profile_id = ?, model_override = ?,
		    governance_mode = ?, turing_mcp_bridge_enabled = ?, ephemeral_session_mode = ?,
		    enabled = ?, updated_at = ?
		WHERE harness_id = ?`,
		cleaned.DisplayName, cleaned.Vendor, cleaned.Transport, cleaned.ProfileID, cleaned.ModelOverride,
		cleaned.GovernanceMode, boolToInt(cleaned.TuringMCPBridgeEnabled), boolToInt(cleaned.EphemeralSessionMode),
		boolToInt(cleaned.Enabled), now(), harnessID,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return AgentHarness{}, ErrAgentHarnessNameTaken
		}
		return AgentHarness{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return AgentHarness{}, err
	}
	if affected == 0 {
		return AgentHarness{}, ErrAgentHarnessNotFound
	}
	updated, err := scanAgentHarness(tx.QueryRowContext(ctx,
		`SELECT `+agentHarnessColumns+` FROM agent_harnesses WHERE harness_id = ?`, harnessID))
	if err != nil {
		return AgentHarness{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "agent_harness.updated", harnessID, auditPayload(map[string]any{
		"vendor":         updated.Vendor,
		"transport":      updated.Transport,
		"profileId":      updated.ProfileID,
		"governanceMode": updated.GovernanceMode,
		"enabled":        updated.Enabled,
	})); err != nil {
		return AgentHarness{}, err
	}
	if err := tx.Commit(); err != nil {
		return AgentHarness{}, err
	}
	return updated, nil
}

func (r *Repository) DeleteAgentHarness(ctx context.Context, harnessID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.ExecContext(ctx, `DELETE FROM agent_harnesses WHERE harness_id = ?`, harnessID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrAgentHarnessNotFound
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "agent_harness.deleted", harnessID, "{}"); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) GetAgentHarness(ctx context.Context, harnessID string) (AgentHarness, error) {
	h, err := scanAgentHarness(r.db.QueryRowContext(ctx,
		`SELECT `+agentHarnessColumns+` FROM agent_harnesses WHERE harness_id = ?`, harnessID))
	if errors.Is(err, sql.ErrNoRows) {
		return AgentHarness{}, ErrAgentHarnessNotFound
	}
	return h, err
}

func (r *Repository) ListAgentHarnesses(ctx context.Context) ([]AgentHarness, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+agentHarnessColumns+` FROM agent_harnesses ORDER BY display_name COLLATE NOCASE, harness_id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []AgentHarness
	for rows.Next() {
		h, err := scanAgentHarness(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

const sessionAgentHarnessQuery = `
	SELECT h.harness_id, h.display_name, h.vendor, h.transport, h.profile_id, h.model_override,
	       h.governance_mode, h.turing_mcp_bridge_enabled, h.ephemeral_session_mode, h.enabled,
	       h.created_at, h.updated_at
	FROM session_agent_harnesses r
	JOIN agent_harnesses h ON h.harness_id = r.harness_id
	WHERE r.session_id = ?`

func sessionAgentHarnessTx(ctx context.Context, q rowQuerier, sessionID string) (AgentHarness, bool, error) {
	h, err := scanAgentHarness(q.QueryRowContext(ctx, sessionAgentHarnessQuery, sessionID))
	if errors.Is(err, sql.ErrNoRows) {
		return AgentHarness{}, false, nil
	}
	if err != nil {
		return AgentHarness{}, false, err
	}
	return h, true, nil
}

func (r *Repository) GetSessionAgentHarness(ctx context.Context, sessionID string) (AgentHarness, bool, error) {
	if err := r.requireSession(ctx, sessionID); err != nil {
		return AgentHarness{}, false, err
	}
	return sessionAgentHarnessTx(ctx, r.db, sessionID)
}

// SetSessionAgentHarness routes a chat session to an enabled external agent
// harness, atomically clearing any session_external_agent or
// session_local_engine override so a session always has at most one active
// route.
func (r *Repository) SetSessionAgentHarness(ctx context.Context, sessionID string, harnessID string) (AgentHarness, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return AgentHarness{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := requireChatSessionTx(ctx, tx, sessionID); err != nil {
		return AgentHarness{}, err
	}
	h, err := scanAgentHarness(tx.QueryRowContext(ctx,
		`SELECT `+agentHarnessColumns+` FROM agent_harnesses WHERE harness_id = ?`, harnessID))
	if errors.Is(err, sql.ErrNoRows) {
		return AgentHarness{}, ErrAgentHarnessNotFound
	}
	if err != nil {
		return AgentHarness{}, err
	}
	if !h.Enabled {
		return AgentHarness{}, ErrAgentHarnessDisabled
	}

	unroutedExt, err := tx.ExecContext(ctx, `DELETE FROM session_external_agent WHERE session_id = ?`, sessionID)
	if err != nil {
		return AgentHarness{}, err
	}
	if affected, err := unroutedExt.RowsAffected(); err != nil {
		return AgentHarness{}, err
	} else if affected > 0 {
		if err := recordAuditTx(ctx, tx, "", "client", "", "session.unrouted", sessionID, "{}"); err != nil {
			return AgentHarness{}, err
		}
	}
	clearedLocal, err := tx.ExecContext(ctx, `DELETE FROM session_local_engine WHERE session_id = ?`, sessionID)
	if err != nil {
		return AgentHarness{}, err
	}
	if localAffected, err := clearedLocal.RowsAffected(); err != nil {
		return AgentHarness{}, err
	} else if localAffected > 0 {
		if err := recordAuditTx(ctx, tx, "", "client", "", "session.local_engine.cleared", sessionID, "{}"); err != nil {
			return AgentHarness{}, err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO session_agent_harnesses (session_id, harness_id, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(session_id) DO UPDATE SET harness_id = excluded.harness_id, updated_at = excluded.updated_at`,
		sessionID, harnessID, now(),
	); err != nil {
		return AgentHarness{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "session.agent_harness.set", sessionID, auditPayload(map[string]any{
		"harnessId":      h.HarnessID,
		"vendor":         h.Vendor,
		"transport":      h.Transport,
		"profileId":      h.ProfileID,
		"governanceMode": h.GovernanceMode,
	})); err != nil {
		return AgentHarness{}, err
	}
	if err := tx.Commit(); err != nil {
		return AgentHarness{}, err
	}
	return h, nil
}

// ClearSessionAgentHarness returns a harness-routed conversation to the local
// assistant. Clearing a conversation that had no harness route succeeds as a
// no-op without writing noise to the audit log.
func (r *Repository) ClearSessionAgentHarness(ctx context.Context, sessionID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := requireChatSessionTx(ctx, tx, sessionID); err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `DELETE FROM session_agent_harnesses WHERE session_id = ?`, sessionID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected > 0 {
		if err := recordAuditTx(ctx, tx, "", "client", "", "session.agent_harness.cleared", sessionID, "{}"); err != nil {
			return err
		}
	}
	return tx.Commit()
}
