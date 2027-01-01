-- CHN-WA-001 & CHN-TEAMS-001: Widen channel_bindings to support WhatsApp Cloud
-- and Microsoft Teams direct-message bindings alongside Slack and Telegram.
--
-- Credential shapes enforced at the database layer when status = 'active':
--   - slack:    app_token (xapp) + bot_token (xoxb) + optional signing_secret
--   - telegram: bot_token only (app_token NULL, signing_secret NULL)
--   - whatsapp: bot_token (Cloud API token) + signing_secret (Meta App Secret), app_token NULL
--   - teams:    app_token (Entra Client/App ID) + bot_token (Entra Client Secret), signing_secret NULL
--
-- Rebuilds channel_bindings and its FK-child tables atomically inside the
-- migration transaction while keeping PRAGMA foreign_keys = ON throughout,
-- temporarily detaching and restoring nullable FK references from reminders
-- and automations (added in 0060) and recreating the reminder delete trigger.

CREATE TABLE channel_bindings_0063 (
  id TEXT PRIMARY KEY,
  platform TEXT NOT NULL CHECK (platform IN ('slack', 'telegram', 'whatsapp', 'teams')),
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
      (platform = 'telegram' AND app_token_ciphertext IS NULL AND signing_secret_ciphertext IS NULL) OR
      (platform = 'whatsapp' AND app_token_ciphertext IS NULL AND signing_secret_ciphertext IS NOT NULL) OR
      (platform = 'teams' AND app_token_ciphertext IS NOT NULL AND signing_secret_ciphertext IS NULL)
    )) OR
    (status = 'revoked' AND revoked_at IS NOT NULL AND app_token_ciphertext IS NULL AND bot_token_ciphertext IS NULL AND signing_secret_ciphertext IS NULL)
  )
);

INSERT INTO channel_bindings_0063 (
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

CREATE TABLE reminders_chb_0063_bak AS
SELECT id, channel_binding_id
FROM reminders
WHERE channel_binding_id IS NOT NULL;

UPDATE reminders
SET channel_binding_id = NULL
WHERE channel_binding_id IS NOT NULL;

CREATE TABLE automations_chb_0063_bak AS
SELECT id, result_channel_binding_id
FROM automations
WHERE result_channel_binding_id IS NOT NULL;

UPDATE automations
SET result_channel_binding_id = NULL
WHERE result_channel_binding_id IS NOT NULL;

CREATE TABLE channel_inbound_events_0063_bak AS
SELECT binding_id, session_id, platform_event_id, run_id, message_id, created_at, expires_at
FROM channel_inbound_events;

DROP TABLE channel_inbound_events;

CREATE TABLE channel_deliveries_0063_bak AS
SELECT
  id, binding_id, session_id, run_id, delivery_key, subject_id, reason,
  state_version, generation, sequence, status, payload_text, is_pointer_only,
  attempt_count, max_attempts, next_attempt_at, last_attempt_at,
  claim_token, claim_expires_at, platform_message_id, terminal_reason_code,
  created_at, updated_at, expires_at
FROM channel_deliveries;

DROP TABLE channel_deliveries;

DROP TRIGGER IF EXISTS reminders_surface_missed_on_binding_delete;

DROP TABLE channel_bindings;

ALTER TABLE channel_bindings_0063 RENAME TO channel_bindings;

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
FROM channel_inbound_events_0063_bak;

DROP TABLE channel_inbound_events_0063_bak;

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
FROM channel_deliveries_0063_bak;

DROP TABLE channel_deliveries_0063_bak;

CREATE INDEX idx_channel_deliveries_binding_seq
  ON channel_deliveries(binding_id, sequence);

CREATE INDEX idx_channel_deliveries_poll
  ON channel_deliveries(status, next_attempt_at, sequence);

CREATE INDEX idx_channel_deliveries_claim
  ON channel_deliveries(status, claim_expires_at)
  WHERE status = 'in_flight';

CREATE INDEX idx_channel_deliveries_expires
  ON channel_deliveries(expires_at);

UPDATE reminders
SET channel_binding_id = (
  SELECT channel_binding_id
  FROM reminders_chb_0063_bak
  WHERE reminders_chb_0063_bak.id = reminders.id
)
WHERE id IN (SELECT id FROM reminders_chb_0063_bak);

DROP TABLE reminders_chb_0063_bak;

UPDATE automations
SET result_channel_binding_id = (
  SELECT result_channel_binding_id
  FROM automations_chb_0063_bak
  WHERE automations_chb_0063_bak.id = automations.id
)
WHERE id IN (SELECT id FROM automations_chb_0063_bak);

DROP TABLE automations_chb_0063_bak;

CREATE TRIGGER IF NOT EXISTS reminders_surface_missed_on_binding_delete
BEFORE DELETE ON channel_bindings
BEGIN
  UPDATE reminders
  SET status = 'due',
      delivery_status = 'missed',
      delivery_reason_code = 'channel_binding_deleted',
      updated_at = strftime('%Y-%m-%dT%H:%M:%f000000Z', 'now')
  WHERE channel_binding_id = OLD.id
    AND status = 'delivered'
    AND delivery_status IN ('queued', 'pending');
END;
