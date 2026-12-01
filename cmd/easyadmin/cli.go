// CLI 子命令分发：退出码契约见 P05 设计计划 §2.1。
// 0 成功；2 用法/参数错误；3 生成或校验失败；4 环境不满足。
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/iotames/easyadmin"
)

const usage = `用法: easyadmin <子命令> [参数]

子命令:
  new <module-path> <name>  生成业务项目脚手架
  module add <name>         在业务项目内生成模块骨架
  dev                       启动管理后台（开发模式请用 -tags dev 构建）
  build                     构建当前项目
  doctor                    检查运行环境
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
		fmt.Fprintln(os.Stderr, "easyadmin: module add 尚未实现（P05 STEP4 交付）")
		return 2
	case "dev":
		return serve(args[1:])
	case "build":
		return buildProject()
	case "doctor":
		return doctor()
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
	cmd := exec.Command("go", "build", "./...")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "easyadmin: 构建失败:", err)
		return 3
	}
	fmt.Println("构建完成")
	return 0
}

func doctor() int {
	goBin, err := exec.LookPath("go")
	if err != nil {
		fmt.Fprintln(os.Stderr, "doctor: 未找到 go 命令，请安装 Go 工具链")
		return 4
	}
	out, err := exec.Command(goBin, "version").Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "doctor: go version 执行失败:", err)
		return 4
	}
	fmt.Println("CLI 版本:", easyadmin.Version)
	fmt.Println("Go 工具链:", strings.TrimSpace(string(out)))
	fmt.Println("环境检查通过")
	return 0
}
