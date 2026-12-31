-- Remote MCP Host Bridge (MCPX-002 + MCPP-008 OAuth 2.1/PKCE + Tasks) and
-- Optional Inbound A2A v1.0 Server (A2A-002).

-- Extend inbound_mcp_clients with OAuth 2.1 host metadata, explicit per-host
-- egress grant, response budget ceiling, and optional per-host tool allowlist.
ALTER TABLE inbound_mcp_clients ADD COLUMN auth_mode TEXT NOT NULL DEFAULT 'bearer'
  CHECK (auth_mode IN ('bearer', 'oauth_public', 'oauth_confidential'));
ALTER TABLE inbound_mcp_clients ADD COLUMN redirect_uris_json TEXT NOT NULL DEFAULT '[]'
  CHECK (json_valid(redirect_uris_json) AND json_type(redirect_uris_json) = 'array');
ALTER TABLE inbound_mcp_clients ADD COLUMN oauth_client_secret_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE inbound_mcp_clients ADD COLUMN egress_granted INTEGER NOT NULL DEFAULT 1
  CHECK (egress_granted IN (0, 1));
ALTER TABLE inbound_mcp_clients ADD COLUMN max_response_bytes INTEGER NOT NULL DEFAULT 16384
  CHECK (max_response_bytes >= 1024 AND max_response_bytes <= 16384);
ALTER TABLE inbound_mcp_clients ADD COLUMN allowed_tools_json TEXT NOT NULL DEFAULT '[]'
  CHECK (json_valid(allowed_tools_json) AND json_type(allowed_tools_json) = 'array');
ALTER TABLE inbound_mcp_clients ADD COLUMN host_profile TEXT NOT NULL DEFAULT '';

-- Pending and decided OAuth 2.1 + PKCE authorization requests awaiting
-- explicit owner approval over authenticated public gRPC.
CREATE TABLE inbound_mcp_oauth_auth_requests (
  id TEXT PRIMARY KEY,
  client_id TEXT NOT NULL REFERENCES inbound_mcp_clients(id) ON DELETE CASCADE,
  redirect_uri TEXT NOT NULL,
  requested_scopes_json TEXT NOT NULL
    CHECK (json_valid(requested_scopes_json) AND json_type(requested_scopes_json) = 'array'),
  approved_scopes_json TEXT NOT NULL DEFAULT '[]'
    CHECK (json_valid(approved_scopes_json) AND json_type(approved_scopes_json) = 'array'),
  code_challenge TEXT NOT NULL,
  code_challenge_method TEXT NOT NULL CHECK (code_challenge_method = 'S256'),
  resource TEXT NOT NULL DEFAULT '',
  state TEXT NOT NULL DEFAULT '',
  browser_token_hash TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL CHECK (status IN ('pending', 'approved', 'denied', 'expired')),
  expires_at TEXT NOT NULL,
  decided_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE INDEX idx_inbound_mcp_oauth_req_client_status
  ON inbound_mcp_oauth_auth_requests(client_id, status, created_at);
CREATE INDEX idx_inbound_mcp_oauth_req_expires
  ON inbound_mcp_oauth_auth_requests(status, expires_at);

-- Single-use OAuth 2.1 authorization codes. Only SHA-256 digests are stored;
-- raw codes are never persisted. Replay of a consumed code revokes the entire
-- grant family.
CREATE TABLE inbound_mcp_oauth_auth_codes (
  code_hash TEXT PRIMARY KEY,
  request_id TEXT NOT NULL UNIQUE REFERENCES inbound_mcp_oauth_auth_requests(id) ON DELETE CASCADE,
  client_id TEXT NOT NULL REFERENCES inbound_mcp_clients(id) ON DELETE CASCADE,
  redirect_uri TEXT NOT NULL,
  code_challenge TEXT NOT NULL,
  resource TEXT NOT NULL DEFAULT '',
  scopes_json TEXT NOT NULL
    CHECK (json_valid(scopes_json) AND json_type(scopes_json) = 'array'),
  family_id TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  consumed_at TEXT,
  created_at TEXT NOT NULL
);

CREATE INDEX idx_inbound_mcp_oauth_codes_client
  ON inbound_mcp_oauth_auth_codes(client_id, expires_at);

-- OAuth 2.1 access and rotating refresh tokens. Only SHA-256 hashes are stored;
-- revoking a client or detecting refresh-token reuse immediately revokes all
-- tokens in the family.
CREATE TABLE inbound_mcp_oauth_tokens (
  id TEXT PRIMARY KEY,
  client_id TEXT NOT NULL REFERENCES inbound_mcp_clients(id) ON DELETE CASCADE,
  family_id TEXT NOT NULL,
  token_kind TEXT NOT NULL CHECK (token_kind IN ('access', 'refresh')),
  token_hash TEXT NOT NULL UNIQUE,
  scopes_json TEXT NOT NULL
    CHECK (json_valid(scopes_json) AND json_type(scopes_json) = 'array'),
  resource TEXT NOT NULL DEFAULT '',
  expires_at TEXT NOT NULL,
  revoked_at TEXT,
  replaced_by_id TEXT,
  created_at TEXT NOT NULL,
  last_used_at TEXT
);

CREATE INDEX idx_inbound_mcp_oauth_tokens_client
  ON inbound_mcp_oauth_tokens(client_id, token_kind, revoked_at, expires_at);
CREATE INDEX idx_inbound_mcp_oauth_tokens_family
  ON inbound_mcp_oauth_tokens(family_id, revoked_at);
CREATE INDEX idx_inbound_mcp_oauth_tokens_expires
  ON inbound_mcp_oauth_tokens(expires_at);

-- MCPP-008: opaque, client-isolated MCP 2026-07-28 task handles mapping
-- turing.tasks.submit to underlying Turing runs. Cascades with the session,
-- run, and owning client.
CREATE TABLE inbound_mcp_tasks (
  task_id TEXT PRIMARY KEY,
  client_id TEXT NOT NULL REFERENCES inbound_mcp_clients(id) ON DELETE CASCADE,
  run_id TEXT NOT NULL REFERENCES agent_runs(id) ON DELETE CASCADE,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  created_at TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  UNIQUE (client_id, run_id)
);

CREATE INDEX idx_inbound_mcp_tasks_client
  ON inbound_mcp_tasks(client_id, expires_at);
CREATE INDEX idx_inbound_mcp_tasks_session
  ON inbound_mcp_tasks(session_id);

-- A2A-002: registered, scoped, revocable inbound A2A v1.0 peer credentials.
-- Zero anonymous capability; only SHA-256 token digests are stored.
CREATE TABLE inbound_a2a_peers (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  token_hash TEXT NOT NULL UNIQUE,
  token_hint TEXT NOT NULL DEFAULT '',
  scopes_json TEXT NOT NULL
    CHECK (json_valid(scopes_json) AND json_type(scopes_json) = 'array'),
  allowed_session_ids_json TEXT NOT NULL DEFAULT '[]'
    CHECK (json_valid(allowed_session_ids_json) AND json_type(allowed_session_ids_json) = 'array'),
  allowed_tools_json TEXT NOT NULL DEFAULT '[]'
    CHECK (json_valid(allowed_tools_json) AND json_type(allowed_tools_json) = 'array'),
  allowed_skills_json TEXT NOT NULL DEFAULT '[]'
    CHECK (json_valid(allowed_skills_json) AND json_type(allowed_skills_json) = 'array'),
  max_requests_per_minute INTEGER NOT NULL DEFAULT 30
    CHECK (max_requests_per_minute >= 1 AND max_requests_per_minute <= 600),
  max_response_bytes INTEGER NOT NULL DEFAULT 4096
    CHECK (max_response_bytes >= 1024 AND max_response_bytes <= 16384),
  status TEXT NOT NULL CHECK (status IN ('active', 'revoked')),
  revoked_at TEXT,
  last_used_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  CHECK (
    (status = 'active' AND revoked_at IS NULL) OR
    (status = 'revoked' AND revoked_at IS NOT NULL)
  )
);

CREATE INDEX idx_inbound_a2a_peers_status
  ON inbound_a2a_peers(status, created_at);

-- A2A-002: opaque, peer-isolated A2A v1.0 task handles mapped to normal Turing
-- runs. Cascades with the session, run, and owning peer.
CREATE TABLE inbound_a2a_tasks (
  task_id TEXT PRIMARY KEY,
  peer_id TEXT NOT NULL REFERENCES inbound_a2a_peers(id) ON DELETE CASCADE,
  run_id TEXT NOT NULL REFERENCES agent_runs(id) ON DELETE CASCADE,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  message_id TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  UNIQUE (peer_id, run_id)
);

CREATE INDEX idx_inbound_a2a_tasks_peer
  ON inbound_a2a_tasks(peer_id, expires_at);
CREATE INDEX idx_inbound_a2a_tasks_session
  ON inbound_a2a_tasks(session_id);
