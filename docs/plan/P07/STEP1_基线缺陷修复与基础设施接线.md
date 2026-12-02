# STEP1：基线、缺陷修复与基础设施公开接线（M0）

## 目标

证明当前工程主链与生成链可靠；修复 EA-BUG-01、EA-BUG-02 两个已确认缺陷；交付业务模块消费框架托管基础设施的类型化公开接线契约（组合根显式工厂 + 类型化依赖交付），并通过外部业务消费测试验证实例唯一性、依赖可达性、生命周期与旧模块兼容性。

## 已确认缺陷

- EA-BUG-01：`infra/scheduler/scheduler.go` 首次扫描失败未复位启动状态；`easyadmin.go` 在调度器启动失败时未关闭 listener、未停止 runtime；HTTP Serve 异常退出路径未停止调度循环。
- EA-BUG-02：`cmd/easyadmin/moduleadd.go` 在模块文件落盘前先修改 `webui/pages.js`；`templates/render.go` 分步写入目标文件且无事务回滚。

## 清单

- [x] EA-BUG-01 失败用例（调度器扫描失败复位、启动失败资源回滚、HTTP 退出停止调度）
- [x] EA-BUG-02 失败用例（模块生成失败不留半成品、不误改 pages.js）
- [x] 职责最窄修复两缺陷
- [x] `easyadmin.App` 增加 `UseFactory` 类型化工厂登记（组合根创建托管资源后调用；依赖集合为类型化结构）
- [x] 外部业务消费模块测试：实例唯一、窄接口可达、关闭顺序正确、旧式 `App.Use` 兼容
- [x] `go test ./...`、`go vet ./...`、`go test -race ./...` 全绿
- [x] `examples/biz` 独立 `go test ./...`、`go build ./...`
- [x] 文档同步（架构/契约/指南涉及处）

## 验证命令

```bash
go test ./...
go vet ./...
go test -race ./...
go build ./cmd/easyadmin
```

## 回填区

### 偏差与现场记录

1. EA-BUG-01 修复范围：`scheduler.Start` 扫描失败时复位 `started/cancel`；`easyadmin.go` 调度器启动失败时补 `listener.Close()` + `runtime.Stop()`；停机收口统一追加 `sched.Stop()`（其无返回值，不进 `errors.Join`）。
2. EA-BUG-02 修复范围：`moduleadd` 先渲染模块再登记 pages.js；`renderTree` 改为先写入目标目录内暂存目录、全部成功后逐文件改名落位，中途失败清理暂存目录（不留半成品，也不覆盖既有文件）。
3. `UseFactory` 交付：`easyadmin.RuntimeDeps`（DB/Logger/Storage/Tasks/Scheduler 五项类型化依赖）+ `App.UseFactory(...ModuleFactory)`；工厂模块不回写 `App.modules`，避免重复 Run 产生重复登记。工厂在框架托管资源创建后、运行时装配前调用。
4. 消费验证落在 `examples/biz/factory_test.go`：两个工厂探针收到同一 `*db.DB` 实例，依赖齐全，`App.RunArgs` 全链路启动并优雅停机。
5. 本机 race 测试需 `CGO_ENABLED=1`，环境默认关闭，执行时已显式开启，属环境事实非代码问题。
