package tools

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"golang.org/x/sys/unix"
	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

const (
	// MaxArtifactHandoffFiles caps how many files a single parent <-> child
	// sandbox artifact handoff copy may transfer. Matches
	// egress.DelegationHandoffMaxFiles.
	MaxArtifactHandoffFiles = 8

	// MaxArtifactHandoffFileBytes caps a single handed-off file. Matches
	// egress.DelegationHandoffMaxFileBytes and MaxMutationContentBytes (512 KiB).
	MaxArtifactHandoffFileBytes = MaxMutationContentBytes

	// MaxArtifactHandoffTotalBytes caps the combined size of all files in one
	// handoff copy. Matches egress.DelegationHandoffMaxTotalBytes (2 MiB).
	MaxArtifactHandoffTotalBytes = 2 * 1024 * 1024
)

// ArtifactCopyFileSpec describes one file to copy from a source session run
// into a target session run workspace as a read-only (0400) file.
type ArtifactCopyFileSpec struct {
	LogicalPath        string `json:"logicalPath"`
	TargetLogicalPath  string `json:"targetLogicalPath,omitempty"`
	SourcePhysicalPath string `json:"sourcePhysicalPath"`
}

// ArtifactCopyRequest describes one bounded, cross-session sandbox artifact
// copy between a parent session and a delegation child session.
type ArtifactCopyRequest struct {
	SourceSessionID string                 `json:"sourceSessionId"`
	TargetSessionID string                 `json:"targetSessionId"`
	TargetRunID     string                 `json:"targetRunId"`
	Files           []ArtifactCopyFileSpec `json:"files"`
}

// ArtifactCopyFileResult reports one copied file's logical/physical paths and
// content digest.
type ArtifactCopyFileResult struct {
	LogicalPath       string `json:"logicalPath"`
	TargetLogicalPath string `json:"targetLogicalPath"`
	PhysicalPath      string `json:"physicalPath"`
	SHA256            string `json:"sha256"`
	Bytes             int    `json:"bytes"`
}

// ArtifactCopyResult is the structured result of a session artifact copy.
type ArtifactCopyResult struct {
	Copied []ArtifactCopyFileResult `json:"copied"`
}

type validatedArtifactCopyItem struct {
	cleanSource        string
	cleanTarget        string
	sourcePhysicalPath string
	targetPhysicalPath string
}

type stagedArtifactCopy struct {
	item    validatedArtifactCopyItem
	content []byte
	sha256  string
}

func (r ArtifactCopyResult) toMap() map[string]any {
	copied := make([]map[string]any, 0, len(r.Copied))
	for _, item := range r.Copied {
		copied = append(copied, map[string]any{
			"logicalPath":       item.LogicalPath,
			"targetLogicalPath": item.TargetLogicalPath,
			"physicalPath":      item.PhysicalPath,
			"sha256":            item.SHA256,
			"bytes":             item.Bytes,
		})
	}
	return map[string]any{"copied": copied}
}

func (f FilesTools) CopySessionArtifacts(args map[string]any) (map[string]any, error) {
	return f.CopySessionArtifactsContext(context.Background(), args)
}

// CopySessionArtifactsContext copies a bounded set of UTF-8 regular files from
// one session's run storage into another session's run storage as read-only
// (0400) files.
//
// It is an internal primitive reachable only over the authenticated internal
// HTTP endpoint, never through MCP tool dispatch. All sources are read and
// validated (and all targets pre-checked) before any destination directory or
// file is written, so budget, encoding, symlink, or conflict errors leave zero
// partial writes.
func (f FilesTools) CopySessionArtifactsContext(ctx context.Context, args map[string]any) (map[string]any, error) {
	req, err := parseArtifactCopyArgs(args)
	if err != nil {
		return nil, err
	}
	items, err := f.validateArtifactCopyRequest(req)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Lock both session namespace roots (the same key SessionCleanupContext
	// locks) alongside the file paths so a copy can never interleave with
	// session deletion cleanup on either namespace.
	lockPaths := make([]string, 0, len(items)*2+2)
	lockPaths = append(lockPaths,
		path.Join(sessionsRoot, req.SourceSessionID),
		path.Join(sessionsRoot, req.TargetSessionID),
	)
	for _, item := range items {
		lockPaths = append(lockPaths, item.sourcePhysicalPath, item.targetPhysicalPath)
	}
	unlock, err := f.lockPathsContext(ctx, lockPaths)
	if err != nil {
		return nil, err
	}
	defer unlock()

	// Pass 1: read & validate every source and pre-check every destination
	// before creating any target directory or writing any bytes.
	staged := make([]stagedArtifactCopy, 0, len(items))
	totalBytes := 0
	for _, item := range items {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		file, _, _, err := f.openRegularFileContext(ctx, item.sourcePhysicalPath)
		if err != nil {
			return nil, err
		}
		content, _, _, readErr := readBoundedContext(ctx, file, MaxArtifactHandoffFileBytes+1)
		closeErr := file.Close()
		if readErr != nil {
			return nil, readErr
		}
		if closeErr != nil {
			return nil, closeErr
		}
		if len(content) > MaxArtifactHandoffFileBytes {
			return nil, fmt.Errorf("source artifact exceeds %d-byte limit", MaxArtifactHandoffFileBytes)
		}
		if !utf8.Valid(content) {
			return nil, errors.New("unsupported media type")
		}
		totalBytes += len(content)
		if totalBytes > MaxArtifactHandoffTotalBytes {
			return nil, fmt.Errorf("artifact handoff exceeds %d-byte total limit", MaxArtifactHandoffTotalBytes)
		}
		digest := contentHashBytes(content)

		parent, leaf, _, parentErr := f.openParentPathContext(ctx, item.targetPhysicalPath, false)
		if parentErr != nil {
			if !errors.Is(parentErr, unix.ENOENT) {
				return nil, fmt.Errorf("inspect target artifact parent: %w", parentErr)
			}
		} else {
			_, _, inspectErr := inspectExistingArtifact(ctx, parent, leaf, content, digest)
			_ = parent.Close()
			if inspectErr != nil {
				return nil, inspectErr
			}
		}

		staged = append(staged, stagedArtifactCopy{
			item:    item,
			content: content,
			sha256:  digest,
		})
	}

	// Pass 2: install every target atomically with read-only permissions (0400).
	results := make([]ArtifactCopyFileResult, 0, len(staged))
	for _, entry := range staged {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := f.installReadOnlyArtifact(ctx, entry.item.targetPhysicalPath, entry.content, entry.sha256); err != nil {
			return nil, err
		}
		results = append(results, ArtifactCopyFileResult{
			LogicalPath:       entry.item.cleanSource,
			TargetLogicalPath: entry.item.cleanTarget,
			PhysicalPath:      entry.item.targetPhysicalPath,
			SHA256:            entry.sha256,
			Bytes:             len(entry.content),
		})
	}

	return ArtifactCopyResult{Copied: results}.toMap(), nil
}

func (f FilesTools) installReadOnlyArtifact(ctx context.Context, targetPhysicalPath string, content []byte, expectedHash string) error {
	parent, leaf, _, err := f.openParentPathContext(ctx, targetPhysicalPath, true)
	if err != nil {
		return fmt.Errorf("open target artifact parent: %w", err)
	}
	defer func() { _ = parent.Close() }()

	exists, identical, err := inspectExistingArtifact(ctx, parent, leaf, content, expectedHash)
	if err != nil {
		return err
	}
	if exists && identical {
		return nil
	}

	temporary, temporaryName, err := createTemporaryFile(parent, createStagingPrefix, 0400)
	if err != nil {
		return fmt.Errorf("stage target artifact: %w", err)
	}
	removeTemporary := true
	defer func() {
		_ = temporary.Close()
		if removeTemporary {
			_ = unix.Unlinkat(int(parent.Fd()), temporaryName, 0)
		}
	}()

	if err := writeAllContext(ctx, temporary, content); err != nil {
		return err
	}
	if err := unix.Fchmod(int(temporary.Fd()), 0400); err != nil {
		return fmt.Errorf("set read-only mode on target artifact: %w", err)
	}
	if err := f.syncFile(temporary); err != nil {
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	if err := unix.Linkat(int(parent.Fd()), temporaryName, int(parent.Fd()), leaf, 0); err != nil {
		if errors.Is(err, unix.EEXIST) {
			exists, identical, inspectErr := inspectExistingArtifact(ctx, parent, leaf, content, expectedHash)
			if inspectErr == nil && exists && identical {
				return nil
			}
			return errors.New("target artifact already exists")
		}
		return fmt.Errorf("install target artifact: %w", err)
	}
	if err := unix.Unlinkat(int(parent.Fd()), temporaryName, 0); err != nil {
		return fmt.Errorf("remove artifact staging file: %w", err)
	}
	removeTemporary = false

	if err := f.syncDirectory(parent); err != nil {
		return fmt.Errorf("sync target artifact directory: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := f.syncCreateAncestorsContext(ctx, targetPhysicalPath); err != nil {
		return fmt.Errorf("sync target artifact directory hierarchy: %w", err)
	}
	return nil
}

// inspectExistingArtifact checks whether (parent, leaf) already exists without
// following symlinks. A regular 0400 file with byte-identical content and
// matching SHA-256 is treated as an idempotent retry; any other existing entry
// fails closed.
func inspectExistingArtifact(ctx context.Context, parent *os.File, leaf string, expected []byte, expectedHash string) (bool, bool, error) {
	var stat unix.Stat_t
	err := unix.Fstatat(int(parent.Fd()), leaf, &stat, unix.AT_SYMLINK_NOFOLLOW)
	if errors.Is(err, unix.ENOENT) {
		return false, false, nil
	}
	if err != nil {
		return false, false, fmt.Errorf("inspect target artifact: %w", err)
	}
	if stat.Mode&unix.S_IFMT != unix.S_IFREG || stat.Mode&0777 != 0400 || stat.Size != int64(len(expected)) {
		return true, false, errors.New("target artifact already exists")
	}

	fd, openErr := unix.Openat(int(parent.Fd()), leaf, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if openErr != nil {
		if errors.Is(openErr, unix.ELOOP) {
			return true, false, errors.New("target artifact already exists")
		}
		return true, false, fmt.Errorf("open existing target artifact: %w", openErr)
	}
	file := os.NewFile(uintptr(fd), leaf)
	if file == nil {
		_ = unix.Close(fd)
		return true, false, errors.New("open existing target artifact: invalid descriptor")
	}
	defer func() { _ = file.Close() }()

	var openStat unix.Stat_t
	if err := unix.Fstat(fd, &openStat); err != nil {
		return true, false, fmt.Errorf("inspect existing target artifact: %w", err)
	}
	if openStat.Mode&unix.S_IFMT != unix.S_IFREG ||
		openStat.Mode&0777 != 0400 ||
		openStat.Dev != stat.Dev ||
		openStat.Ino != stat.Ino {
		return true, false, errors.New("target artifact already exists")
	}

	existing, _, _, err := readBoundedContext(ctx, file, int64(len(expected))+1)
	if err != nil {
		return true, false, fmt.Errorf("read existing target artifact: %w", err)
	}
	if len(existing) != len(expected) || contentHashBytes(existing) != expectedHash || !bytes.Equal(existing, expected) {
		return true, false, errors.New("target artifact already exists")
	}
	return true, true, nil
}

func (f FilesTools) lockPathsContext(ctx context.Context, paths []string) (func(), error) {
	seen := make(map[string]struct{}, len(paths))
	keys := make([]string, 0, len(paths))
	for _, p := range paths {
		key := f.pathLockKey(p)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		keys = append(keys, key)
	}
	sort.Strings(keys)

	unlocks := make([]func(), 0, len(keys))
	releaseAll := func() {
		for index := len(unlocks) - 1; index >= 0; index-- {
			unlocks[index]()
		}
	}
	for _, key := range keys {
		unlock, err := f.locks.lockContext(ctx, key)
		if err != nil {
			releaseAll()
			return nil, err
		}
		unlocks = append(unlocks, unlock)
	}
	return releaseAll, nil
}

func parseArtifactCopyArgs(args map[string]any) (ArtifactCopyRequest, error) {
	if args == nil {
		return ArtifactCopyRequest{}, invalidParams("artifact copy request must be an object")
	}
	if err := rejectUnknownArgs(args, "sourceSessionId", "targetSessionId", "targetRunId", "files"); err != nil {
		return ArtifactCopyRequest{}, err
	}

	sourceSessionID, err := requiredStringField(args, "sourceSessionId")
	if err != nil {
		return ArtifactCopyRequest{}, err
	}
	targetSessionID, err := requiredStringField(args, "targetSessionId")
	if err != nil {
		return ArtifactCopyRequest{}, err
	}
	targetRunID, err := requiredStringField(args, "targetRunId")
	if err != nil {
		return ArtifactCopyRequest{}, err
	}

	rawFiles, err := extractFileEntries(args)
	if err != nil {
		return ArtifactCopyRequest{}, err
	}
	if len(rawFiles) < 1 {
		return ArtifactCopyRequest{}, invalidParams("files must contain at least 1 entry")
	}
	if len(rawFiles) > MaxArtifactHandoffFiles {
		return ArtifactCopyRequest{}, invalidParamsf("files exceeds %d-file limit", MaxArtifactHandoffFiles)
	}
	files := make([]ArtifactCopyFileSpec, 0, len(rawFiles))
	for _, entry := range rawFiles {
		if entry == nil {
			return ArtifactCopyRequest{}, invalidParams("files entry must be an object")
		}
		if err := rejectUnknownArgs(entry, "logicalPath", "targetLogicalPath", "sourcePhysicalPath"); err != nil {
			return ArtifactCopyRequest{}, err
		}
		logicalPath, err := requiredString(entry, "logicalPath", false)
		if err != nil {
			return ArtifactCopyRequest{}, err
		}
		targetLogicalPath := ""
		if value, present := entry["targetLogicalPath"]; present {
			text, isString := value.(string)
			if !isString {
				return ArtifactCopyRequest{}, invalidParams("targetLogicalPath must be a string")
			}
			targetLogicalPath = text
		}
		sourcePhysicalPath, err := requiredString(entry, "sourcePhysicalPath", false)
		if err != nil {
			return ArtifactCopyRequest{}, err
		}
		files = append(files, ArtifactCopyFileSpec{
			LogicalPath:        logicalPath,
			TargetLogicalPath:  targetLogicalPath,
			SourcePhysicalPath: sourcePhysicalPath,
		})
	}
	return ArtifactCopyRequest{
		SourceSessionID: sourceSessionID,
		TargetSessionID: targetSessionID,
		TargetRunID:     targetRunID,
		Files:           files,
	}, nil
}

func (f FilesTools) validateArtifactCopyRequest(req ArtifactCopyRequest) ([]validatedArtifactCopyItem, error) {
	if err := requireSafePathComponent("sourceSessionId", req.SourceSessionID); err != nil {
		return nil, err
	}
	if err := requireSafePathComponent("targetSessionId", req.TargetSessionID); err != nil {
		return nil, err
	}
	if err := requireSafePathComponent("targetRunId", req.TargetRunID); err != nil {
		return nil, err
	}
	if strings.EqualFold(req.SourceSessionID, req.TargetSessionID) {
		return nil, invalidParams("sourceSessionId and targetSessionId must differ")
	}
	if len(req.Files) < 1 {
		return nil, invalidParams("files must contain at least 1 entry")
	}
	if len(req.Files) > MaxArtifactHandoffFiles {
		return nil, invalidParamsf("files exceeds %d-file limit", MaxArtifactHandoffFiles)
	}

	items := make([]validatedArtifactCopyItem, 0, len(req.Files))
	seenTargetKeys := make(map[string]struct{}, len(req.Files))
	foldedTargets := make([][]string, 0, len(req.Files))

	for _, spec := range req.Files {
		item, err := f.validateArtifactCopySpec(req.SourceSessionID, req.TargetSessionID, req.TargetRunID, spec)
		if err != nil {
			return nil, err
		}
		targetKey := f.pathLockKey(item.cleanTarget)
		if _, duplicate := seenTargetKeys[targetKey]; duplicate {
			return nil, invalidParams("duplicate targetLogicalPath")
		}
		seenTargetKeys[targetKey] = struct{}{}

		folded := foldPathComponents(strings.Split(item.cleanTarget, "/"))
		for _, prior := range foldedTargets {
			if componentsSharePrefix(prior, folded) {
				return nil, invalidParams("conflicting targetLogicalPath entries")
			}
		}
		foldedTargets = append(foldedTargets, folded)
		items = append(items, item)
	}
	return items, nil
}

func (f FilesTools) validateArtifactCopySpec(
	sourceSessionID string,
	targetSessionID string,
	targetRunID string,
	spec ArtifactCopyFileSpec,
) (validatedArtifactCopyItem, error) {
	if strings.TrimSpace(spec.LogicalPath) == "" {
		return validatedArtifactCopyItem{}, invalidParams("logicalPath is required and must be a non-empty string")
	}
	cleanSource, sourceComponents, err := normalizeArtifactLogicalPath("logicalPath", spec.LogicalPath)
	if err != nil {
		return validatedArtifactCopyItem{}, err
	}

	cleanTarget := cleanSource
	targetComponents := sourceComponents
	if spec.TargetLogicalPath != "" {
		if strings.TrimSpace(spec.TargetLogicalPath) == "" {
			return validatedArtifactCopyItem{}, invalidParams("targetLogicalPath must not be blank")
		}
		cleanTarget, targetComponents, err = normalizeArtifactLogicalPath("targetLogicalPath", spec.TargetLogicalPath)
		if err != nil {
			return validatedArtifactCopyItem{}, err
		}
	}

	if strings.TrimSpace(spec.SourcePhysicalPath) == "" {
		return validatedArtifactCopyItem{}, invalidParams("sourcePhysicalPath is required and must be a non-empty string")
	}
	if err := validateSourcePhysicalPath(sourceSessionID, cleanSource, len(sourceComponents), spec.SourcePhysicalPath); err != nil {
		return validatedArtifactCopyItem{}, err
	}

	targetPhysicalPath := path.Join(sessionsRoot, targetSessionID, "runs", targetRunID, "files", cleanTarget)
	if len(targetPhysicalPath) > MaxSandboxPathBytes {
		return validatedArtifactCopyItem{}, invalidParamsf("target path exceeds %d bytes once mapped into session-owned storage", MaxSandboxPathBytes)
	}
	if len(targetComponents)+ownedPathPrefixDepth > MaxSandboxPathDepth {
		return validatedArtifactCopyItem{}, invalidParamsf("target path exceeds %d components once mapped into session-owned storage", MaxSandboxPathDepth)
	}
	normTarget, _, err := normalizeSandboxPath(targetPhysicalPath)
	if err != nil || filepath.ToSlash(normTarget) != targetPhysicalPath {
		return validatedArtifactCopyItem{}, invalidParams("target path is not valid inside session storage")
	}

	return validatedArtifactCopyItem{
		cleanSource:        cleanSource,
		cleanTarget:        cleanTarget,
		sourcePhysicalPath: spec.SourcePhysicalPath,
		targetPhysicalPath: targetPhysicalPath,
	}, nil
}

func normalizeArtifactLogicalPath(field string, input string) (string, []string, error) {
	for _, segment := range strings.Split(input, "/") {
		if segment == ".." {
			return "", nil, invalidParams("path escapes sandbox")
		}
	}
	clean, components, err := normalizeSandboxPath(input)
	if err != nil {
		return "", nil, err
	}
	clean = filepath.ToSlash(clean)
	if clean == "." || len(components) == 0 {
		return "", nil, invalidParamsf("%s must name a file", field)
	}
	if err := requireSessionStorageIsPrivate(clean); err != nil {
		return "", nil, err
	}
	return clean, components, nil
}

func validateSourcePhysicalPath(sourceSessionID string, cleanSource string, sourceComponentCount int, sourcePhysicalPath string) error {
	prefix := sessionsRoot + "/" + sourceSessionID + "/runs/"
	if !strings.HasPrefix(sourcePhysicalPath, prefix) {
		return invalidParams("sourcePhysicalPath must be inside sourceSessionId run storage")
	}
	rest := strings.TrimPrefix(sourcePhysicalPath, prefix)
	runID, afterRun, hasFiles := strings.Cut(rest, "/files/")
	if !hasFiles {
		return invalidParams("sourcePhysicalPath must match sessions/<sourceSessionId>/runs/<runId>/files/<logicalPath>")
	}
	if err := requireSafePathComponent("sourceRunId", runID); err != nil {
		return invalidParams("sourcePhysicalPath has an invalid run identifier")
	}
	if afterRun != cleanSource {
		return invalidParams("sourcePhysicalPath does not match logicalPath")
	}
	expected := path.Join(sessionsRoot, sourceSessionID, "runs", runID, "files", cleanSource)
	if sourcePhysicalPath != expected {
		return invalidParams("sourcePhysicalPath must be canonical")
	}
	if len(sourcePhysicalPath) > MaxSandboxPathBytes {
		return invalidParamsf("sourcePhysicalPath exceeds %d bytes", MaxSandboxPathBytes)
	}
	if sourceComponentCount+ownedPathPrefixDepth > MaxSandboxPathDepth {
		return invalidParamsf("sourcePhysicalPath exceeds %d components", MaxSandboxPathDepth)
	}
	normSource, _, err := normalizeSandboxPath(sourcePhysicalPath)
	if err != nil || filepath.ToSlash(normSource) != sourcePhysicalPath {
		return invalidParams("sourcePhysicalPath is not valid inside session storage")
	}
	return nil
}

func extractFileEntries(args map[string]any) ([]map[string]any, error) {
	raw, present := args["files"]
	if !present || raw == nil {
		return nil, invalidParams("files is required and must be an array")
	}
	switch entries := raw.(type) {
	case []any:
		if len(entries) > MaxArtifactHandoffFiles {
			return nil, invalidParamsf("files exceeds %d-file limit", MaxArtifactHandoffFiles)
		}
		result := make([]map[string]any, 0, len(entries))
		for _, element := range entries {
			object, ok := element.(map[string]any)
			if !ok || object == nil {
				return nil, invalidParams("files entry must be an object")
			}
			result = append(result, object)
		}
		return result, nil
	case []map[string]any:
		if len(entries) > MaxArtifactHandoffFiles {
			return nil, invalidParamsf("files exceeds %d-file limit", MaxArtifactHandoffFiles)
		}
		for _, object := range entries {
			if object == nil {
				return nil, invalidParams("files entry must be an object")
			}
		}
		return entries, nil
	default:
		return nil, invalidParams("files is required and must be an array")
	}
}

func requiredStringField(args map[string]any, field string) (string, error) {
	raw, present := args[field]
	if !present {
		return "", invalidParamsf("%s is required", field)
	}
	value, isString := raw.(string)
	if !isString {
		return "", invalidParamsf("%s must be a string", field)
	}
	return value, nil
}

// requireSafePathComponent mirrors requireSafeSessionID: strict alphanumeric
// allowlist (with '_' or '-' after the first character) up to 128 bytes,
// rejecting separators, dots, NUL/control characters, and staging prefixes.
func requireSafePathComponent(field string, value string) error {
	if value == "" {
		return invalidParamsf("%s must not be empty", field)
	}
	if len(value) > maxSessionIDBytes {
		return invalidParamsf("%s exceeds %d bytes", field, maxSessionIDBytes)
	}
	for index, character := range value {
		switch {
		case character >= 'a' && character <= 'z',
			character >= 'A' && character <= 'Z',
			character >= '0' && character <= '9':
		case (character == '_' || character == '-') && index > 0:
		default:
			return invalidParamsf("%s must be alphanumeric with underscores or hyphens", field)
		}
	}
	if strings.HasPrefix(value, ".") || isInternalStagingName(value) {
		return invalidParamsf("%s must not start with a dot", field)
	}
	return nil
}

func foldPathComponents(components []string) []string {
	folded := make([]string, len(components))
	folder := cases.Fold()
	for index, component := range components {
		folded[index] = norm.NFC.String(folder.String(component))
	}
	return folded
}

func componentsSharePrefix(left, right []string) bool {
	limit := len(left)
	if len(right) < limit {
		limit = len(right)
	}
	if limit == 0 {
		return false
	}
	for index := 0; index < limit; index++ {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func contentHashBytes(content []byte) string {
	sum := sha256.Sum256(content)
	return "sha256:" + hex.EncodeToString(sum[:])
}
