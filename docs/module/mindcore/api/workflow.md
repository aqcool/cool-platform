# Workflow API

Workflow 是 MindCore 的可视化编排资产。定义格式继续使用 Coze/VueFlow JSON DAG，但运行目标是 AI 中台：LLM、插件/工具、知识库、数据库、代码执行和子工作流都必须能通过 HTTP 运行并产生 trace。

## Core Endpoints

| Method | Path | Purpose |
|--------|------|---------|
| POST | `/v1/workflow/create` | Create a Workflow. |
| GET | `/v1/workflow/detail` | Get Workflow definition and metadata. |
| POST | `/v1/workflow/save` | Save runnable definition and metadata. |
| POST | `/v1/workflow/update-meta` | Update name, description and icon. |
| GET | `/v1/workflow/list` | List Workflows. |
| POST | `/v1/workflow/delete` | Delete a Workflow. |
| GET | `/v1/workflow/components` | Read the current Component catalog and field contracts. |
| POST | `/v1/workflow/validate` | Validate DAG structure and node config. |
| POST | `/v1/workflow/test-run` | Run validation path for editor testing. |
| POST | `/v1/workflow/run` | Run the Workflow through the production engine. |
| POST | `/v1/workflow/cancel-run` | Cancel a running Workflow execution. |
| GET | `/v1/workflow/run-trace` | Read run trace, node executions and tool evidence. |
| POST | `/v1/workflows/batch` | Batch load workflow metadata for binding selectors. |
| GET | `/v1/workflow/references` | Read Agent/sub-workflow references. |
| GET | `/v1/workflow/node-types` | Inspect node types used by a Workflow. |
| GET | `/v1/workflow/node-panel/search` | Search runnable Workflow/Plugin resources for node config. |

## Definition Field

Workflow definition is stored and transported as `definition`. It is the current runnable canvas JSON, not a draft/version/publish lifecycle artifact.

```json
{
  "nodes": [
    { "id": "start", "component": "start", "template": {}, "outputs": [{ "id": "output:query", "display_name": "query", "data_type": "string" }] },
    { "id": "llm", "component": "llm", "template": { "user_prompt_template": "{{.query}}", "output_variable": "answer" }, "bindings": { "inputs": { "user_prompt_template": [{ "source_node_id": "start", "source_port_id": "output:query", "data_type": "string" }] } }, "outputs": [{ "id": "output:primary", "display_name": "answer", "data_type": "string" }] },
    { "id": "end", "component": "end", "template": { "output_variable": "answer" }, "bindings": { "inputs": { "output_variable": [{ "source_node_id": "llm", "source_port_id": "output:primary", "data_type": "string" }] } }, "outputs": [{ "id": "output:result", "display_name": "result", "data_type": "any" }] }
  ],
  "edges": [
    { "source": "start", "target": "llm", "kind": "data", "source_handle": "output:query", "target_handle": "input:user_prompt_template" },
    { "source": "llm", "target": "end", "kind": "data", "source_handle": "output:primary", "target_handle": "input:output_variable" }
  ]
}
```

## Run Workflow

```http
POST /v1/workflow/run
Content-Type: application/json

{
  "id": 801162492104773,
  "session_id": "workflow-preview-801162492104773",
  "input_json": "{\"query\":\"分析今天的订单异常\"}"
}
```

Use `/v1/workflow/run-trace?run_id=...` to inspect node execution, tool calls, output variables and trace evidence.

## Runtime Semantics

- Direct Workflow runs do not inject Agent runtime variables.
- Agent-triggered Workflow runs inject `agent_id`, `agent_prompt`, `agent_model`, `agent_config`, `agent_tools`, `knowledge_config`, `agent_databases`, `agent_workflows` and related runtime context.
- When an Agent binds a Workflow with `role=tool`, the Workflow is exposed to the Agent runner as a callable Workflow Tool. `role=entry` is reserved for the Agent chatflow entry and cannot also be used as a tool binding.
- `llm` and `agent` nodes require an explicit `model_ref` selected from the current tenant's enabled model Integration capability. The runtime resolves only the stable `integration_id + capability_id` reference and does not inherit an outer Agent model or accept a plain model name.
- `llm` nodes perform one model call; `agent` nodes additionally run the autonomous tool/Skill loop.
- Knowledge, Plugin, Database and nested Workflow nodes should call their Biz/Infra runtime providers and write trace evidence.

**相关文档**:
- [Agent API](./agent.md)
- [Run API](./run.md)
- [Session API](./session.md)

**更新时间**: 2026-07-11
