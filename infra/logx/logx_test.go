package logx

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewWithConfigWritesConfiguredFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "logs", "easyadmin.log")
	logger, err := newWithConfig(Config{
		Level:     "debug",
		ToFile:    true,
		File:      file,
		MaxSizeMB: 50,
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	logger.Debug("写入测试", "answer", 42)
	if err := logger.Close(); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.Contains(text, `"msg":"写入测试"`) || !strings.Contains(text, `"answer":42`) {
		t.Fatalf("日志文件未写入预期结构化内容: %s", text)
	}
}

func TestNewWithConfigDoesNotCreateFileWhenDisabled(t *testing.T) {
	file := filepath.Join(t.TempDir(), "logs", "disabled.log")
	logger, err := newWithConfig(Config{Level: "info", ToFile: false, File: file}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	logger.Info("仅输出标准输出")
	if err := logger.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("未启用文件日志时不应创建文件，stat err=%v", err)
	}
}

func TestNewWithConfigHonorsMaxSize(t *testing.T) {
	file := filepath.Join(t.TempDir(), "logs", "limited.log")
	logger, err := newWithConfig(Config{
		Level:     "info",
		ToFile:    true,
		File:      file,
		MaxSizeMB: 1,
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	payload := strings.Repeat("x", 60_000)
	for i := 0; i < 25; i++ {
		logger.Info("chunk", "payload", payload)
	}
	if err := logger.Close(); err != nil {
		t.Fatal(err)
	}

	fi, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Size() > 1<<20+128*1024 {
		t.Fatalf("日志文件超过大小上限，实际 %d 字节", fi.Size())
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "[log] 文件超限已清空") {
		t.Fatal("日志文件达到上限后未执行截断")
	}
}

func TestNewWithConfigRejectsUnopenableFile(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(parent, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewWithConfig(Config{
		Level:  "info",
		ToFile: true,
		File:   filepath.Join(parent, "easyadmin.log"),
	}); err == nil {
		t.Fatal("无法打开日志文件时应返回错误")
	}
	if _, err := NewWithConfig(Config{Level: "info", ToFile: true}); err == nil {
		t.Fatal("启用文件日志但路径为空时应返回错误")
	}
}
