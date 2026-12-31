package backupformat

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeValidBackupDir(t *testing.T, dir string, manifest Manifest, dbContent []byte) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dir, DatabaseFileName)
	if err := os.WriteFile(dbPath, dbContent, 0o600); err != nil {
		t.Fatal(err)
	}
	size, digest, err := FileDigest(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.DatabaseSizeBytes == 0 {
		manifest.DatabaseSizeBytes = size
	}
	if manifest.DatabaseSHA256 == "" {
		manifest.DatabaseSHA256 = digest
	}
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ManifestFileName), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestInspectBackupDirRejectsUnexpectedFilesLikeDotEnv(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "backup-20261231T000000Z-aaaa")
	payload := append([]byte(SQLitePlaintextMagic), make([]byte, 128)...)
	writeValidBackupDir(t, dir, Manifest{
		FormatVersion: FormatVersion,
		BackupID:      "backup-20261231T000000Z-aaaa",
		CreatedAt:     "2026-12-31T00:00:00Z",
		DatabaseFile:  DatabaseFileName,
		Verified:      true,
	}, payload)

	if _, err := InspectBackupDir(dir); err != nil {
		t.Fatalf("valid backup rejected: %v", err)
	}

	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("TURING_CLIENT_API_KEY=secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := InspectBackupDir(dir)
	if !errors.Is(err, ErrBackupInvalid) || !strings.Contains(err.Error(), ".env") {
		t.Fatalf("err = %v, want ErrBackupInvalid naming .env", err)
	}
}

func TestInspectBackupDirRejectsSymlinksAndWorldReadableMode(t *testing.T) {
	root := t.TempDir()
	realDir := filepath.Join(root, "backup-20261231T000000Z-bbbb")
	payload := append([]byte(SQLitePlaintextMagic), make([]byte, 128)...)
	writeValidBackupDir(t, realDir, Manifest{
		FormatVersion: FormatVersion,
		BackupID:      "backup-20261231T000000Z-bbbb",
		CreatedAt:     "2026-12-31T00:00:00Z",
		DatabaseFile:  DatabaseFileName,
		Verified:      true,
	}, payload)

	linkDir := filepath.Join(root, "backup-link")
	if err := os.Symlink(realDir, linkDir); err != nil {
		t.Fatal(err)
	}
	if _, err := InspectBackupDir(linkDir); !errors.Is(err, ErrBackupInvalid) {
		t.Fatalf("symlink dir err = %v, want ErrBackupInvalid", err)
	}

	if err := os.Chmod(filepath.Join(realDir, DatabaseFileName), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := InspectBackupDir(realDir); !errors.Is(err, ErrBackupInvalid) {
		t.Fatalf("world-readable db err = %v, want ErrBackupInvalid", err)
	}
}

func TestCheckEncryptedRefusesManifestFlagAndNonSQLiteHeader(t *testing.T) {
	t.Run("manifest encrypted flag", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "backup-enc-flag")
		payload := append([]byte(SQLitePlaintextMagic), make([]byte, 128)...)
		m := Manifest{
			FormatVersion: FormatVersion,
			BackupID:      "backup-enc-flag",
			CreatedAt:     "2026-12-31T00:00:00Z",
			Encrypted:     true,
			DatabaseFile:  DatabaseFileName,
			Verified:      true,
		}
		writeValidBackupDir(t, dir, m, payload)
		parsed, err := InspectBackupDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := CheckEncrypted(dir, parsed); !errors.Is(err, ErrEncryptedBackup) {
			t.Fatalf("err = %v, want ErrEncryptedBackup", err)
		}
	})

	t.Run("random SQLCipher header bytes", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "backup-enc-header")
		ciphertext := []byte("RANDOM_SQLCIPHER_SALT_AND_ENCRYPTED_PAGE_BYTES_0123456789")
		m := Manifest{
			FormatVersion: FormatVersion,
			BackupID:      "backup-enc-header",
			CreatedAt:     "2026-12-31T00:00:00Z",
			Encrypted:     false,
			DatabaseFile:  DatabaseFileName,
			Verified:      true,
		}
		writeValidBackupDir(t, dir, m, ciphertext)
		parsed, err := InspectBackupDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := CheckEncrypted(dir, parsed); !errors.Is(err, ErrEncryptedBackup) {
			t.Fatalf("err = %v, want ErrEncryptedBackup", err)
		}
	})
}

func TestFindNewestVerifiedBackupOrdersByTimestampAndDoesNotBypassEncryptedNewest(t *testing.T) {
	root := t.TempDir()
	payload := append([]byte(SQLitePlaintextMagic), make([]byte, 128)...)

	writeValidBackupDir(t, filepath.Join(root, "backup-20261230T000000Z-old"), Manifest{
		FormatVersion: FormatVersion,
		BackupID:      "backup-20261230T000000Z-old",
		CreatedAt:     "2026-12-30T00:00:00Z",
		DatabaseFile:  DatabaseFileName,
		Verified:      true,
	}, payload)
	writeValidBackupDir(t, filepath.Join(root, "backup-20261231T000000Z-new"), Manifest{
		FormatVersion: FormatVersion,
		BackupID:      "backup-20261231T000000Z-new",
		CreatedAt:     "2026-12-31T00:00:00Z",
		Encrypted:     true,
		DatabaseFile:  DatabaseFileName,
		Verified:      true,
	}, payload)
	writeValidBackupDir(t, filepath.Join(root, "backup-20261231T120000Z-unverified"), Manifest{
		FormatVersion: FormatVersion,
		BackupID:      "backup-20261231T120000Z-unverified",
		CreatedAt:     "2026-12-31T12:00:00Z",
		DatabaseFile:  DatabaseFileName,
		Verified:      false,
	}, payload)

	dir, manifest, err := FindNewestVerifiedBackup(root)
	if err != nil {
		t.Fatalf("FindNewestVerifiedBackup: %v", err)
	}
	if manifest.BackupID != "backup-20261231T000000Z-new" || !strings.HasSuffix(dir, manifest.BackupID) {
		t.Fatalf("got %s (%s), want newest verified backup", manifest.BackupID, dir)
	}
	if !manifest.Encrypted {
		t.Fatal("expected newest verified backup to be encrypted so callers refuse it rather than silently downgrading")
	}
}

func TestFindNewestVerifiedBackupRefusesInvalidNewerDirectoryInsteadOfFallingBack(t *testing.T) {
	root := t.TempDir()
	payload := append([]byte(SQLitePlaintextMagic), make([]byte, 128)...)

	writeValidBackupDir(t, filepath.Join(root, "backup-20261230T000000Z-good"), Manifest{
		FormatVersion: FormatVersion,
		BackupID:      "backup-20261230T000000Z-good",
		CreatedAt:     "2026-12-30T00:00:00Z",
		DatabaseFile:  DatabaseFileName,
		Verified:      true,
	}, payload)
	polluted := filepath.Join(root, "backup-20261231T120000Z-polluted")
	writeValidBackupDir(t, polluted, Manifest{
		FormatVersion: FormatVersion,
		BackupID:      "backup-20261231T120000Z-polluted",
		CreatedAt:     "2026-12-31T12:00:00Z",
		DatabaseFile:  DatabaseFileName,
		Verified:      true,
	}, payload)
	if err := os.WriteFile(filepath.Join(polluted, ".DS_Store"), []byte("junk"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, _, err := FindNewestVerifiedBackup(root)
	if !errors.Is(err, ErrBackupInvalid) || !strings.Contains(err.Error(), "backup-20261231T120000Z-polluted") {
		t.Fatalf("err = %v, want ErrBackupInvalid naming the newer invalid directory", err)
	}
}
