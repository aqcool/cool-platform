# Run / Trace API

MindCore runtime evidence is produced by Agent and Workflow execution. The primary public trace endpoint today is Workflow run trace.

## Run Sources

| Source | Endpoint | Evidence |
|--------|----------|----------|
| Agent | `POST /v1/agent/run` | `session_id`, `run_id`, `answer`, `output_json`, `runtime_payload_json` |
| Workflow | `POST /v1/workflow/run` | `run_id`, `output_json`, `session_id` |
| Workflow trace | `GET /v1/workflow/run-trace` | workflow execution, node executions, tool/database evidence |
| Session | `GET /v1/session/detail` | trpc-agent-go session state/events |

MindCore does not use `/v1/conversation/*` or `/v1/message/*` for runtime history.

## Workflow Run Trace

```http
GET /v1/workflow/run-trace?run_id=801163793817669
```

Trace response includes:

| Field | Description |
|-------|-------------|
| `run_id` | Workflow run id. |
| `workflow_id` | Workflow asset id. |
| `status` | Execution status. |
| `input_json` | Runtime input. |
| `output_json` | Runtime output. |
| `node_results` | Per-node execution evidence. |
| `tool_results` | Plugin/Tool execution evidence when available. |
| `database_results` | Database operation evidence when available. |

## Status Values

| Value | Meaning |
|-------|---------|
| `1` | Running |
| `2` | Success |
| `3` | Failed |
| `4` | Cancelled |

## Notes

- Agent runs through entry Workflow produce a Workflow `run_id` that can be inspected through `/v1/workflow/run-trace`.
- Pure trpc-agent-go Agent runs return trace/session evidence in `runtime_payload_json` and session APIs.
- Tool, Knowledge, Database and CodeExecutor calls should be visible from trace payloads as their runtime integrations mature.

**相关文档**:
- [Agent API](./agent.md)
- [Workflow API](./workflow.md)
- [Session API](./session.md)

**更新时间**: 2026-07-11
