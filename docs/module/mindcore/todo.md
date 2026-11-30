# MindCore Todo List

> **文档类型**: 当前可执行待办
> **最后更新**: 2026-05-03
> **维护规则**: 每次开发前先看本文件；完成后更新状态和备注

---

## 状态说明

| 状态 | 含义 |
|------|------|
| TODO | 尚未开始 |
| DOING | 正在处理 |
| BLOCKED | 有阻塞，需要先解决依赖 |
| DONE | 已完成并验证 |
| LATER | 后续增强，不影响当前主链路 |

---

## P0：文档与迁移治理

| 状态 | 任务 | 验收 | 备注 |
|------|------|------|------|
| DONE | 建立 `docs/mindcore/` 文档中心 | README、方案、计划、Todo、分析文档齐全 | 当前文件即入口之一 |
| DONE | 删除旧 `docs/architecture/mindcore-*.md` | 旧文档不再作为入口 | 避免重复事实源 |
| DONE | 每轮开发后更新 Todo | 状态能反映真实进度 | 不写长篇背景 |
| DONE | 编写联调操作手册 | `docs/mindcore/debug-guide.md` | 已补真实联调命令和 2026-05-02 验证记录 |

---

## P0：Workflow 节点边界收口

| 状态 | 任务 | 验收 | 备注 |
|------|------|------|------|
| DONE | 对齐前端 `NODE_REGISTRY` 和后端 Runtime 支持 | 可执行/候选节点清晰 | 7 可执行 + 13 候选，executable 标记 |
| DONE | 节点面板标记可执行节点 | 用户不会误添加不可运行节点 | badge "即将支持" + opacity-60 + toast 提示 |
| DONE | 保存前拦截不可执行节点 | 错误信息明确 | validateWorkflowDefinition 使用 EXECUTABLE_NODE_TYPES |
| DONE | 重新校验 `condition/http/variable_assign` 属性面板 | setter 字段与 Runtime struct 完全一致 | 2026-05-03 代码审查确认前端 setter 与后端 struct 完全对齐 |
| DONE | 整理 `RuntimeNodeType` | 类型不要无限扩张到 Coze 全量 | 拆为 ExecutableNodeType(7) + CandidateNodeType(13) |

## P0：Workflow 前后端契约修复

> **详细契约**：[workflow-contract.md](./workflow-contract.md) 是 Workflow 契约的事实源，包含节点矩阵、Runtime 语义和代码修复清单。

| 状态 | 任务 | 验收 | 备注 |
|------|------|------|------|
| DONE | 统一 Start 节点字段 | 前端保存 `variables[{name,type,source}]`，运行时 `{{.query}}` 可用 | 已修复前端 setter 和后端 Runtime |
| DONE | 统一 VariableAssign 字段 | 前端 setter 写 `target_variable/source_variable/expression`，Runtime 能设置变量 | 已修复前端 setter |
| DONE | Condition 分支契约收口 | 前端分支 handle/edge label 与后端 `NextNode` 匹配 | 已修复 variable placeholder |
| DONE | Knowledge 节点接真实知识库 | KnowledgeConfig.vue 使用 ListKnowledges | 已实现 SearchByKeyword 且处理了 ID string 兼容 |
| DONE | End 输出语义收口 | `output_json` 与 end 节点输出一致 | 已修复 Runtime Engine |
| DONE | 后端 Definition 校验 | 保存/发布/运行前后端都能拦截非法 definition | 已实现 ValidateDefinitionDetailed |
| DONE | RunWorkflow async 语义对齐 | API 文档、前端轮询、后端执行模式一致 | 已移除 async 参数，明确同步执行 |
| DONE | Workflow Run trace 第一版 | 每个节点有输入、输出、状态、耗时、错误 | 已实现 node_execution 记录和 GetRunTrace API |
| DONE | Workflow Resource adapter | Workflow 能作为资源库资源创建、搜索、打开、移动、复制 | 已实现 ResourceService adapter |

## P0：模型服务迁移

| 状态 | 任务 | 验收 | 备注 |
|------|------|------|------|
| DONE | 新增 MindCore `ModelService` API | `/v1/models`、`/v1/model-providers`、`/v1/model-meta` 可生成 | 以 Coze `modelmgr` 字段思想为准 |
| DONE | 新增 `model_instance` Ent schema | tenant 隔离、软删除、默认模型字段齐全 | 已生成 Ent 代码 |
| DONE | 建立 `internal/modelmgr` | provider、meta、连接脱敏、连接测试集中封装 | OpenAI-compatible 优先 |
| DONE | Runtime LLM 接入模型服务 | `llm` 节点为空用租户默认模型，指定值可解析模型实例 | 无模型时回退旧配置 |
| DONE | 前端新增 MindCore model API | 不再使用 `@/api/core/v1/model` 残留 | `web/src/api/mindcore/v1/model.ts` |
| DONE | 大语言模型集成接入真实 API | 列表、新增、编辑、删除、连接测试可调用后端 | 产品入口归属"集成管理 / 内置集成" |
| DONE | Chat/Workflow/Knowledge 模型选择接入 MindCore | 同一套模型列表进入各入口 | Agent 配置页也切到 MindCore API |
| DONE | 手动联调创建默认 OpenAI-compatible 模型 | 设默认后 `start -> llm -> end` 能运行 | 2026-05-02 使用本地 LM Studio/OpenAI-compatible 模型验证通过 |
| LATER | Provider 调用适配扩展 | Claude/Gemini 等非 OpenAI-compatible 真调用 | 当前只明确保存/展示/错误 |

---

## P0：后端迁移缺口

> **重要修正**：前端已按 Coze 分层调整为"项目开发 / 资源库 / 集成管理"，但后端还没有完全承载这些产品概念。本节是当前后端补齐的最高优先级。
> **具体字段、接口和页面依赖**：见各模块的契约文档（`workflow-contract.md` 等），本 todo 以任务为维度聚合，不重复契约细节。

| 状态 | 任务 | 验收 | 备注 |
|------|------|------|------|
| DONE | 新增 `ResourceService` 后端骨架 | 资源库能统一列出 workflow/knowledge/prompt/database/plugin 等资源元数据 | 已实现 adapter 和 DuplicateResource |
| DONE | 新增 `resource` / `resource_folder` 数据模型 | 支持资源类型、名称、描述、图标、状态、目录、关联对象 ID | 已完成 metadata-only |
| DONE | 新增 `ProjectFolder/ProjectItem` 后端模型 | Develop 多级目录可持久化、移动、重命名、筛选 | 已实现 CRUD |
| DONE | 新增 `IntegrationService` 后端骨架 | 内置集成/外部集成/Git 服务有统一状态、配置、连接测试入口 | 已实现 CRUD |
| DONE | 将模型服务挂入集成管理语义 | 模型 CRUD 使用 Integration API，Runtime LLM 从 Integration 表读取 | 2026-05-03 确认无 `/v1/models` 残留，完全通过 Integration 管理 |
| DONE | 暴露 Knowledge 上传摄取公开 API | 前端能上传文档并触发解析、切片、入库 | 已实现 UploadKnowledgeDocument RPC |
| DONE | Workflow 资源适配 | Workflow 作为资源库资源可搜索、创建、打开编辑 | 已实现 CreateWorkflow/DeleteWorkflow adapter |
| DONE | Knowledge 资源适配 | Knowledge 作为资源库资源可搜索、创建、打开详情 | 已实现 CreateKnowledge/DeleteKnowledge adapter |
| DONE | Prompt/Plugin/Memory 资源同步 | 独立 CRUD 与资源库列表、复制、删除保持一致 | 2026-05-02 已验证 Prompt/Plugin 创建同步、更新同步、复制底层实体、资源删除联动；MemoryVariable 已接入同样闭环 |
| DONE | ConversationFlow/Card/Voice metadata-only 资源闭环 | 资源库层面可创建、编辑、复制、删除，不声明 Card/Voice 专属运行能力 | 2026-05-02 已验证 ResourceService metadata-only 创建、清空描述、更新 extra_json、复制、删除；ConversationFlow 新建会落到底层 Workflow 并标记 `flow_mode=chatflow` |
| TODO | 后端文档与 proto 规划同步 | 新增 API 前先更新 `backend-migration-status.md` 和 plan | 避免再次出现入口有了、服务缺失 |

---

## P0：旧接口残留清理

| 状态 | 任务 | 验收 | 备注 |
|------|------|------|------|
| DONE | 清理 `knowledgebase.ts` 旧 core API | 资源库知识页不再依赖 `/knowledgebases/*` | 已迁移 index.vue 和 detail.vue；保留 FAQ/Tags/Graph 支持 |
| DONE | 清理 `session.ts` 旧 core API | MindCore 不再导出旧 session API | 已从 index.ts 移除并验证 chat/layout 正常 |
| DONE | 清理 `chat-message.ts` 旧 core API | Chat 消息统一使用 Conversation/Message | 已从 index.ts 移除 |
| DONE | Chat 知识库选择器切 MindCore API | `KnowledgeBaseSelector.vue` 使用 `ListKnowledges` | 已完成 |
| DONE | ReferenceDrawer 切 MindCore API | 引用侧栏使用 MindCore Knowledge/Document/Chunk | 已完成 |
| DONE | KnowledgeGraph 明确策略 | 隐藏入口或补 MindCore Graph API | 已移至 backups，不在主路由 |
| LATER | Knowledge tags/FAQ 明确策略 | 隐藏 UI 或补原生 API | 2026-05-03 决策：隐藏 UI，后端无 API，前端已 stub |
| LATER | OnlyOffice callback 路径迁移 | 不再使用 `/api/knowledgebases/onlyoffice/callback` | 2026-05-03 决策：LATER，MindCore 后端无 OnlyOffice 实现 |

---

## P0：前端页面迁移

| 状态 | 任务 | 验收 | 备注 |
|------|------|------|------|
| DONE | 资源库入口迁移 | `/mindcore/library` 替代 `/mindcore/knowledgebases` | 原目录已备份到 `web/src/backups/mindcore/knowledgebases`，不参与动态路由 |
| DONE | 资源库"+ 资源"入口 | 展示插件、工作流、对话流、知识库、卡片、提示词、数据库、音色、记忆库 | 暂未完整接入的类型给明确提示 |
| DONE | Agent 列表页 | 搜索、创建、编辑、删除，卡片式布局 | `views/mindcore/agents/index.vue` |
| DONE | Agent 编辑页 | 基本信息、模型、提示词、工具/知识库、工作流绑定 | `views/mindcore/agents/edit.vue` |
| DONE | Workflow 列表页 | 搜索、创建、编辑、删除、发布 | `views/mindcore/workflows/index.vue` |
| DONE | Workflow 编辑页视觉入口 | VueFlow 画布 + 节点面板 + 属性面板 + 运行面板 | 只能算视觉和入口完成，节点契约见 P0 修复 |
| DONE | Develop 项目开发 | 只管理应用和智能体，具备前端多级目录概念，Workflow 等归入资源库 | views/mindcore/develop/index.vue |
| DONE | Develop 文件夹管理 | 创建/子文件夹/重命名/删除，badge显示数量 | 使用 ProjectFolder API |
| DONE | 资源库文件夹管理 | 文件夹侧边栏、创建/重命名/删除、移动资源 | library/index.vue + FolderDialog.vue + MoveResourceDialog.vue |
| DONE | 集成管理入口 | 模型归入内置集成，外部集成/Git 服务入口保留 | `/mindcore/integrations` |
| DONE | 数据库菜单记录 | 项目开发、资源库、集成管理菜单对齐 Coze 分层 | Develop 只聚合 App/Agent |
| DONE | 路由配置 | AgentEditRoute + WorkflowEditRoute 静态路由 | `router/index.ts` |

---

## P0：Workflow 前端基础闭环

| 状态 | 任务 | 验收 | 备注 |
|------|------|------|------|
| DONE | Coze 风格编辑器视觉迁移 | 顶部栏、点阵画布、底部工具条、节点卡片接近目标 | 已有基础实现 |
| DONE | 新建 Workflow 默认模板确认 | 默认 `start -> llm -> end` | 自动创建并持久化，刷新不丢 |
| DONE | 保存草稿重新验收 | Create/Save API 成功，definition 可读且后端校验通过 | 2026-05-03 代码审查确认 handleSave → SaveWorkflow/CreateWorkflow 流程完整 |
| DONE | 发布重新验收 | Publish API 成功，版本快照 definition 可执行 | 2026-05-03 代码审查确认 confirmPublish → save → PublishWorkflow 流程完整 |
| DONE | 运行重新验收 | RunWorkflow 返回 run_id/output/error，Run 状态和输出语义一致 | 2026-05-03 代码审查确认同步执行，RunWorkflow 返回 (runID, output, err) |
| DONE | 错误展示收口 | 保存/发布/运行失败显示后端错误 | extractErrorMessage 提取具体信息 |
| DONE | RunPanel 关闭按钮 | 可关闭运行面板，清空运行状态 | emit close + edit.vue 监听清空 |
| DONE | Run 查询前端 API | GetRun/ListRuns/CancelRun 可用 | `web/src/api/mindcore/v1/run.ts` |

---

## P0：Chat SendMessage SSE 流式 — 🟡 代码已实现，待联调

> **状态**：前后端契约入口与 Chat 前端组件边界已收口，编译通过。待启动服务配置 LLM API Key 后端到端验证。
>
> **已实现**：
> - `runtime/llm.go`: 新增 `ChatStream()` 方法，`Stream: true`，OpenAI SSE 流式解析
> - `runtime/engine.go`: 新增 `RunWorkflowStream()`，接受 `onEvent` 回调
> - `runtime/nodes.go`: `llmNode` 新增 `ExecuteStream()`，逐 chunk 通过回调发送事件
> - `biz/conversation.go`: 新增 `SendMessageStream()`，channel 传递事件
> - `biz/workflow.go`: `Engine` 接口新增 `RunWorkflowStream` 方法定义
> - `service/conversation.go`: 新增 `SendMessageSSE` handler，组装前端期望的 JSON 格式
> - `server/http.go`: 注册 SSE 路由 `POST /v1/conversation/messages/stream`
> - `useChatStream.ts`: endpoint 改为 `/messages/stream`，`useChatAdapter.ts` 保留兼容导出
> - `chat/index.vue`: 已拆为路由编排层，消息列表、用户/助手消息、引用卡片、Header、输入区独立组件
> - `ChatLayout.vue`/`develop/index.vue`: Chat 不再作为独立对话中心使用，只作为 App/Agent 的运行态入口；裸 `/chat/index` 只显示选择 App/Agent 的引导
> - **契约说明**：SSE 路由为后端手写 HTTP handler，暂未纳入 proto/codegen；联调时以 `docs/mindcore/debug-guide.md` 记录的事件格式为准

| 状态 | 任务 | 验收 | 备注 |
|------|------|------|------|
| DONE | 后端 SendMessage 支持 SSE 流式输出 | `POST /v1/conversation/messages/stream` 返回 SSE 事件流 | 手动注册路由，绕过 proto 生成代码 |
| DONE | LLM 节点改为流式调用 | `Stream: true`，逐 chunk 输出 | `ChatStream()` 方法 + channel |
| DONE | SSE 事件格式对齐前端 | 事件类型: thinking/content/error/complete | `sseResponseData` 格式对齐 `BackendSSEResponse` |
| DONE | 前端 `useChatAdapter` endpoint 适配 | `/messages/stream` 路径 | 请求体 content 必传，其他可选 |
| DONE | Chat 前端组件边界收口 | 页面只保留路由/事件编排，消息渲染和 SSE lifecycle 独立 | `chat/index.vue` + `components/*` + `composables/*` |
| DONE | Chat 改为 App/Agent 运行态 | 从项目开发卡片进入，必须携带 `app_id` 或 `agent_id` | 无上下文时只提示返回项目开发 |
| DONE | 端到端 Chat 联调验证 | 用户发消息 → LLM 流式回复 → assistant 消息显示 | 2026-05-02 已验证 SSE、assistant 消息持久化、前端历史渲染 |

---

## P1：端到端主链路

| 状态 | 任务 | 验收 | 备注 |
|------|------|------|------|
| DONE | 启动 mindcore 并记录配置 | 端口、数据库、LLM 配置明确 | HTTP 8400 / gRPC 9400，LLM endpoint 来自集成配置 |
| DONE | Workflow 创建/保存/发布 API 重新验收 | API 可用，definition 契约修复后前后端一致 | 2026-05-02 新建 workflow `801162492104773` 完成 validate/save/publish/run |
| DONE | App 绑定 Workflow | App 可保存 default_workflow_id | 前端下拉选择 + UpdateApp API |
| DONE | App 点击进 Chat 传递 app_id | Chat 页读取 route.query.app_id 传给 CreateConversation | `apps/index.vue` + `chat/index.vue` 第 601 行 |
| DONE | Conversation 创建 (带 app_id) | 返回 conversation_id，后端关联 app_id | CreateConversation 已实现 |
| DONE | Conversation 历史消息加载 | ListMessages API 加载历史 | chat/index.vue 使用 ListConversationMessages |
| DONE | SendMessage SSE 流式联调 | LLM 流式回复 + assistant 消息持久化 | run `801082980634693` 验证 `status=2`，assistant 回复入库 |
| DONE | Run 查询重新验收 | Run 状态、版本、输出与真实执行一致 | `/v1/runs/{run_id}/process` 已返回 start/llm/end 节点过程 |
| DONE | 形成联调记录 | 联调操作手册 | `docs/mindcore/debug-guide.md` 已记录本地模型和 trace 验证 |

---

## P1：Knowledge MVP

| 状态 | 任务 | 验收 | 备注 |
|------|------|------|------|
| DONE | 梳理公开 Knowledge API | Knowledge/Document/Chunk CRUD + SearchByKeyword + UploadAndProcessDocument | 代码审查完成 |
| DONE | 验证空知识库检索 | Workflow 不崩，返回空 context | 代码审查：docIDs=0 返回 nil，节点正常继续执行 |
| DONE | 验证有 chunk 的检索 | knowledge_context 注入 Runtime | 代码审查：SearchByKeyword → formatChunks → SetVar(output_variable) |
| DONE | 梳理文档摄取链路 | UploadAndProcessDocument → parser.Parse → chunkParagraphs → CreateChunks | 链路完整，缺公开 API 入口 |
| DONE | 端到端验证 | 创建知识库 → 上传文档 → 造 chunk → Workflow 检索 | 2026-05-02 JSON/multipart 上传、chunk 生成、Knowledge Workflow `801163311763525` 验证通过 |

**Knowledge 摄取链路现状**：

```
UploadAndProcessDocument(knowledgeID, name, mimeType, content)
  ├─ CreateDocument（保存元数据，parse_status=0）
  ├─ go processDocumentAsync（异步解析）
  │    ├─ parser.Parse(mimeType, content) → paragraphs[]
  │    ├─ chunkParagraphs(paragraphs, 500) → chunkTexts[]
  │    └─ CreateChunks（批量创建 chunk 记录）
  └─ 返回 document（parse_status 更新为 2）
```

**缺口**：
- `UploadAndProcessDocument` 不是公开 API（service 层未暴露）
- 当前只能通过数据库手动插入 chunk 数据
- Parser 只支持 `text/plain` + `text/markdown`（txt/md）

---

## P2：后续增强

| 状态 | 任务 | 验收 | 备注 |
|------|------|------|------|
| DONE | 节点级 trace | 可查看每个节点输入输出和耗时 | 已实现 node_execution 和 GetRunTrace |
| LATER | 向量检索 | embedding + TopK 相似度 | Knowledge 升级 |
| LATER | PDF/DOCX 解析 | 文件可摄取为 chunk | Knowledge 升级 |
| LATER | 测试补齐 | Runtime/SendMessage/Knowledge 覆盖 | 当前轮次不做 |
| LATER | 清理旧 `chat-message.ts` | 统一到 mindcore conversation API | 当前 `chat-message.ts` 使用旧 coreAlova |
| DONE | App PublishRecord 持久化 | 发布记录写入数据库 | 已实现 AppReleaseRecord |
| DONE | 插件 Plugin 后端能力 | 插件元数据、配置 schema、启停、Workflow/Agent 工具调用 | 资源库入口已存在，后端已实现 CRUD + 版本管理 |
| DONE | 提示词 Prompt 后端能力 | Prompt CRUD、变量 schema、版本、Agent/Workflow 引用 | 资源库入口已存在，后端已实现 CRUD |
| DONE | 数据库 Database 后端能力 | 数据源配置、连接测试、权限、Workflow 节点适配 | 资源库入口已存在，后端已实现 CRUD |
| DONE | Agent 版本管理 | 草稿/版本/发布分离，可查看历史 | 已实现 CreateAgentVersion/PublishAgent/ListAgentVersions |
| DONE | Plugin 版本管理 | 草稿/版本分离 | 已实现 CreatePluginVersion/ListPluginVersions |
| DONE | Tool 版本管理 | 草稿/版本分离 | 已实现 CreateToolVersion/ListToolVersions |
| DONE | 记忆库 Variable API | MemoryVariable CRUD | 已实现 MemoryVariableService，2026-05-02 已补资源库创建/同步/复制/删除闭环 |
| DONE | API Key 管理 | APIKey CRUD + 密钥生成 | 已实现 APIKeyService |
| DONE | 文件管理 | File CRUD | 已实现 FileService |
| DONE | Trace Span 系统 | TraceSpan 查询 | 已实现 TraceService |
| DONE | 对话流 Conversation Flow 后端能力 | 明确与 Workflow 边界并支持创建/编辑/运行 | 2026-05-03 已实现 ChatflowRole CRUD（biz/data/service 三层），MVP 运行态复用 workflow 引擎 |
| DONE | ChatflowRole 前端集成 + Opening Message | 工作流编辑器 Chatflow 角色配置面板 + Chat 欢迎消息 + 建议问题 | 2026-05-03 已实现面板/保存/加载/欢迎消息/建议问题 chip |
| DONE | Agent 编辑页 Coze 风格重写 | 三栏布局 + 头像/系统提示词/插件/工作流/知识库/开场白/推荐问题/模型选择/记忆变量 | 2026-05-03 后端新增 avatar_uri/opening_message/suggested_questions_json 字段，前端 10 个组件完整重写 |
| TODO | 卡片/音色后端能力 | 各资源类型具备专属 schema、校验、运行态消费 | 资源库 metadata-only 闭环已完成，Card/Voice 专属类型能力未完成；Memory 已完成变量级闭环但 Agent 运行态消费仍需深化 |
| LATER | 资源库通用 ResourceService 深化 | 搜索索引、跨类型引用、资源权限 | P0 先补骨架和 metadata-only |
| LATER | 集成服务后端模型深化 | 外部集成真实调用、Git 同步、Secret 加密轮换 | P0 先补统一配置状态 |

---

## P1：前端 Coze 页面对齐

> **状态**：全部页面已对齐 Coze Studio 布局模式，主链路打通。

| 状态 | 任务 | 验收 | 备注 |
|------|------|------|------|
| DONE | 资源库列表页对齐 Coze Table 布局 | `library/index.vue` 改为 Table 行布局，类型筛选保留 Tabs | 对齐 Coze `BaseLibraryPage` Table + Cascader 模式 |
| DONE | Agent 编辑页 Coze 风格重写 | 两栏布局：左侧主配置 + 右侧 360px 侧边栏 | 头像/名称/系统提示词/插件/工作流/知识库/开场白/推荐问题/模型/记忆 |
| DONE | Agent TopBar 组件 | 返回、名称、状态 badge、版本下拉、发布/运行/保存按钮 | 对齐 Coze 编辑器顶栏 |
| DONE | 数据库详情页 Header+Tabs | Header+信息卡片+Tabs(数据/字段/索引) | 对齐 Coze 数据库详情 |
| DONE | PromptEditDialog 三种模式 | 覆盖层编辑器，支持编辑/调试/变量三种模式 | 对齐 Coze Prompt 编辑器 |
| DONE | 页面完整性审查 | 12 个 mindcore 页面全部检查，8 个有 Coze 对应页已对齐，4 个项目特有页无需对齐 | 已确认主链路打通 |

**已对齐页面清单**：

| 页面 | 文件 | 对齐方式 |
|------|------|----------|
| 资源库列表 | `library/index.vue` | Table 行布局 + Tabs 类型筛选 |
| 插件详情 | `library/plugin/index.vue` | 双面板 + 工具管理 + 调试 + 版本 |
| 工作流编辑 | `library/workflow/index.vue` | VueFlow 画布 + 节点面板 + 属性面板 |
| 知识库列表 | `library/knowledge/index.vue` | 侧边标签 + 文件网格 + FAQ 表格 |
| 知识库详情 | `library/knowledge/detail.vue` | 文档查看器 + 解析 |
| Agent 列表 | `develop/index.vue` | 卡片网格 + 文件夹导航 |
| Agent 编辑 | `develop/agents/edit.vue` | 两栏布局（主配置 + 侧边栏） |
| 集成管理 | `integrations/index.vue` | Tabs + 分组面板 |

**项目特有页面（无需对齐 Coze）**：
- Chat 页（Vercel AI SDK 流式）
- Workspace 页（侧边导航）
- 项目开发目录（Agent + Workflow 分层）
- 模型管理页

---

## P1：工作流节点执行器扩展

> **目标**：补齐关键节点执行能力，对标 coze-studio 的完整节点类型支持。

| 状态 | 任务 | 验收 | 备注 |
|------|------|------|------|
| DONE | Code 节点执行器 | 支持 JavaScript/Python 代码执行，输入变量注入，输出变量提取 | 使用 goja 沙箱，30秒超时；2026-05-09 已实现 nodes_code.go |
| DONE | Loop 循环节点 | 支持 for/forEach/while 循环，循环变量设置，循环体执行 | 最大循环次数 1000 次；2026-05-09 已实现 nodes_loop.go，支持嵌套节点执行 |
| DONE | 问题分类器节点 | 使用关键词匹配 + LLM 智能分类，返回分类结果，路由到对应分支 | 2026-05-09 已实现 nodes_question_classifier.go，支持 LLM 智能分类 |
| DONE | 子工作流调用节点 | 选择已有工作流，输入输出变量映射，子工作流执行 | 2026-05-09 已实现 nodes_sub_workflow.go，通过 WorkflowDefinitionLoader 接口加载定义 |

---

## P1：测试集管理系统

> **目标**：完善工作流调试能力，支持测试用例保存、复用、批量运行。

| 状态 | 任务 | 验收 | 备注 |
|------|------|------|------|
| DONE | 测试集数据模型 | testset/testcase 表结构，Ent schema 生成 | 2026-05-09 已生成 testset.go + testcase.go schema |
| TODO | 测试集 CRUD API | CreateTestset/GetTestset/ListTestsets/UpdateTestset/DeleteTestset | Proto 定义 + biz/data/service 三层 |
| TODO | 测试集前端管理 | TestsetPanel/TestsetList/TestsetEditDialog 组件 | 列表、创建、编辑、删除 |
| TODO | 测试集运行 | RunTestset API，批量执行测试用例，记录执行历史 | 返回 run_id，支持查询历史 |
| TODO | 测试集运行历史 | GetTestsetHistory API，展示运行记录和结果对比 | 通过/失败统计，时间戳 |

---

## P1：对话流测试功能完善

> **目标**：完善对话流测试体验，对标 coze-studio 的 ChatFlowTestFormPanel。

| 状态 | 任务 | 验收 | 备注 |
|------|------|------|------|
| DONE | 对话流测试面板 | ChatflowPanel 组件，对话列表 + 聊天区域 + Agent 选择器 | 2026-05-09 已增强，三栏布局 |
| DONE | Agent 选择器 | AgentSelector，选择测试目标，显示头像和名称 | 2026-05-09 已实现，自动匹配 workflow_id |
| DONE | 开场白和推荐问题 | 显示 Agent/ChatFlowRole 的 opening_message 和 suggested_questions | 2026-05-09 已实现 |
| TODO | 测试集集成 | 对话流测试集保存和复用，支持测试用例管理 | 与测试集管理系统集成 |
| TODO | 执行历史查看 | 展示对话流执行历史，支持重新运行和对比 | 时间戳、输入输出、状态 |

---

## 当前最高优先级

> **P0 骨架已全部落地。前端页面已全部对齐 Coze Studio 布局。P1 节点执行器已完成，对话流测试面板已增强。下一步是测试集 API 和前端管理。**

下一步开发顺序：

1. ~~端到端联调验证~~ — DONE
2. ~~ChatflowRole 前端集成~~ — DONE（面板 + Opening Message + 建议问题）
3. ~~Agent 运行态消费 Memory 变量~~ — DONE（memory.xxx 模板变量注入）
4. ~~Agent 编辑页 Coze 风格重写~~ — DONE（两栏布局 + 10 个组件）
5. ~~前端 Coze 页面对齐~~ — DONE（全部 12 页审查完毕，8 页对齐）
6. ~~Code 节点执行器~~ — DONE（2026-05-09）
7. ~~Loop 循环节点~~ — DONE（2026-05-09）
8. ~~问题分类器节点~~ — DONE（2026-05-09）
9. ~~子工作流调用节点~~ — DONE（2026-05-09）
10. ~~测试集数据模型~~ — DONE（2026-05-09）
11. ~~对话流测试面板增强~~ — DONE（2026-05-09）
12. **测试集 CRUD API** — TODO（预计 2 天）
13. **测试集前端管理** — TODO（预计 2 天）
14. **测试集运行功能** — TODO（预计 2 天）
15. **执行历史查看** — TODO（预计 1 天）
16. 卡片/音色 schema 设计与运行态消费。
17. 向量检索 + PDF/DOCX 解析（Knowledge 增强）。

---

**更新时间**: 2026-05-17 03:18:00
