# S3 升级演练

## 清单

- [x] 以 P05 归档时提交构建旧版二进制，初始化数据并备份
- [x] 升级到本版并验证核心页面/API；备份恢复与失败恢复各演练一次
- [x] 写 `docs/UPGRADE.md`（升级、备份、恢复步骤）与 `CHANGELOG.md`（自首个稳定版以来变更）

## 验证

- 演练记录回填（含命令与结果）

## 偏差与现场记录

## 偏差与现场记录

- 演练命令记录于 `docs/UPGRADE.md` §4。旧版 `dev` 子命令启动；冒烟路由 `/healthz`、`/api/meta`、`/api/auth/setup|login|me`、`/api/system/users` 全部通过。
- 暴露两个真实缺陷并已修复：① prod 二进制缺 SQLite 驱动注册（`cmd/easyadmin/main.go`）；② 默认 SQLite DSN 不跟随 `--data-dir`（`infra/conf/impl.go` rebuildConfig 推导）。`go test ./infra/conf/` 通过。
- 本期无表结构变更，升级为数据零迁移；恢复演练 = 备份覆盖 + 旧版重启验证（用户 id=1,2 完整）。
