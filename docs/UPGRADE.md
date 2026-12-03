# 升级指南

> 适用：从上一稳定版升级到当前版本。所有命令为示例，按实际安装路径替换。

## 1. 升级前必做

1. 停服：向进程发送退出信号，等待"优雅停机"日志出现。
2. 备份数据目录（默认 `./data`，或 `--data-dir` 指定目录），至少包含：
   - SQLite 数据库文件（默认 `easyadmin.db`；v0.7.0 起 SQLite 默认跟随 `--data-dir`，更早版本默认在工作目录 `data/easyadmin.db`，迁移时注意位置差异）；
   - `files/` 上传文件目录；
   - 配置文件（`.env`）。
   ```bash
   cp -r ./data ./data.bak-$(date +%Y%m%d)
   ```
3. `easyadmin doctor` 检查运行环境。

## 2. 升级步骤

1. 替换二进制（或用新 CLI 重新构建业务项目）。
2. 启动新版：`easyadmin dev --data-dir <数据目录>`（生产用非 dev 构建）。
3. 验证：`GET /healthz` 返回 `{"ok":true,"status":"alive"}`；登录后 `GET /api/system/users` 能列出既有用户；`/api/meta` 显示 `initialized:true`。

## 3. 失败恢复

任一验证失败：
1. 停止新版进程；
2. 用备份覆盖数据目录（`cp -r ./data.bak-<日期>/. ./data/`）；
3. 重新启动旧版二进制并重复第 2 节验证。

## 4. 演练记录（2026-12-02）

- 基线：P05 归档提交 `9d865e6`（v0.1.0-p03），补必要 SQLite 驱动注册后可运行。
- 升级：旧版初始化（setup/login，创建用户 id=1、2）→ 停机备份 → 新版启动读取同一数据库 → 用户与登录态验证通过。
- 恢复：备份回滚后旧版重启验证通过。
- 演练暴露并已修复的两个缺陷：
  1. 生产二进制未注册 SQLite 驱动（`cmd/easyadmin` 补 `_ "modernc.org/sqlite"`）；
  2. 默认 SQLite DSN 不跟随 `--data-dir`（`infra/conf` 现将默认 DSN 推导到数据目录内）。
