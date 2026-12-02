# S1 契约盘点

## 清单

- [ ] 检索公开包导出符号（kernel、easyadmin、infra 公开门面）与 API 路由清单
- [ ] 汇总错误码、模块 Manifest、Provider 契约
- [ ] 写 `docs/COMPATIBILITY.md`：公开稳定面、semantic version 策略、弃用窗口

## 验证

- 导出符号/路由检索命令与结果回填
- `go build ./...` 通过

## 偏差与现场记录

- 2026-12-02：路由盘点来源 `apps/system/handlers.go`（29 条）、`apps/console/module.go`（1 条）、`infra/httpapi/handler.go`（/api/meta）；探针 `/healthz`、`/readyz` 非 API 前缀例外。清单落 `docs/COMPATIBILITY.md`，`go build ./...` 通过。
