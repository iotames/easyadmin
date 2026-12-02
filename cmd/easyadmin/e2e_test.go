package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iotames/easyadmin/internal/agentcore"
	"github.com/iotames/easyadmin/internal/agentmcp"
	"github.com/iotames/easyadmin/templates"
)

const e2eTimeoutUnit = time.Minute

// TestEndToEndBusinessProject 是 M8 端到端验收：
// 生成业务项目 → module add 生成模块 → 构建 → 快照/检查/升级分析 → MCP 工具调用。
func TestEndToEndBusinessProject(t *testing.T) {
	if testing.Short() {
		t.Skip("端到端验收需要完整构建环境")
	}
	project := t.TempDir()
	repoRoot, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if err := templates.Render(templates.ScaffoldData{
		AppName: "shop", ModulePath: "example.com/shop",
		EasyAdminModule: "github.com/iotames/easyadmin", EasyAdminVersion: "v0.1.0-p03", GoVersion: "1.26",
	}, project); err != nil {
		t.Fatalf("脚手架生成失败: %v", err)
	}
	goMod := "module example.com/shop\n\ngo 1.26\n\nrequire github.com/iotames/easyadmin v0.1.0-p03\n\nreplace github.com/iotames/easyadmin => " + filepath.ToSlash(repoRoot) + "\n"
	if err := os.WriteFile(filepath.Join(project, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. module add 生成模块并登记页面入口。
	wd, _ := os.Getwd()
	if err := os.Chdir(project); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
	if got := cmdModuleAdd([]string{"orders", "--title", "订单"}); got != 0 {
		t.Fatalf("module add 失败，退出码 %d", got)
	}

	// 2. 整项目构建。
	if out, err := agentcore.SafeRun(agentcore.CommandSpec{Bin: "go", Args: []string{"mod", "tidy"}, Timeout: 15 * e2eTimeoutUnit}); err != nil {
		t.Fatalf("go mod tidy 失败: %v\n%s", err, out)
	}
	if out, err := agentcore.SafeRun(agentcore.CommandSpec{Bin: "go", Args: []string{"build", "./..."}, Timeout: 15 * e2eTimeoutUnit, MaxBytes: 4 << 20}); err != nil {
		t.Fatalf("生成项目构建失败: %v\n%s", err, out)
	}

	// 3. Agent 只读入口：快照识别业务项目，lint 通过，升级分析就绪。
	snap, err := agentcore.Inspect(project)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Kind != agentcore.KindBusiness || snap.EasyAdmin.Source != agentcore.SourceReplace {
		t.Fatalf("快照识别错误: %+v", snap.EasyAdmin)
	}
	if report := agentcore.NewReport("lint", agentcore.LintChecks(project)); !report.Passed {
		t.Fatalf("lint 未通过: %+v", report.Results)
	}
	impact := agentcore.AnalyzeUpgrade(snap, "v0.2.0")
	// 模板使用预发布版本号（v0.1.0-p03），语义解析按设计返回 needs-review 并要求人工核对。
	if impact.Verdict != "needs-review" {
		t.Fatalf("升级分析结论错误: %s", impact.Verdict)
	}

	// 4. MCP 工具调用与 CLI 等价：同一核心输出业务项目快照。
	resp, code := agentmcp.Handle([]byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"project_inspect","arguments":{}}}`))
	if code == 0 {
		t.Fatal("MCP 请求被当作通知")
	}
	var parsed struct {
		Result struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		} `json:"result"`
	}
	if err := json.Unmarshal(resp, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Result.IsError || !strings.Contains(parsed.Result.Content[0].Text, `"kind":"business"`) {
		t.Fatalf("MCP 快照结果错误: %s", parsed.Result.Content[0].Text)
	}
}
