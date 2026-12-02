// CLI 子命令分发：退出码契约见 P05 设计计划 §2.1。
// 0 成功；2 用法/参数错误；3 生成或校验失败；4 环境不满足。
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/iotames/easyadmin"
	"github.com/iotames/easyadmin/internal/agentcore"
)

const usage = `用法: easyadmin <子命令> [参数]

子命令:
  new <module-path> <name>  生成业务项目脚手架
  module add <name>         在业务项目内生成模块骨架
  lint                      校验业务页面入口一致性
  dev                       启动管理后台（开发模式请用 -tags dev 构建）
  build                     构建当前项目
  doctor                    检查运行环境
  agent inspect|capabilities|contract get|upgrade-plan  项目快照、能力目录、契约定位与升级影响（Agent 只读入口）
  mcp serve                  MCP 协议适配入口（stdio）
  version                   输出版本
`

// runCLI 是退出码入口；main 以 os.Exit 透传。
func runCLI(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return 2
	}
	switch args[0] {
	case "new":
		return cmdNew(args[1:])
	case "module":
		if len(args) < 2 || args[1] != "add" {
			fmt.Fprintln(os.Stderr, "easyadmin: module 子命令当前只支持 add")
			return 2
		}
		return cmdModuleAdd(args[2:])
	case "lint":
		return cmdLint(args[1:])
	case "dev":
		return serve(args[1:])
	case "build":
		return buildProject()
	case "doctor":
		return doctor()
	case "agent":
		return cmdAgent(args[1:])
	case "mcp":
		return cmdMCP(args[1:])
	case "version":
		fmt.Println("easyadmin", easyadmin.Version)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "easyadmin: 未知子命令 %q\n\n%s", args[0], usage)
		return 2
	}
}

func serve(flags []string) int {
	if err := easyadmin.New().RunArgs(context.Background(), flags); err != nil {
		fmt.Fprintln(os.Stderr, "easyadmin: 服务退出:", err)
		return 3
	}
	return 0
}

func buildProject() int {
	out, err := agentcore.SafeRun(agentcore.CommandSpec{Bin: "go", Args: []string{"build", "./..."}, Timeout: 15 * time.Minute, MaxBytes: 4 << 20})
	if out != "" {
		fmt.Print(out)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "easyadmin: 构建失败:", err)
		return 3
	}
	fmt.Println("构建完成")
	return 0
}

func doctor() int {
	format := "text"
	for i := 0; i < len(os.Args)-1; i++ {
		if os.Args[i] == "doctor" {
			if i+2 < len(os.Args) && os.Args[i+1] == "--format" {
				format = os.Args[i+2]
			}
			break
		}
	}
	report := agentcore.NewReport("doctor", agentcore.DoctorChecks())
	if format == "json" {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
		if !report.Passed {
			return 4
		}
		fmt.Println("CLI 版本:", easyadmin.Version)
		return 0
	}
	for _, r := range report.Results {
		if r.Status == agentcore.StatusPassed {
			continue
		}
		fmt.Fprintln(os.Stderr, "doctor:", r.Message)
	}
	if !report.Passed {
		return 4
	}
	out, err := agentcore.SafeRun(agentcore.CommandSpec{Bin: "go", Args: []string{"version"}})
	if err != nil {
		fmt.Fprintln(os.Stderr, "doctor: go version 执行失败:", err)
		return 4
	}
	fmt.Println("CLI 版本:", easyadmin.Version)
	fmt.Println("Go 工具链:", strings.TrimSpace(string(out)))
	fmt.Println("环境检查通过（go/git 可用）")
	return 0
}
