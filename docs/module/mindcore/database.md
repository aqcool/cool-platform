# MindCore 数据库设计

## 核心表

### Agent 相关

| 表名 | 说明 |
|------|------|
| `agent` | Agent 定义 |
| `single_agent_version` | Agent 版本 |
| `single_agent_publish` | Agent 发布记录 |
| `agent_tool_version` | Agent 工具版本 |
| `agent_to_database` | Agent-数据库关联 |
| `agent_tool_draft` | Agent 工具草稿 |

### App 相关

| 表名 | 说明 |
|------|------|
| `app` | App 定义 |
| `app_release_record` | App 发布记录 |
| `app_static_conversation_draft` | 静态会话草稿 |
| `app_static_conversation_online` | 静态会话线上版 |
| `app_dynamic_conversation_draft` | 动态会话草稿 |
| `app_dynamic_conversation_online` | 动态会话线上版 |
| `app_conversation_template_draft` | 会话模板草稿 |
| `app_conversation_template_online` | 会话模板线上版 |

### Workflow 相关

| 表名 | 说明 |
|------|------|
| `workflow` | Workflow 定义 |
| `workflow_version` | Workflow 版本 |
| `workflow_snapshot` | Workflow 快照 |
| `workflow_reference` | Workflow 引用 |
| `workflow_run_event` | Workflow 运行事件 |

### Knowledge 相关

| 表名 | 说明 |
|------|------|
| `knowledge` | 知识库 |
| `knowledge_document` | 知识库文档 |
| `knowledge_document_review` | 文档审核 |
| `chunk` | 文档切片 |
| `kv_entries` | KV 存储 |

### Conversation 相关

| 表名 | 说明 |
|------|------|
| `conversation` | 会话 |
| `message` | 消息 |
| `node_execution` | 节点执行记录 |
| `trace_span` | 链路追踪 |
| `variable_instance` | 变量实例 |

### 其他

| 表名 | 说明 |
|------|------|
| `project` | 项目 |
| `prompt` | Prompt 模板 |
| `plugin` | 插件 |
| `plugin_draft` | 插件草稿 |
| `plugin_version` | 插件版本 |
| `integration` | 集成配置 |
| `database` | 数据库连接 |
| `online_database` | 线上数据库 |
| `test_set` | 测试集 |
| `test_case` | 测试用例 |
| `template` | 模板 |
| `shortcut_command` | 快捷命令 |
| `memory_variable` | 记忆变量 |
| `memory_variable_meta` | 记忆变量元数据 |
| `data_copy_task` | 数据复制任务 |
| `resource_copy_task` | 资源复制任务 |

---

**更新时间**: 2026-05-17 03:18:00