package inboundmcp

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

const (
	ProtocolVersionModern = "2026-07-28"
	ProtocolVersionLegacy = "2025-11-25"

	serverInfoName    = "turing-orchestrator"
	serverInfoVersion = "1.0.0"

	headerProtocolVersion = "Mcp-Protocol-Version"
	headerMCPMethod       = "Mcp-Method"
	headerMCPName         = "Mcp-Name"

	metaProtocolVersionKey = "io.modelcontextprotocol/protocolVersion"
	metaServerInfoKey      = "io.modelcontextprotocol/serverInfo"

	mcpHeaderBase64Prefix = "=?base64?"
	mcpHeaderBase64Suffix = "?="

	rpcErrParseError     = -32700
	rpcErrInvalidRequest = -32600
	rpcErrMethodNotFound = -32601
	rpcErrInvalidParams  = -32602
	rpcErrInternal       = -32603

	rpcErrForbidden                  = -32003
	rpcErrCallbackVerificationFailed = -32015
	rpcErrHeaderMismatch             = -32020
	rpcErrUnsupportedProtocolVersion = -32022
)

var (
	supportedProtocolVersions = []string{ProtocolVersionModern, ProtocolVersionLegacy}
	nullJSONID                = json.RawMessage("null")
)

type rpcRequest struct {
	JSONRPC string
	ID      json.RawMessage
	HasID   bool
	Method  string
	Params  map[string]json.RawMessage
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

func decodeRPCRequest(body []byte) (rpcRequest, *rpcError) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return rpcRequest{}, &rpcError{Code: rpcErrParseError, Message: "empty JSON-RPC body"}
	}

	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.UseNumber()
	var top any
	if err := decoder.Decode(&top); err != nil {
		return rpcRequest{}, &rpcError{Code: rpcErrParseError, Message: "malformed JSON"}
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err != nil {
			return rpcRequest{}, &rpcError{Code: rpcErrParseError, Message: "trailing invalid JSON"}
		}
		return rpcRequest{}, &rpcError{Code: rpcErrInvalidRequest, Message: "multiple JSON-RPC messages are not supported"}
	}

	if _, isObj := top.(map[string]any); !isObj {
		return rpcRequest{}, &rpcError{Code: rpcErrInvalidRequest, Message: "JSON-RPC request must be a JSON object"}
	}

	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &envelope); err != nil {
		return rpcRequest{}, &rpcError{Code: rpcErrParseError, Message: "malformed JSON"}
	}

	for key := range envelope {
		switch key {
		case "jsonrpc", "id", "method", "params":
		default:
			return rpcRequest{}, &rpcError{Code: rpcErrInvalidRequest, Message: "unknown JSON-RPC envelope field"}
		}
	}

	var req rpcRequest
	rawVersion, ok := envelope["jsonrpc"]
	if !ok {
		return rpcRequest{}, &rpcError{Code: rpcErrInvalidRequest, Message: "jsonrpc must be \"2.0\""}
	}
	if err := json.Unmarshal(rawVersion, &req.JSONRPC); err != nil || req.JSONRPC != "2.0" {
		return rpcRequest{}, &rpcError{Code: rpcErrInvalidRequest, Message: "jsonrpc must be \"2.0\""}
	}

	if rawID, hasID := envelope["id"]; hasID {
		validatedID, err := validateRPCID(rawID)
		if err != nil {
			return rpcRequest{}, &rpcError{Code: rpcErrInvalidRequest, Message: err.Error()}
		}
		req.ID = validatedID
		req.HasID = true
	}

	rawMethod, ok := envelope["method"]
	if !ok {
		return rpcRequest{}, &rpcError{Code: rpcErrInvalidRequest, Message: "method is required"}
	}
	if err := json.Unmarshal(rawMethod, &req.Method); err != nil || strings.TrimSpace(req.Method) == "" {
		return rpcRequest{}, &rpcError{Code: rpcErrInvalidRequest, Message: "method must be a non-empty string"}
	}

	if rawParams, hasParams := envelope["params"]; hasParams {
		cleanParams := bytes.TrimSpace(rawParams)
		if len(cleanParams) > 0 && !bytes.Equal(cleanParams, []byte("null")) {
			if cleanParams[0] != '{' {
				return req, &rpcError{Code: rpcErrInvalidParams, Message: "params must be a JSON object"}
			}
			var paramsObj map[string]json.RawMessage
			if err := json.Unmarshal(cleanParams, &paramsObj); err != nil {
				return req, &rpcError{Code: rpcErrInvalidParams, Message: "params must be a JSON object"}
			}
			req.Params = paramsObj
		} else if bytes.Equal(cleanParams, []byte("null")) {
			return req, &rpcError{Code: rpcErrInvalidParams, Message: "params must be a JSON object"}
		}
	}
	if req.Params == nil {
		req.Params = map[string]json.RawMessage{}
	}

	return req, nil
}

func validateRPCID(raw json.RawMessage) (json.RawMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, errors.New("request id must be a string or integer")
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return nil, errors.New("request id must be a string or integer")
		}
		return trimmed, nil
	}
	if trimmed[0] == '-' || (trimmed[0] >= '0' && trimmed[0] <= '9') {
		if _, err := strconv.ParseInt(string(trimmed), 10, 64); err != nil {
			return nil, errors.New("numeric request id must be an integer")
		}
		return trimmed, nil
	}
	return nil, errors.New("request id must be a string or integer")
}

func extractMetaProtocolVersion(params map[string]json.RawMessage) (string, *rpcError) {
	rawMeta, ok := params["_meta"]
	if !ok {
		return "", nil
	}
	trimmed := bytes.TrimSpace(rawMeta)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return "", nil
	}
	var meta map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &meta); err != nil {
		return "", &rpcError{Code: rpcErrInvalidParams, Message: "_meta must be a JSON object"}
	}
	rawVer, hasVer := meta[metaProtocolVersionKey]
	if !hasVer {
		return "", nil
	}
	var ver string
	if err := json.Unmarshal(rawVer, &ver); err != nil {
		return "", &rpcError{Code: rpcErrHeaderMismatch, Message: "protocol version metadata must be a string"}
	}
	return strings.TrimSpace(ver), nil
}

func isAllowedNotification(method string) bool {
	return method == "notifications/initialized" || method == "notifications/cancelled"
}

func rpcErrorHTTPStatus(modern bool, code int) int {
	if code == rpcErrUnsupportedProtocolVersion {
		return http.StatusBadRequest
	}
	if !modern {
		return http.StatusOK
	}
	switch code {
	case rpcErrHeaderMismatch, rpcErrInvalidRequest, rpcErrInvalidParams, rpcErrParseError:
		return http.StatusBadRequest
	case rpcErrMethodNotFound:
		return http.StatusNotFound
	default:
		return http.StatusOK
	}
}

func (s *Server) dispatchMCPRequest(w http.ResponseWriter, r *http.Request, client repository.InboundMCPClient, body []byte) {
	ctx := r.Context()
	versionHeaders := r.Header.Values(headerProtocolVersion)
	headerModern := len(versionHeaders) == 1 && strings.TrimSpace(versionHeaders[0]) == ProtocolVersionModern

	req, decodeErr := decodeRPCRequest(body)
	if decodeErr != nil {
		id := nullJSONID
		if req.HasID {
			id = req.ID
		}
		respVer := ""
		if headerModern {
			respVer = ProtocolVersionModern
		}
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.called", "jsonrpc", map[string]any{
			"clientId":        client.ClientID,
			"toolName":        "jsonrpc",
			"status":          "invalid_request",
			"reason":          sanitizeAuditString(decodeErr.Message, 256),
			"protocolVersion": respVer,
		})
		writeJSONRPCStatus(w, rpcErrorHTTPStatus(headerModern, decodeErr.Code), respVer, rpcResponse{
			JSONRPC: "2.0",
			ID:      id,
			Error:   decodeErr,
		})
		return
	}

	respID := nullJSONID
	if req.HasID {
		respID = req.ID
	}

	if len(versionHeaders) > 1 {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", sanitizeAuditString(req.Method, 128), map[string]any{
			"clientId": client.ClientID,
			"toolName": sanitizeAuditString(req.Method, 128),
			"status":   "denied",
			"reason":   "repeated_protocol_version_header",
		})
		writeJSONRPCStatus(w, http.StatusBadRequest, "", rpcResponse{
			JSONRPC: "2.0",
			ID:      respID,
			Error: &rpcError{
				Code:    rpcErrHeaderMismatch,
				Message: "Mcp-Protocol-Version header must not be repeated",
			},
		})
		return
	}

	headerVersion := ""
	if len(versionHeaders) == 1 {
		headerVersion = strings.TrimSpace(versionHeaders[0])
	}
	metaVersion, metaErr := extractMetaProtocolVersion(req.Params)
	if metaErr != nil {
		isModern := headerVersion == ProtocolVersionModern || req.Method == "server/discover"
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", sanitizeAuditString(req.Method, 128), map[string]any{
			"clientId": client.ClientID,
			"toolName": sanitizeAuditString(req.Method, 128),
			"status":   "denied",
			"reason":   "invalid_protocol_version_metadata",
		})
		writeJSONRPCStatus(w, rpcErrorHTTPStatus(isModern, metaErr.Code), "", rpcResponse{
			JSONRPC: "2.0",
			ID:      respID,
			Error:   metaErr,
		})
		return
	}

	if headerVersion != "" && metaVersion != "" && headerVersion != metaVersion {
		isModern := headerVersion == ProtocolVersionModern || metaVersion == ProtocolVersionModern || req.Method == "server/discover"
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", sanitizeAuditString(req.Method, 128), map[string]any{
			"clientId": client.ClientID,
			"toolName": sanitizeAuditString(req.Method, 128),
			"status":   "denied",
			"reason":   "protocol_version_mismatch",
		})
		writeJSONRPCStatus(w, rpcErrorHTTPStatus(isModern, rpcErrHeaderMismatch), "", rpcResponse{
			JSONRPC: "2.0",
			ID:      respID,
			Error: &rpcError{
				Code:    rpcErrHeaderMismatch,
				Message: "protocol version header and metadata disagree",
			},
		})
		return
	}

	effectiveVersion := headerVersion
	if effectiveVersion == "" {
		effectiveVersion = metaVersion
	}
	if effectiveVersion != "" && effectiveVersion != ProtocolVersionModern && effectiveVersion != ProtocolVersionLegacy {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", sanitizeAuditString(req.Method, 128), map[string]any{
			"clientId": client.ClientID,
			"toolName": sanitizeAuditString(req.Method, 128),
			"status":   "denied",
			"reason":   "unsupported_protocol_version",
		})
		writeJSONRPCStatus(w, http.StatusBadRequest, "", rpcResponse{
			JSONRPC: "2.0",
			ID:      respID,
			Error: &rpcError{
				Code:    rpcErrUnsupportedProtocolVersion,
				Message: "unsupported protocol version",
				Data: map[string]any{
					"supported": append([]string(nil), supportedProtocolVersions...),
					"requested": effectiveVersion,
				},
			},
		})
		return
	}

	modern := effectiveVersion == ProtocolVersionModern || (effectiveVersion == "" && req.Method == "server/discover")
	respVersion := ProtocolVersionLegacy
	if modern {
		respVersion = ProtocolVersionModern
	}

	if err := validateMCPMethodHeader(modern, req.HasID, req.Method, r.Header.Values(headerMCPMethod)); err != nil {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", sanitizeAuditString(req.Method, 128), map[string]any{
			"clientId":        client.ClientID,
			"toolName":        sanitizeAuditString(req.Method, 128),
			"status":          "denied",
			"reason":          "mcp_method_header_mismatch",
			"protocolVersion": respVersion,
		})
		writeJSONRPCStatus(w, rpcErrorHTTPStatus(modern, err.Code), respVersion, rpcResponse{
			JSONRPC: "2.0",
			ID:      respID,
			Error:   err,
		})
		return
	}

	if err := validateMCPNameHeader(modern, req.Method, r.Header.Values(headerMCPName), req.Params); err != nil {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", sanitizeAuditString(req.Method, 128), map[string]any{
			"clientId":        client.ClientID,
			"toolName":        sanitizeAuditString(req.Method, 128),
			"status":          "denied",
			"reason":          "mcp_name_header_mismatch",
			"protocolVersion": respVersion,
		})
		writeJSONRPCStatus(w, rpcErrorHTTPStatus(modern, err.Code), respVersion, rpcResponse{
			JSONRPC: "2.0",
			ID:      respID,
			Error:   err,
		})
		return
	}

	if !req.HasID {
		if isAllowedNotification(req.Method) {
			s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.called", req.Method, map[string]any{
				"clientId":        client.ClientID,
				"toolName":        req.Method,
				"status":          "ok",
				"protocolVersion": respVersion,
			})
			w.Header().Set(headerProtocolVersion, respVersion)
			w.WriteHeader(http.StatusAccepted)
			return
		}
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", sanitizeAuditString(req.Method, 128), map[string]any{
			"clientId":        client.ClientID,
			"toolName":        sanitizeAuditString(req.Method, 128),
			"status":          "denied",
			"reason":          "unsupported_notification",
			"protocolVersion": respVersion,
		})
		writeJSONRPCStatus(w, rpcErrorHTTPStatus(modern, rpcErrInvalidRequest), respVersion, rpcResponse{
			JSONRPC: "2.0",
			ID:      nullJSONID,
			Error: &rpcError{
				Code:    rpcErrInvalidRequest,
				Message: "notifications are only supported for notifications/initialized and notifications/cancelled",
			},
		})
		return
	}

	if isAllowedNotification(req.Method) {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", req.Method, map[string]any{
			"clientId":        client.ClientID,
			"toolName":        req.Method,
			"status":          "denied",
			"reason":          "notification_with_id",
			"protocolVersion": respVersion,
		})
		writeJSONRPCStatus(w, rpcErrorHTTPStatus(modern, rpcErrInvalidRequest), respVersion, rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &rpcError{
				Code:    rpcErrInvalidRequest,
				Message: "notification method must not carry a request id",
			},
		})
		return
	}

	var result map[string]any
	var callErr *rpcError
	switch req.Method {
	case "server/discover":
		result, callErr = s.handleServerDiscover(client)
		s.recordMethodAudit(ctx, client.ClientID, req.Method, respVersion, callErr)
	case "initialize":
		result, callErr = s.handleInitialize(client, req.Params)
		s.recordMethodAudit(ctx, client.ClientID, req.Method, respVersion, callErr)
	case "ping":
		result = map[string]any{}
		s.recordMethodAudit(ctx, client.ClientID, req.Method, respVersion, nil)
	case "tools/list":
		result, callErr = s.handleToolsList(client, req.Params)
		s.recordMethodAudit(ctx, client.ClientID, req.Method, respVersion, callErr)
	case "tools/call":
		result, callErr = s.handleToolsCall(ctx, client, respVersion, req.Params)
	case "tasks/get":
		result, callErr = s.handleTasksGet(ctx, client, respVersion, req.Params)
	case "tasks/cancel":
		result, callErr = s.handleTasksCancel(ctx, client, respVersion, req.Params)
	case "events/list":
		result, callErr = s.handleEventsList(ctx, client, respVersion, req.Params)
	case "events/subscribe":
		result, callErr = s.handleEventsSubscribe(ctx, client, respVersion, req.Params)
	case "events/unsubscribe":
		result, callErr = s.handleEventsUnsubscribe(ctx, client, respVersion, req.Params)
	default:
		callErr = &rpcError{Code: rpcErrMethodNotFound, Message: "method not found"}
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", sanitizeAuditString(req.Method, 128), map[string]any{
			"clientId":        client.ClientID,
			"toolName":        sanitizeAuditString(req.Method, 128),
			"status":          "denied",
			"reason":          "method_not_found",
			"protocolVersion": respVersion,
		})
	}

	if callErr != nil {
		writeJSONRPCStatus(w, rpcErrorHTTPStatus(modern, callErr.Code), respVersion, rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   callErr,
		})
		return
	}

	if result == nil {
		result = map[string]any{}
	}
	if modern {
		if _, hasResultType := result["resultType"]; !hasResultType {
			result["resultType"] = "complete"
		}
	}
	writeJSONRPCStatus(w, http.StatusOK, respVersion, rpcResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
	})
}

func (s *Server) recordMethodAudit(ctx context.Context, clientID, method, protocolVersion string, callErr *rpcError) {
	statusLabel := "ok"
	payload := map[string]any{
		"clientId":        clientID,
		"toolName":        method,
		"protocolVersion": protocolVersion,
	}
	if callErr != nil {
		statusLabel = "invalid_params"
		payload["reason"] = sanitizeAuditString(callErr.Message, 256)
	}
	payload["status"] = statusLabel
	s.record(ctx, "", "mcp", clientID, "inbound_mcp.tool.called", method, payload)
}

func validateMCPMethodHeader(modern, hasID bool, method string, values []string) *rpcError {
	if len(values) > 1 {
		return &rpcError{Code: rpcErrHeaderMismatch, Message: "Mcp-Method header must not be repeated"}
	}
	if len(values) == 0 {
		if modern && hasID {
			return &rpcError{Code: rpcErrHeaderMismatch, Message: "Mcp-Method header is required in 2026-07-28 mode"}
		}
		return nil
	}
	headerMethod := strings.TrimSpace(values[0])
	if headerMethod == "" {
		if modern && hasID {
			return &rpcError{Code: rpcErrHeaderMismatch, Message: "Mcp-Method header is required in 2026-07-28 mode"}
		}
		return nil
	}
	if headerMethod != method {
		return &rpcError{Code: rpcErrHeaderMismatch, Message: "Mcp-Method header does not match JSON-RPC method"}
	}
	return nil
}

func validateMCPNameHeader(modern bool, method string, values []string, params map[string]json.RawMessage) *rpcError {
	if len(values) > 1 {
		return &rpcError{Code: rpcErrHeaderMismatch, Message: "Mcp-Name header must not be repeated"}
	}
	switch method {
	case "tools/call", "events/subscribe", "events/unsubscribe":
	default:
		return nil
	}

	if len(values) == 0 {
		if modern && method == "tools/call" {
			return &rpcError{Code: rpcErrHeaderMismatch, Message: "Mcp-Name header is required for tools/call in 2026-07-28 mode"}
		}
		return nil
	}

	rawHeader := strings.TrimSpace(values[0])
	if rawHeader == "" {
		return &rpcError{Code: rpcErrHeaderMismatch, Message: "Mcp-Name header does not match target name"}
	}
	decodedHeader, ok := decodeMCPHeaderValue(rawHeader)
	if !ok {
		return &rpcError{Code: rpcErrHeaderMismatch, Message: "Mcp-Name header has invalid base64 encoding"}
	}

	var target string
	if rawName, hasName := params["name"]; hasName {
		var parsed string
		if err := json.Unmarshal(rawName, &parsed); err == nil {
			target = parsed
		}
	}
	if target == "" && method == "events/unsubscribe" {
		if rawID, hasID := params["id"]; hasID {
			var parsed string
			if err := json.Unmarshal(rawID, &parsed); err == nil {
				target = parsed
			}
		}
	}
	if target == "" || decodedHeader != target {
		return &rpcError{Code: rpcErrHeaderMismatch, Message: "Mcp-Name header does not match target name"}
	}
	return nil
}

func decodeMCPHeaderValue(headerValue string) (string, bool) {
	if encoded, ok := strings.CutPrefix(headerValue, mcpHeaderBase64Prefix); ok {
		encoded, hasSuffix := strings.CutSuffix(encoded, mcpHeaderBase64Suffix)
		if !hasSuffix || encoded == "" {
			return "", false
		}
		decoded, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil || !utf8.Valid(decoded) {
			return "", false
		}
		return string(decoded), true
	}
	for i := 0; i < len(headerValue); i++ {
		if headerValue[i] < 0x20 || headerValue[i] > 0x7e {
			return "", false
		}
	}
	return headerValue, true
}

func serverCapabilities(client repository.InboundMCPClient) map[string]any {
	caps := map[string]any{
		"tools": map[string]any{},
	}
	if client.HasScope(repository.InboundMCPScopeEventsSubscribe) {
		caps["events"] = map[string]any{}
	}
	if client.HasScope(repository.InboundMCPScopeTasksSubmit) ||
		client.HasScope(repository.InboundMCPScopeTasksRead) ||
		client.HasScope(repository.InboundMCPScopeTeamDelegate) {
		caps["extensions"] = map[string]any{
			"io.modelcontextprotocol/tasks": map[string]any{},
		}
	}
	return caps
}

func (s *Server) handleServerDiscover(client repository.InboundMCPClient) (map[string]any, *rpcError) {
	info := map[string]any{
		"name":    serverInfoName,
		"version": serverInfoVersion,
	}
	return map[string]any{
		"supportedVersions": append([]string(nil), supportedProtocolVersions...),
		"ttlMs":             0,
		"cacheScope":        "private",
		"serverInfo":        info,
		"capabilities":      serverCapabilities(client),
		"_meta": map[string]any{
			metaServerInfoKey: map[string]any{
				"name":    serverInfoName,
				"version": serverInfoVersion,
			},
		},
	}, nil
}

func (s *Server) handleInitialize(client repository.InboundMCPClient, params map[string]json.RawMessage) (map[string]any, *rpcError) {
	negotiated := ProtocolVersionLegacy
	if rawVer, ok := params["protocolVersion"]; ok {
		var requested string
		if err := json.Unmarshal(rawVer, &requested); err != nil {
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: "protocolVersion must be a string"}
		}
		if strings.TrimSpace(requested) == ProtocolVersionModern {
			negotiated = ProtocolVersionModern
		}
	}
	return map[string]any{
		"protocolVersion": negotiated,
		"capabilities":    serverCapabilities(client),
		"serverInfo": map[string]any{
			"name":    serverInfoName,
			"version": serverInfoVersion,
		},
	}, nil
}
