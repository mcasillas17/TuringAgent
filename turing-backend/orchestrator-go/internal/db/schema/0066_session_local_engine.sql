-- Per-session local inference engine selection (for example "ollama", "ds4",
-- or "openai"). Absence of a row means the conversation uses the runtime's
-- default local engine.
--
-- Mutually exclusive with session_external_agent: selecting a local engine
-- clears any external-agent route, and routing to an external agent clears
-- this override inside the same transaction.
CREATE TABLE IF NOT EXISTS session_local_engine (
  session_id TEXT NOT NULL PRIMARY KEY REFERENCES sessions(id) ON DELETE CASCADE,
  local_engine_id TEXT NOT NULL CHECK (length(local_engine_id) BETWEEN 1 AND 64),
  updated_at TEXT NOT NULL
);
