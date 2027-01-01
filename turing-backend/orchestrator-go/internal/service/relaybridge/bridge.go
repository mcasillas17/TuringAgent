// Package relaybridge runs Turing's opt-in, outbound-only blind-relay hub loop
// (MOB-002 / MCPX-002).
//
// Security boundaries:
//   - Outbound-only HTTPS polling with TLS >= 1.2 and zero redirect following
//     (backendegress.NoRedirectClient); the home orchestrator opens zero public
//     ports.
//   - End-to-end AEAD decryption happens strictly inside the orchestrator using
//     the hub's local Ed25519+X25519 keypair; the blind relay only ever sees
//     opaque ciphertext, routing IDs, byte size, and TTL.
//   - Every decrypted inner request is validated against closed route, method,
//     header, and byte allowlists before forwarding in-process to Turing's own
//     inbound MCP, inbound A2A, or SEC-001 paired-device unary gRPC handlers.
//   - Zero bypass of Turing's membrane: auth credentials, MEM-017 memory
//     sensitivity, Origin checks, egress policies, and native-app approvals
//     execute identically to local requests, and TURING_CLIENT_API_KEY is never
//     accepted over the relay.
//   - Outage state degrades visibly in HealthService (ComponentBlindRelay,
//     Required: false) and content-free audit rows without affecting local chat.
package relaybridge

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/health"
	"google.golang.org/grpc/codes"
)

const (
	defaultPollInterval       = 2 * time.Second
	defaultRequestTimeout     = 30 * time.Second
	defaultSendTimeout        = 15 * time.Second
	defaultEnvelopeTTL        = 60 * time.Second
	defaultPollBatchLimit     = 16
	defaultMaxConcurrentCalls = 8
	defaultMaxBusyResponses   = 4
	defaultAuditTimeout       = 2 * time.Second
	defaultWebhookQueueDepth  = 64
	defaultWebhookRetryDelay  = 100 * time.Millisecond
	maxWebhookRetryDelay      = 1 * time.Second
)

type AuditRecorder interface {
	Record(ctx context.Context, correlationID, actorType, actorID, action, target string, payload map[string]any) error
}

type Options struct {
	RelayURL    string
	HubIdentity *blindrelay.Identity
	Peers       []blindrelay.ParsedPeer
	// PeersFile optionally names the on-disk peers bundle so the hub can
	// hot-reload newly revoked/expired/updated peers without a restart.
	PeersFile             string
	MCPHandler            http.Handler
	A2AHandler            http.Handler
	WebhookHandler        http.Handler
	GRPCDispatcher        *UnaryGRPCDispatcher
	Audit                 AuditRecorder
	HTTPClient            *http.Client
	AllowInsecureLoopback bool // test-only
	PollInterval          time.Duration
	RequestTimeout        time.Duration
	SendTimeout           time.Duration
	EnvelopeTTL           time.Duration
	MaxPayloadBytes       int
	MinBackoff            time.Duration
	MaxBackoff            time.Duration
	OutageThreshold       int
	MaxConcurrentCalls    int
	MaxPerPeerCalls       int
	WebhookRetryDelay     time.Duration
	Now                   func() time.Time
}

type peerState int

const (
	peerStateUnknown peerState = iota
	peerStateActive
	peerStateRevoked
	peerStateExpired
)

// Bridge polls a configured blind relay and forwards verified E2E-encrypted
// requests to local orchestrator handlers.
type Bridge struct {
	client            *blindrelay.Client
	hubIdentity       *blindrelay.Identity
	hubID             string
	relayHost         string
	peersFile         string
	mcpHandler        http.Handler
	a2aHandler        http.Handler
	webhookHandler    http.Handler
	grpcDispatcher    *UnaryGRPCDispatcher
	audit             AuditRecorder
	pollInterval      time.Duration
	requestTimeout    time.Duration
	sendTimeout       time.Duration
	envelopeTTL       time.Duration
	maxPayloadBytes   int
	maxPerPeerCalls   int
	webhookRetryDelay time.Duration
	now               func() time.Time
	sem               chan struct{}
	busySem           chan struct{}

	inflightMu      sync.Mutex
	perPeerInflight map[string]int

	webhookMu     sync.Mutex
	webhookQueues map[string]*peerWebhookQueue

	peersMu          sync.RWMutex
	peers            map[string]blindrelay.ParsedPeer
	revokedSticky    map[string]struct{}
	peersFileModTime time.Time
	peersFileSize    int64
	peersFileLoaded  bool

	stateMu          sync.Mutex
	healthWriter     *health.Writer
	lastConnectState blindrelay.ConnectionState
	lastPollUnix     int64

	lifeMu  sync.Mutex
	running bool
	cancel  context.CancelFunc
	done    chan struct{}
	wg      sync.WaitGroup
}

// New constructs a configured blind-relay hub bridge without starting its
// background poll loop.
func New(opts Options) (*Bridge, error) {
	if opts.HubIdentity == nil {
		return nil, errors.New("hub identity is required")
	}
	parsedURL, err := url.Parse(strings.TrimSpace(opts.RelayURL))
	if err != nil || parsedURL.Host == "" {
		return nil, fmt.Errorf("invalid blind relay URL: %w", blindrelay.ErrInsecureRelayURL)
	}

	httpClient := opts.HTTPClient
	if httpClient == nil {
		httpClient = blindrelay.NewHardenedHTTPClient(20 * time.Second)
	} else {
		httpClient = backendegress.NoRedirectClient(httpClient)
	}

	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}

	client, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               opts.RelayURL,
		Identity:              opts.HubIdentity,
		HTTPClient:            httpClient,
		AllowInsecureLoopback: opts.AllowInsecureLoopback,
		MinBackoff:            opts.MinBackoff,
		MaxBackoff:            opts.MaxBackoff,
		OutageThreshold:       opts.OutageThreshold,
		Now:                   nowFn,
	})
	if err != nil {
		return nil, err
	}

	pollInterval := opts.PollInterval
	if pollInterval <= 0 {
		pollInterval = defaultPollInterval
	}
	reqTimeout := opts.RequestTimeout
	if reqTimeout <= 0 {
		reqTimeout = defaultRequestTimeout
	}
	sendTimeout := opts.SendTimeout
	if sendTimeout <= 0 {
		sendTimeout = defaultSendTimeout
	}
	envTTL := opts.EnvelopeTTL
	if envTTL <= 0 {
		envTTL = defaultEnvelopeTTL
	}
	if envTTL > blindrelay.DefaultMaxEnvelopeTTL {
		envTTL = blindrelay.DefaultMaxEnvelopeTTL
	}
	maxPayload := opts.MaxPayloadBytes
	if maxPayload <= 0 {
		maxPayload = blindrelay.DefaultMaxPayloadBytes
	}
	if maxPayload < blindrelay.MinTunnelPayloadBytes {
		maxPayload = blindrelay.MinTunnelPayloadBytes
	}
	if maxPayload > blindrelay.HardMaxPayloadBytes {
		maxPayload = blindrelay.HardMaxPayloadBytes
	}
	maxConcurrent := opts.MaxConcurrentCalls
	if maxConcurrent <= 0 {
		maxConcurrent = defaultMaxConcurrentCalls
	}
	maxPerPeer := opts.MaxPerPeerCalls
	if maxPerPeer <= 0 {
		if maxConcurrent > 1 {
			maxPerPeer = maxConcurrent / 2
		} else {
			maxPerPeer = 1
		}
	}
	if maxPerPeer > maxConcurrent {
		maxPerPeer = maxConcurrent
	}

	peersMap := make(map[string]blindrelay.ParsedPeer, len(opts.Peers))
	revokedSticky := make(map[string]struct{})
	for _, p := range opts.Peers {
		peersMap[p.Public.ID] = p
		if p.Revoked {
			revokedSticky[p.Public.ID] = struct{}{}
		}
	}

	var peersModTime time.Time
	var peersSize int64
	peersLoaded := false
	if strings.TrimSpace(opts.PeersFile) != "" {
		if info, statErr := os.Lstat(opts.PeersFile); statErr == nil && info.Mode().IsRegular() {
			peersModTime = info.ModTime()
			peersSize = info.Size()
			peersLoaded = true
		}
	}

	webhookRetryDelay := opts.WebhookRetryDelay
	if webhookRetryDelay <= 0 {
		webhookRetryDelay = defaultWebhookRetryDelay
	}

	return &Bridge{
		client:            client,
		hubIdentity:       opts.HubIdentity,
		hubID:             opts.HubIdentity.ID,
		relayHost:         strings.ToLower(parsedURL.Host),
		peersFile:         strings.TrimSpace(opts.PeersFile),
		mcpHandler:        opts.MCPHandler,
		a2aHandler:        opts.A2AHandler,
		webhookHandler:    opts.WebhookHandler,
		grpcDispatcher:    opts.GRPCDispatcher,
		audit:             opts.Audit,
		pollInterval:      pollInterval,
		requestTimeout:    reqTimeout,
		sendTimeout:       sendTimeout,
		envelopeTTL:       envTTL,
		maxPayloadBytes:   maxPayload,
		maxPerPeerCalls:   maxPerPeer,
		webhookRetryDelay: webhookRetryDelay,
		now:               nowFn,
		sem:               make(chan struct{}, maxConcurrent),
		busySem:           make(chan struct{}, defaultMaxBusyResponses),
		perPeerInflight:   make(map[string]int),
		webhookQueues:     make(map[string]*peerWebhookQueue),
		peers:             peersMap,
		revokedSticky:     revokedSticky,
		peersFileModTime:  peersModTime,
		peersFileSize:     peersSize,
		peersFileLoaded:   peersLoaded,
		lastConnectState:  blindrelay.StateUnknown,
	}, nil
}

// AttachHealth claims health.ComponentBlindRelay as an optional (Required: false)
// component so relay outages surface visibly as READINESS_STATUS_DEGRADED
// without marking the core local orchestrator unhealthy.
func (b *Bridge) AttachHealth(tracker *health.Tracker) error {
	if tracker == nil {
		return nil
	}
	writer, err := tracker.Claim(health.ComponentBlindRelay, health.OwnerRelayBridge, health.ComponentOptions{
		Required: false,
	})
	if err != nil {
		return err
	}
	b.stateMu.Lock()
	b.healthWriter = writer
	b.stateMu.Unlock()
	return nil
}

// Start launches the outbound-only blind-relay polling loop.
func (b *Bridge) Start(parent context.Context) {
	b.lifeMu.Lock()
	if b.running {
		b.lifeMu.Unlock()
		return
	}
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	b.cancel = cancel
	b.done = done
	b.running = true
	b.lifeMu.Unlock()

	go func() {
		defer close(done)
		b.runLoop(ctx)
	}()
}

// Stop halts the poll loop, waits for in-flight forwarded requests to complete,
// and closes the in-process unary gRPC dispatcher if present.
func (b *Bridge) Stop() {
	if b == nil {
		return
	}
	b.lifeMu.Lock()
	cancel := b.cancel
	done := b.done
	wasRunning := b.running
	b.running = false
	b.cancel = nil
	b.done = nil
	b.lifeMu.Unlock()

	if wasRunning && cancel != nil {
		cancel()
	}
	if wasRunning && done != nil {
		<-done
	}
	b.wg.Wait()
	if b.grpcDispatcher != nil {
		b.grpcDispatcher.Close()
	}
}

// Status returns the underlying blind-relay client's visible connectivity state.
func (b *Bridge) Status() blindrelay.ClientStatus {
	return b.client.Status()
}

// HubID returns the configured home hub actor ID.
func (b *Bridge) HubID() string {
	return b.hubID
}

// UnaryGRPCMethods returns the set of unary public gRPC methods registered on
// the bridge's in-process relay gRPC dispatcher.
func (b *Bridge) UnaryGRPCMethods() map[string]struct{} {
	if b == nil || b.grpcDispatcher == nil {
		return nil
	}
	return b.grpcDispatcher.UnaryMethods()
}

// RevokePeer marks peerID locally revoked, asks the blind relay to revoke and
// purge all queued envelopes for peerID, and emits a content-free
// blind_relay.peer.revoked audit event.
func (b *Bridge) RevokePeer(ctx context.Context, peerID string) (int, error) {
	b.peersMu.Lock()
	b.revokedSticky[peerID] = struct{}{}
	if existing, ok := b.peers[peerID]; ok {
		existing.Revoked = true
		b.peers[peerID] = existing
	}
	b.peersMu.Unlock()

	purged, err := b.client.RevokePeer(ctx, peerID)
	reason := "owner_revoked"
	if err != nil {
		var httpErr *blindrelay.RelayHTTPError
		if errors.As(err, &httpErr) && httpErr.Code != "" {
			reason = httpErr.Code
		}
	}
	b.recordAudit(ctx, "blind_relay.peer.revoked", peerID, map[string]any{
		"status": "revoked",
		"reason": reason,
	})
	return purged, err
}

// reloadPeersIfChanged cheaply checks the configured peers file mtime/size and
// hot-reloads revocations, expiries, and target-policy changes without needing
// an orchestrator restart. Previously revoked peer IDs remain sticky-revoked.
func (b *Bridge) reloadPeersIfChanged(ctx context.Context) {
	if b.peersFile == "" {
		return
	}
	info, err := os.Lstat(b.peersFile)
	if err != nil || !info.Mode().IsRegular() {
		return
	}
	b.peersMu.RLock()
	unchanged := b.peersFileLoaded && info.ModTime().Equal(b.peersFileModTime) && info.Size() == b.peersFileSize
	b.peersMu.RUnlock()
	if unchanged {
		return
	}
	loaded, err := blindrelay.LoadPeersFile(b.peersFile, b.hubIdentity)
	if err != nil {
		log.Printf("blind-relay peers file reload failed (keeping prior peer set): %v", err)
		return
	}

	b.peersMu.Lock()
	newMap := make(map[string]blindrelay.ParsedPeer, len(loaded))
	var newlyRevoked []string
	for _, p := range loaded {
		if _, wasRevoked := b.revokedSticky[p.Public.ID]; wasRevoked {
			p.Revoked = true
		}
		if p.Revoked {
			if prev, existed := b.peers[p.Public.ID]; !existed || !prev.Revoked {
				newlyRevoked = append(newlyRevoked, p.Public.ID)
			}
			b.revokedSticky[p.Public.ID] = struct{}{}
		}
		newMap[p.Public.ID] = p
	}
	b.peers = newMap
	b.peersFileModTime = info.ModTime()
	b.peersFileSize = info.Size()
	b.peersFileLoaded = true
	b.peersMu.Unlock()

	for _, id := range newlyRevoked {
		b.recordAudit(ctx, "blind_relay.peer.revoked", id, map[string]any{
			"status": "revoked",
			"reason": "peers_file_revoked",
		})
	}
}

func (b *Bridge) syncActivePeersToRelay(ctx context.Context, now time.Time) {
	b.peersMu.RLock()
	candidates := make([]blindrelay.ParsedPeer, 0, len(b.peers))
	for _, p := range b.peers {
		if !p.Revoked && !p.IsExpired(now) {
			candidates = append(candidates, p)
		}
	}
	b.peersMu.RUnlock()

	for _, p := range candidates {
		if ctx.Err() != nil {
			return
		}
		regCtx, cancel := context.WithTimeout(ctx, b.sendTimeout)
		_, err := b.client.RegisterPeer(regCtx, p.Public.ID, p.Public.SignPub, p.ExpiresAt)
		cancel()
		if err == nil {
			continue
		}
		var httpErr *blindrelay.RelayHTTPError
		if errors.As(err, &httpErr) && httpErr.StatusCode == http.StatusConflict {
			// Relay reports this peer ID or key was permanently revoked in its
			// durable --revocation-state; enforce that revocation locally too.
			b.peersMu.Lock()
			b.revokedSticky[p.Public.ID] = struct{}{}
			if cur, ok := b.peers[p.Public.ID]; ok {
				cur.Revoked = true
				b.peers[p.Public.ID] = cur
			}
			b.peersMu.Unlock()
			b.recordAudit(ctx, "blind_relay.peer.revoked", p.Public.ID, map[string]any{
				"status": "revoked",
				"reason": "relay_revocation_conflict",
			})
		}
	}
}

func (b *Bridge) runLoop(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		beforeRecv := b.client.Status().EnvelopesReceived
		err := b.PollOnce(ctx)
		wait := b.pollInterval
		if err != nil {
			st := b.client.Status()
			if st.CurrentBackoff > wait {
				wait = st.CurrentBackoff
			}
		} else if b.client.Status().EnvelopesReceived > beforeRecv {
			// A non-empty batch means active traffic (such as live chat replay
			// or startup bursts); re-poll promptly instead of stalling 2s per page.
			const activeRepollDelay = 25 * time.Millisecond
			if wait > activeRepollDelay {
				wait = activeRepollDelay
			}
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

// PollOnce executes one signed poll cycle against the blind relay, hot-reloads
// any peers-file changes, updates TUR-014 health and audit state, and
// dispatches every verified envelope without blocking the poll loop.
func (b *Bridge) PollOnce(ctx context.Context) error {
	b.reloadPeersIfChanged(ctx)
	now := b.now().UTC()
	allowed := b.activeSendersSnapshot(now)

	msgs, err := b.client.Receive(ctx, allowed, defaultPollBatchLimit)
	if err != nil {
		// Split per-envelope verification/replay errors from relay-level
		// transport/HTTP/auth errors.
		var envRejects []*blindrelay.EnvelopeRejectError
		var relayErr error
		for _, sub := range unwrapJoinedErrors(err) {
			var rej *blindrelay.EnvelopeRejectError
			if errors.As(sub, &rej) {
				envRejects = append(envRejects, rej)
				continue
			}
			if relayErr == nil {
				relayErr = sub
			}
		}
		for _, rej := range envRejects {
			b.recordEnvelopeReject(ctx, rej, now)
		}
		if relayErr != nil {
			if ctx.Err() == nil {
				b.handleRelayError(ctx, relayErr, "")
			}
			// Dispatch any already-verified messages before returning.
			b.dispatchBatch(ctx, msgs)
			return relayErr
		}
	}

	b.recordConnected(ctx, now)
	b.dispatchBatch(ctx, msgs)
	return nil
}

func (b *Bridge) tryAcquireDispatchSlot(senderID string) bool {
	b.inflightMu.Lock()
	if b.perPeerInflight[senderID] >= b.maxPerPeerCalls {
		b.inflightMu.Unlock()
		return false
	}
	select {
	case b.sem <- struct{}{}:
		b.perPeerInflight[senderID]++
		b.inflightMu.Unlock()
		return true
	default:
		b.inflightMu.Unlock()
		return false
	}
}

func (b *Bridge) releaseDispatchSlot(senderID string) {
	b.inflightMu.Lock()
	if n := b.perPeerInflight[senderID] - 1; n <= 0 {
		delete(b.perPeerInflight, senderID)
	} else {
		b.perPeerInflight[senderID] = n
	}
	b.inflightMu.Unlock()
	<-b.sem
}

func (b *Bridge) dispatchBatch(ctx context.Context, msgs []blindrelay.ReceivedMessage) {
	for _, msg := range msgs {
		if ctx.Err() != nil {
			return
		}
		// One-way webhook-ingress envelopes have already been acknowledged with
		// HTTP 200 to the vendor and removed from the blind relay; route them
		// through a per-peer FIFO queue rather than dropping bursts on hub_busy
		// or reordering consecutive DMs.
		if isWebhookRequestEnvelope(msg.Plaintext) {
			b.enqueueWebhookMessage(ctx, msg)
			continue
		}
		if !b.tryAcquireDispatchSlot(msg.SenderID) {
			b.rejectBusyMessage(ctx, msg)
			continue
		}
		b.wg.Add(1)
		m := msg
		go func() {
			defer b.wg.Done()
			defer b.releaseDispatchSlot(m.SenderID)
			b.handleReceivedMessage(ctx, m)
		}()
	}
}

type peerWebhookQueue struct {
	items []blindrelay.ReceivedMessage
	space chan struct{}
}

func (b *Bridge) enqueueWebhookMessage(ctx context.Context, msg blindrelay.ReceivedMessage) {
	for {
		b.webhookMu.Lock()
		q, ok := b.webhookQueues[msg.SenderID]
		if !ok {
			q = &peerWebhookQueue{
				items: []blindrelay.ReceivedMessage{msg},
				space: make(chan struct{}, 1),
			}
			b.webhookQueues[msg.SenderID] = q
			b.wg.Add(1)
			go b.drainWebhookQueue(ctx, msg.SenderID, q)
			b.webhookMu.Unlock()
			return
		}
		if len(q.items) < defaultWebhookQueueDepth {
			q.items = append(q.items, msg)
			b.webhookMu.Unlock()
			return
		}
		spaceCh := q.space
		b.webhookMu.Unlock()

		// Backpressure: wait until the FIFO worker frees a slot rather than
		// dropping a vendor-acknowledged webhook envelope.
		select {
		case <-ctx.Done():
			return
		case <-spaceCh:
		}
	}
}

func (b *Bridge) drainWebhookQueue(ctx context.Context, senderID string, q *peerWebhookQueue) {
	defer b.wg.Done()
	for {
		b.webhookMu.Lock()
		if len(q.items) == 0 || ctx.Err() != nil {
			delete(b.webhookQueues, senderID)
			b.webhookMu.Unlock()
			return
		}
		item := q.items[0]
		q.items = q.items[1:]
		select {
		case q.space <- struct{}{}:
		default:
		}
		b.webhookMu.Unlock()

		b.handleReceivedMessage(ctx, item)
	}
}

func (b *Bridge) rejectBusyMessage(ctx context.Context, msg blindrelay.ReceivedMessage) {
	peer, st := b.lookupPeerState(msg.SenderID, b.now().UTC())
	target := "unknown"
	if st != peerStateUnknown {
		target = peer.Public.ID
	}
	b.recordAudit(ctx, "blind_relay.envelope.rejected", target, map[string]any{
		"method": "dispatch",
		"status": "rejected",
		"reason": "hub_busy",
	})
	if st != peerStateActive {
		return
	}
	reqID, reqTarget, ok := extractPartialRequestIdentity(msg.Plaintext)
	if !ok {
		return
	}
	select {
	case b.busySem <- struct{}{}:
	default:
		return
	}
	b.wg.Add(1)
	go func() {
		defer b.wg.Done()
		defer func() { <-b.busySem }()
		b.sendErrorResponse(ctx, peer.Public, reqID, reqTarget, http.StatusServiceUnavailable, codes.ResourceExhausted, "hub_busy")
	}()
}

func (b *Bridge) recordEnvelopeReject(ctx context.Context, rej *blindrelay.EnvelopeRejectError, now time.Time) {
	if rej == nil {
		return
	}
	peer, st := b.lookupPeerState(rej.SenderID, now)
	switch st {
	case peerStateRevoked:
		b.recordAudit(ctx, "blind_relay.peer.revoked", peer.Public.ID, map[string]any{
			"status": "revoked",
			"reason": "peer_revoked_locally",
		})
		return
	case peerStateExpired:
		b.recordAudit(ctx, "blind_relay.peer.revoked", peer.Public.ID, map[string]any{
			"status": "revoked",
			"reason": "peer_expired_locally",
		})
		return
	case peerStateUnknown:
		// Never copy an unverified sender_id from an untrusted relay into
		// audit_logs.target.
		b.recordAudit(ctx, "blind_relay.envelope.rejected", "unknown", map[string]any{
			"method": "envelope",
			"status": "rejected",
			"reason": classifyTunnelError(rej.Err),
		})
		return
	}
	b.recordAudit(ctx, "blind_relay.envelope.rejected", peer.Public.ID, map[string]any{
		"method": "envelope",
		"status": "rejected",
		"reason": classifyTunnelError(rej.Err),
	})
}

func (b *Bridge) recordConnected(ctx context.Context, now time.Time) {
	b.stateMu.Lock()
	prev := b.lastConnectState
	b.stateMu.Unlock()

	// On first connect or reconnect after a relay restart/outage, re-register
	// all active non-revoked local peers so an in-memory relay restart does
	// not leave paired peers stranded with 401.
	if prev != blindrelay.StateConnected {
		b.syncActivePeersToRelay(ctx, now)
	}

	st := b.client.Status()
	activePeers := b.countActivePeers(now)

	b.stateMu.Lock()
	prev = b.lastConnectState
	b.lastConnectState = blindrelay.StateConnected
	b.lastPollUnix = now.Unix()
	writer := b.healthWriter
	b.stateMu.Unlock()

	if writer != nil {
		writer.RecordSuccess(
			health.Metric{Key: health.MetricLastPollUnix, Value: now.Unix()},
			health.Metric{Key: health.MetricEnvelopesReceived, Value: int64(st.EnvelopesReceived)},
			health.Metric{Key: health.MetricEnvelopesSent, Value: int64(st.EnvelopesSent)},
			health.Metric{Key: health.MetricActivePeers, Value: int64(activePeers)},
		)
	}
	if prev != blindrelay.StateConnected {
		b.recordAudit(ctx, "blind_relay.connected", b.hubID, map[string]any{
			"endpointHost": b.relayHost,
			"status":       "connected",
		})
	}
}

func (b *Bridge) handleRelayError(ctx context.Context, err error, peerID string) {
	if err == nil || errors.Is(err, context.Canceled) {
		return
	}
	st := b.client.Status()
	now := b.now().UTC()
	activePeers := b.countActivePeers(now)

	b.stateMu.Lock()
	prev := b.lastConnectState
	lastPoll := b.lastPollUnix
	writer := b.healthWriter
	b.stateMu.Unlock()

	metrics := []health.Metric{
		{Key: health.MetricEnvelopesReceived, Value: int64(st.EnvelopesReceived)},
		{Key: health.MetricEnvelopesSent, Value: int64(st.EnvelopesSent)},
		{Key: health.MetricActivePeers, Value: int64(activePeers)},
	}
	if lastPoll > 0 {
		metrics = append(metrics, health.Metric{Key: health.MetricLastPollUnix, Value: lastPoll})
	}

	var httpErr *blindrelay.RelayHTTPError
	if errors.As(err, &httpErr) {
		metrics = append(metrics, health.Metric{Key: health.MetricHTTPStatus, Value: int64(httpErr.StatusCode)})

		// Per-envelope Send() errors (peerID != "") stay scoped to that peer
		// and never falsely mark the hub's relay poll as in outage (except 5xx
		// or redirect_refused, which fall through below).
		if peerID != "" {
			switch {
			case httpErr.Code == "actor_revoked" || httpErr.Code == "actor_expired":
				b.recordAudit(ctx, "blind_relay.peer.revoked", peerID, map[string]any{
					"status": "revoked",
					"reason": httpErr.Code,
				})
				return
			case httpErr.StatusCode >= 400 && httpErr.StatusCode < 500:
				b.recordAudit(ctx, "blind_relay.envelope.rejected", peerID, map[string]any{
					"method": "send",
					"status": "rejected",
					"reason": httpErr.Code,
				})
				return
			}
		}

		// Poll-level (or hub-level 5xx/redirect) HTTP errors:
		switch {
		case httpErr.Code == "actor_revoked" || httpErr.Code == "actor_expired":
			b.stateMu.Lock()
			b.lastConnectState = blindrelay.StateRevoked
			b.stateMu.Unlock()
			if writer != nil {
				writer.RecordFailure(health.FailureDefinitiveNeedsPerson, health.ReasonRelayRevoked, metrics...)
			}
			if prev != blindrelay.StateRevoked {
				b.recordAudit(ctx, "blind_relay.outage", b.hubID, map[string]any{
					"endpointHost": b.relayHost,
					"status":       "revoked",
					"reason":       httpErr.Code,
				})
				b.recordAudit(ctx, "blind_relay.peer.revoked", b.hubID, map[string]any{
					"status": "revoked",
					"reason": httpErr.Code,
				})
			}
			return

		case httpErr.Code == "redirect_refused":
			b.stateMu.Lock()
			b.lastConnectState = blindrelay.StateOutage
			b.stateMu.Unlock()
			if writer != nil {
				writer.RecordFailure(health.FailureDefinitiveNeedsPerson, health.ReasonUnexpectedRedirect, metrics...)
			}
			if prev != blindrelay.StateOutage {
				b.recordAudit(ctx, "blind_relay.outage", b.hubID, map[string]any{
					"endpointHost": b.relayHost,
					"status":       "outage",
					"reason":       "redirect_refused",
				})
			}
			return

		case httpErr.StatusCode == http.StatusUnauthorized || httpErr.StatusCode == http.StatusForbidden:
			b.stateMu.Lock()
			b.lastConnectState = blindrelay.StateOutage
			b.stateMu.Unlock()
			if writer != nil {
				writer.RecordFailure(health.FailureDefinitiveNeedsPerson, health.ReasonAuthFailed, metrics...)
			}
			if prev != blindrelay.StateOutage {
				b.recordAudit(ctx, "blind_relay.outage", b.hubID, map[string]any{
					"endpointHost": b.relayHost,
					"status":       "outage",
					"reason":       "auth_failed",
				})
			}
			return

		case httpErr.StatusCode == http.StatusNotFound:
			if st.State == blindrelay.StateOutage {
				b.stateMu.Lock()
				b.lastConnectState = blindrelay.StateOutage
				b.stateMu.Unlock()
				if writer != nil {
					writer.RecordFailure(health.FailureNeedsPersonAfterThreshold, health.ReasonSourceNotFound, metrics...)
				}
				if prev != blindrelay.StateOutage {
					b.recordAudit(ctx, "blind_relay.outage", b.hubID, map[string]any{
						"endpointHost": b.relayHost,
						"status":       "outage",
						"reason":       httpErr.Code,
					})
				}
				return
			}
			b.stateMu.Lock()
			b.lastConnectState = blindrelay.StateDegraded
			b.stateMu.Unlock()
			if writer != nil {
				writer.RecordFailure(health.FailureNeedsPersonAfterThreshold, health.ReasonSourceNotFound, metrics...)
				writer.SetDegraded(health.ReasonSourceNotFound, health.RemedyNeedsPerson, metrics...)
			}
			return
		}
	}

	reasonCode := st.LastErrorCode
	if reasonCode == "" {
		reasonCode = "transport_error"
	}
	if st.State == blindrelay.StateOutage {
		b.stateMu.Lock()
		b.lastConnectState = blindrelay.StateOutage
		b.stateMu.Unlock()
		if writer != nil {
			writer.RecordFailure(health.FailureTransient, health.ReasonRelayOutage, metrics...)
		}
		if prev != blindrelay.StateOutage {
			b.recordAudit(ctx, "blind_relay.outage", b.hubID, map[string]any{
				"endpointHost": b.relayHost,
				"status":       "outage",
				"reason":       reasonCode,
			})
		}
		return
	}

	b.stateMu.Lock()
	b.lastConnectState = blindrelay.StateDegraded
	b.stateMu.Unlock()
	if writer != nil {
		writer.RecordFailure(health.FailureTransient, health.ReasonRelayDegraded, metrics...)
		writer.SetDegraded(health.ReasonRelayDegraded, health.RemedyRestartMayFix, metrics...)
	}
}

func (b *Bridge) activeSendersSnapshot(now time.Time) map[string]blindrelay.PublicIdentity {
	b.peersMu.RLock()
	defer b.peersMu.RUnlock()
	out := make(map[string]blindrelay.PublicIdentity, len(b.peers))
	for id, peer := range b.peers {
		if peer.Revoked || peer.IsExpired(now) {
			continue
		}
		out[id] = peer.Public
	}
	return out
}

func (b *Bridge) countActivePeers(now time.Time) int {
	b.peersMu.RLock()
	defer b.peersMu.RUnlock()
	n := 0
	for _, peer := range b.peers {
		if !peer.Revoked && !peer.IsExpired(now) {
			n++
		}
	}
	return n
}

func (b *Bridge) lookupPeerState(senderID string, now time.Time) (blindrelay.ParsedPeer, peerState) {
	b.peersMu.RLock()
	defer b.peersMu.RUnlock()
	peer, ok := b.peers[senderID]
	if !ok {
		return blindrelay.ParsedPeer{}, peerStateUnknown
	}
	if peer.Revoked {
		return peer, peerStateRevoked
	}
	if peer.IsExpired(now) {
		return peer, peerStateExpired
	}
	return peer, peerStateActive
}

func (b *Bridge) recordAudit(ctx context.Context, action, target string, payload map[string]any) {
	if b.audit == nil {
		return
	}
	auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), defaultAuditTimeout)
	defer cancel()
	if err := b.audit.Record(auditCtx, "", "system", "", action, target, payload); err != nil {
		log.Printf("record %s audit: %v", action, err)
	}
}

func unwrapJoinedErrors(err error) []error {
	if err == nil {
		return nil
	}
	type multiUnwrapper interface {
		Unwrap() []error
	}
	var out []error
	var walk func(error)
	walk = func(e error) {
		if e == nil {
			return
		}
		if mu, ok := e.(multiUnwrapper); ok {
			for _, child := range mu.Unwrap() {
				walk(child)
			}
			return
		}
		out = append(out, e)
	}
	walk(err)
	return out
}
