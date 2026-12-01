# STEP2：CLI 子命令骨架

状态：已实施

## 目标
按设计 §2.1 契约实现子命令分发与退出码：new/module add/dev/build/doctor/version；本步交付骨架与 dev/build/doctor/version，new/module add 占位报"未实现"（退出码 2）。

## 改动文件清单
- 重构 `cmd/easyadmin/main.go`：分发、退出码 0/2/3/4
- 新增 `cmd/easyadmin/cli_test.go`

## 实施步骤
- [x] 分发器：无参数/未知子命令/未实现占位输出用法到 stderr，退出码 2 ✓（go test ./cmd/easyadmin/ -run TestCLI，通过）
- [x] version：输出版本；dev：走门面 RunArgs 启动服务 ✓（go build ./...，通过）
- [x] build：当前目录 `go build ./...`，失败退出码 3 ✓（TestCLIBuildProject，通过）
- [x] doctor：校验 Go 工具链并输出版本信息 ✓（runCLI(["doctor"]) 人工执行，通过）
- [x] CLI 单测覆盖退出码语义 ✓（go test ./...，通过）

## 验证
- 接手核实命令：`go test ./cmd/easyadmin/ -run 'TestCLI'`
- 本步完整验证：
  - [ ] go test ./... && go vet ./...

## 完成标准
- 退出码契约有测试锁定；dev/build/version/doctor 可独立运行

## 实施回填区
### 产物锚点清单
### 产物锚点清单
- 新增文件：cmd/easyadmin/cli.go、cmd/easyadmin/cli_test.go；修改 cmd/easyadmin/main.go、easyadmin.go
- 新增函数：runCLI、serve、buildProject、doctor；easyadmin.App.RunArgs
- 新增测试：TestCLIRunExitCodes、TestCLIBuildProject
### 偏差与现场记录
- 门面新增 `App.RunArgs(ctx, args)`：CLI 的 dev 子命令需要把子命令后的 flags 传给 conf，而设计冻结的 `Run(ctx)` 固定读 os.Args，属实施层等价扩展，不改对外契约。
- new/module 暂返回退出码 2 的占位（STEP3/STEP4 交付），与设计口径"未实现命令不伪造"一致。
### 偏差与现场记录
- （空）
