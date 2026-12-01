CREATE TABLE IF NOT EXISTS sys_file (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  object_key TEXT NOT NULL,
  original_name TEXT NOT NULL,
  mime_type TEXT NOT NULL DEFAULT '',
  size INTEGER NOT NULL,
  sha256 TEXT NOT NULL,
  driver TEXT NOT NULL DEFAULT 'local',
  created_by INTEGER NULL,
  created_at DATETIME NOT NULL,
  deleted_at DATETIME NULL
);
