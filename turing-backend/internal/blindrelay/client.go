package blindrelay

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

type ConnectionState string

const (
	StateUnknown   ConnectionState = "unknown"
	StateConnected ConnectionState = "connected"
	StateDegraded  ConnectionState = "degraded"
	StateOutage    ConnectionState = "outage"
	StateRevoked   ConnectionState = "revoked"
)

const (
	defaultClientMinBackoff   = 1 * time.Second
	defaultClientMaxBackoff   = 60 * time.Second
	defaultOutageThreshold    = 3
	maxRelayResponseBodyBytes = 4 * 1024 * 1024
)

var (
	ErrInsecureRelayURL = errors.New("blind relay URL must use https:// (insecure HTTP is restricted to explicit loopback testing)")
	ErrRelayRejected    = errors.New("blind relay rejected request")
)

type ClientStatus struct {
	State               ConnectionState `json:"state"`
	ConsecutiveFailures int             `json:"consecutive_failures"`
	LastSuccessAt       *time.Time      `json:"last_success_at,omitempty"`
	LastErrorAt         *time.Time      `json:"last_error_at,omitempty"`
	LastErrorCode       string          `json:"last_error_code,omitempty"`
	NextRetryAt         *time.Time      `json:"next_retry_at,omitempty"`
	CurrentBackoff      time.Duration   `json:"current_backoff"`
	EnvelopesSent       uint64          `json:"envelopes_sent"`
	EnvelopesReceived   uint64          `json:"envelopes_received"`
}

type ReceivedMessage struct {
	EnvelopeID    string
	SenderID      string
	CreatedAtUnix int64
	ExpiresAtUnix int64
	Plaintext     []byte
}

type ClientOptions struct {
	BaseURL               string
	Identity              *Identity
	HTTPClient            *http.Client
	AllowInsecureLoopback bool
	MinBackoff            time.Duration
	MaxBackoff            time.Duration
	OutageThreshold       int
	ReplayGuard           *ReplayGuard
	Now                   func() time.Time
	OnStateChange         func(ClientStatus)
}

// Client is used by both the home Turing hub and a paired remote device to
// exchange E2E-encrypted opaque envelopes through a blind relay with visible
// outage/reconnect state and local replay protection.
type Client struct {
	baseURL         string
	identity        *Identity
	httpClient      *http.Client
	minBackoff      time.Duration
	maxBackoff      time.Duration
	outageThreshold int
	replay          *ReplayGuard
	now             func() time.Time
	onStateChange   func(ClientStatus)

	mu     sync.Mutex
	status ClientStatus
}

type RelayHTTPError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *RelayHTTPError) Error() string {
	return fmt.Sprintf("%s (HTTP %d %s: %s)", ErrRelayRejected, e.StatusCode, e.Code, e.Message)
}

func (e *RelayHTTPError) Unwrap() error { return ErrRelayRejected }

// EnvelopeRejectError wraps a fail-closed per-envelope verification, decryption,
// or replay error returned by Client.Receive while preserving the envelope and
// claimed sender IDs for content-free auditing.
type EnvelopeRejectError struct {
	EnvelopeID string
	SenderID   string
	Err        error
}

func (e *EnvelopeRejectError) Error() string {
	return fmt.Sprintf("envelope %s: %v", e.EnvelopeID, e.Err)
}

func (e *EnvelopeRejectError) Unwrap() error { return e.Err }

// NewHardenedHTTPClient constructs the shared outbound HTTP client for polling
// and sending opaque blind-relay envelopes: TLS >= 1.2, Proxy disabled, and
// zero HTTP redirect following.
func NewHardenedHTTPClient(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          4,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
	}
	return &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func NewClient(opts ClientOptions) (*Client, error) {
	if err := opts.Identity.validate(); err != nil {
		return nil, err
	}
	parsed, err := url.Parse(strings.TrimSpace(opts.BaseURL))
	if err != nil || parsed.Host == "" {
		return nil, fmt.Errorf("%w: invalid relay URL", ErrInsecureRelayURL)
	}
	switch strings.ToLower(parsed.Scheme) {
	case "https":
	case "http":
		if !opts.AllowInsecureLoopback || !isLoopbackHost(parsed.Hostname()) {
			return nil, ErrInsecureRelayURL
		}
	default:
		return nil, ErrInsecureRelayURL
	}

	httpClient := opts.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	// Never follow HTTP redirects so signed headers and ciphertexts are never
	// forwarded to a redirected destination.
	wrappedClient := *httpClient
	wrappedClient.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	minBackoff := opts.MinBackoff
	if minBackoff <= 0 {
		minBackoff = defaultClientMinBackoff
	}
	maxBackoff := opts.MaxBackoff
	if maxBackoff <= 0 {
		maxBackoff = defaultClientMaxBackoff
	}
	if maxBackoff < minBackoff {
		maxBackoff = minBackoff
	}
	outageThreshold := opts.OutageThreshold
	if outageThreshold <= 0 {
		outageThreshold = defaultOutageThreshold
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	replay := opts.ReplayGuard
	if replay == nil {
		replay = NewReplayGuard(DefaultMaxReplayEntries)
	}

	return &Client{
		baseURL:         strings.TrimRight(parsed.String(), "/"),
		identity:        opts.Identity,
		httpClient:      &wrappedClient,
		minBackoff:      minBackoff,
		maxBackoff:      maxBackoff,
		outageThreshold: outageThreshold,
		replay:          replay,
		now:             nowFn,
		onStateChange:   opts.OnStateChange,
		status: ClientStatus{
			State: StateUnknown,
		},
	}, nil
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// Status returns the current visible connectivity/outage snapshot.
func (c *Client) Status() ClientStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	return cloneClientStatus(c.status)
}

func cloneClientStatus(s ClientStatus) ClientStatus {
	out := s
	if s.LastSuccessAt != nil {
		t := *s.LastSuccessAt
		out.LastSuccessAt = &t
	}
	if s.LastErrorAt != nil {
		t := *s.LastErrorAt
		out.LastErrorAt = &t
	}
	if s.NextRetryAt != nil {
		t := *s.NextRetryAt
		out.NextRetryAt = &t
	}
	return out
}

func (c *Client) recordSuccess(sentDelta, recvDelta uint64) {
	nowTime := c.now().UTC()
	var notify func(ClientStatus)
	var snapshot ClientStatus

	c.mu.Lock()
	prevState := c.status.State
	c.status.State = StateConnected
	c.status.ConsecutiveFailures = 0
	c.status.LastSuccessAt = &nowTime
	c.status.LastErrorCode = ""
	c.status.NextRetryAt = nil
	c.status.CurrentBackoff = 0
	c.status.EnvelopesSent += sentDelta
	c.status.EnvelopesReceived += recvDelta
	if prevState != c.status.State && c.onStateChange != nil {
		notify = c.onStateChange
		snapshot = cloneClientStatus(c.status)
	}
	c.mu.Unlock()

	if notify != nil {
		notify(snapshot)
	}
}

func (c *Client) recordFailure(code string, revoked bool) time.Duration {
	nowTime := c.now().UTC()
	var notify func(ClientStatus)
	var snapshot ClientStatus

	c.mu.Lock()
	prevState := c.status.State
	c.status.ConsecutiveFailures++
	c.status.LastErrorAt = &nowTime
	c.status.LastErrorCode = code
	if revoked {
		c.status.State = StateRevoked
		c.status.CurrentBackoff = c.maxBackoff
	} else {
		backoff := c.status.CurrentBackoff
		if backoff <= 0 {
			backoff = c.minBackoff
		} else {
			backoff *= 2
			if backoff > c.maxBackoff {
				backoff = c.maxBackoff
			}
		}
		c.status.CurrentBackoff = backoff
		if c.status.ConsecutiveFailures >= c.outageThreshold {
			c.status.State = StateOutage
		} else {
			c.status.State = StateDegraded
		}
	}
	nextRetry := nowTime.Add(c.status.CurrentBackoff)
	c.status.NextRetryAt = &nextRetry
	retBackoff := c.status.CurrentBackoff
	if prevState != c.status.State && c.onStateChange != nil {
		notify = c.onStateChange
		snapshot = cloneClientStatus(c.status)
	}
	c.mu.Unlock()

	if notify != nil {
		notify(snapshot)
	}
	return retBackoff
}

// Send seals plaintext E2E to recipient and uploads only the opaque envelope to
// the blind relay.
func (c *Client) Send(ctx context.Context, recipient PublicIdentity, plaintext []byte, ttl time.Duration) (Envelope, error) {
	env, err := SealEnvelope(c.identity, recipient, plaintext, ttl, c.now().UTC())
	if err != nil {
		return Envelope{}, err
	}
	body, err := json.Marshal(env)
	if err != nil {
		return Envelope{}, err
	}
	if _, err := c.doSigned(ctx, http.MethodPost, "/v1/envelopes", body); err != nil {
		return Envelope{}, err
	}
	c.recordSuccess(1, 0)
	return env, nil
}

// Receive polls the blind relay, verifies each envelope's Ed25519 signature,
// local expiry, and local replay guard, decrypts plaintext E2E, and explicitly
// deletes each verified envelope from the relay.
//
// Any envelope that fails signature, expiry, replay, or AEAD verification is
// rejected fail-closed (never returned as plaintext) and reported in err.
func (c *Client) Receive(ctx context.Context, allowedSenders map[string]PublicIdentity, limit int) ([]ReceivedMessage, error) {
	path := "/v1/envelopes/poll"
	if limit > 0 {
		path += "?limit=" + strconv.Itoa(limit)
	}
	raw, err := c.doSigned(ctx, http.MethodGet, path, nil)
	if err != nil {
		// Poll-level 4xx responses (e.g. 401 unauthorized, 404 mistyped relay
		// path, 429 rate-limited) mean polling itself cannot succeed and must
		// enter backoff + degraded/outage state, unlike per-envelope 4xx on
		// Send/Delete which stay scoped to that single request.
		var httpErr *RelayHTTPError
		if errors.As(err, &httpErr) && httpErr.StatusCode >= 400 && httpErr.StatusCode < 500 &&
			httpErr.Code != "actor_revoked" && httpErr.Code != "actor_expired" {
			c.recordFailure(httpErr.Code, false)
		}
		return nil, err
	}
	var resp struct {
		Envelopes []Envelope `json:"envelopes"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		c.recordFailure("malformed_response", false)
		return nil, fmt.Errorf("decode poll response: %w", err)
	}

	nowTime := c.now().UTC()
	var messages []ReceivedMessage
	var verifyErrs []error
	deleteEnv := func(envID string) {
		if delErr := c.Delete(ctx, envID); delErr != nil {
			var httpErr *RelayHTTPError
			if errors.As(delErr, &httpErr) && httpErr.StatusCode == http.StatusNotFound {
				return
			}
			verifyErrs = append(verifyErrs, fmt.Errorf("delete envelope %s: %w", envID, delErr))
		}
	}
	for _, env := range resp.Envelopes {
		sender, known := allowedSenders[env.SenderID]
		if !known {
			verifyErrs = append(verifyErrs, &EnvelopeRejectError{
				EnvelopeID: env.ID,
				SenderID:   env.SenderID,
				Err:        ErrEnvelopeSenderMatch,
			})
			deleteEnv(env.ID)
			continue
		}
		plaintext, err := OpenEnvelope(c.identity, sender, env, nowTime)
		if err != nil {
			verifyErrs = append(verifyErrs, &EnvelopeRejectError{
				EnvelopeID: env.ID,
				SenderID:   env.SenderID,
				Err:        err,
			})
			deleteEnv(env.ID)
			continue
		}
		if err := c.replay.CheckAndRecord(env.SenderID, env.ID, env.ExpiresAtUnix, nowTime); err != nil {
			verifyErrs = append(verifyErrs, &EnvelopeRejectError{
				EnvelopeID: env.ID,
				SenderID:   env.SenderID,
				Err:        err,
			})
			if errors.Is(err, ErrEnvelopeReplayed) {
				// Clean up a previously processed envelope whose earlier delete failed.
				deleteEnv(env.ID)
			}
			continue
		}
		// Explicitly delete after local verification & replay recording.
		deleteEnv(env.ID)
		messages = append(messages, ReceivedMessage{
			EnvelopeID:    env.ID,
			SenderID:      env.SenderID,
			CreatedAtUnix: env.CreatedAtUnix,
			ExpiresAtUnix: env.ExpiresAtUnix,
			Plaintext:     plaintext,
		})
	}
	c.recordSuccess(0, uint64(len(messages)))
	return messages, errors.Join(verifyErrs...)
}

// Delete explicitly removes one envelope from the blind relay.
func (c *Client) Delete(ctx context.Context, envelopeID string) error {
	if err := validateEnvelopeID(envelopeID); err != nil {
		return err
	}
	_, err := c.doSigned(ctx, http.MethodDelete, "/v1/envelopes/"+envelopeID, nil)
	return err
}

// RegisterPeer registers an out-of-band paired peer's Ed25519 public key on
// the relay (hub-only).
func (c *Client) RegisterPeer(ctx context.Context, peerID string, signPub ed25519.PublicKey, expiresAt *time.Time) (PeerRecord, error) {
	reqBody := registerPeerRequest{
		PeerID:        peerID,
		Ed25519Public: base64.StdEncoding.EncodeToString(signPub),
	}
	if expiresAt != nil && !expiresAt.IsZero() {
		reqBody.ExpiresAtUnix = expiresAt.UTC().Unix()
	}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return PeerRecord{}, err
	}
	raw, err := c.doSigned(ctx, http.MethodPost, "/v1/peers", body)
	if err != nil {
		return PeerRecord{}, err
	}
	var rec PeerRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return PeerRecord{}, err
	}
	c.recordSuccess(0, 0)
	return rec, nil
}

// RevokePeer revokes peerID on the relay and immediately purges its queues
// (hub-only).
func (c *Client) RevokePeer(ctx context.Context, peerID string) (int, error) {
	if err := validateActorID(peerID); err != nil {
		return 0, err
	}
	raw, err := c.doSigned(ctx, http.MethodPost, "/v1/peers/"+peerID+"/revoke", nil)
	if err != nil {
		return 0, err
	}
	var resp struct {
		PurgedEnvelopes int `json:"purged_envelopes"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return 0, err
	}
	c.recordSuccess(0, 0)
	return resp.PurgedEnvelopes, nil
}

// RelayStatus retrieves opaque metadata-only status from the relay (hub-only).
func (c *Client) RelayStatus(ctx context.Context) (StoreStatus, error) {
	raw, err := c.doSigned(ctx, http.MethodGet, "/v1/status", nil)
	if err != nil {
		return StoreStatus{}, err
	}
	var st StoreStatus
	if err := json.Unmarshal(raw, &st); err != nil {
		return StoreStatus{}, err
	}
	c.recordSuccess(0, 0)
	return st, nil
}

// PollLoop continuously polls the relay with bounded exponential backoff on
// outages, exiting cleanly on ctx cancellation or permanent peer revocation.
func (c *Client) PollLoop(
	ctx context.Context,
	pollInterval time.Duration,
	allowedSenders map[string]PublicIdentity,
	onMessage func(context.Context, ReceivedMessage),
) error {
	if pollInterval <= 0 {
		pollInterval = 2 * time.Second
	}
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		msgs, err := c.Receive(ctx, allowedSenders, defaultPollLimit)
		for _, m := range msgs {
			if onMessage != nil {
				onMessage(ctx, m)
			}
		}
		wait := pollInterval
		if err != nil {
			st := c.Status()
			if st.State == StateRevoked {
				return err
			}
			if st.CurrentBackoff > wait {
				wait = st.CurrentBackoff
			}
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (c *Client) doSigned(ctx context.Context, method, pathAndQuery string, body []byte) ([]byte, error) {
	var bodyReader io.Reader
	if len(body) > 0 {
		bodyReader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+pathAndQuery, bodyReader)
	if err != nil {
		return nil, err
	}
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	if err := SignHTTPRequest(req, c.identity, body, c.now().UTC()); err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.recordFailure("transport_error", false)
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxRelayResponseBodyBytes+1))
	if err != nil {
		c.recordFailure("read_error", false)
		return nil, err
	}
	if len(raw) > maxRelayResponseBodyBytes {
		c.recordFailure("response_too_large", false)
		return nil, errors.New("relay response exceeds maximum size")
	}
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		c.recordFailure("redirect_refused", false)
		return nil, &RelayHTTPError{
			StatusCode: resp.StatusCode,
			Code:       "redirect_refused",
			Message:    "blind relay client refuses HTTP redirects",
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errBody struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}
		_ = json.Unmarshal(raw, &errBody)
		if errBody.Error == "" {
			errBody.Error = fmt.Sprintf("http_%d", resp.StatusCode)
		}
		isRevoked := errBody.Error == "actor_revoked" || errBody.Error == "actor_expired"
		// Only transport failures, 5xx responses, and explicit peer revocation/expiry
		// alter connectivity state; ordinary 4xx request rejections (404, 413, 429,
		// route_forbidden) never masquerade as a relay outage.
		if isRevoked || resp.StatusCode >= 500 {
			c.recordFailure(errBody.Error, isRevoked)
		}
		return nil, &RelayHTTPError{
			StatusCode: resp.StatusCode,
			Code:       errBody.Error,
			Message:    errBody.Message,
		}
	}
	return raw, nil
}
