# STEP8：维护演进与兼容性分析（M7）

## 目标

Agent 有证据地处理业务项目升级演进。

## 清单

- [x] 读取当前与目标 EasyAdmin 版本，生成只读升级影响报告
- [x] API 兼容检查复用现有兼容性测试
- [x] 数据迁移方案要求备份、前后兼容、回滚、验收
- [x] 报告区分可证明影响与需人工确认影响；不写业务源码和数据库
- [x] 兼容升级 / 弃用 / 破坏性变更测试样例

## 验证命令

```bash
go test ./...
go vet ./...
```

## 回填区

### 偏差与现场记录

1. `agentcore.AnalyzeUpgrade`：识别业务项目、当前/目标版本三段语义比较（upgrade-ready / no-op / blocked-downgrade / needs-review / not-applicable）；replace 来源提示先移除本地替换。
2. CLI 入口 `easyadmin agent upgrade-plan --target <version> [--format json]`，纯只读，不写业务源码与数据库。
3. 人工核对清单（CHANGELOG 核对、备份与回滚演练、构建测试）固定输出，区分可证明事实与需人工确认事项。
4. 版本比较正反例测试覆盖四类结论与 replace 警告。
5. 已知边界：逐版本变更明细对照依赖 CHANGELOG 的人工核对；数据迁移方案属于报告提示，不在本期自动执行。
