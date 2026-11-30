# Playground API

Playground 相关接口,用于草稿机器人的编辑和预览。

## 概述

Playground 模块提供了草稿机器人的信息和配置管理能力,用于在正式发布前测试和调试机器人行为。可以获取和更新草稿配置,以及获取开场白内容。

## Draft Bot 管理

### 获取草稿机器人信息

```http
POST /v1/playground_api/draftbot/get_draft_bot_info
Content-Type: application/json

{
  "bot_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `bot_id` | int64 | 是 | 机器人ID |

**响应**:

```json
{
  "data": {
    "bot_id": 1,
    "name": "智能客服",
    "description": "24小时在线客服",
    "icon_uri": "bot_icon.png",
    "model_info": "{}",
    "prompt_info": "{}",
    "plugin_info_list": "[]",
    "workflow_info_list": "[]",
    "onboarding_info": "{}",
    "knowledge": "{}",
    "variable_list": "[]",
    "database_list": "[]",
    "suggest_reply_info": "{}",
    "status": 1
  }
}
```

### 更新草稿机器人信息

```http
POST /v1/playground_api/draftbot/update_draft_bot_info
Content-Type: application/json

{
  "bot_info": {
    "bot_id": 1,
    "name": "新名称",
    "description": "新描述",
    "icon_uri": "new_icon.png",
    "model_info": "{}",
    "prompt_info": "{}",
    "plugin_info_list": "[]",
    "workflow_info_list": "[]",
    "onboarding_info": "{}",
    "knowledge": "{}",
    "variable_list": "[]",
    "database_list": "[]",
    "suggest_reply_info": "{}",
    "status": 1
  }
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `bot_info` | DraftBotInfo | 是 | 机器人信息对象 |

**响应**:

```json
{
  "data": DraftBotInfo
}
```

## 开场白管理

### 获取开场白内容

```http
POST /v1/playground/get_onboarding
Content-Type: application/json

{
  "bot_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `bot_id` | int64 | 是 | 机器人ID |

**响应**:

```json
{
  "data": {
    "prologue": "你好！我是智能客服助手，有什么可以帮您的吗？",
    "suggested_questions": [
      "你们有哪些产品？",
      "如何联系客服？",
      "退款流程是什么？"
    ]
  }
}
```

## 数据模型

### DraftBotInfo

| 字段 | 类型 | 说明 |
|------|------|------|
| `bot_id` | int64 | 机器人ID |
| `name` | string | 机器人名称 |
| `description` | string | 机器人描述 |
| `icon_uri` | string | 图标 URI |
| `model_info` | string | 模型配置(JSON) |
| `prompt_info` | string | 提示词配置(JSON) |
| `plugin_info_list` | string | 插件列表(JSON) |
| `workflow_info_list` | string | 工作流列表(JSON) |
| `onboarding_info` | string | 开场白配置(JSON) |
| `knowledge` | string | 知识库配置(JSON) |
| `variable_list` | string | 变量列表(JSON) |
| `database_list` | string | 数据库列表(JSON) |
| `suggest_reply_info` | string | 推荐回复配置(JSON) |
| `status` | int32 | 状态 |

### OnboardingContent

| 字段 | 类型 | 说明 |
|------|------|------|
| `prologue` | string | 开场白文本 |
| `suggested_questions` | string[] | 建议问题列表 |

## 使用场景

### 草稿编辑流程

```javascript
// 1. 获取草稿配置
const draftInfo = await fetch('/v1/playground_api/draftbot/get_draft_bot_info', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ bot_id: 1 })
});

// 2. 修改配置
const updatedInfo = {
  ...draftInfo.data,
  name: "新版客服",
  prompt_info: JSON.stringify({ system_prompt: "你是一个 helpful 助手" })
};

// 3. 保存草稿
await fetch('/v1/playground_api/draftbot/update_draft_bot_info', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ bot_info: updatedInfo })
});

// 4. 获取开场白
const onboarding = await fetch('/v1/playground/get_onboarding', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ bot_id: 1 })
});
```

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `BOT_NOT_FOUND` | 404 | 机器人不存在 |
| `BOT_NOT_DRAFT` | 400 | 该机器人不是草稿状态 |
| `UPDATE_FAILED` | 500 | 更新失败 |
| `INVALID_BOT_INFO` | 400 | 无效的机器人信息 |

---

**相关文档**:
- [Agent API](./agent.md)
- [会话 API](./conversation.md)

---

**更新时间**: 2026-06-09
