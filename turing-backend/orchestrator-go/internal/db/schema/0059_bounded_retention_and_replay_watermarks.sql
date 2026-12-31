-- TUR-017: Per-session event replay watermarks and bounded retention sweep indexes.
--
-- event_sequence_high_water preserves the highest event sequence ever assigned
-- to a session even if all earlier events are pruned, so AppendEvent never
-- reuses a sequence number and ReplayEvents always reports the true latest
-- sequence.
--
-- events_pruned_through_sequence records the highest contiguous event sequence
-- prefix pruned by bounded retention. Any replay request with
-- after_sequence < events_pruned_through_sequence (when > 0) receives an
-- explicit resync_required / FailedPrecondition signal rather than silently
-- omitting pruned history.

ALTER TABLE sessions
  ADD COLUMN event_sequence_high_water INTEGER NOT NULL DEFAULT 0
  CHECK (event_sequence_high_water >= 0);

ALTER TABLE sessions
  ADD COLUMN events_pruned_through_sequence INTEGER NOT NULL DEFAULT 0
  CHECK (events_pruned_through_sequence >= 0);

UPDATE sessions
SET event_sequence_high_water = COALESCE(
  (SELECT MAX(e.sequence) FROM events e WHERE e.session_id = sessions.id),
  0
);

CREATE INDEX IF NOT EXISTS idx_events_created_at
  ON events(created_at, id);

CREATE INDEX IF NOT EXISTS idx_tool_calls_created_at
  ON tool_calls(created_at, id);

CREATE INDEX IF NOT EXISTS idx_memory_candidates_rejected_decided
  ON memory_candidates(state, decided_at, id)
  WHERE state IN ('rejected', 'withdrawn');

CREATE INDEX IF NOT EXISTS idx_session_deletions_completed_at
  ON session_deletions(state, deleted_at, session_id)
  WHERE state = 'completed';

CREATE INDEX IF NOT EXISTS idx_approval_deliveries_terminal_updated
  ON approval_deliveries(delivery_status, updated_at, approval_id)
  WHERE delivery_status IN ('delivered', 'superseded', 'gone');
