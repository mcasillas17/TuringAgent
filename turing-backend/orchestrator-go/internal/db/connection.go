package db

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/mattn/go-sqlite3"
	"golang.org/x/sys/unix"
)

const (
	sqliteDriverName    = "turing_sqlite3"
	sqliteBusyTimeoutMS = 5000
)

type DB struct {
	*sql.DB
	closeHook func()
	encrypted bool
}

// Close closes the underlying SQLite connection pool and zeroes any in-memory
// encryption key owned by this handle.
func (d *DB) Close() error {
	if d == nil {
		return nil
	}
	var err error
	if d.DB != nil {
		err = d.DB.Close()
	}
	if d.closeHook != nil {
		d.closeHook()
	}
	return err
}

// Encrypted reports whether this handle was opened with a SQLCipher DEK.
func (d *DB) Encrypted() bool {
	return d != nil && d.encrypted
}

func init() {
	sql.Register(sqliteDriverName, &sqlite3.SQLiteDriver{
		ConnectHook: configureSQLiteConnection,
	})
}

func configureSQLiteConnection(connection *sqlite3.SQLiteConn) error {
	// The orchestrator runs with a read-only root filesystem. Keep SQLite sort
	// and transient b-tree storage off /tmp on every pooled connection.
	if _, err := connection.Exec(`PRAGMA temp_store = MEMORY`, nil); err != nil {
		return fmt.Errorf("configure SQLite temporary storage: %w", err)
	}
	// Explicitly pin the 5000 ms busy timeout (matching mattn/go-sqlite3's
	// current default) so a future driver change cannot silently drop it under
	// transient WAL checkpoint or external-reader lock overlap.
	if _, err := connection.Exec(fmt.Sprintf(`PRAGMA busy_timeout = %d`, sqliteBusyTimeoutMS), nil); err != nil {
		return fmt.Errorf("configure SQLite busy timeout: %w", err)
	}
	return nil
}

func Open(path string) (*DB, error) {
	return openWritable(path, true)
}

// OpenExisting opens an existing WAL-mode SQLite file without creating one if
// absent (used by online backup and export so a missing path fails cleanly
// instead of creating an empty database).
func OpenExisting(path string) (*DB, error) {
	if path == "" || path == ":memory:" {
		return nil, fmt.Errorf("existing SQLite path must be a regular file")
	}
	return openWritable(path, false)
}

func openWritable(path string, create bool) (*DB, error) {
	inMemory := path == ":memory:"
	dsn := "file::memory:?_foreign_keys=on"
	if !inMemory {
		if err := secureSQLiteFile(path, create); err != nil {
			return nil, err
		}
		dsn = fmt.Sprintf("file:%s?_foreign_keys=on&_journal_mode=WAL", escapeSQLiteURIPath(path))
	}
	database, err := sql.Open(sqliteDriverName, dsn)
	if err != nil {
		return nil, err
	}
	database.SetMaxOpenConns(1)
	if err := database.Ping(); err != nil {
		_ = database.Close()
		return nil, err
	}
	if !inMemory {
		if err := secureSQLiteArtifacts(path); err != nil {
			_ = database.Close()
			return nil, err
		}
	}
	return &DB{DB: database}, nil
}

// OpenReadOnly opens an existing standalone SQLite file in strict read-only
// mode without creating files, changing permissions, or switching journal
// modes. It works on read-only mounts (such as backup verification) and
// verifies that the target is a regular file owned by the current user with no
// group or world permissions.
func OpenReadOnly(path string) (*DB, error) {
	if path == "" || path == ":memory:" {
		return nil, fmt.Errorf("read-only SQLite path must be a regular file")
	}
	if err := verifySQLiteFileReadOnly(path); err != nil {
		return nil, err
	}
	dsn := fmt.Sprintf("file:%s?mode=ro&_foreign_keys=on", escapeSQLiteURIPath(path))
	database, err := sql.Open(sqliteDriverName, dsn)
	if err != nil {
		return nil, err
	}
	database.SetMaxOpenConns(1)
	if err := database.Ping(); err != nil {
		_ = database.Close()
		return nil, err
	}
	return &DB{DB: database}, nil
}

// openBackupDestination opens a freshly created standalone SQLite file in
// DELETE journal mode so a completed backup is a single self-contained file
// with no -wal or -shm sidecars.
func openBackupDestination(path string) (*DB, error) {
	if err := secureSQLiteFile(path, true); err != nil {
		return nil, err
	}
	dsn := fmt.Sprintf("file:%s?_foreign_keys=on&_journal_mode=DELETE", escapeSQLiteURIPath(path))
	database, err := sql.Open(sqliteDriverName, dsn)
	if err != nil {
		return nil, err
	}
	database.SetMaxOpenConns(1)
	if err := database.Ping(); err != nil {
		_ = database.Close()
		return nil, err
	}
	return &DB{DB: database}, nil
}

func escapeSQLiteURIPath(path string) string {
	replacer := strings.NewReplacer("%", "%25", "?", "%3f", "#", "%23")
	return replacer.Replace(path)
}

func verifySQLiteFileReadOnly(path string) error {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return fmt.Errorf("open SQLite file read-only: %w", err)
	}
	defer func() { _ = unix.Close(fd) }()

	var stat unix.Stat_t
	if err := unix.Fstat(fd, &stat); err != nil {
		return fmt.Errorf("inspect SQLite file: %w", err)
	}
	if stat.Mode&unix.S_IFMT != unix.S_IFREG {
		return fmt.Errorf("SQLite path must be a regular file")
	}
	if stat.Uid != uint32(os.Geteuid()) {
		return fmt.Errorf("SQLite file must be owned by the current user")
	}
	if stat.Mode&0o077 != 0 {
		return fmt.Errorf("SQLite file must not be accessible to group or other users")
	}
	return nil
}

func secureSQLiteArtifacts(path string) error {
	for _, candidate := range []string{path, path + "-journal", path + "-shm", path + "-wal"} {
		if err := secureSQLiteFile(candidate, false); err != nil && !errors.Is(err, unix.ENOENT) {
			return err
		}
	}
	return nil
}

func secureSQLiteFile(path string, create bool) error {
	flags := unix.O_RDWR | unix.O_CLOEXEC | unix.O_NOFOLLOW
	if create {
		flags |= unix.O_CREAT
	}
	fd, err := unix.Open(path, flags, 0600)
	if err != nil {
		return fmt.Errorf("open SQLite file securely: %w", err)
	}
	defer func() { _ = unix.Close(fd) }()

	var stat unix.Stat_t
	if err := unix.Fstat(fd, &stat); err != nil {
		return fmt.Errorf("inspect SQLite file: %w", err)
	}
	if stat.Mode&unix.S_IFMT != unix.S_IFREG {
		return fmt.Errorf("SQLite path must be a regular file")
	}
	if stat.Uid != uint32(os.Geteuid()) {
		return fmt.Errorf("SQLite file must be owned by the current user")
	}
	if err := unix.Fchmod(fd, 0600); err != nil {
		return fmt.Errorf("set SQLite file mode: %w", err)
	}
	return nil
}
