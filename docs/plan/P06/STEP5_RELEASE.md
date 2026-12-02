# S5 发布链路

## 清单

- [x] 构建信息注入：版本/commit/build time（-ldflags），`easyadmin version` 输出
- [x] release workflow：跨平台构建（linux amd64/arm64、windows amd64）+ SBOM/license 清单产出

## 验证

- 本地模拟构建成功；workflow 语法检查；产物含版本信息

## 偏差与现场记录

## 偏差与现场记录

- `easyadmin.Version` 由 const 改为 var，支持 `-ldflags "-X github.com/iotames/easyadmin.Version=<tag>"` 注入；本地注入构建后 `easyadmin version` 输出 `easyadmin v1.0.0-rc1`。
- 新增 `.github/workflows/release.yml`：tag 推送触发，构建 linux amd64/arm64 + windows amd64 产物，anchore/sbom-action 产出 SPDX SBOM（含依赖许可证信息），产物上传 Artifact 并发布 GitHub Release。workflow 实际运行需 GitHub 网络环境，本地仅验证 YAML 与构建命令。
