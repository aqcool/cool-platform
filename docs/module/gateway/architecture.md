# Gateway 网关

Gateway 是公网 HTTP 入口，负责 CORS、外部凭据验证、可信身份传播、路由和反向代理。细粒度授权由目标服务执行，Gateway 不维护 Casbin 策略或公共接口清单。

## 请求处理顺序

```text
CORS / OPTIONS
  → 全局认证 Handler
      → 清除客户端身份 Header 与伪造 IP Header
      → 验证已提供的 Bearer 或 API Key
      → 签发 60s 内部短 JWT（X-Internal-Token）并剥离原始凭据
  → Proxy Router
      → rewrite / logging / tracing / circuit breaker
      → retry / stream
  → Backend
```

认证 Handler 包裹整个 Proxy，一个外部请求只认证一次；后端重试复用相同的 `X-Internal-Token`。CORS 位于最外层，使预检请求以及 Gateway 本地产生的 401、403、429、503 都具有一致的跨域响应头。

## 认证语义

- 没有平台凭据时匿名转发，由服务 Authz 决定端点是否公开。
- 出现 `X-API-Key` 时要求 `X-API-Secret`，不支持 Signature，也不在失败后尝试 Bearer。
- `Authorization: Bearer` 必须通过 RS256、Claims、JWKS 和吊销状态校验。
- Basic 和其他非 Bearer Scheme 不属于 Gateway 平台认证，继续交给 OAuth 等协议端点。
- 请求携带了无效平台凭据时必须拒绝，不能匿名降级。
- 不从 Cookie 读取 Token。

Gateway 总是先清除 `X-Internal-Token` 以及历史明文 `X-User-*`、`X-Tenant-ID`、`X-Subject-*` 等身份 Header，同时清除客户端自报的 `X-Client-IP`、`X-Forwarded-For`、`X-Real-IP`，并以 `RemoteAddr` 写入权威 `X-Client-IP`。认证成功后，Gateway 通过 `pkg/authn.InternalTokenCodec` 签发 **60s 短生命周期内部 JWT**（HS256，`iss=cool-platform-internal`，密钥由 `COOL_INTERNAL_JWT_SECRET` 配置）写入 `X-Internal-Token` 传递给下游，不再写入明文 `X-User-*` 身份头，并删除已消费的 `Authorization` / `X-API-Key` / `X-API-Secret` 头，防止内网流量伪造身份或凭据向下游扩散。

用户令牌绑定的 OAuth 客户端标识 `cid` 经验证后随内部 JWT 传给 Core，用于区分平台登录、控制台会话和其他应用。

## JWT 与 JWKS

JWT 验证配置是 Gateway 启动级配置：

```yaml
auth:
  redis:
    addr: 127.0.0.1:6379
  jwt:
    jwks_url: http://127.0.0.1:8300/.well-known/jwks.json
    issuer: kratos
    audience: kratos-api
    cache_ttl: 5m
    max_stale: 30m
    clock_skew: 30s
```

启动时必须取得至少一个用途为签名的 RS256 RSA JWK。运行时缓存按 TTL 刷新，未知 `kid` 使用 singleflight 合并并受节流保护；刷新失败只允许在 `max_stale` 内继续使用最后一个有效集合。

Gateway 检查 `blacklist:token:<jti>`，用户 Token 还会检查 `blacklist:user:<uid>` 与 `iat`。带 `fam=required` 的用户 Access Token 必须具有完整的 Access→Refresh→Family 索引，并检查 Family 黑名单；缺失或损坏的新版索引返回 503，不能按未吊销放行。`fam=none` 只用于不签发 Refresh Token 的 OAuth 用户 Access Token。Redis 或 JWKS 状态无法确定时返回 503。

## API Key 数据面

Core 是 API Key 的数据库事实源，并将运行时快照写入：

```text
apikey:session:v1:<sha256(raw-key)>
```

Gateway 直接读取 Redis，在本地完成 bcrypt Secret、状态、过期时间、IP、Origin 和原子限流校验。Scope 作为 Claims 传给目标服务，由 Authz 针对具体权限码判断。运行时快照不保存原始 Key 或明文 Secret。

## 配置与热加载

`auth` 和顶层 `cors` 是进程级安全配置，修改后需要重启。热加载只更新路由、Backend 和剩余的 RoundTripper 中间件；检测到静态安全配置变化时拒绝该次更新并保留最后一个有效 Router。

Endpoint 不再配置 `authn`，`Middleware.Required` 只表示某个普通中间件构造失败时配置是否失败。

```yaml
cors:
  allow_origins: ["http://localhost:5173", "http://localhost:8000"]
  allow_methods: ["GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"]
  allow_headers: ["Origin", "Content-Length", "Content-Type", "Authorization", "X-Tenant-Slug", "X-API-Key", "X-API-Secret"]
  allow_credentials: true
  max_age: 10m

middlewares:
  - name: logging
```

> **CORS 安全约束**：当 `allow_credentials: true` 时，Gateway 会自动剔除 `allow_origins` 中的通配符 `"*"` 并记录告警，严禁将 `"*"` 与 `allow_credentials: true` 组合反射任意 `Origin`；仅显式配置的来源（或通配子域名）会被放行。

## 请求体限制与传输层约束

- **非流式请求体上限（32MB）**：非流式路由（`stream: false`）会缓冲请求体以支持重试，Gateway 通过 `http.MaxBytesReader` 强制限制单请求体不超过 **32MB**；超出上限时直接返回 HTTP **413 Request Entity Too Large**，避免大请求体耗尽网关内存。大文件传输、SSE 或 WebSocket 等场景需使用流式路由（`stream: true`）。
- **HTTP/2 并发流限制**：Gateway 启用 `h2c` 服务并设置 `MaxConcurrentStreams = 256`，防止单连接并发流耗尽资源。
- **默认超时**：`ReadHeaderTimeout = 10s`、`ReadTimeout = 180s`、`WriteTimeout = 180s`、`IdleTimeout = 120s`，支持通过 `PROXY_READ_HEADER_TIMEOUT`、`PROXY_READ_TIMEOUT`、`PROXY_WRITE_TIMEOUT`、`PROXY_IDLE_TIMEOUT` 环境变量覆盖。

## 路由

Gateway 按 `/core/`、`/storage/`、`/message/` 和 `/mindcore/` 前缀路由，并在转发前移除服务前缀。`/.well-known/*` 与 `/oauth/*` 路由到 Core；它们是否需要用户身份仍由 Core 端点策略决定。

`/socket.io/*` 使用流式反向代理转发到 Message 8600，支持 Engine.IO polling 与 WebSocket 双向升级。路由 `timeout: 60s` 限制单次 polling 请求和 WebSocket 握手；收到 101 后解除握手超时，长连接由 Socket.IO 心跳和 Message 的身份到期清理管理。

浏览器先在 polling 请求的 Authorization Header 中提交 Access Token，继续复用全局认证 Handler。升级请求通常不携带 Authorization，Gateway 按既有匿名转发语义处理并清除外部身份头；Message 从初始 Engine.IO 会话恢复已经认证的身份。Gateway 不保存 Socket.IO 会话、不读取 `auth` 载荷、不验证会话成员资格。匿名建立的 Engine.IO 会话无法通过 Message 的命名空间认证，不能加入业务房间或处理业务事件。

---

**更新时间**: 2026-11-27
