-- CHN-TG-001: Widen channel_bindings to support Telegram direct-message
-- long-polling bindings alongside Slack Socket Mode bindings.
--
-- Telegram Bot API uses a single sealed bot token (no separate Socket Mode
-- app token or webhook signing secret). Rebuilds channel_bindings and its
-- two FK-child tables atomically inside the migration transaction while
-- keeping PRAGMA foreign_keys = ON throughout.

CREATE TABLE channel_bindings_0054 (
  id TEXT PRIMARY KEY,
  platform TEXT NOT NULL CHECK (platform IN ('slack', 'telegram')),
  display_name TEXT NOT NULL,
  workspace_id TEXT NOT NULL CHECK (length(workspace_id) > 0),
  owner_user_id TEXT NOT NULL CHECK (length(owner_user_id) > 0),
  dm_channel_id TEXT NOT NULL CHECK (length(dm_channel_id) > 0),
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  app_token_ciphertext BLOB,
  app_token_hint TEXT NOT NULL DEFAULT '',
  bot_token_ciphertext BLOB,
  bot_token_hint TEXT NOT NULL DEFAULT '',
  signing_secret_ciphertext BLOB,
  signing_secret_hint TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL CHECK (status IN ('active', 'revoked')),
  allow_pointer_fallback INTEGER NOT NULL DEFAULT 1 CHECK (allow_pointer_fallback IN (0, 1)),
  scope_snapshot_json TEXT NOT NULL
    CHECK (json_valid(scope_snapshot_json) AND json_type(scope_snapshot_json) = 'object'),
  consent_granted_at TEXT NOT NULL,
  revoked_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  CHECK (
    (status = 'active' AND revoked_at IS NULL AND bot_token_ciphertext IS NOT NULL AND (
      (platform = 'slack' AND app_token_ciphertext IS NOT NULL) OR
      (platform = 'telegram' AND app_token_ciphertext IS NULL AND signing_secret_ciphertext IS NULL)
    )) OR
    (status = 'revoked' AND revoked_at IS NOT NULL AND app_token_ciphertext IS NULL AND bot_token_ciphertext IS NULL AND signing_secret_ciphertext IS NULL)
  )
);

INSERT INTO channel_bindings_0054 (
  id, platform, display_name, workspace_id, owner_user_id, dm_channel_id, session_id,
  app_token_ciphertext, app_token_hint, bot_token_ciphertext, bot_token_hint,
  signing_secret_ciphertext, signing_secret_hint, status, allow_pointer_fallback,
  scope_snapshot_json, consent_granted_at, revoked_at, created_at, updated_at
)
SELECT
  id, platform, display_name, workspace_id, owner_user_id, dm_channel_id, session_id,
  app_token_ciphertext, app_token_hint, bot_token_ciphertext, bot_token_hint,
  signing_secret_ciphertext, signing_secret_hint, status, allow_pointer_fallback,
  scope_snapshot_json, consent_granted_at, revoked_at, created_at, updated_at
FROM channel_bindings;

CREATE TABLE channel_inbound_events_0054_bak AS
SELECT binding_id, session_id, platform_event_id, run_id, message_id, created_at, expires_at
FROM channel_inbound_events;

DROP TABLE channel_inbound_events;

CREATE TABLE channel_deliveries_0054_bak AS
SELECT
  id, binding_id, session_id, run_id, delivery_key, subject_id, reason,
  state_version, generation, sequence, status, payload_text, is_pointer_only,
  attempt_count, max_attempts, next_attempt_at, last_attempt_at,
  claim_token, claim_expires_at, platform_message_id, terminal_reason_code,
  created_at, updated_at, expires_at
FROM channel_deliveries;

DROP TABLE channel_deliveries;

DROP TABLE channel_bindings;

ALTER TABLE channel_bindings_0054 RENAME TO channel_bindings;

CREATE UNIQUE INDEX idx_channel_bindings_active_target
  ON channel_bindings(platform, workspace_id, owner_user_id, dm_channel_id)
  WHERE status = 'active';

CREATE UNIQUE INDEX idx_channel_bindings_active_session
  ON channel_bindings(session_id)
  WHERE status = 'active';

CREATE INDEX idx_channel_bindings_status
  ON channel_bindings(status, platform, created_at);

CREATE TABLE channel_inbound_events (
  binding_id TEXT NOT NULL REFERENCES channel_bindings(id) ON DELETE CASCADE,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  platform_event_id TEXT NOT NULL CHECK (length(platform_event_id) > 0),
  run_id TEXT NOT NULL,
  message_id TEXT NOT NULL,
  created_at TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  PRIMARY KEY (binding_id, platform_event_id)
);

INSERT INTO channel_inbound_events (
  binding_id, session_id, platform_event_id, run_id, message_id, created_at, expires_at
)
SELECT binding_id, session_id, platform_event_id, run_id, message_id, created_at, expires_at
FROM channel_inbound_events_0054_bak;

DROP TABLE channel_inbound_events_0054_bak;

CREATE INDEX idx_channel_inbound_events_expires
  ON channel_inbound_events(expires_at);

CREATE TABLE channel_deliveries (
  id TEXT PRIMARY KEY,
  binding_id TEXT NOT NULL REFERENCES channel_bindings(id) ON DELETE CASCADE,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  run_id TEXT,
  delivery_key TEXT NOT NULL CHECK (length(delivery_key) > 0),
  subject_id TEXT NOT NULL CHECK (length(subject_id) > 0),
  reason TEXT NOT NULL CHECK (reason IN (
    'turn_reply',
    'usable_result',
    'actionable_obligation',
    'due_reminder',
    'requested_status'
  )),
  state_version INTEGER NOT NULL DEFAULT 1 CHECK (state_version >= 1),
  generation INTEGER NOT NULL DEFAULT 1 CHECK (generation >= 1),
  sequence INTEGER NOT NULL CHECK (sequence >= 1),
  status TEXT NOT NULL CHECK (status IN (
    'queued',
    'in_flight',
    'sent',
    'deferred',
    'dropped',
    'gone',
    'uncertain',
    'expired'
  )),
  payload_text TEXT NOT NULL DEFAULT '',
  is_pointer_only INTEGER NOT NULL DEFAULT 0 CHECK (is_pointer_only IN (0, 1)),
  attempt_count INTEGER NOT NULL DEFAULT 0 CHECK (attempt_count >= 0),
  max_attempts INTEGER NOT NULL DEFAULT 3 CHECK (max_attempts >= 1),
  next_attempt_at TEXT NOT NULL,
  last_attempt_at TEXT,
  claim_token TEXT,
  claim_expires_at TEXT,
  platform_message_id TEXT NOT NULL DEFAULT '',
  terminal_reason_code TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  UNIQUE (binding_id, delivery_key),
  CHECK (
    (status IN ('dropped', 'gone', 'expired') AND payload_text = '') OR
    status NOT IN ('dropped', 'gone', 'expired')
  )
);

INSERT INTO channel_deliveries (
  id, binding_id, session_id, run_id, delivery_key, subject_id, reason,
  state_version, generation, sequence, status, payload_text, is_pointer_only,
  attempt_count, max_attempts, next_attempt_at, last_attempt_at,
  claim_token, claim_expires_at, platform_message_id, terminal_reason_code,
  created_at, updated_at, expires_at
)
SELECT
  id, binding_id, session_id, run_id, delivery_key, subject_id, reason,
  state_version, generation, sequence, status, payload_text, is_pointer_only,
  attempt_count, max_attempts, next_attempt_at, last_attempt_at,
  claim_token, claim_expires_at, platform_message_id, terminal_reason_code,
  created_at, updated_at, expires_at
FROM channel_deliveries_0054_bak;

DROP TABLE channel_deliveries_0054_bak;

CREATE INDEX idx_channel_deliveries_binding_seq
  ON channel_deliveries(binding_id, sequence);

CREATE INDEX idx_channel_deliveries_poll
  ON channel_deliveries(status, next_attempt_at, sequence);

CREATE INDEX idx_channel_deliveries_claim
  ON channel_deliveries(status, claim_expires_at)
  WHERE status = 'in_flight';

CREATE INDEX idx_channel_deliveries_expires
  ON channel_deliveries(expires_at);
