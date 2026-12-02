# STEP6：安全写操作与命令策略（M5）

## 目标

Agent 的写入、生成与检查具备可验证边界。

## 清单

- [x] 统一工作区路径解析与根目录限制（含符号链接逃逸）
- [x] 脚手架生成改为预检、暂存、提交、失败回滚；默认拒绝覆盖
- [x] 固定命令注册表与参数结构，不接收任意 Shell 拼接
- [x] 超时、输出上限、环境变量白名单
- [x] 日志与工具结果脱敏
- [x] 破坏性操作需明确人类授权
- [x] 路径穿越 / 符号链接 / 目标冲突 / 写入中断负向测试；敏感值不进输出

## 验证命令

```bash
go test ./...
go vet ./...
```

## 回填区

### 偏差与现场记录

1. `agentcore.ResolveWithin`：绝对路径 + 逐级符号链接解析，穿越/逃逸返回错误；测试覆盖穿越与符号链接逃逸（环境不支持时 skipped）。
2. `agentcore.SafeRun`：命令白名单（go/git）+ 环境变量白名单 + 默认 10 分钟超时 + 1 MiB 输出上限；CLI `build`/`doctor` 收敛到该入口，不再各自 exec.Command。
3. 覆盖拒绝：renderTree 落位前对每个目标 Lstat，存在即整体失败并清理暂存；`TestRenderModuleRejectsOverwrite` 验证已有文件不被破坏。
4. 敏感环境变量不进子进程（`TestSafeRunEnvWhitelist`），白名单外命令拒绝（`TestSafeRunRejectsUnknownBinary`）。
5. 破坏性操作授权沿用仓库法（Git/迁移/发布需人类明确授权），框架层不再重复实现开关。
