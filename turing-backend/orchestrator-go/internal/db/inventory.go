package db

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/backupformat"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/dbkey"
)

// ArtifactClass classifies every disk artifact Turing manages or discloses
// under TUR-022 (§The managed-artifact inventory, gate G10).
type ArtifactClass string

const (
	ArtifactClassManagedDatabase   ArtifactClass = "managed_database"
	ArtifactClassManagedWrapper    ArtifactClass = "managed_wrapper"
	ArtifactClassDisclosedExternal ArtifactClass = "disclosed_external"
)

// ArtifactEntry describes one concrete inventoried artifact on disk.
type ArtifactEntry struct {
	Class             ArtifactClass
	Category          string
	DisplayPath       string
	AbsPath           string
	SizeBytes         int64
	Encrypted         bool
	PlaintextReadable bool
	RetiresWithDEK    bool
	Note              string
}

// ArtifactInventory is the checked manifest required by TUR-022 G10 and G11.
type ArtifactInventory struct {
	Entries                         []ArtifactEntry
	Disclosures                     []string
	LegacySkillRecoveryRows         int
	HasReadablePlaintextPredecessor bool
	TotalManagedBytes               int64
}

// BuildArtifactInventory enumerates every artifact class named in TUR-022's
// managed-artifact inventory:
//   - Managed database artifacts (main db, -wal, -journal, defensive -shm,
//     migration staging & siblings, swap-intent, legacy plaintext predecessors
//     & rollback-archived superseded-* files, managed backups & restore staging)
//   - Managed wrapped-key copies (data/keys/turing.db.dek and .next)
//   - Separately governed file-backed copies (skills/imported/<id>/SKILL.md and
//     .skill-export-* staging files), ALWAYS disclosed and NEVER marked as
//     retiring with the DEK.
func BuildArtifactInventory(ctx context.Context, dataDir, dbPath, skillsRoot string, openDB *DB) (ArtifactInventory, error) {
	inv := ArtifactInventory{
		Disclosures: []string{
			"Separately governed legacy skill exports under skills/imported/*/SKILL.md (and any .skill-export-* staging files) are plaintext files outside database-key custody and are NOT retired by database retirement.",
			"Separately governed attachment blobs under data/attachments/, sandbox artifacts (turing-backend/sandbox/), session/memory exports (TUR-015), and any user-created copies are outside database-key custody and are NOT retired by database retirement.",
			"Cryptographic retirement does not erase process-memory remnants, pre-encryption disk blocks, or SSD wear-leveling copies, and one database key cannot erase an individual session.",
		},
	}

	if dbPath == "" && dataDir != "" {
		dbPath = filepath.Join(dataDir, "turing.db")
	}
	if dataDir == "" && dbPath != "" {
		dataDir = filepath.Dir(dbPath)
	}
	dbBase := filepath.Base(dbPath)

	addFile := func(class ArtifactClass, category, absPath, displayPath string, checkSQLiteHeader bool, retiresWithDEK bool, note string) {
		info, err := os.Lstat(absPath)
		if err != nil {
			return
		}
		if info.IsDir() {
			return
		}
		entry := ArtifactEntry{
			Class:          class,
			Category:       category,
			DisplayPath:    displayPath,
			AbsPath:        absPath,
			SizeBytes:      info.Size(),
			RetiresWithDEK: retiresWithDEK,
			Note:           note,
		}
		if checkSQLiteHeader && info.Mode().IsRegular() && info.Size() >= int64(len(backupformat.SQLitePlaintextMagic)) {
			plain, herr := FileHeaderIsPlaintextSQLite(absPath)
			if herr == nil {
				entry.PlaintextReadable = plain
				entry.Encrypted = !plain
			}
		}
		if class == ArtifactClassManagedDatabase {
			inv.TotalManagedBytes += info.Size()
		}
		inv.Entries = append(inv.Entries, entry)
	}

	// 1. Primary database and SQLite sidecars (including defensive -shm).
	if dataDir != "" {
		for _, suffix := range []struct {
			ext   string
			cat   string
			check bool
		}{
			{"", "database_main", true},
			{"-wal", "database_wal", false},
			{"-journal", "database_journal", false},
			{"-shm", "database_shm_defensive", false},
		} {
			p := dbPath + suffix.ext
			addFile(ArtifactClassManagedDatabase, suffix.cat, p, filepath.Join("data", dbBase+suffix.ext), suffix.check, true, "")
		}

		// 2. Scan dataDir for migration staging, swap-intent, predecessors,
		// superseded predecessors, restore staging, and pre-restore backups.
		if dirEntries, err := os.ReadDir(dataDir); err == nil {
			for _, de := range dirEntries {
				name := de.Name()
				abs := filepath.Join(dataDir, name)
				disp := filepath.Join("data", name)
				switch {
				case name == dbBase+".enc-staging" || strings.HasPrefix(name, dbBase+".enc-staging-"):
					addFile(ArtifactClassManagedDatabase, "migration_staging", abs, disp, name == dbBase+".enc-staging", true, "")
				case name == dbBase+".dec-staging" || strings.HasPrefix(name, dbBase+".dec-staging-"):
					addFile(ArtifactClassManagedDatabase, "rollback_staging", abs, disp, name == dbBase+".dec-staging", false, "plaintext rollback staging")
				case name == dbBase+".swap-intent":
					addFile(ArtifactClassManagedDatabase, "swap_intent_marker", abs, disp, false, true, "")
				case name == dbBase+".migrating":
					addFile(ArtifactClassManagedDatabase, "migration_sentinel", abs, disp, false, true, "")
				case name == dbBase+".pre-encryption" || strings.HasPrefix(name, dbBase+".pre-encryption-"):
					addFile(ArtifactClassManagedDatabase, "plaintext_predecessor", abs, disp, name == dbBase+".pre-encryption", false, "legacy plaintext predecessor retained from encryption swap")
				case strings.HasPrefix(name, dbBase+".pre-encryption.superseded-"):
					checkHeader := !strings.HasSuffix(name, "-wal") && !strings.HasSuffix(name, "-journal") && !strings.HasSuffix(name, "-shm")
					addFile(ArtifactClassManagedDatabase, "plaintext_predecessor_superseded", abs, disp, checkHeader, false, "archived plaintext predecessor from completed rollback")
				case strings.HasPrefix(name, dbBase+".unreadable-"):
					checkHeader := !strings.HasSuffix(name, "-wal") && !strings.HasSuffix(name, "-journal") && !strings.HasSuffix(name, "-shm")
					addFile(ArtifactClassManagedDatabase, "unreadable_archived", abs, disp, checkHeader, true, "unreadable database renamed aside during key-loss recovery")
				case strings.HasPrefix(name, dbBase+".old-dek-"):
					checkHeader := !strings.HasSuffix(name, "-wal") && !strings.HasSuffix(name, "-journal") && !strings.HasSuffix(name, "-shm")
					addFile(ArtifactClassManagedDatabase, "rotation_old_dek_staging", abs, disp, checkHeader, true, "temporary old-DEK copy from interrupted rotation")
				case strings.HasPrefix(name, dbBase+".pre-rollback-"):
					checkHeader := !strings.HasSuffix(name, "-wal") && !strings.HasSuffix(name, "-journal") && !strings.HasSuffix(name, "-shm")
					addFile(ArtifactClassManagedDatabase, "rollback_old_encrypted_staging", abs, disp, checkHeader, true, "temporary encrypted copy from interrupted rollback")
				case strings.HasPrefix(name, dbBase+".") && name != dbBase+".retiring" && name != dbBase+".retirement-receipt.json":
					checkHeader := !strings.HasSuffix(name, "-wal") && !strings.HasSuffix(name, "-journal") && !strings.HasSuffix(name, "-shm")
					addFile(ArtifactClassManagedDatabase, "unclassified_database_artifact", abs, disp, checkHeader, false, "unrecognized database artifact")
				case strings.HasPrefix(name, ".turing-restore-"):
					checkHeader := !strings.HasSuffix(name, "-wal") && !strings.HasSuffix(name, "-journal") && !strings.HasSuffix(name, "-shm")
					addFile(ArtifactClassManagedDatabase, "restore_staging", abs, disp, checkHeader, true, "")
				case strings.HasPrefix(name, "pre-restore-") && de.IsDir():
					if subEntries, serr := os.ReadDir(abs); serr == nil {
						for _, se := range subEntries {
							if se.IsDir() {
								continue
							}
							subAbs := filepath.Join(abs, se.Name())
							subDisp := filepath.Join("data", name, se.Name())
							checkHeader := se.Name() == dbBase || se.Name() == backupformat.DatabaseFileName
							addFile(ArtifactClassManagedDatabase, "pre_restore_preserved", subAbs, subDisp, checkHeader, true, "")
						}
					}
				}
			}
		}

		// 3. Managed backups under data/backups/.
		backupsRoot := filepath.Join(dataDir, "backups")
		if bEntries, err := os.ReadDir(backupsRoot); err == nil {
			for _, be := range bEntries {
				if !be.IsDir() || !strings.HasPrefix(be.Name(), backupformat.BackupDirPrefix) {
					continue
				}
				bDir := filepath.Join(backupsRoot, be.Name())
				bDB := filepath.Join(bDir, backupformat.DatabaseFileName)
				info, statErr := os.Lstat(bDB)
				if statErr != nil || !info.Mode().IsRegular() {
					continue
				}
				manifest, mErr := backupformat.InspectBackupDir(bDir)
				plain, pErr := FileHeaderIsPlaintextSQLite(bDB)
				encrypted := (mErr == nil && manifest.Encrypted) || (pErr == nil && !plain)
				plaintextReadable := pErr == nil && plain
				inv.TotalManagedBytes += info.Size()
				inv.Entries = append(inv.Entries, ArtifactEntry{
					Class:             ArtifactClassManagedDatabase,
					Category:          "managed_backup",
					DisplayPath:       filepath.Join("data", "backups", be.Name(), backupformat.DatabaseFileName),
					AbsPath:           bDB,
					SizeBytes:         info.Size(),
					Encrypted:         encrypted,
					PlaintextReadable: plaintextReadable,
					RetiresWithDEK:    encrypted && !plaintextReadable,
				})
			}
		}

		// 4. Managed wrapped-key copies under data/keys/.
		addFile(
			ArtifactClassManagedWrapper,
			"primary_wrapper",
			dbkey.PrimaryWrapperPath(dataDir),
			filepath.Join("data", dbkey.KeysSubdir, dbkey.PrimaryWrapperFileName),
			false,
			true,
			"KEK-sealed primary DEK wrapper",
		)
		addFile(
			ArtifactClassManagedWrapper,
			"rotation_staging_wrapper",
			dbkey.RotationWrapperPath(dataDir),
			filepath.Join("data", dbkey.KeysSubdir, dbkey.RotationWrapperFileName),
			false,
			true,
			"KEK-rotation staging wrapper",
		)
		if keyEntries, kErr := os.ReadDir(dbkey.KeysDir(dataDir)); kErr == nil {
			for _, ke := range keyEntries {
				if ke.IsDir() || !strings.HasPrefix(ke.Name(), ".dek-tmp-") {
					continue
				}
				addFile(
					ArtifactClassManagedWrapper,
					"temp_wrapper_staging",
					filepath.Join(dbkey.KeysDir(dataDir), ke.Name()),
					filepath.Join("data", dbkey.KeysSubdir, ke.Name()),
					false,
					true,
					"temporary wrapper write staging file",
				)
			}
		}
		// 4b. Separately governed plaintext attachment blobs under data/attachments/
		// (MOD-001/MOD-002; disclosed external, never counted as retired with DEK).
		attachmentsDir := filepath.Join(dataDir, "attachments")
		if info, err := os.Lstat(attachmentsDir); err == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
			_ = filepath.WalkDir(attachmentsDir, func(path string, d fs.DirEntry, walkErr error) error {
				if walkErr != nil || d.IsDir() {
					return nil
				}
				rel, relErr := filepath.Rel(dataDir, path)
				if relErr != nil {
					rel = d.Name()
				}
				addFile(
					ArtifactClassDisclosedExternal,
					"attachment_blob",
					path,
					filepath.Join("data", rel),
					false,
					false,
					"separately governed plaintext attachment blob; not retired by database retirement",
				)
				return nil
			})
		}
	}

	// 5. Separately governed skill recovery exports under skills/imported/
	// (disclosed, NEVER marked as retired with the DEK — G10/G11).
	if strings.TrimSpace(skillsRoot) != "" {
		importedDir := filepath.Join(skillsRoot, "imported")
		if info, err := os.Lstat(importedDir); err == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
			_ = filepath.WalkDir(importedDir, func(path string, d fs.DirEntry, walkErr error) error {
				if walkErr != nil || d.IsDir() {
					return nil
				}
				name := d.Name()
				rel, relErr := filepath.Rel(skillsRoot, path)
				if relErr != nil {
					rel = name
				}
				disp := filepath.Join("skills", rel)
				switch {
				case name == "SKILL.md":
					addFile(ArtifactClassDisclosedExternal, "legacy_skill_export", path, disp, false, false, "separately governed plaintext recovery export; not retired by database retirement")
				case strings.HasPrefix(name, ".skill-export-"):
					addFile(ArtifactClassDisclosedExternal, "legacy_skill_export_staging", path, disp, false, false, "separately governed recovery export staging file; not retired by database retirement")
				}
				return nil
			})
		}
	}

	// 6. Inspect legacy_skill_export_recovery rows inside the open database
	// (database content that retires with turing.db).
	if openDB != nil {
		exists, err := tableExists(ctx, openDB, "legacy_skill_export_recovery")
		if err == nil && exists {
			var count int
			if err := openDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM legacy_skill_export_recovery`).Scan(&count); err == nil {
				inv.LegacySkillRecoveryRows = count
			}
		}
	}

	// Flag any readable managed plaintext artifact (predecessors, rollback
	// staging, plaintext managed backups, unreadable-archived plaintext files,
	// or unclassified turing.db.* files) that blocks retirement (G10/G11).
	for _, entry := range inv.Entries {
		if entry.Class != ArtifactClassManagedDatabase {
			continue
		}
		if entry.PlaintextReadable {
			inv.HasReadablePlaintextPredecessor = true
			break
		}
		if (entry.Category == "plaintext_predecessor" ||
			entry.Category == "plaintext_predecessor_superseded" ||
			entry.Category == "unclassified_database_artifact") && entry.SizeBytes > 0 {
			inv.HasReadablePlaintextPredecessor = true
			break
		}
	}

	sort.Slice(inv.Entries, func(i, j int) bool {
		if inv.Entries[i].Class != inv.Entries[j].Class {
			return inv.Entries[i].Class < inv.Entries[j].Class
		}
		return inv.Entries[i].DisplayPath < inv.Entries[j].DisplayPath
	})
	return inv, nil
}

// DestroyPlaintextPredecessors removes legacy plaintext predecessor files
// (and their SQLite sidecars) after encrypted operation has been verified.
// Used when the operator explicitly sweeps predecessors ahead of retirement.
func DestroyPlaintextPredecessors(dataDir, dbBase string) ([]string, error) {
	if dbBase == "" {
		dbBase = "turing.db"
	}
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var removed []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if name == dbBase+".pre-encryption" ||
			strings.HasPrefix(name, dbBase+".pre-encryption-") ||
			strings.HasPrefix(name, dbBase+".pre-encryption.superseded-") {
			p := filepath.Join(dataDir, name)
			if err := os.Remove(p); err != nil {
				return removed, err
			}
			removed = append(removed, filepath.Join("data", name))
		}
	}
	sort.Strings(removed)
	if len(removed) > 0 {
		_ = syncPath(dataDir)
	}
	return removed, nil
}
