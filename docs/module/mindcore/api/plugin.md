# Plugin API

插件(Plugin)和工具(Tool)相关接口,用于管理插件和工具的注册、配置、调试等。

## 概述

Plugin 模块提供了完整的插件开发和管理能力,支持 HTTP 云插件、应用插件、函数插件、工作流插件等多种类型。包含插件元信息注册、工具 API 定义、OAuth 授权、版本管理等功能。

## 插件类别类型

| 类型 | 说明 |
|------|------|
| `PLUGIN_CATEGORY_TYPE_HTTP` | HTTP 云插件 |
| `PLUGIN_CATEGORY_TYPE_APP` | 应用插件 |
| `PLUGIN_CATEGORY_TYPE_FUNC` | 函数插件 |
| `PLUGIN_CATEGORY_TYPE_WORKFLOW` | 工作流插件 |
| `PLUGIN_CATEGORY_TYPE_IMAGEFLOW` | 图片流插件 |
| `PLUGIN_CATEGORY_TYPE_LOCAL` | 本地插件 |

## 插件状态

| 状态 | 说明 |
|------|------|
| `PLUGIN_STATUS_DRAFT` | 草稿 |
| `PLUGIN_STATUS_SUBMITTED` | 已提交 |
| `PLUGIN_STATUS_REVIEWING` | 审核中 |
| `PLUGIN_STATUS_PREPARED` | 已准备 |
| `PLUGIN_STATUS_PUBLISHED` | 已发布 |
| `PLUGIN_STATUS_OFFLINE` | 已下线 |
| `PLUGIN_STATUS_BANNED` | 已封禁 |

## 插件管理

### UI 方式注册插件

```http
POST /v1/plugin/register_meta
Content-Type: application/json

{
  "name": "天气查询",
  "desc": "获取实时天气信息",
  "url": "https://weather-api.example.com",
  "icon": {
    "uri": "weather_icon.png",
    "url": "https://cdn.example.com/weather_icon.png"
  },
  "auth_type": 1,
  "location": 1,
  "key": "weather_api_key",
  "service_token": "xxx",
  "oauth_info": "{}",
  "tenant_id": 1,
  "sub_auth_type": 0,
  "project_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | 是 | 插件名称 |
| `desc` | string | 是 | 插件描述 |
| `url` | string | 否 | 插件 URL |
| `icon` | PluginIcon | 否 | 插件图标 |
| `auth_type` | int32 | 否 | 授权类型:0无 1服务 3OAuth |
| `location` | int32 | 否 | 授权参数位置:1Header 2Query |
| `key` | string | 否 | API Key |
| `service_token` | string | 否 | 服务 Token |
| `oauth_info` | string | 否 | OAuth 信息(JSON) |
| `tenant_id` | int64 | 是 | 租户ID |
| `sub_auth_type` | int32 | 否 | 授权子类型 |
| `project_id` | int64 | 否 | 项目ID |

**响应**:

```json
{
  "plugin_id": 1
}
```

### 代码方式注册插件

```http
POST /v1/plugin/register
Content-Type: application/json

{
  "ai_plugin": "{\"name\":\"天气插件\",...}",
  "openapi": "openapi: 3.0.0
info:
  title: Weather API...",
  "client_id": "client_id",
  "client_secret": "client_secret",
  "service_token": "token",
  "tenant_id": 1,
  "plugin_type": 1,
  "project_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `ai_plugin` | string | 否 | Plugin manifest JSON |
| `openapi` | string | 否 | OpenAPI3 YAML |
| `client_id` | string | 否 | OAuth Client ID |
| `client_secret` | string | 否 | OAuth Client Secret |
| `service_token` | string | 否 | 服务 Token |
| `tenant_id` | int64 | 否 | 租户ID |
| `plugin_type` | int32 | 否 | 插件类型 |
| `project_id` | int64 | 否 | 项目ID |

**响应**:

```json
{
  "plugin_id": 1,
  "openapi": "openapi: 3.0.0..."
}
```

### 获取插件详情

```http
POST /v1/plugin/info
Content-Type: application/json

{
  "plugin_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `plugin_id` | int64 | 是 | 插件ID |

**响应**:

```json
{
  "meta_info": {
    "name": "天气插件",
    "desc": "天气查询插件",
    "url": "https://...",
    "icon": {...},
    "auth_type": [1],
    "location": 1,
    "key": "xxx",
    "service_token": "xxx",
    "oauth_info": "{}"
  },
  "ai_plugin": "{...}",
  "openapi": "openapi: 3.0.0...",
  "has_update": false,
  "published": true,
  "creator": {
    "id": "1",
    "name": "开发者",
    "avatar_url": "...",
    "self": true
  }
}
```

### 获取插件(简单)

```http
GET /v1/plugin/detail?id={id}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 插件ID |

**响应**: GetPluginResponse 对象

### 更新插件

```http
POST /v1/plugin/update
Content-Type: application/json

{
  "id": 1,
  "name": "新名称",
  "description": "新描述",
  "icon": {"uri": "...", "url": "..."},
  "version": "1.0.0",
  "status": 4,
  "auth_config_json": "{}",
  "ai_plugin": "{}",
  "openapi": "openapi: 3.0.0..."
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 插件ID |
| `name` | string | 否 | 名称(可选) |
| `description` | string | 否 | 描述(可选) |
| `icon` | PluginIcon | 否 | 图标(可选) |
| `version` | string | 否 | 版本(可选) |
| `status` | int32 | 否 | 状态(可选) |
| `auth_config_json` | string | 否 | 授权配置(可选) |
| `ai_plugin` | string | 否 | Manifest(可选) |
| `openapi` | string | 否 | OpenAPI(可选) |

**响应**: 空

### 插件列表

```http
GET /v1/plugin/list?page=1&page_size=20&filter=&order_by=
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `page` | int32 | 否 | 页码 |
| `page_size` | int32 | 否 | 每页数量 |
| `filter` | string | 否 | 过滤条件 |
| `order_by` | string | 否 | 排序字段 |

**响应**:

```json
{
  "items": [GetPluginResponse...],
  "total": 100
}
```

### 删除插件

```http
POST /v1/plugin/delete
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 插件ID |

**响应**: 空

### 开发者插件列表

```http
POST /v1/plugin/dev_list
Content-Type: application/json

{
  "tenant_id": 1,
  "dev_id": 1,
  "status": [4],
  "page": 1,
  "page_size": 20,
  "order_by": 0,
  "publish_status": true,
  "name": "",
  "plugin_ids": [1, 2]
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `tenant_id` | int64 | 是 | 租户ID |
| `dev_id` | int64 | 是 | 开发者ID |
| `status` | int32[] | 否 | 状态过滤 |
| `page` | int32 | 否 | 页码 |
| `page_size` | int32 | 否 | 每页数量 |
| `order_by` | int32 | 否 | 排序方式:0创建时间 1更新时间 2发布时间 3热度 |
| `publish_status` | bool | 否 | 发布状态 |
| `name` | string | 否 | 名称搜索 |
| `plugin_ids` | int64[] | 否 | 指定插件ID列表 |

**响应**:

```json
{
  "plugins": [GetPluginResponse...],
  "total": 50
}
```

### 发布插件

```http
POST /v1/plugin/publish
Content-Type: application/json

{
  "plugin_id": 1,
  "privacy_status": true,
  "privacy_info": "隐私说明",
  "version_name": "1.0.0",
  "version_desc": "初始版本"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `plugin_id` | int64 | 是 | 插件ID |
| `privacy_status` | bool | 否 | 隐私状态 |
| `privacy_info` | string | 否 | 隐私信息 |
| `version_name` | string | 否 | 版本名称 |
| `version_desc` | string | 否 | 版本描述 |

**响应**:

```json
{
  "version_ts": "1709500800000"
}
```

## 工具管理

### 创建工具

```http
POST /v1/tool/create
Content-Type: application/json

{
  "plugin_id": 1,
  "name": "获取天气",
  "desc": "根据城市获取天气",
  "path": "/weather",
  "method": 1,
  "request_params": [],
  "response_params": [],
  "api_extend": {
    "auth_mode": 0
  }
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `plugin_id` | int64 | 是 | 插件ID |
| `name` | string | 是 | 工具名称 |
| `desc` | string | 是 | 工具描述 |
| `path` | string | 否 | HTTP 子路径 |
| `method` | int32 | 否 | HTTP 方法:1GET 2POST 3PUT 4DELETE 5PATCH |
| `request_params` | PluginAPIParameter[] | 否 | 请求参数 |
| `response_params` | PluginAPIParameter[] | 否 | 响应参数 |
| `api_extend` | APIExtend | 否 | 扩展信息 |

**响应**:

```json
{
  "api_id": "1"
}
```

### 批量创建工具

```http
POST /v1/tool/batch_create
Content-Type: application/json

{
  "plugin_id": 1,
  "ai_plugin": "{...}",
  "openapi": "openapi: 3.0.0...",
  "tenant_id": 1,
  "replace_same_paths": true
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `plugin_id` | int64 | 是 | 插件ID |
| `ai_plugin` | string | 是 | Manifest JSON |
| `openapi` | string | 是 | OpenAPI YAML |
| `tenant_id` | int64 | 是 | 租户ID |
| `replace_same_paths` | bool | 否 | 是否替换相同路径 |

**响应**:

```json
{
  "paths_duplicated": [Tool...],
  "paths_created": [Tool...],
  "edit_version": 1
}
```

### 获取工具列表

```http
POST /v1/tool/list
Content-Type: application/json

{
  "plugin_id": 1,
  "api_ids": ["1", "2"],
  "page": 1,
  "page_size": 20
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `plugin_id` | int64 | 是 | 插件ID |
| `api_ids` | string[] | 否 | 指定 API ID 列表 |
| `page` | int32 | 否 | 页码 |
| `page_size` | int32 | 否 | 每页数量 |

**响应**:

```json
{
  "tools": [Tool...],
  "total": 50
}
```

### 工具列表(简单)

```http
GET /v1/tool/list?plugin_id=1&page=1&page_size=20
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `plugin_id` | int64 | 是 | 插件ID |
| `page` | int32 | 否 | 页码 |
| `page_size` | int32 | 否 | 每页数量 |

**响应**:

```json
{
  "items": [Tool...],
  "total": 50
}
```

### 获取工具(简单)

```http
GET /v1/tool/detail?id={id}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 工具ID |

**响应**: Tool 对象

### 创建工具(简单)

```http
POST /v1/tool/create_simple
Content-Type: application/json

{
  "plugin_id": 1,
  "name": "新工具",
  "description": "工具描述",
  "api_schema_json": "{}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `plugin_id` | int64 | 是 | 插件ID |
| `name` | string | 是 | 工具名称 |
| `description` | string | 否 | 工具描述 |
| `api_schema_json` | string | 否 | API Schema(JSON) |

**响应**: 空

### 更新工具

```http
POST /v1/tool/update
Content-Type: application/json

{
  "plugin_id": 1,
  "api_id": 1,
  "name": "新名称",
  "desc": "新描述",
  "path": "/new_path",
  "method": 2,
  "request_params": [],
  "response_params": [],
  "api_extend": {},
  "debug_example": {
    "req_example": "{}",
    "resp_example": "{}"
  },
  "save_example": true
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `plugin_id` | int64 | 是 | 插件ID |
| `api_id` | int64 | 是 | API ID |
| `name` | string | 否 | 名称(可选) |
| `desc` | string | 否 | 描述(可选) |
| `path` | string | 否 | 路径(可选) |
| `method` | int32 | 否 | 方法(可选) |
| `request_params` | PluginAPIParameter[] | 否 | 请求参数(可选) |
| `response_params` | PluginAPIParameter[] | 否 | 响应参数(可选) |
| `api_extend` | APIExtend | 否 | 扩展信息(可选) |
| `debug_example` | DebugExample | 否 | 调试示例(可选) |
| `save_example` | bool | 否 | 是否保存示例 |

**响应**:

```json
{
  "edit_version": 1
}
```

### 更新工具(简单)

```http
POST /v1/tool/update_simple
Content-Type: application/json

{
  "id": 1,
  "name": "新名称",
  "description": "新描述",
  "api_schema_json": "{}",
  "status": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 工具ID |
| `name` | string | 否 | 名称(可选) |
| `description` | string | 否 | 描述(可选) |
| `api_schema_json` | string | 否 | API Schema(可选) |
| `status` | int32 | 否 | 状态(可选):1离线 2在线 |

**响应**: 空

### 删除工具

```http
POST /v1/tool/delete
Content-Type: application/json

{
  "plugin_id": 1,
  "api_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `plugin_id` | int64 | 是 | 插件ID |
| `api_id` | int64 | 是 | API ID |

**响应**: 空

### 删除工具(简单)

```http
POST /v1/tool/delete_simple
Content-Type: application/json

{
  "id": 1
}
```

### 调试工具

```http
POST /v1/tool/debug
Content-Type: application/json

{
  "plugin_id": 1,
  "api_id": 1,
  "parameters": "{\"city\":\"北京\"}",
  "operation": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `plugin_id` | int64 | 是 | 插件ID |
| `api_id` | int64 | 是 | API ID |
| `parameters` | string | 是 | 参数(JSON) |
| `operation` | int32 | 否 | 操作:1运行 2解析 |

**响应**:

```json
{
  "success": true,
  "resp": "{\"temperature\":25}",
  "raw_resp": "{\"temperature\":25,\"humidity\":60}",
  "raw_req": "GET /weather?city=北京",
  "reason": ""
}
```

## OAuth 授权

### 获取 OAuth Schema

```http
POST /v1/oauth/schema
```

**响应**:

```json
{
  "oauth_schema": "{}",
  "ide_conf": "{}"
}
```

### 获取 OAuth 状态

```http
POST /v1/oauth/status
Content-Type: application/json

{
  "plugin_id": 1
}
```

**响应**:

```json
{
  "is_oauth": true,
  "status": 1,
  "content": "https://oauth.example.com/authorize?..."
}
```

### 吊销授权 Token

```http
POST /v1/oauth/revoke
Content-Type: application/json

{
  "plugin_id": 1,
  "bot_id": 1
}
```

### 保存 OAuth Token

```http
POST /v1/oauth/save-token
Content-Type: application/json

{
  "plugin_id": 1,
  "access_token": "xxx",
  "refresh_token": "yyy",
  "expires_in": 3600
}
```

### 交换 OAuth Code

```http
POST /v1/oauth/exchange
Content-Type: application/json

{
  "plugin_id": 1,
  "code": "auth_code",
  "redirect_uri": "https://..."
}
```

### OAuth 回调

```http
GET /v1/oauth/callback?code=xxx&state=yyy
```

**响应**:

```json
{
  "confirm_code": "abc123"
}
```

### 获取插件 OAuth 信息

```http
POST /v1/oauth/confirm-info
Content-Type: application/json

{
  "confirm_code": "abc123"
}
```

**响应**:

```json
{
  "plugin_id": 1,
  "plugin_name": "示例插件",
  "plugin_icon": "icon.png"
}
```

### 确认 OAuth

```http
POST /v1/oauth/confirm
Content-Type: application/json

{
  "confirm_code": "abc123"
}
```

### 获取已授权 OAuth 插件列表

```http
POST /v1/oauth/queried-plugin-list
Content-Type: application/json

{
  "bot_id": 1
}
```

**响应**:

```json
{
  "oauth_plugin_list": [
    {
      "plugin_id": 1,
      "status": 1,
      "name": "插件名",
      "plugin_icon": "icon.png"
    }
  ]
}
```

## 编辑锁定

### 检查并锁定编辑

```http
POST /v1/plugin/lock_edit
Content-Type: application/json

{
  "plugin_id": 1
}
```

**响应**:

```json
{
  "occupied": false,
  "user": {
    "id": "1",
    "name": "开发者",
    "avatar_url": "...",
    "self": true
  },
  "seized": true
}
```

### 解锁编辑

```http
POST /v1/plugin/unlock_edit
Content-Type: application/json

{
  "plugin_id": 1
}
```

## Bot 默认参数

### 获取 Bot 默认参数

```http
POST /v1/plugin/bot-default-params
Content-Type: application/json

{
  "bot_id": 1,
  "plugin_id": 1,
  "api_name": "get_weather"
}
```

**响应**:

```json
{
  "request_params": [PluginAPIParameter...],
  "response_params": [PluginAPIParameter...]
}
```

### 更新 Bot 默认参数

```http
POST /v1/plugin/bot-default-params/update
Content-Type: application/json

{
  "bot_id": 1,
  "plugin_id": 1,
  "api_id": 1,
  "request_params": [],
  "response_params": []
}
```

## 版本管理

### 获取下一个版本号

```http
POST /v1/plugin/next_version
Content-Type: application/json

{
  "plugin_id": 1,
  "tenant_id": 1
}
```

**响应**:

```json
{
  "next_version_name": "1.1.0"
}
```

### 创建插件版本

```http
POST /v1/plugin-version/create
Content-Type: application/json

{
  "plugin_id": 1,
  "manifest_json": "{}",
  "openapi_json": "{}",
  "change_log": "版本更新说明"
}
```

### 获取插件版本详情

```http
GET /v1/plugin-version/detail?id={id}
```

**响应**: PluginVersion 对象

### 插件版本列表

```http
GET /v1/plugin-version/list?plugin_id=1&page=1&page_size=20
```

**响应**:

```json
{
  "items": [PluginVersion...],
  "total": 10
}
```

### 创建工具版本

```http
POST /v1/tool-version/create
Content-Type: application/json

{
  "tool_id": 1,
  "config_json": "{}",
  "change_log": "版本说明"
}
```

### 获取工具版本详情

```http
GET /v1/tool-version/detail?id={id}
```

**响应**: ToolVersion 对象

### 工具版本列表

```http
GET /v1/tool-version/list?tool_id=1&page=1&page_size=20
```

**响应**:

```json
{
  "items": [ToolVersion...],
  "total": 10
}
```

## 协议转换

### 转换为 OpenAPI

```http
POST /v1/plugin/convert
Content-Type: application/json

{
  "data": "原始数据",
  "plugin_name": "插件名",
  "plugin_url": "https://...",
  "tenant_id": 1
}
```

**响应**:

```json
{
  "openapi": "openapi: 3.0.0...",
  "ai_plugin": "{...}"
}
```

## 数据模型

### GetPluginResponse

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 插件ID |
| `tenant_id` | int64 | 租户ID |
| `name` | string | 名称 |
| `description` | string | 描述 |
| `icon` | PluginIcon | 图标 |
| `plugin_type` | int32 | 类型 |
| `status` | int32 | 状态 |
| `version_ts` | string | 版本时间戳 |
| `version_name` | string | 版本名称 |
| `auth_type` | int32[] | 授权类型列表 |
| `auth_config_json` | string | 授权配置 |
| `creator` | Creator | 创建者 |
| `statistic_data` | PluginStatisticData | 统计数据 |
| `product_status` | int32 | 产品状态 |
| `creation_method` | int32 | 创建方式 |
| `is_official` | bool | 是否官方 |
| `project_id` | string | 项目ID |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

### Tool

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 工具ID |
| `plugin_id` | int64 | 插件ID |
| `name` | string | 名称 |
| `desc` | string | 描述 |
| `path` | string | HTTP 子路径 |
| `method` | int32 | HTTP 方法 |
| `request_params` | PluginAPIParameter[] | 请求参数 |
| `response_params` | PluginAPIParameter[] | 响应参数 |
| `online_status` | int32 | 上线状态 |
| `debug_status` | int32 | 调试状态 |
| `debug_example` | DebugExample | 调试示例 |
| `api_extend` | APIExtend | 扩展信息 |
| `run_mode` | int32 | 运行模式 |
| `function_name` | string | 函数名 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

### PluginAPIParameter

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | string | 参数ID |
| `name` | string | 参数名 |
| `desc` | string | 描述 |
| `type` | int32 | 类型:1string 2integer 3number 4object 5array 6bool |
| `sub_type` | int32 | 子类型(数组时) |
| `location` | int32 | 位置:1path 2query 3body 4header |
| `is_required` | bool | 是否必填 |
| `sub_parameters` | PluginAPIParameter[] | 子参数 |
| `global_default` | string | 全局默认值 |
| `global_disable` | bool | 全局禁用 |
| `local_default` | string | 本地默认值 |
| `local_disable` | bool | 本地禁用 |
| `variable_ref` | string | 引用变量key |

### PluginVersion

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 版本ID |
| `tenant_id` | int64 | 租户ID |
| `plugin_id` | int64 | 插件ID |
| `version_number` | int32 | 版本号 |
| `manifest_json` | string | Manifest |
| `openapi_json` | string | OpenAPI |
| `change_log` | string | 变更日志 |
| `published_by` | int64 | 发布者 |
| `published_at` | timestamp | 发布时间 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

### ToolVersion

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 版本ID |
| `tenant_id` | int64 | 租户ID |
| `tool_id` | int64 | 工具ID |
| `version_number` | int32 | 版本号 |
| `config_json` | string | 配置JSON |
| `change_log` | string | 变更日志 |
| `published_by` | int64 | 发布者 |
| `published_at` | timestamp | 发布时间 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `PLUGIN_NOT_FOUND` | 404 | 插件不存在 |
| `PLUGIN_ALREADY_EXISTS` | 409 | 插件已存在 |
| `TOOL_NOT_FOUND` | 404 | 工具不存在 |
| `OAUTH_FAILED` | 401 | OAuth 授权失败 |
| `DEBUG_FAILED` | 500 | 调试失败 |
| `EDIT_LOCKED` | 423 | 编辑被锁定 |
| `VERSION_CONFLICT` | 409 | 版本冲突 |

---

**相关文档**:
- [Agent API](./agent.md)
- [集成 API](./integration.md)

---

**更新时间**: 2026-06-09
