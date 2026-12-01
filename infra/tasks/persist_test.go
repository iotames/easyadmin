package tasks

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/iotames/easyadmin/infra/db"
	sqlassets "github.com/iotames/easyadmin/sql"
)

func openTestDB(t *testing.T) *db.DB {
	t.Helper()
	dsn := filepath.ToSlash(t.TempDir()) + "/test.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	d, err := db.Open("sqlite", dsn, sqlassets.CoreSource())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	// 测试与生产同源：直接执行生产结构脚本（infra/tasks 不依赖 apps/system）。
	for _, name := range []string{"sqlite/core/sys_task.sql", "sqlite/core/sys_task_idx.sql",
		"sqlite/core/sys_task_log.sql", "sqlite/core/sys_task_log_idx.sql"} {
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

func newPersisted(t *testing.T) (*PersistedCenter, *SQLStore, *HandlerRegistry) {
	t.Helper()
	d := openTestDB(t)
	store := NewSQLStore(d)
	registry := NewHandlerRegistry()
	center := New(time.Now().Unix())
	center.RegisterCreators("demo_kind")
	return NewPersistedCenter(center, store, registry), store, registry
}

func TestSubmitPersistsLifecycle(t *testing.T) {
	p, store, reg := newPersisted(t)
	rel := make(chan struct{})
	if err := reg.Register(Handler{Kind: "demo_kind", Title: "演示任务", Run: func(ctx context.Context, set SetProgressFn) error {
		set(&Progress{Text: "处理中"})
		<-rel
		return nil
	}}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	no, err := p.Submit(ctx, SubmitReq{Kind: "demo_kind", CreatedBy: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	var rec TaskRecord
	for {
		rec, err = store.GetTask(ctx, no)
		if err != nil {
			t.Fatal(err)
		}
		if rec.Status == PersistRunning {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("任务未进入 running，当前 %s", rec.Status)
		}
		time.Sleep(20 * time.Millisecond)
	}
	close(rel)
	// 终态落库是异步收口，轮询等待。
	deadline = time.Now().Add(3 * time.Second)
	for {
		rec, err = store.GetTask(ctx, no)
		if err != nil {
			t.Fatal(err)
		}
		if rec.Status == PersistSuccess {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("任务未收口，当前 %s", rec.Status)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestSubmitBusyRollsBackRecord(t *testing.T) {
	p, store, reg := newPersisted(t)
	rel := make(chan struct{})
	if err := reg.Register(Handler{Kind: "demo_kind", Title: "演示任务", Run: func(ctx context.Context, set SetProgressFn) error {
		<-rel
		return nil
	}}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	no1, err := p.Submit(ctx, SubmitReq{Kind: "demo_kind", CreatedBy: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	no2, err := p.Submit(ctx, SubmitReq{Kind: "demo_kind", CreatedBy: "admin"})
	if !errors.Is(err, ErrBusyPersist) {
		t.Fatalf("应返回互斥冲突，实际 %v", err)
	}
	if _, err := store.GetTask(ctx, no1); err != nil {
		t.Fatal(err)
	}
	recs, _, err := store.ListTasks(ctx, TaskFilter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	for _, rec := range recs {
		if rec.TaskNo == no2 {
			t.Fatal("被拒提交的任务记录未回滚")
		}
	}
	close(rel)
}

func TestRecoverInterrupted(t *testing.T) {
	p, store, reg := newPersisted(t)
	if err := reg.Register(Handler{Kind: "demo_kind", Title: "演示任务", Run: func(ctx context.Context, set SetProgressFn) error {
		return nil
	}}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	// 模拟崩溃遗留：直接落 running 记录（不经 Center 执行）。
	legacy := TaskRecord{TaskNo: "20260101000000-legacy", AttemptNo: 1, Kind: "demo_kind",
		Title: "遗留任务", Status: PersistRunning, CreatedBy: "admin", CreatedAt: time.Now().UTC()}
	if err := store.InsertTask(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	if err := p.RecoverInterrupted(ctx); err != nil {
		t.Fatal(err)
	}
	rec, err := store.GetTask(ctx, legacy.TaskNo)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Status != PersistInterrupted || rec.ErrorCode != "TASK_INTERRUPTED" {
		t.Fatalf("应收口 interrupted，实际 %s/%s", rec.Status, rec.ErrorCode)
	}
}

func TestRetryCreatesNewAttempt(t *testing.T) {
	p, store, reg := newPersisted(t)
	if err := reg.Register(Handler{Kind: "demo_kind", Title: "演示任务", Retryable: true,
		Run: func(ctx context.Context, set SetProgressFn) error { return nil }}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	first := TaskRecord{TaskNo: "20260101000000-old1", AttemptNo: 1, Kind: "demo_kind",
		Title: "旧任务", Status: PersistInterrupted, CreatedBy: "admin", CreatedAt: time.Now().UTC()}
	if err := store.InsertTask(ctx, first); err != nil {
		t.Fatal(err)
	}
	no, err := p.Retry(ctx, first.TaskNo, "")
	if err != nil {
		t.Fatal(err)
	}
	rec, err := store.GetTask(ctx, no)
	if err != nil {
		t.Fatal(err)
	}
	if rec.AttemptNo != 2 || rec.RetryOfNo != first.TaskNo {
		t.Fatalf("重试应 attempt=2 且回指前次，实际 attempt=%d retry_of=%s", rec.AttemptNo, rec.RetryOfNo)
	}
}

func TestRetryRejectedForNonIdempotent(t *testing.T) {
	p, store, reg := newPersisted(t)
	if err := reg.Register(Handler{Kind: "demo_kind", Title: "演示任务", Run: func(ctx context.Context, set SetProgressFn) error {
		return nil
	}}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	rec := TaskRecord{TaskNo: "20260101000000-old1", AttemptNo: 1, Kind: "demo_kind",
		Title: "旧任务", Status: PersistInterrupted, CreatedBy: "admin", CreatedAt: time.Now().UTC()}
	if err := store.InsertTask(ctx, rec); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Retry(ctx, rec.TaskNo, ""); err == nil {
		t.Fatal("非幂等任务应拒绝重试")
	}
}
