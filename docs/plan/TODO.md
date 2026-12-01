# 执行总纲

> 执行依据：docs/plan/README.md（计划目录工作宪法）——记号语义、状态机、关口与裁决以宪法为准。

项目状态：进行中

## §0 断点续传（接手者从这里开始）
1. 读项目状态行与 §1 总表；全部「已实施」→ 终验与呈报（宪法 §5）。
2. 定位第一个非「已实施」步骤；受阻读该 STEP 回填区。
3. 「实施中」先跑该 STEP 验证节的接手核实命令，通过则从首个未勾选项继续，禁止重做。
4. 严禁凭会话记忆做实施判断。

## §1 状态总表
| # | STEP | 内容 | 依赖 | 状态 |
|---|------|------|------|------|
| 1 | P04/STEP1_task_persist.md | sys_task/sys_task_log 结构 + 任务持久化与恢复协议 | — | 已实施 |
| 2 | P04/STEP2_scheduler_sql.md | Scheduler SQL Store 与双写一致性 | 1 | 已实施 |
| 3 | P04/STEP3_storage_files.md | 本地存储与 sys_file 文件服务 | 1 | 已实施 |
| 4 | P04/STEP4_servers.md | SSH 服务器管理（sys_server + infra/credential） | 3 | 已实施 |
| 5 | P04/STEP5_ops_ui_cleanup.md | 运维 API/UI、日志查询、清理与文档同步、终验 | 1-4 | 已实施 |

## §2 执行期红线（摘录自仓库法）
- 不引入 ORM；SQL 外置参数化；结构同步只加法。
- 全部请求走 infra/httpapi；页面走 core/api.js 与 core/notify.js；权限服务端校验。
- 凭据/DSN/密钥不进日志与 API 回显。
- git：本次任务【适用】破例授权——每个 STEP 验证通过即提交并推送全部远程。

## §3 进度日志
| 日期 | 执行者 | STEP | 结果 |
|---|---|---|---|
| 2026-12-01 | Codex | STEP1 | 任务持久化适配落地；顺带修复 infra/db 表级 UNIQUE(a,b) 解析缺陷（schema_parse + 回归测试） |
| 2026-12-01 | Codex | STEP2 | Scheduler SQL Store 落地（Enabled 按配置实时计算）；双写接线归 STEP5 组合根 |
| 2026-12-01 | Codex | STEP3 | infra/storage 本地内容寻址存储 + sys_file 文件 API（上传/列表/下载/软删） |
| 2026-12-01 | Codex | STEP4 | sys_server 结构 + 服务器管理 API（复用 credential 校验/AES-GCM/连接测试） |
| 2026-12-01 | Codex | STEP5 | 组合根接线、运维 API/UI 三页面、WebUI 测试面修正、文档同步、终验全绿 |
