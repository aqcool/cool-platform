# Plugin / Tool API

Plugin is the external tool capability layer for MindCore. A Plugin defines metadata and OpenAPI/tool schemas; a Tool is the callable unit used by Agent and Workflow runtime.

## Core Endpoints

| Method | Path | Purpose |
|--------|------|---------|
| POST | `/v1/plugin/register_meta` | Create plugin metadata from UI form. |
| POST | `/v1/plugin/register` | Register plugin from manifest/OpenAPI content. |
| POST | `/v1/plugin/info` | Get plugin info by Coze-compatible request shape. |
| GET | `/v1/plugin/detail` | Get plugin detail. |
| POST | `/v1/plugin/update` | Update plugin metadata/config. |
| GET | `/v1/plugin/list` | List plugins. |
| POST | `/v1/plugin/delete` | Delete plugin. |
| POST | `/v1/plugin/dev_list` | List developer-owned plugins for internal binding selectors. |
| POST | `/v1/tool/create` | Create a tool/API from schema. |
| POST | `/v1/tool/batch_create` | Batch create tools/APIs. |
| GET | `/v1/tool/list` | List tools. |
| GET | `/v1/tool/detail` | Get tool detail. |
| POST | `/v1/tool/update` | Update tool/API schema. |
| POST | `/v1/tool/delete` | Delete tool/API. |
| POST | `/v1/tool/debug` | Debug a tool call. |
| POST | `/v1/oauth/schema` | Get plugin OAuth configuration schema. |
| POST | `/v1/oauth/status` | Get current user's plugin OAuth authorization status. |
| POST | `/v1/oauth/revoke` | Revoke current user's plugin OAuth token. |
| POST | `/v1/oauth/save-token` | Save current user's manually obtained OAuth token. |
| POST | `/v1/oauth/exchange` | Exchange provider OAuth code for plugin token. |
| GET | `/v1/oauth/callback` | Provider redirect callback, implemented by custom HTTP handler. |
| POST | `/v1/oauth/confirm-info` | Get pending OAuth confirmation info. |
| POST | `/v1/oauth/confirm` | Confirm pending OAuth authorization. |
| POST | `/v1/plugin/convert` | Convert plugin source to OpenAPI. |

## Runtime Contract

- Agent bindings store Plugin/Tool ids in `plugin_info_list`.
- Workflow plugin nodes call Tool runtime through the MindCore tool provider.
- Tool calls must be tenant-scoped and write `tool_execution` audit records.
- OpenAPI schema is the source of truth for request parameters and response parsing.
- OAuth/service auth support may exist at the infra/API layer, but it should not be exposed as a C-end connector lifecycle.

## Register Plugin

```http
POST /v1/plugin/register
Content-Type: application/json

{
  "ai_plugin": "{\"name\":\"orders\"}",
  "openapi": "openapi: 3.0.0\ninfo:\n  title: Orders\n  version: 1.0.0",
  "service_token": "token",
  "plugin_type": 1
}
```

## Debug Tool

```http
POST /v1/tool/debug
Content-Type: application/json

{
  "plugin_id": 1001,
  "api_id": 2001,
  "parameters": "{\"order_id\":\"A001\"}"
}
```

## Deprecated Compatibility Surface

Publish/version/edit-lock/bot-default-params/OAuth-query helper RPCs inherited from Coze are not part of the current product lifecycle and are not registered by the MindCore server. New frontend work should center on plugin/tool CRUD, OpenAPI conversion, debug, OAuth authorization, runtime binding and traceable tool execution.

**相关文档**:
- [Agent API](./agent.md)
- [Workflow API](./workflow.md)

**更新时间**: 2026-07-11
