// Package teamfiles reads the user's team/<id>/AGENT.md specialist profiles.
// Like skills, a profile lives in a file and its folder name is its identity;
// SQLite holds only the user's enablement and grant.
package teamfiles

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/rootedfile"
)

const (
	agentFileName         = "AGENT.md"
	maxAgentFileBytes     = 64 * 1024
	maxNameRunes          = 120
	maxDescriptionRunes   = 500
	maxEmojiRunes         = 16
	maxPatternRunes       = 128
	maxModelRunes         = 128
	maxExternalAgentRunes = 120
	revisionFormat        = "turing.agent-profile.v1"

	// ReservedID is the orchestrator's own name; no file may claim it.
	ReservedID = "turing"
)

const (
	MemoryNone    = "none"
	MemoryRead    = "read"
	MemoryPropose = "propose"
)

var profileIDPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,31}$`)

type Profile struct {
	ID                string
	Name              string
	Emoji             string
	Description       string
	Version           string
	Model             string
	ExternalAgent     string
	Tools             []string
	Skills            []string
	Requires          []string
	Memory            string
	MaxToolCalls      int
	MaxToolIterations int
	Instructions      string
	// Revision hashes the authority fields only, so a grant survives edits to
	// the instructions and display fields. Empty whenever ParseError is set.
	Revision      string
	ContentHash   string
	DefaultStatus DefaultStatus
	ParseError    string
}

type Store struct {
	root string
	mu   sync.Mutex
}

func New(root string) *Store {
	return &Store{root: filepath.Clean(root)}
}

// Writable reports whether the team profiles root is a real writable directory.
// Under Docker Compose `/team` is mounted read-only by default, so Writable
// returns false and in-app saves fail cleanly with ErrTeamRootReadOnly.
func (s *Store) Writable() bool {
	return rootedfile.DirWritable(s.root)
}

// Scan reads every profile folder directly under the root. A missing root is
// an empty team; a profile that fails to load is returned with ParseError set
// so one bad file never hides the others.
func (s *Store) Scan() ([]Profile, error) {
	info, err := os.Lstat(s.root)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("inspect team root: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return nil, errors.New("team root must be a real directory")
	}
	entries, err := os.ReadDir(s.root)
	if err != nil {
		return nil, fmt.Errorf("scan team root: %w", err)
	}
	profiles := make([]Profile, 0, len(entries))
	for _, entry := range entries {
		id := entry.Name()
		if strings.HasPrefix(id, ".") {
			continue
		}
		if entry.Type()&os.ModeSymlink != 0 {
			profiles = append(profiles, Profile{ID: displayID(id), ParseError: "profile folder must be a real directory, not a symlink"})
			continue
		}
		if !entry.IsDir() {
			continue
		}
		profile, found := s.load(id)
		if found {
			// Such a name fails the ID pattern, so it only ever names a
			// parse error; it must still survive the trip as a protobuf string.
			profile.ID = displayID(id)
			profile.ParseError = strings.ToValidUTF8(profile.ParseError, "\uFFFD")
			profiles = append(profiles, profile)
		}
	}
	slices.SortFunc(profiles, func(a, b Profile) int { return strings.Compare(a.ID, b.ID) })
	return profiles, nil
}

// displayID is the folder name as the API carries it. A name that is not UTF-8
// cannot be a protobuf string, so it is quoted; quoting keeps two such names
// apart, where replacing their bad bytes could make them collide.
func displayID(name string) string {
	if utf8.ValidString(name) {
		return name
	}
	return strconv.Quote(name)
}

// withoutPath drops the path an fs.PathError carries: a parse error is shown
// to the user as written, and the path is the container mount (/team/...),
// not anywhere on their machine.
func withoutPath(err error) error {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return pathErr.Err
	}
	return err
}

func (s *Store) load(id string) (Profile, bool) {
	filename := filepath.Join(s.root, id, agentFileName)
	info, err := os.Lstat(filename)
	if errors.Is(err, os.ErrNotExist) {
		return Profile{}, false
	}
	profile := Profile{ID: id}
	if err != nil {
		profile.ParseError = fmt.Sprintf("inspect %s: %v", agentFileName, withoutPath(err))
		return profile, true
	}
	if !profileIDPattern.MatchString(id) {
		profile.ParseError = "profile folder name must match ^[a-z][a-z0-9-]{1,31}$"
		return profile, true
	}
	if id == ReservedID {
		profile.ParseError = fmt.Sprintf("%q is reserved for the orchestrator", ReservedID)
		return profile, true
	}
	data, err := rootedfile.ReadBoundedRegular(s.root, filename, maxAgentFileBytes, info, "team root")
	if err != nil {
		profile.ParseError = fmt.Sprintf("read %s: %v", agentFileName, withoutPath(err))
		return profile, true
	}
	contentHash := rootedfile.ContentHash(data)
	defaultStatus := ClassifyDefault(id, data)
	parsed, err := parse(id, data)
	if err != nil {
		profile.ContentHash = contentHash
		profile.DefaultStatus = defaultStatus
		profile.ParseError = err.Error()
		return profile, true
	}
	parsed.ContentHash = contentHash
	parsed.DefaultStatus = defaultStatus
	return parsed, true
}

type frontmatter struct {
	Name              string             `yaml:"name"`
	Emoji             string             `yaml:"emoji"`
	Description       string             `yaml:"description"`
	Version           string             `yaml:"version"`
	Model             string             `yaml:"model"`
	ExternalAgent     string             `yaml:"external_agent"`
	Tools             []string           `yaml:"tools"`
	Skills            []string           `yaml:"skills"`
	Memory            string             `yaml:"memory"`
	Requires          []string           `yaml:"requires"`
	MaxToolCalls      toolCallLimit      `yaml:"max_tool_calls"`
	MaxToolIterations toolIterationLimit `yaml:"max_tool_iterations"`
}

// toolCallLimit is an integer the file wrote as one. yaml.v3 would otherwise
// truncate 12.5 to 12 and -0.5 to 0, so a declaration nobody meant would be
// granted.
type toolCallLimit int

func (limit *toolCallLimit) UnmarshalYAML(node *yaml.Node) error {
	value, err := decodeWholeNumber(node, "max_tool_calls")
	if err != nil {
		return err
	}
	*limit = toolCallLimit(value)
	return nil
}

type toolIterationLimit int

func (limit *toolIterationLimit) UnmarshalYAML(node *yaml.Node) error {
	value, err := decodeWholeNumber(node, "max_tool_iterations")
	if err != nil {
		return err
	}
	*limit = toolIterationLimit(value)
	return nil
}

func decodeWholeNumber(node *yaml.Node, field string) (int, error) {
	if node.Kind != yaml.ScalarNode || node.ShortTag() != "!!int" {
		return 0, fmt.Errorf("frontmatter %s must be a whole number", field)
	}
	var value int
	if err := node.Decode(&value); err != nil {
		return 0, err
	}
	return value, nil
}

func parse(id string, data []byte) (Profile, error) {
	if !utf8.Valid(data) {
		return Profile{}, fmt.Errorf("%s must be UTF-8 text", agentFileName)
	}
	yamlText, body, err := rootedfile.SplitFrontmatter(string(data), agentFileName)
	if err != nil {
		return Profile{}, err
	}
	decoder := yaml.NewDecoder(strings.NewReader(yamlText))
	decoder.KnownFields(true)
	var metadata frontmatter
	if err := decoder.Decode(&metadata); err != nil {
		return Profile{}, fmt.Errorf("parse frontmatter: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return Profile{}, errors.New("frontmatter must contain one YAML document")
		}
		return Profile{}, fmt.Errorf("parse frontmatter: %w", err)
	}
	// The file is UTF-8, but a YAML !!binary scalar decodes to arbitrary
	// bytes, which no protobuf string field can carry.
	for _, value := range slices.Concat(
		[]string{metadata.Name, metadata.Emoji, metadata.Description, metadata.Version, metadata.Model, metadata.ExternalAgent, metadata.Memory},
		metadata.Tools, metadata.Skills, metadata.Requires,
	) {
		if !utf8.ValidString(value) {
			return Profile{}, errors.New("frontmatter values must be UTF-8 text")
		}
	}

	profile := Profile{
		ID:                id,
		Name:              strings.TrimSpace(metadata.Name),
		Emoji:             strings.TrimSpace(metadata.Emoji),
		Description:       strings.TrimSpace(metadata.Description),
		Version:           strings.TrimSpace(metadata.Version),
		Model:             strings.TrimSpace(metadata.Model),
		ExternalAgent:     strings.TrimSpace(metadata.ExternalAgent),
		Memory:            strings.TrimSpace(metadata.Memory),
		MaxToolCalls:      int(metadata.MaxToolCalls),
		MaxToolIterations: int(metadata.MaxToolIterations),
		Instructions:      strings.TrimSpace(body),
	}
	switch {
	case profile.Name == "":
		return Profile{}, errors.New("frontmatter name is required")
	case profile.Description == "":
		return Profile{}, errors.New("frontmatter description is required")
	case utf8.RuneCountInString(profile.Name) > maxNameRunes:
		return Profile{}, fmt.Errorf("frontmatter name exceeds %d characters", maxNameRunes)
	case utf8.RuneCountInString(profile.Description) > maxDescriptionRunes:
		return Profile{}, fmt.Errorf("frontmatter description exceeds %d characters", maxDescriptionRunes)
	case utf8.RuneCountInString(profile.Emoji) > maxEmojiRunes:
		return Profile{}, fmt.Errorf("frontmatter emoji exceeds %d characters", maxEmojiRunes)
	case profile.MaxToolCalls < 0:
		return Profile{}, errors.New("frontmatter max_tool_calls must not be negative")
	case profile.MaxToolCalls > math.MaxInt32:
		return Profile{}, fmt.Errorf("frontmatter max_tool_calls must be at most %d", math.MaxInt32)
	case profile.MaxToolIterations < 0:
		return Profile{}, errors.New("frontmatter max_tool_iterations must not be negative")
	case profile.MaxToolIterations > math.MaxInt32:
		return Profile{}, fmt.Errorf("frontmatter max_tool_iterations must be at most %d", math.MaxInt32)
	}
	if profile.Model != "" && profile.ExternalAgent != "" {
		return Profile{}, errors.New("frontmatter cannot declare both model and external_agent")
	}
	if profile.Model != "" && (utf8.RuneCountInString(profile.Model) > maxModelRunes || strings.IndexFunc(profile.Model, invalidPatternRune) >= 0) {
		return Profile{}, fmt.Errorf("frontmatter model %q is invalid", profile.Model)
	}
	if profile.ExternalAgent != "" && (utf8.RuneCountInString(profile.ExternalAgent) > maxExternalAgentRunes || strings.IndexFunc(profile.ExternalAgent, unicode.IsControl) >= 0) {
		return Profile{}, fmt.Errorf("frontmatter external_agent %q is invalid", profile.ExternalAgent)
	}
	switch profile.Memory {
	case "":
		profile.Memory = MemoryNone
	case MemoryNone, MemoryRead, MemoryPropose:
	default:
		return Profile{}, fmt.Errorf("frontmatter memory %q must be none, read or propose", profile.Memory)
	}
	if profile.Tools, err = normalizePatterns("tools", metadata.Tools); err != nil {
		return Profile{}, err
	}
	if profile.Skills, err = normalizePatterns("skills", metadata.Skills); err != nil {
		return Profile{}, err
	}
	if profile.Requires, err = normalizeRequires(metadata.Requires); err != nil {
		return Profile{}, err
	}
	profile.Revision, err = revision(profile)
	if err != nil {
		return Profile{}, err
	}
	return profile, nil
}

// MatchPattern reports whether name matches an exact pattern or a trailing-*
// prefix pattern.
func MatchPattern(pattern, name string) bool {
	if prefix, wildcard := strings.CutSuffix(pattern, "*"); wildcard {
		return strings.HasPrefix(name, prefix)
	}
	return pattern == name
}

// MatchAny reports whether name matches any of patterns.
func MatchAny(patterns []string, name string) bool {
	for _, pattern := range patterns {
		if MatchPattern(pattern, name) {
			return true
		}
	}
	return false
}

// RequirementAlternatives splits a requires entry on '|' into its any-of
// patterns. Single-pattern requirements return a one-element slice.
func RequirementAlternatives(requirement string) []string {
	return strings.Split(requirement, "|")
}

// MatchRequirement reports whether name satisfies a requires entry, which may
// be a single tool pattern or a '|'-separated any-of disjunction of tool
// patterns.
func MatchRequirement(requirement, name string) bool {
	return MatchAny(RequirementAlternatives(requirement), name)
}

func normalizeSinglePattern(field, raw string, rejectServerSlash bool) (string, error) {
	value := strings.TrimSpace(raw)
	star := strings.IndexByte(value, '*')
	switch {
	case value == "", value == "*",
		utf8.RuneCountInString(value) > maxPatternRunes,
		strings.IndexFunc(value, invalidPatternRune) >= 0,
		strings.ContainsRune(value, '|'),
		star >= 0 && star != len(value)-1:
		return "", fmt.Errorf("frontmatter %s pattern %q must be an exact name or a prefix ending in *", field, value)
	}
	// Tool patterns name the tool without its server; skill IDs are
	// folder paths and keep their slashes.
	if rejectServerSlash {
		if server, tool, qualified := strings.Cut(value, "/"); qualified {
			return "", fmt.Errorf("frontmatter %s pattern %q names its server %q: write %s", field, value, server, tool)
		}
	}
	return value, nil
}

func normalizePatterns(field string, values []string) ([]string, error) {
	patterns := make([]string, 0, len(values))
	for _, raw := range values {
		value, err := normalizeSinglePattern(field, raw, field != "skills")
		if err != nil {
			return nil, err
		}
		patterns = append(patterns, value)
	}
	slices.Sort(patterns)
	return slices.Compact(patterns), nil
}

func normalizeRequires(values []string) ([]string, error) {
	patterns := make([]string, 0, len(values))
	for _, raw := range values {
		value := strings.TrimSpace(raw)
		if value == "" || utf8.RuneCountInString(value) > maxPatternRunes || strings.IndexFunc(value, invalidPatternRune) >= 0 {
			return nil, fmt.Errorf("frontmatter requires pattern %q must be an exact name, a prefix ending in *, or '|'-separated alternatives", value)
		}
		parts := strings.Split(value, "|")
		alts := make([]string, 0, len(parts))
		for _, part := range parts {
			alt, err := normalizeSinglePattern("requires", part, true)
			if err != nil {
				return nil, err
			}
			alts = append(alts, alt)
		}
		slices.Sort(alts)
		alts = slices.Compact(alts)
		patterns = append(patterns, strings.Join(alts, "|"))
	}
	slices.Sort(patterns)
	return slices.Compact(patterns), nil
}

func invalidPatternRune(r rune) bool {
	return unicode.IsSpace(r) || unicode.IsControl(r)
}

func revision(profile Profile) (string, error) {
	canonical, err := json.Marshal(struct {
		Format            string   `json:"format"`
		Tools             []string `json:"tools"`
		Skills            []string `json:"skills"`
		Memory            string   `json:"memory"`
		Model             string   `json:"model"`
		ExternalAgent     string   `json:"external_agent,omitempty"`
		Requires          []string `json:"requires"`
		MaxToolCalls      int      `json:"max_tool_calls"`
		MaxToolIterations int      `json:"max_tool_iterations,omitempty"`
	}{revisionFormat, profile.Tools, profile.Skills, profile.Memory, profile.Model, profile.ExternalAgent, profile.Requires, profile.MaxToolCalls, profile.MaxToolIterations})
	if err != nil {
		return "", fmt.Errorf("hash profile declaration: %w", err)
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), nil
}
