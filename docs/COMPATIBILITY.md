# 公开兼容性契约（自首个公开标签 v0.7.0 起生效）

> 本文件是公开稳定面唯一清单：列入者按语义化版本承诺向下兼容；未列入者一律视为内部实现，可随时变更。修订本文件必须同步兼容测试。

## 1. 版本策略

- 遵循语义化版本（MAJOR.MINOR.PATCH）：新增字段/路由/包/命令为 MINOR；行为兼容的修复为 PATCH；删除或改语义为 MAJOR。
- API 路径不设版本号；兼容承诺以本清单为准，字段只增不改、类型与语义不变。
- 弃用窗口：公开面弃用须在文档标记并保留至少一个大版本（v1 内弃用的能力到 v2 才移除）；弃用即冻结修复性变更之外的开发。
- 框架 `easyadmin.Version` 为 var，发布时经 `-ldflags -X` 注入 tag（如 v0.7.0）；未注入时为开发占位值 `dev-unversioned`。
- 内测期（0.x）如确需破坏性变更，升 MINOR 并在 CHANGELOG 显式标注迁移说明；进入 1.0 后按标准语义化版本执行。

## 2. 公开包与门面

| 包 | 公开面 | 承诺 |
|---|---|---|
| `kernel/app` | `App`、`Options`、`New` | 类型不删不改语义；新增字段须带默认零值可用 |
| `kernel/module` | `Module`、`Registrar`、`Manifest`、`PageMeta`、`PermissionMeta`、`ConfigMeta`、`ConfigRegistrar`、`Lifecycle` 及配置常量 | 接口只增方法不改签名 |
| 根包 `easyadmin` | `New/Use/UseFactory/WithWebAssets/DisableSystemPages/Run/RunArgs/NewRegistrar/BuiltinModules/Version`、`RuntimeDeps`、`ModuleFactory` | 全部保留，参数类型不变 |
| `infra/conf`、`infra/db`、`infra/httpapi`、`infra/logx`、`infra/apperror`、`infra/auth`、`infra/audit`、`infra/tasks`、`infra/scheduler`、`infra/storage` | 门面导出类型与函数 | 只增不改；`infra/**/internal/` 不承诺 |
| CLI | `easyadmin serve`（默认）、`new`、`module add`、`lint`、`doctor`、`agent inspect/capabilities/contract get/upgrade-plan`、`mcp serve` | 命令名与核心参数保留，可增不可删；`--format json` 输出结构只增不改 |

## 3. HTTP API（`/api/`）

统一信封：成功 `{ok:true,data,meta}`，失败 `{ok:false,error,meta}`；`meta.request_id` 固定。

路由清单（2026-12-02 盘点，来源 `apps/system/handlers.go`、`apps/console/module.go`、`infra/httpapi/handler.go`）：

- 探针（非 API 前缀）：`/healthz`、`/readyz`
- 元信息：`GET /api/meta`
- 控制台：`GET /api/console/ping`
- 认证：`POST /api/auth/setup`、`POST /api/auth/login`、`POST /api/auth/desktop-login`、`POST /api/auth/logout`、`GET /api/auth/me`、`PUT /api/auth/password`
- 用户：`GET/POST /api/system/users`、`GET/PUT /api/system/users/{id}`、`PUT /api/system/users/{id}/status`、`PUT /api/system/users/{id}/password`
- 角色：`GET/POST /api/system/roles`、`GET/PUT/DELETE /api/system/roles/{id}`
- 权限：`GET /api/system/permissions`
- 审计：`GET /api/system/audit`
- 配置：`GET /api/system/config`
- 文件：`POST/GET /api/system/files`、`GET /api/system/files/{id}/download`、`DELETE /api/system/files/{id}`
- 服务器：`GET/POST /api/system/servers`、`PUT/DELETE /api/system/servers/{id}`、`POST /api/system/servers/{id}/test`
- 任务：`GET /api/system/tasks`、`GET /api/system/tasks/{no}`、`GET /api/system/tasks/{no}/logs`、`POST /api/system/tasks/{no}/cancel`、`POST /api/system/tasks/{no}/retry`

错误码（稳定值，只增不改）：通用 `COMMON_INVALID_ARGUMENT`、`COMMON_VALIDATION_FAILED`、`COMMON_NOT_FOUND`、`COMMON_METHOD_NOT_ALLOWED`、`COMMON_INTERNAL`、`COMMON_UNAVAILABLE`；认证域 `AUTH_REQUIRED`、`AUTH_INVALID_CREDENTIALS`、`AUTH_CSRF_INVALID`、`AUTH_FORBIDDEN`、`AUTH_SETUP_FORBIDDEN`、`AUTH_RATE_LIMITED`；系统域 `SYSTEM_ALREADY_INITIALIZED`、`SYSTEM_ROLE_FORBIDDEN`、`SYSTEM_USER_DUPLICATE`、`SYSTEM_USER_NOT_FOUND`、`SYSTEM_USER_FORBIDDEN`、`SYSTEM_LAST_SUPER_ADMIN`、`SYSTEM_ROLE_DUPLICATE`、`SYSTEM_ROLE_NOT_FOUND`、`SYSTEM_ROLE_IMMUTABLE`、`SYSTEM_ROLE_IN_USE`。

## 4. 模块 Manifest 与 Provider 契约

- 页面 ID、权限码全局唯一，登记重复即失败；本期冻结清单以 `/api/meta` 输出为准。
- 权限码命名空间：`console.*`、`system.user/role/audit/config/file/server/task.*`；业务项目使用自己的前缀。
- 内置模块 ID：`console`、`system`；业务模块不得占用。
- 表结构以 `docs/DATA_DICT.md` 为兼容对象；字段只增不改。
