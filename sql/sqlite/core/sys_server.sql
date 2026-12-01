CREATE TABLE IF NOT EXISTS sys_server (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL UNIQUE,
  connect_type TEXT NOT NULL,
  host TEXT NOT NULL DEFAULT '',
  port INTEGER NOT NULL DEFAULT 22,
  username TEXT NOT NULL DEFAULT '',
  auth_type TEXT NOT NULL,
  key_path TEXT NOT NULL DEFAULT '',
  password_enc TEXT NOT NULL DEFAULT '',
  config_alias TEXT NOT NULL DEFAULT '',
  remark TEXT NOT NULL DEFAULT '',
  last_test_at DATETIME NULL,
  last_test_ok INTEGER NOT NULL DEFAULT 0,
  last_test_error TEXT NOT NULL DEFAULT '',
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL
);
