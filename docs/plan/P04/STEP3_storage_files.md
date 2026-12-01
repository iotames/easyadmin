# STEP3 本地存储与文件服务

## 目标
- 新增 `infra/storage`：本地驱动，原子写入、sha256 内容寻址对象、大小/类型限制。
- `sys_file` 结构脚本；文件 API：上传/列表/下载（鉴权、object_key 解析禁止路径穿越）/软删/清理。
- 物理清理以 sys_file 记录为引用账本：某 object_key 无未删记录且软删超期 → 删物理对象并物理清除记录。

## 验证
- [ ] `go test ./infra/storage/... ./apps/system/...`
- [ ] 路径穿越、超限 413、未鉴权 401、软删/复用测试。
- 接手核实：`go test ./infra/storage/... ./apps/system/...`

## 回填区（偏差与现场记录）
