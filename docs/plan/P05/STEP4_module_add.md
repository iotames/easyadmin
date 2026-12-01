# STEP4：module add 生成器与 manifest lint

状态：已实施

## 目标
实现 `easyadmin module add <name>`：生成 app 骨架（app/config/model/service/repository/http/sql 三方言/app_test）与 `webui/assets/pages/<name>/index.js`，并同步 `webui/pages.js` 入口；提供 manifest lint 校验 Manifest/Page ID/entries/SQL 目录一致性。

## 改动文件清单
- 新增 `templates/module/**`（模块骨架模板）
- 新增 `cmd/easyadmin/moduleadd.go`、`cmd/easyadmin/lint.go`
- 新增 `templates/module_test.go`

## 实施步骤
- [x] 模块模板：app/http/model/service/repository/app_test + SQL 三方言幂等建表（表前缀 = 模块名）+ ESM 页面 ✓（TestRenderModuleAndEntry，通过）
- [x] module add：目标已存在/非项目目录拒绝（3）；pages.js 追加入口且重复 Page ID 拒绝；骨架含 Manifest 页面与权限 ✓（TestModuleAddRejections，通过）
- [x] lint：校验 pages.js Page ID 唯一、导入文件存在、app 目录齐全，不一致退出码 3 ✓（cmdLint 实现与用例，通过）
- [x] 测试：module add 后整项目 go mod tidy + go build + go test 通过 ✓（TestGeneratedModuleProjectBuilds，通过）

## 验证
- 接手核实命令：`go test ./templates/ ./cmd/easyadmin/ -run 'TestRenderModule|TestGeneratedModule|TestModuleAdd'`
- 本步完整验证：
  - [ ] go test ./... && go vet ./...

## 完成标准
- 生成模块可构建、Page ID 全局唯一冲突可检测

## 实施回填区
### 产物锚点清单
### 产物锚点清单
- 新增文件：templates/embed.go 追加 ModuleFS、templates/render.go（RenderModule/AppendPageEntry）、templates/module/**（11 个 .tmpl）、cmd/easyadmin/moduleadd.go、cmd/easyadmin/lint.go、cmd/easyadmin/moduleadd_test.go、templates/module_test.go
- 新增函数/类型：templates.ModuleData/RenderModule/AppendPageEntry、cmdModuleAdd、cmdLint；CLI 子命令 lint
- 新增测试：TestRenderModuleAndEntry、TestGeneratedModuleProjectBuilds、TestModuleAddRejections、TestModuleAddRequiresProject
### 偏差与现场记录
- RenderModule 基准目录 = 项目根（模板树自带 apps/ 与 webui/ 层级），首版误传 apps/ 导致双层嵌套，已修正并有测试锁定。
- new/module add 的参数解析改为手动扫描：flag 包遇到首个位置参数即停止，无法支持 `new <path> <name> --replace x` 的常用形态。
- 生成的 repository.go 为结构同步 TODO 占位：业务 SQL 装载与结构同步器尚未在框架侧落地（SCAFFOLD §5.3 的 app Ensure 属后续能力），本期骨架文件只保证可构建可测试，不伪造运行时接线。
