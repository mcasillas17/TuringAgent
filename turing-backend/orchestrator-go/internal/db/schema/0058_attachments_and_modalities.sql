-- MOD-001 / MOD-002 / MOD-003: Typed attachments with confined local staging,
-- explicit retention, derived audio transcripts, vision capability declarations
-- on external agents, and attachment egress decision bindings.
CREATE TABLE attachments (
  id TEXT PRIMARY KEY,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  message_id TEXT REFERENCES messages(id) ON DELETE CASCADE,
  kind TEXT NOT NULL CHECK (kind IN ('image', 'audio', 'file')),
  mime_type TEXT NOT NULL,
  display_name TEXT NOT NULL,
  size_bytes INTEGER NOT NULL CHECK (size_bytes > 0),
  sha256 TEXT NOT NULL,
  storage_rel_path TEXT NOT NULL UNIQUE,
  retention TEXT NOT NULL CHECK (retention IN ('session', 'ephemeral')),
  width INTEGER NOT NULL DEFAULT 0 CHECK (width >= 0),
  height INTEGER NOT NULL DEFAULT 0 CHECK (height >= 0),
  transcript TEXT NOT NULL DEFAULT '',
  metadata_stripped INTEGER NOT NULL DEFAULT 0 CHECK (metadata_stripped IN (0, 1)),
  state TEXT NOT NULL DEFAULT 'staged' CHECK (state IN ('staged', 'bound', 'deleting', 'delete_failed')),
  created_at TEXT NOT NULL,
  expires_at TEXT
);

CREATE INDEX idx_attachments_session_created
  ON attachments(session_id, created_at, id);
CREATE INDEX idx_attachments_message
  ON attachments(message_id) WHERE message_id IS NOT NULL;
CREATE INDEX idx_attachments_expiry
  ON attachments(expires_at) WHERE expires_at IS NOT NULL;

ALTER TABLE external_agents
  ADD COLUMN supports_vision INTEGER NOT NULL DEFAULT 0 CHECK (supports_vision IN (0, 1));

ALTER TABLE run_egress_decisions
  ADD COLUMN attachment_snapshot_fingerprint TEXT NOT NULL DEFAULT '';
ALTER TABLE run_egress_decisions
  ADD COLUMN image_attachment_count INTEGER NOT NULL DEFAULT 0 CHECK (image_attachment_count >= 0);
ALTER TABLE run_egress_decisions
  ADD COLUMN audio_attachment_count INTEGER NOT NULL DEFAULT 0 CHECK (audio_attachment_count >= 0);
ALTER TABLE run_egress_decisions
  ADD COLUMN file_attachment_count INTEGER NOT NULL DEFAULT 0 CHECK (file_attachment_count >= 0);
