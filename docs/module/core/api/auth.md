# 认证 API

认证相关接口,包括登录、登出、会话管理、OAuth/OIDC 认证。

## 登录认证

### 登录前检查

```http
POST /v1/auth/check-identity
Content-Type: application/json

{
  "identity": "string"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `identity` | string | 是 | 用户名、邮箱或手机号 |
| `captcha_key` | string | 否 | 图形/行为验证码 key |
| `captcha_value` | string | 否 | 图形/行为验证码值 |

**响应**:

```json
{
  "session_token": "login_flow_token",
  "next_step": "STEP_PASSWORD"
}
```

> 安全设计：为防止通过响应差异枚举账号是否存在，`check-identity` 仅返回 `session_token` 和 `next_step`（始终为 `STEP_PASSWORD`），不返回脱敏邮箱/手机号或 2FA 状态。

### 统一登录

```http
POST /v1/auth/login
Content-Type: application/json

{
  "identity": "string",
  "session_token": "string",
  "password": "string",
  "captcha_type": "string",
  "captcha_key": "string",
  "captcha_value": "string",
  "verification_code_type": "VERIFICATION_CODE_TYPE_SMS",
  "verification_code": "123456",
  "remember_device": true
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `identity` | string | 是 | 用户名、邮箱或手机号 |
| `session_token` | string | 是 | `check-identity` 返回的会话 token |
| `password` | string | 否 | 密码 |
| `captcha_type` | string | 否 | 行为验证码类型 |
| `captcha_key` | string | 否 | 行为验证码 key |
| `captcha_value` | string | 否 | 行为验证码值 |
| `verification_code_type` | string | 否 | 短信、邮箱、TOTP 或备用码类型 |
| `verification_code` | string | 否 | 验证码内容 |
| `remember_device` | bool | 否 | 是否记住设备 |

**响应**:

```json
{
  "status": "success",
  "next_step": "STEP_PASSWORD",
  "message": "",
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "token_type": "Bearer",
  "expires_in": 3600,
  "refresh_token": "refresh_token_value",
  "session_id": 1
}
```

当 `status` 为 `continue` 时，前端应根据 `next_step` 继续补充验证码、密码或 2FA 信息后再次调用同一个 `POST /v1/auth/login` 接口：

- `STEP_2FA`：用户已绑定认证器或通行密钥时返回 `mfa_methods`（如 `["totp"]`、`["webauthn"]`），要求输入 6 位 TOTP 码、8 位备用恢复码或走 Passkey 验证。
- `STEP_CHANGE_PASSWORD`：账号 `must_change_password = true`（首次登录或经管理员重置密码要求改密）或密码已超过 `security.password_max_age_days` 且 `security.password_expire_action = enforce` 时触发，客户端提示设置新密码并携带 `new_password` 再次提交 `POST /v1/auth/login`；改密通过后清除标记、刷新 `password_changed_at` 并继续完成登录或后续首次 2FA 绑定。
- `STEP_2FA_SETUP`：当租户策略触发强制 MFA 且用户尚未绑定任何 2FA / Passkey 凭证时返回 `totp_setup_secret` 与 `totp_setup_qr_code`（base64 PNG）。前端引导用户扫码后提交 `verification_code_type: "VERIFICATION_CODE_TYPE_TOTP"` 与 6 位 `verification_code` 至 `POST /v1/auth/login`，服务端校验通过后完成首次 TOTP 绑定、签发令牌并返回一次性 `backup_codes`。

> 未激活账号（`status = 3`）尝试直接登录时将返回 `403 ACCOUNT_PENDING_ACTIVATION`，引导用户先查收激活邮件。

### 登出

```http
POST /v1/auth/logout
Authorization: Bearer {token}
```

**响应**: 空

该接口只撤销当前会话：存在 Refresh Family 映射时撤销整个当前 Family；Access-only Token 只撤销当前 JTI。撤销用户所有会话需调用 `/v1/auth/logout-all`。

### 刷新 Token

```http
POST /v1/auth/refresh
Content-Type: application/json

{
  "refresh_token": "refresh_token_value"
}
```

**响应**:

```json
{
  "access_token": "eyJhbGciOiJSUzI1NiIs...",
  "token_type": "Bearer",
  "expires_in": 43200,
  "refresh_token": "new_refresh_token"
}
```

### 切换租户（仅平台超管）

平台超级用户（`is_super = true`）切换当前操作租户时，通过该接口换发携带目标 `tid` 的新 Token 对，不通过请求头或查询参数越权切换租户。

```http
POST /v1/auth/switch-tenant
Authorization: Bearer {token}
Content-Type: application/json

{
  "tenant_id": 2
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `tenant_id` | int64 | 是 | 目标租户 ID（必须存在且处于启用状态） |

**响应**:

```json
{
  "access_token": "eyJhbGciOiJSUzI1NiIs...",
  "token_type": "Bearer",
  "expires_in": 43200,
  "refresh_token": "new_refresh_token"
}
```

**权限与校验约束**:
- 仅 `is_super = true` 的平台超级用户可调用，否则返回 `403 SWITCH_TENANT_FORBIDDEN`。
- `tenant_id <= 0` 返回 `400 INVALID_TENANT_ID`；目标租户不存在返回 `404 TENANT_NOT_FOUND`；目标租户未启用返回 `403 TENANT_DISABLED`。
- 换发的新 Token 对会自动注册到 Token 吊销索引（Family）。

## 会话管理

### 会话列表

```http
GET /v1/auth/sessions
Authorization: Bearer {token}
```

**查询参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `user_id` | int64 | 否 | 目标用户 ID（仅超管可查看其他用户） |
| `all_users` | bool | 否 | 设为 `true` 查询当前租户内全部未过期在线会话（超管或具备 `core.auth.list_sessions` 权限的租户管理员可用） |
| `group_id` | int64 | 否 | 按用户组筛选（含子组，`all_users=true` 时生效） |
| `keyword` | string | 否 | 按用户名、姓名、IP 或设备模糊匹配（`all_users=true` 时生效） |
| `page` | int32 | 否 | 页码，从 1 开始（`all_users=true` 时生效，默认 1） |
| `page_size` | int32 | 否 | 每页数量（`all_users=true` 时生效，默认 20，最大 100） |

**响应**:

```json
{
  "items": [
    {
      "id": 1,
      "user_id": 1001,
      "tenant_id": 1,
      "device_info": "Chrome on macOS",
      "ip_address": "192.168.1.1",
      "user_agent": "Mozilla/5.0...",
      "status": 1,
      "last_active_at": "2026-11-27T10:00:00Z",
      "expires_at": "2026-12-04T08:00:00Z",
      "created_at": "2026-11-27T08:00:00Z",
      "username": "admin",
      "real_name": "系统管理员",
      "avatar": "",
      "primary_group_id": 10,
      "primary_group_name": "研发中心",
      "geo_city": "Hangzhou",
      "geo_country": "CN"
    }
  ],
  "total": 1
}
```

### 撤销会话

```http
POST /v1/auth/sessions/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "session_id": 1
}
```

**响应**: 空

## OAuth 2.0 / OIDC

OAuth 2.0 与 OIDC 协议端点由 Core 直接提供（Gateway 转发 `/oauth/*` 与 `/.well-known/*`），详细协议与第三方登录绑定请参见 [OAuth 流程 API](./oauth.md) 与 [OAuth 客户端管理 API](./oauth-client.md)。

| 端点 | 方法 | 说明 |
|------|------|------|
| `/oauth/authorize` | GET | 授权端点（支持 PKCE `S256`） |
| `/oauth/token` | POST | Token 端点（`authorization_code`、`refresh_token`、`client_credentials` 等） |
| `/oauth/introspect` | POST | Token 内省 |
| `/oauth/revoke` | POST | Token 撤销 |
| `/oauth/userinfo` | GET | OIDC UserInfo 端点 |
| `/.well-known/openid-configuration` | GET | OIDC Discovery 元数据 |
| `/.well-known/jwks.json` | GET | RS256 JWKS 公钥集 |

## 自助注册、邀请激活与密码找回

### 找回与重置密码

`POST /v1/auth/send-reset-code` 与 `POST /v1/auth/reset-password` 直接读取租户或平台默认 `email`/`sms` 配置并实例化 `pkg/message` 驱动发送 6 位验证码（Redis 存储 10 分钟有效期、60 秒发送冷却与每小时频控），校验通过并执行租户密码复杂度/历史策略后更新密码、清除锁定并吊销全部现有令牌与会话。

### 自助注册闭环

- `POST /v1/auth/send-register-code`：读取租户 `login.register_enable`（关闭则返回 `403 REGISTER_DISABLED`）、`login.captcha_enable`（开启时校验行为验证码），检查邮箱/手机号格式与同租户唯一性后发送 6 位注册验证码（10 分钟有效、60 秒冷却与每小时 5 次限流）。
- `POST /v1/auth/register`：校验验证码（最多 5 次尝试）、密码复杂度与可选用户名后创建启用态账号并标记 `email_verified` / `phone_verified`，同步分配租户 `login.role_id` 与 `login.group_ids`（及 OpenFGA 成员/角色/用户组关系），随即签发访问/刷新令牌及 `cool_idp_session` Cookie 完成自动登录。

### 邮箱邀请激活

- `GET /v1/auth/activate/info?token=...`：查询受邀激活链接状态，返回 `{username, real_name, masked_email, valid, expires_at}`（链接无效、过期或已激活返回 `valid: false`）。
- `POST /v1/auth/activate`：校验一次性激活令牌与租户密码策略，设置初始密码并将账号由 `status = 3` 置为 `1`（`email_verified = true`），消费令牌后立即签发登录令牌与 `cool_idp_session` Cookie。

> 已移除公开空存根接口 `POST /v1/auth/unlock-account`，锁屏解封统一使用管理接口 `POST /v1/account/unlock`。

## JWT Token 说明

### Token 结构

```json
{
  "uid": "123456789",
  "tid": "1",
  "is_super": true,
  "jti": "550e8400-e29b-41d4-a716-446655440000",
  "iat": 1709500800,
  "exp": 1709508000
}
```

### Claims 说明

| 字段 | 类型 | 说明 |
|------|------|------|
| `uid` | int64 | 用户 ID |
| `tid` | int64 | 租户 ID |
| `is_super` | bool | 是否平台超级用户 |
| `jti` | string | Token 唯一标识(UUID) |
| `iat` | int64 | 签发时间 |
| `exp` | int64 | 过期时间 |

### Token 存储方案

**Access Token**:
- 有效期: 12 小时
- 存储: 当前前端本地存储
- 用途: API 请求认证

**Refresh Token**:
- 有效期: 7 天
- 存储: 当前前端本地存储
- 用途: 刷新 Access Token

```typescript
// Access Token 通过 Authorization Bearer 发送；Refresh Token 只发送给刷新接口。
storage.set(ACCESS_TOKEN, accessToken, accessExpiresIn)
storage.set(REFRESH_TOKEN, refreshToken, refreshExpiresIn)
```

## 认证流程

### 密码登录流程

```
用户发起登录
→ 校验用户名/邮箱 + 密码
→ 查询 account 表
→ 校验密码哈希
→ 签发 JWT (Access Token + Refresh Token)
→ 创建登录会话
→ 返回用户上下文
```

### 第三方登录流程

```
用户发起登录
→ 重定向到第三方授权页面
→ 用户授权后回调
→ 获取 oauth_openid 和 unionid
→ 查询 oauth 表匹配 oauth_client + oauth_openid
→ 找到关联的 account
→ 签发 JWT
→ 返回用户上下文
```

### Token 刷新流程

```
前端检测到 Access Token 过期
→ 使用 Refresh Token 调用 /v1/auth/refresh
→ 后端验证 Refresh Token
→ 签发新的 Access Token
→ 轮换 Refresh Token
→ 返回新 Token 对
```

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `AUTH_FAILED` | 401 | 认证失败(用户名或密码错误) |
| `TOKEN_EXPIRED` | 401 | Token 已过期 |
| `TOKEN_INVALID` | 401 | Token 无效 |
| `ACCOUNT_DISABLED` | 403 | 账号已禁用 |
| `SESSION_REVOKED` | 401 | 会话已吊销 |
| `OAUTH_STATE_MISMATCH` | 400 | OAuth state 不匹配 |
| `SWITCH_TENANT_FORBIDDEN` | 403 | 非平台超级用户禁止切换租户 |
| `TENANT_NOT_FOUND` | 404 | 目标租户不存在 |
| `TENANT_DISABLED` | 403 | 目标租户未启用 |
| `EMAIL_NOT_CONFIGURED` / `SMS_NOT_CONFIGURED` | 400 | 当前租户/平台尚未配置有效的邮件或短信发送通道 |

## 安全建议

1. **密码安全**: 使用 bcrypt 哈希存储,不传输明文密码
2. **Token 安全**: 普通接口只发送 Access Token，Refresh Token 只用于刷新接口并执行轮换
3. **HTTPS**: 生产环境必须使用 HTTPS
4. **CORS**: 配置允许的域名,避免跨域风险
5. **速率限制**: 登录接口添加防暴力破解限制

---

**相关文档**:
- [Core 架构文档](../architecture.md)
- [Core 待办与未来规划](../todo.md)
- [账号管理 API](./account.md)
- [OAuth 流程 API](./oauth.md)

---

**更新时间**: 2026-11-27
