# 认证系统

Cool-Platform 将“凭据验证”和“业务授权”分为两个边界：Gateway 在公网边缘验证外部请求携带的 JWT 或 API Key，签发短生命周期内部 JWT；下游微服务通过统一中间件验签并还原强类型身份，再按本地端点策略与 Casbin / Scope 执行授权。无凭据不等于无权限；Gateway 将无凭据请求作为匿名流量转发，最终由目标服务的 Fail-Closed 策略决定是否放行。

## 请求链路

```text
外部 HTTP / Socket.IO
  → Gateway CORS / 预检
  → Gateway 边缘认证
      - 清除外部客户端自报的 X-Internal-Token 及历史 X-User-* 头
      - 校验 Bearer JWT（JWKS + Redis 吊销）或 API Key（Redis 快照）
      - 签发短生命周期内部 JWT（X-Internal-Token，HS256，默认 60s）
  → 路由、重试与流式代理
  → 微服务 TrustedIdentityMiddleware（验签内部 JWT，拒绝明文 X-User-*）
  → TenantMiddleware → pkg/authz/middleware → Service → Biz
```

Gateway 认证位于代理与重试之外，单个请求无论后端重试多少次，仅执行一次 JWKS / Redis / API Key 校验。下游业务服务不再重复解析公网 RS256 JWT。

## 公共身份契约与内部 JWT

`pkg/authn` 定义跨服务通用的强类型 `Claims`、Context 读写以及内部短 JWT 编解码器（`InternalTokenCodec`）：

```go
type Claims struct {
    SubjectType SubjectType // user | apikey | oauth_client | service
    SubjectID   string
    UserID      int64
    TenantID    int64
    IsSuper     bool
    Scopes      []string
    TokenID     string
    ExpiresAt   time.Time
}
```

支持的主体类型：

| 类型 | 含义 | 授权方式 |
|------|------|----------|
| `user` | 平台登录用户 | Casbin 角色权限 |
| `apikey` | API Key 调用方 | 凭据 Scope |
| `oauth_client` | `client_credentials` 客户端 | OAuth Scope |
| `service` | 微服务间内部调用主体 | 仅允许显式登记的内部端点 |

### 内部短 JWT 协议（`X-Internal-Token`）

Gateway → 微服务以及微服务间 HTTP/gRPC 调用统一使用短生命周期内部 JWT，彻底替代历史明文 `X-User-*` 头信任模型：

- **Header**：`X-Internal-Token`（独立于外部 `Authorization` 头）。
- **算法与生命周期**：HS256，`iss = cool-platform-internal`，默认有效期 **60s**。
- **内外密钥隔离**：严禁复用对外用户登录的 RS256 密钥。密钥按“显式配置 → `COOL_INTERNAL_JWT_SECRET` → `INTERNAL_JWT_SECRET` → 本地开发默认值”顺序解析；生产环境必须显式配置强随机密钥（至少 16 字节）。
- **下游校验**：各服务统一接入 `pkg/middleware.TrustedIdentityMiddleware()`。无 `X-Internal-Token` 时若检测到任意历史明文身份头（`X-User-ID`、`X-Tenant-ID`、`X-User-Is-Super` 等），直接返回 `401` 防止内网直连或 SSRF 伪造；完全无身份头时按匿名请求进入下游策略判定。
- **服务间透传**：微服务发起内部 HTTP/gRPC 调用时，通过 `pkg/middleware.InternalJWTClientMiddleware(serviceName, ...)` 自动签发 `X-Internal-Token`——若当前 Context 已有身份则透传该身份，否则以 `SubjectService` 签发短期服务令牌。

## Gateway 边缘认证

Gateway 采用被动认证模式：

1. 入站先调用 `authn.ClearIdentityHeaders` 清除客户端伪造的 `X-Internal-Token` 与历史明文身份头。
2. 存在 `X-API-Key` 时，仅校验 `X-API-Key` + `X-API-Secret`，失败不回退 Bearer。
3. 否则识别 `Authorization: Bearer <token>`；Basic 等其他 Scheme 原样透传给 OAuth 协议端点。
4. 未携带受支持凭据时匿名放行；只要显式提供了无效凭据，立即在 Gateway 拒绝，不降级为匿名。

### 外部 JWT 校验

Gateway 仅接受 RS256 Access Token，强制校验 `kid`、`iss`、`aud`、`exp`、`nbf`、`iat`、`jti`：

- `typ=access` 还原为 `user`；`typ=client` 还原为 `oauth_client`；`typ=refresh` 禁止访问业务接口。
- 仅从 `Authorization: Bearer` 读取，不读取 Token Cookie。
- 同时检查 Redis JTI 吊销与用户级吊销时间。
- JWKS 启动时预加载，配置/Redis/初始 JWKS 不可用时阻止启动；运行时对 TTL 到期和未知 `kid` 合并节流刷新，超过 `max_stale` 返回 `503`。

### API Key 校验

Core 作为控制面，在创建、更新、禁用、删除和 Secret 轮换时将最小运行时快照写入 Redis（不含原始 Key 或明文 Secret）。Gateway 按 `sha256(X-API-Key)` 读取快照，依次校验 bcrypt Secret、启用状态与过期时间、IP/Origin 白名单以及 Redis 原子限流；具体端点 Scope 由下游 `pkg/authz` 判定。

### 失败语义

| HTTP 状态 | 场景 |
|-----------|------|
| `401` | 显式提供的凭据缺失必要字段、格式错误、过期、吊销或验签失败 |
| `403` | 主体类型、IP、Origin 或权限不允许 |
| `429` | API Key 触发限流 |
| `503` | Redis、JWKS 等认证依赖不可用，无法安全判定 |

## Core 认证控制面

Core Biz 中的 `Tokens` 是平台 RS256 Access/Refresh Token 的唯一签发组件，当前主流程覆盖：

- **登录方式**：账号密码、图形/滑块验证码、2FA（TOTP + 备用码）、第三方 OAuth2、OIDC、API Key。
- **Token 契约**：RS256 + `kid`，默认 `iss=kratos`，`aud` 需与 Gateway 一致，载荷包含 `uid`、`tid`、`is_super`、`jti`、`typ`、`scp`、`cid` 与吊销完整性标记 `fam`（`required` / `none`）。
- **会话与吊销**：普通 Logout 按 Refresh Family 撤销当前会话（Access-only Token 撤销自身 JTI）；Logout All 执行用户级吊销，并通过毫秒级时间戳关闭并发刷新/授权码签发窗口。
- **OAuth 2.0 / OIDC**：支持授权码模式（含 PKCE、一次性消费、Refresh Rotation）、`client_credentials`、Introspection、Revoke 与 OIDC Discovery（`/.well-known/openid-configuration`、`/.well-known/jwks.json`）。

### 平台超管租户切换

- **接口**：`POST /v1/auth/switch-tenant`（`Authenticated` 级别，需已登录用户身份）。
- **规则**：仅 `claims.IsSuper == true` 的平台超管可调用；校验目标租户存在且处于启用状态（`status == 1`）后，签发携带目标 `tenant_id` 的新 Access/Refresh Token 对，并原子登记到 Redis 吊销映射。非超管调用直接返回 `403`。

### 已归档的未来规划

以下能力已从当前主干代码剥离，归档为未来规划（详见 [Core 服务待办](../module/core/todo.md)）：

- **WebAuthN / Passkey 无密码登录**：待补齐挑战防重放、多设备凭证管理 UI 与风控审计后重做。
- **自助注册与找回密码**：待 Message 服务云厂商原生 Email/SMS 通道与频控闭环完成后上线。

## 前端认证行为

前端 Alova 请求通过本地 `method.meta` 控制认证（不向服务端发送自定义跳过头）：

- `auth: "none"`：不附带 Bearer，401 不触发刷新或跳转（用于登录、刷新、验证码、公开配置等）。
- 默认请求：附带 Bearer，401 时最多刷新并重试一次。
- Logout：附带 Bearer 但不刷新，失败时清理本地会话。
- 同源多标签页共享 Token，刷新前使用浏览器互斥锁防止重复提交旧 Refresh Token，并通过 `BroadcastChannel` 同步结果。

## Redis 吊销与快照协议

```text
blacklist:token:<jti>               # 单 Token 吊销
blacklist:user:<user-id>            # 用户级秒级吊销（Gateway 读取）
blacklist:user-ms:<user-id>         # 用户级毫秒吊销（Core 并发窗口保护）
token:access-refresh:<access-jti>   # Access → Refresh 映射
refresh:family:<refresh-jti>        # Refresh → Family 映射
blacklist:family:<family-id>        # 会话级 Family 吊销
session:refresh-family:<session-id> # Session → Family 映射
refresh:family-session:<family-id>  # Family → Session 映射
apikey:session:v1:<sha256(api-key)> # API Key 运行时快照
```

## 相关文档

- [权限系统](./permissions.md)
- [多租户架构](./multi-tenant.md)
- [Core 服务待办](../module/core/todo.md)
- [Gateway 架构](../module/gateway/architecture.md)

---

**更新时间**: 2026-11-27
