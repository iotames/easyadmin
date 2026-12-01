# STEP6：examples/biz、Provider 示例、端到端与文档同步

状态：待实施

## 目标
落地唯一业务示例 `examples/biz`（模板生成后扩展：一个真实业务域 + storage Provider 消费方接口示例 + 页面），跑端到端验证，同步全部契约文档，执行终验。

## 改动文件清单
- 新增 `examples/biz/**`
- 修改 `docs/SCAFFOLD_AND_UPGRADE.md`、`docs/COMPONENTS.md`、`docs/PROJECT_STRUCTURE.md`、`README.md` 等按契约变化同步

## 实施步骤
- [ ] examples/biz：go.mod（replace 本仓库）+ 由模板/生成器产出的业务域与页面
- [ ] storage Provider 示例：消费方定义最小接口、实现方独立包、兼容测试（缺失/重复/不兼容明确失败）
- [ ] 端到端：go build examples/biz、启动、登录、业务页面加载（浏览器实看或 HTTP 验证 + 截图）
- [ ] 文档同步：契约影响逐项落文档；DESIGN_PLAN 回写验收结论与已知边界
- [ ] 终验：go test ./...、go vet ./...、生产构建 `go build -o bin/easyadmin ./cmd/easyadmin`

## 验证
- 接手核实命令：`go test ./... && go build ./examples/biz/...`
- 本步完整验证：
  - [ ] 终验全绿并回写 DESIGN_PLAN 验收结论

## 完成标准
- DESIGN_PLAN §6 验收标准逐项有证据；文档同步完成；项目状态转「待人类验收」

## 实施回填区
### 产物锚点清单
- 新增目录：examples/biz
### 偏差与现场记录
- （空）
