// easyadmin lint：校验业务项目 webui/pages.js 与页面文件、apps 目录的一致性。
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/iotames/easyadmin/internal/agentcore"
)

// cmdLint 校验 pages.js：Page ID 唯一、导入文件存在、apps 目录一致；--format json 输出机器可读报告。
func cmdLint(args []string) int {
	format := "text"
	for i := 0; i < len(args); i++ {
		if args[i] == "--format" && i+1 < len(args) {
			format = args[i+1]
			i++
		} else if strings.HasPrefix(args[i], "--format=") {
			format = strings.TrimPrefix(args[i], "--format=")
		}
	}
	if format != "json" && format != "text" {
		fmt.Fprintf(os.Stderr, "easyadmin lint: 不支持的输出格式 %q\n", format)
		return 2
	}
	report := agentcore.NewReport("lint", agentcore.LintChecks("."))
	if format == "json" {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		for _, r := range report.Results {
			if r.Status == agentcore.StatusPassed {
				fmt.Println("lint:", r.Message)
			} else {
				fmt.Fprintf(os.Stderr, "lint: %s\n", r.Message)
			}
		}
	}
	if report.Passed {
		return 0
	}
	return 3
}
