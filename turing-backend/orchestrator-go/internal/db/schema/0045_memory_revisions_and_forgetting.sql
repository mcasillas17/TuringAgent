-- MEM-009, MEM-010, MEM-011: local post-run candidate extraction provenance,
-- immutable belief revisions & supersession history, and single-fact /
-- single-message forgetting.

-- Track the active revision and optional cross-note supersession link on
-- indexed beliefs. Existing rows keep NULL, meaning active and un-superseded.
ALTER TABLE memory_notes ADD COLUMN current_revision_id TEXT;
ALTER TABLE memory_notes ADD COLUMN superseded_by_note_id TEXT
  REFERENCES memory_notes(id) ON DELETE SET NULL;
-- Independent durable marker of supersession so deleting the superseding note
-- (which sets superseded_by_note_id = NULL) never silently reactivates an
-- older belief without an explicit revert.
ALTER TABLE memory_notes ADD COLUMN superseded_at TEXT;

CREATE INDEX idx_memory_notes_superseded_by
  ON memory_notes (superseded_by_note_id)
  WHERE superseded_by_note_id IS NOT NULL;

-- Explicit run trigger origin so local post-run candidate extraction (MEM-009)
-- extracts strictly from owner-authored interactive chat turns and never from
-- external inbound MCP submissions, automations, or delegated tasks.
ALTER TABLE agent_runs ADD COLUMN trigger_origin TEXT NOT NULL DEFAULT 'chat'
  CHECK (trigger_origin IN ('chat', 'external_mcp', 'automation', 'delegation'));

-- Immutable revision and supersession log for beliefs (MEM-010).
-- Every promotion, supersession, revert, or reconciled external edit appends a
-- new row; history is never rewritten. Cascades with its owning memory_notes
-- row so single-fact deletion removes all revision history cleanly.
CREATE TABLE memory_note_revisions (
  id TEXT PRIMARY KEY NOT NULL,
  note_id TEXT NOT NULL REFERENCES memory_notes(id) ON DELETE CASCADE,
  revision_number INTEGER NOT NULL CHECK (revision_number > 0),
  action TEXT NOT NULL CHECK (action IN ('promoted', 'superseded', 'reverted', 'reconciled')),
  actor_type TEXT NOT NULL CHECK (actor_type IN ('client', 'system')),
  preimage_hash TEXT NOT NULL,
  postimage_hash TEXT NOT NULL CHECK (length(postimage_hash) > 0),
  content TEXT NOT NULL CHECK (length(CAST(content AS BLOB)) <= 524288),
  parent_revision_id TEXT REFERENCES memory_note_revisions(id) ON DELETE SET NULL,
  supersedes_note_id TEXT REFERENCES memory_notes(id) ON DELETE SET NULL,
  reason TEXT NOT NULL DEFAULT '' CHECK (length(CAST(reason AS BLOB)) <= 512),
  created_at TEXT NOT NULL,
  UNIQUE (note_id, revision_number)
);

CREATE INDEX idx_memory_note_revisions_note_rev
  ON memory_note_revisions (note_id, revision_number DESC);

-- Supporting conversation/message evidence for a specific belief revision.
-- Holds only hashes (never raw prose) and cascades from the revision, the
-- session, and the originating message so forgetting removes every citation.
CREATE TABLE memory_note_revision_evidence (
  id TEXT PRIMARY KEY NOT NULL,
  revision_id TEXT NOT NULL REFERENCES memory_note_revisions(id) ON DELETE CASCADE,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  source_message_id TEXT REFERENCES messages(id) ON DELETE CASCADE,
  excerpt_hash TEXT NOT NULL,
  created_at TEXT NOT NULL,
  UNIQUE (revision_id, session_id)
);

CREATE INDEX idx_memory_note_revision_evidence_rev
  ON memory_note_revision_evidence (revision_id);
CREATE INDEX idx_memory_note_revision_evidence_session
  ON memory_note_revision_evidence (session_id);
CREATE INDEX idx_memory_note_revision_evidence_message
  ON memory_note_revision_evidence (source_message_id)
  WHERE source_message_id IS NOT NULL;

-- Link candidates and note evidence to the originating message (when known) so
-- single-message deletion (MEM-011) can withdraw derived inbox proposals and
-- provenance without deleting the entire conversation.
ALTER TABLE memory_candidates ADD COLUMN source_message_id TEXT
  REFERENCES messages(id) ON DELETE CASCADE;
ALTER TABLE memory_candidates ADD COLUMN origin TEXT NOT NULL DEFAULT 'tool'
  CHECK (origin IN ('tool', 'auto_extract', 'external_mcp'));

CREATE INDEX idx_memory_candidates_source_message
  ON memory_candidates (source_message_id)
  WHERE source_message_id IS NOT NULL;

ALTER TABLE memory_evidence ADD COLUMN source_message_id TEXT
  REFERENCES messages(id) ON DELETE CASCADE;

CREATE INDEX idx_memory_evidence_source_message
  ON memory_evidence (source_message_id)
  WHERE source_message_id IS NOT NULL;
