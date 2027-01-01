package harness

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

const redactedMarker = "[redacted]"

var (
	// Fallback pattern scrubbers catch common secret/token shapes even when a
	// harness echoes a credential not explicitly registered by value.
	bearerHeaderPattern = regexp.MustCompile(`(?i)\b(authorization\s*[:=]\s*bearer\s+|bearer\s+)([A-Za-z0-9._~+/=-]{12,})`)
	vendorTokenPattern  = regexp.MustCompile(`\b(sk-ant-[A-Za-z0-9_-]{10,}|sk-proj-[A-Za-z0-9_-]{10,}|sk-[A-Za-z0-9_-]{20,}|gh[pousr]_[A-Za-z0-9]{16,}|github_pat_[A-Za-z0-9_]{16,}|AIza[0-9A-Za-z_-]{20,})`)
)

// SecretRedactor scrubs configured secret values (including URL-escaped,
// JSON-escaped, and base64-encoded variants) and common credential patterns
// from error messages and diagnostics BEFORE any truncation.
type SecretRedactor struct {
	needles  []string
	replacer *strings.Replacer
}

// NewSecretRedactor creates an immutable SecretRedactor from secrets.
func NewSecretRedactor(secrets ...string) *SecretRedactor {
	seen := make(map[string]struct{}, len(secrets)*5)
	add := func(v string) {
		if len(v) >= 4 {
			seen[v] = struct{}{}
		}
	}
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		add(secret)
		trimmed := strings.TrimSpace(secret)
		if trimmed != "" && trimmed != secret {
			add(trimmed)
		}
		add(url.QueryEscape(secret))
		add(jsonEscapedInner(secret, false))
		add(jsonEscapedInner(secret, true))
		if len(secret) >= 8 {
			add(base64.StdEncoding.EncodeToString([]byte(secret)))
			add(base64.RawURLEncoding.EncodeToString([]byte(secret)))
		}
	}
	if len(seen) == 0 {
		return &SecretRedactor{}
	}
	needles := make([]string, 0, len(seen))
	for n := range seen {
		needles = append(needles, n)
	}
	sort.Slice(needles, func(i, j int) bool {
		if len(needles[i]) != len(needles[j]) {
			return len(needles[i]) > len(needles[j])
		}
		return needles[i] < needles[j]
	})
	pairs := make([]string, 0, len(needles)*2)
	for _, n := range needles {
		pairs = append(pairs, n, redactedMarker)
	}
	return &SecretRedactor{
		needles:  needles,
		replacer: strings.NewReplacer(pairs...),
	}
}

// Redact replaces all registered secrets and common inline token patterns with
// [redacted].
func (r *SecretRedactor) Redact(s string) string {
	if s == "" {
		return s
	}
	out := s
	if r != nil && r.replacer != nil {
		out = r.replacer.Replace(out)
	}
	out = bearerHeaderPattern.ReplaceAllString(out, "${1}"+redactedMarker)
	out = vendorTokenPattern.ReplaceAllString(out, redactedMarker)
	return out
}

// RedactAndTruncate ALWAYS redacts secrets BEFORE UTF-8-safe truncation so a
// boundary cut can never leave a partial secret prefix behind.
func (r *SecretRedactor) RedactAndTruncate(s string, maxBytes int) string {
	redacted := r.Redact(s)
	return truncateUTF8(redacted, maxBytes)
}

func jsonEscapedInner(value string, escapeHTML bool) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(escapeHTML)
	if err := enc.Encode(value); err != nil {
		return ""
	}
	encoded := strings.TrimSuffix(buf.String(), "\n")
	if len(encoded) < 2 {
		return ""
	}
	return encoded[1 : len(encoded)-1]
}

func truncateUTF8(s string, maxBytes int) string {
	if maxBytes <= 0 {
		return ""
	}
	if len(s) <= maxBytes {
		return strings.ToValidUTF8(s, "\uFFFD")
	}
	clean := strings.ToValidUTF8(s, "\uFFFD")
	if len(clean) <= maxBytes {
		return clean
	}
	if maxBytes <= 3 {
		return cutUTF8Prefix(clean, maxBytes)
	}
	return cutUTF8Prefix(clean, maxBytes-3) + "..."
}

func cutUTF8Prefix(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	for maxBytes > 0 && !utf8.RuneStart(s[maxBytes]) {
		maxBytes--
	}
	return s[:maxBytes]
}
