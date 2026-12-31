-- MCPP-007: durable, sealed custody for MCP 2026-07-28 MRTR (input_required)
-- and Tasks (tasks/update) user-answered form elicitation requests.
--
-- Cascade-owned by sessions (and agent_runs; optionally linked to
-- mcp_deferred_operations) so session withdrawal immediately fences responses
-- via session_deletion_generation and removes all records on cascade.
-- sealed_request_state is purged on every terminal transition and never
-- exposed in logs, events, chat, audit_logs, or public RPCs.
CREATE TABLE mcp_elicitation_requests (
  id TEXT PRIMARY KEY,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  session_deletion_generation INTEGER NOT NULL DEFAULT 0,
  run_id TEXT NOT NULL REFERENCES agent_runs(id) ON DELETE CASCADE,
  tool_call_id TEXT NOT NULL DEFAULT '',
  dispatch_attempt_id TEXT NOT NULL DEFAULT '',
  operation_id TEXT REFERENCES mcp_deferred_operations(id) ON DELETE CASCADE,
  mode TEXT NOT NULL CHECK (mode IN ('inline_mrtr', 'deferred_task', 'inline_task')),
  round_number INTEGER NOT NULL CHECK (round_number >= 1 AND round_number <= 3),
  mcp_server_id TEXT NOT NULL,
  server_name TEXT NOT NULL,
  tool_name TEXT NOT NULL,
  pinned_endpoint TEXT NOT NULL,
  pinned_endpoint_host TEXT NOT NULL,
  credential_generation TEXT NOT NULL,
  input_keys_json TEXT NOT NULL,
  requests_json TEXT NOT NULL,
  sealed_request_state BLOB,
  has_request_state INTEGER NOT NULL DEFAULT 0,
  status TEXT NOT NULL CHECK (status IN (
    'pending',
    'submitted',
    'declined',
    'cancelled',
    'expired',
    'failed'
  )),
  resolution_action TEXT NOT NULL DEFAULT '' CHECK (resolution_action IN (
    '',
    'accept',
    'decline',
    'cancel'
  )),
  resolution_note TEXT NOT NULL DEFAULT '',
  disclosure_summary TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  created_at_ns INTEGER NOT NULL,
  updated_at TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  expires_at_ns INTEGER NOT NULL,
  resolved_at TEXT,
  CHECK (
    status = 'pending'
    OR sealed_request_state IS NULL
  )
);

CREATE INDEX idx_mcp_elicitations_session_status
  ON mcp_elicitation_requests(session_id, status, created_at_ns, id);

CREATE INDEX idx_mcp_elicitations_pending_attention
  ON mcp_elicitation_requests(status, created_at_ns DESC, id)
  WHERE status = 'pending';

CREATE UNIQUE INDEX idx_mcp_elicitations_one_pending_per_operation
  ON mcp_elicitation_requests(operation_id)
  WHERE operation_id IS NOT NULL AND status = 'pending';

CREATE INDEX idx_mcp_elicitations_operation
  ON mcp_elicitation_requests(operation_id, round_number)
  WHERE operation_id IS NOT NULL;

CREATE INDEX idx_mcp_elicitations_run_tool_call
  ON mcp_elicitation_requests(run_id, tool_call_id, round_number);

-- Tracks every inputRequests key already presented/answered for a deferred
-- remote MCP operation so eventually-consistent tasks/get polls deduplicate
-- keys and never re-prompt the user for stale or already-answered keys.
CREATE TABLE mcp_elicitation_seen_keys (
  operation_id TEXT NOT NULL REFERENCES mcp_deferred_operations(id) ON DELETE CASCADE,
  input_key TEXT NOT NULL,
  elicitation_id TEXT NOT NULL REFERENCES mcp_elicitation_requests(id) ON DELETE CASCADE,
  created_at TEXT NOT NULL,
  PRIMARY KEY (operation_id, input_key)
);
