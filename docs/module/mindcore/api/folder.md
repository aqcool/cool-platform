# Folder API

文件夹(Folder)管理相关接口,用于组织和管理 Agent、App 等资源。

## 概述

Folder 提供了资源组织的能力,支持层级结构,可以将 Agent、App 等资源分类管理。每个租户可以有多个文件夹,文件夹下可以包含子文件夹和具体资源。

## 接口列表

### 获取文件夹列表

```http
GET /v1/folder/list?folder_id=1&status=1&name=&page=1&page_size=20&order_by=
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `folder_id` | int64 | 否 | 文件夹ID,查询该文件夹下的内容 |
| `status` | int32 | 否 | 状态过滤 |
| `name` | string | 否 | 名称搜索 |
| `page` | int32 | 否 | 页码,默认 1 |
| `page_size` | int32 | 否 | 每页数量,默认 20 |
| `order_by` | string | 否 | 排序字段 |

**响应**:

```json
{
  "folders": [
    {
      "id": 1,
      "tenant_id": 1,
      "parent_id": 0,
      "name": "客服机器人",
      "status": 1,
      "icon_uri": "folder_icon.png",
      "description": "客服相关资源",
      "created_at": "2026-01-01T00:00:00Z",
      "updated_at": "2026-01-01T00:00:00Z"
    }
  ],
  "agents": [
    {
      "id": 1,
      "tenant_id": 1,
      "folder_id": 1,
      "name": "智能客服",
      "description": "24小时在线客服",
      "status": 1,
      "avatar_uri": "agent_avatar.png",
      "model": "gpt-4",
      "workflow_id": 1,
      "created_at": "2026-01-01T00:00:00Z",
      "updated_at": "2026-01-01T00:00:00Z"
    }
  ],
  "apps": [
    {
      "id": 1,
      "tenant_id": 1,
      "folder_id": 1,
      "name": "客服系统",
      "description": "企业客服应用",
      "status": 1,
      "icon_uri": "app_icon.png",
      "owner_id": 1,
      "published_version": 1,
      "created_at": "2026-01-01T00:00:00Z",
      "updated_at": "2026-01-01T00:00:00Z"
    }
  ],
  "total": 100
}
```

### 创建文件夹

```http
POST /v1/folder/create
Content-Type: application/json

{
  "parent_id": 0,
  "name": "新产品线",
  "description": "新产品相关资源"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `parent_id` | int64 | 是 | 父文件夹ID,0表示根目录 |
| `name` | string | 是 | 文件夹名称 |
| `description` | string | 否 | 文件夹描述 |

**响应**: FolderItem 对象

### 更新文件夹

```http
POST /v1/folder/update
Content-Type: application/json

{
  "id": 1,
  "name": "修改后的名称",
  "description": "修改后的描述"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 文件夹ID |
| `name` | string | 否 | 文件夹名称(可选) |
| `description` | string | 否 | 文件夹描述(可选) |

**响应**: FolderItem 对象

### 删除文件夹

```http
POST /v1/folder/delete
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 文件夹ID |

**响应**:

```json
{
  "success": true,
  "message": "删除成功"
}
```

### 获取文件夹详情

```http
GET /v1/folder/detail?id={id}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 文件夹ID |

**响应**: FolderItem 对象

## 数据模型

### FolderItem

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 文件夹ID |
| `tenant_id` | int64 | 租户ID |
| `parent_id` | int64 | 父文件夹ID |
| `name` | string | 文件夹名称 |
| `status` | int32 | 状态 |
| `icon_uri` | string | 图标 URI |
| `description` | string | 描述 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

### AgentSummary

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | Agent ID |
| `tenant_id` | int64 | 租户ID |
| `folder_id` | int64 | 文件夹ID |
| `name` | string | Agent 名称 |
| `description` | string | 描述 |
| `status` | int32 | 状态 |
| `avatar_uri` | string | 头像 URI |
| `model` | string | 使用的模型 |
| `workflow_id` | int64 | 工作流ID |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

### AppSummary

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 应用ID |
| `tenant_id` | int64 | 租户ID |
| `folder_id` | int64 | 文件夹ID |
| `name` | string | 应用名称 |
| `description` | string | 描述 |
| `status` | int32 | 状态 |
| `icon_uri` | string | 图标 URI |
| `owner_id` | int64 | 负责人ID |
| `published_version` | int32 | 已发布版本 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `FOLDER_NOT_FOUND` | 404 | 文件夹不存在 |
| `FOLDER_ALREADY_EXISTS` | 409 | 文件夹已存在 |
| `FOLDER_NOT_EMPTY` | 400 | 文件夹不为空,无法删除 |
| `INVALID_PARENT` | 400 | 无效的父文件夹 |
| `CIRCULAR_REFERENCE` | 400 | 循环引用错误 |
| `NAME_TOO_LONG` | 400 | 名称过长 |

## 使用示例

### 创建文件夹结构

```javascript
// 1. 创建根文件夹
const rootFolder = await fetch('/v1/folder/create', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    parent_id: 0,
    name: '客服系统',
    description: '客服相关资源'
  })
});

// 2. 创建子文件夹
const subFolder = await fetch('/v1/folder/create', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    parent_id: rootFolder.id,
    name: '售前咨询',
    description: '售前咨询机器人'
  })
});

// 3. 获取文件夹内容
const content = await fetch(`/v1/folder/list?folder_id=${rootFolder.id}`);
```

---

**相关文档**:
- [Agent API](./agent.md)
- [App API](./app.md)

---

**更新时间**: 2026-06-09
