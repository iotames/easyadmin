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
	if rec.AttemptNo != 2 || rec.RetryOfNo != first.TaskNo || rec.ParentNo != first.TaskNo {
		t.Fatalf("重试应 attempt=2 且回指根任务，实际 attempt=%d retry_of=%s parent=%s", rec.AttemptNo, rec.RetryOfNo, rec.ParentNo)
	}
	waitForTaskStatus(t, store, no, PersistSuccess)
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

func TestHandlerRegistryRejectsDuplicatesAndFreezes(t *testing.T) {
	registry := NewHandlerRegistry()
	handler := Handler{Kind: "sitecreator_agent", Title: "Agent run", Run: func(context.Context, SetProgressFn) error { return nil }}
	if err := registry.Register(handler); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(handler); err == nil {
		t.Fatal("duplicate handler kind must be rejected")
	}
	registry.Freeze()
	if !registry.IsFrozen() {
		t.Fatal("registry must report its frozen state")
	}
	if err := registry.Register(Handler{Kind: "sitecreator_tool", Title: "Tool run", Run: handler.Run}); err == nil {
		t.Fatal("registration after freeze must be rejected")
	}
}

func TestPersistedCenterExposesHandlerRegistrationAndTaskContext(t *testing.T) {
	p, store, _ := newPersisted(t)
	observed := make(chan TaskContextInfo, 1)
	if err := p.RegisterHandler(Handler{
		Kind: "sitecreator_context", Title: "Agent context",
		Run: func(ctx context.Context, _ SetProgressFn) error {
			info, ok := ContextInfo(ctx)
			if !ok {
				return errors.New("task context info is missing")
			}
			observed <- info
			return nil
		},
	}); err != nil {
		t.Fatal(err)
	}
	taskNo, err := p.Submit(context.Background(), SubmitReq{Kind: "sitecreator_context", CreatedBy: "sitecreator"})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case info := <-observed:
		if info.TaskNo != taskNo || info.Kind != "sitecreator_context" || info.AttemptNo != 1 {
			t.Fatalf("task context = %+v", info)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("handler did not receive persisted task context")
	}
	waitForTaskStatus(t, store, taskNo, PersistSuccess)
}

func TestCancellationPersistsTerminalStateAfterRunContextIsCancelled(t *testing.T) {
	p, store, reg := newPersisted(t)
	started := make(chan struct{})
	if err := reg.Register(Handler{
		Kind: "cancel_context", Title: "Cancelable task",
		Run: func(ctx context.Context, _ SetProgressFn) error {
			close(started)
			<-ctx.Done()
			return ctx.Err()
		},
	}); err != nil {
		t.Fatal(err)
	}
	taskNo, err := p.Submit(context.Background(), SubmitReq{Kind: "cancel_context", CreatedBy: "test"})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("handler did not start")
	}
	if _, _, ok := p.Cancel(taskNo); !ok {
		t.Fatal("task cancellation was not accepted")
	}
	waitForTaskStatus(t, store, taskNo, PersistCancelled)
	record, err := store.GetTask(context.Background(), taskNo)
	if err != nil {
		t.Fatal(err)
	}
	if record.ErrorCode != "" {
		t.Fatalf("cancelled task should not be recorded as a failure: %+v", record)
	}
}

func TestHandlerPanicPersistsFailedTerminalState(t *testing.T) {
	p, store, reg := newPersisted(t)
	if err := reg.Register(Handler{
		Kind: "panic_context", Title: "Panicking task",
		Run: func(context.Context, SetProgressFn) error { panic("test panic") },
	}); err != nil {
		t.Fatal(err)
	}
	taskNo, err := p.Submit(context.Background(), SubmitReq{Kind: "panic_context", CreatedBy: "test"})
	if err != nil {
		t.Fatal(err)
	}
	waitForTaskStatus(t, store, taskNo, PersistFailed)
	record, err := store.GetTask(context.Background(), taskNo)
	if err != nil {
		t.Fatal(err)
	}
	if record.ErrorCode != "TASK_PANIC" {
		t.Fatalf("panic error code = %q, want TASK_PANIC", record.ErrorCode)
	}
}

func waitForTaskStatus(t *testing.T, store PersistStore, taskNo string, want PersistStatus) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		record, err := store.GetTask(context.Background(), taskNo)
		if err != nil {
			t.Fatal(err)
		}
		if record.Status == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("task status = %s, want %s", record.Status, want)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestSubmitWithHooksPersistsLinkBeforeHandlerStarts(t *testing.T) {
	p, store, registry := newPersisted(t)
	started := make(chan struct{})
	if err := registry.Register(Handler{
		Kind: "linked_task", Title: "Linked task",
		Run: func(ctx context.Context, _ SetProgressFn) error {
			info, ok := ContextInfo(ctx)
			if !ok || info.TaskNo == "" {
				return errors.New("task context was not initialized")
			}
			close(started)
			return nil
		},
	}); err != nil {
		t.Fatal(err)
	}
	var prepared TaskRecord
	taskNo, err := p.SubmitWithHooks(context.Background(),
		SubmitReq{Kind: "linked_task", CreatedBy: "test"},
		SubmitHooks{
			Prepare: func(_ context.Context, record TaskRecord) error {
				prepared = record
				return nil
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if prepared.TaskNo != taskNo || prepared.Status != PersistPending {
		t.Fatalf("prepare record = %+v, task no = %s", prepared, taskNo)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("task handler did not start")
	}
	waitForTaskStatus(t, store, taskNo, PersistSuccess)
}

func TestSubmitWithHooksRollsBackPreparedLinkOnPrepareFailure(t *testing.T) {
	p, store, registry := newPersisted(t)
	if err := registry.Register(Handler{
		Kind: "link_rollback", Title: "Rollback task",
		Run: func(context.Context, SetProgressFn) error { return nil },
	}); err != nil {
		t.Fatal(err)
	}
	prepareErr := errors.New("link insert failed")
	var prepared, rolledBack TaskRecord
	taskNo, err := p.SubmitWithHooks(context.Background(),
		SubmitReq{Kind: "link_rollback", CreatedBy: "test"},
		SubmitHooks{
			Prepare: func(_ context.Context, record TaskRecord) error {
				prepared = record
				return prepareErr
			},
			Rollback: func(_ context.Context, record TaskRecord) error {
				rolledBack = record
				return nil
			},
		},
	)
	if taskNo != "" || !errors.Is(err, prepareErr) {
		t.Fatalf("SubmitWithHooks() = %q, %v; want preparation failure", taskNo, err)
	}
	if prepared.TaskNo == "" || rolledBack.TaskNo != prepared.TaskNo {
		t.Fatalf("prepared/rolled back record mismatch: %+v / %+v", prepared, rolledBack)
	}
	if _, err := store.GetTask(context.Background(), prepared.TaskNo); err == nil {
		t.Fatal("pending task row was not rolled back")
	}
}


func TestPersistedCenterUsesPerSubmissionMutexKey(t *testing.T) {
	p, store, registry := newPersisted(t)
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	if err := registry.Register(Handler{
		Kind: "agent_run", Title: "Agent run",
		Run: func(ctx context.Context, _ SetProgressFn) error {
			started <- struct{}{}
			<-release
			return nil
		},
	}); err != nil {
		t.Fatal(err)
	}

	first, err := p.Submit(context.Background(), SubmitReq{
		Kind: "agent_run", CreatedBy: "sitecreator", MutexKey: "project:1:session:a",
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("first task did not start")
	}

	second, err := p.Submit(context.Background(), SubmitReq{
		Kind: "agent_run", CreatedBy: "sitecreator", MutexKey: "project:1:session:b",
	})
	if err != nil {
		close(release)
		t.Fatalf("different session task should enqueue: %v", err)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		close(release)
		t.Fatal("second session task did not start")
	}

	rejected, err := p.Submit(context.Background(), SubmitReq{
		Kind: "agent_run", CreatedBy: "sitecreator", MutexKey: "project:1:session:a",
	})
	if !errors.Is(err, ErrBusyPersist) || rejected != "" {
		close(release)
		t.Fatalf("same session submit = %q, %v; want ErrBusyPersist", rejected, err)
	}

	close(release)
	waitForTaskStatus(t, store, first, PersistSuccess)
	waitForTaskStatus(t, store, second, PersistSuccess)
}
