package relaybridge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
)

const (
	maxAuditErrorMessageBytes = 512
)

// limitedResponseWriter captures an in-process HTTP response with a hard byte
// ceiling so an unexpectedly large local response never allocates unbounded
// memory or silently truncates into corrupt JSON.
type limitedResponseWriter struct {
	header      http.Header
	statusCode  int
	wroteHeader bool
	buf         bytes.Buffer
	maxBytes    int
	overflowed  bool
}

func newLimitedResponseWriter(maxBytes int) *limitedResponseWriter {
	return &limitedResponseWriter{
		header:     make(http.Header),
		statusCode: http.StatusOK,
		maxBytes:   maxBytes,
	}
}

func (w *limitedResponseWriter) Header() http.Header { return w.header }

func (w *limitedResponseWriter) WriteHeader(code int) {
	if w.wroteHeader {
		return
	}
	w.statusCode = code
	w.wroteHeader = true
}

func (w *limitedResponseWriter) Write(p []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	if w.overflowed {
		return len(p), nil
	}
	if w.buf.Len()+len(p) > w.maxBytes {
		w.overflowed = true
		w.buf.Reset()
		return len(p), nil
	}
	return w.buf.Write(p)
}

func (b *Bridge) handleReceivedMessage(ctx context.Context, msg blindrelay.ReceivedMessage) {
	now := b.now().UTC()
	peer, state := b.lookupPeerState(msg.SenderID, now)
	switch state {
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
		b.recordAudit(ctx, "blind_relay.envelope.rejected", "unknown", map[string]any{
			"method": "envelope",
			"status": "rejected",
			"reason": "unknown_sender",
		})
		return
	}

	// Re-verify envelope expiry immediately before local dispatch so a message
	// whose caller already timed out never executes late.
	if msg.ExpiresAtUnix > 0 && now.Unix() > msg.ExpiresAtUnix {
		b.recordAudit(ctx, "blind_relay.envelope.rejected", peer.Public.ID, map[string]any{
			"method": "envelope",
			"status": "rejected",
			"reason": "envelope_expired",
		})
		return
	}

	env, err := blindrelay.DecodeTunnelEnvelope(msg.Plaintext, b.maxPayloadBytes)
	if err != nil {
		reason := classifyTunnelError(err)
		b.recordAudit(ctx, "blind_relay.envelope.rejected", peer.Public.ID, map[string]any{
			"method": "envelope",
			"status": "rejected",
			"reason": reason,
		})
		if reqID, target, ok := extractPartialRequestIdentity(msg.Plaintext); ok {
			b.sendErrorResponse(ctx, peer.Public, reqID, target, httpStatusForReject(err), grpcCodeForReject(err), reason)
		}
		return
	}
	if env.Kind != blindrelay.TunnelKindRequest || env.Request == nil {
		b.recordAudit(ctx, "blind_relay.envelope.rejected", peer.Public.ID, map[string]any{
			"method": "envelope",
			"status": "rejected",
			"reason": "unexpected_envelope_kind",
		})
		return
	}
	req := env.Request

	if !peer.AllowsTarget(req.Target) {
		b.recordAudit(ctx, "blind_relay.envelope.rejected", peer.Public.ID, map[string]any{
			"method": req.Target,
			"status": "rejected",
			"reason": "peer_target_not_allowed",
		})
		if req.Target != blindrelay.TunnelTargetWebhook {
			b.sendErrorResponse(ctx, peer.Public, req.RequestID, req.Target, http.StatusForbidden, codes.PermissionDenied, "peer_target_not_allowed")
		}
		return
	}

	reqCtx, cancel := context.WithTimeout(ctx, b.requestTimeout)
	defer cancel()

	var resp blindrelay.TunnelResponse
	switch req.Target {
	case blindrelay.TunnelTargetMCP:
		resp = b.dispatchHTTP(reqCtx, peer.Public.ID, req, b.mcpHandler)
	case blindrelay.TunnelTargetA2A:
		resp = b.dispatchHTTP(reqCtx, peer.Public.ID, req, b.a2aHandler)
	case blindrelay.TunnelTargetGRPC:
		resp = b.dispatchGRPC(reqCtx, peer.Public.ID, req)
	case blindrelay.TunnelTargetWebhook:
		// CHN-RELAY-001 webhook-ingress envelopes are one-way fire-and-forget
		// deliveries; process in-process through ChannelService without
		// enqueuing a response envelope back onto the relay. Retry transient
		// 503 responses (e.g., locked/migrating DB) until envelope expiry.
		b.dispatchWebhook(ctx, peer.Public.ID, req, msg.ExpiresAtUnix)
		return
	default:
		b.recordAudit(ctx, "blind_relay.envelope.rejected", peer.Public.ID, map[string]any{
			"method": "unknown",
			"status": "rejected",
			"reason": "unsupported_target",
		})
		return
	}

	encoded, err := blindrelay.EncodeTunnelResponse(resp, b.maxPayloadBytes)
	if err != nil {
		reason := classifyTunnelError(err)
		b.recordAudit(ctx, "blind_relay.envelope.rejected", peer.Public.ID, map[string]any{
			"method": req.Target,
			"status": "rejected",
			"reason": reason,
		})
		b.sendErrorResponse(ctx, peer.Public, req.RequestID, req.Target, http.StatusBadGateway, codes.ResourceExhausted, "response_too_large")
		return
	}

	sendCtx, sendCancel := context.WithTimeout(ctx, b.sendTimeout)
	defer sendCancel()
	if _, err := b.client.Send(sendCtx, peer.Public, encoded, b.envelopeTTL); err != nil {
		b.handleRelayError(ctx, err, peer.Public.ID)
	}
}

func isWebhookRequestEnvelope(plaintext []byte) bool {
	var peek struct {
		Kind    string `json:"kind"`
		Request *struct {
			Target string `json:"target"`
		} `json:"request"`
	}
	if err := json.Unmarshal(plaintext, &peek); err != nil {
		return false
	}
	return peek.Kind == blindrelay.TunnelKindRequest &&
		peek.Request != nil &&
		peek.Request.Target == blindrelay.TunnelTargetWebhook
}

func (b *Bridge) dispatchWebhook(ctx context.Context, senderID string, req *blindrelay.TunnelRequest, expiresAtUnix int64) {
	if b.webhookHandler == nil {
		b.recordAudit(ctx, "blind_relay.envelope.rejected", senderID, map[string]any{
			"method": req.Target,
			"status": "rejected",
			"reason": "target_disabled",
		})
		return
	}

	delay := b.webhookRetryDelay
	if delay <= 0 {
		delay = defaultWebhookRetryDelay
	}
	for {
		attemptCtx, cancel := context.WithTimeout(ctx, b.requestTimeout)
		resp := b.dispatchHTTP(attemptCtx, senderID, req, b.webhookHandler)
		cancel()

		if resp.StatusCode != http.StatusServiceUnavailable {
			if resp.StatusCode >= 400 && resp.ErrorCode == "" {
				b.recordAudit(ctx, "blind_relay.envelope.rejected", senderID, map[string]any{
					"method": req.Target,
					"status": "rejected",
					"reason": fmt.Sprintf("webhook_http_%d", resp.StatusCode),
				})
			}
			return
		}

		now := b.now().UTC()
		if expiresAtUnix > 0 && now.Unix() >= expiresAtUnix {
			b.recordAudit(ctx, "blind_relay.envelope.rejected", senderID, map[string]any{
				"method": req.Target,
				"status": "rejected",
				"reason": "webhook_retry_expired",
			})
			return
		}
		wait := delay
		if expiresAtUnix > 0 {
			if rem := time.Unix(expiresAtUnix, 0).UTC().Sub(now); rem > 0 && rem < wait {
				wait = rem
			}
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		if delay < maxWebhookRetryDelay {
			delay *= 2
			if delay > maxWebhookRetryDelay {
				delay = maxWebhookRetryDelay
			}
		}
	}
}

func (b *Bridge) dispatchHTTP(ctx context.Context, senderID string, req *blindrelay.TunnelRequest, handler http.Handler) blindrelay.TunnelResponse {
	if handler == nil {
		b.recordAudit(ctx, "blind_relay.envelope.rejected", senderID, map[string]any{
			"method": req.Target,
			"status": "rejected",
			"reason": "target_disabled",
		})
		return blindrelay.TunnelResponse{
			RequestID:  req.RequestID,
			Target:     req.Target,
			StatusCode: http.StatusServiceUnavailable,
			ErrorCode:  "target_disabled",
			Headers:    map[string][]string{"Content-Type": {"application/json"}},
			Body:       []byte(`{"error":"target_disabled"}`),
		}
	}

	httpReq, err := http.NewRequestWithContext(ctx, req.Method, "http://turing.local"+req.Path, bytes.NewReader(req.Body))
	if err != nil {
		b.recordAudit(ctx, "blind_relay.envelope.rejected", senderID, map[string]any{
			"method": req.Target,
			"status": "rejected",
			"reason": "invalid_http_request",
		})
		return blindrelay.TunnelResponse{
			RequestID:  req.RequestID,
			Target:     req.Target,
			StatusCode: http.StatusBadRequest,
			ErrorCode:  "invalid_http_request",
		}
	}
	httpReq.ContentLength = int64(len(req.Body))
	httpReq.RemoteAddr = "blind-relay:" + senderID

	rawHeaders := make(http.Header, len(req.Headers))
	for name, vals := range req.Headers {
		for _, v := range vals {
			rawHeaders.Add(name, v)
		}
	}
	for name, vals := range blindrelay.FilterTunnelRequestHeaders(req.Target, rawHeaders) {
		for _, v := range vals {
			httpReq.Header.Add(name, v)
		}
	}

	maxBody := blindrelay.MaxTunnelBodyBytes(b.maxPayloadBytes)
	rec := newLimitedResponseWriter(maxBody)
	panicked := false
	func() {
		defer func() {
			if recover() != nil {
				panicked = true
			}
		}()
		handler.ServeHTTP(rec, httpReq)
	}()
	if panicked {
		log.Printf("blind-relay local %s handler panicked (recovered)", req.Target)
		b.recordAudit(ctx, "blind_relay.envelope.rejected", senderID, map[string]any{
			"method": req.Target,
			"status": "rejected",
			"reason": "handler_panic",
		})
		return blindrelay.TunnelResponse{
			RequestID:  req.RequestID,
			Target:     req.Target,
			StatusCode: http.StatusInternalServerError,
			ErrorCode:  "handler_panic",
			Headers:    map[string][]string{"Content-Type": {"application/json"}},
			Body:       []byte(`{"error":"handler_panic"}`),
		}
	}

	if rec.overflowed {
		b.recordAudit(ctx, "blind_relay.envelope.rejected", senderID, map[string]any{
			"method": req.Target,
			"status": "rejected",
			"reason": "response_too_large",
		})
		return blindrelay.TunnelResponse{
			RequestID:  req.RequestID,
			Target:     req.Target,
			StatusCode: http.StatusBadGateway,
			ErrorCode:  "response_too_large",
			Headers:    map[string][]string{"Content-Type": {"application/json"}},
			Body:       []byte(`{"error":"response_too_large"}`),
		}
	}

	return blindrelay.TunnelResponse{
		RequestID:  req.RequestID,
		Target:     req.Target,
		StatusCode: rec.statusCode,
		Headers:    blindrelay.FilterTunnelResponseHeaders(req.Target, rec.Header()),
		Body:       append([]byte(nil), rec.buf.Bytes()...),
	}
}

func (b *Bridge) dispatchGRPC(ctx context.Context, senderID string, req *blindrelay.TunnelRequest) blindrelay.TunnelResponse {
	if b.grpcDispatcher == nil {
		b.recordAudit(ctx, "blind_relay.envelope.rejected", senderID, map[string]any{
			"method": req.Target,
			"status": "rejected",
			"reason": "target_disabled",
		})
		return blindrelay.TunnelResponse{
			RequestID:   req.RequestID,
			Target:      req.Target,
			GRPCCode:    uint32(codes.Unavailable),
			GRPCMessage: "blind relay gRPC bridge is not enabled",
			ErrorCode:   "target_disabled",
		}
	}

	rawHeaders := make(http.Header, len(req.Headers))
	for name, vals := range req.Headers {
		for _, v := range vals {
			rawHeaders.Add(name, v)
		}
	}
	md := metadata.New(nil)
	for name, vals := range blindrelay.FilterTunnelRequestHeaders(blindrelay.TunnelTargetGRPC, rawHeaders) {
		key := strings.ToLower(name)
		for _, v := range vals {
			md.Append(key, v)
		}
	}

	respBytes, code, msg, err := b.grpcDispatcher.InvokeUnary(ctx, req.Method, req.Body, md)
	if errors.Is(err, ErrGRPCMethodNotAllowed) {
		b.recordAudit(ctx, "blind_relay.envelope.rejected", senderID, map[string]any{
			"method": req.Method,
			"status": "rejected",
			"reason": "grpc_method_not_allowed",
		})
		return blindrelay.TunnelResponse{
			RequestID:   req.RequestID,
			Target:      req.Target,
			GRPCCode:    uint32(codes.PermissionDenied),
			GRPCMessage: "method is not an allowed unary public RPC",
			ErrorCode:   "grpc_method_not_allowed",
		}
	}
	if err != nil {
		return blindrelay.TunnelResponse{
			RequestID:   req.RequestID,
			Target:      req.Target,
			GRPCCode:    uint32(codes.Unavailable),
			GRPCMessage: "gRPC bridge unavailable",
			ErrorCode:   "grpc_dispatch_failed",
		}
	}

	maxBody := blindrelay.MaxTunnelBodyBytes(b.maxPayloadBytes)
	if len(respBytes) > maxBody {
		b.recordAudit(ctx, "blind_relay.envelope.rejected", senderID, map[string]any{
			"method": req.Method,
			"status": "rejected",
			"reason": "response_too_large",
		})
		return blindrelay.TunnelResponse{
			RequestID:   req.RequestID,
			Target:      req.Target,
			GRPCCode:    uint32(codes.ResourceExhausted),
			GRPCMessage: "response exceeds blind relay payload limit",
			ErrorCode:   "response_too_large",
		}
	}

	return blindrelay.TunnelResponse{
		RequestID:   req.RequestID,
		Target:      req.Target,
		GRPCCode:    uint32(code),
		GRPCMessage: sanitizeGRPCMessage(msg),
		Body:        respBytes,
	}
}

func (b *Bridge) sendErrorResponse(ctx context.Context, recipient blindrelay.PublicIdentity, requestID, target string, statusCode int, grpcCode codes.Code, errorCode string) {
	if !blindrelay.ValidTunnelTarget(target) {
		return
	}
	resp := blindrelay.TunnelResponse{
		RequestID: requestID,
		Target:    target,
		ErrorCode: errorCode,
	}
	if target == blindrelay.TunnelTargetGRPC {
		resp.GRPCCode = uint32(grpcCode)
		resp.GRPCMessage = errorCode
	} else {
		resp.StatusCode = statusCode
		resp.Headers = map[string][]string{"Content-Type": {"application/json"}}
		resp.Body = []byte(`{"error":"` + errorCode + `"}`)
	}
	encoded, err := blindrelay.EncodeTunnelResponse(resp, b.maxPayloadBytes)
	if err != nil {
		return
	}
	sendCtx, cancel := context.WithTimeout(ctx, b.sendTimeout)
	defer cancel()
	if _, err := b.client.Send(sendCtx, recipient, encoded, b.envelopeTTL); err != nil {
		b.handleRelayError(ctx, err, recipient.ID)
	}
}

func extractPartialRequestIdentity(plaintext []byte) (requestID, target string, ok bool) {
	var partial struct {
		Request *struct {
			RequestID string `json:"request_id"`
			Target    string `json:"target"`
		} `json:"request"`
	}
	if err := json.Unmarshal(plaintext, &partial); err != nil || partial.Request == nil {
		return "", "", false
	}
	if partial.Request.RequestID == "" || !blindrelay.ValidTunnelTarget(partial.Request.Target) {
		return "", "", false
	}
	probe := blindrelay.TunnelResponse{
		RequestID:  partial.Request.RequestID,
		Target:     partial.Request.Target,
		StatusCode: http.StatusBadRequest,
	}
	if err := blindrelay.ValidateTunnelResponse(&probe, 0); err != nil {
		return "", "", false
	}
	return partial.Request.RequestID, partial.Request.Target, true
}

func classifyTunnelError(err error) string {
	switch {
	case errors.Is(err, blindrelay.ErrTunnelRouteForbidden):
		return "route_not_allowed"
	case errors.Is(err, blindrelay.ErrTunnelPayloadLimit):
		return "payload_too_large"
	case errors.Is(err, blindrelay.ErrInvalidTunnelMessage):
		return "invalid_tunnel_message"
	case errors.Is(err, blindrelay.ErrEnvelopeSenderMatch):
		return "unknown_sender"
	case errors.Is(err, blindrelay.ErrEnvelopeSignature):
		return "invalid_signature"
	case errors.Is(err, blindrelay.ErrEnvelopeDecrypt):
		return "decrypt_failed"
	case errors.Is(err, blindrelay.ErrEnvelopeExpired):
		return "envelope_expired"
	case errors.Is(err, blindrelay.ErrEnvelopeReplayed):
		return "envelope_replayed"
	case errors.Is(err, blindrelay.ErrReplayCapacity):
		return "replay_capacity"
	default:
		return "envelope_rejected"
	}
}

func httpStatusForReject(err error) int {
	switch {
	case errors.Is(err, blindrelay.ErrTunnelRouteForbidden):
		return http.StatusForbidden
	case errors.Is(err, blindrelay.ErrTunnelPayloadLimit):
		return http.StatusRequestEntityTooLarge
	default:
		return http.StatusBadRequest
	}
}

func grpcCodeForReject(err error) codes.Code {
	switch {
	case errors.Is(err, blindrelay.ErrTunnelRouteForbidden):
		return codes.PermissionDenied
	case errors.Is(err, blindrelay.ErrTunnelPayloadLimit):
		return codes.ResourceExhausted
	default:
		return codes.InvalidArgument
	}
}

func sanitizeGRPCMessage(msg string) string {
	var b strings.Builder
	b.Grow(min(len(msg), maxAuditErrorMessageBytes))
	for _, r := range msg {
		if r == 0 || r < 0x20 || r == 0x7f {
			continue
		}
		if b.Len()+utf8.RuneLen(r) > maxAuditErrorMessageBytes {
			break
		}
		b.WriteRune(r)
	}
	return b.String()
}
