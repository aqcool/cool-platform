# 多租户架构

Cool-Platform 采用共享数据库多租户架构（当前业务服务默认共用 PostgreSQL `cool-platform` 数据库），通过 `tenant_id` 字段实现数据逻辑隔离，并围绕认证令牌建立单一可信的租户身份来源。

## 租户与账号模型

### 单账号单租户 + 平台超管

- **单账号单租户**：每个账号通过 `account.tenant_id` 唯一归属一个租户，不允许普通账号跨租户访问。
- **平台超管（`is_super`）**：具备平台级管理能力，可通过显式接口换发新令牌切换当前操作的租户上下文，而无需破坏“单请求单租户”的隔离模型。

### `tenant` 核心字段

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 租户 ID |
| `name` | string | 租户名称（唯一） |
| `slug` | string | 租户标识（唯一，用于登录前域名/Header 识别） |
| `type` | int | 租户类型（`1` 企业 / `2` 个人） |
| `status` | int | 状态（`1` 正常 / `2` 暂停 / `3` 删除） |
| `max_users` | int | 最大用户数配额 |
| `max_storage` | int | 最大存储空间配额（GB） |
| `expire_at` | time | 过期时间（可选） |
| `db_*` | - | 预留独立数据库配置字段（当前未启用运行时多库路由） |

## 租户识别与唯一事实来源

### 已认证请求：仅信任 `claims.TenantID`

全链路统一以内部 JWT 还原的 `authn.Claims.TenantID` 作为已认证请求的**唯一租户事实来源**：

1. Gateway 校验外部 JWT / API Key 后，将强类型 `Claims`（含 `TenantID`、`IsSuper`）签发为短生命周期 `X-Internal-Token`。
2. 下游服务的 `TrustedIdentityMiddleware` 验签并写入 `authn.Claims` 及租户上下文。
3. `TenantMiddleware` 对已认证请求直接取 `claims.TenantID`，实时校验租户存在且 `status == 1`（暂停返回 `403 TENANT_SUSPENDED`，删除返回 `403 TENANT_DELETED`）。
4. **禁止 Header 覆盖**：客户端传递的 `X-Tenant-Slug`、请求体中的 `tenant_id` 等字段**不能**覆盖已认证身份的租户域。

### 平台超管租户切换

平台超管跨租户运维必须通过显式换发令牌完成：

- 调用 `POST /v1/auth/switch-tenant`（仅 `claims.IsSuper` 允许）。
- Core 校验目标租户存在且 `status == 1`，签发携带目标 `tenant_id` 的新 Access/Refresh Token 对并登记吊销映射。
- 后续请求携带新 Token 访问各微服务，依然严格遵守单一 `claims.TenantID` 隔离路径。

### 匿名登录前请求与豁免路径

对于登录、公开登录配置等未认证接口，`TenantMiddleware` 按以下优先级解析目标租户：

1. 请求头 `X-Tenant-Slug`
2. 请求 Host 子域名（仅当形如 `<slug>.example.com` 且非 `www` / `api` 时提取）
3. 服务端配置的 `default_tenant_slug`（默认 `master`）

协议级豁免路径（不依赖预先选定租户，由令牌/客户端自身确定归属或属于全局元数据）：`/v1/auth/refresh`、`/.well-known/*`、`/oauth/token`、`/oauth/introspect`、`/oauth/revoke`、`/oauth/logout`、`/oauth/device_authorization`。

## 平台级与租户级资源边界

| 归属层级 | 涉及资源 | 隔离与访问控制 |
|----------|----------|----------------|
| **平台级资源** | 租户（`tenant`）、平台权限定义（`permission`）、全平台审计日志删除（`audit:delete`） | 全局共享或由平台统一维护；写操作与敏感操作在 Biz 层硬校验 `claims.IsSuper`，非超管禁止分配平台级权限 |
| **租户级资源（Core）** | 账号、部门、岗位、角色、角色权限与菜单关联、动态配置（`tenant_id=0` 为全局默认）、OAuth Client、API Key、租户审计日志 | Schema 含 `tenant_id`（含联合唯一索引）；所有 CRUD 与关联查询均以 `claims.TenantID` 限定范围 |
| **租户级资源（Storage）** | 文件元数据、目录、租户自定义 S3 配置 | 元数据按 `tenant_id` 隔离；Storage 通过内部 gRPC `GetTenantStorageConfig` 按租户拉取生效存储配置 |
| **租户级资源（Message）** | IM 会话/消息/文件、系统通知、消息通道与模板、用户在线态 | HTTP 与 Socket.IO 连接均绑定认证租户与用户 ID，跨租户读写拒绝 |
| **租户级资源（MindCore）** | Agent、Workflow、Knowledge Base、Plugin、Model Provider、Session、Artifact、Favorite | 所有资源表带 `tenant_id`（个人态资源同时绑定 `user_id`），向量检索（Qdrant）与图谱（Neo4j）按租户隔离 |

## 安全与开发规范

1. **禁止信任客户端租户参数**：业务层的创建、详情、列表、更新、删除、关联表查询必须从 `authn.FromContext(ctx)` 读取 `TenantID`，不得使用请求体或自定义 Header 中的租户字段。
2. **Schema 与索引对齐**：新增租户级表时必须包含 `tenant_id` 字段，并将业务唯一索引调整为 `(tenant_id, ...)` 复合唯一索引。
3. **Casbin 域隔离**：权限策略的 domain 直接使用十进制 `tenant_id`，缺少有效租户时拒绝读写策略，不提供全局通配回退。
4. **配额校验**：创建账号、上传文件等场景遵循 `tenant.max_users`、`tenant.max_storage` 限制。

## 相关文档

- [认证系统](./authentication.md)
- [权限系统](./permissions.md)
- [系统架构总览](./architecture.md)

---

**更新时间**: 2026-11-27
