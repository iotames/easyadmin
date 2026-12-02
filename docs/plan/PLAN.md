# 分期计划索引

本文件仅为计划导航，不定义计划治理规则。

**唯一权威规范：** [docs/plan/README.md](README.md)

所有阶段均按上述规范执行。设计计划与实施计划位于计划目录根部；开工后执行明细 STEPn_*.md 放入同名项目子目录。

| 阶段 | 设计计划 | 实施计划 | 前置验收 |
|---|---|---|---|
| P00 | [P00_FOUNDATION_DESIGN_PLAN](../done/P00_FOUNDATION_DESIGN_PLAN.md)（已归档） | — | 无 |
| P01 | [P01_RUNTIME_DESIGN_PLAN](../done/P01_RUNTIME_DESIGN_PLAN.md)（已归档） | — | P00 |
| P02 | [P02_DATA_IDENTITY_DESIGN_PLAN](../done/P02_DATA_IDENTITY_DESIGN_PLAN.md)（已归档） | — | P01 |
| P03 | [P03_WEBUI_DESIGN_PLAN](../done/P03_WEBUI_DESIGN_PLAN.md)（已归档） | — | P02 |
| P04 | [P04_OPERATIONS_DESIGN_PLAN](../done/P04_OPERATIONS_DESIGN_PLAN.md)（已归档） | — | P03 |
| P05 | [P05_CLI_ECOSYSTEM_DESIGN_PLAN](../done/P05_CLI_ECOSYSTEM_DESIGN_PLAN.md)（已归档） | — | P04 |
| P06 | [P06_STABILITY_RELEASE_DESIGN_PLAN](../done/P06_STABILITY_RELEASE_DESIGN_PLAN.md)（已归档） | — | P05 |
| P07 | [P07_AGENT_PLUS_DESIGN_PLAN](P07_AGENT_PLUS_DESIGN_PLAN.md)（Agent 原生工程体系；待确认） | [P07_AGENT_PLUS_IMPL_PLAN](P07_AGENT_PLUS_IMPL_PLAN.md)（草稿） | P06（已满足） |

P07 是唯一的 AI Agent 工程专项，覆盖项目规则、上下文发现、结构化检查、工程工作流、缺陷三轮审核、安全写操作、MCP 适配和长期演进。M0-M8 是 P07 内部的实施阶段，不是新的 P08。MCP 不再单独立项，避免重复建设能力目录、检查器、脚手架和文档。
