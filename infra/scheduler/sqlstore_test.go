package scheduler

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/iotames/easyadmin/infra/db"
	sqlassets "github.com/iotames/easyadmin/sql"
)

func openScheduleDB(t *testing.T) *db.DB {
	t.Helper()
	dsn := filepath.ToSlash(t.TempDir()) + "/test.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	d, err := db.Open("sqlite", dsn, sqlassets.CoreSource())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	for _, name := range []string{"sqlite/core/sys_schedule.sql", "sqlite/core/sys_schedule_idx.sql"} {
		script, err := d.SQL(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := d.EasyDB().Exec(script); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

func TestSQLStoreLifecycle(t *testing.T) {
	d := openScheduleDB(t)
	lookup := func(key string) (string, bool) {
		if key == "sched.demo.enabled" {
			return "true", true
		}
		return "", false
	}
	store := NewSQLStore(d, lookup)
	ctx := context.Background()
	if err := store.Sync(ctx, []Entry{{Name: "demo", Title: "演示", ConfigKey: "sched.demo.enabled"}}); err != nil {
		t.Fatal(err)
	}
	entries, err := store.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || !entries[0].Enabled {
		t.Fatalf("登记应存在且按配置计算 Enabled: %+v", entries)
	}
	now := time.Now().UTC()
	if err := store.MarkRunning(ctx, "demo", "task-1", now.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	pending, err := store.AdoptPending(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].PendingTaskID != "task-1" {
		t.Fatalf("启动接管应返回 pending 行: %+v", pending)
	}
	if err := store.MarkFinished(ctx, "demo", "success", "完成", now); err != nil {
		t.Fatal(err)
	}
	pending, err = store.AdoptPending(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 0 {
		t.Fatalf("收口后不应有 pending 行: %+v", pending)
	}
	final, err := store.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if final[0].LastStatus != "success" || final[0].PendingTaskID != "" {
		t.Fatalf("收口状态不符: %+v", final[0])
	}
}

func TestSQLStoreSyncPreservesState(t *testing.T) {
	d := openScheduleDB(t)
	store := NewSQLStore(d, nil)
	ctx := context.Background()
	if err := store.Sync(ctx, []Entry{{Name: "demo", Title: "演示", ConfigKey: "k1"}}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if err := store.MarkRunning(ctx, "demo", "task-1", now); err != nil {
		t.Fatal(err)
	}
	// 重新登记（同 name 更新标题）不得清掉运行状态。
	if err := store.Sync(ctx, []Entry{{Name: "demo", Title: "演示2", ConfigKey: "k1"}}); err != nil {
		t.Fatal(err)
	}
	entries, err := store.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	e := entries[0]
	if e.Title != "演示2" || e.LastStatus != "running" || e.PendingTaskID != "task-1" {
		t.Fatalf("重复登记应保留状态: %+v", e)
	}
}
