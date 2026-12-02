// EasyAdmin 唯一组合根 CLI 入口：子命令分发与进程退出码。
package main

import (
	"os"

	_ "modernc.org/sqlite" // 生产二进制显式注册 SQLite 驱动；测试已注册，主程序缺失会导致 prod 构建无法用 sqlite 启动。
)

func main() {
	os.Exit(runCLI(os.Args[1:]))
}
