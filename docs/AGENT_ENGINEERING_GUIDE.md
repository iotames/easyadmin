# EasyAdmin Agent 工程使用指南

> 状态：P07 已交付并归档。本文描述的能力均为当前 main 已存在的命令与工具。
>
> 适用对象：使用 EasyAdmin 构建业务项目的开发者，以及 Codex CLI、IDE Agent 或其他具备仓库读写与终端能力的智能体。

## 1. 使用模型

Agent-plus 不替代 Codex 等编程 Agent，而是提供统一、可验证的项目工程环境：

- **Agent 执行器**：理解任务、编辑业务代码、调用终端、组织工作；由开发者选择，不绑定某个模型或产品。
- **项目规则与 Skill**：说明架构边界、工程流程和标准操作，来自业务项目的 AGENTS.md、工程文档和 Skills。
- **EasyAdmin 工程能力**：提供项目上下文、公共能力发现、正式契约定位、结构化检查、脚手架和受控操作。
- **Git 与验证证据**：保存代码变更、计划、决策和测试结果，使工作可审查、可回退和可续传。

MCP 只负责把 EasyAdmin 工程能力接入支持 MCP 的 Agent。Agent 自身的文件编辑、终端和 Git 能力仍由执行器提供；MCP 不取代它们。

## 2. 工作区边界与 Agent 接入

### 2.1 先确定 Agent 正在开发哪一个仓库

EasyAdmin 有两种不能混为一谈的工程上下文：

| 当前任务 | Agent 应进入的工作根目录 | 可以读取的事实 |
|---|---|---|
| 修改 EasyAdmin 框架 | EasyAdmin 源码仓库根目录 | 根部 `AGENTS.md`、`docs/ARCHITECTURE.md`、`docs/COMPONENTS.md`、`docs/CONVENTIONS.md`、`docs/plan/README.md`，以及 `kernel/`、`infra/`、`apps/` 等源码 |
| 开发实际业务系统 | 业务项目自己的仓库根目录 | 业务项目自己的 `go.mod`、`cmd/<app>/`、`apps/<domain>/`、`webui/`、`config/`、SQL、测试与项目文档 |

业务项目通过 Go module 依赖 EasyAdmin，并不会自动拥有框架源码仓库的目录和文档。除非业务项目显式使用 submodule、workspace 或本地 `replace`，否则不应在业务项目根目录查找框架的 `AGENTS.md`、`docs/ARCHITECTURE.md` 或 `docs/plan/README.md`。即使存在本地源码接入，也应先通过 Go module/workspace 的真实解析结果定位，不能猜测本地缓存路径。

`examples/biz` 是框架仓库内用于验证公开消费方式的示例项目；它既能引用本地框架源码，也不代表外部业务项目会拥有相同目录。判断 Agent 的读取路径必须以当前工作区实际存在的文件和依赖解析结果为准。

### 2.2 当前版本的真实状态

`templates/app` 生成的业务项目自带 Agent 工程入口：`AGENTS.md`（规则与导航）、`docs/engineering/`（工作流、项目契约、命令说明、计划模板）、`skills/easyadmin-engineering/SKILL.md`（可按需加载的操作步骤）。框架源码仓库根部的 `AGENTS.md` 只约束框架仓库中的工作；业务项目以自己生成的规则文件为准。

`easyadmin agent inspect` 可识别当前是框架源码仓库还是业务消费项目，并解析该项目实际使用的 EasyAdmin module 版本与来源（module / replace / workspace）；能力目录区分"公开包存在""模块契约可登记"和"框架托管实例可注入"，不把三者混为一谈。

### 2.3 标准方式

业务开发者应在**业务项目根目录**启动所选 Agent，让它从项目自身的 `AGENTS.md` 规则入口开始工作，再按任务按需加载正式契约和 Skill。

### 2.4 CLI-only：不配置 MCP

这是默认模式，也是必须长期支持的模式。

1. 使用 EasyAdmin CLI 创建业务项目。
2. 在业务项目根目录启动所选 Agent。
3. Agent 读取业务项目本身的规则、项目契约和当前版本可用的 EasyAdmin 公开能力。
4. Agent 使用已有 CLI、Go 命令和项目测试完成开发。
5. 设计、进度和验证证据写入业务项目仓库。

CLI-only 不依赖 MCP 服务是否运行，也不需要远程服务。

### 2.5 MCP-assisted：通过 MCP 提供工程能力

可将本机 `easyadmin mcp serve` 配置为 MCP stdio server（无状态，逐行 JSON-RPC）。具体配置项和文件位置以目标客户端的当前版本为准。

建议调用顺序：

已交付的 MCP 工具：`project_inspect`（项目快照）、`capabilities`（能力目录）、`contract_get`（契约定位）、`lint` 与 `doctor`（结构化检查）。建议调用顺序：

1. project_inspect：识别项目类型与 EasyAdmin 依赖来源；
2. capabilities：发现可复用能力与禁止自建项；
3. contract_get：读取 API、模块、配置、数据和前端正式契约；
4. lint / doctor：获取结构化检查结果和规则证据；
5. Agent 使用自身编辑器和终端完成业务实现（项目/模块生成继续使用 `easyadmin new` / `module add` CLI）；
6. 再调用 lint 并执行针对性测试、全量测试和浏览器验收。

MCP 工具默认只读；生成类操作必须指定目标目录并受路径边界保护。不得通过 MCP 暴露任意 Shell 执行能力。

## 3. 当前可用能力

| 能力 | 当前仓库已有 |
|---|---|
| 项目生成 | `easyadmin new`，并附带 Agent 工程入口包（AGENTS.md、工程文档、Skill） |
| 模块生成 | `easyadmin module add`：先渲染后登记 pages.js，暂存+落位，失败不留半成品 |
| 项目检查 | `easyadmin lint`、`doctor`：统一 Rule ID、JSON 结构化结果 |
| 项目规则 | 每个新业务项目生成精简版 `AGENTS.md` |
| Agent Skills | `skills/easyadmin-engineering/SKILL.md` 随模板交付 |
| 项目上下文 | `easyadmin agent inspect`：离线静态快照，装配期事实标注 not_collected |
| 能力与契约发现 | CLI 与 MCP 共用的 `agentcore` 目录/契约查询 |
| 工程工作流 | 业务项目自带工作流、项目契约与计划模板 |
| 框架基础设施运行时接线 | `easyadmin.App.UseFactory` + `RuntimeDeps`：类型化注入框架托管实例，实例唯一、生命周期由组合根收口 |
| MCP | `easyadmin mcp serve`：无状态 stdio 适配器，不进入业务运行时；工具只读 |

当前 CLI 用法以源码为准。创建项目时需要提供 Go module path 和项目目录名，例如：

~~~bash
easyadmin new github.com/acme/commerce commerce
cd commerce
easyadmin module add orders --title="订单"
~~~

> 注意：以上示例说明当前 CLI 的参数形态；在 M0 修复模块生成失败回滚前，模块生成不应被视为具有事务安全保障。P07 规划命令不得提前当成当前已存在命令。

### 当前阶段可直接交给 Agent 的只读探测任务

以下任务适用于当前生成的业务项目；它只要求 Agent 读取真实存在的项目文件，不假设框架仓库文档已经复制到业务项目：

~~~text
当前工作目录就是要开发的 EasyAdmin 业务项目根目录。先只读调查，不修改文件。

1. 检查 go.mod、go.work（如存在）、cmd/、apps/、webui/、config/、SQL 和测试目录；只报告实际存在的路径。
2. 通过 go list -m -json github.com/iotames/easyadmin 确认项目使用的 EasyAdmin 版本、replace/workspace 状态和 Go 工具链解析出的依赖位置。不要猜测 module cache 路径。
3. 阅读当前业务组合根，说明 easyadmin.New、App.Use、WithWebAssets、Run 的实际装配方式；阅读业务模块如何实现 kernel/module.Module。
4. 从解析出的依赖位置和 go doc 中核对当前版本的公开包与符号。区分“包可导入”“模块可登记”和“框架托管运行时实例可注入”。
5. 框架托管资源通过 `easyadmin.App.UseFactory` 类型化注入获取；若公开门面没有提供某项服务的接线，明确报告缺口；不要自行 db.Open 创建第二个连接池，不要另建平行认证、日志、任务或存储服务。
6. 最后用简洁清单汇报：项目结构、模块注册入口、已确认可用的 EasyAdmin 公共能力、尚无接线的能力、实际测试命令。不要修改文件。
~~~

## 4. 典型开发场景

### 场景 A：从零创建业务项目

开发者提供：项目名称、Go module path、业务目标和首批范围。

1. 执行当前可用的 easyadmin new <module-path> <name>。
2. 进入项目根目录，启动 Codex CLI（交互 TUI）或使用相同工作目录的非交互执行模式。
3. 以业务项目根部 `AGENTS.md` 为规则入口，按需读取项目契约和 Skill；用 `easyadmin agent inspect` 核对实际生成文件。
4. Agent 输出项目事实摘要：目录结构、模块入口、公开接口、数据源、测试命令和待补充的项目契约。
5. 与开发者确认业务边界、核心实体和非目标，再建立首期设计与实施计划。
6. 首次提交前运行构建、测试、静态检查，并检查生成文件没有业务假设或敏感信息。

产物：项目仓库、项目契约、工程规则、首期设计/实施计划和基线验证记录。

### 场景 B：增加业务模块或 CRUD 功能

示例任务：新增订单管理，包括订单表、查询/创建 API、权限和 WebUI 页面。

1. 读取项目规则和当前模块/数据/API 契约。
2. M2 能力目录交付后，查询分页、事务、认证授权、审计、文件、任务和前端表格等标准能力；此前通过当前 Go module 的公开 API 和正式文档人工核对。
3. 对每项所需基础设施同时验证公开包、实例创建者、生命周期所有者和业务模块的接线方式。仅仅存在 `infra/*` 包不代表 `easyadmin.New()` 已把框架创建的实例传给业务模块；在 M0 接线接口完成前，未接通的资源必须报告缺口，不自行创建重复资源。
4. 明确模块边界、数据模型、字段语义、唯一约束、索引、状态变化及权限要求；未知业务规则先列问题，不由 Agent 编造。
5. 若涉及多层或数据结构，先提交设计和实施计划，待设计确认及开工授权。
6. 按业务项目模块约定建立 apps/orders，在组合根显式 Use，通过 Manifest 声明页面和权限。
7. 按已确认的公开契约获得所需框架服务；通过 infra/db 和 SQL-first 约定实现数据访问，所有前端请求经 core/api.js。
8. 补充业务测试、API 兼容测试、数据字典、正式文档和前端测试。
9. 执行结构化项目检查、Go 测试、vet/build；涉及 WebUI 时实际浏览器验收。

验收重点：模块无跨域内部包依赖；页面与 Manifest 一致；权限在服务端生效；SQL、数据字典、模型、API 和测试同步。

### 场景 C：修复 Bug

开发者提供异常现象、复现方式、日志或失败测试；生产敏感信息应先脱敏。

Agent 强制执行三轮审核：

1. **存在性**：确认预期行为的契约依据，建立可重复的最小复现，排除环境、配置和误用。
2. **因果性**：沿调用链确认数据流/控制流，证明实际缺陷由被检查代码导致，并用独立证据交叉验证。
3. **职责与影响**：确认修复位置属于当前组件，检查 API、数据、并发、安全和兼容影响，选择最小修复并定义回滚。

三轮通过后先增加失败回归测试，再实施最小修复；运行针对性测试、受影响包测试和完整质量门禁；同步文档、缺陷记录和变更证据。任一轮无法证明问题成立时，标记为待证实，不修改生产代码。

### 场景 D：修改 API 或数据结构

1. 读取 API 兼容契约、数据字典、现有 SQL 和调用方。
2. 列出字段、类型、约束、索引、关系和数据语义。
3. 识别是否破坏 API 只增不改规则；不能兼容时提出新增端点或显式迁移方案，不直接修改既有字段含义。
4. 为数据迁移设计备份、前后版本兼容窗口、失败回滚和验收。
5. 更新 SQL、数据字典、模型、服务、API 文档、前端和测试。
6. 执行兼容性检查和数据库集成测试；真实业务数据迁移必须由项目负责人确认。

### 场景 E：重构或性能优化

1. 明确要解决的真实问题和可量化目标，不因“代码看起来不够优雅”扩大范围。
2. 记录现状行为和性能基线；性能问题优先使用可重复基准或 profiling 证据。
3. 将重构范围限制在当前组件职责，不顺手改无关模块。
4. 保持公开行为和契约不变，必要时拆分多个可独立验证的切片。
5. 对比前后结果，运行回归测试、race 和相关浏览器场景。

### 场景 F：升级 EasyAdmin 版本

1. 读取当前版本、目标版本、CHANGELOG.md、COMPATIBILITY.md 和 UPGRADE.md。
2. 用只读升级分析检查公开 Go API、Module Manifest、SQL/结构脚本、配置、页面和模板影响。
3. 形成升级影响报告：自动可证实的影响、需要人工判断的业务影响、迁移步骤和回滚方案。
4. 先在独立分支升级依赖，再运行 go mod tidy、build、test、vet、race 和浏览器验收。
5. 数据迁移或需要破坏性调整时，等待负责人确认后执行。

P07 自动升级分析属于规划能力；未交付前按当前 docs/UPGRADE.md 手动执行，不能虚构 easyadmin upgrade 命令。

### 场景 G：代码审查与合并准备

1. Agent 检查 diff 与任务范围，而不是只读最终代码。
2. 按职责边界、错误路径、并发、资源释放、安全、兼容性、数据一致性和测试充分性审查。
3. 每条问题都提供文件/行位置、触发条件、预期与实际行为、证据和修复建议。
4. 区分确认缺陷、风险建议和风格偏好；未证明的问题不报告为 Bug。
5. 审查者独立复核实施者的结论，最终重新运行受影响的完整验证。
6. 合并与发布按项目权限和人类授权执行，不由普通检查工具自动完成。

### 场景 H：多 Agent 并行开发

1. 由项目负责人把工作拆成接口和文件边界清楚的任务。
2. 每个 Agent 使用独立 Git 分支或 worktree，并获得明确的目标、输入、输出、允许修改范围和验证责任。
3. 默认单写者；共享文件由集成负责人统一修改。
4. 接口先约定再并行实现；子任务通过不代表集成后通过。
5. 集成者检查全部 diff、解决冲突、运行整体测试并汇总证据。

不得让多个 Agent 同时写同一工作区，也不得以多个 Agent 的“已完成”回复代替集成验证。

## 5. 任务类型与计划粒度

| 任务类型 | 计划要求 |
|---|---|
| 小改动、局部文案/样式、单函数缺陷 | 针对性记录和测试即可，不强制建完整计划 |
| 单模块、单 API、单页面功能 | 明确 3–6 步、接口和验证 |
| 跨模块、数据结构、公开 API、架构或新依赖 | 成对 DESIGN_PLAN / IMPL_PLAN；先设计确认，再单独授权开工 |
| 长周期、多 Agent 或跨会话任务 | 计划 + STEP + 持久化状态 + 接手核实命令 |

业务项目采用生成的计划治理规范；不得照搬框架仓库的所有特殊路径和计划编号。

## 6. 验证与完成标准

Go 基本质量门禁：

~~~bash
gofmt -w <changed-go-files>
go test ./...
go vet ./...
go build ./...
go test -race ./...
~~~

按项目 Makefile 和 CI 运行真实命令。环境不足时标记 skipped 并说明原因，不能计作通过。WebUI 变更还需浏览器实测、控制台/网络检查及截图证据。

Agent 报告完成时必须给出修改文件和目的、执行过的验证命令/退出码/结果、未执行的检查及原因，以及未解决风险、兼容性影响和人工确认项。

## 7. 安全与授权

- 提示词和 Skill 不是安全边界；真正的权限由 Agent 宿主、OS、容器、Git 权限和 CLI 参数校验实施。
- 不把密钥、Token、DSN、Cookie、密码和真实生产数据放入对话、日志或仓库。
- 默认只读检查；生成/写操作需明确目标工作区。
- 不执行任意命令；P07 检查命令通过固定白名单定义。
- 删除数据、破坏性迁移、发布、合并和生产部署必须经过人类明确授权。
- MCP 不提供任意 Shell 执行工具，也不替代宿主沙箱。

## 8. 已交付接口

| 接口 | 目的 | 状态 |
|---|---|---|
| easyadmin agent inspect [--format json] | 输出项目上下文快照（schema 版本、项目类型、EasyAdmin 依赖来源、Git 摘要、事实可用性） | 已交付 |
| easyadmin agent capabilities [--format json] | 输出公开能力目录（唯一登记点 + 守护测试） | 已交付 |
| easyadmin agent contract get <topic> | 定位正式契约文档（api/data/config/modules/frontend/logging/workflow/upgrade/compatible） | 已交付 |
| easyadmin agent upgrade-plan --target <ver> | 只读升级影响分析 | 已交付 |
| easyadmin lint [--format json] / easyadmin doctor [--format json] | 结构化质量检查（Rule ID、状态、证据、修复建议） | 已交付 |
| easyadmin mcp serve | MCP stdio 适配器（无状态，逐行 JSON-RPC）；工具：project_inspect / capabilities / contract_get / lint / doctor | 已交付 |

生成类操作（项目/模块生成）未通过 MCP 暴露，继续使用 `easyadmin new` / `module add` CLI；接口演进遵循 `docs/COMPATIBILITY.md` 只增不改原则。

## 9. 可复制给 Agent 的任务指令

以下是工作指令模板，不是新的 EasyAdmin 命令。开发者可直接在 Codex CLI TUI 或其他 Agent 的当前项目会话中使用，并按业务需求替换方括号内容。

### 新功能开发

~~~text
先阅读项目根部 AGENTS.md、项目契约和与本任务相关的正式文档。
先查询 EasyAdmin 已有能力与标准入口，不要重复造基础设施。
本任务目标：[描述业务结果]。
先输出：现状证据、需求边界、数据/API/权限/页面影响、需要确认的问题和验收标准。
判断任务复杂度；涉及跨模块、数据结构或公开契约时，先形成成对 DESIGN_PLAN/IMPL_PLAN，等待设计确认和开工授权，不要提前改代码。
获准实施后按最小切片开发，每个切片先写测试、再实现、再验证，并同步正式文档。
完成时汇总 diff、测试命令与结果、未解决风险。
~~~

### Bug 修复

~~~text
不要先修改代码。按三轮协议审核：
第一轮证明问题真实存在，确认预期契约并建立最小复现；
第二轮沿调用链证明因果关系，检查错误路径、状态、并发和独立证据；
第三轮确认修复属于当前组件职责，评估兼容、安全、数据和回归影响。
任何一轮证据不足都标记为待证实并停止修复。
三轮通过后先增加失败回归测试，再实施最小修复，运行针对性和完整回归。
~~~

### 代码审查

~~~text
独立审查当前分支相对目标分支的实际 diff。
只报告有源码或测试证据的问题，指出文件位置、触发条件、预期/实际行为、影响级别和修复建议。
区分确认缺陷、待验证风险和风格偏好；不要把个人偏好包装成 Bug。
检查职责边界、重复实现、错误处理、并发、资源释放、权限、安全、API/数据兼容和测试缺口。
~~~

### 框架升级

~~~text
本任务先做只读升级影响分析，不要直接修改依赖或数据。
对比当前与目标 EasyAdmin 版本，检查公开 Go API、Module Manifest、配置、SQL/数据结构、API、WebUI 和模板。
区分机器可证实的影响与需要业务负责人确认的影响。
输出分步升级方案、验证命令、备份和回滚措施；获准后再实施。
~~~

### 多 Agent 任务拆分

~~~text
先将目标拆成有明确接口和文件所有权的独立任务。
每个任务必须写明负责人、输入、输出、允许修改路径、依赖和验证责任。
默认每个 Agent 使用独立分支或 worktree；共享文件由集成负责人修改。
集成时重新审查总 diff 并运行整体质量门禁，不能把子任务通过等同于集成通过。
~~~

## 10. 规范与客户端兼容

- AGENTS.md 是项目规则入口，但不同 Agent 对文件发现位置的支持可能不同；使用前确认客户端确实读取了它。
- Skill 按 Agent Skills 的 SKILL.md 目录格式编写，并用 skills-ref validate 校验。客户端自动发现路径可能不同，需按目标产品配置。
- MCP 按官方协议版本和具体客户端能力进行互操作测试，不宣称“所有 Agent 平台通用”。
- Codex CLI 等执行器负责编辑和终端；EasyAdmin 提供项目专用规则和工程工具。工具配置示例必须按具体客户端已验证版本编写。

规范链接：
- Agent Skills：https://agentskills.io/specification
- MCP：https://modelcontextprotocol.io/specification/2026-07-28
- 项目架构与规则：AGENTS.md、ARCHITECTURE.md、COMPONENTS.md、CONVENTIONS.md
