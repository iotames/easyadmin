## D1：Registrar 桥接器归属根包而非 infra/httpapi（2026-12-01 · STEP1）
- 触发问题：设计 §4.1 冻结 `httpapi.NewRegistrar` 落 `infra/httpapi`，但 archtest 机器裁决 infra 不得依赖 kernel，桥接器返回 `module.Registrar` 必然违反。
- 备选方案：① 放宽 archtest 允许 infra→kernel；② 桥接器留在根包 `easyadmin.NewRegistrar`。
- 选择与理由：案 ②。根包本就是唯一能同时看见 kernel 与 infra 的层，语义不变且不动架构红线；放宽守卫会打开 infra→kernel 的闸门。
- 影响面：设计 §4.1 归属列与决策表"Registrar 导出"行需随定稿修订；调用方从 `httpapi.NewRegistrar` 改为 `easyadmin.NewRegistrar`。
- 可回退性：返工面小（单文件搬移）。
