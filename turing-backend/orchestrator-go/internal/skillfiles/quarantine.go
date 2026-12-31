package skillfiles

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/sys/unix"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/rootedfile"
)

const (
	stagedSubdir            = "staged"
	rollbacksSubdir         = "rollbacks"
	manifestFileName        = "manifest.json"
	bundleSubdir            = "bundle"
	previousSubdir          = "previous"
	maxPendingStagedImports = 64
	maxSkillRollbacks       = 20
	maxSourceURLRunes       = 512
	maxManifestBytes        = 128 * 1024
)

var (
	importIDPattern   = regexp.MustCompile(`^sklimp_[a-zA-Z0-9_-]{8,64}$`)
	rollbackIDPattern = regexp.MustCompile(`^sklrb_[a-zA-Z0-9_-]{8,64}$`)
)

var (
	ErrSkillsRootReadOnly    = errors.New("skills folder is not writable")
	ErrSkillInvalidBundle    = errors.New("invalid skill bundle")
	ErrSkillStagedNotFound   = errors.New("staged skill import not found")
	ErrSkillRollbackNotFound = errors.New("skill rollback snapshot not found")
	ErrSkillStaleContent     = errors.New("skill changed since it was read")
	ErrSkillQuarantineFull   = errors.New("skill quarantine has reached its pending import limit")
	ErrSkillConfinement      = errors.New("path violates skills root confinement")
)

const (
	FindingSeverityInfo    = "info"
	FindingSeverityWarning = "warning"
)

type BundleFile struct {
	Path       string
	Content    []byte
	Executable bool
}

type ImportFinding struct {
	Severity string
	Code     string
	Path     string
	Message  string
}

type FileDiff struct {
	Path string
	Diff string
}

type ImportDiff struct {
	IsNewSkill         bool
	ExistingBundleHash string
	StagedBundleHash   string
	SkillMDDiff        string
	AddedFiles         []string
	ModifiedFiles      []string
	RemovedFiles       []string
	AddedRequires      []string
	RemovedRequires    []string
	FileDiffs          []FileDiff
}

type StagedImport struct {
	ImportID                   string
	SkillID                    string
	BundleHash                 string
	ExpectedExistingBundleHash string
	SourceURL                  string
	License                    string
	Origin                     string
	StagedAt                   string
	IdempotentNoChange         bool
	// CreatedNew is true only when StageImport published a brand-new quarantine
	// directory (false when returning an already-staged identical entry).
	CreatedNew bool
	Preview    Skill
	Findings   []ImportFinding
	Diff       ImportDiff
}

type RollbackRecord struct {
	RollbackID          string
	SkillID             string
	PreviousBundleHash  string
	InstalledBundleHash string
	HadPrevious         bool
	CreatedAt           string
}

type InstallResult struct {
	SkillID            string
	BundleHash         string
	RollbackID         string
	IdempotentNoChange bool
}

type RollbackResult struct {
	SkillID string
	Removed bool
}

type SkillDocument struct {
	Skill       Skill
	RawContent  string
	ContentHash string
	Writable    bool
}

type PreviewEditResult struct {
	Preview            Skill
	Findings           []ImportFinding
	Diff               ImportDiff
	Stale              bool
	CurrentContentHash string
	Writable           bool
}

type SaveDocumentResult struct {
	Document   SkillDocument
	Stale      bool
	Changed    bool
	RollbackID string
}

type stagedManifest struct {
	ImportID                   string   `json:"importId"`
	SkillID                    string   `json:"skillId"`
	BundleHash                 string   `json:"bundleHash"`
	ExpectedExistingBundleHash string   `json:"expectedExistingBundleHash"`
	SourceURL                  string   `json:"sourceUrl,omitempty"`
	License                    string   `json:"license,omitempty"`
	Origin                     string   `json:"origin"`
	StagedAt                   string   `json:"stagedAt"`
	IncomingExecutablePaths    []string `json:"incomingExecutablePaths,omitempty"`
}

type rollbackManifest struct {
	RollbackID          string `json:"rollbackId"`
	SkillID             string `json:"skillId"`
	PreviousBundleHash  string `json:"previousBundleHash,omitempty"`
	InstalledBundleHash string `json:"installedBundleHash"`
	HadPrevious         bool   `json:"hadPrevious"`
	CreatedAt           string `json:"createdAt"`
}

type installedBundleState struct {
	exists      bool
	skill       Skill
	files       map[string][]byte
	bundleHash  string
	skillMDHash string
}

// ValidateSkillID verifies that skillID has the exact `<category>/<skill>`
// shape allowed by SKL-001 and does not collide with reserved directories.
func ValidateSkillID(skillID string) (string, string, error) {
	if strings.Count(skillID, "/") != 1 {
		return "", "", fmt.Errorf("%w: skill_id %q must be <category>/<skill>", ErrSkillInvalidBundle, truncateForError(skillID))
	}
	category, skillDir, _ := strings.Cut(skillID, "/")
	if category == QuarantineDirName || skillDir == QuarantineDirName {
		return "", "", fmt.Errorf("%w: %q is reserved", ErrSkillInvalidBundle, QuarantineDirName)
	}
	if err := validateFolderSegment(category, "category"); err != nil {
		return "", "", fmt.Errorf("%w: %v", ErrSkillInvalidBundle, err)
	}
	if err := validateFolderSegment(skillDir, "skill"); err != nil {
		return "", "", fmt.Errorf("%w: %v", ErrSkillInvalidBundle, err)
	}
	return category, skillDir, nil
}

// StageImport validates an incoming skill bundle using SKL-001's strict loader,
// scans for security/compatibility findings, computes a reviewable diff against
// any currently installed bundle, and holds the bundle in quarantine without
// making it discoverable by runs (SKL-002).
func (s *Store) StageImport(skillID string, files []BundleFile, sourceURL, expectedExistingBundleHash, origin string) (StagedImport, error) {
	if _, _, err := ValidateSkillID(skillID); err != nil {
		return StagedImport{}, err
	}
	cleanURL, err := validateSourceURL(sourceURL)
	if err != nil {
		return StagedImport{}, err
	}
	normalizedFiles, incomingExec, err := normalizeIncomingBundleFiles(files)
	if err != nil {
		return StagedImport{}, err
	}
	if origin == "" {
		origin = "import"
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.Writable() {
		return StagedImport{}, ErrSkillsRootReadOnly
	}
	stagedRoot, err := s.ensureQuarantineSubdirLocked(stagedSubdir)
	if err != nil {
		return StagedImport{}, err
	}

	existing, err := s.inspectInstalledBundleLocked(skillID)
	if err != nil {
		return StagedImport{}, err
	}
	if expectedExistingBundleHash != "" && existing.bundleHash != expectedExistingBundleHash {
		return StagedImport{}, ErrSkillStaleContent
	}

	stagedBundleHash := computeBundleHash(normalizedFiles)
	parsed, tmpRoot, tmpBundleDir, err := s.materializeAndValidateBundleLocked(stagedRoot, skillID, normalizedFiles)
	if err != nil {
		return StagedImport{}, err
	}
	defer func() {
		if tmpRoot != "" {
			_ = os.RemoveAll(tmpRoot)
		}
	}()

	diff := buildImportDiff(existing, parsed, normalizedFiles, stagedBundleHash)
	findings := buildImportFindings(parsed, incomingExec, normalizedFiles)

	// Idempotent re-import against an identical installed bundle: report
	// no-change without staging a redundant copy or disturbing existing state.
	if existing.exists && existing.bundleHash == stagedBundleHash {
		return StagedImport{
			SkillID:            skillID,
			BundleHash:         stagedBundleHash,
			SourceURL:          cleanURL,
			License:            parsed.License,
			Origin:             origin,
			StagedAt:           time.Now().UTC().Format(time.RFC3339Nano),
			IdempotentNoChange: true,
			Preview:            parsed,
			Findings:           findings,
			Diff:               diff,
		}, nil
	}

	// Idempotent re-import against an already-staged identical quarantine entry
	// bound to the SAME currently installed bundle hash (Issue 9: if the
	// installed skill changed since the earlier staging, stage a fresh entry
	// bound to the new installed hash so review and install can succeed).
	existingStaged, err := s.listStagedImportsLocked(stagedRoot)
	if err != nil {
		return StagedImport{}, err
	}
	for _, item := range existingStaged {
		if item.SkillID == skillID &&
			item.BundleHash == stagedBundleHash &&
			item.SourceURL == cleanURL &&
			item.ExpectedExistingBundleHash == existing.bundleHash {
			return item, nil
		}
	}
	if len(existingStaged) >= maxPendingStagedImports {
		return StagedImport{}, ErrSkillQuarantineFull
	}

	importID, err := randomPrefixedID("sklimp_")
	if err != nil {
		return StagedImport{}, err
	}
	stagedAt := time.Now().UTC().Format(time.RFC3339Nano)
	manifest := stagedManifest{
		ImportID:                   importID,
		SkillID:                    skillID,
		BundleHash:                 stagedBundleHash,
		ExpectedExistingBundleHash: existing.bundleHash,
		SourceURL:                  cleanURL,
		License:                    parsed.License,
		Origin:                     origin,
		StagedAt:                   stagedAt,
		IncomingExecutablePaths:    sortedTrueKeys(incomingExec),
	}

	entryDir := filepath.Join(tmpRoot, "entry")
	if err := os.MkdirAll(entryDir, 0o700); err != nil {
		return StagedImport{}, wrapWriteErr("create staged import dir", err)
	}
	if err := os.Rename(tmpBundleDir, filepath.Join(entryDir, bundleSubdir)); err != nil {
		return StagedImport{}, wrapWriteErr("move staged bundle", err)
	}
	if err := writeJSONFileAtomic(filepath.Join(entryDir, manifestFileName), manifest); err != nil {
		return StagedImport{}, err
	}
	finalDir := filepath.Join(stagedRoot, importID)
	if err := os.Rename(entryDir, finalDir); err != nil {
		return StagedImport{}, wrapWriteErr("publish staged import", err)
	}
	_ = os.RemoveAll(tmpRoot)
	tmpRoot = ""

	return StagedImport{
		ImportID:                   importID,
		SkillID:                    skillID,
		BundleHash:                 stagedBundleHash,
		ExpectedExistingBundleHash: existing.bundleHash,
		SourceURL:                  cleanURL,
		License:                    parsed.License,
		Origin:                     origin,
		StagedAt:                   stagedAt,
		CreatedNew:                 true,
		Preview:                    parsed,
		Findings:                   findings,
		Diff:                       diff,
	}, nil
}

// HasRollback reports whether a rollback snapshot directory with rollbackID
// still exists on disk under SKILLS_ROOT/.turing-quarantine/rollbacks/.
func (s *Store) HasRollback(rollbackID string) bool {
	if !rollbackIDPattern.MatchString(rollbackID) {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entryDir := filepath.Join(s.root, QuarantineDirName, rollbacksSubdir, rollbackID)
	info, err := os.Lstat(entryDir)
	return err == nil && info.Mode()&os.ModeSymlink == 0 && info.IsDir()
}

// ListStagedImports lists all pending quarantined skill imports and available
// rollback snapshots.
func (s *Store) ListStagedImports() ([]StagedImport, []RollbackRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, err := os.Lstat(s.root); errors.Is(err, os.ErrNotExist) {
		return nil, nil, nil
	}
	quarantineRoot := filepath.Join(s.root, QuarantineDirName)
	qInfo, err := os.Lstat(quarantineRoot)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("inspect quarantine root: %w", err)
	}
	if qInfo.Mode()&os.ModeSymlink != 0 || !qInfo.IsDir() {
		return nil, nil, fmt.Errorf("%w: quarantine folder must be a real directory", ErrSkillConfinement)
	}

	var imports []StagedImport
	stagedRoot := filepath.Join(quarantineRoot, stagedSubdir)
	if stInfo, statErr := os.Lstat(stagedRoot); statErr == nil {
		if stInfo.Mode()&os.ModeSymlink != 0 || !stInfo.IsDir() {
			return nil, nil, fmt.Errorf("%w: staged folder must be a real directory", ErrSkillConfinement)
		}
		imports, err = s.listStagedImportsLocked(stagedRoot)
		if err != nil {
			return nil, nil, err
		}
	}

	var rollbacks []RollbackRecord
	rollbacksRoot := filepath.Join(quarantineRoot, rollbacksSubdir)
	if rbInfo, statErr := os.Lstat(rollbacksRoot); statErr == nil {
		if rbInfo.Mode()&os.ModeSymlink != 0 || !rbInfo.IsDir() {
			return nil, nil, fmt.Errorf("%w: rollbacks folder must be a real directory", ErrSkillConfinement)
		}
		rollbacks, err = s.listRollbacksLocked(rollbacksRoot)
		if err != nil {
			return nil, nil, err
		}
	}
	return imports, rollbacks, nil
}

// InstallStaged verifies the staged bundle hash and existing-bundle compare-and-set
// hash, re-validates via SKL-001, snapshots the previous installed bundle for
// rollback, invokes preSwap (which disables the skill and clears capability
// grants in SQLite BEFORE any new bytes land on disk), and atomically swaps
// the staged bundle into SKILLS_ROOT.
func (s *Store) InstallStaged(importID, expectedBundleHash string, preSwap func(skillID string) error) (InstallResult, error) {
	if !importIDPattern.MatchString(importID) {
		return InstallResult{}, ErrSkillStagedNotFound
	}
	if strings.TrimSpace(expectedBundleHash) == "" {
		return InstallResult{}, fmt.Errorf("%w: expected_bundle_hash is required", ErrSkillInvalidBundle)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.Writable() {
		return InstallResult{}, ErrSkillsRootReadOnly
	}
	stagedRoot, err := s.ensureQuarantineSubdirLocked(stagedSubdir)
	if err != nil {
		return InstallResult{}, err
	}
	rollbacksRoot, err := s.ensureQuarantineSubdirLocked(rollbacksSubdir)
	if err != nil {
		return InstallResult{}, err
	}

	entryDir := filepath.Join(stagedRoot, importID)
	manifest, files, parsed, err := s.loadStagedEntryLocked(entryDir)
	if err != nil {
		return InstallResult{}, err
	}
	if parsed.ParseError != "" {
		return InstallResult{}, fmt.Errorf("%w: %s", ErrSkillInvalidBundle, parsed.ParseError)
	}
	recomputedHash := computeBundleHash(files)
	if manifest.BundleHash != expectedBundleHash || recomputedHash != expectedBundleHash {
		return InstallResult{}, ErrSkillStaleContent
	}

	existing, err := s.inspectInstalledBundleLocked(manifest.SkillID)
	if err != nil {
		return InstallResult{}, err
	}
	if existing.exists && existing.bundleHash == recomputedHash {
		_ = os.RemoveAll(entryDir)
		return InstallResult{
			SkillID:            manifest.SkillID,
			BundleHash:         recomputedHash,
			IdempotentNoChange: true,
		}, nil
	}
	if existing.bundleHash != manifest.ExpectedExistingBundleHash {
		return InstallResult{}, ErrSkillStaleContent
	}

	rollbackID, err := s.captureRollbackSnapshotLocked(rollbacksRoot, manifest.SkillID, existing, recomputedHash)
	if err != nil {
		return InstallResult{}, err
	}
	// Fail-closed ordering (Issue 3): disable the skill and revoke capability
	// grants in SQLite BEFORE any new bytes move onto the live skills path.
	if preSwap != nil {
		if err := preSwap(manifest.SkillID); err != nil {
			_ = os.RemoveAll(filepath.Join(rollbacksRoot, rollbackID))
			return InstallResult{}, err
		}
	}
	if err := s.swapBundleIntoTargetLocked(manifest.SkillID, filepath.Join(entryDir, bundleSubdir), existing.bundleHash); err != nil {
		_ = os.RemoveAll(filepath.Join(rollbacksRoot, rollbackID))
		return InstallResult{}, err
	}
	_ = os.RemoveAll(entryDir)
	s.pruneOldRollbacksLocked(rollbacksRoot)

	return InstallResult{
		SkillID:    manifest.SkillID,
		BundleHash: recomputedHash,
		RollbackID: rollbackID,
	}, nil
}

// DiscardStaged removes one pending quarantined skill import without touching
// installed skills.
func (s *Store) DiscardStaged(importID string) (string, error) {
	if !importIDPattern.MatchString(importID) {
		return "", ErrSkillStagedNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.Writable() {
		return "", ErrSkillsRootReadOnly
	}
	stagedRoot := filepath.Join(s.root, QuarantineDirName, stagedSubdir)
	entryDir := filepath.Join(stagedRoot, importID)
	info, err := os.Lstat(entryDir)
	if errors.Is(err, os.ErrNotExist) {
		return "", ErrSkillStagedNotFound
	}
	if err != nil {
		return "", fmt.Errorf("inspect staged import: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return "", fmt.Errorf("%w: staged import must be a real directory", ErrSkillConfinement)
	}
	manifest, err := readStagedManifest(entryDir)
	skillID := ""
	if err == nil {
		skillID = manifest.SkillID
	}
	if err := os.RemoveAll(entryDir); err != nil {
		return "", wrapWriteErr("remove staged import", err)
	}
	return skillID, nil
}

// RollbackInstall reverses a prior install using its rollback snapshot,
// compare-and-set against the currently installed bundle hash. When an
// interrupted swap left the target missing and the snapshot holds a previous
// bundle, rollback is still allowed so the owner can always recover (Issue 10).
func (s *Store) RollbackInstall(rollbackID, expectedCurrentBundleHash string, preSwap func(skillID string, removing bool) error) (RollbackResult, error) {
	if !rollbackIDPattern.MatchString(rollbackID) {
		return RollbackResult{}, ErrSkillRollbackNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.Writable() {
		return RollbackResult{}, ErrSkillsRootReadOnly
	}
	rollbacksRoot := filepath.Join(s.root, QuarantineDirName, rollbacksSubdir)
	entryDir := filepath.Join(rollbacksRoot, rollbackID)
	info, err := os.Lstat(entryDir)
	if errors.Is(err, os.ErrNotExist) {
		return RollbackResult{}, ErrSkillRollbackNotFound
	}
	if err != nil {
		return RollbackResult{}, fmt.Errorf("inspect rollback snapshot: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return RollbackResult{}, fmt.Errorf("%w: rollback snapshot must be a real directory", ErrSkillConfinement)
	}
	manifest, err := readRollbackManifest(entryDir)
	if err != nil {
		return RollbackResult{}, err
	}
	if _, _, err := ValidateSkillID(manifest.SkillID); err != nil {
		return RollbackResult{}, err
	}

	current, err := s.inspectInstalledBundleLocked(manifest.SkillID)
	if err != nil {
		return RollbackResult{}, err
	}
	wantHash := expectedCurrentBundleHash
	if wantHash == "" {
		wantHash = manifest.InstalledBundleHash
	}
	missingRecoverable := !current.exists && manifest.HadPrevious && wantHash == manifest.InstalledBundleHash
	if !missingRecoverable && (!current.exists || current.bundleHash != wantHash) {
		return RollbackResult{}, ErrSkillStaleContent
	}

	if !manifest.HadPrevious {
		if preSwap != nil {
			if err := preSwap(manifest.SkillID, true); err != nil {
				return RollbackResult{}, err
			}
		}
		category, skillDir, _ := strings.Cut(manifest.SkillID, "/")
		targetDir := filepath.Join(s.root, category, skillDir)
		if err := os.RemoveAll(targetDir); err != nil {
			return RollbackResult{}, wrapWriteErr("remove rolled-back skill", err)
		}
		// Best-effort remove empty category dir.
		_ = os.Remove(filepath.Join(s.root, category))
		_ = os.RemoveAll(entryDir)
		return RollbackResult{SkillID: manifest.SkillID, Removed: true}, nil
	}

	previousDir := filepath.Join(entryDir, previousSubdir)
	prevInfo, err := os.Lstat(previousDir)
	if err != nil || prevInfo.Mode()&os.ModeSymlink != 0 || !prevInfo.IsDir() {
		return RollbackResult{}, fmt.Errorf("%w: rollback snapshot bundle is missing", ErrSkillRollbackNotFound)
	}
	prevFiles, err := readDirBundleFiles(previousDir)
	if err != nil {
		return RollbackResult{}, err
	}
	if computeBundleHash(prevFiles) != manifest.PreviousBundleHash {
		return RollbackResult{}, ErrSkillStaleContent
	}
	if _, err := validateBundleInMemory(s.root, manifest.SkillID, prevFiles); err != nil {
		return RollbackResult{}, err
	}
	if preSwap != nil {
		if err := preSwap(manifest.SkillID, false); err != nil {
			return RollbackResult{}, err
		}
	}
	if err := s.swapBundleIntoTargetLocked(manifest.SkillID, previousDir, current.bundleHash); err != nil {
		return RollbackResult{}, err
	}
	_ = os.RemoveAll(entryDir)
	return RollbackResult{SkillID: manifest.SkillID, Removed: false}, nil
}

// GetDocument reads a skill's raw SKILL.md bytes, SHA-256 content hash, and
// parsed metadata through confined O_NOFOLLOW descriptors (OPS-003).
func (s *Store) GetDocument(skillID string) (SkillDocument, error) {
	category, skillDir, err := ValidateSkillID(skillID)
	if err != nil {
		return SkillDocument{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	filename := filepath.Join(s.root, category, skillDir, "SKILL.md")
	info, err := os.Lstat(filename)
	if errors.Is(err, os.ErrNotExist) {
		return SkillDocument{}, os.ErrNotExist
	}
	if err != nil {
		return SkillDocument{}, err
	}
	data, err := rootedfile.ReadBoundedRegular(s.root, filename, maxSkillFileBytes, info, "skills root")
	if err != nil {
		return SkillDocument{}, err
	}
	loaded := s.loadSkillBundle(filepath.Dir(filename), filename, info)
	return SkillDocument{
		Skill:       loaded,
		RawContent:  string(data),
		ContentHash: rootedfile.ContentHash(data),
		Writable:    s.Writable(),
	}, nil
}

// PreviewEdit validates an edited SKILL.md (combined with any existing bundle
// references) via SKL-001 purely in memory without touching /tmp or modifying
// any installed file (OPS-003 / Issue 1).
func (s *Store) PreviewEdit(skillID, rawContent, expectedContentHash string) (PreviewEditResult, error) {
	if _, _, err := ValidateSkillID(skillID); err != nil {
		return PreviewEditResult{}, err
	}
	if len(rawContent) > maxSkillFileBytes {
		return PreviewEditResult{}, fmt.Errorf("%w: SKILL.md exceeds %d bytes", ErrSkillInvalidBundle, maxSkillFileBytes)
	}
	if !utf8.ValidString(rawContent) {
		return PreviewEditResult{}, fmt.Errorf("%w: SKILL.md must be UTF-8 text", ErrSkillInvalidBundle)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	existing, err := s.inspectInstalledBundleLocked(skillID)
	if err != nil {
		return PreviewEditResult{}, err
	}
	proposedFiles := make(map[string][]byte, len(existing.files)+1)
	for rel, content := range existing.files {
		if rel != "SKILL.md" {
			proposedFiles[rel] = append([]byte(nil), content...)
		}
	}
	proposedFiles["SKILL.md"] = []byte(rawContent)

	parsed, err := validateBundleInMemory(s.root, skillID, proposedFiles)
	if err != nil {
		return PreviewEditResult{}, err
	}

	stagedHash := computeBundleHash(proposedFiles)
	diff := buildImportDiff(existing, parsed, proposedFiles, stagedHash)
	findings := buildImportFindings(parsed, nil, proposedFiles)
	stale := expectedContentHash != existing.skillMDHash

	return PreviewEditResult{
		Preview:            parsed,
		Findings:           findings,
		Diff:               diff,
		Stale:              stale,
		CurrentContentHash: existing.skillMDHash,
		Writable:           s.Writable(),
	}, nil
}

// SaveDocument atomically saves a validated SKILL.md with compare-and-set on
// expectedContentHash, reusing SKL-002's validation, rollback snapshot,
// fail-closed preSwap disablement (Issue 3), and atomic swap path (OPS-003 /
// F8b). On hash mismatch it writes nothing and returns Stale=true together
// with the current document bytes and hash.
func (s *Store) SaveDocument(skillID, rawContent, expectedContentHash string, createNew bool, preSwap func(skillID string) error) (SaveDocumentResult, error) {
	if _, _, err := ValidateSkillID(skillID); err != nil {
		return SaveDocumentResult{}, err
	}
	if len(rawContent) > maxSkillFileBytes {
		return SaveDocumentResult{}, fmt.Errorf("%w: SKILL.md exceeds %d bytes", ErrSkillInvalidBundle, maxSkillFileBytes)
	}
	if !utf8.ValidString(rawContent) {
		return SaveDocumentResult{}, fmt.Errorf("%w: SKILL.md must be UTF-8 text", ErrSkillInvalidBundle)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.Writable() {
		return SaveDocumentResult{}, ErrSkillsRootReadOnly
	}
	existing, err := s.inspectInstalledBundleLocked(skillID)
	if err != nil {
		return SaveDocumentResult{}, err
	}
	currentDoc := SkillDocument{
		Skill:       existing.skill,
		RawContent:  string(existing.files["SKILL.md"]),
		ContentHash: existing.skillMDHash,
		Writable:    true,
	}

	if createNew {
		if existing.exists {
			return SaveDocumentResult{Document: currentDoc, Stale: true, Changed: false}, nil
		}
		if expectedContentHash != "" {
			return SaveDocumentResult{Document: currentDoc, Stale: true, Changed: false}, nil
		}
	} else {
		if !existing.exists {
			return SaveDocumentResult{}, os.ErrNotExist
		}
		if expectedContentHash != existing.skillMDHash {
			return SaveDocumentResult{Document: currentDoc, Stale: true, Changed: false}, nil
		}
	}

	newHash := rootedfile.ContentHash([]byte(rawContent))
	if !createNew && existing.skillMDHash == newHash {
		return SaveDocumentResult{Document: currentDoc, Stale: false, Changed: false}, nil
	}

	proposedFiles := make(map[string][]byte, len(existing.files)+1)
	for rel, content := range existing.files {
		if rel != "SKILL.md" {
			proposedFiles[rel] = append([]byte(nil), content...)
		}
	}
	proposedFiles["SKILL.md"] = []byte(rawContent)

	stagedRoot, err := s.ensureQuarantineSubdirLocked(stagedSubdir)
	if err != nil {
		return SaveDocumentResult{}, err
	}
	rollbacksRoot, err := s.ensureQuarantineSubdirLocked(rollbacksSubdir)
	if err != nil {
		return SaveDocumentResult{}, err
	}

	_, tmpRoot, tmpBundleDir, err := s.materializeAndValidateBundleLocked(stagedRoot, skillID, proposedFiles)
	if err != nil {
		return SaveDocumentResult{}, err
	}
	defer func() { _ = os.RemoveAll(tmpRoot) }()

	proposedBundleHash := computeBundleHash(proposedFiles)
	rollbackID, err := s.captureRollbackSnapshotLocked(rollbacksRoot, skillID, existing, proposedBundleHash)
	if err != nil {
		return SaveDocumentResult{}, err
	}
	if preSwap != nil {
		if err := preSwap(skillID); err != nil {
			_ = os.RemoveAll(filepath.Join(rollbacksRoot, rollbackID))
			return SaveDocumentResult{}, err
		}
	}
	if err := s.swapBundleIntoTargetLocked(skillID, tmpBundleDir, existing.bundleHash); err != nil {
		_ = os.RemoveAll(filepath.Join(rollbacksRoot, rollbackID))
		return SaveDocumentResult{}, err
	}
	s.pruneOldRollbacksLocked(rollbacksRoot)

	category, skillDir, _ := strings.Cut(skillID, "/")
	filename := filepath.Join(s.root, category, skillDir, "SKILL.md")
	info, err := os.Lstat(filename)
	if err != nil {
		return SaveDocumentResult{}, err
	}
	reloaded := s.loadSkillBundle(filepath.Dir(filename), filename, info)
	return SaveDocumentResult{
		Document: SkillDocument{
			Skill:       reloaded,
			RawContent:  rawContent,
			ContentHash: newHash,
			Writable:    true,
		},
		Stale:      false,
		Changed:    true,
		RollbackID: rollbackID,
	}, nil
}

func (s *Store) ensureQuarantineSubdirLocked(subdir string) (string, error) {
	rootFile, err := openVerifiedRootDir(s.root)
	if err != nil {
		return "", err
	}
	_ = rootFile.Close()

	qDir := filepath.Join(s.root, QuarantineDirName)
	if err := ensureRealDir(qDir); err != nil {
		return "", err
	}
	sub := filepath.Join(qDir, subdir)
	if err := ensureRealDir(sub); err != nil {
		return "", err
	}
	return sub, nil
}

func ensureRealDir(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		if mkErr := os.Mkdir(path, 0o700); mkErr != nil {
			return wrapWriteErr("create directory", mkErr)
		}
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return fmt.Errorf("%w: %q must be a real directory", ErrSkillConfinement, filepath.Base(path))
	}
	return nil
}

func (s *Store) inspectInstalledBundleLocked(skillID string) (installedBundleState, error) {
	category, skillDir, err := ValidateSkillID(skillID)
	if err != nil {
		return installedBundleState{}, err
	}
	catPath := filepath.Join(s.root, category)
	catInfo, err := os.Lstat(catPath)
	if errors.Is(err, os.ErrNotExist) {
		return installedBundleState{}, nil
	}
	if err != nil {
		return installedBundleState{}, err
	}
	if catInfo.Mode()&os.ModeSymlink != 0 || !catInfo.IsDir() {
		return installedBundleState{}, fmt.Errorf("%w: category folder must be a real directory", ErrSkillConfinement)
	}
	skillPath := filepath.Join(catPath, skillDir)
	skillInfo, err := os.Lstat(skillPath)
	if errors.Is(err, os.ErrNotExist) {
		return installedBundleState{}, nil
	}
	if err != nil {
		return installedBundleState{}, err
	}
	if skillInfo.Mode()&os.ModeSymlink != 0 || !skillInfo.IsDir() {
		return installedBundleState{}, fmt.Errorf("%w: skill folder must be a real directory", ErrSkillConfinement)
	}

	files, err := readConfinedBundleFiles(s.root, category, skillDir)
	if err != nil {
		return installedBundleState{}, err
	}
	skillMDPath := filepath.Join(skillPath, "SKILL.md")
	skillMDInfo, statErr := os.Lstat(skillMDPath)
	var loaded Skill
	if statErr == nil {
		loaded = s.loadSkillBundle(skillPath, skillMDPath, skillMDInfo)
	}
	var skillMDHash string
	if mdBytes, ok := files["SKILL.md"]; ok {
		skillMDHash = rootedfile.ContentHash(mdBytes)
	}
	return installedBundleState{
		exists:      true,
		skill:       loaded,
		files:       files,
		bundleHash:  computeBundleHash(files),
		skillMDHash: skillMDHash,
	}, nil
}

func readConfinedBundleFiles(skillsRoot, category, skillDir string) (map[string][]byte, error) {
	rootFile, err := openVerifiedRootDir(skillsRoot)
	if err != nil {
		return nil, err
	}
	catFile, err := openChildDirNoFollow(rootFile, category)
	_ = rootFile.Close()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSkillConfinement, err)
	}
	dirFile, err := openChildDirNoFollow(catFile, skillDir)
	_ = catFile.Close()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSkillConfinement, err)
	}
	defer func() { _ = dirFile.Close() }()
	return collectBundleFilesFromDir(dirFile)
}

func readDirBundleFiles(dirPath string) (map[string][]byte, error) {
	dirFile, err := openVerifiedRootDir(dirPath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = dirFile.Close() }()
	return collectBundleFilesFromDir(dirFile)
}

func collectBundleFilesFromDir(rootDir *os.File) (map[string][]byte, error) {
	files := make(map[string][]byte)
	var totalBytes int64
	var entriesSeen int
	var walk func(dir *os.File, relDir string, depth int) error
	walk = func(dir *os.File, relDir string, depth int) error {
		remaining := maxBundleEntries - entriesSeen
		if remaining <= 0 {
			return fmt.Errorf("%w: bundle exceeds %d entries", ErrSkillInvalidBundle, maxBundleEntries)
		}
		entries, err := dir.ReadDir(remaining + 1)
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		if len(entries) > remaining {
			return fmt.Errorf("%w: bundle exceeds %d entries", ErrSkillInvalidBundle, maxBundleEntries)
		}
		entriesSeen += len(entries)
		sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
		for _, entry := range entries {
			name := entry.Name()
			if err := validateBundleEntryName(name); err != nil {
				return fmt.Errorf("%w: %v", ErrSkillInvalidBundle, err)
			}
			relPath := name
			if relDir != "" {
				relPath = relDir + "/" + name
			}
			var st unix.Stat_t
			if err := unix.Fstatat(int(dir.Fd()), name, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
				return err
			}
			ft := uint32(st.Mode) & unix.S_IFMT
			if ft == unix.S_IFLNK {
				return fmt.Errorf("%w: symlink at %q is not allowed", ErrSkillConfinement, relPath)
			}
			if ft == unix.S_IFDIR {
				if depth+1 > maxBundleDepth {
					return fmt.Errorf("%w: bundle exceeds maximum depth %d", ErrSkillInvalidBundle, maxBundleDepth)
				}
				sub, openErr := openChildDirNoFollow(dir, name)
				if openErr != nil {
					return openErr
				}
				walkErr := walk(sub, relPath, depth+1)
				_ = sub.Close()
				if walkErr != nil {
					return walkErr
				}
				continue
			}
			if ft != unix.S_IFREG {
				return fmt.Errorf("%w: non-regular file at %q", ErrSkillConfinement, relPath)
			}
			if len(files) >= maxBundleFiles {
				return fmt.Errorf("%w: bundle exceeds %d files", ErrSkillInvalidBundle, maxBundleFiles)
			}
			data, readErr := readBoundedRegularAt(dir, name, maxBundleFileBytes, st)
			if readErr != nil {
				return readErr
			}
			if int64(len(data)) > maxBundleTotalBytes-totalBytes {
				return fmt.Errorf("%w: bundle exceeds %d bytes", ErrSkillInvalidBundle, maxBundleTotalBytes)
			}
			totalBytes += int64(len(data))
			files[relPath] = data
		}
		return nil
	}
	if err := walk(rootDir, "", 0); err != nil {
		return nil, err
	}
	return files, nil
}

func (s *Store) materializeAndValidateBundleLocked(parentDir, skillID string, files map[string][]byte) (Skill, string, string, error) {
	category, skillDir, _ := strings.Cut(skillID, "/")
	tmpRoot, err := os.MkdirTemp(parentDir, ".tmp-*")
	if err != nil {
		return Skill{}, "", "", wrapWriteErr("create temporary staging dir", err)
	}
	bundleRoot := filepath.Join(tmpRoot, "validate")
	bundleDir := filepath.Join(bundleRoot, category, skillDir)
	if err := os.MkdirAll(bundleDir, 0o700); err != nil {
		_ = os.RemoveAll(tmpRoot)
		return Skill{}, "", "", wrapWriteErr("create temporary bundle dir", err)
	}
	paths := sortedMapKeys(files)
	for _, relPath := range paths {
		target := filepath.Join(bundleDir, filepath.FromSlash(relPath))
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			_ = os.RemoveAll(tmpRoot)
			return Skill{}, "", "", wrapWriteErr("create bundle subdirectory", err)
		}
		// Always strip execute bits on disk (0600) so skill bundle files are
		// strictly non-executable data.
		if err := os.WriteFile(target, files[relPath], 0o600); err != nil {
			_ = os.RemoveAll(tmpRoot)
			return Skill{}, "", "", wrapWriteErr("write staged bundle file", err)
		}
	}
	skillMDPath := filepath.Join(bundleDir, "SKILL.md")
	skillMDInfo, err := os.Lstat(skillMDPath)
	if err != nil {
		_ = os.RemoveAll(tmpRoot)
		return Skill{}, "", "", fmt.Errorf("%w: SKILL.md is required", ErrSkillInvalidBundle)
	}
	validator := New(bundleRoot)
	parsed := validator.loadSkillBundle(bundleDir, skillMDPath, skillMDInfo)
	if parsed.ParseError != "" {
		_ = os.RemoveAll(tmpRoot)
		return Skill{}, "", "", fmt.Errorf("%w: %s", ErrSkillInvalidBundle, parsed.ParseError)
	}
	parsed.FolderPath = filepath.Join(s.root, category, skillDir)
	return parsed, tmpRoot, bundleDir, nil
}

// validateBundleInMemory runs SKL-001's full frontmatter, reference, ceiling,
// and inert-executable validation purely in memory without touching /tmp or
// writing to disk (Issue 1: Compose containers run read_only: true with no /tmp).
func validateBundleInMemory(skillsRoot, skillID string, files map[string][]byte) (Skill, error) {
	category, skillDir, err := ValidateSkillID(skillID)
	if err != nil {
		return Skill{}, err
	}
	rawSkillMD, ok := files["SKILL.md"]
	if !ok {
		return Skill{}, fmt.Errorf("%w: SKILL.md is required", ErrSkillInvalidBundle)
	}
	if len(files) > maxBundleFiles {
		return Skill{}, fmt.Errorf("%w: skill bundle exceeds %d files", ErrSkillInvalidBundle, maxBundleFiles)
	}
	base := Skill{
		ID:         skillID,
		Name:       skillDir,
		Category:   category,
		FolderPath: filepath.Join(skillsRoot, category, skillDir),
	}
	parsed, err := parseSkillBytes(rawSkillMD, base)
	if err != nil {
		return Skill{}, fmt.Errorf("%w: %v", ErrSkillInvalidBundle, err)
	}

	references := make(map[string]string)
	var unsupported []UnsupportedContent
	var totalBytes, refBytes int64
	var refFiles int
	seenDirs := make(map[string]struct{})
	for _, relPath := range sortedMapKeys(files) {
		cleanPath, pathErr := validateIncomingRelativePath(relPath)
		if pathErr != nil {
			return Skill{}, pathErr
		}
		if cleanPath != "SKILL.md" && filepath.Base(cleanPath) == "SKILL.md" {
			return Skill{}, fmt.Errorf("%w: nested SKILL.md at %q is not allowed inside a skill bundle", ErrSkillInvalidBundle, cleanPath)
		}
		parts := strings.Split(cleanPath, "/")
		for d := 1; d < len(parts); d++ {
			seenDirs[strings.Join(parts[:d], "/")] = struct{}{}
		}
		data := files[relPath]
		size := int64(len(data))
		if size > maxBundleTotalBytes-totalBytes {
			return Skill{}, fmt.Errorf("%w: skill bundle exceeds %d bytes", ErrSkillInvalidBundle, maxBundleTotalBytes)
		}
		totalBytes += size
		if cleanPath == "SKILL.md" {
			continue
		}
		if strings.HasPrefix(cleanPath, "references/") {
			if refFiles >= maxReferenceFiles {
				return Skill{}, fmt.Errorf("%w: skill has more than %d reference files", ErrSkillInvalidBundle, maxReferenceFiles)
			}
			if size > maxReferenceFileBytes {
				return Skill{}, fmt.Errorf("%w: read reference %q: file exceeds %d bytes", ErrSkillInvalidBundle, filepath.Base(cleanPath), maxReferenceFileBytes)
			}
			if size > maxReferenceTotalBytes-refBytes {
				return Skill{}, fmt.Errorf("%w: skill references exceed %d bytes", ErrSkillInvalidBundle, maxReferenceTotalBytes)
			}
			if !utf8.Valid(data) {
				return Skill{}, fmt.Errorf("%w: reference %q must be UTF-8 text", ErrSkillInvalidBundle, filepath.Base(cleanPath))
			}
			references[cleanPath] = string(data)
			refFiles++
			refBytes += size
			continue
		}
		if size > maxBundleFileBytes {
			return Skill{}, fmt.Errorf("%w: bundle file %q exceeds %d bytes", ErrSkillInvalidBundle, cleanPath, maxBundleFileBytes)
		}
		switch {
		case strings.HasPrefix(cleanPath, "scripts/"):
			unsupported = append(unsupported, UnsupportedContent{Path: cleanPath, Reason: reasonScriptDirectory})
		case hasExecutableExtension(filepath.Base(cleanPath)):
			unsupported = append(unsupported, UnsupportedContent{Path: cleanPath, Reason: reasonExecutableFileType})
		}
	}
	if len(files)+len(seenDirs) > maxBundleEntries {
		return Skill{}, fmt.Errorf("%w: skill bundle exceeds %d entries", ErrSkillInvalidBundle, maxBundleEntries)
	}
	sort.Slice(unsupported, func(i, j int) bool { return unsupported[i].Path < unsupported[j].Path })
	parsed.References = references
	parsed.UnsupportedContent = unsupported
	return parsed, nil
}

func (s *Store) listStagedImportsLocked(stagedRoot string) ([]StagedImport, error) {
	entries, err := os.ReadDir(stagedRoot)
	if err != nil {
		return nil, err
	}
	var imports []StagedImport
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || !importIDPattern.MatchString(name) {
			continue
		}
		if entry.Type()&os.ModeSymlink != 0 || !entry.IsDir() {
			return nil, fmt.Errorf("%w: staged import %q must be a real directory", ErrSkillConfinement, name)
		}
		entryDir := filepath.Join(stagedRoot, name)
		manifest, files, parsed, loadErr := s.loadStagedEntryLocked(entryDir)
		if loadErr != nil {
			return nil, fmt.Errorf("load staged import %q: %w", name, loadErr)
		}
		existing, err := s.inspectInstalledBundleLocked(manifest.SkillID)
		if err != nil {
			return nil, err
		}
		incomingExec := make(map[string]bool, len(manifest.IncomingExecutablePaths))
		for _, p := range manifest.IncomingExecutablePaths {
			incomingExec[p] = true
		}
		diff := buildImportDiff(existing, parsed, files, manifest.BundleHash)
		findings := buildImportFindings(parsed, incomingExec, files)
		imports = append(imports, StagedImport{
			ImportID:                   manifest.ImportID,
			SkillID:                    manifest.SkillID,
			BundleHash:                 manifest.BundleHash,
			ExpectedExistingBundleHash: manifest.ExpectedExistingBundleHash,
			SourceURL:                  manifest.SourceURL,
			License:                    manifest.License,
			Origin:                     manifest.Origin,
			StagedAt:                   manifest.StagedAt,
			IdempotentNoChange:         existing.exists && existing.bundleHash == manifest.BundleHash,
			Preview:                    parsed,
			Findings:                   findings,
			Diff:                       diff,
		})
	}
	sort.Slice(imports, func(i, j int) bool {
		if imports[i].StagedAt != imports[j].StagedAt {
			return imports[i].StagedAt > imports[j].StagedAt
		}
		return imports[i].ImportID < imports[j].ImportID
	})
	return imports, nil
}

func (s *Store) loadStagedEntryLocked(entryDir string) (stagedManifest, map[string][]byte, Skill, error) {
	info, err := os.Lstat(entryDir)
	if errors.Is(err, os.ErrNotExist) {
		return stagedManifest{}, nil, Skill{}, ErrSkillStagedNotFound
	}
	if err != nil {
		return stagedManifest{}, nil, Skill{}, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return stagedManifest{}, nil, Skill{}, fmt.Errorf("%w: staged import must be a real directory", ErrSkillConfinement)
	}
	manifest, err := readStagedManifest(entryDir)
	if err != nil {
		return stagedManifest{}, nil, Skill{}, err
	}
	bundleDir := filepath.Join(entryDir, bundleSubdir)
	files, err := readDirBundleFiles(bundleDir)
	if err != nil {
		return stagedManifest{}, nil, Skill{}, err
	}
	parsed, err := validateBundleInMemory(s.root, manifest.SkillID, files)
	if err != nil {
		return stagedManifest{}, nil, Skill{}, err
	}
	return manifest, files, parsed, nil
}

func (s *Store) listRollbacksLocked(rollbacksRoot string) ([]RollbackRecord, error) {
	entries, err := os.ReadDir(rollbacksRoot)
	if err != nil {
		return nil, err
	}
	var records []RollbackRecord
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || !rollbackIDPattern.MatchString(name) {
			continue
		}
		if entry.Type()&os.ModeSymlink != 0 || !entry.IsDir() {
			continue
		}
		manifest, err := readRollbackManifest(filepath.Join(rollbacksRoot, name))
		if err != nil {
			continue
		}
		records = append(records, RollbackRecord(manifest))
	}
	sort.Slice(records, func(i, j int) bool {
		if records[i].CreatedAt != records[j].CreatedAt {
			return records[i].CreatedAt > records[j].CreatedAt
		}
		return records[i].RollbackID < records[j].RollbackID
	})
	return records, nil
}

func (s *Store) captureRollbackSnapshotLocked(rollbacksRoot, skillID string, existing installedBundleState, installedHash string) (string, error) {
	rollbackID, err := randomPrefixedID("sklrb_")
	if err != nil {
		return "", err
	}
	tmpDir, err := os.MkdirTemp(rollbacksRoot, ".tmp-*")
	if err != nil {
		return "", wrapWriteErr("create rollback temp dir", err)
	}
	defer func() {
		if tmpDir != "" {
			_ = os.RemoveAll(tmpDir)
		}
	}()

	manifest := rollbackManifest{
		RollbackID:          rollbackID,
		SkillID:             skillID,
		PreviousBundleHash:  existing.bundleHash,
		InstalledBundleHash: installedHash,
		HadPrevious:         existing.exists,
		CreatedAt:           time.Now().UTC().Format(time.RFC3339Nano),
	}
	if existing.exists {
		prevDir := filepath.Join(tmpDir, previousSubdir)
		if err := os.MkdirAll(prevDir, 0o700); err != nil {
			return "", wrapWriteErr("create rollback bundle dir", err)
		}
		for _, relPath := range sortedMapKeys(existing.files) {
			dest := filepath.Join(prevDir, filepath.FromSlash(relPath))
			if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
				return "", wrapWriteErr("create rollback subdir", err)
			}
			if err := os.WriteFile(dest, existing.files[relPath], 0o600); err != nil {
				return "", wrapWriteErr("write rollback file", err)
			}
		}
	}
	if err := writeJSONFileAtomic(filepath.Join(tmpDir, manifestFileName), manifest); err != nil {
		return "", err
	}
	finalDir := filepath.Join(rollbacksRoot, rollbackID)
	if err := os.Rename(tmpDir, finalDir); err != nil {
		return "", wrapWriteErr("publish rollback snapshot", err)
	}
	tmpDir = ""
	return rollbackID, nil
}

func (s *Store) pruneOldRollbacksLocked(rollbacksRoot string) {
	records, err := s.listRollbacksLocked(rollbacksRoot)
	if err != nil || len(records) <= maxSkillRollbacks {
		return
	}
	for _, old := range records[maxSkillRollbacks:] {
		_ = os.RemoveAll(filepath.Join(rollbacksRoot, old.RollbackID))
	}
}

// PruneExpiredRollbacks removes skill rollback snapshots strictly older than
// cutoff, up to limit snapshots per sweep (TUR-017 bounded trash retention).
// Returns 0 without error when the skills root is read-only or has no
// rollbacks directory.
func (s *Store) PruneExpiredRollbacks(cutoff time.Time, limit int) (int, error) {
	if limit <= 0 {
		return 0, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.Writable() {
		return 0, nil
	}
	rollbacksRoot := filepath.Join(s.root, QuarantineDirName, rollbacksSubdir)
	info, err := os.Lstat(rollbacksRoot)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return 0, nil
	}
	records, err := s.listRollbacksLocked(rollbacksRoot)
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, rec := range records {
		if removed >= limit {
			break
		}
		if !rollbackIDPattern.MatchString(rec.RollbackID) {
			continue
		}
		createdAt, parseErr := time.Parse(time.RFC3339Nano, rec.CreatedAt)
		if parseErr != nil {
			createdAt, parseErr = time.Parse(time.RFC3339, rec.CreatedAt)
			if parseErr != nil {
				continue
			}
		}
		if !createdAt.Before(cutoff) {
			continue
		}
		target := filepath.Join(rollbacksRoot, rec.RollbackID)
		targetInfo, statErr := os.Lstat(target)
		if statErr != nil || targetInfo.Mode()&os.ModeSymlink != 0 || !targetInfo.IsDir() {
			continue
		}
		if rmErr := os.RemoveAll(target); rmErr != nil {
			return removed, rmErr
		}
		removed++
	}
	return removed, nil
}

type swapMetadata struct {
	SkillID      string `json:"skillId"`
	ExpectedHash string `json:"expectedHash"`
}

const swapMetadataFile = "swap.json"

// RecoverInterruptedSwaps heals any `.turing-quarantine/.swap-*` directory left
// behind by a crash between the two renames of an atomic bundle swap (Issue 10).
// If the skill's live directory is missing, the backed-up bundle is restored
// into place; if the live directory already exists, the leftover backup is
// cleaned up.
func (s *Store) RecoverInterruptedSwaps() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.Writable() {
		return nil
	}
	qDir := filepath.Join(s.root, QuarantineDirName)
	qInfo, err := os.Lstat(qDir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || qInfo.Mode()&os.ModeSymlink != 0 || !qInfo.IsDir() {
		return nil
	}
	entries, err := os.ReadDir(qDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, ".swap-") || entry.Type()&os.ModeSymlink != 0 || !entry.IsDir() {
			continue
		}
		swapDir := filepath.Join(qDir, name)
		metaPath := filepath.Join(swapDir, swapMetadataFile)
		metaInfo, statErr := os.Lstat(metaPath)
		if statErr != nil {
			continue
		}
		data, readErr := rootedfile.ReadBoundedRegular(swapDir, metaPath, maxManifestBytes, metaInfo, "swap recovery")
		if readErr != nil {
			continue
		}
		var meta swapMetadata
		if json.Unmarshal(data, &meta) != nil {
			continue
		}
		category, skillDir, idErr := ValidateSkillID(meta.SkillID)
		if idErr != nil {
			continue
		}
		backupBundle := filepath.Join(swapDir, bundleSubdir)
		if _, bErr := os.Lstat(backupBundle); errors.Is(bErr, os.ErrNotExist) {
			_ = os.RemoveAll(swapDir)
			continue
		}
		catDir := filepath.Join(s.root, category)
		if err := ensureRealDir(catDir); err != nil {
			return err
		}
		targetDir := filepath.Join(catDir, skillDir)
		if _, tErr := os.Lstat(targetDir); errors.Is(tErr, os.ErrNotExist) {
			if err := os.Rename(backupBundle, targetDir); err != nil {
				return wrapWriteErr("recover interrupted skill swap", err)
			}
		}
		_ = os.RemoveAll(swapDir)
	}
	return nil
}

func (s *Store) swapBundleIntoTargetLocked(skillID, sourceBundleDir, expectedExistingHash string) error {
	category, skillDir, err := ValidateSkillID(skillID)
	if err != nil {
		return err
	}
	catDir := filepath.Join(s.root, category)
	if err := ensureRealDir(catDir); err != nil {
		return err
	}
	targetDir := filepath.Join(catDir, skillDir)
	targetInfo, statErr := os.Lstat(targetDir)
	if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
		return statErr
	}
	if statErr == nil && (targetInfo.Mode()&os.ModeSymlink != 0 || !targetInfo.IsDir()) {
		return fmt.Errorf("%w: target skill folder must be a real directory", ErrSkillConfinement)
	}
	if errors.Is(statErr, os.ErrNotExist) {
		if err := os.Rename(sourceBundleDir, targetDir); err != nil {
			return wrapWriteErr("install skill bundle", err)
		}
		return nil
	}

	swapID, err := randomPrefixedID(".swap-")
	if err != nil {
		return err
	}
	swapDir := filepath.Join(s.root, QuarantineDirName, swapID)
	if err := os.MkdirAll(swapDir, 0o700); err != nil {
		return wrapWriteErr("create swap recovery dir", err)
	}
	if err := writeJSONFileAtomic(filepath.Join(swapDir, swapMetadataFile), swapMetadata{
		SkillID:      skillID,
		ExpectedHash: expectedExistingHash,
	}); err != nil {
		_ = os.RemoveAll(swapDir)
		return err
	}
	backupBundle := filepath.Join(swapDir, bundleSubdir)
	if err := os.Rename(targetDir, backupBundle); err != nil {
		_ = os.RemoveAll(swapDir)
		return wrapWriteErr("prepare existing skill replacement", err)
	}
	// Re-verify the moved-aside directory still matches expectedExistingHash so
	// a concurrent host edit between hash check and swap is never silently
	// discarded (Issue 10).
	if expectedExistingHash != "" {
		backupFiles, readErr := readDirBundleFiles(backupBundle)
		if readErr != nil || computeBundleHash(backupFiles) != expectedExistingHash {
			restoreErr := os.Rename(backupBundle, targetDir)
			_ = os.RemoveAll(swapDir)
			if restoreErr != nil {
				return fmt.Errorf("restore concurrently edited skill after stale check: %w", restoreErr)
			}
			return ErrSkillStaleContent
		}
	}
	if err := os.Rename(sourceBundleDir, targetDir); err != nil {
		restoreErr := os.Rename(backupBundle, targetDir)
		if restoreErr != nil {
			return fmt.Errorf("install skill bundle (%w) and restore backup failed (%v)", err, restoreErr)
		}
		_ = os.RemoveAll(swapDir)
		return wrapWriteErr("install skill bundle", err)
	}
	_ = os.RemoveAll(swapDir)
	return nil
}

func normalizeIncomingBundleFiles(files []BundleFile) (map[string][]byte, map[string]bool, error) {
	if len(files) == 0 {
		return nil, nil, fmt.Errorf("%w: bundle must contain SKILL.md", ErrSkillInvalidBundle)
	}
	if len(files) > maxBundleFiles {
		return nil, nil, fmt.Errorf("%w: skill bundle exceeds %d files", ErrSkillInvalidBundle, maxBundleFiles)
	}
	normalized := make(map[string][]byte, len(files))
	incomingExec := make(map[string]bool)
	var (
		totalBytes int64
		refBytes   int64
		refFiles   int
	)
	for _, f := range files {
		cleanPath, err := validateIncomingRelativePath(f.Path)
		if err != nil {
			return nil, nil, err
		}
		if _, dup := normalized[cleanPath]; dup {
			return nil, nil, fmt.Errorf("%w: duplicate bundle path %q", ErrSkillInvalidBundle, cleanPath)
		}
		if cleanPath != "SKILL.md" && filepath.Base(cleanPath) == "SKILL.md" {
			return nil, nil, fmt.Errorf("%w: nested SKILL.md at %q is not allowed", ErrSkillInvalidBundle, cleanPath)
		}
		size := int64(len(f.Content))
		switch {
		case cleanPath == "SKILL.md":
			if size > maxSkillFileBytes {
				return nil, nil, fmt.Errorf("%w: SKILL.md exceeds %d bytes", ErrSkillInvalidBundle, maxSkillFileBytes)
			}
			if !utf8.Valid(f.Content) {
				return nil, nil, fmt.Errorf("%w: SKILL.md must be UTF-8 text", ErrSkillInvalidBundle)
			}
		case strings.HasPrefix(cleanPath, "references/"):
			refFiles++
			if refFiles > maxReferenceFiles {
				return nil, nil, fmt.Errorf("%w: skill has more than %d reference files", ErrSkillInvalidBundle, maxReferenceFiles)
			}
			if size > maxReferenceFileBytes {
				return nil, nil, fmt.Errorf("%w: reference %q exceeds %d bytes", ErrSkillInvalidBundle, cleanPath, maxReferenceFileBytes)
			}
			if size > maxReferenceTotalBytes-refBytes {
				return nil, nil, fmt.Errorf("%w: skill references exceed %d bytes", ErrSkillInvalidBundle, maxReferenceTotalBytes)
			}
			if !utf8.Valid(f.Content) {
				return nil, nil, fmt.Errorf("%w: reference %q must be UTF-8 text", ErrSkillInvalidBundle, cleanPath)
			}
			refBytes += size
		default:
			if size > maxBundleFileBytes {
				return nil, nil, fmt.Errorf("%w: bundle file %q exceeds %d bytes", ErrSkillInvalidBundle, cleanPath, maxBundleFileBytes)
			}
		}
		if size > maxBundleTotalBytes-totalBytes {
			return nil, nil, fmt.Errorf("%w: skill bundle exceeds %d bytes", ErrSkillInvalidBundle, maxBundleTotalBytes)
		}
		totalBytes += size
		normalized[cleanPath] = append([]byte(nil), f.Content...)
		if f.Executable {
			incomingExec[cleanPath] = true
		}
	}
	if _, ok := normalized["SKILL.md"]; !ok {
		return nil, nil, fmt.Errorf("%w: bundle must contain SKILL.md", ErrSkillInvalidBundle)
	}
	return normalized, incomingExec, nil
}

func validateIncomingRelativePath(raw string) (string, error) {
	if !utf8.ValidString(raw) {
		return "", fmt.Errorf("%w: bundle path must be valid UTF-8", ErrSkillInvalidBundle)
	}
	if raw == "" || strings.HasPrefix(raw, "/") || strings.HasSuffix(raw, "/") || strings.Contains(raw, `\`) {
		return "", fmt.Errorf("%w: invalid bundle path %q", ErrSkillInvalidBundle, truncateForError(raw))
	}
	parts := strings.Split(raw, "/")
	if len(parts)-1 > maxBundleDepth {
		return "", fmt.Errorf("%w: bundle path %q exceeds maximum directory depth of %d", ErrSkillInvalidBundle, truncateForError(raw), maxBundleDepth)
	}
	for _, part := range parts {
		if err := validateBundleEntryName(part); err != nil {
			return "", fmt.Errorf("%w: %v", ErrSkillInvalidBundle, err)
		}
	}
	return strings.Join(parts, "/"), nil
}

func validateSourceURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if !utf8.ValidString(trimmed) || len([]rune(trimmed)) > maxSourceURLRunes || hasAnyControlRune(trimmed) {
		return "", fmt.Errorf("%w: source_url is invalid or exceeds %d characters", ErrSkillInvalidBundle, maxSourceURLRunes)
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return "", fmt.Errorf("%w: source_url must be an http or https URL", ErrSkillInvalidBundle)
	}
	if parsed.User != nil {
		return "", fmt.Errorf("%w: source_url must not contain credentials", ErrSkillInvalidBundle)
	}
	return trimmed, nil
}

// ComputeBundleHash computes the canonical SKL-002 SHA-256 bundle digest for a
// slice of incoming bundle files after path normalization and bounds checks.
func ComputeBundleHash(files []BundleFile) (string, error) {
	normalized, _, err := normalizeIncomingBundleFiles(files)
	if err != nil {
		return "", err
	}
	return computeBundleHash(normalized), nil
}

// ValidateBundleFiles validates an incoming skill bundle purely in memory via
// SKL-001's frontmatter, reference, and inert-executable rules.
func ValidateBundleFiles(skillsRoot, skillID string, files []BundleFile) (Skill, error) {
	normalized, _, err := normalizeIncomingBundleFiles(files)
	if err != nil {
		return Skill{}, err
	}
	return validateBundleInMemory(skillsRoot, skillID, normalized)
}

// InspectInstalledBundle returns the current installed state, canonical bundle
// hash, SKILL.md SHA-256 content hash, and a copy of all bundle files for
// skillID under SKILLS_ROOT.
func (s *Store) InspectInstalledBundle(skillID string) (exists bool, bundleHash string, skillMDHash string, files map[string][]byte, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.inspectInstalledBundleLocked(skillID)
	if err != nil {
		return false, "", "", nil, err
	}
	if !state.exists {
		return false, "", "", nil, nil
	}
	copied := make(map[string][]byte, len(state.files))
	for k, v := range state.files {
		copied[k] = append([]byte(nil), v...)
	}
	return true, state.bundleHash, state.skillMDHash, copied, nil
}

// GetStagedImport loads one pending quarantined import by importID together
// with the current installed SKILL.md raw text (empty for new skills) and the
// staged SKILL.md raw text for side-by-side diff review (SKL-003 / SKL-004).
func (s *Store) GetStagedImport(importID string) (StagedImport, string, string, error) {
	if !importIDPattern.MatchString(importID) {
		return StagedImport{}, "", "", ErrSkillStagedNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	stagedRoot := filepath.Join(s.root, QuarantineDirName, stagedSubdir)
	entryDir := filepath.Join(stagedRoot, importID)
	manifest, files, parsed, err := s.loadStagedEntryLocked(entryDir)
	if err != nil {
		return StagedImport{}, "", "", err
	}
	existing, err := s.inspectInstalledBundleLocked(manifest.SkillID)
	if err != nil {
		return StagedImport{}, "", "", err
	}
	incomingExec := make(map[string]bool, len(manifest.IncomingExecutablePaths))
	for _, p := range manifest.IncomingExecutablePaths {
		incomingExec[p] = true
	}
	diff := buildImportDiff(existing, parsed, files, manifest.BundleHash)
	findings := buildImportFindings(parsed, incomingExec, files)
	staged := StagedImport{
		ImportID:                   manifest.ImportID,
		SkillID:                    manifest.SkillID,
		BundleHash:                 manifest.BundleHash,
		ExpectedExistingBundleHash: manifest.ExpectedExistingBundleHash,
		SourceURL:                  manifest.SourceURL,
		License:                    manifest.License,
		Origin:                     manifest.Origin,
		StagedAt:                   manifest.StagedAt,
		IdempotentNoChange:         existing.exists && existing.bundleHash == manifest.BundleHash,
		Preview:                    parsed,
		Findings:                   findings,
		Diff:                       diff,
	}
	return staged, string(existing.files["SKILL.md"]), string(files["SKILL.md"]), nil
}

func computeBundleHash(files map[string][]byte) string {
	if len(files) == 0 {
		return ""
	}
	h := sha256.New()
	for _, relPath := range sortedMapKeys(files) {
		content := files[relPath]
		_, _ = fmt.Fprintf(h, "%s\x00%d\x00", relPath, len(content))
		_, _ = h.Write(content)
		_, _ = h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func buildImportDiff(existing installedBundleState, parsed Skill, proposed map[string][]byte, stagedHash string) ImportDiff {
	diff := ImportDiff{
		IsNewSkill:         !existing.exists,
		ExistingBundleHash: existing.bundleHash,
		StagedBundleHash:   stagedHash,
	}
	oldLabel := "a/SKILL.md"
	if !existing.exists {
		oldLabel = "/dev/null"
	}
	diff.SkillMDDiff = rootedfile.UnifiedDiff(
		oldLabel,
		"b/SKILL.md",
		string(existing.files["SKILL.md"]),
		string(proposed["SKILL.md"]),
	)

	for _, relPath := range sortedMapKeys(proposed) {
		oldBytes, existed := existing.files[relPath]
		if !existed {
			diff.AddedFiles = append(diff.AddedFiles, relPath)
			if strings.HasPrefix(relPath, "references/") && utf8.Valid(proposed[relPath]) {
				if fd := rootedfile.UnifiedDiff("/dev/null", "b/"+relPath, "", string(proposed[relPath])); fd != "" {
					diff.FileDiffs = append(diff.FileDiffs, FileDiff{Path: relPath, Diff: fd})
				}
			}
		} else if string(oldBytes) != string(proposed[relPath]) {
			diff.ModifiedFiles = append(diff.ModifiedFiles, relPath)
			if strings.HasPrefix(relPath, "references/") && utf8.Valid(oldBytes) && utf8.Valid(proposed[relPath]) {
				if fd := rootedfile.UnifiedDiff("a/"+relPath, "b/"+relPath, string(oldBytes), string(proposed[relPath])); fd != "" {
					diff.FileDiffs = append(diff.FileDiffs, FileDiff{Path: relPath, Diff: fd})
				}
			}
		}
	}
	for _, relPath := range sortedMapKeys(existing.files) {
		if _, kept := proposed[relPath]; !kept {
			diff.RemovedFiles = append(diff.RemovedFiles, relPath)
			if strings.HasPrefix(relPath, "references/") && utf8.Valid(existing.files[relPath]) {
				if fd := rootedfile.UnifiedDiff("a/"+relPath, "/dev/null", string(existing.files[relPath]), ""); fd != "" {
					diff.FileDiffs = append(diff.FileDiffs, FileDiff{Path: relPath, Diff: fd})
				}
			}
		}
	}
	for _, req := range parsed.Requires {
		if !slices.Contains(existing.skill.Requires, req) {
			diff.AddedRequires = append(diff.AddedRequires, req)
		}
	}
	for _, req := range existing.skill.Requires {
		if !slices.Contains(parsed.Requires, req) {
			diff.RemovedRequires = append(diff.RemovedRequires, req)
		}
	}
	return diff
}

func buildImportFindings(parsed Skill, incomingExec map[string]bool, files map[string][]byte) []ImportFinding {
	var findings []ImportFinding
	if len(parsed.AllowedTools) > 0 {
		findings = append(findings, ImportFinding{
			Severity: FindingSeverityWarning,
			Code:     "untrusted_allowed_tools",
			Path:     "SKILL.md",
			Message:  fmt.Sprintf("SKILL.md declares allowed-tools (%s); treated strictly as untrusted metadata and never honored.", strings.Join(parsed.AllowedTools, ", ")),
		})
	}
	reportedExec := make(map[string]bool)
	for _, item := range parsed.UnsupportedContent {
		reportedExec[item.Path] = true
		findings = append(findings, ImportFinding{
			Severity: FindingSeverityWarning,
			Code:     "unsupported_executable",
			Path:     item.Path,
			Message:  item.Reason,
		})
	}
	for _, relPath := range sortedTrueKeys(incomingExec) {
		if reportedExec[relPath] {
			continue
		}
		findings = append(findings, ImportFinding{
			Severity: FindingSeverityWarning,
			Code:     "executable_bit_stripped",
			Path:     relPath,
			Message:  "Incoming file was marked executable; execute bits were stripped on staging and Turing never executes skill files.",
		})
	}
	if len(parsed.Requires) > 0 {
		findings = append(findings, ImportFinding{
			Severity: FindingSeverityInfo,
			Code:     "capabilities_required",
			Path:     "SKILL.md",
			Message:  fmt.Sprintf("Installs disabled with zero granted capabilities; owner must grant %s before the body can load.", strings.Join(parsed.Requires, ", ")),
		})
	}
	if parsed.License == "" {
		findings = append(findings, ImportFinding{
			Severity: FindingSeverityInfo,
			Code:     "missing_license",
			Path:     "SKILL.md",
			Message:  "No license field declared in SKILL.md frontmatter.",
		})
	}
	for _, relPath := range sortedMapKeys(files) {
		if relPath == "SKILL.md" || strings.HasPrefix(relPath, "references/") || reportedExec[relPath] {
			continue
		}
		findings = append(findings, ImportFinding{
			Severity: FindingSeverityInfo,
			Code:     "non_reference_file",
			Path:     relPath,
			Message:  "File outside references/ is stored inert and excluded from prompts.",
		})
	}
	return findings
}

func readStagedManifest(entryDir string) (stagedManifest, error) {
	data, err := readConfinedManifest(entryDir)
	if err != nil {
		return stagedManifest{}, err
	}
	var m stagedManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return stagedManifest{}, fmt.Errorf("%w: corrupt staged manifest", ErrSkillInvalidBundle)
	}
	return m, nil
}

func readRollbackManifest(entryDir string) (rollbackManifest, error) {
	data, err := readConfinedManifest(entryDir)
	if err != nil {
		return rollbackManifest{}, err
	}
	var m rollbackManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return rollbackManifest{}, fmt.Errorf("%w: corrupt rollback manifest", ErrSkillInvalidBundle)
	}
	return m, nil
}

func readConfinedManifest(entryDir string) ([]byte, error) {
	path := filepath.Join(entryDir, manifestFileName)
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	return rootedfile.ReadBoundedRegular(entryDir, path, maxManifestBytes, info, "quarantine entry")
}

func writeJSONFileAtomic(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return wrapWriteErr("write manifest", err)
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return wrapWriteErr("write manifest", err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return wrapWriteErr("sync manifest", err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return wrapWriteErr("close manifest", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return wrapWriteErr("commit manifest", err)
	}
	return nil
}

func randomPrefixedID(prefix string) (string, error) {
	var raw [12]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(raw[:]), nil
}

func sortedMapKeys(m map[string][]byte) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func sortedTrueKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k, ok := range m {
		if ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}

func wrapWriteErr(op string, err error) error {
	if rootedfile.IsReadOnlyError(err) {
		return fmt.Errorf("%w: %s", ErrSkillsRootReadOnly, op)
	}
	return fmt.Errorf("%s: %w", op, err)
}
