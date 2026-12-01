package db

import "testing"

func TestParseCreateTableAndDiff(t *testing.T) {
	ddl := `CREATE TABLE IF NOT EXISTS demo (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		created_at TEXT NOT NULL DEFAULT ''
	);`
	cols, err := ParseCreateTable(ddl)
	if err != nil {
		t.Fatal(err)
	}
	if len(cols) != 3 {
		t.Fatalf("want 3 columns, got %d: %+v", len(cols), cols)
	}

	items := DiffTable(DiffInput{
		Table:       "demo",
		ExpectedDDL: ddl,
		ActualCols: []CatalogColumn{
			{Name: "id", TypeFull: "integer", Nullable: "NO", Extra: "auto_increment"},
			{Name: "name", TypeFull: "text", Nullable: "NO"},
		},
	})
	if len(items) == 0 {
		t.Fatal("expected missing column diff")
	}
}

// 回归：表级联合唯一约束 UNIQUE(a, b)（无空格写法）不得被解析成列。
func TestParseCreateTableCompositeUnique(t *testing.T) {
	ddl := `CREATE TABLE IF NOT EXISTS demo (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		task_no TEXT NOT NULL,
		seq INTEGER NOT NULL,
		UNIQUE(task_no, seq)
	);`
	cols, err := ParseCreateTable(ddl)
	if err != nil {
		t.Fatal(err)
	}
	if len(cols) != 3 {
		t.Fatalf("want 3 columns, got %d: %+v", len(cols), cols)
	}
	keys := ParseTableKeyColumns(ddl)
	if !keys["task_no"] || !keys["seq"] {
		t.Fatalf("表级 UNIQUE 列应被识别: %v", keys)
	}
}
