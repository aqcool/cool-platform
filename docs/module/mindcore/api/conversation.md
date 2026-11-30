# Conversation API

会话(Conversation)和消息(Message)相关接口,用于管理用户与 Agent 的对话。

## 概述

Conversation 代表用户与 Agent 的一次完整对话会话,Message 则是会话中的单条消息。支持文本、工具调用、工具结果等多种消息类型。

## 会话管理

### 创建会话

```http
POST /v1/conversation/create
Content-Type: application/json

{
  "app_id": 1,
  "agent_id": 1,
  "title": "新会话",
  "context_json": "{}",
  "workflow_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `app_id` | int64 | 否 | 应用ID |
| `agent_id` | int64 | 否 | Agent ID |
| `title` | string | 否 | 会话标题 |
| `context_json` | string | 否 | 上下文数据(JSON) |
| `workflow_id` | int64 | 否 | 工作流ID |

**响应**: Conversation 对象

### 获取会话详情

```http
GET /v1/conversation/detail?id={id}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 会话ID |

**响应**: Conversation 对象

### 更新会话

```http
POST /v1/conversation/update
Content-Type: application/json

{
  "id": 1,
  "title": "修改后的标题",
  "context_json": "{}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 会话ID |
| `title` | string | 否 | 会话标题(可选) |
| `context_json` | string | 否 | 上下文数据(可选) |

**响应**: Conversation 对象

### 会话列表

```http
GET /v1/conversation/list?page=1&page_size=20&filter=&order_by=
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
  "items": [Conversation...],
  "total": 100
}
```

### 删除会话

```http
POST /v1/conversation/delete
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 会话ID |

**响应**: Conversation 对象

### 清空会话历史

```http
POST /v1/conversation/clear
Content-Type: application/json

{
  "conversation_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `conversation_id` | int64 | 是 | 会话ID |

**响应**:

```json
{
  "conversation_id": 1,
  "new_section_id": 1
}
```

## 消息管理

### 发送消息

```http
POST /v1/message/send
Content-Type: application/json

{
  "conversation_id": 1,
  "content": "你好",
  "content_type": "text"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `conversation_id` | int64 | 是 | 会话ID |
| `content` | string | 是 | 消息内容 |
| `content_type` | string | 否 | 内容类型: text/image/file 等 |

**响应**:

```json
{
  "user_message": Message,
  "assistant_message": Message,
  "run_id": 1
}
```

**说明**: 
- 该接口发起一次对话请求
- 返回用户的提问消息和助手的回复消息
- `run_id` 用于追踪本次对话的执行流程

### 消息列表

```http
GET /v1/message/list?conversation_id=1&page=1&page_size=20&order_by=
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `conversation_id` | int64 | 是 | 会话ID |
| `page` | int32 | 否 | 页码,默认 1 |
| `page_size` | int32 | 否 | 每页数量,默认 20 |
| `order_by` | string | 否 | 排序字段 |

**响应**:

```json
{
  "items": [Message...],
  "total": 100
}
```

## SSE 流式响应

### 流式发送消息

```http
POST /v1/message/send/stream
Content-Type: application/json
Accept: text/event-stream

{
  "conversation_id": 1,
  "content": "你好",
  "content_type": "text"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `conversation_id` | int64 | 是 | 会话ID |
| `content` | string | 是 | 消息内容 |
| `content_type` | string | 否 | 内容类型 |

**响应格式** (SSE):

```text
event: message
data: {"type":"start","run_id":1}

event: message
data: {"type":"token","content":"你"}

event: message
data: {"type":"token","content":"好"}

event: message
data: {"type":"tool_call","tool_name":"search","parameters":{}}

event: message
data: {"type":"tool_result","result":{}}

event: message
data: {"type":"end","message_id":123}
```

**事件类型说明**:

| 事件类型 | 说明 |
|----------|------|
| `start` | 开始生成响应 |
| `token` | 生成内容片段 |
| `tool_call` | 调用工具 |
| `tool_result` | 工具返回结果 |
| `error` | 发生错误 |
| `end` | 响应结束 |

## 数据模型

### Conversation

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 会话ID |
| `tenant_id` | int64 | 租户ID |
| `app_id` | int64 | 应用ID |
| `agent_id` | int64 | Agent ID |
| `user_id` | int64 | 用户ID |
| `title` | string | 会话标题 |
| `status` | int32 | 状态:1正常 2已结束 3已删除 |
| `context_json` | string | 上下文数据(JSON) |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |
| `workflow_id` | int64 | 工作流ID |

### Message

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 消息ID |
| `tenant_id` | int64 | 租户ID |
| `conversation_id` | int64 | 会话ID |
| `role` | string | 角色: user/assistant/system/tool |
| `type` | int32 | 类型:1文本 2工具调用 3工具结果 |
| `content` | string | 消息内容 |
| `tool_call_json` | string | 工具调用信息(JSON) |
| `token_usage_json` | string | Token 使用信息(JSON) |
| `created_at` | timestamp | 创建时间 |

**Message 类型说明**:

| 类型值 | 说明 |
|--------|------|
| `1` | 文本消息 |
| `2` | 工具调用消息 |
| `3` | 工具结果消息 |

**角色说明**:

| 角色 | 说明 |
|------|------|
| `user` | 用户发送的消息 |
| `assistant` | 助手生成的回复 |
| `system` | 系统消息 |
| `tool` | 工具返回结果 |

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `CONVERSATION_NOT_FOUND` | 404 | 会话不存在 |
| `CONVERSATION_CLOSED` | 400 | 会话已关闭 |
| `MESSAGE_EMPTY` | 400 | 消息内容为空 |
| `AGENT_NOT_AVAILABLE` | 503 | Agent 暂不可用 |
| `RATE_LIMIT_EXCEEDED` | 429 | 请求频率超限 |
| `CONTEXT_TOO_LONG` | 400 | 上下文长度超限 |

## 使用示例

### 完整对话流程

```javascript
// 1. 创建会话
const conversation = await fetch('/v1/conversation/create', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    agent_id: 1,
    title: '咨询会话'
  })
});

// 2. 发送消息
const response = await fetch('/v1/message/send', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    conversation_id: conversation.id,
    content: '你好,请问你们有什么服务?'
  })
});

// 3. 流式对话
const eventSource = new EventSource(
  `/v1/message/send/stream?conversation_id=${conversation.id}&content=你好`
);

eventSource.onmessage = (event) => {
  const data = JSON.parse(event.data);
  if (data.type === 'token') {
    appendText(data.content);
  }
};
```

---

**相关文档**:
- [Agent API](./agent.md)
- [工作流 API](./workflow.md)

---

**更新时间**: 2026-06-09
