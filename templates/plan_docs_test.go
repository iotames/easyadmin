package templates

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPlanTemplatesRendered 校验计划模板生成与关键章节齐全。
func TestPlanTemplatesRendered(t *testing.T) {
	dir := renderTo(t, ScaffoldData{AppName: "shop", ModulePath: "example.com/shop", EasyAdminModule: "github.com/iotames/easyadmin", EasyAdminVersion: "v0.1.0-p03", GoVersion: "1.26"})
	required := map[string][]string{
		"docs/engineering/PLAN_DESIGN_TEMPLATE.md": {"非目标", "现状结论", "验收条件", "决策记录"},
		"docs/engineering/PLAN_IMPL_TEMPLATE.md":   {"切片清单", "红线摘录", "停机线"},
		"docs/engineering/STEP_TEMPLATE.md":        {"清单", "验证命令", "回填区"},
	}
	for rel, sections := range required {
		data, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			t.Fatalf("缺少生成文件 %s: %v", rel, err)
		}
		text := string(data)
		if strings.Contains(text, "{{.") {
			t.Fatalf("%s 存在未替换占位符", rel)
		}
		for _, section := range sections {
			if !strings.Contains(text, section) {
				t.Fatalf("%s 缺少章节 %q", rel, section)
			}
		}
	}
}
