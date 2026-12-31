package main

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
)

const (
	defaultEdgeListenAddr     = "127.0.0.1:3005"
	defaultEdgeRequestTimeout = 30 * time.Second
	minEdgeRequestTimeout     = 1 * time.Second
	maxEdgeRequestTimeout     = 120 * time.Second
	defaultEdgePollInterval   = 100 * time.Millisecond
	minEdgePollInterval       = 25 * time.Millisecond
	maxEdgePollInterval       = 5 * time.Second
	defaultEdgeIdlePoll       = 2 * time.Second
	maxEdgeIdlePoll           = 5 * time.Second
	defaultEdgeEnvelopeTTL    = 60 * time.Second
	minEdgeEnvelopeTTL        = 5 * time.Second
	defaultEdgeMaxInflight    = 32
	maxEdgeMaxInflight        = 256
	edgeSendTimeout           = 15 * time.Second
)

type edgeProxy struct {
	client          *blindrelay.Client
	hubPub          blindrelay.PublicIdentity
	targetMode      string
	requestTimeout  time.Duration
	pollInterval    time.Duration
	idlePoll        time.Duration
	envelopeTTL     time.Duration
	maxPayloadBytes int
	maxBodyBytes    int
	inflight        chan struct{}
	wakePoller      chan struct{}

	pendingMu sync.Mutex
	pending   map[string]chan blindrelay.TunnelResponse
}

func newEdgeProxy(
	client *blindrelay.Client,
	hubPub blindrelay.PublicIdentity,
	targetMode string,
	requestTimeout, pollInterval, envelopeTTL time.Duration,
	maxPayloadBytes, maxInflight int,
) *edgeProxy {
	idlePoll := pollInterval * 10
	if idlePoll < defaultEdgeIdlePoll {
		idlePoll = defaultEdgeIdlePoll
	}
	if idlePoll > maxEdgeIdlePoll {
		idlePoll = maxEdgeIdlePoll
	}
	return &edgeProxy{
		client:          client,
		hubPub:          hubPub,
		targetMode:      targetMode,
		requestTimeout:  requestTimeout,
		pollInterval:    pollInterval,
		idlePoll:        idlePoll,
		envelopeTTL:     envelopeTTL,
		maxPayloadBytes: maxPayloadBytes,
		maxBodyBytes:    blindrelay.MaxTunnelBodyBytes(maxPayloadBytes),
		inflight:        make(chan struct{}, maxInflight),
		wakePoller:      make(chan struct{}, 1),
		pending:         make(map[string]chan blindrelay.TunnelResponse),
	}
}

func (p *edgeProxy) hasPending() bool {
	p.pendingMu.Lock()
	defer p.pendingMu.Unlock()
	return len(p.pending) > 0
}

func (p *edgeProxy) notifyPoller() {
	select {
	case p.wakePoller <- struct{}{}:
	default:
	}
}

func (p *edgeProxy) runPoller(ctx context.Context) {
	allowed := map[string]blindrelay.PublicIdentity{
		p.hubPub.ID: p.hubPub,
	}
	for {
		if ctx.Err() != nil {
			return
		}
		msgs, err := p.client.Receive(ctx, allowed, 16)
		for _, m := range msgs {
			p.deliverResponse(m)
		}
		wait := p.idlePoll
		if p.hasPending() {
			wait = p.pollInterval
		}
		if err != nil {
			st := p.client.Status()
			if st.CurrentBackoff > wait {
				wait = st.CurrentBackoff
			}
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-p.wakePoller:
			timer.Stop()
		case <-timer.C:
		}
	}
}

func (p *edgeProxy) deliverResponse(msg blindrelay.ReceivedMessage) {
	env, err := blindrelay.DecodeTunnelEnvelope(msg.Plaintext, p.maxPayloadBytes)
	if err != nil || env.Kind != blindrelay.TunnelKindResponse || env.Response == nil {
		return
	}
	resp := *env.Response
	p.pendingMu.Lock()
	ch, ok := p.pending[resp.RequestID]
	if ok {
		delete(p.pending, resp.RequestID)
	}
	p.pendingMu.Unlock()
	if ok {
		select {
		case ch <- resp:
		default:
		}
	}
}

func (p *edgeProxy) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")

		if r.URL.Path == "/healthz" {
			p.handleHealthz(w, r)
			return
		}

		rawTarget := r.URL.RequestURI()
		target, err := blindrelay.ResolveEdgeTarget(p.targetMode, r.Method, rawTarget)
		if err != nil {
			writeEdgeJSON(w, http.StatusNotFound, map[string]string{
				"error":   "route_not_allowed",
				"message": "route or method is not permitted by this edge proxy",
			})
			return
		}

		select {
		case p.inflight <- struct{}{}:
			defer func() { <-p.inflight }()
		default:
			writeEdgeJSON(w, http.StatusServiceUnavailable, map[string]string{
				"error":   "edge_busy",
				"message": "edge proxy in-flight request limit reached",
			})
			return
		}

		if r.ContentLength > int64(p.maxBodyBytes) {
			writeEdgeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{
				"error":   "payload_too_large",
				"message": "request body exceeds blind relay envelope limit",
			})
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, int64(p.maxBodyBytes)+1))
		if err != nil {
			writeEdgeJSON(w, http.StatusBadRequest, map[string]string{
				"error":   "read_failed",
				"message": "could not read request body",
			})
			return
		}
		if len(body) > p.maxBodyBytes {
			writeEdgeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{
				"error":   "payload_too_large",
				"message": "request body exceeds blind relay envelope limit",
			})
			return
		}

		reqID, err := newEdgeRequestID()
		if err != nil {
			writeEdgeJSON(w, http.StatusInternalServerError, map[string]string{
				"error":   "internal_error",
				"message": "failed to allocate request id",
			})
			return
		}

		tunnelReq := blindrelay.TunnelRequest{
			RequestID: reqID,
			Target:    target,
			Method:    r.Method,
			Path:      rawTarget,
			Headers:   blindrelay.FilterTunnelRequestHeaders(target, r.Header),
			Body:      body,
		}
		encoded, err := blindrelay.EncodeTunnelRequest(tunnelReq, p.maxPayloadBytes)
		if err != nil {
			status := http.StatusBadRequest
			code := "invalid_request"
			if errors.Is(err, blindrelay.ErrTunnelPayloadLimit) {
				status = http.StatusRequestEntityTooLarge
				code = "payload_too_large"
			}
			writeEdgeJSON(w, status, map[string]string{
				"error":   code,
				"message": "request could not be encoded within blind relay envelope bounds",
			})
			return
		}

		waitCh := make(chan blindrelay.TunnelResponse, 1)
		p.pendingMu.Lock()
		p.pending[reqID] = waitCh
		p.pendingMu.Unlock()
		defer func() {
			p.pendingMu.Lock()
			delete(p.pending, reqID)
			p.pendingMu.Unlock()
		}()

		reqCtx, cancel := context.WithTimeout(r.Context(), p.requestTimeout)
		defer cancel()

		// Cap the request envelope TTL to the remaining request timeout so a
		// timed-out caller (504) cannot have its request executed late by the
		// home hub after a retry.
		sendTTL := p.envelopeTTL
		if deadline, ok := reqCtx.Deadline(); ok {
			if rem := time.Until(deadline); rem > 0 && rem < sendTTL {
				sendTTL = rem
			}
		}
		if sendTTL < time.Second {
			sendTTL = time.Second
		}

		sendCtx, sendCancel := context.WithTimeout(reqCtx, edgeSendTimeout)
		_, sendErr := p.client.Send(sendCtx, p.hubPub, encoded, sendTTL)
		sendCancel()
		if sendErr != nil {
			var httpErr *blindrelay.RelayHTTPError
			if errors.As(sendErr, &httpErr) && (httpErr.Code == "actor_revoked" || httpErr.Code == "actor_expired") {
				writeEdgeJSON(w, http.StatusServiceUnavailable, map[string]string{
					"error":   "relay_peer_revoked",
					"message": "edge proxy credential is revoked or expired on the blind relay",
				})
				return
			}
			writeEdgeJSON(w, http.StatusBadGateway, map[string]string{
				"error":   "relay_unavailable",
				"message": "could not forward encrypted request to blind relay",
			})
			return
		}
		p.notifyPoller()

		select {
		case resp := <-waitCh:
			if resp.Target != target || resp.RequestID != reqID {
				writeEdgeJSON(w, http.StatusBadGateway, map[string]string{
					"error":   "invalid_hub_response",
					"message": "hub returned mismatched tunnel response",
				})
				return
			}
			rawRespHeaders := make(http.Header, len(resp.Headers))
			for name, vals := range resp.Headers {
				for _, v := range vals {
					rawRespHeaders.Add(name, v)
				}
			}
			for name, vals := range blindrelay.FilterTunnelResponseHeaders(target, rawRespHeaders) {
				for _, v := range vals {
					w.Header().Add(name, v)
				}
			}
			w.WriteHeader(resp.StatusCode)
			_, _ = w.Write(resp.Body)
		case <-reqCtx.Done():
			if errors.Is(r.Context().Err(), context.Canceled) {
				return
			}
			writeEdgeJSON(w, http.StatusGatewayTimeout, map[string]string{
				"error":   "hub_timeout",
				"message": "home hub did not respond within the configured timeout",
			})
		}
	})
}

func (p *edgeProxy) handleHealthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeEdgeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	st := p.client.Status()
	code := http.StatusServiceUnavailable
	statusText := "degraded"
	switch st.State {
	case blindrelay.StateConnected:
		code = http.StatusOK
		statusText = "ok"
	case blindrelay.StateUnknown:
		statusText = "starting"
	}
	writeEdgeJSON(w, code, map[string]any{
		"status":      statusText,
		"relay_state": string(st.State),
		"target":      p.targetMode,
	})
}

func runEdgeProxy(ctx context.Context, args []string, stdout, stderr io.Writer, onListen func(net.Addr)) int {
	fs := flag.NewFlagSet("edge-proxy", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		listenAddr            string
		relayURL              string
		peerKeyFile           string
		hubPubFile            string
		targetMode            string
		tlsCertFile           string
		tlsKeyFile            string
		allowInsecureHTTP     bool
		allowInsecureLoopback bool
		requestTimeout        time.Duration
		pollInterval          time.Duration
		envelopeTTL           time.Duration
		maxPayloadBytes       int
		maxInflight           int
	)

	fs.StringVar(&listenAddr, "listen", envOrDefault("TURING_EDGE_PROXY_LISTEN", defaultEdgeListenAddr), "listen address (default 127.0.0.1:3005)")
	fs.StringVar(&relayURL, "relay", os.Getenv("TURING_RELAY_URL"), "blind relay base URL (https://...)")
	fs.StringVar(&peerKeyFile, "peer-key-file", os.Getenv("TURING_EDGE_PEER_KEY_FILE"), "path to this edge proxy peer's private Ed25519+X25519 identity JSON")
	fs.StringVar(&hubPubFile, "hub-pub-file", os.Getenv("TURING_EDGE_HUB_PUB_FILE"), "path to the home hub's public-only Ed25519+X25519 identity JSON")
	fs.StringVar(&targetMode, "target", envOrDefault("TURING_EDGE_TARGET", blindrelay.TunnelTargetMCP), "allowed forwarded surface: mcp, a2a, or both")
	fs.StringVar(&tlsCertFile, "tls-cert", os.Getenv("TURING_EDGE_TLS_CERT_FILE"), "PEM server TLS certificate path")
	fs.StringVar(&tlsKeyFile, "tls-key", os.Getenv("TURING_EDGE_TLS_KEY_FILE"), "PEM server TLS private key path")
	fs.BoolVar(&allowInsecureHTTP, "allow-insecure-http", false, "permit plaintext HTTP on non-loopback addresses (only behind a TLS-terminating reverse proxy)")
	fs.BoolVar(&allowInsecureLoopback, "allow-insecure-loopback", false, "allow http:// only for loopback relay addresses (testing)")
	fs.DurationVar(&requestTimeout, "request-timeout", defaultEdgeRequestTimeout, "maximum end-to-end request timeout waiting for the home hub (1s..120s)")
	fs.DurationVar(&pollInterval, "poll-interval", defaultEdgePollInterval, "response poll interval against the blind relay (25ms..5s)")
	fs.DurationVar(&envelopeTTL, "envelope-ttl", defaultEdgeEnvelopeTTL, "encrypted request envelope TTL (5s..5m)")
	fs.IntVar(&maxPayloadBytes, "max-payload-bytes", blindrelay.DefaultMaxPayloadBytes, fmt.Sprintf("maximum ciphertext bytes per envelope (%d..%d)", blindrelay.MinTunnelPayloadBytes, blindrelay.HardMaxPayloadBytes))
	fs.IntVar(&maxInflight, "max-inflight", defaultEdgeMaxInflight, "maximum concurrent in-flight requests (1..256)")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "turing-relay edge-proxy: unexpected arguments: %v\n", fs.Args())
		return 2
	}

	targetMode = strings.ToLower(strings.TrimSpace(targetMode))
	if targetMode != blindrelay.TunnelTargetMCP && targetMode != blindrelay.TunnelTargetA2A && targetMode != blindrelay.EdgeTargetBoth {
		_, _ = fmt.Fprintf(stderr, "turing-relay edge-proxy: --target must be mcp, a2a, or both\n")
		return 2
	}
	if strings.TrimSpace(relayURL) == "" {
		_, _ = fmt.Fprintln(stderr, "turing-relay edge-proxy: --relay is required")
		return 2
	}
	if strings.TrimSpace(peerKeyFile) == "" {
		_, _ = fmt.Fprintln(stderr, "turing-relay edge-proxy: --peer-key-file is required")
		return 2
	}
	if strings.TrimSpace(hubPubFile) == "" {
		_, _ = fmt.Fprintln(stderr, "turing-relay edge-proxy: --hub-pub-file is required")
		return 2
	}
	if requestTimeout < minEdgeRequestTimeout || requestTimeout > maxEdgeRequestTimeout {
		_, _ = fmt.Fprintf(stderr, "turing-relay edge-proxy: --request-timeout must be between %s and %s\n", minEdgeRequestTimeout, maxEdgeRequestTimeout)
		return 2
	}
	if pollInterval < minEdgePollInterval || pollInterval > maxEdgePollInterval {
		_, _ = fmt.Fprintf(stderr, "turing-relay edge-proxy: --poll-interval must be between %s and %s\n", minEdgePollInterval, maxEdgePollInterval)
		return 2
	}
	if envelopeTTL < minEdgeEnvelopeTTL || envelopeTTL > blindrelay.DefaultMaxEnvelopeTTL {
		_, _ = fmt.Fprintf(stderr, "turing-relay edge-proxy: --envelope-ttl must be between %s and %s\n", minEdgeEnvelopeTTL, blindrelay.DefaultMaxEnvelopeTTL)
		return 2
	}
	if maxPayloadBytes < blindrelay.MinTunnelPayloadBytes || maxPayloadBytes > blindrelay.HardMaxPayloadBytes {
		_, _ = fmt.Fprintf(stderr, "turing-relay edge-proxy: --max-payload-bytes must be between %d and %d\n", blindrelay.MinTunnelPayloadBytes, blindrelay.HardMaxPayloadBytes)
		return 2
	}
	if maxInflight < 1 || maxInflight > maxEdgeMaxInflight {
		_, _ = fmt.Fprintf(stderr, "turing-relay edge-proxy: --max-inflight must be between 1 and %d\n", maxEdgeMaxInflight)
		return 2
	}

	hasCert := strings.TrimSpace(tlsCertFile) != ""
	hasKey := strings.TrimSpace(tlsKeyFile) != ""
	if hasCert != hasKey {
		_, _ = fmt.Fprintln(stderr, "turing-relay edge-proxy: --tls-cert and --tls-key must be configured together")
		return 2
	}
	host, _, err := net.SplitHostPort(listenAddr)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay edge-proxy: invalid --listen address %q: %v\n", listenAddr, err)
		return 2
	}
	if !hasCert && !isLoopbackListenHost(host) && !allowInsecureHTTP {
		_, _ = fmt.Fprintf(stderr, "turing-relay edge-proxy: refusing plaintext HTTP on non-loopback address %q without --tls-cert/--tls-key (or explicit --allow-insecure-http behind a TLS proxy)\n", listenAddr)
		return 2
	}

	peerID, err := blindrelay.LoadIdentityFile(peerKeyFile)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay edge-proxy: --peer-key-file: %v\n", err)
		return 2
	}
	hubPub, err := blindrelay.LoadPublicIdentityFile(hubPubFile)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay edge-proxy: --hub-pub-file: %v\n", err)
		return 2
	}
	if peerID.ID == hubPub.ID || peerID.SignPub.Equal(hubPub.SignPub) || peerID.BoxPub.Equal(hubPub.BoxPub) {
		_, _ = fmt.Fprintln(stderr, "turing-relay edge-proxy: peer identity and hub public identity must be distinct")
		return 2
	}

	relayHTTPClient := blindrelay.NewHardenedHTTPClient(20 * time.Second)
	client, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relayURL,
		Identity:              peerID,
		HTTPClient:            relayHTTPClient,
		AllowInsecureLoopback: allowInsecureLoopback,
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay edge-proxy: %v\n", err)
		return 2
	}

	proxy := newEdgeProxy(client, hubPub, targetMode, requestTimeout, pollInterval, envelopeTTL, maxPayloadBytes, maxInflight)

	lis, err := net.Listen("tcp", listenAddr)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay edge-proxy: listen %s: %v\n", listenAddr, err)
		return 1
	}
	defer func() { _ = lis.Close() }()

	httpServer := &http.Server{
		Handler:           proxy.handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      requestTimeout + 5*time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    32 * 1024,
	}
	if hasCert {
		cert, err := tls.LoadX509KeyPair(tlsCertFile, tlsKeyFile)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "turing-relay edge-proxy: load TLS keypair: %v\n", err)
			return 2
		}
		httpServer.TLSConfig = &tls.Config{
			MinVersion:   tls.VersionTLS12,
			Certificates: []tls.Certificate{cert},
		}
		lis = tls.NewListener(lis, httpServer.TLSConfig)
	}

	pollerCtx, stopPoller := context.WithCancel(ctx)
	pollerDone := make(chan struct{})
	go func() {
		defer close(pollerDone)
		proxy.runPoller(pollerCtx)
	}()

	if onListen != nil {
		onListen(lis.Addr())
	}
	logger := log.New(stdout, "turing-relay edge-proxy: ", log.LstdFlags|log.LUTC)
	logger.Printf("listening on %s (tls=%v peer=%s hub=%s target=%s max_payload=%d timeout=%s)",
		lis.Addr().String(), hasCert, peerID.ID, hubPub.ID, targetMode, maxPayloadBytes, requestTimeout)

	errCh := make(chan error, 1)
	go func() {
		errCh <- httpServer.Serve(lis)
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
		stopPoller()
		<-pollerDone
		<-errCh
		return 0
	case serveErr := <-errCh:
		stopPoller()
		<-pollerDone
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			_, _ = fmt.Fprintf(stderr, "turing-relay edge-proxy: %v\n", serveErr)
			return 1
		}
		return 0
	}
}

func newEdgeRequestID() (string, error) {
	var raw [16]byte
	if _, err := io.ReadFull(rand.Reader, raw[:]); err != nil {
		return "", err
	}
	return "req_" + hex.EncodeToString(raw[:]), nil
}

func writeEdgeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}
