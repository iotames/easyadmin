// easyadmin new：生成业务项目脚手架（P05 设计 §2.1、SCAFFOLD §3）。
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"

	"github.com/iotames/easyadmin"
	"github.com/iotames/easyadmin/templates"
)

var appNamePattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// cmdNew 生成项目到当前目录 ./<name>；失败清理临时目录，不留半成品。
func cmdNew(args []string) int {
	fs := flag.NewFlagSet("new", flag.ContinueOnError)
	noBuild := fs.Bool("no-build", false, "跳过生成后的构建校验")
	replaceDir := fs.String("replace", "", "在 go.mod 写入本地 EasyAdmin replace（联调用）")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "easyadmin new: 用法 new <module-path> <name>")
		return 2
	}
	modulePath, name := fs.Arg(0), fs.Arg(1)
	if !appNamePattern.MatchString(name) {
		fmt.Fprintln(os.Stderr, "easyadmin new: 项目名必须以小写字母开头，仅含小写字母、数字和连字符")
		return 2
	}
	target, _ := filepath.Abs(name)
	if entries, err := os.ReadDir(target); err == nil && len(entries) > 0 {
		fmt.Fprintf(os.Stderr, "easyadmin new: 目标目录 %s 已存在且非空，拒绝覆盖\n", target)
		return 3
	}

	tmp, err := os.MkdirTemp(filepath.Dir(target), ".easyadmin-new-*")
	if err != nil {
		fmt.Fprintln(os.Stderr, "easyadmin new:", err)
		return 4
	}
	defer os.RemoveAll(tmp)

	data := templates.ScaffoldData{
		AppName:          name,
		ModulePath:       modulePath,
		EasyAdminModule:  "github.com/iotames/easyadmin",
		EasyAdminVersion: "v" + easyadmin.Version,
		GoVersion:        "1.26",
	}
	if err := templates.Render(data, tmp); err != nil {
		fmt.Fprintln(os.Stderr, "easyadmin new: 渲染失败:", err)
		return 3
	}
	if *replaceDir != "" {
		goMod := filepath.Join(tmp, "go.mod")
		content, err := os.ReadFile(goMod)
		if err != nil {
			fmt.Fprintln(os.Stderr, "easyadmin new:", err)
			return 3
		}
		content = append(content, []byte("replace github.com/iotames/easyadmin => "+*replaceDir+"\n")...)
		if err := os.WriteFile(goMod, content, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "easyadmin new:", err)
			return 3
		}
	}
	if !*noBuild {
		tidy := exec.Command("go", "mod", "tidy")
		tidy.Dir, tidy.Stdout, tidy.Stderr = tmp, os.Stdout, os.Stderr
		if err := tidy.Run(); err != nil {
			fmt.Fprintln(os.Stderr, "easyadmin new: 依赖整理失败；可用 --replace <框架目录> 联调或 --no-build 跳过")
			return 3
		}
		build := exec.Command("go", "build", "./...")
		build.Dir, build.Stdout, build.Stderr = tmp, os.Stdout, os.Stderr
		if err := build.Run(); err != nil {
			fmt.Fprintln(os.Stderr, "easyadmin new: 构建校验失败；发布前可加 --replace <框架目录> 或 --no-build 跳过")
			return 3
		}
	}
	if err := os.Rename(tmp, target); err != nil {
		fmt.Fprintln(os.Stderr, "easyadmin new: 原子替换失败:", err)
		return 3
	}
	fmt.Printf("项目已生成: %s\n下一步:\n  cd %s\n  go mod tidy\n  easyadmin dev\n", target, name)
	return 0
}
