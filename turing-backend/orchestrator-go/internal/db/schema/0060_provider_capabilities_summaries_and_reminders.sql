-- PROV-002 (Versioned provider capability records & frozen run snapshots),
-- MEM-014 (Durable, source-linked token-aware session summaries with cascade
-- and message-forgetting invalidation), and PRS-001 / F14 (Structured
-- prospective memory & reminders plus per-automation result push owner policy).

-- PROV-002: explicit capability metadata on external agents and frozen
-- per-run capability snapshots so later capability refreshes never rewrite
-- already-queued runs.
ALTER TABLE external_agents ADD COLUMN capabilities_json TEXT NOT NULL DEFAULT '';
ALTER TABLE agent_runs ADD COLUMN frozen_capabilities_json TEXT NOT NULL DEFAULT '';

-- MEM-014: durable, source-linked session summaries.
-- Summaries belong strictly to their session (ON DELETE CASCADE) and link to
-- every summarized source message through session_summary_sources. Deleting a
-- session cascades every summary; forgetting any single source message
-- invalidates and removes every summary derived from it via both transactional
-- cleanup and the BEFORE DELETE trigger below.
CREATE TABLE IF NOT EXISTS session_summaries (
  id TEXT PRIMARY KEY,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  up_to_sequence INTEGER NOT NULL CHECK (up_to_sequence >= 1),
  up_to_message_id TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
  summary_text TEXT NOT NULL CHECK (length(summary_text) > 0),
  source_count INTEGER NOT NULL CHECK (source_count >= 1),
  estimated_tokens INTEGER NOT NULL CHECK (estimated_tokens >= 0),
  model_provider TEXT NOT NULL DEFAULT '',
  model_name TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_session_summaries_session_seq
  ON session_summaries (session_id, up_to_sequence DESC, id DESC);

CREATE TABLE IF NOT EXISTS session_summary_sources (
  summary_id TEXT NOT NULL REFERENCES session_summaries(id) ON DELETE CASCADE,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  message_id TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
  message_sequence INTEGER NOT NULL CHECK (message_sequence >= 1),
  PRIMARY KEY (summary_id, message_id)
);

CREATE INDEX IF NOT EXISTS idx_session_summary_sources_message
  ON session_summary_sources (message_id);

CREATE INDEX IF NOT EXISTS idx_session_summary_sources_session
  ON session_summary_sources (session_id, message_sequence);

-- Defense-in-depth: any deletion of a summarized message invalidates every
-- derived summary citing it before ON DELETE CASCADE removes the join rows.
CREATE TRIGGER IF NOT EXISTS session_summaries_invalidate_on_message_delete
BEFORE DELETE ON messages
BEGIN
  DELETE FROM session_summaries
  WHERE id IN (
    SELECT summary_id FROM session_summary_sources WHERE message_id = OLD.id
  );
END;

-- Defense-in-depth: any overwrite of a summarized message's content (such as
-- 30-day watch excerpt expiry) invalidates every derived summary citing it so
-- expired or redacted text never persists inside a summary.
CREATE TRIGGER IF NOT EXISTS session_summaries_invalidate_on_message_content_update
AFTER UPDATE OF content ON messages
WHEN OLD.content <> NEW.content
BEGIN
  DELETE FROM session_summaries
  WHERE id IN (
    SELECT summary_id FROM session_summary_sources WHERE message_id = OLD.id
  );
END;

-- PRS-001: structured prospective memory & reminders (never prose hidden in
-- beliefs). Monotonic state_version + last_delivered_version enforces F14
-- at-most-once outward delivery per state version. Optional automation_id is
-- strictly a reference link and never grants or triggers unattended tool calls.
CREATE TABLE IF NOT EXISTS reminders (
  id TEXT PRIMARY KEY,
  title TEXT NOT NULL CHECK (length(title) > 0),
  body TEXT NOT NULL DEFAULT '',
  due_at TEXT NOT NULL CHECK (length(due_at) > 0),
  due_at_ns INTEGER NOT NULL CHECK (due_at_ns > 0),
  timezone TEXT NOT NULL CHECK (length(timezone) > 0),
  local_due_wall TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL CHECK (status IN (
    'pending', 'due', 'delivered', 'snoozed', 'completed', 'cancelled'
  )),
  state_version INTEGER NOT NULL DEFAULT 1 CHECK (state_version >= 1),
  last_delivered_version INTEGER NOT NULL DEFAULT 0 CHECK (last_delivered_version >= 0),
  last_delivered_at TEXT,
  delivery_status TEXT NOT NULL DEFAULT 'none' CHECK (delivery_status IN (
    'none', 'in_app_only', 'queued', 'sent', 'missed', 'refused', 'skipped_quiet'
  )),
  delivery_reason_code TEXT NOT NULL DEFAULT '',
  snoozed_until TEXT,
  snoozed_until_ns INTEGER,
  completed_at TEXT,
  cancelled_at TEXT,
  session_id TEXT REFERENCES sessions(id) ON DELETE SET NULL,
  automation_id TEXT REFERENCES automations(id) ON DELETE SET NULL,
  channel_binding_id TEXT REFERENCES channel_bindings(id) ON DELETE SET NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_reminders_due
  ON reminders (status, due_at_ns, id)
  WHERE status IN ('pending', 'snoozed');

CREATE INDEX IF NOT EXISTS idx_reminders_attention
  ON reminders (due_at_ns, id)
  WHERE status = 'due';

CREATE INDEX IF NOT EXISTS idx_reminders_status_due
  ON reminders (status, due_at_ns DESC, id ASC);

CREATE INDEX IF NOT EXISTS idx_reminders_channel_binding
  ON reminders (channel_binding_id)
  WHERE channel_binding_id IS NOT NULL;

-- Defense-in-depth (PRS-001 / F14): deleting a channel binding directly or via
-- session deletion cascades channel_deliveries away; surface any queued
-- reminder targeting that binding as explicitly missed in Needs-you instead of
-- stranding it in status='delivered', delivery_status='queued'.
CREATE TRIGGER IF NOT EXISTS reminders_surface_missed_on_binding_delete
BEFORE DELETE ON channel_bindings
BEGIN
  UPDATE reminders
  SET status = 'due',
      delivery_status = 'missed',
      delivery_reason_code = 'channel_binding_deleted',
      updated_at = strftime('%Y-%m-%dT%H:%M:%f000000Z', 'now')
  WHERE channel_binding_id = OLD.id
    AND status = 'delivered'
    AND delivery_status IN ('queued', 'pending');
END;

-- F14.2 / PRS-001: owner-controlled per-automation result push setting
-- (default: failures_only, never a model's judgement) and explicit single
-- channel destination (with zero fallback to other bindings).
ALTER TABLE automations ADD COLUMN result_push_policy TEXT NOT NULL DEFAULT 'failures_only'
  CHECK (result_push_policy IN ('never', 'failures_only', 'always'));
ALTER TABLE automations ADD COLUMN result_channel_binding_id TEXT REFERENCES channel_bindings(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_automations_result_channel_binding
  ON automations (result_channel_binding_id)
  WHERE result_channel_binding_id IS NOT NULL;

-- F14.2: durable per-run outward push decision so restart reconciliation never
-- re-sends after 7-day channel ledger pruning, never floods historical runs
-- when a binding is added/changed, and never replays quiet-suppressed runs.
ALTER TABLE automation_runs ADD COLUMN result_push_state TEXT NOT NULL DEFAULT ''
  CHECK (result_push_state IN ('', 'pending', 'enqueued', 'suppressed', 'ineligible'));
ALTER TABLE automation_runs ADD COLUMN result_push_decided_at TEXT;

CREATE INDEX IF NOT EXISTS idx_automation_runs_push_pending
  ON automation_runs (result_push_state, run_id)
  WHERE result_push_state = 'pending';
