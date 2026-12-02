// easyadmin agent upgrade-plan：只读升级影响报告。
package main

import (
	"fmt"
	"os"

	"github.com/iotames/easyadmin/internal/agentcore"
)

// cmdAgentUpgradePlan 输出升级影响报告；--format json 可选。
func cmdAgentUpgradePlan(args []string) int {
	format, target := "text", ""
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--target" && i+1 < len(args):
			i++
			target = args[i]
		case args[i] == "--format" && i+1 < len(args):
			i++
			format = args[i]
		}
	}
	if target == "" {
		fmt.Fprintln(os.Stderr, "easyadmin agent: 用法 upgrade-plan --target <version> [--format json]")
		return 2
	}
	snap, err := agentcore.Inspect(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "easyadmin agent:", err)
		return 3
	}
	report := agentcore.AnalyzeUpgrade(snap, target)
	if format == "json" {
		return printJSON(report)
	}
	fmt.Printf("verdict=%s current=%s target=%s source=%s\n", report.Verdict, report.CurrentVersion, report.TargetVersion, report.Source)
	for _, a := range report.Advisories {
		fmt.Println("提示:", a)
	}
	for _, c := range report.ManualChecks {
		fmt.Println("人工核对:", c)
	}
	return 0
}
