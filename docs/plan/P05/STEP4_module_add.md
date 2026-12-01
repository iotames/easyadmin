# STEP4：module add 生成器与 manifest lint

状态：待实施

## 目标
实现 `easyadmin module add <name>`：生成 app 骨架（app/config/model/service/repository/http/sql 三方言/app_test）与 `webui/assets/pages/<name>/index.js`，并同步 `webui/pages.js` 入口；提供 manifest lint 校验 Manifest/Page ID/entries/SQL 目录一致性。

## 改动文件清单
- 新增 `templates/module/**`（模块骨架模板）
- 新增 `cmd/easyadmin/moduleadd.go`、`cmd/easyadmin/lint.go`
- 新增 `templates/module_test.go`

## 实施步骤
- [ ] 模块模板：文件树按 SCAFFOLD §4；SQL 三方言含幂等 create table；表名前缀 = 模块名
- [ ] module add：目标 app 已存在拒绝（退出码 3）；pages.js 追加入口，Page ID 与 manifest 一致
- [ ] lint：校验 manifest 与 webui pages.js/SQL 目录互相一致，不一致退出码 3 并列差异
- [ ] 测试：add 后 go build 通过；pages.js 同步；重复 add 拒绝；lint 对一致/不一致两个 fixture

## 验证
- 接手核实命令：`go test ./templates/ ./cmd/easyadmin/ -run TestModuleAdd`
- 本步完整验证：
  - [ ] go test ./... && go vet ./...

## 完成标准
- 生成模块可构建、Page ID 全局唯一冲突可检测

## 实施回填区
### 产物锚点清单
- 新增文件：templates/module/*、cmd/easyadmin/moduleadd.go、cmd/easyadmin/lint.go
### 偏差与现场记录
- （空）
