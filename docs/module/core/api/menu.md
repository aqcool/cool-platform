# 菜单管理 API

## 概述

菜单管理服务提供系统菜单和路由的管理功能，支持树形结构的菜单组织，包含目录和菜单两种类型，支持权限、组件、外链等多种配置。

## 接口列表

### 列出菜单

```http
GET /v1/menu/list?filter=status=1
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| `filter` | string | 过滤条件（AIP-160 格式） |
| `order_by` | string | 排序字段 |

**支持的过滤字段**：

- `title` - 菜单标题
- `name` - 路由名称
- `type` - 菜单类型
- `status` - 状态

**响应**：

```json
{
  "items": [
    {
      "id": 1,
      "pid": 0,
      "title": "系统管理",
      "name": "System",
      "path": "/system",
      "icon": "Setting",
      "type": 1,
      "component": "",
      "redirect": "/system/user",
      "sort": 1,
      "status": 1,
      "is_root": 0,
      "is_frame": 0,
      "always_show": 0,
      "keep_alive": 0,
      "hidden": 0,
      "affix": 0,
      "children": [
        {
          "id": 2,
          "pid": 1,
          "title": "用户管理",
          "name": "User",
          "path": "/system/user",
          "icon": "User",
          "type": 2,
          "component": "views/system/user/index.vue",
          "sort": 1,
          "status": 1,
          "children": []
        }
      ]
    }
  ],
  "total": 20
}
```

---

### 获取菜单详情

```http
GET /v1/menu/detail?id=1
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 菜单 ID |

**响应**：返回 MenuNode 对象

---

### 创建菜单

```http
POST /v1/menu/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "pid": 0,
  "title": "用户管理",
  "name": "User",
  "path": "/system/user",
  "icon": "User",
  "type": 2,
  "component": "views/system/user/index.vue",
  "redirect": "",
  "sort": 1,
  "status": 1,
  "is_root": 0,
  "is_frame": 0,
  "always_show": 1,
  "keep_alive": 1,
  "hidden": 0,
  "affix": 0,
  "remark": "用户管理菜单"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `pid` | int64 | 否 | 父菜单 ID，0 表示顶级菜单 |
| `title` | string | 是 | 菜单标题 |
| `name` | string | 是 | 路由名称（唯一） |
| `path` | string | 是 | 路由路径 |
| `icon` | string | 否 | 菜单图标 |
| `type` | int32 | 是 | 菜单类型：1 目录，2 菜单 |
| `component` | string | 否 | 组件路径（菜单类型必填） |
| `redirect` | string | 否 | 重定向路径 |
| `sort` | int32 | 否 | 排序号 |
| `status` | int32 | 否 | 状态：0 禁用，1 启用（默认 1） |
| `is_root` | int32 | 否 | 是否根路由：0 否，1 是 |
| `is_frame` | int32 | 否 | 是否外链：0 否，1 是 |
| `frame_src` | string | 否 | 外链地址（is_frame=1 时必填） |
| `always_show` | int32 | 否 | 是否始终显示根菜单：0 否，1 是 |
| `keep_alive` | int32 | 否 | 是否缓存：0 否，1 是 |
| `hidden` | int32 | 否 | 是否隐藏：0 显示，1 隐藏 |
| `affix` | int32 | 否 | 是否固定标签：0 否，1 是 |
| `remark` | string | 否 | 备注 |

**响应**：返回创建的 MenuNode 对象

---

### 更新菜单

```http
POST /v1/menu/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "title": "更新后的标题",
  "sort": 2,
  "status": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 菜单 ID |
| `pid` | int64 | 否 | 父菜单 ID |
| `title` | string | 否 | 菜单标题 |
| `name` | string | 否 | 路由名称 |
| `path` | string | 否 | 路由路径 |
| `icon` | string | 否 | 菜单图标 |
| `type` | int32 | 否 | 菜单类型 |
| `component` | string | 否 | 组件路径 |
| `redirect` | string | 否 | 重定向路径 |
| `sort` | int32 | 否 | 排序号 |
| `status` | int32 | 否 | 状态 |
| `is_root` | int32 | 否 | 是否根路由 |
| `is_frame` | int32 | 否 | 是否外链 |
| `frame_src` | string | 否 | 外链地址 |
| `always_show` | int32 | 否 | 是否始终显示根菜单 |
| `keep_alive` | int32 | 否 | 是否缓存 |
| `hidden` | int32 | 否 | 是否隐藏 |
| `affix` | int32 | 否 | 是否固定标签 |
| `remark` | string | 否 | 备注 |

**响应**：返回更新后的 MenuNode 对象

---

### 删除菜单

```http
POST /v1/menu/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 菜单 ID |

**响应**：空

**注意**：删除菜单前需要先删除子菜单。

---

## 数据结构

### MenuNode

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 菜单 ID |
| `pid` | int64 | 父菜单 ID |
| `title` | string | 菜单标题 |
| `name` | string | 路由名称 |
| `path` | string | 路由路径 |
| `icon` | string | 菜单图标 |
| `type` | int32 | 菜单类型：1 目录，2 菜单 |
| `component` | string | 组件路径 |
| `redirect` | string | 重定向路径 |
| `sort` | int32 | 排序号 |
| `status` | int32 | 状态：0 禁用，1 启用 |
| `is_root` | int32 | 是否根路由：0 否，1 是 |
| `is_frame` | int32 | 是否外链：0 否，1 是 |
| `frame_src` | string | 外链地址 |
| `always_show` | int32 | 是否始终显示根菜单：0 否，1 是 |
| `keep_alive` | int32 | 是否缓存：0 否，1 是 |
| `hidden` | int32 | 是否隐藏：0 显示，1 隐藏 |
| `affix` | int32 | 是否固定标签：0 否，1 是 |
| `remark` | string | 备注 |
| `children` | MenuNode[] | 子菜单列表 |

### AccessMenuNode

动态路由菜单节点（由 `/v1/accounts/access` 返回）：

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 菜单 ID |
| `pid` | int64 | 父菜单 ID |
| `title` | string | 菜单标题 |
| `name` | string | 路由名称 |
| `path` | string | 路由路径 |
| `icon` | string | 菜单图标 |
| `type` | int32 | 菜单类型 |
| `component` | string | 组件路径 |
| `redirect` | string | 重定向路径 |
| `sort` | int32 | 排序号 |
| `status` | int32 | 状态 |
| `is_root` | int32 | 是否根路由 |
| `is_frame` | int32 | 是否外链 |
| `remark` | string | 备注 |
| `meta` | MenuMeta | 路由元数据 |
| `children` | AccessMenuNode[] | 子菜单 |

### MenuMeta

路由元数据：

| 字段 | 类型 | 说明 |
|------|------|------|
| `hidden` | bool | 是否隐藏 |
| `keep_alive` | bool | 是否缓存 |
| `affix` | bool | 是否固定标签 |
| `frame_src` | string | 外链地址 |
| `always_show` | bool | 是否始终显示 |

---

## 菜单类型

| 类型 | 值 | 说明 |
|------|------|------|
| `DIRECTORY` | 1 | 目录（包含子菜单） |
| `MENU` | 2 | 菜单（具体页面） |

---

## 常用图标

| 图标名 | 说明 |
|--------|------|
| `Home` | 首页 |
| `User` | 用户 |
| `Setting` | 设置 |
| `Lock` | 权限 |
| `Menu` | 菜单 |
| `Document` | 文档 |
| `Chart` | 图表 |
| `Message` | 消息 |

---

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `BAD_REQUEST` | 400 | 参数错误 |
| `UNAUTHORIZED` | 401 | 未认证 |
| `FORBIDDEN` | 403 | 权限不足 |
| `NOT_FOUND` | 404 | 菜单不存在 |
| `ALREADY_EXISTS` | 409 | 路由名称已存在 |
| `MENU_HAS_CHILDREN` | 400 | 菜单存在子菜单，无法删除 |
| `INVALID_COMPONENT` | 400 | 组件路径无效 |
| `CIRCULAR_REFERENCE` | 400 | 不能将菜单设为自己的子菜单 |

---

## 前端路由配置示例

```typescript
// 目录配置
{
  id: 1,
  pid: 0,
  title: '系统管理',
  name: 'System',
  path: '/system',
  icon: 'Setting',
  type: 1,  // 目录
  redirect: '/system/user',
  always_show: 1,
  children: [...]
}

// 菜单配置
{
  id: 2,
  pid: 1,
  title: '用户管理',
  name: 'User',
  path: '/system/user',
  icon: 'User',
  type: 2,  // 菜单
  component: 'views/system/user/index.vue',
  keep_alive: 1
}

// 外链配置
{
  id: 3,
  pid: 0,
  title: '外部文档',
  name: 'Docs',
  path: '/docs',
  icon: 'Document',
  type: 2,
  is_frame: 1,
  frame_src: 'https://docs.example.com'
}
```

---

**相关文档**：
- [权限管理 API](./permission.md)
- [角色管理 API](./role.md)

---

**更新时间**: 2026-06-09
