//go:build libsqlite3

package db

/*
#cgo CFLAGS: -DSQLITE_HAS_CODEC
#include <pthread.h>
#include <sqlite3.h>
#include <stddef.h>
#include <stdint.h>
#include <string.h>

extern int sqlite3_key(sqlite3 *db, const void *pKey, int nKey);

static pthread_mutex_t turing_key_mu = PTHREAD_MUTEX_INITIALIZER;
static int turing_key_armed = 0;
static pthread_t turing_key_thread;
static unsigned char turing_key_spec[67]; // x'<64 lowercase hex>'

static void turing_zero_bytes(volatile unsigned char *p, size_t n) {
	while (n--) {
		*p++ = 0;
	}
}

static int turing_sqlcipher_auto_key(
	sqlite3 *db,
	char **pzErrMsg,
	const sqlite3_api_routines *pApi
) {
	(void)pzErrMsg;
	(void)pApi;
	unsigned char local_spec[67];
	int apply = 0;

	pthread_mutex_lock(&turing_key_mu);
	if (turing_key_armed && pthread_equal(pthread_self(), turing_key_thread)) {
		memcpy(local_spec, turing_key_spec, sizeof(local_spec));
		turing_zero_bytes(turing_key_spec, sizeof(turing_key_spec));
		turing_key_armed = 0;
		apply = 1;
	}
	pthread_mutex_unlock(&turing_key_mu);

	if (apply) {
		int rc = sqlite3_key(db, local_spec, (int)sizeof(local_spec));
		turing_zero_bytes(local_spec, sizeof(local_spec));
		if (rc != SQLITE_OK) {
			return rc;
		}
	}
	return SQLITE_OK;
}

static int turing_register_auto_key_extension(void) {
	return sqlite3_auto_extension((void (*)(void))turing_sqlcipher_auto_key);
}

static void turing_arm_thread_key(const unsigned char *spec, int len) {
	if (len != (int)sizeof(turing_key_spec)) {
		return;
	}
	pthread_mutex_lock(&turing_key_mu);
	memcpy(turing_key_spec, spec, sizeof(turing_key_spec));
	turing_key_thread = pthread_self();
	turing_key_armed = 1;
	pthread_mutex_unlock(&turing_key_mu);
}

static void turing_disarm_thread_key(void) {
	pthread_mutex_lock(&turing_key_mu);
	if (turing_key_armed && pthread_equal(pthread_self(), turing_key_thread)) {
		turing_zero_bytes(turing_key_spec, sizeof(turing_key_spec));
		turing_key_armed = 0;
	}
	pthread_mutex_unlock(&turing_key_mu);
}
*/
import "C"

import (
	"database/sql/driver"
	"errors"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"github.com/mattn/go-sqlite3"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/dbkey"
)

var (
	autoKeyRegisterOnce sync.Once
	autoKeyRegisterErr  error
	autoKeyOpenMu       sync.Mutex
)

func ensureAutoKeyRegistered() error {
	autoKeyRegisterOnce.Do(func() {
		if rc := C.turing_register_auto_key_extension(); rc != C.SQLITE_OK {
			autoKeyRegisterErr = ErrCipherUnavailable
		}
	})
	return autoKeyRegisterErr
}

// openKeyedSQLiteDriverConn keys the SQLCipher handle inside sqlite3_open_v2
// via a thread-scoped sqlite3_auto_extension before mattn/go-sqlite3 executes
// its pre-ConnectHook PRAGMAs (including PRAGMA synchronous = NORMAL, which
// reads page 1 on existing databases). Key material never enters the DSN,
// environment, or any Go SQL string, and every transient buffer is wiped via
// a volatile byte zero pass immediately upon consumption or error.
func openKeyedSQLiteDriverConn(d *sqlite3.SQLiteDriver, dsn string, key *dbkey.Key) (driver.Conn, error) {
	if !key.Valid() {
		return nil, ErrWrongDatabaseKey
	}
	if err := ensureAutoKeyRegistered(); err != nil {
		return nil, err
	}
	hexBuf, err := key.HexBytes()
	if err != nil {
		return nil, ErrWrongDatabaseKey
	}
	defer dbkey.ZeroBytes(hexBuf)

	spec := make([]byte, 0, 67)
	spec = append(spec, 'x', '\'')
	spec = append(spec, hexBuf...)
	spec = append(spec, '\'')
	defer dbkey.ZeroBytes(spec)

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	autoKeyOpenMu.Lock()
	defer autoKeyOpenMu.Unlock()

	C.turing_arm_thread_key((*C.uchar)(unsafe.Pointer(&spec[0])), C.int(len(spec)))
	defer C.turing_disarm_thread_key()

	conn, err := d.Open(dsn)
	if err != nil {
		if errors.Is(err, ErrCipherUnavailable) {
			return nil, ErrCipherUnavailable
		}
		var sqliteErr sqlite3.Error
		if errors.As(err, &sqliteErr) && (sqliteErr.Code == sqlite3.ErrNotADB || sqliteErr.Code == sqlite3.ErrAuth) {
			return nil, ErrWrongDatabaseKey
		}
		if strings.Contains(strings.ToLower(err.Error()), "file is not a database") {
			return nil, ErrWrongDatabaseKey
		}
		return nil, err
	}
	return conn, nil
}
