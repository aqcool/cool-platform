# Resource API

统一资源(Resource)相关接口,用于管理 MindCore 中的各类资源。

## 概述

Resource 模块提供了统一的资源管理能力,用于管理 Agent、App、Workflow、Knowledge 等各类资源的元信息、引用关系和权限控制。

**注意**: Resource API 目前主要通过其他服务的接口间接使用,没有独立的 proto 定义。

## 资源类型

| 类型 | 说明 | 对应服务 |
|------|------|----------|
| `agent` | 智能体 | AgentService |
| `app` | 应用 | AppService |
| `workflow` | 工作流 | WorkflowService |
| `knowledge` | 知识库 | KnowledgeService |
| `database` | 数据库 | DatabaseService |
| `plugin` | 插件 | PluginService |
| `prompt` | 提示词 | PromptService |
| `integration` | 集成 | IntegrationService |
| `memory` | 记忆变量 | MemoryVariableService |

## 资源引用关系

### 获取资源引用

通过各服务的引用查询接口获取资源引用关系:

```http
GET /v1/workflow/references?workflow_id=1
```

**响应**:

```json
{
  "references": [
    {
      "ref_type": "app",
      "ref_id": 1,
      "ref_name": "客服系统"
    },
    {
      "ref_type": "agent",
      "ref_id": 2,
      "ref_name": "智能客服"
    }
  ]
}
```

## 资源搜索

### 节点面板搜索

```http
GET /v1/workflow/node-panel/search?keyword=天气&resource_type=workflow&page=1&page_size=20
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `keyword` | string | 是 | 搜索关键字 |
| `resource_type` | string | 否 | 资源类型:workflow/plugin |
| `page` | int32 | 否 | 页码 |
| `page_size` | int32 | 否 | 每页数量 |

**响应**:

```json
{
  "items": [
    {
      "id": "1",
      "resource_type": "workflow",
      "name": "天气查询工作流",
      "description": "查询指定城市的天气",
      "icon_uri": "workflow_icon.png"
    }
  ],
  "total": 50
}
```

## 资源元信息

### 通用资源结构

```json
{
  "id": 1,
  "tenant_id": 1,
  "type": "agent",
  "name": "智能客服",
  "description": "24小时在线客服",
  "icon_uri": "icon.png",
  "status": 1,
  "owner_id": 1,
  "creator_id": 1,
  "created_at": "2026-01-01T00:00:00Z",
  "updated_at": "2026-01-01T00:00:00Z",
  "tags": ["客服", "AI"],
  "metadata": {}
}
```

### 资源状态

| 值 | 说明 |
|----|------|
| `0` | 草稿 |
| `1` | 正常/启用 |
| `2` | 已禁用 |
| `3` | 已下线 |
| `4` | 已删除 |

## 资源权限

### 权限级别

| 级别 | 说明 |
|------|------|
| `owner` | 所有者,拥有所有权限 |
| `editor` | 编辑者,可读写 |
| `viewer` | 查看者,只读 |
| `none` | 无权限 |

### 检查资源权限

权限检查通过中间件统一处理,在请求头中携带认证信息:

```http
GET /v1/agent/detail?id=1
Authorization: Bearer {token}
```

## 资源统计

### 获取资源统计

各服务提供独立的统计接口:

```http
GET /v1/agent/list?page=1&page_size=1  // 通过 total 获取数量
GET /v1/app/list?page=1&page_size=1
GET /v1/workflow/list?page=1&page_size=1
```

## 资源迁移

### 复制资源

各服务提供复制接口:

```http
POST /v1/agent/copy
POST /v1/app/copy
POST /v1/workflow/copy
```

## 资源版本

### 版本管理

各服务提供独立的版本管理:

```http
GET /v1/agent-version/list?agent_id=1
GET /v1/workflow/versions?workflow_id=1
GET /v1/plugin-version/list?plugin_id=1
```

## 使用示例

### 资源生命周期管理

```javascript
// 1. 创建资源(以 Agent 为例)
const agent = await fetch('/v1/agent/create', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    name: "新助手",
    description: "这是一个智能助手"
  })
});

// 2. 查询资源
const agentDetail = await fetch(`/v1/agent/detail?id=${agent.id}`);

// 3. 更新资源
await fetch('/v1/agent/update', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    id: agent.id,
    name: "更新的名称"
  })
});

// 4. 复制资源
const copied = await fetch('/v1/agent/copy', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    agent_id: agent.id,
    name: "副本"
  })
});

// 5. 删除资源
await fetch('/v1/agent/delete', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ id: agent.id })
});
```

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `RESOURCE_NOT_FOUND` | 404 | 资源不存在 |
| `RESOURCE_ALREADY_EXISTS` | 409 | 资源已存在 |
| `RESOURCE_TYPE_MISMATCH` | 400 | 资源类型不匹配 |
| `PERMISSION_DENIED` | 403 | 权限不足 |
| `RESOURCE_IN_USE` | 400 | 资源被引用,无法删除 |
| `RESOURCE_LOCKED` | 423 | 资源被锁定 |

---

**相关文档**:
- [Agent API](./agent.md)
- [App API](./app.md)
- [工作流 API](./workflow.md)
- [知识库 API](./knowledge.md)

---

**更新时间**: 2026-06-09
