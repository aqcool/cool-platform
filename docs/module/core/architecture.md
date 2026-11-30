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
    │   ├── account.go       # 账号管理
    │   ├── role.go          # 角色管理
    │   ├── menu.go          # 菜单管理
    │   ├── dept.go          # 部门管理
    │   ├── post.go          # 岗位管理
    │   ├── tenant.go        # 租户管理
    │   ├── auth.go          # 认证逻辑
    │   ├── auth_action.go   # 认证动作（风控钩子）
    │   ├── auth_hooks.go    # 认证钩子
    │   ├── permission.go    # 权限管理
    │   ├── configuration.go # 系统配置
    │   ├── mfa_policy.go    # MFA 策略
    │   ├── blacklist.go     # 黑名单管理
    │   ├── apikey.go        # API 密钥
    │   └── ...
    ├── data/                # 数据访问 + ENT
    │   └── ent/schema/     # 数据库 Schema
    └── server/              # 服务器配置
```

## 业务逻辑

### 核心模块

| 模块 | 说明 |
|------|------|
| Account | 账号管理（增删改查、密码管理、状态管理） |
| Role | 角色管理（角色定义、权限绑定） |
| Menu | 菜单管理（菜单树、权限控制） |
| Dept | 部门管理（组织架构树） |
| Post | 岗位管理 |
| Tenant | 租户管理（多租户隔离） |
| Permission | 权限管理（OpenFGA 集成） |
| Configuration | 系统配置管理 |
| Dict | 字典管理（类型、数据） |

### 认证模块

| 模块 | 说明 |
|------|------|
| Auth | 统一认证入口（登录、登出、Token 管理） |
| OAuth | OAuth 2.0 授权（Client、Provider、Token） |
| OIDC | OpenID Connect（Discovery、UserInfo、JWKS） |
| SAML | SAML SSO（Provider、Binding） |
| MFA | 多因素认证（Policy、TwoFactor、WebAuthn） |
| LoginSession | 登录会话管理 |
| LockoutPolicy | 锁定策略 |
| TwoFactor | 双因素认证配置 |

### 安全模块

| 模块 | 说明 |
|------|------|
| APIKey | API 密钥管理 |
| Blacklist | 黑名单管理 |
| AuditLog | 审计日志 |
| DeviceTrust | 设备信任 |
| AuthAction | 认证动作（登录前检查、风控） |

## 数据库设计

### 核心表

| 表名 | 说明 |
|------|------|
| `account` | 账号表 |
| `role` | 角色表 |
| `menu` | 菜单表 |
| `dept` | 部门表 |
| `post` | 岗位表 |
| `tenant` | 租户表 |
| `permission` | 权限表 |
| `permission_group` | 权限组表 |
| `account_roles` | 账号-角色关联表 |
| `role_menus` | 角色-菜单关联表 |
| `account_posts` | 账号-岗位关联表 |

### 认证相关表

| 表名 | 说明 |
|------|------|
| `oauth_provider` | OAuth 提供商 |
| `oauth_client` | OAuth 客户端 |
| `oauth_token` | OAuth Token |
| `oauth_consent` | OAuth 授权同意 |
| `saml_provider` | SAML 提供商 |
| `saml_binding` | SAML 绑定 |
| `login_session` | 登录会话 |
| `session_event` | 会话事件 |
| `mfa_policy` | MFA 策略 |
| `two_factor_config` | 双因素配置 |
| `webauthn_credential` | WebAuthn 凭证 |
| `webauthn_challenge` | WebAuthn 挑战 |

### 系统配置表

| 表名 | 说明 |
|------|------|
| `configuration` | 系统配置 |
| `dict_type` | 字典类型 |
| `dict_data` | 字典数据 |
| `apikey` | API 密钥 |
| `blacklist` | 黑名单 |
| `audit_log` | 审计日志 |

## API

### 认证 API

| 接口 | 方法 | 说明 |
|------|------|------|
| `/v1/auth/login` | POST | 登录 |
| `/v1/auth/logout` | POST | 登出 |
| `/v1/auth/refresh` | POST | 刷新 Token |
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

### 菜单 API

| 接口 | 方法 | 说明 |
|------|------|------|
| `/v1/menu/list` | GET | 菜单列表 |
| `/v1/menu/tree` | GET | 菜单树 |
| `/v1/menu/create` | POST | 创建菜单 |
| `/v1/menu/update` | POST | 更新菜单 |
| `/v1/menu/delete` | POST | 删除菜单 |

### 租户 API

| 接口 | 方法 | 说明 |
|------|------|------|
| `/v1/tenant/list` | GET | 租户列表 |
| `/v1/tenant/detail` | GET | 租户详情 |
| `/v1/tenant/create` | POST | 创建租户 |
| `/v1/tenant/update` | POST | 更新租户 |

---

**更新时间**: 2026-05-17 03:18:00