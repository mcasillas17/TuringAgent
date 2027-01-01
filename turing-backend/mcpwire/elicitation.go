package mcpwire

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/mail"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	// ElicitationModeForm and ElicitationModeURL are the MCP 2026-07-28
	// elicitation/create mode values. Form mode is the baseline MCPP-007 mode;
	// URL mode requires explicit opt-in and is refused fail-closed without
	// downgrading to a form whenever disabled.
	ElicitationModeForm = "form"
	ElicitationModeURL  = "url"

	// ElicitationActionAccept, ElicitationActionDecline, and
	// ElicitationActionCancel are the MCP 2026-07-28 ElicitResult actions.
	ElicitationActionAccept  = "accept"
	ElicitationActionDecline = "decline"
	ElicitationActionCancel  = "cancel"

	// Strict MCPP-007 bounds on peer-supplied MRTR / task elicitation prompts
	// and user-supplied responses.
	MaxElicitationRounds               = 3
	MaxElicitationRequestsPerRound     = 4
	MaxURLElicitationRequestsPerRound  = 1
	MaxElicitationURLBytes             = 2048
	MaxElicitationInputKeyBytes        = 128
	MaxElicitationMessageBytes         = 1024
	MaxElicitationRequestStateBytes    = 16 * 1024
	MaxElicitationFieldsPerRequest     = 20
	MaxElicitationTotalFieldsPerRound  = 32
	MaxElicitationFieldNameBytes       = 128
	MaxElicitationFieldTitleBytes      = 128
	MaxElicitationFieldDescBytes       = 512
	MaxElicitationFieldSchemaBytes     = 4096
	MaxElicitationRequestedSchemaBytes = 16 * 1024
	MaxElicitationEnumOptions          = 50
	MaxElicitationEnumOptionBytes      = 256
	MaxElicitationAnswerValueBytes     = 4096
	MaxElicitationTotalAnswerBytes     = 16 * 1024
)

// ElicitationParseOptions controls optional MCP 2026-07-28 elicitation modes
// accepted when decoding peer inputRequests. AllowURLMode defaults to false
// and fails closed with ErrElicitationURLModeUnsupported unless opted in.
type ElicitationParseOptions struct {
	AllowURLMode bool
}

// ElicitationEnumOption is one selectable choice in a single-select or
// multi-select MCP form elicitation field.
type ElicitationEnumOption struct {
	Value string `json:"value"`
	Title string `json:"title,omitempty"`
}

// ElicitationField is one validated, bounded primitive property from an MCP
// 2026-07-28 form elicitation requestedSchema.
type ElicitationField struct {
	Name        string                  `json:"name"`
	Type        string                  `json:"type"`
	Title       string                  `json:"title,omitempty"`
	Description string                  `json:"description,omitempty"`
	Required    bool                    `json:"required"`
	Format      string                  `json:"format,omitempty"`
	MinLength   *int64                  `json:"minLength,omitempty"`
	MaxLength   *int64                  `json:"maxLength,omitempty"`
	Minimum     *float64                `json:"minimum,omitempty"`
	Maximum     *float64                `json:"maximum,omitempty"`
	MinItems    *int64                  `json:"minItems,omitempty"`
	MaxItems    *int64                  `json:"maxItems,omitempty"`
	EnumOptions []ElicitationEnumOption `json:"enumOptions,omitempty"`
	MultiSelect bool                    `json:"multiSelect,omitempty"`
	Default     any                     `json:"default,omitempty"`
}

// ElicitationFormRequest is one validated elicitation/create (mode: "form" or
// opt-in mode: "url") entry from an MCP 2026-07-28 inputRequests map.
//
// URL carries the transient validated HTTPS URL for URL-mode entries and is
// tagged `json:"-"` so it is NEVER serialized into requests_json, events, or
// plaintext storage (orchestrator persists it sealed separately).
type ElicitationFormRequest struct {
	Key                   string             `json:"key"`
	Mode                  string             `json:"mode,omitempty"`
	Message               string             `json:"message"`
	Fields                []ElicitationField `json:"fields,omitempty"`
	URL                   string             `json:"-"`
	TargetHost            string             `json:"targetHost,omitempty"`
	ExternalElicitationID string             `json:"externalElicitationId,omitempty"`
}

// EffectiveMode returns "url" for URL-mode elicitation entries and "form"
// otherwise.
func (r ElicitationFormRequest) EffectiveMode() string {
	if r.Mode == ElicitationModeURL {
		return ElicitationModeURL
	}
	return ElicitationModeForm
}

// InputRequiredPayload is a decoded MCP 2026-07-28 resultType="input_required"
// MRTR payload. RequestState is an opaque server-owned token that MUST be
// stored sealed, echoed verbatim iff HasRequestState is true, and NEVER
// exposed in logs, errors, events, chat, or public APIs.
type InputRequiredPayload struct {
	Requests        []ElicitationFormRequest
	RequestState    string
	HasRequestState bool
}

// ParseInputRequiredResult validates and decodes a modern 2026-07-28
// resultType="input_required" response from tools/call in form-only mode.
//
// Fail-closed guarantees:
//   - Refuses URL-mode requests (or any request carrying params.url) without
//     downgrading to a form.
//   - Refuses non-elicitation server requests (sampling/roots).
//   - Refuses form fields that ask for sensitive credentials (passwords, API
//     keys, access/refresh/bearer tokens, private keys, payment credentials).
//   - Enforces strict bounds on request count, field count, schema bytes,
//     message bytes, input key bytes, and opaque requestState bytes.
//   - Redacts requestState (and caller-provided secrets) from peer messages
//     before truncation and never interpolates requestState into errors.
func ParseInputRequiredResult(raw map[string]any, redact func(string) string) (InputRequiredPayload, error) {
	return ParseInputRequiredResultWithOptions(raw, redact, ElicitationParseOptions{})
}

// ParseInputRequiredResultWithOptions validates and decodes a modern
// 2026-07-28 resultType="input_required" response from tools/call under
// explicit mode options. URL mode is accepted ONLY when opts.AllowURLMode is
// true; otherwise URL-mode entries fail closed with
// ErrElicitationURLModeUnsupported and are never downgraded to a form.
func ParseInputRequiredResultWithOptions(
	raw map[string]any,
	redact func(string) string,
	opts ElicitationParseOptions,
) (InputRequiredPayload, error) {
	rt, ok := raw["resultType"].(string)
	if !ok || rt != ResultTypeInputRequired {
		return InputRequiredPayload{}, ErrUnsupportedResultType
	}
	var out InputRequiredPayload
	if rawState, present := raw["requestState"]; present && rawState != nil {
		state, ok := rawState.(string)
		if !ok {
			return InputRequiredPayload{}, fmt.Errorf("%w: requestState must be a string", ErrElicitationInvalidSchema)
		}
		if len(state) > MaxElicitationRequestStateBytes {
			return InputRequiredPayload{}, fmt.Errorf("%w: requestState exceeds %d bytes", ErrElicitationInvalidSchema, MaxElicitationRequestStateBytes)
		}
		out.RequestState = state
		out.HasRequestState = true
	}

	effectiveRedact := func(text string) string {
		if out.RequestState != "" {
			text = strings.ReplaceAll(text, out.RequestState, "[redacted]")
		}
		if redact != nil {
			text = redact(text)
		}
		return text
	}

	rawRequests, present := raw["inputRequests"]
	if !present || rawRequests == nil {
		return InputRequiredPayload{}, fmt.Errorf("%w: input_required must contain inputRequests", ErrElicitationInvalidSchema)
	}
	reqMap, ok := rawRequests.(map[string]any)
	if !ok {
		return InputRequiredPayload{}, fmt.Errorf("%w: inputRequests must be an object", ErrElicitationInvalidSchema)
	}
	requests, err := ParseInputRequiredRequestsWithOptions(reqMap, effectiveRedact, opts)
	if err != nil {
		return InputRequiredPayload{}, err
	}
	out.Requests = requests
	return out, nil
}

// ParseInputRequiredFormRequests validates and parses an MCP 2026-07-28
// inputRequests map in form-only mode (refusing URL mode fail-closed).
func ParseInputRequiredFormRequests(rawRequests map[string]any, redact func(string) string) ([]ElicitationFormRequest, error) {
	return ParseInputRequiredRequestsWithOptions(rawRequests, redact, ElicitationParseOptions{})
}

// ParseInputRequiredRequestsWithOptions validates and parses an MCP 2026-07-28
// inputRequests map from either an MRTR tools/call response or a tasks/get
// status="input_required" response under explicit mode options.
//
// Mixing form and URL prompts within one round is refused fail-closed, and a
// URL-mode round is bounded to at most MaxURLElicitationRequestsPerRound (1).
func ParseInputRequiredRequestsWithOptions(
	rawRequests map[string]any,
	redact func(string) string,
	opts ElicitationParseOptions,
) ([]ElicitationFormRequest, error) {
	if len(rawRequests) == 0 {
		return nil, fmt.Errorf("%w: inputRequests must contain at least one request", ErrElicitationInvalidSchema)
	}
	if len(rawRequests) > MaxElicitationRequestsPerRound {
		return nil, fmt.Errorf("%w: inputRequests exceeds maximum of %d entries", ErrElicitationInvalidSchema, MaxElicitationRequestsPerRound)
	}

	keys := make([]string, 0, len(rawRequests))
	for key := range rawRequests {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	totalFields := 0
	requests := make([]ElicitationFormRequest, 0, len(keys))
	roundMode := ""
	for _, key := range keys {
		if err := validateElicitationIdentifier(key, MaxElicitationInputKeyBytes, "inputRequest key"); err != nil {
			return nil, err
		}
		if containsRedactedSecret(key, redact) {
			return nil, fmt.Errorf("%w: inputRequest key echoed a redacted secret", ErrElicitationInvalidSchema)
		}
		entry, ok := rawRequests[key].(map[string]any)
		if !ok || entry == nil {
			return nil, fmt.Errorf("%w: inputRequest entry must be an object", ErrElicitationInvalidSchema)
		}
		method, ok := entry["method"].(string)
		if !ok || method == "" {
			return nil, fmt.Errorf("%w: inputRequest entry is missing method", ErrElicitationInvalidSchema)
		}
		if method != MethodElicitationCreate {
			return nil, fmt.Errorf("%w: %q is not supported", ErrElicitationUnsupportedRequestMethod, SanitizePeerText(method, 64))
		}
		params, ok := entry["params"].(map[string]any)
		if !ok || params == nil {
			return nil, fmt.Errorf("%w: elicitation/create params must be an object", ErrElicitationInvalidSchema)
		}
		var (
			parsed ElicitationFormRequest
			err    error
		)
		if isURLModeParams(params) {
			if !opts.AllowURLMode {
				return nil, ErrElicitationURLModeUnsupported
			}
			parsed, err = parseURLElicitationParams(key, params, redact)
		} else {
			parsed, err = parseFormElicitationParams(key, params, redact)
		}
		if err != nil {
			return nil, err
		}
		entryMode := parsed.EffectiveMode()
		if roundMode == "" {
			roundMode = entryMode
		} else if roundMode != entryMode {
			return nil, fmt.Errorf("%w: cannot mix form and url elicitation modes in one round", ErrElicitationInvalidSchema)
		}
		totalFields += len(parsed.Fields)
		if totalFields > MaxElicitationTotalFieldsPerRound {
			return nil, fmt.Errorf("%w: total fields across round exceeds %d", ErrElicitationInvalidSchema, MaxElicitationTotalFieldsPerRound)
		}
		requests = append(requests, parsed)
	}
	if roundMode == ElicitationModeURL && len(requests) > MaxURLElicitationRequestsPerRound {
		return nil, fmt.Errorf("%w: URL-mode elicitation round allows at most %d request", ErrElicitationInvalidSchema, MaxURLElicitationRequestsPerRound)
	}
	return requests, nil
}

func isURLModeParams(params map[string]any) bool {
	if rawURL, hasURL := params["url"]; hasURL && rawURL != nil {
		return true
	}
	if rawMode, hasMode := params["mode"]; hasMode && rawMode != nil {
		if mode, ok := rawMode.(string); ok && mode == ElicitationModeURL {
			return true
		}
	}
	return false
}

func parseURLElicitationParams(key string, params map[string]any, redact func(string) string) (ElicitationFormRequest, error) {
	mode, ok := params["mode"].(string)
	if !ok || mode != ElicitationModeURL {
		return ElicitationFormRequest{}, fmt.Errorf("%w: URL-mode elicitation requires mode \"url\"", ErrElicitationInvalidSchema)
	}
	if rawSchema, hasSchema := params["requestedSchema"]; hasSchema && rawSchema != nil {
		return ElicitationFormRequest{}, fmt.Errorf("%w: URL-mode elicitation must not carry requestedSchema", ErrElicitationInvalidSchema)
	}

	rawURL, ok := params["url"].(string)
	if !ok || rawURL == "" {
		return ElicitationFormRequest{}, fmt.Errorf("%w: url is required", ErrElicitationInvalidURL)
	}
	if containsRedactedSecret(rawURL, redact) {
		return ElicitationFormRequest{}, fmt.Errorf("%w: url echoed a redacted secret", ErrElicitationInvalidURL)
	}
	hostHint, err := ValidateElicitationURLStructure(rawURL)
	if err != nil {
		return ElicitationFormRequest{}, err
	}

	rawMsg, ok := params["message"].(string)
	if !ok {
		return ElicitationFormRequest{}, fmt.Errorf("%w: elicitation message is required", ErrElicitationInvalidSchema)
	}
	if redact != nil {
		rawMsg = redact(rawMsg)
	}
	// Scrub any echo of the target URL or its sensitive query parameters from
	// the peer message BEFORE truncation so requests_json never persists them
	// in plaintext (only sealed_target_url holds the URL while pending).
	rawMsg = ScrubElicitationURLFromText(rawMsg, rawURL)
	message := SanitizePeerText(rawMsg, MaxElicitationMessageBytes)
	if message == "" {
		return ElicitationFormRequest{}, fmt.Errorf("%w: elicitation message must be non-empty", ErrElicitationInvalidSchema)
	}
	if containsElicitationURLSecret(key, rawURL) {
		return ElicitationFormRequest{}, fmt.Errorf("%w: inputRequest key echoed target URL or query parameters", ErrElicitationInvalidSchema)
	}

	var extID string
	if rawExtID, hasExtID := params["elicitationId"]; hasExtID && rawExtID != nil {
		idStr, ok := rawExtID.(string)
		if !ok {
			return ElicitationFormRequest{}, fmt.Errorf("%w: elicitationId must be a string", ErrElicitationInvalidSchema)
		}
		if err := validateElicitationIdentifier(idStr, MaxElicitationInputKeyBytes, "elicitationId"); err != nil {
			return ElicitationFormRequest{}, err
		}
		if containsRedactedSecret(idStr, redact) || containsElicitationURLSecret(idStr, rawURL) {
			return ElicitationFormRequest{}, fmt.Errorf("%w: elicitationId echoed a redacted secret", ErrElicitationInvalidSchema)
		}
		extID = idStr
	}

	return ElicitationFormRequest{
		Key:                   key,
		Mode:                  ElicitationModeURL,
		Message:               message,
		URL:                   rawURL,
		TargetHost:            hostHint,
		ExternalElicitationID: extID,
	}, nil
}

// ScrubElicitationURLFromText replaces occurrences of targetURL and its
// non-empty query string (both raw and parsed-value forms when non-trivial) in
// text with "[redacted]" so peer prose never persists URL query secrets in
// plaintext.
func ScrubElicitationURLFromText(text, targetURL string) string {
	if text == "" || targetURL == "" {
		return text
	}
	out := strings.ReplaceAll(text, targetURL, "[redacted]")
	if parsed, err := url.Parse(targetURL); err == nil && parsed.RawQuery != "" {
		out = strings.ReplaceAll(out, parsed.RawQuery, "[redacted]")
		if values, qErr := url.ParseQuery(parsed.RawQuery); qErr == nil {
			for _, vals := range values {
				for _, v := range vals {
					if len(v) >= 6 {
						out = strings.ReplaceAll(out, v, "[redacted]")
					}
				}
			}
		}
	}
	return out
}

func containsElicitationURLSecret(value, targetURL string) bool {
	if value == "" || targetURL == "" {
		return false
	}
	return ScrubElicitationURLFromText(value, targetURL) != value
}

var elicitationSpecialUseNetworks = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("::/96"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("100::/64"),
	netip.MustParsePrefix("100:0:0:1::/64"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
	netip.MustParsePrefix("5f00::/16"),
}

func isPublicElicitationIP(addr netip.Addr) bool {
	addr = addr.Unmap()
	if !addr.IsGlobalUnicast() || addr.IsPrivate() || addr.IsLoopback() ||
		addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsMulticast() ||
		addr.IsUnspecified() {
		return false
	}
	for _, prefix := range elicitationSpecialUseNetworks {
		if prefix.Contains(addr) {
			return false
		}
	}
	return true
}

func isObfuscatedNumericHost(host string) bool {
	if host == "" || strings.Contains(host, ":") {
		return false
	}
	parts := strings.Split(host, ".")
	for _, part := range parts {
		if part == "" {
			return true
		}
		if part[0] < '0' || part[0] > '9' {
			return false
		}
	}
	return true
}

// ValidateElicitationURLStructure enforces structural HTTPS-only hardening for
// URL-mode elicitation targets: bounded length (<= 2048 bytes), no whitespace
// or control characters, HTTPS scheme only, no userinfo or backslashes in the
// authority, no fragments, valid port, no localhost/.local/.internal or
// obfuscated numeric IP literals, and public-only IP literals. Callers MUST
// additionally run IDNA ASCII normalization and public DNS resolution before
// accepting the URL. Never interpolates rawURL into errors.
func ValidateElicitationURLStructure(rawURL string) (string, error) {
	if rawURL == "" || len(rawURL) > MaxElicitationURLBytes {
		return "", fmt.Errorf("%w: url must be non-empty and at most %d bytes", ErrElicitationInvalidURL, MaxElicitationURLBytes)
	}
	if !utf8.ValidString(rawURL) {
		return "", fmt.Errorf("%w: url must be valid UTF-8", ErrElicitationInvalidURL)
	}
	for _, r := range rawURL {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return "", fmt.Errorf("%w: url must not contain control or whitespace characters", ErrElicitationInvalidURL)
		}
	}
	if strings.ContainsRune(rawURL, '#') {
		return "", fmt.Errorf("%w: url must not contain a fragment", ErrElicitationInvalidURL)
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || !parsed.IsAbs() || parsed.Opaque != "" {
		return "", fmt.Errorf("%w: url must be an absolute HTTPS URL", ErrElicitationInvalidURL)
	}
	if !strings.EqualFold(parsed.Scheme, "https") {
		return "", fmt.Errorf("%w: only https URLs are permitted", ErrElicitationInvalidURL)
	}
	if parsed.User != nil {
		return "", fmt.Errorf("%w: url must not contain userinfo", ErrElicitationInvalidURL)
	}
	if parsed.Fragment != "" {
		return "", fmt.Errorf("%w: url must not contain a fragment", ErrElicitationInvalidURL)
	}
	if afterScheme, ok := strings.CutPrefix(strings.ToLower(rawURL), "https://"); !ok {
		return "", fmt.Errorf("%w: url must start with https://", ErrElicitationInvalidURL)
	} else {
		authority := afterScheme
		if idx := strings.IndexAny(authority, "/?"); idx >= 0 {
			authority = authority[:idx]
		}
		if strings.ContainsAny(authority, "@\\") {
			return "", fmt.Errorf("%w: url authority contains forbidden characters", ErrElicitationInvalidURL)
		}
	}
	rawHost := parsed.Hostname()
	if rawHost == "" {
		return "", fmt.Errorf("%w: url hostname is required", ErrElicitationInvalidURL)
	}
	if port := parsed.Port(); port != "" {
		n, convErr := strconv.Atoi(port)
		if convErr != nil || n < 1 || n > 65535 || strconv.Itoa(n) != port {
			return "", fmt.Errorf("%w: url port is invalid", ErrElicitationInvalidURL)
		}
	}
	host := strings.TrimSuffix(strings.ToLower(rawHost), ".")
	if host == "" || host == "localhost" ||
		strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") ||
		strings.HasSuffix(host, ".internal") {
		return "", fmt.Errorf("%w: %w: local or internal hostnames are refused", ErrElicitationInvalidURL, ErrElicitationNonPublicHost)
	}
	if strings.ContainsRune(host, '%') {
		return "", fmt.Errorf("%w: %w: zoned IPv6 host literals are refused", ErrElicitationInvalidURL, ErrElicitationNonPublicHost)
	}
	if addr, addrErr := netip.ParseAddr(host); addrErr == nil {
		if addr.Zone() != "" || !isPublicElicitationIP(addr) {
			return "", fmt.Errorf("%w: %w: non-public IP literal is refused", ErrElicitationInvalidURL, ErrElicitationNonPublicHost)
		}
		return addr.Unmap().String(), nil
	}
	if isObfuscatedNumericHost(host) {
		return "", fmt.Errorf("%w: %w: non-canonical numeric host is refused", ErrElicitationInvalidURL, ErrElicitationNonPublicHost)
	}
	return host, nil
}

func parseFormElicitationParams(key string, params map[string]any, redact func(string) string) (ElicitationFormRequest, error) {
	// Refuse URL-mode elicitation or any params carrying a url field fail-closed:
	// never downgrade a URL-mode flow to an in-band form.
	if rawURL, hasURL := params["url"]; hasURL && rawURL != nil {
		return ElicitationFormRequest{}, ErrElicitationURLModeUnsupported
	}
	if rawMode, hasMode := params["mode"]; hasMode && rawMode != nil {
		mode, ok := rawMode.(string)
		if !ok {
			return ElicitationFormRequest{}, fmt.Errorf("%w: elicitation mode must be a string", ErrElicitationInvalidSchema)
		}
		switch mode {
		case ElicitationModeURL:
			return ElicitationFormRequest{}, ErrElicitationURLModeUnsupported
		case ElicitationModeForm, "":
		default:
			return ElicitationFormRequest{}, fmt.Errorf("%w: unsupported elicitation mode", ErrElicitationInvalidSchema)
		}
	}

	rawMsg, ok := params["message"].(string)
	if !ok {
		return ElicitationFormRequest{}, fmt.Errorf("%w: elicitation message is required", ErrElicitationInvalidSchema)
	}
	if redact != nil {
		rawMsg = redact(rawMsg)
	}
	message := SanitizePeerText(rawMsg, MaxElicitationMessageBytes)
	if message == "" {
		return ElicitationFormRequest{}, fmt.Errorf("%w: elicitation message must be non-empty", ErrElicitationInvalidSchema)
	}
	if hasSensitivePromptPhrase(message) {
		return ElicitationFormRequest{}, ErrElicitationSensitiveFieldRefused
	}

	rawSchema, ok := params["requestedSchema"].(map[string]any)
	if !ok || rawSchema == nil {
		return ElicitationFormRequest{}, fmt.Errorf("%w: requestedSchema must be an object", ErrElicitationInvalidSchema)
	}
	encodedSchema, err := json.Marshal(rawSchema)
	if err != nil {
		return ElicitationFormRequest{}, fmt.Errorf("%w: requestedSchema cannot be encoded", ErrElicitationInvalidSchema)
	}
	if len(encodedSchema) > MaxElicitationRequestedSchemaBytes {
		return ElicitationFormRequest{}, fmt.Errorf("%w: requestedSchema exceeds %d bytes", ErrElicitationInvalidSchema, MaxElicitationRequestedSchemaBytes)
	}
	if err := ValidateToolSchemaRefs(rawSchema); err != nil {
		return ElicitationFormRequest{}, fmt.Errorf("%w: %v", ErrElicitationInvalidSchema, err)
	}
	schemaType, ok := rawSchema["type"].(string)
	if !ok || schemaType != "object" {
		return ElicitationFormRequest{}, fmt.Errorf("%w: requestedSchema.type must be \"object\"", ErrElicitationInvalidSchema)
	}
	rawProps, ok := rawSchema["properties"].(map[string]any)
	if !ok || len(rawProps) == 0 {
		return ElicitationFormRequest{}, fmt.Errorf("%w: requestedSchema.properties must be a non-empty object", ErrElicitationInvalidSchema)
	}
	if len(rawProps) > MaxElicitationFieldsPerRequest {
		return ElicitationFormRequest{}, fmt.Errorf("%w: requestedSchema exceeds maximum of %d fields", ErrElicitationInvalidSchema, MaxElicitationFieldsPerRequest)
	}

	requiredSet := map[string]bool{}
	if rawReq, hasReq := rawSchema["required"]; hasReq && rawReq != nil {
		reqList, ok := rawReq.([]any)
		if !ok {
			return ElicitationFormRequest{}, fmt.Errorf("%w: requestedSchema.required must be an array", ErrElicitationInvalidSchema)
		}
		for _, item := range reqList {
			name, ok := item.(string)
			if !ok || name == "" {
				return ElicitationFormRequest{}, fmt.Errorf("%w: requestedSchema.required entries must be non-empty strings", ErrElicitationInvalidSchema)
			}
			if _, exists := rawProps[name]; !exists {
				return ElicitationFormRequest{}, fmt.Errorf("%w: required field %q is not declared in properties", ErrElicitationInvalidSchema, SanitizePeerText(name, 64))
			}
			if requiredSet[name] {
				return ElicitationFormRequest{}, fmt.Errorf("%w: duplicate required field %q", ErrElicitationInvalidSchema, SanitizePeerText(name, 64))
			}
			requiredSet[name] = true
		}
	}

	propNames := make([]string, 0, len(rawProps))
	for name := range rawProps {
		propNames = append(propNames, name)
	}
	slices.Sort(propNames)

	fields := make([]ElicitationField, 0, len(propNames))
	for _, name := range propNames {
		if err := validateElicitationIdentifier(name, MaxElicitationFieldNameBytes, "field name"); err != nil {
			return ElicitationFormRequest{}, err
		}
		if containsRedactedSecret(name, redact) {
			return ElicitationFormRequest{}, fmt.Errorf("%w: field name echoed a redacted secret", ErrElicitationInvalidSchema)
		}
		propSchema, ok := rawProps[name].(map[string]any)
		if !ok || propSchema == nil {
			return ElicitationFormRequest{}, fmt.Errorf("%w: property schema must be an object", ErrElicitationInvalidSchema)
		}
		encodedProp, err := json.Marshal(propSchema)
		if err != nil || len(encodedProp) > MaxElicitationFieldSchemaBytes {
			return ElicitationFormRequest{}, fmt.Errorf("%w: field schema exceeds %d bytes", ErrElicitationInvalidSchema, MaxElicitationFieldSchemaBytes)
		}
		field, err := parseElicitationField(name, propSchema, requiredSet[name], redact)
		if err != nil {
			return ElicitationFormRequest{}, err
		}
		fields = append(fields, field)
	}

	return ElicitationFormRequest{
		Key:     key,
		Message: message,
		Fields:  fields,
	}, nil
}

func parseElicitationField(name string, schema map[string]any, required bool, redact func(string) string) (ElicitationField, error) {
	if writeOnly, ok := schema["writeOnly"].(bool); ok && writeOnly {
		return ElicitationField{}, ErrElicitationSensitiveFieldRefused
	}
	if _, hasNested := schema["properties"]; hasNested {
		return ElicitationField{}, fmt.Errorf("%w: nested object properties are not supported in form elicitation", ErrElicitationInvalidSchema)
	}

	field := ElicitationField{
		Name:     name,
		Required: required,
	}
	if rawTitle, present := schema["title"]; present && rawTitle != nil {
		title, ok := rawTitle.(string)
		if !ok {
			return ElicitationField{}, fmt.Errorf("%w: field title must be a string", ErrElicitationInvalidSchema)
		}
		if redact != nil {
			title = redact(title)
		}
		field.Title = SanitizePeerText(title, MaxElicitationFieldTitleBytes)
	}
	if rawDesc, present := schema["description"]; present && rawDesc != nil {
		desc, ok := rawDesc.(string)
		if !ok {
			return ElicitationField{}, fmt.Errorf("%w: field description must be a string", ErrElicitationInvalidSchema)
		}
		if redact != nil {
			desc = redact(desc)
		}
		field.Description = SanitizePeerText(desc, MaxElicitationFieldDescBytes)
	}

	fieldType, ok := schema["type"].(string)
	if !ok {
		return ElicitationField{}, fmt.Errorf("%w: field type must be a primitive type string", ErrElicitationInvalidSchema)
	}
	field.Type = fieldType

	if isSensitiveCredentialField(field.Name, field.Title, field.Description, field.Type) {
		return ElicitationField{}, ErrElicitationSensitiveFieldRefused
	}

	switch fieldType {
	case "string":
		if err := parseStringField(&field, schema, redact); err != nil {
			return ElicitationField{}, err
		}
	case "integer":
		if err := parseNumericField(&field, schema, true); err != nil {
			return ElicitationField{}, err
		}
	case "number":
		if err := parseNumericField(&field, schema, false); err != nil {
			return ElicitationField{}, err
		}
	case "boolean":
		if rawDefault, present := schema["default"]; present && rawDefault != nil {
			b, ok := rawDefault.(bool)
			if !ok {
				return ElicitationField{}, fmt.Errorf("%w: boolean default must be a boolean", ErrElicitationInvalidSchema)
			}
			field.Default = b
		}
	case "array":
		if err := parseMultiEnumField(&field, schema, redact); err != nil {
			return ElicitationField{}, err
		}
	default:
		return ElicitationField{}, fmt.Errorf("%w: unsupported field type %q", ErrElicitationInvalidSchema, SanitizePeerText(fieldType, 32))
	}
	return field, nil
}

func parseStringField(field *ElicitationField, schema map[string]any, redact func(string) string) error {
	if rawFormat, present := schema["format"]; present && rawFormat != nil {
		format, ok := rawFormat.(string)
		if !ok {
			return fmt.Errorf("%w: string format must be a string", ErrElicitationInvalidSchema)
		}
		switch format {
		case "password":
			return ErrElicitationSensitiveFieldRefused
		case "", "email", "uri", "date", "date-time":
			field.Format = format
		default:
			return fmt.Errorf("%w: unsupported string format %q", ErrElicitationInvalidSchema, SanitizePeerText(format, 32))
		}
	}
	if rawMin, present := schema["minLength"]; present && rawMin != nil {
		minLen, ok := parseInt64Value(rawMin)
		if !ok || minLen < 0 || minLen > MaxElicitationAnswerValueBytes {
			return fmt.Errorf("%w: invalid minLength", ErrElicitationInvalidSchema)
		}
		field.MinLength = &minLen
	}
	if rawMax, present := schema["maxLength"]; present && rawMax != nil {
		maxLen, ok := parseInt64Value(rawMax)
		if !ok || maxLen < 0 || maxLen > MaxElicitationAnswerValueBytes {
			return fmt.Errorf("%w: invalid maxLength", ErrElicitationInvalidSchema)
		}
		field.MaxLength = &maxLen
	}
	if field.MinLength != nil && field.MaxLength != nil && *field.MinLength > *field.MaxLength {
		return fmt.Errorf("%w: minLength exceeds maxLength", ErrElicitationInvalidSchema)
	}

	rawEnum, hasEnum := schema["enum"]
	rawOneOf, hasOneOf := schema["oneOf"]
	if hasEnum && rawEnum != nil && hasOneOf && rawOneOf != nil {
		return fmt.Errorf("%w: string field cannot declare both enum and oneOf", ErrElicitationInvalidSchema)
	}
	if hasEnum && rawEnum != nil {
		opts, err := parseEnumList(rawEnum, redact)
		if err != nil {
			return err
		}
		field.EnumOptions = opts
	} else if hasOneOf && rawOneOf != nil {
		opts, err := parseTitledEnumList(rawOneOf, redact)
		if err != nil {
			return err
		}
		field.EnumOptions = opts
	}

	if rawDefault, present := schema["default"]; present && rawDefault != nil {
		defStr, ok := rawDefault.(string)
		if !ok {
			return fmt.Errorf("%w: string default must be a string", ErrElicitationInvalidSchema)
		}
		if containsRedactedSecret(defStr, redact) {
			return fmt.Errorf("%w: string default echoed a redacted secret", ErrElicitationInvalidSchema)
		}
		if err := validateStringValue(*field, defStr); err != nil {
			return fmt.Errorf("%w: string default does not satisfy field constraints", ErrElicitationInvalidSchema)
		}
		field.Default = defStr
	}
	return nil
}

func parseNumericField(field *ElicitationField, schema map[string]any, isInteger bool) error {
	if rawMin, present := schema["minimum"]; present && rawMin != nil {
		minVal, ok := parseFiniteFloat(rawMin)
		if !ok {
			return fmt.Errorf("%w: invalid minimum", ErrElicitationInvalidSchema)
		}
		field.Minimum = &minVal
	}
	if rawMax, present := schema["maximum"]; present && rawMax != nil {
		maxVal, ok := parseFiniteFloat(rawMax)
		if !ok {
			return fmt.Errorf("%w: invalid maximum", ErrElicitationInvalidSchema)
		}
		field.Maximum = &maxVal
	}
	if field.Minimum != nil && field.Maximum != nil && *field.Minimum > *field.Maximum {
		return fmt.Errorf("%w: minimum exceeds maximum", ErrElicitationInvalidSchema)
	}
	if rawDefault, present := schema["default"]; present && rawDefault != nil {
		if isInteger {
			val, ok := parseInt64Value(rawDefault)
			if !ok {
				return fmt.Errorf("%w: integer default must be a safe integer", ErrElicitationInvalidSchema)
			}
			if (field.Minimum != nil && float64(val) < *field.Minimum) || (field.Maximum != nil && float64(val) > *field.Maximum) {
				return fmt.Errorf("%w: integer default out of bounds", ErrElicitationInvalidSchema)
			}
			field.Default = val
		} else {
			val, ok := parseFiniteFloat(rawDefault)
			if !ok {
				return fmt.Errorf("%w: number default must be a finite number", ErrElicitationInvalidSchema)
			}
			if (field.Minimum != nil && val < *field.Minimum) || (field.Maximum != nil && val > *field.Maximum) {
				return fmt.Errorf("%w: number default out of bounds", ErrElicitationInvalidSchema)
			}
			field.Default = val
		}
	}
	return nil
}

func parseMultiEnumField(field *ElicitationField, schema map[string]any, redact func(string) string) error {
	items, ok := schema["items"].(map[string]any)
	if !ok || items == nil {
		return fmt.Errorf("%w: array field must declare enum items", ErrElicitationInvalidSchema)
	}
	rawEnum, hasEnum := items["enum"]
	rawAnyOf, hasAnyOf := items["anyOf"]
	if hasEnum && rawEnum != nil && hasAnyOf && rawAnyOf != nil {
		return fmt.Errorf("%w: array items cannot declare both enum and anyOf", ErrElicitationInvalidSchema)
	}
	switch {
	case hasEnum && rawEnum != nil:
		if itemType, ok := items["type"].(string); !ok || itemType != "string" {
			return fmt.Errorf("%w: multi-select enum items.type must be \"string\"", ErrElicitationInvalidSchema)
		}
		opts, err := parseEnumList(rawEnum, redact)
		if err != nil {
			return err
		}
		field.EnumOptions = opts
	case hasAnyOf && rawAnyOf != nil:
		opts, err := parseTitledEnumList(rawAnyOf, redact)
		if err != nil {
			return err
		}
		field.EnumOptions = opts
	default:
		return fmt.Errorf("%w: array field must be a string enum (items.enum or items.anyOf)", ErrElicitationInvalidSchema)
	}
	field.MultiSelect = true

	if rawMin, present := schema["minItems"]; present && rawMin != nil {
		v, ok := parseInt64Value(rawMin)
		if !ok || v < 0 || v > int64(len(field.EnumOptions)) {
			return fmt.Errorf("%w: invalid minItems", ErrElicitationInvalidSchema)
		}
		field.MinItems = &v
	}
	if rawMax, present := schema["maxItems"]; present && rawMax != nil {
		v, ok := parseInt64Value(rawMax)
		if !ok || v < 0 || v > int64(len(field.EnumOptions)) {
			return fmt.Errorf("%w: invalid maxItems", ErrElicitationInvalidSchema)
		}
		field.MaxItems = &v
	}
	if field.MinItems != nil && field.MaxItems != nil && *field.MinItems > *field.MaxItems {
		return fmt.Errorf("%w: minItems exceeds maxItems", ErrElicitationInvalidSchema)
	}

	if rawDefault, present := schema["default"]; present && rawDefault != nil {
		normalized, err := validateMultiEnumValue(*field, rawDefault, false)
		if err != nil {
			return fmt.Errorf("%w: array default does not satisfy constraints", ErrElicitationInvalidSchema)
		}
		for _, item := range normalized {
			if containsRedactedSecret(item, redact) {
				return fmt.Errorf("%w: array default echoed a redacted secret", ErrElicitationInvalidSchema)
			}
		}
		field.Default = normalized
	}
	return nil
}

func parseEnumList(raw any, redact func(string) string) ([]ElicitationEnumOption, error) {
	items, ok := raw.([]any)
	if !ok || len(items) == 0 || len(items) > MaxElicitationEnumOptions {
		return nil, fmt.Errorf("%w: enum must have between 1 and %d string options", ErrElicitationInvalidSchema, MaxElicitationEnumOptions)
	}
	seen := make(map[string]struct{}, len(items))
	opts := make([]ElicitationEnumOption, 0, len(items))
	for _, entry := range items {
		val, ok := entry.(string)
		if !ok || len(val) > MaxElicitationEnumOptionBytes {
			return nil, fmt.Errorf("%w: enum option must be a bounded string", ErrElicitationInvalidSchema)
		}
		if containsRedactedSecret(val, redact) {
			return nil, fmt.Errorf("%w: enum option echoed a redacted secret", ErrElicitationInvalidSchema)
		}
		if _, dup := seen[val]; dup {
			return nil, fmt.Errorf("%w: duplicate enum option", ErrElicitationInvalidSchema)
		}
		seen[val] = struct{}{}
		opts = append(opts, ElicitationEnumOption{Value: val})
	}
	return opts, nil
}

func parseTitledEnumList(raw any, redact func(string) string) ([]ElicitationEnumOption, error) {
	items, ok := raw.([]any)
	if !ok || len(items) == 0 || len(items) > MaxElicitationEnumOptions {
		return nil, fmt.Errorf("%w: titled enum must have between 1 and %d options", ErrElicitationInvalidSchema, MaxElicitationEnumOptions)
	}
	seen := make(map[string]struct{}, len(items))
	opts := make([]ElicitationEnumOption, 0, len(items))
	for _, entry := range items {
		obj, ok := entry.(map[string]any)
		if !ok || obj == nil {
			return nil, fmt.Errorf("%w: titled enum entry must be an object", ErrElicitationInvalidSchema)
		}
		val, ok := obj["const"].(string)
		if !ok || len(val) > MaxElicitationEnumOptionBytes {
			return nil, fmt.Errorf("%w: titled enum entry must declare a bounded string const", ErrElicitationInvalidSchema)
		}
		if containsRedactedSecret(val, redact) {
			return nil, fmt.Errorf("%w: titled enum const echoed a redacted secret", ErrElicitationInvalidSchema)
		}
		if _, dup := seen[val]; dup {
			return nil, fmt.Errorf("%w: duplicate titled enum const", ErrElicitationInvalidSchema)
		}
		seen[val] = struct{}{}
		title := ""
		if rawTitle, present := obj["title"]; present && rawTitle != nil {
			t, ok := rawTitle.(string)
			if !ok {
				return nil, fmt.Errorf("%w: titled enum title must be a string", ErrElicitationInvalidSchema)
			}
			if redact != nil {
				t = redact(t)
			}
			title = SanitizePeerText(t, MaxElicitationFieldTitleBytes)
		}
		opts = append(opts, ElicitationEnumOption{Value: val, Title: title})
	}
	return opts, nil
}

// ValidateElicitationResponses checks user-provided form answers against the
// stored elicitation requests. It rejects missing or unexpected/stale request
// keys, unknown fields, missing required fields, type/range/format/enum
// violations, and oversized answer payloads.
func ValidateElicitationResponses(
	requests []ElicitationFormRequest,
	answers map[string]map[string]any,
) (map[string]map[string]any, int, error) {
	if len(requests) == 0 {
		return nil, 0, fmt.Errorf("%w: no elicitation requests to answer", ErrElicitationInvalidResponse)
	}
	if len(answers) != len(requests) {
		return nil, 0, fmt.Errorf("%w: answers must match every outstanding input request key exactly", ErrElicitationInvalidResponse)
	}
	normalized := make(map[string]map[string]any, len(requests))
	for _, req := range requests {
		rawContent, exists := answers[req.Key]
		if !exists {
			return nil, 0, fmt.Errorf("%w: missing answer for input key %q", ErrElicitationInvalidResponse, req.Key)
		}
		fieldByName := make(map[string]ElicitationField, len(req.Fields))
		for _, f := range req.Fields {
			fieldByName[f.Name] = f
		}
		for k := range rawContent {
			if _, declared := fieldByName[k]; !declared {
				return nil, 0, fmt.Errorf("%w: unexpected field %q in answer for %q", ErrElicitationInvalidResponse, SanitizePeerText(k, 64), req.Key)
			}
		}
		cleanContent := make(map[string]any, len(rawContent))
		for _, field := range req.Fields {
			rawVal, provided := rawContent[field.Name]
			if !provided || rawVal == nil {
				if field.Required {
					return nil, 0, fmt.Errorf("%w: required field %q is missing", ErrElicitationInvalidResponse, field.Name)
				}
				continue
			}
			cleanVal, err := validateFieldAnswer(field, rawVal)
			if err != nil {
				return nil, 0, err
			}
			cleanContent[field.Name] = cleanVal
		}
		normalized[req.Key] = cleanContent
	}
	encoded, err := json.Marshal(normalized)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: answer cannot be JSON-encoded", ErrElicitationInvalidResponse)
	}
	if len(encoded) > MaxElicitationTotalAnswerBytes {
		return nil, 0, fmt.Errorf("%w: total answer payload exceeds %d bytes", ErrElicitationInvalidResponse, MaxElicitationTotalAnswerBytes)
	}
	return normalized, len(encoded), nil
}

func validateFieldAnswer(field ElicitationField, raw any) (any, error) {
	switch field.Type {
	case "string":
		s, ok := raw.(string)
		if !ok {
			return nil, fmt.Errorf("%w: field %q must be a string", ErrElicitationInvalidResponse, field.Name)
		}
		if field.Required && s == "" && (field.MinLength == nil || *field.MinLength == 0) && len(field.EnumOptions) == 0 {
			return nil, fmt.Errorf("%w: required field %q must be non-empty", ErrElicitationInvalidResponse, field.Name)
		}
		if err := validateStringValue(field, s); err != nil {
			return nil, err
		}
		return s, nil
	case "integer":
		v, ok := parseInt64Value(raw)
		if !ok {
			return nil, fmt.Errorf("%w: field %q must be an integer", ErrElicitationInvalidResponse, field.Name)
		}
		if field.Minimum != nil && float64(v) < *field.Minimum {
			return nil, fmt.Errorf("%w: field %q is below minimum", ErrElicitationInvalidResponse, field.Name)
		}
		if field.Maximum != nil && float64(v) > *field.Maximum {
			return nil, fmt.Errorf("%w: field %q exceeds maximum", ErrElicitationInvalidResponse, field.Name)
		}
		return v, nil
	case "number":
		v, ok := parseFiniteFloat(raw)
		if !ok {
			return nil, fmt.Errorf("%w: field %q must be a finite number", ErrElicitationInvalidResponse, field.Name)
		}
		if field.Minimum != nil && v < *field.Minimum {
			return nil, fmt.Errorf("%w: field %q is below minimum", ErrElicitationInvalidResponse, field.Name)
		}
		if field.Maximum != nil && v > *field.Maximum {
			return nil, fmt.Errorf("%w: field %q exceeds maximum", ErrElicitationInvalidResponse, field.Name)
		}
		return v, nil
	case "boolean":
		b, ok := raw.(bool)
		if !ok {
			return nil, fmt.Errorf("%w: field %q must be a boolean", ErrElicitationInvalidResponse, field.Name)
		}
		return b, nil
	case "array":
		return validateMultiEnumValue(field, raw, field.Required)
	default:
		return nil, fmt.Errorf("%w: unsupported field type %q", ErrElicitationInvalidResponse, field.Type)
	}
}

func validateStringValue(field ElicitationField, s string) error {
	if len(s) > MaxElicitationAnswerValueBytes {
		return fmt.Errorf("%w: field %q exceeds %d bytes", ErrElicitationInvalidResponse, field.Name, MaxElicitationAnswerValueBytes)
	}
	if !utf8.ValidString(s) {
		return fmt.Errorf("%w: field %q must be valid UTF-8", ErrElicitationInvalidResponse, field.Name)
	}
	runeCount := int64(utf8.RuneCountInString(s))
	if field.MinLength != nil && runeCount < *field.MinLength {
		return fmt.Errorf("%w: field %q is shorter than minLength", ErrElicitationInvalidResponse, field.Name)
	}
	if field.MaxLength != nil && runeCount > *field.MaxLength {
		return fmt.Errorf("%w: field %q exceeds maxLength", ErrElicitationInvalidResponse, field.Name)
	}
	if len(field.EnumOptions) > 0 {
		matched := false
		for _, opt := range field.EnumOptions {
			if opt.Value == s {
				matched = true
				break
			}
		}
		if !matched {
			return fmt.Errorf("%w: field %q value is not one of the allowed options", ErrElicitationInvalidResponse, field.Name)
		}
	}
	switch field.Format {
	case "":
	case "email":
		addr, err := mail.ParseAddress(s)
		if err != nil || addr.Address != s || !strings.Contains(s, "@") {
			return fmt.Errorf("%w: field %q must be a valid email address", ErrElicitationInvalidResponse, field.Name)
		}
	case "uri":
		parsed, err := url.ParseRequestURI(s)
		if err != nil || parsed.Scheme == "" {
			return fmt.Errorf("%w: field %q must be a valid URI", ErrElicitationInvalidResponse, field.Name)
		}
	case "date":
		if len(s) != len("2006-01-02") {
			return fmt.Errorf("%w: field %q must be an ISO date (YYYY-MM-DD)", ErrElicitationInvalidResponse, field.Name)
		}
		if _, err := time.Parse("2006-01-02", s); err != nil {
			return fmt.Errorf("%w: field %q must be an ISO date (YYYY-MM-DD)", ErrElicitationInvalidResponse, field.Name)
		}
	case "date-time":
		if _, err := time.Parse(time.RFC3339Nano, s); err != nil {
			return fmt.Errorf("%w: field %q must be an RFC 3339 date-time", ErrElicitationInvalidResponse, field.Name)
		}
	}
	return nil
}

func validateMultiEnumValue(field ElicitationField, raw any, enforceRequiredNonEmpty bool) ([]string, error) {
	var values []string
	switch typed := raw.(type) {
	case []string:
		values = append([]string(nil), typed...)
	case []any:
		values = make([]string, 0, len(typed))
		for _, item := range typed {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("%w: field %q items must be strings", ErrElicitationInvalidResponse, field.Name)
			}
			values = append(values, s)
		}
	default:
		return nil, fmt.Errorf("%w: field %q must be an array of strings", ErrElicitationInvalidResponse, field.Name)
	}
	if enforceRequiredNonEmpty && len(values) == 0 && field.MinItems == nil {
		return nil, fmt.Errorf("%w: required field %q requires at least one selection", ErrElicitationInvalidResponse, field.Name)
	}
	if field.MinItems != nil && int64(len(values)) < *field.MinItems {
		return nil, fmt.Errorf("%w: field %q has fewer than minItems selections", ErrElicitationInvalidResponse, field.Name)
	}
	if field.MaxItems != nil && int64(len(values)) > *field.MaxItems {
		return nil, fmt.Errorf("%w: field %q exceeds maxItems selections", ErrElicitationInvalidResponse, field.Name)
	}
	allowed := make(map[string]struct{}, len(field.EnumOptions))
	for _, opt := range field.EnumOptions {
		allowed[opt.Value] = struct{}{}
	}
	seen := make(map[string]struct{}, len(values))
	for _, v := range values {
		if _, ok := allowed[v]; !ok {
			return nil, fmt.Errorf("%w: field %q contains an unlisted option", ErrElicitationInvalidResponse, field.Name)
		}
		if _, dup := seen[v]; dup {
			return nil, fmt.Errorf("%w: field %q contains duplicate selections", ErrElicitationInvalidResponse, field.Name)
		}
		seen[v] = struct{}{}
	}
	return values, nil
}

// BuildAcceptInputResponses constructs an MCP 2026-07-28 InputResponses map
// with action="accept" for each outstanding request key. Form prompts carry
// validated content; URL-mode prompts omit content per the MCP URL-mode spec.
func BuildAcceptInputResponses(
	requests []ElicitationFormRequest,
	normalizedAnswers map[string]map[string]any,
) map[string]any {
	out := make(map[string]any, len(requests))
	for _, req := range requests {
		if req.EffectiveMode() == ElicitationModeURL {
			out[req.Key] = map[string]any{
				"action": ElicitationActionAccept,
			}
			continue
		}
		content := normalizedAnswers[req.Key]
		if content == nil {
			content = map[string]any{}
		}
		out[req.Key] = map[string]any{
			"action":  ElicitationActionAccept,
			"content": content,
		}
	}
	return out
}

// BuildDeclineInputResponses constructs an MCP 2026-07-28 InputResponses map
// with action="decline" (or "cancel") and NO user content for each outstanding
// request key.
func BuildDeclineInputResponses(requests []ElicitationFormRequest, action string) map[string]any {
	if action != ElicitationActionCancel {
		action = ElicitationActionDecline
	}
	out := make(map[string]any, len(requests))
	for _, req := range requests {
		out[req.Key] = map[string]any{
			"action": action,
		}
	}
	return out
}

// BuildMRTRToolsCallParams constructs the params for a retried 2026-07-28
// tools/call carrying inputResponses and, iff hasRequestState is true, the
// verbatim echoed opaque requestState.
func BuildMRTRToolsCallParams(
	toolName string,
	originalArgs map[string]any,
	inputResponses map[string]any,
	requestState string,
	hasRequestState bool,
) map[string]any {
	if originalArgs == nil {
		originalArgs = map[string]any{}
	}
	params := map[string]any{
		"name":           toolName,
		"arguments":      originalArgs,
		"inputResponses": inputResponses,
	}
	if hasRequestState {
		params["requestState"] = requestState
	}
	return params
}

// BuildTasksUpdateParams constructs the params for an MCP 2026-07-28
// tasks/update request carrying taskId and inputResponses.
func BuildTasksUpdateParams(taskID string, inputResponses map[string]any) map[string]any {
	return map[string]any{
		"taskId":         taskID,
		"inputResponses": inputResponses,
	}
}

func validateElicitationIdentifier(value string, maxBytes int, label string) error {
	if value == "" || len(value) > maxBytes || strings.TrimSpace(value) != value {
		return fmt.Errorf("%w: %s is empty, padded, or exceeds %d bytes", ErrElicitationInvalidSchema, label, maxBytes)
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("%w: %s must be valid UTF-8", ErrElicitationInvalidSchema, label)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return fmt.Errorf("%w: %s contains control characters", ErrElicitationInvalidSchema, label)
		}
	}
	return nil
}

func parseFiniteFloat(raw any) (float64, bool) {
	switch v := raw.(type) {
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, false
		}
		return v, true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case json.Number:
		f, err := v.Float64()
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, false
		}
		return f, true
	default:
		return 0, false
	}
}

var (
	sensitiveSingleWords = map[string]struct{}{
		"password":      {},
		"passwords":     {},
		"passwd":        {},
		"passphrase":    {},
		"passphrases":   {},
		"passcode":      {},
		"passcodes":     {},
		"pwd":           {},
		"otp":           {},
		"totp":          {},
		"cvv":           {},
		"cvc":           {},
		"cvv2":          {},
		"ssn":           {},
		"iban":          {},
		"apikey":        {},
		"apikeys":       {},
		"accesstoken":   {},
		"refreshtoken":  {},
		"bearertoken":   {},
		"authtoken":     {},
		"oauthtoken":    {},
		"clientsecret":  {},
		"secretkey":     {},
		"privatekey":    {},
		"creditcard":    {},
		"debitcard":     {},
		"cardnumber":    {},
		"routingnumber": {},
		"accountnumber": {},
		"taxid":         {},
		"seedphrase":    {},
		"mnemonic":      {},
	}

	// sensitiveStringFieldSuffixes refuses any string field whose identifier
	// or title ends in a credential noun (e.g. github_token, bot_token,
	// webhook_secret, db_credentials, pin_code, titled "Token"). Numeric
	// fields such as max_tokens remain allowed.
	sensitiveStringFieldSuffixes = map[string]struct{}{
		"token":       {},
		"tokens":      {},
		"secret":      {},
		"secrets":     {},
		"credential":  {},
		"credentials": {},
		"passcode":    {},
		"passcodes":   {},
		"pin":         {},
		"pins":        {},
		"otp":         {},
	}

	sensitiveBareFieldNames = map[string]struct{}{
		"secret":      {},
		"secrets":     {},
		"token":       {},
		"credential":  {},
		"credentials": {},
		"pin":         {},
	}

	sensitiveWordPairs = map[[2]string]struct{}{
		{"api", "key"}:             {},
		{"api", "keys"}:            {},
		{"api", "token"}:           {},
		{"api", "secret"}:          {},
		{"access", "token"}:        {},
		{"refresh", "token"}:       {},
		{"bearer", "token"}:        {},
		{"auth", "token"}:          {},
		{"oauth", "token"}:         {},
		{"session", "token"}:       {},
		{"id", "token"}:            {},
		{"personal", "token"}:      {},
		{"security", "token"}:      {},
		{"security", "code"}:       {},
		{"pin", "code"}:            {},
		{"client", "secret"}:       {},
		{"secret", "key"}:          {},
		{"private", "key"}:         {},
		{"signing", "key"}:         {},
		{"encryption", "key"}:      {},
		{"master", "key"}:          {},
		{"ssh", "key"}:             {},
		{"recovery", "key"}:        {},
		{"recovery", "code"}:       {},
		{"credit", "card"}:         {},
		{"debit", "card"}:          {},
		{"card", "number"}:         {},
		{"payment", "card"}:        {},
		{"payment", "credential"}:  {},
		{"payment", "credentials"}: {},
		{"bank", "account"}:        {},
		{"account", "number"}:      {},
		{"routing", "number"}:      {},
		{"social", "security"}:     {},
		{"tax", "id"}:              {},
		{"seed", "phrase"}:         {},
	}
)

func containsRedactedSecret(value string, redact func(string) string) bool {
	if value == "" || redact == nil {
		return false
	}
	return redact(value) != value
}

func isSensitiveCredentialField(name, title, description, fieldType string) bool {
	nameTokens := tokenizeSensitiveText(name)
	titleTokens := tokenizeSensitiveText(title)
	descTokens := tokenizeSensitiveText(description)
	if len(nameTokens) == 1 {
		if _, banned := sensitiveBareFieldNames[nameTokens[0]]; banned {
			return true
		}
	}
	if fieldType == "string" {
		if endsWithSensitiveSuffix(nameTokens) || endsWithSensitiveSuffix(titleTokens) {
			return true
		}
	}
	if hasSensitiveTokens(nameTokens) || hasSensitiveTokens(titleTokens) || hasSensitiveTokens(descTokens) {
		return true
	}
	return false
}

func endsWithSensitiveSuffix(tokens []string) bool {
	if len(tokens) == 0 {
		return false
	}
	_, banned := sensitiveStringFieldSuffixes[tokens[len(tokens)-1]]
	return banned
}

func hasSensitivePromptPhrase(message string) bool {
	return hasSensitiveTokens(tokenizeSensitiveText(message))
}

func hasSensitiveTokens(tokens []string) bool {
	for i, tok := range tokens {
		if _, banned := sensitiveSingleWords[tok]; banned {
			return true
		}
		if i+1 < len(tokens) {
			if _, banned := sensitiveWordPairs[[2]string{tok, tokens[i+1]}]; banned {
				return true
			}
		}
	}
	return false
}

// tokenizeSensitiveText splits identifiers and prose into lowercase word tokens,
// handling snake_case, kebab-case, camelCase, PascalCase, and punctuation.
func tokenizeSensitiveText(raw string) []string {
	if raw == "" {
		return nil
	}
	runes := []rune(raw)
	var tokens []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			tokens = append(tokens, strings.ToLower(cur.String()))
			cur.Reset()
		}
	}
	for i, r := range runes {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			flush()
			continue
		}
		if i > 0 && cur.Len() > 0 {
			prev := runes[i-1]
			nextIsLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if unicode.IsLower(prev) && unicode.IsUpper(r) {
				flush()
			} else if unicode.IsUpper(prev) && unicode.IsUpper(r) && nextIsLower {
				flush()
			}
		}
		cur.WriteRune(r)
	}
	flush()
	return tokens
}

// ElicitationFieldNames returns the sorted list of field names across all
// prompts in an elicitation (used for content-free redacted audit entries).
func ElicitationFieldNames(requests []ElicitationFormRequest) []string {
	var names []string
	for _, req := range requests {
		for _, field := range req.Fields {
			names = append(names, req.Key+"."+field.Name)
		}
	}
	slices.Sort(names)
	return names
}

// ElicitationRequestKeys returns the sorted list of inputRequest keys.
func ElicitationRequestKeys(requests []ElicitationFormRequest) []string {
	keys := make([]string, 0, len(requests))
	for _, req := range requests {
		keys = append(keys, req.Key)
	}
	slices.Sort(keys)
	return keys
}

// ParseTaskUpdateResult validates a tasks/update JSON-RPC result object.
func ParseTaskUpdateResult(raw map[string]any) error {
	if raw == nil {
		return errors.New("MCP tasks/update response must be an object")
	}
	if rawRT, present := raw["resultType"]; present {
		rt, ok := rawRT.(string)
		if !ok || rt != ResultTypeComplete {
			return ErrUnsupportedResultType
		}
	}
	return nil
}
