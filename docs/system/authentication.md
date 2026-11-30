# 认证系统

Cool-Platform 支持多种认证方式,包括密码登录、OAuth 2.0、OIDC、SAML SSO 和 API Key,满足不同场景的认证需求。

## 认证架构

```
┌─────────────────────────────────────────────────────────────┐
│                      认证层                                  │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  密码登录          OAuth 2.0/OIDC     SAML SSO     API Key │
│  (内部用户)        (第三方应用)        (企业SSO)    (API调用)│
│       │                  │                 │            │   │
│       └──────────────────┴─────────────────┴────────────┘   │
│                              │                              │
│                              ▼                              │
│                      Token 签发                              │
│       Access Token (JWT)  |  Refresh Token  |  ID Token     │
│                              │                              │
│                              ▼                              │
│                      权限验证                                │
│       租户隔离  |  Scope  |  OpenFGA 细粒度权限              │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

## 认证方式对比

| 认证方式 | 使用场景 | Token 类型 | 安全等级 |
|----------|----------|-----------|----------|
| **密码登录** | Cool-Platform 自有用户 | Access + Refresh | 高 |
| **OAuth 2.0** | 第三方应用接入 | Access + Refresh | 高 |
| **OIDC** | 内部系统集成 | ID Token + Access | 高 |
| **API Key** | API 调用、服务间通信 | API Key + Secret | 中 |
| **SAML 2.0** | 企业 SSO | SAML Assertion → JWT | 高 |

## 密码登录

### 登录流程

```
用户发起登录
→ 识别租户(域名/Header/JWT)
→ 校验用户名/邮箱 + 密码
→ 查询 account 表
→ 校验密码哈希(bcrypt)
→ 检查账号状态
→ 签发 JWT (Access Token + Refresh Token)
→ 创建登录会话
→ 返回用户上下文
```

### Token 设计

**Access Token**:
- 类型: JWT
- 有效期: 2 小时
- 存储: 前端内存(Pinia state)
- 用途: API 请求认证

**Refresh Token**:
- 类型: JWT
- 有效期: 7 天
- 存储: HttpOnly Cookie
- 用途: 刷新 Access Token

**JWT Claims**:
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

### Token 刷新流程

```
前端检测到 Access Token 过期
→ 使用 Refresh Token 调用 /v1/auth/refresh
→ 后端验证 Refresh Token
→ 检查是否被吊销
→ 签发新的 Access Token
→ 轮换 Refresh Token(可选)
→ 返回新 Token 对
```

### 会话管理

```go
type LoginSession struct {
    ID         string
    UserID     int64
    TenantID   int64
    Device     string  // 设备信息
    IP         string
    UserAgent  string
    LastActive time.Time
    ExpiresAt  time.Time
}

// 创建会话
func (uc *AuthUsecase) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
    // 1. 验证凭证
    account, err := uc.verifyCredentials(ctx, req)
    
    // 2. 签发 Token
    accessToken, refreshToken := uc.tokenService.IssueTokens(account)
    
    // 3. 创建会话
    session := &biz.LoginSession{
        UserID:   account.ID,
        TenantID: account.TenantID,
        Device:   req.Device,
        IP:       GetClientIP(ctx),
    }
    uc.sessionRepo.Create(ctx, session)
    
    return &LoginResponse{
        Account:      account,
        Token:        accessToken,
        RefreshToken: refreshToken,
    }, nil
}

// 登出
func (uc *AuthUsecase) Logout(ctx context.Context, sessionID string) error {
    // 1. 吊销会话
    uc.sessionRepo.Revoke(ctx, sessionID)
    
    // 2. Token 加入黑名单(可选)
    uc.tokenService.Blacklist(ctx, accessToken)
    
    return nil
}
```

## OAuth 2.0 授权服务器

### 支持的授权类型

| 授权类型 | 用途 | 安全等级 |
|----------|------|----------|
| `authorization_code` | Web 应用 | 高 |
| `authorization_code` + PKCE | 移动应用、SPA | 高 |
| `client_credentials` | 服务间调用 | 中 |
| `refresh_token` | Token 刷新 | - |

### OAuth 客户端管理

**oauth_client 表**:

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 主键 |
| `tenant_id` | int64 | 所属租户 |
| `client_id` | string | 客户端标识 |
| `client_secret` | string | 客户端密钥 |
| `name` | string | 应用名称 |
| `redirect_uris` | []string | 回调地址白名单 |
| `grant_types` | []string | 授权类型 |
| `scopes` | []string | 允许的权限范围 |
| `is_confidential` | bool | 是否机密客户端 |

### 授权码流程

```
1. 客户端重定向用户到授权端点
   GET /oauth2/authorize
   ?response_type=code
   &client_id={client_id}
   &redirect_uri={redirect_uri}
   &scope=openid profile email
   &state={state}
   &code_challenge={code_challenge}
   &code_challenge_method=S256

2. 用户登录并授权

3. 授权服务器重定向到回调地址
   {redirect_uri}?code={authorization_code}&state={state}

4. 客户端用授权码换取 Token
   POST /oauth2/token
   grant_type=authorization_code
   &code={code}
   &client_id={client_id}
   &code_verifier={code_verifier}
   &redirect_uri={redirect_uri}

5. 返回 Token
   {
     "access_token": "eyJhbGci...",
     "token_type": "Bearer",
     "expires_in": 7200,
     "refresh_token": "dGhpcy...",
     "id_token": "eyJhbGci..."
   }
```

## OIDC (OpenID Connect)

### OIDC 端点

| 端点 | 路径 | 说明 |
|------|------|------|
| Discovery | `/.well-known/openid-configuration` | OIDC 配置元数据 |
| Authorization | `/oauth2/authorize` | 授权端点 |
| Token | `/oauth2/token` | Token 端点 |
| UserInfo | `/oauth2/userinfo` | 用户信息端点 |
| JWKS | `/oauth2/jwks` | JSON Web Key Set |
| Revocation | `/oauth2/revoke` | Token 吊销端点 |

### ID Token

```json
{
  "iss": "https://auth.cool-platform.com",
  "sub": "123456789",
  "aud": "client_id",
  "exp": 1709508000,
  "iat": 1709500800,
  "name": "管理员",
  "email": "admin@example.com",
  "picture": "https://example.com/avatar.png"
}
```

### Discovery 文档

```json
{
  "issuer": "https://auth.cool-platform.com",
  "authorization_endpoint": "https://auth.cool-platform.com/oauth2/authorize",
  "token_endpoint": "https://auth.cool-platform.com/oauth2/token",
  "userinfo_endpoint": "https://auth.cool-platform.com/oauth2/userinfo",
  "jwks_uri": "https://auth.cool-platform.com/oauth2/jwks",
  "response_types_supported": ["code", "id_token"],
  "grant_types_supported": ["authorization_code", "refresh_token"],
  "subject_types_supported": ["public"],
  "id_token_signing_alg_values_supported": ["RS256"]
}
```

## SAML SSO

### SAML 架构

```
┌──────────────┐         ┌──────────────┐         ┌──────────────┐
│   用户浏览器   │         │  SP (本系统)  │         │  IdP (企业)   │
└──────┬───────┘         └──────┬───────┘         └──────┬───────┘
       │                        │                        │
       │  1. 访问应用            │                        │
       ├───────────────────────►│                        │
       │                        │                        │
       │  2. 302 重定向到 IdP   │                        │
       │◄───────────────────────┤                        │
       │                        │                        │
       │  3. SAML AuthnRequest  │                        │
       ├────────────────────────────────────────────────►│
       │                        │                        │
       │                        │  4. 用户认证            │
       │                        │◄───────────────────────┤
       │                        │                        │
       │  5. SAML Response (POST)                        │
       ├────────────────────────────────────────────────►│
       │                        │                        │
       │  6. ACS 处理            │                        │
       ├───────────────────────►│                        │
       │                        │                        │
       │  7. 签发 JWT, 重定向    │                        │
       │◄───────────────────────┤                        │
       │                        │                        │
```

### SAML 流程

1. **SP 元数据**: `/saml/metadata`
   - 提供 Service Provider 元数据 XML
   - IdP 用于配置信任关系

2. **发起 SSO**: `/saml/sso?provider={provider_id}`
   - 生成 SAML AuthnRequest
   - 重定向到 IdP 登录页面

3. **ACS 响应**: `/saml/acs`
   - 接收 IdP 的 SAML Response
   - 验证签名和断言
   - 查找或创建用户
   - 签发 JWT
   - 重定向到应用

### SAML Provider 管理

```go
type SAMLProvider struct {
    ID          int64
    TenantID    int64
    Name        string
    EntityID    string  // IdP Entity ID
    SSOURL      string  // IdP SSO URL
    Certificate string  // IdP 证书
    Metadata    string  // IdP 元数据 XML
}
```

### SAML 用户绑定

```go
type SAMLBinding struct {
    ID         int64
    TenantID   int64
    AccountID  int64
    ProviderID int64
    NameID     string  // SAML NameID
}

// SSO 登录后绑定用户
func (uc *SAMLUsecase) HandleACS(ctx context.Context, samlResponse string) (*LoginResponse, error) {
    // 1. 解析并验证 SAML Response
    assertion, err := uc.samlService.ValidateAssertion(samlResponse)
    
    // 2. 查找绑定
    binding, err := uc.bindingRepo.FindByProviderAndNameID(
        ctx, assertion.ProviderID, assertion.NameID)
    
    if err != nil {
        // 3. 未绑定: 自动创建或要求绑定
        account, err = uc.createAccountFromAssertion(ctx, assertion)
    } else {
        // 4. 已绑定: 获取账号
        account, err = uc.accountRepo.GetByID(ctx, binding.AccountID)
    }
    
    // 5. 签发 JWT
    token, _ := uc.tokenService.IssueTokens(account)
    
    return &LoginResponse{Account: account, Token: token}, nil
}
```

## API Key 认证

### API Key 结构

```json
{
  "id": "1",
  "name": "生产环境密钥",
  "key": "sk_live_xxxxxxxx",
  "secret": "xxxxxxxxxxxxxxxx",
  "expires_at": "2027-01-01T00:00:00Z",
  "status": 1
}
```

### 使用方式

```http
GET /v1/accounts
Authorization: ApiKey sk_live_xxxxxxxx:xxxxxxxxxxxxxxxx
```

### 验证流程

```go
func APIKeyMiddleware() middleware.Middleware {
    return func(handler middleware.Handler) middleware.Handler {
        return func(ctx context.Context, req interface{}) (interface{}, error) {
            // 1. 提取 API Key
            authHeader := GetAuthHeader(ctx)
            key, secret := parseAPIKey(authHeader)
            
            // 2. 查询 API Key
            apiKey, err := apiKeyRepo.FindByKey(ctx, key)
            
            // 3. 验证 Secret
            if !bcrypt.CompareHashAndPassword(apiKey.Secret, []byte(secret)) {
                return nil, errors.Unauthorized("INVALID_API_KEY", "API Key 无效")
            }
            
            // 4. 检查过期
            if apiKey.ExpiresAt.Before(time.Now()) {
                return nil, errors.Unauthorized("API_KEY_EXPIRED", "API Key 已过期")
            }
            
            // 5. 注入上下文
            ctx = auth.NewContext(ctx, &auth.Claims{
                UserID:   apiKey.UserID,
                TenantID: apiKey.TenantID,
            })
            
            return handler(ctx, req)
        }
    }
}
```

## 安全策略

### 1. 密码安全

- 使用 bcrypt 哈希存储密码
- 密码强度校验
- 登录失败次数限制(防暴力破解)

### 2. Token 安全

- Access Token 短期有效(2小时)
- Refresh Token HttpOnly Cookie
- Token 吊销机制(黑名单)
- JWT 签名验证

### 3. 会话安全

- 会话超时自动失效
- 并发会话数限制
- 异地登录检测(可选)

### 4. 传输安全

- 生产环境强制 HTTPS
- HSTS Header
- Secure Cookie

### 5. CORS 配置

```go
// 允许的域名白名单
corsConfig := cors.Config{
    AllowOrigins: []string{
        "https://app.cool-platform.com",
        "https://admin.cool-platform.com",
    },
    AllowMethods: []string{"GET", "POST", "PUT", "DELETE"},
    AllowHeaders: []string{"Authorization", "Content-Type"},
}
```

## 第三方登录

### 支持的第三方平台

- **微信**: 微信公众号/小程序登录
- **企业微信**: 企业内部应用登录
- **钉钉**: 钉钉企业应用登录

### OAuth 绑定流程

```
1. 用户点击第三方登录
   ↓
2. 重定向到第三方授权页面
   ↓
3. 用户授权后回调
   ↓
4. 获取 access_token 和 openid
   ↓
5. 查询 oauth 表匹配 (oauth_client + oauth_openid)
   ↓
6a. 已绑定: 直接登录
6b. 未绑定: 要求绑定已有账号或创建新账号
   ↓
7. 签发 JWT
```

## 相关文档

- [认证 API](../module/core/api/auth.md)
- [权限系统](./permissions.md)
- [多租户架构](./multi-tenant.md)
- [微服务架构](./microservices.md)

---

**更新时间**: 2026-05-17 03:18:00
