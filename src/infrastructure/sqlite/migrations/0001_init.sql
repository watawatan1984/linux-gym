-- 0001: initial schema. Forward-only: never edit an applied migration;
-- add a new numbered file instead (the runner verifies checksums).

CREATE TABLE users (
  id                INTEGER PRIMARY KEY,
  username          TEXT NOT NULL UNIQUE COLLATE NOCASE,
  password_hash     TEXT NOT NULL,
  daily_goal_count  INTEGER NOT NULL DEFAULT 50 CHECK (daily_goal_count BETWEEN 1 AND 500),
  disabled          INTEGER NOT NULL DEFAULT 0,
  created_at        TEXT NOT NULL,
  updated_at        TEXT NOT NULL
) STRICT;

-- Session tokens are stored only as SHA-256 hashes.
CREATE TABLE auth_sessions (
  token_hash    TEXT PRIMARY KEY,
  user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  csrf_token    TEXT NOT NULL,
  created_at    TEXT NOT NULL,
  last_seen_at  TEXT NOT NULL,
  expires_at    TEXT NOT NULL,
  ip            TEXT NOT NULL DEFAULT '',
  user_agent    TEXT NOT NULL DEFAULT ''
) STRICT;
CREATE INDEX auth_sessions_user ON auth_sessions(user_id);

CREATE TABLE login_failures (
  id        INTEGER PRIMARY KEY,
  key       TEXT NOT NULL,
  at        TEXT NOT NULL
) STRICT;
CREATE INDEX login_failures_key_at ON login_failures(key, at);

CREATE TABLE content_items (
  id            TEXT PRIMARY KEY,
  mode          TEXT NOT NULL CHECK (mode IN ('drill','scenario','dictionary')),
  category      TEXT NOT NULL,
  title         TEXT NOT NULL,
  difficulty    INTEGER NOT NULL DEFAULT 0,
  status        TEXT NOT NULL,
  file_path     TEXT NOT NULL,
  content_hash  TEXT NOT NULL,
  synced_at     TEXT NOT NULL,
  retired_at    TEXT
) STRICT;

CREATE TABLE lab_sessions (
  id                    TEXT PRIMARY KEY,
  user_id               INTEGER NOT NULL REFERENCES users(id),
  mode                  TEXT NOT NULL CHECK (mode IN ('drill','scenario','sandbox')),
  runtime_type          TEXT NOT NULL,
  instance_name         TEXT NOT NULL,
  status                TEXT NOT NULL,
  current_content_id    TEXT NOT NULL DEFAULT '',
  allocated_loops_json  TEXT NOT NULL DEFAULT '[]',
  created_at            TEXT NOT NULL,
  last_active_at        TEXT NOT NULL,
  ended_at              TEXT,
  end_reason            TEXT NOT NULL DEFAULT ''
) STRICT;
CREATE INDEX lab_sessions_active ON lab_sessions(status) WHERE status <> 'terminated';
CREATE INDEX lab_sessions_user ON lab_sessions(user_id, created_at);

CREATE TABLE drill_set_items (
  session_id   TEXT NOT NULL REFERENCES lab_sessions(id) ON DELETE CASCADE,
  position     INTEGER NOT NULL,
  content_id   TEXT NOT NULL,
  started_at   TEXT,
  hints_shown  INTEGER NOT NULL DEFAULT 0,
  attempts     INTEGER NOT NULL DEFAULT 0,
  result       TEXT NOT NULL DEFAULT '' CHECK (result IN ('','passed','skipped')),
  finished_at  TEXT,
  PRIMARY KEY (session_id, position)
) STRICT;

CREATE TABLE drill_progresses (
  user_id            INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  content_id         TEXT NOT NULL,
  box_level          INTEGER NOT NULL CHECK (box_level BETWEEN 1 AND 5),
  pass_count         INTEGER NOT NULL DEFAULT 0,
  fail_count         INTEGER NOT NULL DEFAULT 0,
  best_time_sec      INTEGER NOT NULL DEFAULT 0,
  next_review_at     TEXT NOT NULL,
  last_attempted_at  TEXT NOT NULL,
  PRIMARY KEY (user_id, content_id)
) STRICT;

CREATE TABLE scenario_runs (
  session_id        TEXT PRIMARY KEY REFERENCES lab_sessions(id) ON DELETE CASCADE,
  content_id        TEXT NOT NULL,
  started_at        TEXT NOT NULL,
  max_hint_level    INTEGER NOT NULL DEFAULT 0,
  verified_at       TEXT,
  quiz_answered_at  TEXT,
  quiz_passed       INTEGER NOT NULL DEFAULT 0
) STRICT;

CREATE TABLE scenario_completions (
  user_id               INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  content_id            TEXT NOT NULL,
  status                TEXT NOT NULL CHECK (status IN ('in_progress','verified','completed')),
  max_hint_level_used   INTEGER NOT NULL DEFAULT 0,
  quiz_passed           INTEGER NOT NULL DEFAULT 0,
  best_clear_sec        INTEGER NOT NULL DEFAULT 0,
  clear_count           INTEGER NOT NULL DEFAULT 0,
  first_cleared_at      TEXT,
  last_cleared_at       TEXT,
  PRIMARY KEY (user_id, content_id)
) STRICT;

CREATE TABLE attempt_logs (
  id               INTEGER PRIMARY KEY,
  user_id          INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  session_id       TEXT NOT NULL,
  content_id       TEXT NOT NULL,
  mode             TEXT NOT NULL,
  passed           INTEGER NOT NULL,
  elapsed_sec      INTEGER NOT NULL,
  hint_level_used  INTEGER NOT NULL,
  verify_output    TEXT NOT NULL,
  created_at       TEXT NOT NULL
) STRICT;
CREATE INDEX attempt_logs_user_time ON attempt_logs(user_id, created_at);

CREATE TABLE daily_stats (
  user_id                  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  target_date              TEXT NOT NULL,
  drills_solved_count      INTEGER NOT NULL DEFAULT 0,
  scenarios_cleared_count  INTEGER NOT NULL DEFAULT 0,
  active_study_sec         INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (user_id, target_date)
) STRICT;

-- Append-only audit trail. The app never updates or deletes rows here;
-- retention is applied by `linuxgym audit:prune` (default 400 days).
CREATE TABLE audit_events (
  id             INTEGER PRIMARY KEY,
  at             TEXT NOT NULL,
  actor_user_id  INTEGER,
  action         TEXT NOT NULL,
  target         TEXT NOT NULL DEFAULT '',
  outcome        TEXT NOT NULL CHECK (outcome IN ('success','failure','denied')),
  ip             TEXT NOT NULL DEFAULT '',
  detail_json    TEXT NOT NULL DEFAULT '{}'
) STRICT;
CREATE INDEX audit_events_at ON audit_events(at);
CREATE TRIGGER audit_events_no_update BEFORE UPDATE ON audit_events
BEGIN SELECT RAISE(ABORT, 'audit_events is append-only'); END;

-- Loop device pool for NAS scenarios. A row exists for every allocated
-- loop index; the primary key makes double allocation impossible.
CREATE TABLE loop_allocations (
  loop_index    INTEGER PRIMARY KEY,
  session_id    TEXT NOT NULL REFERENCES lab_sessions(id),
  allocated_at  TEXT NOT NULL
) STRICT;
