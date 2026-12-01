# STEP1：公共装配门面与 Registrar 导出

状态：已实施

## 目标
导出根包 `easyadmin`（New/Use/WithWebAssets/Run）与 `httpapi.NewRegistrar`；框架自身 `cmd/easyadmin` 的服务装配收敛到门面，删除私有 `registrar.go`。

## 改动文件清单
- 新增 `easyadmin.go`（根包装配门面）
- 新增 `infra/httpapi/registrar.go`（module.Registrar 适配导出）
- 修改 `cmd/easyadmin/main.go`（临时：serve 走门面，保留 CLI 待 STEP2 重构）
- 删除 `cmd/easyadmin/registrar.go`

## 实施步骤（完成一项立即勾选保存）
- [x] Registrar 桥接导出（归属按 D1 调整为根包 `easyadmin.NewRegistrar`，语义与原私有桥接一致）✓（go test ./...，通过）
- [x] 根包 `easyadmin.App`：New/Use/WithWebAssets 链式登记；Run(ctx) 承接 conf 加载、db 打开、结构同步、任务/调度/存储装配、kernelapp 生命周期、HTTP 监听与优雅停机；内置模块清单收敛为 `easyadmin.BuiltinModules` ✓（go build ./...，通过）
- [x] cmd/easyadmin/main.go 收敛为薄入口，删除 registrar.go ✓（go vet ./...，通过）
- [x] 单测：Use 收集与顺序、WithWebAssets 生效、NewRegistrar 路由/页面/权限重复登记报错 ✓（go test ./...，通过）

## 验证
- 接手核实命令：`go test ./... -run 'TestAppUse|TestAppWithWebAssets|TestNewRegistrar'`
- 本步完整验证：
  - [ ] gofmt -w（改动 go 文件） && go test ./... && go vet ./...

## 完成标准
- 删除 cmd 私有桥接器后全仓测试通过；门面有独立单测覆盖装配语义

## 实施回填区
### 产物锚点清单
- 新增文件：easyadmin.go、easyadmin_test.go、docs/plan/P05_DECISIONS.md
- 新增函数/类型：easyadmin.App/New/Use/WithWebAssets/Run/NewRegistrar/BuiltinModules；easyadmin.registrar、easyadmin.confRegistrar
- 新增测试：TestAppUseCollectsModules、TestAppWithWebAssets、TestNewRegistrarBridge
### 偏差与现场记录
- D1：NewRegistrar 归属改为根包（archtest 禁止 infra→kernel），见 docs/plan/P05_DECISIONS.md。
- 内置模块清单从 cmd 移入根包并导出为 `easyadmin.BuiltinModules`，pages_test 同步引用。
