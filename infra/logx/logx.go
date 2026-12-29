// Package logx 是应用日志的统一门面，基于标准库 log/slog 语义。
// 统一携带 request_id 等结构化字段；底层可替换为 easyserver/log 适配器。
package logx

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Config 是 Logger 的构造配置。
type Config struct {
	Level     string
	ToFile    bool
	File      string
	MaxSizeMB int64
}

// Logger 包装 *slog.Logger，提供稳定门面。
type Logger struct {
	l       *slog.Logger
	closeFn func() error
}

// New 按级别创建默认 JSON 日志器。level 支持 debug/info/warn/error，未知值回落 info。
func New(level string) *Logger {
	logger, _ := NewWithConfig(Config{Level: level})
	return logger
}

func parseLevel(level string) slog.Level {
	var lv slog.Level
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		lv = slog.LevelDebug
	case "warn", "warning":
		lv = slog.LevelWarn
	case "error":
		lv = slog.LevelError
	default:
		lv = slog.LevelInfo
	}
	return lv
}

// NewWithConfig 按启动配置创建日志器；ToFile 为 true 时同时写入指定文件和标准输出。
// 文件路径为空或无法打开时返回错误，避免配置已启用但静默不落盘。
func NewWithConfig(cfg Config) (*Logger, error) {
	return newWithConfig(cfg, os.Stdout)
}

func newWithConfig(cfg Config, console io.Writer) (*Logger, error) {
	var (
		w       io.Writer = console
		closeFn func() error
	)
	if cfg.ToFile {
		maxBytes := cfg.MaxSizeMB * 1024 * 1024
		if maxBytes < 0 {
			maxBytes = 0
		}
		fw, err := newFileWriter(cfg.File, maxBytes)
		if err != nil {
			return nil, fmt.Errorf("logx: 打开日志文件 %q: %w", cfg.File, err)
		}
		w = io.MultiWriter(console, fw)
		var (
			once     sync.Once
			closeErr error
		)
		closeFn = func() error {
			once.Do(func() { closeErr = fw.Close() })
			return closeErr
		}
	}
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: parseLevel(cfg.Level)})
	return &Logger{l: slog.New(h), closeFn: closeFn}, nil
}

// fileWriter 是 logx 自带的同步文件日志写入器；按大小上限截断后继续写入。
// 不自带异步队列，避免后台 goroutine 与进程停机之间的排空竞态。
type fileWriter struct {
	mu      sync.Mutex
	f       *os.File
	maxSize int64
}

func newFileWriter(path string, maxSize int64) (*fileWriter, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("日志文件路径为空")
	}
	if maxSize < 0 {
		maxSize = 0
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	return &fileWriter{f: f, maxSize: maxSize}, nil
}

func (w *fileWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.f == nil {
		return 0, os.ErrClosed
	}
	if w.maxSize > 0 {
		fi, err := w.f.Stat()
		if err != nil {
			return 0, err
		}
		if fi.Size() >= w.maxSize {
			if err := w.f.Truncate(0); err != nil {
				return 0, err
			}
			if _, err := w.f.Seek(0, io.SeekStart); err != nil {
				return 0, err
			}
			if _, err := w.f.WriteString("[log] 文件超限已清空\n"); err != nil {
				return 0, err
			}
		}
	}
	if _, err := w.f.Seek(0, io.SeekEnd); err != nil {
		return 0, err
	}
	return w.f.Write(p)
}

func (w *fileWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.f == nil {
		return nil
	}
	err := w.f.Close()
	w.f = nil
	return err
}

// NewWithHandler 用自定义 handler 构造，便于对接外部日志后端或测试。
func NewWithHandler(h slog.Handler) *Logger { return &Logger{l: slog.New(h)} }

// With 返回附加字段的派生 Logger。
func (l *Logger) With(args ...any) *Logger {
	if l == nil || l.l == nil {
		return l
	}
	return &Logger{l: l.l.With(args...), closeFn: l.closeFn}
}

// WithRequestID 返回带 request_id 的派生 Logger。
func (l *Logger) WithRequestID(id string) *Logger { return l.With("request_id", id) }

// Close 排空并关闭文件日志；未启用文件日志或重复调用时安全返回 nil。
func (l *Logger) Close() error {
	if l == nil || l.closeFn == nil {
		return nil
	}
	return l.closeFn()
}

// Debug/Info/Warn/Error 统一日志入口。
func (l *Logger) Debug(msg string, args ...any) { l.log(slog.LevelDebug, msg, args...) }
func (l *Logger) Info(msg string, args ...any)  { l.log(slog.LevelInfo, msg, args...) }
func (l *Logger) Warn(msg string, args ...any)  { l.log(slog.LevelWarn, msg, args...) }
func (l *Logger) Error(msg string, args ...any) { l.log(slog.LevelError, msg, args...) }

func (l *Logger) log(lv slog.Level, msg string, args ...any) {
	if l == nil || l.l == nil {
		return
	}
	l.l.Log(context.Background(), lv, msg, args...)
}
