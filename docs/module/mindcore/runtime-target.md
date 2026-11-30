# MindCore AI Runtime Target

## 定位

MindCore 是项目的 AI 中台运行时，不再承载 Coze 的 C 端应用、草稿、历史版本、版本化发布记录、online connector 或会话运营能力。Agent 仅保留当前配置的直接发布状态，已发布 Agent 在独立用户工作空间的应用中心发现。

MindCore 保留并强化这些后端资产：

- Integration：模型与外部能力接入配置，模型调用只能从租户 Integration 获取。
- Agent：可运行 AI 实体，绑定模型、提示词、工具、知识库、数据库、工作流、代码执行能力。
- Workflow：Coze 风格 JSON DAG 继续作为持久化与前端协议，内部逐步编译/适配到 trpc-agent-go runtime。
- Plugin / Tool：租户插件与工具资产，运行时编译为 trpc-agent-go tool。
- Knowledge：知识库资产，运行时编译为 retriever/knowledge tool。
- Database：受控数据表资产，运行时暴露为带权限的 database tool。
- Trace / Run：运行审计与可观测记录，不承担会话上下文恢复。
- Artifact：代码执行、工具、Skill、Workflow 产生的文件和报告制品。

## 会话边界

MindCore 不再保留自己的对话与消息事实表。

- 删除 MindCore `conversation` 表。
- 删除 MindCore `message` 表。
- 消息历史、session state、tool result、Skill load state、summary 全部交给 `trpc-agent-go/session`。
- 会话管理仍然是 P0 能力，但它是 trpc session 管理，不是 MindCore conversation/message 表管理。
- trpc session 后端优先使用 PostgreSQL，与 MindCore 主库统一部署、备份和审计。
- 长期记忆交给 `trpc-agent-go/memory` 或其 MindCore 适配器，不与会话消息表混用。
- HTTP 运行入口可以接收 `session_id`；不传时由运行时创建或返回新的 session。
- `session_id` 是 trpc-agent-go session 标识，不映射到 MindCore conversation id。

MindCore 的运行入口应收敛为：

- Agent run/stream：按 Agent 资产组装 runtime 后执行。
- Workflow run/stream：按 Workflow DAG 执行，必要时使用 trpc graph/runner 能力。
- Session management：创建、查看、删除、清理 trpc session，但不写 MindCore conversation/message 表。

## 前端运行入口

用户运行界面使用独立 `/workspace` 布局，不复用管理后台侧栏、面包屑或多标签页：

- 工作空间首页：`/workspace`，精确查询当前租户的已启用、已发布默认 Agent；存在则替换进入固定对话，否则进入应用中心，不使用“最新发布”降级策略。
- 应用中心：`/workspace/apps`，只展示当前租户已发布且已启用的 Agent。它不是管理后台菜单，不展示未实现的 App 或知识空间入口。
- 固定 Agent 对话页：`/workspace/agents/:agentId/chat`，路由参数确定唯一 Agent，页面内不提供 Agent 切换；左侧仅展示该 Agent 的 trpc session，支持新建、恢复和删除。
- 固定 Workflow 调试页：`/mindcore/workflow/:workflowId/run`，路由参数确定唯一 Workflow，编辑器的运行入口保存当前定义后跳转到该页面。

运行页使用 `web/src/components/ai-elements` 的 Conversation、Message、PromptInput、Task、Tool、Agent、Context、Node、Artifact 和 CodeBlock 组件。VueFlow 只负责 Workflow 画布，运行事件由页面适配为节点状态、工具调用、产物和结构化输出；Workflow 调试页通过 `/v1/workflow/run-stream` 消费同一 GraphAgent 执行流，运行过程中持续刷新节点 trace 和文本输出；旧的编辑器内嵌 RunPanel 不再作为运行入口。

## Runtime Event 契约

纯 Agent 与 Entry Workflow 都通过 `/v1/agent/chat` 输出同一套 SSE 事件。事件的公共 envelope 包含 `agent_run_id`、`workflow_execution_id`、`session_id`、`node_id`、`content` 和 `data`；事件类型包括：

- 生命周期：`chat.started`、`workflow.started`、`node.started`、`chat.completed`、`chat.error`。
- 消息与推理：`message.delta`、`message.completed`、`reasoning.delta`、`plan.updated`。
- 能力调用：`tool.started`、`tool.completed`、`knowledge.started`、`knowledge.retrieved`、`skill.started`、`skill.completed`、`database.started`、`database.completed`。
- 产物：`artifact.created`。

trpc-agent-go `event.Event` 在适配器边界投影为框架无关的 Runtime Event；Workflow Agent 节点和显式 Knowledge、Plugin、Database 节点复用 Workflow Stream 转发同一事件。公共对话页直接以这些事件驱动 ai-elements 的 Tool、Reasoning、Plan、Sources 和 Artifact 展示。

## Integration 可靠性契约

Integration 的运行边界按“连接实例”而不是 Provider 划分。同一租户可以创建多个相同供应商连接，每个连接拥有独立 endpoint、credential、验证状态和能力；前端不得把同供应商连接合并后只操作第一条。

- 新连接和配置/密钥发生变化后的连接处于 `draft`，不能参与运行。
- `status=active` 表达用户期望启用；运行资格还要求 `health=healthy`。`last_test_at` 仅记录最近一次连接测试时间，不设置运行有效期。
- 禁用连接不会被连接测试意外重新启用；配置或凭据变化会清除健康状态，重新启用前必须通过连接验证。
- Agent 和 Workflow 持久化稳定模型引用：

```json
{"integration_id":"123","capability_id":"456","model":"qwen-plus"}
```

其中 `integration_id + capability_id` 是权威身份，`model` 只是可读快照。运行时从能力重新解析真实 `external_id`，不会把引用 JSON 发送给供应商。项目不保留旧引用兼容逻辑。

- 被 Agent、Multi-Agent 配置或 Workflow 节点引用的连接/能力禁止删除；先解除引用后才能软删除。
- 可运行 Provider 目录只暴露已有真实驱动的 OpenAI-compatible 系列；未实现原生驱动的 Provider 不进入目录。
- 模型与业务出站 endpoint 统一经 `pkg/security/outbound_http.go` 校验：默认仅允许公网 HTTP(S)（可通过 `COOL_ALLOW_PRIVATE_OUTBOUND=true` 放行政企私有网段），解析后的回环、链路本地/云元数据及平台内部服务名在任何模式下都会在校验与固定 IP 拨号阶段被阻断（防 SSRF/DNS rebinding），且出站响应体上限为 10MB。
- Credential 的 `encrypted_payload` 必须使用 `MINDCORE_ENCRYPTION_SECRET_KEY` 注入的 32 字节密钥进行 AES-GCM 加密；缺少密钥时 MindCore 拒绝启动/写入，解密认证失败不会回退明文。生产环境应由 Secret Manager/Kubernetes Secret 提供并保持可恢复备份。
- 每次真实上游能力调用在适配器边界写入一行 `integration_usage`，失败也记录；模型记录 token，生图/视频记录产物数，ASR/TTS 记录音频时长，OCR/文档解析记录页数，并关联 trace/span。当前不建立聚合表。

旧的 conversation/message API 直接删除，不保留兼容入口。当前没有旧数据迁移负担。

## Runtime 分层

```text
MindCore HTTP/API
  -> Biz: Agent / Workflow / Plugin / Knowledge / Database / Integration
    -> infra/agent Runtime / Workflow Compiler
      -> trpc-agent-go runner / graph / llmagent / tool / codeexecutor
        -> session / memory / artifact / telemetry / evaluation / evolution
```

业务资产归 MindCore 管，运行时状态归 trpc-agent-go 管。

`internal/infra/agent` 是 Agent 运行时唯一实现位置；独立 Agent 与 Workflow Agent 节点复用同一 Runtime。`internal/infra/workflow/adapter` 仅保留 Workflow Provider 和租户 Integration 模型解析，不再承载通用 Agent Runner。

## 运行时开关

- `MINDCORE_AGENT_CODE_EXECUTOR=local|sandbox`：为 Agent 的 trpc-agent-go `workspace_exec` / `skill_run` 启用 CodeExecutor。默认关闭；`local` 仅用于开发，当前构建未提供 sandbox 后端时会关闭能力而不是回退 local。
- `MINDCORE_AGENT_CODE_EXECUTOR_TIMEOUT`：Agent CodeExecutor 单次命令默认超时，默认 `30s`。
- `MINDCORE_AGENT_CODE_EXECUTOR_WORKSPACE_ROOT`：Agent local CodeExecutor workspace 根目录。
- `MINDCORE_SHARED_SKILLS_ROOT` / `MINDCORE_SKILLS_ROOTS` / `MINDCORE_SKILLS_ROOT` / `SKILLS_ROOT`：启用共享文件系统 Skill repository。未配置时 Agent 不自动暴露 Skill 工具。
- `MINDCORE_TENANT_SKILLS_ROOT`：租户 Skill 根目录模板，支持 `{tenant_id}` / `{tenant}` 占位。
- `MINDCORE_USER_SKILLS_ROOT`：用户 Skill 根目录模板，支持 `{tenant_id}` / `{tenant}` / `{user_id}` / `{user}` 占位。
- `MINDCORE_AGENT_WORKSPACE_EXEC_ALLOWED_COMMANDS` / `MINDCORE_AGENT_WORKSPACE_EXEC_DENIED_COMMANDS`：控制 Agent `workspace_exec` 可执行命令。
- `MINDCORE_AGENT_SKILL_RUN_ALLOWED_COMMANDS` / `MINDCORE_AGENT_SKILL_RUN_DENIED_COMMANDS`：控制 Skill `skill_run` 可执行命令。
- `MINDCORE_WORKFLOW_CODE_EXECUTOR=local|sandbox`：独立控制 Workflow Code 节点，默认关闭；`local` 仅用于开发，sandbox 不可用时失败关闭。
- `MINDCORE_WORKFLOW_CODE_EXECUTOR_TIMEOUT`：Workflow Code 节点默认超时，默认 `30s`。
- `MINDCORE_WORKFLOW_CODE_EXECUTOR_WORKSPACE_ROOT`：Workflow local CodeExecutor workspace 根目录。
- `COOL_ALLOW_PRIVATE_OUTBOUND`：是否允许向私有内网网段发起出站 HTTP 请求，默认 `false`；开启后仍永远封锁本机回环、云元数据与平台内部服务名。
- `COOL_OFFLINE_MODE`：设为 `true` 时关闭外网 `models.dev` 模型目录刷新，仅使用内置模型目录；联网模式下刷新失败自动进入 10 分钟冷却期。

Workflow Code 节点与 Agent/Skill 已统一使用 trpc-agent-go CodeExecutor，不再保留 MindCore 自有 runner 或 goja 路径。MindCore 的薄适配层负责结构化协议：映射后的输入写入 `$WORK_DIR/inputs.json`；代码必须将 `{"outputs": {...}}` 写入 `$OUTPUT_DIR/result.json`；声明与实际输出字段必须一致；`$OUTPUT_DIR/artifacts/` 下的文件通过 Artifact service 收集。stdout/stderr 只进入 trace，不作为业务输出。Artifact service 复用 `storage.s3` / `storage.bucket` 配置写入 S3/MinIO，未配置 storage 时仅使用 in-memory backend 作为开发兜底。生产环境必须使用真正隔离的 sandbox/container 后端，不启用 `local`。

Agent 的 Skill 绑定复用现有 `bot_ext_info` 字段，不新增 public Proto 字段。推荐格式：

```json
{"skills":["refund-playbook","policy-review"]}
```

运行时按当前请求上下文合并 shared、tenant、user Skill roots，再只向 trpc-agent-go 暴露当前 Agent 显式绑定的 Skill；未配置 `bot_ext_info.skills` 时不会把全局 Skill repository 整体暴露给 Agent。

Agent Planner 也复用 `bot_ext_info` 字段，不新增 public Proto 字段。Planner 默认关闭，避免升级后隐式改变提示词、thinking 参数和 token 消耗；需要时由 Agent 显式配置：

```json
{"planner":{"enabled":true,"type":"builtin","reasoning_effort":"high"}}
```

或：

```json
{"planner":{"enabled":true,"type":"react"}}
```

`builtin` / `thinking` Planner 适合支持原生思考的模型，会向 trpc-agent-go model request 注入 `reasoning_effort`、`thinking_enabled`、`thinking_tokens` 等参数；`react` Planner 适合不支持原生 thinking 的模型，会注入显式规划指令并处理规划响应。工具调用边界仍由 Agent 绑定资源、Skill 显式绑定、workspace/skill command allow/deny list 和 `MaxIterations` 共同控制，Planner 不能越权暴露未绑定工具。

Agent IDE 必须以同一份资源组合编辑运行时：模型从租户 Integration 选择，Plugin/Workflow/Knowledge/Database 从资源库绑定，Skill 以资源名称进入 trpc-agent-go Skill repository，Prompt Template 只负责把独立资源内容填充到 Agent 的系统提示词。IDE 同时编辑 `bot_ext_info.planner` 与 `bot_ext_info.generation`，后者包含 `temperature`、`max_tokens`、`max_iterations`，并在运行摘要中显示实际绑定数量。Session、Artifact、CodeExecutor、Telemetry 属于服务端托管能力，只展示运行事实，不在 Agent 表单复制一套配置；当前没有 MCP provider/API，因此 IDE 不伪造 MCP 绑定入口。

Agent/Workflow 的 trpc-agent-go tool 调用通过 ToolCallbacks 写入 `tool_execution`，覆盖插件工具、知识检索工具、database tool、`workspace_exec`、`skill_load`、`skill_run` 等运行时工具。Knowledge 检索会以 `knowledge_retrieval_<knowledge_id>` 写入 request/response。Workflow `agent` 节点和纯 Agent 入口均关联 `run_id` / `workflow_id` / `agent_id`；`/v1/workflow/run-trace` 返回节点执行、工具调用、数据库访问三类结果，独立 Workflow 运行调试页实时展示这些 trace。

Agent HTTP 入口统一创建 `agent_run` 业务记录：`run_id` 始终表示 Agent Run ID，纯 Agent、Multi-Agent、entry Workflow 三种模式均使用同一生命周期；entry Workflow 的执行 ID 独立写入 `workflow_execution_id`。纯 Agent/Multi-Agent 的工具和数据库调用直接关联 Agent Run ID，entry Workflow 的调用记录继续关联 WorkflowExecution，再由 AgentRun 串联。`/v1/agent-run/detail` 会聚合两类执行 ID 下的工具/知识调用、数据库调用与产物引用；`/v1/agent-run/list` 只返回基础运行字段。

Multi-Agent 运行时按 trpc-agent-go `ParallelAgent` 的隔离语义执行：从 `start` 可达图计算稳定拓扑层，同层子 Agent 并行运行，每个分支使用 `<root_session>/multi/<node_id>` 独立 session；首个分支失败会取消同层兄弟，根 session 只按画布顺序合并结果和 trace/artifact 元数据。运行前拒绝环路及不可达 Agent 节点，输出中的 `parallel_layer`、`execution_index`、`branch_session_id` 用于审计和重放定位。当前 MindCore runner 暴露的是业务结果接口，因此复用 trpc 的并行/隔离契约而不直接构造 `ParallelAgent` 实例。

Knowledge 运行时固定采用 PostgreSQL + Qdrant + Neo4j + Hatchet：PostgreSQL 只保存 Knowledge/Item/Chunk 当前业务事实，Qdrant 保存 Chunk/Entity/Relation 向量，Neo4j 保存实体、业务关系、Chunk evidence 与聚合权重，Hatchet 保存摄取运行、重试和异步清理历史。内部 VectorStore/GraphStore 接口只用于业务边界与测试替身，不提供后端选择、旧数据迁移或兼容回退。统一 KnowledgeSearcher 同时供 Workflow Knowledge Component 和 trpc-agent-go Agent retriever 使用，召回模式与预算只由 Agent 配置决定。

解析基础设施统一由 `internal/infra/parser.Service` 提供，类型与 Provider 协议收口在 `internal/infra/parser/entity`；Knowledge Data 层只负责租户能力解析、持久化、分块和索引。基础文档默认走内置混合解析器：Office/OpenDocument/RTF/EPUB/CSV 通过独立 `anydoc-go` staticlib 在 Go 进程内解析并保留完整 Block/Note/Asset 关联；PDF 继续由独立 pdf-inspector CLI 逐页提取和检测 OCR 页。Corpus 可绑定 `document_parse` 和 OCR 能力，其中 HunyuanOCR 同时提供图片 spotting 与文档图片结构化 Markdown 解析。音视频知识已收口为 FFmpeg + ASR + Vision + audio-event + multimodal embedding 的 VideoRAG 编排：视频生成能力不参与解析；场景使用多帧表示、确定性时间邻接、跨视频 canonical 语义图和 rerank 阶段视觉复核。

Agent 的对话流采用 Coze Chatflow 的分层方式：Agent 是会话与工具选择的上层主体，`role=entry` Workflow 是固定对话入口，`role=tool` Workflow 是 Agent 可自主选择的工具。`POST /v1/agent/chat` 复用 trpc-agent-go session、MindCore AgentRun 和现有 Workflow stream，只增加 SSE 对话投影，不创建第二套 conversation/message 运行时。

Agent database tool 默认只读，支持 `query`；只有 Agent 数据库绑定显式声明 `access_mode=write` 时，运行时才允许 `insert`、`update`、`delete`。tool declaration 会暴露 Database `FieldList` 字段 schema，辅助模型生成合法 `values`。数据库 tool 复用 Workflow database provider，所有查询和写入都进入 `database_query_log`，结构化写入值不能被搜索匹配逻辑改写大小写。

trpc-agent-go 通过 session state delta 的 `temp:skill:artifacts` 暴露 `artifact://name@version` 引用。MindCore 后端会把这些引用提取到纯 Agent 运行响应的 `output_json.artifact_refs`，并在 Workflow `agent` 节点运行中写入对应工具/产物 trace，供 run-trace 和前端调试面板展示。

MindCore 启动时会把 trpc-agent-go 的 `telemetry/trace` tracer 接到项目 OTel TracerProvider。trpc Agent span 带有 `mindcore.runtime`、`mindcore.agent_id`、`mindcore.workflow_id`、`mindcore.workflow_execution_id`、`mindcore.session_id`、`mindcore.user_id` 等 attributes。纯 Agent run 会在响应 `output_json` 中返回 root `trace_id` / `span_id`，用于把 session、artifact refs、tool trace 和 OTel span 串起来。

Evaluation 的平台侧数据边界已建立：`evaluation_set` 绑定待评测 Agent/Workflow/Skill，`evaluation_case` 存输入、期望、rubrics、tool fixture 与 metadata，`evaluation_run` 按 case 存 metric results、trpc eval result、tool trajectory、trace/span 与运行状态。`POST /v1/evaluation/set/run` 已复用真实 Agent/Workflow runtime 和真实 Integration 执行 active cases，并计算 exact-match/contains 指标；不得用模拟模型服务作为验收。Skill 目标仍需独立运行时适配，亮屏浏览器 E2E 继续由 G4/T045 覆盖。

Evolution 暂不进入 P0 自动发布链路。MindCore 的目标是把 trpc-agent-go Evolution 作为 P2 治理能力接入：从 trpc session / run trace / evaluation outcome 中提炼 Skill candidate，经过 ReviewPolicy、Reviewer、Reconciler、SpecGate、SafetyGate、EffectivenessGate 和 HumanGate 后进入 `pending_approval`；人工批准后才写入 managed Skill repository，拒绝、回滚、禁用都必须保留审计。默认策略是只读 session、生成候选 revision，不自动改 Agent 绑定和线上 Skill。CandidateStore、ActivePointer、Publisher 后续应按租户隔离复用 MindCore Skill roots / Storage 能力。

## Workflow Graph 编译边界

Workflow 的 Coze/VueFlow definition JSON 继续作为数据库存储格式和前端编辑协议，唯一可保存、可运行的格式是 current Component Definition。所有执行都必须通过 trpc-agent-go `GraphAgent` 编译门禁；不符合当前结构的定义在启动时清理，运行时只使用 GraphAgent。

current Component Definition 的“可保存”现在等价于“能够由生产 GraphAgent 编译”：HTTP 创建/保存链路先校验 typed IR 与静态拓扑，再调用与运行时相同的 GraphAgent 编译器，递归解析并编译全部 SubWorkflow。占位 function graph 只用于结构测试，不能再作为 authoring 校验依据；child 缺失、循环引用、端口映射或类型不一致，以及尚未闭合语义的动态 Batch，都会在资产写入前返回明确错误。While 只有在同时声明初始条件端口和循环体尾部产生的 loop-carried 条件端口时才可保存。

当前节点到 runtime 能力的映射如下：

- `start`、`end`、`input`、`output`、变量、文本、JSON 等节点映射为普通 function 节点。
- `llm` 节点是纯 typed model adapter，只调用 trpc `model.Model` 并返回一次响应；`agent` 节点独立调用 trpc Agent runner，接收工具/函数和 Skill 能力并自主循环。两者不再通过 `agent_mode` 复用同一节点。`question_classifier` 保持控制节点，但启用 LLM 分类时按计费外部调用处理。
- `plugin`、Knowledge、Database、HTTP 是显式工作流步骤，使用 MindCore 权限/审计 adapter 调用对应 provider；它们不会被错误改造成依赖 message tool-call 的 `AddToolsNode`。
- `code` 通过 adapter 调用 trpc codeexecutor，并保留 MindCore 的租户、artifact 与审计边界。
- `sub_workflow` 映射为 subgraph/workflow 能力。

已落地的 trpc graph 子集接受无不可达节点、无未声明原始环的 typed 图，并已支持 `condition` / `question_classifier` 单选分支、多个 End、确定性并行 fan-out / all-of join、显式 `variable_aggregator` 条件 phi，以及 fixed/ForEach Loop BSP cycle。GraphAgent 编译器使用现有 MindCore capability provider 作为节点实现，执行 typed 节点和控制边。current Component Definition definition 的 State schema 只包含声明端口、工作流输出和内部 route/loop channel。节点只物化声明的上游输入并只写自己的 `output_ports` State delta；条件节点额外写稳定 branch ID，由 `AddConditionalEdges` 路由；并行分支用普通边分发，在多入边目标用 `AddJoinEdge` barrier 等待全部直接上游后仅执行一次；互斥条件分支则以普通边触发聚合节点，未执行分支的 typed binding 不会物化。Loop controller 用 `Command.GoTo` 在 body/done 之间路由，Break/Continue 只能在 `parent_id` 所属容器内生效，并由最大迭代数兜底。GraphAgent 能够传递流式 token、记录 NodeExecution、返回终点输出，并保持错误和取消传播。

其中 While Loop 已扩展为显式双条件合同：`initial_condition_variable` 只能来自循环外部，`loop_condition_variable` 必须来自 body tail 的 boolean/any 输出；首轮只读取初始条件，后续每个 BSP superstep 读取 loop-carried 条件，均受 `max_iterations` 和 checkpoint 保护。动态 Batch 仍需先闭合 shard 身份、并发、部分失败和按 shard 恢复语义。

生产 Engine 已注入租户隔离的 Ent `workflow_checkpoint` saver，保存完整 trpc `CheckpointTuple` 并更新 `workflow_execution` 的 definition hash、lineage、namespace 和当前 checkpoint 指针。真实 Loop 已验证多个 BSP superstep 持久化，以及按 checkpoint ID 恢复时从下一任务继续、不重跑 Start。`POST /v1/workflow/pause-run` 与 `POST /v1/workflow/resume-run` 已区分暂停和取消：暂停先持久化 `control_action=pause`，再通过 Redis 通知 run owner；owner 的数据库心跳会兜底读取暂停意图，并等待当前 BSP step 安全结束后写 interrupt checkpoint，执行状态置为 `interrupted(5)`。恢复原子认领同一个 run，使用运行时保存的 definition snapshot、runtime context、lineage、namespace 和 checkpoint ID，并持有可续约的 resume lease；崩溃后的过期 resume lease 可回收，旧 owner 的完成写入受 owner 条件保护。恢复前还会读取完整 checkpoint tuple 并强制校验 metadata source 为 `interrupt`，普通 step checkpoint 不能作为自动重放入口。后台 maintainer 会把带 interrupt checkpoint 的过期初始运行对账为 `interrupted`，把其他过期初始运行标记为需要副作用核对的 `fail`；终态 checkpoint 默认保留 7 天，无执行归属的 checkpoint 默认保留 24 小时，`interrupted` checkpoint 不按该策略删除。真实阻塞 HTTP 步骤已验证暂停后恢复不会重跑已完成 step。NodeExecution、ToolExecution 与 integration usage 已贯通 `invocation + step + node` 逻辑执行键，父子图按编译期调用路径隔离同名节点，重复 graph/tool callback 不再新增审计行，真实模型调用仍逐次计量；同一身份会派生稳定幂等键，非只读 HTTP/Plugin 透传 `Idempotency-Key`，托管数据库 insert 使用稳定记录 ID，OTel span 带 retry/resume/task 属性。自动崩溃恢复递归汇总完整 child graph 的真实副作用；仍未完成的是 Knowledge/Code 和不识别幂等键上游的确认/补偿实现。

### Workflow 变量与端口契约

前端采用 Langflow 风格的数据流交互。用户看到的是变量名，持久化和运行时使用稳定端口引用，不再以自由字符串作为变量事实来源：

```json
{
  "source_node_id": "node_123",
  "source_port_id": "output:primary",
  "display_name": "answer",
  "data_type": "string"
}
```

源节点同时声明不可变端口身份；显示名允许修改：

```json
{
  "output_ports": [
    { "id": "output:primary", "display_name": "answer", "data_type": "string" }
  ]
}
```

- 节点的可消费值只能来自 Start 输入或图上游节点输出；输入 `/` 打开上下文选择器，选择后写入稳定的 `source_node_id + source_port_id` 引用。
- Start 只有显式声明的输入端口才会进入上下文；空 Start 不再隐式补 `query`。结束、检索、JSON、分类、ForEach 等必填输入为空时，编辑器和后端编译门禁都会直接指出“未选择上游变量”。
- trpc 编译门禁逐字段核对直接变量与 `input_bindings`；模板字段必须保存 `input_segments`，其中引用片段携带 stable ref。缺少 stable ref 的直接变量或手工键入的 `{{.name}}` 只能作为草稿，不能进入 `trpc_graph` 运行。
- 模板字段同时保存文本片段与引用片段；`{{.answer}}` 只是编辑器依据片段生成的显示文本。current Component Definition adapter 直接按引用片段从 typed State 取值并物化节点配置，不再通过显示名变量字典做模板替换。同名输出来自不同端口时不会串值。
- VueFlow edge 必须持久化 `source_handle`、`target_handle` 和 `kind=data|control`。数据边建立端口绑定，控制边决定调度；条件 `label` 只允许出现在控制边。编辑器创建数据边时同步写入 `input_bindings` / `input_segments`，断边或删除源节点时同步删除引用并清空对应显示值，禁止保存悬空引用。
- 节点显示名称和 `output_variable` 可以修改，但稳定端口 ID 不随显示名称变化。复制节点时生成新的 node ID，复制端口定义但不复制入边引用。
- 编译门禁按同一字段绑定的稳定引用数量核对，不用 `display_name` 做身份匹配；因此显示名重命名不会让已存在的 node/port 引用失效。`display_name` 仅用于编辑器呈现和对外输出命名。current Component Definition executor 直接接收 resolved typed value 及其 source node/port 元数据，不再生成私有字符串别名，也不按上游显示名取值。
- Loop / Batch 的“当前项”和“索引”是容器每轮产生的稳定输出端口，不是用户手填的全局变量。循环体子节点通过 `parent_id` 获得容器上下文，并在输入框中使用 `/` 选择这些端口；编译器把容器到子节点的作用域关系视为作者态上游关系。
- 编译器把稳定引用解析为内部 state key；当前格式为 `wf/current/<base64url(node_id)>/<base64url(port_id)>`。并行分支即使都显示为 `answer` 也不会互相覆盖。
- trpc `StateGraph` 节点遵循“只读取声明的 input bindings、只返回声明的 output delta”契约；禁止共享或原地修改可变 map。
- current Component Definition schema 不包含全局命名变量 map，只使用 typed port State。模板展示文本可继续含 `{{.name}}`，但 runtime 不从该文本反查变量身份。
- 进入 trpc State 前按端口声明归一化 Go 值：`number` 统一为 `float64`，对象/数组统一为 JSON 形态的 `map[string]any` / `[]any`，`any` 使用 interface schema；不匹配的执行器输出在节点边界直接报错，避免在 trpc reducer/State 校验阶段出现隐式类型失败。

### trpc-agent-go 正式适配架构

本地锁定的 `trpc-agent-go v1.11.2` 已具备 `StateGraph`、条件路由、多路路由、join、循环/`Command.GoTo`、subgraph、checkpoint、interrupt/resume 和 time-travel 基础能力，能够承接 Workflow 正式运行时；但它不是现有 MindCore engine 的无损替换，需要以下适配层：

| 层 | MindCore 责任 | trpc-agent-go 责任 | 适配要求 |
|---|---|---|---|
| Authoring IR | 保存节点、稳定端口、数据边、控制边、布局和 UI 配置 | 不感知 VueFlow | definition 升级为带版本的 typed IR；VueFlow 只是编辑器，不是运行时状态 |
| Compiler | 校验端口类型、可达性、写冲突、副作用和定义版本 | 编译 `StateGraph` | 按 definition hash 缓存 compiled graph；保存运行时使用的 definition hash |
| State | 定义 `wf/<node>/<port>` key、输入绑定、模板引用片段和输出 schema | channel/reducer、BSP superstep | 节点返回 delta；模板从稳定 state key 直接物化；并行 join 对每个 key 使用显式 reducer，默认禁止多写 |
| Routing | 区分数据边和控制边，保存稳定 branch ID，编译条件表达式 | `AddConditionalEdges`、`AddMultiConditionalEdges`、`AddJoinEdge` | edge label 存稳定 branch ID，不存显示名称；节点写内部 route channel 后由 trpc 调度 |
| Node adapter | 注入租户、Integration、权限、trace、usage、artifact | function/LLM/agent/subgraph node | adapter 只接收声明输入并返回声明输出；副作用节点必须幂等或声明不可重放 |
| Durable run | 维护 workflow execution、业务状态与权限 | BSP checkpoint、interrupt/resume | 生产优先 BSP，以获得逐 superstep checkpoint；DAG engine 虽支持 checkpoint/interrupt，但 checkpoint 粒度更粗，不作为首个可暂停运行时 |
| Persistence | Ent 数据库、多租户隔离、清理与审计 | `CheckpointSaver` 接口 | 已实现 MindCore 持久化 saver；框架自带 memory/SQLite saver 仅用于测试，生产具体数据库由 Ent 方言承接 |
| Observability | run/node/tool/usage 表和 OTel 关联 | graph callback/event、span、checkpoint lineage | invocation/step/node 已映射稳定 execution key；自定义桥接节点创建独立 child span，记录 resume/retry/attempt/idempotency 属性并传播 trace context |

#### v1.11 API 选择决策

这里按运行语义选择 trpc API，不按节点名称做一对一替换：

| MindCore 语义 | 采用的 trpc-agent-go 能力 | 不采用的做法 | 原因 |
|---|---|---|---|
| 普通单轮 LLM 节点 | `StateGraph.AddNode` + typed adapter + `model.Model` | 直接套 `AddLLMNode` | 工作流输入输出是 typed port，不是共享 `messages` channel，也不应隐式进入 tool loop |
| 自治 LLM/Agent 节点 | Agent runner / LLMAgent，结果再写回声明端口 | 在普通 function 内自行复制 ReAct 循环 | tool、session、planner、artifact 和 callback 应由 trpc Agent runtime 统一管理 |
| 显式 Plugin/Knowledge/Database/HTTP 节点 | `AddNode` + MindCore provider adapter | `AddToolsNode` | `AddToolsNode` 面向模型返回的 tool call；显式画布步骤还需要租户权限、确定输入、审计和恢复策略 |
| 条件与分类 | route state + `AddConditionalEdges` | executor 返回任意下一节点 ID | branch ID 必须可校验、可冻结，路由由 graph compiler 负责 |
| 并行 all-of | 普通 fan-out edge + `AddJoinEdge` | 共享 map 最后写覆盖 | BSP barrier 和 typed state 才能保证确定性 |
| fixed/ForEach/While Loop | `Command.GoTo` + BSP checkpoint | 在节点内部写 Go `for` 循环 | 每轮必须形成可观察、可暂停和可恢复的 superstep；While 需要显式初始条件和 loop-carried 条件端口 |
| 子工作流 | `AddSubgraphNode` + child `GraphAgent` + input/output mapper | 按 workflow ID 重新调用顶层 runner | child 必须共享 lineage，同时隔离 namespace、消息和端口 State |
| 动态 Batch | 暂不放行 | 用 `AddMultiConditionalEdges` 模拟任意列表 fan-out | v1.11 callback 没有 TaskID；稳定 shard identity、顺序、并发写、部分失败和 checkpoint 恢复尚未闭合 |

因此 MindCore 继续拥有 authoring IR、Integration/权限、typed contract、业务 run 和审计；trpc-agent-go 拥有 graph 调度、Agent/tool runtime、checkpoint/interrupt/resume。两边不会再各自维护一套变量系统或循环执行器。

运行时支持清单由 `infra/workflow/graph/runtimeMappingForNode` 派生，不再由前端、executor registry 和业务校验各自判断。编辑器通过 `GET /v1/workflow/components` 读取该清单的 `runtime_support`；服务不可达或后端未声明的本地节点一律视为 `unsupported`，不使用本地运行时降级。节点级支持只是第一层，实际保存与试运行须继续通过 typed IR、拓扑、副作用/恢复策略以及生产 GraphAgent 的完整编译。

#### 节点适配原则

- Start / End / 变量 / 文本 / JSON：编译为纯 function node。
- GraphAgent 节点不暴露全局上下文或节点私有执行上下文。模板先从 typed State 渲染，直接输入以 resolved typed value 传入；节点只按 immutable output port ID 返回结果。`NodeExecution` 记录已解析的输入字段和声明输出端口。End 输出键、`variable_aggregator` 对象键及 SubWorkflow 映射目标仍保留用户声明名称，这是结果 schema 而不是上游寻址。Start/End/LLM/Plugin/Knowledge/Database/HTTP/Code/SubWorkflow/文本/JSON/变量/Condition/Classifier 已完成该合约，编译器拒绝遗漏实现的普通节点。
- LLM：普通模型节点固定为 typed adapter 调用 trpc `model.Model`；启用 Agent 行为的节点使用 Agent runner，不把 Agent 循环伪装成普通字符串函数，也不让普通节点继承 `messages` channel 语义。
- Plugin、Database、HTTP、Knowledge、Code：继续作为受控 function/tool adapter。`AddToolsNode` 面向 LLM tool-call message loop，不适合直接替代工作流中的显式工具节点。
- Condition / Classifier：已输出内部 typed route key 并编译为 conditional edges；显示名改动不影响稳定 branch ID。
- Join：确定性并行分支使用 `AddJoinEdge` 实现 all-of barrier；互斥条件分支必须通过 `variable_aggregator` 显式表达 one-of phi，并把分支输入标为 optional。两者都要求 definition current Component Definition 和独立 typed State key；普通节点直接接收互斥分支多入边仍拒绝。
- Loop：使用 BSP cycle 或 `Command.GoTo`，必须带最大迭代、取消传播和 checkpoint 边界。
- Batch：当前只允许保存草稿，current Component Definition 编译门禁明确拒绝。`AddMultiConditionalEdges` 只适合扇出到编译期已知节点，不能直接表达任意长度集合的逐项 fan-out；放行前必须确定稳定 item/shard identity、并发上限、结果顺序、部分失败和 checkpoint 恢复语义。
- SubWorkflow：按目标 Workflow definition 编译为 child GraphAgent/subgraph，显式声明并校验 typed input/output mapping。root 与全部可达 child definition 在运行前冻结为带复合语义 hash 的快照；child checkpoint 继承父 lineage，以调用节点 ID 作为 namespace。

#### Session 与 Checkpoint 边界

`trpc-agent-go/session` 与 graph checkpoint 不是同一套状态：

- session 保存用户/Agent 消息历史、模型交互上下文和 session state。
- checkpoint 保存某次 Workflow run 的 channel values、下一批待执行节点、pending writes、interrupt 和 lineage。
- `session_id` 允许多个 Workflow run 共用对话上下文；每次 run 必须有独立 `lineage_id/run_id`。
- 暂停/人工审批必须写 checkpoint 并把 `workflow_execution` 置为 interrupted；恢复接口通过 lineage/checkpoint 恢复，不能通过重新调用 run 并回放全部节点模拟。
- 取消是终止当前执行并传播 context cancellation；暂停是可恢复状态，两者不得复用同一个 status 或 API。

MindCore 的 Ent saver 使用单表 `workflow_checkpoint` 保存完整 `CheckpointTuple` 边界，避免为了框架内部 pending write 再扩散业务中间表：

| 字段 | 语义 |
|---|---|
| `tenant_id`, `workflow_id`, `execution_id` | 多租户与业务 run 关联 |
| `definition_hash` | checkpoint 绑定的不可变 definition；恢复时必须完全一致 |
| `lineage_id` | 固定为 `workflow:<execution_id>`，一次执行一条 lineage |
| `checkpoint_namespace` | 顶层使用复合 definition hash；child graph 使用调用节点 ID，所有层共享同一 lineage |
| `checkpoint_id`, `parent_checkpoint_id` | trpc checkpoint 树与 time-travel 身份 |
| `checkpoint`, `metadata`, `pending_writes` | 受版本约束的 JSONB；完整映射 trpc `CheckpointTuple` |
| `checkpoint_ts`, `created_at`, `updated_at` | 排序、清理与运维时间 |

唯一键为 `(tenant_id, lineage_id, checkpoint_namespace, checkpoint_id)`。`PutFull` 以一行保存完整 checkpoint tuple；`PutWrites` 使用 `revision` compare-and-swap 重试，并按 `task_id + channel + sequence` 幂等合并，不能用最后写覆盖。`workflow_execution` 只保存业务状态与当前 checkpoint 指针，`node_execution` / `workflow_run_event` 只做观测，三者都不能作为 graph state 的事实来源。

#### 重试、恢复与副作用边界

trpc graph callback 的 `invocation_id + step_number + node_id` 是 MindCore 的逻辑 graph task 身份：

- `node_execution.execution_key` 在租户和 workflow execution 内唯一；同一 task 的重试/重复回调更新一行，Loop 的下一 superstep 是另一行。
- `tool_execution.execution_key` 由 node execution key 与 `tool_call_id` 派生；重复 tool callback 更新同一行。
- `integration_usage.operation_key` 只负责把调用关联回 graph task，不唯一。供应商已经收到的每次真实请求都保留独立 request ID 和用量事实，不能通过去重隐藏真实费用。

当前 current Component Definition 受限子集保证同一 node 在一个 superstep 内至多调度一次，因此该组合键无歧义。`trpc-agent-go v1.11.2` 的 `NodeCallbackContext` 仍未暴露内部 `TaskID`；未来 Batch/Send 动态扇出若可能在同一 step 多次调度同一 node，必须先让 callback 暴露 TaskID，或把稳定 item/shard ID 编入执行键，不能直接复用当前唯一约束。

MindCore 以逻辑 task identity 的 hash 生成不含 owner/attempt 的幂等键：非只读 HTTP 与 Plugin 在调用方未设置时写入 `Idempotency-Key`，托管数据库 insert 未给 ID 时生成稳定记录 ID。trpc 只自动为 Graph 根节点和它自身的 LLM/Tool runner 建 span，不会替 MindCore 的自定义 function adapter 建节点 span；bridge 因此为每次 adapter 调用创建独立 child span，记录 execution/idempotency/step/attempt/retry/resume，并向 HTTP 上游传播该 child context。节点属性不会反复覆盖 Graph 根 span。

这仍不能凭 checkpoint 自动获得外部 exactly-once。进程可能在 Plugin/HTTP/Database 调用成功后、NodeExecution 或下一 checkpoint 落库前崩溃；不识别幂等键的上游无法证明是否提交。当前安全策略是：已支持的幂等键继续透传；其余副作用递归标记为 `reconcile`，恢复接口要求调用方明确提交 `resume_values_json.confirm_side_effect_replay=true`，否则拒绝，不自动重放。当前 resume 只接受 metadata source 为 `interrupt` 的 checkpoint；其他 checkpoint 即使存在也会被拒绝。

Graph 恢复不使用 Agent 的 `WithResume`。恢复请求必须重建初始 State 中的 `CfgKeyLineageID`、`CfgKeyCheckpointNS`、`CfgKeyCheckpointID`，并用 `ResumeChannel` 或 `StateKeyResumeMap` 传入人工结果；执行器继续复用相同 lineage。编辑后的 definition hash 与 checkpoint namespace 不一致时拒绝恢复，避免在另一张图上继续旧状态。

#### trpc-agent-go v1.11 适配结论

MindCore 当前不是简单调用 `Executor.Execute` 就宣称支持恢复，而是补了以下框架边界：

- 默认外部暂停使用 `WithGraphInterrupt` 且不配置强制超时。trpc 会让当前 BSP step 完成后再 checkpoint；强制取消正在执行的 HTTP/Plugin/Database 节点无法判断上游副作用是否已经提交，因此不能作为“暂停”。
- `Executor.Execute` 会通过 event channel 暴露 interrupt，却不会把 `InterruptError` 直接返回给调用方。bridge 从 debug step event / checkpoint event 重建 interrupt 结果，再映射为业务状态 `interrupted(5)`；取消仍映射为 `cancelled(4)`。
- v1.11 外部 interrupt checkpoint 的 `InterruptState.NodeID` 仍可能为空，因此 `Checkpoint.IsInterrupted()` 不能作为唯一判断。MindCore 以 `CheckpointMetadata.Source == interrupt`、运行 event 和业务状态联合判定。
- `NodeCallbackContext` 尚未暴露内部 `TaskID`。当前受限子集保证同一 node 在一个 superstep 内最多调度一次，可用 `invocation + step + node` 标识；Batch/Send 动态扇出放行前必须由上游暴露 TaskID，或把稳定 shard/item ID 纳入 callback 身份。
- `BeforeNode` 只在一次逻辑 task 进入执行器时触发，不随框架内部 retry 重复触发。bridge 在自定义节点函数的实际调用入口递增 attempt，因此重试会得到不同 attempt/span，但继续复用同一 execution/idempotency key。
- checkpoint 能保证 graph state 继续执行，不能保证外部 exactly-once。MindCore 已补稳定 task identity/idempotency key 透传、递归副作用分析和 interrupt-only 恢复门禁；未具备幂等契约的节点统一要求 `manual_resume`，不做后台自动恢复。
- resume 可由任意实例从持久 checkpoint 执行；pause 使用数据库持久控制意图作为事实源、Redis Pub/Sub 作为低延迟通知，run owner 还会在租约心跳时兜底检查数据库，因此请求无需命中原运行实例，Pub/Sub 丢消息也不会丢暂停。
- `interrupted -> running` 在同一次条件更新中写入 resume owner 与 30 秒租约；owner 每 10 秒续约。过期的 resume 租约可被恢复接口回收为 `interrupted` 后重新认领；完成写入带 owner fence，失去租约的旧实例不能覆盖新实例状态。
- 初始运行租约只用于 owner 识别和暂停投递。初始运行实例崩溃后不会盲目自动回放外部副作用：maintainer 检测到 interrupt checkpoint 时转为 `interrupted`，否则标记 `fail` 并要求外部副作用对账。
- checkpoint maintainer 默认每分钟执行；`MINDCORE_WORKFLOW_CHECKPOINT_RETENTION` 控制终态 checkpoint 保留期（默认 `168h`），`MINDCORE_WORKFLOW_ORPHAN_CHECKPOINT_RETENTION` 控制无执行归属 checkpoint 保留期（默认 `24h`），`MINDCORE_WORKFLOW_RUNTIME_MAINTENANCE_INTERVAL` 控制扫描周期。

#### 正式切换门槛

1. typed definition 和稳定端口引用成为唯一事实来源，前后端共同校验。
2. 所有节点实现不再依赖共享可变上下文，输入/输出契约有单测。
3. 条件、并行 join、循环、子图的 graph 语义和现有节点行为完成对照测试。
4. 持久化 `CheckpointSaver`、interrupt/resume API、多租户隔离、跨实例暂停、恢复租约、checkpoint 清理与初始运行孤儿对账已完成。
5. NodeExecution、ToolExecution、usage 的逻辑执行键、HTTP/Plugin 幂等键透传、托管数据库 insert 稳定 ID、递归副作用分析、人工恢复确认门禁和 OTel retry/resume 属性已落地；不具备幂等契约的副作用仍不允许后台自动恢复。
6. definition hash、运行版本、checkpoint lineage 可追踪，运行中的 definition 不受编辑影响。
7. 当前 current Component Definition gate 已使用 BSP、持久 checkpoint、业务 pause/resume、真实 subgraph、逐 Workflow definition hash 编译缓存和副作用人工确认门禁；显式画布人工中断与动态 Batch 仍继续拒绝，While 已在显式初始/loop-carried 条件合同下放行。

其中第 2 项已完成：所有可编译普通节点均实现原生 typed executor，输入只来自声明 binding，输出只能写入自身声明端口；编译阶段禁止缺少该合约的节点进入 GraphAgent。

### trpc-agent-go 渐进适配顺序

编译分析必须同时给出节点的外部影响和迁移回放策略，不能只回答“能否编译”：

| 节点类别 | 外部影响 | 迁移回放策略 |
|---|---|---|
| Start/End、变量、文本、模板、JSON | 确定性 State 变换 | 可自动对照 |
| LLM | 外部调用且产生费用 | 仅显式触发，禁止后台自动双跑 |
| Knowledge Retrieval、Database Query、HTTP GET/HEAD | 外部读取 | 仅显式触发，结果需允许源数据变化 |
| Plugin、Code、Knowledge 写入/删除、Database 写操作、非只读 HTTP | 可能产生外部副作用 | 禁止 shadow 重放，只能通过契约测试或替身验证；SubWorkflow 递归继承 child graph 中这些节点的真实策略 |
| Condition / QuestionClassifier | typed 单选路由与显式 `variable_aggregator` one-of phi 已对齐 | current Component Definition 受限 gate 可运行；隐式条件 join 拒绝 |
| Parallel fan-out / all-of join | typed 独立端口 State 与 `AddJoinEdge` barrier 已对齐 | current Component Definition 受限 gate 可运行 |
| fixed/ForEach/While Loop / Break / Continue | BSP cycle、最大迭代、双条件合同和容器作用域已对齐 | current Component Definition 受限 gate 可运行并持久 checkpoint |
| While | 初始条件 + body-tail loop-carried 条件、BSP superstep | current Component Definition 受限 gate 可运行并持久 checkpoint |
| 动态 Batch | 动态 fan-out/checkpoint 粒度尚未定稿 | 继续门禁，不回退模拟 |

`TRPCCompilePlan` 暴露 `automatic_replay_safe`、`has_external_calls`、`has_side_effects` 和逐节点 `effect/replay`。这些字段只控制迁移验证方式；副作用节点仍可在用户明确发起的单次 trpc bridge 运行中执行，但不能为了“对照结果”再执行一遍。

1. **协议保真**：保留节点类型、输入/输出变量、source/target handle、control label；编译分析报告可迁移性并作为 current Component Definition 运行前门禁。
2. **typed GraphAgent 编译**：工作流定义统一解析为 typed State 和 GraphAgent 节点。节点把稳定 source node/port 的 resolved inputs 转换为 immutable output port delta。Start、End、LLM、Plugin、Knowledge、Database、HTTP、Code、SubWorkflow、文本/JSON、变量、Condition/Classifier 已覆盖，任何缺少 typed executor 的普通节点都会在编译阶段失败，不静默降级。所有节点复用 capability provider、stream、NodeExecution、trace 和 usage 记录；真实 Integration 节点不得进行 shadow 重放。
3. **能力 provider 边界**：节点边界已 typed。LLM 使用 trpc model/Agent runner，Code 使用 trpc codeexecutor；Plugin/Knowledge/Database/HTTP 继续复用 MindCore 权限与审计 provider。SubWorkflow 使用 `AddSubgraphNode` 与 child GraphAgent，并冻结递归 definition 快照、隔离 child checkpoint namespace、复用同一 lineage。每类能力都对齐输入、端口输出、错误、usage 与 trace。
4. **控制流迁移**：条件分支、并行 join、fixed/ForEach/While Loop 和所属容器内 Break/Continue 已使用 trpc 原生调度；动态 Batch 在动态 fan-out、并发合并和恢复语义完全对齐前继续门禁。
5. **切换门槛**：current Component Definition 当前只运行“真实 adapter + typed State + 已支持控制流”的受限子集；占位 function graph 不能作为依据。显式 `variable_aggregator` 条件 phi、fixed/ForEach/While Loop、child GraphAgent subgraph、持久 checkpoint、业务 pause/resume、跨实例暂停、恢复租约、孤儿对账、基础幂等键透传、definition hash 编译缓存和副作用人工确认门禁已放行；动态 Batch 继续拒绝。

## P0 验收

P0 只认一条主链路是否真实跑通：

1. 租户通过 Integration 配置真实模型，保存后执行连接验证；已启用且健康的连接可运行，连接测试时间不作为自动失效条件。
2. 创建 Plugin、Knowledge、Database、Workflow。
3. Agent 绑定模型、提示词、Plugin、Knowledge、Database、Workflow。
4. 调用 Agent stream/run 接口，传入或创建 trpc session。
5. Agent/Workflow 能调用 LLM、Plugin、Knowledge、Database、CodeExecutor。
6. 工具调用、知识检索、数据库访问、代码执行都产生 trace。
7. 多轮消息历史来自 trpc-agent-go session，而不是 MindCore message 表。
8. 运行产生的文件、报告、代码输出进入 Artifact。
9. Skill 可作为 Agent 的 P0 可绑定能力，按需加载并通过 CodeExecutor 隔离执行。

## P1 / P2

P1：

- Planner：复杂任务规划、工具选择、执行策略。已接入 Agent `bot_ext_info.planner` 显式开关，默认关闭。
- Evaluation：evalset、工具轨迹评测、prompt/agent 回归。
- Multi-Agent：子 Agent、链式/并行/图式协作。
- Guardrail / Policy：工具权限、敏感数据、人工审批。

P2：

- Evolution：从成功会话和运行轨迹中沉淀 Skill/流程，经审核后发布到可用资产。当前已明确审核流边界，后续再接 HTTP/后台 worker。

## 禁止事项

- 不新增独立 Model Provider；模型统一来自 Integration。
- 不恢复 Coze C 端、草稿、历史版本、版本化发布记录或 online connector；Agent 只保留当前配置的直接发布状态。
- 不让 Workflow Engine 反向依赖 Agent Repo；由 Biz/Runtime Builder 组装运行时。
- 不用 mock LLM 证明核心链路完成；验收必须走真实 Integration、HTTP 和前端/浏览器路径。

## 已确认决策

- 删除旧 MindCore conversation/message API、表和持久化链路。
- 保留会话管理能力，但全部基于 trpc-agent-go/session。
- trpc session 后端优先使用 PostgreSQL。
- Agent 支持两种运行模式：有 entry Workflow 时走工作流编排；没有 entry Workflow 时走纯 trpc llmagent runtime。
- 无旧会话数据迁移负担。
- CodeExecutor：dev 使用 local/sandbox，prod 优先 container；Jupyter/e2b 不进 P0。
- Artifact 后端复用项目 Storage/COS/S3 能力，按租户隔离。
- MemoryVariable 只作为内部 Agent 运行变量状态，不再承载 App、版本或渠道维度，也不作为长期记忆。长期记忆单独接 `trpc-agent-go/memory`。
- Skill 提升为 P0。
- 前端只改运行入口和调试/预览链路，不做新页面设计。
