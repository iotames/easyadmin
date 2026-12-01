// biz 业务示例唯一组合根：只走公开门面装配。
package main

import (
	"context"
	"log"

	"example.com/biz/apps/orders"
	"example.com/biz/providers/localfs"
	projectweb "example.com/biz/webui"
	"github.com/iotames/easyadmin"

	_ "modernc.org/sqlite"
)

func main() {
	app := easyadmin.New().
		Use(must(orders.New(orders.WithFileStore(localfs.New("./data/orders-files"))))).
		WithWebAssets(projectweb.Assets())
	if err := app.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func must(m *orders.Module, err error) *orders.Module {
	if err != nil {
		log.Fatal(err)
	}
	return m
}
