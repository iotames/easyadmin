# 业务模块 SQL 结构脚本与 Context 数据访问

EasyAdmin 业务模块可通过组合根注入的 `RuntimeDeps.DB` 注册自己的 SQL 结构脚本，并使用统一数据库连接执行带取消/截止时间的查询。

## SQLSource 注册规则

`infra/db.SQLSource` 以脚本名返回 SQL 文本。核心脚本仍由 `sqlassets.CoreSource()` 在 `db.Open` 时注册；业务模块在 `UseFactory` 获得 `RuntimeDeps` 后注册自己的脚本源：

```go
app.UseFactory(func(deps easyadmin.RuntimeDeps) (module.Module, error) {
    source := db.MapSource{
        "sqlite/sitecreator/agent_sessions.sql": sessionSchema,
        "sqlite/sitecreator/agent_events.sql":   eventSchema,
    }
    if err := deps.DB.RegisterSQLSource(source); err != nil {
        return nil, err
    }
    if err := db.EnsureTables(deps.DB, []db.TableSpec{
        {Table: "sc_agent_session", CreateScript: "sqlite/sitecreator/agent_sessions.sql"},
        {Table: "sc_agent_event", CreateScript: "sqlite/sitecreator/agent_events.sql"},
    }); err != nil {
        return nil, err
    }
    return sitecreator.New(...), nil
})
```

约束：

- 业务模块只使用框架注入的 DB，不自行打开第二个连接池。
- 脚本名必须包含稳定模块命名空间；不要复用 `sqlite/core/` 或其他模块的脚本名。
- SQLSource 在注册后必须保持只读，并支持并发读取。
- 多个 SQLSource 若同时声明同一个脚本名，`DB.SQL` 将明确报歧义错误，不按注册先后静默覆盖。
- 模块在自己的工厂/启动装配阶段注册脚本，再对自己的 `TableSpec` 执行幂等建表；不要在每个请求中重复注册。
- 方言脚本必须按目标驱动分别提供；当前框架内置核心结构源是 SQLite，其他方言要有独立脚本和集成验证。

## Context-aware 数据访问

新仓储应使用：

- `DB.ExecContext(ctx, query, args...)`
- `DB.QueryContext(ctx, query, args...)`
- `DB.QueryRowContext(ctx, query, args...)`
- `DB.WithTx(ctx, func(tx *sql.Tx) error { ... })`

调用者必须沿请求/任务生命周期传递原始 context；不要替换为 `context.Background()`，也不要通过 `EasyDB()` 的无 Context 方法执行可取消的应用查询。

`QueryRowContext` 的数据库/取消错误在返回的 `*sql.Row.Scan` 时报告；第二个返回值仅表示 DB 对象/连接装配错误。

## 持久化任务存储

`infra/tasks.SQLStore` 实现 `PersistStore`，所有读写均沿调用者的 context 执行。任务日志的序号分配与插入在同一个事务中完成，避免两个并发写入读到同一个最大序号后产生重复值。单任务的进度写入仍应保持串行；数据库唯一约束是最终一致性防线。
