// easyadmin agent：Agent 工程核心的 CLI 只读入口。
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/iotames/easyadmin/internal/agentcore"
)

// cmdAgent 分发 agent 子命令；inspect 输出项目快照，capabilities 输出能力目录。
func cmdAgent(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "easyadmin agent: 用法 agent inspect [--format json] | agent capabilities [--format json]")
		return 2
	}
	format := "text"
	rest := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--format" && i+1 < len(args):
			i++
			format = args[i]
		case strings.HasPrefix(args[i], "--format="):
			format = strings.TrimPrefix(args[i], "--format=")
		default:
			rest = append(rest, args[i])
		}
	}
	if format != "json" && format != "text" {
		fmt.Fprintf(os.Stderr, "easyadmin agent: 不支持的输出格式 %q\n", format)
		return 2
	}
	if len(rest) == 0 {
		fmt.Fprintln(os.Stderr, "easyadmin agent: 用法 agent inspect [--format json] | agent capabilities [--format json]")
		return 2
	}
	switch rest[0] {
	case "inspect":
		return agentInspect(format)
	case "capabilities":
		return agentCapabilities(format)
	case "contract":
		if len(rest) < 3 || rest[1] != "get" {
			fmt.Fprintln(os.Stderr, "easyadmin agent: 用法 agent contract get <topic>")
			return 2
		}
		return agentContractGet(rest[2])
	case "upgrade-plan":
		return cmdAgentUpgradePlan(rest[1:])
	default:
		fmt.Fprintf(os.Stderr, "easyadmin agent: 未知子命令 %q\n", rest[0])
		return 2
	}
}

func printJSON(v any) int {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintln(os.Stderr, "easyadmin agent:", err)
		return 3
	}
	return 0
}

func agentInspect(format string) int {
	snap, err := agentcore.Inspect(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "easyadmin agent:", err)
		return 3
	}
	if format == "json" {
		return printJSON(snap)
	}
	fmt.Printf("schema=%d kind=%s module=%s go=%s\n", snap.Schema, snap.Kind, snap.ModulePath, snap.GoVersion)
	if snap.EasyAdmin.Source != "" {
		fmt.Printf("easyadmin=%s source=%s\n", snap.EasyAdmin.Required, snap.EasyAdmin.Source)
	}
	fmt.Printf("git branch=%s dirty=%t\n", snap.Git.Branch, snap.Git.Dirty)
	for _, k := range []string{"module", "manifests", "config", "routes"} {
		fmt.Printf("%s=%s\n", k, snap.Availability[k])
	}
	return 0
}

func agentCapabilities(format string) int {
	caps := agentcore.Capabilities()
	if format == "json" {
		return printJSON(caps)
	}
	for _, c := range caps {
		fmt.Printf("%s\t%s\t%s\t%s\n", c.ID, c.Category, c.Import, c.Description)
	}
	return 0
}

func agentContractGet(topic string) int {
	doc, err := agentcore.GetContract(".", topic)
	if err != nil {
		fmt.Fprintln(os.Stderr, "easyadmin agent:", err)
		return 3
	}
	return printJSON(doc)
}
