package templates

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestAgentDocsRendered 校验 Agent 工程入口文件的占位符全部替换、无残留模板语法。
func TestAgentDocsRendered(t *testing.T) {
	dir := renderTo(t, ScaffoldData{AppName: "shop", ModulePath: "example.com/shop", EasyAdminModule: "github.com/iotames/easyadmin", EasyAdminVersion: "v0.1.0-p03", GoVersion: "1.26"})
	for _, rel := range []string{
		"AGENTS.md",
		"docs/engineering/WORKFLOW.md",
		"docs/engineering/PROJECT_CONTRACT.md",
		"docs/engineering/COMMANDS.md",
		"skills/easyadmin-engineering/SKILL.md",
	} {
		data, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			t.Fatalf("缺少生成文件 %s: %v", rel, err)
		}
		if strings.Contains(string(data), "{{.AppName}}") {
			t.Fatalf("%s 存在未替换占位符", rel)
		}
		if rel != "skills/easyadmin-engineering/SKILL.md" {
			continue
		}
		// Skill frontmatter：name 与目录一致，description 非空。
		text := string(data)
		if !strings.HasPrefix(text, "---\n") {
			t.Fatal("SKILL.md 缺少 frontmatter")
		}
		fm := text[4 : strings.Index(text[4:], "\n---")+4]
		if !regexp.MustCompile(`(?m)^name: easyadmin-engineering$`).MatchString(fm) {
			t.Fatalf("SKILL.md name 与目录不一致:\n%s", fm)
		}
		if !regexp.MustCompile(`(?m)^description: .+$`).MatchString(fm) {
			t.Fatal("SKILL.md 缺少 description")
		}
	}
}
