package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	"github.com/mattn/go-sqlite3"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/backupformat"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/dbkey"
)

var (
	// ErrCipherUnavailable is returned when an encrypted open runs on a binary
	// linked against plain SQLite (where PRAGMA cipher_version returns empty).
	// This is TUR-022 gate G1's runtime kill against silent plaintext fallback.
	ErrCipherUnavailable = errors.New("database encryption unavailable: SQLCipher is not linked into this binary")

	// ErrWrongDatabaseKey is returned when SQLCipher's mandatory key probe
	// (SELECT count(*) FROM sqlite_master) fails. It never echoes key bytes.
	ErrWrongDatabaseKey = errors.New("database locked: encryption key rejected or database unreadable")
)

// OpenOptions configures plaintext or SQLCipher-encrypted database opens.
type OpenOptions struct {
	// Key, when non-nil, activates SQLCipher per-connection keying via
	// ConnectHook (never in the DSN) with EXCLUSIVE locking in the DSN so no
	// -shm wal-index file is created.
	Key *dbkey.Key
	// Create permits creating a missing file. Encrypted normal opens MUST set
	// Create=false (URI mode=rw) so a missing or locked database is never
	// overwritten with a fresh empty database (TUR-022 G5).
	Create bool
	// ReadOnly opens with URI mode=ro and skips journal-mode changes.
	ReadOnly bool
	// JournalMode is applied inside ConnectHook after keying for writable opens
	// ("WAL" by default, or "DELETE" for standalone backups).
	JournalMode string
	// IntegrationKeyHex, when non-empty, is checked against Key to enforce
	// TUR-022 key-domain separation (G3).
	IntegrationKeyHex string
}

// OpenWithOptions opens a plaintext or SQLCipher-encrypted SQLite database
// enforcing TUR-022 connection discipline.
func OpenWithOptions(path string, opts OpenOptions) (*DB, error) {
	if opts.Key == nil {
		if opts.ReadOnly {
			return OpenReadOnly(path)
		}
		if strings.EqualFold(opts.JournalMode, "DELETE") {
			return openBackupDestination(path)
		}
		return openWritable(path, opts.Create)
	}
	if !opts.Key.Valid() {
		return nil, dbkey.ErrInvalidKey
	}
	if opts.IntegrationKeyHex != "" && opts.Key.EqualsCredentialKeyHex(opts.IntegrationKeyHex) {
		return nil, dbkey.ErrKeyDomainCollision
	}

	inMemory := path == ":memory:"
	if !inMemory {
		if opts.ReadOnly {
			if err := verifySQLiteFileReadOnly(path); err != nil {
				return nil, err
			}
		} else {
			// For encrypted non-create opens, never pass O_CREAT to
			// secureSQLiteFile (G5): a missing file fails cleanly instead of
			// silently creating an empty database.
			if err := secureSQLiteFile(path, opts.Create); err != nil {
				return nil, err
			}
		}
	}

	journalMode := strings.ToUpper(strings.TrimSpace(opts.JournalMode))
	if journalMode == "" {
		journalMode = "WAL"
	}
	if journalMode != "WAL" && journalMode != "DELETE" {
		return nil, fmt.Errorf("unsupported SQLite journal mode %q", journalMode)
	}

	keyCopy, err := opts.Key.Clone()
	if err != nil {
		return nil, err
	}

	dsn := buildEncryptedDSN(path, opts.Create, opts.ReadOnly)
	connector := &keyedSQLiteConnector{
		dsn:         dsn,
		key:         keyCopy,
		readOnly:    opts.ReadOnly,
		journalMode: journalMode,
	}

	database := sql.OpenDB(connector)
	database.SetMaxOpenConns(1)
	if err := database.Ping(); err != nil {
		_ = database.Close()
		connector.Zero()
		return nil, err
	}
	if !inMemory && !opts.ReadOnly {
		if err := secureSQLiteArtifacts(path); err != nil {
			_ = database.Close()
			connector.Zero()
			return nil, err
		}
	}
	return &DB{
		DB:        database,
		closeHook: connector.Zero,
		encrypted: true,
	}, nil
}

// OpenEncryptedExisting opens an existing SQLCipher-encrypted database in
// read-write mode WITHOUT create semantics (URI mode=rw, no O_CREAT) so a
// missing or locked database can never be replaced by a fresh empty file (G5).
func OpenEncryptedExisting(path string, key *dbkey.Key) (*DB, error) {
	if path == "" || path == ":memory:" {
		return nil, fmt.Errorf("encrypted SQLite path must be a regular file")
	}
	return OpenWithOptions(path, OpenOptions{
		Key:         key,
		Create:      false,
		JournalMode: "WAL",
	})
}

// OpenEncryptedCreate creates or opens a new SQLCipher-encrypted database file
// (used strictly for migration staging and encrypted backup destinations).
func OpenEncryptedCreate(path string, key *dbkey.Key, journalMode string) (*DB, error) {
	if path == "" {
		return nil, fmt.Errorf("encrypted SQLite path is required")
	}
	if journalMode == "" {
		journalMode = "WAL"
	}
	return OpenWithOptions(path, OpenOptions{
		Key:         key,
		Create:      true,
		JournalMode: journalMode,
	})
}

// OpenReadOnlyWithKey opens an existing database read-only, applying SQLCipher
// keying when key is non-nil or plaintext read-only when key is nil.
func OpenReadOnlyWithKey(path string, key *dbkey.Key) (*DB, error) {
	if key == nil {
		return OpenReadOnly(path)
	}
	if path == "" || path == ":memory:" {
		return nil, fmt.Errorf("read-only SQLite path must be a regular file")
	}
	return OpenWithOptions(path, OpenOptions{
		Key:      key,
		ReadOnly: true,
	})
}

// buildEncryptedDSN constructs the key-free DSN required by TUR-022 connection
// discipline:
//   - Never carries key material (G3)
//   - Never sets _journal_mode in DSN (which runs before ConnectHook in mattn)
//   - Sets _locking_mode=EXCLUSIVE in DSN for writable opens so EXCLUSIVE takes
//     effect before the first WAL page access and zero -shm file is created (G2)
//   - Uses mode=rw (not rwc) for existing encrypted opens (G5)
func buildEncryptedDSN(path string, create, readOnly bool) string {
	if path == ":memory:" {
		return "file::memory:?_foreign_keys=on"
	}
	escaped := escapeSQLiteURIPath(path)
	if readOnly {
		return fmt.Sprintf("file:%s?mode=ro&_foreign_keys=on", escaped)
	}
	mode := "rw"
	if create {
		mode = "rwc"
	}
	return fmt.Sprintf("file:%s?mode=%s&_foreign_keys=on&_locking_mode=EXCLUSIVE", escaped, mode)
}

type keyedSQLiteConnector struct {
	dsn         string
	readOnly    bool
	journalMode string

	mu  sync.Mutex
	key *dbkey.Key
}

func (c *keyedSQLiteConnector) Zero() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.key != nil {
		c.key.Zero()
		c.key = nil
	}
}

func (c *keyedSQLiteConnector) Driver() driver.Driver {
	return &sqlite3.SQLiteDriver{ConnectHook: c.connectHook}
}

func (c *keyedSQLiteConnector) Connect(_ context.Context) (driver.Conn, error) {
	c.mu.Lock()
	var keyCopy *dbkey.Key
	var err error
	if c.key != nil && c.key.Valid() {
		keyCopy, err = c.key.Clone()
	} else {
		err = ErrWrongDatabaseKey
	}
	c.mu.Unlock()
	if err != nil {
		return nil, ErrWrongDatabaseKey
	}
	defer keyCopy.Zero()

	d := &sqlite3.SQLiteDriver{ConnectHook: c.connectHook}
	return openKeyedSQLiteDriverConn(d, c.dsn, keyCopy)
}

// connectHook executes TUR-022's ordered post-key verification and session
// PRAGMA sequence on every pooled connection (the raw DEK itself was applied
// via sqlite3_key inside sqlite3_open_v2 before mattn's pre-hook PRAGMAs):
//  1. PRAGMA cipher_version (kills silent plain-SQLite linking, G1)
//  2. SELECT count(*) FROM sqlite_master (deterministic wrong-key probe, G1/G5)
//  3. PRAGMA temp_store = MEMORY (prevents unencrypted temp spill, G2)
//  4. PRAGMA busy_timeout = 5000
//  5. PRAGMA journal_mode = <WAL|DELETE> (for writable connections; EXCLUSIVE
//     is already active from DSN so WAL creates no -shm file, G2)
func (c *keyedSQLiteConnector) connectHook(conn *sqlite3.SQLiteConn) error {
	// 1. Verify SQLCipher codec is actually linked in (G1).
	cipherVer, err := querySingleStringRaw(conn, `PRAGMA cipher_version`)
	if err != nil || strings.TrimSpace(cipherVer) == "" {
		return ErrCipherUnavailable
	}

	// 2. Deterministic key probe (G1/G5). Never echo raw driver error text in
	// case a future driver version includes pragma context.
	if _, err := querySingleStringRaw(conn, `SELECT count(*) FROM sqlite_master`); err != nil {
		return ErrWrongDatabaseKey
	}

	// 3. Disable file-based temporary storage (SQLCipher design requirement, G2).
	if _, err := conn.Exec(`PRAGMA temp_store = MEMORY`, nil); err != nil {
		return fmt.Errorf("configure SQLite temporary storage: %w", err)
	}

	// 4. Pin busy_timeout.
	if _, err := conn.Exec(fmt.Sprintf(`PRAGMA busy_timeout = %d`, sqliteBusyTimeoutMS), nil); err != nil {
		return fmt.Errorf("configure SQLite busy timeout: %w", err)
	}

	// 5. Set journal mode after keying (writable connections only).
	if !c.readOnly && c.journalMode != "" {
		if _, err := conn.Exec(`PRAGMA journal_mode = `+c.journalMode, nil); err != nil {
			return fmt.Errorf("configure SQLite journal mode: %w", err)
		}
	}
	return nil
}

func querySingleStringRaw(conn *sqlite3.SQLiteConn, query string) (string, error) {
	rows, err := conn.Query(query, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = rows.Close() }()
	dest := make([]driver.Value, 1)
	if err := rows.Next(dest); err != nil {
		if errors.Is(err, io.EOF) {
			return "", nil
		}
		return "", err
	}
	switch v := dest[0].(type) {
	case nil:
		return "", nil
	case string:
		return v, nil
	case []byte:
		return string(v), nil
	default:
		return fmt.Sprint(v), nil
	}
}

// CipherVersion returns SQLCipher's PRAGMA cipher_version string on database,
// or "" when linked against plain SQLite.
func CipherVersion(ctx context.Context, database *DB) (string, error) {
	if database == nil {
		return "", nil
	}
	var version sql.NullString
	err := database.QueryRowContext(ctx, `PRAGMA cipher_version`).Scan(&version)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(version.String), nil
}

// SQLCipherCompiledIn probes whether this binary is linked against SQLCipher
// (returns non-empty version string and true when SQLCipher is active).
func SQLCipherCompiledIn() (string, bool) {
	database, err := Open(":memory:")
	if err != nil {
		return "", false
	}
	defer func() { _ = database.Close() }()
	ver, err := CipherVersion(context.Background(), database)
	if err != nil || ver == "" {
		return "", false
	}
	return ver, true
}

// FileHeaderIsPlaintextSQLite reports whether path is an existing non-empty
// file starting with SQLite's 16-byte plaintext header magic.
func FileHeaderIsPlaintextSQLite(path string) (bool, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return false, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return false, fmt.Errorf("%s is not a regular file", filepathBaseSafe(path))
	}
	if info.Size() == 0 {
		return false, nil
	}
	err = backupformat.CheckPlaintextSQLiteHeader(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, backupformat.ErrEncryptedBackup) {
		return false, nil
	}
	return false, err
}

func filepathBaseSafe(path string) string {
	idx := strings.LastIndexByte(path, os.PathSeparator)
	if idx < 0 {
		return path
	}
	return path[idx+1:]
}
