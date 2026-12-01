package templates

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderModuleAndEntry(t *testing.T) {
	project := renderTo(t, ScaffoldData{AppName: "shop", ModulePath: "example.com/shop", EasyAdminModule: "github.com/iotames/easyadmin", EasyAdminVersion: "v0.1.0-p03", GoVersion: "1.26"})
	if err := RenderModule(ModuleData{Module: "orders", Title: "订单"}, project); err != nil {
		t.Fatalf("模块渲染失败: %v", err)
	}
	if err := AppendPageEntry(filepath.Join(project, "webui", "pages.js"), "orders"); err != nil {
		t.Fatalf("入口登记失败: %v", err)
	}
	if err := AppendPageEntry(filepath.Join(project, "webui", "pages.js"), "orders"); err == nil {
		t.Fatal("重复 Page ID 应拒绝")
	}
	for _, want := range []string{
		"apps/orders/app.go", "apps/orders/http.go", "apps/orders/model.go",
		"apps/orders/service.go", "apps/orders/repository.go", "apps/orders/app_test.go",
		"apps/orders/sql/sqlite/001_init.sql", "apps/orders/sql/mysql/001_init.sql",
		"apps/orders/sql/postgres/001_init.sql",
		"webui/assets/pages/orders/index.js",
	} {
		if _, err := os.Stat(filepath.Join(project, want)); err != nil {
			t.Fatalf("缺少生成文件 %s: %v", want, err)
		}
	}
	pages, _ := os.ReadFile(filepath.Join(project, "webui", "pages.js"))
	if !strings.Contains(string(pages), "'orders': () => import('./assets/pages/orders/index.js'),") {
		t.Fatalf("pages.js 入口未登记:\n%s", pages)
	}
}

// TestGeneratedModuleProjectBuilds 验证 module add 后整项目可构建。
func TestGeneratedModuleProjectBuilds(t *testing.T) {
	if testing.Short() {
		t.Skip("短测试跳过 go build")
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	project := renderTo(t, ScaffoldData{AppName: "shop", ModulePath: "example.com/shop", EasyAdminModule: "github.com/iotames/easyadmin", EasyAdminVersion: "v0.1.0-p03", GoVersion: "1.26"})
	goModPath := filepath.Join(project, "go.mod")
	content, _ := os.ReadFile(goModPath)
	content = append(content, []byte("replace github.com/iotames/easyadmin => "+root+"\n")...)
	if err := os.WriteFile(goModPath, content, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RenderModule(ModuleData{Module: "orders", Title: "订单"}, project); err != nil {
		t.Fatal(err)
	}
	if err := AppendPageEntry(filepath.Join(project, "webui", "pages.js"), "orders"); err != nil {
		t.Fatal(err)
	}
	run := func(name string, arg ...string) {
		t.Helper()
		cmd := exec.Command(name, arg...)
		cmd.Dir, cmd.Stdout, cmd.Stderr = project, os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("%v 失败: %v", arg, err)
		}
	}
	run("go", "mod", "tidy")
	run("go", "build", "./...")
	run("go", "test", "./apps/orders/")
}
