package templates

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const testData = `export default {};`

func renderTo(t *testing.T, data ScaffoldData) string {
	t.Helper()
	dir := t.TempDir()
	if err := Render(data, dir); err != nil {
		t.Fatalf("渲染失败: %v", err)
	}
	return dir
}

func TestRenderGolden(t *testing.T) {
	data := ScaffoldData{AppName: "shop", ModulePath: "example.com/shop", EasyAdminModule: "github.com/iotames/easyadmin", EasyAdminVersion: "v0.1.0-p03", GoVersion: "1.26"}
	dir := renderTo(t, data)

	for _, want := range []string{
		"go.mod", ".gitignore", "README.md", "Makefile",
		"cmd/shop/main.go", "apps/README.md",
		"webui/embed.go", "webui/pages.js", "webui/assets/styles/app.css",
		"config/app.env.example",
	} {
		if _, err := os.Stat(filepath.Join(dir, want)); err != nil {
			t.Fatalf("缺少生成文件 %s: %v", want, err)
		}
	}
	goMod, _ := os.ReadFile(filepath.Join(dir, "go.mod"))
	for _, want := range []string{"module example.com/shop", "go 1.26", "github.com/iotames/easyadmin v0.1.0-p03"} {
		if !strings.Contains(string(goMod), want) {
			t.Fatalf("go.mod 缺少 %q:\n%s", want, goMod)
		}
	}
	pages, _ := os.ReadFile(filepath.Join(dir, "webui", "pages.js"))
	if strings.TrimSpace(string(pages)) != testData {
		t.Fatalf("pages.js 应为空入口表，实际 %q", pages)
	}
	if strings.Contains(string(goMod), "{{") {
		t.Fatal("go.mod 存在未替换变量")
	}
	main, _ := os.ReadFile(filepath.Join(dir, "cmd", "shop", "main.go"))
	if !strings.Contains(string(main), "WithWebAssets(projectweb.Assets())") {
		t.Fatal("生成项目 main.go 必须预置业务资源挂载（否则 module add 后页面 404）")
	}
}

// TestGeneratedProjectBuilds 把 replace 指向仓库根后构建，验证生成项目只依赖公开门面。
func TestGeneratedProjectBuilds(t *testing.T) {
	if testing.Short() {
		t.Skip("短测试跳过 go build")
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	dir := renderTo(t, ScaffoldData{AppName: "shop", ModulePath: "example.com/shop", EasyAdminModule: "github.com/iotames/easyadmin", EasyAdminVersion: "v0.1.0-p03", GoVersion: "1.26"})
	goModPath := filepath.Join(dir, "go.mod")
	content, err := os.ReadFile(goModPath)
	if err != nil {
		t.Fatal(err)
	}
	content = append(content, []byte("replace github.com/iotames/easyadmin => "+root+"\n")...)
	if err := os.WriteFile(goModPath, content, 0o644); err != nil {
		t.Fatal(err)
	}
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir, tidy.Stdout, tidy.Stderr = dir, os.Stdout, os.Stderr
	if err := tidy.Run(); err != nil {
		t.Fatalf("生成项目 go mod tidy 失败: %v", err)
	}
	build := exec.Command("go", "build", "./...")
	build.Dir, build.Stdout, build.Stderr = dir, os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		t.Fatalf("生成项目构建失败: %v", err)
	}
}
