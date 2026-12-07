# 权限系统

Cool-Platform 使用 `pkg/authz` 统一表达 HTTP/gRPC 入口策略和细粒度权限检查。授权判定基于 OpenFGA Schema 1.1 关系模型（支持租户隔离、部门继承、复合角色继承与带时间窗的角色授权）。全服务默认 **Fail-Closed**。

## 调用链

```text
外部请求
  → Gateway 清除外部自报身份头 → 验证 JWT / API Key → 签发 X-Internal-Token（60s）
  → 微服务 TrustedIdentityMiddleware（验签内部 JWT，拒绝明文 X-User-*）
  → TenantMiddleware（校验租户状态并注入上下文）
  → pkg/authz/middleware（解析 EndpointPolicy，执行主体/租户/权限检查）
  → OpenFGA Authorizer（检查 `user:{id}#execute@permission:{tenant_id}:{code}`）
  → Service → Biz → Data
```

Gateway 只负责边缘认证，不维护细粒度授权规则。Core、MindCore 均在各自入口接入 `pkg/authz` 中间件与 OpenFGA 客户端。

## 代码职责

| 位置 | 职责 |
|------|------|
| `pkg/authn` | 强类型 `Claims`、Context 与内部短 JWT 编解码（`X-Internal-Token`） |
| `pkg/authz` | `EndpointPolicy`、权限解析器、Authorizer 与公共契约 |
| `pkg/authz/openfga` | OpenFGA Schema 1.1 模型定义、客户端与统一权限判定服务 |
| `pkg/authz/middleware` | HTTP/gRPC 共用的认证后授权中间件 |
| `app/<service>/internal/service/authz_policy.go` | 声明该服务的 `Public` / `Authenticated` / `Authorized` 入口策略 |
| `app/core/internal/data/authz_service.go` | Core 的 OpenFGA 授权与策略同步实现 |
| `pkg/authz/permission_catalog.go` | `PermissionCatalog`（按 `tenant_id` 隔离并带 30s TTL 缓存）与 `StaticPermissionCatalog`（零 SQL 静态路由映射） |

## 统一入口策略（`EndpointPolicy`）

所有服务的入口授权都由 `EndpointPolicy` 三元组表达：

```go
type EndpointPolicy struct {
    Access     AccessMode          // Public | Authenticated | Authorized
    Tenant     TenantMode          // TenantOptional | TenantRequired
    Permission string              // Authorized 模式下必填的权限码
    Subjects   []authn.SubjectType // 允许的主体集合（空集合视为配置错误）
}
```

### 全服务默认 Fail-Closed

Core、MindCore 两个业务服务的 `Fallback` 均为 `Authorized + TenantRequired`。未在 `Public` / `Authenticated` 显式放行且未在 `permission` 表中配置启用的权限码的端点，默认一律拒绝，不再根据 URL 拼接权限码：

- **Core**：公开列表仅包含登录、验证码、公开登录配置、OAuth/OIDC 协议端点、公共受管图片只读（`GET /v1/assets/{key}`）及健康检查；个人会话、2FA、Profile、`POST /v1/assets/upload`、`POST /v1/auth/switch-tenant` 等列入 `AuthenticatedHTTP`。
- **MindCore**：已全面改为 **Fail-Closed**，所有管理面端点强制走 RBAC/Scope 授权；仅将严格按 `UserID + TenantID` 隔离的用户个人态与工作台运行入口（个人收藏、个人制品、个人会话、知识库对象读取代理 `GET /v1/knowledge/object`、对话/工作流运行与流式控制、个人插件 OAuth 授权态）显式列入 `AuthenticatedHTTP`（仅允许 `SubjectUser`）。

### 内部 gRPC 端点隔离

服务间内部 gRPC 接口通过 `SubjectService` 短期内部 JWT 调用：

- Core 中的 `/core.v1.APIKeyService/ValidateAPIKey` 仅允许内部服务调用（`SubjectService`），策略显式配置为 `TenantOptional`，外部公网主体无法越权调用。

## OpenFGA 模型与主体授权

认证层保留类型化主体（`user` / `apikey` / `oauth_client` / `service`）；`user` 在 OpenFGA 中映射为 `user:{user_id}`，通过角色分配、部门成员继承与复合角色继承展开可执行权限；`apikey` 与 `oauth_client` 仅按凭据 Scope（精确权限码或 `*`）授权，不写入 OpenFGA 关系图。

```text
tenant:{tenant_id}           # 租户主体与 super_admin / admin / member 关系
department:{tid}:{dept_id}   # 部门层级 child 与成员 member_or_sub
role:{tid}:{role_id}         # 角色作用域、included_by 复合继承、direct_assignee（支持时间窗）
permission:{tid}:{code}      # grantee 授权关系与 execute 计算关系
```

- **语义隔离**：对象键均携带 `{tenant_id}` 命名空间前缀，避免不同租户或不同实体 ID 混号。
- **路由权限目录**：`Core` 与 `MindCore` 通过带租户作用域隔离和 30 秒 TTL 缓存的 `PermissionCatalog` 解析启用权限码（支持 `tenant_id IN (0, 当前租户)`，租户级覆盖平台级）；`pkg/authz.StaticPermissionCatalog` 保留为无 SQL 静态路由映射工具包。接口未登记、已停用或匹配多个启用权限码时，入口按策略配置错误拒绝请求。已登记且启用的接口上，用户缺少授权时返回 403。
- Web 控制台定义静态路由，角色仅授予权限码。侧栏和直接访问页面共用路由权限条件。
- **严禁通配租户**：缺少有效 `tenant_id` 时拒绝读写 OpenFGA 授权关系。

## 平台级与租户级权限隔离

为防止租户管理员越权修改平台全局资源或自我提权，Core 在 Biz 层实施双重硬约束：

1. **平台级权限清单**：
   - `core.tenant.*`（租户管理）
   - `core.permission.*`（平台权限定义管理）
   - `core.audit.delete_audit_logs`（审计日志删除）
2. **角色授权防提权校验（`RoleUsecase.assignPermissions`）**：
   - 非超管（`!claims.IsSuper`）分配角色权限时，强制拒绝包含上述任意平台级权限码的请求。
   - 非超管仅允许分配**自身已拥有权限的子集**，超出自身权限范围直接返回 `403`。
3. **关键写操作硬校验 `IsSuper`**：
   - 租户管理以及全平台审计日志删除/跨租户审计查询在 Biz 层直接强制校验 `claims.IsSuper`，不因误配授权策略而放行。

## Biz 层检查与变更规则

- 入口级静态权限统一交由 `pkg/authz/middleware` 完成；仅当权限依赖业务对象状态、资源归属或流程中间结果时，Biz 层调用 `authz.Require(ctx, authorizer, "code")`。
- 新增受保护 API 时，先在权限表中建立权限码与 `(METHOD, path)` 映射；不在 Gateway 或各服务中复制平行白名单或旁路授权中间件。

## 相关文档

- [认证系统](./authentication.md)
- [多租户架构](./multi-tenant.md)

---

**更新时间**: 2026-11-27
