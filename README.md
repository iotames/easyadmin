# EasyAdmin

> 基于自研 easy 系列的 Go 中后台框架。强调显式装配、统一基础设施入口、SQL-first、原生 ESM 和可独立升级。

**状态：** P00–P06 已完成并归档；P07 Agent-plus 设计已定稿并开工（M0-M6 已实施，M7-M8 按 STEP 推进）。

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

## Agent 工程化支持

目标是在**业务项目根目录**让 Agent 先识别项目自身的业务模块，再发现和复用 EasyAdmin 的公共基础设施与内置能力，按正式契约完成开发和验证。

P07 Agent-plus 设计已定稿并开工；M0-M6 已交付缺陷修复、`App.UseFactory` 接线、Agent 工程入口包、`easyadmin agent` 只读入口、结构化检查核心、任务计划模板、安全写操作边界与 MCP stdio 适配器；后续按 STEP 推进。实施方案见 [P07 设计计划](docs/plan/P07_AGENT_PLUS_DESIGN_PLAN.md) 与 [Agent 工程使用指南](docs/AGENT_ENGINEERING_GUIDE.md)。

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
