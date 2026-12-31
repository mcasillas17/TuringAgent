package mcpwire

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
)

// ClientEra selects how a client negotiates its MCP protocol era.
type ClientEra string

const (
	// ClientEraLegacy uses only the 2025-11-25 initialize handshake.
	ClientEraLegacy ClientEra = "legacy"
	// ClientEraDual probes 2026-07-28 via server/discover first and falls back
	// to the legacy 2025-11-25 handshake for legacy peers.
	ClientEraDual ClientEra = "dual"
)

// ParseClientEra validates TURING_MCP_CLIENT_ERA. Empty defaults to legacy.
func ParseClientEra(raw string) (ClientEra, error) {
	switch raw {
	case "", string(ClientEraLegacy):
		return ClientEraLegacy, nil
	case string(ClientEraDual):
		return ClientEraDual, nil
	default:
		return "", fmt.Errorf("TURING_MCP_CLIENT_ERA must be %q or %q", ClientEraLegacy, ClientEraDual)
	}
}

// ProtocolEra is the negotiated wire era of a Connection.
type ProtocolEra string

const (
	EraUnknown ProtocolEra = ""
	EraLegacy  ProtocolEra = "legacy"
	EraModern  ProtocolEra = "modern"
)

// Connection is the lifecycle state of one MCP connection: whether the
// handshake or discovery has completed, the negotiated protocol era and
// revision, and (for legacy peers) the session the peer assigned, if any.
//
// It lives here rather than in each client because both of Turing's MCP clients
// need exactly the same state machine, and the parts that genuinely differ
// between them — how a result is redacted, how a transport error is classified
// as retryable — are not part of it. Keeping one copy is what stops a fix to
// the handshake ordering or the session-loss rule from landing in one client
// and not the other.
//
// The zero value is a usable, uninitialized connection.
type Connection struct {
	// gate serializes handshakes and is held across their network round trips.
	// It is a one-slot channel rather than a mutex so a caller can abandon the
	// wait on its own context, and it is created lazily because the zero
	// Connection is usable. mu guards the state fields and is never held across
	// a round trip; the gate is read under it like every other field.
	gate        chan struct{}
	mu          sync.Mutex
	initialized bool
	era         ProtocolEra
	version     string
	sessionID   string
	// generation increments on every Invalidate, so a handshake that was
	// invalidated while it was still running cannot publish its result over the
	// wipe. See EnsureInitialized.
	generation uint64
}

// Ready reports whether negotiation/initialization has completed.
func (c *Connection) Ready() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.initialized
}

// Era reports the negotiated protocol era (EraUnknown before negotiation).
func (c *Connection) Era() ProtocolEra {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.era
}

// Version reports the negotiated protocol revision string.
func (c *Connection) Version() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.version
}

// headers returns the negotiated revision and session id to announce on the
// next request. Either may be empty: before negotiation there is no revision,
// a modern 2026-07-28 peer uses no session header, and a sessionless legacy
// peer never assigns a session.
func (c *Connection) headers() (version string, session string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.era == EraModern {
		return c.version, ""
	}
	return c.version, c.sessionID
}

// maxPeerHeaderBytes bounds a peer-controlled value Turing keeps and sends back
// in a header. Every other peer input on this path is already bounded — response
// bodies, tool descriptors, cursors, error text — and http.Transport would accept
// a response header of several megabytes, so without this a hostile or broken
// endpoint could make Turing retain and re-transmit one.
const maxPeerHeaderBytes = 512

// ConformingPeerHeaderValue reports whether a value the peer chose may be kept
// and sent back to it in a request header: visible ASCII, at most
// maxPeerHeaderBytes.
//
// The specification states this rule for session ids, and AdoptSession applies
// it there. Turing applies the same bound to every peer-chosen value it echoes,
// because the hazards are the same whatever the value means. A value net/http
// will not write does not corrupt a request — it fails the whole request, which
// for a best-effort teardown means the work it was meant to do silently does not
// happen. And nothing bounds what a peer may put in a response header but
// http.Transport's own megabyte ceiling.
//
// This is deliberately stricter than net/http, which refuses only control
// characters and DEL and accepts every byte above 0x7E. A revision or a session
// id is neither, so nothing legitimate is lost by refusing them here, and what
// is kept stays printable in a log or an error a person has to read.
func ConformingPeerHeaderValue(value string) bool {
	if len(value) > maxPeerHeaderBytes {
		return false
	}
	for index := 0; index < len(value); index++ {
		if value[index] < 0x21 || value[index] > 0x7E {
			return false
		}
	}
	return true
}

// AdoptSession stores a peer-assigned session id, and reports whether it was
// usable.
//
// A session the transport would not permit is not adopted at all, rather than
// stored and echoed. The caller is told so it can fail with a reason: silently
// dropping it would send every later request without the header, and a stateful
// peer would answer a generic 400 that points nowhere near the cause.
func (c *Connection) AdoptSession(id string) bool {
	if !ConformingPeerHeaderValue(id) {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sessionID = id
	return true
}

// Invalidate drops every piece of negotiated state, so the next call re-runs
// negotiation from scratch. Nothing survives that a restarted, re-credentialed
// or disabled peer could be served from.
func (c *Connection) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.initialized = false
	c.era = EraUnknown
	c.version = ""
	c.sessionID = ""
	c.generation++
}

// ErrConnectionInvalidated reports that the connection was invalidated while
// its handshake was still running, so that handshake's result was discarded.
//
// It is an error rather than a silent no-op because the caller is about to
// dispatch an operation-phase request: on a connection left uninitialized that
// request would carry no negotiated revision and no session, and would reach
// the peer before `notifications/initialized`. The caller must refuse; the next
// one runs a fresh handshake.
var ErrConnectionInvalidated = errors.New("MCP connection was invalidated during initialization")

// EnsureInitialized performs the legacy handshake once: handshake sends
// `initialize` and returns the revision it negotiated, then announce sends the
// `initialized` notification.
func (c *Connection) EnsureInitialized(
	ctx context.Context,
	handshake func() (string, error),
	announce func() error,
) error {
	return c.EnsureNegotiated(ctx, func() (ProtocolEra, string, error) {
		version, err := handshake()
		if err != nil {
			return EraUnknown, "", err
		}
		return EraLegacy, version, nil
	}, announce)
}

// EnsureNegotiated performs protocol-era negotiation once under the connection
// gate and generation fence.
//
// For EraModern (2026-07-28), there is no initialize/initialized handshake:
// once negotiate returns (EraModern, version, nil), the connection becomes
// Ready immediately with no session ID.
//
// For EraLegacy (2025-11-25), the negotiated revision is published before
// announceLegacy runs, because the notification itself has to carry it in a
// header — and the connection becomes Ready only once announceLegacy succeeds.
func (c *Connection) EnsureNegotiated(
	ctx context.Context,
	negotiate func() (ProtocolEra, string, error),
	announceLegacy func() error,
) error {
	if c.Ready() {
		return nil
	}
	gate := c.handshakeGate()
	select {
	case gate <- struct{}{}:
		defer func() { <-gate }()
	case <-ctx.Done():
		return ctx.Err()
	}
	if c.Ready() {
		return nil
	}

	c.mu.Lock()
	generation := c.generation
	c.mu.Unlock()

	era, version, err := negotiate()
	if err != nil {
		c.Invalidate()
		return err
	}
	if era == EraModern {
		if !c.publish(generation, func() {
			c.era = EraModern
			c.version = version
			c.sessionID = ""
			c.initialized = true
		}) {
			return c.discardStaleHandshake()
		}
		return nil
	}
	if !c.publish(generation, func() {
		c.era = EraLegacy
		c.version = version
	}) {
		return c.discardStaleHandshake()
	}

	if err := announceLegacy(); err != nil {
		if !c.current(generation) {
			return c.discardStaleHandshake()
		}
		c.Invalidate()
		return err
	}
	if !c.publish(generation, func() { c.initialized = true }) {
		return c.discardStaleHandshake()
	}
	return nil
}

// handshakeGate returns the one-slot channel that serializes handshakes,
// creating it on first use so the zero Connection needs no constructor.
func (c *Connection) handshakeGate() chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.gate == nil {
		c.gate = make(chan struct{}, 1)
	}
	return c.gate
}

// discardStaleHandshake wipes whatever a handshake left behind after it was
// invalidated, and names the failure.
//
// Declining to publish is not enough on its own: AdoptSession is called from
// inside the handshake, as the initialize response is decoded, and it writes
// unguarded — so an invalidation landing *before* that point is followed by a
// session id being written after the wipe. Left there, the next handshake's own
// initialize POST would carry a stale Mcp-Session-Id on a connection with no
// negotiated revision, which is the half-published state the generation guard
// exists to prevent. The handshake gate is still held here — EnsureInitialized
// releases it only on return — so no other handshake can be running and this
// cannot wipe a newer one's state.
func (c *Connection) discardStaleHandshake() error {
	c.Invalidate()
	return ErrConnectionInvalidated
}

// current reports whether the connection has not been invalidated since
// generation was taken. publish answers the same question, but has to hold mu
// across the check and the change; this is for the points that only need to
// know.
func (c *Connection) current(generation uint64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.generation == generation
}

// publish applies one state change only if the connection has not been
// invalidated since generation was taken, and reports whether it did. A stale
// handshake leaves the connection uninitialized rather than half-published; its
// own caller is told so with ErrConnectionInvalidated, and the next caller runs
// a fresh handshake.
func (c *Connection) publish(generation uint64, apply func()) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.generation != generation {
		return false
	}
	apply()
	return true
}

// CancelledMidRequest reports whether an in-flight request ended because its
// caller went away, and so should be announced to the peer with
// `notifications/cancelled`.
//
// It is shared rather than re-decided per call site because a request can end
// that way at two different points — the POST itself failing, and the response
// body failing partway through a stream the peer had already started — and
// covering only the first is a silent gap: a long-running tool call is exactly
// the case where the peer has already sent headers.
//
// `initialize` is excluded: the lifecycle specification forbids a client from
// cancelling it.
func CancelledMidRequest(ctx context.Context, method string) bool {
	return method != MethodInitialize && method != MethodServerDiscover && ctx != nil && ctx.Err() != nil
}

// SessionLost reports whether a response means the peer has terminated the
// session the request named. The transport gives HTTP 404 that specific
// meaning, but only for a request that actually carried a session id: a 404
// from a request without one is an ordinary not-found, not a lost session.
func SessionLost(response *http.Response) bool {
	return response != nil &&
		response.StatusCode == http.StatusNotFound &&
		response.Request != nil &&
		response.Request.Header.Get(SessionHeader) != ""
}
