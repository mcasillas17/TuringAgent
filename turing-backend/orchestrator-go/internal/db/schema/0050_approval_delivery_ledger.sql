-- Durable approval decision delivery ledger (TUR-024 / F21).
-- One row per approval, coalesced by (approval_id) and carrying the exact
-- waiter identity (approval_id, run_id, assignment_id, attempt, state_version)
-- plus a monotonic generation fence so a newer state version supersedes any
-- in-flight attempt, a deferral never counts as a failed attempt, and a gone
-- record stays content-free (never storing tokens or bodies) and is never
-- queued again.
CREATE TABLE IF NOT EXISTS approval_deliveries (
  approval_id TEXT PRIMARY KEY NOT NULL REFERENCES approvals(id) ON DELETE CASCADE,
  run_id TEXT NOT NULL REFERENCES agent_runs(id) ON DELETE CASCADE,
  assignment_id TEXT NOT NULL DEFAULT '',
  attempt INTEGER NOT NULL DEFAULT 0 CHECK (attempt >= 0),
  state_version INTEGER NOT NULL CHECK (state_version >= 1),
  generation INTEGER NOT NULL DEFAULT 1 CHECK (generation >= 1),
  approval_status TEXT NOT NULL CHECK (approval_status IN ('approved','denied','expired')),
  delivery_status TEXT NOT NULL DEFAULT 'pending' CHECK (delivery_status IN ('pending','sent','delivered','superseded','gone')),
  failed_attempts INTEGER NOT NULL DEFAULT 0 CHECK (failed_attempts >= 0),
  deferred_count INTEGER NOT NULL DEFAULT 0 CHECK (deferred_count >= 0),
  last_error_code TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  last_sent_at TEXT,
  delivered_at TEXT
);

CREATE INDEX IF NOT EXISTS idx_approval_deliveries_deliverable
  ON approval_deliveries(delivery_status, updated_at, approval_id)
  WHERE delivery_status IN ('pending', 'sent');

CREATE INDEX IF NOT EXISTS idx_approval_deliveries_run
  ON approval_deliveries(run_id, delivery_status);
