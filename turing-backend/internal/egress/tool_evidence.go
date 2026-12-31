package egress

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// TrustClassExternalToolEvidence is the sole closed trust classification
	// stored on tool_evidence rows and reported in ToolEvidenceAttribution.
	// It marks retrieved tool outputs as untrusted external evidence — never
	// user-authored prose or promoted beliefs.
	TrustClassExternalToolEvidence = "external_tool_evidence"

	// ToolEvidenceContentType marks synthetic RecallHit message projections
	// backed by tool_evidence rows so legacy callers fail closed while
	// MEM-015-aware runtimes render explicit untrusted attribution framing.
	ToolEvidenceContentType = "tool_evidence"

	// ToolEvidenceEgressCategory is the explicit egress data category required
	// before attributed tool evidence may leave the local machine on a remote
	// run. Absent by default so remote runs strictly exclude tool evidence.
	ToolEvidenceEgressCategory = "tool_evidence"

	// DefaultToolEvidenceMaxBytes bounds one stored tool evidence excerpt by
	// default. MaxToolEvidenceBytes matches the SQLite CHECK ceiling (16 KiB).
	DefaultToolEvidenceMaxBytes = 8 * 1024
	MaxToolEvidenceBytes        = 16 * 1024

	maxToolEvidenceSourceLabelBytes = 512
)

// defaultToolEvidenceAllowlist names the default read-only external tools
// whose bounded outputs may be retained as attributed untrusted evidence.
var defaultToolEvidenceAllowlist = []string{
	"files/files.read",
	"integrations/github.get_issue",
	"web/web.fetch",
	"web/web.search",
}

// eligibleToolEvidenceTools is the hard-coded security ceiling on tools that
// may EVER be admitted into tool_evidence. Every entry is strictly read-only
// and non-secret-bearing: mutating tools, private mail/credential tools,
// memory/team/webhook tools, and arbitrary third-party MCP tools are excluded.
var eligibleToolEvidenceTools = map[string]struct{}{
	"files/files.read":                {},
	"files/files.list":                {},
	"files/files.search":              {},
	"integrations/github.get_issue":   {},
	"integrations/github.list_issues": {},
	"integrations/github.get_file":    {},
	"web/web.fetch":                   {},
	"web/web.search":                  {},
}

// shorthandToolEvidenceServer maps unambiguous bundled tool names onto their
// canonical server/tool identifier for operator convenience.
var shorthandToolEvidenceServer = map[string]string{
	"files.read":         "files",
	"files.list":         "files",
	"files.search":       "files",
	"github.get_issue":   "integrations",
	"github.list_issues": "integrations",
	"github.get_file":    "integrations",
	"web.fetch":          "web",
	"web.search":         "web",
}

// DefaultToolEvidenceAllowlist returns a fresh sorted copy of the default
// read-only tool evidence allowlist.
func DefaultToolEvidenceAllowlist() []string {
	out := make([]string, len(defaultToolEvidenceAllowlist))
	copy(out, defaultToolEvidenceAllowlist)
	return out
}

// CanonicalToolEvidenceKey normalizes serverName and toolName into the
// canonical "server/tool" key used by the allowlist.
func CanonicalToolEvidenceKey(serverName string, toolName string) string {
	server := strings.ToLower(strings.TrimSpace(serverName))
	tool := strings.ToLower(strings.TrimSpace(toolName))
	if server == "" || tool == "" {
		return ""
	}
	return server + "/" + tool
}

// IsEligibleToolEvidenceTool reports whether serverName/toolName is within the
// hard-coded read-only, non-secret security ceiling for MEM-015.
func IsEligibleToolEvidenceTool(serverName string, toolName string) bool {
	_, ok := eligibleToolEvidenceTools[CanonicalToolEvidenceKey(serverName, toolName)]
	return ok
}

// ParseToolEvidenceAllowlist parses TURING_TOOL_EVIDENCE_ALLOWLIST.
//
// An empty string selects DefaultToolEvidenceAllowlist(). "none" or "-"
// disables tool evidence capture cleanly (empty allowlist). Every other entry
// must name a strictly read-only eligible tool in eligibleToolEvidenceTools;
// mutating, secret-bearing, or unknown tools fail loudly.
func ParseToolEvidenceAllowlist(raw string) ([]string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return DefaultToolEvidenceAllowlist(), nil
	}
	if strings.EqualFold(trimmed, "none") || trimmed == "-" {
		return []string{}, nil
	}
	seen := make(map[string]struct{})
	out := make([]string, 0)
	for _, part := range strings.Split(trimmed, ",") {
		item := strings.ToLower(strings.TrimSpace(part))
		if item == "" {
			continue
		}
		var canonical string
		if strings.Contains(item, "/") {
			server, tool, ok := strings.Cut(item, "/")
			if !ok || strings.Contains(tool, "/") {
				return nil, fmt.Errorf("invalid tool evidence allowlist entry %q", part)
			}
			canonical = CanonicalToolEvidenceKey(server, tool)
		} else if server, ok := shorthandToolEvidenceServer[item]; ok {
			canonical = CanonicalToolEvidenceKey(server, item)
		} else {
			return nil, fmt.Errorf("tool %q is not an eligible read-only tool for evidence capture", strings.TrimSpace(part))
		}
		if _, eligible := eligibleToolEvidenceTools[canonical]; !eligible {
			return nil, fmt.Errorf("tool %q is not an eligible read-only tool for evidence capture", strings.TrimSpace(part))
		}
		if _, dup := seen[canonical]; dup {
			continue
		}
		seen[canonical] = struct{}{}
		out = append(out, canonical)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("allowlist must name at least one eligible read-only tool or 'none'")
	}
	sort.Strings(out)
	return out, nil
}

// ToolEvidenceAllowed reports whether serverName/toolName is both within the
// hard-coded read-only ceiling AND present in allowlist.
func ToolEvidenceAllowed(allowlist []string, serverName string, toolName string) bool {
	key := CanonicalToolEvidenceKey(serverName, toolName)
	if _, eligible := eligibleToolEvidenceTools[key]; !eligible {
		return false
	}
	return slices.Contains(allowlist, key)
}

// AllowsToolEvidenceRemoteEgress reports whether a remote run's signed egress
// data categories explicitly permit attributed tool evidence to leave this
// machine. No shipped public EgressDataCategory unlocks this today, so remote
// runs unconditionally fail closed until a dedicated consent category exists.
func AllowsToolEvidenceRemoteEgress(categories []string) bool {
	for _, cat := range categories {
		trimmed := strings.TrimSpace(cat)
		if strings.EqualFold(trimmed, ToolEvidenceEgressCategory) ||
			strings.EqualFold(trimmed, "EGRESS_DATA_CATEGORY_TOOL_EVIDENCE") {
			return true
		}
	}
	return false
}

// MemoryTraceScoreBucket maps a retrieval source kind, raw relevance score,
// and 1-based rank into a coarse, content-free bucket shared by both the
// orchestrator repository and the runtime worker so thresholds never drift.
func MemoryTraceScoreBucket(sourceKind string, score float64, rank int) string {
	switch sourceKind {
	case "pinned":
		return "pinned"
	case "semantic":
		switch {
		case score >= 0.80:
			return "high"
		case score >= 0.65:
			return "medium"
		default:
			return "low"
		}
	case "lexical", "cjk", "tool_evidence":
		switch {
		case rank == 1 || score >= 12.0:
			return "high"
		case (rank > 0 && rank <= 3) || score >= 5.0:
			return "medium"
		default:
			return "low"
		}
	default:
		return ""
	}
}

// IsSensitiveToolEvidencePath reports whether a sandbox file path names a
// likely credential or key file (.env, private keys, keystores, credential
// bundles) that must never be retained in tool_evidence even when files.read
// is allowlisted.
func IsSensitiveToolEvidencePath(rawPath string) bool {
	trimmed := strings.TrimSpace(strings.TrimPrefix(rawPath, "files:"))
	if trimmed == "" {
		return false
	}
	normalized := strings.ReplaceAll(trimmed, "\\", "/")
	base := strings.ToLower(path.Base(normalized))
	if base == ".env" || strings.HasPrefix(base, ".env.") || strings.HasSuffix(base, ".env") {
		return true
	}
	switch base {
	case "id_rsa", "id_ed25519", "id_ecdsa", "id_dsa",
		"credentials.json", "secrets.json", "secrets.yaml", "secrets.yml",
		".npmrc", ".pypirc", ".netrc", ".htpasswd":
		return true
	}
	for _, ext := range []string{".pem", ".key", ".p12", ".pfx", ".jks", ".keystore", ".kdbx"} {
		if strings.HasSuffix(base, ext) {
			return true
		}
	}
	return false
}

// ToolEvidenceSourceLabel derives a bounded, credential-free, single-line
// attribution label from canonical tool arguments (URL without userinfo/query
// secrets, GitHub owner/repo#issue, or logical sandbox path).
func ToolEvidenceSourceLabel(serverName string, toolName string, args map[string]any) string {
	key := CanonicalToolEvidenceKey(serverName, toolName)
	var raw string
	switch key {
	case "web/web.fetch":
		if u, ok := args["url"].(string); ok {
			raw = sanitizeSourceURL(u)
		}
	case "web/web.search":
		if q, ok := args["query"].(string); ok && strings.TrimSpace(q) != "" {
			raw = "web.search:" + strings.TrimSpace(q)
		}
	case "integrations/github.get_issue":
		owner, _ := args["owner"].(string)
		repo, _ := args["repo"].(string)
		if strings.TrimSpace(owner) != "" && strings.TrimSpace(repo) != "" {
			if num, ok := numericArg(args["issue_number"]); ok {
				raw = fmt.Sprintf("github:%s/%s#%d", strings.TrimSpace(owner), strings.TrimSpace(repo), num)
			} else {
				raw = fmt.Sprintf("github:%s/%s", strings.TrimSpace(owner), strings.TrimSpace(repo))
			}
		}
	case "integrations/github.list_issues":
		owner, _ := args["owner"].(string)
		repo, _ := args["repo"].(string)
		if strings.TrimSpace(owner) != "" && strings.TrimSpace(repo) != "" {
			raw = fmt.Sprintf("github:%s/%s/issues", strings.TrimSpace(owner), strings.TrimSpace(repo))
		}
	case "integrations/github.get_file":
		owner, _ := args["owner"].(string)
		repo, _ := args["repo"].(string)
		path, _ := args["path"].(string)
		if strings.TrimSpace(owner) != "" && strings.TrimSpace(repo) != "" {
			raw = fmt.Sprintf("github:%s/%s:%s", strings.TrimSpace(owner), strings.TrimSpace(repo), strings.TrimSpace(path))
		}
	case "files/files.read", "files/files.list", "files/files.search":
		if path, ok := args["path"].(string); ok && strings.TrimSpace(path) != "" {
			raw = "files:" + strings.TrimSpace(path)
		} else {
			raw = "files:."
		}
	}
	if raw == "" {
		raw = key
	}
	return SanitizeToolEvidenceSourceLabel(raw)
}

// SanitizeToolEvidenceSourceLabel normalizes an attribution label to bounded,
// credential-free, single-line UTF-8 text safe for storage and recall framing.
func SanitizeToolEvidenceSourceLabel(raw string) string {
	cleaned := redactEvidenceSecrets(strings.ToValidUTF8(raw, "\uFFFD"))
	var b strings.Builder
	b.Grow(min(len(cleaned), maxToolEvidenceSourceLabelBytes))
	space := false
	for _, r := range cleaned {
		if r == '\n' || r == '\r' || r == '\t' || unicode.IsControl(r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) {
			space = true
			continue
		}
		if space && b.Len() > 0 {
			b.WriteRune(' ')
		}
		space = false
		b.WriteRune(r)
	}
	return truncateEvidenceUTF8(strings.TrimSpace(b.String()), maxToolEvidenceSourceLabelBytes)
}

// SanitizeToolEvidenceContent strips any outer Turing retrieval frame wrapper,
// redacts common credential patterns, trims blank edges, and bounds the result
// to maxBytes on a UTF-8 rune boundary. Returns "" when nothing remains.
func SanitizeToolEvidenceContent(raw string, maxBytes int) string {
	if maxBytes <= 0 || maxBytes > MaxToolEvidenceBytes {
		maxBytes = DefaultToolEvidenceMaxBytes
	}
	unwrapped := UnwrapRetrievedContent(raw)
	valid := strings.ToValidUTF8(unwrapped, "\uFFFD")
	redacted := redactEvidenceSecrets(valid)
	trimmed := strings.TrimSpace(redacted)
	if trimmed == "" {
		return ""
	}
	return strings.TrimSpace(truncateEvidenceUTF8(trimmed, maxBytes))
}

// UnwrapRetrievedContent strips a single outer FrameRetrievedContent wrapper
// (BEGIN TURING_RETRIEVED_<LABEL>_<nonce> ... END TURING_RETRIEVED_<LABEL>_<nonce>)
// so stored tool evidence preserves the underlying tool payload cleanly without
// nesting stale nonces inside future recall frames.
func UnwrapRetrievedContent(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if !strings.HasPrefix(trimmed, "BEGIN TURING_RETRIEVED_") {
		return raw
	}
	firstNL := strings.IndexByte(trimmed, '\n')
	if firstNL < 0 {
		return raw
	}
	marker := strings.TrimPrefix(trimmed[:firstNL], "BEGIN ")
	endToken := "\nEND " + marker
	endIdx := strings.LastIndex(trimmed, endToken)
	if endIdx <= firstNL {
		return raw
	}
	body := trimmed[firstNL+1 : endIdx]
	// The line immediately following BEGIN is the framing instructions sentence.
	if secondNL := strings.IndexByte(body, '\n'); secondNL >= 0 {
		return body[secondNL+1:]
	}
	return body
}

var evidenceSecretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`),
	regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._~+/=-]{8,}`),
	regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{16,}\b`),
	regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}\b`),
	regexp.MustCompile(`\bsk-(?:proj-|live-|test-)?[A-Za-z0-9_-]{16,}\b`),
	regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}\b`),
	regexp.MustCompile(`\bxapp-[0-9]-[A-Za-z0-9-]{10,}\b`),
	regexp.MustCompile(`\bwhsec_[A-Za-z0-9+/=_-]{12,}\b`),
	regexp.MustCompile(`\b(?:AKIA|ASIA|ABIA|ACCA)[0-9A-Z]{16}\b`),
	regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\b`),
	// Matches prefixed env vars (OPENAI_API_KEY=..., DB_PASSWORD=...) and JSON
	// fields ("api_key": "...", "client_secret": "...", "password": "...").
	regexp.MustCompile(`(?i)(?:["']?[A-Za-z0-9_-]*(?:api[_-]?key|access[_-]?token|refresh[_-]?token|client[_-]?secret|secret[_-]?key|private[_-]?key|auth[_-]?token|password|passwd)["']?)\s*[:=]\s*["']?[^\s"',;]{6,}["']?`),
}

func redactEvidenceSecrets(text string) string {
	out := text
	for _, re := range evidenceSecretPatterns {
		out = re.ReplaceAllString(out, "[REDACTED]")
	}
	return out
}

func sanitizeSourceURL(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return strings.TrimSpace(raw)
	}
	parsed.User = nil
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return parsed.String()
}

func numericArg(v any) (int64, bool) {
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case int:
		return int64(n), true
	case int64:
		return n, true
	case int32:
		return int64(n), true
	default:
		return 0, false
	}
}

func truncateEvidenceUTF8(text string, maxBytes int) string {
	if len(text) <= maxBytes {
		return text
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut]
}
