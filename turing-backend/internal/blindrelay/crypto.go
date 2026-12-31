// Package blindrelay implements Turing's opt-in opaque-envelope blind relay
// (MOB-002).
//
// Security boundaries:
//   - End-to-end authenticated encryption (ephemeral X25519 ECDH + HKDF-SHA256
//   - AES-256-GCM) with Ed25519 sender authentication.
//   - The relay holds ONLY pinned Ed25519 public keys for transport and sender
//     authentication. It never receives X25519 private keys, never decrypts
//     payloads, and has zero key-minting or credential-issuance power.
//   - Every envelope binds version, envelope ID, sender ID, recipient ID,
//     timestamps, ephemeral public key, salt, and nonce in both the Ed25519
//     signature transcript and AES-256-GCM AAD so a compromised relay cannot
//     read, forge, reroute, or extend the lifetime of any message.
//   - Recipients enforce local expiry and replay protection fail-closed even
//     against a compromised relay that holds and replays previously seen
//     envelopes.
package blindrelay

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	EnvelopeVersion = 1

	envelopeSigDomain  = "turing.blind-relay.envelope.v1"
	envelopeAEADDomain = "turing.blind-relay.aead.v1"

	envelopeSaltBytes  = 16
	envelopeNonceBytes = 12
	aeadKeyBytes       = 32
	envelopeIDBytes    = 16
	maxActorIDBytes    = 128
	maxEnvelopeIDBytes = 128

	// DefaultMaxPayloadBytes caps raw ciphertext size per envelope (64 KiB).
	DefaultMaxPayloadBytes = 64 * 1024
	// HardMaxPayloadBytes is the absolute upper ceiling enforced even when
	// operators configure a larger per-envelope cap (256 KiB).
	HardMaxPayloadBytes = 256 * 1024
	// DefaultEnvelopeTTL is used when a caller omits a TTL.
	DefaultEnvelopeTTL = 60 * time.Second
	// DefaultMaxEnvelopeTTL bounds how long any ciphertext may sit on a relay.
	DefaultMaxEnvelopeTTL = 5 * time.Minute
	// DefaultMaxReplayEntries bounds the recipient replay guard memory.
	DefaultMaxReplayEntries = 4096
)

var (
	ErrInvalidIdentity        = errors.New("invalid blind relay identity")
	ErrInvalidEnvelope        = errors.New("invalid blind relay envelope")
	ErrEnvelopeExpired        = errors.New("blind relay envelope has expired")
	ErrEnvelopeSignature      = errors.New("blind relay envelope signature verification failed")
	ErrEnvelopeDecrypt        = errors.New("blind relay envelope decryption failed")
	ErrEnvelopeRecipientMatch = errors.New("blind relay envelope recipient does not match")
	ErrEnvelopeSenderMatch    = errors.New("blind relay envelope sender does not match")
	ErrEnvelopeReplayed       = errors.New("blind relay envelope was already processed")
	ErrReplayCapacity         = errors.New("blind relay replay guard capacity reached")
	ErrPayloadTooLarge        = errors.New("blind relay payload exceeds configured byte cap")
)

// Identity holds a hub or paired peer's local private/public Ed25519 signing
// keypair and static X25519 key-agreement keypair. Private keys NEVER leave
// the endpoint and are NEVER shared with the relay.
type Identity struct {
	ID       string
	SignPriv ed25519.PrivateKey
	SignPub  ed25519.PublicKey
	BoxPriv  *ecdh.PrivateKey
	BoxPub   *ecdh.PublicKey
}

// PublicIdentity is the shareable out-of-band pairing material exchanged
// between the home hub and a paired remote peer during SEC-001 pairing.
type PublicIdentity struct {
	ID      string
	SignPub ed25519.PublicKey
	BoxPub  *ecdh.PublicKey
}

// IdentityFile is the JSON serialization format for `turing-relay keygen`.
type IdentityFile struct {
	ID             string `json:"id"`
	Ed25519Public  string `json:"ed25519_public"`
	Ed25519Private string `json:"ed25519_private,omitempty"`
	X25519Public   string `json:"x25519_public"`
	X25519Private  string `json:"x25519_private,omitempty"`
	KeyFingerprint string `json:"key_fingerprint"`
}

// Envelope is the opaque encrypted wire representation stored and forwarded by
// the blind relay. The relay can inspect only ID, SenderID, RecipientID,
// timestamps, and byte size — never plaintext.
type Envelope struct {
	Version         int    `json:"version"`
	ID              string `json:"id"`
	SenderID        string `json:"sender_id"`
	RecipientID     string `json:"recipient_id"`
	CreatedAtUnix   int64  `json:"created_at_unix"`
	ExpiresAtUnix   int64  `json:"expires_at_unix"`
	EphemeralX25519 []byte `json:"ephemeral_x25519_pub"`
	Salt            []byte `json:"salt"`
	Nonce           []byte `json:"nonce"`
	Ciphertext      []byte `json:"ciphertext"`
	Signature       []byte `json:"signature"`
}

// GenerateIdentity creates a fresh Ed25519 + X25519 identity for a hub or peer.
func GenerateIdentity(id string) (*Identity, error) {
	if err := validateActorID(id); err != nil {
		return nil, err
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate ed25519 key: %w", err)
	}
	boxPriv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate x25519 key: %w", err)
	}
	return &Identity{
		ID:       id,
		SignPriv: priv,
		SignPub:  pub,
		BoxPriv:  boxPriv,
		BoxPub:   boxPriv.PublicKey(),
	}, nil
}

// Public returns the public pairing bundle for id.
func (id *Identity) Public() PublicIdentity {
	if id == nil {
		return PublicIdentity{}
	}
	return PublicIdentity{
		ID:      id.ID,
		SignPub: append(ed25519.PublicKey(nil), id.SignPub...),
		BoxPub:  id.BoxPub,
	}
}

// ExportJSON returns a serializable IdentityFile. Set includePrivate=false for
// public-only sharing (e.g. registering a peer with the relay).
func (id *Identity) ExportJSON(includePrivate bool) (IdentityFile, error) {
	if err := id.validate(); err != nil {
		return IdentityFile{}, err
	}
	out := IdentityFile{
		ID:             id.ID,
		Ed25519Public:  base64.StdEncoding.EncodeToString(id.SignPub),
		X25519Public:   base64.StdEncoding.EncodeToString(id.BoxPub.Bytes()),
		KeyFingerprint: PublicKeyFingerprint(id.SignPub),
	}
	if includePrivate {
		out.Ed25519Private = base64.StdEncoding.EncodeToString(id.SignPriv)
		out.X25519Private = base64.StdEncoding.EncodeToString(id.BoxPriv.Bytes())
	}
	return out, nil
}

// ParseEd25519PublicKey decodes a standard base64-encoded 32-byte Ed25519 public key.
func ParseEd25519PublicKey(encoded string) (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("%w: expected base64 32-byte Ed25519 public key", ErrInvalidIdentity)
	}
	return ed25519.PublicKey(raw), nil
}

// ParseX25519PublicKey decodes a standard base64-encoded 32-byte X25519 public key.
func ParseX25519PublicKey(encoded string) (*ecdh.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil || len(raw) != 32 {
		return nil, fmt.Errorf("%w: expected base64 32-byte X25519 public key", ErrInvalidIdentity)
	}
	key, err := ecdh.X25519().NewPublicKey(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid X25519 public key", ErrInvalidIdentity)
	}
	return key, nil
}

// ParsePublicIdentityJSON loads a public-only pairing bundle (Ed25519 + X25519
// public keys) from JSON produced by ExportJSON(false) or
// `turing-relay export-pub`. Files carrying private keys are refused fail-closed
// so a hub's private identity can never be copied onto an edge node by mistake.
func ParsePublicIdentityJSON(raw []byte) (PublicIdentity, error) {
	var doc IdentityFile
	if err := decodeStrictJSON(raw, &doc); err != nil {
		return PublicIdentity{}, fmt.Errorf("%w: malformed public identity JSON", ErrInvalidIdentity)
	}
	if strings.TrimSpace(doc.Ed25519Private) != "" || strings.TrimSpace(doc.X25519Private) != "" {
		return PublicIdentity{}, fmt.Errorf("%w: public identity bundle must not contain private keys (use `turing-relay export-pub`)", ErrInvalidIdentity)
	}
	id := strings.TrimSpace(doc.ID)
	if err := validateActorID(id); err != nil {
		return PublicIdentity{}, err
	}
	signPub, err := ParseEd25519PublicKey(doc.Ed25519Public)
	if err != nil {
		return PublicIdentity{}, err
	}
	boxPub, err := ParseX25519PublicKey(doc.X25519Public)
	if err != nil {
		return PublicIdentity{}, err
	}
	if fp := strings.TrimSpace(doc.KeyFingerprint); fp != "" && fp != PublicKeyFingerprint(signPub) {
		return PublicIdentity{}, fmt.Errorf("%w: key_fingerprint does not match Ed25519 public key", ErrInvalidIdentity)
	}
	return PublicIdentity{
		ID:      id,
		SignPub: signPub,
		BoxPub:  boxPub,
	}, nil
}

// ParseIdentityJSON loads a private Identity from JSON produced by ExportJSON(true)
// or `turing-relay keygen`.
func ParseIdentityJSON(raw []byte) (*Identity, error) {
	var doc IdentityFile
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%w: malformed identity JSON", ErrInvalidIdentity)
	}
	if err := validateActorID(strings.TrimSpace(doc.ID)); err != nil {
		return nil, err
	}
	signPub, err := ParseEd25519PublicKey(doc.Ed25519Public)
	if err != nil {
		return nil, err
	}
	signPrivRaw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(doc.Ed25519Private))
	if err != nil || len(signPrivRaw) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("%w: expected base64 64-byte Ed25519 private key", ErrInvalidIdentity)
	}
	signPriv := ed25519.PrivateKey(signPrivRaw)
	derivedPub, ok := signPriv.Public().(ed25519.PublicKey)
	if !ok || !derivedPub.Equal(signPub) {
		return nil, fmt.Errorf("%w: Ed25519 public/private key mismatch", ErrInvalidIdentity)
	}
	boxPrivRaw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(doc.X25519Private))
	if err != nil || len(boxPrivRaw) != 32 {
		return nil, fmt.Errorf("%w: expected base64 32-byte X25519 private key", ErrInvalidIdentity)
	}
	boxPriv, err := ecdh.X25519().NewPrivateKey(boxPrivRaw)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid X25519 private key", ErrInvalidIdentity)
	}
	boxPubRaw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(doc.X25519Public))
	if err != nil || len(boxPubRaw) != 32 || !boxPriv.PublicKey().Equal(mustX25519Pub(boxPubRaw)) {
		return nil, fmt.Errorf("%w: X25519 public/private key mismatch", ErrInvalidIdentity)
	}
	return &Identity{
		ID:       strings.TrimSpace(doc.ID),
		SignPriv: signPriv,
		SignPub:  signPub,
		BoxPriv:  boxPriv,
		BoxPub:   boxPriv.PublicKey(),
	}, nil
}

func mustX25519Pub(raw []byte) *ecdh.PublicKey {
	k, err := ecdh.X25519().NewPublicKey(raw)
	if err != nil {
		return nil
	}
	return k
}

const (
	maxIdentityFileBytes = 64 * 1024
	maxPeersFileBytes    = 1 << 20 // 1 MiB
)

func readRegularFileBounded(path string, maxBytes int64, requirePrivateMode bool) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("must be a regular file (symlinks and directories are refused)")
	}
	if requirePrivateMode && info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("private key file mode %04o is too permissive; restrict with chmod 0600", info.Mode().Perm())
	}
	if info.Size() <= 0 {
		return nil, fmt.Errorf("file is empty")
	}
	if info.Size() > maxBytes {
		return nil, fmt.Errorf("file exceeds %d bytes", maxBytes)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	finfo, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !os.SameFile(info, finfo) || !finfo.Mode().IsRegular() {
		return nil, fmt.Errorf("file changed or is not a regular file")
	}
	if requirePrivateMode && finfo.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("private key file mode %04o is too permissive; restrict with chmod 0600", finfo.Mode().Perm())
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > maxBytes {
		zeroBytes(raw)
		return nil, fmt.Errorf("file exceeds %d bytes", maxBytes)
	}
	return raw, nil
}

// LoadIdentityFile reads and parses a private Identity JSON file from disk,
// refusing symlinks, directories, oversized files, and group/other-readable
// permission bits (require chmod 0600).
func LoadIdentityFile(path string) (*Identity, error) {
	raw, err := readRegularFileBounded(path, maxIdentityFileBytes, true)
	if err != nil {
		return nil, fmt.Errorf("read identity file: %w", err)
	}
	defer zeroBytes(raw)
	return ParseIdentityJSON(raw)
}

// LoadPublicIdentityFile reads and parses a public-only Identity JSON file
// from disk, refusing symlinks, directories, oversized files, and any file
// carrying private key material.
func LoadPublicIdentityFile(path string) (PublicIdentity, error) {
	raw, err := readRegularFileBounded(path, maxIdentityFileBytes, false)
	if err != nil {
		return PublicIdentity{}, fmt.Errorf("read public identity file: %w", err)
	}
	defer zeroBytes(raw)
	return ParsePublicIdentityJSON(raw)
}

// PublicKeyFingerprint returns a short stable SHA-256 hex prefix for audit/status output.
func PublicKeyFingerprint(pub ed25519.PublicKey) string {
	sum := sha256.Sum256(pub)
	return hex.EncodeToString(sum[:8])
}

func (id *Identity) validate() error {
	if id == nil || validateActorID(id.ID) != nil ||
		len(id.SignPriv) != ed25519.PrivateKeySize ||
		len(id.SignPub) != ed25519.PublicKeySize ||
		id.BoxPriv == nil || id.BoxPub == nil {
		return ErrInvalidIdentity
	}
	return nil
}

func (p PublicIdentity) validate() error {
	if validateActorID(p.ID) != nil ||
		len(p.SignPub) != ed25519.PublicKeySize ||
		p.BoxPub == nil {
		return ErrInvalidIdentity
	}
	return nil
}

func validateActorID(id string) error {
	if id == "" || len(id) > maxActorIDBytes {
		return fmt.Errorf("%w: actor id must be 1..%d ASCII characters", ErrInvalidIdentity, maxActorIDBytes)
	}
	for i := range len(id) {
		c := id[i]
		ok := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.'
		if !ok {
			return fmt.Errorf("%w: actor id contains forbidden characters", ErrInvalidIdentity)
		}
	}
	return nil
}

func validateEnvelopeID(id string) error {
	if id == "" || len(id) > maxEnvelopeIDBytes {
		return fmt.Errorf("%w: envelope id must be 1..%d ASCII characters", ErrInvalidEnvelope, maxEnvelopeIDBytes)
	}
	for i := range len(id) {
		c := id[i]
		ok := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == '-' || c == '_'
		if !ok {
			return fmt.Errorf("%w: envelope id contains forbidden characters", ErrInvalidEnvelope)
		}
	}
	return nil
}

func isForbiddenHeaderRune(r rune) bool {
	return unicode.IsControl(r) || unicode.IsSpace(r)
}

// PayloadBytes returns the stored ciphertext byte length.
func (e Envelope) PayloadBytes() int {
	return len(e.Ciphertext)
}

// Clone returns a deep copy of e so callers cannot mutate relay-stored slices.
func (e Envelope) Clone() Envelope {
	out := e
	out.EphemeralX25519 = append([]byte(nil), e.EphemeralX25519...)
	out.Salt = append([]byte(nil), e.Salt...)
	out.Nonce = append([]byte(nil), e.Nonce...)
	out.Ciphertext = append([]byte(nil), e.Ciphertext...)
	out.Signature = append([]byte(nil), e.Signature...)
	return out
}

// Wipe zeros the ciphertext and cryptographic fields in place on deletion or expiry.
func (e *Envelope) Wipe() {
	if e == nil {
		return
	}
	zeroBytes(e.Ciphertext)
	zeroBytes(e.EphemeralX25519)
	zeroBytes(e.Salt)
	zeroBytes(e.Nonce)
	zeroBytes(e.Signature)
	e.Ciphertext = nil
	e.EphemeralX25519 = nil
	e.Salt = nil
	e.Nonce = nil
	e.Signature = nil
}

// SealEnvelope encrypts plaintext end-to-end from sender to recipient with
// ephemeral X25519 + HKDF-SHA256 + AES-256-GCM and signs the envelope metadata
// and ciphertext digest with sender's Ed25519 private key.
func SealEnvelope(sender *Identity, recipient PublicIdentity, plaintext []byte, ttl time.Duration, now time.Time) (Envelope, error) {
	if err := sender.validate(); err != nil {
		return Envelope{}, err
	}
	if err := recipient.validate(); err != nil {
		return Envelope{}, err
	}
	if sender.ID == recipient.ID {
		return Envelope{}, fmt.Errorf("%w: sender and recipient must differ", ErrInvalidEnvelope)
	}
	if ttl <= 0 {
		ttl = DefaultEnvelopeTTL
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	var idRaw [envelopeIDBytes]byte
	if _, err := io.ReadFull(rand.Reader, idRaw[:]); err != nil {
		return Envelope{}, fmt.Errorf("generate envelope id: %w", err)
	}
	envID := "env_" + hex.EncodeToString(idRaw[:])

	ephemPriv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return Envelope{}, fmt.Errorf("generate ephemeral x25519 key: %w", err)
	}
	sharedSecret, err := ephemPriv.ECDH(recipient.BoxPub)
	if err != nil {
		return Envelope{}, fmt.Errorf("x25519 key agreement: %w", err)
	}
	defer zeroBytes(sharedSecret)

	salt := make([]byte, envelopeSaltBytes)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return Envelope{}, fmt.Errorf("generate salt: %w", err)
	}
	nonce := make([]byte, envelopeNonceBytes)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return Envelope{}, fmt.Errorf("generate nonce: %w", err)
	}

	createdUnix := now.Unix()
	expiresUnix := now.Add(ttl).Unix()
	if expiresUnix <= createdUnix {
		expiresUnix = createdUnix + 1
	}

	ephemPubBytes := ephemPriv.PublicKey().Bytes()
	env := Envelope{
		Version:         EnvelopeVersion,
		ID:              envID,
		SenderID:        sender.ID,
		RecipientID:     recipient.ID,
		CreatedAtUnix:   createdUnix,
		ExpiresAtUnix:   expiresUnix,
		EphemeralX25519: ephemPubBytes,
		Salt:            salt,
		Nonce:           nonce,
	}

	aeadKey, err := deriveAEADKey(sharedSecret, salt, env.SenderID, env.RecipientID, env.ID)
	if err != nil {
		return Envelope{}, err
	}
	defer zeroBytes(aeadKey)

	block, err := aes.NewCipher(aeadKey)
	if err != nil {
		return Envelope{}, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return Envelope{}, err
	}
	aad := envelopeAAD(env)
	env.Ciphertext = gcm.Seal(nil, nonce, plaintext, aad)
	env.Signature = ed25519.Sign(sender.SignPriv, envelopeSignatureTranscript(env))
	return env, nil
}

// VerifyEnvelopeSignature validates the envelope's structural fields and
// Ed25519 signature against senderSignPub without requiring decryption keys.
// The blind relay uses this to refuse spoofed/malformed envelopes while
// retaining zero decryption capability.
func VerifyEnvelopeSignature(env Envelope, senderSignPub ed25519.PublicKey) error {
	if err := validateEnvelopeStructure(env); err != nil {
		return err
	}
	if len(senderSignPub) != ed25519.PublicKeySize {
		return ErrInvalidIdentity
	}
	if !ed25519.Verify(senderSignPub, envelopeSignatureTranscript(env), env.Signature) {
		return ErrEnvelopeSignature
	}
	return nil
}

// OpenEnvelope verifies the sender's Ed25519 signature, enforces local expiry
// and sender/recipient bindings, and decrypts the AES-256-GCM payload using
// recipient's X25519 private key.
func OpenEnvelope(recipient *Identity, expectedSender PublicIdentity, env Envelope, now time.Time) ([]byte, error) {
	if err := recipient.validate(); err != nil {
		return nil, err
	}
	if err := expectedSender.validate(); err != nil {
		return nil, err
	}
	if err := validateEnvelopeStructure(env); err != nil {
		return nil, err
	}
	if env.RecipientID != recipient.ID {
		return nil, ErrEnvelopeRecipientMatch
	}
	if env.SenderID != expectedSender.ID {
		return nil, ErrEnvelopeSenderMatch
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	if now.Unix() > env.ExpiresAtUnix {
		return nil, ErrEnvelopeExpired
	}
	if !ed25519.Verify(expectedSender.SignPub, envelopeSignatureTranscript(env), env.Signature) {
		return nil, ErrEnvelopeSignature
	}

	ephemPub, err := ecdh.X25519().NewPublicKey(env.EphemeralX25519)
	if err != nil {
		return nil, ErrEnvelopeDecrypt
	}
	sharedSecret, err := recipient.BoxPriv.ECDH(ephemPub)
	if err != nil {
		return nil, ErrEnvelopeDecrypt
	}
	defer zeroBytes(sharedSecret)

	aeadKey, err := deriveAEADKey(sharedSecret, env.Salt, env.SenderID, env.RecipientID, env.ID)
	if err != nil {
		return nil, ErrEnvelopeDecrypt
	}
	defer zeroBytes(aeadKey)

	block, err := aes.NewCipher(aeadKey)
	if err != nil {
		return nil, ErrEnvelopeDecrypt
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, ErrEnvelopeDecrypt
	}
	plaintext, err := gcm.Open(nil, env.Nonce, env.Ciphertext, envelopeAAD(env))
	if err != nil {
		return nil, ErrEnvelopeDecrypt
	}
	return plaintext, nil
}

func validateEnvelopeStructure(env Envelope) error {
	if env.Version != EnvelopeVersion {
		return fmt.Errorf("%w: unsupported envelope version %d", ErrInvalidEnvelope, env.Version)
	}
	if err := validateEnvelopeID(env.ID); err != nil {
		return err
	}
	if err := validateActorID(env.SenderID); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidEnvelope, err)
	}
	if err := validateActorID(env.RecipientID); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidEnvelope, err)
	}
	if env.SenderID == env.RecipientID {
		return fmt.Errorf("%w: sender and recipient must differ", ErrInvalidEnvelope)
	}
	if env.CreatedAtUnix <= 0 || env.ExpiresAtUnix <= env.CreatedAtUnix {
		return fmt.Errorf("%w: invalid envelope timestamps", ErrInvalidEnvelope)
	}
	if len(env.EphemeralX25519) != 32 {
		return fmt.Errorf("%w: invalid ephemeral x25519 public key length", ErrInvalidEnvelope)
	}
	if len(env.Salt) != envelopeSaltBytes {
		return fmt.Errorf("%w: invalid salt length", ErrInvalidEnvelope)
	}
	if len(env.Nonce) != envelopeNonceBytes {
		return fmt.Errorf("%w: invalid nonce length", ErrInvalidEnvelope)
	}
	// AES-256-GCM tag is 16 bytes, so ciphertext is at least 16 bytes even for empty plaintext.
	if len(env.Ciphertext) < 16 {
		return fmt.Errorf("%w: ciphertext shorter than AEAD tag", ErrInvalidEnvelope)
	}
	if len(env.Signature) != ed25519.SignatureSize {
		return fmt.Errorf("%w: invalid ed25519 signature length", ErrInvalidEnvelope)
	}
	return nil
}

func deriveAEADKey(sharedSecret, salt []byte, senderID, recipientID, envID string) ([]byte, error) {
	info := envelopeAEADDomain + "\x00" + senderID + "\x00" + recipientID + "\x00" + envID
	return hkdf.Key(sha256.New, sharedSecret, salt, info, aeadKeyBytes)
}

func envelopeAAD(env Envelope) []byte {
	var b strings.Builder
	b.Grow(192)
	b.WriteString(envelopeAEADDomain)
	b.WriteByte('\n')
	b.WriteString(strconv.Itoa(env.Version))
	b.WriteByte('\n')
	b.WriteString(env.ID)
	b.WriteByte('\n')
	b.WriteString(env.SenderID)
	b.WriteByte('\n')
	b.WriteString(env.RecipientID)
	b.WriteByte('\n')
	b.WriteString(strconv.FormatInt(env.CreatedAtUnix, 10))
	b.WriteByte('\n')
	b.WriteString(strconv.FormatInt(env.ExpiresAtUnix, 10))
	b.WriteByte('\n')
	b.WriteString(hex.EncodeToString(env.EphemeralX25519))
	b.WriteByte('\n')
	b.WriteString(hex.EncodeToString(env.Salt))
	b.WriteByte('\n')
	b.WriteString(hex.EncodeToString(env.Nonce))
	return []byte(b.String())
}

func envelopeSignatureTranscript(env Envelope) []byte {
	ctDigest := sha256.Sum256(env.Ciphertext)
	var b strings.Builder
	b.Grow(256)
	b.WriteString(envelopeSigDomain)
	b.WriteByte('\n')
	b.WriteString(strconv.Itoa(env.Version))
	b.WriteByte('\n')
	b.WriteString(env.ID)
	b.WriteByte('\n')
	b.WriteString(env.SenderID)
	b.WriteByte('\n')
	b.WriteString(env.RecipientID)
	b.WriteByte('\n')
	b.WriteString(strconv.FormatInt(env.CreatedAtUnix, 10))
	b.WriteByte('\n')
	b.WriteString(strconv.FormatInt(env.ExpiresAtUnix, 10))
	b.WriteByte('\n')
	b.WriteString(hex.EncodeToString(env.EphemeralX25519))
	b.WriteByte('\n')
	b.WriteString(hex.EncodeToString(env.Salt))
	b.WriteByte('\n')
	b.WriteString(hex.EncodeToString(env.Nonce))
	b.WriteByte('\n')
	b.WriteString(hex.EncodeToString(ctDigest[:]))
	return []byte(b.String())
}

// expiringSet is a bounded fail-closed replay cache shared by ReplayGuard and
// RequestNonceCache. Expired entries are pruned before checking capacity; if
// capacity is still full, new entries fail closed instead of evicting live
// unexpired replay markers. Entries are partitioned by partitionKey (e.g.
// sender or actor ID) so no single peer can exhaust another peer's capacity.
type expiringSet struct {
	mu           sync.Mutex
	maxTotal     int
	maxPerPart   int
	entries      map[string]expiringEntry
	perPartition map[string]int
}

type expiringEntry struct {
	partition string
	expiresAt int64
}

func newExpiringSet(maxTotal, maxPerPartition int) *expiringSet {
	if maxTotal <= 0 {
		maxTotal = DefaultMaxReplayEntries
	}
	if maxPerPartition <= 0 || maxPerPartition > maxTotal {
		maxPerPartition = maxTotal
	}
	return &expiringSet{
		maxTotal:     maxTotal,
		maxPerPart:   maxPerPartition,
		entries:      make(map[string]expiringEntry),
		perPartition: make(map[string]int),
	}
}

func (s *expiringSet) checkAndRecord(partition, key string, expiresAtUnix, nowUnix int64, dupErr, capErr error) error {
	composite := partition + "\x00" + key
	s.mu.Lock()
	defer s.mu.Unlock()

	if prev, exists := s.entries[composite]; exists && prev.expiresAt >= nowUnix {
		return dupErr
	}
	// Prune expired entries before enforcing hard capacity bounds.
	if len(s.entries) >= s.maxTotal || s.perPartition[partition] >= s.maxPerPart {
		for k, entry := range s.entries {
			if entry.expiresAt < nowUnix {
				delete(s.entries, k)
				s.perPartition[entry.partition]--
				if s.perPartition[entry.partition] <= 0 {
					delete(s.perPartition, entry.partition)
				}
			}
		}
	}
	if len(s.entries) >= s.maxTotal || s.perPartition[partition] >= s.maxPerPart {
		return capErr
	}
	s.entries[composite] = expiringEntry{partition: partition, expiresAt: expiresAtUnix}
	s.perPartition[partition]++
	return nil
}

// ReplayGuard prevents a compromised relay from replaying previously delivered
// valid envelopes before their TTL expires. Note: ReplayGuard is process-local
// memory; endpoints pair it with short bounded envelope TTLs (default <= 5m).
type ReplayGuard struct {
	set *expiringSet
}

func NewReplayGuard(maxEntries int) *ReplayGuard {
	if maxEntries <= 0 {
		maxEntries = DefaultMaxReplayEntries
	}
	perSender := maxEntries / 4
	if perSender < 1 {
		perSender = maxEntries
	}
	return NewPartitionedReplayGuard(maxEntries, perSender)
}

func NewPartitionedReplayGuard(maxEntries, maxPerSender int) *ReplayGuard {
	return &ReplayGuard{set: newExpiringSet(maxEntries, maxPerSender)}
}

// CheckAndRecord returns ErrEnvelopeReplayed if (senderID, envID) was already
// seen, or ErrReplayCapacity if the guard is at fail-closed capacity.
func (g *ReplayGuard) CheckAndRecord(senderID, envID string, expiresAtUnix int64, now time.Time) error {
	if g == nil || g.set == nil {
		return nil
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	return g.set.checkAndRecord(senderID, envID, expiresAtUnix, now.Unix(), ErrEnvelopeReplayed, ErrReplayCapacity)
}

func zeroBytes(buf []byte) {
	for i := range buf {
		buf[i] = 0
	}
}
