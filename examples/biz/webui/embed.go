// Package webui 承载业务示例页面与静态资源，挂载到 /assets/app/。
package webui

import (
	"embed"
	"io/fs"
)

//go:embed pages.js
//go:embed assets
var content embed.FS

// Assets 返回业务资源根目录。
func Assets() fs.FS { return content }
