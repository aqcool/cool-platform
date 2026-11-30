# 认证 API

认证相关接口,包括登录、登出、会话管理、OAuth/OIDC/SAML 认证。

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
  "exists": true,
  "identity_type": "email",
  "risk_level": "RISK_LOW",
  "next_step": "STEP_PASSWORD",
  "masked_email": "t***r@example.com",
  "masked_mobile": "",
  "has_2fa": false,
  "is_trusted_device": false,
  "session_token": "login_flow_token",
  "required_code_types": []
}
```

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
  "access_token": "REPLACE_ME",
  "token_type": "Bearer",
  "expires_in": 3600,
  "refresh_token": "refresh_token_value",
  "session_id": 1
}
```

当 `status` 为 `continue` 时，前端应根据 `next_step` 继续补充验证码、密码或 2FA 信息后再次调用同一个 `POST /v1/auth/login` 接口。

### 登出

```http
POST /v1/auth/logout
Authorization: Bearer {token}
```

**响应**: 空

### 刷新 Token

```http
POST /v1/auth/refresh
Cookie: refresh_token={token}
```

**响应**:

```json
{
  "token": "REPLACE_ME",
  "refresh_token": "new_refresh_token"
}
```

## 会话管理

### 会话列表

```http
GET /v1/auth/sessions
Authorization: Bearer {token}
```

**响应**:

```json
{
  "sessions": [
    {
      "id": "session_id",
      "device": "Chrome on macOS",
      "ip": "192.168.1.1",
      "last_active": "2026-04-05T10:00:00Z",
      "created_at": "2026-04-05T08:00:00Z"
    }
  ]
}
```

### 吊销会话

```http
POST /v1/auth/revoke-session
Authorization: Bearer {token}

{
  "id": "session_id"
}
```

**响应**: 空

## OAuth 2.0 / OIDC

### 授权端点

```http
GET /oauth2/authorize
?response_type=code
&client_id={client_id}
&redirect_uri={redirect_uri}
&scope=openid profile email
&state={state}
&code_challenge={code_challenge}
&code_challenge_method=S256
```

### Token 端点

```http
POST /oauth2/token
Content-Type: application/x-www-form-urlencoded

grant_type=authorization_code
&code={authorization_code}
&client_id={client_id}
&code_verifier={code_verifier}
&redirect_uri={redirect_uri}
```

**响应**:

```json
{
  "access_token": "REPLACE_ME",
  "token_type": "Bearer",
  "expires_in": 7200,
  "refresh_token": "refresh_token_value",
  "id_token": "REPLACE_ME"
}
```

### OIDC Discovery

```http
GET /.well-known/openid-configuration
```

**响应**: OIDC 配置元数据

### JWKS 端点

```http
GET /oauth2/jwks
```

**响应**: JSON Web Key Set

### UserInfo 端点

```http
GET /oauth2/userinfo
Authorization: Bearer {access_token}
```

**响应**:

```json
{
  "sub": "123456789",
  "name": "管理员",
  "email": "admin@example.com",
  "picture": "https://example.com/avatar.png"
}
```

## SAML SSO

### SP 元数据

```http
GET /saml/metadata
```

**响应**: SAML Service Provider 元数据 XML

### 发起 SSO

```http
GET /saml/sso?provider={provider_id}
```

**响应**: 重定向到 IdP 登录页面

### ACS 响应处理

```http
POST /saml/acs
Content-Type: application/x-www-form-urlencoded

SAMLResponse={encoded_response}&RelayState={state}
```

**响应**: 重定向到应用首页(携带 JWT Token)

## 第三方登录

### 微信登录

```http
GET /v1/oauth/wechat/login?redirect_uri={redirect_uri}
```

**响应**: 重定向到微信授权页面

### 微信回调

```http
GET /v1/oauth/wechat/callback?code={code}&state={state}
```

**响应**: 重定向到应用(携带 JWT Token)

### 企业微信登录

```http
GET /v1/oauth/wecom/login?redirect_uri={redirect_uri}
```

### 钉钉登录

```http
GET /v1/oauth/dingtalk/login?redirect_uri={redirect_uri}
```

## JWT Token 说明

### Token 结构

```json
{
  "uid": "123456789",
  "tid": "1",
  "acc": "admin",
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
| `acc` | string | 权限标识(admin/user) |
| `jti` | string | Token 唯一标识(UUID) |
| `iat` | int64 | 签发时间 |
| `exp` | int64 | 过期时间 |

### Token 存储方案

**Access Token**:
- 有效期: 2 小时
- 存储: 前端内存(Pinia state)
- 用途: API 请求认证

**Refresh Token**:
- 有效期: 7 天
- 存储: HttpOnly Cookie
- 用途: 刷新 Access Token

```typescript
// 前端:存储在内存中
const authStore = useAuthStore()
authStore.setAccessToken(token)

// 请求时从内存读取
axios.interceptors.request.use(config => {
  const token = authStore.getAccessToken()
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})
```

```go
// 后端:设置 HttpOnly Cookie
func SetRefreshTokenCookie(w http.ResponseWriter, token string) {
    http.SetCookie(w, &http.Cookie{
        Name:     "refresh_token",
        Value:    token,
        Path:     "/",
        HttpOnly: true,
        Secure:   true,
        SameSite: http.SameSiteStrictMode,
        MaxAge:   7 * 24 * 3600, // 7 天
    })
}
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

## 安全建议

1. **密码安全**: 使用 bcrypt 哈希存储,不传输明文密码
2. **Token 安全**: Access Token 存内存,Refresh Token 使用 HttpOnly Cookie
3. **HTTPS**: 生产环境必须使用 HTTPS
4. **CORS**: 配置允许的域名,避免跨域风险
5. **速率限制**: 登录接口添加防暴力破解限制

---

**相关文档**:
- [认证架构设计](../system/authentication.md)
- [账号管理 API](./account.md)

---

**更新时间**: 2026-05-17 03:28:30
