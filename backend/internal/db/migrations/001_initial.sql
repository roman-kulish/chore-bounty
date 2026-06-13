-- 001_initial.sql
-- Core schema for ChoreBounty.

CREATE TABLE IF NOT EXISTS weeks (
  id         INTEGER  PRIMARY KEY AUTOINCREMENT,
  start_date TEXT     NOT NULL,
  end_date   TEXT     NOT NULL,
  status     TEXT     NOT NULL DEFAULT 'active',
  locked_at  DATETIME,
  closed_at  DATETIME,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS week_tasks (
  id            INTEGER  PRIMARY KEY AUTOINCREMENT,
  week_id       INTEGER  NOT NULL REFERENCES weeks(id) ON DELETE CASCADE,
  name          TEXT     NOT NULL,
  description   TEXT,
  applicable_to TEXT     NOT NULL DEFAULT '[]',
  days          TEXT     NOT NULL DEFAULT '["mon","tue","wed","thu","fri","sat","sun"]',
  source        TEXT     NOT NULL DEFAULT 'template',
  created_by    TEXT     NOT NULL,
  created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS task_completions (
  id           INTEGER  PRIMARY KEY AUTOINCREMENT,
  week_task_id INTEGER  NOT NULL REFERENCES week_tasks(id) ON DELETE CASCADE,
  child_id     TEXT     NOT NULL,
  day          TEXT     NOT NULL,
  completed_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE(week_task_id, child_id, day)
);

CREATE TABLE IF NOT EXISTS week_awards (
  id          INTEGER  PRIMARY KEY AUTOINCREMENT,
  week_id     INTEGER  NOT NULL REFERENCES weeks(id),
  child_id    TEXT     NOT NULL,
  amount      REAL     NOT NULL DEFAULT 0,
  awarded     INTEGER  NOT NULL DEFAULT 0,
  notes       TEXT,
  recorded_at DATETIME,
  UNIQUE(week_id, child_id)
);

CREATE TABLE IF NOT EXISTS ai_summaries (
  id               INTEGER  PRIMARY KEY AUTOINCREMENT,
  week_id          INTEGER  NOT NULL REFERENCES weeks(id),
  child_id         TEXT     NOT NULL,
  summary_text     TEXT     NOT NULL,
  badge_title      TEXT     NOT NULL,
  badge_image_path TEXT,
  generated_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE(week_id, child_id)
);

-- subject is a child email or '__family__'
CREATE TABLE IF NOT EXISTS ai_progress_cache (
  id           INTEGER  PRIMARY KEY AUTOINCREMENT,
  subject      TEXT     NOT NULL UNIQUE,
  blurb_text   TEXT     NOT NULL,
  generated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS wishlist_items (
  id                  INTEGER  PRIMARY KEY AUTOINCREMENT,
  child_id            TEXT     NOT NULL,
  name                TEXT     NOT NULL,
  price               REAL,
  added_at            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  cooldown_expires_at DATETIME NOT NULL,
  expires_at          DATETIME NOT NULL,
  removed_at          DATETIME,
  removed_by          TEXT
);

CREATE TABLE IF NOT EXISTS earnings_ledger (
  id          INTEGER  PRIMARY KEY AUTOINCREMENT,
  child_id    TEXT     NOT NULL,
  week_id     INTEGER  NOT NULL REFERENCES weeks(id),
  amount      REAL     NOT NULL,
  recorded_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE(child_id, week_id)
);
