# OAuth 客户端管理 API

## 概述

OAuth 客户端管理服务提供 OAuth 2.0 客户端应用的注册、管理和密钥轮换功能。支持多种授权类型和权限范围配置。

> **严格租户隔离约束**：OAuth 客户端严格按可信身份上下文（`claims.TenantID`）隔离。创建与列表查询始终使用当前令牌中的 `TenantID`（不信任客户端传入的 `tenant_id`）；详情、更新、删除与密钥重新生成在 Biz 与 Data 双层校验租户归属，非平台超管严禁访问或修改其他租户的客户端（返回 `403` / `404`）。

平台预置的第一方公共客户端 `web-console`（平台控制台）与 `web-mindcore`（MindCore 智能中枢）由种子脚本初始化在平台域（`tenant_id = 0`）。平台超级管理员可在接入管理列表查看它们。其回调地址由部署种子配置，客户端修改、删除和重置密钥接口对这些应用返回 403。

## 接口列表

### 创建 OAuth 客户端

```http
POST /v1/oauth-client/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "name": "移动应用",
  "redirect_uris": ["https://app.example.com/callback"],
  "grant_types": ["authorization_code", "refresh_token"],
  "scopes": ["openid", "profile", "email"],
  "is_confidential": true,
  "token_lifetime": 43200,
  "refresh_token_lifetime": 604800,
  "description": "iOS/Android 移动应用",
  "logo_url": "https://example.com/logo.png",
  "homepage_url": "https://app.example.com"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `tenant_id` | int64 | 否 | 兼容字段；服务端强制以当前认证身份的 `TenantID` 为准 |
| `name` | string | 是 | 应用名称 |
| `redirect_uris` | string[] | 否 | 回调地址白名单（创建时可留空，后续可在详情页配置；机器对机器应用无需配置） |
| `grant_types` | string[] | 否 | 授权类型列表 |
| `scopes` | string[] | 否 | 允许的权限范围 |
| `is_confidential` | bool | 否 | 是否机密客户端 |
| `is_third_party` | bool | 否 | 是否第三方应用，默认 `false` |
| `token_lifetime` | int32 | 否 | Token 有效期（秒），默认 43200（12 小时） |
| `refresh_token_lifetime` | int32 | 否 | Refresh Token 有效期（秒），默认 604800 |
| `description` | string | 否 | 应用描述 |
| `logo_url` | string | 否 | 应用 Logo URL |
| `homepage_url` | string | 否 | 应用主页 |

**响应**：

```json
{
  "client": {
    "id": 1,
    "tenant_id": 1,
    "client_id": "client_abc123",
    "name": "移动应用",
    "redirect_uris": ["https://app.example.com/callback"],
    "grant_types": ["authorization_code", "refresh_token"],
    "scopes": ["openid", "profile", "email"],
    "is_confidential": true,
    "is_third_party": false,
    "token_lifetime": 43200,
    "refresh_token_lifetime": 604800,
    "description": "iOS/Android 移动应用",
    "status": 1,
    "created_at": "2026-06-09T10:00:00Z",
    "updated_at": "2026-06-09T10:00:00Z"
  },
  "client_secret": "secret_xyz789abc"
}
```

**注意**：`client_secret` 仅在创建时返回一次，之后无法再次获取。

---

### 获取 OAuth 客户端详情

```http
GET /v1/oauth-client/detail?id=1
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 客户端 ID |

**响应**：返回 OAuthClient 对象（不含 client_secret）

---

### 列出 OAuth 客户端

```http
GET /v1/oauth-client/list?page=1&page_size=20
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| `tenant_id` | int64 | 兼容字段；服务端强制按当前认证身份的 `TenantID` 过滤 |
| `page` | int32 | 页码，默认 1 |
| `page_size` | int32 | 每页数量，默认 20 |
| `is_third_party` | bool | 可选，按我的应用（`false`）或第三方应用（`true`）筛选 |

**响应**：

```json
{
  "items": [
    {
      "id": 1,
      "tenant_id": 1,
      "client_id": "client_abc123",
      "name": "移动应用",
      "redirect_uris": ["https://app.example.com/callback"],
      "grant_types": ["authorization_code"],
      "scopes": ["openid", "profile"],
      "is_confidential": true,
      "status": 1,
      "created_at": "2026-06-09T10:00:00Z"
    }
  ],
  "total": 10
}
```

---

### 更新 OAuth 客户端

```http
POST /v1/oauth-client/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "name": "更新后的名称",
  "redirect_uris": ["https://new.example.com/callback"],
  "scopes": ["openid", "profile", "email"],
  "status": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 客户端 ID |
| `name` | string | 否 | 应用名称 |
| `redirect_uris` | string[] | 否 | 回调地址白名单 |
| `grant_types` | string[] | 否 | 授权类型列表 |
| `scopes` | string[] | 否 | 允许的权限范围 |
| `token_lifetime` | int32 | 否 | Token 有效期（秒） |
| `refresh_token_lifetime` | int32 | 否 | Refresh Token 有效期（秒） |
| `description` | string | 否 | 应用描述 |
| `logo_url` | string | 否 | 应用 Logo URL |
| `homepage_url` | string | 否 | 应用主页 |
| `status` | int32 | 否 | 状态：1 启用，2 禁用 |
| `require_pkce` | bool | 否 | 是否强制 PKCE（S256） |
| `cors_origins` | string[] | 否 | 允许的 CORS 来源白名单 |
| `id_token_lifetime` | int32 | 否 | ID Token 有效期（秒） |
| `require_mfa` | bool | 否 | 是否强制要求 MFA（开启后非第一方客户端在授权前校验会话已完成多因素认证） |
| `allowed_audiences` | string[] | 否 | 允许的受众（Audience）列表 |
| `post_logout_redirect_uris` | string[] | 否 | 退出登录后重定向 URI 白名单 |
| `custom_data` | string | 否 | 应用自定义扩展元数据（合法 JSON 对象字符串） |
| `access_policy` | string | 否 | 应用级访问授权策略（合法 JSON 对象，`mode` 为 `allow_all` 或 `restricted`） |
| `update_redirect_uris` / `update_cors_origins` / `update_post_logout_redirect_uris` / `update_allowed_audiences` / `update_homepage_url` / `update_description` | bool | 否 | 显式清空或替换对应列表/可清空字符串字段的标记 |

**响应**：返回更新后的 OAuthClient 对象

---

### 删除 OAuth 客户端

```http
POST /v1/oauth-client/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 客户端 ID |

**响应**：空

---

### 重新生成客户端密钥

```http
POST /v1/oauth-client/regenerate-secret
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 客户端 ID |

**响应**：

```json
{
  "client_secret": "new_secret_abc123xyz"
}
```

**注意**：新的 client_secret 仅在此响应中返回一次。

---

## 数据结构

### OAuthClient

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 客户端 ID |
| `tenant_id` | int64 | 租户 ID |
| `client_id` | string | 客户端标识（唯一） |
| `client_secret` | string | 客户端密钥（仅创建时返回） |
| `name` | string | 应用名称 |
| `redirect_uris` | string[] | 回调地址白名单 |
| `grant_types` | string[] | 授权类型列表 |
| `scopes` | string[] | 允许的权限范围 |
| `is_confidential` | bool | 是否机密客户端 |
| `token_lifetime` | int32 | Token 有效期（秒） |
| `refresh_token_lifetime` | int32 | Refresh Token 有效期（秒） |
| `id_token_lifetime` | int32 | ID Token 有效期（秒） |
| `require_pkce` | bool | 是否强制 PKCE（S256） |
| `cors_origins` | string[] | 允许的 CORS 来源 |
| `require_mfa` | bool | 是否要求 MFA |
| `allowed_audiences` | string[] | 允许的受众列表 |
| `post_logout_redirect_uris` | string[] | 登出后回调地址白名单 |
| `custom_data` | string | 应用自定义扩展数据（JSON 对象） |
| `access_policy` | string | 应用级访问授权策略（JSON 对象） |
| `description` | string | 应用描述 |
| `logo_url` | string | 应用 Logo URL |
| `homepage_url` | string | 应用主页 |
| `status` | int32 | 状态：1 启用，2 禁用 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

---

## 授权类型

| 类型 | 说明 |
|------|------|
| `authorization_code` | 授权码模式（推荐，支持 PKCE S256） |
| `client_credentials` | 客户端凭证模式（M2M） |
| `refresh_token` | 刷新 Token（令牌族轮换） |

---

## 权限范围

| 范围 | 说明 |
|------|------|
| `openid` | OIDC 认证 |
| `profile` | 用户基本信息 |
| `email` | 用户邮箱 |
| `phone` | 用户手机号 |
| `address` | 用户地址 |
| `offline_access` | 离线访问（获取 Refresh Token） |

---

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `BAD_REQUEST` | 400 | 参数错误或 redirect_uri 格式无效 |
| `UNAUTHORIZED` | 401 | 未认证 |
| `FORBIDDEN` | 403 | 权限不足 |
| `NOT_FOUND` | 404 | 客户端不存在 |
| `ALREADY_EXISTS` | 409 | 客户端名称已存在 |
| `INVALID_GRANT_TYPE` | 400 | 不支持的授权类型 |
| `INVALID_SCOPE` | 400 | 无效的权限范围 |

---

## 使用示例

### OAuth 2.0 授权流程

1. **引导用户到授权端点**：

```http
GET /oauth/authorize?response_type=code&client_id=client_abc123&redirect_uri=https://app.example.com/callback&scope=openid profile&state=xyz
```

2. **用户授权后，获取授权码**：

```http
POST /oauth/token
Content-Type: application/x-www-form-urlencoded

grant_type=authorization_code&code=AUTH_CODE&client_id=client_abc123&client_secret=secret_xyz789abc&redirect_uri=https://app.example.com/callback
```

---

**相关文档**：
- [OAuth 流程 API](./oauth.md)
- [认证 API](./auth.md)

---

**更新时间**: 2026-11-27
