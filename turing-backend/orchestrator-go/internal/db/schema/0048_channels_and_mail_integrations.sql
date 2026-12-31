-- CHN-000..CHN-002 & CHN-SL-001: Service-scoped Channel Gateway ('channel-gateway'
-- audit actor attribution), exact owner-only DM bindings with sealed adapter
-- tokens, idempotent inbound event deduplication, and durable F14/F21 outbound
-- delivery ledger.

-- Widen audit_logs.actor_type to allow 'channel-gateway' so least-privilege
-- channel-gateway auth failures and gateway actions persist cleanly. Rebuilt
-- preserving rowid and every existing index (including 0031's partial index).
CREATE TABLE IF NOT EXISTS audit_logs_0048 (
  id TEXT PRIMARY KEY,
  correlation_id TEXT,
  actor_type TEXT NOT NULL CHECK (actor_type IN (
    'client','runtime','mcp','system','automation','approval-consumer',
    'internal-unknown','device','channel-gateway'
  )),
  actor_id TEXT,
  action TEXT NOT NULL,
  target TEXT,
  payload_json TEXT,
  created_at TEXT NOT NULL
);

INSERT INTO audit_logs_0048 (rowid, id, correlation_id, actor_type, actor_id, action, target, payload_json, created_at)
SELECT rowid, id, correlation_id, actor_type, actor_id, action, target, payload_json, created_at FROM audit_logs;

DROP TABLE audit_logs;

ALTER TABLE audit_logs_0048 RENAME TO audit_logs;

CREATE INDEX IF NOT EXISTS idx_audit_action ON audit_logs(action, created_at);
CREATE INDEX IF NOT EXISTS idx_audit_correlation ON audit_logs(correlation_id, created_at);
CREATE INDEX IF NOT EXISTS idx_audit_created_at ON audit_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_audit_target ON audit_logs(target);
CREATE INDEX IF NOT EXISTS idx_audit_remote_egress_blocked
  ON audit_logs(actor_id, created_at) WHERE action = 'automation.remote_egress_blocked';

-- Exact owner-only direct-message bindings (CHN-001, CHN-SL-001). Every
-- binding maps one exact (platform, workspace_id, owner_user_id, dm_channel_id)
-- tuple to one Turing chat session. Adapter tokens are sealed at rest with
-- secretbox.Sealer bound to the binding ID + token purpose and destroyed on
-- revocation. Deleting the bound conversation cascades and withdraws the
-- binding and all of its channel records.
CREATE TABLE channel_bindings (
  id TEXT PRIMARY KEY,
  platform TEXT NOT NULL CHECK (platform IN ('slack')),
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
    (status = 'active' AND revoked_at IS NULL AND app_token_ciphertext IS NOT NULL AND bot_token_ciphertext IS NOT NULL) OR
    (status = 'revoked' AND revoked_at IS NOT NULL AND app_token_ciphertext IS NULL AND bot_token_ciphertext IS NULL AND signing_secret_ciphertext IS NULL)
  )
);

CREATE UNIQUE INDEX idx_channel_bindings_active_target
  ON channel_bindings(platform, workspace_id, owner_user_id, dm_channel_id)
  WHERE status = 'active';

CREATE UNIQUE INDEX idx_channel_bindings_active_session
  ON channel_bindings(session_id)
  WHERE status = 'active';

CREATE INDEX idx_channel_bindings_status
  ON channel_bindings(status, platform, created_at);

-- Idempotent inbound event deduplication for accepted bound-owner DM events
-- only (CHN-002). Unbound senders and group chats never write here and store
-- no message content.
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

CREATE INDEX idx_channel_inbound_events_expires
  ON channel_inbound_events(expires_at);

-- Durable outbound delivery ledger (CHN-002, F14, F21).
-- One row per (binding_id, delivery_key) with monotonic generation fencing so
-- a stale attempt can never remove or overwrite a newer payload. Dropped,
-- gone, and expired records are enforced content-free at the schema layer.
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

CREATE INDEX idx_channel_deliveries_binding_seq
  ON channel_deliveries(binding_id, sequence);

CREATE INDEX idx_channel_deliveries_poll
  ON channel_deliveries(status, next_attempt_at, sequence);

CREATE INDEX idx_channel_deliveries_claim
  ON channel_deliveries(status, claim_expires_at)
  WHERE status = 'in_flight';

CREATE INDEX idx_channel_deliveries_expires
  ON channel_deliveries(expires_at);
