-- INT-002, CON-003, CON-004, INT-004, INT-005:
--   * User-owned OAuth 2.0/2.1 client registrations and PKCE S256 authorization
--     sessions (no Turing-operated multi-tenant credential broker).
--   * Shared connector lifecycle metadata (trust_class='untrusted', sync
--     cursor & generation fencing, frozen scope snapshots, provider revoke
--     limits, and source-deletion propagation).
--   * Reversible local Markdown/JSON imports into inert memory inbox
--     candidates with SHA-256 content hashing, idempotency, preview-before-
--     commit, and full rollback removing every derived projection.

CREATE TABLE oauth_client_registrations (
  id TEXT PRIMARY KEY,
  provider TEXT NOT NULL CHECK (provider IN (
    'google_workspace',
    'microsoft_365',
    'slack',
    'notion',
    'caldav'
  )),
  display_name TEXT NOT NULL CHECK (length(display_name) > 0),
  client_id TEXT NOT NULL CHECK (length(client_id) > 0),
  -- Optional sealed client secret for confidential OAuth clients (AES-256-GCM
  -- bound to id || ':client_secret'). NULL for PKCE-only public clients and
  -- always destroyed (NULL) on revocation.
  client_secret_ciphertext BLOB,
  client_secret_hint TEXT NOT NULL DEFAULT '',
  auth_url TEXT NOT NULL CHECK (length(auth_url) > 0),
  token_url TEXT NOT NULL CHECK (length(token_url) > 0),
  revoke_url TEXT NOT NULL DEFAULT '',
  redirect_uri TEXT NOT NULL CHECK (length(redirect_uri) > 0),
  scopes_json TEXT NOT NULL
    CHECK (json_valid(scopes_json) AND json_type(scopes_json) = 'array'),
  status TEXT NOT NULL CHECK (status IN ('active', 'revoked')),
  provider_revoke_limit TEXT NOT NULL DEFAULT '',
  revoked_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  CHECK (
    (status = 'active' AND revoked_at IS NULL) OR
    (status = 'revoked' AND revoked_at IS NOT NULL AND client_secret_ciphertext IS NULL AND client_secret_hint = '')
  )
);

CREATE UNIQUE INDEX idx_oauth_client_registrations_active_name
  ON oauth_client_registrations (display_name COLLATE NOCASE)
  WHERE status = 'active';

CREATE INDEX idx_oauth_client_registrations_provider_status
  ON oauth_client_registrations (provider, status, created_at);

-- Ephemeral PKCE S256 + CSRF state/nonce authorization sessions (INT-002).
-- Only SHA-256 hashes of state/nonce and sealed PKCE verifiers are stored.
CREATE TABLE oauth_auth_sessions (
  id TEXT PRIMARY KEY,
  registration_id TEXT NOT NULL REFERENCES oauth_client_registrations(id) ON DELETE CASCADE,
  provider TEXT NOT NULL,
  connection_id TEXT REFERENCES integration_connections(id) ON DELETE CASCADE,
  state_hash TEXT NOT NULL UNIQUE CHECK (length(state_hash) = 64),
  nonce_hash TEXT NOT NULL CHECK (length(nonce_hash) = 64),
  pkce_verifier_ciphertext BLOB NOT NULL,
  redirect_uri TEXT NOT NULL CHECK (length(redirect_uri) > 0),
  requested_scopes_json TEXT NOT NULL
    CHECK (json_valid(requested_scopes_json) AND json_type(requested_scopes_json) = 'array'),
  display_name TEXT NOT NULL DEFAULT '',
  account_label TEXT NOT NULL DEFAULT '',
  endpoint TEXT NOT NULL DEFAULT '',
  consent_acknowledged INTEGER NOT NULL CHECK (consent_acknowledged IN (0, 1)),
  status TEXT NOT NULL CHECK (status IN ('pending', 'completed', 'expired', 'cancelled')),
  expires_at TEXT NOT NULL,
  completed_at TEXT,
  created_at TEXT NOT NULL,
  CHECK (
    (status = 'pending' AND completed_at IS NULL) OR
    (status <> 'pending' AND completed_at IS NOT NULL)
  )
);

CREATE INDEX idx_oauth_auth_sessions_status_expires
  ON oauth_auth_sessions (status, expires_at);

-- Unified connector lifecycle companion table (CON-004), keyed 1:1 to
-- integration_connections with ON DELETE CASCADE so existing queries and
-- legacy credential views on integration_connections remain untouched.
CREATE TABLE connector_lifecycles (
  connection_id TEXT PRIMARY KEY NOT NULL REFERENCES integration_connections(id) ON DELETE CASCADE,
  provider TEXT NOT NULL CHECK (length(provider) > 0),
  oauth_registration_id TEXT REFERENCES oauth_client_registrations(id) ON DELETE SET NULL,
  trust_class TEXT NOT NULL DEFAULT 'untrusted' CHECK (trust_class = 'untrusted'),
  sync_cursor TEXT NOT NULL DEFAULT '',
  sync_generation INTEGER NOT NULL DEFAULT 1 CHECK (sync_generation >= 1),
  sync_state TEXT NOT NULL DEFAULT 'idle'
    CHECK (sync_state IN ('idle', 'syncing', 'paused', 'revoked', 'error')),
  scope_snapshot_json TEXT NOT NULL DEFAULT '[]'
    CHECK (json_valid(scope_snapshot_json) AND json_type(scope_snapshot_json) = 'array'),
  provider_revoke_limit TEXT NOT NULL DEFAULT '',
  last_error_code TEXT NOT NULL DEFAULT '',
  last_synced_at TEXT,
  last_rotated_at TEXT,
  revoked_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  CHECK (
    (sync_state = 'revoked' AND revoked_at IS NOT NULL) OR
    (sync_state <> 'revoked' AND revoked_at IS NULL)
  )
);

CREATE INDEX idx_connector_lifecycles_state
  ON connector_lifecycles (sync_state, provider);

-- Backfill unified lifecycle rows for every pre-existing connection so
-- credential rotation, scope-widening guards, and sync fencing never hit a
-- missing row on upgraded databases (CON-004).
INSERT OR IGNORE INTO connector_lifecycles (
  connection_id, provider, oauth_registration_id, trust_class,
  sync_cursor, sync_generation, sync_state, scope_snapshot_json,
  provider_revoke_limit, last_error_code, last_synced_at, last_rotated_at,
  revoked_at, created_at, updated_at
)
SELECT
  id,
  provider,
  NULL,
  'untrusted',
  '',
  1,
  CASE WHEN status = 'revoked' THEN 'revoked' ELSE 'idle' END,
  granted_scopes_json,
  '',
  '',
  NULL,
  NULL,
  CASE WHEN status = 'revoked' THEN COALESCE(revoked_at, updated_at) ELSE NULL END,
  created_at,
  updated_at
FROM integration_connections;

-- Tracks external items observed through a connector so source deletion or
-- connector revocation propagates cleanly to derived inbox candidates and
-- provenance without ever self-promoting into profile, beliefs, or policy.
CREATE TABLE connector_source_items (
  id TEXT PRIMARY KEY,
  connection_id TEXT NOT NULL REFERENCES integration_connections(id) ON DELETE CASCADE,
  external_item_id TEXT NOT NULL CHECK (length(external_item_id) > 0),
  content_hash TEXT NOT NULL CHECK (length(content_hash) > 0),
  etag TEXT NOT NULL DEFAULT '',
  trust_class TEXT NOT NULL DEFAULT 'untrusted' CHECK (trust_class = 'untrusted'),
  status TEXT NOT NULL CHECK (status IN ('active', 'source_deleted', 'revoked')),
  inbox_path TEXT NOT NULL DEFAULT '',
  inbox_content_hash TEXT NOT NULL DEFAULT '',
  candidate_id TEXT REFERENCES memory_candidates(id) ON DELETE SET NULL,
  note_id TEXT REFERENCES memory_notes(id) ON DELETE SET NULL,
  sync_cursor TEXT NOT NULL DEFAULT '',
  observed_at TEXT NOT NULL,
  deleted_at TEXT,
  updated_at TEXT NOT NULL,
  UNIQUE (connection_id, external_item_id)
);

CREATE INDEX idx_connector_source_items_connection_status
  ON connector_source_items (connection_id, status);

-- Reversible local Markdown/JSON imports into inert memory candidates (CON-003).
CREATE TABLE local_memory_imports (
  id TEXT PRIMARY KEY,
  source_identity TEXT NOT NULL CHECK (length(source_identity) > 0),
  format TEXT NOT NULL CHECK (format IN ('markdown', 'json')),
  payload_sha256 TEXT NOT NULL CHECK (length(payload_sha256) = 64),
  status TEXT NOT NULL CHECK (status IN ('committed', 'rolled_back')),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  rolled_back_at TEXT,
  CHECK (
    (status = 'committed' AND rolled_back_at IS NULL) OR
    (status = 'rolled_back' AND rolled_back_at IS NOT NULL)
  )
);

CREATE UNIQUE INDEX idx_local_memory_imports_active_source_hash
  ON local_memory_imports (source_identity, payload_sha256)
  WHERE status = 'committed';

CREATE INDEX idx_local_memory_imports_created
  ON local_memory_imports (created_at DESC, id);

CREATE TABLE local_memory_import_items (
  id TEXT PRIMARY KEY,
  import_id TEXT NOT NULL REFERENCES local_memory_imports(id) ON DELETE CASCADE,
  source_identity TEXT NOT NULL CHECK (length(source_identity) > 0),
  item_key TEXT NOT NULL CHECK (length(item_key) > 0),
  -- Scrubbed to '' on rollback so no imported text survives in SQLite. Body
  -- prose lives exclusively in the vault Markdown file and is never stored here.
  title TEXT NOT NULL,
  content_hash TEXT NOT NULL CHECK (length(content_hash) = 64),
  inbox_path TEXT NOT NULL,
  inbox_file_hash TEXT NOT NULL DEFAULT '',
  note_id TEXT NOT NULL CHECK (length(note_id) > 0),
  promoted_note_id TEXT REFERENCES memory_notes(id) ON DELETE SET NULL,
  status TEXT NOT NULL CHECK (status IN ('pending', 'promoted', 'rejected', 'rolled_back')),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  CHECK (
    (status = 'rolled_back' AND title = '' AND inbox_path = '' AND inbox_file_hash = '' AND promoted_note_id IS NULL) OR
    status <> 'rolled_back'
  )
);

CREATE UNIQUE INDEX idx_local_memory_import_items_active_hash
  ON local_memory_import_items (source_identity, content_hash)
  WHERE status IN ('pending', 'promoted');

CREATE INDEX idx_local_memory_import_items_import
  ON local_memory_import_items (import_id, created_at, id);
