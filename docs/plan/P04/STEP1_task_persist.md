# STEP1 任务持久化与恢复协议

## 目标
- 新增 `sql/sqlite/core/sys_task.sql`、`sys_task_log.sql`、`sys_task_idx.sql`、`sys_task_log_idx.sql`，登记进 `apps/system/schema.go` coreTables。
- `infra/tasks` 新增持久化适配：`PersistStore` 接口 + SQL 实现（复用 infra/db），Center 执行外包裹持久化：提交先落 pending，执行转 running，终态一次事务落库；`done`→`success`。
- 恢复协议：启动扫描遗留 running 标记 `interrupted`；重试只对注册为可重试的 kind 新建 task_no（attempt_no 递增、retry_of_no 回指）。
- handler 注册表：kind → RunFn + 幂等标记，禁止闭包持久化。

## 验证
- [x] `go test ./infra/tasks/... ./apps/system/...`（2026-12-01 全绿；含 infra/db 结构解析回归）
- [x] 持久化集成测试：提交→pending→running→success 落库；ErrBusy 不落记录；重启收口 interrupted；重试生成新 task_no。
- 接手核实：`go test ./infra/tasks/... ./apps/system/...`

## 回填区（偏差与现场记录）
- 顺带修复 infra/db/schema_parse.go：表级 `UNIQUE(a, b)` 无空格写法被误解析为列（新增 tableConstraintKey 前缀判定 + 回归测试 TestParseCreateTableCompositeUnique）。
- 启动收口覆盖 running 与 pending 两类遗留记录（pending 为提交后未及执行的残记录，设计 §6.7.5 只提 running，按"非终态一律收口"外推，已在本节留痕）。
