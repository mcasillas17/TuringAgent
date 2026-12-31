// Package curatedcatalog implements CON-REG-001: read-only discovery over
// allowlisted, digest-pinned curated MCP server and Agent Skill manifests.
//
// Security invariants:
//   - Strictly read-only and offline: discovery never installs, mutates,
//     enables, or executes anything, and never performs background network I/O.
//   - Registry presence is never trust: every entry carries an explicit trust
//     note, pinned version, and verified SHA-256 digest.
//   - Optional local manifest files are read through O_NOFOLLOW bounded regular
//     file descriptors (no symlinks, <= 2 MiB), decoded strictly with unknown
//     fields rejected, verified per-entry against allowlisted namespaces and
//     pinned SHA-256 digests, and may never overwrite bundled entry IDs.
//   - Installing a discovered skill always routes through SKL-002 quarantine;
//     registering a discovered MCP server always routes through
//     McpRegistryService (starts disabled, approval-required policies).
package curatedcatalog

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/safejson"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/rootedfile"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/skillfiles"
)

//go:embed catalog.json
var bundledCatalogJSON []byte

const (
	// RefreshPolicyManualLocalOnly documents that discovery reads only the
	// bundled catalog and optional verified local manifest file without making
	// unapproved outbound network requests.
	RefreshPolicyManualLocalOnly = "manual_local_only"

	// DefaultLocalManifestName is the optional verified manifest filename read
	// from MCPConfigRoot when present.
	DefaultLocalManifestName = "curated-catalog.json"

	OriginBundled       = "bundled"
	OriginLocalManifest = "local_manifest"

	maxLocalManifestBytes = 2 * 1024 * 1024
	maxCatalogEntries     = 128
	maxStringRunes        = 1024
	maxCapabilities       = 32
)

var (
	ErrEntryNotFound  = errors.New("curated catalog entry not found")
	ErrDigestMismatch = errors.New("curated catalog entry digest does not match reviewed sha256")
	ErrInvalidCatalog = errors.New("invalid curated catalog manifest")

	entryIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9:./_-]{2,127}$`)
	semverPattern  = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+([+-][0-9A-Za-z.-]+)?$`)
	sha256Pattern  = regexp.MustCompile(`^[0-9a-f]{64}$`)

	// AllowedNamespaces is the closed allowlist of namespaces accepted in
	// curated manifests.
	AllowedNamespaces = map[string]struct{}{
		"official":           {},
		"turing-curated":     {},
		"community-reviewed": {},
	}
)

type rawCatalogFile struct {
	CatalogVersion string          `json:"catalog_version"`
	RefreshedAt    string          `json:"refreshed_at"`
	RefreshPolicy  string          `json:"refresh_policy"`
	MCPServers     []rawMCPEntry   `json:"mcp_servers"`
	Skills         []rawSkillEntry `json:"skills"`
}

type rawMCPEntry struct {
	EntryID      string   `json:"entry_id"`
	Namespace    string   `json:"namespace"`
	Name         string   `json:"name"`
	DisplayName  string   `json:"display_name"`
	Description  string   `json:"description"`
	Category     string   `json:"category"`
	Version      string   `json:"version"`
	SHA256       string   `json:"sha256"`
	SourceURL    string   `json:"source_url"`
	HomepageURL  string   `json:"homepage_url"`
	License      string   `json:"license"`
	Tier         string   `json:"tier"`
	EndpointURL  string   `json:"endpoint_url"`
	AuthHint     string   `json:"auth_hint"`
	Capabilities []string `json:"capabilities"`
	TrustNote    string   `json:"trust_note"`
}

type rawSkillBundleFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type rawSkillEntry struct {
	EntryID       string               `json:"entry_id"`
	Namespace     string               `json:"namespace"`
	SkillID       string               `json:"skill_id"`
	Name          string               `json:"name"`
	Description   string               `json:"description"`
	Category      string               `json:"category"`
	Version       string               `json:"version"`
	BundleSHA256  string               `json:"bundle_sha256"`
	SourceURL     string               `json:"source_url"`
	License       string               `json:"license"`
	Author        string               `json:"author"`
	Compatibility string               `json:"compatibility"`
	Requires      []string             `json:"requires"`
	TrustNote     string               `json:"trust_note"`
	Files         []rawSkillBundleFile `json:"files"`
}

// MCPEntry is a verified, read-only curated MCP server manifest record.
type MCPEntry struct {
	EntryID      string
	Namespace    string
	Name         string
	DisplayName  string
	Description  string
	Category     string
	Version      string
	SHA256       string
	SourceURL    string
	HomepageURL  string
	License      string
	Tier         string
	EndpointURL  string
	AuthHint     string
	Capabilities []string
	TrustNote    string
	SourceOrigin string
}

// SkillEntry is a verified, read-only curated Agent Skill manifest record.
type SkillEntry struct {
	EntryID       string
	Namespace     string
	SkillID       string
	Name          string
	Description   string
	Category      string
	Version       string
	BundleSHA256  string
	SourceURL     string
	License       string
	Author        string
	Compatibility string
	Requires      []string
	TrustNote     string
	SourceOrigin  string
	Files         []skillfiles.BundleFile
}

// Catalog is the immutable, verified curated registry snapshot returned by
// Loader.Load.
type Catalog struct {
	CatalogVersion string
	ManifestSHA256 string
	RefreshedAt    string
	RefreshPolicy  string
	MCPServers     []MCPEntry
	Skills         []SkillEntry
	Warnings       []string
}

// Loader reads the bundled static curated catalog and an optional verified
// local manifest file inside a confined root directory.
type Loader struct {
	localRoot     string
	localFilename string
}

// NewLoader builds a read-only curated catalog loader. When localRoot is
// non-empty, Load additionally checks for an optional verified local manifest
// file named DefaultLocalManifestName inside localRoot (strictly confined,
// O_NOFOLLOW regular file only).
func NewLoader(localRoot string) *Loader {
	return &Loader{
		localRoot:     strings.TrimSpace(localRoot),
		localFilename: DefaultLocalManifestName,
	}
}

// NewLoaderWithFile builds a loader reading a specific filename inside
// localRoot.
func NewLoaderWithFile(localRoot, filename string) *Loader {
	return &Loader{
		localRoot:     strings.TrimSpace(localRoot),
		localFilename: strings.TrimSpace(filename),
	}
}

// ComputeMCPEntryDigest computes the canonical SHA-256 hex digest pinned by a
// curated MCP server manifest entry.
func ComputeMCPEntryDigest(entry MCPEntry) (string, error) {
	caps := append([]string(nil), entry.Capabilities...)
	sort.Strings(caps)
	capValues := make([]any, len(caps))
	for i, c := range caps {
		capValues[i] = c
	}
	payload := map[string]any{
		"auth_hint":    entry.AuthHint,
		"capabilities": capValues,
		"category":     entry.Category,
		"description":  entry.Description,
		"display_name": entry.DisplayName,
		"endpoint_url": entry.EndpointURL,
		"entry_id":     entry.EntryID,
		"homepage_url": entry.HomepageURL,
		"license":      entry.License,
		"name":         entry.Name,
		"namespace":    entry.Namespace,
		"source_url":   entry.SourceURL,
		"tier":         entry.Tier,
		"trust_note":   entry.TrustNote,
		"version":      entry.Version,
	}
	canonical, err := safejson.MarshalCanonical(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), nil
}

// Load parses and verifies the bundled catalog and, if present, merges verified
// entries from the optional local manifest file. Bundled catalog corruption is
// a hard error; local manifest issues fail closed for the local overlay and are
// surfaced in Catalog.Warnings without breaking bundled discovery.
func (l *Loader) Load() (Catalog, error) {
	bundledRaw, err := decodeStrictCatalog(bundledCatalogJSON)
	if err != nil {
		return Catalog{}, fmt.Errorf("%w: bundled catalog: %v", ErrInvalidCatalog, err)
	}
	cat, err := verifyBundledCatalog(bundledRaw, bundledCatalogJSON)
	if err != nil {
		return Catalog{}, err
	}
	if l == nil || l.localRoot == "" || l.localFilename == "" {
		return cat, nil
	}

	localPath := filepath.Join(l.localRoot, l.localFilename)
	info, statErr := os.Lstat(localPath)
	if errors.Is(statErr, os.ErrNotExist) {
		return cat, nil
	}
	if statErr != nil {
		cat.Warnings = append(cat.Warnings, "Local curated catalog could not be inspected; showing bundled catalog only.")
		return cat, nil
	}
	localBytes, readErr := rootedfile.ReadBoundedRegular(l.localRoot, localPath, maxLocalManifestBytes, info, "curated catalog root")
	if readErr != nil {
		cat.Warnings = append(cat.Warnings, "Local curated catalog was refused (must be a regular non-symlink file within size bounds); showing bundled catalog only.")
		return cat, nil
	}
	localRaw, parseErr := decodeStrictCatalog(localBytes)
	if parseErr != nil {
		cat.Warnings = append(cat.Warnings, "Local curated catalog JSON is invalid; showing bundled catalog only.")
		return cat, nil
	}

	mergeLocalOverlay(&cat, localRaw, localBytes)
	return cat, nil
}

// FilterMCP returns curated MCP server entries matching optional case-insensitive
// query and exact namespace filter.
func (c Catalog) FilterMCP(query, namespace string) []MCPEntry {
	q := strings.ToLower(strings.TrimSpace(query))
	ns := strings.ToLower(strings.TrimSpace(namespace))
	out := make([]MCPEntry, 0, len(c.MCPServers))
	for _, entry := range c.MCPServers {
		if ns != "" && strings.ToLower(entry.Namespace) != ns {
			continue
		}
		if q != "" && !matchesQuery(q, entry.EntryID, entry.Name, entry.DisplayName, entry.Description, entry.Category, entry.Namespace) {
			continue
		}
		out = append(out, entry)
	}
	return out
}

// FilterSkills returns curated Agent Skill entries matching optional
// case-insensitive query and exact category filter.
func (c Catalog) FilterSkills(query, category string) []SkillEntry {
	q := strings.ToLower(strings.TrimSpace(query))
	cat := strings.ToLower(strings.TrimSpace(category))
	out := make([]SkillEntry, 0, len(c.Skills))
	for _, entry := range c.Skills {
		if cat != "" && strings.ToLower(entry.Category) != cat {
			continue
		}
		if q != "" && !matchesQuery(q, entry.EntryID, entry.SkillID, entry.Name, entry.Description, entry.Category, entry.Namespace) {
			continue
		}
		out = append(out, entry)
	}
	return out
}

// LookupMCP finds a curated MCP server entry by exact entry_id and verifies
// expectedSHA256 matches its pinned digest.
func (c Catalog) LookupMCP(entryID, expectedSHA256 string) (MCPEntry, error) {
	id := strings.TrimSpace(entryID)
	want := strings.ToLower(strings.TrimSpace(expectedSHA256))
	for _, entry := range c.MCPServers {
		if entry.EntryID == id {
			if want == "" || entry.SHA256 != want {
				return MCPEntry{}, ErrDigestMismatch
			}
			return entry, nil
		}
	}
	return MCPEntry{}, ErrEntryNotFound
}

// LookupSkill finds a curated Agent Skill entry by exact entry_id and verifies
// expectedBundleSHA256 matches its pinned bundle digest.
func (c Catalog) LookupSkill(entryID, expectedBundleSHA256 string) (SkillEntry, error) {
	id := strings.TrimSpace(entryID)
	want := strings.ToLower(strings.TrimSpace(expectedBundleSHA256))
	for _, entry := range c.Skills {
		if entry.EntryID == id {
			if want == "" || entry.BundleSHA256 != want {
				return SkillEntry{}, ErrDigestMismatch
			}
			return entry, nil
		}
	}
	return SkillEntry{}, ErrEntryNotFound
}

func decodeStrictCatalog(raw []byte) (rawCatalogFile, error) {
	if !utf8.Valid(raw) {
		return rawCatalogFile{}, errors.New("manifest must be valid UTF-8")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var parsed rawCatalogFile
	if err := dec.Decode(&parsed); err != nil {
		return rawCatalogFile{}, err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return rawCatalogFile{}, errors.New("unexpected trailing JSON data")
	}
	if strings.TrimSpace(parsed.CatalogVersion) == "" {
		return rawCatalogFile{}, errors.New("catalog_version is required")
	}
	if len(parsed.MCPServers) > maxCatalogEntries || len(parsed.Skills) > maxCatalogEntries {
		return rawCatalogFile{}, fmt.Errorf("catalog exceeds maximum %d entries per kind", maxCatalogEntries)
	}
	return parsed, nil
}

func verifyBundledCatalog(raw rawCatalogFile, rawBytes []byte) (Catalog, error) {
	policy := strings.TrimSpace(raw.RefreshPolicy)
	if policy == "" {
		policy = RefreshPolicyManualLocalOnly
	}
	digest := sha256.Sum256(rawBytes)
	cat := Catalog{
		CatalogVersion: strings.TrimSpace(raw.CatalogVersion),
		ManifestSHA256: hex.EncodeToString(digest[:]),
		RefreshedAt:    strings.TrimSpace(raw.RefreshedAt),
		RefreshPolicy:  policy,
		MCPServers:     make([]MCPEntry, 0, len(raw.MCPServers)),
		Skills:         make([]SkillEntry, 0, len(raw.Skills)),
	}
	seenMCP := make(map[string]struct{}, len(raw.MCPServers))
	for _, item := range raw.MCPServers {
		entry, err := verifyMCPEntry(item, OriginBundled)
		if err != nil {
			return Catalog{}, fmt.Errorf("%w: bundled MCP entry %q: %v", ErrInvalidCatalog, item.EntryID, err)
		}
		if _, dup := seenMCP[entry.EntryID]; dup {
			return Catalog{}, fmt.Errorf("%w: duplicate bundled MCP entry %q", ErrInvalidCatalog, entry.EntryID)
		}
		seenMCP[entry.EntryID] = struct{}{}
		cat.MCPServers = append(cat.MCPServers, entry)
	}
	seenSkills := make(map[string]struct{}, len(raw.Skills))
	for _, item := range raw.Skills {
		entry, err := verifySkillEntry(item, OriginBundled)
		if err != nil {
			return Catalog{}, fmt.Errorf("%w: bundled skill entry %q: %v", ErrInvalidCatalog, item.EntryID, err)
		}
		if _, dup := seenSkills[entry.EntryID]; dup {
			return Catalog{}, fmt.Errorf("%w: duplicate bundled skill entry %q", ErrInvalidCatalog, entry.EntryID)
		}
		seenSkills[entry.EntryID] = struct{}{}
		cat.Skills = append(cat.Skills, entry)
	}
	sortCatalog(&cat)
	return cat, nil
}

func mergeLocalOverlay(cat *Catalog, local rawCatalogFile, localBytes []byte) {
	seenMCP := make(map[string]struct{}, len(cat.MCPServers))
	for _, e := range cat.MCPServers {
		seenMCP[e.EntryID] = struct{}{}
	}
	seenSkills := make(map[string]struct{}, len(cat.Skills))
	for _, e := range cat.Skills {
		seenSkills[e.EntryID] = struct{}{}
	}

	addedAny := false
	for _, item := range local.MCPServers {
		if len(cat.MCPServers) >= maxCatalogEntries {
			cat.Warnings = append(cat.Warnings, "Local curated catalog MCP entries exceeded registry bound; remaining entries skipped.")
			break
		}
		if _, exists := seenMCP[strings.TrimSpace(item.EntryID)]; exists {
			cat.Warnings = append(cat.Warnings, fmt.Sprintf("Skipped local MCP entry %q: duplicate entry_id.", sanitizeWarningToken(item.EntryID)))
			continue
		}
		entry, err := verifyMCPEntry(item, OriginLocalManifest)
		if err != nil {
			cat.Warnings = append(cat.Warnings, fmt.Sprintf("Refused local MCP entry %q: %v.", sanitizeWarningToken(item.EntryID), err))
			continue
		}
		seenMCP[entry.EntryID] = struct{}{}
		cat.MCPServers = append(cat.MCPServers, entry)
		addedAny = true
	}

	for _, item := range local.Skills {
		if len(cat.Skills) >= maxCatalogEntries {
			cat.Warnings = append(cat.Warnings, "Local curated catalog skill entries exceeded registry bound; remaining entries skipped.")
			break
		}
		if _, exists := seenSkills[strings.TrimSpace(item.EntryID)]; exists {
			cat.Warnings = append(cat.Warnings, fmt.Sprintf("Skipped local skill entry %q: duplicate entry_id.", sanitizeWarningToken(item.EntryID)))
			continue
		}
		entry, err := verifySkillEntry(item, OriginLocalManifest)
		if err != nil {
			cat.Warnings = append(cat.Warnings, fmt.Sprintf("Refused local skill entry %q: %v.", sanitizeWarningToken(item.EntryID), err))
			continue
		}
		seenSkills[entry.EntryID] = struct{}{}
		cat.Skills = append(cat.Skills, entry)
		addedAny = true
	}

	if addedAny {
		h := sha256.New()
		_, _ = h.Write([]byte(cat.ManifestSHA256))
		_, _ = h.Write([]byte{'\x00'})
		_, _ = h.Write(localBytes)
		cat.ManifestSHA256 = hex.EncodeToString(h.Sum(nil))
	}
	sortCatalog(cat)
}

func verifyMCPEntry(item rawMCPEntry, origin string) (MCPEntry, error) {
	entryID := strings.TrimSpace(item.EntryID)
	if !entryIDPattern.MatchString(entryID) {
		return MCPEntry{}, errors.New("invalid entry_id")
	}
	namespace := strings.TrimSpace(item.Namespace)
	if _, ok := AllowedNamespaces[namespace]; !ok {
		return MCPEntry{}, fmt.Errorf("namespace %q is not allowlisted", sanitizeWarningToken(namespace))
	}
	if origin != OriginBundled && namespace == "official" {
		return MCPEntry{}, errors.New(`namespace "official" is reserved for bundled catalog entries`)
	}
	name := strings.TrimSpace(item.Name)
	if name == "" || len([]rune(name)) > 64 || strings.ContainsAny(name, " \t\r\n/") {
		return MCPEntry{}, errors.New("invalid server name")
	}
	version := strings.TrimSpace(item.Version)
	if !semverPattern.MatchString(version) {
		return MCPEntry{}, errors.New("version must be pinned semver")
	}
	tier := strings.TrimSpace(item.Tier)
	if tier != "remote_url" && tier != "local_container" {
		return MCPEntry{}, errors.New("tier must be remote_url or local_container")
	}
	endpointURL, err := validateCatalogURL(item.EndpointURL, tier == "remote_url")
	if err != nil {
		return MCPEntry{}, fmt.Errorf("endpoint_url: %w", err)
	}
	sourceURL, err := validateCatalogURL(item.SourceURL, true)
	if err != nil {
		return MCPEntry{}, fmt.Errorf("source_url: %w", err)
	}
	homepageURL := ""
	if strings.TrimSpace(item.HomepageURL) != "" {
		homepageURL, err = validateCatalogURL(item.HomepageURL, true)
		if err != nil {
			return MCPEntry{}, fmt.Errorf("homepage_url: %w", err)
		}
	}
	if len(item.Capabilities) > maxCapabilities {
		return MCPEntry{}, errors.New("too many capability entries")
	}
	caps := make([]string, 0, len(item.Capabilities))
	for _, capItem := range item.Capabilities {
		trimmed := strings.TrimSpace(capItem)
		if trimmed == "" || len([]rune(trimmed)) > 128 {
			return MCPEntry{}, errors.New("invalid capability label")
		}
		caps = append(caps, trimmed)
	}
	sort.Strings(caps)

	declaredSHA := strings.ToLower(strings.TrimSpace(item.SHA256))
	if !sha256Pattern.MatchString(declaredSHA) {
		return MCPEntry{}, errors.New("sha256 must be a 64-character lowercase hex digest")
	}
	trustNote := strings.TrimSpace(item.TrustNote)
	if trustNote == "" {
		trustNote = "Registry listing is not trust. Registers disabled with approval-required tool policies."
	}
	entry := MCPEntry{
		EntryID:      entryID,
		Namespace:    namespace,
		Name:         name,
		DisplayName:  clampRunes(strings.TrimSpace(item.DisplayName), 120),
		Description:  clampRunes(strings.TrimSpace(item.Description), maxStringRunes),
		Category:     clampRunes(strings.TrimSpace(item.Category), 64),
		Version:      version,
		SHA256:       declaredSHA,
		SourceURL:    sourceURL,
		HomepageURL:  homepageURL,
		License:      clampRunes(strings.TrimSpace(item.License), 128),
		Tier:         tier,
		EndpointURL:  endpointURL,
		AuthHint:     clampRunes(strings.TrimSpace(item.AuthHint), 256),
		Capabilities: caps,
		TrustNote:    clampRunes(trustNote, 512),
		SourceOrigin: origin,
	}
	if entry.DisplayName == "" {
		entry.DisplayName = entry.Name
	}
	computed, err := ComputeMCPEntryDigest(entry)
	if err != nil {
		return MCPEntry{}, err
	}
	if computed != declaredSHA {
		return MCPEntry{}, errors.New("sha256 digest verification failed")
	}
	return entry, nil
}

func verifySkillEntry(item rawSkillEntry, origin string) (SkillEntry, error) {
	entryID := strings.TrimSpace(item.EntryID)
	if !entryIDPattern.MatchString(entryID) {
		return SkillEntry{}, errors.New("invalid entry_id")
	}
	namespace := strings.TrimSpace(item.Namespace)
	if _, ok := AllowedNamespaces[namespace]; !ok {
		return SkillEntry{}, fmt.Errorf("namespace %q is not allowlisted", sanitizeWarningToken(namespace))
	}
	if origin != OriginBundled && namespace == "official" {
		return SkillEntry{}, errors.New(`namespace "official" is reserved for bundled catalog entries`)
	}
	skillID := strings.TrimSpace(item.SkillID)
	category, _, err := skillfiles.ValidateSkillID(skillID)
	if err != nil {
		return SkillEntry{}, fmt.Errorf("invalid skill_id: %w", err)
	}
	version := strings.TrimSpace(item.Version)
	if !semverPattern.MatchString(version) {
		return SkillEntry{}, errors.New("version must be pinned semver")
	}
	sourceURL, err := validateCatalogURL(item.SourceURL, true)
	if err != nil {
		return SkillEntry{}, fmt.Errorf("source_url: %w", err)
	}
	declaredSHA := strings.ToLower(strings.TrimSpace(item.BundleSHA256))
	if !sha256Pattern.MatchString(declaredSHA) {
		return SkillEntry{}, errors.New("bundle_sha256 must be a 64-character lowercase hex digest")
	}
	if len(item.Files) == 0 {
		return SkillEntry{}, errors.New("skill entry must include bundle files")
	}
	files := make([]skillfiles.BundleFile, 0, len(item.Files))
	for _, f := range item.Files {
		files = append(files, skillfiles.BundleFile{
			Path:    f.Path,
			Content: []byte(f.Content),
		})
	}
	computedHash, err := skillfiles.ComputeBundleHash(files)
	if err != nil {
		return SkillEntry{}, fmt.Errorf("bundle hash: %w", err)
	}
	if computedHash != declaredSHA {
		return SkillEntry{}, errors.New("bundle_sha256 digest verification failed")
	}
	parsed, err := skillfiles.ValidateBundleFiles("/curated-catalog", skillID, files)
	if err != nil {
		return SkillEntry{}, fmt.Errorf("SKL-001 validation failed: %w", err)
	}
	if len(parsed.UnsupportedContent) > 0 {
		return SkillEntry{}, errors.New("curated skill bundles must not contain executable or script files")
	}
	trustNote := strings.TrimSpace(item.TrustNote)
	if trustNote == "" {
		trustNote = "Registry listing is not trust. Stages in SKL-002 quarantine and installs disabled with zero capability grants."
	}
	name := strings.TrimSpace(item.Name)
	if name == "" {
		name = parsed.Name
	}
	desc := strings.TrimSpace(item.Description)
	if desc == "" {
		desc = parsed.Description
	}
	license := strings.TrimSpace(item.License)
	if license == "" {
		license = parsed.License
	}
	author := strings.TrimSpace(item.Author)
	if author == "" {
		author = parsed.Author
	}
	compat := strings.TrimSpace(item.Compatibility)
	if compat == "" {
		compat = parsed.Compatibility
	}
	return SkillEntry{
		EntryID:       entryID,
		Namespace:     namespace,
		SkillID:       skillID,
		Name:          clampRunes(name, 120),
		Description:   clampRunes(desc, maxStringRunes),
		Category:      category,
		Version:       version,
		BundleSHA256:  declaredSHA,
		SourceURL:     sourceURL,
		License:       clampRunes(license, 128),
		Author:        clampRunes(author, 256),
		Compatibility: clampRunes(compat, 500),
		Requires:      append([]string(nil), parsed.Requires...),
		TrustNote:     clampRunes(trustNote, 512),
		SourceOrigin:  origin,
		Files:         files,
	}, nil
}

func validateCatalogURL(raw string, requireHTTPS bool) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len([]rune(trimmed)) > 512 {
		return "", errors.New("must be a non-empty URL <= 512 characters")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" {
		return "", errors.New("must be a valid absolute URL")
	}
	if parsed.User != nil {
		return "", errors.New("must not embed credentials")
	}
	if requireHTTPS {
		if parsed.Scheme != "https" {
			return "", errors.New("must use https")
		}
	} else if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", errors.New("must use http or https")
	}
	return trimmed, nil
}

func sortCatalog(cat *Catalog) {
	sort.Slice(cat.MCPServers, func(i, j int) bool {
		if cat.MCPServers[i].Namespace != cat.MCPServers[j].Namespace {
			return cat.MCPServers[i].Namespace < cat.MCPServers[j].Namespace
		}
		return cat.MCPServers[i].EntryID < cat.MCPServers[j].EntryID
	})
	sort.Slice(cat.Skills, func(i, j int) bool {
		if cat.Skills[i].Category != cat.Skills[j].Category {
			return cat.Skills[i].Category < cat.Skills[j].Category
		}
		return cat.Skills[i].EntryID < cat.Skills[j].EntryID
	})
}

func matchesQuery(q string, fields ...string) bool {
	for _, field := range fields {
		if strings.Contains(strings.ToLower(field), q) {
			return true
		}
	}
	return false
}

func clampRunes(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max])
}

func sanitizeWarningToken(value string) string {
	trimmed := strings.TrimSpace(value)
	var b strings.Builder
	for _, r := range trimmed {
		if b.Len() >= 64 {
			break
		}
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == ':' || r == '/' || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "unknown"
	}
	return b.String()
}
