package db

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/backupformat"
)

const (
	// DefaultLegacyRecoveryBackupMaxAge is the maximum age of a verified
	// TUR-016 managed backup receipt accepted by the in-process
	// legacy_skill_export_recovery drop ceremony (TUR-022 G13).
	DefaultLegacyRecoveryBackupMaxAge = 24 * time.Hour
)

var (
	// ErrLegacySkillRecoveryPrecondition reports a failed fail-closed gate in
	// DropVerifiedLegacySkillRecovery (missing/stale backup receipt, mismatched
	// confirmation count, or any missing/altered skills/imported/<id>/SKILL.md).
	ErrLegacySkillRecoveryPrecondition = errors.New("legacy skill recovery cleanup precondition failed")
)

// LegacySkillCleanupResult reports the verified outcome of the in-process
// legacy_skill_export_recovery drop ceremony (TUR-022 G13).
type LegacySkillCleanupResult struct {
	DroppedRows      int
	VerifiedBackupID string
}

// CountLegacySkillRecoveryRows returns how many rows currently sit in
// legacy_skill_export_recovery (0 if the table does not exist).
func CountLegacySkillRecoveryRows(ctx context.Context, database *DB) (int, error) {
	if database == nil {
		return 0, nil
	}
	exists, err := tableExists(ctx, database, "legacy_skill_export_recovery")
	if err != nil || !exists {
		return 0, err
	}
	var count int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM legacy_skill_export_recovery`).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

// DropVerifiedLegacySkillRecovery implements TUR-022's amended in-process
// cleanup ceremony for legacy_skill_export_recovery (gate G13).
//
// It MUST NEVER be called at startup or silently. It executes only on explicit
// operator confirmation naming expectedRowCount, and only after verifying in
// order:
//  1. A fresh, verified TUR-016 managed backup receipt exists under backupsRoot
//     whose turing.db SHA-256 and byte length match manifest.json.
//  2. legacy_skill_export_recovery exists and its row count equals
//     expectedRowCount.
//  3. Every single row in legacy_skill_export_recovery matches a regular,
//     non-symlink, byte-identical skills/imported/<folder>/SKILL.md file under
//     skillsRoot (using the exact same descriptor-verified root checks and
//     marshalLegacySkill bytes as startup re-export).
//
// One missing or altered file fails the entire ceremony closed with zero rows
// dropped; on success the table is dropped and every exported file stays intact.
func DropVerifiedLegacySkillRecovery(
	ctx context.Context,
	database *DB,
	skillsRoot string,
	backupsRoot string,
	expectedRowCount int,
	maxBackupAge time.Duration,
	now time.Time,
) (LegacySkillCleanupResult, error) {
	if database == nil {
		return LegacySkillCleanupResult{}, fmt.Errorf("%w: database is not open", ErrLegacySkillRecoveryPrecondition)
	}
	if strings.TrimSpace(skillsRoot) == "" {
		return LegacySkillCleanupResult{}, fmt.Errorf("%w: skills root is required", ErrLegacySkillRecoveryPrecondition)
	}
	if strings.TrimSpace(backupsRoot) == "" {
		return LegacySkillCleanupResult{}, fmt.Errorf("%w: backups root is required", ErrLegacySkillRecoveryPrecondition)
	}
	if expectedRowCount <= 0 {
		return LegacySkillCleanupResult{}, fmt.Errorf("%w: expected_row_count must be positive", ErrLegacySkillRecoveryPrecondition)
	}
	if maxBackupAge <= 0 {
		maxBackupAge = DefaultLegacyRecoveryBackupMaxAge
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	// 1. Require a fresh, verified TUR-016 managed backup receipt (G13).
	backupDir, manifest, err := backupformat.FindNewestVerifiedBackup(backupsRoot)
	if err != nil {
		return LegacySkillCleanupResult{}, fmt.Errorf("%w: fresh verified backup required: %v", ErrLegacySkillRecoveryPrecondition, err)
	}
	createdAt, parseErr := time.Parse(time.RFC3339, manifest.CreatedAt)
	if parseErr != nil {
		return LegacySkillCleanupResult{}, fmt.Errorf("%w: backup %s has unreadable created_at timestamp", ErrLegacySkillRecoveryPrecondition, manifest.BackupID)
	}
	if now.Sub(createdAt) > maxBackupAge || createdAt.After(now.Add(5*time.Minute)) {
		return LegacySkillCleanupResult{}, fmt.Errorf("%w: newest verified backup %s is stale; take a fresh backup first", ErrLegacySkillRecoveryPrecondition, manifest.BackupID)
	}
	backupDBPath := filepath.Join(backupDir, backupformat.DatabaseFileName)
	sizeBytes, digest, err := backupformat.FileDigest(backupDBPath)
	if err != nil || sizeBytes != manifest.DatabaseSizeBytes || digest != manifest.DatabaseSHA256 {
		return LegacySkillCleanupResult{}, fmt.Errorf("%w: backup %s integrity verification failed", ErrLegacySkillRecoveryPrecondition, manifest.BackupID)
	}

	// 2. Verify table exists and read every row.
	exists, err := tableExists(ctx, database, "legacy_skill_export_recovery")
	if err != nil {
		return LegacySkillCleanupResult{}, err
	}
	if !exists {
		return LegacySkillCleanupResult{}, fmt.Errorf("%w: legacy_skill_export_recovery table does not exist", ErrLegacySkillRecoveryPrecondition)
	}
	rows, err := database.QueryContext(ctx, `SELECT id, name, instructions FROM legacy_skill_export_recovery ORDER BY id`)
	if err != nil {
		return LegacySkillCleanupResult{}, fmt.Errorf("read legacy_skill_export_recovery: %w", err)
	}
	var skills []legacySkill
	for rows.Next() {
		var sk legacySkill
		if err := rows.Scan(&sk.ID, &sk.Name, &sk.Instructions); err != nil {
			_ = rows.Close()
			return LegacySkillCleanupResult{}, fmt.Errorf("scan legacy skill recovery row: %w", err)
		}
		skills = append(skills, sk)
	}
	if err := rows.Close(); err != nil {
		return LegacySkillCleanupResult{}, err
	}
	if err := rows.Err(); err != nil {
		return LegacySkillCleanupResult{}, err
	}
	if len(skills) != expectedRowCount {
		return LegacySkillCleanupResult{}, fmt.Errorf("%w: confirmation named %d row(s) but table holds %d",
			ErrLegacySkillRecoveryPrecondition, expectedRowCount, len(skills))
	}

	// 3. Re-verify EVERY row byte-for-byte against skills/imported/<folder>/SKILL.md.
	rootDir, err := openVerifiedExportRoot(skillsRoot)
	if err != nil {
		return LegacySkillCleanupResult{}, fmt.Errorf("%w: %v", ErrLegacySkillRecoveryPrecondition, err)
	}
	defer func() { _ = rootDir.Close() }()

	importedDir, err := ensureExportDirectoryAt(rootDir, "imported")
	if err != nil {
		return LegacySkillCleanupResult{}, fmt.Errorf("%w: imported directory unavailable: %v", ErrLegacySkillRecoveryPrecondition, err)
	}
	defer func() { _ = importedDir.Close() }()

	for _, sk := range skills {
		expectedBytes, err := marshalLegacySkill(sk)
		if err != nil {
			return LegacySkillCleanupResult{}, err
		}
		folderName := legacySkillFolder(sk.ID)
		folder, err := openExistingExportDirectoryAt(importedDir, folderName)
		if err != nil {
			return LegacySkillCleanupResult{}, fmt.Errorf("%w: missing exported directory for legacy skill %q", ErrLegacySkillRecoveryPrecondition, sk.ID)
		}
		got, exists, readErr := readExistingExportAt(folder, "SKILL.md", int64(len(expectedBytes)+1))
		_ = folder.Close()
		if readErr != nil || !exists {
			return LegacySkillCleanupResult{}, fmt.Errorf("%w: missing or unreadable SKILL.md for legacy skill %q", ErrLegacySkillRecoveryPrecondition, sk.ID)
		}
		if !bytes.Equal(got, expectedBytes) {
			return LegacySkillCleanupResult{}, fmt.Errorf("%w: exported SKILL.md for legacy skill %q is not byte-identical", ErrLegacySkillRecoveryPrecondition, sk.ID)
		}
	}
	if err := verifyExportDirectoryAt(rootDir, "imported", importedDir); err != nil {
		return LegacySkillCleanupResult{}, fmt.Errorf("%w: %v", ErrLegacySkillRecoveryPrecondition, err)
	}
	if err := verifyExportRootPath(skillsRoot, rootDir); err != nil {
		return LegacySkillCleanupResult{}, fmt.Errorf("%w: %v", ErrLegacySkillRecoveryPrecondition, err)
	}

	// 4. All rows verified: re-check row count inside the drop transaction so
	// no concurrent insert can be lost, then drop the recovery table.
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return LegacySkillCleanupResult{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var currentCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM legacy_skill_export_recovery`).Scan(&currentCount); err != nil {
		return LegacySkillCleanupResult{}, err
	}
	if currentCount != len(skills) {
		return LegacySkillCleanupResult{}, fmt.Errorf("%w: recovery row count changed during verification", ErrLegacySkillRecoveryPrecondition)
	}
	if _, err := tx.ExecContext(ctx, `DROP TABLE legacy_skill_export_recovery`); err != nil {
		return LegacySkillCleanupResult{}, fmt.Errorf("drop legacy_skill_export_recovery: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return LegacySkillCleanupResult{}, err
	}
	return LegacySkillCleanupResult{
		DroppedRows:      len(skills),
		VerifiedBackupID: manifest.BackupID,
	}, nil
}

func openExistingExportDirectoryAt(parent *os.File, name string) (*os.File, error) {
	return openExportSubdirReadOnly(parent, name)
}
