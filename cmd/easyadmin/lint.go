// easyadmin lint：校验业务项目 webui/pages.js 与页面文件、SQL 目录的一致性。
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
)

var entryPattern = regexp.MustCompile(`(?m)^\s*'([^']+)'\s*:\s*\(\)\s*=>\s*import\('([^']+)'\)`)

// cmdLint 校验 pages.js：Page ID 唯一、导入文件存在；SQL 目录声明与 app 目录一致。
func cmdLint(args []string) int {
	pagesPath := filepath.Join("webui", "pages.js")
	src, err := os.ReadFile(pagesPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "easyadmin lint: 未找到 webui/pages.js，请在业务项目根目录执行")
		return 3
	}
	seen := map[string]bool{}
	var ids []string
	rc := 0
	for _, m := range entryPattern.FindAllStringSubmatch(string(src), -1) {
		id, target := m[1], m[2]
		if seen[id] {
			fmt.Fprintf(os.Stderr, "lint: Page ID 重复: %s\n", id)
			rc = 3
			continue
		}
		seen[id] = true
		ids = append(ids, id)
		if _, err := os.Stat(filepath.Join("webui", filepath.FromSlash(target))); err != nil {
			fmt.Fprintf(os.Stderr, "lint: %s 导入文件不存在: %s\n", id, target)
			rc = 3
		}
	}
	for _, id := range ids {
		appDir := filepath.Join("apps", id)
		if _, err := os.Stat(appDir); err != nil {
			fmt.Fprintf(os.Stderr, "lint: Page ID %s 缺少 apps/%s 目录\n", id, id)
			rc = 3
		}
	}
	if rc == 0 {
		sort.Strings(ids)
		fmt.Println("lint 通过：", len(ids), "个业务页面入口一致")
	}
	return rc
}
