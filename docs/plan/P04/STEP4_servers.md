# STEP4 SSH 服务器管理

## 目标
- `sys_server` 结构脚本；Repository 复用 infra/credential（AES-GCM 密文、连接测试）。
- API：CRUD + 连接测试；凭据只写不读，测试结果脱敏；被引用不得删除。

## 验证
- [ ] `go test ./apps/system/... ./infra/credential/...`
- [ ] 密文不回显、known_hosts 失败关闭、删除保护测试。
- 接手核实：`go test ./apps/system/... ./infra/credential/...`

## 回填区（偏差与现场记录）
