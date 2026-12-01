# STEP3：templates/app 脚手架与 new 命令

状态：待实施

## 目标
按 `docs/SCAFFOLD_AND_UPGRADE.md` §2 文件树实现模板与 `easyadmin new`：变量渲染、临时目录生成、可选构建校验（--no-build）、失败不留半成品、目标非空拒绝。

## 改动文件清单
- 新增 `templates/embed.go`、`templates/app/**`（.tmpl 文件）
- 新增 `cmd/easyadmin/new.go`（new 子命令实现）
- 新增 `templates/render_test.go` 或 `cmd/easyadmin/new_test.go`

## 实施步骤
- [ ] 模板文件：go.mod/.gitignore/README/Makefile/cmd/main.go/apps/webui/config，变量仅 AppName/ModulePath/EasyAdminModule/EasyAdminVersion/GoVersion
- [ ] templates 包：embed + 渲染（路径变量替换 + 文件内容替换）
- [ ] new 实现：校验目标非空拒绝（退出码 3）、临时目录、默认 go build 校验、--no-build、成功后原子移动、失败清理
- [ ] 测试：渲染 golden（含变量替换与文件树）；生成到 t.TempDir 后注入 replace 指向仓库根并 `go build ./...`

## 验证
- 接手核实命令：`go test ./templates/ ./cmd/easyadmin/ -run TestNew`
- 本步完整验证：
  - [ ] go test ./... && go vet ./...

## 完成标准
- 生成的最小项目在测试环境可构建；main.go 只 import 公开门面

## 实施回填区
### 产物锚点清单
- 新增文件：templates/embed.go、templates/app/*、cmd/easyadmin/new.go
- 新增测试：（实施时登记）
### 偏差与现场记录
- （空）
