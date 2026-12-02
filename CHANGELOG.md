# Changelog

格式参考 Keep a Changelog；版本遵循语义化版本，接口向下兼容只增不改。

## [Unreleased]

### Changed

- `easyadmin.Version` 自 `0.1.0-p03` 起升入 v1.0 系列（发布候选冻结时定版）。

### Fixed

- 生产二进制显式注册 SQLite 驱动，修复 prod 构建无法用 SQLite 启动的问题。
- SQLite 默认 DSN 跟随 `--data-dir`，运行数据不再散落工作目录。

### Added

- 公开兼容契约清单 `docs/COMPATIBILITY.md`（公开包/API 路由/错误码/模块契约）。
- 公开 API 兼容守卫测试与 `/api/auth/me` 响应 fixture 冻结测试（`apps/system/compat_test.go`）。
- 升级/备份/恢复指南 `docs/UPGRADE.md` 与升级演练记录。
