# Session API

MindCore Session API is a thin facade over `trpc-agent-go/session`. It is used for runtime visibility and debugging. MindCore does not persist its own `conversation` or `message` facts.

## Endpoints

| Method | Path | Purpose |
|--------|------|---------|
| POST | `/v1/session/create` | Create or initialize a runtime session. |
| GET | `/v1/session/detail` | Read a runtime session by `session_id`. |
| GET | `/v1/session/list` | List current user's runtime sessions. |
| POST | `/v1/session/delete` | Delete a runtime session. |

## Create Session

```http
POST /v1/session/create
Content-Type: application/json

{
  "session_id": "agent-preview-811461598761029",
  "state_json": "{\"agent_id\":811461598761029}"
}
```

## List Sessions

```http
GET /v1/session/list?page=1&page_size=20&only_meta=true
```

## Runtime Boundary

- `session_id` is the trpc-agent-go session identifier.
- Message-like events and state are owned by `trpc-agent-go/session`.
- Agent execution should use `/v1/agent/run`; Workflow execution should use `/v1/workflow/run`.
- Deprecated `/v1/conversation/*` and `/v1/message/*` routes are intentionally not registered.

**更新时间**: 2026-07-11
