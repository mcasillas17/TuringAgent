package attachmentstore

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	validAttachmentIDPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,96}$`)
	validRelPathPattern      = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,96}\.bin$`)

	ErrInvalidAttachmentID   = errors.New("invalid attachment identifier")
	ErrInvalidStoragePath    = errors.New("invalid attachment storage path")
	ErrAttachmentCorrupted   = errors.New("attachment content hash mismatch")
	ErrAttachmentStoreClosed = errors.New("attachment store is unavailable")
)

// Store manages local staged attachment blobs strictly confined inside a
// single 0700 directory via Go's kernel-enforced os.Root handle. No caller
// filename, absolute path, traversal segment, or symlink can escape the root.
type Store struct {
	root      *os.Root
	ephemeral bool
	dir       string
}

// Open opens or provisions a confined attachment store at dir (0700).
// Refuses a symlinked root directory before opening.
func Open(dir string) (*Store, error) {
	clean := filepath.Clean(strings.TrimSpace(dir))
	if clean == "" || !filepath.IsAbs(clean) {
		return nil, fmt.Errorf("attachment store path must be absolute")
	}
	if info, err := os.Lstat(clean); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("attachment store path must not be a symlink")
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("attachment store path must be a directory")
		}
		if err := os.Chmod(clean, 0o700); err != nil {
			return nil, err
		}
	} else if errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll(clean, 0o700); err != nil {
			return nil, err
		}
		if err := os.Chmod(clean, 0o700); err != nil {
			return nil, err
		}
	} else {
		return nil, err
	}
	root, err := os.OpenRoot(clean)
	if err != nil {
		return nil, err
	}
	return &Store{root: root, dir: clean}, nil
}

// OpenEphemeral creates a private temporary attachment store (used when the
// database is :memory: in tests) that removes its directory on Close.
func OpenEphemeral() (*Store, error) {
	dir, err := os.MkdirTemp("", "turing-attachments-*")
	if err != nil {
		return nil, err
	}
	store, err := Open(dir)
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	store.ephemeral = true
	return store, nil
}

// Close releases the root descriptor and removes ephemeral test directories.
func (s *Store) Close() error {
	if s == nil {
		return nil
	}
	var err error
	if s.root != nil {
		err = s.root.Close()
		s.root = nil
	}
	if s.ephemeral && s.dir != "" {
		if rmErr := os.RemoveAll(s.dir); err == nil {
			err = rmErr
		}
	}
	return err
}

// Write atomically writes content under <attachmentID>.bin inside the confined
// root with 0600 permissions and returns the relative storage path.
func (s *Store) Write(attachmentID string, content []byte) (string, error) {
	if s == nil || s.root == nil {
		return "", ErrAttachmentStoreClosed
	}
	if !validAttachmentIDPattern.MatchString(attachmentID) {
		return "", ErrInvalidAttachmentID
	}
	if len(content) == 0 {
		return "", ErrEmptyAttachment
	}
	if len(content) > MaxAnyAttachmentBytes {
		return "", ErrAttachmentTooLarge
	}
	tmpName := attachmentID + ".tmp"
	finalName := attachmentID + ".bin"
	f, err := s.root.OpenFile(tmpName, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return "", err
	}
	cleanupTmp := func() {
		_ = f.Close()
		_ = s.root.Remove(tmpName)
	}
	if _, err := f.Write(content); err != nil {
		cleanupTmp()
		return "", err
	}
	if err := f.Sync(); err != nil {
		cleanupTmp()
		return "", err
	}
	if err := f.Close(); err != nil {
		_ = s.root.Remove(tmpName)
		return "", err
	}
	if err := s.root.Rename(tmpName, finalName); err != nil {
		_ = s.root.Remove(tmpName)
		return "", err
	}
	return finalName, nil
}

// Read returns the verified bytes of relPath, enforcing maxBytes and
// expectedSHA256 when non-empty.
func (s *Store) Read(relPath, expectedSHA256 string, maxBytes int64) ([]byte, error) {
	if s == nil || s.root == nil {
		return nil, ErrAttachmentStoreClosed
	}
	if !validRelPathPattern.MatchString(relPath) {
		return nil, ErrInvalidStoragePath
	}
	if maxBytes <= 0 || maxBytes > MaxAnyAttachmentBytes {
		maxBytes = MaxAnyAttachmentBytes
	}
	f, err := s.root.Open(relPath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, ErrInvalidStoragePath
	}
	if info.Size() > maxBytes {
		return nil, ErrAttachmentTooLarge
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, ErrAttachmentTooLarge
	}
	if expectedSHA256 != "" {
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != expectedSHA256 {
			return nil, ErrAttachmentCorrupted
		}
	}
	return data, nil
}

// Remove deletes relPath from the confined root. Missing files succeed
// idempotently so deletion retries and crash recovery converge cleanly.
func (s *Store) Remove(relPath string) error {
	if s == nil || s.root == nil {
		return ErrAttachmentStoreClosed
	}
	if !validRelPathPattern.MatchString(relPath) {
		return ErrInvalidStoragePath
	}
	if err := s.root.Remove(relPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// SweepOrphans removes any temporary (.tmp) or unreferenced (.bin) files left
// inside the confined attachment store after a crash or database restore.
func (s *Store) SweepOrphans(referenced map[string]struct{}) (int, error) {
	if s == nil || s.root == nil {
		return 0, ErrAttachmentStoreClosed
	}
	dirFile, err := s.root.Open(".")
	if err != nil {
		return 0, err
	}
	entries, readErr := dirFile.ReadDir(-1)
	closeErr := dirFile.Close()
	if readErr != nil {
		return 0, readErr
	}
	if closeErr != nil {
		return 0, closeErr
	}
	removed := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			continue
		}
		if strings.HasSuffix(name, ".tmp") {
			if rmErr := s.root.Remove(name); rmErr == nil {
				removed++
			}
			continue
		}
		if validRelPathPattern.MatchString(name) {
			if _, ok := referenced[name]; !ok {
				if rmErr := s.root.Remove(name); rmErr == nil {
					removed++
				}
			}
		}
	}
	return removed, nil
}
