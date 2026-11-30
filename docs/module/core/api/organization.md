# 组织管理 API

组织架构相关接口,包括部门管理、岗位管理、菜单管理。

## 部门管理

### 查询部门列表

```http
GET /v1/dept/list?filter=status=1
Authorization: Bearer {token}
```

**支持的过滤字段**: `name`, `code`, `status`, `pid`

**响应**:

```json
{
  "items": [
    {
      "id": 1,
      "name": "总公司",
      "code": "HQ",
      "leader": "张三",
      "phone": "13800138000"
    }
  ],
  "total": 3
}
```

### 获取部门树

```http
GET /v1/dept/tree
Authorization: Bearer {token}
```

**响应**:

```json
{
  "depts": [
    {
      "id": "1",
      "name": "总公司",
      "children": [
        {
          "id": "2",
          "name": "技术部",
          "children": []
        }
      ]
    }
  ]
}
```

### 获取部门详情

```http
GET /v1/dept/detail?id={id}
Authorization: Bearer {token}
```

### 创建部门

```http
POST /v1/dept/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "name": "技术部",
  "code": "TECH",
  "pid": "1",
  "leader": "李四",
  "phone": "13800138001",
  "email": "tech@example.com",
  "sort": 1,
  "status": 1
}
```

### 更新部门

```http
POST /v1/dept/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "name": "技术研发部",
  "leader": "王五"
}
```

### 删除部门

```http
POST /v1/dept/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

## 岗位管理

### 查询岗位列表

```http
GET /v1/post/list?filter=status=1
Authorization: Bearer {token}
```

**支持的过滤字段**: `name`, `code`, `status`

**响应**:

```json
{
  "items": [
    {
      "id": 1,
      "name": "总经理",
      "code": "CEO",
      "sort": 1,
      "status": 1
    }
  ],
  "total": 5
}
```

### 获取岗位详情

```http
GET /v1/post/detail?id={id}
Authorization: Bearer {token}
```

### 创建岗位

```http
POST /v1/post/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "name": "技术总监",
  "code": "CTO",
  "sort": 2,
  "status": 1,
  "remark": "技术部门负责人"
}
```

### 更新岗位

```http
POST /v1/post/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "name": "首席技术官",
  "remark": "更新备注"
}
```

### 删除岗位

```http
POST /v1/post/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

## 菜单管理

### 查询菜单列表

```http
GET /v1/menu/list?filter=status=1
Authorization: Bearer {token}
```

**支持的过滤字段**: `title`, `name`, `type`, `status`, `pid`

该接口返回树型结构，但节点字段保持平铺；动态路由专用的 `meta` 仅由 `/v1/account/access` 返回。

**响应**:

```json
{
  "items": [
    {
      "id": 1,
      "title": "系统管理",
      "name": "System",
      "path": "/system",
      "icon": "setting",
      "type": 1,
      "component": "LAYOUT",
      "redirect": "/system/user",
      "always_show": 1,
      "active_menu": "",
      "is_root": 1,
      "is_frame": 0,
      "frame_src": "",
      "keep_alive": 1,
      "hidden": 0,
      "affix": 0,
      "sort": 1,
      "status": 1,
      "children": []
    }
  ],
  "total": 10
}
```

### 获取菜单详情

```http
GET /v1/menu/detail?id={id}
Authorization: Bearer {token}
```

### 创建菜单

```http
POST /v1/menu/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "title": "用户管理",
  "name": "User",
  "path": "/system/user",
  "pid": "1",
  "icon": "user",
  "type": 1,
  "component": "/system/user/index",
  "sort": 1,
  "status": 1
}
```

**菜单类型**:
- `1`: 目录
- `2`: 菜单

按钮等操作权限不属于菜单对象，请通过权限管理接口维护。

### 更新菜单

```http
POST /v1/menu/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": "1",
  "title": "用户管理(更新)",
  "name": "User",
  "path": "/system/user",
  "pid": "1",
  "icon": "user",
  "type": 2,
  "component": "/system/user/index",
  "sort": 1,
  "status": 1
}
```

### 删除菜单

```http
POST /v1/menu/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

## 数据模型

### 部门对象

```json
{
  "id": "1",
  "pid": "0",
  "name": "总公司",
  "code": "HQ",
  "type": "company",
  "leader": "张三",
  "phone": "13800138000",
  "email": "hq@example.com",
  "level": 1,
  "tree": "1",
  "sort": 1,
  "status": 1,
  "create_time": "2026-01-01T00:00:00Z",
  "update_time": "2026-01-01T00:00:00Z"
}
```

### 岗位对象

```json
{
  "id": "1",
  "name": "总经理",
  "code": "CEO",
  "sort": 1,
  "status": 1,
  "remark": "公司负责人",
  "create_time": "2026-01-01T00:00:00Z",
  "update_time": "2026-01-01T00:00:00Z"
}
```

### 菜单对象

```json
{
  "id": "1",
  "pid": "0",
  "level": 1,
  "tree": "1",
  "title": "系统管理",
  "name": "System",
  "path": "/system",
  "icon": "setting",
  "type": 1,
  "redirect": "/system/user",
  "component": "",
  "always_show": 0,
  "active_menu": "",
  "is_root": 1,
  "is_frame": 0,
  "frame_src": "",
  "keep_alive": 0,
  "hidden": 0,
  "affix": 0,
  "sort": 1,
  "status": 1,
  "create_time": "2026-01-01T00:00:00Z",
  "update_time": "2026-01-01T00:00:00Z"
}
```

## 树形结构说明

部门、菜单采用树形结构,通过以下字段维护:

- **pid**: 父节点 ID
- **level**: 层级深度(从 1 开始)
- **tree**: 完整路径(如 "1.2.5")
- **sort**: 同级排序

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `NOT_FOUND` | 404 | 资源不存在 |
| `ALREADY_EXISTS` | 409 | 编码已存在 |
| `INVALID_ARGUMENT` | 400 | 参数错误 |
| `PARENT_NOT_FOUND` | 400 | 父节点不存在 |
| `HAS_CHILDREN` | 400 | 存在子节点,无法删除 |

---

**相关文档**:
- [角色权限 API](./role.md)
- [多租户架构](../system/multi-tenant.md)

---

**更新时间**: 2026-05-17 03:28:30
