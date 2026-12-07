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
    │   ├── audit.go         # 双流 IAM 审计查询与技术日志代理
    │   ├── audit_event.go   # 管理事件（AdminEvent）与安全事件记录器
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
- `internal/biz/oauth.go` 负责标准 OIDC 浏览器 302 `/oauth/authorize` 与 `cool_idp_session` HttpOnly Cookie 单点登录、授权同意、PKCE、授权码消费、令牌轮换、form-urlencoded/Basic `/oauth/token`、内省、吊销、`require_mfa` 强认证门禁与 `/oauth/logout` 会话清理；同时托管第三方身份源 OAuth 登录与绑定（按租户上下文隔离）。
- OAuth Provider HTTP 客户端和 API Key Redis 投影归 Core Data。
- 业务代码通过 `authn.FromContext(ctx)` 读取强类型 Claims，不解析 MapClaims，也不重新验证 Gateway 已消费的 Bearer。

Core 内部 gRPC 同样收口到内部短 JWT：服务间调用通过 `pkg/middleware.InternalJWTClientMiddleware` 透传当前用户身份或签发 `SubjectService` 短期令牌。`corePolicyResolver` 对 `APIKeyService/ValidateAPIKey` 放行无租户上下文的 `SubjectService` 调用（`TenantOptional`），对 `AccountService/GetProfile` 要求已认证身份（`Authenticated`）。Core 认证在登录验证码及密码重置链路中，通过 `data/message_sender.go` 读取当前租户的 `email`/`sms` 配置并直接实例化 `pkg/message` 驱动（SMTP、阿里云/华为云/腾讯云短信）完成投递；IAM 展示型图片（头像/站点 Logo/登录品牌图标）通过无数据库表的 `POST /v1/assets/upload`（魔法字节校验与旧图自动清理）与公共只读端点 `GET /v1/assets/{key}`（基于 `pkg/storage` 按租户路由至 S3 或本地目录）托管。

### 平台级与租户级权限边界

Core 严格区分平台超级用户（`is_super = true`）与普通租户管理员的操作边界：

- **租户管理**：租户创建、详情、列表、更新、状态变更与删除均仅限平台超级用户；跨租户操作必须通过 `POST /v1/auth/switch-tenant` 显式换发目标租户 Token，禁止通过请求参数越权切换租户。
- **角色赋权防提权**：非平台超级用户在 `POST /v1/role/permissions` 或 `POST /v1/role/included-roles` 分配权限与复合角色包含关系时，禁止直接或传递包含平台级权限（`core.tenant.*`、`core.permission.*`、`core.audit.delete_audit_logs` 及对应历史权限码），且仅允许包含调用者自身已拥有的权限子集。
- **OAuth Client 租户隔离**：OAuth 客户端的创建、列表、详情、更新、删除与密钥重置均强制绑定 `claims.TenantID`（Biz 与 Data 双层校验），非平台超级用户严禁跨租户读写。

## 业务逻辑

### 核心模块

| 模块 | 说明 |
|------|------|
| Account | 账号管理（增删改查、首次登录强制改密、24 小时邮箱邀请激活、管理员重置密码、状态管理） |
| Role | 角色管理（角色定义、应用作用域隔离、OpenFGA `time_window` 有效期、复合角色包含图与权限绑定） |
| Group | 统一层级用户组管理（兼容 `org` 组织节点与 `group` 虚拟组、`parent_id` 层级树、`leader_id` 负责人、`is_primary` 主归属与角色继承，同步 OpenFGA `group#member_or_sub` 与 OIDC `groups` claim） |
| Tenant | 租户管理（多租户隔离与 OpenFGA `tenant` 成员/超管同步） |
| Permission | 权限管理（OpenFGA 关系模型集成，`tenant_id` 与 `app_id` 作用域隔离） |
| Configuration | 系统配置管理（敏感凭据采用 AES-GCM `enc:v1:` 静态加密与读取脱敏） |

各服务通过独立 `openfga` 容器（共享主库 PostgreSQL 的 `openfga` 数据库）进行授权裁决；Core 与 MindCore 通过带租户作用域与 30s TTL 缓存的 `PermissionCatalog` 查询 `permission` 表。OpenFGA 使用全局模型定义 `user`、`tenant`、`group`、`application`、`role`、`permission` 六类对象及基于 `valid_from`/`valid_until` 的 `time_window` 条件原语：用户通过 `tenant`、`group#member_or_sub`、`role#assignee`（扁平角色配合 `role.included_by` 显式复合包含有向无环图）获得 `permission.execute` 与 `application.can_access`。角色与权限同时通过 `app_id`（`0` 表示平台全局，`>0` 表示所属 OAuth 客户端应用）实现与 Authing/Keycloak 一致的多应用隔离，且应用角色仅能包含同应用角色，全局角色可跨应用聚合。

Web 控制台（`web-console`）与 MindCore 智能中枢（`web-mindcore`）作为平台内置第一方公共 OIDC 客户端接入。控制台登录页完成身份验证后使用授权码和 S256 PKCE 换票；独立业务前端（如 `web-mindcore`）未登录时跳转至授权端点完成无感第一方 SSO 授权并换取令牌。Web 的静态路由定义侧栏、页面和权限条件，服务端独立校验每个受保护请求。

### 组织与账号关联

用户组的仓储使用入口中间件提供的可信租户 ID。创建显式写入租户，所有读写与树构建操作均应用租户条件，缺少上下文即拒绝访问；更新不允许改变归属。统一用户组通过 `parent_id` 构成无环层级树，通过 `type`（`org` / `group`）区分组织节点与虚拟用户组，支持 `leader_id` 关联同租户真实成员，通过 `(tenant_id, code)` 唯一索引和成员表 `user_group_member`（含 `is_primary` 主归属标记）约束同一租户归属；禁用用户组会同步移出 OpenFGA 成员元组与父子边、启用时恢复，并在应用访问策略 `access_policy.group_ids` 中作为受控主体参与 `can_access` 裁决。账号用例复用 `GroupRepo`，在账号和关联写入前验证用户组属于当前租户，并同步更新 OpenFGA 成员边。

现有 `tenant_id = 0` 组织数据及跨租户关联不自动迁移或清理，部署环境若存在这类历史数据，应先核对实际归属；运行时不会把它们当作共享组织数据。

### 认证模块

账号的 `is_super` 是系统保留身份。账号管理和 OAuth 创建链路使用 Schema 默认值 `false`，账号更新仓储不写入该字段；Biz 在任何写入或关联清理前拒绝创建超级管理员、变更超级管理员身份或删除内置账号。内置账号仅允许本人维护资料，禁止禁用和变更租户，密码与 MFA 仍走既有专用流程。规则按数据库中的身份标记判断，不依赖固定账号 ID。当前没有自动创建或重置内置账号的启动流程，已有内置账号由部署数据或受控运维维护。

账号更新不允许改变租户归属。更新、修改密码和删除的数据库语句直接约束可信租户 ID，缺少租户上下文即拒绝写入。`AccountRepo.DeleteAccount` 删除租户范围内的账号，Biz 在删除前清理该用户的 `user_group_member` 关联与 OpenFGA 关系元组（角色/用户组/租户）。邮箱与手机号具备真实的 `email_verified` / `phone_verified` 持久化认证状态，修改联系方式时自动重置为未验证，OIDC UserInfo 与 ID Token 按真实状态签发声明。

| 模块 | 说明 |
|------|------|
| Auth | 统一认证入口（登录、强制首次改密、登出、Token 刷新、超管切换租户、邮箱/短信自助注册闭环与邀请激活、统一读取 `security` 配置防爆破锁定策略） |
| OAuth | OAuth 2.0 授权（Client、Provider 密钥静态加密、Token 与 `client_credentials`） |
| OIDC | OpenID Connect（Discovery、UserInfo、JWKS、真实 `email_verified`/`phone_number_verified` 与 `groups`） |
| TwoFactor | 双因素认证（TOTP 与备用码） |
| WebAuthN | 标准 FIDO2 / Passkey 通行密钥（注册、一键免密登录、2FA 因子验证与凭证管理，`WebAuthNService` -> `WebAuthNUsecase` -> `WebAuthNRepo`） |
| LoginSession | 登录会话管理 |

> MFA 策略管理（MFA Policy）及自助注册/找回密码规划详见 [Core 待办与未来规划](./todo.md)。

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
| `account` | 账号表（含真实 `email_verified` / `phone_verified`、`must_change_password` 及 `status=3` 未激活状态） |
| `role` | 角色表（含 `app_id` 应用作用域、`valid_from`/`valid_until` 生效有效期） |
| `user_group` | 统一层级用户组表（含 `parent_id`、`type`、`leader_id` 与 `(tenant_id, code)` 唯一索引） |
| `user_group_member` | 账号-用户组多对多成员关联表（含 `tenant_id` 与 `is_primary` 主归属标记） |
| `tenant` | 租户表 |
| `permission` | 权限表（含 `tenant_id`、`app_id` 作用域与 `(tenant_id, app_id, code)` 唯一索引） |
| `permission_group` | 权限组表（含 `tenant_id`、`app_id` 作用域与 `(tenant_id, app_id, code)` 唯一索引） |

### 认证相关表

| 表名 | 说明 |
|------|------|
| `oauth_provider` | OAuth 提供商 |
| `oauth_client` | OAuth 客户端 |
| `oauth_token` | OAuth Token |
| `oauth_consent` | OAuth 授权同意 |
| `login_session` | 登录会话 |
| `session_events` | 用户安全事件；保存登录、登出、密码重置/修改、联系信息变更、第三方绑定与 MFA 变更快照 |
| `admin_events` | IAM 管理变更事件；保存管理域写操作、多目标索引 `target_refs` 与脱敏变更详情 |
| `two_factor_config` | 双因素配置 |
| `webauthn_credentials` | FIDO2 / Passkey 公钥凭证（含 `tenant_id` 与 `attestation_type`；临时挑战统一存 Redis `webauthn:session:<id>`） |

`session_events` 与 `admin_events` 是 IAM 审计的权威数据源。`login_log`（用户安全事件）与 `admin_event`（管理操作日志）的查询、详情和按时间清理直接访问 PostgreSQL；技术运行日志仅输出至 stdout / OTel（由外部日志平台承接，Core 不再提供技术日志查询后端）。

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
| `/v1/webauthn/register/{start,finish}` | POST | 通行密钥注册开始/完成（需认证） |
| `/v1/webauthn/authenticate/{start,finish}` | POST | 通行密钥免密登录及 2FA 验证（公开） |
| `/v1/webauthn/credentials{,/update,/delete}` | GET/POST | 通行密钥列表、重命名与删除（需认证） |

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
