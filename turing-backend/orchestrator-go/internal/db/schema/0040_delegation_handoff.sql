-- Parent <-> child sandbox artifact handoff state on delegations.
-- handoff_files_json records the normalized logical paths copied read-only
-- from the parent session into the child's run workspace (and excluded from
-- child -> parent return promotion). handoff_state holds a child job from
-- being claimed while its copy is in flight ('pending'), releases it once
-- copied ('ready'), or marks a failed handoff ('failed'); '' means no files
-- were handed off.
ALTER TABLE delegations ADD COLUMN handoff_files_json TEXT NOT NULL DEFAULT '[]';
ALTER TABLE delegations ADD COLUMN handoff_state TEXT NOT NULL DEFAULT ''
  CHECK (handoff_state IN ('', 'pending', 'ready', 'failed'));
