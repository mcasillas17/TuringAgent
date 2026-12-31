-- MEM-008 + MEM-017: per-session memory controls, sensitivity classes on
-- indexed memory notes/candidates, and destination-specific sensitivity
-- overrides.

-- Explicit sensitivity class for accepted beliefs and pending proposals.
-- Existing rows fail closed to 'local_only', so nothing leaves the machine
-- unless explicitly marked remote_ok/agent_shareable or overridden per
-- destination.
ALTER TABLE memory_notes ADD COLUMN sensitivity TEXT NOT NULL DEFAULT 'local_only'
  CHECK (sensitivity IN ('local_only', 'remote_ok', 'agent_shareable'));

CREATE INDEX idx_memory_notes_status_sensitivity
  ON memory_notes (status, sensitivity);

ALTER TABLE memory_candidates ADD COLUMN sensitivity TEXT NOT NULL DEFAULT 'local_only'
  CHECK (sensitivity IN ('local_only', 'remote_ok', 'agent_shareable'));

-- Per-session memory controls (MEM-008). Every channel column is nullable:
-- NULL inherits the global memory setting; 0 disables and 1 enables (still
-- bounded by the global ceiling). Cascades with its session.
CREATE TABLE session_memory_settings (
  session_id TEXT PRIMARY KEY NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  memory_enabled INTEGER CHECK (memory_enabled IS NULL OR memory_enabled IN (0, 1)),
  persona_enabled INTEGER CHECK (persona_enabled IS NULL OR persona_enabled IN (0, 1)),
  profile_enabled INTEGER CHECK (profile_enabled IS NULL OR profile_enabled IN (0, 1)),
  belief_enabled INTEGER CHECK (belief_enabled IS NULL OR belief_enabled IN (0, 1)),
  recall_enabled INTEGER CHECK (recall_enabled IS NULL OR recall_enabled IN (0, 1)),
  updated_at TEXT NOT NULL
);

-- Explicit destination-specific sensitivity overrides (MEM-017). Contains no
-- conversation or note prose: only target identity, destination identity, and
-- the user's explicit allow/deny decision.
CREATE TABLE memory_sensitivity_overrides (
  id TEXT PRIMARY KEY NOT NULL,
  target_kind TEXT NOT NULL CHECK (target_kind IN ('note', 'persona', 'profile')),
  target_id TEXT NOT NULL CHECK (length(target_id) > 0 AND length(target_id) <= 128),
  destination_kind TEXT NOT NULL CHECK (destination_kind IN ('remote_model', 'channel', 'mcp_export', 'a2a')),
  destination TEXT NOT NULL CHECK (length(destination) > 0 AND length(destination) <= 512),
  allowed INTEGER NOT NULL CHECK (allowed IN (0, 1)),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  UNIQUE (target_kind, target_id, destination_kind, destination)
);

CREATE INDEX idx_memory_sensitivity_overrides_lookup
  ON memory_sensitivity_overrides (destination_kind, destination, target_kind, target_id);
