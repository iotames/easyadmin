# STEP3：templates/app 脚手架与 new 命令

状态：已实施

## 目标
按 `docs/SCAFFOLD_AND_UPGRADE.md` §2 文件树实现模板与 `easyadmin new`：变量渲染、临时目录生成、可选构建校验（--no-build）、失败不留半成品、目标非空拒绝。

## 改动文件清单
- 新增 `templates/embed.go`、`templates/app/**`（.tmpl 文件）
- 新增 `cmd/easyadmin/new.go`（new 子命令实现）
- 新增 `templates/render_test.go` 或 `cmd/easyadmin/new_test.go`

## 实施步骤
- [x] 模板文件：go.mod/.gitignore/README/Makefile/cmd/main.go/apps/webui/config，变量仅五项 ✓（TestRenderGolden，通过）
- [x] templates 包：`all:app` embed（含点文件）+ Render（路径与内容替换，剥离 .tmpl 后缀）✓（go build ./...，通过）
- [x] new 实现：目标非空拒绝（3）、临时目录生成、go mod tidy + go build 校验、--no-build、--replace 本地联调、成功后同卷原子移动、失败清理 ✓（go vet ./...，通过）
- [x] 测试：渲染 golden；生成项目注入 replace 指向仓库根并 tidy+build ✓（TestGeneratedProjectBuilds，通过）

## 验证
- 接手核实命令：`go test ./templates/ ./cmd/easyadmin/ -run 'TestRender|TestGenerated|TestCLI'`
- 本步完整验证：
  - [ ] go test ./... && go vet ./...

## 完成标准
- 生成的最小项目在测试环境可构建；main.go 只 import 公开门面

## 实施回填区
### 产物锚点清单
### 产物锚点清单
- 新增文件：templates/embed.go、templates/render.go、templates/app/**（11 个 .tmpl）、cmd/easyadmin/new.go、templates/render_test.go
- 新增函数/类型：templates.ScaffoldData/Render、cmdNew
- 新增测试：TestRenderGolden、TestGeneratedProjectBuilds
### 偏差与现场记录
- EasyAdminVersion 落 go.mod 时加 `v` 前缀（Go module 要求合法 semver），CLI 版本常量不变。
- 新增 `--replace` 参数：框架 v0.x 未发布到 module proxy，本地联调与测试按 SCAFFOLD §5.7 以 replace 指向仓库内副本；正式项目不写 replace。
### 偏差与现场记录
- （空）
