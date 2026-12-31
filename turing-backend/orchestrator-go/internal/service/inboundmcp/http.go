package inboundmcp

import (
	"encoding/json"
	"io"
	"log"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

const (
	maxRequestBodyBytes  = 256 * 1024
	bearerRealmHeaderVal = `Bearer realm="turing-mcp"`
)

// Handler returns the Streamable HTTP MCP handler mounted at /mcp (and at /
// when mounted directly under a prefix or dedicated server), plus opt-in
// OAuth 2.1 + PKCE discovery and token endpoints when enabled.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", s.handleMCP)
	mux.HandleFunc("/.well-known/oauth-protected-resource", s.handleOAuthProtectedResource)
	mux.HandleFunc("/.well-known/oauth-protected-resource/mcp", s.handleOAuthProtectedResource)
	mux.HandleFunc("/.well-known/oauth-authorization-server", s.handleOAuthAuthorizationServer)
	mux.HandleFunc("/oauth/authorize", s.handleOAuthAuthorize)
	mux.HandleFunc("/oauth/authorize/resume", s.handleOAuthAuthorizeResume)
	mux.HandleFunc("/oauth/token", s.handleOAuthToken)
	mux.HandleFunc("/oauth/revoke", s.handleOAuthRevoke)
	mux.HandleFunc("/oauth/register", s.handleOAuthRegister)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		s.handleMCP(w, r)
	})
	return mux
}

func (s *Server) wwwAuthenticateHeader() string {
	if s.oauthEnabled && s.publicURL != "" {
		return bearerRealmHeaderVal + `, resource_metadata="` + s.publicURL + `/.well-known/oauth-protected-resource"`
	}
	return bearerRealmHeaderVal
}

func (s *Server) handleMCP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if origins := r.Header.Values("Origin"); len(origins) > 0 {
		if len(origins) != 1 || !s.isAllowedOrigin(origins[0]) {
			s.record(r.Context(), "", "mcp", "", "inbound_mcp.origin.rejected", r.URL.Path, map[string]any{
				"method": r.Method,
				"reason": "origin_not_allowed",
				"origin": sanitizeAuditString(origins[0], 256),
			})
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return
		}
	}

	tokenHash, _, ok := s.authenticateHTTP(w, r)
	if !ok {
		return
	}

	if !hasJSONContentType(r.Header.Get("Content-Type")) {
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return
	}
	if accept := r.Header.Get("Accept"); accept != "" && !acceptsJSON(accept) {
		http.Error(w, "Accept must allow application/json", http.StatusNotAcceptable)
		return
	}

	if r.ContentLength > maxRequestBodyBytes {
		writeJSONRPCStatus(w, http.StatusRequestEntityTooLarge, "", rpcResponse{
			JSONRPC: "2.0",
			ID:      nullJSONID,
			Error:   &rpcError{Code: rpcErrInvalidRequest, Message: "request body exceeds 256 KiB limit"},
		})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBodyBytes+1))
	if err != nil {
		writeJSONRPCStatus(w, http.StatusBadRequest, "", rpcResponse{
			JSONRPC: "2.0",
			ID:      nullJSONID,
			Error:   &rpcError{Code: rpcErrParseError, Message: "could not read request body"},
		})
		return
	}
	if len(body) > maxRequestBodyBytes {
		writeJSONRPCStatus(w, http.StatusRequestEntityTooLarge, "", rpcResponse{
			JSONRPC: "2.0",
			ID:      nullJSONID,
			Error:   &rpcError{Code: rpcErrInvalidRequest, Message: "request body exceeds 256 KiB limit"},
		})
		return
	}

	// Re-authenticate after reading the request body so a client revoked,
	// rotated, or stripped of scopes while holding the body open cannot execute
	// with stale credentials or authorization.
	client, oauthTokenID, err := s.repo.AuthenticateInboundMCPToken(r.Context(), tokenHash, s.now().UTC())
	if err != nil || (oauthTokenID != "" && !s.oauthEnabled) {
		w.Header().Set("WWW-Authenticate", s.wwwAuthenticateHeader())
		reason := "revoked_or_rotated_mid_request"
		if err == nil && oauthTokenID != "" && !s.oauthEnabled {
			reason = "oauth_disabled"
		}
		s.record(r.Context(), "", "mcp", "", "inbound_mcp.auth.failed", r.URL.Path, map[string]any{
			"method": r.Method,
			"reason": reason,
		})
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if touchErr := s.repo.TouchInboundMCPClientLastUsed(r.Context(), client.ClientID); touchErr != nil {
		log.Printf("touch inbound MCP client %s last_used_at: %v", client.ClientID, touchErr)
	}
	if oauthTokenID != "" {
		if touchErr := s.repo.TouchInboundMCPOAuthTokenLastUsed(r.Context(), oauthTokenID); touchErr != nil {
			log.Printf("touch inbound MCP OAuth token %s last_used_at: %v", oauthTokenID, touchErr)
		}
	}

	s.dispatchMCPRequest(w, r, client, body)
}

func (s *Server) authenticateHTTP(w http.ResponseWriter, r *http.Request) (string, repository.InboundMCPClient, bool) {
	token, reason := extractBearerToken(r.Header.Values("Authorization"))
	if token == "" {
		w.Header().Set("WWW-Authenticate", s.wwwAuthenticateHeader())
		s.record(r.Context(), "", "mcp", "", "inbound_mcp.auth.failed", r.URL.Path, map[string]any{
			"method": r.Method,
			"reason": reason,
		})
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return "", repository.InboundMCPClient{}, false
	}
	hash := repository.HashInboundMCPToken(token)
	client, oauthTokenID, err := s.repo.AuthenticateInboundMCPToken(r.Context(), hash, s.now().UTC())
	if err != nil || (oauthTokenID != "" && !s.oauthEnabled) {
		w.Header().Set("WWW-Authenticate", s.wwwAuthenticateHeader())
		failReason := "invalid_or_revoked_token"
		if err == nil && oauthTokenID != "" && !s.oauthEnabled {
			failReason = "oauth_disabled"
		}
		s.record(r.Context(), "", "mcp", "", "inbound_mcp.auth.failed", r.URL.Path, map[string]any{
			"method": r.Method,
			"reason": failReason,
		})
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return "", repository.InboundMCPClient{}, false
	}
	return hash, client, true
}

func extractBearerToken(values []string) (string, string) {
	if len(values) == 0 {
		return "", "missing_authorization"
	}
	if len(values) > 1 {
		return "", "multiple_authorization_headers"
	}
	raw := strings.TrimSpace(values[0])
	scheme, token, ok := strings.Cut(raw, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", "invalid_authorization_scheme"
	}
	token = strings.TrimSpace(token)
	if token == "" || strings.IndexFunc(token, unicode.IsSpace) >= 0 {
		return "", "invalid_bearer_token"
	}
	return token, ""
}

func hasJSONContentType(header string) bool {
	if strings.TrimSpace(header) == "" {
		return false
	}
	mediaType, _, err := mime.ParseMediaType(header)
	if err != nil {
		return false
	}
	return mediaType == "application/json"
}

func acceptsJSON(header string) bool {
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		mediaType, params, err := mime.ParseMediaType(part)
		if err != nil {
			continue
		}
		if qRaw, hasQ := params["q"]; hasQ {
			q, qErr := strconv.ParseFloat(strings.TrimSpace(qRaw), 64)
			if qErr != nil || q <= 0 {
				continue
			}
		}
		if mediaType == "application/json" || mediaType == "application/*" || mediaType == "*/*" {
			return true
		}
	}
	return false
}

func sanitizeAuditString(raw string, maxBytes int) string {
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return -1
		}
		return r
	}, strings.TrimSpace(raw))
	out, _ := truncateUTF8Bytes(cleaned, maxBytes)
	return out
}

func writeJSONRPCStatus(w http.ResponseWriter, statusCode int, protocolVersion string, resp rpcResponse) {
	if protocolVersion != "" {
		w.Header().Set(headerProtocolVersion, protocolVersion)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	data, err := json.Marshal(resp)
	if err != nil {
		http.Error(w, "encode response failed", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(statusCode)
	_, _ = w.Write(data)
}
