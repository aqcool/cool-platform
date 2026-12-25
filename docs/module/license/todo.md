# License 模块开发待办

## Phase 1：核心离线签发与老版本兼容
- [x] 在 PostgreSQL 创建独立数据库 `license`（[docker/postgres/initdb/20-init-databases.sql](../../../docker/postgres/initdb/20-init-databases.sql)）
- [x] 搭建 `app/license` 微服务脚手架（对齐 `cool-platform` Kratos/Ent/Wire 规范）
- [x] 定义 6 张表 Ent Schema：`products`、`plans`、`licenses`、`audit_logs`、`machines`、`releases`（详见 [database.md](./database.md)）
- [x] 接入 `cool-platform` Gateway 路由与 `TrustedIdentityMiddleware` / OpenFGA `StaticPermissionCatalog` 零主库依赖鉴权
- [x] 实现 Ed25519 私钥加密存储、已有 Keygen 密钥导入与 `keygen-go` 兼容离线 `.lic` 签发器（同时支持 `base64+ed25519` 与 `aes-256-gcm+ed25519`）
- [x] 编写一次性迁移工具（[app/license/cmd/migrate-keygen/main.go](../../../app/license/cmd/migrate-keygen/main.go)）：支持从导出 JSON 幂等导入已有 Ed25519 密钥、应用、套餐与存量许可证
- [x] 在 `web/apps/license` 下落地 **Cool License** 独立应用（仪表盘 / 应用管理 / 许可管理 / 客户租户 / 审计日志）并注册到应用切换器

## Phase 2：在线能力与版本分发（后置）
- [ ] 实现客户端在线校验、设备激活与心跳超时回收（`machines`）
- [ ] 对接 `pkg/storage` 实现软件版本上传与客户端更新检查（`releases`）

## Phase 3：自助申请与付费闭环（后置）
- [ ] 对接支付回调，基于 `plans.price_cents` 自动为目标 `tenant_id` 签发许可证
- [ ] 对接 `pkg/message` 自动发送签发与到期提醒通知
