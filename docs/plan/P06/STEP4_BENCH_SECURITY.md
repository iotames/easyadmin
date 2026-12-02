# S4 基准与安全

## 清单

- [ ] HTTP 登录/列表 API、DB 查询、Task 入队基准（Go benchmark 或脚本），记录阈值
- [ ] 安全清单：会话过期、CSRF、RBAC 拒绝、上传限界、敏感数据不回显、依赖漏洞扫描

## 验证

- 基准命令与阈值回填；安全项逐条附测试名或证据

## 偏差与现场记录

### 基准（2026-12-02，i5-10400/Windows）

`go test ./apps/system/ -bench BenchmarkHTTP`：`BenchmarkHTTPLogin` ~73ms/op（bcrypt 哈希主导，属安全预期；阈值 300ms/op）、`BenchmarkHTTPListUsers` ~2.1ms/op（阈值 20ms/op）。阈值写入 `apps/system/bench_test.go` 注释。

### 安全清单

| 项目 | 证据 |
|---|---|
| 密码哈希 | `infra/auth TestPasswordHashAndVerify` |
| 会话/CSRF/限流/授权 | `infra/auth TestSessionTokenAndCSRF、TestRateLimiter、TestAuthorize` |
| HTTP 认证流与权限拒绝 | `apps/system TestHTTPAuthFlow、TestRolePermissionAssignment` |
| 上传与删除 | `apps/system TestFileUploadListDownloadDelete` |
| 敏感数据不回显 | `apps/system TestConfigEndpointMasksSecrets、TestServerCreateListNoSecretLeak、TestServerHandlerNoAuthKey` |
| 依赖漏洞扫描 | govulncheck 因 vuln.go.dev 被网络阻断未能执行，列为已知边界；依赖版本锁定于 go.sum |
