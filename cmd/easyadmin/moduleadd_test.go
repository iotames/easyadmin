package main

import (
	"os"
	"path/filepath"
	"testing"
)

func setupProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "webui"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "webui", "pages.js"), []byte("export default {};\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	wd, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(wd) })
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestModuleAddRejections(t *testing.T) {
	dir := setupProject(t)
	if got := cmdModuleAdd([]string{"orders", "--title", "订单"}); got != 0 {
		t.Fatalf("首次 module add 应成功，实际 %d", got)
	}
	if got := cmdModuleAdd([]string{"orders"}); got != 3 {
		t.Fatalf("重复模块应拒绝并退出码 3，实际 %d", got)
	}
	if got := cmdModuleAdd(nil); got != 2 {
		t.Fatalf("缺参应退出码 2，实际 %d", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "apps", "orders", "app.go")); err != nil {
		t.Fatalf("模块未生成: %v", err)
	}
}

func TestModuleAddRequiresProject(t *testing.T) {
	dir := t.TempDir()
	wd, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(wd) })
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	if got := cmdModuleAdd([]string{"orders"}); got != 3 {
		t.Fatalf("非项目目录应拒绝并退出码 3，实际 %d", got)
	}
}
