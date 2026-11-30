# 租户管理 API

多租户管理接口。

> **权限约束**：租户管理属于平台级能力，`create`、`detail`、`list`、`update`、`update-status`、`delete` 均**仅限平台超级用户（`is_super = true`）调用**，非平台超管访问将返回 `403 TENANT_FORBIDDEN`。如需切换到目标租户上下文操作租户内资源，请调用 `POST /v1/auth/switch-tenant`。

## 接口列表

### 创建租户

```http
POST /v1/tenant/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "name": "企业名称",
  "slug": "company-slug",
  "logo": "https://example.com/logo.png",
  "type": 1,
  "max_users": 100,
  "max_storage": 1000,
  "expire_at": "2027-01-01T00:00:00Z"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | 是 | 租户名称 |
| `slug` | string | 是 | 租户标识（域名前缀） |
| `logo` | string | 否 | Logo URL |
| `type` | int32 | 否 | 类型（1 企业，2 个人），默认 1 |
| `max_users` | int32 | 否 | 最大用户数，默认 100 |
| `max_storage` | int32 | 否 | 最大存储空间（MB），默认 1000 |
| `expire_at` | timestamp | 否 | 过期时间 |

**响应**: 返回创建的租户对象

---

### 租户详情

```http
GET /v1/tenant/detail?id={id}
Authorization: Bearer {token}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 租户 ID |

**响应**: 返回租户对象

---

### 按 Slug 查询租户

```http
GET /v1/tenant/by-slug?slug={slug}
Authorization: Bearer {token}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `slug` | string | 是 | 租户标识 |

**响应**: 返回租户对象

---

### 租户列表

```http
GET /v1/tenant/list?page_size=10&filter=status=1
Authorization: Bearer {token}
```

**请求参数**:

| 字段 | 类型 | 说明 |
|------|------|------|
| `page` | int32 | 页码，默认 1 |
| `page_size` | int32 | 每页数量，默认 10 |
| `filter` | string | AIP-160 过滤表达式 |
| `order_by` | string | 排序字段 |

**响应**:

```json
{
  "items": [
    {
      "id": 1,
      "name": "企业名称",
      "slug": "company-slug",
      "type": 1,
      "status": 1,
      "max_users": 100,
      "max_storage": 1000,
      "created_at": "2026-01-01T00:00:00Z",
      "updated_at": "2026-01-01T00:00:00Z"
    }
  ],
  "total": 10
}
```

---

### 更新租户

```http
POST /v1/tenant/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "name": "更新后的名称",
  "logo": "https://example.com/new-logo.png",
  "max_users": 200
}
```

**请求参数**:

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 租户 ID（必填） |
| `name` | string | 租户名称 |
| `logo` | string | Logo URL |
| `max_users` | int32 | 最大用户数 |
| `max_storage` | int32 | 最大存储空间 |
| `expire_at` | timestamp | 过期时间 |

**响应**: 返回更新后的租户对象

---

### 更新租户状态

```http
POST /v1/tenant/update-status
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "status": 2
}
```

**请求参数**:

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 租户 ID |
| `status` | int32 | 状态值 |

**状态值**:
- 1: 正常
- 2: 暂停
- 3: 删除

**响应**: 返回更新后的租户对象

---

### 删除租户

```http
POST /v1/tenant/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 租户 ID |

**响应**: 空响应

---

## 数据模型

### Tenant

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 租户 ID |
| `name` | string | 租户名称 |
| `slug` | string | 租户标识 |
| `logo` | string | Logo URL |
| `type` | int32 | 类型（1 企业，2 个人） |
| `status` | int32 | 状态（1 正常，2 暂停，3 删除） |
| `max_users` | int32 | 最大用户数 |
| `max_storage` | int32 | 最大存储空间（MB） |
| `expire_at` | timestamp | 过期时间 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

## 错误码

| 错误码 | 说明 |
|--------|------|
| 400 | 参数错误 |
| 401 | 认证失败 |
| 403 | 权限不足 |
| 404 | 租户不存在 |
| 409 | Slug 已存在 |

---

**更新时间**: 2026-11-27