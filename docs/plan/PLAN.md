# 分期计划索引

本文件仅为计划导航，不定义计划治理规则。

**唯一权威规范：** [docs/plan/README.md](README.md)

所有阶段均按上述规范执行。设计计划与实施计划位于计划目录根部；开工后执行明细 \`STEPn_*.md\` 放入同名项目子目录。

| 阶段 | 设计计划 | 实施计划 | 前置验收 |
|---|---|---|---|
| P00 | [P00_FOUNDATION_DESIGN_PLAN](../done/P00_FOUNDATION_DESIGN_PLAN.md)（已归档） | — | 无 |
| P01 | [P01_RUNTIME_DESIGN_PLAN](../done/P01_RUNTIME_DESIGN_PLAN.md)（已归档） | — | P00 |
| P02 | [P02_DATA_IDENTITY_DESIGN_PLAN](../done/P02_DATA_IDENTITY_DESIGN_PLAN.md)（已归档） | — | P01 |
| P03 | [P03_WEBUI_DESIGN_PLAN](../done/P03_WEBUI_DESIGN_PLAN.md)（已归档） | — | P02 |
| P04 | [P04_OPERATIONS_DESIGN_PLAN](../done/P04_OPERATIONS_DESIGN_PLAN.md)（已归档） | — | P03 |
| P05 | [P05_CLI_ECOSYSTEM_DESIGN_PLAN](../done/P05_CLI_ECOSYSTEM_DESIGN_PLAN.md)（已归档） | — | P04 |
| P06 | [P06_STABILITY_RELEASE_DESIGN_PLAN](../done/P06_STABILITY_RELEASE_DESIGN_PLAN.md)（已归档） | — | P05 |
| P07 | [P07_MCP_DESIGN_PLAN](P07_MCP_DESIGN_PLAN.md)（未批准草案；需与 P08 统一） | [P07_MCP_IMPL_PLAN](P07_MCP_IMPL_PLAN.md)（草稿；暂不独立开工） | P06（已满足） |
| P08 | [AGENT_PLUS_DESIGN_PLAN](AGENT_PLUS_DESIGN_PLAN.md)（智能体原生工程开发体系；待确认） | [AGENT_PLUS_IMPL_PLAN](AGENT_PLUS_IMPL_PLAN.md)（草稿） | P06（已满足） |

P08 是 Agent 工程体系的总设计。P07 的 MCP 能力应在 P08 定稿后统一到“工程核心 + 可替换协议适配器”的分层，不得并行建设两套能力目录、检查逻辑或脚手架生成器。