# STEP5：内置模块页面禁用/替换契约；Provider 示例

状态：已实施

## 目标
内置模块提供页面禁用的公开构造选项（替换 = 业务模块登记新 Page ID，不做覆盖式替换）；Provider 最小契约由消费方定义接口、独立包实现，示例与兼容测试随 STEP6 examples/biz 落地。

## 改动文件清单
- 修改 `apps/system/module.go`：新增页面禁用构造选项
- 新增/修改 `apps/system/module_test.go`

## 实施步骤
- [x] `system.WithDisabledPages(ids ...string)`：Manifest 剔除（菜单/权限目录随之收敛），未知 ID 返回错误；API 路由仍受权限保护 ✓（TestDisabledPagesFilteredFromManifest，通过）
- [x] 替换语义：业务模块登记同路径新 Page ID 可行，不改内置源码 ✓（TestPageReplacementSamePath，通过）
- [x] 选项经根门面 `App.DisableSystemPages` 显式装配传递 ✓（go build ./... + 全量回归，通过）

## 验证
- 接手核实命令：`go test ./apps/system/ -run 'TestDisabledPages'`
- 本步完整验证：
  - [ ] go test ./... && go vet ./...

## 完成标准
- 页面禁用/替换有测试且不改 core；选项公开、显式装配

## 实施回填区
### 产物锚点清单
### 产物锚点清单
- 新增/修改：apps/system/module.go（WithDisabledPages/pageDefs/Manifest 指针化/New 返回 error）、apps/system/disabled_pages_test.go、easyadmin.go（App.systemOptions/DisableSystemPages）
- 新增测试：TestDisabledPagesFilteredFromManifest、TestDisabledPagesUnknownIDRejected、TestPageReplacementSamePath
### 偏差与现场记录
- system.New 签名改为 (*Module, error)（禁用未知 Page ID 需装配期报错），调用点与测试同步更新。
- Provider 消费方示例按切片划分移至 STEP6 examples/biz 一并落地。
