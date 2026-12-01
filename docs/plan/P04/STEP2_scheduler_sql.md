# STEP2 Scheduler SQL Store

## 目标
- `infra/scheduler` 新增 SQL Store（复用 Store 接口），按 DATA_DICT §4.3 唯一 schema 实现，无 enabled/周期列。
- 任务与调度双写一致性：pending_task_id 引用真实任务；调度提交失败落 skipped 记录；启动 reconciliation 修复孤儿引用。

## 验证
- [ ] `go test ./infra/scheduler/...`
- [ ] SQL Store 集成测试：Sync/MarkRunning/MarkFinished/AdoptPending；假时钟回归不回退。
- 接手核实：`go test ./infra/scheduler/...`

## 回填区（偏差与现场记录）
