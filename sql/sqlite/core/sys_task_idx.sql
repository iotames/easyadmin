CREATE INDEX IF NOT EXISTS idx_sys_task_kind_status ON sys_task(kind, status);
CREATE INDEX IF NOT EXISTS idx_sys_task_parent_no ON sys_task(parent_no);
CREATE INDEX IF NOT EXISTS idx_sys_task_retry_of_no ON sys_task(retry_of_no);
CREATE INDEX IF NOT EXISTS idx_sys_task_created_at ON sys_task(created_at);
