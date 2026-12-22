package tasks

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// 持久化任务状态（与 DATA_DICT sys_task 枚举一致）。内存 Center 的 done 在落库时映射为 success。
type PersistStatus string

const (
	PersistPending     PersistStatus = "pending"
	PersistRunning     PersistStatus = "running"
	PersistSuccess     PersistStatus = "success"
	PersistFailed      PersistStatus = "failed"
	PersistCancelled   PersistStatus = "cancelled"
	PersistSkipped     PersistStatus = "skipped"
	PersistInterrupted PersistStatus = "interrupted"
)

// TaskRecord 持久化任务记录。
type TaskRecord struct {
	TaskNo     string
	ParentNo   string
	AttemptNo  int64
	RetryOfNo  string
	Kind       string
	Title      string
	Status     PersistStatus
	CreatedBy  string
	ResultText string
	ErrorCode  string
	ErrorText  string
	StartedAt  *time.Time
	FinishedAt *time.Time
	CreatedAt  time.Time
}

// TaskFilter 查询过滤（零值 = 不过滤）。
type TaskFilter struct {
	Kind       string
	Status     string
	CreatedBy  string
	CreatedMin *time.Time
	CreatedMax *time.Time
	Offset     int
	Limit      int // <=0 时取默认 50，上限 200
}

// PersistStore 任务持久化存储接口。实现必须保证：Insert 后 MarkRunning/Finish 按状态机推进，
// 非法迁移返回错误；进度与日志写入失败不致命（执行层吞错继续），终态写入失败必须报给调用方。
type PersistStore interface {
	InsertTask(ctx context.Context, rec TaskRecord) error
	DeleteTask(ctx context.Context, taskNo string) error // 仅用于提交失败回滚 pending 记录
	MarkRunning(ctx context.Context, taskNo string, at time.Time) error
	FinishTask(ctx context.Context, taskNo string, status PersistStatus, resultText, errCode, errText string, at time.Time) error
	MarkInterrupted(ctx context.Context, taskNo string, reason string, at time.Time) error
	GetTask(ctx context.Context, taskNo string) (TaskRecord, error)
	ListTasks(ctx context.Context, filter TaskFilter) ([]TaskRecord, int, error)
	AppendLog(ctx context.Context, taskNo string, level, message string, at time.Time) error
	ListLogs(ctx context.Context, taskNo string, limit int) ([]TaskLog, error)
}

// TaskLog 任务日志条目。
type TaskLog struct {
	Seq       int64
	Level     string
	Message   string
	CreatedAt time.Time
}

// Handler 注册的持久化任务类型：kind 是稳定标识，payload 经参数传入不落库（任务记录只存脱敏摘要）。
type Handler struct {
	Kind      string // 稳定任务类型标识（小写下划线）
	Title     string // 展示标题
	Retryable bool   // 业务幂等且明确允许重试；非幂等任务重启后只收口 interrupted
	Run       RunFn
}

// HandlerRegistry kind 注册表（装配期显式注册，禁止运行时扫描）。
type HandlerRegistry struct {
	mu       sync.RWMutex
	handlers map[string]Handler
	frozen   bool
}

type taskContextKey struct{}

// TaskContextInfo is the immutable identity of one persisted task execution.
type TaskContextInfo struct {
	TaskNo    string
	Kind      string
	AttemptNo int64
}

// ContextInfo returns the persisted task identity associated with a handler context.
func ContextInfo(ctx context.Context) (TaskContextInfo, bool) {
	if ctx == nil {
		return TaskContextInfo{}, false
	}
	info, ok := ctx.Value(taskContextKey{}).(TaskContextInfo)
	return info, ok
}

func NewHandlerRegistry() *HandlerRegistry { return &HandlerRegistry{handlers: map[string]Handler{}} }

// Register performs an explicit one-time registration; duplicate keys are configuration errors.
func (r *HandlerRegistry) Register(h Handler) error {
	h.Kind = strings.ToLower(strings.TrimSpace(h.Kind))
	if h.Kind == "" || h.Title == "" || h.Run == nil {
		return fmt.Errorf("任务 handler %q 不完整（kind/title/run 必填）", h.Kind)
	}
	if strings.ContainsFunc(h.Kind, func(c rune) bool { return !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_') }) {
		return fmt.Errorf("任务 kind %q 不合法：只允许小写字母、数字与下划线", h.Kind)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.frozen {
		return fmt.Errorf("任务 handler registry 已冻结")
	}
	if _, exists := r.handlers[h.Kind]; exists {
		return fmt.Errorf("任务 handler kind %q 已注册", h.Kind)
	}
	r.handlers[h.Kind] = h
	return nil
}

// Freeze seals the handler set before task recovery and request handling begin.
func (r *HandlerRegistry) Freeze() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.frozen = true
}

func (r *HandlerRegistry) IsFrozen() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.frozen
}

func (r *HandlerRegistry) Get(kind string) (Handler, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	h, ok := r.handlers[strings.ToLower(strings.TrimSpace(kind))]
	return h, ok
}

// Kinds 返回已注册 kind 清单（字母序，供前端下拉）。
func (r *HandlerRegistry) Kinds() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.handlers))
	for k := range r.handlers {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// SubmitReq 提交持久化任务。
type SubmitReq struct {
	Kind           string
	CreatedBy      string // 触发者：用户名 / scheduler:<name> / system
	MutexKey       string // 可选互斥标签；空值沿用 handler kind，业务可按项目/会话实现分组并发
	PayloadSummary string // 脱敏摘要（进入任务标题或日志，不得含秘密）
}

// ErrBusyPersist 提交撞互斥：pending 记录已回滚，调用方（API 层）应返回 409。
var ErrBusyPersist = errors.New("任务互斥冲突")

// PersistedCenter 内存 Center 的持久化外壳：任务执行机制复用 Center，本层只负责
// 状态落库（pending→running→终态）、启动收口 interrupted 与按 kind 重试。
type PersistedCenter struct {
	center   *Center
	store    PersistStore
	handlers *HandlerRegistry
	mu       sync.Mutex
	ids      map[string]string // task_no → Center 内存任务 ID
}

func NewPersistedCenter(center *Center, store PersistStore, handlers *HandlerRegistry) *PersistedCenter {
	return &PersistedCenter{center: center, store: store, handlers: handlers, ids: map[string]string{}}
}

// Submit 提交并立即落 pending 记录；ErrBusy 时回滚记录并返回 ErrBusyPersist。
// RegisterHandler adds a business handler during application composition.
func (p *PersistedCenter) RegisterHandler(handler Handler) error {
	if p == nil || p.handlers == nil {
		return fmt.Errorf("任务中心 handler registry 未初始化")
	}
	return p.handlers.Register(handler)
}

// FreezeHandlers seals registrations before startup recovery and request handling.
func (p *PersistedCenter) FreezeHandlers() {
	if p != nil && p.handlers != nil {
		p.handlers.Freeze()
	}
}

// HandlerKinds returns the immutable, sorted task kind catalog.
func (p *PersistedCenter) HandlerKinds() []string {
	if p == nil || p.handlers == nil {
		return nil
	}
	return p.handlers.Kinds()
}

// SubmitHooks connects an application-owned durable task link to the framework task row.
// Prepare runs after the pending task row is stored but before the in-memory worker can start.
// Rollback must be idempotent and is called if Prepare or enqueue fails.
type SubmitHooks struct {
	Prepare  func(context.Context, TaskRecord) error
	Rollback func(context.Context, TaskRecord) error
}

// Submit is the basic submission path for tasks that do not need an application-owned link.
func (p *PersistedCenter) Submit(ctx context.Context, req SubmitReq) (string, error) {
	return p.SubmitWithHooks(ctx, req, SubmitHooks{})
}

// SubmitWithHooks stores the pending task, prepares its application-owned link, then
// enqueues execution. This removes the race in which a task handler starts before its
// business identity has been persisted.
func (p *PersistedCenter) SubmitWithHooks(ctx context.Context, req SubmitReq, hooks SubmitHooks) (string, error) {
	if p == nil || p.center == nil || p.store == nil || p.handlers == nil {
		return "", fmt.Errorf("任务中心未完整初始化")
	}
	if ctx == nil {
		return "", fmt.Errorf("提交任务需要 context")
	}
	h, ok := p.handlers.Get(req.Kind)
	if !ok {
		return "", fmt.Errorf("任务类型 %q 未注册", req.Kind)
	}
	// Registered handler kinds are the creator allow-list.
	p.center.RegisterCreators(h.Kind)
	createdBy := strings.TrimSpace(req.CreatedBy)
	if createdBy == "" {
		createdBy = "system"
	}
	taskNo, err := newTaskNo()
	if err != nil {
		return "", err
	}
	title := h.Title
	if summary := strings.TrimSpace(req.PayloadSummary); summary != "" {
		title += "：" + summary
	}
	now := time.Now().UTC()
	record := TaskRecord{
		TaskNo: taskNo, AttemptNo: 1, Kind: h.Kind, Title: title,
		Status: PersistPending, CreatedBy: createdBy, CreatedAt: now,
	}
	if err := p.store.InsertTask(ctx, record); err != nil {
		return "", fmt.Errorf("任务记录落库失败: %w", err)
	}

	rollback := func(cause error) error {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		var cleanupErr error
		if hooks.Rollback != nil {
			cleanupErr = errors.Join(cleanupErr, hooks.Rollback(cleanupCtx, record))
		}
		cleanupErr = errors.Join(cleanupErr, p.store.DeleteTask(cleanupCtx, taskNo))
		if cleanupErr != nil {
			return errors.Join(cause, fmt.Errorf("提交回滚失败: %w", cleanupErr))
		}
		return cause
	}
	if hooks.Prepare != nil {
		if err := hooks.Prepare(ctx, record); err != nil {
			return "", rollback(fmt.Errorf("任务业务关联准备失败: %w", err))
		}
	}

	centerID, err := p.center.Submit(Spec{
		CreatedBy: h.Kind,
		MutexKey:  req.MutexKey,
		Title:     title,
		Run:       p.wrap(taskNo, h, record),
	})
	if err != nil {
		var busy *ErrBusy
		if errors.As(err, &busy) {
			return "", rollback(ErrBusyPersist)
		}
		return "", rollback(err)
	}
	p.mu.Lock()
	p.ids[taskNo] = centerID
	p.mu.Unlock()
	return taskNo, nil
}

// wrap 包裹执行体：pending→running→终态落库；进度与日志经节流写入。
// 终态写入使用剥离取消信号的短时 context，确保取消时仍完成持久化收口。
func (p *PersistedCenter) wrap(taskNo string, h Handler, record TaskRecord) RunFn {
	return func(ctx context.Context, setProgress SetProgressFn) (runErr error) {
		ctx = context.WithValue(ctx, taskContextKey{}, TaskContextInfo{
			TaskNo: taskNo, Kind: record.Kind, AttemptNo: record.AttemptNo,
		})
		running := false
		panicked := false
		defer func() {
			if recovered := recover(); recovered != nil {
				panicked = true
				runErr = fmt.Errorf("任务 handler panic: %v", recovered)
			}
			if !running {
				return
			}
			status := PersistSuccess
			errorCode, errorText := "", ""
			switch {
			case ctx.Err() != nil || errors.Is(runErr, context.Canceled):
				status = PersistCancelled
			case panicked:
				status, errorCode = PersistFailed, "TASK_PANIC"
				errorText = runErr.Error()
			case runErr != nil:
				status, errorCode = PersistFailed, "TASK_FAILED"
				errorText = runErr.Error()
			}
			persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			if err := p.store.FinishTask(persistCtx, taskNo, status, "完成", errorCode, errorText, time.Now().UTC()); err != nil {
				runErr = errors.Join(runErr, fmt.Errorf("任务终态落库失败: %w", err))
			}
			if status == PersistCancelled && runErr == nil {
				runErr = context.Canceled
			}
		}()

		if err := p.store.MarkRunning(ctx, taskNo, time.Now().UTC()); err != nil {
			return fmt.Errorf("任务启动落库失败: %w", err)
		}
		running = true
		var lastLog time.Time
		progressFn := func(pr *Progress) {
			setProgress(pr)
			if time.Since(lastLog) >= 2*time.Second && pr != nil && pr.Text != "" {
				lastLog = time.Now()
				_ = p.store.AppendLog(ctx, taskNo, "info", pr.Text, time.Now().UTC())
			}
		}
		runErr = h.Run(ctx, progressFn)
		if ctx.Err() != nil && runErr == nil {
			runErr = context.Canceled
		}
		return runErr
	}
}

// RecoverInterrupted 启动收口：把持久层遗留的 running/pending 记录标记 interrupted
// （进程重启后内存执行现场必然丢失；pending 是提交后未及执行的残记录，一并收口防止永久悬挂）。
func (p *PersistedCenter) RecoverInterrupted(ctx context.Context) error {
	now := time.Now().UTC()
	for _, status := range []PersistStatus{PersistRunning, PersistPending} {
		for {
			records, _, err := p.store.ListTasks(ctx, TaskFilter{Status: string(status), Limit: 500})
			if err != nil {
				return err
			}
			for _, rec := range records {
				if err := p.store.MarkInterrupted(ctx, rec.TaskNo, "进程重启，执行现场不保留", now); err != nil {
					return err
				}
			}
			if len(records) < 500 {
				break
			}
		}
	}
	return nil
}

// Retry 对终态任务创建新尝试：仅注册为可重试（业务幂等）的 kind；新 task_no、attempt_no 递增、
// retry_of_no 回指前次。payload 由调用方重新提供，不从旧记录恢复执行现场。
func (p *PersistedCenter) Retry(ctx context.Context, taskNo, payloadSummary string) (string, error) {
	if p == nil || p.center == nil || p.store == nil || p.handlers == nil {
		return "", fmt.Errorf("任务中心未完整初始化")
	}
	if ctx == nil {
		return "", fmt.Errorf("重试任务需要 context")
	}
	prev, err := p.store.GetTask(ctx, taskNo)
	if err != nil {
		return "", err
	}
	h, ok := p.handlers.Get(prev.Kind)
	if !ok {
		return "", fmt.Errorf("任务类型 %q 未注册", prev.Kind)
	}
	if !h.Retryable {
		return "", fmt.Errorf("任务类型 %q 不允许重试（未注册为幂等可重试）", prev.Kind)
	}
	if prev.Status != PersistFailed && prev.Status != PersistInterrupted && prev.Status != PersistCancelled {
		return "", fmt.Errorf("任务 %s 状态 %s 不可重试（仅失败/中断/取消可重试）", taskNo, prev.Status)
	}
	p.center.RegisterCreators(prev.Kind) // 同 Submit：注册过的 kind 即合法提交来源
	newNo, err := newTaskNo()
	if err != nil {
		return "", err
	}
	title := h.Title
	if s := strings.TrimSpace(payloadSummary); s != "" {
		title = title + "：" + s
	}
	rootNo := prev.ParentNo
	if rootNo == "" {
		rootNo = prev.TaskNo
	}
	rec := TaskRecord{TaskNo: newNo, ParentNo: rootNo, AttemptNo: prev.AttemptNo + 1,
		RetryOfNo: prev.TaskNo, Kind: prev.Kind, Title: title, Status: PersistPending,
		CreatedBy: prev.CreatedBy, CreatedAt: time.Now().UTC()}
	if err := p.store.InsertTask(ctx, rec); err != nil {
		return "", fmt.Errorf("重试任务落库失败: %w", err)
	}
	centerID, err := p.center.Submit(Spec{CreatedBy: prev.Kind, Title: title, Run: p.wrap(newNo, h, rec)})
	if err != nil {
		var busy *ErrBusy
		if errors.As(err, &busy) {
			_ = p.store.DeleteTask(ctx, newNo)
			return "", ErrBusyPersist
		}
		_ = p.store.DeleteTask(ctx, newNo)
		return "", err
	}
	p.mu.Lock()
	p.ids[newNo] = centerID
	p.mu.Unlock()
	return newNo, nil
}

// Cancel 取消持久化任务（按 task_no 转发到内存 Center）。
func (p *PersistedCenter) Cancel(taskNo string) (Task, string, bool) {
	p.mu.Lock()
	id := p.ids[taskNo]
	p.mu.Unlock()
	if id == "" {
		return Task{}, "", false
	}
	return p.center.Cancel(id)
}

func (p *PersistedCenter) Center() *Center { return p.center }

// Store 暴露持久化存储（只读查询面）。
func (p *PersistedCenter) Store() PersistStore { return p.store }

// newTaskNo 生成全局唯一任务号：UTC 时间戳 + 8 字节随机（跨重启不重复）。
func newTaskNo() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("生成任务号失败: %w", err)
	}
	return time.Now().UTC().Format("20060102150405") + "-" + hex.EncodeToString(b[:]), nil
}
