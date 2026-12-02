# STEP4：结构化检查核心与机器可读报告（M3）

## 目标

把现有 lint、doctor、架构测试与兼容性检查收敛为同一诊断契约（稳定 Rule ID、级别、状态、证据位置、修复建议），新增 JSON 输出，保留旧 CLI 体验。

## 清单

- [x] 定义检查规则与结果类型；Rule ID 单一注册点
- [x] 可复用逻辑从 CLI 展示层抽离
- [x] `lint` / `doctor` 新增 JSON 输出模式，退出码兼容
- [x] 每条规则配触发违规的正例与不误报的反例测试
- [x] 检查结果区分 failed / skipped / 未执行
- [x] `go test ./...`、`go vet ./...`

## 验证命令

```bash
go test ./...
go vet ./...
```

## 回填区

### 偏差与现场记录

1. 检查核心落位 `internal/agentcore/check.go`：CheckResult（RuleID/Level/Status/Message/Evidence/FixHint）+ CheckReport（schema/passed/results）；lint 的解析与规则逻辑全部迁入核心，CLI 只做格式渲染。
2. Rule ID 登记为常量单一注册点：PAGES.DUPLICATE_ID、PAGES.FILE_MISSING、PAGES.APP_DIR_MISSING、ENV.GO_TOOLCHAIN、ENV.GIT_TOOLCHAIN；报告通过态使用 PAGES.ENTRY_TABLE。
3. lint/doctor 保留原文本输出与退出码（0/3/4），新增 `--format json`；测试覆盖健康项目正例与三类规则负例。
4. skipped/未执行状态类型已定义，当前规则无 skipped 场景（环境类检查始终可执行）。
