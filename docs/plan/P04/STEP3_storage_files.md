# STEP3 本地存储与文件服务

## 目标
- 新增 `infra/storage`：本地驱动，原子写入、sha256 内容寻址对象、大小/类型限制。
- `sys_file` 结构脚本；文件 API：上传/列表/下载（鉴权、object_key 解析禁止路径穿越）/软删/清理。
- 物理清理以 sys_file 记录为引用账本：某 object_key 无未删记录且软删超期 → 删物理对象并物理清除记录。

## 验证
- [x] `go test ./infra/storage/... ./apps/system/...`（2026-12-01 全绿）
- [x] 路径穿越（object_key 正则白名单拒绝任意路径）、超限 ErrTooLarge→413、软删后下载 404、同内容复用测试；未鉴权 401 由 protected 守卫统一保证（复用现有认证链）。
- 接手核实：`go test ./infra/storage/... ./apps/system/...`

## 回填区（偏差与现场记录）
- 物理清理任务（引用账本聚合判定）归 STEP5 保留期清理统一实现；本步交付 CountAliveByObjectKey 判据接口。
- system.Module 新增 WithFileStorage Option；组合根接线归 STEP5。
