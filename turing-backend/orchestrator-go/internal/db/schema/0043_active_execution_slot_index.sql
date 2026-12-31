-- AGT-000: index active executions per agent so multi-slot claim accounting
-- (total active slots and unattended-reserve accounting) visits only the
-- handful of currently executing runs rather than scanning historical runs.
CREATE INDEX IF NOT EXISTS idx_runs_agent_execution_active
  ON agent_runs (agent_id, worker_id, id)
  WHERE execution_active = 1;
