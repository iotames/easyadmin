// Package db 提供 SQL-first 数据访问、建表检查和结构差异分析。
//
// 本包只保留通用能力：连接管理、脚本读取、幂等建表、表/列/索引结构比对与安全 SQL 生成。
// 具体业务表名、业务字段和业务 SQL 由调用方通过 TableSpec/SQLSource 传入。
package db

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/iotames/easydb"
)

// DBTX 抽象 easydb 与事务（*sql.Tx）的共同方法，供不需要请求取消的底层辅助逻辑使用。
// 应用仓储应优先使用 DB 的 Context 方法，避免数据库查询脱离请求生命周期。
type DBTX interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

// FormatTime 统一数据库时间列格式（UTC RFC3339）。
func FormatTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// NowText 返回当前时间的 UTC RFC3339 文本。
func NowText() string { return time.Now().UTC().Format(time.RFC3339) }

// ParseTime 严格解析数据库时间列文本。
func ParseTime(s string) (time.Time, error) { return time.Parse(time.RFC3339, s) }

// ParseTimePtr 宽松解析数据库时间列文本，失败返回 nil（适用于可空列）。
func ParseTimePtr(s string) *time.Time {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return &t
	}
	return nil
}

// SQLSource 按脚本文件名返回 SQL 文本，方言目录和嵌入/外挂策略由实现方决定。
type SQLSource interface {
	SQL(name string) (string, error)
}

// MapSource 是内存 SQL 脚本源，适合测试和少量内嵌脚本。
type MapSource map[string]string

// SQL 返回指定脚本。
func (m MapSource) SQL(name string) (string, error) {
	txt, ok := m[name]
	if !ok {
		return "", fmt.Errorf("db: SQL 脚本 %q 不存在", name)
	}
	return txt, nil
}

// DB 是通用数据访问对象，持有 easydb、可扩展 SQL 脚本源和底层连接。
type DB struct {
	edb       *easydb.EasyDb
	sourceMu  sync.RWMutex
	sources   []SQLSource
	driver    string
}

// Open 打开数据库并绑定初始 SQL 脚本源。
func Open(driver, dsn string, source SQLSource) (*DB, error) {
	if driver == "" {
		return nil, fmt.Errorf("db: 驱动名不能为空")
	}
	sqldb, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("db: 打开驱动 %s 失败: %w", driver, err)
	}
	d := &DB{
		edb:    easydb.NewEasyDbBySqlDB(sqldb),
		driver: driver,
	}
	if source != nil {
		d.sources = append(d.sources, source)
	}
	return d, nil
}

// EasyDB 返回底层 easydb 对象。新仓储应使用本包提供的 Context 方法。
func (d *DB) EasyDB() *easydb.EasyDb {
	if d == nil {
		return nil
	}
	return d.edb
}

// Driver 返回当前驱动名。
func (d *DB) Driver() string {
	if d == nil {
		return ""
	}
	return d.driver
}

// RegisterSQLSource 登记一个业务模块的结构脚本源。
// 应在应用启动/模块工厂阶段调用；已登记的源不会被移除，查找顺序为注册顺序。
// 脚本名应包含模块命名空间，避免与核心或其他模块脚本冲突。
func (d *DB) RegisterSQLSource(source SQLSource) error {
	if d == nil || d.edb == nil {
		return fmt.Errorf("db: 未打开数据库")
	}
	if source == nil {
		return fmt.Errorf("db: SQLSource 不能为空")
	}
	d.sourceMu.Lock()
	d.sources = append(d.sources, source)
	d.sourceMu.Unlock()
	return nil
}

// SQL 返回指定脚本；先查初始核心源，再按注册顺序查找业务模块源。
func (d *DB) SQL(name string) (string, error) {
	if d == nil {
		return "", fmt.Errorf("db: 未打开数据库")
	}
	d.sourceMu.RLock()
	sources := append([]SQLSource(nil), d.sources...)
	d.sourceMu.RUnlock()
	if len(sources) == 0 {
		return "", fmt.Errorf("db: 未配置 SQLSource，无法读取 %q", name)
	}
	var (
		found   bool
		content string
		lastErr error
	)
	for _, source := range sources {
		txt, err := source.SQL(name)
		if err != nil {
			lastErr = err
			continue
		}
		if found {
			return "", fmt.Errorf("db: SQL 脚本 %q 在多个 SQLSource 中重复注册", name)
		}
		found = true
		content = txt
	}
	if found {
		return content, nil
	}
	if lastErr != nil {
		return "", fmt.Errorf("db: SQL 脚本 %q 未找到: %w", name, lastErr)
	}
	return "", fmt.Errorf("db: SQL 脚本 %q 未找到", name)
}

func (d *DB) sqlDB() (*sql.DB, error) {
	if d == nil || d.edb == nil || d.edb.GetSqlDB() == nil {
		return nil, fmt.Errorf("db: 未打开数据库")
	}
	return d.edb.GetSqlDB(), nil
}

// ExecContext 执行受 ctx 取消与 deadline 控制的 SQL 写操作。
func (d *DB) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	if ctx == nil {
		return nil, fmt.Errorf("db: SQL 操作需要 context")
	}
	sqldb, err := d.sqlDB()
	if err != nil {
		return nil, err
	}
	return sqldb.ExecContext(ctx, query, args...)
}

// QueryContext 执行受 ctx 取消与 deadline 控制的 SQL 查询。
func (d *DB) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if ctx == nil {
		return nil, fmt.Errorf("db: SQL 操作需要 context")
	}
	sqldb, err := d.sqlDB()
	if err != nil {
		return nil, err
	}
	return sqldb.QueryContext(ctx, query, args...)
}

// QueryRowContext 创建受 ctx 取消与 deadline 控制的单行查询。
// 返回的 sql.Row 会在 Scan 时报告查询/取消错误；第二个返回值用于报告 DB 装配错误。
func (d *DB) QueryRowContext(ctx context.Context, query string, args ...any) (*sql.Row, error) {
	if ctx == nil {
		return nil, fmt.Errorf("db: SQL 操作需要 context")
	}
	sqldb, err := d.sqlDB()
	if err != nil {
		return nil, err
	}
	return sqldb.QueryRowContext(ctx, query, args...), nil
}

// Close 关闭数据库连接。
func (d *DB) Close() error {
	sqldb, err := d.sqlDB()
	if err != nil {
		return nil
	}
	return sqldb.Close()
}
