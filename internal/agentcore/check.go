package agentcore

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
)

// 检查状态与级别：Rule ID 由本包唯一登记，弃用不复用。
const (
	StatusPassed  = "passed"
	StatusFailed  = "failed"
	StatusSkipped = "skipped"

	LevelError   = "error"
	LevelWarning = "warning"
)

// 检查规则 ID 单一登记点。
const (
	RulePagesDuplicateID = "PAGES.DUPLICATE_ID"
	RulePagesFileMissing = "PAGES.FILE_MISSING"
	RulePagesAppMissing  = "PAGES.APP_DIR_MISSING"
	RuleGoToolchain      = "ENV.GO_TOOLCHAIN"
	RuleGitToolchain     = "ENV.GIT_TOOLCHAIN"
)

// CheckResult 是一次检查的单条结果。
type CheckResult struct {
	RuleID   string `json:"rule_id"`
	Level    string `json:"level"`
	Status   string `json:"status"`
	Message  string `json:"message"`
	Evidence string `json:"evidence,omitempty"`
	FixHint  string `json:"fix_hint,omitempty"`
}

// CheckReport 是机器可读检查报告。
type CheckReport struct {
	Schema  int           `json:"schema"`
	Command string        `json:"command"`
	Passed  bool          `json:"passed"`
	Results []CheckResult `json:"results"`
}

var entryPattern = regexp.MustCompile(`(?m)^\s*'([^']+)'\s*:\s*\(\)\s*=>\s*import\('([^']+)'\)`)

// LintChecks 校验业务项目 webui/pages.js 与页面文件、apps 目录一致性。
// dir 是业务项目根目录。
func LintChecks(dir string) []CheckResult {
	var results []CheckResult
	src, err := os.ReadFile(filepath.Join(dir, "webui", "pages.js"))
	if err != nil {
		return []CheckResult{{
			RuleID: "PAGES.ENTRY_TABLE", Level: LevelError, Status: StatusFailed,
			Message: "未找到 webui/pages.js", Evidence: err.Error(),
			FixHint: "在业务项目根目录执行，或用脚手架重新生成项目",
		}}
	}
	seen := map[string]bool{}
	var ids []string
	for _, m := range entryPattern.FindAllStringSubmatch(string(src), -1) {
		id, target := m[1], m[2]
		if seen[id] {
			results = append(results, CheckResult{
				RuleID: RulePagesDuplicateID, Level: LevelError, Status: StatusFailed,
				Message:  fmt.Sprintf("Page ID 重复: %s", id),
				Evidence: target, FixHint: "删除重复入口，保持 Page ID 唯一",
			})
			continue
		}
		seen[id] = true
		ids = append(ids, id)
		if _, err := os.Stat(filepath.Join(dir, "webui", filepath.FromSlash(target))); err != nil {
			results = append(results, CheckResult{
				RuleID: RulePagesFileMissing, Level: LevelError, Status: StatusFailed,
				Message:  fmt.Sprintf("%s 导入文件不存在: %s", id, target),
				Evidence: target, FixHint: "补齐 webui/assets/pages 对应页面文件",
			})
		}
	}
	for _, id := range ids {
		if _, err := os.Stat(filepath.Join(dir, "apps", id)); err != nil {
			results = append(results, CheckResult{
				RuleID: RulePagesAppMissing, Level: LevelError, Status: StatusFailed,
				Message:  fmt.Sprintf("Page ID %s 缺少 apps/%s 目录", id, id),
				Evidence: filepath.ToSlash(filepath.Join("apps", id)),
				FixHint:  "创建对应业务模块目录或移除入口",
			})
		}
	}
	if len(results) == 0 {
		sort.Strings(ids)
		results = append(results, CheckResult{
			RuleID: "PAGES.ENTRY_TABLE", Level: LevelError, Status: StatusPassed,
			Message: fmt.Sprintf("页面入口一致（%d 个）", len(ids)),
		})
	}
	return results
}

// DoctorChecks 检查运行环境必需工具。
func DoctorChecks() []CheckResult {
	var results []CheckResult
	checkTool := func(ruleID, bin string) {
		path, err := exec.LookPath(bin)
		if err != nil {
			results = append(results, CheckResult{
				RuleID: ruleID, Level: LevelError, Status: StatusFailed,
				Message: fmt.Sprintf("未找到 %s 命令", bin), FixHint: "安装并加入 PATH",
			})
			return
		}
		results = append(results, CheckResult{
			RuleID: ruleID, Level: LevelError, Status: StatusPassed,
			Message: fmt.Sprintf("%s 可用", bin), Evidence: path,
		})
	}
	checkTool(RuleGoToolchain, "go")
	checkTool(RuleGitToolchain, "git")
	return results
}

// NewReport 汇总结果生成报告；任一 failed 即整体未通过。
func NewReport(command string, results []CheckResult) CheckReport {
	passed := true
	for _, r := range results {
		if r.Status == StatusFailed {
			passed = false
			break
		}
	}
	return CheckReport{Schema: SchemaVersion, Command: command, Passed: passed, Results: results}
}
