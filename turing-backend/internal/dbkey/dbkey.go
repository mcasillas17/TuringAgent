// Package dbkey defines the database encryption key domain, wrapped-DEK
// envelope layout, custody classification, and offline stdin key channel for
// TUR-022.
//
// It deliberately imports only the Go standard library (never database/sql or
// any SQLite driver) so both the orchestrator and the host ./turing command
// share one exact contract while preserving TestTheTuringCommandImportsNoSQLitePackage.
//
// Key domains stay strictly separate from TURING_INTEGRATION_KEY (secretbox):
// neither derives from the other and no path may substitute one for the other.
package dbkey

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	// KeyBytes is the exact raw DEK size for SQLCipher AES-256-CBC + HMAC-SHA512.
	KeyBytes = 32
	// KeyHexLength is the exact hex-encoded DEK length (64 hex characters).
	KeyHexLength = KeyBytes * 2

	// EnvelopeFormatVersion is the current wrapped-DEK envelope schema version.
	EnvelopeFormatVersion = 1

	// KeysSubdir is the managed wrapper directory inside data/.
	KeysSubdir = "keys"
	// PrimaryWrapperFileName is the single primary managed DEK wrapper.
	PrimaryWrapperFileName = "turing.db.dek"
	// RotationWrapperFileName is the atomic staging file for KEK rotation.
	RotationWrapperFileName = "turing.db.dek.next"

	// RetirementSentinelFileName is the durable restart-suppression sentinel
	// honored on every boot so `restart: unless-stopped` never resurrects a
	// key holder mid-retirement (TUR-022 G7/G11).
	RetirementSentinelFileName = "turing.db.retiring"
	// MigrationSentinelFileName records an active in-progress staged encryption
	// migration so a restart mid-copy boots back into MIGRATING (TUR-022 G7).
	MigrationSentinelFileName = "turing.db.migrating"
	// RetirementReceiptFileName is the durable human-readable retirement report.
	RetirementReceiptFileName = "turing.db.retirement-receipt.json"
	// AutomationLockFailuresFileName records content-free typed durable
	// failures when scheduled automations fire during LOCKED, MIGRATING, or
	// RETIRING states without buffering or replaying work (TUR-022 G6).
	AutomationLockFailuresFileName = "automation-locked-failures.jsonl"

	maxEnvelopeBytes = 16 * 1024
	maxStdinKeyBytes = 128

	dekFingerprintDomain = "turing.db.dek.fingerprint.v1:"

	// HonestyNotice is the required product disclosure text (TUR-022 G12).
	// It explicitly distinguishes whole-database cryptographic retirement from
	// per-session logical withdrawal (TUR-004), discloses separately governed
	// files and user-created copies, and never claims forensic erasure.
	HonestyNotice = "Database encryption and cryptographic retirement govern the entire managed SQLite database and managed backups as one unit; one database key cannot erase an individual conversation (per-session deletion remains TUR-004 logical withdrawal). Cryptographic retirement makes managed ciphertext unreachable by destroying managed wrappers and hardware-bound custody keys, not by forensic media erasure — it does not wipe process-memory remnants, pre-encryption disk remnants, SSD wear-leveling blocks, separately governed skills/imported/*/SKILL.md recovery exports, data/attachments/ blobs, sandbox artifacts, session/memory exports, or user-created copies."
)

// EncryptionMode is the DATABASE_ENCRYPTION selector value (never key material).
type EncryptionMode string

const (
	ModeOff      EncryptionMode = "off"
	ModeKeystore EncryptionMode = "keystore"
)

// ParseMode validates DATABASE_ENCRYPTION ("", "off", or "keystore").
func ParseMode(raw string) (EncryptionMode, error) {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case "", string(ModeOff):
		return ModeOff, nil
	case string(ModeKeystore):
		return ModeKeystore, nil
	default:
		return "", errors.New("DATABASE_ENCRYPTION must be \"off\" or \"keystore\"")
	}
}

// CustodyClass classifies the host keystore's KEK custody. Unknown, synced,
// escrowed, exportable, or device-backed-up custody fails closed to
// CustodyEncryptionOnly.
type CustodyClass string

const (
	CustodyEncryptionOnly     CustodyClass = "encryption_only"
	CustodyRetirementEligible CustodyClass = "retirement_eligible"
)

// ParseCustodyClass normalizes raw to a valid CustodyClass, failing closed to
// CustodyEncryptionOnly for any unrecognized value.
func ParseCustodyClass(raw string) CustodyClass {
	if strings.TrimSpace(strings.ToLower(raw)) == string(CustodyRetirementEligible) {
		return CustodyRetirementEligible
	}
	return CustodyEncryptionOnly
}

// ExternalWrapperState tracks whether any external/synced/escrowed wrapper copy
// is known not to exist. Unknown or recoverable states block retirement.
type ExternalWrapperState string

const (
	ExternalWrapperUnknown           ExternalWrapperState = "unknown"
	ExternalWrapperNoneConfirmed     ExternalWrapperState = "none_confirmed"
	ExternalWrapperRecoverableExists ExternalWrapperState = "recoverable_external_exists"
)

// ParseExternalWrapperState fails closed to ExternalWrapperUnknown.
func ParseExternalWrapperState(raw string) ExternalWrapperState {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case string(ExternalWrapperNoneConfirmed):
		return ExternalWrapperNoneConfirmed
	case string(ExternalWrapperRecoverableExists):
		return ExternalWrapperRecoverableExists
	default:
		return ExternalWrapperUnknown
	}
}

var (
	// ErrInvalidKey reports malformed or zero-value database key material
	// without ever echoing key bytes.
	ErrInvalidKey = errors.New("invalid database encryption key")
	// ErrKeyDomainCollision reports an attempt to reuse TURING_INTEGRATION_KEY
	// as the database DEK (forbidden by TUR-022 key-domain separation).
	ErrKeyDomainCollision = errors.New("database encryption key must be distinct from TURING_INTEGRATION_KEY")
	// ErrInvalidEnvelope reports a missing, unreadable, or corrupt DEK wrapper.
	ErrInvalidEnvelope = errors.New("database key wrapper is invalid")
)

// Key holds a 32-byte raw SQLCipher DEK in memory. Formatting with %v, %s, or
// %#v always prints a redacted literal so key bytes can never leak into logs
// or error messages.
type Key struct {
	raw   [KeyBytes]byte
	valid bool
}

// NewKey copies a 32-byte DEK into a new Key, rejecting wrong lengths or
// all-zero slices. Callers should zero raw immediately after NewKey returns.
func NewKey(raw []byte) (*Key, error) {
	if len(raw) != KeyBytes {
		return nil, fmt.Errorf("%w: expected %d bytes", ErrInvalidKey, KeyBytes)
	}
	var zero [KeyBytes]byte
	if subtle.ConstantTimeCompare(raw, zero[:]) == 1 {
		return nil, fmt.Errorf("%w: key must not be all zeros", ErrInvalidKey)
	}
	k := &Key{valid: true}
	copy(k.raw[:], raw)
	return k, nil
}

// GenerateKey generates a fresh 32-byte database DEK from crypto/rand.
func GenerateKey() (*Key, error) {
	buf := make([]byte, KeyBytes)
	defer ZeroBytes(buf)
	if _, err := io.ReadFull(rand.Reader, buf); err != nil {
		return nil, fmt.Errorf("generate database encryption key: %w", err)
	}
	return NewKey(buf)
}

// ParseHexKey parses a 64-character hex DEK without echoing any input bytes on
// failure.
func ParseHexKey(raw string) (*Key, error) {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) != KeyHexLength {
		return nil, fmt.Errorf("%w: expected %d hexadecimal characters", ErrInvalidKey, KeyHexLength)
	}
	decoded := make([]byte, KeyBytes)
	defer ZeroBytes(decoded)
	if _, err := hex.Decode(decoded, []byte(trimmed)); err != nil {
		return nil, fmt.Errorf("%w: malformed hexadecimal encoding", ErrInvalidKey)
	}
	return NewKey(decoded)
}

// ParseHexKeyBytes parses a 64-hex-character byte slice (trimming ASCII
// whitespace/newlines) without creating a Go string copy of the secret.
func ParseHexKeyBytes(raw []byte) (*Key, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) != KeyHexLength {
		return nil, fmt.Errorf("%w: expected %d hexadecimal characters", ErrInvalidKey, KeyHexLength)
	}
	decoded := make([]byte, KeyBytes)
	defer ZeroBytes(decoded)
	if _, err := hex.Decode(decoded, trimmed); err != nil {
		return nil, fmt.Errorf("%w: malformed hexadecimal encoding", ErrInvalidKey)
	}
	return NewKey(decoded)
}

// ReadKeyFromReader reads one hex-encoded 32-byte DEK from an offline key
// channel (such as stdin piped into check-database / check-backup / check-restore)
// and zeroes the read buffer before returning.
func ReadKeyFromReader(r io.Reader) (*Key, error) {
	if r == nil {
		return nil, fmt.Errorf("%w: key input stream is unavailable", ErrInvalidKey)
	}
	buf := make([]byte, maxStdinKeyBytes+1)
	defer ZeroBytes(buf)
	n, err := io.ReadFull(r, buf)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, fmt.Errorf("%w: read key channel failed", ErrInvalidKey)
	}
	if n == 0 {
		return nil, fmt.Errorf("%w: empty key input", ErrInvalidKey)
	}
	if n > maxStdinKeyBytes {
		return nil, fmt.Errorf("%w: key input exceeds maximum length", ErrInvalidKey)
	}
	data := buf[:n]
	if idx := bytes.IndexByte(data, '\n'); idx >= 0 {
		data = data[:idx]
	}
	return ParseHexKeyBytes(data)
}

// Clone returns an independent copy of k.
func (k *Key) Clone() (*Key, error) {
	if k == nil || !k.valid {
		return nil, ErrInvalidKey
	}
	c := &Key{valid: true}
	copy(c.raw[:], k.raw[:])
	return c, nil
}

// Valid reports whether k holds live non-zero key material.
func (k *Key) Valid() bool {
	return k != nil && k.valid
}

// BytesCopy returns a newly allocated 32-byte copy of k. Callers MUST call
// ZeroBytes on the returned slice as soon as possible.
func (k *Key) BytesCopy() ([]byte, error) {
	if !k.Valid() {
		return nil, ErrInvalidKey
	}
	out := make([]byte, KeyBytes)
	copy(out, k.raw[:])
	return out, nil
}

// HexBytes returns the lowercase 64-byte ASCII hex encoding of k. Callers MUST
// call ZeroBytes on the returned slice immediately after use.
func (k *Key) HexBytes() ([]byte, error) {
	if !k.Valid() {
		return nil, ErrInvalidKey
	}
	out := make([]byte, KeyHexLength)
	hex.Encode(out, k.raw[:])
	return out, nil
}

// Fingerprint returns a safe, domain-separated 8-character hex identifier for
// this DEK (never revealing key material).
func (k *Key) Fingerprint() string {
	if !k.Valid() {
		return ""
	}
	h := sha256.New()
	_, _ = h.Write([]byte(dekFingerprintDomain))
	_, _ = h.Write(k.raw[:])
	sum := h.Sum(nil)
	return hex.EncodeToString(sum[:4])
}

// EqualsCredentialKeyHex checks in constant time whether k matches a
// hex-encoded TURING_INTEGRATION_KEY, enforcing TUR-022 key domain separation.
func (k *Key) EqualsCredentialKeyHex(integrationKeyHex string) bool {
	if !k.Valid() {
		return false
	}
	trimmed := strings.TrimSpace(integrationKeyHex)
	if len(trimmed) != KeyHexLength {
		return false
	}
	decoded := make([]byte, KeyBytes)
	defer ZeroBytes(decoded)
	if _, err := hex.Decode(decoded, []byte(trimmed)); err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(k.raw[:], decoded) == 1
}

// Zero overwrites the in-memory key bytes and invalidates k.
func (k *Key) Zero() {
	if k == nil {
		return
	}
	ZeroBytes(k.raw[:])
	k.valid = false
}

// String never reveals key material.
func (k *Key) String() string { return "[redacted-database-key]" }

// GoString never reveals key material.
func (k *Key) GoString() string { return "[redacted-database-key]" }

// ZeroBytes overwrites b with zeros in place.
func ZeroBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// Envelope is the KEK-sealed DEK wrapper persisted at data/keys/turing.db.dek.
// It never holds plaintext key material.
type Envelope struct {
	FormatVersion        int                  `json:"format_version"`
	KEKID                string               `json:"kek_id"`
	CustodyClass         CustodyClass         `json:"custody_class"`
	ExternalWrapperState ExternalWrapperState `json:"external_wrapper_state"`
	Algorithm            string               `json:"algorithm"`
	WrappedDEKB64        string               `json:"wrapped_dek_b64"`
	DEKFingerprint       string               `json:"dek_fingerprint"`
	CreatedAt            string               `json:"created_at"`
	RotatedAt            string               `json:"rotated_at,omitempty"`
}

// Validate checks structural invariants on a wrapped-key envelope.
func (e Envelope) Validate() error {
	if e.FormatVersion != EnvelopeFormatVersion {
		return fmt.Errorf("%w: unsupported format_version %d", ErrInvalidEnvelope, e.FormatVersion)
	}
	if strings.TrimSpace(e.KEKID) == "" || len(e.KEKID) > 256 {
		return fmt.Errorf("%w: kek_id is required", ErrInvalidEnvelope)
	}
	if e.CustodyClass != CustodyEncryptionOnly && e.CustodyClass != CustodyRetirementEligible {
		return fmt.Errorf("%w: invalid custody_class", ErrInvalidEnvelope)
	}
	if e.ExternalWrapperState != ExternalWrapperUnknown &&
		e.ExternalWrapperState != ExternalWrapperNoneConfirmed &&
		e.ExternalWrapperState != ExternalWrapperRecoverableExists {
		return fmt.Errorf("%w: invalid external_wrapper_state", ErrInvalidEnvelope)
	}
	if strings.TrimSpace(e.Algorithm) == "" || len(e.Algorithm) > 128 {
		return fmt.Errorf("%w: algorithm is required", ErrInvalidEnvelope)
	}
	if strings.TrimSpace(e.WrappedDEKB64) == "" {
		return fmt.Errorf("%w: wrapped_dek_b64 is required", ErrInvalidEnvelope)
	}
	decoded, err := base64.StdEncoding.DecodeString(e.WrappedDEKB64)
	if err != nil || len(decoded) < KeyBytes {
		return fmt.Errorf("%w: wrapped_dek_b64 must be valid base64 ciphertext", ErrInvalidEnvelope)
	}
	if len(e.DEKFingerprint) != 8 {
		return fmt.Errorf("%w: dek_fingerprint must be 8 hex chars", ErrInvalidEnvelope)
	}
	if _, err := hex.DecodeString(e.DEKFingerprint); err != nil {
		return fmt.Errorf("%w: dek_fingerprint must be valid hex", ErrInvalidEnvelope)
	}
	if strings.TrimSpace(e.CreatedAt) == "" {
		return fmt.Errorf("%w: created_at is required", ErrInvalidEnvelope)
	}
	return nil
}

func KeysDir(dataDir string) string {
	return filepath.Join(dataDir, KeysSubdir)
}

func PrimaryWrapperPath(dataDir string) string {
	return filepath.Join(dataDir, KeysSubdir, PrimaryWrapperFileName)
}

func RotationWrapperPath(dataDir string) string {
	return filepath.Join(dataDir, KeysSubdir, RotationWrapperFileName)
}

func RetirementSentinelPath(dataDir string) string {
	return filepath.Join(dataDir, RetirementSentinelFileName)
}

func MigrationSentinelPath(dataDir string) string {
	return filepath.Join(dataDir, MigrationSentinelFileName)
}

// IntegrationKeyFingerprintHex computes the non-secret 4-byte hex fingerprint
// matching secretbox's sealed header bytes [1:5] (SHA256(key)[:4]) so offline
// restore containers can report credential-domain mismatches without ever
// receiving TURING_INTEGRATION_KEY itself.
func IntegrationKeyFingerprintHex(integrationKeyHex string) (string, bool) {
	trimmed := strings.TrimSpace(integrationKeyHex)
	if len(trimmed) != KeyHexLength {
		return "", false
	}
	decoded := make([]byte, KeyBytes)
	defer ZeroBytes(decoded)
	if _, err := hex.Decode(decoded, []byte(trimmed)); err != nil {
		return "", false
	}
	sum := sha256.Sum256(decoded)
	return hex.EncodeToString(sum[:4]), true
}

func RetirementReceiptPath(dataDir string) string {
	return filepath.Join(dataDir, RetirementReceiptFileName)
}

func AutomationLockFailuresPath(dataDir string) string {
	return filepath.Join(dataDir, AutomationLockFailuresFileName)
}

// ReadEnvelope reads and validates a private 0600 wrapper file, refusing
// symlinks or group/world-accessible permissions.
func ReadEnvelope(path string) (Envelope, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return Envelope{}, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return Envelope{}, fmt.Errorf("%w: wrapper must be a regular file", ErrInvalidEnvelope)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return Envelope{}, fmt.Errorf("%w: wrapper must have mode 0600", ErrInvalidEnvelope)
	}
	file, err := os.Open(path)
	if err != nil {
		return Envelope{}, err
	}
	defer func() { _ = file.Close() }()
	raw, err := io.ReadAll(io.LimitReader(file, maxEnvelopeBytes+1))
	if err != nil {
		return Envelope{}, err
	}
	if len(raw) > maxEnvelopeBytes {
		return Envelope{}, fmt.Errorf("%w: wrapper exceeds size limit", ErrInvalidEnvelope)
	}
	var env Envelope
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&env); err != nil {
		return Envelope{}, fmt.Errorf("%w: parse failed", ErrInvalidEnvelope)
	}
	if err := env.Validate(); err != nil {
		return Envelope{}, err
	}
	return env, nil
}

// WriteEnvelopeAtomic writes env to path atomically with 0700 parent dir and
// 0600 file permissions, fsyncing both file and parent directory.
func WriteEnvelopeAtomic(path string, env Envelope) error {
	if err := env.Validate(); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := ensurePrivateDir(dir); err != nil {
		return err
	}
	data, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, ".dek-tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	committed = true
	return syncDir(dir)
}

// CommitRotationWrapper atomically replaces data/keys/turing.db.dek with the
// validated staging wrapper data/keys/turing.db.dek.next (TUR-022 G9).
// Because POSIX rename over an existing file is atomic, there is never a window
// with zero valid wrappers on disk.
func CommitRotationWrapper(dataDir string) error {
	nextPath := RotationWrapperPath(dataDir)
	if _, err := ReadEnvelope(nextPath); err != nil {
		return fmt.Errorf("validate staged rotation wrapper: %w", err)
	}
	primaryPath := PrimaryWrapperPath(dataDir)
	if err := os.Rename(nextPath, primaryPath); err != nil {
		return fmt.Errorf("commit rotation wrapper: %w", err)
	}
	return syncDir(KeysDir(dataDir))
}

// DestroyManagedWrappers removes primary, rotation-staging, and any leftover
// atomic-write temporary wrapper files under data/keys/ and fsyncs the
// directory (TUR-022 G10/G11).
func DestroyManagedWrappers(dataDir string) ([]string, error) {
	var destroyed []string
	for _, item := range []struct {
		rel  string
		path string
	}{
		{filepath.Join("data", KeysSubdir, PrimaryWrapperFileName), PrimaryWrapperPath(dataDir)},
		{filepath.Join("data", KeysSubdir, RotationWrapperFileName), RotationWrapperPath(dataDir)},
	} {
		if _, err := os.Lstat(item.path); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return destroyed, err
		}
		if err := os.Remove(item.path); err != nil {
			return destroyed, err
		}
		destroyed = append(destroyed, item.rel)
	}
	keysDir := KeysDir(dataDir)
	if entries, err := os.ReadDir(keysDir); err == nil {
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasPrefix(entry.Name(), ".dek-tmp-") {
				continue
			}
			p := filepath.Join(keysDir, entry.Name())
			if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
				return destroyed, err
			}
			destroyed = append(destroyed, filepath.Join("data", KeysSubdir, entry.Name()))
		}
	}
	_ = syncDir(keysDir)
	return destroyed, nil
}

func ensurePrivateDir(dir string) error {
	info, err := os.Lstat(dir)
	if errors.Is(err, os.ErrNotExist) {
		if mkErr := os.MkdirAll(dir, 0o700); mkErr != nil {
			return mkErr
		}
		return os.Chmod(dir, 0o700)
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return fmt.Errorf("%s must be a real directory, not a symlink", dir)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("%s must have mode 0700 (got %04o)", dir, info.Mode().Perm())
	}
	return nil
}

func syncDir(dir string) error {
	f, err := os.Open(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	syncErr := f.Sync()
	closeErr := f.Close()
	if syncErr != nil {
		return syncErr
	}
	return closeErr
}
