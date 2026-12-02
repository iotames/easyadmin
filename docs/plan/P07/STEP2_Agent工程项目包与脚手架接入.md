# STEP2：Agent 工程项目包与脚手架接入（M1）

## 目标

新业务项目第一次生成即具备清晰、简短、可执行的 Agent 工作入口。

## 清单

- [x] `templates/app` 增加 `AGENTS.md`（导航与高优先级规则）
- [x] 增加 `docs/engineering/WORKFLOW.md`、`PROJECT_CONTRACT.md`、`COMMANDS.md` 模板
- [x] 增加 `skills/easyadmin-engineering/SKILL.md`（Agent Skills 格式，frontmatter 校验通过）
- [x] 按 M0 接线契约给出组合根装配与窄接口交付的最小真实示例（SKILL.md 中 `App.UseFactory` 用法）
- [x] 不复制 EasyAdmin 仓库专用条款；不写真实业务信息或敏感配置
- [x] 模板渲染测试 + 生成项目目录快照测试（`TestRenderGolden` 扩展 + `TestAgentDocsRendered`）
- [x] 文档链接、命令名称与真实 CLI 一致性检查（COMMANDS 表仅列 `easyadmin` 真实子命令）
- [x] 生成项目 `go build ./...`、`go test ./...`（`TestGeneratedProjectBuilds` 已覆盖）

## 验证命令

```bash
go test ./...
go vet ./...
```

## 回填区

### 偏差与现场记录

1. 新增文件均为 `templates/app` 下 `.tmpl` 模板，随 renderTree 占位符替换；`{{.AppName}}` 出现在 AGENTS.md 与 SKILL.md。
2. PROJECT_CONTRACT.md 预填框架级事实（响应结构、SQL-first、兼容策略），业务级事实全部标"待确认"，不由模板伪造。
3. COMMANDS.md 只登记真实存在的 `easyadmin` 子命令与 Go 原生命令，未新增虚构命令。
4. 验证测试：`TestRenderGolden` 扩展生成文件清单；`TestAgentDocsRendered` 校验占位符替换与 Skill frontmatter（name 与目录一致、description 非空）。
