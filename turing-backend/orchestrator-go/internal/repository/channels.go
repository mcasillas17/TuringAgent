package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

const (
	ChannelPlatformSlack     = "slack"
	ChannelPlatformTelegram  = "telegram"
	ChannelPlatformWhatsApp  = "whatsapp"
	ChannelPlatformTeams     = "teams"
	ChannelWorkspaceTelegram = "telegram"

	ChannelBindingStatusActive  = "active"
	ChannelBindingStatusRevoked = "revoked"

	// Closed, host-owned outbound notification reasons (CHN-000, F14).
	ChannelDeliveryReasonTurnReply            = "turn_reply"
	ChannelDeliveryReasonUsableResult         = "usable_result"
	ChannelDeliveryReasonActionableObligation = "actionable_obligation"
	ChannelDeliveryReasonDueReminder          = "due_reminder"
	ChannelDeliveryReasonRequestedStatus      = "requested_status"

	// Distinct delivery-ledger states (CHN-002, F21).
	ChannelDeliveryStatusQueued    = "queued"
	ChannelDeliveryStatusInFlight  = "in_flight"
	ChannelDeliveryStatusSent      = "sent"
	ChannelDeliveryStatusDeferred  = "deferred"
	ChannelDeliveryStatusDropped   = "dropped"
	ChannelDeliveryStatusGone      = "gone"
	ChannelDeliveryStatusUncertain = "uncertain"
	ChannelDeliveryStatusExpired   = "expired"

	// Typed attempt outcomes reported by the channel-gateway identity.
	ChannelDeliveryOutcomeSent             = "sent"
	ChannelDeliveryOutcomeDeferred         = "deferred"
	ChannelDeliveryOutcomeRetryableFailure = "retryable_failure"
	ChannelDeliveryOutcomePlatformGone     = "platform_gone"
	ChannelDeliveryOutcomeUncertain        = "uncertain"

	// Default bounded retention and retry limits (CHN-000, CHN-002, F21).
	DefaultChannelDeliveryMaxAttempts = 3
	DefaultChannelRetention           = 7 * 24 * time.Hour
	DefaultChannelDeliveryLease       = 30 * time.Second
	DefaultChannelRetryBackoff        = 5 * time.Second

	maxChannelBindingNameRunes = 120
	maxChannelIDLen            = 128
	maxChannelEventIDLen       = 256
	maxChannelDeliveriesLimit  = 200
)

var (
	ErrChannelBindingNotFound        = errors.New("channel binding not found")
	ErrChannelBindingAlreadyExists   = errors.New("an active binding for that channel target or session already exists")
	ErrChannelBindingAlreadyRevoked  = errors.New("channel binding is already revoked")
	ErrChannelBindingRevoked         = errors.New("channel binding is revoked")
	ErrChannelBindingInvalid         = errors.New("channel binding is invalid")
	ErrChannelDeliveryNotFound       = errors.New("channel delivery not found")
	ErrChannelDeliveryReasonInvalid  = errors.New("channel delivery reason is not in the closed host-owned set")
	ErrChannelDeliveryClaimMismatch  = errors.New("channel delivery claim token or state does not match")
	ErrChannelDeliveryOutcomeInvalid = errors.New("channel delivery outcome is invalid")
	ErrUnattendedWorkFenced          = errors.New("unattended outward work is paused by the owner quiet switch")
)

const (
	telegramMaxUTF16Units = 4096
	whatsAppMaxRunes      = 4096
	teamsMaxRunes         = 4000
)

// ExceedsChannelPlatformPayloadLimit checks whether text exceeds the target
// channel platform's message size ceiling (F14.4). Telegram measures UTF-16
// code units up to 4096, WhatsApp Cloud caps plain text at 4096 characters,
// Microsoft Teams caps plain DM text at 4000 characters (each applying
// maxPayloadBytes only when explicitly overridden), and Slack measures
// mrkdwn-escaped byte length against maxPayloadBytes.
func ExceedsChannelPlatformPayloadLimit(platform, text string, maxPayloadBytes int, explicitLimit bool) bool {
	if maxPayloadBytes <= 0 {
		maxPayloadBytes = 3000
	}
	switch platform {
	case ChannelPlatformTelegram:
		units := 0
		for _, r := range text {
			if r > 0xFFFF {
				units += 2
			} else {
				units++
			}
		}
		if units > telegramMaxUTF16Units {
			return true
		}
		if explicitLimit && len(text) > maxPayloadBytes {
			return true
		}
		return false
	case ChannelPlatformWhatsApp:
		if len([]rune(text)) > whatsAppMaxRunes {
			return true
		}
		if explicitLimit && len(text) > maxPayloadBytes {
			return true
		}
		return false
	case ChannelPlatformTeams:
		if len([]rune(text)) > teamsMaxRunes {
			return true
		}
		if explicitLimit && len(text) > maxPayloadBytes {
			return true
		}
		return false
	default:
		escaped := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(text)
		return len(escaped) > maxPayloadBytes
	}
}

func ValidChannelPlatform(platform string) bool {
	return platform == ChannelPlatformSlack ||
		platform == ChannelPlatformTelegram ||
		platform == ChannelPlatformWhatsApp ||
		platform == ChannelPlatformTeams
}

func ValidChannelDeliveryReason(reason string) bool {
	switch reason {
	case ChannelDeliveryReasonTurnReply,
		ChannelDeliveryReasonUsableResult,
		ChannelDeliveryReasonActionableObligation,
		ChannelDeliveryReasonDueReminder,
		ChannelDeliveryReasonRequestedStatus:
		return true
	default:
		return false
	}
}

// ChannelDestinationKey returns the canonical MEM-017 destination string for
// a channel binding (e.g. "slack:T123:D456").
func ChannelDestinationKey(platform, workspaceID, dmChannelID string) string {
	return platform + ":" + workspaceID + ":" + dmChannelID
}

// ChannelBinding is the metadata-only read model for one owner DM binding.
// Full ciphertexts are only returned by GetSealedChannelBindingTokens.
type ChannelBinding struct {
	BindingID            string
	Platform             string
	DisplayName          string
	WorkspaceID          string
	OwnerUserID          string
	DMChannelID          string
	SessionID            string
	AppTokenHint         string
	BotTokenHint         string
	SigningSecretHint    string
	AppTokenHeader       []byte
	BotTokenHeader       []byte
	SigningSecretHeader  []byte
	Status               string
	AllowPointerFallback bool
	ScopeSnapshotJSON    string
	ConsentGrantedAt     string
	RevokedAt            string
	CreatedAt            string
	UpdatedAt            string
}

func (b ChannelBinding) DestinationKey() string {
	return ChannelDestinationKey(b.Platform, b.WorkspaceID, b.DMChannelID)
}

type SealedChannelBindingTokens struct {
	BindingID               string
	Platform                string
	WorkspaceID             string
	OwnerUserID             string
	DMChannelID             string
	SessionID               string
	Status                  string
	AppTokenCiphertext      []byte
	BotTokenCiphertext      []byte
	SigningSecretCiphertext []byte
}

type NewChannelBinding struct {
	BindingID               string
	Platform                string
	DisplayName             string
	WorkspaceID             string
	OwnerUserID             string
	DMChannelID             string
	SessionID               string
	AppTokenCiphertext      []byte
	AppTokenHint            string
	BotTokenCiphertext      []byte
	BotTokenHint            string
	SigningSecretCiphertext []byte
	SigningSecretHint       string
	AllowPointerFallback    bool
	ScopeSnapshotJSON       string
}

type ChannelInboundEvent struct {
	BindingID       string
	SessionID       string
	PlatformEventID string
	RunID           string
	MessageID       string
	CreatedAt       string
	ExpiresAt       string
}

type ChannelDelivery struct {
	DeliveryID         string
	BindingID          string
	SessionID          string
	RunID              string
	DeliveryKey        string
	SubjectID          string
	Reason             string
	StateVersion       int64
	Generation         int64
	Sequence           int64
	Status             string
	PayloadText        string
	IsPointerOnly      bool
	AttemptCount       int
	MaxAttempts        int
	NextAttemptAt      string
	LastAttemptAt      string
	ClaimToken         string
	ClaimExpiresAt     string
	PlatformMessageID  string
	TerminalReasonCode string
	CreatedAt          string
	UpdatedAt          string
	ExpiresAt          string
}

type ClaimedChannelDelivery struct {
	Delivery       ChannelDelivery
	WorkspaceID    string
	OwnerUserID    string
	DMChannelID    string
	ClaimToken     string
	ClaimExpiresAt string
}

type EnqueueChannelDeliveryInput struct {
	BindingID            string
	SessionID            string
	RunID                string
	DeliveryKey          string
	SubjectID            string
	Reason               string
	StateVersion         int64
	PayloadText          string
	IsPointerOnly        bool
	MaxAttempts          int
	CheckUnattendedQuiet bool
	ExpiresAt            time.Time
	Now                  time.Time
}

type EnqueueChannelDeliveryResult struct {
	Delivery        ChannelDelivery
	Inserted        bool
	Replaced        bool
	Deduplicated    bool
	AlreadyTerminal bool
}

type RecordDroppedChannelDeliveryInput struct {
	BindingID            string
	SessionID            string
	RunID                string
	DeliveryKey          string
	SubjectID            string
	Reason               string
	StateVersion         int64
	TerminalReasonCode   string
	CheckUnattendedQuiet bool
	ExpiresAt            time.Time
	Now                  time.Time
}

type ReportChannelDeliveryOutcomeInput struct {
	DeliveryID        string
	Generation        int64
	ClaimToken        string
	Outcome           string
	PlatformMessageID string
	ReasonCode        string
	RetryAfter        time.Duration
	Now               time.Time
}

type ReportChannelDeliveryOutcomeResult struct {
	Delivery         ChannelDelivery
	StaleGeneration  bool
	AttentionChanged bool
}

func (r *Repository) CreateChannelBinding(ctx context.Context, input NewChannelBinding) (ChannelBinding, error) {
	input.BindingID = strings.TrimSpace(input.BindingID)
	input.Platform = strings.TrimSpace(input.Platform)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	input.WorkspaceID = strings.TrimSpace(input.WorkspaceID)
	input.OwnerUserID = strings.TrimSpace(input.OwnerUserID)
	input.DMChannelID = strings.TrimSpace(input.DMChannelID)
	input.SessionID = strings.TrimSpace(input.SessionID)
	if input.ScopeSnapshotJSON == "" {
		input.ScopeSnapshotJSON = "{}"
	}
	if input.BindingID == "" || !ValidChannelPlatform(input.Platform) ||
		input.DisplayName == "" || len([]rune(input.DisplayName)) > maxChannelBindingNameRunes ||
		input.WorkspaceID == "" || len(input.WorkspaceID) > maxChannelIDLen ||
		input.OwnerUserID == "" || len(input.OwnerUserID) > maxChannelIDLen ||
		input.DMChannelID == "" || len(input.DMChannelID) > maxChannelIDLen ||
		len(input.BotTokenCiphertext) == 0 {
		return ChannelBinding{}, ErrChannelBindingInvalid
	}
	switch input.Platform {
	case ChannelPlatformSlack:
		if len(input.AppTokenCiphertext) == 0 {
			return ChannelBinding{}, ErrChannelBindingInvalid
		}
	case ChannelPlatformTelegram:
		if len(input.AppTokenCiphertext) > 0 || len(input.SigningSecretCiphertext) > 0 {
			return ChannelBinding{}, ErrChannelBindingInvalid
		}
	case ChannelPlatformWhatsApp:
		if len(input.AppTokenCiphertext) > 0 || len(input.SigningSecretCiphertext) == 0 {
			return ChannelBinding{}, ErrChannelBindingInvalid
		}
	case ChannelPlatformTeams:
		if len(input.AppTokenCiphertext) == 0 || len(input.SigningSecretCiphertext) > 0 {
			return ChannelBinding{}, ErrChannelBindingInvalid
		}
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ChannelBinding{}, err
	}
	defer func() { _ = tx.Rollback() }()

	ts := now()
	if input.SessionID == "" {
		input.SessionID = ids.New("sess")
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO sessions (id, title, title_origin, status, kind, created_at, updated_at)
			VALUES (?, ?, 'explicit', 'active', 'chat', ?, ?)
		`, input.SessionID, input.DisplayName, ts, ts); err != nil {
			return ChannelBinding{}, err
		}
		// Minimal-context default for channel sessions (CHN-SL-001, CHN-TG-001):
		// cross-session recall is off by default so unrelated chats never leak
		// into third-party channels.
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO session_memory_settings (
				session_id, memory_enabled, persona_enabled, profile_enabled,
				belief_enabled, recall_enabled, updated_at
			) VALUES (?, NULL, NULL, NULL, NULL, 0, ?)
		`, input.SessionID, ts); err != nil {
			return ChannelBinding{}, err
		}
	} else if err := requireChatSessionTx(ctx, tx, input.SessionID); err != nil {
		return ChannelBinding{}, err
	}
	var appCipher any
	if len(input.AppTokenCiphertext) > 0 {
		appCipher = input.AppTokenCiphertext
	}
	var signingCipher any
	if len(input.SigningSecretCiphertext) > 0 {
		signingCipher = input.SigningSecretCiphertext
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO channel_bindings (
			id, platform, display_name, workspace_id, owner_user_id, dm_channel_id, session_id,
			app_token_ciphertext, app_token_hint, bot_token_ciphertext, bot_token_hint,
			signing_secret_ciphertext, signing_secret_hint,
			status, allow_pointer_fallback, scope_snapshot_json,
			consent_granted_at, revoked_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, ?, ?)
	`,
		input.BindingID, input.Platform, input.DisplayName,
		input.WorkspaceID, input.OwnerUserID, input.DMChannelID, input.SessionID,
		appCipher, input.AppTokenHint,
		input.BotTokenCiphertext, input.BotTokenHint,
		signingCipher, input.SigningSecretHint,
		ChannelBindingStatusActive, boolToInt(input.AllowPointerFallback), input.ScopeSnapshotJSON,
		ts, ts, ts,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return ChannelBinding{}, ErrChannelBindingAlreadyExists
		}
		return ChannelBinding{}, err
	}
	binding, err := getChannelBindingTx(ctx, tx, input.BindingID)
	if err != nil {
		return ChannelBinding{}, err
	}
	if err := tx.Commit(); err != nil {
		return ChannelBinding{}, err
	}
	return binding, nil
}

func (r *Repository) GetChannelBinding(ctx context.Context, bindingID string) (ChannelBinding, error) {
	return getChannelBindingTx(ctx, r.db, bindingID)
}

func (r *Repository) GetActiveChannelBindingByTarget(ctx context.Context, platform, workspaceID, ownerUserID, dmChannelID string) (ChannelBinding, error) {
	row := r.db.QueryRowContext(ctx, channelBindingSelectSQL+`
		WHERE platform = ? AND workspace_id = ? AND owner_user_id = ? AND dm_channel_id = ? AND status = 'active'
	`, credentialHeaderBytes, credentialHeaderBytes, credentialHeaderBytes,
		platform, workspaceID, ownerUserID, dmChannelID)
	binding, err := scanChannelBinding(row)
	if errors.Is(err, sql.ErrNoRows) {
		return ChannelBinding{}, ErrChannelBindingNotFound
	}
	return binding, err
}

func (r *Repository) GetActiveChannelBindingBySession(ctx context.Context, sessionID string) (ChannelBinding, error) {
	row := r.db.QueryRowContext(ctx, channelBindingSelectSQL+`
		WHERE session_id = ? AND status = 'active'
	`, credentialHeaderBytes, credentialHeaderBytes, credentialHeaderBytes, sessionID)
	binding, err := scanChannelBinding(row)
	if errors.Is(err, sql.ErrNoRows) {
		return ChannelBinding{}, ErrChannelBindingNotFound
	}
	return binding, err
}

func (r *Repository) ListChannelBindings(ctx context.Context) ([]ChannelBinding, error) {
	rows, err := r.db.QueryContext(ctx, channelBindingSelectSQL+`
		ORDER BY CASE status WHEN 'active' THEN 0 ELSE 1 END, created_at DESC, id DESC
	`, credentialHeaderBytes, credentialHeaderBytes, credentialHeaderBytes)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []ChannelBinding
	for rows.Next() {
		b, err := scanChannelBinding(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *Repository) ListActiveChannelBindingsByPlatform(ctx context.Context, platform string) ([]ChannelBinding, error) {
	rows, err := r.db.QueryContext(ctx, channelBindingSelectSQL+`
		WHERE platform = ? AND status = 'active'
		ORDER BY created_at ASC, id ASC
	`, credentialHeaderBytes, credentialHeaderBytes, credentialHeaderBytes, platform)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []ChannelBinding
	for rows.Next() {
		b, err := scanChannelBinding(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *Repository) GetSealedChannelBindingTokens(ctx context.Context, bindingID string) (SealedChannelBindingTokens, error) {
	var result SealedChannelBindingTokens
	var appCipher, botCipher, signCipher []byte
	err := r.db.QueryRowContext(ctx, `
		SELECT id, platform, workspace_id, owner_user_id, dm_channel_id, session_id, status,
		       app_token_ciphertext, bot_token_ciphertext, signing_secret_ciphertext
		FROM channel_bindings
		WHERE id = ?
	`, bindingID).Scan(
		&result.BindingID, &result.Platform, &result.WorkspaceID, &result.OwnerUserID,
		&result.DMChannelID, &result.SessionID, &result.Status,
		&appCipher, &botCipher, &signCipher,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return SealedChannelBindingTokens{}, ErrChannelBindingNotFound
	}
	if err != nil {
		return SealedChannelBindingTokens{}, err
	}
	if result.Status != ChannelBindingStatusActive || len(botCipher) == 0 ||
		(result.Platform == ChannelPlatformSlack && len(appCipher) == 0) ||
		(result.Platform == ChannelPlatformWhatsApp && len(signCipher) == 0) ||
		(result.Platform == ChannelPlatformTeams && len(appCipher) == 0) {
		return SealedChannelBindingTokens{}, ErrChannelBindingRevoked
	}
	if len(appCipher) > 0 {
		result.AppTokenCiphertext = append([]byte(nil), appCipher...)
	}
	result.BotTokenCiphertext = append([]byte(nil), botCipher...)
	if len(signCipher) > 0 {
		result.SigningSecretCiphertext = append([]byte(nil), signCipher...)
	}
	return result, nil
}

func (r *Repository) RotateChannelBindingTokens(
	ctx context.Context,
	bindingID string,
	appCipher []byte, appHint string,
	botCipher []byte, botHint string,
	signCipher []byte, signHint string,
	updateSigning bool,
	scopeSnapshotJSON string,
) (ChannelBinding, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ChannelBinding{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var platform, status, curScopeSnapshot string
	var curApp, curBot, curSign []byte
	var curAppHint, curBotHint, curSignHint string
	err = tx.QueryRowContext(ctx, `
		SELECT platform, status, app_token_ciphertext, app_token_hint,
		       bot_token_ciphertext, bot_token_hint,
		       signing_secret_ciphertext, signing_secret_hint,
		       scope_snapshot_json
		FROM channel_bindings
		WHERE id = ?
	`, bindingID).Scan(&platform, &status, &curApp, &curAppHint, &curBot, &curBotHint, &curSign, &curSignHint, &curScopeSnapshot)
	if errors.Is(err, sql.ErrNoRows) {
		return ChannelBinding{}, ErrChannelBindingNotFound
	}
	if err != nil {
		return ChannelBinding{}, err
	}
	if status != ChannelBindingStatusActive {
		return ChannelBinding{}, ErrChannelBindingRevoked
	}
	switch platform {
	case ChannelPlatformTelegram:
		if len(appCipher) > 0 || updateSigning {
			return ChannelBinding{}, ErrChannelBindingInvalid
		}
	case ChannelPlatformWhatsApp:
		if len(appCipher) > 0 || (updateSigning && len(signCipher) == 0) {
			return ChannelBinding{}, ErrChannelBindingInvalid
		}
	case ChannelPlatformTeams:
		if updateSigning {
			return ChannelBinding{}, ErrChannelBindingInvalid
		}
	}
	var nextApp any
	nextAppHint := curAppHint
	if len(appCipher) > 0 {
		nextApp = appCipher
		nextAppHint = appHint
	} else if len(curApp) > 0 {
		nextApp = curApp
	}
	nextBot, nextBotHint := curBot, curBotHint
	if len(botCipher) > 0 {
		nextBot, nextBotHint = botCipher, botHint
	}
	var nextSign any
	nextSignHint := curSignHint
	if updateSigning {
		if len(signCipher) > 0 {
			nextSign = signCipher
			nextSignHint = signHint
		} else {
			nextSign = nil
			nextSignHint = ""
		}
	} else if len(curSign) > 0 {
		nextSign = curSign
	}
	nextScopeSnapshot := curScopeSnapshot
	if scopeSnapshotJSON != "" {
		nextScopeSnapshot = scopeSnapshotJSON
	}
	ts := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE channel_bindings
		SET app_token_ciphertext = ?, app_token_hint = ?,
		    bot_token_ciphertext = ?, bot_token_hint = ?,
		    signing_secret_ciphertext = ?, signing_secret_hint = ?,
		    scope_snapshot_json = ?,
		    updated_at = ?
		WHERE id = ?
	`, nextApp, nextAppHint, nextBot, nextBotHint, nextSign, nextSignHint, nextScopeSnapshot, ts, bindingID); err != nil {
		return ChannelBinding{}, err
	}
	updated, err := getChannelBindingTx(ctx, tx, bindingID)
	if err != nil {
		return ChannelBinding{}, err
	}
	if err := tx.Commit(); err != nil {
		return ChannelBinding{}, err
	}
	return updated, nil
}

// RevokeChannelBinding destroys all sealed adapter tokens and immediately drops
// every unsent/deferred outbound delivery for the binding as content-free.
func (r *Repository) RevokeChannelBinding(ctx context.Context, bindingID string) (ChannelBinding, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ChannelBinding{}, err
	}
	defer func() { _ = tx.Rollback() }()

	ts := now()
	res, err := tx.ExecContext(ctx, `
		UPDATE channel_bindings
		SET status = ?,
		    app_token_ciphertext = NULL, app_token_hint = '',
		    bot_token_ciphertext = NULL, bot_token_hint = '',
		    signing_secret_ciphertext = NULL, signing_secret_hint = '',
		    revoked_at = ?, updated_at = ?
		WHERE id = ? AND status != ?
	`, ChannelBindingStatusRevoked, ts, ts, bindingID, ChannelBindingStatusRevoked)
	if err != nil {
		return ChannelBinding{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return ChannelBinding{}, err
	}
	binding, err := getChannelBindingTx(ctx, tx, bindingID)
	if err != nil {
		return ChannelBinding{}, err
	}
	if affected == 0 {
		return ChannelBinding{}, ErrChannelBindingAlreadyRevoked
	}
	// Withdraw any unsent deliveries so nothing goes out after revocation.
	if _, err := tx.ExecContext(ctx, `
		UPDATE channel_deliveries
		SET status = ?, payload_text = '', terminal_reason_code = 'binding_revoked',
		    claim_token = NULL, claim_expires_at = NULL, updated_at = ?
		WHERE binding_id = ? AND status IN ('queued', 'deferred')
	`, ChannelDeliveryStatusDropped, ts, bindingID); err != nil {
		return ChannelBinding{}, err
	}
	// PRS-001: surface any active due_reminder whose pending channel send was
	// just dropped by binding revocation as explicitly missed in Needs-you.
	if _, err := tx.ExecContext(ctx, `
		UPDATE reminders
		SET status = ?, delivery_status = ?, delivery_reason_code = 'binding_revoked', updated_at = ?
		WHERE channel_binding_id = ?
		  AND status = ?
		  AND delivery_status = ?
	`, ReminderStatusDue, ReminderDeliveryMissed, ts, bindingID, ReminderStatusDelivered, ReminderDeliveryQueued); err != nil {
		return ChannelBinding{}, err
	}
	if err := tx.Commit(); err != nil {
		return ChannelBinding{}, err
	}
	return binding, nil
}

func (r *Repository) DeleteChannelBinding(ctx context.Context, bindingID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	ts := now()
	// PRS-001: surface any queued due_reminder targeting this binding before
	// deleting the binding cascades channel_deliveries away.
	if _, err := tx.ExecContext(ctx, `
		UPDATE reminders
		SET status = ?, delivery_status = ?, delivery_reason_code = 'channel_binding_deleted', updated_at = ?
		WHERE channel_binding_id = ?
		  AND status = ?
		  AND delivery_status IN (?, ?)
	`, ReminderStatusDue, ReminderDeliveryMissed, ts, bindingID,
		ReminderStatusDelivered, ReminderDeliveryQueued, ReminderDeliveryNone); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM channel_bindings WHERE id = ?`, bindingID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrChannelBindingNotFound
	}
	return tx.Commit()
}

// GetChannelInboundEventByRunID looks up the originating channel inbound event
// for runID so outbound watchers only ever deliver replies for runs that
// actually entered from that channel binding.
func (r *Repository) GetChannelInboundEventByRunID(ctx context.Context, runID string) (ChannelInboundEvent, bool, error) {
	var event ChannelInboundEvent
	err := r.db.QueryRowContext(ctx, `
		SELECT binding_id, session_id, platform_event_id, run_id, message_id, created_at, expires_at
		FROM channel_inbound_events
		WHERE run_id = ?
		LIMIT 1
	`, runID).Scan(
		&event.BindingID, &event.SessionID, &event.PlatformEventID,
		&event.RunID, &event.MessageID, &event.CreatedAt, &event.ExpiresAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return ChannelInboundEvent{}, false, nil
	}
	if err != nil {
		return ChannelInboundEvent{}, false, err
	}
	return event, true, nil
}

// UnreconciledChannelRun is a terminal channel-originated run that does not
// yet have a durable outbound delivery ledger row (for example after a crash
// or restart between run completion and watcher enqueue).
type UnreconciledChannelRun struct {
	Binding          ChannelBinding
	RunID            string
	RunStatus        string
	AssistantContent string
}

// ListUnreconciledTerminalChannelRuns finds terminal channel-originated runs
// whose binding is still active and that have no turn_reply / usable_result
// delivery row yet (CHN-002 crash recovery).
func (r *Repository) ListUnreconciledTerminalChannelRuns(ctx context.Context, limit int) ([]UnreconciledChannelRun, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT cie.binding_id, r.id, r.status, COALESCE(m.content, '')
		FROM channel_inbound_events cie
		JOIN channel_bindings cb ON cb.id = cie.binding_id
		JOIN agent_runs r ON r.id = cie.run_id
		LEFT JOIN messages m ON m.id = r.assistant_message_id
		WHERE cb.status = 'active'
		  AND r.status IN ('completed', 'failed')
		  AND NOT EXISTS (
		    SELECT 1 FROM channel_deliveries d
		    WHERE d.binding_id = cie.binding_id
		      AND d.run_id = r.id
		      AND d.reason IN ('turn_reply', 'usable_result')
		  )
		ORDER BY r.created_at ASC, r.id ASC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	type rawRow struct {
		bindingID, runID, runStatus, content string
	}
	var raw []rawRow
	for rows.Next() {
		var item rawRow
		if err := rows.Scan(&item.bindingID, &item.runID, &item.runStatus, &item.content); err != nil {
			_ = rows.Close()
			return nil, err
		}
		raw = append(raw, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()

	out := make([]UnreconciledChannelRun, 0, len(raw))
	for _, item := range raw {
		binding, err := r.GetChannelBinding(ctx, item.bindingID)
		if err != nil {
			if errors.Is(err, ErrChannelBindingNotFound) {
				continue
			}
			return nil, err
		}
		if binding.Status != ChannelBindingStatusActive {
			continue
		}
		out = append(out, UnreconciledChannelRun{
			Binding:          binding,
			RunID:            item.runID,
			RunStatus:        item.runStatus,
			AssistantContent: item.content,
		})
	}
	return out, nil
}

// DecideAutomationResultPushInput configures one atomic F14.2 outward result
// push decision for a terminal automation run.
type DecideAutomationResultPushInput struct {
	RunID                   string
	MaxPayloadBytes         int
	ExplicitMaxPayloadBytes bool
	Now                     time.Time
}

// DecideAutomationResultPushResult reports the durable decision recorded on
// automation_runs.result_push_state (and any channel delivery written in the
// same transaction).
type DecideAutomationResultPushResult struct {
	State          string
	Delivery       ChannelDelivery
	Enqueued       bool
	Dropped        bool
	AlreadyDecided bool
	NotTerminal    bool
}

// DecideAutomationResultPush atomically evaluates and records the permanent
// outward push decision for an automation run inside one SQLite transaction:
//   - Runs not in result_push_state='pending' (legacy, already decided, or
//     fired without a push binding) are never touched or re-sent, even after
//     7-day channel_deliveries retention pruning.
//   - Ineligible runs (policy='never', failures_only on completed, deleted
//     session, or missing/revoked binding) are permanently marked 'ineligible'.
//   - Runs fenced by unattendedWorkFencedTx are permanently marked 'suppressed'
//     so lifting the owner quiet switch never floods old results.
//   - Eligible runs write their channel_deliveries row (owned by the
//     automation's own session_id) and mark result_push_state='enqueued' in
//     the exact same transaction.
func (r *Repository) DecideAutomationResultPush(ctx context.Context, input DecideAutomationResultPushInput) (DecideAutomationResultPushResult, error) {
	runID := strings.TrimSpace(input.RunID)
	if runID == "" {
		return DecideAutomationResultPushResult{AlreadyDecided: true}, nil
	}
	nowTime := input.Now.UTC()
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	ts := FormatTimestamp(nowTime)

	curDB := r.CurrentDB()
	if curDB == nil {
		return DecideAutomationResultPushResult{AlreadyDecided: true}, nil
	}
	tx, err := curDB.BeginTx(ctx, nil)
	if err != nil {
		return DecideAutomationResultPushResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var pushState, autoName, policy, bindingID, runSessionID, runStatus, deletionState, assistantContent string
	err = tx.QueryRowContext(ctx, `
		SELECT ar.result_push_state, a.name, COALESCE(a.result_push_policy, 'failures_only'),
		       COALESCE(a.result_channel_binding_id, ''), r.session_id, r.status,
		       s.deletion_state, COALESCE(m.content, '')
		FROM automation_runs ar
		JOIN automations a ON a.id = ar.automation_id
		JOIN agent_runs r ON r.id = ar.run_id
		JOIN sessions s ON s.id = r.session_id
		LEFT JOIN messages m ON m.id = r.assistant_message_id
		WHERE ar.run_id = ?
	`, runID).Scan(
		&pushState, &autoName, &policy, &bindingID,
		&runSessionID, &runStatus, &deletionState, &assistantContent,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return DecideAutomationResultPushResult{AlreadyDecided: true}, tx.Commit()
	}
	if err != nil {
		return DecideAutomationResultPushResult{}, err
	}
	if pushState != AutomationRunPushStatePending {
		return DecideAutomationResultPushResult{State: pushState, AlreadyDecided: true}, tx.Commit()
	}
	if runStatus != "completed" && runStatus != "failed" {
		if runStatus == "cancelled" {
			if _, err := tx.ExecContext(ctx, `
				UPDATE automation_runs SET result_push_state = ?, result_push_decided_at = ? WHERE run_id = ?
			`, AutomationRunPushStateIneligible, ts, runID); err != nil {
				return DecideAutomationResultPushResult{}, err
			}
			return DecideAutomationResultPushResult{State: AutomationRunPushStateIneligible}, tx.Commit()
		}
		return DecideAutomationResultPushResult{State: pushState, NotTerminal: true}, tx.Commit()
	}

	markDecision := func(state string) (DecideAutomationResultPushResult, error) {
		if _, err := tx.ExecContext(ctx, `
			UPDATE automation_runs SET result_push_state = ?, result_push_decided_at = ? WHERE run_id = ?
		`, state, ts, runID); err != nil {
			return DecideAutomationResultPushResult{}, err
		}
		if err := tx.Commit(); err != nil {
			return DecideAutomationResultPushResult{}, err
		}
		return DecideAutomationResultPushResult{State: state}, nil
	}

	normPolicy := normalizeAutomationResultPushPolicy(policy)
	if deletionState != "active" || strings.TrimSpace(bindingID) == "" ||
		normPolicy == AutomationResultPushNever ||
		(normPolicy == AutomationResultPushFailuresOnly && runStatus != "failed") {
		return markDecision(AutomationRunPushStateIneligible)
	}

	// TUR-028a: check quiet switch inside the decision transaction; a quiet-
	// suppressed run stays permanently suppressed rather than bursting later.
	fenced, err := unattendedWorkFencedTx(ctx, tx)
	if err != nil {
		return DecideAutomationResultPushResult{}, err
	}
	if fenced {
		return markDecision(AutomationRunPushStateSuppressed)
	}

	binding, err := getChannelBindingTx(ctx, tx, bindingID)
	if errors.Is(err, ErrChannelBindingNotFound) || (err == nil && binding.Status != ChannelBindingStatusActive) {
		return markDecision(AutomationRunPushStateIneligible)
	}
	if err != nil {
		return DecideAutomationResultPushResult{}, err
	}

	var text string
	if runStatus == "failed" {
		text = fmt.Sprintf("Automation %q failed in Turing. Open the Turing app for details.", autoName)
	} else {
		reply := strings.TrimSpace(assistantContent)
		if reply == "" {
			text = fmt.Sprintf("Automation %q completed in Turing. Open the Turing app to view the conversation.", autoName)
		} else {
			text = fmt.Sprintf("Automation %q completed:\n%s", autoName, reply)
		}
	}

	deliveryKey := "automation_result:" + runID
	oversize := ExceedsChannelPlatformPayloadLimit(binding.Platform, text, input.MaxPayloadBytes, input.ExplicitMaxPayloadBytes)
	if oversize && !binding.AllowPointerFallback {
		dropped, err := recordDroppedChannelDeliveryTx(ctx, tx, RecordDroppedChannelDeliveryInput{
			BindingID:          binding.BindingID,
			SessionID:          runSessionID,
			RunID:              runID,
			DeliveryKey:        deliveryKey,
			SubjectID:          runID,
			Reason:             ChannelDeliveryReasonUsableResult,
			StateVersion:       1,
			TerminalReasonCode: "payload_oversize_refused",
			Now:                nowTime,
		})
		if err != nil {
			return DecideAutomationResultPushResult{}, err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE automation_runs SET result_push_state = ?, result_push_decided_at = ? WHERE run_id = ?
		`, AutomationRunPushStateEnqueued, ts, runID); err != nil {
			return DecideAutomationResultPushResult{}, err
		}
		if err := tx.Commit(); err != nil {
			return DecideAutomationResultPushResult{}, err
		}
		return DecideAutomationResultPushResult{
			State:    AutomationRunPushStateEnqueued,
			Delivery: dropped,
			Dropped:  dropped.Status == ChannelDeliveryStatusDropped,
		}, nil
	}

	isPointer := false
	if oversize {
		text = fmt.Sprintf("Result ready in Turing (%s). The full output exceeds this channel's size limit; open the Turing app to view it.", binding.DisplayName)
		isPointer = true
	}
	res, err := enqueueChannelDeliveryTx(ctx, tx, EnqueueChannelDeliveryInput{
		BindingID:     binding.BindingID,
		SessionID:     runSessionID,
		RunID:         runID,
		DeliveryKey:   deliveryKey,
		SubjectID:     runID,
		Reason:        ChannelDeliveryReasonUsableResult,
		StateVersion:  1,
		PayloadText:   text,
		IsPointerOnly: isPointer,
		Now:           nowTime,
	})
	if err != nil {
		return DecideAutomationResultPushResult{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE automation_runs SET result_push_state = ?, result_push_decided_at = ? WHERE run_id = ?
	`, AutomationRunPushStateEnqueued, ts, runID); err != nil {
		return DecideAutomationResultPushResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return DecideAutomationResultPushResult{}, err
	}
	return DecideAutomationResultPushResult{
		State:    AutomationRunPushStateEnqueued,
		Delivery: res.Delivery,
		Enqueued: res.Inserted || res.Replaced,
	}, nil
}

// ListUnreconciledTerminalAutomationRuns finds terminal automation runs whose
// durable result_push_state is still 'pending' (for example after a crash or
// restart between run completion and watcher handling). Never re-selects runs
// whose push was already decided, suppressed by quiet, or fired before a
// channel binding was configured.
func (r *Repository) ListUnreconciledTerminalAutomationRuns(ctx context.Context, limit int) ([]string, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	curDB := r.CurrentDB()
	if curDB == nil {
		return nil, nil
	}
	rows, err := curDB.QueryContext(ctx, `
		SELECT ar.run_id
		FROM automation_runs ar
		JOIN agent_runs r ON r.id = ar.run_id
		WHERE ar.result_push_state = 'pending'
		  AND r.status IN ('completed', 'failed', 'cancelled')
		ORDER BY r.created_at ASC, ar.run_id ASC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var runID string
		if err := rows.Scan(&runID); err != nil {
			return nil, err
		}
		out = append(out, runID)
	}
	return out, rows.Err()
}

// GetChannelInboundEvent checks whether platformEventID was already accepted
// for bindingID.
func (r *Repository) GetChannelInboundEvent(ctx context.Context, bindingID, platformEventID string) (ChannelInboundEvent, bool, error) {
	var event ChannelInboundEvent
	err := r.db.QueryRowContext(ctx, `
		SELECT binding_id, session_id, platform_event_id, run_id, message_id, created_at, expires_at
		FROM channel_inbound_events
		WHERE binding_id = ? AND platform_event_id = ?
	`, bindingID, platformEventID).Scan(
		&event.BindingID, &event.SessionID, &event.PlatformEventID,
		&event.RunID, &event.MessageID, &event.CreatedAt, &event.ExpiresAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return ChannelInboundEvent{}, false, nil
	}
	if err != nil {
		return ChannelInboundEvent{}, false, err
	}
	return event, true, nil
}

// LatestChannelInboundEventTime returns the timestamp of the most recent
// accepted inbound owner message for bindingID (used for WhatsApp's 24-hour
// customer service messaging window check).
func (r *Repository) LatestChannelInboundEventTime(ctx context.Context, bindingID string) (time.Time, bool, error) {
	var raw sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT MAX(created_at)
		FROM channel_inbound_events
		WHERE binding_id = ?
	`, bindingID).Scan(&raw)
	if err != nil {
		return time.Time{}, false, err
	}
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		return time.Time{}, false, nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(raw.String))
	if err != nil {
		return time.Time{}, false, nil
	}
	return parsed.UTC(), true, nil
}

// WakeDeferredChannelDeliveries moves any deferred deliveries for bindingID
// whose next_attempt_at is still in the future back to nowTime so reopening a
// platform window (e.g. WhatsApp 24-hour window or Teams serviceUrl pinning)
// drains queued replies immediately instead of stalling behind backoff.
func (r *Repository) WakeDeferredChannelDeliveries(ctx context.Context, bindingID string, nowTime time.Time) (int64, error) {
	if strings.TrimSpace(bindingID) == "" {
		return 0, nil
	}
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	} else {
		nowTime = nowTime.UTC()
	}
	ts := FormatTimestamp(nowTime)
	res, err := r.db.ExecContext(ctx, `
		UPDATE channel_deliveries
		SET next_attempt_at = ?, updated_at = ?
		WHERE binding_id = ? AND status = ? AND next_attempt_at > ?
	`, ts, ts, bindingID, ChannelDeliveryStatusDeferred, ts)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// MarkSentChannelDeliveryFailed reconciles an asynchronous platform failure
// callback (e.g. Meta WhatsApp Cloud statuses[].status == "failed") against a
// previously accepted `sent` delivery row, clearing its payload into a
// content-free `dropped` ledger entry and surfacing any linked due_reminder
// back to Needs-you inside one transaction.
func (r *Repository) MarkSentChannelDeliveryFailed(
	ctx context.Context,
	bindingID, platformMessageID, reasonCode string,
	nowTime time.Time,
) (ChannelDelivery, bool, bool, error) {
	bindingID = strings.TrimSpace(bindingID)
	platformMessageID = strings.TrimSpace(platformMessageID)
	reasonCode = strings.TrimSpace(reasonCode)
	if bindingID == "" || platformMessageID == "" {
		return ChannelDelivery{}, false, false, nil
	}
	if reasonCode == "" {
		reasonCode = "platform_delivery_failed"
	}
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	} else {
		nowTime = nowTime.UTC()
	}
	ts := FormatTimestamp(nowTime)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ChannelDelivery{}, false, false, err
	}
	defer func() { _ = tx.Rollback() }()

	var deliveryID string
	err = tx.QueryRowContext(ctx, `
		SELECT id
		FROM channel_deliveries
		WHERE binding_id = ? AND platform_message_id = ? AND status = ?
		LIMIT 1
	`, bindingID, platformMessageID, ChannelDeliveryStatusSent).Scan(&deliveryID)
	if errors.Is(err, sql.ErrNoRows) {
		return ChannelDelivery{}, false, false, tx.Commit()
	}
	if err != nil {
		return ChannelDelivery{}, false, false, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE channel_deliveries
		SET status = ?, payload_text = '', terminal_reason_code = ?,
		    claim_token = NULL, claim_expires_at = NULL, updated_at = ?
		WHERE id = ? AND status = ?
	`, ChannelDeliveryStatusDropped, reasonCode, ts, deliveryID, ChannelDeliveryStatusSent); err != nil {
		return ChannelDelivery{}, false, false, err
	}
	updated, err := getChannelDeliveryTx(ctx, tx, deliveryID)
	if err != nil {
		return ChannelDelivery{}, false, false, err
	}
	attentionChanged, err := syncReminderDeliveryOutcomeTx(ctx, tx, updated, ts)
	if err != nil {
		return ChannelDelivery{}, false, false, err
	}
	if err := tx.Commit(); err != nil {
		return ChannelDelivery{}, false, false, err
	}
	return updated, true, attentionChanged, nil
}

// UpdateChannelBindingScopeSnapshot persists updated validated scope metadata
// (such as a pinned Microsoft Teams Bot Framework serviceUrl) on an active
// binding without altering its credentials or target identity.
func (r *Repository) UpdateChannelBindingScopeSnapshot(ctx context.Context, bindingID, scopeSnapshotJSON string) error {
	if strings.TrimSpace(bindingID) == "" || strings.TrimSpace(scopeSnapshotJSON) == "" {
		return ErrChannelBindingInvalid
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE channel_bindings
		SET scope_snapshot_json = ?, updated_at = ?
		WHERE id = ? AND status = ?
	`, scopeSnapshotJSON, now(), bindingID, ChannelBindingStatusActive)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrChannelBindingNotFound
	}
	return nil
}

// RecordChannelInboundEvent persists the dedup record for an accepted bound
// owner DM event. Returns (existing, false, nil) if another concurrent call
// already recorded the same (bindingID, platformEventID).
func (r *Repository) RecordChannelInboundEvent(ctx context.Context, event ChannelInboundEvent) (ChannelInboundEvent, bool, error) {
	if event.BindingID == "" || event.SessionID == "" ||
		event.PlatformEventID == "" || len(event.PlatformEventID) > maxChannelEventIDLen ||
		event.RunID == "" {
		return ChannelInboundEvent{}, false, ErrChannelBindingInvalid
	}
	if event.CreatedAt == "" {
		event.CreatedAt = now()
	}
	if event.ExpiresAt == "" {
		event.ExpiresAt = FormatTimestamp(time.Now().UTC().Add(DefaultChannelRetention))
	}
	res, err := r.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO channel_inbound_events (
			binding_id, session_id, platform_event_id, run_id, message_id, created_at, expires_at
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`, event.BindingID, event.SessionID, event.PlatformEventID, event.RunID, event.MessageID, event.CreatedAt, event.ExpiresAt)
	if err != nil {
		return ChannelInboundEvent{}, false, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return ChannelInboundEvent{}, false, err
	}
	if affected == 1 {
		return event, true, nil
	}
	existing, found, err := r.GetChannelInboundEvent(ctx, event.BindingID, event.PlatformEventID)
	if err != nil {
		return ChannelInboundEvent{}, false, err
	}
	if !found {
		return event, false, nil
	}
	return existing, false, nil
}

// EnqueueChannelDelivery inserts or monotonically supersedes one row in
// channel_deliveries (CHN-002, F14, F21).
func (r *Repository) EnqueueChannelDelivery(ctx context.Context, input EnqueueChannelDeliveryInput) (EnqueueChannelDeliveryResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return EnqueueChannelDeliveryResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := enqueueChannelDeliveryTx(ctx, tx, input)
	if err != nil {
		return EnqueueChannelDeliveryResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return EnqueueChannelDeliveryResult{}, err
	}
	return res, nil
}

func enqueueChannelDeliveryTx(ctx context.Context, tx *sql.Tx, input EnqueueChannelDeliveryInput) (EnqueueChannelDeliveryResult, error) {
	if !ValidChannelDeliveryReason(input.Reason) {
		return EnqueueChannelDeliveryResult{}, ErrChannelDeliveryReasonInvalid
	}
	if strings.TrimSpace(input.BindingID) == "" ||
		strings.TrimSpace(input.DeliveryKey) == "" ||
		strings.TrimSpace(input.SubjectID) == "" ||
		strings.TrimSpace(input.PayloadText) == "" {
		return EnqueueChannelDeliveryResult{}, ErrChannelBindingInvalid
	}
	if input.StateVersion <= 0 {
		input.StateVersion = 1
	}
	if input.MaxAttempts <= 0 {
		input.MaxAttempts = DefaultChannelDeliveryMaxAttempts
	}
	nowTime := input.Now.UTC()
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	expiresAt := input.ExpiresAt.UTC()
	if expiresAt.IsZero() {
		expiresAt = nowTime.Add(DefaultChannelRetention)
	}
	ts := FormatTimestamp(nowTime)
	expTS := FormatTimestamp(expiresAt)

	if input.CheckUnattendedQuiet {
		fenced, err := unattendedWorkFencedTx(ctx, tx)
		if err != nil {
			return EnqueueChannelDeliveryResult{}, err
		}
		if fenced {
			return EnqueueChannelDeliveryResult{}, ErrUnattendedWorkFenced
		}
	}

	var bindingStatus, bindingSessionID string
	err := tx.QueryRowContext(ctx, `SELECT status, session_id FROM channel_bindings WHERE id = ?`, input.BindingID).
		Scan(&bindingStatus, &bindingSessionID)
	if errors.Is(err, sql.ErrNoRows) {
		return EnqueueChannelDeliveryResult{}, ErrChannelBindingNotFound
	}
	if err != nil {
		return EnqueueChannelDeliveryResult{}, err
	}
	if bindingStatus != ChannelBindingStatusActive {
		return EnqueueChannelDeliveryResult{}, ErrChannelBindingRevoked
	}
	sessionID := input.SessionID
	if sessionID == "" {
		sessionID = bindingSessionID
	}

	existing, found, err := getChannelDeliveryByKeyTx(ctx, tx, input.BindingID, input.DeliveryKey)
	if err != nil {
		return EnqueueChannelDeliveryResult{}, err
	}
	if found {
		switch existing.Status {
		case ChannelDeliveryStatusDropped, ChannelDeliveryStatusGone, ChannelDeliveryStatusExpired:
			// F21: a dropped/gone/expired row keeps its content-free record
			// and is never queued again.
			return EnqueueChannelDeliveryResult{Delivery: existing, AlreadyTerminal: true}, nil
		case ChannelDeliveryStatusSent, ChannelDeliveryStatusUncertain:
			// F14/F21: what was sent or became uncertain stays recorded and
			// is never silently replayed or overwritten.
			return EnqueueChannelDeliveryResult{
				Delivery:        existing,
				Deduplicated:    input.StateVersion <= existing.StateVersion,
				AlreadyTerminal: true,
			}, nil
		default:
			if input.StateVersion <= existing.StateVersion {
				return EnqueueChannelDeliveryResult{Delivery: existing, Deduplicated: true}, nil
			}
			// Newer state version supersedes the unsent/deferred/in-flight
			// payload and bumps generation so any older in-flight attempt is
			// fenced out.
			newGen := existing.Generation + 1
			if _, err := tx.ExecContext(ctx, `
				UPDATE channel_deliveries
				SET run_id = ?, subject_id = ?, reason = ?,
				    state_version = ?, generation = ?, status = ?,
				    payload_text = ?, is_pointer_only = ?,
				    attempt_count = 0, max_attempts = ?,
				    next_attempt_at = ?, claim_token = NULL, claim_expires_at = NULL,
				    terminal_reason_code = '', updated_at = ?, expires_at = ?
				WHERE id = ?
			`,
				nullableText(input.RunID), input.SubjectID, input.Reason,
				input.StateVersion, newGen, ChannelDeliveryStatusQueued,
				input.PayloadText, boolToInt(input.IsPointerOnly),
				input.MaxAttempts, ts, ts, expTS, existing.DeliveryID,
			); err != nil {
				return EnqueueChannelDeliveryResult{}, err
			}
			updated, err := getChannelDeliveryTx(ctx, tx, existing.DeliveryID)
			if err != nil {
				return EnqueueChannelDeliveryResult{}, err
			}
			return EnqueueChannelDeliveryResult{Delivery: updated, Replaced: true}, nil
		}
	}

	var nextSeq int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(sequence), 0) + 1 FROM channel_deliveries WHERE binding_id = ?`, input.BindingID).Scan(&nextSeq); err != nil {
		return EnqueueChannelDeliveryResult{}, err
	}
	deliveryID := ids.New("chd")
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO channel_deliveries (
			id, binding_id, session_id, run_id, delivery_key, subject_id, reason,
			state_version, generation, sequence, status, payload_text, is_pointer_only,
			attempt_count, max_attempts, next_attempt_at, last_attempt_at,
			claim_token, claim_expires_at, platform_message_id, terminal_reason_code,
			created_at, updated_at, expires_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?, ?, 0, ?, ?, NULL, NULL, NULL, '', '', ?, ?, ?)
	`,
		deliveryID, input.BindingID, sessionID, nullableText(input.RunID),
		input.DeliveryKey, input.SubjectID, input.Reason,
		input.StateVersion, nextSeq, ChannelDeliveryStatusQueued,
		input.PayloadText, boolToInt(input.IsPointerOnly),
		input.MaxAttempts, ts, ts, ts, expTS,
	); err != nil {
		return EnqueueChannelDeliveryResult{}, err
	}
	inserted, err := getChannelDeliveryTx(ctx, tx, deliveryID)
	if err != nil {
		return EnqueueChannelDeliveryResult{}, err
	}
	return EnqueueChannelDeliveryResult{Delivery: inserted, Inserted: true}, nil
}

// RecordDroppedChannelDelivery writes a content-free dropped ledger row (for
// example when an oversize deliverable is refused under F14.4).
func (r *Repository) RecordDroppedChannelDelivery(ctx context.Context, input RecordDroppedChannelDeliveryInput) (ChannelDelivery, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ChannelDelivery{}, err
	}
	defer func() { _ = tx.Rollback() }()

	dropped, err := recordDroppedChannelDeliveryTx(ctx, tx, input)
	if err != nil {
		return ChannelDelivery{}, err
	}
	if err := tx.Commit(); err != nil {
		return ChannelDelivery{}, err
	}
	return dropped, nil
}

func recordDroppedChannelDeliveryTx(ctx context.Context, tx *sql.Tx, input RecordDroppedChannelDeliveryInput) (ChannelDelivery, error) {
	if !ValidChannelDeliveryReason(input.Reason) {
		return ChannelDelivery{}, ErrChannelDeliveryReasonInvalid
	}
	if strings.TrimSpace(input.BindingID) == "" ||
		strings.TrimSpace(input.DeliveryKey) == "" ||
		strings.TrimSpace(input.SubjectID) == "" ||
		strings.TrimSpace(input.TerminalReasonCode) == "" {
		return ChannelDelivery{}, ErrChannelBindingInvalid
	}
	if input.StateVersion <= 0 {
		input.StateVersion = 1
	}
	nowTime := input.Now.UTC()
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	expiresAt := input.ExpiresAt.UTC()
	if expiresAt.IsZero() {
		expiresAt = nowTime.Add(DefaultChannelRetention)
	}
	ts := FormatTimestamp(nowTime)
	expTS := FormatTimestamp(expiresAt)

	if input.CheckUnattendedQuiet {
		fenced, err := unattendedWorkFencedTx(ctx, tx)
		if err != nil {
			return ChannelDelivery{}, err
		}
		if fenced {
			return ChannelDelivery{}, ErrUnattendedWorkFenced
		}
	}

	var bindingSessionID string
	err := tx.QueryRowContext(ctx, `SELECT session_id FROM channel_bindings WHERE id = ?`, input.BindingID).Scan(&bindingSessionID)
	if errors.Is(err, sql.ErrNoRows) {
		return ChannelDelivery{}, ErrChannelBindingNotFound
	}
	if err != nil {
		return ChannelDelivery{}, err
	}
	sessionID := input.SessionID
	if sessionID == "" {
		sessionID = bindingSessionID
	}
	if existing, found, err := getChannelDeliveryByKeyTx(ctx, tx, input.BindingID, input.DeliveryKey); err != nil {
		return ChannelDelivery{}, err
	} else if found {
		// F14: if a newer state_version is refused as oversize while an older
		// version is still unsent/in-flight/deferred, withdraw the older
		// payload and bump generation so any stale attempt is fenced out.
		if input.StateVersion > existing.StateVersion &&
			(existing.Status == ChannelDeliveryStatusQueued ||
				existing.Status == ChannelDeliveryStatusDeferred ||
				existing.Status == ChannelDeliveryStatusInFlight) {
			if _, err := tx.ExecContext(ctx, `
				UPDATE channel_deliveries
				SET run_id = ?, subject_id = ?, reason = ?,
				    state_version = ?, generation = ?, status = ?,
				    payload_text = '', is_pointer_only = 0,
				    claim_token = NULL, claim_expires_at = NULL,
				    terminal_reason_code = ?, updated_at = ?, expires_at = ?
				WHERE id = ?
			`,
				nullableText(input.RunID), input.SubjectID, input.Reason,
				input.StateVersion, existing.Generation+1, ChannelDeliveryStatusDropped,
				input.TerminalReasonCode, ts, expTS, existing.DeliveryID,
			); err != nil {
				return ChannelDelivery{}, err
			}
			return getChannelDeliveryTx(ctx, tx, existing.DeliveryID)
		}
		return existing, nil
	}
	var nextSeq int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(sequence), 0) + 1 FROM channel_deliveries WHERE binding_id = ?`, input.BindingID).Scan(&nextSeq); err != nil {
		return ChannelDelivery{}, err
	}
	deliveryID := ids.New("chd")
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO channel_deliveries (
			id, binding_id, session_id, run_id, delivery_key, subject_id, reason,
			state_version, generation, sequence, status, payload_text, is_pointer_only,
			attempt_count, max_attempts, next_attempt_at, last_attempt_at,
			claim_token, claim_expires_at, platform_message_id, terminal_reason_code,
			created_at, updated_at, expires_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, '', 0, 0, ?, ?, NULL, NULL, NULL, '', ?, ?, ?, ?)
	`,
		deliveryID, input.BindingID, sessionID, nullableText(input.RunID),
		input.DeliveryKey, input.SubjectID, input.Reason,
		input.StateVersion, nextSeq, ChannelDeliveryStatusDropped,
		DefaultChannelDeliveryMaxAttempts, ts, input.TerminalReasonCode, ts, ts, expTS,
	); err != nil {
		return ChannelDelivery{}, err
	}
	return getChannelDeliveryTx(ctx, tx, deliveryID)
}

// ClaimOutboundChannelDeliveries atomically claims up to limit eligible
// outbound deliveries (at most one per binding_id per claim batch) while
// enforcing strict per-conversation ordering with 3-failure release (F21).
func (r *Repository) ClaimOutboundChannelDeliveries(
	ctx context.Context,
	platform string,
	limit int,
	lease time.Duration,
	nowTime time.Time,
) ([]ClaimedChannelDelivery, error) {
	if limit <= 0 {
		limit = 16
	}
	if limit > maxChannelDeliveriesLimit {
		limit = maxChannelDeliveriesLimit
	}
	if lease <= 0 {
		lease = DefaultChannelDeliveryLease
	}
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	} else {
		nowTime = nowTime.UTC()
	}
	ts := FormatTimestamp(nowTime)
	leaseExp := FormatTimestamp(nowTime.Add(lease))

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// Expire overdue unsent rows first so they neither block later messages
	// nor get sent past their retention window.
	if _, err := tx.ExecContext(ctx, `
		UPDATE channel_deliveries
		SET status = ?, payload_text = '', terminal_reason_code = 'expired',
		    claim_token = NULL, claim_expires_at = NULL, updated_at = ?
		WHERE status IN ('queued', 'deferred') AND expires_at <= ?
	`, ChannelDeliveryStatusExpired, ts, ts); err != nil {
		return nil, err
	}
	// PRS-001: surface any due_reminder whose pending delivery just expired as
	// explicitly missed in Needs-you.
	if _, err := tx.ExecContext(ctx, `
		UPDATE reminders
		SET status = ?, delivery_status = ?, delivery_reason_code = 'expired', updated_at = ?
		WHERE status = ?
		  AND EXISTS (
		    SELECT 1 FROM channel_deliveries d
		    WHERE d.reason = ?
		      AND d.subject_id = reminders.id
		      AND d.state_version = reminders.state_version
		      AND d.status = ?
		  )
	`, ReminderStatusDue, ReminderDeliveryMissed, ts, ReminderStatusDelivered,
		ChannelDeliveryReasonDueReminder, ChannelDeliveryStatusExpired); err != nil {
		return nil, err
	}

	args := []any{ts, ts}
	platformClause := ""
	if platform != "" {
		platformClause = " AND b.platform = ?"
		args = append(args, platform)
	}
	args = append(args, limit*4)

	rows, err := tx.QueryContext(ctx, `
		SELECT d.id, d.binding_id, b.workspace_id, b.owner_user_id, b.dm_channel_id
		FROM channel_deliveries d
		JOIN channel_bindings b ON b.id = d.binding_id
		WHERE d.status IN ('queued', 'deferred')
		  AND d.next_attempt_at <= ?
		  AND d.expires_at > ?
		  AND d.attempt_count < d.max_attempts
		  AND b.status = 'active'`+platformClause+`
		  AND NOT EXISTS (
		    SELECT 1 FROM channel_deliveries earlier
		    WHERE earlier.binding_id = d.binding_id
		      AND earlier.sequence < d.sequence
		      AND earlier.status IN ('queued', 'deferred', 'in_flight')
		      AND earlier.attempt_count < earlier.max_attempts
		  )
		ORDER BY d.next_attempt_at ASC, d.sequence ASC, d.id ASC
		LIMIT ?
	`, args...)
	if err != nil {
		return nil, err
	}
	type candidate struct {
		id, bindingID, workspaceID, ownerUserID, dmChannelID string
	}
	var candidates []candidate
	seenBinding := make(map[string]bool)
	for rows.Next() {
		var c candidate
		if err := rows.Scan(&c.id, &c.bindingID, &c.workspaceID, &c.ownerUserID, &c.dmChannelID); err != nil {
			_ = rows.Close()
			return nil, err
		}
		if seenBinding[c.bindingID] {
			continue
		}
		seenBinding[c.bindingID] = true
		candidates = append(candidates, c)
		if len(candidates) >= limit {
			break
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()

	claimed := make([]ClaimedChannelDelivery, 0, len(candidates))
	for _, c := range candidates {
		claimToken := ids.New("chk")
		res, err := tx.ExecContext(ctx, `
			UPDATE channel_deliveries
			SET status = ?, claim_token = ?, claim_expires_at = ?, last_attempt_at = ?, updated_at = ?
			WHERE id = ? AND status IN ('queued', 'deferred')
		`, ChannelDeliveryStatusInFlight, claimToken, leaseExp, ts, ts, c.id)
		if err != nil {
			return nil, err
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return nil, err
		}
		if affected != 1 {
			continue
		}
		delivery, err := getChannelDeliveryTx(ctx, tx, c.id)
		if err != nil {
			return nil, err
		}
		claimed = append(claimed, ClaimedChannelDelivery{
			Delivery:       delivery,
			WorkspaceID:    c.workspaceID,
			OwnerUserID:    c.ownerUserID,
			DMChannelID:    c.dmChannelID,
			ClaimToken:     claimToken,
			ClaimExpiresAt: leaseExp,
		})
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return claimed, nil
}

// ReportChannelDeliveryOutcome records the typed outcome of a claimed delivery
// attempt under strict (generation, claim_token) fencing (CHN-002, F21).
func (r *Repository) ReportChannelDeliveryOutcome(ctx context.Context, input ReportChannelDeliveryOutcomeInput) (ReportChannelDeliveryOutcomeResult, error) {
	if strings.TrimSpace(input.DeliveryID) == "" || input.Generation <= 0 || strings.TrimSpace(input.ClaimToken) == "" {
		return ReportChannelDeliveryOutcomeResult{}, ErrChannelDeliveryClaimMismatch
	}
	nowTime := input.Now.UTC()
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	ts := FormatTimestamp(nowTime)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ReportChannelDeliveryOutcomeResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := getChannelDeliveryTx(ctx, tx, input.DeliveryID)
	if err != nil {
		return ReportChannelDeliveryOutcomeResult{}, err
	}
	// Monotonic generation fence (F21): an older attempt cannot overwrite or
	// remove a newer payload.
	if current.Generation != input.Generation {
		if err := tx.Commit(); err != nil {
			return ReportChannelDeliveryOutcomeResult{}, err
		}
		return ReportChannelDeliveryOutcomeResult{Delivery: current, StaleGeneration: true}, nil
	}
	if current.Status != ChannelDeliveryStatusInFlight || current.ClaimToken != input.ClaimToken {
		return ReportChannelDeliveryOutcomeResult{}, ErrChannelDeliveryClaimMismatch
	}

	// Check current binding status inside the same transaction: if the owner
	// revoked the binding while this attempt was in flight, never requeue as
	// pending/deferred — transition non-sent outcomes to content-free dropped
	// with binding_revoked (never platform `gone`, which comes only from a
	// typed platform answer).
	var bindingStatus string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM channel_bindings WHERE id = ?`, current.BindingID).Scan(&bindingStatus); err != nil {
		return ReportChannelDeliveryOutcomeResult{}, err
	}
	if bindingStatus != ChannelBindingStatusActive &&
		(input.Outcome == ChannelDeliveryOutcomeDeferred || input.Outcome == ChannelDeliveryOutcomeRetryableFailure) {
		if _, err := tx.ExecContext(ctx, `
			UPDATE channel_deliveries
			SET status = ?, payload_text = '', terminal_reason_code = 'binding_revoked',
			    claim_token = NULL, claim_expires_at = NULL, updated_at = ?
			WHERE id = ? AND generation = ? AND claim_token = ?
		`, ChannelDeliveryStatusDropped, ts,
			input.DeliveryID, input.Generation, input.ClaimToken); err != nil {
			return ReportChannelDeliveryOutcomeResult{}, err
		}
		updated, err := getChannelDeliveryTx(ctx, tx, input.DeliveryID)
		if err != nil {
			return ReportChannelDeliveryOutcomeResult{}, err
		}
		if _, err := syncReminderDeliveryOutcomeTx(ctx, tx, updated, ts); err != nil {
			return ReportChannelDeliveryOutcomeResult{}, err
		}
		if err := tx.Commit(); err != nil {
			return ReportChannelDeliveryOutcomeResult{}, err
		}
		return ReportChannelDeliveryOutcomeResult{Delivery: updated}, nil
	}

	reasonCode := strings.TrimSpace(input.ReasonCode)
	switch input.Outcome {
	case ChannelDeliveryOutcomeSent:
		if _, err := tx.ExecContext(ctx, `
			UPDATE channel_deliveries
			SET status = ?, platform_message_id = ?, claim_token = NULL, claim_expires_at = NULL, updated_at = ?
			WHERE id = ? AND generation = ? AND claim_token = ?
		`, ChannelDeliveryStatusSent, strings.TrimSpace(input.PlatformMessageID), ts,
			input.DeliveryID, input.Generation, input.ClaimToken); err != nil {
			return ReportChannelDeliveryOutcomeResult{}, err
		}
	case ChannelDeliveryOutcomeDeferred:
		// F21: a deferral never increments attempt_count.
		backoff := input.RetryAfter
		if backoff <= 0 {
			backoff = DefaultChannelRetryBackoff
		}
		nextAt := FormatTimestamp(nowTime.Add(backoff))
		if _, err := tx.ExecContext(ctx, `
			UPDATE channel_deliveries
			SET status = ?, next_attempt_at = ?, claim_token = NULL, claim_expires_at = NULL, updated_at = ?
			WHERE id = ? AND generation = ? AND claim_token = ?
		`, ChannelDeliveryStatusDeferred, nextAt, ts,
			input.DeliveryID, input.Generation, input.ClaimToken); err != nil {
			return ReportChannelDeliveryOutcomeResult{}, err
		}
	case ChannelDeliveryOutcomeRetryableFailure:
		nextAttempts := current.AttemptCount + 1
		if nextAttempts >= current.MaxAttempts {
			if reasonCode == "" {
				reasonCode = "max_attempts_exhausted"
			}
			// Reached max attempts: drop content-free and unblock later
			// messages in this destination conversation while keeping the
			// blocker visible.
			if _, err := tx.ExecContext(ctx, `
				UPDATE channel_deliveries
				SET status = ?, payload_text = '', attempt_count = ?, terminal_reason_code = ?,
				    claim_token = NULL, claim_expires_at = NULL, updated_at = ?
				WHERE id = ? AND generation = ? AND claim_token = ?
			`, ChannelDeliveryStatusDropped, nextAttempts, reasonCode, ts,
				input.DeliveryID, input.Generation, input.ClaimToken); err != nil {
				return ReportChannelDeliveryOutcomeResult{}, err
			}
		} else {
			backoff := input.RetryAfter
			if backoff <= 0 {
				backoff = DefaultChannelRetryBackoff * time.Duration(1<<min(nextAttempts-1, 4))
			}
			nextAt := FormatTimestamp(nowTime.Add(backoff))
			if _, err := tx.ExecContext(ctx, `
				UPDATE channel_deliveries
				SET status = ?, attempt_count = ?, next_attempt_at = ?,
				    claim_token = NULL, claim_expires_at = NULL, updated_at = ?
				WHERE id = ? AND generation = ? AND claim_token = ?
			`, ChannelDeliveryStatusQueued, nextAttempts, nextAt, ts,
				input.DeliveryID, input.Generation, input.ClaimToken); err != nil {
				return ReportChannelDeliveryOutcomeResult{}, err
			}
		}
	case ChannelDeliveryOutcomePlatformGone:
		if reasonCode == "" {
			reasonCode = "platform_gone"
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE channel_deliveries
			SET status = ?, payload_text = '', terminal_reason_code = ?,
			    claim_token = NULL, claim_expires_at = NULL, updated_at = ?
			WHERE id = ? AND generation = ? AND claim_token = ?
		`, ChannelDeliveryStatusGone, reasonCode, ts,
			input.DeliveryID, input.Generation, input.ClaimToken); err != nil {
			return ReportChannelDeliveryOutcomeResult{}, err
		}
	case ChannelDeliveryOutcomeUncertain:
		if reasonCode == "" {
			reasonCode = "send_outcome_uncertain"
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE channel_deliveries
			SET status = ?, terminal_reason_code = ?,
			    claim_token = NULL, claim_expires_at = NULL, updated_at = ?
			WHERE id = ? AND generation = ? AND claim_token = ?
		`, ChannelDeliveryStatusUncertain, reasonCode, ts,
			input.DeliveryID, input.Generation, input.ClaimToken); err != nil {
			return ReportChannelDeliveryOutcomeResult{}, err
		}
	default:
		return ReportChannelDeliveryOutcomeResult{}, ErrChannelDeliveryOutcomeInvalid
	}

	updated, err := getChannelDeliveryTx(ctx, tx, input.DeliveryID)
	if err != nil {
		return ReportChannelDeliveryOutcomeResult{}, err
	}
	attentionChanged, err := syncReminderDeliveryOutcomeTx(ctx, tx, updated, ts)
	if err != nil {
		return ReportChannelDeliveryOutcomeResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return ReportChannelDeliveryOutcomeResult{}, err
	}
	return ReportChannelDeliveryOutcomeResult{Delivery: updated, AttentionChanged: attentionChanged}, nil
}

// RecoverExpiredInFlightChannelDeliveries transitions expired in-flight claims
// (crash-mid-send) to uncertain without ever replaying them (CHN-002, F21).
func (r *Repository) RecoverExpiredInFlightChannelDeliveries(ctx context.Context, nowTime time.Time) (int64, error) {
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	ts := FormatTimestamp(nowTime.UTC())
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, `
		UPDATE channel_deliveries
		SET status = ?, terminal_reason_code = 'crash_mid_send_uncertain',
		    claim_token = NULL, claim_expires_at = NULL, updated_at = ?
		WHERE status = ? AND claim_expires_at IS NOT NULL AND claim_expires_at <= ?
	`, ChannelDeliveryStatusUncertain, ts, ChannelDeliveryStatusInFlight, ts)
	if err != nil {
		return 0, err
	}
	// PRS-001: surface any due_reminder whose delivery became uncertain as
	// explicitly missed in Needs-you so it never silently vanishes.
	if _, err := tx.ExecContext(ctx, `
		UPDATE reminders
		SET status = ?, delivery_status = ?, delivery_reason_code = 'crash_mid_send_uncertain', updated_at = ?
		WHERE status = ?
		  AND EXISTS (
		    SELECT 1 FROM channel_deliveries d
		    WHERE d.reason = ?
		      AND d.subject_id = reminders.id
		      AND d.state_version = reminders.state_version
		      AND d.status = ?
		  )
	`, ReminderStatusDue, ReminderDeliveryMissed, ts, ReminderStatusDelivered,
		ChannelDeliveryReasonDueReminder, ChannelDeliveryStatusUncertain); err != nil {
		return 0, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return affected, nil
}

// PruneExpiredChannelRecords enforces CHN-000 bounded channel retention.
func (r *Repository) PruneExpiredChannelRecords(ctx context.Context, nowTime time.Time) (int64, error) {
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	ts := FormatTimestamp(nowTime.UTC())
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		UPDATE channel_deliveries
		SET status = ?, payload_text = '', terminal_reason_code = 'expired',
		    claim_token = NULL, claim_expires_at = NULL, updated_at = ?
		WHERE status IN ('queued', 'deferred') AND expires_at <= ?
	`, ChannelDeliveryStatusExpired, ts, ts); err != nil {
		return 0, err
	}
	// PRS-001: surface any due_reminder whose pending delivery expired as
	// explicitly missed in Needs-you.
	if _, err := tx.ExecContext(ctx, `
		UPDATE reminders
		SET status = ?, delivery_status = ?, delivery_reason_code = 'expired', updated_at = ?
		WHERE status = ?
		  AND EXISTS (
		    SELECT 1 FROM channel_deliveries d
		    WHERE d.reason = ?
		      AND d.subject_id = reminders.id
		      AND d.state_version = reminders.state_version
		      AND d.status = ?
		  )
	`, ReminderStatusDue, ReminderDeliveryMissed, ts, ReminderStatusDelivered,
		ChannelDeliveryReasonDueReminder, ChannelDeliveryStatusExpired); err != nil {
		return 0, err
	}
	res1, err := tx.ExecContext(ctx, `DELETE FROM channel_inbound_events WHERE expires_at <= ?`, ts)
	if err != nil {
		return 0, err
	}
	res2, err := tx.ExecContext(ctx, `
		DELETE FROM channel_deliveries
		WHERE status IN ('sent', 'dropped', 'gone', 'uncertain', 'expired')
		  AND expires_at <= ?
	`, ts)
	if err != nil {
		return 0, err
	}
	n1, _ := res1.RowsAffected()
	n2, _ := res2.RowsAffected()
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return n1 + n2, nil
}

func (r *Repository) ListChannelDeliveries(ctx context.Context, bindingID string, limit int) ([]ChannelDelivery, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > maxChannelDeliveriesLimit {
		limit = maxChannelDeliveriesLimit
	}
	var rows *sql.Rows
	var err error
	if strings.TrimSpace(bindingID) != "" {
		rows, err = r.db.QueryContext(ctx, channelDeliverySelectSQL+`
			WHERE binding_id = ?
			ORDER BY sequence DESC, id DESC
			LIMIT ?
		`, bindingID, limit)
	} else {
		rows, err = r.db.QueryContext(ctx, channelDeliverySelectSQL+`
			ORDER BY created_at DESC, id DESC
			LIMIT ?
		`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []ChannelDelivery
	for rows.Next() {
		d, err := scanChannelDelivery(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// IsChannelDeliveryClaimCurrent verifies that deliveryID is still in_flight
// under the exact generation and claimToken with an unexpired lease and active
// binding, so an adapter never posts a superseded or lease-expired payload.
func (r *Repository) IsChannelDeliveryClaimCurrent(ctx context.Context, deliveryID string, generation int64, claimToken string, nowTime time.Time) (bool, error) {
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	ts := FormatTimestamp(nowTime.UTC())
	var ok bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM channel_deliveries d
			JOIN channel_bindings b ON b.id = d.binding_id
			WHERE d.id = ?
			  AND d.generation = ?
			  AND d.claim_token = ?
			  AND d.status = 'in_flight'
			  AND d.claim_expires_at IS NOT NULL
			  AND d.claim_expires_at > ?
			  AND b.status = 'active'
		)
	`, deliveryID, generation, claimToken, ts).Scan(&ok)
	return ok, err
}

func (r *Repository) GetChannelDelivery(ctx context.Context, deliveryID string) (ChannelDelivery, error) {
	return getChannelDeliveryTx(ctx, r.db, deliveryID)
}

const channelBindingSelectSQL = `
	SELECT id, platform, display_name, workspace_id, owner_user_id, dm_channel_id, session_id,
	       app_token_hint, bot_token_hint, signing_secret_hint,
	       substr(app_token_ciphertext, 1, ?),
	       substr(bot_token_ciphertext, 1, ?),
	       substr(signing_secret_ciphertext, 1, ?),
	       status, allow_pointer_fallback, scope_snapshot_json,
	       consent_granted_at, revoked_at, created_at, updated_at
	FROM channel_bindings
`

func getChannelBindingTx(ctx context.Context, q rowQuerier, bindingID string) (ChannelBinding, error) {
	row := q.QueryRowContext(ctx, channelBindingSelectSQL+` WHERE id = ?`,
		credentialHeaderBytes, credentialHeaderBytes, credentialHeaderBytes, bindingID)
	binding, err := scanChannelBinding(row)
	if errors.Is(err, sql.ErrNoRows) {
		return ChannelBinding{}, ErrChannelBindingNotFound
	}
	return binding, err
}

func scanChannelBinding(row connectionScanner) (ChannelBinding, error) {
	var b ChannelBinding
	var allowPointer int
	var revokedAt sql.NullString
	if err := row.Scan(
		&b.BindingID, &b.Platform, &b.DisplayName,
		&b.WorkspaceID, &b.OwnerUserID, &b.DMChannelID, &b.SessionID,
		&b.AppTokenHint, &b.BotTokenHint, &b.SigningSecretHint,
		&b.AppTokenHeader, &b.BotTokenHeader, &b.SigningSecretHeader,
		&b.Status, &allowPointer, &b.ScopeSnapshotJSON,
		&b.ConsentGrantedAt, &revokedAt, &b.CreatedAt, &b.UpdatedAt,
	); err != nil {
		return ChannelBinding{}, err
	}
	b.AllowPointerFallback = allowPointer != 0
	b.RevokedAt = revokedAt.String
	return b, nil
}

const channelDeliverySelectSQL = `
	SELECT id, binding_id, session_id, run_id, delivery_key, subject_id, reason,
	       state_version, generation, sequence, status, payload_text, is_pointer_only,
	       attempt_count, max_attempts, next_attempt_at, last_attempt_at,
	       claim_token, claim_expires_at, platform_message_id, terminal_reason_code,
	       created_at, updated_at, expires_at
	FROM channel_deliveries
`

func getChannelDeliveryTx(ctx context.Context, q rowQuerier, deliveryID string) (ChannelDelivery, error) {
	row := q.QueryRowContext(ctx, channelDeliverySelectSQL+` WHERE id = ?`, deliveryID)
	d, err := scanChannelDelivery(row)
	if errors.Is(err, sql.ErrNoRows) {
		return ChannelDelivery{}, ErrChannelDeliveryNotFound
	}
	return d, err
}

func getChannelDeliveryByKeyTx(ctx context.Context, q rowQuerier, bindingID, deliveryKey string) (ChannelDelivery, bool, error) {
	row := q.QueryRowContext(ctx, channelDeliverySelectSQL+` WHERE binding_id = ? AND delivery_key = ?`, bindingID, deliveryKey)
	d, err := scanChannelDelivery(row)
	if errors.Is(err, sql.ErrNoRows) {
		return ChannelDelivery{}, false, nil
	}
	if err != nil {
		return ChannelDelivery{}, false, err
	}
	return d, true, nil
}

func scanChannelDelivery(row connectionScanner) (ChannelDelivery, error) {
	var d ChannelDelivery
	var runID, lastAttemptAt, claimToken, claimExpiresAt sql.NullString
	var isPointer int
	if err := row.Scan(
		&d.DeliveryID, &d.BindingID, &d.SessionID, &runID, &d.DeliveryKey, &d.SubjectID, &d.Reason,
		&d.StateVersion, &d.Generation, &d.Sequence, &d.Status, &d.PayloadText, &isPointer,
		&d.AttemptCount, &d.MaxAttempts, &d.NextAttemptAt, &lastAttemptAt,
		&claimToken, &claimExpiresAt, &d.PlatformMessageID, &d.TerminalReasonCode,
		&d.CreatedAt, &d.UpdatedAt, &d.ExpiresAt,
	); err != nil {
		return ChannelDelivery{}, err
	}
	d.RunID = runID.String
	d.IsPointerOnly = isPointer != 0
	d.LastAttemptAt = lastAttemptAt.String
	d.ClaimToken = claimToken.String
	d.ClaimExpiresAt = claimExpiresAt.String
	return d, nil
}

// MarshalChannelScopeSnapshot builds a deterministic JSON scope snapshot
// describing the channel binding's threat & privacy boundary.
func MarshalChannelScopeSnapshot(platform, workspaceID, ownerUserID, dmChannelID string) string {
	encoded, err := json.Marshal(map[string]any{
		"platform":        platform,
		"workspaceId":     workspaceID,
		"ownerUserId":     ownerUserID,
		"dmChannelId":     dmChannelID,
		"directOnly":      true,
		"groupChats":      false,
		"approvalsNative": true,
		"memorySensitivity": map[string]any{
			"destinationKind": "channel",
			"localOnly":       false,
		},
	})
	if err != nil {
		return fmt.Sprintf(`{"platform":%q,"directOnly":true}`, platform)
	}
	return string(encoded)
}

// ChannelInboundEventCount returns the total number of persisted inbound
// channel event rows (exposed for unbound/group zero-persistence verification).
func (r *Repository) ChannelInboundEventCount(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM channel_inbound_events`).Scan(&count)
	return count, err
}
