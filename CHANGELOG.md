# Changelog

格式参考 Keep a Changelog；版本遵循语义化版本，接口向下兼容只增不改。

## [Unreleased]

### Changed

- 项目处于内测阶段，版本保持 0.x 系列（当前基线 `0.1.0-p03`）；首个公开标签 `v0.7.0` 与 P07 归档对应。上生产并稳定运行后另行定版 1.0。

### Fixed

- 生产二进制显式注册 SQLite 驱动，修复 prod 构建无法用 SQLite 启动的问题。
- SQLite 默认 DSN 跟随 `--data-dir`，运行数据不再散落工作目录。

### Added

- 公开兼容契约清单 `docs/COMPATIBILITY.md`（公开包/API 路由/错误码/模块契约）。
- 公开 API 兼容守卫测试与 `/api/auth/me` 响应 fixture 冻结测试（`apps/system/compat_test.go`）。
- 升级/备份/恢复指南 `docs/UPGRADE.md` 与升级演练记录。
- `easyadmin.App.UseFactory` 与 `RuntimeDeps`/`ModuleFactory`：框架托管资源（DB/Logger/Storage/Tasks/Scheduler）类型化注入业务模块，旧式 `App.Use` 兼容。
- Agent 工程核心 `internal/agentcore` 与只读 CLI：`easyadmin agent inspect/capabilities/contract get/upgrade-plan`（项目快照、公开能力目录、契约定位、升级影响分析）。
- MCP 协议适配器 `internal/agentmcp` 与 `easyadmin mcp serve`（MCP 2026-07-28 无状态 stdio）。
- `easyadmin lint/doctor --format json`：稳定 Rule ID 与机器可读检查报告。
- 业务项目模板新增 Agent 工程入口包：`AGENTS.md`、`docs/engineering/` 工作流与契约模板、`skills/easyadmin-engineering/`。
- 工作区路径边界（目录穿越/符号链接逃逸拒绝）与 `SafeRun` 命令策略（白名单、环境变量过滤、超时、输出上限）。

### Fixed

- 调度器首次扫描失败未复位启动状态，导致调度循环永久停摆。
- HTTP 服务异常退出路径未停止调度循环；调度器启动失败未回滚 listener/runtime。
- `easyadmin module add` 在模块文件落盘前先改写 `webui/pages.js`，渲染失败留下悬空入口。
- 模板渲染分步写入无事务性，中途失败在目标目录留下半成品；现改为暂存+落位，失败清理且拒绝覆盖已存在文件。
