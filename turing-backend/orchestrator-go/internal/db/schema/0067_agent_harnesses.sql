-- Agent Harness Providers: host-configured external coding/agent harnesses
-- (Claude, Codex, Copilot, Antigravity, or custom ACP), per-session harness
-- routing (mutually exclusive with external_agents and local engines), and
-- harness-bound per-run egress decision columns.
CREATE TABLE agent_harnesses (
  harness_id TEXT NOT NULL PRIMARY KEY,
  display_name TEXT NOT NULL CHECK (length(trim(display_name)) > 0),
  vendor TEXT NOT NULL CHECK (vendor IN ('claude', 'codex', 'copilot', 'antigravity', 'acp_custom')),
  transport TEXT NOT NULL CHECK (transport IN ('acp_stdio', 'cli_exec', 'http_acp')),
  profile_id TEXT NOT NULL CHECK (length(trim(profile_id)) > 0),
  model_override TEXT NOT NULL DEFAULT '',
  governance_mode TEXT NOT NULL CHECK (governance_mode IN ('turing_mcp_only', 'harness_managed_disclosed')),
  turing_mcp_bridge_enabled INTEGER NOT NULL DEFAULT 1 CHECK (turing_mcp_bridge_enabled IN (0, 1)),
  ephemeral_session_mode INTEGER NOT NULL DEFAULT 1 CHECK (ephemeral_session_mode IN (0, 1)),
  enabled INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0, 1)),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  CHECK (NOT (vendor IN ('acp_custom', 'antigravity') AND transport = 'cli_exec'))
);

CREATE UNIQUE INDEX idx_agent_harnesses_display_name_ci
  ON agent_harnesses(lower(display_name));

CREATE TABLE session_agent_harnesses (
  session_id TEXT NOT NULL PRIMARY KEY REFERENCES sessions(id) ON DELETE CASCADE,
  harness_id TEXT NOT NULL REFERENCES agent_harnesses(harness_id) ON DELETE CASCADE,
  updated_at TEXT NOT NULL
);

CREATE INDEX idx_session_agent_harnesses_harness_id
  ON session_agent_harnesses(harness_id);

-- Rebuild run_egress_decisions so per-run egress consent durably binds
-- external agent harness identity, vendor, profile, governance mode, and
-- ephemeral-session mode under explicit CHECK constraints.
ALTER TABLE run_egress_decisions RENAME TO run_egress_decisions_before_agent_harnesses;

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
  remote_mcp_deferred_polling INTEGER NOT NULL DEFAULT 0,
  attachment_snapshot_fingerprint TEXT NOT NULL DEFAULT '',
  image_attachment_count INTEGER NOT NULL DEFAULT 0 CHECK (image_attachment_count >= 0),
  audio_attachment_count INTEGER NOT NULL DEFAULT 0 CHECK (audio_attachment_count >= 0),
  file_attachment_count INTEGER NOT NULL DEFAULT 0 CHECK (file_attachment_count >= 0),
  agent_harness_id TEXT NOT NULL DEFAULT '',
  agent_harness_vendor TEXT NOT NULL DEFAULT '',
  agent_harness_transport TEXT NOT NULL DEFAULT '',
  agent_harness_profile_id TEXT NOT NULL DEFAULT '',
  agent_harness_governance_mode TEXT NOT NULL DEFAULT '',
  agent_harness_mcp_bridge_enabled INTEGER NOT NULL DEFAULT 0 CHECK (agent_harness_mcp_bridge_enabled IN (0, 1)),
  agent_harness_ephemeral_session INTEGER NOT NULL DEFAULT 0 CHECK (agent_harness_ephemeral_session IN (0, 1)),
  CHECK (
    (
      agent_harness_id <> '' AND
      agent_harness_vendor IN ('claude', 'codex', 'copilot', 'antigravity', 'acp_custom') AND
      agent_harness_transport IN ('acp_stdio', 'cli_exec', 'http_acp') AND
      NOT (agent_harness_vendor IN ('acp_custom', 'antigravity') AND agent_harness_transport = 'cli_exec') AND
      agent_harness_profile_id <> '' AND
      agent_harness_governance_mode IN ('turing_mcp_only', 'harness_managed_disclosed') AND
      provider = 'openai_compatible' AND
      external_agent_id IS NULL AND
      external_credential_ref_hash = '' AND
      endpoint = '' AND
      endpoint_host <> ''
    ) OR (
      agent_harness_id = '' AND
      agent_harness_vendor = '' AND
      agent_harness_transport = '' AND
      agent_harness_profile_id = '' AND
      agent_harness_governance_mode = '' AND
      agent_harness_mcp_bridge_enabled = 0 AND
      agent_harness_ephemeral_session = 0 AND
      (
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
      )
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
  web_destinations_json, webhook_endpoints_json, a2a_peers_json,
  remote_mcp_deferred_polling, attachment_snapshot_fingerprint,
  image_attachment_count, audio_attachment_count, file_attachment_count,
  agent_harness_id, agent_harness_vendor, agent_harness_transport,
  agent_harness_profile_id, agent_harness_governance_mode,
  agent_harness_mcp_bridge_enabled, agent_harness_ephemeral_session
)
SELECT
  decision_id, decision_version, run_id, challenge_nonce,
  challenge_fingerprint, request_digest, provider, model_name,
  external_agent_id, external_credential_ref_hash, endpoint, endpoint_host,
  data_categories_json, selected_tools_json, skill_snapshot_fingerprint,
  memory_snapshot_fingerprint, recall_applicable, memory_profile_applicable,
  consent_granted_at, remote_mcp_servers_json, integration_endpoints_json,
  web_destinations_json, webhook_endpoints_json, a2a_peers_json,
  remote_mcp_deferred_polling, attachment_snapshot_fingerprint,
  image_attachment_count, audio_attachment_count, file_attachment_count,
  '', '', '', '', '', 0, 0
FROM run_egress_decisions_before_agent_harnesses;

DROP TABLE run_egress_decisions_before_agent_harnesses;

CREATE INDEX idx_run_egress_decisions_provider_created
  ON run_egress_decisions(provider, consent_granted_at);
