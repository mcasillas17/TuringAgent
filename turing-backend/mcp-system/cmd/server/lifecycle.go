package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/project-turing/mcp-system/internal/jsonrpc"
)

// supportedProtocolVersion is the legacy handshake-based MCP revision this
// server implements alongside modernProtocolVersion (the stateless 2026-07-28
// revision). Both are spelled out here rather than imported from mcpwire to
// keep the shipped binary stdlib-only, guarded by
// TestTheShippedBinaryImportsOnlyTheStandardLibrary and
// TestTheShippedBinaryBuildsWithNoModuleProxy. Cross-module parity is guarded
// by TestEveryModuleNamesTheSameMCPRevision in tools/docs/versions_test.go.
const supportedProtocolVersion = "2025-11-25"
const modernProtocolVersion = "2026-07-28"

const (
	protocolVersionHeader = "Mcp-Protocol-Version"
	methodHeader          = "Mcp-Method"
	nameHeader            = "Mcp-Name"

	metaKeyProtocolVersion    = "io.modelcontextprotocol/protocolVersion"
	metaKeyClientCapabilities = "io.modelcontextprotocol/clientCapabilities"
	metaKeyClientInfo         = "io.modelcontextprotocol/clientInfo"
	metaKeyServerInfo         = "io.modelcontextprotocol/serverInfo"

	methodServerDiscover = "server/discover"
	resultTypeComplete   = "complete"

	codeHeaderMismatch             int64 = -32020
	codeUnsupportedProtocolVersion int64 = -32022

	base64HeaderPrefix = "=?base64?"
	base64HeaderSuffix = "?="

	serverImplementation = "turing-mcp-system"
	serverVersion        = "1.0.0"
)

type rpcFailure struct {
	status  int
	code    int64
	message string
	data    any
}

func (f *rpcFailure) response(id any) jsonrpc.Response {
	errObj := map[string]any{
		"code":    f.code,
		"message": f.message,
	}
	if f.data != nil {
		errObj["data"] = f.data
	}
	return jsonrpc.Response{
		JSONRPC: "2.0",
		ID:      id,
		Error:   errObj,
	}
}

func singletonHeader(header http.Header, name string) (string, bool, error) {
	values := header.Values(name)
	switch len(values) {
	case 0:
		return "", false, nil
	case 1:
		return values[0], true, nil
	default:
		return "", false, fmt.Errorf("header mismatch: %s header must not be repeated", name)
	}
}

func decodeHeaderValue(headerValue string) (string, bool) {
	if headerValue == "" {
		return "", true
	}
	if encoded, ok := strings.CutPrefix(headerValue, base64HeaderPrefix); ok {
		if encoded, ok = strings.CutSuffix(encoded, base64HeaderSuffix); ok {
			decoded, err := base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				return "", false
			}
			return string(decoded), true
		}
	}
	return headerValue, true
}

func writeHeaderMismatch(w http.ResponseWriter, message string) {
	writeJSONRPCStatus(w, http.StatusBadRequest, jsonrpc.Response{
		JSONRPC: "2.0",
		Error: map[string]any{
			"code":    codeHeaderMismatch,
			"message": message,
		},
	})
}

func writeUnsupportedProtocolVersion(w http.ResponseWriter, requested string) {
	writeJSONRPCStatus(w, http.StatusBadRequest, jsonrpc.Response{
		JSONRPC: "2.0",
		Error: map[string]any{
			"code":    codeUnsupportedProtocolVersion,
			"message": "unsupported MCP protocol version; this server implements " + modernProtocolVersion + " and " + supportedProtocolVersion,
			"data": map[string]any{
				"supported": []string{modernProtocolVersion, supportedProtocolVersion},
				"requested": requested,
			},
		},
	})
}

// checkTransportHeaders applies the three Streamable HTTP header rules this
// server enforces, and reports whether the request may proceed.
//
// Origin: the transport requires servers to validate it against DNS rebinding.
// This endpoint is only ever reached from inside the private Docker network by
// the agent runtime and never by a browser, so any Origin at all names a
// request this server should not be answering.
//
// Accept: the transport obliges a client to list both media types a Streamable
// HTTP endpoint may answer with. What this server refuses is narrower — only a
// POST naming media types it cannot answer with at all — because refusing an
// absent header, or one naming just one of the two, would break callers that
// work today for no protocol benefit. The comparison folds case, media types
// being case-insensitive.
//
// Mcp-Protocol-Version: accepts an absent header (legacy compat), the legacy
// revision, or the modern stateless revision. Repeated headers are refused with
// 400 / -32020, and any other version is refused with 400 / -32022 naming both
// supported revisions.
func checkTransportHeaders(w http.ResponseWriter, r *http.Request) bool {
	if r.Header.Get("Origin") != "" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return false
	}
	// The transport obliges a client to list both media types. This server does
	// not enforce that obligation in full: it refuses only a POST that names
	// media types it cannot answer with at all. An absent header is accepted,
	// and so is one naming just one of the two — tightening either would break
	// callers that work today, for no protocol benefit.
	//
	// Media types are case-insensitive, so the comparison folds case rather than
	// refusing a conforming client that spells them differently.
	if accept := strings.ToLower(r.Header.Get("Accept")); accept != "" &&
		!strings.Contains(accept, "application/json") &&
		!strings.Contains(accept, "text/event-stream") &&
		!strings.Contains(accept, "*/*") {
		http.Error(w, "Accept must allow application/json or text/event-stream", http.StatusBadRequest)
		return false
	}
	versions := r.Header.Values(protocolVersionHeader)
	if len(versions) > 1 {
		writeHeaderMismatch(w, "header mismatch: "+protocolVersionHeader+" header must not be repeated")
		return false
	}
	if len(versions) == 1 && versions[0] != "" && versions[0] != supportedProtocolVersion && versions[0] != modernProtocolVersion {
		writeUnsupportedProtocolVersion(w, versions[0])
		return false
	}
	return true
}

func validateNotificationHeaders(r *http.Request, req jsonrpc.Request) *rpcFailure {
	if r.Header.Get(protocolVersionHeader) != modernProtocolVersion {
		return nil
	}
	methodInHeader, present, err := singletonHeader(r.Header, methodHeader)
	if err != nil {
		return &rpcFailure{
			status:  http.StatusBadRequest,
			code:    codeHeaderMismatch,
			message: err.Error(),
		}
	}
	if present && methodInHeader != req.Method {
		return &rpcFailure{
			status:  http.StatusBadRequest,
			code:    codeHeaderMismatch,
			message: "header mismatch: " + methodHeader + " header does not match body method",
		}
	}
	return nil
}

// validateCallProtocol inspects the Mcp-Protocol-Version header and per-request
// _meta to classify a JSON-RPC call as modern (2026-07-28) or legacy
// (2025-11-25) and enforce modern header/metadata invariants.
func validateCallProtocol(r *http.Request, req jsonrpc.Request) (bool, map[string]any, *rpcFailure) {
	headerVersion := r.Header.Get(protocolVersionHeader)

	var meta map[string]any
	if rawMeta, present := req.Params["_meta"]; present {
		obj, ok := rawMeta.(map[string]any)
		if !ok || obj == nil {
			return false, nil, &rpcFailure{
				status:  http.StatusOK,
				code:    -32602,
				message: "_meta must be an object",
			}
		}
		meta = obj
	}

	var metaVersion string
	if meta != nil {
		if rawVersion, present := meta[metaKeyProtocolVersion]; present {
			version, ok := rawVersion.(string)
			if !ok {
				return false, nil, &rpcFailure{
					status:  http.StatusOK,
					code:    -32602,
					message: "_meta." + metaKeyProtocolVersion + " must be a string",
				}
			}
			if version == "" {
				status := http.StatusOK
				if headerVersion == modernProtocolVersion {
					status = http.StatusBadRequest
				}
				return false, nil, &rpcFailure{
					status:  status,
					code:    -32602,
					message: "_meta." + metaKeyProtocolVersion + " must be a non-empty string",
				}
			}
			metaVersion = version
		}
	}

	if metaVersion != "" && metaVersion != modernProtocolVersion && metaVersion != supportedProtocolVersion {
		return false, nil, &rpcFailure{
			status:  http.StatusBadRequest,
			code:    codeUnsupportedProtocolVersion,
			message: "Unsupported protocol version",
			data: map[string]any{
				"supported": []string{modernProtocolVersion, supportedProtocolVersion},
				"requested": metaVersion,
			},
		}
	}

	if headerVersion != modernProtocolVersion && metaVersion != modernProtocolVersion {
		return false, meta, nil
	}

	if headerVersion == "" {
		return false, nil, &rpcFailure{
			status:  http.StatusBadRequest,
			code:    codeHeaderMismatch,
			message: protocolVersionHeader + " header is required for " + modernProtocolVersion + " requests",
		}
	}
	if metaVersion == "" {
		return false, nil, &rpcFailure{
			status:  http.StatusBadRequest,
			code:    -32602,
			message: "_meta." + metaKeyProtocolVersion + " is required for " + modernProtocolVersion + " requests",
		}
	}
	if headerVersion != metaVersion {
		return false, nil, &rpcFailure{
			status:  http.StatusBadRequest,
			code:    codeHeaderMismatch,
			message: "header mismatch: " + protocolVersionHeader + " header does not match _meta." + metaKeyProtocolVersion,
		}
	}

	rawCaps, hasCaps := meta[metaKeyClientCapabilities]
	if !hasCaps {
		return false, nil, &rpcFailure{
			status:  http.StatusOK,
			code:    -32602,
			message: "_meta." + metaKeyClientCapabilities + " is required",
		}
	}
	if caps, ok := rawCaps.(map[string]any); !ok || caps == nil {
		return false, nil, &rpcFailure{
			status:  http.StatusOK,
			code:    -32602,
			message: "_meta." + metaKeyClientCapabilities + " must be an object",
		}
	}
	if rawInfo, hasInfo := meta[metaKeyClientInfo]; hasInfo {
		if info, ok := rawInfo.(map[string]any); !ok || info == nil {
			return false, nil, &rpcFailure{
				status:  http.StatusOK,
				code:    -32602,
				message: "_meta." + metaKeyClientInfo + " must be an object",
			}
		}
	}

	methodInHeader, present, err := singletonHeader(r.Header, methodHeader)
	if err != nil {
		return false, nil, &rpcFailure{
			status:  http.StatusBadRequest,
			code:    codeHeaderMismatch,
			message: err.Error(),
		}
	}
	if !present || methodInHeader == "" {
		return false, nil, &rpcFailure{
			status:  http.StatusBadRequest,
			code:    codeHeaderMismatch,
			message: "missing required " + methodHeader + " header",
		}
	}
	if methodInHeader != req.Method {
		return false, nil, &rpcFailure{
			status:  http.StatusBadRequest,
			code:    codeHeaderMismatch,
			message: "header mismatch: " + methodHeader + " header does not match body method",
		}
	}

	if req.Method == "tools/call" {
		nameInHeader, namePresent, err := singletonHeader(r.Header, nameHeader)
		if err != nil {
			return false, nil, &rpcFailure{
				status:  http.StatusBadRequest,
				code:    codeHeaderMismatch,
				message: err.Error(),
			}
		}
		if !namePresent {
			return false, nil, &rpcFailure{
				status:  http.StatusBadRequest,
				code:    codeHeaderMismatch,
				message: "missing required " + nameHeader + " header for tools/call",
			}
		}
		decodedName, ok := decodeHeaderValue(nameInHeader)
		if !ok {
			return false, nil, &rpcFailure{
				status:  http.StatusBadRequest,
				code:    codeHeaderMismatch,
				message: "header mismatch: " + nameHeader + " header contains invalid Base64 encoding",
			}
		}
		nameInBody, ok := req.Params["name"].(string)
		if !ok {
			return false, nil, &rpcFailure{
				status:  http.StatusOK,
				code:    -32602,
				message: "name must be a non-empty string",
			}
		}
		if decodedName != nameInBody {
			return false, nil, &rpcFailure{
				status:  http.StatusBadRequest,
				code:    codeHeaderMismatch,
				message: "header mismatch: " + nameHeader + " header does not match body name",
			}
		}
	}

	return true, meta, nil
}

func modernResponseMeta() map[string]any {
	return map[string]any{
		metaKeyServerInfo: map[string]any{
			"name":    serverImplementation,
			"version": serverVersion,
		},
	}
}

func discoverResult() map[string]any {
	return map[string]any{
		"resultType":        resultTypeComplete,
		"_meta":             modernResponseMeta(),
		"ttlMs":             0,
		"cacheScope":        "public",
		"supportedVersions": []string{modernProtocolVersion, supportedProtocolVersion},
		"capabilities":      map[string]any{"tools": map[string]any{}},
	}
}

func validateDiscoverParams(req jsonrpc.Request, meta map[string]any) *jsonrpc.RequestError {
	if paramsErr := rejectUnknownParams(req, "_meta"); paramsErr != nil {
		return paramsErr
	}
	return validateMetaKeys(req, meta,
		metaKeyProtocolVersion,
		metaKeyClientCapabilities,
		metaKeyClientInfo,
		"progressToken",
	)
}

func modernToolsListResult(listed []map[string]any) map[string]any {
	return map[string]any{
		"resultType": resultTypeComplete,
		"_meta":      modernResponseMeta(),
		"ttlMs":      0,
		"cacheScope": "public",
		"tools":      listed,
	}
}

func attachModernResultMeta(result map[string]any) map[string]any {
	result["resultType"] = resultTypeComplete
	result["_meta"] = modernResponseMeta()
	return result
}

func validateMetaKeys(req jsonrpc.Request, meta map[string]any, allowed ...string) *jsonrpc.RequestError {
	if meta == nil {
		return nil
	}
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, key := range allowed {
		allowedSet[key] = struct{}{}
	}
	for key := range meta {
		if _, ok := allowedSet[key]; !ok {
			return jsonrpc.InvalidParams(req.ID, "unknown _meta key")
		}
	}
	return nil
}

// initializeResult answers the `initialize` request.
//
// Version negotiation follows the lifecycle specification: a version this
// server supports is echoed back, and anything else is answered with the
// version it does support. A client that cannot speak that then disconnects,
// which is the clear failure — nothing is silently downgraded, and nothing
// about initialization grants any authority.
//
// The advertised capabilities are only what is implemented: tools, with no
// `listChanged` because this server sends no notifications at all.
func initializeResult() map[string]any {
	return map[string]any{
		"protocolVersion": supportedProtocolVersion,
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"serverInfo": map[string]any{
			"name":    serverImplementation,
			"version": serverVersion,
		},
	}
}

// validateInitializeParams checks the handshake's own arguments. A malformed
// handshake is a protocol error, not something to paper over with defaults.
func validateInitializeParams(req jsonrpc.Request) *jsonrpc.RequestError {
	if paramsErr := rejectUnknownParams(req, "protocolVersion", "capabilities", "clientInfo", "_meta"); paramsErr != nil {
		return paramsErr
	}
	version, present := req.Params["protocolVersion"]
	if !present {
		return jsonrpc.InvalidParams(req.ID, "protocolVersion is required")
	}
	if _, isString := version.(string); !isString {
		return jsonrpc.InvalidParams(req.ID, "protocolVersion must be a string")
	}
	for _, key := range []string{"capabilities", "clientInfo", "_meta"} {
		value, present := req.Params[key]
		if !present {
			continue
		}
		if object, isObject := value.(map[string]any); !isObject || object == nil {
			return jsonrpc.InvalidParams(req.ID, key+" must be an object")
		}
	}
	return nil
}

// notificationAllowed reports whether a method may legitimately arrive without
// a JSON-RPC id.
//
// Only the two lifecycle notifications may. Anything else without an id — most
// dangerously a `tools/call` — would otherwise be executed and then answered
// with a bare 202 the caller cannot read: a mutation would run, its one-time
// approval token would be spent, and neither the result nor the failure would
// reach anyone. Such a request is also uncancellable, since a notification has
// no id for `notifications/cancelled` to name. It is dropped instead.
func notificationAllowed(method string) bool {
	return method == "notifications/initialized" || method == "notifications/cancelled"
}

// callToolResult shapes a tool's own return value as the CallToolResult the
// protocol defines, so a stock client can actually read the answer.
//
// A bare JSON-RPC result carrying the tool's own keys decodes into an EMPTY
// CallToolResult in a conforming client: `content` and `structuredContent` are
// the only fields it looks at. The tool's map therefore moves into
// `structuredContent`, and the specification's backwards-compatibility advice
// — a tool returning structured content SHOULD also return the serialized JSON
// in a text block — supplies `content`.
//
// The duplication is real and is measured, not waved away: both
// representations of the same payload travel together, and the serialized copy
// is escaped a second time, so the worst case — a 64 Ki-character `system.echo`
// whose every character escapes to six bytes — is 852,104 bytes against the
// 1 MiB limit writeJSONRPCStatus enforces, where the bare map would have been
// 393,227. This module's own response-budget test builds its envelope from
// callToolResult and additionally asserts that both copies are still there, so
// dropping either one, or measuring the bare map again, fails that test rather
// than silently narrowing the margin at runtime.
//
// Turing's own runtime is unaffected: its client unwraps `structuredContent`
// back to this same map, so every existing caller sees exactly what it saw
// before.
func callToolResult(result map[string]any) map[string]any {
	encoded, err := json.Marshal(result)
	if err != nil {
		// Unreachable for the maps these tools build, and a tool result that
		// cannot be encoded has nothing to send either way.
		encoded = []byte("{}")
	}
	return map[string]any{
		"content":           []any{map[string]any{"type": "text", "text": string(encoded)}},
		"structuredContent": result,
		"isError":           false,
	}
}
