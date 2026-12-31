package blindrelay

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

const (
	DefaultMaxQueueDepthPerRecipient = 64
	DefaultMaxTotalQueuedBytes       = 16 * 1024 * 1024 // 16 MiB
	DefaultMaxPeers                  = 256
	defaultPollLimit                 = 16
	maxPollLimit                     = 64
	// maxPollCiphertextBytes bounds cumulative ciphertext returned by one Poll
	// (~2.7 MiB base64 JSON), staying well below the 4 MiB client response cap
	// even when every queued envelope is at HardMaxPayloadBytes (256 KiB).
	maxPollCiphertextBytes = 2 * 1024 * 1024
)

type PeerStatus string

const (
	PeerStatusActive  PeerStatus = "active"
	PeerStatusRevoked PeerStatus = "revoked"
)

var (
	ErrUnknownActor       = errors.New("unknown blind relay actor")
	ErrActorRevoked       = errors.New("blind relay peer is revoked")
	ErrActorExpired       = errors.New("blind relay peer registration has expired")
	ErrRouteForbidden     = errors.New("blind relay route is not permitted")
	ErrQueueFull          = errors.New("blind relay queue limit reached")
	ErrDuplicateEnvelope  = errors.New("blind relay envelope id already queued")
	ErrTTLOutOfBounds     = errors.New("blind relay envelope TTL exceeds maximum bound")
	ErrPeerAlreadyRevoked = errors.New("blind relay peer id or key was previously revoked")
	ErrPeerLimitReached   = errors.New("blind relay maximum peer count reached")
	ErrEnvelopeNotFound   = errors.New("blind relay envelope not found")
)

type StoreConfig struct {
	HubID                     string
	HubSignPub                ed25519.PublicKey
	MaxQueueDepthPerRecipient int
	// MaxQueueDepthPerSender bounds how many queued envelopes one sender may
	// hold in a single recipient's queue (default: max(1, MaxQueueDepthPerRecipient/2)).
	MaxQueueDepthPerSender int
	MaxPayloadBytes        int
	MaxTotalQueuedBytes    int
	MaxEnvelopeTTL         time.Duration
	MaxPeers               int
	// RevocationStatePath optionally persists revoked peer IDs and Ed25519
	// public key digests atomically across restarts (0600 JSON file).
	RevocationStatePath string
	Now                 func() time.Time
}

type persistedRevocationState struct {
	Version        int      `json:"version"`
	RevokedPeerIDs []string `json:"revoked_peer_ids"`
	RevokedKeyHex  []string `json:"revoked_key_hex"`
}

type PeerRecord struct {
	PeerID         string     `json:"peer_id"`
	KeyFingerprint string     `json:"key_fingerprint"`
	Status         PeerStatus `json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
	RevokedAt      *time.Time `json:"revoked_at,omitempty"`

	signPub ed25519.PublicKey
}

// StoreStatus is a metadata-only operational snapshot of the relay. It never
// contains message content, ciphertexts, or credentials.
type StoreStatus struct {
	HubID                     string `json:"hub_id"`
	ActivePeers               int    `json:"active_peers"`
	RevokedPeers              int    `json:"revoked_peers"`
	TotalQueuedEnvelopes      int    `json:"total_queued_envelopes"`
	TotalQueuedBytes          int    `json:"total_queued_bytes"`
	MaxQueueDepthPerRecipient int    `json:"max_queue_depth_per_recipient"`
	MaxPayloadBytes           int    `json:"max_payload_bytes"`
	MaxTotalQueuedBytes       int    `json:"max_total_queued_bytes"`
	MaxEnvelopeTTLSeconds     int64  `json:"max_envelope_ttl_seconds"`
	TotalExpiredPurged        uint64 `json:"total_expired_purged"`
	TotalRevokedPurged        uint64 `json:"total_revoked_purged"`
	TotalExplicitlyDeleted    uint64 `json:"total_explicitly_deleted"`
}

// Store is the bounded in-memory opaque-envelope store. It validates routing
// authorization, peer lifecycle, bounds, expiry, and Ed25519 sender
// authenticity without ever holding decryption keys.
type Store struct {
	mu                        sync.Mutex
	hubID                     string
	hubSignPub                ed25519.PublicKey
	hubKeyHex                 string
	maxQueueDepthPerRecipient int
	maxQueueDepthPerSender    int
	maxPayloadBytes           int
	maxTotalQueuedBytes       int
	maxEnvelopeTTL            time.Duration
	maxPeers                  int
	revocationStatePath       string
	now                       func() time.Time

	peers          map[string]*PeerRecord
	peerKeyOwner   map[string]string // keyHex -> peerID
	revokedPeerIDs map[string]struct{}
	revokedKeyHex  map[string]struct{}
	queues         map[string][]Envelope // recipientID -> FIFO envelopes
	byID           map[string]string     // envelopeID -> recipientID
	totalBytes     int

	expiredPurged     uint64
	revokedPurged     uint64
	explicitlyDeleted uint64
}

func NewStore(cfg StoreConfig) (*Store, error) {
	if err := validateActorID(cfg.HubID); err != nil {
		return nil, fmt.Errorf("invalid hub_id: %w", err)
	}
	if len(cfg.HubSignPub) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("%w: hub Ed25519 public key must be 32 bytes", ErrInvalidIdentity)
	}
	maxDepth := cfg.MaxQueueDepthPerRecipient
	if maxDepth <= 0 {
		maxDepth = DefaultMaxQueueDepthPerRecipient
	}
	maxPerSender := cfg.MaxQueueDepthPerSender
	if maxPerSender <= 0 {
		if maxDepth > 1 {
			maxPerSender = maxDepth / 2
		} else {
			maxPerSender = 1
		}
	}
	if maxPerSender > maxDepth {
		maxPerSender = maxDepth
	}
	maxPayload := cfg.MaxPayloadBytes
	if maxPayload <= 0 {
		maxPayload = DefaultMaxPayloadBytes
	}
	if maxPayload > HardMaxPayloadBytes {
		maxPayload = HardMaxPayloadBytes
	}
	maxTotal := cfg.MaxTotalQueuedBytes
	if maxTotal <= 0 {
		maxTotal = DefaultMaxTotalQueuedBytes
	}
	maxTTL := cfg.MaxEnvelopeTTL
	if maxTTL <= 0 {
		maxTTL = DefaultMaxEnvelopeTTL
	}
	maxPeers := cfg.MaxPeers
	if maxPeers <= 0 {
		maxPeers = DefaultMaxPeers
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	s := &Store{
		hubID:                     cfg.HubID,
		hubSignPub:                append(ed25519.PublicKey(nil), cfg.HubSignPub...),
		hubKeyHex:                 hex.EncodeToString(cfg.HubSignPub),
		maxQueueDepthPerRecipient: maxDepth,
		maxQueueDepthPerSender:    maxPerSender,
		maxPayloadBytes:           maxPayload,
		maxTotalQueuedBytes:       maxTotal,
		maxEnvelopeTTL:            maxTTL,
		maxPeers:                  maxPeers,
		revocationStatePath:       cfg.RevocationStatePath,
		now:                       nowFn,
		peers:                     make(map[string]*PeerRecord),
		peerKeyOwner:              make(map[string]string),
		revokedPeerIDs:            make(map[string]struct{}),
		revokedKeyHex:             make(map[string]struct{}),
		queues:                    make(map[string][]Envelope),
		byID:                      make(map[string]string),
	}
	if s.revocationStatePath != "" {
		if err := s.loadRevocationStateLocked(); err != nil {
			return nil, fmt.Errorf("load revocation state %s: %w", s.revocationStatePath, err)
		}
	}
	return s, nil
}

func (s *Store) loadRevocationStateLocked() error {
	raw, err := os.ReadFile(s.revocationStatePath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var state persistedRevocationState
	if err := json.Unmarshal(raw, &state); err != nil {
		return fmt.Errorf("decode revocation state: %w", err)
	}
	if state.Version != 1 {
		return fmt.Errorf("unsupported revocation state version %d", state.Version)
	}
	for _, id := range state.RevokedPeerIDs {
		if err := validateActorID(id); err != nil {
			return fmt.Errorf("invalid revoked peer id %q: %w", id, err)
		}
		s.revokedPeerIDs[id] = struct{}{}
	}
	for _, k := range state.RevokedKeyHex {
		decoded, err := hex.DecodeString(k)
		if err != nil || len(decoded) != ed25519.PublicKeySize {
			return fmt.Errorf("invalid revoked key hex")
		}
		s.revokedKeyHex[hex.EncodeToString(decoded)] = struct{}{}
	}
	return nil
}

func (s *Store) saveRevocationStateLocked() error {
	if s.revocationStatePath == "" {
		return nil
	}
	peerIDs := make([]string, 0, len(s.revokedPeerIDs))
	for id := range s.revokedPeerIDs {
		peerIDs = append(peerIDs, id)
	}
	sort.Strings(peerIDs)
	keys := make([]string, 0, len(s.revokedKeyHex))
	for k := range s.revokedKeyHex {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	encoded, err := json.MarshalIndent(persistedRevocationState{
		Version:        1,
		RevokedPeerIDs: peerIDs,
		RevokedKeyHex:  keys,
	}, "", "  ")
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')

	dir := filepath.Dir(s.revocationStatePath)
	tmp, err := os.CreateTemp(dir, ".turing-relay-revocations-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(encoded); err != nil {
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
	if err := os.Rename(tmpPath, s.revocationStatePath); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// MaxPayloadBytes returns the active per-envelope ciphertext ceiling.
func (s *Store) MaxPayloadBytes() int {
	return s.maxPayloadBytes
}

// RegisterPeer registers an out-of-band paired peer's Ed25519 public key.
// Revoked peer IDs and revoked public keys can NEVER be re-registered, and
// each Ed25519 public key may belong to at most one actor (never aliased across
// multiple peer IDs or shared with the hub). An expired non-revoked peer may
// be renewed with its exact same public key and a new future expiry.
func (s *Store) RegisterPeer(peerID string, signPub ed25519.PublicKey, expiresAt *time.Time) (PeerRecord, error) {
	if err := validateActorID(peerID); err != nil {
		return PeerRecord{}, err
	}
	if peerID == s.hubID {
		return PeerRecord{}, fmt.Errorf("%w: peer_id cannot equal hub_id", ErrInvalidIdentity)
	}
	if len(signPub) != ed25519.PublicKeySize {
		return PeerRecord{}, fmt.Errorf("%w: peer Ed25519 public key must be 32 bytes", ErrInvalidIdentity)
	}
	keyHex := hex.EncodeToString(signPub)
	if keyHex == s.hubKeyHex {
		return PeerRecord{}, fmt.Errorf("%w: peer key cannot match hub key", ErrInvalidIdentity)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, revokedID := s.revokedPeerIDs[peerID]; revokedID {
		return PeerRecord{}, ErrPeerAlreadyRevoked
	}
	if _, revokedKey := s.revokedKeyHex[keyHex]; revokedKey {
		return PeerRecord{}, ErrPeerAlreadyRevoked
	}
	if ownerID, used := s.peerKeyOwner[keyHex]; used && ownerID != peerID {
		return PeerRecord{}, fmt.Errorf("%w: Ed25519 public key is already registered to another peer", ErrInvalidIdentity)
	}

	nowTime := s.now().UTC()
	var expCopy *time.Time
	if expiresAt != nil && !expiresAt.IsZero() {
		utc := expiresAt.UTC()
		if !utc.After(nowTime) {
			return PeerRecord{}, ErrActorExpired
		}
		expCopy = &utc
	}

	if existing, ok := s.peers[peerID]; ok {
		if existing.Status == PeerStatusRevoked {
			return PeerRecord{}, ErrPeerAlreadyRevoked
		}
		isExpired := existing.ExpiresAt != nil && !nowTime.Before(*existing.ExpiresAt)
		if !isExpired {
			return PeerRecord{}, fmt.Errorf("%w: peer %q is already registered", ErrInvalidIdentity, peerID)
		}
		if hex.EncodeToString(existing.signPub) != keyHex {
			return PeerRecord{}, fmt.Errorf("%w: cannot change key when renewing expired peer %q", ErrInvalidIdentity, peerID)
		}
		if s.countActivePeersLocked(nowTime) >= s.maxPeers {
			return PeerRecord{}, ErrPeerLimitReached
		}
		existing.ExpiresAt = expCopy
		return clonePeerRecord(existing), nil
	}

	if s.countActivePeersLocked(nowTime) >= s.maxPeers {
		return PeerRecord{}, ErrPeerLimitReached
	}

	rec := &PeerRecord{
		PeerID:         peerID,
		KeyFingerprint: PublicKeyFingerprint(signPub),
		Status:         PeerStatusActive,
		CreatedAt:      nowTime,
		ExpiresAt:      expCopy,
		signPub:        append(ed25519.PublicKey(nil), signPub...),
	}
	s.peers[peerID] = rec
	s.peerKeyOwner[keyHex] = peerID
	return clonePeerRecord(rec), nil
}

func (s *Store) countActivePeersLocked(nowTime time.Time) int {
	n := 0
	for _, rec := range s.peers {
		if rec.Status == PeerStatusRevoked {
			continue
		}
		if rec.ExpiresAt != nil && !nowTime.Before(*rec.ExpiresAt) {
			continue
		}
		n++
	}
	return n
}

// RevokePeer permanently revokes peerID, persists the revocation state when
// configured, and immediately wipes and purges every queued envelope sent to
// or from that peer.
func (s *Store) RevokePeer(peerID string) (int, error) {
	if err := validateActorID(peerID); err != nil {
		return 0, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	rec, ok := s.peers[peerID]
	if !ok {
		return 0, ErrUnknownActor
	}
	nowTime := s.now().UTC()
	if rec.Status != PeerStatusRevoked {
		keyHex := hex.EncodeToString(rec.signPub)
		s.revokedPeerIDs[peerID] = struct{}{}
		s.revokedKeyHex[keyHex] = struct{}{}
		if err := s.saveRevocationStateLocked(); err != nil {
			delete(s.revokedPeerIDs, peerID)
			delete(s.revokedKeyHex, keyHex)
			return 0, fmt.Errorf("persist revocation state: %w", err)
		}
		rec.Status = PeerStatusRevoked
		rec.RevokedAt = &nowTime
	}
	purged := s.purgePeerLocked(peerID)
	s.revokedPurged += uint64(purged)
	return purged, nil
}

// LookupActorForAuth returns the actor's Ed25519 public key even when revoked
// or expired so HTTP auth always verifies the caller's Ed25519 signature BEFORE
// disclosing revoked or expired state.
func (s *Store) LookupActorForAuth(actorID string) (ed25519.PublicKey, bool, error, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	nowTime := s.now().UTC()
	if actorID == s.hubID {
		return append(ed25519.PublicKey(nil), s.hubSignPub...), true, nil, true
	}
	rec, ok := s.peers[actorID]
	if !ok {
		return nil, false, nil, false
	}
	pub := append(ed25519.PublicKey(nil), rec.signPub...)
	if rec.Status == PeerStatusRevoked {
		return pub, false, ErrActorRevoked, true
	}
	if _, revokedKey := s.revokedKeyHex[hex.EncodeToString(rec.signPub)]; revokedKey {
		return pub, false, ErrActorRevoked, true
	}
	if rec.ExpiresAt != nil && !nowTime.Before(*rec.ExpiresAt) {
		return pub, false, ErrActorExpired, true
	}
	return pub, false, nil, true
}

// AuthorizeActor returns the actor's pinned Ed25519 public key and whether it
// is the home hub. Revoked or expired peers fail closed immediately.
func (s *Store) AuthorizeActor(actorID string) (ed25519.PublicKey, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.authorizeActorLocked(actorID, s.now().UTC())
}

func (s *Store) authorizeActorLocked(actorID string, nowTime time.Time) (ed25519.PublicKey, bool, error) {
	if actorID == s.hubID {
		return append(ed25519.PublicKey(nil), s.hubSignPub...), true, nil
	}
	rec, ok := s.peers[actorID]
	if !ok {
		return nil, false, ErrUnknownActor
	}
	if rec.Status == PeerStatusRevoked {
		return nil, false, ErrActorRevoked
	}
	if _, revokedKey := s.revokedKeyHex[hex.EncodeToString(rec.signPub)]; revokedKey {
		return nil, false, ErrActorRevoked
	}
	if rec.ExpiresAt != nil && !nowTime.Before(*rec.ExpiresAt) {
		return nil, false, ErrActorExpired
	}
	return append(ed25519.PublicKey(nil), rec.signPub...), false, nil
}

// Enqueue validates routing, bounds, TTL, and Ed25519 sender signature, then
// stores the opaque ciphertext envelope in recipient's bounded FIFO queue.
func (s *Store) Enqueue(actorID string, env Envelope) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	nowTime := s.now().UTC()
	s.purgeExpiredLocked(nowTime)

	senderPub, isHub, err := s.authorizeActorLocked(actorID, nowTime)
	if err != nil {
		return err
	}
	if env.SenderID != actorID {
		return ErrEnvelopeSenderMatch
	}
	if err := validateEnvelopeStructure(env); err != nil {
		return err
	}
	if len(env.Ciphertext) > s.maxPayloadBytes {
		return ErrPayloadTooLarge
	}

	// Enforce hub-and-spoke topology: peers talk only to the home hub; the
	// home hub talks only to active, unexpired peers.
	if isHub {
		if _, recipientIsHub, err := s.authorizeActorLocked(env.RecipientID, nowTime); err != nil {
			return err
		} else if recipientIsHub {
			return ErrRouteForbidden
		}
	} else {
		if env.RecipientID != s.hubID {
			return ErrRouteForbidden
		}
	}

	nowUnix := nowTime.Unix()
	if nowUnix > env.ExpiresAtUnix {
		return ErrEnvelopeExpired
	}
	maxExpUnix := nowTime.Add(s.maxEnvelopeTTL).Unix()
	if env.ExpiresAtUnix > maxExpUnix {
		return ErrTTLOutOfBounds
	}

	if err := VerifyEnvelopeSignature(env, senderPub); err != nil {
		return err
	}
	if _, exists := s.byID[env.ID]; exists {
		return ErrDuplicateEnvelope
	}

	q := s.queues[env.RecipientID]
	if len(q) >= s.maxQueueDepthPerRecipient {
		return ErrQueueFull
	}
	// Enforce a per-sender quota on the hub's shared inbox so one paired peer
	// cannot fill all hub slots and starve other peers.
	if !isHub {
		senderCount := 0
		for i := range q {
			if q[i].SenderID == actorID {
				senderCount++
			}
		}
		if senderCount >= s.maxQueueDepthPerSender {
			return ErrQueueFull
		}
	}
	if s.totalBytes+len(env.Ciphertext) > s.maxTotalQueuedBytes {
		return ErrQueueFull
	}

	stored := env.Clone()
	s.queues[env.RecipientID] = append(q, stored)
	s.byID[stored.ID] = stored.RecipientID
	s.totalBytes += len(stored.Ciphertext)
	return nil
}

// Poll returns up to limit unexpired opaque envelopes addressed to actorID,
// additionally bounded by maxPollCiphertextBytes (always returning at least
// one envelope) so responses always fit comfortably inside the client cap.
// Envelopes remain queued until explicitly deleted or expired.
func (s *Store) Poll(actorID string, limit int) ([]Envelope, error) {
	if limit <= 0 {
		limit = defaultPollLimit
	}
	if limit > maxPollLimit {
		limit = maxPollLimit
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	nowTime := s.now().UTC()
	s.purgeExpiredLocked(nowTime)

	if _, _, err := s.authorizeActorLocked(actorID, nowTime); err != nil {
		return nil, err
	}
	q := s.queues[actorID]
	if len(q) == 0 {
		return []Envelope{}, nil
	}
	n := len(q)
	if n > limit {
		n = limit
	}
	out := make([]Envelope, 0, n)
	cumBytes := 0
	for i := range n {
		sz := len(q[i].Ciphertext)
		if i > 0 && cumBytes+sz > maxPollCiphertextBytes {
			break
		}
		out = append(out, q[i].Clone())
		cumBytes += sz
	}
	return out, nil
}

// Delete explicitly wipes and deletes one queued envelope. Allowed for the
// envelope's recipient or the home hub.
func (s *Store) Delete(actorID, envelopeID string) error {
	if err := validateEnvelopeID(envelopeID); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	nowTime := s.now().UTC()
	s.purgeExpiredLocked(nowTime)

	_, isHub, err := s.authorizeActorLocked(actorID, nowTime)
	if err != nil {
		return err
	}
	recipientID, exists := s.byID[envelopeID]
	if !exists {
		return ErrEnvelopeNotFound
	}
	if !isHub && recipientID != actorID {
		return ErrRouteForbidden
	}

	q := s.queues[recipientID]
	for i := range q {
		if q[i].ID == envelopeID {
			s.totalBytes -= len(q[i].Ciphertext)
			q[i].Wipe()
			q = append(q[:i], q[i+1:]...)
			if len(q) == 0 {
				delete(s.queues, recipientID)
			} else {
				s.queues[recipientID] = q
			}
			delete(s.byID, envelopeID)
			s.explicitlyDeleted++
			return nil
		}
	}
	delete(s.byID, envelopeID)
	return ErrEnvelopeNotFound
}

// PurgeExpired wipes and deletes all envelopes whose TTL has elapsed.
func (s *Store) PurgeExpired() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.purgeExpiredLocked(s.now().UTC())
}

func (s *Store) purgeExpiredLocked(nowTime time.Time) int {
	nowUnix := nowTime.Unix()
	purged := 0
	for recipientID, q := range s.queues {
		kept := q[:0]
		for i := range q {
			if nowUnix > q[i].ExpiresAtUnix {
				s.totalBytes -= len(q[i].Ciphertext)
				delete(s.byID, q[i].ID)
				q[i].Wipe()
				purged++
				continue
			}
			kept = append(kept, q[i])
		}
		if len(kept) == 0 {
			delete(s.queues, recipientID)
		} else {
			s.queues[recipientID] = kept
		}
	}
	if s.totalBytes < 0 {
		s.totalBytes = 0
	}
	s.expiredPurged += uint64(purged)
	return purged
}

func (s *Store) purgePeerLocked(peerID string) int {
	purged := 0
	for recipientID, q := range s.queues {
		kept := q[:0]
		for i := range q {
			if recipientID == peerID || q[i].SenderID == peerID {
				s.totalBytes -= len(q[i].Ciphertext)
				delete(s.byID, q[i].ID)
				q[i].Wipe()
				purged++
				continue
			}
			kept = append(kept, q[i])
		}
		if len(kept) == 0 {
			delete(s.queues, recipientID)
		} else {
			s.queues[recipientID] = kept
		}
	}
	if s.totalBytes < 0 {
		s.totalBytes = 0
	}
	return purged
}

// Status returns an opaque metadata-only snapshot after purging expired entries.
func (s *Store) Status() StoreStatus {
	s.mu.Lock()
	defer s.mu.Unlock()

	nowTime := s.now().UTC()
	s.purgeExpiredLocked(nowTime)

	activePeers := 0
	revokedPeers := 0
	for _, rec := range s.peers {
		switch {
		case rec.Status == PeerStatusRevoked:
			revokedPeers++
		case rec.ExpiresAt != nil && !nowTime.Before(*rec.ExpiresAt):
			// Expired peer is neither active nor revoked.
		default:
			activePeers++
		}
	}
	totalEnvelopes := 0
	for _, q := range s.queues {
		totalEnvelopes += len(q)
	}
	return StoreStatus{
		HubID:                     s.hubID,
		ActivePeers:               activePeers,
		RevokedPeers:              revokedPeers,
		TotalQueuedEnvelopes:      totalEnvelopes,
		TotalQueuedBytes:          s.totalBytes,
		MaxQueueDepthPerRecipient: s.maxQueueDepthPerRecipient,
		MaxPayloadBytes:           s.maxPayloadBytes,
		MaxTotalQueuedBytes:       s.maxTotalQueuedBytes,
		MaxEnvelopeTTLSeconds:     int64(s.maxEnvelopeTTL.Seconds()),
		TotalExpiredPurged:        s.expiredPurged,
		TotalRevokedPurged:        s.revokedPurged,
		TotalExplicitlyDeleted:    s.explicitlyDeleted,
	}
}

func clonePeerRecord(rec *PeerRecord) PeerRecord {
	out := *rec
	out.signPub = nil
	if rec.ExpiresAt != nil {
		t := *rec.ExpiresAt
		out.ExpiresAt = &t
	}
	if rec.RevokedAt != nil {
		t := *rec.RevokedAt
		out.RevokedAt = &t
	}
	return out
}
