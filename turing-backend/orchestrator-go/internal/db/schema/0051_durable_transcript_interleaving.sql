-- EVT-001: durable transcript interleaving anchor on messages and index for
-- page-scoped run event projection.
--
-- messages.event_sequence anchors each message row into the session's monotonic
-- events.sequence space (0 when absent on legacy rows with no associated
-- events) so messages, partial/final assistant text segments, tool calls, run
-- notices, and approvals reconstruct in exact live chronological order without
-- duplicating agent_runs lifecycle truth.
ALTER TABLE messages ADD COLUMN event_sequence INTEGER NOT NULL DEFAULT 0 CHECK (event_sequence >= 0);

-- Page-scoped transcript projection fetches events only for the bounded set of
-- runs present on a ListMessages page, in ascending event sequence order.
-- Created ahead of the backfill updates so both backfills use index probes.
CREATE INDEX IF NOT EXISTS idx_events_session_run_seq
  ON events(session_id, run_id, sequence)
  WHERE run_id IS NOT NULL;

-- Backfill correlated assistant messages to the earliest durable event of
-- their run (typically agent.run.queued).
UPDATE messages
SET event_sequence = COALESCE((
  SELECT MIN(e.sequence)
  FROM events e
  WHERE e.session_id = messages.session_id
    AND e.run_id = messages.run_id
), 0)
WHERE run_id IS NOT NULL
  AND event_sequence = 0;

-- Backfill user and orchestrator-authored anchor messages referenced by
-- agent_runs.user_message_id using per-run index seeks on idx_events_run
-- rather than scanning every event in the session.
UPDATE messages
SET event_sequence = COALESCE((
  SELECT MIN((
    SELECT MIN(e.sequence)
    FROM events e
    WHERE e.run_id = r.id
  ))
  FROM agent_runs r
  WHERE r.session_id = messages.session_id
    AND r.user_message_id = messages.id
), 0)
WHERE run_id IS NULL
  AND event_sequence = 0
  AND EXISTS (
    SELECT 1
    FROM agent_runs r
    WHERE r.user_message_id = messages.id
      AND r.session_id = messages.session_id
  );
