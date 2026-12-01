# STEP5：内置模块页面禁用/替换契约；Provider 示例

状态：待实施

## 目标
内置模块提供页面禁用的公开构造选项（替换 = 业务模块登记新 Page ID，不做覆盖式替换）；Provider 最小契约由消费方定义接口、独立包实现，示例与兼容测试随 STEP6 examples/biz 落地。

## 改动文件清单
- 修改 `apps/system/module.go`：新增页面禁用构造选项
- 新增/修改 `apps/system/module_test.go`

## 实施步骤
- [ ] `system.WithDisabledPages(ids ...string)`：Manifest.Pages 与 Register 登记均剔除，未知 ID 返回错误
- [ ] 替换语义：业务模块登记同路径新 Page ID 即生效（菜单/catalog 行为），不改内置源码；补测试
- [ ] 选项经根门面 `App` 装配可传递（如 New 后可对内置模块传选项，保持显式装配）

## 验证
- 接手核实命令：`go test ./apps/system/ ./... -run TestDisabledPages`
- 本步完整验证：
  - [ ] go test ./... && go vet ./...

## 完成标准
- 页面禁用/替换有测试且不改 core；选项公开、显式装配

## 实施回填区
### 产物锚点清单
- 新增函数：system.WithDisabledPages
### 偏差与现场记录
- （空）
