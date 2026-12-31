// Package skillfiles reads the user's local SKILL.md library without caching
// file-owned metadata in SQLite.
package skillfiles

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"syscall"
	"unicode"
	"unicode/utf8"

	"golang.org/x/sys/unix"
	"gopkg.in/yaml.v3"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/rootedfile"
)

const (
	maxSkillFileBytes      = 256 * 1024
	maxReferenceFileBytes  = 256 * 1024
	maxReferenceTotalBytes = 1024 * 1024
	maxReferenceFiles      = 64
	maxBundleFileBytes     = 1024 * 1024
	maxBundleTotalBytes    = 4 * 1024 * 1024
	maxBundleFiles         = 128
	maxBundleEntries       = 256
	maxBundleDepth         = 8
	maxNameRunes           = 120
	maxFolderSegmentRunes  = 120
	maxDescriptionRunes    = 1024
	maxCompatibilityRunes  = 500
	maxLicenseRunes        = 1024
	maxVersionRunes        = 256
	maxAuthorRunes         = 512
	maxCapabilityRunes     = 128
	maxMetadataEntries     = 32
	maxMetadataKeyRunes    = 64
	maxMetadataValueRunes  = 512
	maxAllowedTools        = 64
	maxAllowedToolRunes    = 128
	maxErrorExcerptRunes   = 48
	maxParseErrorRunes     = 512
)

const (
	reasonScriptDirectory          = "script in scripts/ directory (inert; never executed or loaded into prompts)"
	reasonExecutablePermission     = "file has executable permissions (inert; never executed or loaded into prompts)"
	reasonExecutableTextPermission = "file has executable permissions (never executed; UTF-8 text is still readable as skill content)"
	reasonExecutableFileType       = "script or binary file outside references/ (inert; never executed or loaded into prompts)"
)

var capabilityPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]*\.[a-z][a-z0-9_.-]*$`)

var executableExtensions = map[string]struct{}{
	".sh":    {},
	".bash":  {},
	".zsh":   {},
	".ksh":   {},
	".fish":  {},
	".py":    {},
	".pyw":   {},
	".js":    {},
	".mjs":   {},
	".cjs":   {},
	".ts":    {},
	".mts":   {},
	".cts":   {},
	".rb":    {},
	".pl":    {},
	".php":   {},
	".ps1":   {},
	".psm1":  {},
	".bat":   {},
	".cmd":   {},
	".exe":   {},
	".bin":   {},
	".com":   {},
	".so":    {},
	".dylib": {},
	".dll":   {},
	".wasm":  {},
}

// UnsupportedContent describes an executable or script file detected inside a
// skill bundle. These files remain inert and are never executed or loaded into
// prompts.
type UnsupportedContent struct {
	Path   string
	Reason string
}

type Skill struct {
	ID                 string
	Name               string
	Description        string
	Category           string
	Body               string
	Version            string
	Author             string
	License            string
	Compatibility      string
	Metadata           map[string]string
	AllowedTools       []string
	Requires           []string
	References         map[string]string
	UnsupportedContent []UnsupportedContent
	ParseError         string
	FolderPath         string
	Revision           string
	ContentHash        string
}

// QuarantineDirName is the reserved top-level hidden directory inside
// SKILLS_ROOT holding staged skill imports and rollback snapshots (SKL-002).
// Scan skips it only when it is a real directory so staged drafts are never
// discoverable by runs while a planted symlink still fails closed.
const QuarantineDirName = ".turing-quarantine"

type Store struct {
	root string
	mu   sync.Mutex
}

func New(root string) *Store {
	return &Store{root: filepath.Clean(root)}
}

func (s *Store) Root() string {
	return s.root
}

// Writable reports whether the skills root is a real writable directory.
func (s *Store) Writable() bool {
	return rootedfile.DirWritable(s.root)
}

func (s *Store) Scan() ([]Skill, error) {
	info, err := os.Lstat(s.root)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("inspect skills root: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return nil, errors.New("skills root must be a real directory")
	}

	var skills []Skill
	err = filepath.WalkDir(s.root, func(currentPath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if currentPath == s.root {
				return walkErr
			}
			relative, relErr := filepath.Rel(s.root, currentPath)
			if relErr != nil {
				return walkErr
			}
			id := sanitizeUTF8(filepath.ToSlash(relative))
			skills = append(skills, Skill{
				ID:         id,
				Name:       sanitizeUTF8(filepath.Base(currentPath)),
				Category:   sanitizeUTF8(filepath.ToSlash(filepath.Dir(relative))),
				FolderPath: sanitizeUTF8(currentPath),
				ParseError: sanitizeParseError(fmt.Sprintf("scan path: %v", walkErr)),
			})
			if entry != nil && entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if currentPath == s.root {
			return nil
		}

		relative, relErr := filepath.Rel(s.root, currentPath)
		if relErr != nil {
			return relErr
		}
		slashRel := filepath.ToSlash(relative)
		depth := strings.Count(slashRel, "/")

		if entry.Type()&os.ModeSymlink != 0 {
			switch depth {
			case 0:
				if entry.Name() == "SKILL.md" {
					skills = append(skills, Skill{
						ID:         ".",
						Name:       "SKILL.md",
						Category:   ".",
						FolderPath: sanitizeUTF8(s.root),
						ParseError: "SKILL.md must be inside a category and skill folder",
					})
				} else {
					skills = append(skills, Skill{
						ID:         sanitizeUTF8(slashRel),
						Name:       sanitizeUTF8(entry.Name()),
						Category:   sanitizeUTF8(slashRel),
						FolderPath: sanitizeUTF8(currentPath),
						ParseError: "category folder must be a real directory, not a symlink",
					})
				}
			case 1:
				if entry.Name() == "SKILL.md" {
					category := filepath.ToSlash(filepath.Dir(relative))
					skills = append(skills, Skill{
						ID:         sanitizeUTF8(category),
						Name:       sanitizeUTF8(filepath.Base(filepath.Dir(currentPath))),
						Category:   sanitizeUTF8(filepath.ToSlash(filepath.Dir(filepath.FromSlash(category)))),
						FolderPath: sanitizeUTF8(filepath.Dir(currentPath)),
						ParseError: fmt.Sprintf("skill %q must have exactly one category and skill folder", truncateForError(category)),
					})
				} else {
					skills = append(skills, Skill{
						ID:         sanitizeUTF8(slashRel),
						Name:       sanitizeUTF8(entry.Name()),
						Category:   sanitizeUTF8(filepath.ToSlash(filepath.Dir(relative))),
						FolderPath: sanitizeUTF8(currentPath),
						ParseError: "skill folder must be a real directory, not a symlink",
					})
				}
			}
			return nil
		}

		// Skip the reserved quarantine directory at depth 0 ONLY when it is a
		// real directory (symlinks were already refused above) so staged drafts
		// and rollback backups are never discoverable by runs.
		if depth == 0 && entry.IsDir() && entry.Name() == QuarantineDirName {
			return fs.SkipDir
		}

		// Depth 1 real directories (<category>/<skill>) containing SKILL.md are
		// loaded as complete skill bundles and skipped from further WalkDir
		// descent so oversized bundles fail fast in O(maxBundleFiles).
		if depth == 1 && entry.IsDir() {
			skillFile := filepath.Join(currentPath, "SKILL.md")
			skillInfo, statErr := os.Lstat(skillFile)
			if statErr == nil {
				skills = append(skills, s.loadSkillBundle(currentPath, skillFile, skillInfo))
				return fs.SkipDir
			}
			if !errors.Is(statErr, os.ErrNotExist) {
				skills = append(skills, Skill{
					ID:         sanitizeUTF8(slashRel),
					Name:       sanitizeUTF8(entry.Name()),
					Category:   sanitizeUTF8(filepath.ToSlash(filepath.Dir(relative))),
					FolderPath: sanitizeUTF8(currentPath),
					ParseError: sanitizeParseError(fmt.Sprintf("scan path: %v", statErr)),
				})
				return fs.SkipDir
			}
			return nil
		}

		if entry.Name() != "SKILL.md" {
			if entry.IsDir() && depth > maxBundleDepth+2 {
				return fs.SkipDir
			}
			return nil
		}
		folder := filepath.Dir(currentPath)
		id, identityErr := s.skillID(folder)
		skill := Skill{
			ID:         sanitizeUTF8(id),
			Name:       sanitizeUTF8(filepath.Base(folder)),
			Category:   sanitizeUTF8(filepath.ToSlash(filepath.Dir(filepath.FromSlash(id)))),
			FolderPath: sanitizeUTF8(folder),
		}
		if identityErr != nil {
			skill.ParseError = sanitizeParseError(identityErr.Error())
		} else {
			skill.ParseError = "SKILL.md must be inside a category and skill folder"
		}
		skills = append(skills, skill)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan skills root: %w", err)
	}
	sort.Slice(skills, func(i, j int) bool { return skills[i].ID < skills[j].ID })
	return skills, nil
}

func (s *Store) loadSkillBundle(folder, skillFile string, skillInfo os.FileInfo) Skill {
	id, identityErr := s.skillID(folder)
	base := Skill{
		ID:         sanitizeUTF8(id),
		Name:       sanitizeUTF8(filepath.Base(folder)),
		Category:   sanitizeUTF8(filepath.ToSlash(filepath.Dir(filepath.FromSlash(id)))),
		FolderPath: sanitizeUTF8(folder),
	}
	if identityErr != nil {
		base.ParseError = sanitizeParseError(identityErr.Error())
		return base
	}
	if skillInfo.Mode()&os.ModeSymlink != 0 {
		base.ParseError = "SKILL.md must be a regular file, not a symlink"
		return base
	}
	parsed, parseErr := parseSkillFile(s.root, skillFile, base, skillInfo)
	if parseErr != nil {
		base.ParseError = sanitizeParseError(parseErr.Error())
		return base
	}
	references, unsupported, bundleErr := inspectSkillBundle(s.root, id, skillInfo)
	if bundleErr != nil {
		// Fail closed: clear parsed instructions/metadata/grants when bundle
		// validation fails so malformed or hostile bundles never carry content.
		return Skill{
			ID:         base.ID,
			Name:       parsed.Name,
			Category:   base.Category,
			FolderPath: base.FolderPath,
			ParseError: sanitizeParseError(bundleErr.Error()),
		}
	}
	parsed.References = references
	parsed.UnsupportedContent = unsupported
	return parsed
}

func (s *Store) skillID(folder string) (string, error) {
	relative, err := filepath.Rel(s.root, folder)
	if err != nil {
		return "", fmt.Errorf("resolve skill folder: %w", err)
	}
	id := filepath.ToSlash(relative)
	if id == "." || strings.HasPrefix(id, "../") || id == ".." {
		return id, errors.New("SKILL.md must be inside a category and skill folder")
	}
	if strings.Count(id, "/") != 1 {
		return id, fmt.Errorf("skill %q must have exactly one category and skill folder", truncateForError(id))
	}
	category, skillDir, _ := strings.Cut(id, "/")
	if err := validateFolderSegment(category, "category"); err != nil {
		return id, err
	}
	if err := validateFolderSegment(skillDir, "skill"); err != nil {
		return id, err
	}
	return id, nil
}

func validateFolderSegment(segment, label string) error {
	if !utf8.ValidString(segment) {
		return fmt.Errorf("%s folder name must be valid UTF-8", label)
	}
	excerpt := truncateForError(segment)
	if segment == "" || segment == "." || segment == ".." {
		return fmt.Errorf("%s folder name %q is invalid", label, excerpt)
	}
	if len([]rune(segment)) > maxFolderSegmentRunes {
		return fmt.Errorf("%s folder name exceeds %d characters", label, maxFolderSegmentRunes)
	}
	if strings.TrimSpace(segment) != segment {
		return fmt.Errorf("%s folder name %q must not have leading or trailing whitespace", label, excerpt)
	}
	if hasAnyControlRune(segment) {
		return fmt.Errorf("%s folder name %q must not contain control characters", label, excerpt)
	}
	if strings.ContainsAny(segment, `/\`) {
		return fmt.Errorf("%s folder name %q must not contain path separators", label, excerpt)
	}
	if strings.HasPrefix(segment, ".") || strings.HasSuffix(segment, ".") || strings.Contains(segment, "..") {
		return fmt.Errorf("%s folder name %q is invalid", label, excerpt)
	}
	if strings.HasPrefix(segment, "-") || strings.HasSuffix(segment, "-") || strings.Contains(segment, "--") {
		return fmt.Errorf("%s folder name %q is invalid", label, excerpt)
	}
	if !hasLetterOrDigit(segment) {
		return fmt.Errorf("%s folder name %q must contain a letter or digit", label, excerpt)
	}
	return nil
}

type metadataMap map[string]string

func (m *metadataMap) UnmarshalYAML(node *yaml.Node) error {
	if node == nil || (node.Kind == yaml.ScalarNode && node.Tag == "!!null") {
		*m = nil
		return nil
	}
	if node.Kind != yaml.MappingNode {
		return errors.New("frontmatter metadata must be a key-value map of strings")
	}
	result := make(map[string]string, len(node.Content)/2)
	for i := 0; i+1 < len(node.Content); i += 2 {
		keyNode := node.Content[i]
		valueNode := node.Content[i+1]
		if keyNode.Kind != yaml.ScalarNode || keyNode.Tag == "!!null" {
			return errors.New("frontmatter metadata keys must be non-empty strings")
		}
		if valueNode.Kind != yaml.ScalarNode || valueNode.Tag == "!!null" {
			return fmt.Errorf("frontmatter metadata[%q] must be a scalar string value", truncateForError(keyNode.Value))
		}
		key := strings.TrimSpace(keyNode.Value)
		keyExcerpt := truncateForError(key)
		value := strings.TrimSpace(valueNode.Value)
		if key == "" {
			return errors.New("frontmatter metadata keys must be non-empty strings")
		}
		if len([]rune(key)) > maxMetadataKeyRunes {
			return fmt.Errorf("frontmatter metadata key %q exceeds %d characters", keyExcerpt, maxMetadataKeyRunes)
		}
		if hasAnyControlRune(key) {
			return fmt.Errorf("frontmatter metadata key %q must not contain control characters", keyExcerpt)
		}
		if _, duplicate := result[key]; duplicate {
			return fmt.Errorf("frontmatter metadata contains duplicate key %q", keyExcerpt)
		}
		if len(result) >= maxMetadataEntries {
			return fmt.Errorf("frontmatter metadata exceeds %d entries", maxMetadataEntries)
		}
		if len([]rune(value)) > maxMetadataValueRunes {
			return fmt.Errorf("frontmatter metadata[%q] exceeds %d characters", keyExcerpt, maxMetadataValueRunes)
		}
		if hasDisallowedMultilineControl(value) {
			return fmt.Errorf("frontmatter metadata[%q] contains invalid control characters", keyExcerpt)
		}
		result[key] = value
	}
	if len(result) == 0 {
		*m = nil
		return nil
	}
	*m = result
	return nil
}

type allowedToolsField []string

func (a *allowedToolsField) UnmarshalYAML(node *yaml.Node) error {
	if node == nil || (node.Kind == yaml.ScalarNode && node.Tag == "!!null") {
		*a = nil
		return nil
	}
	switch node.Kind {
	case yaml.ScalarNode:
		if node.Tag != "!!str" {
			return errors.New("frontmatter allowed-tools must be a space-separated string or list of strings")
		}
		parsed, err := parseAllowedToolsString(node.Value)
		if err != nil {
			return err
		}
		*a = parsed
		return nil
	case yaml.SequenceNode:
		if len(node.Content) > maxAllowedTools*4 {
			return fmt.Errorf("frontmatter allowed-tools exceeds %d entries", maxAllowedTools)
		}
		seen := make(map[string]struct{}, len(node.Content))
		tools := make([]string, 0, len(node.Content))
		for _, item := range node.Content {
			if item.Kind != yaml.ScalarNode || item.Tag != "!!str" {
				return errors.New("frontmatter allowed-tools entries must be strings")
			}
			entry := strings.TrimSpace(item.Value)
			if err := validateAllowedToolEntry(entry); err != nil {
				return err
			}
			if _, duplicate := seen[entry]; duplicate {
				continue
			}
			if len(tools) >= maxAllowedTools {
				return fmt.Errorf("frontmatter allowed-tools exceeds %d entries", maxAllowedTools)
			}
			seen[entry] = struct{}{}
			tools = append(tools, entry)
		}
		if len(tools) == 0 {
			*a = nil
			return nil
		}
		*a = tools
		return nil
	default:
		return errors.New("frontmatter allowed-tools must be a space-separated string or list of strings")
	}
}

func parseAllowedToolsString(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var (
		tools      []string
		seen       = make(map[string]struct{})
		token      strings.Builder
		tokenRunes int
		parenDepth int
		rawCount   int
	)
	flush := func() error {
		if token.Len() == 0 {
			return nil
		}
		entry := token.String()
		token.Reset()
		tokenRunes = 0
		rawCount++
		if rawCount > maxAllowedTools*4 {
			return fmt.Errorf("frontmatter allowed-tools exceeds %d entries", maxAllowedTools)
		}
		if err := validateAllowedToolEntry(entry); err != nil {
			return err
		}
		if _, duplicate := seen[entry]; duplicate {
			return nil
		}
		if len(tools) >= maxAllowedTools {
			return fmt.Errorf("frontmatter allowed-tools exceeds %d entries", maxAllowedTools)
		}
		seen[entry] = struct{}{}
		tools = append(tools, entry)
		return nil
	}
	for _, r := range raw {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			return nil, errors.New("frontmatter allowed-tools contains invalid control characters")
		}
		if parenDepth == 0 && unicode.IsSpace(r) {
			if err := flush(); err != nil {
				return nil, err
			}
			continue
		}
		if parenDepth > 0 && (r == '\n' || r == '\r' || r == '\t') {
			return nil, errors.New("frontmatter allowed-tools contains invalid control characters")
		}
		switch r {
		case '(':
			parenDepth++
		case ')':
			if parenDepth == 0 {
				return nil, errors.New("frontmatter allowed-tools has unbalanced parentheses")
			}
			parenDepth--
		}
		tokenRunes++
		if tokenRunes > maxAllowedToolRunes {
			return nil, fmt.Errorf("frontmatter allowed-tools entry exceeds %d characters", maxAllowedToolRunes)
		}
		token.WriteRune(r)
	}
	if parenDepth != 0 {
		return nil, errors.New("frontmatter allowed-tools has unbalanced parentheses")
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return tools, nil
}

func validateAllowedToolEntry(entry string) error {
	if entry == "" {
		return errors.New("frontmatter allowed-tools entries must be non-empty")
	}
	if len([]rune(entry)) > maxAllowedToolRunes {
		return fmt.Errorf("frontmatter allowed-tools entry exceeds %d characters", maxAllowedToolRunes)
	}
	if hasAnyControlRune(entry) {
		return errors.New("frontmatter allowed-tools contains invalid control characters")
	}
	depth := 0
	for _, r := range entry {
		switch r {
		case '(':
			depth++
		case ')':
			if depth == 0 {
				return errors.New("frontmatter allowed-tools has unbalanced parentheses")
			}
			depth--
		}
	}
	if depth != 0 {
		return errors.New("frontmatter allowed-tools has unbalanced parentheses")
	}
	return nil
}

type frontmatter struct {
	Name          string            `yaml:"name"`
	Description   string            `yaml:"description"`
	Version       string            `yaml:"version"`
	Author        string            `yaml:"author"`
	License       string            `yaml:"license"`
	Compatibility string            `yaml:"compatibility"`
	Metadata      metadataMap       `yaml:"metadata"`
	AllowedTools  allowedToolsField `yaml:"allowed-tools"`
	Requires      []string          `yaml:"requires"`
}

func parseSkillFile(root, filename string, base Skill, info os.FileInfo) (Skill, error) {
	if info == nil {
		var err error
		info, err = os.Lstat(filename)
		if err != nil {
			return Skill{}, fmt.Errorf("read SKILL.md: %w", err)
		}
	}
	data, err := readBoundedRegularFileWithinRootAfterInspect(root, filename, maxSkillFileBytes, info)
	if err != nil {
		return Skill{}, fmt.Errorf("read SKILL.md: %w", err)
	}
	parsed, err := parseSkillBytes(data, base)
	if err != nil {
		return Skill{}, err
	}
	contentHash := sha256.Sum256(data)
	revisionHash := sha256.Sum256([]byte(fmt.Sprintf(
		"%d:%d:%s:%x", info.ModTime().UnixNano(), info.Size(), statChangeToken(info), contentHash,
	)))
	parsed.Revision = fmt.Sprintf("%x", revisionHash)
	return parsed, nil
}

func parseSkillBytes(data []byte, base Skill) (Skill, error) {
	if int64(len(data)) > maxSkillFileBytes {
		return Skill{}, fmt.Errorf("SKILL.md exceeds %d bytes", maxSkillFileBytes)
	}
	if !utf8.Valid(data) {
		return Skill{}, errors.New("SKILL.md must be UTF-8 text")
	}
	yamlText, body, err := rootedfile.SplitFrontmatter(string(data), "SKILL.md")
	if err != nil {
		return Skill{}, err
	}
	decoder := yaml.NewDecoder(strings.NewReader(yamlText))
	decoder.KnownFields(true)
	var metadata frontmatter
	if err := decoder.Decode(&metadata); err != nil {
		return Skill{}, fmt.Errorf("parse frontmatter: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return Skill{}, errors.New("frontmatter must contain one YAML document")
		}
		return Skill{}, fmt.Errorf("parse frontmatter: %w", err)
	}

	metadata.Name = strings.TrimSpace(metadata.Name)
	metadata.Description = strings.TrimSpace(metadata.Description)
	metadata.Version = strings.TrimSpace(metadata.Version)
	metadata.Author = strings.TrimSpace(metadata.Author)
	metadata.License = strings.TrimSpace(metadata.License)
	metadata.Compatibility = strings.TrimSpace(metadata.Compatibility)

	if err := validateSkillName(metadata.Name); err != nil {
		return Skill{}, err
	}
	if err := validateDescription(metadata.Description); err != nil {
		return Skill{}, err
	}
	if err := validateOptionalText("version", metadata.Version, maxVersionRunes); err != nil {
		return Skill{}, err
	}
	if err := validateOptionalText("author", metadata.Author, maxAuthorRunes); err != nil {
		return Skill{}, err
	}
	if err := validateOptionalText("license", metadata.License, maxLicenseRunes); err != nil {
		return Skill{}, err
	}
	if err := validateCompatibility(metadata.Compatibility); err != nil {
		return Skill{}, err
	}
	requires, err := normalizeCapabilities(metadata.Requires)
	if err != nil {
		return Skill{}, err
	}

	// Preserve top-level Turing fields, falling back to standard Agent Skills
	// metadata.author / metadata.version when top-level fields are omitted.
	author := metadata.Author
	if author == "" {
		if candidate := metadata.Metadata["author"]; candidate != "" && len([]rune(candidate)) <= maxAuthorRunes && !hasDisallowedMultilineControl(candidate) {
			author = candidate
		}
	}
	version := metadata.Version
	if version == "" {
		if candidate := metadata.Metadata["version"]; candidate != "" && len([]rune(candidate)) <= maxVersionRunes && !hasDisallowedMultilineControl(candidate) {
			version = candidate
		}
	}

	base.Name = metadata.Name
	base.Description = metadata.Description
	base.Version = version
	base.Author = author
	base.License = metadata.License
	base.Compatibility = metadata.Compatibility
	if len(metadata.Metadata) > 0 {
		base.Metadata = make(map[string]string, len(metadata.Metadata))
		for k, v := range metadata.Metadata {
			base.Metadata[k] = v
		}
	}
	if len(metadata.AllowedTools) > 0 {
		base.AllowedTools = append([]string(nil), metadata.AllowedTools...)
	}
	base.Requires = requires
	base.Body = strings.TrimSpace(body)
	contentHash := sha256.Sum256(data)
	base.ContentHash = fmt.Sprintf("%x", contentHash)
	return base, nil
}

func validateSkillName(name string) error {
	switch {
	case name == "":
		return errors.New("frontmatter name is required")
	case len([]rune(name)) > maxNameRunes:
		return fmt.Errorf("frontmatter name exceeds %d characters", maxNameRunes)
	case hasAnyControlRune(name):
		return errors.New("frontmatter name must not contain control characters")
	case strings.HasPrefix(name, "/") || strings.HasPrefix(name, `\`):
		return errors.New("frontmatter name must not be a path")
	case name == "." || name == ".." || strings.Contains(name, "../") || strings.Contains(name, `..\`) || strings.HasSuffix(name, "/..") || strings.HasSuffix(name, `\..`):
		return errors.New("frontmatter name must not contain path traversal segments")
	case strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-"):
		return errors.New("frontmatter name must not start or end with a hyphen")
	case !strings.ContainsAny(name, " \t") && strings.Contains(name, "--"):
		return errors.New("frontmatter name must not contain consecutive hyphens")
	case !hasLetterOrDigit(name):
		return errors.New("frontmatter name must contain a letter or digit")
	default:
		return nil
	}
}

func validateDescription(description string) error {
	switch {
	case description == "":
		return errors.New("frontmatter description is required")
	case len([]rune(description)) > maxDescriptionRunes:
		return fmt.Errorf("frontmatter description exceeds %d characters", maxDescriptionRunes)
	case hasDisallowedMultilineControl(description):
		return errors.New("frontmatter description contains invalid control characters")
	default:
		return nil
	}
}

func validateCompatibility(compatibility string) error {
	if compatibility == "" {
		return nil
	}
	if len([]rune(compatibility)) > maxCompatibilityRunes {
		return fmt.Errorf("frontmatter compatibility exceeds %d characters", maxCompatibilityRunes)
	}
	if hasDisallowedMultilineControl(compatibility) {
		return errors.New("frontmatter compatibility contains invalid control characters")
	}
	return nil
}

func validateOptionalText(field, value string, maxRunes int) error {
	if value == "" {
		return nil
	}
	if len([]rune(value)) > maxRunes {
		return fmt.Errorf("frontmatter %s exceeds %d characters", field, maxRunes)
	}
	if hasDisallowedMultilineControl(value) {
		return fmt.Errorf("frontmatter %s contains invalid control characters", field)
	}
	return nil
}

func normalizeCapabilities(values []string) ([]string, error) {
	seen := make(map[string]struct{}, len(values))
	capabilities := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || len([]rune(value)) > maxCapabilityRunes || !capabilityPattern.MatchString(value) {
			return nil, fmt.Errorf("requires capability %q is invalid", value)
		}
		if _, duplicate := seen[value]; duplicate {
			continue
		}
		seen[value] = struct{}{}
		capabilities = append(capabilities, value)
	}
	sort.Strings(capabilities)
	return capabilities, nil
}

type bundleInspector struct {
	references   map[string]string
	unsupported  []UnsupportedContent
	bundleFiles  int
	bundleBytes  int64
	entriesSeen  int
	refFiles     int
	refBytes     int64
	sawSkillFile bool
	skillInfo    os.FileInfo
}

// inspectSkillBundle walks the entire skill directory strictly through
// O_DIRECTORY|O_NOFOLLOW descriptors rooted at skillsRoot, enforcing bundle
// ceilings, rejecting symlinks and non-regular files anywhere in the bundle,
// reading UTF-8 references, and collecting unsupported executable diagnostics.
func inspectSkillBundle(skillsRoot, skillID string, skillInfo os.FileInfo) (map[string]string, []UnsupportedContent, error) {
	category, skillDir, ok := strings.Cut(skillID, "/")
	if !ok {
		return nil, nil, fmt.Errorf("skill %q must have exactly one category and skill folder", truncateForError(skillID))
	}
	rootFile, err := openVerifiedRootDir(skillsRoot)
	if err != nil {
		return nil, nil, err
	}
	categoryFile, err := openChildDirNoFollow(rootFile, category)
	_ = rootFile.Close()
	if err != nil {
		return nil, nil, fmt.Errorf("open category folder: %w", err)
	}
	skillFile, err := openChildDirNoFollow(categoryFile, skillDir)
	_ = categoryFile.Close()
	if err != nil {
		return nil, nil, fmt.Errorf("open skill folder: %w", err)
	}
	defer func() { _ = skillFile.Close() }()

	inspector := &bundleInspector{
		references: make(map[string]string),
		skillInfo:  skillInfo,
	}
	if err := inspector.walkDir(skillFile, "", 0, false, false); err != nil {
		return nil, nil, err
	}
	if !inspector.sawSkillFile {
		return nil, nil, errors.New("SKILL.md disappeared during bundle inspection")
	}
	sort.Slice(inspector.unsupported, func(i, j int) bool {
		return inspector.unsupported[i].Path < inspector.unsupported[j].Path
	})
	return inspector.references, inspector.unsupported, nil
}

func (b *bundleInspector) walkDir(dirFile *os.File, relDir string, depth int, inReferences, inScripts bool) error {
	remaining := maxBundleEntries - b.entriesSeen
	if remaining <= 0 {
		return fmt.Errorf("skill bundle exceeds %d entries", maxBundleEntries)
	}
	entries, err := dirFile.ReadDir(remaining + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		if relDir == "" {
			return fmt.Errorf("read skill folder: %w", err)
		}
		return fmt.Errorf("read bundle folder %q: %w", relDir, err)
	}
	if len(entries) > remaining {
		return fmt.Errorf("skill bundle exceeds %d entries", maxBundleEntries)
	}
	b.entriesSeen += len(entries)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })

	for _, entry := range entries {
		name := entry.Name()
		if err := validateBundleEntryName(name); err != nil {
			return err
		}
		relPath := name
		if relDir != "" {
			relPath = relDir + "/" + name
		}
		var st unix.Stat_t
		if err := unix.Fstatat(int(dirFile.Fd()), name, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
			return fmt.Errorf("inspect bundle path %q: %w", relPath, err)
		}
		mode := uint32(st.Mode)
		fileType := mode & unix.S_IFMT
		if fileType == unix.S_IFLNK {
			if relDir == "" && name == "references" {
				return errors.New("references must be a real directory, not a symlink")
			}
			if inReferences {
				return fmt.Errorf("reference %q must not be a symlink", relPath)
			}
			return fmt.Errorf("bundle path %q must not be a symlink", relPath)
		}
		if relDir == "" && name == "references" && fileType != unix.S_IFDIR {
			return errors.New("references must be a real directory, not a symlink")
		}
		if fileType == unix.S_IFDIR {
			if depth+1 > maxBundleDepth {
				return fmt.Errorf("skill bundle exceeds maximum directory depth of %d", maxBundleDepth)
			}
			subDir, openErr := openChildDirNoFollow(dirFile, name)
			if openErr != nil {
				return fmt.Errorf("open bundle folder %q: %w", relPath, openErr)
			}
			walkErr := b.walkDir(
				subDir,
				relPath,
				depth+1,
				inReferences || (relDir == "" && name == "references"),
				inScripts || (relDir == "" && name == "scripts"),
			)
			_ = subDir.Close()
			if walkErr != nil {
				return walkErr
			}
			continue
		}
		if fileType != unix.S_IFREG {
			if inReferences {
				return fmt.Errorf("reference %q must be a regular file", relPath)
			}
			return fmt.Errorf("bundle path %q must be a regular file", relPath)
		}
		if relDir != "" && name == "SKILL.md" {
			return fmt.Errorf("nested SKILL.md at %q is not allowed inside a skill bundle", relPath)
		}

		b.bundleFiles++
		if b.bundleFiles > maxBundleFiles {
			return fmt.Errorf("skill bundle exceeds %d files", maxBundleFiles)
		}
		if st.Size < 0 {
			return fmt.Errorf("bundle path %q has invalid size", relPath)
		}
		isExecBit := mode&0o111 != 0

		if relDir == "" && name == "SKILL.md" {
			if !statMatchesFileInfo(st, b.skillInfo) {
				return errors.New("SKILL.md changed during bundle inspection")
			}
			b.sawSkillFile = true
			if st.Size > maxSkillFileBytes {
				return fmt.Errorf("SKILL.md exceeds %d bytes", maxSkillFileBytes)
			}
			if st.Size > maxBundleTotalBytes-b.bundleBytes {
				return fmt.Errorf("skill bundle exceeds %d bytes", maxBundleTotalBytes)
			}
			b.bundleBytes += st.Size
			if isExecBit {
				b.unsupported = append(b.unsupported, UnsupportedContent{
					Path:   relPath,
					Reason: reasonExecutableTextPermission,
				})
			}
			continue
		}

		if inReferences {
			if b.refFiles >= maxReferenceFiles {
				return fmt.Errorf("skill has more than %d reference files", maxReferenceFiles)
			}
			if st.Size > maxReferenceFileBytes {
				return fmt.Errorf("read reference %q: file exceeds %d bytes", name, maxReferenceFileBytes)
			}
			if st.Size > maxReferenceTotalBytes-b.refBytes {
				return fmt.Errorf("skill references exceed %d bytes", maxReferenceTotalBytes)
			}
			if st.Size > maxBundleTotalBytes-b.bundleBytes {
				return fmt.Errorf("skill bundle exceeds %d bytes", maxBundleTotalBytes)
			}
			data, readErr := readBoundedRegularAt(dirFile, name, maxReferenceFileBytes, st)
			if readErr != nil {
				return fmt.Errorf("read reference %q: %w", name, readErr)
			}
			if !utf8.Valid(data) {
				return fmt.Errorf("reference %q must be UTF-8 text", name)
			}
			actualSize := int64(len(data))
			if actualSize > maxReferenceTotalBytes-b.refBytes {
				return fmt.Errorf("skill references exceed %d bytes", maxReferenceTotalBytes)
			}
			if actualSize > maxBundleTotalBytes-b.bundleBytes {
				return fmt.Errorf("skill bundle exceeds %d bytes", maxBundleTotalBytes)
			}
			b.references[relPath] = string(data)
			b.refFiles++
			b.refBytes += actualSize
			b.bundleBytes += actualSize
			if isExecBit {
				b.unsupported = append(b.unsupported, UnsupportedContent{
					Path:   relPath,
					Reason: reasonExecutableTextPermission,
				})
			}
			continue
		}

		if st.Size > maxBundleFileBytes {
			return fmt.Errorf("bundle file %q exceeds %d bytes", relPath, maxBundleFileBytes)
		}
		if st.Size > maxBundleTotalBytes-b.bundleBytes {
			return fmt.Errorf("skill bundle exceeds %d bytes", maxBundleTotalBytes)
		}
		b.bundleBytes += st.Size

		// Non-reference executable or script content is never executed and
		// never loaded into prompts; expose it transparently as diagnostics.
		switch {
		case inScripts:
			b.unsupported = append(b.unsupported, UnsupportedContent{
				Path:   relPath,
				Reason: reasonScriptDirectory,
			})
		case isExecBit:
			b.unsupported = append(b.unsupported, UnsupportedContent{
				Path:   relPath,
				Reason: reasonExecutablePermission,
			})
		case hasExecutableExtension(name):
			b.unsupported = append(b.unsupported, UnsupportedContent{
				Path:   relPath,
				Reason: reasonExecutableFileType,
			})
		}
	}
	return nil
}

func validateBundleEntryName(name string) error {
	if !utf8.ValidString(name) {
		return errors.New("bundle path must be valid UTF-8")
	}
	excerpt := truncateForError(name)
	if name == "" || name == "." || name == ".." {
		return fmt.Errorf("bundle path %q is invalid", excerpt)
	}
	if strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("bundle path %q must not contain path separators", excerpt)
	}
	if hasAnyControlRune(name) {
		return fmt.Errorf("bundle path %q must not contain control characters", excerpt)
	}
	return nil
}

func hasExecutableExtension(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	_, ok := executableExtensions[ext]
	return ok
}

func openVerifiedRootDir(root string) (*os.File, error) {
	before, err := os.Lstat(root)
	if err != nil {
		return nil, fmt.Errorf("inspect skills root: %w", err)
	}
	if before.Mode()&os.ModeSymlink != 0 || !before.IsDir() {
		return nil, errors.New("skills root must be a real directory")
	}
	fd, err := unix.Open(root, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_DIRECTORY|unix.O_NOFOLLOW, 0)
	if err != nil {
		return nil, fmt.Errorf("open skills root: %w", err)
	}
	file := os.NewFile(uintptr(fd), root)
	if file == nil {
		_ = unix.Close(fd)
		return nil, errors.New("open skills root descriptor")
	}
	after, err := file.Stat()
	if err != nil || !os.SameFile(before, after) {
		_ = file.Close()
		if err != nil {
			return nil, err
		}
		return nil, errors.New("skills root changed while it was being opened")
	}
	return file, nil
}

func openChildDirNoFollow(parent *os.File, name string) (*os.File, error) {
	fd, err := unix.Openat(int(parent.Fd()), name, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_DIRECTORY|unix.O_NOFOLLOW, 0)
	if err != nil {
		if errors.Is(err, unix.ELOOP) || errors.Is(err, unix.ENOTDIR) {
			return nil, fmt.Errorf("path %q must be a real directory, not a symlink", truncateForError(name))
		}
		return nil, err
	}
	file := os.NewFile(uintptr(fd), name)
	if file == nil {
		_ = unix.Close(fd)
		return nil, errors.New("open directory descriptor")
	}
	return file, nil
}

func readBoundedRegularAt(parent *os.File, name string, maximum int64, inspected unix.Stat_t) ([]byte, error) {
	// O_NONBLOCK prevents blocking if the path is swapped for a FIFO between
	// Fstatat and Openat; Fstat below still rejects any non-regular file.
	fd, err := unix.Openat(int(parent.Fd()), name, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		if errors.Is(err, unix.ELOOP) {
			return nil, errors.New("file must be regular and not a symlink")
		}
		return nil, err
	}
	file := os.NewFile(uintptr(fd), name)
	if file == nil {
		_ = unix.Close(fd)
		return nil, errors.New("open file descriptor")
	}
	defer func() { _ = file.Close() }()
	var opened unix.Stat_t
	if err := unix.Fstat(fd, &opened); err != nil {
		return nil, err
	}
	if uint32(opened.Mode)&unix.S_IFMT != unix.S_IFREG || opened.Dev != inspected.Dev || opened.Ino != inspected.Ino {
		return nil, errors.New("file changed while it was being opened")
	}
	var buffer bytes.Buffer
	if _, err := io.Copy(&buffer, io.LimitReader(file, maximum+1)); err != nil {
		return nil, err
	}
	if int64(buffer.Len()) > maximum {
		return nil, fmt.Errorf("file exceeds %d bytes", maximum)
	}
	return buffer.Bytes(), nil
}

func statMatchesFileInfo(st unix.Stat_t, info os.FileInfo) bool {
	if info == nil {
		return true
	}
	if orig, ok := info.Sys().(*syscall.Stat_t); ok && orig != nil {
		return uint64(st.Dev) == uint64(orig.Dev) && uint64(st.Ino) == uint64(orig.Ino)
	}
	return true
}

func hasAnyControlRune(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return true
		}
	}
	return false
}

func hasDisallowedMultilineControl(value string) bool {
	for _, r := range value {
		if (unicode.IsControl(r) && r != '\n' && r != '\t') || unicode.Is(unicode.Bidi_Control, r) {
			return true
		}
	}
	return false
}

func hasLetterOrDigit(value string) bool {
	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

func sanitizeUTF8(value string) string {
	return strings.ToValidUTF8(value, "\uFFFD")
}

func truncateForError(value string) string {
	return truncateRunes(sanitizeUTF8(value), maxErrorExcerptRunes)
}

func sanitizeParseError(value string) string {
	return truncateRunes(sanitizeUTF8(value), maxParseErrorRunes)
}

func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit]) + "…"
}

func readBoundedRegularFileAfterInspect(filename string, maximum int64, info os.FileInfo) ([]byte, error) {
	return readBoundedRegularFileWithinRootAfterInspect(filepath.Dir(filename), filename, maximum, info)
}

func readBoundedRegularFileWithinRootAfterInspect(root, filename string, maximum int64, info os.FileInfo) ([]byte, error) {
	return rootedfile.ReadBoundedRegular(root, filename, maximum, info, "skills root")
}

func statChangeToken(info os.FileInfo) string {
	value := reflect.ValueOf(info.Sys())
	if !value.IsValid() {
		return ""
	}
	if value.Kind() == reflect.Pointer {
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return ""
	}
	var token strings.Builder
	for _, name := range []string{"Dev", "Ino", "Ctim", "Ctimespec", "Ctime", "Ctimensec"} {
		field := value.FieldByName(name)
		if field.IsValid() && field.CanInterface() {
			fmt.Fprintf(&token, "%s=%v;", name, field.Interface())
		}
	}
	return token.String()
}
