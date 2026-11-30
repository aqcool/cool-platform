# Core 服务

身份与权限中心服务，负责用户管理、角色权限、组织架构、租户管理、认证授权。

## 架构

```
app/core/
├── cmd/core/               # 应用入口
├── configs/                 # 配置文件
└── internal/
    ├── service/             # HTTP/gRPC 处理
    ├── biz/                 # 业务逻辑
    │   ├── account.go       # 账号与当前访问权限
    │   ├── auth.go          # 登录与会话
    │   ├── oauth.go         # OAuth 与 OIDC
    │   ├── role.go          # 角色成员与继承
    │   ├── permission.go    # 权限定义与授权契约
    │   ├── tenant.go        # 租户管理
    │   ├── apikey.go        # API 密钥
    │   ├── audit.go         # 登录审计和技术日志查询
    │   └── biz.go           # 聚合既有构造函数的 Wire ProviderSet
    ├── data/                # 数据访问 + ENT
    │   └── ent/schema/     # 数据库 Schema
    └── server/              # 服务器配置
```

Service 调用 `internal/biz` 的用例，Data 实现相应仓储。账号与角色用例通过 `AuthorizationService` 查询或更新授权关系，认证和 OAuth 共用令牌签发及会话吊销机制。

### 认证接入

普通公网请求只在 Gateway 验证 JWT/API Key。Gateway 验票成功后签发 60s 短生命周期内部 JWT（`X-Internal-Token`，HS256，`iss=cool-platform-internal`）并清除客户端原始凭据与明文身份头；Core HTTP/gRPC 通过 `pkg/middleware.TrustedIdentityMiddleware`（`InternalJWTMiddleware`）校验 `X-Internal-Token` 并恢复强类型 `authn.Claims`，再由本服务的端点策略决定 Public、Authenticated 或 Authorized。若请求未携带合法 `X-Internal-Token` 却携带历史明文 `X-User-*` 头，中间件将直接拒绝（401），防止内网直连或 SSRF 伪造身份。

- `internal/biz/token.go` 中的具体 `Tokens` 负责平台 Access/Refresh Token 的签发和 Core 协议端点所需的解析。
- `internal/data/certificate.go` 负责数据库签名密钥、PEM 与 ENT 转换；`internal/data/auth_provider.go` 通过 Redis Lua 原子维护 JTI、用户、Token Family 及 Session/Family 吊销索引。
- `internal/biz/oauth.go` 负责 OAuth Scope、PKCE、授权码消费、令牌轮换、内省与吊销。
- OAuth Provider HTTP 客户端和 API Key Redis 投影归 Core Data。
- 业务代码通过 `authn.FromContext(ctx)` 读取强类型 Claims，不解析 MapClaims，也不重新验证 Gateway 已消费的 Bearer。

Core 内部 gRPC 同样收口到内部短 JWT：服务间调用通过 `pkg/middleware.InternalJWTClientMiddleware` 透传当前用户身份或签发 `SubjectService` 短期令牌。`corePolicyResolver` 对 `APIKeyService/ValidateAPIKey`、`ConfigurationService/GetTenantStorageConfig` 放行无租户上下文的 `SubjectService` 调用（`TenantOptional`），对 `AccountService/GetProfile`、`DeptService/GetDept` 要求已认证身份（`Authenticated`）。Voice Worker、LiveKit 和 Socket.IO 的认证协议分别由其所属服务边界管理。

### 平台级与租户级权限边界

Core 严格区分平台超级用户（`is_super = true`）与普通租户管理员的操作边界：

- **租户管理**：租户创建、详情、列表、更新、状态变更与删除均仅限平台超级用户；跨租户操作必须通过 `POST /v1/auth/switch-tenant` 显式换发目标租户 Token，禁止通过请求参数越权切换租户。
- **角色赋权防提权**：非平台超级用户在 `POST /v1/role/permissions` 分配权限时，禁止分配平台级权限（`core.tenant.*`、`core.permission.*`、`core.audit.delete_audit_logs` 及对应历史权限码），且仅允许分配调用者自身已拥有的权限子集。
- **OAuth Client 租户隔离**：OAuth 客户端的创建、列表、详情、更新、删除与密钥重置均强制绑定 `claims.TenantID`（Biz 与 Data 双层校验），非平台超级用户严禁跨租户读写。

## 业务逻辑

### 核心模块

| 模块 | 说明 |
|------|------|
| Account | 账号管理（增删改查、密码管理、状态管理） |
| Role | 角色管理（角色定义、权限绑定） |
| Dept | 部门管理（组织架构树） |
| Post | 岗位管理 |
| Tenant | 租户管理（多租户隔离） |
| Permission | 权限管理（Casbin 集成） |
| Configuration | 系统配置管理 |

各服务按 HTTP 方法和注册路径查询 `permission` 中启用的权限码。Casbin 在租户域内用 `g` 保存用户与角色关系、`g4` 保存角色继承、`p2` 保存角色获授的权限码。角色策略通过 Redis watcher 同步。

Web 控制台作为内置公共 OIDC 客户端 `web-console` 接入。登录页完成现有身份验证后使用授权码和 S256 PKCE 换票。Web 的静态路由定义侧栏、页面和权限条件，服务端独立校验每个受保护请求。

### 组织与账号关联

部门、岗位的仓储使用入口中间件提供的可信租户 ID。创建显式写入租户，所有读写及部门树操作均应用租户条件，缺少上下文即拒绝访问；更新不允许改变归属。编码重复检查也限定在同一租户。当前 Schema 的编码没有唯一索引，接口沿用 Biz 重复检查，不提供并发创建时的数据库唯一性保证。

部门路径包含自身 ID，后代匹配以逗号限定路径边界。移动操作在同一事务内更新父节点、层级及同租户后代路径；Biz 拒绝跨租户父节点和循环关系。账号用例复用 `DeptRepo`、`PostRepo`，在账号和关联写入前验证部门、岗位属于当前租户；创建账号也使用该租户上下文。`account_post` 没有租户字段，读取通过账号和岗位两端过滤归属，写入由已验证的账号与岗位 ID 建立关系。

现有 `tenant_id = 0` 组织数据及跨租户关联不自动迁移或清理，部署环境若存在这类历史数据，应先核对实际归属；运行时不会把它们当作共享组织数据。

### 认证模块

账号的 `is_super` 是系统保留身份。账号管理和 OAuth 创建链路使用 Schema 默认值 `false`，账号更新仓储不写入该字段；Biz 在任何写入或关联清理前拒绝创建超级管理员、变更超级管理员身份或删除内置账号。内置账号仅允许本人维护资料，禁止禁用和变更租户，密码与 MFA 仍走既有专用流程。规则按数据库中的身份标记判断，不依赖固定账号 ID。当前没有自动创建或重置内置账号的启动流程，已有内置账号由部署数据或受控运维维护。

账号更新不允许改变租户归属。更新、修改密码和删除的数据库语句直接约束可信租户 ID，缺少租户上下文即拒绝写入。`AccountRepo.DeleteAccount` 在同一事务内删除租户范围内的账号及岗位关联，Biz 的正常删除与创建回滚复用该操作，不再单独清理 `account_post`；Casbin 策略仍由 Biz 按当前租户清理。登录、Refresh 和 OAuth 协议所需的既有账号查询路径保持原有语义。

| 模块 | 说明 |
|------|------|
| Auth | 统一认证入口（登录、登出、Token 刷新、超管切换租户） |
| OAuth | OAuth 2.0 授权（Client、Provider、Token 与 `client_credentials`） |
| OIDC | OpenID Connect（Discovery、UserInfo、JWKS） |
| TwoFactor | 双因素认证（TOTP 与备用码） |
| LoginSession | 登录会话管理 |
| LockoutPolicy | 锁定策略与 Tarpit 防护 |

> WebAuthN / Passkey、MFA 策略管理（MFA Policy）及自助注册/找回密码已归档为未来规划，详见 [Core 待办与未来规划](./todo.md)。

### 安全模块

| 模块 | 说明 |
|------|------|
| APIKey | API 密钥控制面和 Redis 运行时快照维护 |
| TokenRevocation | JTI、用户及 Refresh Token Family 吊销 |
| DeviceTrust | 设备信任 |
| AuthAction | 认证动作（登录前检查、风控） |

## 数据库设计

### 核心表

| 表名 | 说明 |
|------|------|
| `account` | 账号表 |
| `role` | 角色表 |
| `dept` | 部门表 |
| `post` | 岗位表 |
| `tenant` | 租户表 |
| `permission` | 权限表 |
| `permission_group` | 权限组表 |
| `casbin_rules` | Casbin 授权策略表；以 `g`、`g4`、`p2` 分别保存用户成员、角色继承及权限码授权 |
| `account_post` | 账号-岗位关联表 |

### 认证相关表

| 表名 | 说明 |
|------|------|
| `oauth_provider` | OAuth 提供商 |
| `oauth_client` | OAuth 客户端 |
| `oauth_token` | OAuth Token |
| `oauth_consent` | OAuth 授权同意 |
| `login_session` | 登录会话 |
| `session_events` | 会话与登录安全事件；保存登录身份、IP、User-Agent、风险信息和 Trace ID 快照 |
| `audit_logs` | HTTP 访问日志与服务告警/错误日志；未配置 Loki 时的默认异步批量存储后端 |
| `two_factor_config` | 双因素配置 |

`session_events` 是登录审计的权威数据源。`login_log` 查询、详情和按时间清理直接访问 PostgreSQL；`access_log` 与 `serve_log` 默认异步批量落库至 `audit_logs`（按 `tenant_id` 隔离），当显式配置 `observability.loki.endpoint` 时可切换为 Loki 后端。

`apikey` 表是 API Key 的事实源。管理链路的创建、详情、列表、更新、删除和 Secret 轮换均以可信身份的租户 ID 限定数据范围，不接受请求字段切换租户；按原始 Key 的全局查询只用于运行时凭据验证。Core 在变更时同步维护 Redis Session，并通过 `BeforeStart` 在服务监听前投影已有记录；同步失败会阻止 Core 启动或令当前管理操作失败。共享包只保留 Session 的跨进程数据格式和 Key 派生函数，具体写入归 Core Data、读取验证归 Gateway。

### 系统配置表

| 表名 | 说明 |
|------|------|
| `configuration` | 系统配置 |
| `apikey` | API 密钥 |

## API

### 认证 API

| 接口 | 方法 | 说明 |
|------|------|------|
| `/v1/auth/login` | POST | 登录 |
| `/v1/auth/logout` | POST | 登出 |
| `/v1/auth/refresh` | POST | 刷新 Token |
| `/v1/auth/switch-tenant` | POST | 切换租户（仅平台超管） |
| `/v1/auth/check-identity` | POST | 登录前检查 |

### 账号 API

| 接口 | 方法 | 说明 |
|------|------|------|
| `/v1/account/list` | GET | 账号列表 |
| `/v1/account/detail` | GET | 账号详情 |
| `/v1/account/create` | POST | 创建账号 |
| `/v1/account/update` | POST | 更新账号 |
| `/v1/account/delete` | POST | 删除账号 |
| `/v1/account/profile` | GET | 当前账号 |
| `/v1/account/roles` | GET/POST | 账号角色 |

### 角色 API

| 接口 | 方法 | 说明 |
|------|------|------|
| `/v1/role/list` | GET | 角色列表 |
| `/v1/role/detail` | GET | 角色详情 |
| `/v1/role/create` | POST | 创建角色 |
| `/v1/role/update` | POST | 更新角色 |
| `/v1/role/delete` | POST | 删除角色 |

### 租户 API

| 接口 | 方法 | 说明 |
|------|------|------|
| `/v1/tenant/list` | GET | 租户列表 |
| `/v1/tenant/detail` | GET | 租户详情 |
| `/v1/tenant/create` | POST | 创建租户 |
| `/v1/tenant/update` | POST | 更新租户 |

---

**更新时间**: 2026-11-27
