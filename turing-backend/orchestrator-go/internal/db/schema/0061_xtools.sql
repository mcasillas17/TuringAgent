-- XTOOL-001 (Sandboxed executable tool runtime) and XTOOL-002 (Generated tool
-- candidates): inert, disabled, SHA-256 hash-bound tool drafts requiring
-- explicit owner review, revision-bound approval, and separate enablement
-- before any sandboxed execution can occur.

CREATE TABLE IF NOT EXISTS xtool_candidates (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL UNIQUE CHECK (length(name) > 0),
  display_name TEXT NOT NULL CHECK (length(display_name) > 0),
  description TEXT NOT NULL CHECK (length(description) > 0),
  runtime TEXT NOT NULL CHECK (runtime IN ('posix_sh', 'python3')),
  input_schema_json TEXT NOT NULL CHECK (length(input_schema_json) > 0),
  source_code TEXT NOT NULL CHECK (length(source_code) > 0),
  source_sha256 TEXT NOT NULL CHECK (length(source_sha256) = 64),
  declared_env_json TEXT NOT NULL DEFAULT '[]',
  timeout_ms INTEGER NOT NULL DEFAULT 10000 CHECK (timeout_ms >= 1000 AND timeout_ms <= 60000),
  max_output_bytes INTEGER NOT NULL DEFAULT 16384 CHECK (max_output_bytes >= 1024 AND max_output_bytes <= 65536),
  scan_findings_json TEXT NOT NULL DEFAULT '[]',
  status TEXT NOT NULL DEFAULT 'pending_review'
    CHECK (status IN ('pending_review', 'approved', 'rejected')),
  enabled INTEGER NOT NULL DEFAULT 0 CHECK (enabled IN (0, 1)),
  approved_source_sha256 TEXT NOT NULL DEFAULT '',
  approved_at TEXT,
  rejected_at TEXT,
  rejection_reason TEXT NOT NULL DEFAULT '',
  origin TEXT NOT NULL DEFAULT 'user' CHECK (origin IN ('user', 'model')),
  proposed_by_session_id TEXT REFERENCES sessions(id) ON DELETE SET NULL,
  proposed_by_run_id TEXT REFERENCES agent_runs(id) ON DELETE SET NULL,
  previous_source_code TEXT NOT NULL DEFAULT '',
  previous_source_sha256 TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  created_at_ns INTEGER NOT NULL CHECK (created_at_ns > 0),
  updated_at TEXT NOT NULL,
  CHECK (enabled = 0 OR (status = 'approved' AND approved_source_sha256 = source_sha256))
);

CREATE INDEX IF NOT EXISTS idx_xtool_candidates_status_created
  ON xtool_candidates (status, created_at_ns DESC, id ASC);

CREATE INDEX IF NOT EXISTS idx_xtool_candidates_pending_attention
  ON xtool_candidates (created_at_ns DESC, id ASC)
  WHERE status = 'pending_review';

-- Extend the pseudo-server trigger whitelist to include 'xtools' alongside
-- every earlier orchestrator pseudo-server.
DROP TRIGGER tools_require_registered_server_insert;
DROP TRIGGER tools_require_registered_server_update;

CREATE TRIGGER tools_require_registered_server_insert
BEFORE INSERT ON tools
WHEN (NEW.mcp_server_id IS NULL AND NEW.server_name NOT IN ('skills', 'integrations', 'memory', 'team', 'web', 'webhooks', 'a2a', 'xtools')) OR
  (NEW.mcp_server_id IS NOT NULL AND NOT EXISTS (
  SELECT 1 FROM mcp_servers
  WHERE id = NEW.mcp_server_id AND name = NEW.server_name
))
BEGIN
  SELECT RAISE(ABORT, 'tool MCP server is not registered');
END;

CREATE TRIGGER tools_require_registered_server_update
BEFORE UPDATE OF mcp_server_id, server_name ON tools
WHEN (NEW.mcp_server_id IS NULL AND NEW.server_name NOT IN ('skills', 'integrations', 'memory', 'team', 'web', 'webhooks', 'a2a', 'xtools')) OR
  (NEW.mcp_server_id IS NOT NULL AND NOT EXISTS (
  SELECT 1 FROM mcp_servers
  WHERE id = NEW.mcp_server_id AND name = NEW.server_name
))
BEGIN
  SELECT RAISE(ABORT, 'tool MCP server is not registered');
END;
