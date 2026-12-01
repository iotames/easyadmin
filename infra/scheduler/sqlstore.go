package scheduler

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/iotames/easyadmin/infra/db"
)

// scheduleDBTX 抽象 easydb 与事务的共同方法。
type scheduleDBTX interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

// SQLStore Store 的 SQL 实现：登记行持久化，启停状态由 config_key 指向的配置项实时计算
// （不落库，配置值是唯一真源）；周期不落库，由 syncEntries 每轮携带注册 Plan/plan_key。
type SQLStore struct {
	d      *db.DB
	config ConfigLookup
}

// NewSQLStore 创建 SQL Store。config 用于 List 时按 config_key 计算 Enabled。
func NewSQLStore(d *db.DB, config ConfigLookup) *SQLStore {
	return &SQLStore{d: d, config: config}
}

func (s *SQLStore) q() scheduleDBTX { return s.d.EasyDB() }

func fmtT(t time.Time) string { return t.UTC().Format(time.RFC3339) }
func parseT(s string) *time.Time {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return &t
	}
	return nil
}

// Sync 幂等登记/更新：只写登记字段（name/title/config_key/plan_key/remark），
// 保留既有运行状态列（last_*/pending_task_id/next_run_at）。
func (s *SQLStore) Sync(_ context.Context, entries []Entry) error {
	for _, e := range entries {
		_, err := s.q().Exec(
			`INSERT INTO sys_schedule (name, title, config_key, plan_key, remark, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?)
			 ON CONFLICT(name) DO UPDATE SET
			   title = excluded.title, config_key = excluded.config_key,
			   plan_key = excluded.plan_key, remark = excluded.remark, updated_at = excluded.updated_at`,
			e.Name, e.Title, e.ConfigKey, e.PlanKey, e.Remark, time.Now().UTC().Format(time.RFC3339))
		if err != nil {
			return fmt.Errorf("调度登记 %s 落库失败: %w", e.Name, err)
		}
	}
	return nil
}

const scheduleCols = `name, title, config_key, plan_key, remark, last_status, last_message, last_task_id, pending_task_id, last_run_at, next_run_at`

func (s *SQLStore) scanEntry(row interface{ Scan(...any) error }, config ConfigLookup) (Entry, error) {
	var e Entry
	var lastRun, nextRun sql.NullString
	if err := row.Scan(&e.Name, &e.Title, &e.ConfigKey, &e.PlanKey, &e.Remark, &e.LastStatus,
		&e.LastMessage, &e.LastTaskID, &e.PendingTaskID, &lastRun, &nextRun); err != nil {
		return e, err
	}
	if config != nil {
		if v, ok := config(e.ConfigKey); ok {
			e.Enabled = configBool(func(string) (string, bool) { return v, true }, e.ConfigKey)
		}
	}
	e.LastRunAt, e.NextRunAt = parseT(lastRun.String), parseT(nextRun.String)
	return e, nil
}

// List 返回全部登记行（Enabled 按 config 实时计算；Plan 由调用方注册表补充）。
func (s *SQLStore) List(_ context.Context) ([]Entry, error) {
	rows, err := s.q().Query(`SELECT ` + scheduleCols + ` FROM sys_schedule ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Entry{}
	for rows.Next() {
		e, err := s.scanEntry(rows, s.config)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// MarkRunning 记录最近派发任务并置跟踪指针（pending_task_id 必须引用真实任务记录，由调用方保证）。
func (s *SQLStore) MarkRunning(_ context.Context, name, taskID string, at time.Time) error {
	_, err := s.q().Exec(
		`UPDATE sys_schedule SET last_task_id = ?, pending_task_id = ?, last_status = 'running',
		   next_run_at = ?, updated_at = ? WHERE name = ?`,
		taskID, taskID, fmtT(at), time.Now().UTC().Format(time.RFC3339), name)
	return err
}

// MarkFinished 任务收口：清跟踪指针、记录结果；status/message 来自任务终态或调度 skipped。
func (s *SQLStore) MarkFinished(_ context.Context, name, status, message string, at time.Time) error {
	if len(message) > 255 {
		message = message[:255]
	}
	_, err := s.q().Exec(
		`UPDATE sys_schedule SET pending_task_id = '', last_status = ?, last_message = ?,
		   last_run_at = ?, updated_at = ? WHERE name = ?`,
		status, message, fmtT(at), time.Now().UTC().Format(time.RFC3339), name)
	return err
}

func (s *SQLStore) SetNext(_ context.Context, name string, at time.Time) error {
	_, err := s.q().Exec(`UPDATE sys_schedule SET next_run_at = ?, updated_at = ? WHERE name = ?`,
		fmtT(at), time.Now().UTC().Format(time.RFC3339), name)
	return err
}

// AdoptPending 返回启动时仍带 pending_task_id 的登记行（调用方据此接管或收口）。
func (s *SQLStore) AdoptPending(_ context.Context) ([]Entry, error) {
	rows, err := s.q().Query(`SELECT ` + scheduleCols + ` FROM sys_schedule WHERE pending_task_id != ''`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Entry{}
	for rows.Next() {
		e, err := s.scanEntry(rows, s.config)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
