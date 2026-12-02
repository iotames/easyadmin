# STEP3：项目上下文快照与能力目录（M2）

## 目标

Agent 能查询项目实际结构（`easyadmin agent inspect --format json`），并查询小而稳定的公开能力目录；不扫描依赖目录、不反射、不输出敏感值。

## 清单

- [x] 定义带 Schema 版本的项目快照结构（离线静态事实 + 应用显式事实，标注 source/availability）
- [x] 识别框架源码仓库 / 外部业务消费项目 / 无法判定工作区
- [x] 新增 `easyadmin agent inspect` CLI 只读入口与能力搜索入口（`agent capabilities`）
- [x] 公开能力目录（基础设施、Kernel、WebUI），单一事实来源、漂移守护测试
- [x] 离线模式不启动应用、不连数据库；运行时快照字段标注 not_collected
- [x] 快照 JSON 测试、负向测试（失效条目/重复 ID/错误包路径）、无敏感值输出

## 验证命令

```bash
go test ./...
go vet ./...
```

## 回填区

### 偏差与现场记录

1. 工程核心落位 `internal/agentcore`（快照 + 能力目录 + 契约定位），CLI 入口 `cmd/easyadmin/agent.go`；核心不含协议逻辑，后续 MCP 直接映射同一函数。
2. 快照只读 go.mod 与 Git 状态；Manifest/配置/路由等装配期事实标 `not_collected`，不伪造空清单（运行时快照入口留待后续 STEP）。
3. 能力目录 14 条：facade、kernel/module、11 项 infra 门面、webui；守护测试用 `go list` 验证 import 真实存在，重复 ID/空字段/失效条目即失败。
4. 契约查询 9 个主题，只定位文档路径并校验存在，不解析 Markdown。
5. `golang.org/x/mod/modfile` 用于解析 go.mod，该依赖已在依赖图中（间接转直接），未新增供应链。
