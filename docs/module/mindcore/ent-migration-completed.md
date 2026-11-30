# MindCore Ent Schema 迁移完成记录

> **迁移日期**: 2026-04-26
> **变更名称**: complete-ent-schema
> **执行状态**: 完成
> **关联文档**: [migration-guide.md](./migration-guide.md)

---

## 一、迁移概述

本次迁移补全了 MindCore 的 Ent schema，从 25 个表扩展到 62 个表（新增 37 个表，修改 14 个现有表）。

---

## 二、新增表清单（37 个）

### P0 核心表（2 个）

| 表名 | 用途 |
|------|------|
| `node_execution` | 节点级执行记录 |
| `workflow_run_event` | Workflow 运行事件流 |

### P1 版本管理表（9 个）

| 表名 | 用途 |
|------|------|
| `single_agent_version` | Agent 版本快照 |
| `single_agent_publish` | Agent 发布流水 |
| `agent_tool_draft` | Agent-Tool 草稿绑定 |
| `agent_tool_version` | Agent-Tool 版本绑定 |
| `agent_to_database` | Agent-Database 关联 |
| `plugin_draft` | 插件草稿 |
| `plugin_version` | 插件版本 |
| `tool_draft` | 工具草稿 |
| `tool_version` | 工具版本 |

### P1 发布历史表（2 个）

| 表名 | 用途 |
|------|------|
| `app_release_record` | 应用发布记录 |
| `online_databases` | 数据库发布态 |

### P2 增强功能表（12 个）

| 表名 | 用途 |
|------|------|
| `api_key` | API Key 管理 |
| `workflow_reference` | Workflow 引用关系 |
| `workflow_snapshot` | Workflow 运行快照 |
| `knowledge_document_review` | 知识文档审阅 |
| `plugin_oauth_auth` | 插件 OAuth 认证 |
| `variable_instance` | 变量实例 |
| `variables_meta` | 变量元数据 |
| `files` | 文件管理 |
| `trace_span` | 分布式 Trace Span |
| `memory_variable` | 记忆变量 |
| `memory_variable_meta` | 记忆变量元数据 |
| `resource_copy_task` | 资源复制任务 |

### P3 可选功能表（12 个）

| 表名 | 用途 |
|------|------|
| `template` | 模板库 |
| `data_copy_task` | 数据复制任务 |
| `shortcut_command` | Agent 快捷指令 |
| `kv_entries` | KV 存储 |
| `app_conversation_template_draft` | 会话模板草稿 |
| `app_conversation_template_online` | 会话模板在线版 |
| `app_dynamic_conversation_draft` | 动态对话草稿 |
| `app_dynamic_conversation_online` | 动态对话在线版 |
| `app_static_conversation_draft` | 静态对话草稿 |
| `app_static_conversation_online` | 静态对话在线版 |
| `chat_flow_role_config` | Chatflow 角色配置 |
| `chatflow_role` | Chatflow 角色 |

---

## 三、修改的现有表（14 个）

### 字段新增（3 个）

| 表 | 新增字段 |
|----|----------|
| `workflow` | `flow_mode`, `schema_type`, `collaborator_mode` |
| `workflow_version` | `tenant_id`, `input_params`, `output_params`, `status`, `rollback_flag`, `created_at`, `updated_at`, `deleted_at` |
| `run` | `execute_id`, `mode`, `sync_pattern`, `root_execution_id`, `operator_id`, `node_count`, `connector_id`, `log_id`, `resume_event_id` |

### 软删除支持（11 个）

为以下现有表添加 `deleted_at` 字段和 `SoftDeleteMixin`：

`agent`, `app`, `workflow`, `conversation`, `knowledge`, `knowledge_document`, `message`, `run`, `plugin`, `tool`, `database`

---

## 四、现有表 ID 类型调整

为支持外键关系，以下现有表的 ID 类型从 `int` 改为 `int64`：

`plugin`, `tool`, `database`, `prompt`

---

## 五、命名规范统一

为统一命名规范，去除不必要的 `info`、`resource` 后缀：

| 原表名 | 新表名 | 原结构体名 | 新结构体名 |
|--------|--------|------------|------------|
| `database_infos` | `databases` | `DatabaseInfo` | `Database` |
| `prompt_resources` | `prompts` | `PromptResource` | `Prompt` |
| `online_database_info` | `online_databases` | `OnlineDatabaseInfo` | `OnlineDatabase` |

---

## 六、新增 Mixin

- `SoftDeleteMixin` - 软删除支持（`deleted_at` 字段）

---

## 七、索引设计

所有新增表均包含以下索引策略：
- 租户隔离索引：`(tenant_id, ...)`
- 外键索引：所有关联字段
- 业务查询索引：按高频查询字段创建

---

## 八、外键关系

| 关系 | 说明 |
|------|------|
| `node_execution.run_id` → `run.id` | 节点执行记录关联运行记录 |
| `workflow_run_event.run_id` → `run.id` | 运行事件关联运行记录 |
| `single_agent_version.agent_id` → `agent.id` | Agent 版本关联 Agent |
| `agent_tool_draft/version` → `agent.id`, `tool.id` | Agent-Tool 关联 |
| `plugin_draft/version.plugin_id` → `plugin.id` | 插件版本关联插件 |
| `tool_draft/version.tool_id` → `tool.id` | 工具版本关联工具 |
| `app_release_record` → `app.id`, `workflow.id` | 发布记录关联应用和工作流 |
| 会话模板表 → `app.id` | 会话模板关联应用 |
| `chatflow_role_config/chatflow_role` → `workflow.id` | Chatflow 角色关联工作流 |

---

## 九、验证结果

- 所有 37 个新表创建成功
- 索引创建成功
- 外键关系定义正确
- MindCore 服务启动正常
- 现有查询不受影响

---

## 十、后续工作

| 任务 | 状态 | 说明 |
|------|------|------|
| 实现 API 层接口 | 已完成 | AgentVersion, PluginVersion, ToolVersion, AppReleaseRecord, MemoryVariable, APIKey, File, TraceSpan |
| 实现 Runtime 写入逻辑 | 已完成 | node_execution, workflow_run_event |
| 实现版本管理功能 | 已完成 | CreateAgentVersion/PublishAgent, CreatePluginVersion, CreateToolVersion |
| 实现前端 Trace 面板 | 待前端集成 | - |
| 实现记忆库服务 | 已完成 | MemoryVariableService |
| 实现模板库管理 | 待后续 | - |

---

**更新时间**: 2026-05-17 03:18:00
