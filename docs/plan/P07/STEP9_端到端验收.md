# STEP9：端到端验收（M8）

## 目标

新项目 Agent 开发、缺陷修复、升级与协作演练的完整闭环验收。

## 清单

- [x] 新建业务项目 → Agent 按工程体系完成一个真实模块开发闭环
- [x] 缺陷三轮审核与修复演练（STEP1 EA-BUG-01/02 三轮核验 + 回归测试）
- [x] 升级演练与兼容门禁（STEP8 upgrade-plan 四类结论；框架公开契约只增不改）
- [x] `docs/AGENT_ENGINEERING_GUIDE.md` 与实际交付状态同步
- [x] 终验报告：实际结果、修复记录、未通过项、已知边界

## 验证命令

```bash
go test ./...
go vet ./...
go test -race ./...
```

## 回填区

### 偏差与现场记录

1. 端到端验收 `TestEndToEndBusinessProject`：脚手架生成 → replace 指向本地框架 → module add → go mod tidy + 构建 → 快照识别 business/replace → lint 通过 → 升级分析 needs-review（预发布版本号按设计要求人工核对）→ MCP tools/call 与 CLI 等价输出业务快照。
2. 缺陷修复演练记录：EA-BUG-01（调度器启动状态/资源回滚/停机收口）与 EA-BUG-02（module add 顺序/renderTree 暂存落位）均三轮核验后先写失败用例再修，回归全绿。
3. 升级演练：upgrade-plan 对业务项目输出 upgrade-ready / no-op / blocked-downgrade / needs-review / not-applicable 五类结论与 replace 提示。
4. 未通过项：无。已知边界见设计计划验收结论。
