# STEP7：MCP 协议适配（M6）

## 目标

通过 MCP 暴露已有工程核心，不产生第二套实现。

## 清单

- [x] 确认官方当前稳定协议版本与目标客户端兼容矩阵
- [x] 按所选版本实现协议协商与消息模式（不沿用旧 initialize 固定流程）
- [x] tools 只映射 M2/M3/M5 工程核心；CLI 与 MCP 等价结果测试
- [x] 参数 Schema、结果 Schema、错误映射测试
- [x] stdio 传输；MCP 不进入业务启动主链

## 验证命令

```bash
go test ./...
go vet ./...
```

## 回填区

### 偏差与现场记录

1. 适配器落位 `internal/agentmcp`（协议层独立包），核心逻辑全部调用 `internal/agentcore` 同一函数；CLI 与 MCP 等价。
2. 实现 MCP 2026-07-28 无状态规范：无 initialize/initialized 握手，通知不回包；`server/discover` 返回协议版本与能力；坏行回 JSON-RPC 解析错误。
3. 工具 5 个：project_inspect、capabilities、contract_get、lint、doctor；结果统一 `{content:[{type:text}],isError}`；未知工具/方法回协议错误码。
4. 入口 `easyadmin mcp serve`（stdio，逐行 JSON-RPC），独立子命令，不进入业务启动主链。
5. 测试覆盖：discover/tools/list、tools/call 快照与契约等价、未知工具/方法、逐行无状态与通知静默；race 通过。
6. 已知边界：取消行为与客户端兼容矩阵实测留待 M8 端到端验收；远程 HTTP 传输按设计不在本期。
