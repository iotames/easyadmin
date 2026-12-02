package agentcore

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTree(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

const healthyPages = "export default {\n  'orders': () => import('./assets/pages/orders/index.js'),\n};\n"

// TestLintChecksHealthy 正例：入口、文件、模块目录齐全时全部通过。
func TestLintChecksHealthy(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"webui/pages.js":                     healthyPages,
		"webui/assets/pages/orders/index.js": "export default {}",
		"apps/orders/app.go":                 "package orders",
	})
	report := NewReport("lint", LintChecks(dir))
	if !report.Passed {
		t.Fatalf("应通过: %+v", report.Results)
	}
}

// TestLintChecksFailures 负例：重复 ID、文件缺失、模块目录缺失各触发一条规则。
func TestLintChecksFailures(t *testing.T) {
	dir := t.TempDir()
	pages := "export default {\n" +
		"  'orders': () => import('./assets/pages/orders/index.js'),\n" +
		"  'orders': () => import('./assets/pages/orders/index.js'),\n" +
		"  'ghost': () => import('./assets/pages/ghost/index.js'),\n" +
		"  'orphan': () => import('./assets/pages/orphan/index.js'),\n" +
		"};\n"
	writeTree(t, dir, map[string]string{
		"webui/pages.js":                     pages,
		"webui/assets/pages/orphan/index.js": "export default {}",
	})
	report := NewReport("lint", LintChecks(dir))
	if report.Passed {
		t.Fatal("应不通过")
	}
	saw := map[string]bool{}
	for _, r := range report.Results {
		if r.RuleID == RulePagesDuplicateID || r.RuleID == RulePagesFileMissing || r.RuleID == RulePagesAppMissing {
			saw[r.RuleID] = true
		}
	}
	for _, rule := range []string{RulePagesDuplicateID, RulePagesFileMissing, RulePagesAppMissing} {
		if !saw[rule] {
			t.Fatalf("缺少规则触发: %s", rule)
		}
	}
}

// TestLintChecksRequiresProject 负例：非业务项目显式失败，不猜测。
func TestLintChecksRequiresProject(t *testing.T) {
	report := NewReport("lint", LintChecks(t.TempDir()))
	if report.Passed || report.Results[0].RuleID != "PAGES.ENTRY_TABLE" {
		t.Fatalf("缺 pages.js 应失败: %+v", report.Results)
	}
}

// TestDoctorChecks 正例：本机 go/git 可用即通过。
func TestDoctorChecks(t *testing.T) {
	report := NewReport("doctor", DoctorChecks())
	if !report.Passed {
		t.Fatalf("本机应通过: %+v", report.Results)
	}
}
