package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
)

// memoryEnabledSettingKey is the one settings row that says whether Turing may
// remember anything at all. It is deliberately not seeded at install time: a
// missing row means "never asked", which reads as on, and writing a row on
// first read would make a later default change silently unreachable for every
// existing user.
const (
	memoryEnabledSettingKey            = "memory_enabled"
	memoryTierPersonaEnabledSettingKey = "memory_tier_persona_enabled"
	memoryTierProfileEnabledSettingKey = "memory_tier_profile_enabled"
	memoryTierBeliefEnabledSettingKey  = "memory_tier_belief_enabled"
	memorySensitivityPersonaSettingKey = "memory_sensitivity_persona"
	memorySensitivityProfileSettingKey = "memory_sensitivity_profile"
	memoryAutoExtractEnabledSettingKey = "memory_auto_extract_enabled"
)

// Supported per-tier names for SetMemoryTierEnabled / SetMemoryTierSensitivity.
const (
	MemoryTierPersona = "persona"
	MemoryTierProfile = "profile"
	MemoryTierBelief  = "belief"
)

// Sensitivity override target kinds, mirroring the CHECK constraint on
// memory_sensitivity_overrides.target_kind.
const (
	MemorySensitivityTargetNote    = "note"
	MemorySensitivityTargetPersona = "persona"
	MemorySensitivityTargetProfile = "profile"
)

const (
	memorySettingTrue  = "true"
	memorySettingFalse = "false"

	maxSensitivityDestinationBytes = 512
	maxSensitivityTargetIDBytes    = 128
)

var (
	// ErrMemorySettingCorrupt reports a stored toggle that is neither boolean. The
	// value is not echoed: it is stored data, and an error message is not a safe
	// place to print a row's contents.
	ErrMemorySettingCorrupt = errors.New("stored memory setting is not a boolean")
	// ErrMemoryTierInvalid refuses a per-tier toggle or sensitivity call for an
	// unsupported tier.
	ErrMemoryTierInvalid = errors.New("memory tier is not supported for this operation")
	// ErrMemorySensitivityInvalid refuses an unrecognized sensitivity class.
	ErrMemorySensitivityInvalid = errors.New("memory sensitivity class is not recognized")
	// ErrMemorySensitivityOverrideInvalid refuses a malformed sensitivity override.
	ErrMemorySensitivityOverrideInvalid = errors.New("memory sensitivity override is not valid")
	// ErrMemorySensitivityOverrideNotFound reports an override id with no row.
	ErrMemorySensitivityOverrideNotFound = errors.New("memory sensitivity override not found")
)

// MemoryTierSettings holds the master memory toggle, each tier's own
// enablement (missing rows default to true), and the opt-in local post-run
// candidate extraction toggle (missing row defaults to false).
type MemoryTierSettings struct {
	Enabled     bool
	Persona     bool
	Profile     bool
	Belief      bool
	AutoExtract bool
}

func (s MemoryTierSettings) PersonaActive() bool     { return s.Enabled && s.Persona }
func (s MemoryTierSettings) ProfileActive() bool     { return s.Enabled && s.Profile }
func (s MemoryTierSettings) BeliefActive() bool      { return s.Enabled && s.Belief }
func (s MemoryTierSettings) AutoExtractActive() bool { return s.Enabled && s.AutoExtract }

// MemoryPinnedSensitivities holds the user-configured sensitivity classes for
// persona.md and profile.md. Missing rows default to remote_ok.
type MemoryPinnedSensitivities struct {
	Persona string
	Profile string
}

// MemoryControl carries optional per-session or per-turn memory overrides.
// Nil fields inherit the enclosing scope. ExternalRecallEnabled and
// ExternalDelegationEnabled default to false on ExternalAgent conversations
// and require explicit opt-in plus per-run PrepareRemoteEgress acknowledgment.
type MemoryControl struct {
	Enabled                   *bool `json:"enabled,omitempty"`
	PersonaEnabled            *bool `json:"personaEnabled,omitempty"`
	ProfileEnabled            *bool `json:"profileEnabled,omitempty"`
	BeliefEnabled             *bool `json:"beliefEnabled,omitempty"`
	RecallEnabled             *bool `json:"recallEnabled,omitempty"`
	ExternalRecallEnabled     *bool `json:"externalRecallEnabled,omitempty"`
	ExternalDelegationEnabled *bool `json:"externalDelegationEnabled,omitempty"`
}

// IsEmpty reports whether no override is set.
func (c MemoryControl) IsEmpty() bool {
	return c.Enabled == nil &&
		c.PersonaEnabled == nil &&
		c.ProfileEnabled == nil &&
		c.BeliefEnabled == nil &&
		c.RecallEnabled == nil &&
		c.ExternalRecallEnabled == nil &&
		c.ExternalDelegationEnabled == nil
}

// SessionMemorySettings is one conversation's persisted memory control overrides.
type SessionMemorySettings struct {
	SessionID string
	Control   MemoryControl
	UpdatedAt string
}

// EffectiveMemoryPolicy is the resolved, fail-closed memory policy for one run.
type EffectiveMemoryPolicy struct {
	Persona            bool `json:"persona"`
	Profile            bool `json:"profile"`
	Belief             bool `json:"belief"`
	Recall             bool `json:"recall"`
	ExternalRecall     bool `json:"externalRecall,omitempty"`
	ExternalDelegation bool `json:"externalDelegation,omitempty"`
}

// IsAllEnabled reports whether the policy matches the exact default (all
// local memory channels enabled and external-agent opt-ins off).
func (p EffectiveMemoryPolicy) IsAllEnabled() bool {
	return p.Persona && p.Profile && p.Belief && p.Recall && !p.ExternalRecall && !p.ExternalDelegation
}

// AllowsMemoryTool reports whether this policy allows one memory tool.
// memory.search and memory.read require Belief; memory.remember requires at
// least one of Belief or Profile (its kind gate checks the specific tier).
func (p EffectiveMemoryPolicy) AllowsMemoryTool(toolName string) bool {
	switch toolName {
	case "memory.search", "memory.read":
		return p.Belief
	case "memory.remember":
		return p.Belief || p.Profile
	default:
		return false
	}
}

// ResolveEffectiveMemoryPolicy composes global tier settings, optional session
// settings, and optional per-turn overrides. Global disables remain a hard
// ceiling that neither session nor turn controls can widen. External-agent
// opt-ins (ExternalRecall and ExternalDelegation) always default to false.
func ResolveEffectiveMemoryPolicy(global MemoryTierSettings, session MemoryControl, turn *MemoryControl) EffectiveMemoryPolicy {
	policy := EffectiveMemoryPolicy{
		Persona:            global.PersonaActive(),
		Profile:            global.ProfileActive(),
		Belief:             global.BeliefActive(),
		Recall:             true,
		ExternalRecall:     false,
		ExternalDelegation: false,
	}
	applyControl := func(ctrl MemoryControl, allowRebase bool) {
		if ctrl.Enabled != nil {
			if !*ctrl.Enabled {
				policy.Persona = false
				policy.Profile = false
				policy.Belief = false
				policy.Recall = false
				policy.ExternalRecall = false
				if ctrl.ExternalDelegationEnabled != nil {
					policy.ExternalDelegation = *ctrl.ExternalDelegationEnabled
				}
				return
			}
			if allowRebase {
				policy.Persona = global.PersonaActive()
				policy.Profile = global.ProfileActive()
				policy.Belief = global.BeliefActive()
				policy.Recall = true
			}
		}
		if ctrl.PersonaEnabled != nil {
			policy.Persona = *ctrl.PersonaEnabled && global.PersonaActive()
		}
		if ctrl.ProfileEnabled != nil {
			policy.Profile = *ctrl.ProfileEnabled && global.ProfileActive()
		}
		if ctrl.BeliefEnabled != nil {
			policy.Belief = *ctrl.BeliefEnabled && global.BeliefActive()
		}
		if ctrl.RecallEnabled != nil {
			policy.Recall = *ctrl.RecallEnabled
		}
		if ctrl.ExternalRecallEnabled != nil {
			policy.ExternalRecall = *ctrl.ExternalRecallEnabled
		}
		if ctrl.ExternalDelegationEnabled != nil {
			policy.ExternalDelegation = *ctrl.ExternalDelegationEnabled
		}
		if !policy.Recall {
			policy.ExternalRecall = false
		}
	}
	applyControl(session, false)
	if turn != nil {
		applyControl(*turn, true)
	}
	return policy
}

// MemoryEnabled reports whether memory is on as a whole. A missing row is on,
// because memory ships enabled and the user has not turned it off.
func (r *Repository) MemoryEnabled(ctx context.Context) (bool, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	enabled, err := memoryEnabledTx(ctx, tx)
	if err != nil {
		return false, err
	}
	return enabled, tx.Commit()
}

// MemorySettings reads the master toggle and all per-tier toggles in one
// read-only transaction.
func (r *Repository) MemorySettings(ctx context.Context) (MemoryTierSettings, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return MemoryTierSettings{}, err
	}
	defer func() { _ = tx.Rollback() }()
	settings, err := memorySettingsTx(ctx, tx)
	if err != nil {
		return MemoryTierSettings{}, err
	}
	return settings, tx.Commit()
}

// SetMemoryEnabled writes the master toggle and reports whether it actually
// moved.
func (r *Repository) SetMemoryEnabled(ctx context.Context, enabled bool) (bool, error) {
	return r.SetMemoryTierEnabled(ctx, "", enabled)
}

// SetMemoryTierEnabled writes either the master toggle (empty tier) or one
// per-tier toggle ("persona", "profile", "belief") and reports whether the
// stored value actually moved.
func (r *Repository) SetMemoryTierEnabled(ctx context.Context, tier string, enabled bool) (bool, error) {
	key, err := memoryTierSettingKey(tier)
	if err != nil {
		return false, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	previous, err := memoryBoolSettingTx(ctx, tx, key)
	// A corrupt stored value is not a reason to refuse the write that repairs
	// it. It is a change by definition, because nothing valid was there.
	changed := true
	switch {
	case errors.Is(err, ErrMemorySettingCorrupt):
	case err != nil:
		return false, err
	default:
		changed = previous != enabled
	}

	value := memorySettingFalse
	if enabled {
		value = memorySettingTrue
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO settings (key, value_json, updated_at)
		VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value_json = excluded.value_json, updated_at = excluded.updated_at
	`, key, value, now()); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return changed, nil
}

func memoryTierSettingKey(tier string) (string, error) {
	switch tier {
	case "":
		return memoryEnabledSettingKey, nil
	case MemoryTierPersona:
		return memoryTierPersonaEnabledSettingKey, nil
	case MemoryTierProfile:
		return memoryTierProfileEnabledSettingKey, nil
	case MemoryTierBelief:
		return memoryTierBeliefEnabledSettingKey, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrMemoryTierInvalid, tier)
	}
}

func memoryEnabledTx(ctx context.Context, q rowQuerier) (bool, error) {
	return memoryBoolSettingTx(ctx, q, memoryEnabledSettingKey)
}

// SetMemoryAutoExtractEnabled writes the opt-in local post-run candidate
// extraction setting (MEM-009) and reports whether the stored value changed.
func (r *Repository) SetMemoryAutoExtractEnabled(ctx context.Context, enabled bool) (bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	previous, err := memoryBoolSettingDefaultTx(ctx, tx, memoryAutoExtractEnabledSettingKey, false)
	changed := true
	switch {
	case errors.Is(err, ErrMemorySettingCorrupt):
	case err != nil:
		return false, err
	default:
		changed = previous != enabled
	}

	value := memorySettingFalse
	if enabled {
		value = memorySettingTrue
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO settings (key, value_json, updated_at)
		VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value_json = excluded.value_json, updated_at = excluded.updated_at
	`, memoryAutoExtractEnabledSettingKey, value, now()); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return changed, nil
}

func memoryBoolSettingTx(ctx context.Context, q rowQuerier, key string) (bool, error) {
	return memoryBoolSettingDefaultTx(ctx, q, key, true)
}

func memoryBoolSettingDefaultTx(ctx context.Context, q rowQuerier, key string, defaultVal bool) (bool, error) {
	var value string
	err := q.QueryRowContext(ctx,
		`SELECT value_json FROM settings WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return defaultVal, nil
	}
	if err != nil {
		return false, err
	}
	switch value {
	case memorySettingTrue:
		return true, nil
	case memorySettingFalse:
		return false, nil
	default:
		return false, ErrMemorySettingCorrupt
	}
}

func memorySettingsTx(ctx context.Context, q contextQuerier) (MemoryTierSettings, error) {
	settings := MemoryTierSettings{
		Enabled:     true,
		Persona:     true,
		Profile:     true,
		Belief:      true,
		AutoExtract: false,
	}
	rows, err := q.QueryContext(ctx, `
		SELECT key, value_json FROM settings
		WHERE key IN (?, ?, ?, ?, ?)
	`,
		memoryEnabledSettingKey,
		memoryTierPersonaEnabledSettingKey,
		memoryTierProfileEnabledSettingKey,
		memoryTierBeliefEnabledSettingKey,
		memoryAutoExtractEnabledSettingKey,
	)
	if err != nil {
		return MemoryTierSettings{}, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return MemoryTierSettings{}, err
		}
		var parsed bool
		switch value {
		case memorySettingTrue:
			parsed = true
		case memorySettingFalse:
			parsed = false
		default:
			return MemoryTierSettings{}, ErrMemorySettingCorrupt
		}
		switch key {
		case memoryEnabledSettingKey:
			settings.Enabled = parsed
		case memoryTierPersonaEnabledSettingKey:
			settings.Persona = parsed
		case memoryTierProfileEnabledSettingKey:
			settings.Profile = parsed
		case memoryTierBeliefEnabledSettingKey:
			settings.Belief = parsed
		case memoryAutoExtractEnabledSettingKey:
			settings.AutoExtract = parsed
		}
	}
	return settings, rows.Err()
}

// MemoryPinnedSensitivities reads the configured sensitivity classes for
// persona.md and profile.md.
func (r *Repository) MemoryPinnedSensitivities(ctx context.Context) (MemoryPinnedSensitivities, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return MemoryPinnedSensitivities{}, err
	}
	defer func() { _ = tx.Rollback() }()
	sensitivities, err := memoryPinnedSensitivitiesTx(ctx, tx)
	if err != nil {
		return MemoryPinnedSensitivities{}, err
	}
	return sensitivities, tx.Commit()
}

func memoryPinnedSensitivitiesTx(ctx context.Context, q contextQuerier) (MemoryPinnedSensitivities, error) {
	// Empty means "not explicitly configured in settings", so
	// ResolvePinnedSensitivity can let an explicit frontmatter value (including
	// agent_shareable) apply without being capped by an unset default.
	sensitivities := MemoryPinnedSensitivities{}
	rows, err := q.QueryContext(ctx, `
		SELECT key, value_json FROM settings
		WHERE key IN (?, ?)
	`, memorySensitivityPersonaSettingKey, memorySensitivityProfileSettingKey)
	if err != nil {
		return MemoryPinnedSensitivities{}, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return MemoryPinnedSensitivities{}, err
		}
		// Unrecognized stored sensitivity fails closed to local_only.
		normalized := backendegress.NormalizeSensitivity(value)
		switch key {
		case memorySensitivityPersonaSettingKey:
			sensitivities.Persona = normalized
		case memorySensitivityProfileSettingKey:
			sensitivities.Profile = normalized
		}
	}
	return sensitivities, rows.Err()
}

// RemoteNoteOverrideBinding returns the sorted allowed note IDs and their
// canonical SHA-256 fingerprint for binding into remote egress disclosures and
// run-owned decisions (MEM-017).
func (r *Repository) RemoteNoteOverrideBinding(ctx context.Context, destination string) ([]string, string, error) {
	ids, err := allowedRemoteNoteOverrideIDsTx(ctx, r.db, destination)
	if err != nil {
		return nil, "", err
	}
	return ids, backendegress.RemoteNoteOverrideFingerprint(ids), nil
}

func allowedRemoteNoteOverrideIDsTx(ctx context.Context, q contextQuerier, destination string) ([]string, error) {
	normDest := strings.ToLower(strings.TrimSpace(destination))
	if normDest == "" {
		return []string{}, nil
	}
	rows, err := q.QueryContext(ctx, `
		SELECT target_id FROM memory_sensitivity_overrides
		WHERE target_kind = 'note'
		  AND destination_kind = ?
		  AND destination = ?
		  AND allowed = 1
		ORDER BY target_id
	`, backendegress.DestinationRemoteModel, normDest)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// SetMemoryTierSensitivity updates the sensitivity class for persona or
// profile and writes a content-free audit row in the same transaction.
func (r *Repository) SetMemoryTierSensitivity(ctx context.Context, tier string, sensitivity string) (bool, error) {
	if !backendegress.ValidSensitivity(sensitivity) {
		return false, fmt.Errorf("%w: %q", ErrMemorySensitivityInvalid, sensitivity)
	}
	var key, target string
	switch tier {
	case MemoryTierPersona:
		key = memorySensitivityPersonaSettingKey
		target = memoryfiles.PersonaFileName
	case MemoryTierProfile:
		key = memorySensitivityProfileSettingKey
		target = memoryfiles.ProfileFileName
	default:
		return false, fmt.Errorf("%w: sensitivity may be set on persona or profile", ErrMemoryTierInvalid)
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := memoryPinnedSensitivitiesTx(ctx, tx)
	if err != nil {
		return false, err
	}
	previous := current.Persona
	if tier == MemoryTierProfile {
		previous = current.Profile
	}
	changed := previous != sensitivity

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO settings (key, value_json, updated_at)
		VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value_json = excluded.value_json, updated_at = excluded.updated_at
	`, key, sensitivity, now()); err != nil {
		return false, err
	}
	if changed {
		payload, err := json.Marshal(map[string]any{
			"targetKind":  tier,
			"sensitivity": sensitivity,
		})
		if err != nil {
			return false, err
		}
		if err := recordAuditTx(ctx, tx, "", "client", "", "memory.sensitivity.changed", target, string(payload)); err != nil {
			return false, err
		}
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return changed, nil
}

// GetSessionMemorySettings returns the per-session memory overrides for an
// active chat session. A session with no saved overrides returns an empty
// MemoryControl (meaning "inherit global").
func (r *Repository) GetSessionMemorySettings(ctx context.Context, sessionID string) (SessionMemorySettings, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return SessionMemorySettings{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := requireChatSessionTx(ctx, tx, sessionID); err != nil {
		return SessionMemorySettings{}, err
	}
	settings, err := sessionMemorySettingsTx(ctx, tx, sessionID)
	if err != nil {
		return SessionMemorySettings{}, err
	}
	return settings, tx.Commit()
}

// SetSessionMemorySettings updates or clears the per-session memory overrides
// for an active chat session and writes a content-free audit row in the same
// transaction.
func (r *Repository) SetSessionMemorySettings(ctx context.Context, sessionID string, control MemoryControl) (SessionMemorySettings, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return SessionMemorySettings{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := requireChatSessionTx(ctx, tx, sessionID); err != nil {
		return SessionMemorySettings{}, err
	}
	updatedAt := now()
	if control.IsEmpty() {
		if _, err := tx.ExecContext(ctx, `DELETE FROM session_memory_settings WHERE session_id = ?`, sessionID); err != nil {
			return SessionMemorySettings{}, err
		}
		updatedAt = ""
	} else {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO session_memory_settings (
				session_id, memory_enabled, persona_enabled, profile_enabled,
				belief_enabled, recall_enabled, external_recall_enabled,
				external_delegation_enabled, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(session_id) DO UPDATE SET
				memory_enabled = excluded.memory_enabled,
				persona_enabled = excluded.persona_enabled,
				profile_enabled = excluded.profile_enabled,
				belief_enabled = excluded.belief_enabled,
				recall_enabled = excluded.recall_enabled,
				external_recall_enabled = excluded.external_recall_enabled,
				external_delegation_enabled = excluded.external_delegation_enabled,
				updated_at = excluded.updated_at
		`,
			sessionID,
			nullableBoolInt(control.Enabled),
			nullableBoolInt(control.PersonaEnabled),
			nullableBoolInt(control.ProfileEnabled),
			nullableBoolInt(control.BeliefEnabled),
			nullableBoolInt(control.RecallEnabled),
			nullableBoolInt(control.ExternalRecallEnabled),
			nullableBoolInt(control.ExternalDelegationEnabled),
			updatedAt,
		); err != nil {
			return SessionMemorySettings{}, err
		}
	}
	payload, err := json.Marshal(control)
	if err != nil {
		return SessionMemorySettings{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "memory.session_settings.changed", sessionID, string(payload)); err != nil {
		return SessionMemorySettings{}, err
	}
	if err := tx.Commit(); err != nil {
		return SessionMemorySettings{}, err
	}
	return SessionMemorySettings{
		SessionID: sessionID,
		Control:   control,
		UpdatedAt: updatedAt,
	}, nil
}

func sessionMemorySettingsTx(ctx context.Context, q rowQuerier, sessionID string) (SessionMemorySettings, error) {
	var (
		memoryEnabled, personaEnabled, profileEnabled, beliefEnabled, recallEnabled sql.NullInt64
		externalRecallEnabled, externalDelegationEnabled                            sql.NullInt64
		updatedAt                                                                   string
	)
	err := q.QueryRowContext(ctx, `
		SELECT memory_enabled, persona_enabled, profile_enabled, belief_enabled, recall_enabled,
			external_recall_enabled, external_delegation_enabled, updated_at
		FROM session_memory_settings
		WHERE session_id = ?
	`, sessionID).Scan(&memoryEnabled, &personaEnabled, &profileEnabled, &beliefEnabled, &recallEnabled,
		&externalRecallEnabled, &externalDelegationEnabled, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return SessionMemorySettings{SessionID: sessionID}, nil
	}
	if err != nil {
		return SessionMemorySettings{}, err
	}
	return SessionMemorySettings{
		SessionID: sessionID,
		Control: MemoryControl{
			Enabled:                   nullIntToBoolPtr(memoryEnabled),
			PersonaEnabled:            nullIntToBoolPtr(personaEnabled),
			ProfileEnabled:            nullIntToBoolPtr(profileEnabled),
			BeliefEnabled:             nullIntToBoolPtr(beliefEnabled),
			RecallEnabled:             nullIntToBoolPtr(recallEnabled),
			ExternalRecallEnabled:     nullIntToBoolPtr(externalRecallEnabled),
			ExternalDelegationEnabled: nullIntToBoolPtr(externalDelegationEnabled),
		},
		UpdatedAt: updatedAt,
	}, nil
}

// ResolveSessionMemoryPolicy resolves the effective memory policy for one turn
// in sessionID, combining global settings, persisted session settings, and
// optional turn overrides.
func (r *Repository) ResolveSessionMemoryPolicy(ctx context.Context, sessionID string, turn *MemoryControl) (EffectiveMemoryPolicy, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return EffectiveMemoryPolicy{}, err
	}
	defer func() { _ = tx.Rollback() }()
	policy, err := resolveSessionMemoryPolicyTx(ctx, tx, sessionID, turn)
	if err != nil {
		return EffectiveMemoryPolicy{}, err
	}
	return policy, tx.Commit()
}

// txQuerier is satisfied by both *sql.DB and *sql.Tx for helpers that run both
// row and multi-row queries inside a caller's transaction.
type txQuerier interface {
	contextQuerier
	rowQuerier
}

func resolveSessionMemoryPolicyTx(ctx context.Context, q txQuerier, sessionID string, turn *MemoryControl) (EffectiveMemoryPolicy, error) {
	global, err := memorySettingsTx(ctx, q)
	if err != nil {
		return EffectiveMemoryPolicy{}, err
	}
	sessionSettings, err := sessionMemorySettingsTx(ctx, q, sessionID)
	if err != nil {
		return EffectiveMemoryPolicy{}, err
	}
	return ResolveEffectiveMemoryPolicy(global, sessionSettings.Control, turn), nil
}

// MemorySensitivityOverride is one destination-specific override record.
type MemorySensitivityOverride struct {
	OverrideID      string
	TargetKind      string
	TargetID        string
	DestinationKind string
	Destination     string
	Allowed         bool
	CreatedAt       string
	UpdatedAt       string
}

// MemorySensitivityOverrideFilter narrows a listing of overrides.
type MemorySensitivityOverrideFilter struct {
	TargetKind      string
	TargetID        string
	DestinationKind string
	Destination     string
}

func normalizeSensitivityDestination(kind, destination string) (string, error) {
	trimmed := strings.TrimSpace(destination)
	if trimmed == "" || len(trimmed) > maxSensitivityDestinationBytes {
		return "", fmt.Errorf("%w: destination must be 1..%d bytes", ErrMemorySensitivityOverrideInvalid, maxSensitivityDestinationBytes)
	}
	if kind == backendegress.DestinationRemoteModel {
		return strings.ToLower(trimmed), nil
	}
	return trimmed, nil
}

func normalizeSensitivityTarget(kind, targetID string) (string, error) {
	switch kind {
	case MemorySensitivityTargetPersona:
		return memoryfiles.PersonaFileName, nil
	case MemorySensitivityTargetProfile:
		return memoryfiles.ProfileFileName, nil
	case MemorySensitivityTargetNote:
		trimmed := strings.TrimSpace(targetID)
		if trimmed == "" || len(trimmed) > maxSensitivityTargetIDBytes {
			return "", fmt.Errorf("%w: note target_id is required", ErrMemorySensitivityOverrideInvalid)
		}
		return trimmed, nil
	default:
		return "", fmt.Errorf("%w: unknown target_kind %q", ErrMemorySensitivityOverrideInvalid, kind)
	}
}

// SetMemorySensitivityOverride records or updates an explicit destination-
// specific sensitivity override and audits it content-free in the same tx.
func (r *Repository) SetMemorySensitivityOverride(
	ctx context.Context,
	targetKind string,
	targetID string,
	destinationKind string,
	destination string,
	allowed bool,
) (MemorySensitivityOverride, error) {
	if !backendegress.ValidSensitivityDestinationKind(destinationKind) {
		return MemorySensitivityOverride{}, fmt.Errorf("%w: unknown destination_kind %q", ErrMemorySensitivityOverrideInvalid, destinationKind)
	}
	normalizedTarget, err := normalizeSensitivityTarget(targetKind, targetID)
	if err != nil {
		return MemorySensitivityOverride{}, err
	}
	normalizedDest, err := normalizeSensitivityDestination(destinationKind, destination)
	if err != nil {
		return MemorySensitivityOverride{}, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return MemorySensitivityOverride{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if targetKind == MemorySensitivityTargetNote {
		if _, err := memoryNoteByID(ctx, tx, normalizedTarget); err != nil {
			return MemorySensitivityOverride{}, err
		}
	}
	timestamp := now()
	overrideID := ids.New("memsov")
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO memory_sensitivity_overrides (
			id, target_kind, target_id, destination_kind, destination, allowed, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(target_kind, target_id, destination_kind, destination) DO UPDATE SET
			allowed = excluded.allowed,
			updated_at = excluded.updated_at
	`, overrideID, targetKind, normalizedTarget, destinationKind, normalizedDest, boolToInt(allowed), timestamp, timestamp); err != nil {
		return MemorySensitivityOverride{}, err
	}
	var saved MemorySensitivityOverride
	var allowedInt int
	if err := tx.QueryRowContext(ctx, `
		SELECT id, target_kind, target_id, destination_kind, destination, allowed, created_at, updated_at
		FROM memory_sensitivity_overrides
		WHERE target_kind = ? AND target_id = ? AND destination_kind = ? AND destination = ?
	`, targetKind, normalizedTarget, destinationKind, normalizedDest).Scan(
		&saved.OverrideID, &saved.TargetKind, &saved.TargetID,
		&saved.DestinationKind, &saved.Destination, &allowedInt,
		&saved.CreatedAt, &saved.UpdatedAt,
	); err != nil {
		return MemorySensitivityOverride{}, err
	}
	saved.Allowed = allowedInt == 1

	payload, err := json.Marshal(map[string]any{
		"targetKind":      saved.TargetKind,
		"targetId":        saved.TargetID,
		"destinationKind": saved.DestinationKind,
		"destination":     saved.Destination,
		"allowed":         saved.Allowed,
	})
	if err != nil {
		return MemorySensitivityOverride{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "memory.sensitivity.override_set", saved.OverrideID, string(payload)); err != nil {
		return MemorySensitivityOverride{}, err
	}
	if err := tx.Commit(); err != nil {
		return MemorySensitivityOverride{}, err
	}
	return saved, nil
}

// ListMemorySensitivityOverrides lists destination-specific sensitivity
// overrides matching filter.
func (r *Repository) ListMemorySensitivityOverrides(ctx context.Context, filter MemorySensitivityOverrideFilter) ([]MemorySensitivityOverride, error) {
	statement := `
		SELECT id, target_kind, target_id, destination_kind, destination, allowed, created_at, updated_at
		FROM memory_sensitivity_overrides
		WHERE 1 = 1`
	args := make([]any, 0, 4)
	if filter.TargetKind != "" {
		statement += ` AND target_kind = ?`
		args = append(args, filter.TargetKind)
	}
	if filter.TargetID != "" {
		statement += ` AND target_id = ?`
		args = append(args, filter.TargetID)
	}
	if filter.DestinationKind != "" {
		statement += ` AND destination_kind = ?`
		args = append(args, filter.DestinationKind)
	}
	if filter.Destination != "" {
		dest := strings.TrimSpace(filter.Destination)
		if filter.DestinationKind == backendegress.DestinationRemoteModel {
			dest = strings.ToLower(dest)
		}
		statement += ` AND destination = ?`
		args = append(args, dest)
	}
	statement += ` ORDER BY target_kind, target_id, destination_kind, destination, id`
	rows, err := r.db.QueryContext(ctx, statement, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	overrides := make([]MemorySensitivityOverride, 0)
	for rows.Next() {
		var entry MemorySensitivityOverride
		var allowedInt int
		if err := rows.Scan(
			&entry.OverrideID, &entry.TargetKind, &entry.TargetID,
			&entry.DestinationKind, &entry.Destination, &allowedInt,
			&entry.CreatedAt, &entry.UpdatedAt,
		); err != nil {
			return nil, err
		}
		entry.Allowed = allowedInt == 1
		overrides = append(overrides, entry)
	}
	return overrides, rows.Err()
}

// DeleteMemorySensitivityOverride revokes one sensitivity override and writes
// a content-free audit row in the same transaction.
func (r *Repository) DeleteMemorySensitivityOverride(ctx context.Context, overrideID string) (bool, error) {
	if strings.TrimSpace(overrideID) == "" {
		return false, ErrMemorySensitivityOverrideNotFound
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	var targetKind, targetID, destKind, dest string
	err = tx.QueryRowContext(ctx, `
		SELECT target_kind, target_id, destination_kind, destination
		FROM memory_sensitivity_overrides
		WHERE id = ?
	`, overrideID).Scan(&targetKind, &targetID, &destKind, &dest)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrMemorySensitivityOverrideNotFound
	}
	if err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM memory_sensitivity_overrides WHERE id = ?`, overrideID); err != nil {
		return false, err
	}
	payload, err := json.Marshal(map[string]any{
		"targetKind":      targetKind,
		"targetId":        targetID,
		"destinationKind": destKind,
		"destination":     dest,
	})
	if err != nil {
		return false, err
	}
	if err := recordAuditTx(ctx, tx, "", "client", "", "memory.sensitivity.override_revoked", overrideID, string(payload)); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// EvaluateMemorySensitivity evaluates whether target (at sensitivity) may be
// disclosed to (destinationKind, destination), honoring explicit overrides.
// overrideUsed is true only when an explicit allow override widened access
// beyond the default policy.
func (r *Repository) EvaluateMemorySensitivity(
	ctx context.Context,
	targetKind string,
	targetID string,
	sensitivity string,
	destinationKind string,
	destination string,
) (allowed bool, overrideUsed bool, err error) {
	return evaluateMemorySensitivityTx(ctx, r.db, targetKind, targetID, sensitivity, destinationKind, destination)
}

func evaluateMemorySensitivityTx(
	ctx context.Context,
	q rowQuerier,
	targetKind string,
	targetID string,
	sensitivity string,
	destinationKind string,
	destination string,
) (allowed bool, overrideUsed bool, err error) {
	if destinationKind == "" || destinationKind == backendegress.DestinationLocal {
		return true, false, nil
	}
	if !backendegress.ValidSensitivityDestinationKind(destinationKind) {
		return false, false, nil
	}
	defaultAllowed := backendegress.SensitivityPermitsDestination(sensitivity, destinationKind)
	normDest := strings.TrimSpace(destination)
	if destinationKind == backendegress.DestinationRemoteModel {
		normDest = strings.ToLower(normDest)
	}
	if normDest != "" {
		var overrideAllowed int
		err := q.QueryRowContext(ctx, `
			SELECT allowed FROM memory_sensitivity_overrides
			WHERE target_kind = ? AND target_id = ? AND destination_kind = ? AND destination = ?
		`, targetKind, targetID, destinationKind, normDest).Scan(&overrideAllowed)
		if err == nil {
			if overrideAllowed == 1 {
				return true, !defaultAllowed, nil
			}
			return false, false, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return false, false, err
		}
	}
	return defaultAllowed, false, nil
}

func nullableBoolInt(value *bool) any {
	if value == nil {
		return nil
	}
	return boolToInt(*value)
}

func nullIntToBoolPtr(value sql.NullInt64) *bool {
	if !value.Valid {
		return nil
	}
	b := value.Int64 != 0
	return &b
}
