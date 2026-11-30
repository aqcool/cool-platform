# OAuth 客户端管理 API

## 概述

OAuth 客户端管理服务提供 OAuth 2.0 客户端应用的注册、管理和密钥轮换功能。支持多种授权类型和权限范围配置。

## 接口列表

### 创建 OAuth 客户端

```http
POST /v1/oauth/clients
Authorization: Bearer {token}
Content-Type: application/json

{
  "tenant_id": 1,
  "name": "移动应用",
  "redirect_uris": ["https://app.example.com/callback"],
  "grant_types": ["authorization_code", "refresh_token"],
  "scopes": ["openid", "profile", "email"],
  "is_confidential": true,
  "token_lifetime": 7200,
  "refresh_token_lifetime": 604800,
  "description": "iOS/Android 移动应用",
  "logo_url": "https://example.com/logo.png",
  "homepage_url": "https://app.example.com"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `tenant_id` | int64 | 是 | 租户 ID |
| `name` | string | 是 | 应用名称 |
| `redirect_uris` | string[] | 是 | 回调地址白名单 |
| `grant_types` | string[] | 否 | 授权类型列表 |
| `scopes` | string[] | 否 | 允许的权限范围 |
| `is_confidential` | bool | 否 | 是否机密客户端 |
| `token_lifetime` | int32 | 否 | Token 有效期（秒），默认 7200 |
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
    "token_lifetime": 7200,
    "refresh_token_lifetime": 604800,
    "description": "iOS/Android 移动应用",
    "status": 1,
    "created_at": "2026-06-09T10:00:00Z",
    "updated_at": "2026-06-09T10:00:00Z"
  },
  "client_secret": "REPLACE_ME"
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
GET /v1/oauth-client/list?tenant_id=1&page=1&page_size=20
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| `tenant_id` | int64 | 租户 ID（必填） |
| `page` | int32 | 页码，默认 1 |
| `page_size` | int32 | 每页数量，默认 20 |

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
| `authorization_code` | 授权码模式（推荐） |
| `implicit` | 隐式授权模式 |
| `password` | 密码凭证模式 |
| `client_credentials` | 客户端凭证模式 |
| `refresh_token` | 刷新 Token |
| `device_code` | 设备码模式 |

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

grant_type=authorization_code&code=AUTH_CODE&client_id=client_abc123&client_secret=REPLACE_ME&redirect_uri=https://app.example.com/callback
```

---

**相关文档**：
- [OAuth 流程 API](./oauth.md)
- [认证 API](./auth.md)

---

**更新时间**: 2026-06-09
