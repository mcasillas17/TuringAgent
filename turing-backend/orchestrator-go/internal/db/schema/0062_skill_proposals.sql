-- SKL-003 & SKL-004: Self-authored skill candidates and improvement proposals.
--
-- Proposed SKILL.md bytes and bundle files live strictly inside SKL-002's
-- confined quarantine directory (SKILLS_ROOT/.turing-quarantine/staged/<import_id>/)
-- and are never written directly into active skills/ or stored as active content
-- rows here. This table stores only provenance, compare-and-set preimage hashes,
-- bounded rationale/evidence/regression metadata, and lifecycle state so pending
-- drafts surface in the Needs-you queue (AttentionService) and link to reversible
-- rollback snapshots.

CREATE TABLE skill_proposals (
  id TEXT PRIMARY KEY,
  proposal_kind TEXT NOT NULL CHECK (proposal_kind IN ('candidate', 'improvement')),
  skill_id TEXT NOT NULL CHECK (length(trim(skill_id)) > 0),
  import_id TEXT NOT NULL UNIQUE CHECK (length(trim(import_id)) > 0),
  bundle_hash TEXT NOT NULL CHECK (length(bundle_hash) = 64),
  base_revision_sha256 TEXT NOT NULL DEFAULT ''
    CHECK (
      (proposal_kind = 'candidate' AND base_revision_sha256 = '') OR
      (proposal_kind = 'improvement' AND length(base_revision_sha256) = 64)
    ),
  base_bundle_hash TEXT NOT NULL DEFAULT '',
  source_session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  source_run_id TEXT NOT NULL DEFAULT '',
  source_tool_call_id TEXT NOT NULL DEFAULT '',
  source_message_ids_json TEXT NOT NULL DEFAULT '[]'
    CHECK (json_valid(source_message_ids_json) AND json_type(source_message_ids_json) = 'array'),
  rationale TEXT NOT NULL DEFAULT ''
    CHECK (length(CAST(rationale AS BLOB)) <= 4096),
  evidence_summary TEXT NOT NULL DEFAULT ''
    CHECK (length(CAST(evidence_summary AS BLOB)) <= 4096),
  repeated_workflow_runs INTEGER NOT NULL DEFAULT 0 CHECK (repeated_workflow_runs >= 0),
  regression_examples_json TEXT NOT NULL DEFAULT '[]'
    CHECK (
      json_valid(regression_examples_json) AND
      json_type(regression_examples_json) = 'array' AND
      length(CAST(regression_examples_json AS BLOB)) <= 16384
    ),
  capability_changed INTEGER NOT NULL DEFAULT 0 CHECK (capability_changed IN (0, 1)),
  added_requires_json TEXT NOT NULL DEFAULT '[]'
    CHECK (json_valid(added_requires_json) AND json_type(added_requires_json) = 'array'),
  removed_requires_json TEXT NOT NULL DEFAULT '[]'
    CHECK (json_valid(removed_requires_json) AND json_type(removed_requires_json) = 'array'),
  status TEXT NOT NULL CHECK (status IN ('pending', 'installed', 'discarded', 'rolled_back', 'withdrawn')),
  rollback_id TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  created_at_ns INTEGER NOT NULL CHECK (created_at_ns > 0),
  updated_at TEXT NOT NULL,
  resolved_at TEXT,
  CHECK (
    (status = 'pending' AND resolved_at IS NULL) OR
    (status <> 'pending' AND resolved_at IS NOT NULL)
  )
);

CREATE INDEX IF NOT EXISTS idx_skill_proposals_pending_attention
  ON skill_proposals(created_at_ns DESC, id ASC)
  WHERE status = 'pending';

CREATE INDEX IF NOT EXISTS idx_skill_proposals_skill_status
  ON skill_proposals(skill_id, status, created_at_ns DESC);

CREATE INDEX IF NOT EXISTS idx_skill_proposals_session_pending
  ON skill_proposals(source_session_id)
  WHERE status = 'pending';

CREATE UNIQUE INDEX IF NOT EXISTS idx_skill_proposals_run_tool_call
  ON skill_proposals(source_run_id, source_tool_call_id)
  WHERE source_run_id <> '' AND source_tool_call_id <> '';
