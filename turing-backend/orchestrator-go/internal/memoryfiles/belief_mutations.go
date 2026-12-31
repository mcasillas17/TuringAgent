package memoryfiles

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

// RewriteBeliefBodyRequest replaces a belief note's prose body in place while
// preserving its frontmatter metadata verbatim.
type RewriteBeliefBodyRequest struct {
	RelPath             string
	Body                string
	ExpectedContentHash string
}

// RestoreBeliefContentRequest restores a belief note's exact file bytes from an
// immutable revision snapshot under compare-and-set.
type RestoreBeliefContentRequest struct {
	RelPath             string
	ExpectedNoteID      string
	Content             string
	ExpectedContentHash string
}

// RemoveBeliefNoteRequest withdraws one belief note from beliefs/ under
// descriptor-verified compare-and-set.
type RemoveBeliefNoteRequest struct {
	RelPath             string
	ExpectedContentHash string
}

func validateEditedBody(body string, limit int) error {
	if !utf8.ValidString(body) {
		return errors.New("note body must be valid UTF-8")
	}
	if strings.TrimSpace(body) == "" {
		return errors.New("note body must not be empty")
	}
	if len(body) > limit {
		return &LimitError{What: "note body", Limit: limit, Got: len(body)}
	}
	return nil
}

// spliceNoteBody replaces only the body portion of a note, keeping its YAML
// frontmatter bytes, key order, comments, and line endings untouched.
func spliceNoteBody(relPath string, current string, newBody string) (string, error) {
	split, err := splitFrontmatterAt(relPath, current)
	if err != nil {
		return "", err
	}
	newline := detectNewline(current)
	normalizedBody := strings.Trim(newBody, "\r\n")
	if normalizedBody == "" {
		return "", errors.New("note body must not be empty")
	}
	var updated string
	if !split.Present {
		updated = normalizedBody + newline
	} else {
		prefix := current[:len(current)-len(split.Body)]
		if !strings.HasSuffix(prefix, "\n") {
			prefix += newline
		}
		updated = prefix + newline + normalizedBody + newline
	}
	if len(updated) > MaxNoteBytes {
		return "", &LimitError{What: fmt.Sprintf("note %q after edit", relPath), Limit: MaxNoteBytes, Got: len(updated)}
	}
	beforeParsed, beforeErr := ParseNote(relPath, current)
	afterParsed, afterErr := ParseNote(relPath, updated)
	if afterErr != nil {
		return "", noteParseError(relPath, "the edited note would not read back: %v", afterErr)
	}
	if beforeErr == nil {
		if beforeParsed.ID != "" && afterParsed.ID != beforeParsed.ID {
			return "", noteParseError(relPath, "the edited note lost its identity")
		}
		if beforeParsed.Kind != "" && afterParsed.Kind != beforeParsed.Kind {
			return "", noteParseError(relPath, "the edited note changed its kind")
		}
		if beforeParsed.Sensitivity != "" && afterParsed.Sensitivity != beforeParsed.Sensitivity {
			return "", noteParseError(relPath, "the edited note changed its sensitivity")
		}
	}
	return updated, nil
}

// RewriteBeliefBody replaces the body prose of an existing belief under
// beliefs/ in place through a single O_NOFOLLOW descriptor, enforcing
// compare-and-set against ExpectedContentHash.
func (v *Vault) RewriteBeliefBody(ctx context.Context, request RewriteBeliefBodyRequest) (RewrittenNote, error) {
	if err := ctx.Err(); err != nil {
		return RewrittenNote{}, err
	}
	clean, err := requireBeliefsRelPath(request.RelPath)
	if err != nil {
		return RewrittenNote{}, err
	}
	if request.ExpectedContentHash == "" {
		return RewrittenNote{}, fmt.Errorf("rewriting %q requires expected_content_hash: %w", clean, ErrUnboundDecision)
	}
	if err := validateEditedBody(request.Body, MaxNoteBytes); err != nil {
		return RewrittenNote{}, err
	}
	return v.rewriteNoteInPlace(ctx, clean, request.ExpectedContentHash, func(current string) (string, error) {
		return spliceNoteBody(clean, current, request.Body)
	})
}

// RestoreBeliefContent writes an immutable revision snapshot back into a belief
// file under beliefs/ in place through a single O_NOFOLLOW descriptor,
// enforcing compare-and-set against ExpectedContentHash and identity matching.
func (v *Vault) RestoreBeliefContent(ctx context.Context, request RestoreBeliefContentRequest) (RewrittenNote, error) {
	if err := ctx.Err(); err != nil {
		return RewrittenNote{}, err
	}
	clean, err := requireBeliefsRelPath(request.RelPath)
	if err != nil {
		return RewrittenNote{}, err
	}
	if request.ExpectedContentHash == "" {
		return RewrittenNote{}, fmt.Errorf("restoring %q requires expected_content_hash: %w", clean, ErrUnboundDecision)
	}
	if !utf8.ValidString(request.Content) {
		return RewrittenNote{}, errors.New("restored belief content must be valid UTF-8")
	}
	if len(request.Content) > MaxNoteBytes {
		return RewrittenNote{}, &LimitError{What: fmt.Sprintf("note %q", clean), Limit: MaxNoteBytes, Got: len(request.Content)}
	}
	parsed, err := ParseNote(clean, request.Content)
	if err != nil {
		return RewrittenNote{}, err
	}
	if request.ExpectedNoteID != "" && parsed.ID != "" && parsed.ID != request.ExpectedNoteID {
		return RewrittenNote{}, noteParseError(clean, "restored revision carries note id %q, want %q", parsed.ID, request.ExpectedNoteID)
	}
	return v.rewriteNoteInPlace(ctx, clean, request.ExpectedContentHash, func(_ string) (string, error) {
		return request.Content, nil
	})
}

// rewriteNoteInPlace is the single confined, descriptor-pinned in-place writer
// shared by RewriteFrontmatterRefs, RewriteBeliefBody, and RestoreBeliefContent.
// ExpectedContentHash is enforced whenever non-empty. If truncate or fsync
// fails after WriteAt mutates bytes, it attempts best-effort restoration of the
// original bytes through the same open descriptor before returning the error.
// Once both file and parent directory have been synced, the write is durable
// and is returned as success without re-checking caller cancellation.
func (v *Vault) rewriteNoteInPlace(
	ctx context.Context,
	clean string,
	expectedHash string,
	transform func(current string) (string, error),
) (RewrittenNote, error) {
	unlock, err := v.locks.lockContext(ctx, v.pathLockKey(clean))
	if err != nil {
		return RewrittenNote{}, err
	}
	defer unlock()

	parent, leaf, err := v.openParent(ctx, clean, false)
	if err != nil {
		return RewrittenNote{}, err
	}
	defer func() { _ = parent.Close() }()

	fd, err := unix.Openat(int(parent.Fd()), leaf, unix.O_RDWR|unix.O_NONBLOCK|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return RewrittenNote{}, fmt.Errorf("open %q: %w", clean, err)
	}
	file := os.NewFile(uintptr(fd), clean)
	if file == nil {
		_ = unix.Close(fd)
		return RewrittenNote{}, fmt.Errorf("open %q: invalid descriptor", clean)
	}
	defer func() { _ = file.Close() }()

	var stat unix.Stat_t
	if err := unix.Fstat(fd, &stat); err != nil {
		return RewrittenNote{}, fmt.Errorf("inspect %q: %w", clean, err)
	}
	if stat.Mode&unix.S_IFMT != unix.S_IFREG {
		return RewrittenNote{}, confinementError(clean, "entry is not a regular file")
	}
	currentBytes, err := readBounded(ctx, file, MaxNoteBytes)
	if err != nil {
		return RewrittenNote{}, fmt.Errorf("read %q: %w", clean, err)
	}
	if len(currentBytes) > MaxNoteBytes {
		return RewrittenNote{}, &LimitError{What: fmt.Sprintf("note %q", clean), Limit: MaxNoteBytes, Got: len(currentBytes)}
	}
	current := string(currentBytes)
	if expectedHash != "" && ContentHash(current) != expectedHash {
		return RewrittenNote{}, &StaleContentError{RelPath: clean}
	}
	updated, err := transform(current)
	if err != nil {
		return RewrittenNote{}, err
	}
	if updated == current {
		return RewrittenNote{RelPath: clean, Content: current, ContentHash: ContentHash(current)}, nil
	}
	if err := ctx.Err(); err != nil {
		return RewrittenNote{}, err
	}
	restoreOnFailure := func() {
		if _, wErr := file.WriteAt(currentBytes, 0); wErr == nil {
			_ = file.Truncate(int64(len(currentBytes)))
			_ = v.syncFile(file)
			_ = v.syncDirectory(parent)
		}
	}
	if _, err := file.WriteAt([]byte(updated), 0); err != nil {
		restoreOnFailure()
		return RewrittenNote{}, fmt.Errorf("write %q: %w", clean, err)
	}
	if err := file.Truncate(int64(len(updated))); err != nil {
		restoreOnFailure()
		return RewrittenNote{}, fmt.Errorf("truncate %q: %w", clean, err)
	}
	if err := v.syncFile(file); err != nil {
		restoreOnFailure()
		return RewrittenNote{}, fmt.Errorf("sync %q: %w", clean, err)
	}
	if err := v.syncDirectory(parent); err != nil {
		return RewrittenNote{}, fmt.Errorf("sync the directory holding %q: %w", clean, err)
	}
	return RewrittenNote{
		RelPath:     clean,
		Content:     updated,
		ContentHash: ContentHash(updated),
		Changed:     true,
	}, nil
}

// RemoveBeliefNote removes one belief file strictly under beliefs/ using
// atomic detach + inode/content verification + directory fsync. It refuses
// paths outside beliefs/, symlinks, non-regular files, missing CAS tokens, and
// stale content hashes. An already-absent target is confirmed and treated as
// idempotently removed.
func (v *Vault) RemoveBeliefNote(ctx context.Context, request RemoveBeliefNoteRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	clean, err := requireBeliefsRelPath(request.RelPath)
	if err != nil {
		return err
	}
	if request.ExpectedContentHash == "" {
		return fmt.Errorf("removing belief %q must name the bytes it deletes: %w", clean, ErrUnboundDecision)
	}

	unlock, err := v.locks.lockContext(ctx, v.pathLockKey(clean))
	if err != nil {
		return err
	}
	defer unlock()

	parent, leaf, err := v.openParent(ctx, clean, false)
	if err != nil {
		if errors.Is(err, unix.ENOENT) || errors.Is(err, os.ErrNotExist) {
			return v.confirmMissingParent(ctx, clean)
		}
		return err
	}
	defer func() { _ = parent.Close() }()

	content, stat, err := v.readConfinedEntry(ctx, parent, leaf, clean, MaxNoteBytes)
	if err != nil {
		if errors.Is(err, unix.ENOENT) || errors.Is(err, os.ErrNotExist) {
			return v.confirmAbsence(parent, clean)
		}
		return err
	}
	if ContentHash(content) != request.ExpectedContentHash {
		return &StaleContentError{RelPath: clean}
	}

	outcome, placement, reason, err := v.removeVerifiedEntry(ctx, parent, leaf, clean, stat, content)
	switch outcome {
	case removalMissing:
		if err != nil {
			return err
		}
		return v.confirmAbsence(parent, clean)
	case removalRefused:
		if err != nil {
			return err
		}
		stale := &StaleContentError{RelPath: clean}
		if placement.clean() {
			return fmt.Errorf("%q %s: %w", clean, reason, stale)
		}
		return withResidueMarker(placement, fmt.Errorf("%q: %s: %w", clean, boundRefusalDetail(placement.explain(reason)), stale))
	case removalKept:
		return err
	default:
		if err != nil {
			return err
		}
		return ctx.Err()
	}
}
