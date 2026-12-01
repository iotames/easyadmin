CREATE TABLE IF NOT EXISTS sys_schedule (
  name TEXT PRIMARY KEY,
  title TEXT NOT NULL,
  config_key TEXT NOT NULL,
  plan_key TEXT NOT NULL DEFAULT '',
  remark TEXT NOT NULL DEFAULT '',
  last_status TEXT NOT NULL DEFAULT '',
  last_message TEXT NOT NULL DEFAULT '',
  last_task_id TEXT NOT NULL DEFAULT '',
  pending_task_id TEXT NOT NULL DEFAULT '',
  last_run_at DATETIME NULL,
  next_run_at DATETIME NULL,
  updated_at DATETIME NOT NULL
);
