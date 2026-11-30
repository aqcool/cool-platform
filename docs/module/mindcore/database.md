# MindCore 数据库设计

MindCore 是 AI 中台运行时，只保留后端资产、运行审计和 trpc-agent-go 适配所需状态。不恢复 Coze C 端、草稿、历史版本、版本化发布记录或 online connector，也不保留 MindCore 自有 conversation/message 表。Agent 仅在当前记录上保存直接发布标记和发布时间。

## 核心资产表

| 表名 | 说明 |
|------|------|
| `credential` | 租户外部服务凭据；敏感 payload 加密保存，前端只见摘要 |
| `integration` | 租户级供应商连接，保存模板、endpoint、健康与启用状态 |
| `integration_capability` | 集成下可调用的模型、处理或生成服务；每项保存明确的 `adapter_key` |
| `integration_usage` | 每次真实上游调用尝试的用量、结果、延迟、费用与 trace 事实 |
| `agent` | Agent 定义、提示词、模型配置、Knowledge 绑定与召回配置、应用中心发布状态与租户默认标记 |
| `agent_tool` | Agent 绑定 Tool |
| `agent_database` | Agent 绑定 Database |
| `agent_workflow` | Agent 绑定 Workflow，entry workflow 作为编排入口 |
| `agent_run` | Agent 执行记录 |
| `workflow` | Coze/VueFlow JSON DAG 定义 |
| `workflow_reference` | Workflow 引用关系 |
| `workflow_execution` | Workflow 执行记录 |
| `workflow_run_event` | Workflow 运行事件 |
| `node_execution` | Workflow 节点执行记录 |

## 能力资产表

| 表名 | 说明 |
|------|------|
| `plugin` | 插件定义 |
| `tool` | 插件工具定义与参数 schema |
| `plugin_oauth_auth` | 插件 OAuth 授权 |
| `knowledge` | 知识库 |
| `knowledge_item` | 文档、网页、手工内容、FAQ、Wiki、图片、音频和视频内容 |
| `chunk` | 最小知识单元，保留 Item 内父子分块关系 |
| `knowledge_vector_point` | 默认 PostgreSQL 向量索引点（Chunk / Entity / Relation / Media 四命名空间，可选切换 Qdrant） |
| `knowledge_graph_entity` | 默认 PostgreSQL LightRAG 知识图谱实体表（可选切换 Neo4j） |
| `knowledge_graph_relation` | 默认 PostgreSQL LightRAG 知识图谱关系及聚合权重表（可选切换 Neo4j） |
| `knowledge_graph_evidence` | 默认 PostgreSQL LightRAG 图谱 Chunk 证据追溯表（支持精准删除与重算） |
| `database_source` | 受控数据库源 |
| `database_table` | 受控数据表 |
| `database_field` | 数据表字段 schema |
| `database_record` | managed database 记录 |
| `database_query_log` | Database tool/query 审计 |

## Trace / Evaluation

| 表名 | 说明 |
|------|------|
| `tool_execution` | Plugin、Knowledge、Database、Skill、CodeExecutor 等工具调用审计 |
| `evaluation_set` | EvalSet 定义，绑定 Agent/Workflow/Skill 等目标 |
| `prompt_template` | 租户提示词模板资源 |
| `skill` | 租户技能资源，正文和附加文档 |
| `evaluation_case` | EvalCase 输入、期望、rubrics、tool fixture、metadata |
| `evaluation_run` | Evaluation run 结果、metric results、tool trajectory、trace/span 关联 |

## Integration 数据约束

- `credential` 的敏感内容使用 AES-GCM 加密；连接查询不返回明文。
- `integration_capability` 以 `(tenant_id, integration_id, category, capability_type, external_id)` 唯一标识供应商能力。
- `integration_capability.billing_rates` 保存能力创建/编辑时的人民币计费声明快照；每项包含 `metric`、`unit_quantity`、可选 `price` 和 `currency`。`metadata_available` 标记规格与价格是否来自可信目录或人工确认，不能把缺失元数据当成“不支持”。
- 运行适配器归属于具体 `integration_capability.adapter_key`；同一 Provider 可以同时承载对话、向量、重排、OCR、文档解析等不同协议，`integration` 不保存全局驱动字段。
- Agent/Workflow 的稳定模型引用为 `integration_id + capability_id`。
- `integration_usage` 一次上游调用尝试一行，失败也写入；`(tenant_id, request_id, attempt)` 唯一，保证幂等。
- `node_execution` 与 `tool_execution` 的 `execution_key` 只对非空值建立部分唯一索引；GraphAgent 运行记录必须写入非空逻辑执行键，启动硬切会清理不兼容的旧运行记录。
- 用量查询索引至少覆盖 `(tenant_id, capability_id, created_at)`、`(tenant_id, integration_id, created_at)` 与 `(tenant_id, created_at)`。
- 当前不建立调用聚合表；今日、7 天、30 天与趋势直接从事实表聚合。

## Agent 默认约束

- `agent.is_default` 为 `NOT NULL DEFAULT false`。
- 部分唯一索引 `agent_one_default_per_tenant` 约束 `UNIQUE (tenant_id) WHERE is_default=true AND deleted_at IS NULL`。
- 设置默认必须与清除同租户旧默认在同一事务中完成。只有已启用且已发布的 Agent 可以成为默认。
- Agent 下架或软删除时同步清除 `is_default`。

## Knowledge 存储约束

- 业务事实表为 `knowledge`、`knowledge_item`、`chunk`，不保存版本、审核或摄取任务表。
- `chunk` 是最小知识单元；`parent_id` 保留父子分块，`locator` 表达页码、时间段和画面区域。
- 文档、FAQ、Wiki、图片、音频和视频统一落入 `knowledge_item`，差异数据进入 `media_info`、`artifacts`、`source_refs` 和自定义元数据。
- AnyDoc/pdf-inspector 的规范化 Markdown、内嵌图片和解析元数据只写对象存储及 Item/Chunk JSON 引用；基础文档解析不增加表，也不作为 Integration 绑定。
- Hatchet 启用时保存异步摄取运行历史，MindCore 只在 Item 上保存 `hatchet_run_id` 和当前处理状态；未启用 Hatchet 时退回进程内有界异步 Worker。
- **向量后端**（`KNOWLEDGE_VECTOR_BACKEND`，默认 `postgres`）：默认使用 PostgreSQL `knowledge_vector_point` 表保存 Chunk / Entity / Relation / Media 四类向量与元数据过滤；在安装 `pgvector` 扩展的 PostgreSQL（Docker 默认 `pgvector/pgvector:pg17`）上自动维护 `embedding_vec vector` 列及按 `(capability_id, dimension)` 隔离的局部 HNSW 索引（≤2000 维 `vector_cosine_ops`，2001–4000 维 `halfvec_cosine_ops`），余弦检索下推至数据库内执行；无扩展或 SQLite 测试环境自动降级为内存精确余弦计算。仍支持按需切换至外部 Qdrant。
- **词法检索**：PostgreSQL 启动时自动启用 `pg_trgm` 扩展并在 `chunk.content` 上建立 `gin_trgm_ops` GIN 索引，配合中英数混排档案分词与 Okapi BM25（`k1=1.5, b=0.75`）+ 精确短语加权，与向量/图谱/时序通道通过 RRF 融合。
- **图谱后端**（`KNOWLEDGE_GRAPH_BACKEND`，默认 `postgres`）：默认使用 PostgreSQL `knowledge_graph_entity`、`knowledge_graph_relation`、`knowledge_graph_evidence` 三表实现 LightRAG 风格图谱检索与证据重算，支持按需切换至外部 Neo4j（物理边类型固定为 `KNOWLEDGE_RELATION`，业务关系类型保存在属性中）。
- Agent 的知识库绑定和召回参数直接保存在 `agent.knowledge_config`，不建立 Agent-Knowledge 关联表。
- 服务启动时会检查已删除的 Knowledge/Chunk 列；命中后直接删除旧知识表，再由 ENT 创建 `knowledge`、`knowledge_item`、`chunk`。旧数据不转换、不备份、不双写，也没有兼容读取路径。
- `knowledge.processing_config` 与 `knowledge.model_bindings` 使用 JSONB 保存当前强类型 API 对象；服务端拒绝未声明字段，不读取旧结构。模型绑定全部引用当前租户 IntegrationCapability。

## 个人空间

- `favorite` 只保存收藏关系：id、tenant_id、user_id、resource_type、resource_id、created_at/updated_at；唯一索引 `(tenant_id,user_id,resource_type,resource_id)`，另有本人时间索引。resource_type 固定 agent/prompt_template/skill/knowledge；不复制名称/内容，不以关联外键阻止资源删除，失效关系可取消。
- `artifact` 保存元数据索引：id、tenant_id、user_id、app_name、session_id、scope、name、version、mime_type、size_bytes、agent_id、run_id、storage_status、created_at/updated_at。唯一索引 `(tenant_id,user_id,app_name,scope,name,version)`，另有本人时间索引。
- app_name 保留真实存储 namespace；新运行固定 `mindcore:<tenant>`，旧 Workflow 为 mindcore-workflow。scope 为 `session:<session_id>` 或 user（文件名前缀 user:）。文件事实仍在 trpc/S3，索引不存 bytes。
- storage_status 为 available/missing/deleted；逻辑删除保留底层文件与索引墓碑，历史同步不复活 deleted，文件缺失更新不覆盖 deleted。保留底层版本号避免旧引用下载同名新文件。
- 每个文件身份的最高未删除版本用于列表；索引写入失败保留底层文件但向上游返回错误，历史同步可补齐。文件不存在时标记 missing，不隐藏或复制文件。
- 知识库个人列表复用 knowledge 的 tenant/owner 字段，不增加另一套知识表。

## 会话边界

MindCore 不再维护 `conversation` / `message` 事实表。多轮历史、session state、tool result、Skill load state、summary 由 `trpc-agent-go/session` 管理；session 后端优先使用 PostgreSQL，与 MindCore 主库统一部署、备份和审计。

## Workflow 运行控制约束

- `workflow_checkpoint` 保存 trpc graph 的完整 checkpoint tuple；`workflow_execution` 只保存业务状态、不可变恢复信封和当前 checkpoint 指针。
- `workflow_execution.control_action/control_requested_at` 是跨实例暂停的持久事实；Redis Pub/Sub 只负责降低通知延迟。
- `runtime_owner/runtime_lease_kind/runtime_lease_expires_at` 组成运行租约。`resume` 租约过期后可回收为 `interrupted`，`initial` 租约过期必须进入孤儿对账，不能默认重放外部副作用。
- execution 完成更新受 `runtime_owner` 条件保护，失去租约的实例不能覆盖新 owner 的状态。
- 后台 maintainer 对过期初始租约进行孤儿对账：最新 checkpoint 来源为 interrupt 时转为 `interrupted`，否则标记 `fail` 并要求副作用核对。终态 checkpoint 默认保留 7 天，无执行归属的 checkpoint 默认保留 24 小时；仍处于 `interrupted` 的 checkpoint 不按此策略清理。

## 明确不保留

以下表不属于当前 AI 中台目标，不应恢复：

- C 端 App/Project：`app`、`project`、folder/playground 类 C 端表。
- 草稿/版本化发布/online：`*_draft`、`*_version`、`*_publish`、`*_online`、`workflow_snapshot`；Agent 当前记录上的直接发布字段除外。
- 旧会话：`conversation`、`message`。
- 旧 Prompt/快捷指令：`prompt`、`shortcut_command` 不再作为 MindCore 中台能力开放。
- 旧变量/记忆：`memory_variable`、`variable_schema` 不再由 MindCore 持久化；会话记忆和状态交给 `trpc-agent-go/session`。
- 旧复制/迁移任务：`data_copy_task`、`resource_copy_task`。

**更新时间**: 2026-08-15
