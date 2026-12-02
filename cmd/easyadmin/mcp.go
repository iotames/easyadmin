// easyadmin mcp：MCP 协议适配入口（stdio）；不参与业务应用启动主链。
package main

import (
	"os"

	"github.com/iotames/easyadmin/internal/agentmcp"
)

// cmdMCP 分发 mcp 子命令；当前仅支持 serve（stdio 传输）。
func cmdMCP(args []string) int {
	if len(args) != 1 || args[0] != "serve" {
		os.Stderr.WriteString("easyadmin mcp: 用法 mcp serve（stdio 传输）\n")
		return 2
	}
	if err := agentmcp.ServeStdio(os.Stdin, os.Stdout); err != nil {
		os.Stderr.WriteString("easyadmin mcp: " + err.Error() + "\n")
		return 3
	}
	return 0
}
