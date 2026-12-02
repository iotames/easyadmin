# S6 双项目接入

## 清单

- [x] 用 `easyadmin new` 生成两个独立示例项目（shop、crm），只以公开 CLI/装配门面接入
- [x] 各自 `go build ./...`、`go test ./...` 通过；升级演练（旧模板 → 新版）一次

## 验证

- 两个项目构建/测试命令输出回填

## 偏差与现场记录

## 偏差与现场记录

- shop、crm 由 `easyadmin new ... --replace <框架目录>` 生成（模块路径 example.com/shop、example.com/crm），均通过 `go mod tidy`、`go build ./...`、`go test ./...`。
- 升级演练：`shop-legacy` 由 P05 旧版 CLI 生成，先以旧框架 replace 构建通过，再把 replace 切到新版框架构建通过——旧模板接入新版内核零修改，公开面向下兼容成立。
- 演练暴露第三个缺陷并修复：未注入版本时 `easyadmin new` 生成非法 go.mod（`cmd/easyadmin/new.go` scaffoldEasyadminVersion 降级 latest）。
