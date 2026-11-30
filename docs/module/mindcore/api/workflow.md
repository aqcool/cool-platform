# Workflow API

工作流(Workflow)相关接口,用于管理工作流的创建、编辑、发布和执行。

## 概述

Workflow 模块提供了完整的可视化工作流编排能力,支持多种节点类型:开始、结束、LLM、代码、知识库检索、条件分支、变量、HTTP请求等。工作流支持版本管理和发布。

## 工作流类型

| 类型 | 说明 |
|------|------|
| `WORKFLOW_TYPE_WORKFLOW` | 标准工作流 |
| `WORKFLOW_TYPE_CHATFLOW` | 对话流 |

## 节点类型

| 类型 | 说明 |
|------|------|
| `start` | 开始节点 |
| `end` | 结束节点 |
| `llm` | LLM节点 |
| `code` | 代码节点 |
| `knowledge` | 知识库节点 |
| `condition` | 条件节点 |
| `variable` | 变量节点 |
| `http_request` | HTTP请求节点 |
| `plugin` | 插件节点 |
| `workflow` | 子工作流节点 |

## 基础 CRUD

### 创建工作流

```http
POST /v1/workflow/create
Content-Type: application/json

{
  "name": "天气查询工作流",
  "description": "查询指定城市的天气信息",
  "draft_definition": "{\"nodes\":[],\"edges\":[]}",
  "icon_uri": "workflow_icon.png",
  "app_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | 是 | 工作流名称 |
| `description` | string | 否 | 工作流描述 |
| `draft_definition` | string | 否 | 草稿定义(JSON) |
| `icon_uri` | string | 否 | 图标 URI |
| `app_id` | int64 | 否 | 所属应用ID |

**响应**: Workflow 对象

### 获取工作流详情

```http
GET /v1/workflow/detail?id={id}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 工作流ID |

**响应**: Workflow 对象

### 保存工作流

```http
POST /v1/workflow/save
Content-Type: application/json

{
  "id": 1,
  "draft_definition": "{\"nodes\":[...],\"edges\":[...]}",
  "name": "修改后的名称",
  "description": "修改后的描述",
  "icon_uri": "new_icon.png"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 工作流ID |
| `draft_definition` | string | 否 | 草稿定义(JSON) |
| `name` | string | 否 | 名称(可选) |
| `description` | string | 否 | 描述(可选) |
| `icon_uri` | string | 否 | 图标(可选) |

**响应**: Workflow 对象

### 更新工作流元信息

```http
POST /v1/workflow/update-meta
Content-Type: application/json

{
  "id": 1,
  "name": "新名称",
  "description": "新描述",
  "icon_uri": "new_icon.png"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 工作流ID |
| `name` | string | 否 | 名称(可选) |
| `description` | string | 否 | 描述(可选) |
| `icon_uri` | string | 否 | 图标(可选) |

**响应**: Workflow 对象

### 工作流列表

```http
GET /v1/workflow/list?page=1&page_size=20&filter=&order_by=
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
  "items": [Workflow...],
  "total": 100
}
```

### 删除工作流

```http
POST /v1/workflow/delete
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 工作流ID |

**响应**: Workflow 对象

### 复制工作流

```http
POST /v1/workflow/copy
Content-Type: application/json

{
  "workflow_id": 1,
  "name": "工作流副本"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `workflow_id` | int64 | 是 | 源工作流ID |
| `name` | string | 否 | 新工作流名称,默认为原名称+"副本" |

**响应**:

```json
{
  "workflow": Workflow
}
```

## 发布管理

### 发布工作流

```http
POST /v1/workflow/publish
Content-Type: application/json

{
  "id": 1,
  "version_number": "1.0.0",
  "change_log": "初始版本"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 工作流ID |
| `version_number` | string | 否 | 版本号 |
| `change_log` | string | 否 | 变更日志 |

**响应**:

```json
{
  "version": WorkflowVersion
}
```

### 获取工作流版本

```http
GET /v1/workflow/version?workflow_id=1&version=1
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `workflow_id` | int64 | 是 | 工作流ID |
| `version` | int32 | 是 | 版本号 |

**响应**: WorkflowVersion 对象

### 工作流版本列表

```http
GET /v1/workflow/versions?workflow_id=1&page=1&page_size=20
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `workflow_id` | int64 | 是 | 工作流ID |
| `page` | int32 | 否 | 页码 |
| `page_size` | int32 | 否 | 每页数量 |

**响应**:

```json
{
  "items": [WorkflowVersion...],
  "total": 10
}
```

## 执行运行

### 运行工作流

```http
POST /v1/workflow/run
Content-Type: application/json

{
  "id": 1,
  "input_json": "{\"city\":\"北京\"}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 工作流ID |
| `input_json` | string | 否 | 输入参数(JSON) |

**响应**:

```json
{
  "run_id": 1,
  "output_json": "{\"weather\":\"晴\"}"
}
```

**注意**: 此 API 为同步执行,会阻塞直到工作流执行完成,对于长时间运行的工作流可能会超时。

### 取消工作流运行

```http
POST /v1/workflow/cancel-run
Content-Type: application/json

{
  "run_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `run_id` | int64 | 是 | 运行ID |

**响应**: 空

### 获取执行追踪

```http
GET /v1/workflow/run-trace?run_id=1
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `run_id` | int64 | 是 | 运行ID |

**响应**: GetRunTraceResponse 对象

详见 [Run API](./run.md) 文档。

## 验证与测试

### 验证工作流定义

```http
POST /v1/workflow/validate
Content-Type: application/json

{
  "workflow_id": 1,
  "definition": "{}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `workflow_id` | int64 | 否 | 工作流ID(可选) |
| `definition` | string | 否 | 定义JSON(可选) |

**响应**:

```json
{
  "is_valid": false,
  "errors": [
    {
      "node_id": "node_1",
      "node_type": "llm",
      "error_type": "missing_field",
      "message": "缺少模型配置",
      "field_path": "model"
    }
  ]
}
```

### 测试运行工作流

```http
POST /v1/workflow/test-run
Content-Type: application/json

{
  "workflow_id": 1,
  "input_json": "{}",
  "definition": "{}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `workflow_id` | int64 | 是 | 工作流ID |
| `input_json` | string | 否 | 输入参数(JSON) |
| `definition` | string | 否 | 定义JSON(用于测试未保存的definition) |

**响应**: TestRunWorkflowResponse 对象

### 调试工作流节点

```http
POST /v1/workflow/debug-node
Content-Type: application/json

{
  "workflow_id": 1,
  "node_id": "llm_1",
  "input_json": "{}",
  "definition": "{}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `workflow_id` | int64 | 是 | 工作流ID |
| `node_id` | string | 是 | 节点ID |
| `input_json` | string | 否 | 节点输入(JSON) |
| `definition` | string | 否 | 定义JSON(可选) |

**响应**: DebugWorkflowNodeResponse 对象

## 节点模板

### 获取节点模板列表

```http
GET /v1/workflow/node-templates?type=
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `type` | string | 否 | 按类型过滤(可选) |

**响应**:

```json
{
  "templates": [
    {
      "id": "start",
      "type": "start",
      "name": "开始",
      "description": "工作流的起始节点",
      "icon_uri": "start_icon.png",
      "support_batch": false
    },
    {
      "id": "llm",
      "type": "llm",
      "name": "LLM",
      "description": "调用大语言模型",
      "icon_uri": "llm_icon.png",
      "support_batch": true
    }
  ]
}
```

## 引用关系

### 获取工作流引用

```http
GET /v1/workflow/references?workflow_id=1
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `workflow_id` | int64 | 是 | 工作流ID |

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
    },
    {
      "ref_type": "sub_workflow",
      "ref_id": 3,
      "ref_name": "子工作流A"
    }
  ]
}
```

## 节点类型查询

### 查询工作流节点类型

```http
GET /v1/workflow/node-types?workflow_id=1
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `workflow_id` | int64 | 是 | 工作流ID |

**响应**:

```json
{
  "node_types": ["start", "llm", "condition", "end"]
}
```

## 批量查询

### 批量获取工作流详情

```http
POST /v1/workflows/batch
Content-Type: application/json

{
  "workflow_ids": [1, 2, 3]
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `workflow_ids` | int64[] | 是 | 工作流ID列表 |

**响应**:

```json
{
  "workflows": [Workflow...]
}
```

## 数据模型

### Workflow

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 工作流ID |
| `tenant_id` | int64 | 租户ID |
| `name` | string | 工作流名称 |
| `description` | string | 工作流描述 |
| `owner_id` | int64 | 负责人ID |
| `draft_definition` | string | 草稿定义(JSON) |
| `current_version` | int32 | 当前版本号 |
| `status` | int32 | 状态:1草稿 2已发布 3已下线 4已删除 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |
| `icon_uri` | string | 图标 URI |
| `app_id` | int64 | 所属应用ID |

### WorkflowVersion

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 版本ID |
| `workflow_id` | int64 | 工作流ID |
| `version` | int32 | 版本号 |
| `definition` | string | 定义快照(JSON) |
| `change_log` | string | 变更日志 |
| `published_by` | int64 | 发布者ID |
| `published_at` | timestamp | 发布时间 |

### NodeTemplate

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | string | 模板ID |
| `type` | string | 节点类型 |
| `name` | string | 节点名称 |
| `description` | string | 节点描述 |
| `icon_uri` | string | 图标 URI |
| `support_batch` | bool | 是否支持批量模式 |

### WorkflowReference

| 字段 | 类型 | 说明 |
|------|------|------|
| `ref_type` | string | 引用类型:app/agent/sub_workflow |
| `ref_id` | int64 | 引用ID |
| `ref_name` | string | 引用名称 |

### ValidationError

| 字段 | 类型 | 说明 |
|------|------|------|
| `node_id` | string | 节点ID |
| `node_type` | string | 节点类型 |
| `error_type` | string | 错误类型 |
| `message` | string | 错误描述 |
| `field_path` | string | 错误字段路径 |

## 工作流定义示例

```json
{
  "nodes": [
    {
      "id": "start_1",
      "type": "start",
      "name": "开始",
      "position": { "x": 100, "y": 100 },
      "config": {}
    },
    {
      "id": "llm_1",
      "type": "llm",
      "name": "LLM节点",
      "position": { "x": 300, "y": 100 },
      "config": {
        "model": "gpt-4",
        "temperature": 0.7,
        "max_tokens": 2000,
        "prompt": "你是一个 helpful 的助手"
      }
    },
    {
      "id": "end_1",
      "type": "end",
      "name": "结束",
      "position": { "x": 500, "y": 100 },
      "config": {}
    }
  ],
  "edges": [
    {
      "id": "edge_1",
      "source": "start_1",
      "target": "llm_1"
    },
    {
      "id": "edge_2",
      "source": "llm_1",
      "target": "end_1"
    }
  ]
}
```

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `WORKFLOW_NOT_FOUND` | 404 | 工作流不存在 |
| `WORKFLOW_ALREADY_EXISTS` | 409 | 工作流已存在 |
| `VERSION_NOT_FOUND` | 404 | 版本不存在 |
| `INVALID_DEFINITION` | 400 | 无效的工作流定义 |
| `CIRCULAR_DEPENDENCY` | 400 | 循环依赖 |
| `NODE_NOT_FOUND` | 404 | 节点不存在 |
| `MISSING_REQUIRED_FIELD` | 400 | 缺少必填字段 |
| `EXECUTION_FAILED` | 500 | 执行失败 |

---

**相关文档**:
- [运行记录 API](./run.md)
- [Agent API](./agent.md)
- [会话 API](./conversation.md)

---

**更新时间**: 2026-06-09
