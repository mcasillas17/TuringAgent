package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

//go:embed schema/*.sql
var migrationFS embed.FS

// readMigrationSQL reads an embedded migration file. Tests may swap it to
// simulate an altered already-applied migration without mutating schema/*.sql.
var readMigrationSQL = migrationFS.ReadFile

// afterLegacySkillsExportHook is set only by the cross-system migration race
// regression, at the exact boundary between filesystem export and SQL commit.
var afterLegacySkillsExportHook func()

// afterRecoverySkillsExportHook is set only by the recovery root-swap
// regression, immediately after the export's final root-path verification.
var afterRecoverySkillsExportHook func()

const sessionLifecycleMigrationVersion = "0015_session_lifecycle"

// ErrDatabaseNewerThanBuild is the refusal ApplyMigrationsWithSkillsRoot
// returns before it writes anything, for a database this build cannot
// account for: its ledger records a migration this build does not have, or it
// holds tables beside a missing or empty ledger, which no Turing build leaves.
var ErrDatabaseNewerThanBuild = errors.New("database refused")

// ErrMigrationChecksumMismatch is the refusal returned before any write when
// an already-applied migration's recorded SHA-256 checksum disagrees with the
// SQL embedded in this build.
var ErrMigrationChecksumMismatch = errors.New("migration checksum mismatch")

// MigrationChecksumReport summarizes migration ledger checksum verification.
type MigrationChecksumReport struct {
	AppliedCount    int
	VerifiedCount   int
	UnrecordedCount int
	PendingCount    int
	RetiredCount    int
}

// MigrationChecksum returns the lowercase hex SHA-256 digest of a migration's
// SQL bytes.
func MigrationChecksum(sqlBytes []byte) string {
	sum := sha256.Sum256(sqlBytes)
	return hex.EncodeToString(sum[:])
}

// databaseRecoveries is the whole recovery, stated once (spec section 17):
// there is no override, and deleting a ledger row reverses none of its
// migration's changes.
const databaseRecoveries = "restore the pre-upgrade backup (for a development branch, the backup taken before applying its migrations), " +
	"recreate a disposable development database, or run the matching newer build; " +
	"deleting a schema_migrations row does not undo a migration"

func ApplyMigrations(ctx context.Context, database *DB) error {
	return ApplyMigrationsWithSkillsRoot(ctx, database, "")
}

// ApplyMigrationsWithSkillsRoot exports legacy database-backed skills before
// the migration that removes their tables. The filesystem side effect happens
// first and is idempotent, so a crash before the database transaction commits
// can safely retry without duplicating or overwriting a skill. Ahead of both,
// it refuses a database it cannot account for (ErrDatabaseNewerThanBuild) or
// one whose already-applied migration checksums disagree with this build
// (ErrMigrationChecksumMismatch).
func ApplyMigrationsWithSkillsRoot(ctx context.Context, database *DB, skillsRoot string) error {
	_, err := ApplyMigrationsWithReport(ctx, database, skillsRoot)
	return err
}

// ApplyMigrationsWithReport runs the same guarded migration pass as
// ApplyMigrationsWithSkillsRoot and returns the names of migrations newly
// applied during this call.
func ApplyMigrationsWithReport(ctx context.Context, database *DB, skillsRoot string) ([]string, error) {
	if err := refuseDatabaseNewerThanBuild(ctx, database); err != nil {
		return nil, err
	}
	if _, err := VerifyMigrationChecksums(ctx, database); err != nil {
		return nil, err
	}
	if err := recoverPendingLegacySkills(ctx, database, skillsRoot); err != nil {
		return nil, fmt.Errorf("recover legacy skill export: %w", err)
	}
	if err := ensureSchemaMigrationsTable(ctx, database); err != nil {
		return nil, err
	}
	names, err := migrationNames()
	if err != nil {
		return nil, err
	}
	var newlyApplied []string
	for _, name := range names {
		version := strings.TrimSuffix(name, ".sql")
		sqlBytes, err := readMigrationSQL("schema/" + name)
		if err != nil {
			return nil, err
		}
		checksum := MigrationChecksum(sqlBytes)

		var recordedChecksum sql.NullString
		err = database.QueryRowContext(ctx,
			`SELECT checksum FROM schema_migrations WHERE version = ?`,
			version,
		).Scan(&recordedChecksum)
		switch {
		case err == nil:
			recorded := strings.TrimSpace(recordedChecksum.String)
			if recorded == "" {
				if _, err := database.ExecContext(ctx,
					`UPDATE schema_migrations SET checksum = ? WHERE version = ? AND COALESCE(checksum, '') = ''`,
					checksum, version,
				); err != nil {
					return nil, fmt.Errorf("backfill checksum for %s: %w", version, err)
				}
			} else if recorded != checksum {
				return nil, fmt.Errorf("%w: already-applied migration %s differs from this build (recorded %s, embedded %s); %s",
					ErrMigrationChecksumMismatch, version, recorded, checksum, databaseRecoveries)
			}
			continue
		case !errors.Is(err, sql.ErrNoRows):
			return nil, err
		}

		if version == "0011_file_skills" {
			if err := exportLegacySkills(ctx, database, skillsRoot); err != nil {
				return nil, fmt.Errorf("%s export: %w", name, err)
			}
			if afterLegacySkillsExportHook != nil {
				afterLegacySkillsExportHook()
			}
		}
		if hook, hooked := migrationHooks[version]; hooked {
			if err := applyHookedMigration(ctx, database, version, string(sqlBytes), hook); err != nil {
				return nil, err
			}
			newlyApplied = append(newlyApplied, version)
			continue
		}
		tx, err := database.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		if version == sessionLifecycleMigrationVersion {
			if err := normalizeSessionTimestamps(ctx, tx); err != nil {
				_ = tx.Rollback()
				return nil, fmt.Errorf("%s: normalize session timestamps: %w", name, err)
			}
		}
		if _, err := tx.ExecContext(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback()
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO schema_migrations (version, applied_at, checksum) VALUES (?, datetime('now'), ?)`,
			version, checksum,
		); err != nil {
			_ = tx.Rollback()
			return nil, err
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		newlyApplied = append(newlyApplied, version)
		if version == "0011_file_skills" {
			if err := dropEmptyLegacySkillRecovery(ctx, database); err != nil {
				return nil, err
			}
		}
	}
	return newlyApplied, nil
}

// VerifyMigrationChecksums validates the ledger without modifying the database.
// It runs the newer-build refusal first, then checks every recorded checksum
// against the embedded migration SQL. Legacy rows written before checksum
// tracking existed (missing column or empty checksum) are counted as
// UnrecordedCount rather than rejected so pre-TUR-016b databases upgrade
// cleanly and get backfilled on the next migration pass.
func VerifyMigrationChecksums(ctx context.Context, database *DB) (MigrationChecksumReport, error) {
	if err := refuseDatabaseNewerThanBuild(ctx, database); err != nil {
		return MigrationChecksumReport{}, err
	}
	names, err := migrationNames()
	if err != nil {
		return MigrationChecksumReport{}, err
	}
	embedded := make(map[string]string, len(names))
	for _, name := range names {
		version := strings.TrimSuffix(name, ".sql")
		sqlBytes, err := readMigrationSQL("schema/" + name)
		if err != nil {
			return MigrationChecksumReport{}, err
		}
		embedded[version] = MigrationChecksum(sqlBytes)
	}

	var hasLedger int
	if err := database.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM sqlite_master
		WHERE type = 'table' AND name = 'schema_migrations'
	`).Scan(&hasLedger); err != nil {
		return MigrationChecksumReport{}, fmt.Errorf("read schema_migrations presence: %w", err)
	}
	if hasLedger == 0 {
		return MigrationChecksumReport{PendingCount: len(embedded)}, nil
	}

	hasChecksum, err := schemaMigrationsHasChecksumColumn(ctx, database)
	if err != nil {
		return MigrationChecksumReport{}, err
	}

	query := `SELECT version, '' FROM schema_migrations ORDER BY version`
	if hasChecksum {
		query = `SELECT version, COALESCE(checksum, '') FROM schema_migrations ORDER BY version`
	}
	rows, err := database.QueryContext(ctx, query)
	if err != nil {
		return MigrationChecksumReport{}, fmt.Errorf("read schema_migrations checksums: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var (
		report     MigrationChecksumReport
		mismatches []string
		appliedSet = make(map[string]struct{}, len(embedded))
	)
	for rows.Next() {
		var (
			version  string
			recorded string
		)
		if err := rows.Scan(&version, &recorded); err != nil {
			return MigrationChecksumReport{}, fmt.Errorf("scan schema_migrations checksum: %w", err)
		}
		report.AppliedCount++
		if _, retired := retiredMigrationVersions[version]; retired {
			report.RetiredCount++
			continue
		}
		appliedSet[version] = struct{}{}
		expected, ok := embedded[version]
		if !ok {
			// refuseDatabaseNewerThanBuild already checked unknown versions.
			continue
		}
		recorded = strings.TrimSpace(recorded)
		if recorded == "" {
			report.UnrecordedCount++
			continue
		}
		if recorded != expected {
			mismatches = append(mismatches, fmt.Sprintf("%s (recorded %s, embedded %s)", version, recorded, expected))
			continue
		}
		report.VerifiedCount++
	}
	if err := rows.Err(); err != nil {
		return MigrationChecksumReport{}, fmt.Errorf("read schema_migrations checksums: %w", err)
	}
	for version := range embedded {
		if _, ok := appliedSet[version]; !ok {
			report.PendingCount++
		}
	}
	if len(mismatches) > 0 {
		return report, fmt.Errorf("%w: already-applied migrations differ from this build (%s); %s",
			ErrMigrationChecksumMismatch, strings.Join(mismatches, "; "), databaseRecoveries)
	}
	return report, nil
}

func ensureSchemaMigrationsTable(ctx context.Context, database *DB) error {
	if _, err := database.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TEXT NOT NULL,
			checksum TEXT NOT NULL DEFAULT ''
		)
	`); err != nil {
		return err
	}
	hasChecksum, err := schemaMigrationsHasChecksumColumn(ctx, database)
	if err != nil {
		return err
	}
	if !hasChecksum {
		if _, err := database.ExecContext(ctx,
			`ALTER TABLE schema_migrations ADD COLUMN checksum TEXT NOT NULL DEFAULT ''`,
		); err != nil {
			return fmt.Errorf("add schema_migrations checksum column: %w", err)
		}
	}
	return nil
}

type sqlQueryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func schemaMigrationsHasChecksumColumn(ctx context.Context, q sqlQueryer) (bool, error) {
	rows, err := q.QueryContext(ctx, `PRAGMA table_info(schema_migrations)`)
	if err != nil {
		return false, fmt.Errorf("inspect schema_migrations columns: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var (
			cid      int
			name     string
			colType  string
			notNull  int
			defValue sql.NullString
			pk       int
		)
		if err := rows.Scan(&cid, &name, &colType, &notNull, &defValue, &pk); err != nil {
			return false, fmt.Errorf("scan schema_migrations columns: %w", err)
		}
		if name == "checksum" {
			return true, nil
		}
	}
	if err := rows.Err(); err != nil {
		return false, fmt.Errorf("inspect schema_migrations columns: %w", err)
	}
	return false, nil
}

// AppliedSchemaVersion reads the numeric prefix of the highest migration
// recorded in database's own schema_migrations table (rather than the binary's
// embedded latest version), returning "" when no migrations are recorded.
func AppliedSchemaVersion(ctx context.Context, database *DB) (string, error) {
	exists, err := tableExists(ctx, database, "schema_migrations")
	if err != nil {
		return "", err
	}
	if !exists {
		return "", nil
	}
	var latest sql.NullString
	err = database.QueryRowContext(ctx,
		`SELECT version FROM schema_migrations WHERE version IS NOT NULL ORDER BY version DESC LIMIT 1`,
	).Scan(&latest)
	if errors.Is(err, sql.ErrNoRows) || !latest.Valid {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read applied schema version: %w", err)
	}
	version := latest.String
	if sep := strings.IndexByte(version, '_'); sep >= 0 {
		version = version[:sep]
	}
	return version, nil
}

// refuseDatabaseNewerThanBuild reads before the runner writes anything: one
// sqlite_master read, then the ledger's versions, compared with this build's
// as whole names, because numeric prefixes repeat (three 0012_*). A ledger
// that is missing or holds no row means a fresh install only beside no other
// table; every migration commits its ledger row with its own changes, so no
// Turing build leaves tables without one.
func refuseDatabaseNewerThanBuild(ctx context.Context, database *DB) error {
	var ledgers, otherTables int
	if err := database.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE name = 'schema_migrations'),
			COUNT(*) FILTER (WHERE name <> 'schema_migrations')
		FROM sqlite_master
		WHERE type = 'table' AND name NOT LIKE 'sqlite\_%' ESCAPE '\'
	`).Scan(&ledgers, &otherTables); err != nil {
		return fmt.Errorf("read schema: %w", err)
	}
	var applied []sql.NullString
	if ledgers > 0 {
		var err error
		if applied, err = appliedMigrationVersions(ctx, database); err != nil {
			return err
		}
	}
	if len(applied) == 0 {
		if otherTables == 0 {
			return nil
		}
		ledger := "no schema_migrations ledger"
		if ledgers > 0 {
			ledger = "an empty schema_migrations ledger"
		}
		return fmt.Errorf("%w: it holds tables but %s, which no Turing build leaves; %s",
			ErrDatabaseNewerThanBuild, ledger, databaseRecoveries)
	}
	known, err := knownMigrationVersions()
	if err != nil {
		return err
	}
	var unknown []string
	for _, version := range applied {
		if !version.Valid {
			unknown = append(unknown, "NULL")
			continue
		}
		if _, ok := known[version.String]; !ok {
			unknown = append(unknown, strconv.Quote(version.String))
		}
	}
	if len(unknown) > 0 {
		return fmt.Errorf("%w: a newer Turing build applied migrations this build does not have (%s); %s",
			ErrDatabaseNewerThanBuild, strings.Join(unknown, ", "), databaseRecoveries)
	}
	return nil
}

// appliedMigrationVersions reads the ledger; a NULL version, which the
// primary key admits and no build writes, stays NULL.
func appliedMigrationVersions(ctx context.Context, database *DB) ([]sql.NullString, error) {
	rows, err := database.QueryContext(ctx, `SELECT version FROM schema_migrations ORDER BY version`)
	if err != nil {
		return nil, fmt.Errorf("read schema_migrations: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var versions []sql.NullString
	for rows.Next() {
		var version sql.NullString
		if err := rows.Scan(&version); err != nil {
			return nil, fmt.Errorf("read schema_migrations: %w", err)
		}
		versions = append(versions, version)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read schema_migrations: %w", err)
	}
	return versions, nil
}

// knownMigrationVersions is every version this build embeds, read from the
// embedded schema directory so a new migration needs no edit here, plus the
// retired names below.
func knownMigrationVersions() (map[string]struct{}, error) {
	names, err := migrationNames()
	if err != nil {
		return nil, err
	}
	known := make(map[string]struct{}, len(names)+len(retiredMigrationVersions))
	for _, name := range names {
		known[strings.TrimSuffix(name, ".sql")] = struct{}{}
	}
	for version := range retiredMigrationVersions {
		known[version] = struct{}{}
	}
	return known, nil
}

// retiredMigrationVersions are the ledger names older Turing builds wrote for
// a migration this build embeds under another name, so this build knows their
// changes. The list is closed: both were written before the check existed,
// by builds whose successors promised to upgrade them. A branch migration
// renumbered before it merges now leaves its old name only in development
// databases, which the check refuses; recreate those instead of adding here.
var retiredMigrationVersions = map[string]struct{}{
	// The TypeScript orchestrator (#7) recorded file names, in the database
	// the Go orchestrator took over (#10); its 0001_initial.sql is the file
	// embedded here as 0001_initial, which the Go runner re-applies (every
	// statement is IF NOT EXISTS) under its own name.
	"0001_initial.sql": {},
	// #68's branch named its migration 0014_session_lifecycle until #67 took
	// 0014; 0015_session_lifecycle re-applies over it.
	"0014_session_lifecycle": {},
}

func recoverPendingLegacySkills(ctx context.Context, database *DB, skillsRoot string) error {
	var exists int
	if err := database.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM sqlite_master
		WHERE type = 'table' AND name = 'legacy_skill_export_recovery'
	`).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return nil
	}
	var count int
	if err := database.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM legacy_skill_export_recovery
	`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		if err := exportRecoverySkills(ctx, database, skillsRoot); err != nil {
			return err
		}
		if afterRecoverySkillsExportHook != nil {
			afterRecoverySkillsExportHook()
		}
		// There is no atomic commit boundary between this database and the
		// configured filesystem root. Nonempty recovery is therefore never
		// deleted by application code; cleanup is an offline operator action.
		return nil
	}
	_, err := database.ExecContext(ctx, `DROP TABLE legacy_skill_export_recovery`)
	return err
}

func dropEmptyLegacySkillRecovery(ctx context.Context, database *DB) error {
	var count int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM legacy_skill_export_recovery`).Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return nil
	}
	_, err := database.ExecContext(ctx, `DROP TABLE legacy_skill_export_recovery`)
	return err
}

// LatestSchemaVersion reports the numeric version prefix from the latest
// embedded migration.
func LatestSchemaVersion() (string, error) {
	names, err := migrationNames()
	if err != nil {
		return "", err
	}
	if len(names) == 0 {
		return "", fmt.Errorf("no schema migrations embedded")
	}
	version := strings.TrimSuffix(names[len(names)-1], ".sql")
	if separator := strings.IndexByte(version, '_'); separator >= 0 {
		version = version[:separator]
	}
	if version == "" {
		return "", fmt.Errorf("latest schema migration has no version")
	}
	return version, nil
}

func CurrentSchemaVersion() (string, error) {
	return LatestSchemaVersion()
}

func migrationNames() ([]string, error) {
	entries, err := migrationFS.ReadDir("schema")
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}
