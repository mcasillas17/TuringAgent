-- Always-on agent bridge: Inbound Turing MCP server (MCPX-001), OpenAI MCP
-- Events webhook subscriptions, and governed outbound Webhook Trigger targets.

-- Extend the tools pseudo-server whitelist to include 'webhooks' alongside
-- 'skills', 'integrations', 'memory', and 'team'.
DROP TRIGGER tools_require_registered_server_insert;
DROP TRIGGER tools_require_registered_server_update;

CREATE TRIGGER tools_require_registered_server_insert
BEFORE INSERT ON tools
WHEN (NEW.mcp_server_id IS NULL AND NEW.server_name NOT IN ('skills', 'integrations', 'memory', 'team', 'web', 'webhooks')) OR
  (NEW.mcp_server_id IS NOT NULL AND NOT EXISTS (
  SELECT 1 FROM mcp_servers
  WHERE id = NEW.mcp_server_id AND name = NEW.server_name
))
BEGIN
  SELECT RAISE(ABORT, 'tool MCP server is not registered');
END;

CREATE TRIGGER tools_require_registered_server_update
BEFORE UPDATE OF mcp_server_id, server_name ON tools
WHEN (NEW.mcp_server_id IS NULL AND NEW.server_name NOT IN ('skills', 'integrations', 'memory', 'team', 'web', 'webhooks')) OR
  (NEW.mcp_server_id IS NOT NULL AND NOT EXISTS (
  SELECT 1 FROM mcp_servers
  WHERE id = NEW.mcp_server_id AND name = NEW.server_name
))
BEGIN
  SELECT RAISE(ABORT, 'tool MCP server is not registered');
END;

-- Per-client scoped, revocable bearer credentials for the opt-in loopback
-- inbound Turing MCP server. Only the SHA-256 hash of each bearer token is
-- persisted; raw tokens are returned once at creation/rotation and never stored.
CREATE TABLE inbound_mcp_clients (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  token_hash TEXT NOT NULL UNIQUE,
  token_hint TEXT NOT NULL DEFAULT '',
  scopes_json TEXT NOT NULL
    CHECK (json_valid(scopes_json) AND json_type(scopes_json) = 'array'),
  allowed_session_ids_json TEXT NOT NULL DEFAULT '[]'
    CHECK (json_valid(allowed_session_ids_json) AND json_type(allowed_session_ids_json) = 'array'),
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

CREATE INDEX idx_inbound_mcp_clients_status
  ON inbound_mcp_clients(status, created_at);

-- Persisted OpenAI MCP Events webhook subscriptions owned by an inbound MCP
-- client. Signing secrets are stored sealed with secretbox.Sealer bound to the
-- subscription id. Deleting or revoking the owning client immediately ends
-- delivery.
CREATE TABLE inbound_mcp_event_subscriptions (
  id TEXT PRIMARY KEY,
  client_id TEXT NOT NULL REFERENCES inbound_mcp_clients(id) ON DELETE CASCADE,
  event_name TEXT NOT NULL CHECK (event_name IN (
    'run.completed',
    'delegation.finished',
    'automation.completed',
    'attention.changed'
  )),
  arguments_json TEXT NOT NULL
    CHECK (json_valid(arguments_json) AND json_type(arguments_json) = 'object'),
  callback_url TEXT NOT NULL,
  secret_ciphertext BLOB NOT NULL,
  previous_secret_ciphertext BLOB,
  previous_secret_expires_at TEXT,
  status TEXT NOT NULL CHECK (status IN ('active', 'revoked')),
  expires_at TEXT,
  verified_at TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  UNIQUE (client_id, event_name, arguments_json, callback_url)
);

CREATE INDEX idx_inbound_mcp_event_subs_active
  ON inbound_mcp_event_subscriptions(status, event_name);
CREATE INDEX idx_inbound_mcp_event_subs_client
  ON inbound_mcp_event_subscriptions(client_id, status);

-- User-registered remote outbound webhook destinations (for example Grok Bot
-- routines and Standard Webhooks receivers). Credentials are stored sealed and
-- destroyed on revocation.
CREATE TABLE outbound_webhooks (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  display_name TEXT NOT NULL,
  endpoint TEXT NOT NULL,
  endpoint_host TEXT NOT NULL,
  auth_mode TEXT NOT NULL CHECK (auth_mode IN ('bearer', 'standard_webhooks_hmac')),
  credential_ciphertext BLOB,
  credential_hint TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL CHECK (status IN ('active', 'revoked')),
  granted_scopes_json TEXT NOT NULL
    CHECK (json_valid(granted_scopes_json) AND json_type(granted_scopes_json) = 'array'),
  consent_granted_at TEXT NOT NULL,
  revoked_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  CHECK (
    (status = 'active' AND revoked_at IS NULL AND credential_ciphertext IS NOT NULL) OR
    (status = 'revoked' AND revoked_at IS NOT NULL AND credential_ciphertext IS NULL)
  )
);

CREATE INDEX idx_outbound_webhooks_status
  ON outbound_webhooks(status, name);

-- Rebuild run_egress_decisions to record consented outbound webhook
-- destinations alongside remote MCP servers and GitHub integration endpoints.
ALTER TABLE run_egress_decisions RENAME TO run_egress_decisions_before_webhooks;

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
       json_array_length(webhook_endpoints_json) > 0)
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
  web_destinations_json, webhook_endpoints_json
)
SELECT
  decision_id, decision_version, run_id, challenge_nonce,
  challenge_fingerprint, request_digest, provider, model_name,
  external_agent_id, external_credential_ref_hash, endpoint, endpoint_host,
  data_categories_json, selected_tools_json, skill_snapshot_fingerprint,
  memory_snapshot_fingerprint, recall_applicable, memory_profile_applicable,
  consent_granted_at, remote_mcp_servers_json, integration_endpoints_json,
  web_destinations_json, '[]'
FROM run_egress_decisions_before_webhooks;

DROP TABLE run_egress_decisions_before_webhooks;

CREATE INDEX idx_run_egress_decisions_provider_created
  ON run_egress_decisions(provider, consent_granted_at);
