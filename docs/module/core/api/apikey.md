# API 密钥管理 API

## 概述

API 密钥管理服务提供租户级别的 API 密钥创建、管理、验证功能。支持权限范围控制、速率限制、IP 白名单等安全特性。

## 接口列表

### 创建 API 密钥

```http
POST /v1/apikey/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "tenant_id": 1,
  "name": "生产环境密钥",
  "scopes": ["read:users", "write:users"],
  "rate_limit": 1000,
  "allowed_ips": ["192.168.1.0/24", "10.0.0.1"],
  "allowed_origins": ["https://example.com"],
  "expires_at": "2026-12-31T23:59:59Z"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `tenant_id` | int64 | 是 | 租户 ID |
| `name` | string | 是 | 密钥名称 |
| `scopes` | string[] | 否 | 权限范围列表 |
| `rate_limit` | int32 | 否 | 速率限制（次/分钟），默认 100 |
| `allowed_ips` | string[] | 否 | IP 白名单列表 |
| `allowed_origins` | string[] | 否 | 来源白名单列表 |
| `expires_at` | timestamp | 否 | 过期时间 |

**响应**：

```json
{
  "api_key": {
    "id": 1,
    "tenant_id": 1,
    "name": "生产环境密钥",
    "key": "REPLACE_ME",
    "scopes": ["read:users", "write:users"],
    "rate_limit": 1000,
    "allowed_ips": ["192.168.1.0/24", "10.0.0.1"],
    "allowed_origins": ["https://example.com"],
    "last_used_at": null,
    "expires_at": "2026-12-31T23:59:59Z",
    "status": 1,
    "created_at": "2026-06-09T10:00:00Z",
    "updated_at": "2026-06-09T10:00:00Z"
  },
  "secret": "REPLACE_ME"
}
```

**注意**：`secret` 仅在创建时返回一次，之后无法再次获取。

---

### 获取 API 密钥详情

```http
GET /v1/apikey/detail?id=1
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 密钥 ID |

**响应**：返回 APIKey 对象（不含 secret）

---

### 列出 API 密钥

```http
GET /v1/apikey/list?tenant_id=1&page=1&page_size=20&status=1
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| `tenant_id` | int64 | 租户 ID（必填） |
| `page` | int32 | 页码，默认 1 |
| `page_size` | int32 | 每页数量，默认 20 |
| `status` | int32 | 状态过滤：1 启用，2 禁用，0 全部 |

**响应**：

```json
{
  "items": [
    {
      "id": 1,
      "tenant_id": 1,
      "name": "生产环境密钥",
      "key": "REPLACE_ME",
      "scopes": ["read:users"],
      "rate_limit": 1000,
      "status": 1,
      "last_used_at": "2026-06-09T12:00:00Z",
      "created_at": "2026-06-09T10:00:00Z"
    }
  ],
  "total": 10
}
```

---

### 更新 API 密钥

```http
POST /v1/apikey/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "name": "更新后的名称",
  "scopes": ["read:users"],
  "rate_limit": 500,
  "status": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 密钥 ID |
| `name` | string | 否 | 密钥名称 |
| `scopes` | string[] | 否 | 权限范围列表 |
| `rate_limit` | int32 | 否 | 速率限制 |
| `allowed_ips` | string[] | 否 | IP 白名单 |
| `allowed_origins` | string[] | 否 | 来源白名单 |
| `expires_at` | timestamp | 否 | 过期时间 |
| `status` | int32 | 否 | 状态：1 启用，2 禁用 |

**响应**：返回更新后的 APIKey 对象

---

### 删除 API 密钥

```http
POST /v1/apikey/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 密钥 ID |

**响应**：空

---

### 重新生成 Secret

```http
POST /v1/apikey/regenerate-secret
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 密钥 ID |

**响应**：

```json
{
  "secret": "REPLACE_ME"
}
```

**注意**：新的 secret 仅在此响应中返回一次。

---

### 验证 API 密钥（内部使用）

```http
POST /v1/apikey/validate
Content-Type: application/json

{
  "key": "REPLACE_ME",
  "secret": "REPLACE_ME",
  "required_scope": "read:users"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `key` | string | 是 | API Key |
| `secret` | string | 否 | Secret 或签名 |
| `required_scope` | string | 否 | 需要的权限范围 |

**响应**：

```json
{
  "valid": true,
  "tenant_id": 1,
  "scopes": ["read:users", "write:users"],
  "error": ""
}
```

---

## 数据结构

### APIKey

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 密钥 ID |
| `tenant_id` | int64 | 租户 ID |
| `name` | string | 密钥名称 |
| `key` | string | API Key（格式：ak_xxx） |
| `secret` | string | Secret（仅创建时返回） |
| `scopes` | string[] | 权限范围列表 |
| `rate_limit` | int32 | 速率限制（次/分钟） |
| `allowed_ips` | string[] | IP 白名单 |
| `allowed_origins` | string[] | 来源白名单 |
| `last_used_at` | timestamp | 最后使用时间 |
| `expires_at` | timestamp | 过期时间 |
| `status` | int32 | 状态：1 启用，2 禁用 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

---

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `BAD_REQUEST` | 400 | 参数错误 |
| `UNAUTHORIZED` | 401 | 未认证 |
| `FORBIDDEN` | 403 | 权限不足 |
| `NOT_FOUND` | 404 | 密钥不存在 |
| `ALREADY_EXISTS` | 409 | 密钥名称已存在 |
| `RATE_LIMIT_EXCEEDED` | 429 | 超出速率限制 |
| `API_KEY_EXPIRED` | 401 | API 密钥已过期 |
| `API_KEY_DISABLED` | 403 | API 密钥已禁用 |
| `API_KEY_INVALID` | 401 | API 密钥无效 |

---

## 使用示例

### 使用 API Key 认证请求

```http
GET /v1/users/list
Authorization: Bearer REPLACE_ME
X-API-Secret: REPLACE_ME
```

或

```http
GET /v1/users/list?api_key=REPLACE_ME&api_secret=REPLACE_ME
```

---

**相关文档**：
- [认证 API](./auth.md)
- [账号管理 API](./account.md)

---

**更新时间**: 2026-06-09
