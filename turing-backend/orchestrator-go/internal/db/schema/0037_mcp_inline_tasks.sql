-- MCPP-004: sealed custody for opt-in inline io.modelcontextprotocol/tasks
-- handles during an active registered-MCP tool call.
--
-- Inline tasks have no post-run custody: a handle is persisted sealed before
-- polling begins, purged when the call finishes, and purged on startup
-- recovery if an orchestrator crash orphans an in-flight call (which becomes
-- uncertain with no automatic replay or recovery polling).
CREATE TABLE mcp_inline_tasks (
  id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL REFERENCES agent_runs(id) ON DELETE CASCADE,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  mcp_server_id TEXT NOT NULL REFERENCES mcp_servers(id) ON DELETE CASCADE,
  tool_name TEXT NOT NULL,
  sealed_task_id BLOB NOT NULL,
  created_at TEXT NOT NULL
);

CREATE INDEX idx_mcp_inline_tasks_run
  ON mcp_inline_tasks(run_id);

CREATE INDEX idx_mcp_inline_tasks_server
  ON mcp_inline_tasks(mcp_server_id);
