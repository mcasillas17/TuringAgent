-- MCPP-005: durable operation authorization and sealed custody for deferred
-- remote MCP io.modelcontextprotocol/tasks operations that release worker slots.
--
-- Cascade-owned by sessions (and agent_runs) so session withdrawal immediately
-- fences polls/commits via session_deletion_generation and removes all handles
-- and results on cascade. mcp_server_id intentionally has no ON DELETE CASCADE
-- to mcp_servers so deleting a server revokes active operations into
-- unknown_outcome (never silently erasing chat cards or suppressing joins).
CREATE TABLE mcp_deferred_operations (
  id TEXT PRIMARY KEY,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  session_deletion_generation INTEGER NOT NULL DEFAULT 0,
  parent_run_id TEXT NOT NULL REFERENCES agent_runs(id) ON DELETE CASCADE,
  parent_tool_call_id TEXT NOT NULL,
  dispatch_attempt_id TEXT NOT NULL,
  approval_id TEXT NOT NULL DEFAULT '',
  args_hash TEXT NOT NULL DEFAULT '',
  preview_hash TEXT NOT NULL DEFAULT '',
  mcp_server_id TEXT NOT NULL,
  server_name TEXT NOT NULL,
  tool_name TEXT NOT NULL,
  expected_policy TEXT NOT NULL,
  unattended INTEGER NOT NULL DEFAULT 0,
  pinned_endpoint TEXT NOT NULL,
  pinned_endpoint_host TEXT NOT NULL,
  credential_generation TEXT NOT NULL,
  allowed_methods_json TEXT NOT NULL DEFAULT '["tasks/get","tasks/cancel"]',
  sealed_task_id BLOB,
  status TEXT NOT NULL CHECK (status IN (
    'pending',
    'working',
    'cancel_requested',
    'completed',
    'failed',
    'cancelled',
    'unknown_outcome'
  )),
  cancel_state TEXT NOT NULL DEFAULT 'none' CHECK (cancel_state IN (
    'none',
    'requested',
    'acknowledged',
    'confirmed',
    'uncertain',
    'revoked'
  )),
  cancel_requested_at TEXT,
  cancel_receipt_summary TEXT NOT NULL DEFAULT '',
  status_message TEXT NOT NULL DEFAULT '',
  summary TEXT NOT NULL DEFAULT '',
  result_json TEXT NOT NULL DEFAULT '',
  result_is_error INTEGER NOT NULL DEFAULT 0,
  error_code TEXT NOT NULL DEFAULT '',
  result_bytes INTEGER NOT NULL DEFAULT 0,
  poll_interval_ms INTEGER NOT NULL DEFAULT 5000,
  transient_error_count INTEGER NOT NULL DEFAULT 0,
  next_poll_at TEXT NOT NULL,
  next_poll_at_ns INTEGER NOT NULL,
  deadline_at TEXT NOT NULL,
  deadline_at_ns INTEGER NOT NULL,
  poll_lease_owner TEXT,
  poll_lease_expires_at_ns INTEGER,
  joined INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  finished_at TEXT,
  CHECK (
    status IN ('completed', 'failed', 'cancelled', 'unknown_outcome')
    OR (sealed_task_id IS NOT NULL AND length(sealed_task_id) > 0)
  ),
  UNIQUE(parent_run_id, parent_tool_call_id)
);

CREATE INDEX idx_mcp_deferred_ops_session
  ON mcp_deferred_operations(session_id, created_at, id);

CREATE INDEX idx_mcp_deferred_ops_parent_run
  ON mcp_deferred_operations(parent_run_id, joined, status);

CREATE INDEX idx_mcp_deferred_ops_due_poll
  ON mcp_deferred_operations(status, next_poll_at_ns, id)
  WHERE status IN ('pending', 'working', 'cancel_requested');

CREATE INDEX idx_mcp_deferred_ops_server
  ON mcp_deferred_operations(mcp_server_id);

-- Explicit per-run remote egress consent to post-turn deferred MCP task status
-- polling (tasks/get) and cooperative cancellation (tasks/cancel).
ALTER TABLE run_egress_decisions
  ADD COLUMN remote_mcp_deferred_polling INTEGER NOT NULL DEFAULT 0;
