# EasyAdmin

> 基于自研 easy 系列的 Go 中后台框架。强调显式装配、统一基础设施入口、SQL-first、原生 ESM 和可独立升级。核心原则：**简易之道，以简驭繁；基础功能收敛封装，约束统一入口。**

## 快速开始

运行框架自带的管理后台：

```bash
go run ./cmd/easyadmin
```

浏览器打开 http://127.0.0.1:19527，首次进入初始化页创建第一个管理员后登录。默认使用 SQLite，核心表在启动时幂等补齐。

生产构建（不要在仓库根目录运行二进制，避免运行产物污染仓库）：

```bash
go build -o bin/easyadmin ./cmd/easyadmin
cd ./bin && ./easyadmin
```

启动配置（环境变量或同名命令行参数均可覆盖；启动后全部已注册项会生成到工作目录 `default.env`，并显示在配置中心）：

| 变量 | 默认值 | 说明 |
|---|---|---|
| `EASYADMIN_LISTEN` | `127.0.0.1:19527` | HTTP 监听地址 |
| `EASYADMIN_CONFIG` | 空 | 额外配置文件路径；非空时覆盖工作目录 `.env` |
| `EASYADMIN_DB_DRIVER` | `sqlite` | 数据源驱动 |
| `EASYADMIN_DB_DSN` | `data/easyadmin.db` | 数据源 DSN |
| `EASYADMIN_DATA_DIR` | `./data` | 运行数据目录；默认数据库和日志路径跟随该目录 |
| `EASYADMIN_LOG_LEVEL` | `info` | 应用日志级别 |
| `EASYADMIN_LOG_TO_FILE` | `false` | 是否同时写入文件日志 |
| `EASYADMIN_LOG_FILE` | `data/logs/easyadmin.log` | 日志文件路径；默认值跟随数据目录 |
| `EASYADMIN_LOG_MAX_SIZE` | `50` | 单个日志文件上限（MB，0 表示不限） |
| `EASYADMIN_ADMIN_PASSWORD` | 空 | 非回环地址首次初始化必填，作为确认口令 |
| `APP_CREDENTIAL_KEY` | 空 | base64 编码的 32 字节密钥，服务器密码凭据加密用 |

非回环监听时首次初始化必须设置 `EASYADMIN_ADMIN_PASSWORD`；不要把真实密钥写入仓库。

## 作为业务项目依赖

```bash
go install ./cmd/easyadmin
easyadmin new github.com/acme/myapp myapp
cd myapp
easyadmin module add orders
go run ./cmd/myapp
```

生成的项目只包含业务薄壳：`cmd/`、`apps/`、`webui/`、`config/`、`go.mod`。业务项目通过 `go.mod` 依赖版本化 EasyAdmin，不复制 `kernel`、`infra` 和内置模块。

业务模块实现 `kernel/module.Module`：

```go
type Module interface {
    Manifest() module.Manifest
    Declare(module.ConfigRegistrar) error
    Register(module.Registrar) error
}
```

在 Manifest 声明页面与权限，并在业务项目 `webui/pages.js` 登记同名 Page ID：

```js
export default {
  'orders': () => import('./assets/pages/orders/index.js'),
};
```

组合根装配：

```go
app := easyadmin.New().
    Use(orders.New()).
    WithWebAssets(projectweb.Assets())
if err := app.Run(context.Background()); err != nil {
    log.Fatal(err)
}
```

需要框架托管的数据库、日志、任务、调度、存储等资源时，用工厂注入，不自行重复创建：

```go
app.UseFactory(func(deps easyadmin.RuntimeDeps) (module.Module, error) {
    // deps 提供 DB / Logger / Storage / Tasks / Scheduler，
    // 业务模块构造函数把它收敛为自己需要的窄接口。
    return orders.New(orders.WithFileStore(localfs.New("./data/orders-files")))
})
```

## 内置能力

- **管理后台：** 初始化/登录、用户、角色、权限、审计、配置（只读）、任务、文件、服务器管理页面。
- **基础设施：** 配置注册、数据库与结构同步、认证授权、审计日志、应用日志、长任务、周期调度、文件存储、凭据加密。
- **WebUI：** 原生 ESM 零构建、统一布局/菜单/路由/API 入口、通用组件与业务资源挂载。
- **API：** 统一 `/api/` 前缀，响应 `{ok,data,meta}`，接口向下兼容只增不改。

## CLI 命令

| 命令 | 用途 |
|---|---|
| `easyadmin new <module-path> <name>` | 生成业务项目脚手架 |
| `easyadmin module add <name>` | 在业务项目内生成模块骨架并登记页面入口 |
| `easyadmin dev` | 启动管理后台 |
| `easyadmin build` | 构建当前项目 |
| `easyadmin lint` | 校验页面入口一致性 |
| `easyadmin doctor` | 检查运行环境 |

Agent 与 MCP 命令见下节。

## Agent 工程化支持

EasyAdmin 为 AI Agent（Codex、Claude Code 等）提供项目级的只读工程能力：识别项目结构、发现可复用能力、定位正式契约、执行质量检查。Agent 自身的代码编辑、终端和 Git 操作仍由执行器负责。

```bash
# 项目快照：识别框架仓库/业务项目、EasyAdmin 依赖版本与来源、Git 状态
easyadmin agent inspect

# 公开能力目录：框架公开入口（装配、Kernel、基础设施、WebUI）及使用边界
easyadmin agent capabilities

# 契约定位：按 api/data/config/modules/frontend 等主题返回正式契约文档
easyadmin agent contract get api

# 质量检查：页面入口一致性与运行环境的结构化报告
easyadmin lint --format json
easyadmin doctor --format json

# 升级分析：对比当前与目标版本，输出只读影响结论
easyadmin agent upgrade-plan --target v0.8.0
```

输出示例（节选）：

```json
{
  "kind": "business",
  "module_path": "example.com/myapp",
  "easyadmin": { "required": "v0.7.0", "source": "module" }
}
```

把上述能力接入 MCP 客户端（Codex、Claude Code 等），在客户端配置文件中注册 stdio 服务：

```json
{
  "mcpServers": {
    "easyadmin": {
      "command": "easyadmin",
      "args": ["mcp", "serve"]
    }
  }
}
```

客户端在业务项目目录内即可调用 `project_inspect`、`capabilities`、`contract_get`、`lint`、`doctor` 五个工具；配置文件路径与字段名以目标客户端当前版本文档为准。完整使用场景见 [Agent 工程使用指南](docs/AGENT_ENGINEERING_GUIDE.md)。

## 本地开发

```bash
go test ./...
go vet ./...
go build ./cmd/easyadmin
```

开发模式构建用 `-tags dev`，WebUI 直接读取磁盘资源。

## 文档

| 文档 | 作用 |
|---|---|
| [架构设计](docs/ARCHITECTURE.md) | 分层、模块系统、生命周期与边界 |
| [开发规范](docs/CONVENTIONS.md) | 统一入口与 Go/SQL/API/测试规范 |
| [API 契约](docs/API.md) | 管理 API 契约与错误码 |
| [数据字典](docs/DATA_DICT.md) | 核心数据表与字段 |
| [前端规范](docs/FRONTEND.md) | 原生 ESM、布局、菜单与组件契约 |
| [组件清单](docs/COMPONENTS.md) | 公共基础设施与组件清单 |
| [脚手架与升级](docs/SCAFFOLD_AND_UPGRADE.md) | 项目/模块生成与业务项目升级机制 |
| [建设路线图](docs/ROADMAP.md) | 阶段划分、依赖关系与验收条件 |
