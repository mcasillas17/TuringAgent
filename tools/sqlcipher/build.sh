#!/usr/bin/env bash
set -euo pipefail

# Pinned SQLCipher build for TUR-022 (mattn/go-sqlite3 -tags libsqlite3).
# Builds SQLCipher from source with FTS5 and memory temp-store compiled in,
# verifies the archive SHA-256 strictly, and installs sqlite3.h + libsqlite3
# into PREFIX so mattn/go-sqlite3 links deterministically against SQLCipher.
SQLCIPHER_VERSION="4.22.0"
SQLCIPHER_SHA256="da37fa00352b7f95fbea49edbe564bceb6279ba780fe011caf6c3bf4d9807089"
SQLCIPHER_URL="https://github.com/sqlcipher/sqlcipher/archive/refs/tags/v${SQLCIPHER_VERSION}.tar.gz"

PREFIX="${1:-/usr/local}"
WORK_DIR="$(mktemp -d)"
trap 'rm -rf "$WORK_DIR"' EXIT

TARBALL="${SQLCIPHER_TARBALL:-$WORK_DIR/sqlcipher-v${SQLCIPHER_VERSION}.tar.gz}"
if [ ! -f "$TARBALL" ]; then
  curl -fsSL "$SQLCIPHER_URL" -o "$TARBALL"
fi

if command -v sha256sum >/dev/null 2>&1; then
  ACTUAL_SHA256="$(sha256sum "$TARBALL" | awk '{print $1}')"
elif command -v shasum >/dev/null 2>&1; then
  ACTUAL_SHA256="$(shasum -a 256 "$TARBALL" | awk '{print $1}')"
else
  echo "error: neither sha256sum nor shasum found" >&2
  exit 1
fi

if [ "$ACTUAL_SHA256" != "$SQLCIPHER_SHA256" ]; then
  echo "error: SQLCipher v${SQLCIPHER_VERSION} SHA-256 mismatch: got ${ACTUAL_SHA256}, want ${SQLCIPHER_SHA256}" >&2
  exit 1
fi

tar -xzf "$TARBALL" -C "$WORK_DIR"
SRC_DIR="$WORK_DIR/sqlcipher-${SQLCIPHER_VERSION}"
cd "$SRC_DIR"

COMMON_CFLAGS="-DSQLITE_HAS_CODEC -DSQLITE_TEMP_STORE=2 -DSQLITE_ENABLE_FTS5 -DSQLITE_EXTRA_INIT=sqlcipher_extra_init -DSQLITE_EXTRA_SHUTDOWN=sqlcipher_extra_shutdown -O2"
OS_NAME="$(uname -s)"
if [ "$OS_NAME" = "Darwin" ]; then
  COMMON_CFLAGS="${COMMON_CFLAGS} -DSQLCIPHER_CRYPTO_CC"
  EXTRA_LDFLAGS="-framework Security -framework Foundation"
  JOBS="$(sysctl -n hw.ncpu 2>/dev/null || echo 4)"
else
  COMMON_CFLAGS="${COMMON_CFLAGS} -DSQLCIPHER_CRYPTO_OPENSSL"
  EXTRA_LDFLAGS="-lcrypto"
  JOBS="$(nproc 2>/dev/null || echo 4)"
fi

./configure \
  --prefix="$PREFIX" \
  --with-tempstore=yes \
  --fts5 \
  --disable-tcl \
  CFLAGS="$COMMON_CFLAGS" \
  LDFLAGS="$EXTRA_LDFLAGS"

make -j"$JOBS"
make install

# SQLCipher 4.x installs headers/libraries under sqlcipher or sqlite3 names
# depending on platform/autosetup version. Map them onto the sqlite3 names
# mattn/go-sqlite3's libsqlite3 build tag hardcodes (-lsqlite3, #include <sqlite3.h>).
mkdir -p "$PREFIX/include" "$PREFIX/lib"
if [ -f "$PREFIX/include/sqlcipher/sqlite3.h" ]; then
  cp -f "$PREFIX/include/sqlcipher/sqlite3.h" "$PREFIX/include/sqlite3.h"
fi
if [ -f "$PREFIX/include/sqlcipher/sqlite3ext.h" ]; then
  cp -f "$PREFIX/include/sqlcipher/sqlite3ext.h" "$PREFIX/include/sqlite3ext.h"
fi

if [ "$OS_NAME" = "Darwin" ]; then
  if [ -f "$PREFIX/lib/libsqlcipher.dylib" ] && [ ! -f "$PREFIX/lib/libsqlite3.dylib" ]; then
    cp -f "$PREFIX/lib/libsqlcipher.dylib" "$PREFIX/lib/libsqlite3.dylib"
  fi
  if [ -f "$PREFIX/lib/libsqlite3.dylib" ]; then
    install_name_tool -id "$PREFIX/lib/libsqlite3.dylib" "$PREFIX/lib/libsqlite3.dylib"
  fi
  if [ -f "$PREFIX/lib/libsqlcipher.a" ] && [ ! -f "$PREFIX/lib/libsqlite3.a" ]; then
    cp -f "$PREFIX/lib/libsqlcipher.a" "$PREFIX/lib/libsqlite3.a"
  fi
else
  if [ -f "$PREFIX/lib/libsqlcipher.so.0" ] && [ ! -f "$PREFIX/lib/libsqlite3.so.0" ]; then
    cp -f "$PREFIX/lib/libsqlcipher.so.0" "$PREFIX/lib/libsqlite3.so.0"
    ln -sf libsqlite3.so.0 "$PREFIX/lib/libsqlite3.so"
  elif [ -f "$PREFIX/lib/libsqlcipher.so" ] && [ ! -f "$PREFIX/lib/libsqlite3.so" ]; then
    cp -f "$PREFIX/lib/libsqlcipher.so" "$PREFIX/lib/libsqlite3.so"
  fi
  if [ -f "$PREFIX/lib/libsqlcipher.a" ] && [ ! -f "$PREFIX/lib/libsqlite3.a" ]; then
    cp -f "$PREFIX/lib/libsqlcipher.a" "$PREFIX/lib/libsqlite3.a"
  fi
fi

# Prove the installed CLI binary speaks SQLCipher + FTS5 + memory temp store.
CLI_BIN="$PREFIX/bin/sqlcipher"
if [ ! -x "$CLI_BIN" ]; then
  CLI_BIN="$PREFIX/bin/sqlite3"
fi
PROBE_OUT="$(LD_LIBRARY_PATH="$PREFIX/lib:${LD_LIBRARY_PATH:-}" DYLD_LIBRARY_PATH="$PREFIX/lib:${DYLD_LIBRARY_PATH:-}" \
  "$CLI_BIN" :memory: \
  "PRAGMA cipher_version; CREATE VIRTUAL TABLE _probe USING fts5(x); INSERT INTO _probe VALUES ('ok'); SELECT x FROM _probe WHERE _probe MATCH 'ok';")"
echo "$PROBE_OUT"
if ! printf '%s\n' "$PROBE_OUT" | grep -q "$SQLCIPHER_VERSION"; then
  echo "error: SQLCipher probe did not report version ${SQLCIPHER_VERSION}" >&2
  exit 1
fi
if ! printf '%s\n' "$PROBE_OUT" | grep -qx "ok"; then
  echo "error: SQLCipher FTS5 probe failed" >&2
  exit 1
fi
