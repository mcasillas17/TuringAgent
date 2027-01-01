package mcpwire

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

const (
	base64HeaderPrefix = "=?base64?"
	base64HeaderSuffix = "?="

	// MaxParamHeadersPerTool caps how many x-mcp-header parameter mirrors one
	// tool schema may declare.
	MaxParamHeadersPerTool = 16

	// MaxParamHeaderValueBytes caps an encoded Mcp-Param-* header value.
	MaxParamHeaderValueBytes = 4096

	// MaxSchemaWalkDepth bounds recursive schema inspection for x-mcp-header
	// and external $ref checks.
	MaxSchemaWalkDepth = 32

	maxSafeInteger = 1<<53 - 1
	minSafeInteger = -(1<<53 - 1)
)

// DiscoverOutcome classifies a server/discover response.
type DiscoverOutcome int

const (
	DiscoverModern DiscoverOutcome = iota
	DiscoverFallbackLegacy
)

// ModernCapabilityOptions controls which optional MCP 2026-07-28 client
// capabilities are advertised on per-request _meta. Capabilities are
// advertised ONLY when explicitly enabled and supported for the call.
// URLElicitationEnabled has no effect unless FormElicitationEnabled is also
// true.
type ModernCapabilityOptions struct {
	TasksEnabled           bool
	FormElicitationEnabled bool
	URLElicitationEnabled  bool
}

// ModernClientCapabilities builds the per-request client capabilities map for
// MCP 2026-07-28. Capabilities are advertised only when Turing implements them.
func ModernClientCapabilities(tasksEnabled bool) map[string]any {
	return ModernClientCapabilitiesWithOptions(ModernCapabilityOptions{
		TasksEnabled: tasksEnabled,
	})
}

// ModernClientCapabilitiesWithOptions builds the per-request client
// capabilities map for MCP 2026-07-28. Form elicitation advertises `"form": {}`
// only when FormElicitationEnabled is true; `"url": {}` is advertised ONLY
// when BOTH FormElicitationEnabled and URLElicitationEnabled are true.
func ModernClientCapabilitiesWithOptions(opts ModernCapabilityOptions) map[string]any {
	caps := make(map[string]any, 2)
	if opts.TasksEnabled {
		caps["extensions"] = map[string]any{
			TasksExtensionKey: map[string]any{},
		}
	}
	if opts.FormElicitationEnabled {
		elicit := map[string]any{
			ElicitationModeForm: map[string]any{},
		}
		if opts.URLElicitationEnabled {
			elicit[ElicitationModeURL] = map[string]any{}
		}
		caps["elicitation"] = elicit
	}
	return caps
}

// ModernRequestParams returns a shallow clone of params with the required
// 2026-07-28 per-request _meta keys populated without mutating caller maps.
func ModernRequestParams(
	params map[string]any,
	version string,
	clientName string,
	clientVersion string,
	tasksEnabled bool,
) map[string]any {
	return ModernRequestParamsWithOptions(params, version, clientName, clientVersion, ModernCapabilityOptions{
		TasksEnabled: tasksEnabled,
	})
}

// ModernRequestParamsWithOptions returns a shallow clone of params with the
// required 2026-07-28 per-request _meta keys populated for opts.
func ModernRequestParamsWithOptions(
	params map[string]any,
	version string,
	clientName string,
	clientVersion string,
	opts ModernCapabilityOptions,
) map[string]any {
	out := make(map[string]any, len(params)+1)
	for key, value := range params {
		out[key] = value
	}
	meta := make(map[string]any, 4)
	if existing, ok := out["_meta"].(map[string]any); ok {
		for key, value := range existing {
			meta[key] = value
		}
	}
	meta[MetaKeyProtocolVersion] = version
	meta[MetaKeyClientCapabilities] = ModernClientCapabilitiesWithOptions(opts)
	meta[MetaKeyClientInfo] = map[string]any{
		"name":    clientName,
		"version": clientVersion,
	}
	out["_meta"] = meta
	return out
}

// DiscoverParams builds the params for a modern 2026-07-28 server/discover call.
func DiscoverParams(clientName, clientVersion string, tasksEnabled bool) map[string]any {
	return DiscoverParamsWithOptions(clientName, clientVersion, ModernCapabilityOptions{
		TasksEnabled: tasksEnabled,
	})
}

// DiscoverParamsWithOptions builds the params for a modern 2026-07-28
// server/discover call with explicit capability options.
func DiscoverParamsWithOptions(clientName, clientVersion string, opts ModernCapabilityOptions) map[string]any {
	return ModernRequestParamsWithOptions(nil, ModernProtocolVersion, clientName, clientVersion, opts)
}

// SetModernRequestHeaders sets the MCP 2026-07-28 HTTP routing headers
// (Mcp-Protocol-Version, Mcp-Method, optional Mcp-Name, and validated
// Mcp-Param-* parameter mirrors) and ensures Mcp-Session-Id is absent.
func SetModernRequestHeaders(
	req *http.Request,
	version string,
	method string,
	name string,
	hasName bool,
	paramHeaders map[string]string,
) {
	req.Header.Del(SessionHeader)
	req.Header.Set(ProtocolVersionHeader, version)
	req.Header.Set(MethodHeader, method)
	if hasName {
		if encoded, ok := EncodeHeaderValue(name); ok {
			req.Header.Set(NameHeader, encoded)
		}
	}
	for headerName, value := range paramHeaders {
		if !strings.HasPrefix(headerName, ParamHeaderPrefix) {
			continue
		}
		suffix := strings.TrimPrefix(headerName, ParamHeaderPrefix)
		if ValidateHeaderTokenName(suffix) != nil {
			continue
		}
		if len(value) > MaxParamHeaderValueBytes {
			continue
		}
		req.Header.Set(headerName, value)
	}
}

// NegotiateDiscoverResult evaluates a server/discover JSON-RPC result object.
//
// It returns:
//   - (DiscoverModern, ModernProtocolVersion, nil) when the server supports
//     2026-07-28 and advertises a tools capability.
//   - (DiscoverFallbackLegacy, "", nil) when the server does not list
//     2026-07-28 in supportedVersions, but does list 2025-11-25.
//   - an error (ErrToolsNotAdvertised, ErrUnsupportedProtocolVersion, or
//     ErrUnsupportedResultType) when the server is modern and unusable.
func NegotiateDiscoverResult(result map[string]any) (DiscoverOutcome, string, error) {
	if rawRT, present := result["resultType"]; present {
		rt, ok := rawRT.(string)
		if !ok || rt != ResultTypeComplete {
			return 0, "", ErrUnsupportedResultType
		}
	}
	rawVersions, present := result["supportedVersions"]
	if !present {
		return 0, "", fmt.Errorf("%w: server/discover declared no supportedVersions", ErrUnsupportedProtocolVersion)
	}
	entries, ok := rawVersions.([]any)
	if !ok {
		return 0, "", fmt.Errorf("%w: server/discover supportedVersions must be an array", ErrUnsupportedProtocolVersion)
	}
	versions := make([]string, 0, len(entries))
	for _, entry := range entries {
		version, isString := entry.(string)
		if !isString {
			return 0, "", fmt.Errorf("%w: server/discover supportedVersions entries must be strings", ErrUnsupportedProtocolVersion)
		}
		versions = append(versions, version)
	}
	if slices.Contains(versions, ModernProtocolVersion) {
		if !advertisesTools(result) {
			return 0, "", ErrToolsNotAdvertised
		}
		return DiscoverModern, ModernProtocolVersion, nil
	}
	if slices.Contains(versions, ProtocolVersion) {
		return DiscoverFallbackLegacy, "", nil
	}
	return 0, "", fmt.Errorf("%w: server supports neither %s nor %s", ErrUnsupportedProtocolVersion, ModernProtocolVersion, ProtocolVersion)
}

// ShouldFallbackFromDiscoverError decides whether a failure from probing
// server/discover warrants falling back to the legacy 2025-11-25 initialize
// handshake.
//
// Recognized modern errors (-32020 header mismatch, -32021 missing required
// client capabilities, -32022 without 2025-11-25 in data.supported, and the
// rest of the reserved -32099..-32020 range) and authentication/server/
// transport errors NEVER fall back to legacy. Legacy servers answering HTTP
// 400/404/405/422 (with plain text OR a non-reserved JSON-RPC error such as
// -32000 "Server not initialized") or JSON-RPC -32601/-32600/-32602 DO fall
// back cleanly.
func ShouldFallbackFromDiscoverError(err error) bool {
	if err == nil {
		return false
	}
	var httpErr *PeerHTTPError
	hasHTTP := errors.As(err, &httpErr) && httpErr != nil
	var rpcErr JSONRPCError
	if errors.As(err, &rpcErr) {
		switch rpcErr.Code {
		case CodeUnsupportedProtocolVersion:
			supported, ok := rpcErr.SupportedVersions()
			return ok && slices.Contains(supported, ProtocolVersion)
		case -32601, -32600, -32602:
			return true
		default:
			if rpcErr.IsModernReservedCode() {
				return false
			}
			// Legacy peers (e.g. TypeScript MCP SDK) commonly reject a
			// pre-initialize probe or unknown protocol header with HTTP 400
			// and JSON-RPC -32000. Safe to fall back when the HTTP status is
			// a client-rejection status (never 401/403/5xx).
			if hasHTTP && isLegacyDiscoverFallbackHTTPStatus(httpErr.StatusCode) {
				return true
			}
			return false
		}
	}
	if hasHTTP {
		return isLegacyDiscoverFallbackHTTPStatus(httpErr.StatusCode)
	}
	return false
}

func isLegacyDiscoverFallbackHTTPStatus(statusCode int) bool {
	switch statusCode {
	case http.StatusBadRequest, http.StatusNotFound, http.StatusMethodNotAllowed, http.StatusUnprocessableEntity:
		return true
	default:
		return false
	}
}

// ClassifyToolResult validates and returns the resultType of a tools/call
// response. Unexpected input_required, unexpected task handles when tasks are
// disabled, or unknown resultType values fail closed.
func ClassifyToolResult(result map[string]any, era ProtocolEra, tasksEnabled bool) (string, error) {
	return ClassifyToolResultWithOptions(result, era, ModernCapabilityOptions{
		TasksEnabled: tasksEnabled,
	})
}

// ClassifyToolResultWithOptions validates and returns the resultType of a
// tools/call response under explicit capability options.
func ClassifyToolResultWithOptions(result map[string]any, era ProtocolEra, opts ModernCapabilityOptions) (string, error) {
	rawRT, present := result["resultType"]
	if !present {
		return ResultTypeComplete, nil
	}
	rt, ok := rawRT.(string)
	if !ok {
		return "", ErrUnsupportedResultType
	}
	switch rt {
	case "", ResultTypeComplete:
		return ResultTypeComplete, nil
	case ResultTypeInputRequired:
		if era != EraModern || !opts.FormElicitationEnabled {
			return "", ErrUnexpectedInputRequired
		}
		return ResultTypeInputRequired, nil
	case ResultTypeTask:
		if era != EraModern || !opts.TasksEnabled {
			return "", ErrUnexpectedTaskResult
		}
		return ResultTypeTask, nil
	default:
		return "", ErrUnsupportedResultType
	}
}

// CheckToolExecutionSupport inspects a discovered tool's optional execution
// descriptor. A tool with execution.taskSupport == "required" is refused when
// allowTasks is false so Turing never offers a tool it cannot invoke.
func CheckToolExecutionSupport(tool map[string]any, allowTasks bool) error {
	rawExec, present := tool["execution"]
	if !present || rawExec == nil {
		return nil
	}
	execObj, ok := rawExec.(map[string]any)
	if !ok {
		return ErrInvalidToolExecution
	}
	rawSupport, present := execObj["taskSupport"]
	if !present || rawSupport == nil {
		return nil
	}
	support, ok := rawSupport.(string)
	if !ok {
		return ErrInvalidToolExecution
	}
	switch support {
	case "required":
		if !allowTasks {
			return ErrLegacyTaskRequiredTool
		}
		return nil
	case "optional", "forbidden", "":
		return nil
	default:
		return ErrInvalidToolExecution
	}
}

// ValidateToolSchemaRefs enforces bounded schema nesting and refuses external
// $ref URLs (e.g. http://, https://, file://) so schema processing never
// dereferences remote resources.
func ValidateToolSchemaRefs(schema any) error {
	return validateSchemaRefsDepth(schema, 0)
}

func validateSchemaRefsDepth(node any, depth int) error {
	if depth > MaxSchemaWalkDepth {
		return errors.New("tool schema exceeds maximum nesting depth")
	}
	switch typed := node.(type) {
	case map[string]any:
		if rawRef, present := typed["$ref"]; present {
			ref, ok := rawRef.(string)
			if !ok {
				return errors.New("tool schema $ref must be a string")
			}
			lower := strings.ToLower(strings.TrimSpace(ref))
			if lower != "" && !strings.HasPrefix(lower, "#") {
				return errors.New("tool schema must not use external $ref")
			}
		}
		for _, value := range typed {
			if err := validateSchemaRefsDepth(value, depth+1); err != nil {
				return err
			}
		}
	case []any:
		for _, item := range typed {
			if err := validateSchemaRefsDepth(item, depth+1); err != nil {
				return err
			}
		}
	}
	return nil
}

func parseInt64Value(raw any) (int64, bool) {
	switch value := raw.(type) {
	case int64:
		return value, true
	case int:
		return int64(value), true
	case json.Number:
		parsed, err := value.Int64()
		if err == nil {
			return parsed, true
		}
		f, err := value.Float64()
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f != math.Trunc(f) || f < minSafeInteger || f > maxSafeInteger {
			return 0, false
		}
		return int64(f), true
	case float64:
		if math.IsNaN(value) || math.IsInf(value, 0) || value != math.Trunc(value) || value < minSafeInteger || value > maxSafeInteger {
			return 0, false
		}
		return int64(value), true
	default:
		return 0, false
	}
}

// ParamHeaderBinding maps a schema property path to its Mcp-Param-* header name.
type ParamHeaderBinding struct {
	Path   []string
	Header string
}

var (
	paramSubschemaKeywords = []string{
		"additionalItems", "additionalProperties", "allOf", "anyOf", "contains",
		"contentSchema", "else", "if", "items", "not", "oneOf", "prefixItems",
		"propertyNames", "then", "unevaluatedItems", "unevaluatedProperties",
	}
	paramSubschemaMapKeywords = []string{
		"$defs", "definitions", "dependencies", "dependentSchemas", "patternProperties",
	}
)

// ValidateHeaderTokenName checks that name is a non-empty RFC 9110 HTTP token
// (1*tchar) of at most 64 bytes.
func ValidateHeaderTokenName(name string) error {
	if name == "" || len(name) > 64 {
		return errors.New("HTTP header name must be between 1 and 64 bytes")
	}
	for _, r := range name {
		if !isHTTPTChar(r) {
			return errors.New("HTTP header name contains invalid characters")
		}
	}
	return nil
}

func isHTTPTChar(c rune) bool {
	if (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
		return true
	}
	switch c {
	case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	}
	return false
}

// ValidateParamHeaderAnnotations verifies SEP-2243 x-mcp-header rules:
// annotations may appear only on primitive properties (string, integer,
// boolean) reached from the schema root via "properties" alone, with valid,
// unique (case-insensitive) HTTP token names and within MaxParamHeadersPerTool.
func ValidateParamHeaderAnnotations(schema map[string]any) error {
	if schema == nil {
		return nil
	}
	if _, present := schema["x-mcp-header"]; present {
		return errors.New("x-mcp-header cannot be applied to the schema root")
	}
	if err := checkParamHeaderPlacement(schema, true, 0); err != nil {
		return err
	}
	props, _ := schema["properties"].(map[string]any)
	if len(props) == 0 {
		return nil
	}
	seen := make(map[string]struct{})
	return validateParamHeadersIn(props, seen, 0)
}

func checkParamHeaderPlacement(node any, reachable bool, depth int) error {
	if depth > MaxSchemaWalkDepth {
		return errors.New("tool schema exceeds maximum nesting depth")
	}
	m, ok := node.(map[string]any)
	if !ok {
		return nil
	}
	if _, present := m["x-mcp-header"]; present && !reachable {
		return errors.New(`x-mcp-header is only allowed on properties reached through "properties" alone`)
	}
	if props, ok := m["properties"].(map[string]any); ok {
		for _, prop := range props {
			if err := checkParamHeaderPlacement(prop, reachable, depth+1); err != nil {
				return err
			}
		}
	}
	for _, kw := range paramSubschemaKeywords {
		switch v := m[kw].(type) {
		case map[string]any:
			if err := checkParamHeaderPlacement(v, false, depth+1); err != nil {
				return err
			}
		case []any:
			for _, sub := range v {
				if err := checkParamHeaderPlacement(sub, false, depth+1); err != nil {
					return err
				}
			}
		}
	}
	for _, kw := range paramSubschemaMapKeywords {
		if subs, ok := m[kw].(map[string]any); ok {
			for _, sub := range subs {
				if err := checkParamHeaderPlacement(sub, false, depth+1); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func validateParamHeadersIn(props map[string]any, seen map[string]struct{}, depth int) error {
	if depth > MaxSchemaWalkDepth {
		return errors.New("tool schema exceeds maximum nesting depth")
	}
	for _, rawProp := range props {
		prop, ok := rawProp.(map[string]any)
		if !ok {
			continue
		}
		if rawHeader, present := prop["x-mcp-header"]; present {
			headerName, isString := rawHeader.(string)
			if !isString {
				return errors.New("x-mcp-header must be a string")
			}
			if err := ValidateHeaderTokenName(headerName); err != nil {
				return err
			}
			typeName, isTypeString := prop["type"].(string)
			if !isTypeString || (typeName != "string" && typeName != "integer" && typeName != "boolean") {
				return errors.New("x-mcp-header can only be applied to string, integer, or boolean properties")
			}
			lower := strings.ToLower(headerName)
			if _, duplicate := seen[lower]; duplicate {
				return errors.New("duplicate x-mcp-header annotation")
			}
			seen[lower] = struct{}{}
			if len(seen) > MaxParamHeadersPerTool {
				return fmt.Errorf("tool declares more than %d x-mcp-header annotations", MaxParamHeadersPerTool)
			}
		}
		if nested, ok := prop["properties"].(map[string]any); ok && len(nested) > 0 {
			if err := validateParamHeadersIn(nested, seen, depth+1); err != nil {
				return err
			}
		}
	}
	return nil
}

// ExtractParamHeaderAnnotations returns validated x-mcp-header bindings from
// a tool's inputSchema. Invalid schemas return nil.
func ExtractParamHeaderAnnotations(schema map[string]any) []ParamHeaderBinding {
	if err := ValidateParamHeaderAnnotations(schema); err != nil {
		return nil
	}
	props, _ := schema["properties"].(map[string]any)
	if len(props) == 0 {
		return nil
	}
	var out []ParamHeaderBinding
	collectParamHeaderBindings(props, nil, &out, 0)
	return out
}

func collectParamHeaderBindings(props map[string]any, prefix []string, out *[]ParamHeaderBinding, depth int) {
	if depth > MaxSchemaWalkDepth {
		return
	}
	for name, rawProp := range props {
		prop, ok := rawProp.(map[string]any)
		if !ok {
			continue
		}
		path := make([]string, len(prefix)+1)
		copy(path, prefix)
		path[len(prefix)] = name
		if headerName, ok := prop["x-mcp-header"].(string); ok && headerName != "" {
			*out = append(*out, ParamHeaderBinding{Path: path, Header: headerName})
		}
		if nested, ok := prop["properties"].(map[string]any); ok && len(nested) > 0 {
			collectParamHeaderBindings(nested, path, out, depth+1)
		}
	}
}

// BuildParamHeaders builds Mcp-Param-* HTTP headers for matching primitive
// arguments according to validated bindings.
func BuildParamHeaders(bindings []ParamHeaderBinding, args map[string]any) map[string]string {
	if len(bindings) == 0 || len(args) == 0 {
		return nil
	}
	headers := make(map[string]string, len(bindings))
	for _, binding := range bindings {
		value, found := lookupArgPath(args, binding.Path)
		if !found || value == nil {
			continue
		}
		encoded, ok := EncodeHeaderValue(value)
		if !ok || len(encoded) > MaxParamHeaderValueBytes {
			continue
		}
		headers[ParamHeaderPrefix+binding.Header] = encoded
	}
	if len(headers) == 0 {
		return nil
	}
	return headers
}

func lookupArgPath(args map[string]any, path []string) (any, bool) {
	if len(path) == 0 {
		return nil, false
	}
	var current any = args
	for _, segment := range path {
		object, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		next, exists := object[segment]
		if !exists {
			return nil, false
		}
		current = next
	}
	return current, true
}

// EncodeHeaderValue formats a string, bool, or safe integer value as a SEP-2243
// header value, using =?base64?...?= for non-ASCII, control characters,
// leading/trailing whitespace, or strings colliding with the sentinel wrapper.
func EncodeHeaderValue(value any) (string, bool) {
	var text string
	switch v := value.(type) {
	case string:
		text = v
	case bool:
		text = strconv.FormatBool(v)
	case int:
		text = strconv.Itoa(v)
	case int64:
		if v < minSafeInteger || v > maxSafeInteger {
			return "", false
		}
		text = strconv.FormatInt(v, 10)
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) || v != math.Trunc(v) || v < minSafeInteger || v > maxSafeInteger {
			return "", false
		}
		text = strconv.FormatInt(int64(v), 10)
	case json.Number:
		i, ok := parseInt64Value(v)
		if !ok {
			return "", false
		}
		text = strconv.FormatInt(i, 10)
	default:
		return "", false
	}
	if requiresBase64HeaderEncoding(text) {
		return base64HeaderPrefix + base64.StdEncoding.EncodeToString([]byte(text)) + base64HeaderSuffix, true
	}
	return text, true
}

// DecodeHeaderValue decodes a SEP-2243 header value, unwrapping =?base64?...?=
// when present.
func DecodeHeaderValue(headerValue string) (string, bool) {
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

func requiresBase64HeaderEncoding(s string) bool {
	if len(s) == 0 {
		return false
	}
	if s[0] == ' ' || s[0] == '\t' || s[len(s)-1] == ' ' || s[len(s)-1] == '\t' {
		return true
	}
	for _, r := range s {
		if r < 0x20 || r > 0x7E {
			return true
		}
	}
	if strings.HasPrefix(s, base64HeaderPrefix) && strings.HasSuffix(s, base64HeaderSuffix) {
		return true
	}
	return false
}
