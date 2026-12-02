# P05 设计计划：CLI 与模块生态

> 状态：`ACCEPTED`（2026-12-01 定稿；2026-12-02 黑盒功能验收通过并归档）。

## 1. 背景与目标

**OGSM：**

- **Objective（目的）**：把快速起项目、生成模块和 Provider 接入变成可复现流程。
- **Goals（目标）**：见 §2 本期范围。
- **Strategies（策略）**：见 §4 架构与契约决策（公共装配门面、SQL/文件为载体的生成器、消费方定义的最小 Provider 接口）。
- **Measures（度量）**：见 §6 验收标准。

## 1.1 现状结论（截至 2026-12-01 排查）

- 业务项目无法复用组合根装配：`cmd/easyadmin/main.go` 直接装配全部模块，`cmd/easyadmin/registrar.go` 是框架内私有桥接器，外部 `cmd` 必须复制它才能接通 `kernel` 与 `infra/httpapi`，且 `httpapi.NewRegistrar` 尚未导出。
- 业务资源接缝已就绪：`infra/httpapi/handler.go` 已支持 `AppAssets` 挂载 `/assets/app/`（P03 交付），但尚无生成项目与 `webui/pages.js` 入口可对接。
- 模板与示例缺失：仓库不存在 `templates/` 与 `examples/biz/`，无 `new`/`module add` 能力，起项目不可复现。
- CLI 目前仅有运行服务入口（`cmd/easyadmin/main.go`），无子命令体系、退出码与输出契约。
- 内置模块只支持整模块禁用，单页面的禁用/替换无公开契约。

## 2. 本期范围

本期不新增框架核心业务表。模板元数据与版本检查属于生成物/文件清单；若实现要求持久化生成器运行状态，必须另行设计而不在此阶段临时加表。

- CLI new/module add/dev/build/doctor/version。
- `templates/app` 脚手架与唯一的 `examples/biz` 业务示例；不保留 `examples/minimal`。
- 模块骨架生成（`easyadmin module add`）及 Manifest/页面入口/SQL/测试同步校验（manifest lint）。
- 内置模块页面禁用/替换的最小选项契约，避免业务为单个页面替换整模块。
- Provider/Adapter 最小契约与兼容测试。
- 模块开发指南、独立升级边界和发行资产。

### 2.1 CLI 契约口径

- 子命令：`new`、`module add`、`dev`、`build`、`doctor`、`version`；不带子命令时输出用法并退出码 2。
- 退出码：0 成功；2 用法/参数错误；3 生成或校验失败（目标已存在、manifest 不一致、Provider 冲突等）；4 环境不满足（Go/目录不可写等）。内部错误归 3，不暴露 1。
- 输出：人读文本到 stderr 只报结果与下一步命令；机器可读信息不承诺 JSON，不写配置文件之外的副作用。
- `new` 拒绝覆盖已存在的非空目录；失败不留半成品（临时目录生成后原子替换）。
- 命令不读 `.env`、不写运行数据目录；只操作用户显式给出的目标路径。

## 3. 明确不做

- 远程代码下载和在线模块市场。
- Go `.so` 插件加载。
- 低代码建表、拖拽页面生成器。
- 未经真实需求驱动的万能 Provider 系统。

## 4. 架构与契约决策

- CLI 自身不复制业务规则；生成文件显式可编辑。
- 模块注册仍由组合根显式完成。
- Provider 由消费方定义最小接口、实现方独立包提供。
- 模板与框架版本绑定并有兼容说明。
- 业务项目只依赖版本化 EasyAdmin，不复制 `kernel`、`infra` 和内置 `apps`；核心与业务结构脚本、配置、前端资源分域。

模板文件树、`easyadmin new` 流程和独立升级机制见 `docs/SCAFFOLD_AND_UPGRADE.md`。

### 4.1 缺口与公共装配接口计划（本期冻结）

P05 必须导出业务项目可用的公共装配面，业务 `cmd` 不得复制框架私有适配器：

| 接口 | 归属/形式 | 说明 |
|---|---|---|
| `easyadmin.New()` | 仓库根包 | 高层门面，返回 App；业务项目通过它完成装配 |
| `App.Use(modules ...module.Module)` | 根包 | 显式登记业务模块和内置模块 |
| `App.WithWebAssets(fs.FS)` | 根包 | 挂载业务 `/assets/app/`，与 core `/assets/` 合并 |
| `App.Run(ctx) error` | 根包 | 统一监听、生命周期与优雅停机 |
| `easyadmin.NewRegistrar(*Router, *Catalog) module.Registrar` | 仓库根包（D1 修订） | 低层逃生口；导出后自定义 `cmd` 不再复制 Registrar 桥接器 |
| 项目 Web 资源 | 生成项目自身 | 生成项目的 `webui/embed.go` 导出 `fs.FS`，只含 `pages.js` 与业务 assets |

约束：

- 根门面只做装配，不承载业务规则；kernel 不反向依赖根包。
- 业务扩展一律走 `Use`、`WithWebAssets` 或追加注册；不支持 `.so`、运行期目录扫描、覆盖 core 文件。
- `module add` 生成的 `webui/pages.js` 必须与 Manifest Page ID 一致；重复 Page ID 启动失败。
- 内置 app 若提供页面禁用或替换能力，必须通过构造函数选项或独立窄接口暴露，禁止业务侧直接修改内置模块源码。

完整缺口清单与阶段归属见 `docs/SCAFFOLD_AND_UPGRADE.md` §8：本期负责 G3-G6；G1、G2、G7 由 P03 建立接缝，G8 由 P06 验证。

设计必须服从 `docs/ARCHITECTURE.md`、`docs/DECISIONS.md`、`docs/CONVENTIONS.md` 和 `docs/SCAFFOLD_AND_UPGRADE.md`。若本期需要改变其中任一正式边界，必须先提交 ADR/决策修订，不可在实施计划中暗改。

## 5. 交付与影响面

- `cmd/easyadmin` CLI 子命令。
- `templates/embed.go`、`templates/app/`、`examples/biz/`。
- `easyadmin module add`、manifest lint 和模板测试。
- Provider 示例包和兼容性测试。
- 仓库根包 `easyadmin` 装配门面与 `httpapi.NewRegistrar` 低层适配器。

## 6. 验收标准

- clean dir 执行 new 后可构建、启动、登录。
- module add 生成后可通过静态检查、测试和构建。
- 模块 manifest 与 API/菜单/权限/ESM/SQL 目录一致。
- 生成项目含一个业务页面时，`/assets/app/pages.js` 可加载，core 资源未被复制或改写。
- 业务 `cmd` 只使用公开门面和公开包；删除框架内私有 Registrar 桥接器后仍可构建。
- 内置模块页面禁用或替换可通过公开选项完成，有测试且不改 core。
- Provider 缺失/重复/不兼容时明确失败。

每项验收都必须对应可执行测试、命令、浏览器操作或源码核验记录。截图不能替代功能测试。

## 7. 数据与持久化边界

P05 不新增系统业务表。CLI 配置、模板和生成结果以文件为载体；不在数据库中维护生成器内部状态。

## 8. 前置条件

- 前置阶段为 P04；只有 P04 完成终验并标记 ACCEPTED 后，本期才可开工。
- 本期 DESIGN_PLAN 先由用户明确确认；IMPL_PLAN 在设计确认后按当时仓库代码校准，不是设计评审前置条件。
- 用户另行明确授权本期实施后，才建立 TODO/STEP 并进入实施。
- 外部依赖和易库版本以本期实施前实测为准；未知语义必须有验证步骤。

## 9. 已确认决策表（现行有效）

| 决策点 | 结论 | 出处 |
|---|---|---|
| 公共装配门面 | 导出根包 `easyadmin.New/Use/WithWebAssets/Run`，业务 `cmd` 只走公开门面 | §4.1；`SCAFFOLD_AND_UPGRADE.md` §8 G3 |
| Registrar 导出 | `easyadmin.NewRegistrar` 作为低层逃生口导出（D1 修订归属根包），删除框架内私有桥接器 | §4.1；G4；`P05_DECISIONS.md` D1 |
| Provider 契约 | 由消费方定义最小接口，实现方独立包提供，不建万能 Provider 系统 | §3、§4 |
| 模板与版本 | 模板与框架版本绑定并有兼容说明；生成物显式可编辑 | §4 |
| 示例唯一性 | 仅保留 `examples/biz`，不保留 `examples/minimal` | §2；仓库法 §2.3 |
| 生成器持久化 | 不新增系统业务表，不在数据库维护生成器状态；确需持久化另行设计 | §2、§7 |
| 页面替换粒度 | 页面禁用/替换走构造函数选项或独立窄接口，禁止改内置源码 | §4.1；G6 |
| API 版本 | 统一 `/api/` 前缀，只增不改 | 仓库法 §0 |
| CLI 契约 | 子命令、退出码与输出口径按 §2.1，`new` 拒绝覆盖非空目录 | §2.1 |

## 10. 设计确认记录

> 本文档验收后已迁入 `docs/done/`，以下决策表与验收结论为归档快照。

| 日期 | 评审人 | 结论 | 需调整事项 |
|---|---|---|---|
| 2026-12-01 | 用户 | `APPROVED`（本轮指令"修复到可定稿程度并直接定稿"） | 无 |
| 2026-12-02 | 用户 | `ACCEPTED`（验收令：黑盒测试与功能验收通过后归档） | 临时决策 D1 经人类审查后维持 |

## 11. 验收结论与已知边界（2026-12-01 实施完成）

### 验收结论（对应 §6，证据见 STEP1-STEP6 与 P05_DECISIONS.md）

- clean dir `new` 后可构建：`TestGeneratedProjectBuilds`（渲染 → replace → tidy → build）。
- module add 生成后可静态检查、测试、构建：`TestGeneratedModuleProjectBuilds`、`TestModuleAddRejections`。
- Manifest 与 pages.js/SQL/entries 一致性：`TestRenderModuleAndEntry`；core 侧双向一致性测试继续生效。
- 生成项目业务页面 `/assets/app/pages.js` 可加载、core 资源未被复制：examples/biz 启动实测 `pagesjs=200`、core 测试保留。
- 业务 `cmd` 只用公开门面，私有桥接器已删除：`TestNewRegistrarBridge`、archtest 通过。
- 内置页面禁用/替换公开选项：`TestDisabledPagesFilteredFromManifest`、`TestDisabledPagesUnknownIDRejected`、`TestPageReplacementSamePath`。
- Provider 缺失/重复/不兼容明确失败：examples/biz `TestNewRejectsDuplicateFileStore`、`TestPingStoreContract`（缺失 503）。
- 终验：`go test ./...`、`go vet ./...` 全绿；生产构建 `go build -o bin/easyadmin ./cmd/easyadmin` 通过；examples/biz 启动 + `/healthz`、`/assets/app/pages.js`、`/api/orders/ping` 实测 200 并优雅停机。
- 临时决策 D1 已按决策表同步；无未呈报决策。
- 黑盒功能验收（2026-12-02）：CLI 退出码契约（version=0/无参=2/未知=2/doctor=0）、干净目录 new→module add→lint→build 全链路实测通过；验收发现"模板 main.go 未预置业务资源挂载"缺陷并当场修复，新增 golden 断言锁定（`WithWebAssets(projectweb.Assets())`），复测 `/assets/app/pages.js` 与业务页面 JS 均 200。架构守卫同日补强（根包依赖、外部测试包、跨业务模块内部包三条规则），全仓通过。

### 已知边界

- 业务 SQL 装载与结构同步器未落地：生成模块的 `sql/` 与 `repository.go` 为结构 TODO 占位，可构建但不自动建表（SCAFFOLD §5.3 的 app Ensure 属后续能力，不在 G3-G6 范围）。
- 生成项目 `webui/pages.js` 由 `module add` 追加登记，Page ID 冲突在 `AppendPageEntry` 拒绝；manifest lint 的 Go 侧深度校验（AST 解析 Manifest）由 examples/biz 测试与框架架构测试承担，CLI lint 覆盖入口表与文件存在性。
- `examples/minimal` 不保留（决策表既有结论）。
