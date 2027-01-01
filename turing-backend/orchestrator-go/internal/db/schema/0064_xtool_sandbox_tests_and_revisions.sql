-- XTOOL-001/XTOOL-002 hardening: hash-bound pre-approval sandbox test summaries
-- and immutable approved/applied revision history for compare-and-set rollback.

ALTER TABLE xtool_candidates ADD COLUMN last_test_source_sha256 TEXT NOT NULL DEFAULT ''
  CHECK (last_test_source_sha256 = '' OR length(last_test_source_sha256) = 64);
ALTER TABLE xtool_candidates ADD COLUMN last_test_passed INTEGER NOT NULL DEFAULT 0
  CHECK (last_test_passed IN (0, 1));
ALTER TABLE xtool_candidates ADD COLUMN last_test_passed_count INTEGER NOT NULL DEFAULT 0
  CHECK (last_test_passed_count >= 0);
ALTER TABLE xtool_candidates ADD COLUMN last_test_failed_count INTEGER NOT NULL DEFAULT 0
  CHECK (last_test_failed_count >= 0);
ALTER TABLE xtool_candidates ADD COLUMN last_test_exit_code INTEGER NOT NULL DEFAULT 0;
ALTER TABLE xtool_candidates ADD COLUMN last_test_duration_ms INTEGER NOT NULL DEFAULT 0
  CHECK (last_test_duration_ms >= 0);
ALTER TABLE xtool_candidates ADD COLUMN last_test_output_preview TEXT NOT NULL DEFAULT ''
  CHECK (length(CAST(last_test_output_preview AS BLOB)) <= 4096);
ALTER TABLE xtool_candidates ADD COLUMN last_test_sandbox_mode TEXT NOT NULL DEFAULT ''
  CHECK (last_test_sandbox_mode IN ('', 'subprocess', 'container'));
ALTER TABLE xtool_candidates ADD COLUMN last_test_network_isolated INTEGER NOT NULL DEFAULT 0
  CHECK (last_test_network_isolated IN (0, 1));
ALTER TABLE xtool_candidates ADD COLUMN last_test_at TEXT;

CREATE TABLE IF NOT EXISTS xtool_revisions (
  id TEXT PRIMARY KEY,
  candidate_id TEXT NOT NULL REFERENCES xtool_candidates(id) ON DELETE CASCADE,
  revision_number INTEGER NOT NULL CHECK (revision_number >= 1),
  source_sha256 TEXT NOT NULL CHECK (length(source_sha256) = 64),
  manifest_json TEXT NOT NULL
    CHECK (json_valid(manifest_json) AND json_type(manifest_json) = 'object'),
  display_name TEXT NOT NULL CHECK (length(display_name) > 0),
  description TEXT NOT NULL CHECK (length(description) > 0),
  runtime TEXT NOT NULL CHECK (runtime IN ('posix_sh', 'python3')),
  input_schema_json TEXT NOT NULL CHECK (length(input_schema_json) > 0),
  source_code TEXT NOT NULL CHECK (length(source_code) > 0),
  declared_env_json TEXT NOT NULL DEFAULT '[]'
    CHECK (json_valid(declared_env_json) AND json_type(declared_env_json) = 'array'),
  timeout_ms INTEGER NOT NULL CHECK (timeout_ms >= 1000 AND timeout_ms <= 60000),
  max_output_bytes INTEGER NOT NULL CHECK (max_output_bytes >= 1024 AND max_output_bytes <= 65536),
  scan_findings_json TEXT NOT NULL DEFAULT '[]'
    CHECK (json_valid(scan_findings_json) AND json_type(scan_findings_json) = 'array'),
  action TEXT NOT NULL CHECK (action IN ('approved', 'rolled_back')),
  actor_type TEXT NOT NULL DEFAULT 'client' CHECK (length(actor_type) > 0),
  actor_id TEXT NOT NULL DEFAULT '',
  rolled_back_from_revision_id TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  created_at_ns INTEGER NOT NULL CHECK (created_at_ns > 0),
  UNIQUE (candidate_id, revision_number)
);

CREATE INDEX IF NOT EXISTS idx_xtool_revisions_candidate_order
  ON xtool_revisions (candidate_id, revision_number DESC, id ASC);

CREATE TRIGGER xtool_revisions_immutable_update
BEFORE UPDATE ON xtool_revisions
BEGIN
  SELECT RAISE(ABORT, 'xtool_revisions rows are immutable');
END;

INSERT INTO xtool_revisions (
  id, candidate_id, revision_number, source_sha256, manifest_json,
  display_name, description, runtime, input_schema_json, source_code,
  declared_env_json, timeout_ms, max_output_bytes, scan_findings_json,
  action, actor_type, actor_id, rolled_back_from_revision_id,
  created_at, created_at_ns
)
SELECT
  'xtr_mig_' || id,
  id,
  1,
  approved_source_sha256,
  json_object(
    'declared_env', json(declared_env_json),
    'description', description,
    'display_name', display_name,
    'input_schema_json', input_schema_json,
    'max_output_bytes', max_output_bytes,
    'name', name,
    'runtime', runtime,
    'source_sha256', approved_source_sha256,
    'timeout_ms', timeout_ms
  ),
  display_name,
  description,
  runtime,
  input_schema_json,
  source_code,
  declared_env_json,
  timeout_ms,
  max_output_bytes,
  scan_findings_json,
  'approved',
  'system',
  '',
  '',
  COALESCE(approved_at, updated_at),
  created_at_ns
FROM xtool_candidates
WHERE status = 'approved' AND approved_source_sha256 = source_sha256;
