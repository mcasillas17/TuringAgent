package blindrelay

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
)

const (
	TunnelVersion = 1

	TunnelKindRequest  = "request"
	TunnelKindResponse = "response"

	TunnelTargetMCP     = "mcp"
	TunnelTargetA2A     = "a2a"
	TunnelTargetGRPC    = "grpc"
	TunnelTargetWebhook = "webhook"

	EdgeTargetBoth = "both"

	maxTunnelRequestIDBytes   = 128
	maxTunnelPathBytes        = 2048
	maxTunnelMethodBytes      = 128
	maxTunnelErrorCodeBytes   = 64
	maxTunnelGRPCMessageBytes = 1024
	maxTunnelHeaders          = 32
	maxTunnelHeaderValues     = 8
	maxTunnelHeaderNameBytes  = 128
	maxTunnelHeaderValueBytes = 4096

	aeadTagBytes = 16
	// tunnelEnvelopeOverheadBytes reserves headroom for JSON keys, request_id,
	// headers, and status metadata inside a single blind-relay envelope.
	tunnelEnvelopeOverheadBytes = 4096
	// MinTunnelPayloadBytes is the lowest usable per-envelope ciphertext ceiling
	// (16 KiB -> ~9 KiB raw inner body after JSON base64 + header headroom).
	MinTunnelPayloadBytes = 16 * 1024
)

var (
	ErrInvalidTunnelMessage = errors.New("invalid blind relay tunnel message")
	ErrTunnelRouteForbidden = errors.New("blind relay tunnel route is not permitted")
	ErrTunnelPayloadLimit   = errors.New("blind relay tunnel payload exceeds envelope byte budget")
)

// TunnelEnvelope is the versioned E2E-encrypted inner payload carried inside a
// blindrelay.Envelope between a paired remote peer (or edge proxy) and the home
// Turing orchestrator hub. The blind relay itself never decrypts this struct.
type TunnelEnvelope struct {
	Version  int             `json:"version"`
	Kind     string          `json:"kind"`
	Request  *TunnelRequest  `json:"request,omitempty"`
	Response *TunnelResponse `json:"response,omitempty"`
}

// TunnelRequest represents one bounded inner HTTP (MCP/A2A) or unary public
// gRPC request addressed to the home hub. Every auth credential and protocol
// header travels inside this E2E-encrypted frame and is re-verified by Turing's
// own handlers.
type TunnelRequest struct {
	RequestID string              `json:"request_id"`
	Target    string              `json:"target"`
	Method    string              `json:"method"`
	Path      string              `json:"path,omitempty"`
	Headers   map[string][]string `json:"headers,omitempty"`
	Body      []byte              `json:"body,omitempty"`
}

// TunnelResponse represents one bounded response sealed back to the peer that
// originated RequestID.
type TunnelResponse struct {
	RequestID   string              `json:"request_id"`
	Target      string              `json:"target"`
	StatusCode  int                 `json:"status_code,omitempty"`
	GRPCCode    uint32              `json:"grpc_code,omitempty"`
	GRPCMessage string              `json:"grpc_message,omitempty"`
	ErrorCode   string              `json:"error_code,omitempty"`
	Headers     map[string][]string `json:"headers,omitempty"`
	Body        []byte              `json:"body,omitempty"`
}

// PeerConfig is the JSON schema for one paired remote peer entry in the home
// hub's peers configuration file (TURING_BLIND_RELAY_PEERS_FILE).
type PeerConfig struct {
	ID             string   `json:"id"`
	Ed25519Public  string   `json:"ed25519_public"`
	X25519Public   string   `json:"x25519_public"`
	KeyFingerprint string   `json:"key_fingerprint,omitempty"`
	ExpiresAt      string   `json:"expires_at,omitempty"`
	Revoked        bool     `json:"revoked,omitempty"`
	AllowedTargets []string `json:"allowed_targets,omitempty"`
}

type peerBundleDocument struct {
	Peers []PeerConfig `json:"peers"`
}

// ParsedPeer is a validated paired remote peer loaded from PeerConfig.
type ParsedPeer struct {
	Public         PublicIdentity
	ExpiresAt      *time.Time
	Revoked        bool
	AllowedTargets []string
}

// AllowsTarget reports whether the peer is authorized to reach target.
// An empty AllowedTargets list permits any target enabled on the hub.
func (p ParsedPeer) AllowsTarget(target string) bool {
	if len(p.AllowedTargets) == 0 {
		return true
	}
	return slices.Contains(p.AllowedTargets, target)
}

// IsExpired reports whether p has an expiry timestamp at or before now.
func (p ParsedPeer) IsExpired(now time.Time) bool {
	if p.ExpiresAt == nil {
		return false
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	return !now.UTC().Before(*p.ExpiresAt)
}

// MaxTunnelPlaintextBytes returns the maximum JSON plaintext bytes that fit
// inside a relay envelope capped at maxRelayPayloadBytes ciphertext bytes.
func MaxTunnelPlaintextBytes(maxRelayPayloadBytes int) int {
	if maxRelayPayloadBytes <= 0 {
		maxRelayPayloadBytes = DefaultMaxPayloadBytes
	}
	if maxRelayPayloadBytes > HardMaxPayloadBytes {
		maxRelayPayloadBytes = HardMaxPayloadBytes
	}
	if maxRelayPayloadBytes <= aeadTagBytes {
		return 0
	}
	return maxRelayPayloadBytes - aeadTagBytes
}

// MaxTunnelBodyBytes returns a safe raw body cap (before base64 JSON expansion)
// that fits inside maxRelayPayloadBytes with envelope header overhead.
func MaxTunnelBodyBytes(maxRelayPayloadBytes int) int {
	pt := MaxTunnelPlaintextBytes(maxRelayPayloadBytes)
	if pt <= tunnelEnvelopeOverheadBytes {
		return 0
	}
	// JSON base64 expands 3 raw bytes into 4 encoded bytes.
	return ((pt - tunnelEnvelopeOverheadBytes) * 3) / 4
}

// ValidTunnelTarget reports whether target is one of the closed tunnel targets.
func ValidTunnelTarget(target string) bool {
	switch target {
	case TunnelTargetMCP, TunnelTargetA2A, TunnelTargetGRPC, TunnelTargetWebhook:
		return true
	default:
		return false
	}
}

// ParsePeersJSON validates a paired-peer bundle JSON document (either a JSON
// array of PeerConfig or `{"peers":[...]}`). When hub is non-nil, peer IDs and
// public keys are verified not to collide with the hub itself.
func ParsePeersJSON(raw []byte, hub *Identity) ([]ParsedPeer, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("%w: empty peers JSON", ErrInvalidIdentity)
	}
	var entries []PeerConfig
	if trimmed[0] == '[' {
		if err := decodeStrictJSON(trimmed, &entries); err != nil {
			return nil, fmt.Errorf("%w: malformed peers JSON array", ErrInvalidIdentity)
		}
	} else {
		var doc peerBundleDocument
		if err := decodeStrictJSON(trimmed, &doc); err != nil {
			return nil, fmt.Errorf("%w: malformed peers JSON document", ErrInvalidIdentity)
		}
		entries = doc.Peers
	}
	if len(entries) > DefaultMaxPeers {
		return nil, fmt.Errorf("%w: peer count %d exceeds maximum %d", ErrInvalidIdentity, len(entries), DefaultMaxPeers)
	}

	var hubID, hubSignHex, hubBoxHex string
	if hub != nil {
		if err := hub.validate(); err != nil {
			return nil, err
		}
		hubID = hub.ID
		hubSignHex = hex.EncodeToString(hub.SignPub)
		hubBoxHex = hex.EncodeToString(hub.BoxPub.Bytes())
	}

	seenIDs := make(map[string]struct{}, len(entries))
	seenSign := make(map[string]struct{}, len(entries))
	seenBox := make(map[string]struct{}, len(entries))
	out := make([]ParsedPeer, 0, len(entries))

	for i, entry := range entries {
		id := strings.TrimSpace(entry.ID)
		if err := validateActorID(id); err != nil {
			return nil, fmt.Errorf("peer[%d]: %w", i, err)
		}
		if id == hubID {
			return nil, fmt.Errorf("peer[%d] %q: %w: peer id cannot equal hub id", i, id, ErrInvalidIdentity)
		}
		if _, dup := seenIDs[id]; dup {
			return nil, fmt.Errorf("peer[%d] %q: %w: duplicate peer id", i, id, ErrInvalidIdentity)
		}
		signPub, err := ParseEd25519PublicKey(entry.Ed25519Public)
		if err != nil {
			return nil, fmt.Errorf("peer[%d] %q: %w", i, id, err)
		}
		boxPub, err := ParseX25519PublicKey(entry.X25519Public)
		if err != nil {
			return nil, fmt.Errorf("peer[%d] %q: %w", i, id, err)
		}
		if fp := strings.TrimSpace(entry.KeyFingerprint); fp != "" && fp != PublicKeyFingerprint(signPub) {
			return nil, fmt.Errorf("peer[%d] %q: %w: key_fingerprint mismatch", i, id, ErrInvalidIdentity)
		}
		signHex := hex.EncodeToString(signPub)
		boxHex := hex.EncodeToString(boxPub.Bytes())
		if signHex == hubSignHex || boxHex == hubBoxHex {
			return nil, fmt.Errorf("peer[%d] %q: %w: peer key cannot match hub key", i, id, ErrInvalidIdentity)
		}
		if _, dup := seenSign[signHex]; dup {
			return nil, fmt.Errorf("peer[%d] %q: %w: duplicate Ed25519 public key", i, id, ErrInvalidIdentity)
		}
		if _, dup := seenBox[boxHex]; dup {
			return nil, fmt.Errorf("peer[%d] %q: %w: duplicate X25519 public key", i, id, ErrInvalidIdentity)
		}

		var exp *time.Time
		if rawExp := strings.TrimSpace(entry.ExpiresAt); rawExp != "" {
			parsedExp, err := time.Parse(time.RFC3339, rawExp)
			if err != nil {
				return nil, fmt.Errorf("peer[%d] %q: invalid expires_at RFC3339 timestamp: %w", i, id, ErrInvalidIdentity)
			}
			utc := parsedExp.UTC()
			exp = &utc
		}

		var targets []string
		if len(entry.AllowedTargets) > 0 {
			seenTargets := make(map[string]struct{}, len(entry.AllowedTargets))
			targets = make([]string, 0, len(entry.AllowedTargets))
			for _, rawTarget := range entry.AllowedTargets {
				t := strings.ToLower(strings.TrimSpace(rawTarget))
				if !ValidTunnelTarget(t) {
					return nil, fmt.Errorf("peer[%d] %q: %w: unknown allowed_target %q", i, id, ErrInvalidIdentity, rawTarget)
				}
				if _, dup := seenTargets[t]; dup {
					return nil, fmt.Errorf("peer[%d] %q: %w: duplicate allowed_target %q", i, id, ErrInvalidIdentity, t)
				}
				seenTargets[t] = struct{}{}
				targets = append(targets, t)
			}
			sort.Strings(targets)
		}

		seenIDs[id] = struct{}{}
		seenSign[signHex] = struct{}{}
		seenBox[boxHex] = struct{}{}
		out = append(out, ParsedPeer{
			Public: PublicIdentity{
				ID:      id,
				SignPub: signPub,
				BoxPub:  boxPub,
			},
			ExpiresAt:      exp,
			Revoked:        entry.Revoked,
			AllowedTargets: targets,
		})
	}
	return out, nil
}

// LoadPeersFile reads and validates a paired-peer bundle JSON file from disk,
// refusing symlinks, directories, and oversized files.
func LoadPeersFile(path string, hub *Identity) ([]ParsedPeer, error) {
	raw, err := readRegularFileBounded(path, maxPeersFileBytes, false)
	if err != nil {
		return nil, fmt.Errorf("read peers file: %w", err)
	}
	return ParsePeersJSON(raw, hub)
}

// EncodeTunnelRequest validates and serializes req into a TunnelEnvelope JSON
// byte slice verified to fit within maxRelayPayloadBytes.
func EncodeTunnelRequest(req TunnelRequest, maxRelayPayloadBytes int) ([]byte, error) {
	if err := ValidateTunnelRequest(&req, MaxTunnelBodyBytes(maxRelayPayloadBytes)); err != nil {
		return nil, err
	}
	return encodeTunnelEnvelope(TunnelEnvelope{
		Version: TunnelVersion,
		Kind:    TunnelKindRequest,
		Request: &req,
	}, maxRelayPayloadBytes)
}

// EncodeTunnelResponse validates and serializes resp into a TunnelEnvelope JSON
// byte slice verified to fit within maxRelayPayloadBytes.
func EncodeTunnelResponse(resp TunnelResponse, maxRelayPayloadBytes int) ([]byte, error) {
	if err := ValidateTunnelResponse(&resp, MaxTunnelBodyBytes(maxRelayPayloadBytes)); err != nil {
		return nil, err
	}
	return encodeTunnelEnvelope(TunnelEnvelope{
		Version:  TunnelVersion,
		Kind:     TunnelKindResponse,
		Response: &resp,
	}, maxRelayPayloadBytes)
}

func encodeTunnelEnvelope(env TunnelEnvelope, maxRelayPayloadBytes int) ([]byte, error) {
	encoded, err := json.Marshal(env)
	if err != nil {
		return nil, fmt.Errorf("%w: marshal tunnel envelope: %v", ErrInvalidTunnelMessage, err)
	}
	if len(encoded) > MaxTunnelPlaintextBytes(maxRelayPayloadBytes) {
		return nil, ErrTunnelPayloadLimit
	}
	return encoded, nil
}

// DecodeTunnelEnvelope strictly decodes and structurally validates one
// decrypted TunnelEnvelope plaintext payload.
func DecodeTunnelEnvelope(plaintext []byte, maxRelayPayloadBytes int) (TunnelEnvelope, error) {
	if len(plaintext) == 0 || len(plaintext) > MaxTunnelPlaintextBytes(maxRelayPayloadBytes) {
		return TunnelEnvelope{}, ErrTunnelPayloadLimit
	}
	var env TunnelEnvelope
	if err := decodeStrictJSON(plaintext, &env); err != nil {
		return TunnelEnvelope{}, fmt.Errorf("%w: malformed JSON", ErrInvalidTunnelMessage)
	}
	if env.Version != TunnelVersion {
		return TunnelEnvelope{}, fmt.Errorf("%w: unsupported tunnel version %d", ErrInvalidTunnelMessage, env.Version)
	}
	maxBody := MaxTunnelBodyBytes(maxRelayPayloadBytes)
	switch env.Kind {
	case TunnelKindRequest:
		if env.Request == nil || env.Response != nil {
			return TunnelEnvelope{}, fmt.Errorf("%w: request envelope must carry only request", ErrInvalidTunnelMessage)
		}
		if err := ValidateTunnelRequest(env.Request, maxBody); err != nil {
			return TunnelEnvelope{}, err
		}
	case TunnelKindResponse:
		if env.Response == nil || env.Request != nil {
			return TunnelEnvelope{}, fmt.Errorf("%w: response envelope must carry only response", ErrInvalidTunnelMessage)
		}
		if err := ValidateTunnelResponse(env.Response, maxBody); err != nil {
			return TunnelEnvelope{}, err
		}
	default:
		return TunnelEnvelope{}, fmt.Errorf("%w: unknown tunnel kind %q", ErrInvalidTunnelMessage, env.Kind)
	}
	return env, nil
}

// ValidateTunnelRequest enforces strict target, route, method, header, and
// body bounds before forwarding any inner request to local Turing handlers.
func ValidateTunnelRequest(req *TunnelRequest, maxBodyBytes int) error {
	if req == nil {
		return fmt.Errorf("%w: request is nil", ErrInvalidTunnelMessage)
	}
	if err := validateTunnelRequestID(req.RequestID); err != nil {
		return err
	}
	if !ValidTunnelTarget(req.Target) {
		return fmt.Errorf("%w: unsupported target %q", ErrTunnelRouteForbidden, req.Target)
	}
	if len(req.Method) == 0 || len(req.Method) > maxTunnelMethodBytes {
		return fmt.Errorf("%w: invalid method length", ErrInvalidTunnelMessage)
	}
	if maxBodyBytes > 0 && len(req.Body) > maxBodyBytes {
		return ErrTunnelPayloadLimit
	}
	if err := validateTunnelHeaders(req.Headers); err != nil {
		return err
	}

	switch req.Target {
	case TunnelTargetMCP:
		return ValidateMCPRoute(req.Method, req.Path)
	case TunnelTargetA2A:
		return ValidateA2ARoute(req.Method, req.Path)
	case TunnelTargetGRPC:
		if req.Path != "" {
			return fmt.Errorf("%w: grpc request must not specify path", ErrTunnelRouteForbidden)
		}
		return ValidateGRPCMethod(req.Method)
	case TunnelTargetWebhook:
		return ValidateWebhookRoute(req.Method, req.Path)
	default:
		return ErrTunnelRouteForbidden
	}
}

// ValidateTunnelResponse validates a decrypted or outbound TunnelResponse.
func ValidateTunnelResponse(resp *TunnelResponse, maxBodyBytes int) error {
	if resp == nil {
		return fmt.Errorf("%w: response is nil", ErrInvalidTunnelMessage)
	}
	if err := validateTunnelRequestID(resp.RequestID); err != nil {
		return err
	}
	if !ValidTunnelTarget(resp.Target) {
		return fmt.Errorf("%w: unsupported target %q", ErrInvalidTunnelMessage, resp.Target)
	}
	if len(resp.ErrorCode) > maxTunnelErrorCodeBytes || hasControlChars(resp.ErrorCode) {
		return fmt.Errorf("%w: invalid error_code", ErrInvalidTunnelMessage)
	}
	if len(resp.GRPCMessage) > maxTunnelGRPCMessageBytes || hasControlChars(resp.GRPCMessage) {
		return fmt.Errorf("%w: invalid grpc_message", ErrInvalidTunnelMessage)
	}
	if resp.Target == TunnelTargetMCP || resp.Target == TunnelTargetA2A || resp.Target == TunnelTargetWebhook {
		if resp.StatusCode < 100 || resp.StatusCode > 599 {
			return fmt.Errorf("%w: invalid HTTP status code %d", ErrInvalidTunnelMessage, resp.StatusCode)
		}
	}
	if maxBodyBytes > 0 && len(resp.Body) > maxBodyBytes {
		return ErrTunnelPayloadLimit
	}
	return validateTunnelHeaders(resp.Headers)
}

func validateTunnelRequestID(id string) error {
	if id == "" || len(id) > maxTunnelRequestIDBytes {
		return fmt.Errorf("%w: request_id must be 1..%d ASCII characters", ErrInvalidTunnelMessage, maxTunnelRequestIDBytes)
	}
	for i := range len(id) {
		c := id[i]
		ok := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == '-' || c == '_'
		if !ok {
			return fmt.Errorf("%w: request_id contains forbidden characters", ErrInvalidTunnelMessage)
		}
	}
	return nil
}

func validateTunnelHeaders(headers map[string][]string) error {
	if len(headers) > maxTunnelHeaders {
		return fmt.Errorf("%w: too many headers", ErrInvalidTunnelMessage)
	}
	for name, vals := range headers {
		if name == "" || len(name) > maxTunnelHeaderNameBytes || hasForbiddenHeaderNameChars(name) {
			return fmt.Errorf("%w: invalid header name", ErrInvalidTunnelMessage)
		}
		if len(vals) > maxTunnelHeaderValues {
			return fmt.Errorf("%w: too many values for header %q", ErrInvalidTunnelMessage, name)
		}
		for _, v := range vals {
			if len(v) > maxTunnelHeaderValueBytes || hasControlChars(v) {
				return fmt.Errorf("%w: invalid value for header %q", ErrInvalidTunnelMessage, name)
			}
		}
	}
	return nil
}

func hasForbiddenHeaderNameChars(s string) bool {
	for i := range len(s) {
		c := s[i]
		ok := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == '-' || c == '_'
		if !ok {
			return true
		}
	}
	return false
}

func hasControlChars(s string) bool {
	for _, r := range s {
		if r == 0 || unicode.IsControl(r) {
			return true
		}
	}
	return false
}

// parseSafeRequestPath validates an inner HTTP path+query string fail-closed
// against path traversal, double slashes, fragments, backslashes, and
// percent-encoded separator smuggling.
func parseSafeRequestPath(rawPath string) (pathOnly, rawQuery string, err error) {
	if rawPath == "" || len(rawPath) > maxTunnelPathBytes || rawPath[0] != '/' {
		return "", "", fmt.Errorf("%w: path must start with '/' and be bounded", ErrTunnelRouteForbidden)
	}
	if hasControlChars(rawPath) || strings.ContainsAny(rawPath, "#\\") {
		return "", "", fmt.Errorf("%w: path contains forbidden characters", ErrTunnelRouteForbidden)
	}
	beforeQuery, query, hasQuery := strings.Cut(rawPath, "?")
	lowerPath := strings.ToLower(beforeQuery)
	if strings.Contains(lowerPath, "//") ||
		strings.Contains(lowerPath, "%2f") ||
		strings.Contains(lowerPath, "%5c") ||
		strings.Contains(lowerPath, "%2e") {
		return "", "", fmt.Errorf("%w: path contains non-canonical separators", ErrTunnelRouteForbidden)
	}
	for _, seg := range strings.Split(beforeQuery[1:], "/") {
		if seg == "." || seg == ".." {
			return "", "", fmt.Errorf("%w: path traversal is not permitted", ErrTunnelRouteForbidden)
		}
	}
	parsed, parseErr := url.ParseRequestURI(rawPath)
	if parseErr != nil || parsed.Scheme != "" || parsed.Host != "" || parsed.Opaque != "" || parsed.Fragment != "" {
		return "", "", fmt.Errorf("%w: invalid request URI", ErrTunnelRouteForbidden)
	}
	if hasQuery {
		return beforeQuery, query, nil
	}
	return beforeQuery, "", nil
}

// ValidateMCPRoute enforces the closed allowlist of inbound Turing MCP and
// OAuth 2.1 + PKCE routes exposed by orchestrator-go's inboundmcp handler.
func ValidateMCPRoute(method, rawPath string) error {
	pathOnly, rawQuery, err := parseSafeRequestPath(rawPath)
	if err != nil {
		return err
	}
	switch pathOnly {
	case "/mcp", "/":
		if method != http.MethodPost || rawQuery != "" {
			return fmt.Errorf("%w: %s %s is not permitted for mcp", ErrTunnelRouteForbidden, method, pathOnly)
		}
		return nil
	case "/.well-known/oauth-protected-resource",
		"/.well-known/oauth-protected-resource/mcp",
		"/.well-known/oauth-authorization-server":
		if method != http.MethodGet || rawQuery != "" {
			return fmt.Errorf("%w: %s %s is not permitted for mcp", ErrTunnelRouteForbidden, method, pathOnly)
		}
		return nil
	case "/oauth/authorize", "/oauth/authorize/resume":
		if method != http.MethodGet {
			return fmt.Errorf("%w: %s %s is not permitted for mcp", ErrTunnelRouteForbidden, method, pathOnly)
		}
		return nil
	case "/oauth/token", "/oauth/revoke", "/oauth/register":
		if method != http.MethodPost || rawQuery != "" {
			return fmt.Errorf("%w: %s %s is not permitted for mcp", ErrTunnelRouteForbidden, method, pathOnly)
		}
		return nil
	default:
		return fmt.Errorf("%w: path %q is not an allowed mcp route", ErrTunnelRouteForbidden, pathOnly)
	}
}

// ValidateA2ARoute enforces the closed allowlist of inbound A2A v1.0 routes
// exposed by orchestrator-go's inbounda2a handler.
func ValidateA2ARoute(method, rawPath string) error {
	pathOnly, rawQuery, err := parseSafeRequestPath(rawPath)
	if err != nil {
		return err
	}
	if rawQuery != "" {
		return fmt.Errorf("%w: query parameters are not permitted on a2a routes", ErrTunnelRouteForbidden)
	}
	switch pathOnly {
	case "/.well-known/agent-card.json", "/v1/card":
		if method != http.MethodGet {
			return fmt.Errorf("%w: %s %s is not permitted for a2a", ErrTunnelRouteForbidden, method, pathOnly)
		}
		return nil
	case "/message:send":
		if method != http.MethodPost {
			return fmt.Errorf("%w: %s %s is not permitted for a2a", ErrTunnelRouteForbidden, method, pathOnly)
		}
		return nil
	}
	if rest, ok := strings.CutPrefix(pathOnly, "/tasks/"); ok && rest != "" && !strings.Contains(rest, "/") {
		if taskID, isCancel := strings.CutSuffix(rest, ":cancel"); isCancel {
			if method != http.MethodPost || !isValidTaskPathSegment(taskID) {
				return fmt.Errorf("%w: invalid a2a task cancel route", ErrTunnelRouteForbidden)
			}
			return nil
		}
		if method != http.MethodGet || !isValidTaskPathSegment(rest) {
			return fmt.Errorf("%w: invalid a2a task read route", ErrTunnelRouteForbidden)
		}
		return nil
	}
	return fmt.Errorf("%w: path %q is not an allowed a2a route", ErrTunnelRouteForbidden, pathOnly)
}

func isValidTaskPathSegment(seg string) bool {
	if seg == "" || len(seg) > 128 || seg == "." || seg == ".." {
		return false
	}
	for i := range len(seg) {
		c := seg[i]
		ok := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.'
		if !ok {
			return false
		}
	}
	return true
}

// ValidateWebhookRoute enforces the closed allowlist of blind webhook-ingress
// routes (CHN-RELAY-001, CHN-WA-001, CHN-TEAMS-001) forwarded to the home hub.
func ValidateWebhookRoute(method, rawPath string) error {
	pathOnly, rawQuery, err := parseSafeRequestPath(rawPath)
	if err != nil {
		return err
	}
	if rawQuery != "" || method != http.MethodPost {
		return fmt.Errorf("%w: %s %s is not permitted for webhook", ErrTunnelRouteForbidden, method, pathOnly)
	}
	switch pathOnly {
	case "/webhooks/whatsapp", "/webhooks/teams":
		return nil
	default:
		return fmt.Errorf("%w: path %q is not an allowed webhook route", ErrTunnelRouteForbidden, pathOnly)
	}
}

// ValidateGRPCMethod enforces strict `/turing.v1.<Service>/<Method>` syntax
// for unary public gRPC calls tunneled by SEC-001 paired devices.
func ValidateGRPCMethod(fullMethod string) error {
	rest, ok := strings.CutPrefix(fullMethod, "/turing.v1.")
	if !ok {
		return fmt.Errorf("%w: grpc method must use the /turing.v1.* prefix", ErrTunnelRouteForbidden)
	}
	svc, method, ok := strings.Cut(rest, "/")
	if !ok || !isASCIIIdent(svc) || !isASCIIIdent(method) {
		return fmt.Errorf("%w: invalid grpc method %q", ErrTunnelRouteForbidden, fullMethod)
	}
	return nil
}

func isASCIIIdent(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	for i := range len(s) {
		c := s[i]
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if i == 0 && !isAlpha {
			return false
		}
		if !isAlpha && !isDigit && c != '_' {
			return false
		}
	}
	return true
}

// ResolveEdgeTarget maps an incoming edge-proxy HTTP request to its closed
// tunnel target under mode ("mcp", "a2a", or "both").
func ResolveEdgeTarget(mode, method, rawPath string) (string, error) {
	switch mode {
	case TunnelTargetMCP:
		if err := ValidateMCPRoute(method, rawPath); err != nil {
			return "", err
		}
		return TunnelTargetMCP, nil
	case TunnelTargetA2A:
		if err := ValidateA2ARoute(method, rawPath); err != nil {
			return "", err
		}
		return TunnelTargetA2A, nil
	case EdgeTargetBoth:
		if err := ValidateMCPRoute(method, rawPath); err == nil {
			return TunnelTargetMCP, nil
		}
		if err := ValidateA2ARoute(method, rawPath); err == nil {
			return TunnelTargetA2A, nil
		}
		return "", fmt.Errorf("%w: %s %s is not an allowed mcp or a2a route", ErrTunnelRouteForbidden, method, rawPath)
	default:
		return "", fmt.Errorf("%w: unsupported edge target mode %q", ErrTunnelRouteForbidden, mode)
	}
}

var (
	mcpAllowedRequestHeaders = map[string]struct{}{
		"Authorization":        {},
		"Content-Type":         {},
		"Accept":               {},
		"Origin":               {},
		"Cookie":               {},
		"Mcp-Protocol-Version": {},
		"Mcp-Session-Id":       {},
		"Mcp-Method":           {},
		"Mcp-Name":             {},
		"Last-Event-Id":        {},
	}
	a2aAllowedRequestHeaders = map[string]struct{}{
		"Authorization": {},
		"Content-Type":  {},
		"Accept":        {},
		"Origin":        {},
		"A2a-Version":   {},
	}
	grpcAllowedRequestHeaders = map[string]struct{}{
		"Authorization": {},
		"X-Request-Id":  {},
		"User-Agent":    {},
	}
	webhookAllowedRequestHeaders = map[string]struct{}{
		"Authorization":             {},
		"Content-Type":              {},
		"X-Hub-Signature-256":       {},
		"X-Turing-Webhook-Platform": {},
		"X-Turing-Webhook-Event-Id": {},
		"X-Turing-Webhook-Verified": {},
	}
	mcpAllowedResponseHeaders = map[string]struct{}{
		"Content-Type":           {},
		"Cache-Control":          {},
		"Www-Authenticate":       {},
		"Retry-After":            {},
		"Allow":                  {},
		"Location":               {},
		"Set-Cookie":             {},
		"Mcp-Protocol-Version":   {},
		"Mcp-Session-Id":         {},
		"X-Content-Type-Options": {},
	}
	a2aAllowedResponseHeaders = map[string]struct{}{
		"Content-Type":           {},
		"Cache-Control":          {},
		"Www-Authenticate":       {},
		"Retry-After":            {},
		"Allow":                  {},
		"A2a-Version":            {},
		"X-Content-Type-Options": {},
	}
)

// FilterTunnelRequestHeaders copies only the explicit safe header allowlist for
// target, stripping hop-by-hop headers, forwarding headers, and control chars.
func FilterTunnelRequestHeaders(target string, src http.Header) map[string][]string {
	var allowed map[string]struct{}
	switch target {
	case TunnelTargetMCP:
		allowed = mcpAllowedRequestHeaders
	case TunnelTargetA2A:
		allowed = a2aAllowedRequestHeaders
	case TunnelTargetGRPC:
		allowed = grpcAllowedRequestHeaders
	case TunnelTargetWebhook:
		allowed = webhookAllowedRequestHeaders
	default:
		return nil
	}
	return filterHeaders(src, allowed)
}

// FilterTunnelResponseHeaders copies only the explicit safe response headers
// for target.
func FilterTunnelResponseHeaders(target string, src http.Header) map[string][]string {
	var allowed map[string]struct{}
	switch target {
	case TunnelTargetMCP:
		allowed = mcpAllowedResponseHeaders
	case TunnelTargetA2A:
		allowed = a2aAllowedResponseHeaders
	default:
		return nil
	}
	return filterHeaders(src, allowed)
}

func filterHeaders(src http.Header, allowed map[string]struct{}) map[string][]string {
	if len(src) == 0 {
		return nil
	}
	out := make(map[string][]string)
	for rawName, vals := range src {
		canon := http.CanonicalHeaderKey(rawName)
		if _, ok := allowed[canon]; !ok {
			continue
		}
		if len(out) >= maxTunnelHeaders {
			break
		}
		clean := make([]string, 0, min(len(vals), maxTunnelHeaderValues))
		for _, v := range vals {
			if len(clean) >= maxTunnelHeaderValues {
				break
			}
			if len(v) > maxTunnelHeaderValueBytes || hasControlChars(v) {
				continue
			}
			clean = append(clean, v)
		}
		if len(clean) > 0 {
			out[canon] = clean
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
