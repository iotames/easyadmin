package agentcore

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestGetContract 校验契约定位真实存在；框架仓库根执行。
func TestGetContract(t *testing.T) {
	root := "../.."
	doc, err := GetContract(root, "api")
	if err != nil {
		t.Fatal(err)
	}
	if doc.Path != "docs/API.md" {
		t.Fatalf("定位错误: %+v", doc)
	}
	if _, err := GetContract(root, "nope"); err == nil {
		t.Fatal("未登记主题应报错")
	}
	for _, topic := range ContractTopics() {
		if _, err := GetContract(root, topic); err != nil {
			t.Fatalf("主题 %s 定位失效: %v", topic, fmt.Sprint(err))
		}
	}
}

func writeGoMod(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestInspectBusinessProject 校验业务项目识别与依赖来源解析。
func TestInspectBusinessProject(t *testing.T) {
	dir := t.TempDir()
	writeGoMod(t, dir, "module example.com/shop\n\ngo 1.26\n\nrequire github.com/iotames/easyadmin v0.6.0\n")
	snap, err := Inspect(dir)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Kind != KindBusiness {
		t.Fatalf("应识别为业务项目，实际 %s", snap.Kind)
	}
	if snap.EasyAdmin.Required != "v0.6.0" || snap.EasyAdmin.Source != SourceModule {
		t.Fatalf("依赖解析错误: %+v", snap.EasyAdmin)
	}
	if snap.Schema != SchemaVersion {
		t.Fatalf("schema 版本错误: %d", snap.Schema)
	}
}

// TestInspectFrameworkRepo 校验框架仓库识别。
func TestInspectFrameworkRepo(t *testing.T) {
	snap, err := Inspect("../..")
	if err != nil {
		t.Fatal(err)
	}
	if snap.Kind != KindFramework {
		t.Fatalf("应识别为框架仓库，实际 %s", snap.Kind)
	}
	if snap.ModulePath != easyadminModulePath {
		t.Fatalf("module path 错误: %s", snap.ModulePath)
	}
}

// TestInspectRejectsNonModule 校验缺 go.mod 显式报错，不猜测。
func TestInspectRejectsNonModule(t *testing.T) {
	if _, err := Inspect(t.TempDir()); err == nil {
		t.Fatal("缺 go.mod 应报错")
	}
}

// TestCapabilityCatalogGuards 守护测试：条目唯一、字段完整、import 包真实存在。
func TestCapabilityCatalogGuards(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range Capabilities() {
		if c.ID == "" || seen[c.ID] {
			t.Fatalf("能力 ID 空或重复: %s", c.ID)
		}
		seen[c.ID] = true
		for _, field := range []string{c.Category, c.Import, c.Description, c.Boundary} {
			if strings.TrimSpace(field) == "" {
				t.Fatalf("能力 %s 字段不完整", c.ID)
			}
		}
	}
	imports := make([]string, 0, len(capabilityCatalog))
	for _, c := range capabilityCatalog {
		imports = append(imports, c.Import)
	}
	cmd := exec.Command("go", append([]string{"list"}, imports...)...)
	cmd.Dir = "../.."
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("能力目录存在失效条目:\n%s", out)
	}
	if _, err := FindCapability("infra.db"); err != nil {
		t.Fatal(err)
	}
	if _, err := FindCapability("nope"); err == nil {
		t.Fatal("未登记能力应报错")
	}
}

// TestInspectToleratesLatestVersion 回归：Go 工具链合法的 latest 版本不应导致快照失败。
// 脚手架 --no-build 生成的 go.mod 即此形态，tidy 之前 Agent 只读入口也必须可用。
func TestInspectToleratesLatestVersion(t *testing.T) {
	dir := t.TempDir()
	writeGoMod(t, dir, "module example.com/shop\n\ngo 1.26\n\nrequire github.com/iotames/easyadmin latest\n")
	snap, err := Inspect(dir)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Kind != KindBusiness || snap.ModulePath != "example.com/shop" {
		t.Fatalf("快照解析错误: %+v", snap)
	}
}
