# STEP5 运维 API/UI、清理与终验

## 目标
- 任务/调度/文件/服务器查询 API（分页+时间范围上限）与运维页面（Manifest、权限、架构测试）。
- 终态与软删记录保留期清理（配置化、默认关闭）；Application Log reader 无真实来源不开放。
- 文档同步：API.md、DATA_DICT、ARCHITECTURE/COMPONENTS/PROJECT_STRUCTURE、FRONTEND。

## 验证
- [ ] `gofmt`、`go vet ./...`、`go test ./...`
- [ ] 架构测试通过；页面浏览器实看；验收结论回写 DESIGN_PLAN。
- 接手核实：`go test ./...`

## 回填区（偏差与现场记录）
