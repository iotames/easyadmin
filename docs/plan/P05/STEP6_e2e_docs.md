# STEP6：examples/biz、Provider 示例、端到端与文档同步

状态：已实施

## 目标
落地唯一业务示例 `examples/biz`（模板生成后扩展：一个真实业务域 + storage Provider 消费方接口示例 + 页面），跑端到端验证，同步全部契约文档，执行终验。

## 改动文件清单
- 新增 `examples/biz/**`
- 修改 `docs/SCAFFOLD_AND_UPGRADE.md`、`docs/COMPONENTS.md`、`docs/PROJECT_STRUCTURE.md`、`README.md` 等按契约变化同步

## 实施步骤
- [x] examples/biz：go.mod（replace 本仓库）+ orders 业务域与订单页面 ✓（go build ./...，通过）
- [x] storage Provider 示例：orders 定义 FileStore 窄接口、providers/localfs 独立实现；缺失 503、重复注入报错 ✓（TestNewRejectsDuplicateFileStore/TestPingStoreContract，通过）
- [x] 端到端：examples/biz 启动，/healthz=200、/assets/app/pages.js=200、/api/orders/ping=200，优雅停机 ✓（HTTP 实测）
- [x] 文档同步：COMPONENTS 3.11、PROJECT_STRUCTURE、SCAFFOLD §8、DESIGN_PLAN 验收结论与已知边界 ✓（回写完成）
- [x] 终验：go test ./...、go vet ./... 全绿；生产构建 bin/easyadmin 通过（不提交二进制）✓（终验执行）

## 验证
- 接手核实命令：`go test ./... && go build ./examples/biz/...`
- 本步完整验证：
  - [x] 终验全绿并回写 DESIGN_PLAN 验收结论 ✓（go test ./... 全绿；DESIGN_PLAN §11 已回写）

## 完成标准
- DESIGN_PLAN §6 验收标准逐项有证据；文档同步完成；项目状态转「待人类验收」

## 实施回填区
### 产物锚点清单
- 新增目录：examples/biz
- 修改文档：docs/COMPONENTS.md、docs/PROJECT_STRUCTURE.md、docs/SCAFFOLD_AND_UPGRADE.md、P05 设计计划
### 偏差与现场记录
- 实测暴露并修复：模板与示例 main.go 缺 sqlite 驱动空白导入（`_ "modernc.org/sqlite"`），否则生成项目启动报 unknown driver。
- 登录自动化未进 Go 测试（需起服务 + HTTP 登录链路），以 examples/biz 启动实测 + 既有系统测试覆盖登录链路；浏览器截图待人类验收阶段按需补。
