CREATE INDEX IF NOT EXISTS idx_sys_schedule_next_run_at ON sys_schedule(next_run_at);
CREATE INDEX IF NOT EXISTS idx_sys_schedule_last_status ON sys_schedule(last_status);
