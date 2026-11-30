# Agent API

智能体(Agent)相关接口,包括智能体的 CRUD 操作、版本管理、发布渠道管理等。

## 概述

Agent 是 MindCore 的核心概念,代表一个可配置的智能对话机器人。每个 Agent 包含模型配置、提示词、插件、工作流、知识库等完整配置。

## 基础 CRUD

### 创建 Agent

```http
POST /v1/agent/create
Content-Type: application/json

{
  "name": "智能客服",
  "description": "帮助用户解答常见问题",
  "icon_uri": "agent_icon_123.png",
  "icon_url": "https://cdn.example.com/agent_icon_123.png",
  "model_info": "{\"model\":\"gpt-4\",\"temperature\":0.7}",
  "prompt_info": "{\"system_prompt\":\"你是一个 helpful 的助手\"}",
  "plugin_info_list": "[{\"plugin_id\":1,\"name\":\"天气查询\"}]",
  "workflow_info_list": "[{\"workflow_id\":1,\"name\":\"订单查询\"}]",
  "onboarding_info": "{\"welcome_message\":\"你好!我是智能客服\"}",
  "knowledge": "{\"knowledge_id\":1}",
  "variable_list": "[{\"key\":\"user_name\",\"type\":\"string\"}]",
  "task_info": "{}",
  "database_list": "[{\"database_id\":1}]",
  "suggest_reply_info": "{\"enabled\":true}",
  "voices_info": "{}",
  "bot_ext_info": "{}",
  "bot_mode": "single_agent",
  "agents": "[]",
  "bot_species": "chatbot",
  "bot_tag_info": "{}",
  "filebox_info": "{}",
  "multi_agent_info": "{}",
  "background_image_info_list": "[]",
  "shortcut_sort": [],
  "hook_info": "{}",
  "user_query_collect_conf": "{}",
  "layout_info": "{}",
  "business_type": "customer_service",
  "folder_id": 1,
  "app_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | 是 | Agent 名称 |
| `description` | string | 否 | Agent 描述 |
| `icon_uri` | string | 否 | 图标 URI |
| `icon_url` | string | 否 | 图标 URL |
| `model_info` | string | 否 | 模型配置(JSON) |
| `prompt_info` | string | 否 | 提示词配置(JSON) |
| `plugin_info_list` | string | 否 | 插件列表(JSON array) |
| `workflow_info_list` | string | 否 | 工作流列表(JSON array) |
| `onboarding_info` | string | 否 | 开场白配置(JSON) |
| `knowledge` | string | 否 | 知识库配置(JSON) |
| `variable_list` | string | 否 | 变量列表(JSON array) |
| `task_info` | string | 否 | 任务信息(JSON) |
| `database_list` | string | 否 | 数据库列表(JSON array) |
| `suggest_reply_info` | string | 否 | 推荐回复配置(JSON) |
| `voices_info` | string | 否 | 语音配置(JSON) |
| `bot_ext_info` | string | 否 | 扩展信息(JSON) |
| `bot_mode` | string | 否 | 智能体模式: single_agent/multi_agent |
| `agents` | string | 否 | 子智能体列表(JSON array,多智能体模式) |
| `bot_species` | string | 否 | 智能体类型 |
| `bot_tag_info` | string | 否 | 标签信息(JSON) |
| `filebox_info` | string | 否 | 文件盒信息(JSON) |
| `multi_agent_info` | string | 否 | 多智能体结构(JSON) |
| `background_image_info_list` | string | 否 | 背景图列表(JSON array) |
| `shortcut_sort` | string[] | 否 | 快捷命令排序 |
| `hook_info` | string | 否 | Hook信息(JSON) |
| `user_query_collect_conf` | string | 否 | 用户查询收集配置(JSON) |
| `layout_info` | string | 否 | 布局信息(JSON) |
| `business_type` | string | 否 | 业务类型 |
| `folder_id` | int64 | 否 | 所属文件夹ID |
| `app_id` | int64 | 否 | 所属应用ID |

**响应**: Agent 对象

### 获取 Agent 详情

```http
GET /v1/agent/detail?id={id}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | Agent ID |

**响应**: Agent 对象

### 更新 Agent

```http
POST /v1/agent/update
Content-Type: application/json

{
  "id": 1,
  "name": "新名称",
  "description": "新描述",
  ...
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | Agent ID |
| `name` | string | 否 | Agent 名称(可选) |
| `description` | string | 否 | 描述(可选) |
| `icon_uri` | string | 否 | 图标 URI(可选) |
| `icon_url` | string | 否 | 图标 URL(可选) |
| `model_info` | string | 否 | 模型配置(可选) |
| `prompt_info` | string | 否 | 提示词配置(可选) |
| `plugin_info_list` | string | 否 | 插件列表(可选) |
| `workflow_info_list` | string | 否 | 工作流列表(可选) |
| `onboarding_info` | string | 否 | 开场白配置(可选) |
| `knowledge` | string | 否 | 知识库配置(可选) |
| `variable_list` | string | 否 | 变量列表(可选) |
| `task_info` | string | 否 | 任务信息(可选) |
| `database_list` | string | 否 | 数据库列表(可选) |
| `suggest_reply_info` | string | 否 | 推荐回复配置(可选) |
| `voices_info` | string | 否 | 语音配置(可选) |
| `bot_ext_info` | string | 否 | 扩展信息(可选) |
| `bot_mode` | string | 否 | 智能体模式(可选) |
| `agents` | string | 否 | 子智能体列表(可选) |
| `bot_species` | string | 否 | 智能体类型(可选) |
| `bot_tag_info` | string | 否 | 标签信息(可选) |
| `filebox_info` | string | 否 | 文件盒信息(可选) |
| `multi_agent_info` | string | 否 | 多智能体结构(可选) |
| `background_image_info_list` | string | 否 | 背景图列表(可选) |
| `shortcut_sort` | string[] | 否 | 快捷命令排序 |
| `hook_info` | string | 否 | Hook信息(可选) |
| `user_query_collect_conf` | string | 否 | 用户查询收集配置(可选) |
| `layout_info` | string | 否 | 布局信息(可选) |
| `business_type` | string | 否 | 业务类型(可选) |

**响应**: Agent 对象

### 删除 Agent

```http
POST /v1/agent/delete
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | Agent ID |

**响应**: Agent 对象

### Agent 列表

```http
GET /v1/agent/list?page=1&page_size=20&filter=&order_by=&folder_id=1&app_id=1&status=1&keyword=&bot_mode=
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `page` | int32 | 否 | 页码,默认 1 |
| `page_size` | int32 | 否 | 每页数量,默认 20 |
| `filter` | string | 否 | 过滤条件 |
| `order_by` | string | 否 | 排序字段 |
| `folder_id` | int64 | 否 | 文件夹ID过滤 |
| `app_id` | int64 | 否 | 应用ID过滤 |
| `status` | int32 | 否 | 状态过滤 |
| `keyword` | string | 否 | 关键词搜索 |
| `bot_mode` | string | 否 | 智能体模式过滤 |

**响应**:

```json
{
  "items": [Agent...],
  "total": 100
}
```

### 移动 Agent 到文件夹

```http
POST /v1/agent/move
Content-Type: application/json

{
  "agent_id": 1,
  "target_folder_id": 2
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |
| `target_folder_id` | int64 | 是 | 目标文件夹ID |

**响应**: Agent 对象

### 复制 Agent

```http
POST /v1/agent/copy
Content-Type: application/json

{
  "agent_id": 1,
  "target_folder_id": 2,
  "name": "副本",
  "icon_uri": "icon.png"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | 源 Agent ID |
| `target_folder_id` | int64 | 否 | 目标文件夹ID |
| `name` | string | 是 | 新 Agent 名称 |
| `icon_uri` | string | 否 | 图标 URI |

**响应**: Agent 对象

## 版本管理

### 创建 Agent 版本

```http
POST /v1/agent-version/create
Content-Type: application/json

{
  "agent_id": 1,
  "version_name": "v1.0.0",
  "change_log": "初始版本"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |
| `version_name` | string | 否 | 版本名称 |
| `change_log` | string | 否 | 变更日志 |

**响应**: AgentVersion 对象

### 发布 Agent

```http
POST /v1/agent-version/publish
Content-Type: application/json

{
  "agent_id": 1,
  "version_id": 1,
  "connector_ids": [999, 1024]
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |
| `version_id` | int64 | 是 | 版本ID |
| `connector_ids` | int64[] | 否 | 发布渠道 ID:999 SDK / 1024 API |

**响应**: AgentVersion 对象

### 获取 Agent 版本详情

```http
GET /v1/agent-version/detail?id={id}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 版本ID |

**响应**: AgentVersion 对象

### Agent 版本列表

```http
GET /v1/agent-version/list?agent_id=1&page=1&page_size=20
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |
| `page` | int32 | 否 | 页码,默认 1 |
| `page_size` | int32 | 否 | 每页数量,默认 20 |

**响应**:

```json
{
  "items": [AgentVersion...],
  "total": 10
}
```

### 检查版本号是否可用

```http
POST /v1/agent-version/check
Content-Type: application/json

{
  "agent_id": 1,
  "version_name": "v1.0.0"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |
| `version_name` | string | 是 | 版本名称 |

**响应**:

```json
{
  "available": true,
  "message": ""
}
```

### 回滚 Agent 版本

```http
POST /v1/agent-version/rollback
Content-Type: application/json

{
  "agent_id": 1,
  "version_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |
| `version_id` | int64 | 是 | 版本ID |

**响应**: AgentVersion 对象

## 发布记录

### 获取发布记录列表

```http
GET /v1/agent/publish-records?agent_id=1&page=1&page_size=20
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |
| `page` | int32 | 否 | 页码 |
| `page_size` | int32 | 否 | 每页数量 |

**响应**:

```json
{
  "items": [PublishRecord...],
  "total": 10
}
```

### 获取发布记录详情

```http
GET /v1/agent/publish-record/detail?agent_id=1&record_id=1
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |
| `record_id` | int64 | 否 | 记录ID |

**响应**: PublishRecord 对象

## 发布渠道

### 获取发布渠道列表

```http
GET /v1/agent/publish-connectors?agent_id=1
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |

**响应**:

```json
{
  "items": [
    {
      "connector_type": "api",
      "connector_name": "API",
      "connector_icon": "api.png",
      "is_published": true,
      "published_at": 1709500800000,
      "published_version": "v1.0.0",
      "config": "{}"
    }
  ]
}
```

### 获取已发布的渠道详情

```http
GET /v1/agent/published-connector?agent_id=1&connector_type=api
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |
| `connector_type` | string | 是 | 渠道类型 |

**响应**: PublishConnector 对象

### 发布到指定渠道

```http
POST /v1/agent/publish-connector
Content-Type: application/json

{
  "agent_id": 1,
  "connector_type": "api",
  "version": "v1.0.0",
  "config": "{}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |
| `connector_type` | string | 是 | 渠道类型:api/sdk/wechat/feishu/coze_shop/template/mini_program |
| `version` | string | 否 | 版本号 |
| `config` | string | 否 | 配置JSON |

**响应**: PublishConnector 对象

### 取消发布

```http
POST /v1/agent/unpublish-connector
Content-Type: application/json

{
  "agent_id": 1,
  "connector_type": "api"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |
| `connector_type` | string | 是 | 渠道类型 |

**响应**: PublishConnector 对象

## OpenAPI

### 获取在线 Agent

```http
GET /v1/agents/{agent_id}?version=&connector_type=
```

**路径参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |

**查询参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `version` | string | 否 | 版本号 |
| `connector_type` | string | 否 | 渠道类型:api/sdk；空则返回主轨已发布版本 |

**响应**: Agent 对象

### 获取 Agent 在线信息

```http
GET /v1/agent/get_online_info?agent_id=1&connector_id=&version=
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |
| `connector_id` | string | 否 | 渠道ID |
| `version` | string | 否 | 版本号 |

**响应**:

```json
{
  "data": Agent
}
```

### 获取 Agent 内部任务列表

```http
POST /v1/agent/inner-task-list
Content-Type: application/json

{
  "agent_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |

**响应**:

```json
{
  "items": [
    {
      "id": 1,
      "name": "任务名称",
      "description": "任务描述",
      "status": 1
    }
  ]
}
```

### 通过应用获取在线 Agent

```http
GET /v1/app/{app_id}/online-agent?version=&connector_type=
```

**路径参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `app_id` | int64 | 是 | 应用ID |

**查询参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `version` | string | 否 | 版本号 |
| `connector_type` | string | 否 | 渠道类型 |

**响应**: Agent 对象

### 获取用户最近编辑的 Agent

```http
GET /v1/agent/recently-edit?limit=10
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `limit` | int32 | 否 | 返回数量限制 |

**响应**:

```json
{
  "items": [Agent...]
}
```

## 模板

### Agent 模板列表

```http
GET /v1/agent/templates?category=&page=1&page_size=20
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `category` | string | 否 | 分类过滤 |
| `page` | int32 | 否 | 页码 |
| `page_size` | int32 | 否 | 每页数量 |

**响应**:

```json
{
  "items": [
    {
      "id": 1,
      "tenant_id": 1,
      "name": "客服模板",
      "description": "标准客服机器人模板",
      "config": "{}",
      "avatar_uri": "avatar.png",
      "category": "customer_service",
      "is_public": true,
      "created_at": "2026-01-01T00:00:00Z",
      "updated_at": "2026-01-01T00:00:00Z"
    }
  ],
  "total": 50
}
```

## 数据模型

### Agent

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | Agent ID |
| `name` | string | 名称 |
| `description` | string | 描述 |
| `icon_uri` | string | 图标 URI |
| `icon_url` | string | 图标 URL |
| `creator_id` | int64 | 创建者ID |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |
| `connector_id` | int64 | 连接ID |
| `version` | string | 当前版本 |
| `model_info` | string | 模型配置(JSON) |
| `prompt_info` | string | 提示词配置(JSON) |
| `plugin_info_list` | string | 插件列表(JSON) |
| `workflow_info_list` | string | 工作流列表(JSON) |
| `onboarding_info` | string | 开场白配置(JSON) |
| `knowledge` | string | 知识库配置(JSON) |
| `variable_list` | string | 变量列表(JSON) |
| `task_info` | string | 任务信息(JSON) |
| `database_list` | string | 数据库列表(JSON) |
| `suggest_reply_info` | string | 推荐回复配置(JSON) |
| `voices_info` | string | 语音配置(JSON) |
| `bot_ext_info` | string | 扩展信息(JSON) |
| `bot_mode` | string | 智能体模式 |
| `agents` | string | 子智能体列表(JSON) |
| `bot_species` | string | 智能体类型 |
| `bot_tag_info` | string | 标签信息(JSON) |
| `filebox_info` | string | 文件盒信息(JSON) |
| `multi_agent_info` | string | 多智能体结构(JSON) |
| `background_image_info_list` | string | 背景图列表(JSON) |
| `shortcut_sort` | string[] | 快捷命令排序 |
| `hook_info` | string | Hook信息(JSON) |
| `user_query_collect_conf` | string | 用户查询收集配置(JSON) |
| `layout_info` | string | 布局信息(JSON) |
| `business_type` | string | 业务类型 |
| `status` | int32 | 状态 |
| `tenant_id` | int64 | 租户ID |
| `folder_id` | int64 | 文件夹ID |
| `app_id` | int64 | 应用ID |

### AgentVersion

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 版本ID |
| `tenant_id` | int64 | 租户ID |
| `agent_id` | int64 | Agent ID |
| `version_number` | int32 | 版本号 |
| `version_name` | string | 版本名称 |
| `config` | string | 完整配置快照(JSON) |
| `change_log` | string | 变更日志 |
| `published_by` | int64 | 发布者ID |
| `published_at` | timestamp | 发布时间 |
| `status` | int32 | 状态:1草稿 2已发布 3已下线 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

### PublishRecord

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 记录ID |
| `tenant_id` | int64 | 租户ID |
| `agent_id` | int64 | Agent ID |
| `version_id` | int64 | 版本ID |
| `version_number` | int32 | 版本号 |
| `version_name` | string | 版本名称 |
| `published_by` | int64 | 发布者ID |
| `published_by_name` | string | 发布者名称 |
| `published_at` | timestamp | 发布时间 |
| `change_log` | string | 变更日志 |
| `status` | int32 | 状态:1已发布 2已回滚 |

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `AGENT_NOT_FOUND` | 404 | Agent 不存在 |
| `AGENT_ALREADY_EXISTS` | 409 | Agent 已存在 |
| `VERSION_NOT_FOUND` | 404 | 版本不存在 |
| `VERSION_NAME_EXISTS` | 409 | 版本名称已存在 |
| `PUBLISH_FAILED` | 500 | 发布失败 |
| `CONNECTOR_NOT_FOUND` | 404 | 渠道不存在 |
| `FOLDER_NOT_FOUND` | 404 | 文件夹不存在 |
| `INVALID_AGENT_CONFIG` | 400 | 无效的 Agent 配置 |

---

**相关文档**:
- [会话管理 API](./conversation.md)
- [知识库 API](./knowledge.md)
- [工作流 API](./workflow.md)

---

**更新时间**: 2026-06-09
