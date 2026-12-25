-- 0004: the class a learner chose for 千本ノック, and progress on the reflex
-- (command typing) cards. drill_progresses is untouched: results stay with
-- each drill whatever class it belongs to.
ALTER TABLE users ADD COLUMN drill_level TEXT NOT NULL DEFAULT 'beginner'
  CHECK (drill_level IN ('beginner','intermediate','advanced'));

CREATE TABLE reflex_progresses (
  user_id            INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  card_id            TEXT NOT NULL,
  box_level          INTEGER NOT NULL CHECK (box_level BETWEEN 1 AND 5),
  streak             INTEGER NOT NULL DEFAULT 0 CHECK (streak >= 0),
  pass_count         INTEGER NOT NULL DEFAULT 0,
  fail_count         INTEGER NOT NULL DEFAULT 0,
  best_ms            INTEGER NOT NULL DEFAULT 0,
  last_ms            INTEGER NOT NULL DEFAULT 0,
  answer_shown       INTEGER NOT NULL DEFAULT 0 CHECK (answer_shown IN (0,1)),
  next_review_at     TEXT NOT NULL,
  last_attempted_at  TEXT NOT NULL,
  PRIMARY KEY (user_id, card_id)
) STRICT;
