# Run API

运行记录(Run)相关接口,用于追踪和管理工作流、Agent 的执行记录。

## 概述

Run 模块提供了执行记录的查询和管理能力。运行记录主要通过工作流和会话接口产生,可以通过相关接口查询执行详情和追踪信息。

**注意**: Run API 目前主要通过 Workflow 和 Conversation 服务的接口间接使用。

## 执行追踪

### 获取工作流执行追踪

```http
GET /v1/workflow/run-trace?run_id=1
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `run_id` | int64 | 是 | 运行ID |

**响应**:

```json
{
  "run_id": 1,
  "workflow_id": 1,
  "status": 2,
  "input_json": "{\"city\":\"北京\"}",
  "output_json": "{\"weather\":\"晴\"}",
  "duration_ms": 1500,
  "fail_reason": "",
  "node_results": [
    {
      "node_id": "start_1",
      "node_type": "start",
      "node_name": "开始",
      "status": 2,
      "input_json": "{}",
      "output_json": "{}",
      "error_info": "",
      "duration_ms": 10,
      "started_at": "2026-01-01T00:00:00Z",
      "ended_at": "2026-01-01T00:00:00Z"
    },
    {
      "node_id": "llm_1",
      "node_type": "llm",
      "node_name": "LLM节点",
      "status": 2,
      "input_json": "{}",
      "output_json": "{}",
      "error_info": "",
      "duration_ms": 1200,
      "started_at": "2026-01-01T00:00:01Z",
      "ended_at": "2026-01-01T00:00:02Z"
    }
  ]
}
```

### 获取会话运行记录

通过会话接口获取关联的运行记录:

```http
GET /v1/message/list?conversation_id=1
```

响应中的消息包含 `run_id` 字段,可用于关联执行记录。

## 执行状态

### 工作流执行状态

| 值 | 说明 |
|----|------|
| `0` | 未知 |
| `1` | 运行中 |
| `2` | 成功 |
| `3` | 失败 |
| `4` | 已取消 |

### 节点执行状态

| 值 | 说明 |
|----|------|
| `0` | 未知 |
| `1` | 运行中 |
| `2` | 成功 |
| `3` | 失败 |

## 执行控制

### 运行工作流

```http
POST /v1/workflow/run
Content-Type: application/json

{
  "id": 1,
  "input_json": "{\"city\":\"北京\"}"
}
```

**响应**:

```json
{
  "run_id": 1,
  "output_json": "{\"weather\":\"晴\"}"
}
```

### 取消工作流运行

```http
POST /v1/workflow/cancel-run
Content-Type: application/json

{
  "run_id": 1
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

**响应**:

```json
{
  "run_id": 1,
  "node_results": [...],
  "output_json": "{}",
  "error_message": ""
}
```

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

**响应**:

```json
{
  "node_id": "llm_1",
  "output_json": "{}",
  "error_info": "",
  "duration_ms": 1200
}
```

## 数据模型

### NodeExecutionResult

| 字段 | 类型 | 说明 |
|------|------|------|
| `node_id` | string | 节点ID |
| `node_type` | string | 节点类型 |
| `node_name` | string | 节点名称 |
| `status` | int32 | 状态:1等待 2运行中 3成功 4失败 |
| `input_json` | string | 输入数据(JSON) |
| `output_json` | string | 输出数据(JSON) |
| `error_info` | string | 错误信息 |
| `duration_ms` | int64 | 执行耗时(毫秒) |
| `started_at` | timestamp | 开始时间 |
| `ended_at` | timestamp | 结束时间 |

### GetRunTraceResponse

| 字段 | 类型 | 说明 |
|------|------|------|
| `run_id` | int64 | 运行ID |
| `workflow_id` | int64 | 工作流ID |
| `status` | int32 | 执行状态 |
| `input_json` | string | 输入数据(JSON) |
| `output_json` | string | 输出数据(JSON) |
| `duration_ms` | int64 | 总耗时(毫秒) |
| `fail_reason` | string | 失败原因 |
| `node_results` | NodeExecutionResult[] | 节点执行结果 |

## 执行模式

### ExecuteMode 枚举

| 值 | 说明 |
|----|------|
| `0` | 未知 |
| `1` | 调试模式 |
| `2` | 发布模式 |
| `3` | 节点调试 |

### SyncPattern 枚举

| 值 | 说明 |
|----|------|
| `0` | 未知 |
| `1` | 同步 |
| `2` | 异步 |
| `3` | 流式 |

### TaskType 枚举

| 值 | 说明 |
|----|------|
| `0` | 未知 |
| `1` | 前台任务 |
| `2` | 后台任务 |

## 使用示例

### 执行并追踪工作流

```javascript
// 1. 运行工作流
const runResult = await fetch('/v1/workflow/run', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    id: 1,
    input_json: JSON.stringify({ city: "北京" })
  })
});

const { run_id } = runResult;

// 2. 轮询执行状态
let completed = false;
while (!completed) {
  const trace = await fetch(`/v1/workflow/run-trace?run_id=${run_id}`);
  if (trace.status === 2 || trace.status === 3) {
    completed = true;
    console.log('执行完成:', trace.output_json);
    console.log('节点详情:', trace.node_results);
  }
  await sleep(1000);
}
```

### 调试工作流

```javascript
// 1. 测试运行
const testResult = await fetch('/v1/workflow/test-run', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    workflow_id: 1,
    input_json: JSON.stringify({ query: "测试" }),
    definition: "{}"  // 可选,用于测试未保存的 definition
  })
});

// 2. 单节点调试
const debugResult = await fetch('/v1/workflow/debug-node', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    workflow_id: 1,
    node_id: "llm_1",
    input_json: JSON.stringify({ prompt: "你好" })
  })
});
```

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `RUN_NOT_FOUND` | 404 | 运行记录不存在 |
| `RUN_ALREADY_EXISTS` | 409 | 运行记录已存在 |
| `RUN_CANCELLED` | 400 | 运行已取消 |
| `RUN_TIMEOUT` | 504 | 运行超时 |
| `NODE_NOT_FOUND` | 404 | 节点不存在 |
| `NODE_EXECUTION_FAILED` | 500 | 节点执行失败 |
| `INVALID_INPUT` | 400 | 无效的输入参数 |
| `WORKFLOW_NOT_PUBLISHED` | 400 | 工作流未发布 |

---

**相关文档**:
- [工作流 API](./workflow.md)
- [会话 API](./conversation.md)

---

**更新时间**: 2026-06-09
