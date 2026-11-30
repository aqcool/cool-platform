# Agent / App 与 Coze Studio 能力对照

> **目的**：区分「Phase 5 发布编排验收通过」与「产品能力对齐 Coze」。  
> **Coze 参考**：`coze-studio/backend/application/singleagent`、`application/app`  
> **MindCore**：`api/mindcore/v1/agent.proto`、`app.proto`

---

## 总览

**Phase 5 脚本**只保证「发布编排主路径」；**不等于** Coze `singleagent` / `app` 全量能力。

| 维度 | Phase 5 验收 | 能力对齐 Coze |
|------|-------------|---------------|
| Agent 发布级联 | ✅ | ✅ 核心路径一致 |
| Agent 草稿/在线读取 | ✅ | ✅（走 `/v1/agent/*`，非 Playground AGW） |
| Agent 运行态 (agentflow) | — | ❌ 未移植；用 Workflow + Conversation |
| App 发布绑 Workflow | ✅ | ✅ |
| App 会话模板 draft/online | §5 + App IDE 侧栏 | ✅ Biz/API + `ConversationTemplatesPanel` |
| ES / 模板市场 / crossdomain | SKIP | SKIP |

**曾犯错的点**：在后端加 RPC 却不说前端路径错误（如 `publish-records` vs `releases`）、不跑验收 — 这不算对齐。

---

## Agent 能力矩阵

| Coze 能力 | MindCore API | 状态 | 说明 |
|-----------|--------------|------|------|
| 创建/更新草稿 Bot | `CreateAgent` / `UpdateAgent` | ✅ | JSON 字段对齐 proto |
| 发布草稿 + 多 connector | `PublishAgent` + connector_ids | ✅ | 白名单 999/1024 |
| 发布级联 variables/plugin/tool/shortcut/database | `AgentPublishOrchestrator` | ✅ | |
| 发布记录 / 渠道列表 | `GetPublishRecordList` / `GetPublishConnectorList` | ✅ | |
| 在线 Bot 快照 | `GetOnlineAgent` / `GetAgentOnlineInfo` | ✅ | 按 connector 版本行 |
| 版本回滚 | `RollbackAgentVersion` | ✅ | 从已发布版本恢复草稿 |
| 移动资源夹 | `MoveAgentToFolder` | ✅ | |
| 复制 Bot | `CopyAgent` | ✅ | |
| 内置任务列表 | `GetAgentInnerTaskList` | ✅ | workflow/plugin/db/knowledge 引用 |
| App 下在线 Bot | `GetOnlineAgentByApp` | ✅ | 查 app 绑定 agent 在线快照 |
| App 在线元数据 | `GetOnlineAppData` (AppService) | ✅ | 发布版本 + workflow |
| Bot 模板市场 | `ListAgentTemplates` | ⚠️ | 内置模板子集，无 DB 市场 |
| Playground 草稿编辑 AGW | `GetDraftBotInfo` / `UpdateDraftBotInfo` / `GetOnboarding` | ✅ | 路径对齐 Coze；映射 `Agent` CRUD |
| agentflow 多节点运行时 | — | ❌ | 用 Workflow 执行图代替 |
| crossdomain/agentrun | — | SKIP | Conversation SSE |

---

## App 能力矩阵

| Coze 能力 | MindCore API | 状态 | 说明 |
|-----------|--------------|------|------|
| 创建/更新项目草稿 | `CreateApp` / `UpdateApp` | ✅ | |
| 发布绑 workflow 版本 | `PublishApp` + releases | ✅ | |
| 复制项目 | `CopyApp` | ✅ | 含会话模板草稿复制 |
| 在线项目数据 | `GetOnlineAppData` (AppService) | ✅ | 发布记录 + workflow 版本 |
| 会话模板 draft | `SaveAppConversationTemplate` | ✅ | |
| 会话模板 online | 发布时 `PublishForApp` | ✅ | draft → online 表 |
| 列出模板 | `ListAppConversationTemplates` | ✅ | `online_only` 查询在线 |
| GetDraftIntelligenceInfo 一站式 | — | ⚠️ | 需前端组合 `GetApp` + templates |
| connector 维度 App 发布校验 | — | ⚠️ | Agent 侧完整，App 侧简化 |
| ES ProjectEventBus | — | SKIP | |

---

## 仍不对齐（需单独排期）

1. **Playground AGW**：Coze `UpdateDraftBotInfoAgw` 等大量 playground 路由 — 需在 `playground.proto` 定义并逐步映射到 `UpdateAgent`。
2. **Agent 运行时图**：Coze `agentflow`（plugin/knowledge/database 工具节点）— MindCore 依赖已发布 Workflow + Conversation，不是 1:1 移植。
3. **模板市场持久化**：`ListAgentTemplates` 当前为内置种子；若要运营配置需 `agent_template` 表。
4. **Phase 7 ETL**：历史 Coze 数据导入。

---

## 验收建议

```bash
cd app/mindcore && make build
MINDCORE_BASE_URL=http://127.0.0.1:8400 ./scripts/verify-coze-migration-phases.sh  # Phase 5 发布编排
# 新增能力：手工或扩展脚本调用
# POST /v1/agent-version/rollback
# POST /v1/app/copy
# GET  /v1/app/online?app_id=
# GET  /v1/app/conversation-templates?app_id=
```

维护：每补齐一项将上表状态改为 ✅ 并链接 PR/提交。
