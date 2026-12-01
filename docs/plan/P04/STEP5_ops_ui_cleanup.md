# STEP5 运维 API/UI、清理与终验

## 目标
- 任务/调度/文件/服务器查询 API（分页+时间范围上限）与运维页面（Manifest、权限、架构测试）。
- 终态与软删记录保留期清理（配置化、默认关闭）；Application Log reader 无真实来源不开放。
- 文档同步：API.md、DATA_DICT、ARCHITECTURE/COMPONENTS/PROJECT_STRUCTURE、FRONTEND。

## 验证
- [x] `gofmt`（无差异）、`go vet ./...`（通过）、`go test ./...`（2026-12-01 全绿）
- [x] 架构测试通过（Manifest↔pages.js 一一对应，cmd/easyadmin pages_test）；WebUI 测试面 52 例全过（headless Chrome 实测 data-test-result=pass，顺带修正 cases_core.js 硬编码页面清单为派生校验）。
- [x] 任务/文件/服务器三页面 headless Chrome 实看截图留档（空态、菜单、过滤控件正常，无控制台错误；截图与会话数据用后清理）。
- 接手核实：`go test ./...`

## 回填区（偏差与现场记录）
- 组合根接线在本步完成：tasks（含持久化+启动收口）、scheduler SQL Store、storage、credential 注入 system 模块。
- 新增 API：任务列表/详情/日志/取消/重试；文件上传/列表/下载/软删；服务器 CRUD/连接测试。调度查询 API 延后至首批业务调度定义（API.md 已标注实现状态）。
- core/api.js 增加 FormData 原样提交（统一入口内扩展）；sys_server 密码密钥经配置注册制（APP_CREDENTIAL_KEY）。
- 保留期清理物理删除任务待调度定义接入后交付（引用账本判据接口 CountAliveByObjectKey 已就绪）。
