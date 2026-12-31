//go:build !libsqlite3

package db

import (
	"database/sql/driver"

	"github.com/mattn/go-sqlite3"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/dbkey"
)

// openKeyedSQLiteDriverConn fails closed on non-SQLCipher builds (TUR-022 gate
// G1): plain SQLite silently ignores PRAGMA key, so encrypted opens are
// refused outright unless built with -tags libsqlite3 linked against SQLCipher.
func openKeyedSQLiteDriverConn(_ *sqlite3.SQLiteDriver, _ string, _ *dbkey.Key) (driver.Conn, error) {
	return nil, ErrCipherUnavailable
}
