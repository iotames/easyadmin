// easyadmin module add：在业务项目内生成模块骨架并同步 webui/pages.js。
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/iotames/easyadmin/templates"
)

// cmdModuleAdd 在当前目录的项目内生成 apps/<name> 与页面入口。
func cmdModuleAdd(args []string) int {
	title := ""
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--title" && i+1 < len(args):
			i++
			title = args[i]
		case strings.HasPrefix(arg, "--title="):
			title = strings.TrimPrefix(arg, "--title=")
		case strings.HasPrefix(arg, "-"):
			fmt.Fprintf(os.Stderr, "easyadmin module add: 未知参数 %s\n", arg)
			return 2
		default:
			positional = append(positional, arg)
		}
	}
	if len(positional) != 1 {
		fmt.Fprintln(os.Stderr, "easyadmin module add: 用法 module add <name>")
		return 2
	}
	name := positional[0]
	if !appNamePattern.MatchString(name) {
		fmt.Fprintln(os.Stderr, "easyadmin module add: 模块名必须以小写字母开头，仅含小写字母、数字和连字符")
		return 2
	}
	pagesPath := filepath.Join("webui", "pages.js")
	if _, err := os.Stat(pagesPath); err != nil {
		fmt.Fprintln(os.Stderr, "easyadmin module add: 未找到 webui/pages.js，请在业务项目根目录执行")
		return 3
	}
	if _, err := os.Stat(filepath.Join("apps", name)); err == nil {
		fmt.Fprintf(os.Stderr, "easyadmin module add: 模块 %s 已存在，拒绝覆盖\n", name)
		return 3
	}
	if title == "" {
		title = name
	}
	if err := templates.RenderModule(templates.ModuleData{Module: name, Title: title}, "."); err != nil {
		fmt.Fprintln(os.Stderr, "easyadmin module add: 渲染失败:", err)
		return 3
	}
	if err := templates.AppendPageEntry(pagesPath, name); err != nil {
		fmt.Fprintln(os.Stderr, "easyadmin module add:", err)
		return 3
	}
	fmt.Printf("模块 %s 已生成（apps/%s、webui/assets/pages/%s、pages.js 入口已登记）\n下一步: go build ./... 验证\n", name, name, name)
	return 0
}
