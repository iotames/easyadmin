# 执行总纲

> 执行依据：docs/plan/README.md（计划目录工作宪法）——记号语义、状态机、关口与裁决以宪法为准。

项目状态：待人类验收

## §0 断点续传（接手者从这里开始）
1. 读项目状态行与 §1 总表：全部「已实施」→ 走终验与呈报；有受阻 → 读对应 STEP 回填区；「实施中」→ 先跑该 STEP 接手核实命令再续做。
2. 每次收口与接手核实后跑状态一致性自检（命令模板见宪法 §4.1 附）。
3. 严禁凭会话记忆做实施判断。

## §1 状态总表
| # | STEP | 内容 | 依赖 | 状态 |
|---|------|------|------|------|
| 1 | P05/STEP1_facade.md | 公共装配门面 easyadmin.New/Use/WithWebAssets/Run 与 NewRegistrar 导出，cmd 收敛到门面 | — | 已实施 |
| 2 | P05/STEP2_cli.md | CLI 子命令骨架：分发、退出码、version/doctor/dev/build，门面 RunArgs | 1 | 已实施 |
| 3 | P05/STEP3_new.md | templates/app 脚手架与 new 命令（渲染、临时目录、构建校验、原子替换） | 2 | 已实施 |
| 4 | P05/STEP4_module_add.md | module add 生成器与 manifest lint、webui/pages.js 同步 | 3 | 已实施 |
| 5 | P05/STEP5_options_provider.md | 内置模块页面禁用/替换选项契约；storage 真实 Provider 示例 | 1 | 已实施 |
| 6 | P05/STEP6_e2e_docs.md | examples/biz、端到端验证、文档同步与终验 | 2,3,4,5 | 已实施 |

## §2 执行期红线（自仓库法摘录，冲突时以仓库法原文为准）
- 测试命令：`gofmt -w`、`go test ./...`、`go vet ./...`；WebUI 改动须浏览器实看。
- 运行时文件落显式数据目录；业务代码不得 os.Getenv、sql.Open。
- API 统一 `/api/` 只增不改；成功 `{ok:true,data,meta}` 失败 `{ok:false,error,meta}`。
- git 提交：本次任务【适用】破例授权（用户开工令明示"自行提交git并推送远程"），单步验证通过即提交推送，多远程逐个核对。

## §3 进度日志（一行一事）
| 日期 | 执行者 | STEP | 结果 |
|---|---|---|---|
| 2026-12-01 | 智能体 | — | 建纲完成，开工 |
| 2026-12-01 | 智能体 | 1 | 门面与 NewRegistrar 落地，全绿；D1 落档（桥接器归根包） |
| 2026-12-01 | 智能体 | 2 | CLI 子命令骨架与退出码契约落地，全绿 |
| 2026-12-01 | 智能体 | 3 | 模板与 new 命令落地，生成项目可 tidy+build，全绿 |
| 2026-12-01 | 智能体 | 4 | module add 与 lint 落地，生成模块整项目构建测试全绿 |
| 2026-12-01 | 智能体 | 5 | 页面禁用/替换契约落地，全量回归通过 |
| 2026-12-01 | 智能体 | 6 | examples/biz + Provider 示例落地，端到端实测通过，文档同步，终验全绿；转待人类验收 |
