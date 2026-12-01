// EasyAdmin 唯一组合根 CLI 入口：装配收敛到根包门面，本文件只做进程启动。
package main

import (
	"context"
	"log"

	"github.com/iotames/easyadmin"
)

func main() {
	if err := easyadmin.New().Run(context.Background()); err != nil {
		log.Fatalf("easyadmin 退出: %v", err)
	}
}
