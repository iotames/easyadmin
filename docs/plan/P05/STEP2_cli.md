# STEP2：CLI 子命令骨架

状态：待实施

## 目标
按设计 §2.1 契约实现子命令分发与退出码：new/module add/dev/build/doctor/version；本步交付骨架与 dev/build/doctor/version，new/module add 占位报"未实现"（退出码 2）。

## 改动文件清单
- 重构 `cmd/easyadmin/main.go`：分发、退出码 0/2/3/4
- 新增 `cmd/easyadmin/cli_test.go`

## 实施步骤
- [ ] 分发器：无参数/未知子命令输出用法到 stderr，退出码 2
- [ ] version：输出版本；dev/serve：走 STEP1 门面启动服务
- [ ] build：对当前目录 `go build ./...`，退出码映射
- [ ] doctor：校验 Go 可用与 EasyAdmin 依赖可解析，输出口径化结果
- [ ] CLI 单测覆盖退出码语义（不真正监听端口的路径）

## 验证
- 接手核实命令：`go test ./cmd/easyadmin/ -run TestCLI`
- 本步完整验证：
  - [ ] go test ./... && go vet ./...

## 完成标准
- 退出码契约有测试锁定；dev/build/version/doctor 可独立运行

## 实施回填区
### 产物锚点清单
- 新增文件：cmd/easyadmin/cli_test.go
- 新增函数：runCLI(args)（退出码入口）
### 偏差与现场记录
- （空）
