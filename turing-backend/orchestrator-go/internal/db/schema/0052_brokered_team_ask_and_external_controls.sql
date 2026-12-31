-- AGT-004 (brokered specialist requests), flow-taint persistence, and
-- external-agent opt-in recall / local-specialist delegation controls.

-- Brokered specialist requests (`team.ask`) record who asked whom, the root
-- chat turn owning the request tree, nesting depth, optional specialist
-- continuation run carrying the final answer, and inherited/acquired flow
-- taint labels (for fail-closed private-to-egress enforcement).
ALTER TABLE delegations ADD COLUMN asked_by_delegation_id TEXT
  REFERENCES delegations(id) ON DELETE CASCADE;
ALTER TABLE delegations ADD COLUMN root_run_id TEXT NOT NULL DEFAULT '';
ALTER TABLE delegations ADD COLUMN depth INTEGER NOT NULL DEFAULT 1
  CHECK (depth >= 1);
ALTER TABLE delegations ADD COLUMN result_run_id TEXT
  REFERENCES agent_runs(id) ON DELETE CASCADE;
ALTER TABLE delegations ADD COLUMN taint_labels_json TEXT NOT NULL DEFAULT '[]';

UPDATE delegations
SET root_run_id = parent_run_id
WHERE root_run_id = '';

CREATE INDEX idx_delegations_root_run
  ON delegations (root_run_id, created_at, id);

CREATE INDEX idx_delegations_asked_by
  ON delegations (asked_by_delegation_id)
  WHERE asked_by_delegation_id IS NOT NULL;

CREATE UNIQUE INDEX idx_delegations_result_run
  ON delegations (result_run_id)
  WHERE result_run_id IS NOT NULL;

-- Durable run-level flow taint labels (for example, local_only_memory when
-- memory.search / memory.read returns a local_only belief). Checked fail-closed
-- before brokering requests to egress-capable specialists.
ALTER TABLE agent_runs ADD COLUMN flow_taint_json TEXT NOT NULL DEFAULT '[]';

-- Consent-gated opt-in controls for ExternalAgent-routed conversations.
-- Both default OFF (NULL or 0) and require explicit opt-in (1) plus per-run
-- PrepareRemoteEgress acknowledgment.
ALTER TABLE session_memory_settings ADD COLUMN external_recall_enabled INTEGER
  CHECK (external_recall_enabled IS NULL OR external_recall_enabled IN (0, 1));
ALTER TABLE session_memory_settings ADD COLUMN external_delegation_enabled INTEGER
  CHECK (external_delegation_enabled IS NULL OR external_delegation_enabled IN (0, 1));
