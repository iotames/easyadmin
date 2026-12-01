# STEP4 SSH 服务器管理

## 目标
- `sys_server` 结构脚本；Repository 复用 infra/credential（AES-GCM 密文、连接测试）。
- API：CRUD + 连接测试；凭据只写不读，测试结果脱敏；被引用不得删除。

## 验证
- [x] `go test ./apps/system/... ./infra/credential/...`（2026-12-01 全绿）
- [x] 密文不回显（API 输出无 password_enc/明文）、known_hosts 失败关闭（credential 层缺文件即拒绝）、连接测试失败落库。
- 接手核实：`go test ./apps/system/... ./infra/credential/...`

## 回填区（偏差与现场记录）
- APP_CREDENTIAL_KEY 以配置注册制声明（EASYADMIN 配置项，Secret、重启生效），不引入第二配置源。
- sys_datasource 未进核心结构，"被数据源引用不得删除"保护随该表落库补充；本步删除无外层引用校验。
