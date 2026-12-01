# STEP2 Scheduler SQL Store

## 目标
- `infra/scheduler` 新增 SQL Store（复用 Store 接口），按 DATA_DICT §4.3 唯一 schema 实现，无 enabled/周期列。
- 任务与调度双写一致性：pending_task_id 引用真实任务；调度提交失败落 skipped 记录；启动 reconciliation 修复孤儿引用。

## 验证
- [x] `go test ./infra/scheduler/...`（2026-12-01 全绿；假时钟回归不回退）
- [x] SQL Store 集成测试：Sync/MarkRunning/MarkFinished/AdoptPending；重复登记保留状态。
- 接手核实：`go test ./infra/scheduler/...`

## 回填区（偏差与现场记录）
- Enabled 不落库：SQL Store 构造时注入 ConfigLookup，List 时按 config_key 实时计算，落实"config_key 启停唯一真源"。
- 双写一致性（pending_task_id 引用真实 sys_task 记录、调度提交落 skipped）依赖组合根接线，归 STEP5；本步交付存储契约与单表集成测试。
