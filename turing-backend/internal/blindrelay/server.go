package blindrelay

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// envelopeJSONFixedOverheadBytes covers JSON keys and fixed metadata fields
	// on top of base64-expanded MaxPayloadBytes.
	envelopeJSONFixedOverheadBytes = 2048
	maxControlBodyBytes            = 4096
	defaultSweepInterval           = 15 * time.Second
)

type ServerOptions struct {
	MaxClockSkew time.Duration
	Now          func() time.Time
}

// Server exposes the opaque-envelope blind relay over HTTP/HTTPS. It has zero
// key-minting endpoints and never holds decryption keys.
type Server struct {
	store  *Store
	nonces *RequestNonceCache
	now    func() time.Time

	sweepMu      sync.Mutex
	sweepRunning bool
	sweepCancel  context.CancelFunc
	sweepDone    chan struct{}
}

func NewServer(store *Store, opts ServerOptions) *Server {
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	return &Server{
		store:  store,
		nonces: NewRequestNonceCache(opts.MaxClockSkew, defaultMaxAuthNonces),
		now:    nowFn,
	}
}

// StartSweeper runs periodic expired-envelope cleanup until ctx or StopSweeper.
func (s *Server) StartSweeper(parent context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = defaultSweepInterval
	}
	s.sweepMu.Lock()
	if s.sweepRunning {
		s.sweepMu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	s.sweepCancel = cancel
	s.sweepDone = done
	s.sweepRunning = true
	s.sweepMu.Unlock()

	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.store.PurgeExpired()
			}
		}
	}()
}

// StopSweeper cleanly halts the periodic expiry sweeper.
func (s *Server) StopSweeper() {
	s.sweepMu.Lock()
	if !s.sweepRunning {
		s.sweepMu.Unlock()
		return
	}
	cancel := s.sweepCancel
	done := s.sweepDone
	s.sweepRunning = false
	s.sweepCancel = nil
	s.sweepDone = nil
	s.sweepMu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
}

// Handler returns the HTTP handler for the blind relay.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealthz)
	mux.HandleFunc("/v1/status", s.handleStatus)
	mux.HandleFunc("/v1/envelopes", s.handleEnqueue)
	mux.HandleFunc("/v1/envelopes/poll", s.handlePoll)
	mux.HandleFunc("/v1/envelopes/", s.handleEnvelopeByID)
	mux.HandleFunc("/v1/peers", s.handleRegisterPeer)
	mux.HandleFunc("/v1/peers/", s.handlePeerAction)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// Refuse cross-origin browser requests by default.
		if len(r.Header.Values("Origin")) > 0 {
			writeRelayError(w, http.StatusForbidden, "origin_not_allowed", "cross-origin browser access is not permitted")
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func (s *Server) maxEnvelopeRequestBodyBytes() int64 {
	payloadCap := int64(s.store.MaxPayloadBytes())
	// Base64 expands 3 bytes to 4 bytes.
	return ((payloadCap+2)/3)*4 + envelopeJSONFixedOverheadBytes
}

func (s *Server) authenticate(w http.ResponseWriter, r *http.Request, maxBody int64) (string, bool, []byte, bool) {
	var body []byte
	if maxBody > 0 {
		if r.ContentLength > maxBody {
			writeRelayError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "request body exceeds maximum envelope limit")
			return "", false, nil, false
		}
		limited := io.LimitReader(r.Body, maxBody+1)
		var err error
		body, err = io.ReadAll(limited)
		if err != nil {
			writeRelayError(w, http.StatusBadRequest, "read_failed", "could not read request body")
			return "", false, nil, false
		}
		if int64(len(body)) > maxBody {
			writeRelayError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "request body exceeds maximum envelope limit")
			return "", false, nil, false
		}
	}

	actor, isHub, err := s.nonces.verifyAndConsume(r, body, s.now().UTC(), s.store.LookupActorForAuth)
	if err != nil {
		writeMappedError(w, err)
		return "", false, nil, false
	}
	return actor, isHub, body, true
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeRelayError(w, http.StatusMethodNotAllowed, "method_not_allowed", "use GET")
		return
	}
	writeRelayJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeRelayError(w, http.StatusMethodNotAllowed, "method_not_allowed", "use GET")
		return
	}
	_, isHub, _, ok := s.authenticate(w, r, 0)
	if !ok {
		return
	}
	if !isHub {
		writeRelayError(w, http.StatusForbidden, "hub_only", "only the home hub may inspect relay status")
		return
	}
	writeRelayJSON(w, http.StatusOK, s.store.Status())
}

func (s *Server) handleEnqueue(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeRelayError(w, http.StatusMethodNotAllowed, "method_not_allowed", "use POST")
		return
	}
	if !isJSONContentType(r.Header.Get("Content-Type")) {
		writeRelayError(w, http.StatusUnsupportedMediaType, "invalid_content_type", "Content-Type must be application/json")
		return
	}
	actor, _, body, ok := s.authenticate(w, r, s.maxEnvelopeRequestBodyBytes())
	if !ok {
		return
	}
	var env Envelope
	if err := decodeStrictJSON(body, &env); err != nil {
		writeRelayError(w, http.StatusBadRequest, "invalid_json", "malformed envelope JSON")
		return
	}
	if err := s.store.Enqueue(actor, env); err != nil {
		writeMappedError(w, err)
		return
	}
	writeRelayJSON(w, http.StatusAccepted, map[string]any{
		"envelope_id":     env.ID,
		"expires_at_unix": env.ExpiresAtUnix,
		"queued":          true,
	})
}

func (s *Server) handlePoll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeRelayError(w, http.StatusMethodNotAllowed, "method_not_allowed", "use GET")
		return
	}
	actor, _, _, ok := s.authenticate(w, r, 0)
	if !ok {
		return
	}
	limit := defaultPollLimit
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			writeRelayError(w, http.StatusBadRequest, "invalid_limit", "limit must be a positive integer")
			return
		}
		limit = parsed
	}
	envelopes, err := s.store.Poll(actor, limit)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	writeRelayJSON(w, http.StatusOK, map[string]any{
		"envelopes": envelopes,
	})
}

func (s *Server) handleEnvelopeByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		w.Header().Set("Allow", http.MethodDelete)
		writeRelayError(w, http.StatusMethodNotAllowed, "method_not_allowed", "use DELETE")
		return
	}
	envID := strings.TrimPrefix(r.URL.Path, "/v1/envelopes/")
	if envID == "" || strings.Contains(envID, "/") {
		writeRelayError(w, http.StatusBadRequest, "invalid_envelope_id", "invalid envelope id path")
		return
	}
	actor, _, _, ok := s.authenticate(w, r, 0)
	if !ok {
		return
	}
	if err := s.store.Delete(actor, envID); err != nil {
		writeMappedError(w, err)
		return
	}
	writeRelayJSON(w, http.StatusOK, map[string]any{
		"envelope_id": envID,
		"deleted":     true,
	})
}

type registerPeerRequest struct {
	PeerID        string `json:"peer_id"`
	Ed25519Public string `json:"ed25519_public"`
	ExpiresAtUnix int64  `json:"expires_at_unix,omitempty"`
}

func (s *Server) handleRegisterPeer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeRelayError(w, http.StatusMethodNotAllowed, "method_not_allowed", "use POST")
		return
	}
	if !isJSONContentType(r.Header.Get("Content-Type")) {
		writeRelayError(w, http.StatusUnsupportedMediaType, "invalid_content_type", "Content-Type must be application/json")
		return
	}
	_, isHub, body, ok := s.authenticate(w, r, maxControlBodyBytes)
	if !ok {
		return
	}
	if !isHub {
		writeRelayError(w, http.StatusForbidden, "hub_only", "only the home hub may register paired peers")
		return
	}
	var req registerPeerRequest
	if err := decodeStrictJSON(body, &req); err != nil {
		writeRelayError(w, http.StatusBadRequest, "invalid_json", "malformed peer registration JSON")
		return
	}
	pub, err := ParseEd25519PublicKey(req.Ed25519Public)
	if err != nil {
		writeRelayError(w, http.StatusBadRequest, "invalid_public_key", err.Error())
		return
	}
	var exp *time.Time
	if req.ExpiresAtUnix > 0 {
		t := time.Unix(req.ExpiresAtUnix, 0).UTC()
		exp = &t
	}
	rec, err := s.store.RegisterPeer(req.PeerID, pub, exp)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	writeRelayJSON(w, http.StatusCreated, rec)
}

func (s *Server) handlePeerAction(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/v1/peers/")
	peerID, okSuffix := strings.CutSuffix(rest, "/revoke")
	if !okSuffix || peerID == "" || strings.Contains(peerID, "/") {
		writeRelayError(w, http.StatusNotFound, "not_found", "unknown peer endpoint")
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeRelayError(w, http.StatusMethodNotAllowed, "method_not_allowed", "use POST")
		return
	}
	_, isHub, _, ok := s.authenticate(w, r, maxControlBodyBytes)
	if !ok {
		return
	}
	if !isHub {
		writeRelayError(w, http.StatusForbidden, "hub_only", "only the home hub may revoke peers")
		return
	}
	purged, err := s.store.RevokePeer(peerID)
	if err != nil {
		writeMappedError(w, err)
		return
	}
	writeRelayJSON(w, http.StatusOK, map[string]any{
		"peer_id":          peerID,
		"status":           PeerStatusRevoked,
		"purged_envelopes": purged,
	})
}

func isJSONContentType(ct string) bool {
	if ct == "" {
		return false
	}
	mediaType, _, err := mime.ParseMediaType(ct)
	return err == nil && strings.EqualFold(mediaType, "application/json")
}

func decodeStrictJSON(raw []byte, dst any) error {
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return errors.New("trailing JSON tokens")
	}
	return nil
}

func writeMappedError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrAuthUnauthorized),
		errors.Is(err, ErrUnknownActor):
		writeRelayError(w, http.StatusUnauthorized, "unauthorized", ErrAuthUnauthorized.Error())
	case errors.Is(err, ErrAuthMissing),
		errors.Is(err, ErrAuthMalformed),
		errors.Is(err, ErrAuthExpired),
		errors.Is(err, ErrAuthReplay):
		writeRelayError(w, http.StatusUnauthorized, "unauthorized", err.Error())
	case errors.Is(err, ErrAuthReplayCapacity):
		writeRelayError(w, http.StatusServiceUnavailable, "replay_capacity", err.Error())
	case errors.Is(err, ErrActorRevoked):
		writeRelayError(w, http.StatusForbidden, "actor_revoked", err.Error())
	case errors.Is(err, ErrActorExpired):
		writeRelayError(w, http.StatusForbidden, "actor_expired", err.Error())
	case errors.Is(err, ErrRouteForbidden),
		errors.Is(err, ErrEnvelopeSenderMatch):
		writeRelayError(w, http.StatusForbidden, "route_forbidden", err.Error())
	case errors.Is(err, ErrPayloadTooLarge):
		writeRelayError(w, http.StatusRequestEntityTooLarge, "payload_too_large", err.Error())
	case errors.Is(err, ErrQueueFull):
		writeRelayError(w, http.StatusTooManyRequests, "queue_full", err.Error())
	case errors.Is(err, ErrDuplicateEnvelope),
		errors.Is(err, ErrPeerAlreadyRevoked),
		errors.Is(err, ErrPeerLimitReached):
		writeRelayError(w, http.StatusConflict, "conflict", err.Error())
	case errors.Is(err, ErrEnvelopeNotFound):
		writeRelayError(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, ErrEnvelopeExpired),
		errors.Is(err, ErrTTLOutOfBounds),
		errors.Is(err, ErrInvalidEnvelope),
		errors.Is(err, ErrEnvelopeSignature),
		errors.Is(err, ErrInvalidIdentity):
		writeRelayError(w, http.StatusBadRequest, "invalid_request", err.Error())
	default:
		writeRelayError(w, http.StatusInternalServerError, "internal_error", "relay request failed")
	}
}

func writeRelayError(w http.ResponseWriter, statusCode int, code, message string) {
	writeRelayJSON(w, statusCode, map[string]string{
		"error":   code,
		"message": message,
	})
}

func writeRelayJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}
