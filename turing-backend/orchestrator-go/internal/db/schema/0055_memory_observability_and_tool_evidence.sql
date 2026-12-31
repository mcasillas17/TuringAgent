-- MEM-012 & MEM-015: Content-free memory lifecycle observability traces and
-- attributed external tool evidence projection with transactional FTS5 cleanup.
--
-- Every table added here obeys the MEM-001 derived-state contract:
--   - tool_evidence      -> NOT NULL ON DELETE CASCADE to sessions(id) and agent_runs(id)
--   - tool_evidence_fts  -> external-content FTS5 over tool_evidence(content) with
--                           AFTER INSERT / DELETE / UPDATE triggers
--   - memory_traces      -> NOT NULL ON DELETE CASCADE to sessions(id) (plus cascading
--                           optional links to agent_runs, messages, and tool_evidence);
--                           strictly content-free (no prose, bodies, queries, or snippets)

CREATE TABLE tool_evidence (
  id TEXT PRIMARY KEY NOT NULL,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  run_id TEXT NOT NULL REFERENCES agent_runs(id) ON DELETE CASCADE,
  tool_call_id TEXT NOT NULL DEFAULT '',
  server_name TEXT NOT NULL CHECK (length(server_name) > 0),
  tool_name TEXT NOT NULL CHECK (length(tool_name) > 0),
  source_label TEXT NOT NULL DEFAULT '' CHECK (length(CAST(source_label AS BLOB)) <= 512),
  trust_class TEXT NOT NULL DEFAULT 'external_tool_evidence'
    CHECK (trust_class = 'external_tool_evidence'),
  content TEXT NOT NULL CHECK (
    length(CAST(content AS BLOB)) > 0 AND length(CAST(content AS BLOB)) <= 16384
  ),
  content_hash TEXT NOT NULL CHECK (length(content_hash) > 0),
  created_at TEXT NOT NULL
);

CREATE INDEX idx_tool_evidence_session_created
  ON tool_evidence (session_id, created_at DESC, id);

CREATE INDEX idx_tool_evidence_run
  ON tool_evidence (run_id);

CREATE UNIQUE INDEX idx_tool_evidence_run_call
  ON tool_evidence (run_id, tool_call_id)
  WHERE tool_call_id <> '';

CREATE VIRTUAL TABLE tool_evidence_fts USING fts5(
  content,
  content='tool_evidence',
  content_rowid='rowid',
  tokenize='unicode61'
);

CREATE TRIGGER tool_evidence_fts_ai AFTER INSERT ON tool_evidence BEGIN
  INSERT INTO tool_evidence_fts(rowid, content)
  VALUES (new.rowid, new.content);
END;

CREATE TRIGGER tool_evidence_fts_ad AFTER DELETE ON tool_evidence BEGIN
  INSERT INTO tool_evidence_fts(tool_evidence_fts, rowid, content)
  VALUES ('delete', old.rowid, old.content);
END;

CREATE TRIGGER tool_evidence_fts_au AFTER UPDATE OF content ON tool_evidence BEGIN
  INSERT INTO tool_evidence_fts(tool_evidence_fts, rowid, content)
  VALUES ('delete', old.rowid, old.content);
  INSERT INTO tool_evidence_fts(rowid, content)
  VALUES (new.rowid, new.content);
END;

CREATE TABLE memory_traces (
  id TEXT PRIMARY KEY NOT NULL,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  run_id TEXT REFERENCES agent_runs(id) ON DELETE CASCADE,
  event_kind TEXT NOT NULL CHECK (event_kind IN (
    'retrieved', 'injected', 'suppressed',
    'extracted', 'promoted', 'rejected',
    'superseded', 'reverted', 'deleted'
  )),
  source_kind TEXT NOT NULL DEFAULT '' CHECK (source_kind IN (
    '', 'pinned', 'lexical', 'cjk', 'semantic', 'tool_evidence', 'vault'
  )),
  reason TEXT NOT NULL DEFAULT '' CHECK (length(CAST(reason AS BLOB)) <= 128),
  score_bucket TEXT NOT NULL DEFAULT '' CHECK (score_bucket IN (
    '', 'high', 'medium', 'low', 'pinned'
  )),
  rank INTEGER NOT NULL DEFAULT 0 CHECK (rank >= 0),
  note_id TEXT NOT NULL DEFAULT '' CHECK (length(CAST(note_id AS BLOB)) <= 128),
  candidate_id TEXT NOT NULL DEFAULT '' CHECK (length(CAST(candidate_id AS BLOB)) <= 128),
  revision_id TEXT NOT NULL DEFAULT '' CHECK (length(CAST(revision_id AS BLOB)) <= 128),
  message_id TEXT REFERENCES messages(id) ON DELETE CASCADE,
  tool_evidence_id TEXT REFERENCES tool_evidence(id) ON DELETE CASCADE,
  target_tier TEXT NOT NULL DEFAULT '' CHECK (target_tier IN (
    '', 'persona', 'profile', 'belief', 'recall', 'tool_evidence'
  )),
  sensitivity TEXT NOT NULL DEFAULT '' CHECK (sensitivity IN (
    '', 'local_only', 'remote_ok', 'agent_shareable'
  )),
  destination_kind TEXT NOT NULL DEFAULT '' CHECK (destination_kind IN (
    '', 'local', 'remote_model', 'channel', 'mcp_export', 'a2a'
  )),
  created_at TEXT NOT NULL
);

CREATE INDEX idx_memory_traces_created_id
  ON memory_traces (created_at DESC, id DESC);

CREATE INDEX idx_memory_traces_session_created
  ON memory_traces (session_id, created_at DESC, id DESC);

CREATE INDEX idx_memory_traces_run_created
  ON memory_traces (run_id, created_at DESC, id DESC)
  WHERE run_id IS NOT NULL;

CREATE INDEX idx_memory_traces_note_created
  ON memory_traces (note_id, created_at DESC, id DESC)
  WHERE note_id <> '';

CREATE INDEX idx_memory_traces_kind_created
  ON memory_traces (event_kind, created_at DESC, id DESC);

CREATE INDEX idx_memory_traces_message
  ON memory_traces (message_id)
  WHERE message_id IS NOT NULL;

CREATE INDEX idx_memory_traces_tool_evidence
  ON memory_traces (tool_evidence_id)
  WHERE tool_evidence_id IS NOT NULL;
