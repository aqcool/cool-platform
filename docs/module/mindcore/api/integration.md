# Integration API

集成(Integration)管理相关接口,用于配置和管理第三方服务集成。

## 概述

Integration 模块提供了与各种第三方服务的集成能力,包括:LLM 模型服务、图片生成、语音识别、网络搜索、Git 仓库、飞书、微信等。支持配置连接参数、密钥管理、连接测试等功能。

## 集成目录

### 获取集成目录列表

```http
GET /v1/integration/catalog?category=&integration_type=
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `category` | string | 否 | 分类过滤: internal/external/git |
| `integration_type` | string | 否 | 类型过滤: model/image_gen/speech/web_search/git/feishu/wechat |

**响应**:

```json
{
  "items": [
    {
      "integration_type": "model",
      "integration_name": "OpenAI",
      "integration_description": "OpenAI GPT 模型服务",
      "category": "internal",
      "provider_type": "openai",
      "provider_key": "openai_standard",
      "configurable": true,
      "config_schema": "{}",
      "secret_schema": "{}",
      "item_schema": "{}",
      "provider_name": "OpenAI",
      "provider_description": "OpenAI API 服务"
    }
  ]
}
```

## 基础 CRUD

### 创建集成

```http
POST /v1/integration/create
Content-Type: application/json

{
  "integration_type": "model",
  "name": "我的 OpenAI",
  "description": "自定义 OpenAI 配置",
  "provider_type": "openai",
  "config": "{\"base_url\":\"https://api.openai.com\"}",
  "secret": "{\"api_key\":\"sk-xxx\"}",
  "provider_key": "custom_openai",
  "metadata": "{}",
  "items": [
    {
      "item_key": "gpt-4",
      "name": "GPT-4",
      "description": "GPT-4 模型",
      "status": 1,
      "is_default": true,
      "priority": 1,
      "data": "{\"max_tokens\":4096}"
    }
  ]
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `integration_type` | string | 是 | 集成类型 |
| `name` | string | 是 | 集成名称 |
| `description` | string | 否 | 集成描述 |
| `provider_type` | string | 是 | Provider 类型 |
| `config` | string | 否 | 连接配置(JSON,非敏感) |
| `secret` | string | 否 | 密钥配置(JSON,敏感) |
| `provider_key` | string | 否 | Provider 区分键 |
| `metadata` | string | 否 | 元数据(JSON) |
| `items` | CreateIntegrationItemRequest[] | 否 | 集成子项列表 |

**响应**: Integration 对象

### 获取集成详情

```http
GET /v1/integration/detail?id={id}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 集成ID |

**响应**: Integration 对象

### 更新集成

```http
POST /v1/integration/update
Content-Type: application/json

{
  "id": 1,
  "name": "新名称",
  "description": "新描述",
  "config": "{}",
  "secret": "{}",
  "status": 1,
  "provider_key": "new_key",
  "metadata": "{}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 集成ID |
| `name` | string | 否 | 集成名称(可选) |
| `description` | string | 否 | 描述(可选) |
| `config` | string | 否 | 连接配置(可选) |
| `secret` | string | 否 | 密钥配置(可选) |
| `status` | int32 | 否 | 状态(可选) |
| `provider_key` | string | 否 | Provider 区分键(可选) |
| `metadata` | string | 否 | 元数据(可选) |

**响应**: Integration 对象

### 集成列表

```http
GET /v1/integration/list?page=1&page_size=20&category=&integration_type=&status=&keyword=&provider_type=
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `page` | int32 | 否 | 页码,默认 1 |
| `page_size` | int32 | 否 | 每页数量,默认 20 |
| `category` | string | 否 | 分类过滤 |
| `integration_type` | string | 否 | 类型过滤 |
| `status` | int32 | 否 | 状态过滤 |
| `keyword` | string | 否 | 关键字搜索 |
| `provider_type` | string | 否 | Provider 类型过滤 |

**响应**:

```json
{
  "items": [Integration...],
  "total": 100
}
```

### 删除集成

```http
POST /v1/integration/delete
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 集成ID |

**响应**: Integration 对象

### 测试集成连接

```http
POST /v1/integration/test
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 集成ID |

**响应**:

```json
{
  "success": true,
  "message": "连接成功",
  "error_code": "",
  "latency_ms": 150
}
```

## 集成子项

### 获取集成子项列表

```http
GET /v1/integration/item/list?integration_id=1
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `integration_id` | int64 | 是 | 集成ID |

**响应**:

```json
{
  "items": [IntegrationItem...],
  "total": 10
}
```

### 创建集成子项

```http
POST /v1/integration/item/create
Content-Type: application/json

{
  "integration_id": 1,
  "item_key": "gpt-4-turbo",
  "name": "GPT-4 Turbo",
  "description": "更快的 GPT-4",
  "status": 1,
  "is_default": false,
  "priority": 2,
  "data": "{\"max_tokens\":4096,\"temperature\":0.7}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `integration_id` | int64 | 否 | 集成ID |
| `item_key` | string | 是 | 子项键名 |
| `name` | string | 是 | 子项名称 |
| `description` | string | 否 | 子项描述 |
| `status` | int32 | 否 | 状态 |
| `is_default` | bool | 否 | 是否默认 |
| `priority` | int32 | 否 | 优先级 |
| `data` | string | 否 | 子项数据(JSON) |

**响应**: IntegrationItem 对象

### 更新集成子项

```http
POST /v1/integration/item/update
Content-Type: application/json

{
  "id": 1,
  "item_key": "gpt-4-turbo",
  "name": "GPT-4 Turbo (更新)",
  "description": "更快的 GPT-4",
  "status": 1,
  "is_default": true,
  "priority": 1,
  "data": "{}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 子项ID |
| `item_key` | string | 否 | 子项键名(可选) |
| `name` | string | 否 | 子项名称(可选) |
| `description` | string | 否 | 描述(可选) |
| `status` | int32 | 否 | 状态(可选) |
| `is_default` | bool | 否 | 是否默认(可选) |
| `priority` | int32 | 否 | 优先级(可选) |
| `data` | string | 否 | 数据(可选) |

**响应**: IntegrationItem 对象

### 删除集成子项

```http
POST /v1/integration/item/delete
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 子项ID |

**响应**: IntegrationItem 对象

### 设置默认集成子项

```http
POST /v1/integration/item/set-default
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 子项ID |

**响应**: IntegrationItem 对象

## 数据模型

### Integration

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 集成ID |
| `tenant_id` | int64 | 租户ID |
| `category` | string | 分类: internal/external/git |
| `integration_type` | string | 集成类型: model/image_gen/speech/web_search/git/feishu/wechat |
| `provider_type` | string | Provider 类型 |
| `provider_key` | string | Provider 区分键 |
| `name` | string | 集成名称 |
| `description` | string | 集成描述 |
| `config` | string | 连接配置(JSON,非敏感) |
| `secret` | string | 密钥配置(JSON,敏感,脱敏展示) |
| `status` | int32 | 状态:0未配置 1已配置 2已禁用 3连接错误 |
| `last_test_status` | int32 | 上次测试状态:0未测试 1成功 2失败 |
| `last_test_message` | string | 上次测试消息 |
| `last_test_at` | timestamp | 上次测试时间 |
| `last_error_code` | string | 最后错误码 |
| `metadata` | string | 元数据 |
| `items` | IntegrationItem[] | 集成子项列表 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

### IntegrationItem

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 子项ID |
| `tenant_id` | int64 | 租户ID |
| `integration_id` | int64 | 集成ID |
| `item_key` | string | 子项键名 |
| `name` | string | 子项名称 |
| `description` | string | 子项描述 |
| `status` | int32 | 状态 |
| `is_default` | bool | 是否默认 |
| `priority` | int32 | 优先级 |
| `data` | string | 子项数据(JSON) |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

### IntegrationCatalogItem

| 字段 | 类型 | 说明 |
|------|------|------|
| `integration_type` | string | 集成类型 |
| `integration_name` | string | 集成名称 |
| `integration_description` | string | 集成描述 |
| `category` | string | 分类 |
| `provider_type` | string | Provider 类型 |
| `provider_key` | string | Provider 区分键 |
| `configurable` | bool | 是否可配置 |
| `config_schema` | string | 配置字段定义(JSON) |
| `secret_schema` | string | 密钥配置字段定义(JSON) |
| `item_schema` | string | 子项字段定义(JSON) |
| `provider_name` | string | Provider 名称 |
| `provider_description` | string | Provider 描述 |

## 模型服务配置

### LLMSharedConfig

```json
{
  "base_url": "https://api.openai.com",
  "timeout": 60
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| `base_url` | string | API 基础 URL |
| `timeout` | int32 | 超时时间(秒) |

### LLMSharedSecret

```json
{
  "api_key": "sk-xxx",
  "org_id": "org-xxx"
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| `api_key` | string | API Key |
| `org_id` | string | Organization ID(可选) |

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `INTEGRATION_NOT_FOUND` | 404 | 集成不存在 |
| `INTEGRATION_ALREADY_EXISTS` | 409 | 集成已存在 |
| `ITEM_NOT_FOUND` | 404 | 子项不存在 |
| `TEST_CONNECTION_FAILED` | 500 | 连接测试失败 |
| `INVALID_CONFIG` | 400 | 配置无效 |
| `INVALID_SECRET` | 400 | 密钥无效 |
| `PROVIDER_NOT_SUPPORTED` | 400 | 不支持的 Provider |

---

**相关文档**:
- [Agent API](./agent.md)
- [插件 API](./plugin.md)

---

**更新时间**: 2026-06-09
