// Package xtools implements Turing's confined, out-of-process executable tool
// runtime (XTOOL-001) and static candidate validation/scanning (XTOOL-002).
//
// Security invariants enforced here:
//   - Generated or custom tool code never loads into the Go process.
//   - Execution environments are constructed from an empty allowlist (F7),
//     never by copying or stripping os.Environ().
//   - Every invocation runs inside a fresh 0700 ephemeral workspace that is
//     unconditionally removed on exit, timeout, or cancellation.
//   - Every invocation runs in its own OS process group and receives SIGKILL
//     across the entire process group on timeout, cancellation, or completion
//     so no background/orphan process can outlive the call.
//   - Exact SHA-256 source integrity is verified before execution.
package xtools

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/mcasillas17/TuringAgent/turing-backend/approvalpreview"
)

type Runtime string

const (
	RuntimePosixSh Runtime = "posix_sh"
	RuntimePython3 Runtime = "python3"
)

const (
	MinTimeoutMS     = 1000
	DefaultTimeoutMS = 10000
	MaxTimeoutMS     = 60000

	MinOutputBytes     = 1024
	DefaultOutputBytes = 16384
	MaxOutputBytes     = 65536

	MaxSourceBytes            = 64 * 1024
	MaxInputSchemaBytes       = 32 * 1024
	MaxInputArgsBytes         = 64 * 1024
	MaxDisplayNameBytes       = 128
	MaxDescriptionBytes       = 1024
	MaxDeclaredEnvVars        = 16
	MaxEnvValueBytes          = 1024
	MaxRejectionBytes         = 512
	MaxTestCasesPerRun        = 8
	MaxTestCaseNameBytes      = 64
	MaxExpectedStdoutBytes    = 512
	MaxTestOutputPreviewBytes = 2048

	ReservedProposeToolName = "propose_candidate"
)

var (
	validToolNamePattern   = regexp.MustCompile(`^[a-z][a-z0-9_]{1,47}$`)
	validSHA256Pattern     = regexp.MustCompile(`^[0-9a-f]{64}$`)
	pemPrivateKeyFull      = regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`)
	pemPrivateKeyTruncated = regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*$`)
)

// SourceSHA256 returns the lowercase hex SHA-256 digest of source.
func SourceSHA256(source string) string {
	sum := sha256.Sum256([]byte(source))
	return hex.EncodeToString(sum[:])
}

// EqualSHA256 compares two hex SHA-256 strings in constant time.
func EqualSHA256(a, b string) bool {
	if !validSHA256Pattern.MatchString(a) || !validSHA256Pattern.MatchString(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// ValidateName normalizes and validates a custom tool identifier (the suffix
// exposed as "xtools.<name>").
func ValidateName(raw string) (string, error) {
	name := strings.ToLower(strings.TrimSpace(raw))
	if !validToolNamePattern.MatchString(name) {
		return "", errors.New("tool name must match ^[a-z][a-z0-9_]{1,47}$")
	}
	if name == ReservedProposeToolName {
		return "", fmt.Errorf("tool name %q is reserved", ReservedProposeToolName)
	}
	return name, nil
}

// ValidateRuntime checks that runtime is a supported confined runner.
func ValidateRuntime(raw string) (Runtime, error) {
	rt := Runtime(strings.TrimSpace(strings.ToLower(raw)))
	switch rt {
	case RuntimePosixSh, RuntimePython3:
		return rt, nil
	default:
		return "", fmt.Errorf("unsupported xtool runtime %q (supported: posix_sh, python3)", raw)
	}
}

// ValidateSource validates candidate executable source bytes.
func ValidateSource(source string) error {
	if strings.TrimSpace(source) == "" {
		return errors.New("source_code is required")
	}
	if len(source) > MaxSourceBytes {
		return fmt.Errorf("source_code exceeds %d bytes", MaxSourceBytes)
	}
	if !utf8.ValidString(source) {
		return errors.New("source_code must be valid UTF-8")
	}
	if strings.ContainsRune(source, 0) {
		return errors.New("source_code must not contain NUL bytes")
	}
	return nil
}

// ValidateInputSchema validates and canonicalizes a JSON Schema object
// describing a tool candidate's inputs.
func ValidateInputSchema(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		trimmed = `{"type":"object","additionalProperties":false,"properties":{}}`
	}
	if len(trimmed) > MaxInputSchemaBytes {
		return "", fmt.Errorf("input_schema_json exceeds %d bytes", MaxInputSchemaBytes)
	}
	if !utf8.ValidString(trimmed) {
		return "", errors.New("input_schema_json must be valid UTF-8")
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil || parsed == nil {
		return "", errors.New("input_schema_json must be a valid JSON object")
	}
	allowedRootKeys := map[string]struct{}{
		"type":                 {},
		"title":                {},
		"description":          {},
		"properties":           {},
		"required":             {},
		"additionalProperties": {},
	}
	for k := range parsed {
		if _, ok := allowedRootKeys[k]; !ok {
			return "", fmt.Errorf("input_schema_json root keyword %q is not supported", k)
		}
	}
	schemaType, _ := parsed["type"].(string)
	if schemaType != "object" {
		return "", errors.New("input_schema_json must declare \"type\": \"object\"")
	}
	if addlRaw, ok := parsed["additionalProperties"]; ok && addlRaw != nil {
		if _, ok := addlRaw.(bool); !ok {
			return "", errors.New("input_schema_json additionalProperties must be a boolean")
		}
	}
	allowedPropKeys := map[string]struct{}{
		"type":        {},
		"title":       {},
		"description": {},
		"enum":        {},
		"minLength":   {},
		"maxLength":   {},
		"minimum":     {},
		"maximum":     {},
	}
	if propsRaw, ok := parsed["properties"]; ok && propsRaw != nil {
		propsMap, ok := propsRaw.(map[string]any)
		if !ok {
			return "", errors.New("input_schema_json properties must be a JSON object")
		}
		for propName, rawProp := range propsMap {
			propObj, ok := rawProp.(map[string]any)
			if !ok {
				return "", fmt.Errorf("input_schema_json property %q must be a JSON object", propName)
			}
			for pk := range propObj {
				if _, supported := allowedPropKeys[pk]; !supported {
					return "", fmt.Errorf("input_schema_json property %q keyword %q is not supported", propName, pk)
				}
			}
			if t, present := propObj["type"]; present {
				ts, ok := t.(string)
				if !ok || !isSupportedSchemaType(ts) {
					return "", fmt.Errorf("input_schema_json property %q has unsupported type", propName)
				}
			}
			for _, numKey := range []string{"minLength", "maxLength", "minimum", "maximum"} {
				if v, present := propObj[numKey]; present {
					if _, ok := v.(float64); !ok {
						return "", fmt.Errorf("input_schema_json property %q %s must be a number", propName, numKey)
					}
				}
			}
		}
	}
	if reqRaw, ok := parsed["required"]; ok && reqRaw != nil {
		reqList, ok := reqRaw.([]any)
		if !ok {
			return "", errors.New("input_schema_json required must be an array of strings")
		}
		for _, item := range reqList {
			name, ok := item.(string)
			if !ok || strings.TrimSpace(name) == "" {
				return "", errors.New("input_schema_json required entries must be non-empty strings")
			}
		}
	}
	canonical, err := json.Marshal(parsed)
	if err != nil {
		return "", errors.New("input_schema_json could not be serialized")
	}
	if len(canonical) > MaxInputSchemaBytes {
		return "", fmt.Errorf("input_schema_json exceeds %d bytes", MaxInputSchemaBytes)
	}
	return string(canonical), nil
}

func isSupportedSchemaType(t string) bool {
	switch t {
	case "string", "boolean", "number", "integer", "object", "array", "null":
		return true
	default:
		return false
	}
}

// ValidateArgsAgainstSchema validates runtime call arguments against the
// candidate's declared JSON Schema object (required properties, declared
// property types, and additionalProperties=false).
func ValidateArgsAgainstSchema(schemaJSON string, args map[string]any) ([]byte, error) {
	if args == nil {
		args = map[string]any{}
	}
	var schema map[string]any
	if err := json.Unmarshal([]byte(schemaJSON), &schema); err != nil {
		return nil, errors.New("stored input schema is invalid")
	}
	props, _ := schema["properties"].(map[string]any)
	if addl, ok := schema["additionalProperties"].(bool); ok && !addl {
		for key := range args {
			if _, declared := props[key]; !declared {
				return nil, fmt.Errorf("undeclared input argument %q", key)
			}
		}
	}
	if reqList, ok := schema["required"].([]any); ok {
		for _, rawKey := range reqList {
			key, _ := rawKey.(string)
			if _, present := args[key]; !present {
				return nil, fmt.Errorf("missing required input argument %q", key)
			}
		}
	}
	for key, val := range args {
		propSchema, ok := props[key].(map[string]any)
		if !ok {
			continue
		}
		if expectedType, ok := propSchema["type"].(string); ok && expectedType != "" {
			if !jsonValueMatchesType(val, expectedType) {
				return nil, fmt.Errorf("input argument %q must be of type %s", key, expectedType)
			}
		}
		if enumRaw, ok := propSchema["enum"].([]any); ok && len(enumRaw) > 0 {
			if !slices.ContainsFunc(enumRaw, func(allowed any) bool {
				return fmt.Sprintf("%#v", allowed) == fmt.Sprintf("%#v", val)
			}) {
				return nil, fmt.Errorf("input argument %q is not an allowed enum value", key)
			}
		}
		if s, isStr := val.(string); isStr {
			runeCount := utf8.RuneCountInString(s)
			if minLen, ok := propSchema["minLength"].(float64); ok && float64(runeCount) < minLen {
				return nil, fmt.Errorf("input argument %q is shorter than minLength %d", key, int(minLen))
			}
			if maxLen, ok := propSchema["maxLength"].(float64); ok && float64(runeCount) > maxLen {
				return nil, fmt.Errorf("input argument %q exceeds maxLength %d", key, int(maxLen))
			}
		}
		if num, isNum := val.(float64); isNum {
			if minVal, ok := propSchema["minimum"].(float64); ok && num < minVal {
				return nil, fmt.Errorf("input argument %q is less than minimum %v", key, minVal)
			}
			if maxVal, ok := propSchema["maximum"].(float64); ok && num > maxVal {
				return nil, fmt.Errorf("input argument %q exceeds maximum %v", key, maxVal)
			}
		}
	}
	encoded, err := json.Marshal(args)
	if err != nil {
		return nil, errors.New("input arguments could not be serialized as JSON")
	}
	if len(encoded) > MaxInputArgsBytes {
		return nil, fmt.Errorf("input arguments exceed %d bytes", MaxInputArgsBytes)
	}
	return encoded, nil
}

func jsonValueMatchesType(v any, expected string) bool {
	switch expected {
	case "string":
		_, ok := v.(string)
		return ok
	case "boolean":
		_, ok := v.(bool)
		return ok
	case "number":
		_, ok := v.(float64)
		return ok
	case "integer":
		f, ok := v.(float64)
		return ok && f == float64(int64(f))
	case "object":
		_, ok := v.(map[string]any)
		return ok
	case "array":
		_, ok := v.([]any)
		return ok
	case "null":
		return v == nil
	default:
		return true
	}
}

// ClampTimeoutMS validates or defaults a candidate's requested timeout.
func ClampTimeoutMS(requested, globalMax int) (int, error) {
	if globalMax < MinTimeoutMS || globalMax > MaxTimeoutMS {
		globalMax = DefaultTimeoutMS
	}
	if requested == 0 {
		if DefaultTimeoutMS > globalMax {
			return globalMax, nil
		}
		return DefaultTimeoutMS, nil
	}
	if requested < MinTimeoutMS || requested > MaxTimeoutMS {
		return 0, fmt.Errorf("timeout_ms must be between %d and %d", MinTimeoutMS, MaxTimeoutMS)
	}
	if requested > globalMax {
		return globalMax, nil
	}
	return requested, nil
}

// ClampMaxOutputBytes validates or defaults a candidate's requested output cap.
func ClampMaxOutputBytes(requested, globalMax int) (int, error) {
	if globalMax < MinOutputBytes || globalMax > MaxOutputBytes {
		globalMax = DefaultOutputBytes
	}
	if requested == 0 {
		if DefaultOutputBytes > globalMax {
			return globalMax, nil
		}
		return DefaultOutputBytes, nil
	}
	if requested < MinOutputBytes || requested > MaxOutputBytes {
		return 0, fmt.Errorf("max_output_bytes must be between %d and %d", MinOutputBytes, MaxOutputBytes)
	}
	if requested > globalMax {
		return globalMax, nil
	}
	return requested, nil
}

// RedactOutputPreview redacts multi-line PEM private keys and credential-shaped
// lines from tool test output before bounding to maxBytes on a valid UTF-8
// boundary.
func RedactOutputPreview(raw string, maxBytes int) string {
	if maxBytes <= 0 || raw == "" {
		return ""
	}
	valid := strings.ToValidUTF8(raw, "\uFFFD")
	// Strip complete and truncated multi-line PEM private key blocks BEFORE
	// line-by-line inspection so base64 key body lines never survive redaction.
	valid = pemPrivateKeyFull.ReplaceAllString(valid, "[redacted]")
	valid = pemPrivateKeyTruncated.ReplaceAllString(valid, "[redacted]")
	lines := strings.Split(valid, "\n")
	for i, line := range lines {
		if approvalpreview.UnsafeText(line) {
			lines[i] = "[redacted]"
		}
	}
	cleaned := strings.Join(lines, "\n")
	if approvalpreview.UnsafeText(cleaned) {
		return "[redacted]"
	}
	bounded, truncated := sanitizeUTF8Bounded([]byte(cleaned), maxBytes)
	if truncated && maxBytes >= 16 {
		cut, _ := sanitizeUTF8Bounded([]byte(bounded), maxBytes-len("...[truncated]"))
		return cut + "...[truncated]"
	}
	return bounded
}

// FormatCombinedTestPreview builds a bounded, redacted preview combining stdout
// and stderr for persisted XToolTestSummary storage.
func FormatCombinedTestPreview(stdout, stderr string, maxBytes int) string {
	var parts []string
	if s := strings.TrimSpace(RedactOutputPreview(stdout, maxBytes)); s != "" {
		parts = append(parts, s)
	}
	if e := strings.TrimSpace(RedactOutputPreview(stderr, maxBytes)); e != "" {
		parts = append(parts, "stderr: "+e)
	}
	if len(parts) == 0 {
		return ""
	}
	return RedactOutputPreview(strings.Join(parts, "\n"), maxBytes)
}
