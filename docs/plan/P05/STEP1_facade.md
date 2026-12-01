# STEP1：公共装配门面与 Registrar 导出

状态：待实施

## 目标
导出根包 `easyadmin`（New/Use/WithWebAssets/Run）与 `httpapi.NewRegistrar`；框架自身 `cmd/easyadmin` 的服务装配收敛到门面，删除私有 `registrar.go`。

## 改动文件清单
- 新增 `easyadmin.go`（根包装配门面）
- 新增 `infra/httpapi/registrar.go`（module.Registrar 适配导出）
- 修改 `cmd/easyadmin/main.go`（临时：serve 走门面，保留 CLI 待 STEP2 重构）
- 删除 `cmd/easyadmin/registrar.go`

## 实施步骤（完成一项立即勾选保存）
- [ ] infra/httpapi 新增 `NewRegistrar(*Router, *Catalog) module.Registrar`，实现 Handle/RegisterPage/RegisterPermission 与现私有桥接语义一致
- [ ] 根包 `easyadmin.App`：New() 装配内置模块清单来源复用；Use/WithWebAssets 链式登记；Run(ctx) 承接 conf 加载、db 打开、结构同步、任务/调度/存储装配、kernelapp 生命周期、HTTP 监听与优雅停机
- [ ] cmd/easyadmin/main.go 改为调用门面，删除 registrar.go
- [ ] 门面单测：Use 登记 fake 模块、重复 Page ID 启动失败、WithWebAssets 传入后 HandlerOptions.AppAssets 生效

## 验证
- 接手核实命令：`go test ./... -run 'TestFacade|TestNewRegistrar'`
- 本步完整验证：
  - [ ] gofmt -w（改动 go 文件） && go test ./... && go vet ./...

## 完成标准
- 删除 cmd 私有桥接器后全仓测试通过；门面有独立单测覆盖装配语义

## 实施回填区
### 产物锚点清单
- 新增文件：easyadmin.go、infra/httpapi/registrar.go
- 新增函数/类型：easyadmin.App/New/Use/WithWebAssets/Run；httpapi.NewRegistrar
- 新增测试：（实施时登记）
### 偏差与现场记录
- （空）
