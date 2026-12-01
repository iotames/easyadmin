package tasks

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/iotames/easyadmin/infra/db"
)

// DBTX 抽象 easydb 与事务的共同方法。
type DBTX interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

// SQLStore PersistStore 的 SQL 实现（infra/db 统一入口，不自行建连接池）。
type SQLStore struct {
	d *db.DB
}

func NewSQLStore(d *db.DB) *SQLStore { return &SQLStore{d: d} }

func (s *SQLStore) q() DBTX { return s.d.EasyDB() }

func fmtT(t time.Time) string { return t.UTC().Format(time.RFC3339) }
func nowT() string            { return time.Now().UTC().Format(time.RFC3339) }
func parseT(s string) *time.Time {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return &t
	}
	return nil
}

const taskCols = `task_no, parent_no, attempt_no, retry_of_no, kind, title, status, result_text, error_code, error_text, started_at, finished_at, created_at`

func scanTask(row interface{ Scan(...any) error }) (TaskRecord, error) {
	var r TaskRecord
	var parent, retry, started, finished sql.NullString
	var created string
	if err := row.Scan(&r.TaskNo, &parent, &r.AttemptNo, &retry, &r.Kind, &r.Title, &r.Status,
		&r.ResultText, &r.ErrorCode, &r.ErrorText, &started, &finished, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return r, fmt.Errorf("任务 %s 不存在", r.TaskNo)
		}
		return r, err
	}
	r.ParentNo, r.RetryOfNo = parent.String, retry.String
	r.StartedAt, r.FinishedAt = parseT(started.String), parseT(finished.String)
	if t := parseT(created); t != nil {
		r.CreatedAt = *t
	}
	return r, nil
}

// InsertTask 新增 pending 记录（task_no 唯一冲突视为失败）。
func (s *SQLStore) InsertTask(ctx context.Context, rec TaskRecord) error {
	now := nowT()
	_, err := s.q().Exec(
		`INSERT INTO sys_task (task_no, parent_no, attempt_no, retry_of_no, kind, title, status, created_by, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.TaskNo, nullIfEmpty(rec.ParentNo), rec.AttemptNo, nullIfEmpty(rec.RetryOfNo), rec.Kind, rec.Title, rec.Status, rec.CreatedBy, now, now)
	return err
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// DeleteTask 仅允许删除未启动的 pending 记录（提交失败回滚），终态与运行中记录不可删。
func (s *SQLStore) DeleteTask(ctx context.Context, taskNo string) error {
	res, err := s.q().Exec(`DELETE FROM sys_task WHERE task_no = ? AND status = 'pending'`, taskNo)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("任务 %s 不存在或非 pending，不能删除", taskNo)
	}
	return nil
}

// MarkRunning pending→running 的唯一迁移入口（其余状态非法）。
func (s *SQLStore) MarkRunning(ctx context.Context, taskNo string, at time.Time) error {
	res, err := s.q().Exec(
		`UPDATE sys_task SET status = 'running', started_at = ?, updated_at = ? WHERE task_no = ? AND status = 'pending'`,
		fmtT(at), nowT(), taskNo)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("任务 %s 不处于 pending，非法转 running", taskNo)
	}
	return nil
}

// FinishTask 终态落库（仅 running 可转终态；一次调用同时写终态与结果，取消/成功/失败共用）。
func (s *SQLStore) FinishTask(ctx context.Context, taskNo string, status PersistStatus, resultText, errCode, errText string, at time.Time) error {
	switch status {
	case PersistSuccess, PersistFailed, PersistCancelled, PersistSkipped:
	default:
		return fmt.Errorf("非法终态 %q", status)
	}
	res, err := s.q().Exec(
		`UPDATE sys_task SET status = ?, result_text = ?, error_code = ?, error_text = ?, finished_at = ?, updated_at = ?
		 WHERE task_no = ? AND status = 'running'`,
		status, resultText, errCode, errText, fmtT(at), nowT(), taskNo)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("任务 %s 不处于 running，非法转 %s", taskNo, status)
	}
	return nil
}

// MarkInterrupted 启动收口：遗留 running/pending → interrupted（非终态一律收口，终态不动）。
func (s *SQLStore) MarkInterrupted(ctx context.Context, taskNo, reason string, at time.Time) error {
	_, err := s.q().Exec(
		`UPDATE sys_task SET status = 'interrupted', error_code = 'TASK_INTERRUPTED', error_text = ?, finished_at = ?, updated_at = ?
		 WHERE task_no = ? AND status IN ('running', 'pending')`, reason, fmtT(at), nowT(), taskNo)
	return err
}

func (s *SQLStore) GetTask(ctx context.Context, taskNo string) (TaskRecord, error) {
	r, err := scanTask(s.q().QueryRow(`SELECT `+taskCols+` FROM sys_task WHERE task_no = ?`, taskNo))
	if err != nil {
		return TaskRecord{}, err
	}
	return r, nil
}

// ListTasks 过滤查询（分页上限 200；返回总数供分页）。
func (s *SQLStore) ListTasks(ctx context.Context, f TaskFilter) ([]TaskRecord, int, error) {
	where, args := []string{"1=1"}, []any{}
	add := func(cond string, vals ...any) {
		where = append(where, "("+cond+")")
		args = append(args, vals...)
	}
	if f.Kind != "" {
		add("kind = ?", f.Kind)
	}
	if f.Status != "" {
		add("status = ?", f.Status)
	}
	if f.CreatedBy != "" {
		add("created_by = ?", f.CreatedBy)
	}
	if f.CreatedMin != nil {
		add("created_at >= ?", fmtT(*f.CreatedMin))
	}
	if f.CreatedMax != nil {
		add("created_at <= ?", fmtT(*f.CreatedMax))
	}
	cond := strings.Join(where, " AND ")
	var total int
	if err := s.q().QueryRow(`SELECT COUNT(*) FROM sys_task WHERE `+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}
	rows, err := s.q().Query(
		`SELECT `+taskCols+` FROM sys_task WHERE `+cond+` ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []TaskRecord{}
	for rows.Next() {
		r, err := scanTask(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, r)
	}
	return out, total, rows.Err()
}

// AppendLog 任务日志：seq 由同任务最大值+1 保证递增（单任务执行串行，无并发写）。
func (s *SQLStore) AppendLog(ctx context.Context, taskNo, level, message string, at time.Time) error {
	var seq int64
	err := s.q().QueryRow(`SELECT COALESCE(MAX(seq), 0) + 1 FROM sys_task_log WHERE task_no = ?`, taskNo).Scan(&seq)
	if err != nil {
		return err
	}
	_, err = s.q().Exec(
		`INSERT INTO sys_task_log (task_no, seq, level, message, created_at) VALUES (?, ?, ?, ?, ?)`,
		taskNo, seq, level, message, fmtT(at))
	return err
}

// ListLogs 任务日志（seq 升序，limit 上限 500）。
func (s *SQLStore) ListLogs(_ context.Context, taskNo string, limit int) ([]TaskLog, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	rows, err := s.q().Query(
		`SELECT seq, level, message, created_at FROM sys_task_log WHERE task_no = ? ORDER BY seq ASC LIMIT ?`, taskNo, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TaskLog{}
	for rows.Next() {
		var l TaskLog
		var created string
		if err := rows.Scan(&l.Seq, &l.Level, &l.Message, &created); err != nil {
			return nil, err
		}
		if t := parseT(created); t != nil {
			l.CreatedAt = *t
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
