# Shortcut API

快捷命令(Shortcut Command)相关接口,用于管理 Agent 的快捷指令。

## 概述

Shortcut 模块提供了快捷命令管理能力,允许为 Agent 定义快速触发的命令。快捷命令可以关联工作流、插件工具或其他操作,方便用户快速执行特定功能。

## 快捷命令类型

### SendType 枚举

| 值 | 说明 |
|----|------|
| `0` | 文本发送 |
| `1` | 卡片发送 |
| `2` | 模板发送 |

### ToolType 枚举

| 值 | 说明 |
|----|------|
| `0` | 默认工具 |
| `1` | 插件工具 |
| `2` | 工作流工具 |

### Source 枚举

| 值 | 说明 |
|----|------|
| `0` | 系统创建 |
| `1` | 用户创建 |
| `2` | 导入 |

## 基础 CRUD

### 创建快捷命令

```http
POST /v1/shortcut-command/create
Content-Type: application/json

{
  "agent_id": 1,
  "object_id": 1,
  "command_id": 1001,
  "command_name": "查询天气",
  "shortcut_command": "/weather",
  "description": "快速查询指定城市的天气",
  "send_type": 1,
  "tool_type": 2,
  "work_flow_id": 1,
  "plugin_id": 0,
  "plugin_tool_name": "",
  "template_query": "请查询{city}的天气",
  "components": "{}",
  "card_schema": "{}",
  "tool_info": "{}",
  "shortcut_icon": "weather_icon.png",
  "plugin_tool_id": 0,
  "source": 1,
  "trigger_keywords": "天气,温度",
  "command_json": "{\"inputs\":[{\"name\":\"city\",\"type\":\"string\"}]}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |
| `object_id` | int64 | 否 | 对象ID |
| `command_id` | int64 | 否 | 命令ID |
| `command_name` | string | 是 | 命令名称 |
| `shortcut_command` | string | 否 | 快捷命令(如 /weather) |
| `description` | string | 否 | 命令描述 |
| `send_type` | int32 | 否 | 发送类型 |
| `tool_type` | int32 | 否 | 工具类型 |
| `work_flow_id` | int64 | 否 | 关联工作流ID |
| `plugin_id` | int64 | 否 | 关联插件ID |
| `plugin_tool_name` | string | 否 | 插件工具名称 |
| `template_query` | string | 否 | 模板查询文本 |
| `components` | string | 否 | 组件配置(JSON) |
| `card_schema` | string | 否 | 卡片Schema(JSON) |
| `tool_info` | string | 否 | 工具信息(JSON) |
| `shortcut_icon` | string | 否 | 快捷命令图标 |
| `plugin_tool_id` | int64 | 否 | 插件工具ID |
| `source` | int32 | 否 | 来源 |
| `trigger_keywords` | string | 否 | 触发关键词(逗号分隔) |
| `command_json` | string | 否 | 命令配置(JSON) |

**响应**: ShortcutCommand 对象

### 获取快捷命令详情

```http
GET /v1/shortcut-command/detail?id={id}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 快捷命令ID |

**响应**: ShortcutCommand 对象

### 更新快捷命令

```http
POST /v1/shortcut-command/update
Content-Type: application/json

{
  "id": 1,
  "command_name": "查询天气(更新)",
  "shortcut_command": "/weather",
  "description": "更新后的描述",
  "send_type": 1,
  "tool_type": 2,
  "work_flow_id": 1,
  "plugin_id": 0,
  "plugin_tool_name": "",
  "template_query": "请查询{city}的天气预报",
  "components": "{}",
  "card_schema": "{}",
  "tool_info": "{}",
  "status": 1,
  "shortcut_icon": "new_weather_icon.png",
  "plugin_tool_id": 0,
  "source": 1,
  "trigger_keywords": "天气,温度,预报",
  "command_json": "{}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 快捷命令ID |
| `command_name` | string | 否 | 命令名称(可选) |
| `shortcut_command` | string | 否 | 快捷命令(可选) |
| `description` | string | 否 | 描述(可选) |
| `send_type` | int32 | 否 | 发送类型(可选) |
| `tool_type` | int32 | 否 | 工具类型(可选) |
| `work_flow_id` | int64 | 否 | 工作流ID(可选) |
| `plugin_id` | int64 | 否 | 插件ID(可选) |
| `plugin_tool_name` | string | 否 | 插件工具名称(可选) |
| `template_query` | string | 否 | 模板查询(可选) |
| `components` | string | 否 | 组件配置(可选) |
| `card_schema` | string | 否 | 卡片Schema(可选) |
| `tool_info` | string | 否 | 工具信息(可选) |
| `status` | int32 | 否 | 状态(可选) |
| `shortcut_icon` | string | 否 | 图标(可选) |
| `plugin_tool_id` | int64 | 否 | 插件工具ID(可选) |
| `source` | int32 | 否 | 来源(可选) |
| `trigger_keywords` | string | 否 | 触发关键词(可选) |
| `command_json` | string | 否 | 命令配置(可选) |

**响应**: ShortcutCommand 对象

### 快捷命令列表

```http
GET /v1/shortcut-command/list?agent_id=1&is_online=-1&page=1&page_size=20
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |
| `is_online` | int32 | 否 | 是否在线:-1=全部 0=草稿 1=在线 |
| `page` | int32 | 否 | 页码,默认 1 |
| `page_size` | int32 | 否 | 每页数量,默认 20 |

**响应**:

```json
{
  "items": [ShortcutCommand...],
  "total": 50
}
```

### 删除快捷命令

```http
POST /v1/shortcut-command/delete
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 快捷命令ID |

**响应**: ShortcutCommand 对象

## 数据模型

### ShortcutCommand

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 快捷命令ID |
| `object_id` | int64 | 对象ID |
| `command_id` | int64 | 命令ID |
| `command_name` | string | 命令名称 |
| `shortcut_command` | string | 快捷命令(如 /weather) |
| `description` | string | 命令描述 |
| `send_type` | int32 | 发送类型 |
| `tool_type` | int32 | 工具类型 |
| `work_flow_id` | int64 | 关联工作流ID |
| `plugin_id` | int64 | 关联插件ID |
| `plugin_tool_name` | string | 插件工具名称 |
| `template_query` | string | 模板查询文本 |
| `components` | string | 组件配置(JSON) |
| `card_schema` | string | 卡片Schema(JSON) |
| `tool_info` | string | 工具信息(JSON) |
| `status` | int32 | 状态 |
| `creator_id` | int64 | 创建者ID |
| `is_online` | int32 | 是否在线:0草稿 1在线 |
| `agent_id` | int64 | Agent ID |
| `shortcut_icon` | string | 快捷命令图标 |
| `plugin_tool_id` | int64 | 插件工具ID |
| `source` | int32 | 来源:0系统 1用户 2导入 |
| `trigger_keywords` | string | 触发关键词(逗号分隔) |
| `command_json` | string | 命令配置(JSON) |
| `tenant_id` | int64 | 租户ID |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

## 快捷命令配置示例

### 工作流关联命令

```json
{
  "agent_id": 1,
  "command_name": "天气查询",
  "shortcut_command": "/weather",
  "description": "查询指定城市的天气",
  "tool_type": 2,
  "work_flow_id": 1,
  "template_query": "请查询{city}的天气",
  "trigger_keywords": "天气,温度", 
  "command_json": {
    "inputs": [
      {
        "name": "city",
        "type": "string",
        "required": true,
        "description": "城市名称"
      }
    ],
    "outputs": [
      {
        "name": "weather",
        "type": "string"
      }
    ]
  }
}
```

### 卡片消息命令

```json
{
  "agent_id": 1,
  "command_name": "产品展示",
  "shortcut_command": "/product",
  "send_type": 1,
  "card_schema": {
    "type": "product_card",
    "layout": "horizontal",
    "fields": [
      {
        "name": "name",
        "label": "产品名称"
      },
      {
        "name": "price",
        "label": "价格"
      }
    ]
  }
}
```

## 使用场景

### 创建快捷查询命令

```javascript
// 1. 创建天气查询快捷命令
const shortcut = await fetch('/v1/shortcut-command/create', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    agent_id: 1,
    command_name: "天气查询",
    shortcut_command: "/weather",
    description: "快速查询天气",
    tool_type: 2,
    work_flow_id: 1,
    template_query: "请查询{city}的天气",
    trigger_keywords: "天气,温度,预报",
    command_json: JSON.stringify({
      inputs: [{ name: "city", type: "string", required: true }]
    }),
    shortcut_icon: "weather.png"
  })
});

// 2. 用户触发命令
// 用户发送: /weather 北京
// 系统自动调用关联的工作流(work_flow_id=1)
```

### 管理快捷命令

```javascript
// 1. 获取 Agent 的所有快捷命令
const shortcuts = await fetch('/v1/shortcut-command/list?agent_id=1&is_online=1');

// 2. 更新快捷命令
await fetch('/v1/shortcut-command/update', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    id: 1,
    command_name: "天气(新)",
    template_query: "查询{city}今日天气"
  })
});

// 3. 删除快捷命令
await fetch('/v1/shortcut-command/delete', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ id: 1 })
});
```

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `SHORTCUT_NOT_FOUND` | 404 | 快捷命令不存在 |
| `SHORTCUT_ALREADY_EXISTS` | 409 | 快捷命令已存在 |
| `COMMAND_NAME_EXISTS` | 409 | 命令名称已存在 |
| `SHORTCUT_COMMAND_EXISTS` | 409 | 快捷命令已存在 |
| `AGENT_NOT_FOUND` | 404 | Agent 不存在 |
| `WORKFLOW_NOT_FOUND` | 404 | 工作流不存在 |
| `PLUGIN_NOT_FOUND` | 404 | 插件不存在 |
| `INVALID_TOOL_TYPE` | 400 | 无效的工具类型 |
| `INVALID_SEND_TYPE` | 400 | 无效的发送类型 |

---

**相关文档**:
- [Agent API](./agent.md)
- [工作流 API](./workflow.md)
- [插件 API](./plugin.md)

---

**更新时间**: 2026-06-09
