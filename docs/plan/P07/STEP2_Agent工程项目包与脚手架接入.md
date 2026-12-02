# STEP2：Agent 工程项目包与脚手架接入（M1）

## 目标

新业务项目第一次生成即具备清晰、简短、可执行的 Agent 工作入口。

## 清单

- [ ] `templates/app` 增加 `AGENTS.md`（导航与高优先级规则）
- [ ] 增加 `docs/engineering/WORKFLOW.md`、`PROJECT_CONTRACT.md`、`COMMANDS.md` 模板
- [ ] 增加 `skills/easyadmin-engineering/SKILL.md`（Agent Skills 格式，frontmatter 校验通过）
- [ ] 按 M0 接线契约给出组合根装配与窄接口交付的最小真实示例
- [ ] 不复制 EasyAdmin 仓库专用条款；不写真实业务信息或敏感配置
- [ ] 模板渲染测试 + 生成项目目录快照测试
- [ ] 文档链接、命令名称与真实 CLI 一致性检查
- [ ] 生成项目 `go build ./...`、`go test ./...`

## 验证命令

```bash
go test ./...
go vet ./...
```

## 回填区

### 偏差与现场记录

（待回填）
