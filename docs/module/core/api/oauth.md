# OAuth 流程 API

## 概述

OAuth 流程服务实现了标准的 OAuth 2.0 和 OIDC 协议，提供授权端点、Token 端点、Token 内省和吊销等功能。同时支持第三方社交账号登录。

## 接口列表

### OAuth 2.0 核心端点

#### 授权端点

```http
GET /oauth/authorize?response_type=code&client_id={client_id}&redirect_uri={redirect_uri}&scope={scope}&state={state}&code_challenge={code_challenge}&code_challenge_method=S256
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `response_type` | string | 是 | 响应类型，固定为 `code` |
| `client_id` | string | 是 | 客户端 ID |
| `redirect_uri` | string | 是 | 回调地址（必须在白名单中） |
| `scope` | string | 否 | 权限范围，空格分隔 |
| `state` | string | 推荐 | 状态参数（防 CSRF） |
| `nonce` | string | 否 | 授权码换票签发的 ID Token 原样携带此值 |
| `code_challenge` | string | 推荐 | PKCE code_challenge |
| `code_challenge_method` | string | 否 | PKCE 方法，固定为 `S256` |

浏览器请求采用标准 OIDC 302 重定向与 `cool_idp_session` HttpOnly 会话 Cookie 闭环：未登录时重定向至控制台 `/login?redirect=...`，首次需授权的第三方应用重定向至控制台 `/oauth/authorize` 授权确认页，已授权或第一方应用直接 302 回调并附带 `code` 与 `state`；携带 `Authorization: Bearer` 且非 HTML 请求的一等 SPA 仍可直接获取 JSON 响应（`code`/`state`/`redirect_url`）。若客户端启用 `require_mfa`，则强制校验会话已通过 TOTP 或 WebAuthN 等多因素认证。内置第一方公共客户端 `web-console`（回调 `/auth/console/callback`）与 `web-mindcore`（回调 `/auth/callback`）均使用精确登记的回调地址与 S256 PKCE，免授权确认页直接签发授权码，校验状态及 ID Token 后返回登录前页面。授权码换票和续期均使用 `POST /oauth/token`（同时兼容 `application/x-www-form-urlencoded`、HTTP Basic 与 `application/json`）并提供相同的 `client_id`。

OIDC Discovery（`/.well-known/openid-configuration`）完整暴露 `authorization_endpoint`、`token_endpoint`、`userinfo_endpoint`、`end_session_endpoint`、`revocation_endpoint`、`introspection_endpoint`、`jwks_uri`、`grant_types_supported` 与 `code_challenge_methods_supported`。`GET/POST /oauth/logout` 支持携带 `id_token_hint`、`client_id`、`post_logout_redirect_uri` 与 `state`：吊销当前 IdP 浏览器会话及目标客户端活跃令牌，清除 `cool_idp_session` Cookie，并严格校验 `post_logout_redirect_uri` 属于客户端已登记的 `post_logout_redirect_uris` 后执行 302 重定向。已移除未实现的 `POST /oauth/device_authorization` 存根端点。

---

#### Token 端点

```http
POST /oauth/token
Content-Type: application/x-www-form-urlencoded

grant_type=authorization_code&code=AUTH_CODE&client_id=client_abc123&client_secret=secret_xyz&redirect_uri=https://app.example.com/callback&code_verifier=CODE_VERIFIER
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `grant_type` | string | 是 | 授权类型：authorization_code/refresh_token |
| `code` | string | 条件 | 授权码（authorization_code 模式必填） |
| `client_id` | string | 是 | 客户端 ID |
| `client_secret` | string | 条件 | 客户端密钥（机密客户端必填） |
| `redirect_uri` | string | 条件 | 回调地址（authorization_code 模式必填） |
| `code_verifier` | string | 推荐 | PKCE code_verifier |
| `refresh_token` | string | 条件 | 刷新令牌（refresh_token 模式必填） |
| `scope` | string | 否 | 请求的权限范围 |

**响应**：

```json
{
  "access_token": "eyJhbGciOiJSUzI1NiIs...",
  "token_type": "Bearer",
  "expires_in": 43200,
  "refresh_token": "def50200...",
  "scope": "openid profile email"
}
```

---

#### Token 内省端点

```http
POST /oauth/introspect
Authorization: Basic {client_credentials}
Content-Type: application/x-www-form-urlencoded

token=ACCESS_TOKEN&token_type_hint=access_token
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `token` | string | 是 | 待检查的 Token |
| `token_type_hint` | string | 否 | Token 类型提示：access_token/refresh_token |

**响应**：

```json
{
  "active": true,
  "client_id": "client_abc123",
  "username": "user@example.com",
  "scope": "openid profile email",
  "token_type": "Bearer",
  "exp": 1709508000,
  "iat": 1709500800,
  "sub": "123456789",
  "user_id": 1,
  "tenant_id": 1,
  "is_super": false
}
```

---

#### Token 吊销端点

```http
POST /oauth/revoke
Authorization: Basic {client_credentials}
Content-Type: application/x-www-form-urlencoded

token=ACCESS_TOKEN&token_type_hint=access_token
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `token` | string | 是 | 待吊销的 Token |
| `token_type_hint` | string | 否 | Token 类型提示 |

**响应**：空（HTTP 200）

---

### 第三方登录

#### 列出登录提供商

```http
GET /v1/oauth/providers
```

**响应**：

```json
{
  "providers": [
    {
      "id": 1,
      "name": "wechat",
      "display_name": "微信",
      "enabled": true
    },
    {
      "id": 2,
      "name": "github",
      "display_name": "GitHub",
      "enabled": true
    }
  ]
}
```

---

#### 获取授权地址

```http
GET /v1/oauth/auth-url/{provider}?redirect_uri=https://app.example.com/callback
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `provider` | string | 是 | 提供商名称（路径参数） |
| `redirect_uri` | string | 是 | 回调地址 |

**响应**：

```json
{
  "auth_url": "https://github.com/login/oauth/authorize?client_id=...&redirect_uri=...&state=...",
  "state": "xyz123abc"
}
```

---

#### OAuth 登录

```http
POST /v1/oauth/login
Content-Type: application/json

{
  "provider": "github",
  "code": "auth_code_from_callback",
  "state": "xyz123abc",
  "redirect_uri": "https://app.example.com/callback"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `provider` | string | 是 | 提供商名称 |
| `code` | string | 是 | 授权码 |
| `state` | string | 是 | 状态参数 |
| `redirect_uri` | string | 是 | 回调地址 |

**响应**：

```json
{
  "bound": true,
  "created": false,
  "access_token": "eyJhbGciOiJSUzI1NiIs...",
  "refresh_token": "def50200...",
  "expires_in": 43200,
  "session_id": "session_abc123"
}
```

**说明**：
- `bound`: 是否已绑定现有账号
- `created`: 是否创建了新账号（当未绑定时可能自动创建）

---

### 账号绑定管理

#### 列出绑定关系

```http
GET /v1/oauth/bindings
Authorization: Bearer {token}
```

**响应**：

```json
{
  "providers": [
    {
      "id": 1,
      "name": "wechat",
      "display_name": "微信",
      "enabled": true
    },
    {
      "id": 2,
      "name": "github",
      "display_name": "GitHub",
      "enabled": true
    }
  ],
  "bindings": {
    "github": {
      "provider": "github",
      "nickname": "GitHubUser",
      "oauth_openid": "github_user_id",
      "created_at": "2026-06-09T10:00:00Z",
      "updated_at": "2026-06-09T10:00:00Z"
    }
  }
}
```

---

#### 绑定第三方账号

```http
POST /v1/oauth/bind
Authorization: Bearer {token}
Content-Type: application/json

{
  "provider": "wechat",
  "code": "auth_code",
  "state": "xyz123",
  "redirect_uri": "https://app.example.com/callback"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `provider` | string | 是 | 提供商名称 |
| `code` | string | 是 | 授权码 |
| `state` | string | 是 | 状态参数 |
| `redirect_uri` | string | 是 | 回调地址 |

**响应**：

```json
{
  "bound": true,
  "message": "绑定成功"
}
```

---

#### 解绑第三方账号

```http
DELETE /v1/oauth/bindings/{provider}
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `provider` | string | 是 | 提供商名称（路径参数） |

**响应**：空

---

## 授权同意与已授权应用管理接口

### 用户端（登录态可访问）

| 接口 | 方法 | 说明 |
|------|------|------|
| `/v1/oauth/authorize/preview` | POST | 校验 OAuth 授权参数，检查是否已记住授权，并返回一次性 `request_token` 与应用信息 |
| `/v1/oauth/authorize/decision` | POST | 提交授权同意/拒绝决策，记录 `oauth_consent` 并返回含 `code`/`error` 与 `state` 的 `redirect_url` |
| `/v1/oauth/authorizations` | GET | 列出当前用户在当前租户下已授权的应用列表 |
| `/v1/oauth/authorizations/revoke` | POST | 撤销当前用户对指定 `client_id` 的授权并吊销关联令牌 |

### 管理端（需授权与租户上下文）

| 接口 | 方法 | 说明 |
|------|------|------|
| `/v1/oauth-client/authorizations` | GET | 按 `client_id` 列出该客户端下的授权用户列表 |
| `/v1/oauth-client/revoke-authorization` | POST | 按 `client_id` 与 `user_id` 撤销指定用户授权并吊销关联令牌 |

---

## 第三方身份源管理接口（需授权与租户上下文）

| 接口 | 方法 | 说明 |
|------|------|------|
| `/v1/oauth-provider/list` | GET | 列出当前租户的全部第三方身份源配置（含启用与禁用，不返回明文 `client_secret`） |
| `/v1/oauth-provider/detail` | GET | 按 `id` 获取第三方身份源详情 |
| `/v1/oauth-provider/create` | POST | 在当前租户下创建第三方身份源配置 |
| `/v1/oauth-provider/update` | POST | 更新第三方身份源配置（`client_secret` 留空表示保留原密钥） |
| `/v1/oauth-provider/delete` | POST | 删除第三方身份源配置 |
| `/v1/oauth-provider/test` | POST | 校验第三方身份源配置并生成授权链接（携带 `code` 时可进一步验证换取用户信息） |

---

## 数据结构

### OAuthProvider

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int32 | 提供商 ID |
| `name` | string | 提供商名称 |
| `display_name` | string | 显示名称 |
| `enabled` | bool | 是否启用 |

### OAuthBinding

| 字段 | 类型 | 说明 |
|------|------|------|
| `provider` | string | 提供商名称 |
| `nickname` | string | 第三方账号昵称 |
| `oauth_openid` | string | 第三方用户 ID |
| `created_at` | timestamp | 绑定时间 |
| `updated_at` | timestamp | 更新时间 |

### TokenResponse

| 字段 | 类型 | 说明 |
|------|------|------|
| `access_token` | string | 访问令牌 |
| `token_type` | string | 令牌类型，固定为 `Bearer` |
| `expires_in` | int64 | 过期时间（秒） |
| `refresh_token` | string | 刷新令牌 |
| `scope` | string | 权限范围 |
| `id_token` | string | 授权码包含 `openid` scope 时返回，客户端使用发现文档中的 JWKS 验签。个人资料、邮箱和手机号分别由 `profile`、`email` 和 `phone` scope 决定 |

---

## 支持的 OAuth 提供商

| 提供商 | 类型 (`provider_type`) | 说明 |
|--------|------------------------|------|
| 钉钉 | `dingtalk` | 钉钉 OAuth 2.0 登录（`extra_config.login_mode` 默认 `h5_app`，企业内部 H5 微应用） |
| 企业微信 | `wecom` | 企业微信 OAuth 登录（需在 `extra_config` 配置 `agent_id`，`login_mode` 默认 `self_built` 表示自建应用扫码） |
| 飞书 | `feishu` | 飞书 OIDC 登录 |
| 微信 | `wechat` | 支持通过 `extra_config.login_mode` 指定登录模式：`pc_qr`（默认，PC 微信扫码）、`mp_oauth`（公众号网页授权，可选 `scope`）、`miniprogram`（微信小程序 `jscode2session`） |
| QQ | `qq` | QQ 互联 OAuth 2.0 登录（`extra_config.login_mode` 默认 `web`，Web 端授权登录） |
| GitHub | `github` | GitHub OAuth 2.0 登录（`extra_config.login_mode` 默认 `web`，Web 端授权登录；默认 scope `read:user user:email`） |
| Google | `google` | Google OAuth 2.0 登录（默认 scope `openid profile email`） |
| Gitee | `gitee` | Gitee 码云 OAuth 2.0 登录（默认 scope `user_info emails`） |
| GitLab | `gitlab` | GitLab OAuth 2.0 登录（支持 `extra_config.base_url` 配置私有部署地址） |
| Microsoft Entra ID | `microsoft` | 微软身份平台登录（支持 `extra_config.tenant` 指定租户，默认 `common`） |
| 自定义 OAuth 2.0 | `oauth2` | 标准 OAuth 2.0 授权码模式（需在 `extra_config` 配置 `auth_url`、`token_url`、`userinfo_url`，可选 `scope`） |
| 自定义 OIDC | `oidc` | 标准 OIDC 授权码模式（需在 `extra_config` 配置 `auth_url`、`token_url`、`userinfo_url`，默认 scope `openid profile email`） |

---

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `INVALID_REQUEST` | 400 | 请求参数错误 |
| `INVALID_CLIENT` | 401 | 客户端认证失败 |
| `INVALID_GRANT` | 400 | 授权码或刷新令牌无效 |
| `UNAUTHORIZED_CLIENT` | 400 | 客户端无权限 |
| `UNSUPPORTED_GRANT_TYPE` | 400 | 不支持的授权类型 |
| `INVALID_SCOPE` | 400 | 无效的权限范围 |
| `ACCESS_DENIED` | 403 | 用户拒绝授权 |
| `SERVER_ERROR` | 500 | 服务器内部错误 |
| `OAUTH_PROVIDER_NOT_FOUND` | 404 | OAuth 提供商不存在 |
| `OAUTH_PROVIDER_CONFIG_INVALID` | 400 | 提供商配置无效 |
| `OAUTH_STATE_MISMATCH` | 400 | State 参数不匹配 |

---

## 授权流程示例

### Authorization Code + PKCE 流程

```
1. 生成 PKCE 参数
   code_verifier = random_string(128)
   code_challenge = base64url(SHA256(code_verifier))

2. 引导用户到授权端点
   GET /oauth/authorize?response_type=code&client_id=CLIENT_ID
       &redirect_uri=REDIRECT_URI&scope=openid profile
       &state=STATE&code_challenge=CODE_CHALLENGE
       &code_challenge_method=S256

3. 用户授权后，获取授权码
   重定向到：REDIRECT_URI?code=AUTH_CODE&state=STATE

4. 用授权码换取 Token
   POST /oauth/token
   grant_type=authorization_code&code=AUTH_CODE
   &client_id=CLIENT_ID&redirect_uri=REDIRECT_URI
   &code_verifier=CODE_VERIFIER

5. 获取到 Access Token 和 Refresh Token
```

---

**相关文档**：
- [OAuth 客户端管理 API](./oauth-client.md)
- [认证 API](./auth.md)
- [OIDC Discovery](https://openid.net/specs/openid-connect-discovery-1_0.html)
- [PKCE RFC 7636](https://tools.ietf.org/html/rfc7636)

---

**更新时间**: 2026-06-09
