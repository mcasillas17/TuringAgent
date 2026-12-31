package repository

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/safejson"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/persisttime"
)

// ErrDatabaseUnavailable is returned when a caller hits the repository while
// the database handle is detached (LOCKED / MIGRATING / RETIRING).
var ErrDatabaseUnavailable = errors.New("database is locked or unavailable")

const (
	DeviceStatusActive  = "active"
	DeviceStatusRevoked = "revoked"

	DeviceChallengeKindPairing = "pairing"
	DeviceChallengeKindRefresh = "refresh"

	DeviceScopeRead          = "read"
	DeviceScopeChat          = "chat"
	DeviceScopeApprovals     = "approvals"
	DeviceScopeWorkspace     = "workspace"
	DeviceScopeDevicesManage = "devices:manage"

	// MaxDeviceChallengeFailedAttempts bounds failed verification attempts on a
	// single challenge before it is burned.
	MaxDeviceChallengeFailedAttempts = 5

	// MaxPendingRefreshChallengesPerDevice bounds unconsumed, unexpired
	// refresh challenges per device so unauthenticated callers cannot grow
	// SQLite unboundedly.
	MaxPendingRefreshChallengesPerDevice = 3

	// deviceLastSeenUpdateInterval throttles last_seen_at / last_used_at
	// writes on the hot authentication path so normal device traffic remains a
	// read-only SQLite lookup.
	deviceLastSeenUpdateInterval = time.Minute

	// MaxDevicePurgeBatch bounds rows deleted per maintenance cleanup pass.
	MaxDevicePurgeBatch = 200

	devicePairingTranscriptDomain = "turing.device.pair.v1"
	deviceRefreshTranscriptDomain = "turing.device.refresh.v1"
)

var (
	ErrDeviceNotFound              = errors.New("device not found")
	ErrDeviceRevoked               = errors.New("device is revoked")
	ErrDevicePublicKeyExists       = errors.New("device public key is already registered")
	ErrDeviceDisplayNameRequired   = errors.New("display_name is required")
	ErrDeviceChallengeNotFound     = errors.New("device challenge not found")
	ErrDeviceChallengeExpired      = errors.New("device challenge expired")
	ErrDeviceChallengeConsumed     = errors.New("device challenge already consumed")
	ErrDeviceChallengeExhausted    = errors.New("device challenge exceeded failed attempts")
	ErrDeviceRefreshChallengeLimit = errors.New("too many pending refresh challenges for device")
	ErrDevicePairingCodeInvalid    = errors.New("invalid pairing code")
	ErrDeviceSignatureInvalid      = errors.New("invalid device signature")
	ErrDeviceTokenUnknown          = errors.New("unknown device token")
	ErrDeviceTokenExpired          = errors.New("device token expired")
	ErrDeviceTokenRevoked          = errors.New("device token revoked")
	ErrInvalidDeviceScope          = errors.New("invalid device scope")
)

var validDeviceScopes = map[string]struct{}{
	DeviceScopeRead:          {},
	DeviceScopeChat:          {},
	DeviceScopeApprovals:     {},
	DeviceScopeWorkspace:     {},
	DeviceScopeDevicesManage: {},
}

// DeviceRecord is one persisted remote device identity.
type DeviceRecord struct {
	ID                   string
	DisplayName          string
	PublicKey            []byte
	PublicKeyFingerprint string
	Scopes               []string
	Status               string
	CreatedAt            string
	LastSeenAt           sql.NullString
	RevokedAt            sql.NullString
	RevokedReason        sql.NullString
}

// DeviceChallenge is a short-lived single-use pairing or refresh challenge.
type DeviceChallenge struct {
	ID             string
	Kind           string
	DeviceID       sql.NullString
	DisplayName    string
	Scopes         []string
	ChallengeNonce []byte
	CreatedAt      string
	ExpiresAt      string
}

// DeviceTokenRecord is the durable metadata for one issued short-lived token.
// Plaintext tokens are never persisted or returned from storage reads.
type DeviceTokenRecord struct {
	ID        string
	DeviceID  string
	Scopes    []string
	CreatedAt string
	ExpiresAt string
}

// AuthenticatedDeviceToken is the verified device identity resolved from a
// presented bearer token hash.
type AuthenticatedDeviceToken struct {
	TokenID     string
	DeviceID    string
	DisplayName string
	Scopes      []string
	ExpiresAt   time.Time
}

// CreatePairingChallengeInput configures a one-time pairing challenge.
type CreatePairingChallengeInput struct {
	DisplayName     string
	Scopes          []string
	PairingCodeHash string
	ChallengeNonce  []byte
	Now             time.Time
	ExpiresAt       time.Time
}

// CompleteDevicePairingInput verifies a pairing challenge and registers the
// device and its initial short-lived token atomically.
type CompleteDevicePairingInput struct {
	ChallengeID     string
	PairingCodeHash string
	DisplayName     string
	PublicKey       []byte
	Signature       []byte
	TokenHash       string
	Now             time.Time
	TokenExpiresAt  time.Time
}

// CompleteDevicePairingResult is the atomically created device and token.
type CompleteDevicePairingResult struct {
	Device DeviceRecord
	Token  DeviceTokenRecord
}

// CreateRefreshChallengeInput creates a short-lived nonce for an active device.
type CreateRefreshChallengeInput struct {
	DeviceID       string
	ChallengeNonce []byte
	Now            time.Time
	ExpiresAt      time.Time
}

// RefreshDeviceTokenInput verifies an Ed25519 signature over a refresh
// challenge and mints a rotated short-lived token atomically.
type RefreshDeviceTokenInput struct {
	DeviceID             string
	ChallengeID          string
	Signature            []byte
	TokenHash            string
	RevokePreviousTokens bool
	Now                  time.Time
	TokenExpiresAt       time.Time
}

// HashDeviceSecret returns the 64-char lowercase hex SHA-256 digest of a raw
// pairing code or bearer token.
func HashDeviceSecret(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// DevicePublicKeyFingerprint returns the 64-char lowercase hex SHA-256 digest
// of a raw 32-byte Ed25519 public key.
func DevicePublicKeyFingerprint(pubKey []byte) string {
	sum := sha256.Sum256(pubKey)
	return hex.EncodeToString(sum[:])
}

// DevicePairingSignPayload builds the domain-separated canonical byte sequence
// a device signs with its Ed25519 private key during CompletePairing.
func DevicePairingSignPayload(challengeID string, nonce []byte, pubKey []byte) []byte {
	return []byte(fmt.Sprintf("%s\n%s\n%s\n%s",
		devicePairingTranscriptDomain,
		challengeID,
		hex.EncodeToString(nonce),
		hex.EncodeToString(pubKey),
	))
}

// DeviceRefreshSignPayload builds the domain-separated canonical byte sequence
// a device signs with its Ed25519 private key during RefreshDeviceToken.
func DeviceRefreshSignPayload(deviceID, challengeID string, nonce []byte, pubKey []byte) []byte {
	return []byte(fmt.Sprintf("%s\n%s\n%s\n%s\n%s",
		deviceRefreshTranscriptDomain,
		deviceID,
		challengeID,
		hex.EncodeToString(nonce),
		hex.EncodeToString(pubKey),
	))
}

// CanonicalizeDeviceScopes validates, deduplicates, and sorts scope names.
func CanonicalizeDeviceScopes(scopes []string) ([]string, error) {
	seen := make(map[string]struct{}, len(scopes))
	out := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		if _, ok := validDeviceScopes[scope]; !ok {
			return nil, fmt.Errorf("%w: %q", ErrInvalidDeviceScope, scope)
		}
		if _, dup := seen[scope]; dup {
			continue
		}
		seen[scope] = struct{}{}
		out = append(out, scope)
	}
	sort.Strings(out)
	return out, nil
}

func marshalScopesJSON(scopes []string) (string, error) {
	canonical, err := CanonicalizeDeviceScopes(scopes)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(canonical)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func unmarshalScopesJSON(raw string) ([]string, error) {
	var parsed []string
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil, err
	}
	return CanonicalizeDeviceScopes(parsed)
}

// CreatePairingChallenge persists a one-time pairing challenge storing only
// the SHA-256 hash of the pairing code.
func (r *Repository) CreatePairingChallenge(ctx context.Context, input CreatePairingChallengeInput) (DeviceChallenge, error) {
	if len(input.ChallengeNonce) != 32 {
		return DeviceChallenge{}, errors.New("challenge nonce must be 32 bytes")
	}
	if len(input.PairingCodeHash) != sha256.Size*2 {
		return DeviceChallenge{}, errors.New("pairing code hash must be 64 hex chars")
	}
	canonicalScopes, err := CanonicalizeDeviceScopes(input.Scopes)
	if err != nil {
		return DeviceChallenge{}, err
	}
	if len(canonicalScopes) == 0 {
		return DeviceChallenge{}, fmt.Errorf("%w: at least one scope is required", ErrInvalidDeviceScope)
	}
	scopesJSON, err := marshalScopesJSON(canonicalScopes)
	if err != nil {
		return DeviceChallenge{}, err
	}
	nowTime := input.Now
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	createdAt := FormatTimestamp(nowTime.UTC())
	expiresAt := FormatTimestamp(input.ExpiresAt.UTC())
	id := ids.New("dch")

	nonceCopy := append([]byte(nil), input.ChallengeNonce...)
	if _, err := r.db.ExecContext(ctx, `
		INSERT INTO device_pairing_challenges (
			id, kind, device_id, display_name, scopes_json, pairing_code_hash,
			challenge_nonce, created_at, expires_at
		) VALUES (?, ?, NULL, ?, ?, ?, ?, ?, ?)
	`, id, DeviceChallengeKindPairing, input.DisplayName, scopesJSON, input.PairingCodeHash, nonceCopy, createdAt, expiresAt); err != nil {
		return DeviceChallenge{}, err
	}
	return DeviceChallenge{
		ID:             id,
		Kind:           DeviceChallengeKindPairing,
		DisplayName:    input.DisplayName,
		Scopes:         canonicalScopes,
		ChallengeNonce: nonceCopy,
		CreatedAt:      createdAt,
		ExpiresAt:      expiresAt,
	}, nil
}

// CompleteDevicePairing verifies a pairing challenge's one-time code and
// Ed25519 signature, consumes the challenge, registers the device, issues its
// initial short-lived hashed token, and writes content-free device.paired and
// device.token.issued audit rows — all inside one transaction.
func (r *Repository) CompleteDevicePairing(ctx context.Context, input CompleteDevicePairingInput) (CompleteDevicePairingResult, error) {
	if len(input.PublicKey) != ed25519.PublicKeySize {
		return CompleteDevicePairingResult{}, errors.New("public key must be 32 bytes")
	}
	if len(input.Signature) != ed25519.SignatureSize {
		return CompleteDevicePairingResult{}, ErrDeviceSignatureInvalid
	}
	if len(input.TokenHash) != sha256.Size*2 {
		return CompleteDevicePairingResult{}, errors.New("token hash must be 64 hex chars")
	}
	nowTime := input.Now
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	nowText := FormatTimestamp(nowTime.UTC())

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return CompleteDevicePairingResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		kind           string
		storedName     string
		scopesJSON     string
		storedCodeHash sql.NullString
		challengeNonce []byte
		expiresAtText  string
		consumedAt     sql.NullString
		failedAttempts int
	)
	err = tx.QueryRowContext(ctx, `
		SELECT kind, display_name, scopes_json, pairing_code_hash, challenge_nonce,
		       expires_at, consumed_at, failed_attempts
		FROM device_pairing_challenges
		WHERE id = ?
	`, input.ChallengeID).Scan(
		&kind, &storedName, &scopesJSON, &storedCodeHash, &challengeNonce,
		&expiresAtText, &consumedAt, &failedAttempts,
	)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && kind != DeviceChallengeKindPairing) {
		return CompleteDevicePairingResult{}, ErrDeviceChallengeNotFound
	}
	if err != nil {
		return CompleteDevicePairingResult{}, err
	}
	if consumedAt.Valid {
		return CompleteDevicePairingResult{}, ErrDeviceChallengeConsumed
	}
	if failedAttempts >= MaxDeviceChallengeFailedAttempts {
		return CompleteDevicePairingResult{}, ErrDeviceChallengeExhausted
	}
	expiresAt, err := persisttime.ParseCanonical(expiresAtText)
	if err != nil || !expiresAt.After(nowTime.UTC()) {
		return CompleteDevicePairingResult{}, ErrDeviceChallengeExpired
	}

	if !storedCodeHash.Valid || len(input.PairingCodeHash) != len(storedCodeHash.String) ||
		subtle.ConstantTimeCompare([]byte(input.PairingCodeHash), []byte(storedCodeHash.String)) != 1 {
		if bumpErr := recordChallengeFailedAttemptTx(ctx, tx, input.ChallengeID); bumpErr != nil {
			return CompleteDevicePairingResult{}, bumpErr
		}
		if commitErr := tx.Commit(); commitErr != nil {
			return CompleteDevicePairingResult{}, commitErr
		}
		return CompleteDevicePairingResult{}, ErrDevicePairingCodeInvalid
	}

	transcript := DevicePairingSignPayload(input.ChallengeID, challengeNonce, input.PublicKey)
	if !ed25519.Verify(ed25519.PublicKey(input.PublicKey), transcript, input.Signature) {
		if bumpErr := recordChallengeFailedAttemptTx(ctx, tx, input.ChallengeID); bumpErr != nil {
			return CompleteDevicePairingResult{}, bumpErr
		}
		if commitErr := tx.Commit(); commitErr != nil {
			return CompleteDevicePairingResult{}, commitErr
		}
		return CompleteDevicePairingResult{}, ErrDeviceSignatureInvalid
	}

	// Owner-supplied display name on the pairing challenge is authoritative so
	// an untrusted pairing peer cannot spoof another device's label; accept
	// the device's proposed name only when the owner left it blank.
	displayName := strings.TrimSpace(storedName)
	if displayName == "" {
		displayName = strings.TrimSpace(input.DisplayName)
	}
	if displayName == "" {
		return CompleteDevicePairingResult{}, ErrDeviceDisplayNameRequired
	}
	scopes, err := unmarshalScopesJSON(scopesJSON)
	if err != nil || len(scopes) == 0 {
		return CompleteDevicePairingResult{}, ErrInvalidDeviceScope
	}

	pubKeyCopy := append([]byte(nil), input.PublicKey...)
	fingerprint := DevicePublicKeyFingerprint(pubKeyCopy)
	deviceID := ids.New("dev")
	tokenID := ids.New("dtok")
	tokenExpiresAt := FormatTimestamp(input.TokenExpiresAt.UTC())

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO devices (
			id, display_name, public_key, public_key_fingerprint, scopes_json,
			status, created_at, last_seen_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, deviceID, displayName, pubKeyCopy, fingerprint, scopesJSON, DeviceStatusActive, nowText, nowText); err != nil {
		if isUniqueViolation(err) {
			return CompleteDevicePairingResult{}, ErrDevicePublicKeyExists
		}
		return CompleteDevicePairingResult{}, err
	}

	consumedResult, err := tx.ExecContext(ctx, `
		UPDATE device_pairing_challenges
		SET consumed_at = ?, consumed_by_device_id = ?
		WHERE id = ? AND consumed_at IS NULL
	`, nowText, deviceID, input.ChallengeID)
	if err != nil {
		return CompleteDevicePairingResult{}, err
	}
	if rows, _ := consumedResult.RowsAffected(); rows != 1 {
		return CompleteDevicePairingResult{}, ErrDeviceChallengeConsumed
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO device_tokens (
			id, device_id, token_hash, created_at, expires_at
		) VALUES (?, ?, ?, ?, ?)
	`, tokenID, deviceID, input.TokenHash, nowText, tokenExpiresAt); err != nil {
		return CompleteDevicePairingResult{}, err
	}

	pairedPayload, err := marshalDeviceAuditPayload(map[string]any{
		"deviceId":             deviceID,
		"displayName":          displayName,
		"publicKeyFingerprint": fingerprint,
		"scopes":               stringsAsAny(scopes),
	})
	if err != nil {
		return CompleteDevicePairingResult{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "device", deviceID, "device.paired", deviceID, pairedPayload); err != nil {
		return CompleteDevicePairingResult{}, err
	}

	tokenPayload, err := marshalDeviceAuditPayload(map[string]any{
		"deviceId": deviceID,
		"tokenId":  tokenID,
		"scopes":   stringsAsAny(scopes),
		"reason":   "pairing",
	})
	if err != nil {
		return CompleteDevicePairingResult{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "device", deviceID, "device.token.issued", deviceID, tokenPayload); err != nil {
		return CompleteDevicePairingResult{}, err
	}

	if err := tx.Commit(); err != nil {
		return CompleteDevicePairingResult{}, err
	}
	return CompleteDevicePairingResult{
		Device: DeviceRecord{
			ID:                   deviceID,
			DisplayName:          displayName,
			PublicKey:            pubKeyCopy,
			PublicKeyFingerprint: fingerprint,
			Scopes:               scopes,
			Status:               DeviceStatusActive,
			CreatedAt:            nowText,
			LastSeenAt:           sql.NullString{String: nowText, Valid: true},
		},
		Token: DeviceTokenRecord{
			ID:        tokenID,
			DeviceID:  deviceID,
			Scopes:    scopes,
			CreatedAt: nowText,
			ExpiresAt: tokenExpiresAt,
		},
	}, nil
}

// CreateTokenRefreshChallenge creates a short-lived single-use refresh
// challenge bound to an active paired device.
func (r *Repository) CreateTokenRefreshChallenge(ctx context.Context, input CreateRefreshChallengeInput) (DeviceChallenge, error) {
	if len(input.ChallengeNonce) != 32 {
		return DeviceChallenge{}, errors.New("challenge nonce must be 32 bytes")
	}
	nowTime := input.Now
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	nowText := FormatTimestamp(nowTime.UTC())
	expiresAt := FormatTimestamp(input.ExpiresAt.UTC())

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return DeviceChallenge{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var status string
	err = tx.QueryRowContext(ctx, `SELECT status FROM devices WHERE id = ?`, input.DeviceID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return DeviceChallenge{}, ErrDeviceNotFound
	}
	if err != nil {
		return DeviceChallenge{}, err
	}
	if status != DeviceStatusActive {
		return DeviceChallenge{}, ErrDeviceRevoked
	}

	var pendingCount int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM device_pairing_challenges
		WHERE device_id = ? AND kind = ? AND consumed_at IS NULL AND expires_at > ? AND failed_attempts < ?
	`, input.DeviceID, DeviceChallengeKindRefresh, nowText, MaxDeviceChallengeFailedAttempts).Scan(&pendingCount); err != nil {
		return DeviceChallenge{}, err
	}
	if pendingCount >= MaxPendingRefreshChallengesPerDevice {
		return DeviceChallenge{}, ErrDeviceRefreshChallengeLimit
	}

	id := ids.New("dch")
	nonceCopy := append([]byte(nil), input.ChallengeNonce...)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO device_pairing_challenges (
			id, kind, device_id, display_name, scopes_json, pairing_code_hash,
			challenge_nonce, created_at, expires_at
		) VALUES (?, ?, ?, '', '[]', NULL, ?, ?, ?)
	`, id, DeviceChallengeKindRefresh, input.DeviceID, nonceCopy, nowText, expiresAt); err != nil {
		return DeviceChallenge{}, err
	}
	if err := tx.Commit(); err != nil {
		return DeviceChallenge{}, err
	}
	return DeviceChallenge{
		ID:             id,
		Kind:           DeviceChallengeKindRefresh,
		DeviceID:       sql.NullString{String: input.DeviceID, Valid: true},
		ChallengeNonce: nonceCopy,
		CreatedAt:      nowText,
		ExpiresAt:      expiresAt,
	}, nil
}

// RefreshDeviceToken verifies an active device's Ed25519 signature over its
// single-use refresh challenge, optionally revokes previously active tokens,
// mints a new short-lived hashed token, and audits device.token.issued.
func (r *Repository) RefreshDeviceToken(ctx context.Context, input RefreshDeviceTokenInput) (DeviceTokenRecord, error) {
	if len(input.Signature) != ed25519.SignatureSize {
		return DeviceTokenRecord{}, ErrDeviceSignatureInvalid
	}
	if len(input.TokenHash) != sha256.Size*2 {
		return DeviceTokenRecord{}, errors.New("token hash must be 64 hex chars")
	}
	nowTime := input.Now
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	nowText := FormatTimestamp(nowTime.UTC())

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return DeviceTokenRecord{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		deviceStatus string
		pubKey       []byte
		scopesJSON   string
	)
	err = tx.QueryRowContext(ctx, `
		SELECT status, public_key, scopes_json FROM devices WHERE id = ?
	`, input.DeviceID).Scan(&deviceStatus, &pubKey, &scopesJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return DeviceTokenRecord{}, ErrDeviceNotFound
	}
	if err != nil {
		return DeviceTokenRecord{}, err
	}
	if deviceStatus != DeviceStatusActive {
		return DeviceTokenRecord{}, ErrDeviceRevoked
	}

	var (
		kind           string
		challengeDevID sql.NullString
		challengeNonce []byte
		expiresAtText  string
		consumedAt     sql.NullString
		failedAttempts int
	)
	err = tx.QueryRowContext(ctx, `
		SELECT kind, device_id, challenge_nonce, expires_at, consumed_at, failed_attempts
		FROM device_pairing_challenges
		WHERE id = ?
	`, input.ChallengeID).Scan(&kind, &challengeDevID, &challengeNonce, &expiresAtText, &consumedAt, &failedAttempts)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && (kind != DeviceChallengeKindRefresh || !challengeDevID.Valid || challengeDevID.String != input.DeviceID)) {
		return DeviceTokenRecord{}, ErrDeviceChallengeNotFound
	}
	if err != nil {
		return DeviceTokenRecord{}, err
	}
	if consumedAt.Valid {
		return DeviceTokenRecord{}, ErrDeviceChallengeConsumed
	}
	if failedAttempts >= MaxDeviceChallengeFailedAttempts {
		return DeviceTokenRecord{}, ErrDeviceChallengeExhausted
	}
	expiresAt, err := persisttime.ParseCanonical(expiresAtText)
	if err != nil || !expiresAt.After(nowTime.UTC()) {
		return DeviceTokenRecord{}, ErrDeviceChallengeExpired
	}

	transcript := DeviceRefreshSignPayload(input.DeviceID, input.ChallengeID, challengeNonce, pubKey)
	if !ed25519.Verify(ed25519.PublicKey(pubKey), transcript, input.Signature) {
		if bumpErr := recordChallengeFailedAttemptTx(ctx, tx, input.ChallengeID); bumpErr != nil {
			return DeviceTokenRecord{}, bumpErr
		}
		if commitErr := tx.Commit(); commitErr != nil {
			return DeviceTokenRecord{}, commitErr
		}
		return DeviceTokenRecord{}, ErrDeviceSignatureInvalid
	}

	scopes, err := unmarshalScopesJSON(scopesJSON)
	if err != nil || len(scopes) == 0 {
		return DeviceTokenRecord{}, ErrInvalidDeviceScope
	}

	consumedResult, err := tx.ExecContext(ctx, `
		UPDATE device_pairing_challenges
		SET consumed_at = ?, consumed_by_device_id = ?
		WHERE id = ? AND consumed_at IS NULL
	`, nowText, input.DeviceID, input.ChallengeID)
	if err != nil {
		return DeviceTokenRecord{}, err
	}
	if rows, _ := consumedResult.RowsAffected(); rows != 1 {
		return DeviceTokenRecord{}, ErrDeviceChallengeConsumed
	}

	if input.RevokePreviousTokens {
		if _, err := tx.ExecContext(ctx, `
			UPDATE device_tokens SET revoked_at = ?
			WHERE device_id = ? AND revoked_at IS NULL
		`, nowText, input.DeviceID); err != nil {
			return DeviceTokenRecord{}, err
		}
	}

	tokenID := ids.New("dtok")
	tokenExpiresAt := FormatTimestamp(input.TokenExpiresAt.UTC())
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO device_tokens (
			id, device_id, token_hash, created_at, expires_at
		) VALUES (?, ?, ?, ?, ?)
	`, tokenID, input.DeviceID, input.TokenHash, nowText, tokenExpiresAt); err != nil {
		return DeviceTokenRecord{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE devices SET last_seen_at = ? WHERE id = ? AND status = 'active'
	`, nowText, input.DeviceID); err != nil {
		return DeviceTokenRecord{}, err
	}

	tokenPayload, err := marshalDeviceAuditPayload(map[string]any{
		"deviceId": input.DeviceID,
		"tokenId":  tokenID,
		"scopes":   stringsAsAny(scopes),
		"reason":   "refresh",
	})
	if err != nil {
		return DeviceTokenRecord{}, err
	}
	if err := recordAuditTx(ctx, tx, "", "device", input.DeviceID, "device.token.issued", input.DeviceID, tokenPayload); err != nil {
		return DeviceTokenRecord{}, err
	}

	if err := tx.Commit(); err != nil {
		return DeviceTokenRecord{}, err
	}
	return DeviceTokenRecord{
		ID:        tokenID,
		DeviceID:  input.DeviceID,
		Scopes:    scopes,
		CreatedAt: nowText,
		ExpiresAt: tokenExpiresAt,
	}, nil
}

// AuthenticateDeviceToken resolves a SHA-256 token digest and fails closed for
// unknown, revoked, or expired credentials. This hot path is read-only so
// normal RPC traffic does not contend on SQLite writes; call
// TouchDeviceTokenLastSeen separately once scope authorization succeeds.
func (r *Repository) AuthenticateDeviceToken(ctx context.Context, tokenHash string, nowTime time.Time) (AuthenticatedDeviceToken, error) {
	if len(tokenHash) != sha256.Size*2 {
		return AuthenticatedDeviceToken{}, ErrDeviceTokenUnknown
	}
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	nowUTC := nowTime.UTC()

	var (
		tokenID          string
		deviceID         string
		expiresAtText    string
		tokenRevokedAt   sql.NullString
		displayName      string
		deviceStatus     string
		deviceRevokedAt  sql.NullString
		deviceScopesJSON string
	)
	curDB := r.CurrentDB()
	if curDB == nil {
		return AuthenticatedDeviceToken{}, ErrDatabaseUnavailable
	}
	err := curDB.QueryRowContext(ctx, `
		SELECT t.id, t.device_id, t.expires_at, t.revoked_at,
		       d.display_name, d.status, d.revoked_at, d.scopes_json
		FROM device_tokens t
		JOIN devices d ON d.id = t.device_id
		WHERE t.token_hash = ?
	`, tokenHash).Scan(
		&tokenID, &deviceID, &expiresAtText, &tokenRevokedAt,
		&displayName, &deviceStatus, &deviceRevokedAt, &deviceScopesJSON,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return AuthenticatedDeviceToken{}, ErrDeviceTokenUnknown
	}
	if err != nil {
		return AuthenticatedDeviceToken{}, err
	}
	partial := AuthenticatedDeviceToken{
		TokenID:     tokenID,
		DeviceID:    deviceID,
		DisplayName: displayName,
	}
	if deviceStatus != DeviceStatusActive || deviceRevokedAt.Valid {
		return partial, ErrDeviceRevoked
	}
	if tokenRevokedAt.Valid {
		return partial, ErrDeviceTokenRevoked
	}
	expiresAt, err := persisttime.ParseCanonical(expiresAtText)
	if err != nil || !expiresAt.After(nowUTC) {
		return partial, ErrDeviceTokenExpired
	}

	deviceScopes, err := unmarshalScopesJSON(deviceScopesJSON)
	if err != nil || len(deviceScopes) == 0 {
		return partial, ErrInvalidDeviceScope
	}
	return AuthenticatedDeviceToken{
		TokenID:     tokenID,
		DeviceID:    deviceID,
		DisplayName: displayName,
		Scopes:      deviceScopes,
		ExpiresAt:   expiresAt,
	}, nil
}

// TouchDeviceTokenLastSeen records last_seen_at / last_used_at only when the
// stored value is absent or older than deviceLastSeenUpdateInterval, keeping
// active device traffic mostly read-only while preserving accurate recency.
func (r *Repository) TouchDeviceTokenLastSeen(ctx context.Context, deviceID, tokenID string, nowTime time.Time) error {
	curDB := r.CurrentDB()
	if curDB == nil {
		return ErrDatabaseUnavailable
	}
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	nowUTC := nowTime.UTC()
	nowText := FormatTimestamp(nowUTC)
	staleBefore := FormatTimestamp(nowUTC.Add(-deviceLastSeenUpdateInterval))

	tx, err := curDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		UPDATE devices SET last_seen_at = ?
		WHERE id = ? AND status = 'active' AND revoked_at IS NULL
		  AND (last_seen_at IS NULL OR last_seen_at < ?)
	`, nowText, deviceID, staleBefore); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE device_tokens SET last_used_at = ?
		WHERE id = ? AND revoked_at IS NULL
		  AND (last_used_at IS NULL OR last_used_at < ?)
	`, nowText, tokenID, staleBefore); err != nil {
		return err
	}
	return tx.Commit()
}

// IsDeviceTokenActive reports whether tokenID still belongs to an active
// device and has not been revoked. Used after registering a live stream to
// close the race window between initial authentication and RevokeDevice.
func (r *Repository) IsDeviceTokenActive(ctx context.Context, deviceID, tokenID string) bool {
	curDB := r.CurrentDB()
	if curDB == nil {
		return false
	}
	// Look up a single active token/device pair for stream-registration fencing.
	return curDB.QueryRowContext(ctx, `
		SELECT 1
		FROM device_tokens t
		JOIN devices d ON d.id = t.device_id
		WHERE t.id = ? AND t.device_id = ? AND t.revoked_at IS NULL AND d.status = 'active' AND d.revoked_at IS NULL
	`, tokenID, deviceID).Scan(new(int)) == nil
}

// ListDevices returns paired devices ordered newest first.
func (r *Repository) ListDevices(ctx context.Context, includeRevoked bool) ([]DeviceRecord, error) {
	query := `
		SELECT id, display_name, public_key, public_key_fingerprint, scopes_json,
		       status, created_at, last_seen_at, revoked_at, revoked_reason
		FROM devices`
	if !includeRevoked {
		query += ` WHERE status = 'active'`
	}
	query += ` ORDER BY created_at DESC, id DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var devices []DeviceRecord
	for rows.Next() {
		record, err := scanDeviceRow(rows)
		if err != nil {
			return nil, err
		}
		devices = append(devices, record)
	}
	return devices, rows.Err()
}

// RevokeDevice marks a device revoked, immediately revokes every active token
// issued to it, invalidates any unconsumed refresh challenges for it, and
// writes a content-free device.revoked audit row in one transaction. Revoking
// an already-revoked device is idempotent and returns the existing record.
func (r *Repository) RevokeDevice(ctx context.Context, deviceID, reason, actorType, actorID string, nowTime time.Time) (DeviceRecord, error) {
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	nowText := FormatTimestamp(nowTime.UTC())
	if actorType == "" {
		actorType = "client"
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return DeviceRecord{}, err
	}
	defer func() { _ = tx.Rollback() }()

	record, err := scanDeviceRow(tx.QueryRowContext(ctx, `
		SELECT id, display_name, public_key, public_key_fingerprint, scopes_json,
		       status, created_at, last_seen_at, revoked_at, revoked_reason
		FROM devices
		WHERE id = ?
	`, deviceID))
	if errors.Is(err, sql.ErrNoRows) {
		return DeviceRecord{}, ErrDeviceNotFound
	}
	if err != nil {
		return DeviceRecord{}, err
	}
	if record.Status == DeviceStatusRevoked {
		return record, nil
	}

	trimmedReason := strings.TrimSpace(reason)
	if _, err := tx.ExecContext(ctx, `
		UPDATE devices
		SET status = 'revoked', revoked_at = ?, revoked_reason = ?
		WHERE id = ? AND status = 'active'
	`, nowText, nullableText(trimmedReason), deviceID); err != nil {
		return DeviceRecord{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE device_tokens
		SET revoked_at = ?
		WHERE device_id = ? AND revoked_at IS NULL
	`, nowText, deviceID); err != nil {
		return DeviceRecord{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE device_pairing_challenges
		SET consumed_at = ?
		WHERE device_id = ? AND consumed_at IS NULL
	`, nowText, deviceID); err != nil {
		return DeviceRecord{}, err
	}

	payloadMap := map[string]any{
		"deviceId":    deviceID,
		"displayName": record.DisplayName,
	}
	if trimmedReason != "" {
		payloadMap["reason"] = trimmedReason
	}
	revokedPayload, err := marshalDeviceAuditPayload(payloadMap)
	if err != nil {
		return DeviceRecord{}, err
	}
	if err := recordAuditTx(ctx, tx, "", actorType, actorID, "device.revoked", deviceID, revokedPayload); err != nil {
		return DeviceRecord{}, err
	}

	if err := tx.Commit(); err != nil {
		return DeviceRecord{}, err
	}
	record.Status = DeviceStatusRevoked
	record.RevokedAt = sql.NullString{String: nowText, Valid: true}
	if trimmedReason != "" {
		record.RevokedReason = sql.NullString{String: trimmedReason, Valid: true}
	}
	return record, nil
}

// PurgeExpiredDeviceAuthState removes aged expired/consumed challenges and
// aged expired/revoked tokens in bounded batches so auth tables stay small
// without deleting durable device records.
func (r *Repository) PurgeExpiredDeviceAuthState(ctx context.Context, nowTime time.Time) (int64, error) {
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	challengeCutoff := FormatTimestamp(nowTime.UTC().Add(-time.Hour))
	tokenCutoff := FormatTimestamp(nowTime.UTC().Add(-24 * time.Hour))

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	res1, err := tx.ExecContext(ctx, `
		DELETE FROM device_pairing_challenges
		WHERE id IN (
			SELECT id FROM device_pairing_challenges
			WHERE expires_at < ? OR (consumed_at IS NOT NULL AND consumed_at < ?)
			LIMIT ?
		)
	`, challengeCutoff, challengeCutoff, MaxDevicePurgeBatch)
	if err != nil {
		return 0, err
	}
	res2, err := tx.ExecContext(ctx, `
		DELETE FROM device_tokens
		WHERE id IN (
			SELECT id FROM device_tokens
			WHERE expires_at < ? OR (revoked_at IS NOT NULL AND revoked_at < ?)
			LIMIT ?
		)
	`, tokenCutoff, tokenCutoff, MaxDevicePurgeBatch)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	n1, _ := res1.RowsAffected()
	n2, _ := res2.RowsAffected()
	return n1 + n2, nil
}

func recordChallengeFailedAttemptTx(ctx context.Context, tx *sql.Tx, challengeID string) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE device_pairing_challenges
		SET failed_attempts = failed_attempts + 1
		WHERE id = ? AND consumed_at IS NULL
	`, challengeID)
	return err
}

type deviceRowScanner interface {
	Scan(dest ...any) error
}

func scanDeviceRow(scanner deviceRowScanner) (DeviceRecord, error) {
	var (
		record     DeviceRecord
		scopesJSON string
	)
	if err := scanner.Scan(
		&record.ID,
		&record.DisplayName,
		&record.PublicKey,
		&record.PublicKeyFingerprint,
		&scopesJSON,
		&record.Status,
		&record.CreatedAt,
		&record.LastSeenAt,
		&record.RevokedAt,
		&record.RevokedReason,
	); err != nil {
		return DeviceRecord{}, err
	}
	scopes, err := unmarshalScopesJSON(scopesJSON)
	if err != nil {
		return DeviceRecord{}, err
	}
	record.Scopes = scopes
	return record, nil
}

func marshalDeviceAuditPayload(payload map[string]any) (string, error) {
	data, err := safejson.MarshalCanonical(payload)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func stringsAsAny(values []string) []any {
	out := make([]any, len(values))
	for i, value := range values {
		out[i] = value
	}
	return out
}
