// EasyAdmin 唯一组合根 CLI 入口：子命令分发与进程退出码。
package main

import (
	"os"
)

func main() {
	os.Exit(runCLI(os.Args[1:]))
}
