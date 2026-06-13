-- 002_indexes.sql
-- Performance indexes.

CREATE INDEX IF NOT EXISTS idx_week_tasks_week_id        ON week_tasks(week_id);
CREATE INDEX IF NOT EXISTS idx_completions_week_task_id  ON task_completions(week_task_id);
CREATE INDEX IF NOT EXISTS idx_completions_child_id      ON task_completions(child_id);
CREATE INDEX IF NOT EXISTS idx_awards_week_id            ON week_awards(week_id);
CREATE INDEX IF NOT EXISTS idx_wishlist_child_id         ON wishlist_items(child_id);
CREATE INDEX IF NOT EXISTS idx_wishlist_expires_at       ON wishlist_items(expires_at);
CREATE INDEX IF NOT EXISTS idx_wishlist_active           ON wishlist_items(child_id, removed_at);
CREATE INDEX IF NOT EXISTS idx_earnings_child_id         ON earnings_ledger(child_id);
