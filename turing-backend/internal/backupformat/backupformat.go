// Package backupformat defines the on-disk layout, manifest schema, and
// confinement/encryption checks for managed Turing backups (TUR-016).
//
// It deliberately imports only the Go standard library so both the
// orchestrator (which performs SQLite backup/restore) and the host ./turing
// command (which never imports SQLite or database/sql) share one definition.
package backupformat

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	// FormatVersion is the current backup bundle format version.
	FormatVersion = 1

	// ManifestFileName is the content-free metadata file inside each backup directory.
	ManifestFileName = "manifest.json"

	// DatabaseFileName is the standalone SQLite backup file inside each backup directory.
	DatabaseFileName = "turing.db"

	// BackupDirPrefix prefixes every managed backup directory under data/backups/.
	BackupDirPrefix = "backup-"

	// SQLitePlaintextMagic is the 16-byte header every unencrypted SQLite 3 database begins with.
	SQLitePlaintextMagic = "SQLite format 3\x00"

	// maxManifestBytes caps manifest.json reads so a corrupt file cannot exhaust memory.
	maxManifestBytes = 64 * 1024
)

var (
	// ErrBackupInvalid reports a malformed, incomplete, symlinked, or unexpected-file backup directory.
	ErrBackupInvalid = errors.New("backup is invalid")

	// ErrEncryptedBackup reports an encrypted backup that cannot be opened or
	// rehearsed until TUR-022 defines an offline key channel.
	ErrEncryptedBackup = errors.New("encrypted backup is not supported for offline checks until TUR-022 defines a key channel")

	// ErrNoVerifiedBackup reports that no verified backup exists in the backup root.
	ErrNoVerifiedBackup = errors.New("no verified backup found")
)

// Manifest is the content-free metadata stored alongside turing.db in a
// managed backup directory. It never stores conversation content or secrets.
type Manifest struct {
	FormatVersion     int    `json:"format_version"`
	BackupID          string `json:"backup_id"`
	CreatedAt         string `json:"created_at"`
	Encrypted         bool   `json:"encrypted"`
	KeyFingerprint    string `json:"key_fingerprint,omitempty"`
	DatabaseFile      string `json:"database_file"`
	DatabaseSizeBytes int64  `json:"database_size_bytes"`
	DatabaseSHA256    string `json:"database_sha256"`
	SchemaVersion     string `json:"schema_version"`
	MigrationCount    int    `json:"migration_count"`
	Verified          bool   `json:"verified"`
	VerifiedAt        string `json:"verified_at,omitempty"`
}

// BackupSummary pairs a backup directory's path with its parsed manifest.
type BackupSummary struct {
	Dir      string
	Manifest Manifest
}

// InvalidBackup records a backup-* directory under backupsRoot that failed
// structural or manifest inspection (for example, an unexpected .DS_Store or
// .env file, bad permissions, or corrupt manifest.json).
type InvalidBackup struct {
	Name string
	Dir  string
	Err  error
}

// InspectBackupDir validates a backup directory's structure and parses its
// manifest without opening SQLite. It refuses symlinks, non-regular files,
// insecure group/world permissions, and ANY unexpected file (such as .env,
// keys, or WAL sidecars) so secrets can never be bundled accidentally.
func InspectBackupDir(dir string) (Manifest, error) {
	if strings.TrimSpace(dir) == "" {
		return Manifest{}, fmt.Errorf("%w: backup directory path is empty", ErrBackupInvalid)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return Manifest{}, fmt.Errorf("%w: stat backup directory: %v", ErrBackupInvalid, err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return Manifest{}, fmt.Errorf("%w: backup path must be a real directory, not a symlink or file", ErrBackupInvalid)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return Manifest{}, fmt.Errorf("%w: backup directory must not be accessible to group or other users (mode %04o)", ErrBackupInvalid, info.Mode().Perm())
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return Manifest{}, fmt.Errorf("%w: read backup directory: %v", ErrBackupInvalid, err)
	}

	var hasManifest, hasDatabase bool
	var unexpected []string
	for _, entry := range entries {
		name := entry.Name()
		switch name {
		case ManifestFileName:
			hasManifest = true
		case DatabaseFileName:
			hasDatabase = true
		default:
			unexpected = append(unexpected, name)
		}
	}
	if len(unexpected) > 0 {
		sort.Strings(unexpected)
		return Manifest{}, fmt.Errorf("%w: backup directory contains unexpected files (%s); backups may contain only %s and %s",
			ErrBackupInvalid, strings.Join(unexpected, ", "), DatabaseFileName, ManifestFileName)
	}
	if !hasManifest {
		return Manifest{}, fmt.Errorf("%w: missing %s", ErrBackupInvalid, ManifestFileName)
	}
	if !hasDatabase {
		return Manifest{}, fmt.Errorf("%w: missing %s", ErrBackupInvalid, DatabaseFileName)
	}

	manifestPath := filepath.Join(dir, ManifestFileName)
	if err := checkRegularPrivateFile(manifestPath); err != nil {
		return Manifest{}, fmt.Errorf("%w: %s: %v", ErrBackupInvalid, ManifestFileName, err)
	}
	dbPath := filepath.Join(dir, DatabaseFileName)
	if err := checkRegularPrivateFile(dbPath); err != nil {
		return Manifest{}, fmt.Errorf("%w: %s: %v", ErrBackupInvalid, DatabaseFileName, err)
	}

	raw, err := readBoundedFile(manifestPath, maxManifestBytes)
	if err != nil {
		return Manifest{}, fmt.Errorf("%w: read %s: %v", ErrBackupInvalid, ManifestFileName, err)
	}
	var manifest Manifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("%w: parse %s: %v", ErrBackupInvalid, ManifestFileName, err)
	}
	if manifest.FormatVersion != FormatVersion {
		return Manifest{}, fmt.Errorf("%w: unsupported format_version %d (want %d)", ErrBackupInvalid, manifest.FormatVersion, FormatVersion)
	}
	if manifest.DatabaseFile != DatabaseFileName {
		return Manifest{}, fmt.Errorf("%w: manifest database_file must be %q", ErrBackupInvalid, DatabaseFileName)
	}
	if strings.TrimSpace(manifest.BackupID) == "" {
		return Manifest{}, fmt.Errorf("%w: manifest backup_id is empty", ErrBackupInvalid)
	}
	if len(manifest.DatabaseSHA256) != 64 {
		return Manifest{}, fmt.Errorf("%w: manifest database_sha256 must be a 64-character hex digest", ErrBackupInvalid)
	}
	if manifest.DatabaseSizeBytes <= 0 {
		return Manifest{}, fmt.Errorf("%w: manifest database_size_bytes must be positive", ErrBackupInvalid)
	}
	return manifest, nil
}

// IsEncrypted reports whether backupDir contains an encrypted database
// (either declared in manifest.json or lacking SQLite's plaintext header).
func IsEncrypted(dir string, manifest Manifest) (bool, error) {
	if manifest.Encrypted {
		return true, nil
	}
	err := CheckPlaintextSQLiteHeader(filepath.Join(dir, DatabaseFileName))
	if err == nil {
		return false, nil
	}
	if errors.Is(err, ErrEncryptedBackup) {
		return true, nil
	}
	return false, err
}

// CheckEncrypted refuses backups marked encrypted in their manifest OR whose
// database file does not start with SQLite's plaintext magic header (such as
// SQLCipher encrypted databases).
func CheckEncrypted(dir string, manifest Manifest) error {
	if manifest.Encrypted {
		return ErrEncryptedBackup
	}
	dbPath := filepath.Join(dir, DatabaseFileName)
	return CheckPlaintextSQLiteHeader(dbPath)
}

// CheckPlaintextSQLiteHeader inspects the first 16 bytes of a database file
// without importing SQLite. Any non-empty file that does not begin with
// "SQLite format 3\x00" is refused as encrypted/non-plaintext.
func CheckPlaintextSQLiteHeader(dbPath string) error {
	file, err := os.Open(dbPath)
	if err != nil {
		return fmt.Errorf("%w: open database header: %v", ErrBackupInvalid, err)
	}
	defer func() { _ = file.Close() }()

	header := make([]byte, len(SQLitePlaintextMagic))
	n, err := io.ReadFull(file, header)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return fmt.Errorf("%w: read database header: %v", ErrBackupInvalid, err)
	}
	if n < len(SQLitePlaintextMagic) {
		return fmt.Errorf("%w: database file is truncated (%d bytes)", ErrBackupInvalid, n)
	}
	if string(header) != SQLitePlaintextMagic {
		return fmt.Errorf("%w: database file does not carry the plaintext SQLite header", ErrEncryptedBackup)
	}
	return nil
}

// FileDigest computes the byte length and lowercase hex SHA-256 of path.
func FileDigest(path string) (size int64, digest string, err error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = file.Close() }()
	hasher := sha256.New()
	n, err := io.Copy(hasher, file)
	if err != nil {
		return 0, "", err
	}
	return n, hex.EncodeToString(hasher.Sum(nil)), nil
}

// ScanBackups inspects every managed backup-* directory under backupsRoot,
// returning both valid summaries (sorted newest-first) and any invalid backup
// directories (sorted newest-first by name) so callers can warn operators or
// fail closed instead of silently ignoring a corrupted backup.
func ScanBackups(backupsRoot string) ([]BackupSummary, []InvalidBackup, error) {
	entries, err := os.ReadDir(backupsRoot)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil, nil
		}
		return nil, nil, fmt.Errorf("read backups directory: %w", err)
	}
	var summaries []BackupSummary
	var invalid []InvalidBackup
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || !strings.HasPrefix(name, BackupDirPrefix) {
			continue
		}
		dir := filepath.Join(backupsRoot, name)
		manifest, err := InspectBackupDir(dir)
		if err != nil {
			invalid = append(invalid, InvalidBackup{Name: name, Dir: dir, Err: err})
			continue
		}
		summaries = append(summaries, BackupSummary{Dir: dir, Manifest: manifest})
	}
	sort.Slice(summaries, func(i, j int) bool {
		if summaries[i].Manifest.CreatedAt != summaries[j].Manifest.CreatedAt {
			return summaries[i].Manifest.CreatedAt > summaries[j].Manifest.CreatedAt
		}
		return summaries[i].Manifest.BackupID > summaries[j].Manifest.BackupID
	})
	sort.Slice(invalid, func(i, j int) bool {
		return invalid[i].Name > invalid[j].Name
	})
	return summaries, invalid, nil
}

// ListBackups scans backupsRoot for valid managed backup directories and
// returns them sorted newest-first.
func ListBackups(backupsRoot string) ([]BackupSummary, error) {
	summaries, _, err := ScanBackups(backupsRoot)
	return summaries, err
}

// FindNewestVerifiedBackup returns the newest backup directory under
// backupsRoot whose manifest marks it verified. If a backup-* directory newer
// than the newest verified backup is invalid (for example, polluted by an
// unexpected file or corrupted manifest), it fails closed rather than silently
// falling back to an older backup. If the newest verified backup is encrypted,
// it is returned so the caller refuses it explicitly rather than silently
// falling back to an older unencrypted backup.
func FindNewestVerifiedBackup(backupsRoot string) (string, Manifest, error) {
	summaries, invalid, err := ScanBackups(backupsRoot)
	if err != nil {
		return "", Manifest{}, err
	}
	var newest *BackupSummary
	for i := range summaries {
		if summaries[i].Manifest.Verified {
			newest = &summaries[i]
			break
		}
	}
	if len(invalid) > 0 {
		if newest == nil || invalid[0].Name > filepath.Base(newest.Dir) {
			return "", Manifest{}, fmt.Errorf("newest backup directory %s is invalid (%w); fix or remove it instead of falling back to an older backup", invalid[0].Name, invalid[0].Err)
		}
	}
	if newest != nil {
		return newest.Dir, newest.Manifest, nil
	}
	return "", Manifest{}, ErrNoVerifiedBackup
}

func checkRegularPrivateFile(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return errors.New("must be a regular file, not a symlink")
	}
	if info.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("must not be accessible to group or other users (mode %04o)", info.Mode().Perm())
	}
	return nil
}

func readBoundedFile(path string, maxBytes int64) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	limited := io.LimitReader(file, maxBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("file exceeds %d-byte limit", maxBytes)
	}
	return data, nil
}
