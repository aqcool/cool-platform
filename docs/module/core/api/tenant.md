# 租户管理 API

多租户管理接口。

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

| 字段 | 类型 | 说明 |
|------|------|------|
| `name` | string | 租户名称 |
| `slug` | string | 租户标识（域名前缀） |
| `logo` | string | Logo URL |
| `type` | int32 | 类型（1 企业，2 个人） |
| `max_users` | int32 | 最大用户数 |
| `max_storage` | int32 | 最大存储空间（MB） |
| `expire_at` | timestamp | 过期时间 |

**响应**: 返回创建的租户对象

---

### 创建独立数据库租户

```http
POST /v1/tenant/create-dedicated
Authorization: Bearer {token}
Content-Type: application/json

{
  "name": "企业名称",
  "slug": "company-slug",
  "db_host": "db.example.com",
  "db_port": 5432,
  "db_name": "tenant_db",
  "db_user": "tenant_user",
  "db_password": "password"
}
```

**响应**: 返回创建的租户对象

---

### 租户详情

```http
GET /v1/tenant/detail?id={id}
Authorization: Bearer {token}
```

**响应**: 返回租户对象

---

### 按 Slug 查询租户

```http
GET /v1/tenant/by-slug?slug={slug}
Authorization: Bearer {token}
```

**响应**: 返回租户对象

---

### 租户列表

```http
GET /v1/tenant/list?page_size=10&filter=status=1
Authorization: Bearer {token}
```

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
      "max_users": 100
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
  "name": "更新后的名称"
}
```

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

**状态值**:
- 1: 正常
- 2: 暂停
- 3: 删除

**响应**: 返回更新后的租户对象

---

### 更新租户数据库配置

```http
POST /v1/tenant/update-database
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "db_host": "new.db.example.com",
  "db_port": 5432
}
```

**响应**: 返回更新后的租户对象

## 数据模型

### Tenant

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 租户 ID |
| `name` | string | 租户名称 |
| `slug` | string | 租户标识 |
| `logo` | string | Logo URL |
| `type` | int32 | 类型（1 企业，2 个人） |
| `status` | int32 | 状态 |
| `max_users` | int32 | 最大用户数 |
| `max_storage` | int32 | 最大存储空间 |
| `expire_at` | timestamp | 过期时间 |
| `is_dedicated` | bool | 是否独立数据库 |

## 错误码

| 错误码 | 说明 |
|--------|------|
| 400 | 参数错误 |
| 401 | 认证失败 |
| 403 | 权限不足 |
| 404 | 租户不存在 |
| 409 | Slug 已存在 |

---

**更新时间**: 2026-06-09