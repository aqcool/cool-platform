# App API

应用(App)相关接口,用于管理 MindCore 应用。应用是一个高层次的业务单元,可以包含多个 Agent 和 Workflow。

## 概述

App(应用)是 MindCore 中的顶级业务概念,用于组织和管理相关的智能体、工作流和其他资源。一个应用可以被视为一个完整的业务解决方案。

## 基础 CRUD

### 创建应用

```http
POST /v1/app/create
Content-Type: application/json

{
  "name": "客服系统",
  "description": "企业客服智能应用",
  "icon_uri": "app_icon_123.png",
  "default_workflow_id": 1,
  "folder_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | 是 | 应用名称 |
| `description` | string | 否 | 应用描述 |
| `icon_uri` | string | 否 | 图标 URI |
| `default_workflow_id` | int64 | 否 | 默认工作流ID |
| `folder_id` | int64 | 否 | 所属文件夹ID |

**响应**: App 对象

### 获取应用详情

```http
GET /v1/app/detail?id={id}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 应用ID |

**响应**: App 对象

### 更新应用

```http
POST /v1/app/update
Content-Type: application/json

{
  "id": 1,
  "name": "新名称",
  "description": "新描述",
  "icon_uri": "new_icon.png",
  "default_workflow_id": 2
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 应用ID |
| `name` | string | 否 | 应用名称(可选) |
| `description` | string | 否 | 描述(可选) |
| `icon_uri` | string | 否 | 图标 URI(可选) |
| `default_workflow_id` | int64 | 否 | 默认工作流ID(可选) |

**响应**: App 对象

### 应用列表

```http
GET /v1/app/list?page=1&page_size=20&filter=&order_by=
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `page` | int32 | 否 | 页码,默认 1 |
| `page_size` | int32 | 否 | 每页数量,默认 20 |
| `filter` | string | 否 | 过滤条件 |
| `order_by` | string | 否 | 排序字段 |

**响应**:

```json
{
  "items": [App...],
  "total": 100
}
```

### 删除应用

```http
POST /v1/app/delete
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 应用ID |

**响应**: App 对象

## 应用发布

### 发布应用

```http
POST /v1/app/publish
Content-Type: application/json

{
  "id": 1,
  "version_number": "1.0.0",
  "description": "初始发布版本"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 应用ID |
| `version_number` | string | 否 | 版本号 |
| `description` | string | 否 | 版本描述 |

**响应**:

```json
{
  "publish_record_id": 1
}
```

### 获取应用发布记录

```http
GET /v1/app/publish-record?id=1&record_id=1
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 应用ID |
| `record_id` | int64 | 否 | 发布记录ID |

**响应**: AppPublishRecord 对象

### 应用版本列表

```http
GET /v1/app/releases?app_id=1&page=1&page_size=20
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `app_id` | int64 | 是 | 应用ID |
| `page` | int32 | 否 | 页码 |
| `page_size` | int32 | 否 | 每页数量 |

**响应**:

```json
{
  "items": [AppReleaseRecord...],
  "total": 10
}
```

## 其他操作

### 复制应用

```http
POST /v1/app/copy
Content-Type: application/json

{
  "app_id": 1,
  "name": "客服系统副本",
  "description": "复制的应用",
  "icon_uri": "new_icon.png"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `app_id` | int64 | 是 | 源应用ID |
| `name` | string | 是 | 新应用名称 |
| `description` | string | 否 | 新应用描述 |
| `icon_uri` | string | 否 | 新应用图标 |

**响应**: App 对象

### 获取在线应用数据

```http
GET /v1/app/online?app_id=1&version=
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `app_id` | int64 | 是 | 应用ID |
| `version` | string | 否 | 版本号 |

**响应**:

```json
{
  "data": {
    "app_id": 1,
    "name": "客服系统",
    "description": "企业客服智能应用",
    "version": "1.0.0",
    "icon_uri": "app_icon.png",
    "default_workflow_id": 1,
    "workflow_version": 1
  }
}
```

## 会话模板

### 获取应用会话模板列表

```http
GET /v1/app/conversation-templates?app_id=1&online_only=false
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `app_id` | int64 | 是 | 应用ID |
| `online_only` | bool | 否 | 仅返回在线模板 |

**响应**:

```json
{
  "items": [
    {
      "id": 1,
      "app_id": 1,
      "template_name": "标准会话模板",
      "template_json": "{}",
      "status": 1,
      "is_online": true
    }
  ]
}
```

### 保存会话模板

```http
POST /v1/app/conversation-template/save
Content-Type: application/json

{
  "app_id": 1,
  "id": 1,
  "template_name": "新模板",
  "template_json": "{}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `app_id` | int64 | 是 | 应用ID |
| `id` | int64 | 否 | 模板ID(新建时不传) |
| `template_name` | string | 是 | 模板名称 |
| `template_json` | string | 否 | 模板JSON配置 |

**响应**: AppConversationTemplate 对象

### 删除会话模板

```http
POST /v1/app/conversation-template/delete
Content-Type: application/json

{
  "app_id": 1,
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `app_id` | int64 | 是 | 应用ID |
| `id` | int64 | 是 | 模板ID |

**响应**: 空

## 数据模型

### App

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 应用ID |
| `tenant_id` | int64 | 租户ID |
| `folder_id` | int64 | 文件夹ID |
| `name` | string | 应用名称 |
| `description` | string | 应用描述 |
| `icon_uri` | string | 图标 URI |
| `owner_id` | int64 | 负责人ID |
| `status` | int32 | 状态:1草稿 2已发布 3已下线 4已删除 |
| `default_workflow_id` | int64 | 默认工作流ID |
| `published_version` | int32 | 已发布版本号 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

### AppPublishRecord

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 记录ID |
| `app_id` | int64 | 应用ID |
| `version_number` | string | 版本号 |
| `status` | int32 | 状态 |
| `description` | string | 版本描述 |
| `published_by` | int64 | 发布者ID |
| `published_at` | timestamp | 发布时间 |

### AppReleaseRecord

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 记录ID |
| `tenant_id` | int64 | 租户ID |
| `app_id` | int64 | 应用ID |
| `version` | string | 版本号 |
| `workflow_id` | int64 | 工作流ID |
| `workflow_version` | int32 | 工作流版本 |
| `change_log` | string | 变更日志 |
| `published_by` | int64 | 发布者ID |
| `published_at` | timestamp | 发布时间 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

### AppConversationTemplate

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 模板ID |
| `app_id` | int64 | 应用ID |
| `template_name` | string | 模板名称 |
| `template_json` | string | 模板JSON配置 |
| `status` | int32 | 状态 |
| `is_online` | bool | 是否在线 |

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `APP_NOT_FOUND` | 404 | 应用不存在 |
| `APP_ALREADY_EXISTS` | 409 | 应用已存在 |
| `WORKFLOW_NOT_FOUND` | 404 | 工作流不存在 |
| `PUBLISH_FAILED` | 500 | 发布失败 |
| `FOLDER_NOT_FOUND` | 404 | 文件夹不存在 |

---

**相关文档**:
- [Agent API](./agent.md)
- [工作流 API](./workflow.md)
- [文件夹 API](./folder.md)

---

**更新时间**: 2026-06-09
