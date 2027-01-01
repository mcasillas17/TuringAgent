package blindrelay

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	defaultWebhookEnvelopeTTL     = 5 * time.Minute
	defaultWebhookSendTimeout     = 10 * time.Second
	defaultWebhookMaxInflight     = 32
	defaultWebhookReplayWindow    = 10 * time.Minute
	defaultWebhookMaxReplayKeys   = 4096
	maxWebhookIngressInflight     = 256
	maxWebhookReplayDigestStrings = 16384
)

// WebhookIngressConfig configures Turing's blind webhook ingress edge node
// (CHN-RELAY-001).
//
// Security boundaries:
//   - Terminates vendor webhook signatures at the edge (WhatsApp Cloud
//     X-Hub-Signature-256 + Meta hub.verify_token challenge; Microsoft Teams
//     Bot Framework RS256 Bearer JWT).
//   - Holds ONLY the home hub's PublicIdentity (never X25519 private keys):
//     once sealed, the ingress node itself cannot decrypt queued envelopes.
//   - Never calls Turing directly; pushes bounded, TTL-expiring AEAD envelopes
//     strictly to the blind relay via Client.Send.
//   - Enforces bounded payload size, edge replay deduplication, and zero
//     plaintext retention (raw webhook bodies are zeroed after sealing).
type WebhookIngressConfig struct {
	Client *Client
	HubPub PublicIdentity

	WhatsAppEnabled     bool
	WhatsAppAppSecret   string
	WhatsAppVerifyToken string

	TeamsEnabled     bool
	TeamsAppID       string
	TeamsJWTVerifier TeamsJWTVerifier

	MaxPayloadBytes  int
	EnvelopeTTL      time.Duration
	SendTimeout      time.Duration
	MaxInflight      int
	ReplayWindow     time.Duration
	MaxReplayEntries int
	Now              func() time.Time
}

// WebhookIngress terminates vendor-signed webhooks and re-envelopes them as
// opaque AEAD ciphertexts addressed to a paired Turing home hub.
type WebhookIngress struct {
	client              *Client
	hubPub              PublicIdentity
	whatsAppEnabled     bool
	whatsAppAppSecret   string
	whatsAppVerifyToken string
	teamsEnabled        bool
	teamsAppID          string
	teamsVerifier       TeamsJWTVerifier
	maxPayloadBytes     int
	maxBodyBytes        int
	envelopeTTL         time.Duration
	sendTimeout         time.Duration
	inflight            chan struct{}
	replay              *webhookReplayCache
	now                 func() time.Time
}

func NewWebhookIngress(cfg WebhookIngressConfig) (*WebhookIngress, error) {
	if cfg.Client == nil {
		return nil, errors.New("blind relay client is required")
	}
	if err := cfg.HubPub.validate(); err != nil {
		return nil, fmt.Errorf("invalid hub public identity: %w", err)
	}
	if !cfg.WhatsAppEnabled && !cfg.TeamsEnabled {
		return nil, errors.New("at least one webhook vendor (WhatsApp or Teams) must be enabled")
	}
	if cfg.WhatsAppEnabled {
		if strings.TrimSpace(cfg.WhatsAppAppSecret) == "" {
			return nil, errors.New("whatsapp app secret is required when WhatsApp webhook ingress is enabled")
		}
		if strings.TrimSpace(cfg.WhatsAppVerifyToken) == "" {
			return nil, errors.New("whatsapp verify token is required when WhatsApp webhook ingress is enabled")
		}
	}
	if cfg.TeamsEnabled {
		if strings.TrimSpace(cfg.TeamsAppID) == "" {
			return nil, errors.New("teams bot app id is required when Teams webhook ingress is enabled")
		}
		if cfg.TeamsJWTVerifier == nil {
			return nil, errors.New("teams JWT verifier is required when Teams webhook ingress is enabled")
		}
	}

	maxPayload := cfg.MaxPayloadBytes
	if maxPayload <= 0 {
		maxPayload = DefaultMaxPayloadBytes
	}
	if maxPayload < MinTunnelPayloadBytes || maxPayload > HardMaxPayloadBytes {
		return nil, fmt.Errorf("max payload bytes must be between %d and %d", MinTunnelPayloadBytes, HardMaxPayloadBytes)
	}
	ttl := cfg.EnvelopeTTL
	if ttl <= 0 {
		ttl = defaultWebhookEnvelopeTTL
	}
	if ttl > DefaultMaxEnvelopeTTL {
		ttl = DefaultMaxEnvelopeTTL
	}
	sendTimeout := cfg.SendTimeout
	if sendTimeout <= 0 {
		sendTimeout = defaultWebhookSendTimeout
	}
	maxInflight := cfg.MaxInflight
	if maxInflight <= 0 {
		maxInflight = defaultWebhookMaxInflight
	}
	if maxInflight > maxWebhookIngressInflight {
		maxInflight = maxWebhookIngressInflight
	}
	replayWindow := cfg.ReplayWindow
	if replayWindow <= 0 {
		replayWindow = defaultWebhookReplayWindow
	}
	maxReplay := cfg.MaxReplayEntries
	if maxReplay <= 0 {
		maxReplay = defaultWebhookMaxReplayKeys
	}
	if maxReplay > maxWebhookReplayDigestStrings {
		maxReplay = maxWebhookReplayDigestStrings
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}

	return &WebhookIngress{
		client:              cfg.Client,
		hubPub:              cfg.HubPub,
		whatsAppEnabled:     cfg.WhatsAppEnabled,
		whatsAppAppSecret:   cfg.WhatsAppAppSecret,
		whatsAppVerifyToken: cfg.WhatsAppVerifyToken,
		teamsEnabled:        cfg.TeamsEnabled,
		teamsAppID:          strings.TrimSpace(cfg.TeamsAppID),
		teamsVerifier:       cfg.TeamsJWTVerifier,
		maxPayloadBytes:     maxPayload,
		maxBodyBytes:        MaxTunnelBodyBytes(maxPayload),
		envelopeTTL:         ttl,
		sendTimeout:         sendTimeout,
		inflight:            make(chan struct{}, maxInflight),
		replay:              newWebhookReplayCache(replayWindow, maxReplay),
		now:                 nowFn,
	}, nil
}

// Handler returns the hardened HTTP handler for the blind webhook ingress edge.
func (w *WebhookIngress) Handler() http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("X-Content-Type-Options", "nosniff")
		rw.Header().Set("Cache-Control", "no-store")

		switch r.URL.Path {
		case "/healthz":
			w.handleHealthz(rw, r)
		case "/webhooks/whatsapp":
			w.handleWhatsApp(rw, r)
		case "/webhooks/teams":
			w.handleTeams(rw, r)
		default:
			writeIngressJSON(rw, http.StatusNotFound, map[string]string{
				"error": "route_not_allowed",
			})
		}
	})
}

func (w *WebhookIngress) handleHealthz(rw http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		rw.Header().Set("Allow", http.MethodGet)
		writeIngressJSON(rw, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	st := w.client.Status()
	code := http.StatusOK
	statusText := "ok"
	if st.State == StateOutage || st.State == StateRevoked {
		code = http.StatusServiceUnavailable
		statusText = "degraded"
	}
	writeIngressJSON(rw, code, map[string]any{
		"status":      statusText,
		"relay_state": string(st.State),
		"whatsapp":    w.whatsAppEnabled,
		"teams":       w.teamsEnabled,
	})
}

func (w *WebhookIngress) handleWhatsApp(rw http.ResponseWriter, r *http.Request) {
	if !w.whatsAppEnabled {
		writeIngressJSON(rw, http.StatusNotFound, map[string]string{"error": "vendor_disabled"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		q := r.URL.Query()
		challenge, err := VerifyWhatsAppChallenge(
			w.whatsAppVerifyToken,
			q.Get("hub.mode"),
			q.Get("hub.verify_token"),
			q.Get("hub.challenge"),
		)
		if err != nil {
			writeIngressJSON(rw, http.StatusForbidden, map[string]string{"error": "verification_failed"})
			return
		}
		rw.Header().Set("Content-Type", "text/plain; charset=utf-8")
		rw.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(rw, challenge)
		return

	case http.MethodPost:
		if r.URL.RawQuery != "" {
			writeIngressJSON(rw, http.StatusBadRequest, map[string]string{"error": "unexpected_query"})
			return
		}
		release, acquired := w.acquireInflight(rw)
		if !acquired {
			return
		}
		defer release()

		body, ok := w.readBoundedBody(rw, r)
		if !ok {
			return
		}
		defer zeroWebhookBytes(body)

		sigHeader := r.Header.Get("X-Hub-Signature-256")
		if err := VerifyWhatsAppSignature(w.whatsAppAppSecret, sigHeader, body); err != nil {
			writeIngressJSON(rw, http.StatusUnauthorized, map[string]string{"error": "invalid_signature"})
			return
		}

		replayKey := webhookReplayDigest("whatsapp", "", body)
		if !w.replay.checkAndRemember(replayKey, w.now().UTC()) {
			writeIngressJSON(rw, http.StatusOK, map[string]string{"status": "duplicate_ignored"})
			return
		}

		headers := http.Header{}
		if ct := strings.TrimSpace(r.Header.Get("Content-Type")); ct != "" {
			headers.Set("Content-Type", ct)
		} else {
			headers.Set("Content-Type", "application/json")
		}
		headers.Set("X-Hub-Signature-256", sigHeader)
		headers.Set("X-Turing-Webhook-Platform", "whatsapp")
		headers.Set("X-Turing-Webhook-Verified", "edge-hmac-sha256")

		w.enqueueVerifiedWebhook(rw, r, "/webhooks/whatsapp", headers, body, replayKey)

	default:
		rw.Header().Set("Allow", "GET, POST")
		writeIngressJSON(rw, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
	}
}

func (w *WebhookIngress) handleTeams(rw http.ResponseWriter, r *http.Request) {
	if !w.teamsEnabled {
		writeIngressJSON(rw, http.StatusNotFound, map[string]string{"error": "vendor_disabled"})
		return
	}
	if r.Method != http.MethodPost {
		rw.Header().Set("Allow", http.MethodPost)
		writeIngressJSON(rw, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	if r.URL.RawQuery != "" {
		writeIngressJSON(rw, http.StatusBadRequest, map[string]string{"error": "unexpected_query"})
		return
	}
	release, acquired := w.acquireInflight(rw)
	if !acquired {
		return
	}
	defer release()

	body, ok := w.readBoundedBody(rw, r)
	if !ok {
		return
	}
	defer zeroWebhookBytes(body)

	var peek struct {
		ID         string `json:"id"`
		ServiceURL string `json:"serviceUrl"`
	}
	if err := json.Unmarshal(body, &peek); err != nil {
		writeIngressJSON(rw, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}

	authHeader := r.Header.Get("Authorization")
	verifyCtx, cancel := context.WithTimeout(r.Context(), w.sendTimeout)
	_, err := w.teamsVerifier.Verify(verifyCtx, authHeader, w.teamsAppID, peek.ServiceURL)
	cancel()
	if err != nil {
		writeIngressJSON(rw, http.StatusUnauthorized, map[string]string{"error": "invalid_jwt"})
		return
	}

	replayKey := webhookReplayDigest("teams", strings.TrimSpace(peek.ID), body)
	if !w.replay.checkAndRemember(replayKey, w.now().UTC()) {
		writeIngressJSON(rw, http.StatusOK, map[string]string{"status": "duplicate_ignored"})
		return
	}

	headers := http.Header{}
	if ct := strings.TrimSpace(r.Header.Get("Content-Type")); ct != "" {
		headers.Set("Content-Type", ct)
	} else {
		headers.Set("Content-Type", "application/json")
	}
	headers.Set("Authorization", authHeader)
	headers.Set("X-Turing-Webhook-Platform", "teams")
	headers.Set("X-Turing-Webhook-Verified", "edge-botframework-rs256")
	if eventID := strings.TrimSpace(peek.ID); eventID != "" && len(eventID) <= 256 && !hasControlChars(eventID) {
		headers.Set("X-Turing-Webhook-Event-Id", eventID)
	}

	w.enqueueVerifiedWebhook(rw, r, "/webhooks/teams", headers, body, replayKey)
}

func (w *WebhookIngress) acquireInflight(rw http.ResponseWriter) (func(), bool) {
	select {
	case w.inflight <- struct{}{}:
		return func() { <-w.inflight }, true
	default:
		writeIngressJSON(rw, http.StatusServiceUnavailable, map[string]string{"error": "ingress_busy"})
		return nil, false
	}
}

func (w *WebhookIngress) readBoundedBody(rw http.ResponseWriter, r *http.Request) ([]byte, bool) {
	if r.ContentLength > int64(w.maxBodyBytes) {
		writeIngressJSON(rw, http.StatusRequestEntityTooLarge, map[string]string{"error": "payload_too_large"})
		return nil, false
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, int64(w.maxBodyBytes)+1))
	if err != nil {
		writeIngressJSON(rw, http.StatusBadRequest, map[string]string{"error": "read_failed"})
		return nil, false
	}
	if len(body) == 0 {
		writeIngressJSON(rw, http.StatusBadRequest, map[string]string{"error": "empty_body"})
		return nil, false
	}
	if len(body) > w.maxBodyBytes {
		zeroWebhookBytes(body)
		writeIngressJSON(rw, http.StatusRequestEntityTooLarge, map[string]string{"error": "payload_too_large"})
		return nil, false
	}
	return body, true
}

func (w *WebhookIngress) enqueueVerifiedWebhook(
	rw http.ResponseWriter,
	r *http.Request,
	routePath string,
	headers http.Header,
	body []byte,
	replayKey string,
) {
	reqID, err := newWebhookRequestID()
	if err != nil {
		w.replay.forget(replayKey)
		writeIngressJSON(rw, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
		return
	}

	tunnelReq := TunnelRequest{
		RequestID: reqID,
		Target:    TunnelTargetWebhook,
		Method:    http.MethodPost,
		Path:      routePath,
		Headers:   FilterTunnelRequestHeaders(TunnelTargetWebhook, headers),
		Body:      body,
	}
	encoded, err := EncodeTunnelRequest(tunnelReq, w.maxPayloadBytes)
	if err != nil {
		w.replay.forget(replayKey)
		statusCode := http.StatusBadRequest
		code := "invalid_request"
		if errors.Is(err, ErrTunnelPayloadLimit) {
			statusCode = http.StatusRequestEntityTooLarge
			code = "payload_too_large"
		}
		writeIngressJSON(rw, statusCode, map[string]string{"error": code})
		return
	}
	defer zeroWebhookBytes(encoded)

	sendCtx, cancel := context.WithTimeout(r.Context(), w.sendTimeout)
	env, sendErr := w.client.Send(sendCtx, w.hubPub, encoded, w.envelopeTTL)
	cancel()
	if sendErr != nil {
		// Allow vendor retry to re-attempt if the blind relay rejected or was
		// temporarily unreachable.
		w.replay.forget(replayKey)
		var httpErr *RelayHTTPError
		if errors.As(sendErr, &httpErr) {
			switch {
			case httpErr.Code == "actor_revoked" || httpErr.Code == "actor_expired":
				writeIngressJSON(rw, http.StatusServiceUnavailable, map[string]string{"error": "relay_peer_revoked"})
				return
			case httpErr.StatusCode == http.StatusTooManyRequests:
				writeIngressJSON(rw, http.StatusServiceUnavailable, map[string]string{"error": "relay_queue_full"})
				return
			}
		}
		writeIngressJSON(rw, http.StatusServiceUnavailable, map[string]string{"error": "relay_unavailable"})
		return
	}

	writeIngressJSON(rw, http.StatusOK, map[string]string{
		"status":      "accepted",
		"envelope_id": env.ID,
	})
}

func newWebhookRequestID() (string, error) {
	var raw [16]byte
	if _, err := io.ReadFull(rand.Reader, raw[:]); err != nil {
		return "", err
	}
	return "whk_" + hex.EncodeToString(raw[:]), nil
}

func webhookReplayDigest(platform, eventID string, body []byte) string {
	h := sha256.New()
	_, _ = h.Write([]byte(platform))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(eventID))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

func zeroWebhookBytes(buf []byte) {
	for i := range buf {
		buf[i] = 0
	}
}

func writeIngressJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}

// webhookReplayCache is a bounded FIFO+TTL deduplication cache protecting the
// blind relay queue against captured-webhook replay floods.
type webhookReplayCache struct {
	mu      sync.Mutex
	window  time.Duration
	maxSize int
	seen    map[string]time.Time
	order   []string
}

func newWebhookReplayCache(window time.Duration, maxSize int) *webhookReplayCache {
	return &webhookReplayCache{
		window:  window,
		maxSize: maxSize,
		seen:    make(map[string]time.Time, min(maxSize, 256)),
	}
}

func (c *webhookReplayCache) checkAndRemember(key string, now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.evictExpiredLocked(now)
	if exp, exists := c.seen[key]; exists && now.Before(exp) {
		return false
	}
	for len(c.seen) >= c.maxSize && len(c.order) > 0 {
		oldest := c.order[0]
		c.order = c.order[1:]
		delete(c.seen, oldest)
	}
	c.seen[key] = now.Add(c.window)
	c.order = append(c.order, key)
	return true
}

func (c *webhookReplayCache) forget(key string) {
	c.mu.Lock()
	delete(c.seen, key)
	c.mu.Unlock()
}

func (c *webhookReplayCache) evictExpiredLocked(now time.Time) {
	for len(c.order) > 0 {
		oldest := c.order[0]
		exp, ok := c.seen[oldest]
		if !ok {
			c.order = c.order[1:]
			continue
		}
		if !now.Before(exp) {
			delete(c.seen, oldest)
			c.order = c.order[1:]
			continue
		}
		break
	}
}
