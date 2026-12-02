# P06 实施计划：稳定与正式发行

> 本文件是 DESIGN_PLAN 的实施指导，不单独送审；按设计定稿后的实际代码基线校准，实施仍需独立开工授权。
> 范围、验收标准与边界约束以 DESIGN_PLAN 为准，本文件不重复；冲突时上层优先。

## 1. 实施前检查

- [ ] 本期 DESIGN_PLAN 已由用户明确确认并标记 APPROVED。
- [ ] 用户已另行明确授权本期开工。
- [ ] 当前仓库代码、目录、依赖版本和测试入口已重新核对，与 DESIGN_PLAN §2 现状结论不符处已回写设计文档。
- [ ] 契约影响面（API/配置/数据/权限/菜单/页面）已列明。

## 2. 实施切片

按序执行；每片完成后跑 `go test ./...`、`go vet ./...` 并回填 STEP，再进入下一片。超出设计边界的发现先提交决策，不擅自扩大范围。

| 切片 | 内容 | 产物 | 验证 |
|---|---|---|---|
| S1 契约盘点 | 审核公开包、接口、错误码、API、模块 Manifest、Provider 契约，划定公开稳定面 | `docs/COMPATIBILITY.md`（含 semantic version、弃用窗口策略） | 清单与代码机器核对（路由/导出符号检索），无遗漏、无未声明公开面 |
| S2 兼容测试 | 为公开 API 建旧版请求/响应 fixture 兼容测试 | 兼容性测试用例 | fixture 全绿；字段只增不改有守卫测试 |
| S3 升级演练 | 从前一稳定版本执行升级、备份、恢复与失败恢复演练 | `docs/UPGRADE.md`、CHANGELOG、演练记录 | 演练可重复执行；恢复步骤有真实执行记录 |
| S4 基准与安全 | 建立 HTTP/DB/Task/WebUI 基准与回归阈值；执行安全测试（会话、CSRF、RBAC、上传、敏感数据、依赖漏洞） | 基准脚本与报告、安全清单证据 | 基准可复现；安全清单逐项有测试或证据 |
| S5 发布链路 | 跨平台构建、版本/commit/build time 注入、SBOM/license 输出、release workflow | CI workflow、构建产物 | 构建产物可复现；SBOM/license 自动产出 |
| S6 真实项目接入 | 至少两个真实业务项目按 DESIGN_PLAN §8 验收口径接入并升级演练 | 接入与升级记录 | `go build ./...`、`go test ./...` 通过；一次升级演练完成 |
| S7 收口 | 汇总问题与修复、同步文档、冻结 v1.0 发布候选 | 发布候选与验收回写 | DESIGN_PLAN 验收标准逐条有证据 |

## 3. 文档同步

按仓库法 §11 执行：契约/数据/模块/决策变化同步对应文档（README、AGENTS、ARCHITECTURE、DECISIONS、ROADMAP、API、DATA_DICT、COMPONENTS、FRONTEND 等）。切片内产生的文档已在各片产物列出，此处不重复。

## 4. 测试底线

- [ ] `gofmt`、`go test ./...`、`go vet ./...` 通过。
- [ ] 适用的 race、集成、浏览器、跨平台测试通过。
- [ ] 失败用例与边界情况有证据；不以"本地可运行"代替验收。
- [ ] 涉及持久化数据的步骤均有备份、恢复与失败状态说明；不可逆结构变更不得描述为可自动回滚。

## 5. 完成定义

- [ ] DESIGN_PLAN 验收标准逐条有测试或操作证据。
- [ ] 测试全部通过；未通过项经明确评审接受并记录。
- [ ] 文档、契约与测试同步；已知限制、兼容性影响和后续事项明确。
- [ ] DESIGN_PLAN 记录实际偏差、验收日期和结论，阶段状态更新为 `ACCEPTED`。

## 6. 实施记录

| 日期 | 切片 | 变更 | 验证证据 | 偏差/遗留 |
|---|---|---|---|---|
| 2026-12-02 | S1 | docs/COMPATIBILITY.md 契约盘点 | go build 通过 | 无 |
| 2026-12-02 | S2 | apps/system/compat_test.go 守卫+fixture | go test ./apps/system/ 全绿 | 测试复用包内 harness |
| 2026-12-02 | S3 | UPGRADE.md、CHANGELOG.md + 演练 | 升级/恢复实测 | 修复 SQLite 驱动与 DSN 两缺陷 |
| 2026-12-02 | S4 | bench_test.go + 安全清单 | 基准实测；测试盘点 | govulncheck 网络阻断记边界 |
| 2026-12-02 | S5 | release.yml + ldflags 注入 | easyadmin version 注入验证 | release CI 待 tag 实测 |
| 2026-12-02 | S6 | shop/crm/shop-legacy 接入与升级 | 构建/测试/升级全通过 | 修复 new 生成非法 go.mod |
| 2026-12-02 | S7 | 文档同步与验收回写 | go test ./...、go vet ./... 全绿 | 无 |
