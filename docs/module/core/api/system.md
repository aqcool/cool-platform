# 系统管理 API

系统管理相关接口,包括租户管理、配置管理、字典管理、API密钥管理、黑名单管理。

## 租户管理

### 创建租户

```http
POST /v1/tenant/create
Content-Type: application/json

{
  "name": "企业名称",
  "slug": "company-slug",
  "type": 1,
  "max_users": 100,
  "max_storage": 10
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | 是 | 租户名称 |
| `slug` | string | 是 | 租户标识(用于域名识别) |
| `type` | int32 | 否 | 租户类型(1企业 2个人),默认1 |
| `max_users` | int32 | 否 | 最大用户数,默认100 |
| `max_storage` | int32 | 否 | 最大存储空间(GB),默认10 |

### 查询租户列表

```http
GET /v1/tenant/list?page_size=10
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
      "created_at": "2026-03-29T10:00:00Z"
    }
  ],
  "total": 5
}
```

### 获取租户详情

```http
GET /v1/tenant/detail?id={id}
```

### 通过 Slug 获取租户

```http
GET /v1/tenant/by-slug?slug={slug}
```

### 更新租户

```http
POST /v1/tenant/update
Content-Type: application/json

{
  "id": 1,
  "name": "更新后的名称",
  "max_users": 200
}
```

### 删除租户

```http
POST /v1/tenant/delete
Content-Type: application/json

{
  "id": 1
}
```

## 系统配置管理

### 创建配置

```http
POST /v1/configuration/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "group": "system",
  "key": "site_name",
  "value": "Cool Platform",
  "type": "string",
  "remark": "站点名称"
}
```

### 查询配置列表

```http
GET /v1/configuration/list?filter=group=system
Authorization: Bearer {token}
```

**支持的过滤字段**: `group`, `key`

### 按分组查询配置

```http
GET /v1/configuration/by-group?group={group}
Authorization: Bearer {token}
```

### 更新配置

```http
POST /v1/configuration/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "key": "site_name",
  "config_value": "新值"
}
```

### 删除配置

```http
POST /v1/configuration/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "key": "site_name"
}
```

## 字典管理

### 字典类型

#### 创建字典类型

```http
POST /v1/dict-type/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "name": "用户状态",
  "type": "user_status",
  "status": 1,
  "remark": "用户状态字典"
}
```

#### 查询字典类型列表

```http
GET /v1/dict-type/list
Authorization: Bearer {token}
```

#### 更新字典类型

```http
POST /v1/dict-type/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "name": "用户状态"
}
```

#### 删除字典类型

```http
POST /v1/dict-type/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

### 字典数据

#### 创建字典数据

```http
POST /v1/dict-data/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "dict_type_id": "1",
  "label": "启用",
  "value": "1",
  "sort": 1,
  "status": 1
}
```

#### 查询字典数据列表

```http
GET /v1/dict-data/list?filter=dict_type_id=1
Authorization: Bearer {token}
```

#### 更新字典数据

```http
POST /v1/dict-data/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "label": "启用"
}
```

#### 删除字典数据

```http
POST /v1/dict-data/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

## API 密钥管理

### 创建 API 密钥

```http
POST /v1/apikey/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "name": "生产环境密钥",
  "expires_at": "2027-01-01T00:00:00Z"
}
```

**响应**:

```json
{
  "id": "1",
  "name": "生产环境密钥",
  "key": "sk_live_xxxxxxxx",
  "secret": "xxxxxxxxxxxxxxxx",
  "expires_at": "2027-01-01T00:00:00Z",
  "status": 1,
  "created_at": "2026-04-05T10:00:00Z"
}
```

> **注意**: `secret` 只在创建时返回一次,请妥善保存。

### 查询 API 密钥列表

```http
GET /v1/apikey/list
Authorization: Bearer {token}
```

### 更新 API 密钥

```http
POST /v1/apikey/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "name": "更新后的名称",
  "status": 0
}
```

### 删除 API 密钥

```http
POST /v1/apikey/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

## 黑名单管理

### 添加黑名单

```http
POST /v1/blacklist/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "type": "ip",
  "value": "192.168.1.100",
  "reason": "恶意请求",
  "expires_at": "2026-05-05T00:00:00Z"
}
```

**黑名单类型**:
- `ip`: IP 地址
- `user`: 用户 ID
- `token`: Token

### 查询黑名单列表

```http
GET /v1/blacklist/list?filter=status=1
Authorization: Bearer {token}
```

### 删除黑名单

```http
POST /v1/blacklist/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

## 数据模型

### 租户对象

```json
{
  "id": "1",
  "name": "企业名称",
  "slug": "company-slug",
  "type": 1,
  "max_users": 100,
  "max_storage": 10,
  "status": 1,
  "created_at": "2026-03-29T10:00:00Z",
  "updated_at": "2026-03-29T10:00:00Z"
}
```

### 配置对象

```json
{
  "id": "1",
  "group": "system",
  "key": "site_name",
  "value": "Cool Platform",
  "type": "string",
  "remark": "站点名称",
  "created_at": "2026-04-05T10:00:00Z",
  "updated_at": "2026-04-05T10:00:00Z"
}
```

### 字典类型对象

```json
{
  "id": "1",
  "name": "用户状态",
  "type": "user_status",
  "status": 1,
  "remark": "用户状态字典",
  "created_at": "2026-04-05T10:00:00Z"
}
```

### 字典数据对象

```json
{
  "id": "1",
  "dict_type_id": "1",
  "label": "启用",
  "value": "1",
  "sort": 1,
  "status": 1,
  "created_at": "2026-04-05T10:00:00Z"
}
```

## 多租户说明

### 租户识别

系统支持三种租户识别方式:

1. **JWT Token**: 从 Token 的 `tid` 字段识别
2. **HTTP Header**: `X-Tenant-Slug` 请求头
3. **域名识别**: `tenant.example.com` 子域名

### 数据隔离

- 所有业务表包含 `tenant_id` 字段
- 通过 `TenantInterceptor` 中间件自动注入租户上下文
- 支持共享数据库和独立数据库两种模式

详见 [多租户架构设计](../system/multi-tenant.md)

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `NOT_FOUND` | 404 | 资源不存在 |
| `ALREADY_EXISTS` | 409 | 标识已存在 |
| `INVALID_ARGUMENT` | 400 | 参数错误 |
| `TENANT_DISABLED` | 403 | 租户已禁用 |
| `TENANT_NOT_FOUND` | 404 | 租户不存在 |

---

**相关文档**:
- [多租户架构](../system/multi-tenant.md)
- [配置设计](../system/configuration.md)

---

**更新时间**: 2026-05-17 03:28:30
