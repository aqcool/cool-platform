# 权限管理 API

## 概述

权限管理服务提供系统权限的定义、分组和管理功能。支持权限的增删改查以及按分组组织目录（权限分组仅用于管理端快速定位与角色赋权勾选，不参与 OpenFGA 运行时鉴权）。受保护接口按 HTTP 方法和注册路径查询启用的权限码，通过 OpenFGA 判定执行权限。路径或启停状态的调整在下一次请求（或缓存 TTL 过期）时生效。

## 接口列表

### 权限管理

#### 创建权限

```http
POST /v1/permission/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "name": "查看用户",
  "code": "user:view",
  "group_id": 1,
  "type": 1,
  "resource": "user",
  "action": "view",
  "path": "/v1/user/list",
  "method": "GET",
  "description": "查看用户列表权限",
  "sort": 1,
  "status": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | 是 | 权限名称 |
| `code` | string | 是 | 权限编码（唯一） |
| `group_id` | int64 | 否 | 所属权限分组 ID |
| `type` | int32 | 否 | 权限类型：1 查看，2 创建，3 编辑，4 删除，5 其他 |
| `resource` | string | 否 | 资源标识 |
| `action` | string | 否 | 操作标识 |
| `path` | string | 否 | API 路径 |
| `method` | string | 否 | HTTP 方法 |
| `description` | string | 否 | 权限描述 |
| `sort` | int32 | 否 | 排序号 |
| `status` | int32 | 否 | 状态：0 禁用，1 启用（默认 1） |

**响应**：返回创建的 Permission 对象

---

#### 更新权限

```http
POST /v1/permission/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "name": "更新后的名称",
  "description": "更新后的描述",
  "status": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 权限 ID |
| `name` | string | 否 | 权限名称 |
| `code` | string | 否 | 权限编码 |
| `group_id` | int64 | 否 | 所属权限分组 ID |
| `type` | int32 | 否 | 权限类型 |
| `resource` | string | 否 | 资源标识 |
| `action` | string | 否 | 操作标识 |
| `path` | string | 否 | API 路径 |
| `method` | string | 否 | HTTP 方法 |
| `description` | string | 否 | 权限描述 |
| `sort` | int32 | 否 | 排序号 |
| `status` | int32 | 否 | 状态：0 禁用，1 启用 |

**响应**：返回更新后的 Permission 对象

---

#### 删除权限

```http
POST /v1/permission/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 权限 ID |

**响应**：空

---

#### 获取权限详情

```http
GET /v1/permission/detail?id=1
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 权限 ID |

**响应**：返回 Permission 对象

---

#### 列出权限

```http
GET /v1/permission/list?page=1&page_size=20&filter=status=1&order_by=sort
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| `page` | int32 | 页码，默认 1 |
| `page_size` | int32 | 每页数量，默认 20 |
| `filter` | string | 过滤条件（AIP-160 格式） |
| `order_by` | string | 排序字段 |

**支持的过滤字段**：

- `name` - 权限名称
- `code` - 权限编码
- `group_id` - 权限分组 ID
- `type` - 权限类型
- `resource` - 资源标识
- `status` - 状态

**响应**：

```json
{
  "items": [
    {
      "id": 1,
      "name": "查看用户",
      "code": "user:view",
      "group_id": 1,
      "type": 1,
      "resource": "user",
      "action": "view",
      "path": "/v1/user/list",
      "method": "GET",
      "description": "查看用户列表权限",
      "sort": 1,
      "status": 1,
      "created_at": "2026-06-09T10:00:00Z",
      "updated_at": "2026-06-09T10:00:00Z"
    }
  ],
  "total": 50
}
```

---

### 权限分组管理

> 定位：权限分组仅用于后台目录归类、快速定位与角色赋权树勾选，不参与 OpenFGA 关系建模与运行时鉴权。

#### 创建权限分组

```http
POST /v1/permission/group/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "name": "用户管理",
  "code": "user",
  "description": "用户相关权限",
  "sort": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | 是 | 分组名称 |
| `code` | string | 是 | 分组编码（同作用域唯一） |
| `description` | string | 否 | 分组描述 |
| `sort` | int32 | 否 | 排序号 |
| `app_id` | int64 | 否 | 所属应用 ID（`0` 为平台全局） |

**响应**：返回创建的 PermissionGroup 对象

---

#### 更新权限分组

```http
POST /v1/permission/group/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "name": "更新后的名称",
  "description": "更新后的描述"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 分组 ID |
| `name` | string | 否 | 分组名称 |
| `code` | string | 否 | 分组编码 |
| `description` | string | 否 | 分组描述 |
| `sort` | int32 | 否 | 排序号 |
| `app_id` | int64 | 否 | 所属应用 ID（分组下存在关联权限时禁止变更） |

**响应**：返回更新后的 PermissionGroup 对象

---

#### 删除权限分组

```http
POST /v1/permission/group/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 分组 ID |

**响应**：空

**注意**：删除分组前需要先将组内权限移到其它分组或取消分组关联。

---

#### 获取权限分组详情

```http
GET /v1/permission/group/detail?id=1
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 分组 ID |

**响应**：返回 PermissionGroup 对象

---

#### 列出权限分组

```http
GET /v1/permission/group/list?page=1&page_size=20
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| `page` | int32 | 页码，默认 1 |
| `page_size` | int32 | 每页数量，默认 20 |
| `filter` | string | 过滤条件（AIP-160 格式） |
| `order_by` | string | 排序字段 |
| `app_id` | int64 | 按所属应用过滤（可选） |

**响应**：

```json
{
  "items": [
    {
      "id": 1,
      "name": "用户管理",
      "code": "user",
      "description": "用户相关权限",
      "sort": 1,
      "tenant_id": 0,
      "app_id": 0,
      "created_at": "2026-06-09T10:00:00Z",
      "updated_at": "2026-06-09T10:00:00Z"
    }
  ],
  "total": 10
}
```

---

## 数据结构

### Permission

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 权限 ID |
| `name` | string | 权限名称 |
| `code` | string | 权限编码 |
| `group_id` | int64 | 所属分组 ID |
| `type` | int32 | 权限类型：1 查看，2 创建，3 编辑，4 删除，5 其他 |
| `resource` | string | 资源标识 |
| `action` | string | 操作标识 |
| `path` | string | API 路径 |
| `method` | string | HTTP 方法 |
| `description` | string | 权限描述 |
| `sort` | int32 | 排序号 |
| `status` | int32 | 状态：0 禁用，1 启用 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

### PermissionGroup

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 分组 ID |
| `tenant_id` | int64 | 所属租户 ID（`0` 为平台内置） |
| `app_id` | int64 | 所属应用 ID（`0` 为平台全局） |
| `name` | string | 分组名称 |
| `code` | string | 分组编码 |
| `description` | string | 分组描述 |
| `sort` | int32 | 排序号 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

---

## 权限类型

| 类型 | 值 | 说明 |
|------|------|------|
| `VIEW` | 1 | 查看权限 |
| `CREATE` | 2 | 创建权限 |
| `EDIT` | 3 | 编辑权限 |
| `DELETE` | 4 | 删除权限 |
| `OTHER` | 5 | 其他权限 |

---

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `BAD_REQUEST` | 400 | 参数错误 |
| `UNAUTHORIZED` | 401 | 未认证 |
| `FORBIDDEN` | 403 | 权限不足 |
| `NOT_FOUND` | 404 | 权限/分组不存在 |
| `ALREADY_EXISTS` | 409 | 权限编码/分组编码已存在 |
| `GROUP_HAS_PERMISSIONS` | 400 | 分组存在权限，无法删除 |

---

**相关文档**：
- [角色管理 API](./role.md)
- [账号管理 API](./account.md)

---

**更新时间**: 2026-06-09
