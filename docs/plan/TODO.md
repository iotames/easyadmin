# P07 执行总纲

> 断点续传协议：接手时先读本文件与 `git status`，再读当前 STEP 文档；状态一律以本表为准。验证必须真实执行，未执行的检查项不得勾选。

## 状态总表

| STEP | 名称 | 状态 | 验收证据 |
|---|---|---|---|
| STEP1 | 基线、缺陷修复与基础设施公开接线（M0） | 已完成 | 回归用例 3 项 + `go test/vet/race ./...` 与 `examples/biz` 测试构建全绿；详见 STEP1 回填区 |
| STEP2 | Agent 工程项目包与脚手架接入（M1） | 已完成 | `TestRenderGolden`/`TestAgentDocsRendered`/`TestGeneratedProjectBuilds` 全绿；详见 STEP2 回填区 |
| STEP3 | 项目上下文快照与能力目录（M2） | 已完成 | `agentcore` 单测 + CLI 实测输出；详见 STEP3 回填区 |
| STEP4 | 结构化检查核心与机器可读报告（M3） | 已完成 | 正反例测试 + JSON 报告实测；详见 STEP4 回填区 |
| STEP5 | 工程任务工作流与证据（M4） | 已完成 | `TestPlanTemplatesRendered` 全绿；详见 STEP5 回填区 |
| STEP6 | 安全写操作与命令策略（M5） | 已完成 | 正反例测试 + CLI 收敛；详见 STEP6 回填区 |
| STEP7 | MCP 协议适配（M6） | 已完成 | 协议测试 + stdio 实测；详见 STEP7 回填区 |
| STEP8 | 维护演进与兼容性分析（M7） | 已完成 | 版本比较四类结论测试 + CLI 实测；详见 STEP8 回填区 |
| STEP9 | 端到端验收（M8） | 已完成 | `TestEndToEndBusinessProject` 全绿；详见 STEP9 回填区 |

## 红线摘录

- 先写失败用例再修复；未执行验证不得标记通过；检查项区分通过 / 失败 / skipped 及原因。
- `kernel` 不依赖 `infra`；新增公开能力向后兼容；禁止字符串键 Service Locator、反射扫描、隐式全局单例。
- 框架托管资源只创建一次，由唯一组合根持有和关闭；模块不重复打开基础设施。
- 停机线：实现需要改变公开 API、数据结构、安全边界或运行时依赖方向时，先停下更新设计，不在 STEP 内擅自扩大范围。
- 每个 STEP 完成后回填 STEP 文档「偏差与现场记录」与本表验收证据，并逐项更新。

## 进度日志

| 日期 | 事项 |
|---|---|
| 2026-12-02 | 设计定稿（CONFIRMED），用户授权开工；建立总纲与 STEP1-9 |
| 2026-12-02 | STEP1（M0）完成：EA-BUG-01/02 修复、`App.UseFactory` 接线交付、外部消费验证通过 |
| 2026-12-02 | STEP2（M1）完成：业务项目 Agent 工程入口包（AGENTS.md、工程文档三件、Skill）入模板 |
| 2026-12-02 | STEP3（M2）完成：`internal/agentcore` 快照/能力目录/契约定位 + `easyadmin agent` 只读入口 |
| 2026-12-02 | STEP4（M3）完成：检查核心入 agentcore，lint/doctor 支持 JSON，退出码兼容 |
| 2026-12-02 | STEP5（M4）完成：业务项目计划模板三件与 STEP 回填区模板入 scaffold |
| 2026-12-02 | STEP6（M5）完成：路径边界、SafeRun 命令策略、渲染拒绝覆盖与回滚 |
| 2026-12-02 | STEP7（M6）完成：`internal/agentmcp` 无状态 stdio 适配器 + `easyadmin mcp serve` |
| 2026-12-02 | STEP8（M7）完成：`easyadmin agent upgrade-plan` 只读升级影响报告 |
| 2026-12-02 | STEP9（M8）完成：端到端业务项目开发闭环验收，P07 全部 STEP 验收通过 |
