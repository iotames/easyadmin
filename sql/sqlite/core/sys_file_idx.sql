CREATE INDEX IF NOT EXISTS idx_sys_file_created_at ON sys_file(created_at);
CREATE INDEX IF NOT EXISTS idx_sys_file_deleted_at ON sys_file(deleted_at);
CREATE INDEX IF NOT EXISTS idx_sys_file_object_key ON sys_file(object_key);
CREATE INDEX IF NOT EXISTS idx_sys_file_sha256 ON sys_file(sha256);
