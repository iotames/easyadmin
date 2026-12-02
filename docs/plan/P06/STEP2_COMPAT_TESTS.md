# S2 兼容测试

## 清单

- [x] 以当前响应为准固化公开 API fixture（请求/响应 JSON）
- [x] 建守卫测试：fixture 字段只增不改（与 COMPATIBILITY.md 清单机器核对）

## 验证

- `apps/system/compat_test.go`：`TestRoutesMatchCompatibilityDoc`（文档↔注册路由双向比对，防漂移/防删）与 `TestCompatFixtureAuthMeResponse`（`/api/auth/me` 冻结字段+类型、信封、request_id）。`go test ./apps/system/` 全绿。

## 偏差与现场记录

- 兼容测试落在 `apps/system` 包内复用既有测试 harness（测试与生产同源），未新建独立包。
