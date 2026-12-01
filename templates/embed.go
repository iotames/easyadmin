// Package templates 内嵌脚手架源，供 easyadmin new 生成业务项目。
// 模板文件以 .tmpl 结尾，不直接参与构建。
package templates

import "embed"

//go:embed all:app
var AppFS embed.FS

//go:embed all:module
var ModuleFS embed.FS
