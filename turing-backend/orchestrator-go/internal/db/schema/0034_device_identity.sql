-- SEC-001: Non-loopback per-device cryptographic identity, pairing challenges,
-- short-lived scoped device credentials, and 'device' audit actor attribution.

-- Paired remote devices. Public keys are 32-byte Ed25519 keys; revocation is
-- permanent so a revoked keypair can never be re-paired or refreshed.
CREATE TABLE IF NOT EXISTS devices (
  id TEXT PRIMARY KEY,
  display_name TEXT NOT NULL,
  public_key BLOB NOT NULL UNIQUE CHECK (length(public_key) = 32),
  public_key_fingerprint TEXT NOT NULL UNIQUE CHECK (length(public_key_fingerprint) = 64),
  scopes_json TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('active', 'revoked')),
  created_at TEXT NOT NULL,
  last_seen_at TEXT,
  revoked_at TEXT,
  revoked_reason TEXT
);

CREATE INDEX IF NOT EXISTS idx_devices_status_created
  ON devices(status, created_at DESC, id DESC);

-- Short-lived, single-use challenges for both initial pairing (kind='pairing',
-- authenticated via SHA-256-hashed one-time pairing_code plus Ed25519 proof of
-- possession) and credential refresh/rotation (kind='refresh', bound to an
-- existing active device's registered Ed25519 public key).
CREATE TABLE IF NOT EXISTS device_pairing_challenges (
  id TEXT PRIMARY KEY,
  kind TEXT NOT NULL CHECK (kind IN ('pairing', 'refresh')),
  device_id TEXT REFERENCES devices(id) ON DELETE CASCADE,
  display_name TEXT NOT NULL DEFAULT '',
  scopes_json TEXT NOT NULL DEFAULT '[]',
  pairing_code_hash TEXT,
  challenge_nonce BLOB NOT NULL CHECK (length(challenge_nonce) = 32),
  created_at TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  consumed_at TEXT,
  consumed_by_device_id TEXT,
  failed_attempts INTEGER NOT NULL DEFAULT 0 CHECK (failed_attempts >= 0),
  CHECK (
    (kind = 'pairing' AND device_id IS NULL AND pairing_code_hash IS NOT NULL AND length(pairing_code_hash) = 64) OR
    (kind = 'refresh' AND device_id IS NOT NULL AND pairing_code_hash IS NULL)
  )
);

CREATE INDEX IF NOT EXISTS idx_device_challenges_expires
  ON device_pairing_challenges(expires_at);
CREATE INDEX IF NOT EXISTS idx_device_challenges_device
  ON device_pairing_challenges(device_id, kind, created_at DESC);

-- Scoped short-lived device bearer tokens. Raw bearer values are returned once
-- at issuance and stored here solely as their 64-char lowercase hex SHA-256
-- digest. Revoking a device revokes every active token row atomically.
CREATE TABLE IF NOT EXISTS device_tokens (
  id TEXT PRIMARY KEY,
  device_id TEXT NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  token_hash TEXT NOT NULL UNIQUE CHECK (length(token_hash) = 64),
  created_at TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  last_used_at TEXT,
  revoked_at TEXT
);

CREATE INDEX IF NOT EXISTS idx_device_tokens_device_active
  ON device_tokens(device_id, revoked_at, expires_at);
CREATE INDEX IF NOT EXISTS idx_device_tokens_expires
  ON device_tokens(expires_at);

-- Widen audit_logs.actor_type to allow 'device' so device lifecycle events
-- (device.paired, device.token.issued, device.revoked) and device-attributed
-- auth.failed records persist cleanly without violating the CHECK constraint.
-- Rebuilt preserving rowid and every index (including 0031's partial index).
CREATE TABLE IF NOT EXISTS audit_logs_0034 (
  id TEXT PRIMARY KEY,
  correlation_id TEXT,
  actor_type TEXT NOT NULL CHECK (actor_type IN ('client','runtime','mcp','system','automation','approval-consumer','internal-unknown','device')),
  actor_id TEXT,
  action TEXT NOT NULL,
  target TEXT,
  payload_json TEXT,
  created_at TEXT NOT NULL
);

INSERT INTO audit_logs_0034 (rowid, id, correlation_id, actor_type, actor_id, action, target, payload_json, created_at)
SELECT rowid, id, correlation_id, actor_type, actor_id, action, target, payload_json, created_at FROM audit_logs;

DROP TABLE audit_logs;

ALTER TABLE audit_logs_0034 RENAME TO audit_logs;

CREATE INDEX IF NOT EXISTS idx_audit_action ON audit_logs(action, created_at);
CREATE INDEX IF NOT EXISTS idx_audit_correlation ON audit_logs(correlation_id, created_at);
CREATE INDEX IF NOT EXISTS idx_audit_created_at ON audit_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_audit_target ON audit_logs(target);
CREATE INDEX IF NOT EXISTS idx_audit_remote_egress_blocked
  ON audit_logs(actor_id, created_at) WHERE action = 'automation.remote_egress_blocked';
