# EasyAdmin

> 基于自研 easy 系列的 Go 中后台框架。强调显式装配、统一基础设施入口、SQL-first、原生 ESM 和可独立升级。

**状态：** P00–P06 已完成并归档；P07 Agent-plus 处于设计阶段，尚未开工。

## 快速开始

运行框架自带的管理后台：

~~~bash
go run ./cmd/easyadmin
~~~

浏览器访问 http://127.0.0.1:19527，首次启动按页面提示创建管理员。

创建业务项目（在 EasyAdmin 仓库根目录安装 CLI）：

~~~bash
go install ./cmd/easyadmin
easyadmin new github.com/acme/myapp myapp
cd myapp
easyadmin module add orders
go run ./cmd/myapp
~~~

## AI Agent 快速接入

以 Codex CLI 为例。在 EasyAdmin 仓库根目录启动 Agent：

~~~bash
npm install -g @openai/codex@latest
cd easyadmin
codex
~~~

Codex CLI 安装见[官方文档](https://developers.openai.com/codex/cli)。启动时会自动读取仓库的 AGENTS.md，规则加载机制见[项目指令说明](https://developers.openai.com/codex/agent-configuration/agents-md)。首次可发送这条只读任务：

~~~text
先阅读 AGENTS.md、README.md、docs/ARCHITECTURE.md 和 docs/plan/README.md。
只读了解项目分层、模块注册入口、统一基础设施入口和测试命令，
用简洁清单汇报；不要修改文件。
~~~

**P07 规划中：** easyadmin new 将为业务项目生成 Agent 规则与 Skill；后续 M6 提供可选 MCP 接入。当前尚无 EasyAdmin MCP 服务，不需要配置 MCP。

完整场景与任务指令见 [Agent 工程使用指南](docs/AGENT_ENGINEERING_GUIDE.md)。

## 核心能力

- **运行内核：** App、Module、Manifest、显式依赖装配与生命周期。
- **基础设施：** 配置、数据库、HTTP、认证、审计、日志、任务、调度和存储。
- **WebUI：** 原生 ESM、统一布局/路由/API、通用组件与内置管理页面。
- **工程工具：** 项目/模块脚手架、架构检查、版本兼容与发布流程。

## 文档

- [架构设计](docs/ARCHITECTURE.md) · [组件清单](docs/COMPONENTS.md) · [开发规范](docs/CONVENTIONS.md)
- [API 契约](docs/API.md) · [数据字典](docs/DATA_DICT.md) · [前端规范](docs/FRONTEND.md)
- [脚手架与升级](docs/SCAFFOLD_AND_UPGRADE.md) · [Agent 工程使用指南](docs/AGENT_ENGINEERING_GUIDE.md)
- [建设路线图](docs/ROADMAP.md) · [P07 设计计划](docs/plan/P07_AGENT_PLUS_DESIGN_PLAN.md) · [P07 实施计划](docs/plan/P07_AGENT_PLUS_IMPL_PLAN.md)

## 本地开发

~~~bash
go test ./...
go vet ./...
go build ./cmd/easyadmin
~~~

详细接口、架构和使用场景放在对应专题文档中；README 只保留快速入口。
