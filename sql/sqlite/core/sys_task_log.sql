CREATE TABLE IF NOT EXISTS sys_task_log (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  task_no TEXT NOT NULL,
  seq INTEGER NOT NULL,
  level TEXT NOT NULL,
  message TEXT NOT NULL,
  attrs_json TEXT NULL,
  created_at DATETIME NOT NULL,
  UNIQUE(task_no, seq),
  FOREIGN KEY(task_no) REFERENCES sys_task(task_no) ON DELETE CASCADE
);
