# P06 总纲：稳定与正式发行

> 断点续传协议：状态总表为进度唯一事实源；接手者先读本文件，再按行内指向读对应 STEP。

## 1. 红线摘录

- 范围、验收与边界以 `P06_STABILITY_RELEASE_DESIGN_PLAN.md` 为准；切片以 `P06_STABILITY_RELEASE_IMPL_PLAN.md` 为准。
- API 只增不改；数据结构默认不新增核心表；不得绕过 infra 统一入口。
- 每片完成跑 `gofmt`、`go test ./...`、`go vet ./...` 并回填 STEP 后再进下一片。

## 2. 状态总表

| STEP | 内容 | 状态 | 产物 | 验证证据 |
|---|---|---|---|---|
| S1 | 契约盘点 COMPATIBILITY.md | 完成 | docs/COMPATIBILITY.md | go build ./... 通过；盘点记录见 STEP1 |
| S2 | 旧版 fixture 兼容测试 | 完成 | apps/system/compat_test.go | go test ./apps/system/ 全绿；见 STEP2 |
| S3 | 升级/备份/恢复演练 | 完成 | docs/UPGRADE.md、CHANGELOG.md | 演练+恢复通过；修复 2 缺陷；见 STEP3 |
| S4 | 基准与安全基线 | 完成 | apps/system/bench_test.go | 基准+安全清单；见 STEP4 |
| S5 | 发布链路（构建/SBOM/workflow） | 完成 | .github/workflows/release.yml | ldflags 注入验证通过；见 STEP5 |
| S6 | 双项目接入与升级演练 | 完成 | tmp/shop、tmp/crm、tmp/shop-legacy 记录 | 构建/测试/升级全通过；见 STEP6 |
| S7 | 收口与验收回写 | 完成 | DESIGN_PLAN §11 验收结论 | go test ./... + vet 全绿；见 STEP7 |

## 3. 进度日志

| 日期 | 动作 |
|---|---|
| 2026-12-02 | 用户授权开工；建纲（TODO + STEP1–7） |
| 2026-12-02 | S1–S7 全部完成；状态文档与验收结论回写完毕 |
