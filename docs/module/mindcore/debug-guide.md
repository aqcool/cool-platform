# MindCore Runtime Validation Guide

This guide is for the current AI middle-platform runtime. It does not use Coze C-end App, Folder, Playground, Conversation or Message APIs.

## Local Entry Points

| Area | Path |
|------|------|
| Agent develop list | `/mindcore/develop` |
| Agent IDE | `/mindcore/agents/edit?id=<agent_id>` |
| Runtime evidence | `/mindcore/runtime` |
| Integrations | `/mindcore/integrations` |
| Library | `/mindcore/library` |

## HTTP Runtime Checks

> **鉴权说明**：MindCore 依赖可信内部 JWT（`X-Internal-Token`）恢复调用者身份，不再接受明文 `X-User-*` / `X-Tenant-*` 头。本地调试请通过 **Gateway（默认 `http://127.0.0.1:8000`）** 并携带 `Authorization: Bearer <access_token>`；若需直连 MindCore 端口（`127.0.0.1:8400`），必须由服务端签发并携带合法的 `X-Internal-Token` 内部 JWT。

### Run Agent Chat

```bash
curl -N -s -X POST http://127.0.0.1:8000/v1/agent/chat \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <access_token>' \
  -d '{
    "agent_id": 811461598761029,
    "session_id": "agent-preview-811461598761029",
    "content": "你好",
    "input_json": "{\"query\":\"你好\"}"
  }'
```

Check:

- SSE includes `chat.started`, `message.delta`/runtime events and `chat.completed`.
- `session_id` and `agent_run_id` are returned in the events.
- If the Agent uses an entry Workflow, `workflow_execution_id` can be inspected with `/v1/workflow/run-trace`.

### Run Workflow

```bash
curl -N -s -X POST http://127.0.0.1:8000/v1/workflow/run-stream \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <access_token>' \
  -d '{
    "id": 801162492104773,
    "session_id": "workflow-preview-801162492104773",
    "input_json": "{\"query\":\"分析今天的订单异常\"}"
  }'
```

Then inspect trace:

```bash
curl -s -H 'Authorization: Bearer <access_token>' \
  'http://127.0.0.1:8000/v1/workflow/run-trace?run_id=<run_id>' | jq .
```

Check:

- `node_results` show actual node execution.
- Tool/Knowledge/Database evidence appears when the workflow uses those nodes.
- LLM nodes use explicit node config first, then Agent fallback config when run through Agent.

### Session Visibility

```bash
curl -s -H 'Authorization: Bearer <access_token>' \
  'http://127.0.0.1:8000/v1/session/list?page=1&page_size=20&only_meta=true' | jq .
curl -s -H 'Authorization: Bearer <access_token>' \
  'http://127.0.0.1:8000/v1/session/detail?session_id=<session_id>' | jq .
```

Session data is backed by `trpc-agent-go/session`. MindCore does not own `conversation` or `message` tables.

## Frontend Validation

Use the logged-in local frontend:

1. Open `/mindcore/develop`.
2. Click an Agent row to enter the Agent IDE.
3. Run the preview panel with one or more model lanes.
4. Open `/mindcore/runtime` and verify session/run evidence.
5. Open `/mindcore/library` and verify Plugin, Knowledge, Database and Workflow assets are reachable.

Expected UI boundary:

- No C-end App/Project/Folder/Playground entry.
- No draft/history/versioned-publish/online connector lifecycle; Agent publication is a direct flag on the current record.
- No Prompt library or shortcut command management.
- Agent and Workflow runtime paths are visible and testable.

## Backend Checks

```bash
go test ./app/mindcore/...
```

Server registration tests assert deprecated C-end routes remain unregistered.

## Frontend Checks

```bash
pnpm --dir web build
```

For visual validation, check these routes after login:

- `/mindcore/develop`
- `/mindcore/agents/edit?id=<agent_id>`
- `/mindcore/runtime`
- `/mindcore/integrations`
- `/mindcore/library`

**更新时间**: 2026-11-27
