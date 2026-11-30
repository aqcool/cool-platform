# Agent API

Agent 是 MindCore 的可运行 AI 实体。它承载提示词、模型、插件/工具、知识库、数据库、工作流、Skill、Planner 等运行配置，并通过 `/v1/agent/run` 或对话流 `/v1/agent/chat` 进入运行链路。

## Core Endpoints

| Method | Path | Purpose |
|--------|------|---------|
| POST | `/v1/agent/create` | Create an Agent and validate bound resources. |
| GET | `/v1/agent/detail` | Get Agent config and bindings. |
| POST | `/v1/agent/update` | Update Agent config and bindings. |
| GET | `/v1/agent/list` | List tenant Agents. |
| POST | `/v1/agent/delete` | Delete an Agent. |
| POST | `/v1/agent/publish` | Publish the current Agent configuration to the application center. |
| POST | `/v1/agent/unpublish` | Remove an Agent from the application center. |
| POST | `/v1/agent/run` | Run an Agent through entry Workflow or autonomous trpc-agent-go runtime. |
| POST | `/v1/agent/chat` | Stream a chatflow through the Agent's single `role=entry` Workflow using SSE. |

## Create / Update Payload

MindCore Agent API only exposes the runtime asset contract:

| Field | Description |
|-------|-------------|
| `name` | Agent name. |
| `description` | Agent description. |
| `model_info` | JSON model config. Model names come from Integrations. |
| `prompt_info` | JSON prompt config. Used as LLM fallback prompt. |
| `plugin_info_list` | JSON plugin/tool bindings. |
| `knowledge_config` | Structured knowledge bindings and retrieval settings. |
| `database_list` | JSON database bindings. |
| `workflow_info_list` | JSON workflow bindings. Every item requires `role=entry` or `role=tool`; at most one `entry`, while `tool` bindings become callable Workflow Tools. |
| `bot_ext_info` | JSON extension config for skills, planner and future runtime options. |
| `bot_mode` | `single_agent` or `multi_agent`. Multi-agent editing exists, runtime is still gated. |
| `multi_agent_info` | Multi-agent graph JSON. |
| `onboarding_info` | Opening message config. |
| `suggest_reply_info` | Suggested questions config. |
| `is_default` | Optional on update. `true` atomically replaces the tenant default; `false` clears this Agent only. |

`knowledge_config.bindings[]` contains `knowledge_id`, `retrieval_mode` (`vector` / `graph` / `hybrid`), `top_k`, `score_threshold`, `rerank_enabled`, `rerank_model_ref`, `graph_hops` and `metadata_filter`. The API does not accept a JSON string or alternate legacy field.

## Publishing

Agent publication is a direct state on the current Agent record. Publishing does not create a version, snapshot, publish record, connector copy, or compatibility artifact. The application center calls `/v1/agent/list` with `published_only=true` and `status=1`, so disabled or unpublished Agents are not discoverable there.

## Default Agent

- `Agent.is_default` is the tenant default marker. New Agents default to `false`.
- `UpdateAgentRequest.is_default` is optional. Omitting it preserves the current value.
- Only active, published Agents can become default. Setting a new default clears the previous tenant default in the same transaction.
- Unpublishing or deleting the default Agent clears the marker.
- `ListAgentsRequest.default_only=true` returns only the current tenant default and does not fall back to another Agent.
- The database enforces at most one live default with a partial unique index on `tenant_id`.

## Run Agent

```http
POST /v1/agent/run
Content-Type: application/json

{
  "agent_id": 811461598761029,
  "session_id": "agent-preview-811461598761029",
  "content": "查询今天的订单异常",
  "input_json": "{\"query\":\"查询今天的订单异常\"}"
}
```

Response includes:

| Field | Description |
|-------|-------------|
| `session_id` | trpc-agent-go session id. |
| `run_id` | MindCore run id when the Workflow path is used. |
| `answer` | User-facing answer. |
| `output_json` | Raw runtime output. |
| `runtime_payload_json` | Runtime evidence: agent config, resource binding counts, trace/session metadata. |

## Runtime Semantics

- If an entry Workflow is bound, Agent runtime variables are injected and the Workflow engine runs.
- If no entry Workflow exists, the autonomous trpc-agent-go Agent path runs.
- `/v1/agent/chat` is only for an Agent with an entry Workflow. It emits `chat.started`, `workflow.started`, `node.started`, `message.delta`, `message.completed` and `chat.completed` SSE events; failures emit `chat.error`.
- A `role=tool` Workflow is not a chat entry. It is exposed to autonomous Agent runs as a typed callable tool and executes with the tenant-scoped Workflow provider.
- Agent prompt/model are fallbacks for LLM nodes; explicit node config wins.
- Session history belongs to `trpc-agent-go/session`, not MindCore conversation/message tables.
- Tool, Knowledge, Database, Workflow and Skill bindings must be tenant-scoped and validated before persistence.
- PromptTemplate is an authoring resource: the Agent editor copies its content into `system_prompt`; runtime only reads the persisted prompt and does not resolve a template ID.
- `bot_ext_info.skills` binds managed Skill names. Enabled database skills and configured filesystem skills are exposed through one tenant-scoped trpc-agent-go `skill.Repository`.

## Contract Boundary

Folder, copy, draft/version, publish connector, online info, templates and inner task APIs are not part of the MindCore AI middle-platform contract. Agent APIs currently expose HTTP routes only; MindCore registers no gRPC service.

**相关文档**:
- [Session API](./session.md)
- [Workflow API](./workflow.md)
- [Knowledge API](./knowledge.md)
- [Plugin API](./plugin.md)
- [Database API](./database.md)
- [Resource API](./resource.md)

**更新时间**: 2026-08-14
