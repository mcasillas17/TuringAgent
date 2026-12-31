-- PRO-001 (Observe-first proactive GitHub intake), TUR-028b (owner quiet switch
-- watch gates), and F20 (write-ahead GitHub comment hash & issue link).

-- F20: write-ahead ledger of GitHub comment writes.
--
-- run_id and session_id are plain values with no foreign key so deleting a
-- conversation never deletes the loop guard's body hash before its 30-day
-- retention window ends. repository holds the owner-approved "owner/repo"
-- strictly for building the uncertain-outcome notice link; the loop guard
-- matches by comment_id or (issue_number, body_sha256) in any state other than
-- 'rejected', so repository renames or rotated connections never defeat it.
CREATE TABLE IF NOT EXISTS integration_writes (
  id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL,
  session_id TEXT NOT NULL,
  repository TEXT NOT NULL,
  issue_number INTEGER NOT NULL,
  comment_id INTEGER,
  body_sha256 TEXT NOT NULL,
  state TEXT NOT NULL CHECK (state IN ('pending', 'posted', 'uncertain', 'rejected')),
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_integration_writes_issue_hash
  ON integration_writes (issue_number, body_sha256);

CREATE INDEX IF NOT EXISTS idx_integration_writes_comment_id
  ON integration_writes (comment_id)
  WHERE comment_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_integration_writes_pending
  ON integration_writes (state)
  WHERE state = 'pending';

CREATE INDEX IF NOT EXISTS idx_integration_writes_created_at
  ON integration_writes (created_at);

-- PRO-001: owner-authored proactive GitHub watches. Every watch starts
-- disabled in observe mode. generation increments on every enable, disable, or
-- scope edit so an in-flight poll commits nothing across a boundary change.
CREATE TABLE IF NOT EXISTS watches (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  connection_id TEXT NOT NULL,
  enabled INTEGER NOT NULL DEFAULT 0 CHECK (enabled IN (0, 1)),
  mode TEXT NOT NULL DEFAULT 'observe' CHECK (mode IN ('observe', 'auto')),
  actor_scope TEXT NOT NULL DEFAULT 'listed' CHECK (actor_scope IN ('listed', 'anyone')),
  event_kinds_json TEXT NOT NULL DEFAULT '["issue","pull_request","comment"]',
  listed_actors_json TEXT NOT NULL DEFAULT '[]',
  poll_interval_seconds INTEGER NOT NULL DEFAULT 300 CHECK (poll_interval_seconds >= 60),
  max_admitted_per_hour INTEGER NOT NULL DEFAULT 60 CHECK (max_admitted_per_hour >= 1 AND max_admitted_per_hour <= 1000),
  max_receipts_per_hour INTEGER NOT NULL DEFAULT 1000 CHECK (max_receipts_per_hour >= 1 AND max_receipts_per_hour <= 1000),
  excerpt_bytes INTEGER NOT NULL DEFAULT 0 CHECK (excerpt_bytes >= 0),
  enabled_at TEXT,
  generation INTEGER NOT NULL DEFAULT 1,
  last_repository_begun INTEGER NOT NULL DEFAULT -1,
  next_poll_at TEXT,
  rate_limit_backoff_count INTEGER NOT NULL DEFAULT 0,
  suspended INTEGER NOT NULL DEFAULT 0 CHECK (suspended IN (0, 1)),
  suspended_cause TEXT NOT NULL DEFAULT '',
  suspended_at TEXT,
  stale_skipped_count INTEGER NOT NULL DEFAULT 0,
  malformed_skipped_count INTEGER NOT NULL DEFAULT 0,
  deleting INTEGER NOT NULL DEFAULT 0 CHECK (deleting IN (0, 1)),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_watches_name_unique
  ON watches (name COLLATE NOCASE);

CREATE INDEX IF NOT EXISTS idx_watches_due
  ON watches (enabled, suspended, deleting, next_poll_at);

CREATE INDEX IF NOT EXISTS idx_watches_suspended_attention
  ON watches (suspended_at, id)
  WHERE enabled = 1 AND suspended = 1 AND deleting = 0;

-- Watched repositories addressed by GitHub's immutable numeric repository id.
-- display_name is the last-seen "owner/repo", refreshed by id on poll.
CREATE TABLE IF NOT EXISTS watch_repositories (
  watch_id TEXT NOT NULL REFERENCES watches(id) ON DELETE CASCADE,
  repo_id INTEGER NOT NULL,
  display_name TEXT NOT NULL,
  position INTEGER NOT NULL,
  added_at TEXT NOT NULL,
  PRIMARY KEY (watch_id, repo_id)
);

CREATE INDEX IF NOT EXISTS idx_watch_repositories_order
  ON watch_repositories (watch_id, position);

-- Per-(watch, repo, stream) cursor, ETag validators, and failure streaks (F10).
CREATE TABLE IF NOT EXISTS watch_stream_states (
  watch_id TEXT NOT NULL REFERENCES watches(id) ON DELETE CASCADE,
  repo_id INTEGER NOT NULL,
  stream TEXT NOT NULL CHECK (stream IN ('issues', 'comments')),
  since TEXT NOT NULL,
  started_at TEXT NOT NULL,
  validators_json TEXT NOT NULL DEFAULT '[]',
  failed_polls INTEGER NOT NULL DEFAULT 0,
  access_failures INTEGER NOT NULL DEFAULT 0,
  consecutive_behind INTEGER NOT NULL DEFAULT 0,
  in_backlog INTEGER NOT NULL DEFAULT 0 CHECK (in_backlog IN (0, 1)),
  last_status_code INTEGER NOT NULL DEFAULT 0,
  last_skipped_from TEXT NOT NULL DEFAULT '',
  last_skipped_to TEXT NOT NULL DEFAULT '',
  behind_polls_total INTEGER NOT NULL DEFAULT 0,
  updated_at TEXT NOT NULL,
  PRIMARY KEY (watch_id, repo_id, stream)
);

-- One row per (watch, external GitHub thread): holds the thread's open
-- proposal, its current confined thread session, and sticky dismissal state
-- (F17: dismissed_at + monotonic dismiss_generation).
CREATE TABLE IF NOT EXISTS watch_threads (
  id TEXT PRIMARY KEY,
  watch_id TEXT NOT NULL REFERENCES watches(id) ON DELETE CASCADE,
  repo_id INTEGER NOT NULL,
  issue_number INTEGER NOT NULL,
  thread_key TEXT NOT NULL,
  repo_display_name TEXT NOT NULL DEFAULT '',
  session_id TEXT REFERENCES sessions(id) ON DELETE SET NULL,
  session_auto_runs INTEGER NOT NULL DEFAULT 0,
  session_withdraw_at TEXT,
  proposal_status TEXT NOT NULL DEFAULT 'none' CHECK (proposal_status IN ('none', 'open', 'accepted', 'dismissed', 'expired')),
  proposal_event_id TEXT NOT NULL DEFAULT '',
  proposal_matched_automation_ids_json TEXT NOT NULL DEFAULT '[]',
  proposal_reason TEXT NOT NULL DEFAULT '',
  proposal_opened_at TEXT,
  dismissed_at TEXT,
  dismiss_generation INTEGER NOT NULL DEFAULT 0,
  dismiss_sweep_pending INTEGER NOT NULL DEFAULT 0 CHECK (dismiss_sweep_pending IN (0, 1)),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  UNIQUE (watch_id, thread_key)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_watch_threads_session_id
  ON watch_threads (session_id)
  WHERE session_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_watch_threads_open_proposals
  ON watch_threads (proposal_opened_at, id)
  WHERE proposal_status = 'open' AND dismissed_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_watch_threads_dismiss_sweep
  ON watch_threads (watch_id, thread_key)
  WHERE dismiss_sweep_pending = 1;

CREATE INDEX IF NOT EXISTS idx_watch_threads_withdraw
  ON watch_threads (session_withdraw_at)
  WHERE session_withdraw_at IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_watch_threads_proposal_event
  ON watch_threads (proposal_event_id)
  WHERE proposal_status = 'open';

-- Source-event ledger: admitted events hold bounded, credential-redacted
-- excerpts (<= 16 KiB) with SHA-256 excerpt_revision; refused events store
-- only a content-free receipt swept after 24 hours.
CREATE TABLE IF NOT EXISTS watch_events (
  id TEXT PRIMARY KEY,
  watch_id TEXT NOT NULL REFERENCES watches(id) ON DELETE CASCADE,
  repo_id INTEGER NOT NULL,
  resource_id TEXT NOT NULL,
  platform_event_id TEXT NOT NULL,
  thread_key TEXT NOT NULL,
  issue_number INTEGER NOT NULL,
  event_kind TEXT NOT NULL CHECK (event_kind IN ('issue', 'pull_request', 'comment')),
  outcome TEXT NOT NULL CHECK (outcome IN ('admitted', 'refused')),
  refusal_reason TEXT NOT NULL DEFAULT '',
  author_id INTEGER NOT NULL DEFAULT 0,
  author_login TEXT NOT NULL DEFAULT '',
  author_is_bot INTEGER NOT NULL DEFAULT 0 CHECK (author_is_bot IN (0, 1)),
  labels_json TEXT NOT NULL DEFAULT '[]',
  excerpt TEXT NOT NULL DEFAULT '',
  excerpt_revision TEXT NOT NULL DEFAULT '',
  excerpt_held INTEGER NOT NULL DEFAULT 0 CHECK (excerpt_held IN (0, 1)),
  excerpt_bytes INTEGER NOT NULL DEFAULT 0 CHECK (excerpt_bytes >= 0),
  observe_only INTEGER NOT NULL DEFAULT 0 CHECK (observe_only IN (0, 1)),
  dismiss_generation INTEGER NOT NULL DEFAULT 0,
  source_created_at TEXT NOT NULL DEFAULT '',
  source_updated_at TEXT NOT NULL DEFAULT '',
  started_run_at TEXT,
  created_at TEXT NOT NULL,
  UNIQUE (watch_id, platform_event_id)
);

CREATE INDEX IF NOT EXISTS idx_watch_events_refusal_sweep
  ON watch_events (created_at)
  WHERE outcome = 'refused';

CREATE INDEX IF NOT EXISTS idx_watch_events_excerpt_sweep
  ON watch_events (created_at)
  WHERE outcome = 'admitted' AND excerpt_held = 1;

CREATE INDEX IF NOT EXISTS idx_watch_events_dismiss_sweep
  ON watch_events (watch_id, thread_key, dismiss_generation)
  WHERE outcome = 'admitted' AND excerpt_held = 1;

CREATE INDEX IF NOT EXISTS idx_watch_events_watch_hourly
  ON watch_events (watch_id, outcome, created_at);

-- Independent 30-day copy-cut records for watch_event messages written into
-- thread sessions (survives watch deletion after Treat as normal conversation).
CREATE TABLE IF NOT EXISTS watch_event_expiries (
  message_id TEXT PRIMARY KEY NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
  job_id TEXT NOT NULL,
  expires_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_watch_event_expiries_due
  ON watch_event_expiries (expires_at);

-- Coalesced auto follow-up fires, keyed by (session_id, automation_id) so the
-- terminal-transition hook probes with no thread lookup and TUR-028b's quiet
-- drain deletes them in bounded batches.
CREATE TABLE IF NOT EXISTS watch_pending_fires (
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  automation_id TEXT NOT NULL REFERENCES automations(id) ON DELETE CASCADE,
  watch_id TEXT NOT NULL REFERENCES watches(id) ON DELETE CASCADE,
  thread_id TEXT NOT NULL REFERENCES watch_threads(id) ON DELETE CASCADE,
  watch_event_id TEXT NOT NULL REFERENCES watch_events(id) ON DELETE CASCADE,
  created_at TEXT NOT NULL,
  PRIMARY KEY (session_id, automation_id)
);

CREATE INDEX IF NOT EXISTS idx_watch_pending_fires_watch
  ON watch_pending_fires (watch_id);

CREATE INDEX IF NOT EXISTS idx_watch_pending_fires_event
  ON watch_pending_fires (watch_event_id);

CREATE INDEX IF NOT EXISTS idx_watch_pending_fires_automation
  ON watch_pending_fires (automation_id);

CREATE INDEX IF NOT EXISTS idx_watch_pending_fires_thread
  ON watch_pending_fires (thread_id);

-- Extend automations for event-triggered watch rules (schedule_kind = 'event').
ALTER TABLE automations ADD COLUMN watch_id TEXT REFERENCES watches(id) ON DELETE SET NULL;
ALTER TABLE automations ADD COLUMN predicate_json TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS automations_event
  ON automations (watch_id)
  WHERE schedule_kind = 'event' AND enabled = 1;

CREATE INDEX IF NOT EXISTS idx_automations_watch_id
  ON automations (watch_id)
  WHERE watch_id IS NOT NULL;

-- Extend automation_runs so each watch event fires at most one auto run.
ALTER TABLE automation_runs ADD COLUMN watch_event_id TEXT;

CREATE UNIQUE INDEX IF NOT EXISTS idx_automation_runs_watch_event
  ON automation_runs (watch_event_id)
  WHERE watch_event_id IS NOT NULL;
