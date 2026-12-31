-- Outbound A2A v1.0 peer registry (A2A-001).
--
-- Each peer is a user-registered remote Agent2Agent v1.0 server. Credentials
-- are sealed at rest with secretbox.Sealer bound to the immutable peer id;
-- never returned over any RPC.
CREATE TABLE a2a_peers (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL UNIQUE COLLATE NOCASE,
  display_name TEXT NOT NULL,
  base_url TEXT NOT NULL,
  interface_url TEXT NOT NULL,
  endpoint_host TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  version TEXT NOT NULL DEFAULT '',
  protocol_version TEXT NOT NULL DEFAULT '1.0',
  card_sha256 TEXT NOT NULL DEFAULT '',
  skills_json TEXT NOT NULL DEFAULT '[]'
    CHECK (json_valid(skills_json) AND json_type(skills_json) = 'array'),
  auth_scheme TEXT NOT NULL DEFAULT 'none'
    CHECK (auth_scheme IN ('none', 'bearer', 'api_key')),
  auth_header TEXT NOT NULL DEFAULT '',
  credential_ciphertext BLOB,
  credential_hint TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0, 1)),
  liveness TEXT NOT NULL DEFAULT 'unknown'
    CHECK (liveness IN ('unknown', 'up', 'down')),
  status_message TEXT NOT NULL DEFAULT '',
  last_checked_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

-- Extend the pseudo-server trigger whitelist to include 'a2a'. SQLite cannot
-- amend a trigger's WHEN clause in place, so both triggers are replaced with
-- every earlier pseudo-server restated verbatim.
DROP TRIGGER tools_require_registered_server_insert;
DROP TRIGGER tools_require_registered_server_update;

CREATE TRIGGER tools_require_registered_server_insert
BEFORE INSERT ON tools
WHEN (NEW.mcp_server_id IS NULL AND NEW.server_name NOT IN ('skills', 'integrations', 'memory', 'team', 'web', 'webhooks', 'a2a')) OR
  (NEW.mcp_server_id IS NOT NULL AND NOT EXISTS (
  SELECT 1 FROM mcp_servers
  WHERE id = NEW.mcp_server_id AND name = NEW.server_name
))
BEGIN
  SELECT RAISE(ABORT, 'tool MCP server is not registered');
END;

CREATE TRIGGER tools_require_registered_server_update
BEFORE UPDATE OF mcp_server_id, server_name ON tools
WHEN (NEW.mcp_server_id IS NULL AND NEW.server_name NOT IN ('skills', 'integrations', 'memory', 'team', 'web', 'webhooks', 'a2a')) OR
  (NEW.mcp_server_id IS NOT NULL AND NOT EXISTS (
  SELECT 1 FROM mcp_servers
  WHERE id = NEW.mcp_server_id AND name = NEW.server_name
))
BEGIN
  SELECT RAISE(ABORT, 'tool MCP server is not registered');
END;

-- run_egress_decisions gains a2a_peers_json so per-run egress decisions freeze
-- the exact outbound A2A peer destinations the user consented to. Follows the
-- rename-copy-drop rebuild pattern of 0016/0017/0019/0039 so every CHECK
-- constraint and cascade is restated explicitly.
ALTER TABLE run_egress_decisions RENAME TO run_egress_decisions_before_a2a_peers;

CREATE TABLE run_egress_decisions (
  decision_id TEXT PRIMARY KEY,
  decision_version INTEGER NOT NULL CHECK (decision_version > 0),
  run_id TEXT NOT NULL UNIQUE REFERENCES agent_runs(id) ON DELETE CASCADE,
  challenge_nonce TEXT NOT NULL UNIQUE,
  challenge_fingerprint TEXT NOT NULL,
  request_digest TEXT NOT NULL,
  provider TEXT NOT NULL CHECK (provider IN ('ollama', 'openai_compatible')),
  model_name TEXT NOT NULL,
  external_agent_id TEXT,
  external_credential_ref_hash TEXT NOT NULL,
  endpoint TEXT NOT NULL,
  endpoint_host TEXT NOT NULL,
  data_categories_json TEXT NOT NULL,
  selected_tools_json TEXT NOT NULL,
  skill_snapshot_fingerprint TEXT NOT NULL,
  memory_snapshot_fingerprint TEXT NOT NULL DEFAULT '',
  recall_applicable INTEGER NOT NULL CHECK (recall_applicable IN (0, 1)),
  memory_profile_applicable INTEGER NOT NULL CHECK (memory_profile_applicable IN (0, 1)),
  consent_granted_at TEXT NOT NULL,
  remote_mcp_servers_json TEXT NOT NULL
    CHECK (json_valid(remote_mcp_servers_json) AND json_type(remote_mcp_servers_json) = 'array'),
  integration_endpoints_json TEXT NOT NULL
    CHECK (json_valid(integration_endpoints_json) AND json_type(integration_endpoints_json) = 'array'),
  web_destinations_json TEXT NOT NULL DEFAULT '[]'
    CHECK (json_valid(web_destinations_json) AND json_type(web_destinations_json) = 'array'),
  webhook_endpoints_json TEXT NOT NULL DEFAULT '[]'
    CHECK (json_valid(webhook_endpoints_json) AND json_type(webhook_endpoints_json) = 'array'),
  a2a_peers_json TEXT NOT NULL DEFAULT '[]'
    CHECK (json_valid(a2a_peers_json) AND json_type(a2a_peers_json) = 'array'),
  CHECK (
    (
      provider = 'openai_compatible' AND
      endpoint <> '' AND endpoint_host <> ''
    ) OR (
      provider = 'ollama' AND
      endpoint = '' AND endpoint_host = '' AND
      external_agent_id IS NULL AND external_credential_ref_hash = '' AND
      (json_array_length(remote_mcp_servers_json) > 0 OR
       json_array_length(integration_endpoints_json) > 0 OR
       json_array_length(web_destinations_json) > 0 OR
       json_array_length(webhook_endpoints_json) > 0 OR
       json_array_length(a2a_peers_json) > 0)
    )
  ),
  CHECK (
    (external_agent_id IS NULL AND external_credential_ref_hash = '') OR
    (external_agent_id IS NOT NULL AND external_credential_ref_hash <> '')
  )
);

INSERT INTO run_egress_decisions (
  decision_id, decision_version, run_id, challenge_nonce,
  challenge_fingerprint, request_digest, provider, model_name,
  external_agent_id, external_credential_ref_hash, endpoint, endpoint_host,
  data_categories_json, selected_tools_json, skill_snapshot_fingerprint,
  memory_snapshot_fingerprint, recall_applicable, memory_profile_applicable,
  consent_granted_at, remote_mcp_servers_json, integration_endpoints_json,
  web_destinations_json, webhook_endpoints_json, a2a_peers_json
)
SELECT
  decision_id, decision_version, run_id, challenge_nonce,
  challenge_fingerprint, request_digest, provider, model_name,
  external_agent_id, external_credential_ref_hash, endpoint, endpoint_host,
  data_categories_json, selected_tools_json, skill_snapshot_fingerprint,
  memory_snapshot_fingerprint, recall_applicable, memory_profile_applicable,
  consent_granted_at, remote_mcp_servers_json, integration_endpoints_json,
  web_destinations_json, webhook_endpoints_json, '[]'
FROM run_egress_decisions_before_a2a_peers;

DROP TABLE run_egress_decisions_before_a2a_peers;

CREATE INDEX idx_run_egress_decisions_provider_created
  ON run_egress_decisions(provider, consent_granted_at);
