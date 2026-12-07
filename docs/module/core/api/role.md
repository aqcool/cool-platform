# 角色服务 API

## 概述

角色服务提供角色管理、权限分配等功能。

## 接口列表

### 查询角色列表

```http
GET /v1/role/list?page_size=10&filter=status=1
Authorization: Bearer {token}
```

**支持的过滤字段**：

- `name` - 角色名称
- `key` - 角色权限字符串
- `app_id` - 所属应用 ID
- `status` - 状态

**响应**：

```json
{
  "items": [
    {
      "id": 1,
      "name": "管理员",
      "key": "admin",
      "status": 1
    }
  ],
  "total": 10
}
```

---

### 获取角色详情

```http
GET /v1/role/detail?id={id}
Authorization: Bearer {token}
```

**响应**：

```json
{
  "id": "1",
  "name": "管理员",
  "key": "admin",
  "sort": 1,
  "status": 1,
  "created_at": "2026-01-01T00:00:00Z",
  "updated_at": "2026-01-01T00:00:00Z"
}
```

---

### 创建角色

```http
POST /v1/role/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "name": "管理员",
  "key": "admin",
  "sort": 1,
  "status": 1
}
```

**响应**：返回创建的角色对象

---

### 更新角色

```http
POST /v1/role/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "name": "超级管理员"
}
```

**响应**：返回更新后的角色对象

---

### 删除角色

```http
POST /v1/role/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**响应**：空

---

### 分配操作权限

```http
POST /v1/role/permissions
Authorization: Bearer {token}
Content-Type: application/json

{
  "role_id": 1001,
  "codes": ["core.account.list_accounts", "core.account.get_account"]
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `role_id` | int64 | 是 | 角色 ID |
| `codes` | string[] | 否 | 权限编码列表（全量覆盖同步到 OpenFGA） |

**权限与防提权约束**：
- 非平台超级用户（`is_super = false`）**禁止分配平台级权限**（`core.tenant.*`、`core.permission.*`、`core.audit.delete_audit_logs` 及对应历史权限码），违者返回 `403 ROLE_PLATFORM_PERMISSION_FORBIDDEN`。
- 非平台超级用户**仅允许分配自身已拥有的权限子集**，超出自身权限范围时返回 `403 ROLE_PERMISSION_ESCALATION_FORBIDDEN`。

**响应**：空

---

### 获取角色操作权限

```http
GET /v1/role/permissions?role_id={role_id}
Authorization: Bearer {token}
```

**响应**：

```json
{
  "codes": ["core.account.list_accounts", "core.account.get_account"]
}
```

---

### 获取复合角色直接包含的子角色

```http
GET /v1/role/included-roles?role_id={role_id}
Authorization: Bearer {token}
```

**响应**：

```json
{
  "included_role_ids": ["1001", "1002"]
}
```

---

### 设置复合角色直接包含的子角色

```http
POST /v1/role/included-roles
Authorization: Bearer {token}
Content-Type: application/json

{
  "role_id": "1",
  "included_role_ids": ["1001", "1002"]
}
```

**业务与安全约束**：
- **有向无环图（DAG）防环**：禁止包含自身或形成任意长度的包含环路，违者返回 `400 ROLE_COMPOSITE_CYCLE`。
- **应用作用域约束**：全局角色（`app_id = 0`）可包含全局及任意应用角色；应用角色（`app_id > 0`）仅能包含同 `app_id` 角色，跨应用包含返回 `400 ROLE_COMPOSITE_APP_MISMATCH`。
- **传递防提权**：非平台超级用户设置包含角色时，对传递闭合集合内的所有角色权限校验同样适用 `403 ROLE_PLATFORM_PERMISSION_FORBIDDEN` 与 `403 ROLE_PERMISSION_ESCALATION_FORBIDDEN`。

**响应**：空

---

### 查询角色直属成员与关联用户组

```http
GET /v1/role/users?role_id={role_id}
Authorization: Bearer {token}
```

**响应**：返回直接分配该角色的 `user_ids` 及关联 `group_ids`（启用的组成员通过用户组继承该角色）。

---

## 错误码

| 错误码 | 说明 |
|--------|------|
| 400 | 参数错误（如权限编码不存在、包含环路 `ROLE_COMPOSITE_CYCLE`、跨应用包含 `ROLE_COMPOSITE_APP_MISMATCH`） |
| 403 | 权限不足（含 `ROLE_PLATFORM_PERMISSION_FORBIDDEN`、`ROLE_PERMISSION_ESCALATION_FORBIDDEN`） |
| 404 | 角色不存在 |
| 409 | 角色权限字符串已存在 |
---

**更新时间**: 2026-12-02
