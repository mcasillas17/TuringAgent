package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// ErrDatabaseInvariantFailed reports that one or more database integrity or
// schema invariant checks failed. Messages carry only check names, table names,
// and counts — never row content.
var ErrDatabaseInvariantFailed = errors.New("database invariant check failed")

// InvariantCheckResult is the content-free outcome of a single check.
type InvariantCheckResult struct {
	Name       string        `json:"name"`
	Passed     bool          `json:"passed"`
	Count      int           `json:"count"`
	Detail     string        `json:"detail,omitempty"`
	DurationMS int64         `json:"duration_ms"`
	Duration   time.Duration `json:"-"`
}

// DatabaseInvariantReport is the full content-free report produced by
// VerifyDatabaseInvariants.
type DatabaseInvariantReport struct {
	SchemaVersion string                  `json:"schema_version"`
	Checksums     MigrationChecksumReport `json:"checksums"`
	Checks        []InvariantCheckResult  `json:"checks"`
	Passed        bool                    `json:"passed"`
	DurationMS    int64                   `json:"duration_ms"`
	Duration      time.Duration           `json:"-"`
}

var requiredCoreTables = []string{
	"schema_migrations",
	"settings",
	"sessions",
	"messages",
	"agent_runs",
	"jobs",
	"events",
	"memory_notes",
}

// VerifyDatabaseInvariants runs content-free read-only integrity and schema
// invariant checks against database. It never returns row values, message
// text, titles, or secrets in any error or report field.
func VerifyDatabaseInvariants(ctx context.Context, database *DB) (DatabaseInvariantReport, error) {
	started := time.Now()
	report := DatabaseInvariantReport{Passed: true}

	if schemaVersion, err := AppliedSchemaVersion(ctx, database); err == nil {
		report.SchemaVersion = schemaVersion
	}

	// 1. Migration ledger & SHA-256 checksums.
	checkStart := time.Now()
	checksums, checksumErr := VerifyMigrationChecksums(ctx, database)
	report.Checksums = checksums
	checksumCheck := InvariantCheckResult{
		Name:     "migration_checksums",
		Passed:   checksumErr == nil,
		Count:    checksums.VerifiedCount,
		Duration: time.Since(checkStart),
	}
	checksumCheck.DurationMS = checksumCheck.Duration.Milliseconds()
	if checksumErr != nil {
		checksumCheck.Detail = checksumErr.Error()
		report.Passed = false
	} else {
		checksumCheck.Detail = fmt.Sprintf("applied=%d verified=%d unrecorded=%d pending=%d",
			checksums.AppliedCount, checksums.VerifiedCount, checksums.UnrecordedCount, checksums.PendingCount)
	}
	report.Checks = append(report.Checks, checksumCheck)

	// 2. Core table presence.
	coreCheck := runCoreTablesCheck(ctx, database)
	if !coreCheck.Passed {
		report.Passed = false
	}
	report.Checks = append(report.Checks, coreCheck)

	// 3. SQLite PRAGMA integrity_check.
	integrityCheck := runSQLiteIntegrityCheck(ctx, database)
	if !integrityCheck.Passed {
		report.Passed = false
	}
	report.Checks = append(report.Checks, integrityCheck)

	// 4. SQLite PRAGMA foreign_key_check.
	fkCheck := runForeignKeyCheck(ctx, database)
	if !fkCheck.Passed {
		report.Passed = false
	}
	report.Checks = append(report.Checks, fkCheck)

	// 5. FTS5 index consistency (read-only verification of external-content sync).
	ftsCheck := runFTSConsistencyCheck(ctx, database)
	if !ftsCheck.Passed {
		report.Passed = false
	}
	report.Checks = append(report.Checks, ftsCheck)

	// 6. Cross-table ownership invariants (counts only).
	domainCheck := runDomainInvariantsCheck(ctx, database)
	if !domainCheck.Passed {
		report.Passed = false
	}
	report.Checks = append(report.Checks, domainCheck)

	report.Duration = time.Since(started)
	report.DurationMS = report.Duration.Milliseconds()

	if !report.Passed {
		if checksumErr != nil {
			return report, fmt.Errorf("%w: %w", ErrDatabaseInvariantFailed, checksumErr)
		}
		var failed []string
		for _, c := range report.Checks {
			if !c.Passed {
				failed = append(failed, fmt.Sprintf("%s (%s)", c.Name, c.Detail))
			}
		}
		return report, fmt.Errorf("%w: %s", ErrDatabaseInvariantFailed, strings.Join(failed, "; "))
	}
	return report, nil
}

func runCoreTablesCheck(ctx context.Context, database *DB) InvariantCheckResult {
	started := time.Now()
	present := make(map[string]struct{})
	rows, err := database.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table'`)
	if err != nil {
		return finishCheck("core_tables", false, 0, fmt.Sprintf("query failed: %v", err), started)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return finishCheck("core_tables", false, 0, fmt.Sprintf("scan failed: %v", err), started)
		}
		present[name] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return finishCheck("core_tables", false, 0, fmt.Sprintf("iterate failed: %v", err), started)
	}
	var missing []string
	for _, table := range requiredCoreTables {
		if _, ok := present[table]; !ok {
			missing = append(missing, table)
		}
	}
	if len(missing) > 0 {
		return finishCheck("core_tables", false, len(missing), "missing tables: "+strings.Join(missing, ", "), started)
	}
	return finishCheck("core_tables", true, len(requiredCoreTables), fmt.Sprintf("present=%d", len(requiredCoreTables)), started)
}

func runSQLiteIntegrityCheck(ctx context.Context, database *DB) InvariantCheckResult {
	started := time.Now()
	rows, err := database.QueryContext(ctx, `PRAGMA integrity_check`)
	if err != nil {
		return finishCheck("sqlite_integrity", false, 1, fmt.Sprintf("pragma failed: %v", err), started)
	}
	defer func() { _ = rows.Close() }()
	var results []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			return finishCheck("sqlite_integrity", false, 1, fmt.Sprintf("scan failed: %v", err), started)
		}
		results = append(results, line)
	}
	if err := rows.Err(); err != nil {
		return finishCheck("sqlite_integrity", false, 1, fmt.Sprintf("iterate failed: %v", err), started)
	}
	if len(results) == 1 && results[0] == "ok" {
		return finishCheck("sqlite_integrity", true, 0, "ok", started)
	}
	// Never echo PRAGMA integrity_check detail lines verbatim in case a line
	// includes indexed column values; report only the failure count.
	return finishCheck("sqlite_integrity", false, max(len(results), 1),
		fmt.Sprintf("integrity_check reported %d problem(s)", max(len(results), 1)), started)
}

func runForeignKeyCheck(ctx context.Context, database *DB) InvariantCheckResult {
	started := time.Now()
	rows, err := database.QueryContext(ctx, `PRAGMA foreign_key_check`)
	if err != nil {
		return finishCheck("foreign_keys", false, 1, fmt.Sprintf("pragma failed: %v", err), started)
	}
	defer func() { _ = rows.Close() }()
	violations := 0
	tableSet := make(map[string]struct{})
	for rows.Next() {
		var (
			table  string
			rowid  sql.NullInt64
			parent string
			fkid   int
		)
		if err := rows.Scan(&table, &rowid, &parent, &fkid); err != nil {
			return finishCheck("foreign_keys", false, 1, fmt.Sprintf("scan failed: %v", err), started)
		}
		violations++
		tableSet[table] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return finishCheck("foreign_keys", false, 1, fmt.Sprintf("iterate failed: %v", err), started)
	}
	if violations > 0 {
		tables := make([]string, 0, len(tableSet))
		for table := range tableSet {
			tables = append(tables, table)
		}
		sort.Strings(tables)
		return finishCheck("foreign_keys", false, violations,
			fmt.Sprintf("%d violation(s) in %s", violations, strings.Join(tables, ", ")), started)
	}
	return finishCheck("foreign_keys", true, 0, "0 violations", started)
}

// runFTSConsistencyCheck verifies that FTS5 external-content indexes agree
// with their backing tables without requiring a write transaction (so it works
// on read-only mounts during backup verification).
func runFTSConsistencyCheck(ctx context.Context, database *DB) InvariantCheckResult {
	started := time.Now()
	pairs := []struct {
		fts    string
		source string
	}{
		{fts: "messages_fts", source: "messages"},
		{fts: "memory_notes_fts", source: "memory_notes"},
	}
	checked := 0
	var problems []string
	for _, pair := range pairs {
		exists, err := tableExists(ctx, database, pair.fts)
		if err != nil {
			return finishCheck("fts_consistency", false, 1, fmt.Sprintf("inspect %s failed: %v", pair.fts, err), started)
		}
		if !exists {
			continue
		}
		checked++
		var srcCount, docCount int
		if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM "`+pair.source+`"`).Scan(&srcCount); err != nil {
			problems = append(problems, fmt.Sprintf("%s count error", pair.source))
			continue
		}
		// FTS5 shadow _docsize table stores exactly one row per indexed document
		// and can be queried strictly read-only.
		docsizeTable := pair.fts + "_docsize"
		docsizeExists, err := tableExists(ctx, database, docsizeTable)
		if err != nil || !docsizeExists {
			problems = append(problems, fmt.Sprintf("%s missing shadow docsize table", pair.fts))
			continue
		}
		if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM "`+docsizeTable+`"`).Scan(&docCount); err != nil {
			problems = append(problems, fmt.Sprintf("%s docsize count error", pair.fts))
			continue
		}
		if srcCount != docCount {
			problems = append(problems, fmt.Sprintf("%s count mismatch (source=%d indexed=%d)", pair.fts, srcCount, docCount))
		}
	}
	if len(problems) > 0 {
		return finishCheck("fts_consistency", false, len(problems), strings.Join(problems, "; "), started)
	}
	return finishCheck("fts_consistency", true, checked, fmt.Sprintf("checked=%d", checked), started)
}

func runDomainInvariantsCheck(ctx context.Context, database *DB) InvariantCheckResult {
	started := time.Now()
	queries := []struct {
		name  string
		table string
		query string
	}{
		{
			name:  "run_user_message_session_match",
			table: "agent_runs",
			query: `SELECT COUNT(*) FROM agent_runs r JOIN messages m ON m.id = r.user_message_id WHERE m.session_id <> r.session_id`,
		},
		{
			name:  "run_assistant_message_session_match",
			table: "agent_runs",
			query: `SELECT COUNT(*) FROM agent_runs r JOIN messages m ON m.id = r.assistant_message_id WHERE r.assistant_message_id IS NOT NULL AND m.session_id <> r.session_id`,
		},
		{
			name:  "event_run_session_match",
			table: "events",
			query: `SELECT COUNT(*) FROM events e JOIN agent_runs r ON r.id = e.run_id WHERE e.run_id IS NOT NULL AND e.session_id <> r.session_id`,
		},
		{
			name:  "delegation_child_session_kind",
			table: "delegations",
			query: `SELECT COUNT(*) FROM delegations d JOIN sessions s ON s.id = d.child_session_id WHERE s.kind <> 'delegation'`,
		},
		{
			name:  "approval_delivery_run_match",
			table: "approval_deliveries",
			query: `SELECT COUNT(*) FROM approval_deliveries d JOIN approvals a ON a.id = d.approval_id WHERE d.run_id <> a.run_id`,
		},
		{
			name:  "session_summary_anchor_session_match",
			table: "session_summaries",
			query: `SELECT COUNT(*) FROM session_summaries s JOIN messages m ON m.id = s.up_to_message_id WHERE m.session_id <> s.session_id`,
		},
		{
			name:  "session_summary_source_session_match",
			table: "session_summary_sources",
			query: `SELECT COUNT(*) FROM session_summary_sources src JOIN session_summaries s ON s.id = src.summary_id JOIN messages m ON m.id = src.message_id WHERE src.session_id <> s.session_id OR m.session_id <> s.session_id`,
		},
		{
			name:  "session_summary_source_count_match",
			table: "session_summaries",
			query: `SELECT COUNT(*) FROM session_summaries s WHERE s.source_count <> (SELECT COUNT(*) FROM session_summary_sources src WHERE src.summary_id = s.id)`,
		},
	}

	var (
		checked    int
		violations int
		failed     []string
	)
	for _, q := range queries {
		exists, err := tableExists(ctx, database, q.table)
		if err != nil {
			return finishCheck("domain_invariants", false, 1, fmt.Sprintf("inspect %s failed: %v", q.table, err), started)
		}
		if !exists {
			continue
		}
		checked++
		var count int
		if err := database.QueryRowContext(ctx, q.query).Scan(&count); err != nil {
			return finishCheck("domain_invariants", false, 1, fmt.Sprintf("%s query failed: %v", q.name, err), started)
		}
		if count > 0 {
			violations += count
			failed = append(failed, fmt.Sprintf("%s=%d", q.name, count))
		}
	}
	if violations > 0 {
		return finishCheck("domain_invariants", false, violations, strings.Join(failed, ", "), started)
	}
	return finishCheck("domain_invariants", true, checked, fmt.Sprintf("checked=%d violations=0", checked), started)
}

func tableExists(ctx context.Context, database *DB, name string) (bool, error) {
	var count int
	if err := database.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`,
		name,
	).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

// VerifyFTS5DeepIntegrity runs SQLite's built-in FTS5 external-content
// integrity check (`rank = 1`), verifying that every indexed token and
// checksum matches the backing content table — catching stale indexes even
// when row counts match. Because SQLite executes FTS5 commands via INSERT,
// this requires a writable connection and is used by check-database and
// staged restore verification.
func VerifyFTS5DeepIntegrity(ctx context.Context, database *DB) (InvariantCheckResult, error) {
	started := time.Now()
	tables := []string{"messages_fts", "memory_notes_fts"}
	checked := 0
	var failed []string
	for _, table := range tables {
		exists, err := tableExists(ctx, database, table)
		if err != nil {
			res := finishCheck("fts_deep_integrity", false, 1, fmt.Sprintf("inspect %s failed: %v", table, err), started)
			return res, fmt.Errorf("%w: %s", ErrDatabaseInvariantFailed, res.Detail)
		}
		if !exists {
			continue
		}
		checked++
		if _, err := database.ExecContext(ctx, fmt.Sprintf(`INSERT INTO "%s"("%s", rank) VALUES ('integrity-check', 1)`, table, table)); err != nil {
			failed = append(failed, table)
		}
	}
	if len(failed) > 0 {
		res := finishCheck("fts_deep_integrity", false, len(failed), "failed FTS5 integrity-check: "+strings.Join(failed, ", "), started)
		return res, fmt.Errorf("%w: %s", ErrDatabaseInvariantFailed, res.Detail)
	}
	return finishCheck("fts_deep_integrity", true, checked, fmt.Sprintf("checked=%d", checked), started), nil
}

func finishCheck(name string, passed bool, count int, detail string, started time.Time) InvariantCheckResult {
	d := time.Since(started)
	return InvariantCheckResult{
		Name:       name,
		Passed:     passed,
		Count:      count,
		Detail:     detail,
		Duration:   d,
		DurationMS: d.Milliseconds(),
	}
}
