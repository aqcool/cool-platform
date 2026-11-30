# 账号服务 API

## 概述

账号服务提供登录认证、账号管理等功能。

## 接口列表

### 登录

```http
POST /v1/auth/login
Content-Type: application/json

{
  "password": "string",
  "username": "string"  // 或 email
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `password` | string | 是 | 密码 |
| `username` | string | 否 | 用户名（与 email 二选一） |
| `email` | string | 否 | 邮箱（与 username 二选一） |

**响应**：

```json
{
  "account": {
    "id": "1",
    "username": "admin",
    "real_name": "管理员",
    "avatar": "https://example.com/avatar.png",
    "email": "admin@example.com",
    "mobile": "13800138000",
    "status": 1
  },
  "token": "REPLACE_ME",
  "menus": [
    {
      "id": "1",
      "title": "首页",
      "name": "dashboard",
      "path": "/dashboard"
    }
  ]
}
```

---

### 登出

```http
POST /v1/auth/logout
Authorization: Bearer {token}
```

**响应**：空

---

### 获取当前账号

```http
GET /v1/account/profile
Authorization: Bearer {token}
```

**响应**：

```json
{
  "id": "1",
  "username": "admin",
  "real_name": "管理员",
  "dept_id": "1",
  "role_id": "1",
  "avatar": "https://example.com/avatar.png",
  "email": "admin@example.com",
  "mobile": "13800138000",
  "status": 1,
  "create_time": "2026-01-01T00:00:00Z",
  "update_time": "2026-01-01T00:00:00Z"
}
```

---

### 查询账号列表

```http
GET /v1/account/list?page_size=10&filter=status=1
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| `page_size` | int | 每页数量 |
| `page` | int | 页码，从 1 开始 |
| `filter` | string | 过滤条件 |
| `order_by` | string | 排序字段 |

**支持的过滤字段**：

- `name` - 姓名
- `username` - 用户名
- `email` - 邮箱
- `mobile` - 手机号
- `status` - 状态
- `dept_id` - 部门 ID
- `role_id` - 角色 ID

**响应**：

```json
{
  "items": [
    {
      "id": 1,
      "username": "admin",
      "real_name": "管理员"
    }
  ],
  "total": 100
}
```

---

### 创建账号

```http
POST /v1/account/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "username": "newuser",
  "password_hash": "hashed_password",
  "real_name": "新用户",
  "email": "user@example.com",
  "mobile": "13800138001",
  "dept_id": "1",
  "role_id": "2",
  "status": 1
}
```

**响应**：返回创建的账号对象

---

### 更新账号

```http
POST /v1/account/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "real_name": "更新后的名称",
  "email": "newemail@example.com"
}
```

**响应**：返回更新后的账号对象

---

### 删除账号

```http
POST /v1/account/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**响应**：空

---

### 获取账号详情

```http
GET /v1/account/detail?id={id}
Authorization: Bearer {token}
```

**响应**：返回账号对象

---

### 分配角色

```http
POST /v1/account/roles
Authorization: Bearer {token}
Content-Type: application/json

{
  "role_ids": [1, 2, 3]
}
```

**响应**：空

---

### 获取账号角色

```http
GET /v1/account/roles?id={account_id}
Authorization: Bearer {token}
```

**响应**：

```json
{
  "roles": [
    {
      "id": "1",
      "name": "管理员",
      "key": "admin"
    }
  ],
  "next_page_token": ""
}
```

## 错误码

| 错误码 | 说明 |
|--------|------|
| 400 | 参数错误 |
| 401 | 认证失败 |
| 403 | 权限不足 |
| 404 | 账号不存在 |
| 409 | 用户名已存在 |
---

**更新时间**: 2026-05-17 03:28:30
