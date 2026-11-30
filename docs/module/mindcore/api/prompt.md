# Prompt API

提示词(Prompt)相关接口,用于管理可复用的提示词模板。

## 概述

Prompt 模块提供了提示词模板的管理能力,支持创建、更新、删除和查询提示词。提示词可以被 Agent 引用,用于定义系统提示词或角色设定。

## 基础 CRUD

### 创建提示词

```http
POST /v1/prompt/create
Content-Type: application/json

{
  "name": "客服助手",
  "prompt_text": "你是一个专业的客服助手,帮助用户解答产品相关问题。请保持友好、专业的态度。",
  "description": "用于客服场景的提示词模板",
  "owner_id": 1,
  "creator_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | 是 | 提示词名称 |
| `prompt_text` | string | 是 | 提示词内容 |
| `description` | string | 否 | 提示词描述 |
| `owner_id` | int64 | 否 | 负责人ID |
| `creator_id` | int64 | 否 | 创建者ID |

**响应**: 空

### 获取提示词详情

```http
GET /v1/prompt/detail?id={id}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 提示词ID |

**响应**: GetPromptResponse 对象

### 更新提示词

```http
POST /v1/prompt/update
Content-Type: application/json

{
  "id": 1,
  "name": "新名称",
  "description": "新描述",
  "prompt_text": "更新后的提示词内容",
  "owner_id": 2,
  "status": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 提示词ID |
| `name` | string | 否 | 名称(可选) |
| `description` | string | 否 | 描述(可选) |
| `prompt_text` | string | 否 | 内容(可选) |
| `owner_id` | int64 | 否 | 负责人ID(可选) |
| `status` | int32 | 否 | 状态(可选) |

**响应**: 空

### 提示词列表

```http
GET /v1/prompt/list?page=1&page_size=20&filter=&order_by=&name=&keyword=
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `page` | int32 | 否 | 页码,默认 1 |
| `page_size` | int32 | 否 | 每页数量,默认 20 |
| `filter` | string | 否 | 过滤条件 |
| `order_by` | string | 否 | 排序字段 |
| `name` | string | 否 | 名称搜索 |
| `keyword` | string | 否 | 关键词搜索 |

**响应**:

```json
{
  "items": [GetPromptResponse...],
  "total": 100
}
```

### 删除提示词

```http
POST /v1/prompt/delete
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 提示词ID |

**响应**: 空

## 数据模型

### GetPromptResponse

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 提示词ID |
| `tenant_id` | int64 | 租户ID |
| `name` | string | 提示词名称 |
| `description` | string | 提示词描述 |
| `prompt_text` | string | 提示词内容 |
| `owner_id` | int64 | 负责人ID |
| `status` | int32 | 状态 |
| `creator_id` | int64 | 创建者ID |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

## 状态说明

| 值 | 说明 |
|----|------|
| `0` | 禁用 |
| `1` | 启用 |

## 使用示例

### 创建并使用提示词

```javascript
// 1. 创建提示词
await fetch('/v1/prompt/create', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    name: "销售助手",
    prompt_text: "你是一个专业的销售顾问,帮助客户选择合适的产品。",
    description: "销售场景提示词"
  })
});

// 2. 获取提示词列表
const prompts = await fetch('/v1/prompt/list?page=1&page_size=10');

// 3. 更新提示词
await fetch('/v1/prompt/update', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    id: 1,
    prompt_text: "更新后的提示词内容"
  })
});
```

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `PROMPT_NOT_FOUND` | 404 | 提示词不存在 |
| `PROMPT_ALREADY_EXISTS` | 409 | 提示词已存在 |
| `PROMPT_TEXT_TOO_LONG` | 400 | 提示词内容过长 |
| `INVALID_PROMPT` | 400 | 无效的提示词 |

---

**相关文档**:
- [Agent API](./agent.md)
- [工作流 API](./workflow.md)

---

**更新时间**: 2026-06-09
