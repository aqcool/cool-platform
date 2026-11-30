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
- `status` - 状态
- `pid` - 父角色 ID

**响应**：

```json
{
  "items": [
    {
      "id": 1,
      "name": "管理员",
      "key": "admin",
      "data_scope": 1,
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
  "data_scope": 1,
  "custom_dept": {
    "dept_ids": [1, 2, 3]
  },
  "pid": "0",
  "level": 1,
  "tree": "1",
  "sort": 1,
  "status": 1,
  "create_time": "2026-01-01T00:00:00Z",
  "update_time": "2026-01-01T00:00:00Z"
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
  "data_scope": 1,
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
  "name": "超级管理员",
  "data_scope": 2,
  "custom_dept": {
    "dept_ids": [1, 2, 3]
  }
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

### 移动角色层级

```http
POST /v1/role/move
Authorization: Bearer {token}
Content-Type: application/json

{
  "new_parent_id": 2
}
```

**响应**：返回更新后的角色对象

---

### 获取角色树

```http
GET /v1/role/tree
Authorization: Bearer {token}
```

**响应**：

```json
{
  "role": {
    "id": "1",
    "name": "管理员"
  },
  "children": [
    {
      "role": {
        "id": "2",
        "name": "普通用户"
      },
      "children": []
    }
  ]
}
```

---

### 分配菜单权限

```http
POST /v1/role/menus
Authorization: Bearer {token}
Content-Type: application/json

{
  "menu_ids": [1, 2, 3, 4, 5]
}
```

**响应**：空

---

### 获取角色菜单

```http
GET /v1/role/menus?id={role_id}
Authorization: Bearer {token}
```

**响应**：

```json
{
  "items": [
    {
      "id": 1,
      "title": "系统管理",
      "name": "System"
    }
  ],
  "total": 5
}
```

## 数据范围说明

| 值 | 说明 |
|----|------|
| 1 | 全部数据 |
| 2 | 自定义部门（需配合 custom_dept） |
| 3 | 本部门数据 |
| 4 | 本部门及以下数据 |
| 5 | 仅本人数据 |

## 错误码

| 错误码 | 说明 |
|--------|------|
| 400 | 参数错误 |
| 403 | 权限不足 |
| 404 | 角色不存在 |
| 409 | 角色权限字符串已存在 |
---

**更新时间**: 2026-05-17 03:28:30
