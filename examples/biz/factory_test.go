package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/iotames/easyadmin"
	"github.com/iotames/easyadmin/kernel/module"

	_ "modernc.org/sqlite"
)

// probeModule 捕获工厂收到的框架托管依赖，用于验证实例唯一性。
type probeModule struct {
	id   string
	deps easyadmin.RuntimeDeps
}

func (p *probeModule) Manifest() module.Manifest {
	return module.Manifest{ID: p.id, Version: "0.0.1", Description: "工厂接线探针"}
}
func (*probeModule) Declare(module.ConfigRegistrar) error { return nil }
func (*probeModule) Register(module.Registrar) error      { return nil }

// TestUseFactoryInjectsFrameworkOwnedDeps 回归：模块工厂必须拿到同一组框架托管实例，
// 且与旧式 App.Use 模块同链装配、优雅停机正常。
func TestUseFactoryInjectsFrameworkOwnedDeps(t *testing.T) {
	probeA, probeB := &probeModule{id: "probe-a"}, &probeModule{id: "probe-b"}
	app := easyadmin.New().UseFactory(func(deps easyadmin.RuntimeDeps) (module.Module, error) {
		probeA.deps = deps
		return probeA, nil
	}, func(deps easyadmin.RuntimeDeps) (module.Module, error) {
		probeB.deps = deps
		return probeB, nil
	})

	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	args := []string{
		"--listen", "127.0.0.1:0",
		"--data-dir", dir,
		"--db-dsn", filepath.Join(dir, "test.db"),
	}
	if err := app.RunArgs(ctx, args); err != nil {
		t.Fatalf("组合根运行失败: %v", err)
	}

	if probeA.deps.DB == nil || probeB.deps.DB == nil {
		t.Fatal("工厂未收到数据库实例")
	}
	if probeA.deps.DB != probeB.deps.DB {
		t.Fatal("两个工厂收到了不同的数据库实例")
	}
	if probeA.deps.Logger == nil || probeA.deps.Tasks == nil || probeA.deps.Scheduler == nil || probeA.deps.Storage == nil {
		t.Fatal("工厂未收到完整的框架托管依赖")
	}
	if _, err := os.Stat(filepath.Join(dir, "test.db")); err != nil {
		t.Fatalf("数据库未创建: %v", err)
	}
}
