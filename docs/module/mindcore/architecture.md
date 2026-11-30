# MindCore 架构与技术细节

> **最后更新**: 2026-05-03
> **项目路径**: `app/mindcore/`
> **前端路径**: `web/src/views/mindcore/`

---

## 1. 系统定位

MindCore 是 cool-platform 的 AI 智能体服务，提供:
- Agent 创建与执行
- Workflow 可视化编排与运行
- Knowledge 知识库管理与检索
- Conversation 对话管理与 SSE 流式输出
- Plugin / Prompt / Database / Memory 等资源管理
- Integration 外部集成管理
- Trace 链路追踪

---

## 2. 技术栈

| 层 | 技术 | 说明 |
|---|------|------|
| 框架 | Kratos v2 | bilibili 开源微服务框架 |
| ORM | Ent | Facebook 开源, 类型安全, schema 驱动 |
| 数据库 | PostgreSQL 17 | 主数据库, JSONB 配置存储 |
| 缓存 | Redis 8 | 会话缓存, Token 存储 |
| 向量 | Qdrant | 向量数据库 (规划中) |
| DI | Google Wire | 编译时依赖注入 |
| IDL | Protocol Buffers | API 定义, gRPC + HTTP 双协议 |
| LLM | eino-ext/openai | OpenAI-compatible 模型调用 |
| 前端 | Vue 3 + Vite + Pinia | Composition API, TypeScript |
| 流式 | SSE (Server-Sent Events) | 自定义 http.Flusher 实现 |
| 工作流 | 自研 Runtime Engine | JSON 定义 DAG, 邻接表遍历 |

---

## 3. 后端分层架构

```
app/mindcore/
├── cmd/mindcore/          # 入口 + Wire 注入
│   ├── main.go
│   ├── wire.go            # Wire ProviderSet 组合
│   └── wire_gen.go        # 自动生成
├── configs/               # 配置文件 (YAML)
├── internal/
│   ├── conf/              # 配置结构 (Proto 生成)
│   ├── server/            # 传输层 (HTTP + gRPC)
│   │   ├── server.go      # Wire ProviderSet
│   │   ├── http.go        # HTTP 服务注册
│   │   └── grpc.go        # gRPC 服务注册
│   ├── service/           # Service 层 (14 个业务服务)
│   ├── biz/               # Biz 层 (业务逻辑, Usecase)
│   ├── data/              # Data 层 (Ent 仓储实现)
│   │   ├── ent/           # Ent Schema + 生成代码
│   │   │   ├── schema/    # 52 个实体 Schema
│   │   │   └── migrate/   # 自动迁移
│   │   ├── engine.go      # Workflow Engine 数据层
│   │   ├── parser.go      # 文档解析器
│   │   └── chunk_searcher.go  # Chunk 关键词搜索
│   └── infra/             # 基础设施
│       ├── runtime/       # 工作流运行时引擎
│       ├── cache/         # 缓存抽象
│       ├── checkpoint/    # 检查点 (预留)
│       └── crypto/        # 加密工具
└── scripts/               # 构建/部署脚本
```

### 3.1 分层职责

| 层 | 职责 | 依赖 |
|---|------|------|
| server | HTTP/gRPC 路由注册, 中间件 | service |
| service | API 实现, 请求/响应转换 | biz |
| biz | 业务逻辑, Usecase, 领域模型 | data (接口) |
| data | Ent 仓储实现, 数据库操作 | ent.Client |
| infra | 运行时引擎, 缓存, 加密 | 无 |

### 3.2 依赖注入 (Wire)

```go
// cmd/mindcore/wire.go
var ProviderSet = wire.NewSet(
    // Server
    server.ProviderSet,      // NewHTTPServer, NewGRPCServer
    // Service
    service.ProviderSet,     // 14 个 New*Service
    // Biz
    biz.ProviderSet,         // 14 个 New*Usecase
    // Data
    data.ProviderSet,        // 14 个 New*Repo + Ent Client
    // Infra
    infra.ProviderSet,       // Runtime Engine, Cache
)
```

每层定义 ProviderSet, Wire 在编译时解析依赖图, 生成 `wire_gen.go`。

---

## 4. Service 层 (15 个服务)

| 服务 | 文件 | 职责 |
|------|------|------|
| AgentService | agent.go | Agent CRUD + 版本管理 |
| WorkflowService | workflow.go | Workflow CRUD + 引擎调度 |
| ConversationService | conversation.go | 对话 + SSE 流式消息 |
| KnowledgeService | knowledge.go | 知识库 + 文档 + Chunk |
| ResourceService | resource.go | 统一资源管理 |
| PluginService | plugin.go | 插件 + 工具管理 |
| PromptService | prompt.go | Prompt 管理 |
| MemoryVariableService | memory.go | 记忆变量管理 |
| DatabaseService | database.go | 数据库资源管理 |
| RunService | run.go | 运行记录查询 |
| AppService | app.go | 应用管理 |
| ProjectService | project.go | 项目管理 |
| IntegrationService | integration.go | 集成管理 |
| TraceService | trace.go | 链路追踪 |
| ChatflowRoleService | chatflow_role.go | Chatflow 角色配置 |
| FolderService | folder.go | 文件夹管理 |
| ShortcutCommandService | shortcut.go | 快捷命令 |
| PlaygroundService | playground.go | 调试环境 |
| PluginOAuthHTTPService | plugin_oauth_http.go | 插件 OAuth HTTP 回调 |

### 4.1 HTTP 注册 (14 Proto + 2 自定义)

```go
// 自定义 Handler (优先匹配)
srv.HandleFunc("/v1/conversation/messages/stream", conversationSvc.SendMessageSSE)
srv.HandleFunc("/v1/knowledge/documents/upload", knowledgeSvc.UploadKnowledgeDocumentHTTP)

// Proto 生成 Handler (14 个)
v1.RegisterAppServiceHTTPServer(srv, appSvc)
v1.RegisterAgentServiceHTTPServer(srv, agentSvc)
v1.RegisterWorkflowServiceHTTPServer(srv, workflowSvc)
// ... 共 14 个
```

### 4.2 gRPC 注册 (12 个)

gRPC 端注册 12 个服务, `MemoryVariableService` 和 `TraceService` 仅 HTTP。

---

## 5. Biz 层 (业务逻辑)

### 5.1 核心 Usecase

```go
// biz/workflow.go
type WorkflowUsecase struct {
    repo      WorkflowRepo
    engine    Engine          // infra/runtime.Engine
    resourceRepo ResourceRepo
    // ...
}

// biz/conversation.go
type ConversationUsecase struct {
    repo         ConversationRepo
    messageRepo  MessageRepo
    engine       Engine
    // ...
}

// biz/knowledge.go
type KnowledgeUsecase struct {
    repo         KnowledgeRepo
    documentRepo DocumentRepo
    chunkSearcher ChunkSearcher
    // ...
}
```

### 5.2 通用模型

```go
// biz/pagination.go
type ListOption func(*ListOptions)
func ListOffset(n int) ListOption
func ListLimit(n int) ListOption

// biz/errors.go
var ErrNotFound = errors.NotFound(...)
var ErrInvalidArgument = errors.BadRequest(...)

// biz/validate.go
// 通用校验工具
```

---

## 6. Data 层 (Ent 仓储)

### 6.1 Ent Schema (52 个实体)

**核心业务:**
- agent, singleagentversion, singleagentpublish
- workflow, workflowversion, workflowsnapshot, workflowreference, workflowrunevent
- conversation, message, run, nodeexecution
- knowledge, knowledgedocument, knowledgedocumentreview, chunk
- plugin, pluginversion, plugindraft, pluginoauthauth
- tool, toolversion, tooldraft
- resource, prompt, database
- memoryvariable, memoryvariablemeta

**Agent 关联:** agenttooldraft, agenttoolversion, agenttodatabase

**应用管理:** app, project, template, integration, onlinedatabase, appreleaserecord, 6 种对话模板, chatflowrole, chatflowroleconfig

**运行时:** variablesmeta, variableinstance, kventries, shortcutcommand, resourcecopytask, datacopytask

**可观测性:** tracespan

### 6.2 Mixin 模式

```go
// 所有 Schema 组合 3 个 Mixin
func (Xxx) Mixin() []ent.Mixin {
    return []ent.Mixin{
        mixin.TimeMixin{},       // CreatedAt, UpdatedAt
        mixin.TenantMixin{},     // TenantID (多租户隔离)
        mixin.SoftDeleteMixin{}, // DeletedAt (软删除)
    }
}
```

### 6.3 仓储模式

```go
// biz 层定义接口
type WorkflowRepo interface {
    FindByID(ctx, id) (*Workflow, error)
    List(ctx, opts ...ListOption) ([]*Workflow, error)
    Create(ctx, workflow) error
    Update(ctx, workflow) error
    Delete(ctx, id) error
}

// data 层实现
type workflowRepo struct {
    data *Data  // 持有 *ent.Client
}

func (r *workflowRepo) Create(ctx, workflow) error {
    _, err := r.data.db.Workflow.Create().
        SetTenantID(workflow.TenantID).
        SetName(workflow.Name).
        SetDraftDefinition(workflow.DraftDefinition).
        Save(ctx)
    return err
}
```

---

## 7. 工作流运行时引擎

### 7.1 架构

```
infra/runtime/
├── engine.go          # 核心引擎 (DAG 执行, 节点注册)
├── stream.go          # StreamReader (eino schema 封装)
├── definition.go      # Definition/NodeConfig/EdgeConfig
├── llm.go             # LLM Provider (eino-ext/openai)
├── nodes.go           # 节点分发
├── nodes_start.go     # Start 节点
├── nodes_llm.go       # LLM 节点 (支持流式)
├── nodes_knowledge.go # Knowledge Retrieval 节点
├── nodes_condition.go # Condition 节点
├── nodes_http.go      # HTTP 节点
├── nodes_variable.go  # Variable Assign 节点
└── nodes_end.go       # End 节点
```

### 7.2 执行流程

```
Definition JSON → json.Unmarshal → Definition
    → 遍历 Nodes, createNode() → Node 实例
    → 构建邻接表 (map[source][]EdgeConfig)
    → 从 start 开始, node.Execute(ctx, runCtx) → NodeResult
    → edge label 匹配 → 查找下一节点
    → 继续执行直到 end
```

### 7.3 流式执行

```go
// Engine.RunWorkflowStream()
runID, streamReader, err := engine.RunWorkflowStream(ctx, workflowID, definition, inputs)
    → startNode.Execute() → 设置变量
    → llmNode.ExecuteStream() → StreamReader
    → 设置 Finalizer (流结束后执行下游节点)
    → 返回 StreamReader 给调用方

// StreamReader 消费
for {
    event, err := streamReader.Recv()
    // event.Type: "content" | "thinking" | "error" | "complete"
}
```

### 7.4 7 种可执行节点

| 节点 | 功能 | 输入 | 输出 |
|------|------|------|------|
| start | 工作流入口 | 外部 inputs | variables 映射 |
| llm | 大模型调用 | system_prompt, user_prompt_template | output_variable |
| knowledge_retrieval | 知识库检索 | query_variable | output_variable (context 文本) |
| condition | 条件分支 | 条件表达式 | NextNode (edge label) |
| http | HTTP 请求 | url, method, headers, body | output_variable |
| variable_assign | 变量赋值 | target_variable, source | 更新 RunContext |
| end | 工作流出口 | output_variable | 最终输出 |

### 7.5 LLM Provider

```go
type LLMProvider struct {
    config *LLMConfig  // 来自 Integration 配置
}

func (p *LLMProvider) GetChatModel(ctx, modelRef) (model.BaseChatModel, error)
    → openai.NewChatModel(ctx, &openai.ChatModelConfig{
        APIKey, BaseURL, Model, Temperature: 0.7, HTTPClient: 180s timeout
    })
```

模型配置来自 Integration 系统, 支持 OpenAI-compatible 接口。

---

## 8. 对话与 SSE 流式

### 8.1 数据流

```
前端 POST /v1/conversation/messages/stream
    → ConversationService.SendMessageSSE()
    → go ConversationUsecase.SendMessageStreamToChannel(ctx, convID, content, eventCh)
        → 查找关联 Workflow (App.DefaultWorkflowID)
        → 获取最新发布版本 Definition
        → Engine.RunWorkflowStream(definition, inputs)
        → StreamReader 逐 chunk 读取
        → 转换为 StreamEvent → eventCh
    → SSE Handler 读取 eventCh → sendSSEEvent()
    → 流结束后 sendSSEComplete()
```

### 8.2 SSE 事件格式

```json
// content 事件
{"event": "content", "data": "{\"content\": \"Hello\"}"}

// thinking 事件 (思维链)
{"event": "thinking", "data": "{\"content\": \"Let me think...\"}"}

// error 事件
{"event": "error", "data": "{\"error\": \"LLM timeout\"}"}

// complete 事件
{"event": "complete", "data": "{\"run_id\": \"123\"}"}
```

### 8.3 消息持久化

流结束后 Finalizer 执行:
1. 持久化 LLM 输出到 Run 记录
2. 创建 Assistant Message
3. 记录 NodeExecution (每个节点的输入/输出/耗时)

---

## 9. 资源统一管理

### 9.1 Resource 模型

```go
type Resource struct {
    ID, TenantID, ProjectID int64
    Name, Description       string
    Type                    string  // 7 种类型
    OwnerID                 int64
    Config                  map[string]any  // JSONB
    Status                  int
}
```

### 9.2 7 种 ResourceType

| 类型 | 底层实体 | 特殊处理 |
|------|----------|----------|
| workflow | Workflow | 直接 RefID |
| conversation_flow | Workflow (flow_mode=chatflow) | 默认 start→LLM→end 模板 |
| knowledge | Knowledge | 仅拷贝元数据 |
| prompt | Prompt | 自动创建底层实体 |
| database | Database | 默认 internal 类型 |
| plugin | Plugin + Tools | 深拷贝含 Tools |
| memory | MemoryVariable | 解析 ExtraJSON 元数据 |

### 9.3 CRUD 级联

- `CreateResource` → 根据 Type 创建底层实体
- `UpdateResource` → 同步更新底层实体
- `DeleteResource` → 级联删除底层实体
- `CopyResource` → 深拷贝资源 + 底层实体 + 关联数据

---

## 10. Integration 系统

### 10.1 12 种集成类型

```
internal: llm, image_gen, speech, web_search, content_processing
external: feishu, wechat, wecom, email, figma
git:      github, gitlab
```

### 10.2 Config/Secret 分离

```go
type Integration struct {
    ID, TenantID        int64
    IntegrationType     string  // "llm", "feishu", ...
    Config              string  // JSON, 非敏感
    Secret              string  // JSON, 敏感
    Status              int     // 0未配置 1已配置 2已禁用 3错误
}
```

### 10.3 连接测试

```go
type ConnectionTester interface {
    Test(ctx, config, secret) (bool, string, error)
}

// LLMConnectionTester: HTTP GET {base_url}/v1/models
// 10 秒超时, 测试后更新 Status
```

---

## 11. API 设计

### 11.1 Proto 文件 (14 个)

```
api/mindcore/v1/
├── agent.proto, app.proto, conversation.proto
├── database.proto, integration.proto, knowledge.proto
├── memory.proto, plugin.proto, project.proto
├── prompt.proto, resource.proto, run.proto
├── trace.proto, workflow.proto
```

### 11.2 自定义 Handler

SSE 流式和文件上传使用自定义 HTTP Handler, 绕过 Proto 生成:
- `POST /v1/conversation/messages/stream` → SSE
- `POST /v1/knowledge/documents/upload` → multipart

### 11.3 分页与过滤

使用 `go.einride.tech/aip` 实现 Google AIP 标准:
- `filter` 参数: 字段过滤
- `order_by` 参数: 排序
- `page_size` / `page_token`: 分页

---

## 12. 前端架构

### 12.1 目录结构

```
web/src/
├── views/mindcore/
│   ├── library/          # 资源库 (12 个组件)
│   ├── chat/             # 对话界面 (8 个组件)
│   ├── develop/          # 项目开发
│   ├── workspace/        # 文档工作区 (15 个组件)
│   ├── integrations/     # 集成管理
│   └── shared/           # 共享类型
├── components/
│   ├── workflow-editor/  # Vue Flow 工作流编辑器
│   └── ai-elements/      # AI 组件
├── api/mindcore/v1/      # 16 个 API 模块
├── composables/          # 26 个全局组合式函数
└── store/modules/        # 8 个 Pinia Store
```

### 12.2 API 层 (Alova)

5 个 Alova 实例对应 4 个后端微服务:
- `coreAlova` → /core/v1/ (认证、用户)
- `mindcoreAlova` → /mindcore/v1/ (Agent、Workflow、Chat)
- `messageAlova` → /message/v1/ (消息)
- `storageAlova` → /storage/v1/ (文件)
- `uploadAlova` → 直传 (presigned URL)

401 自动刷新: `refreshSubscribers` 队列, 刷新完成后批量重试。

### 12.3 工作流编辑器

```
components/workflow-editor/
├── types.ts        # ExecutableNodeType(7) + CandidateNodeType(13) = 20 种
├── registry.ts     # NODE_REGISTRY (22 种节点定义, 含 2 种未在 types.ts 定义: for, question)
├── stores/workflow.ts  # Pinia store (CRUD, 撤销/重做 50 步)
└── WorkflowNode.vue    # 通用节点组件
```

6 种节点分类: basic, logic, integration, data, database, utility

### 12.4 SSE 流式 (useChatStream)

```typescript
// composables/useChatStream.ts
sendMessage(content) → fetch('/messages/stream')
    → parseSSEStream(reader)
    → processStreamEvent(event)
        → "content"  → appendToTextPart
        → "thinking" → appendToReasoningPart
        → "tool_call" → createToolPart
        → "complete" → finalize
```

---

## 13. 部署架构

### 13.1 服务端口

| 服务 | HTTP | gRPC | Worker ID |
|------|------|------|-----------|
| core | 8300 | 9300 | 1 |
| mindcore | 8400 | 9400 | 2 |
| message | 8500 | 9500 | 3 |
| storage | 8103 | 9103 | 4 |

### 13.2 基础设施

| 组件 | 端口 | 用途 |
|------|------|------|
| PostgreSQL 17 | 5432 | 主数据库 |
| Redis 8 | 6379 | 缓存 |
| etcd 3.6 | 2379 | 服务发现 |
| OpenFGA | 8080 | 权限引擎 |
| Qdrant | 6333 | 向量数据库 |
| RustFS | 9000 | 对象存储 |

### 13.3 配置管理

```yaml
# configs/config.yaml (Kratos 配置)
server:
  http:
    addr: 0.0.0.0:8400
  grpc:
    addr: 0.0.0.0:9400
data:
  database:
    driver: postgres
    source: postgres://user:REPLACE_ME@postgres:5432/mindcore?sslmode=disable
  redis:
    addr: redis:6379
    password: ${REDIS_PASSWORD}
```

---

## 14. 与 Coze-Studio 对比

| 维度 | Coze-Studio | MindCore |
|------|-------------|----------|
| 框架 | Hertz (字节) | Kratos (bilibili) |
| ORM | GORM (MySQL) | Ent (PostgreSQL) |
| 分层 | API/App/Domain/Infra | service/biz/data/infra |
| 工作流 | eino compose.Graph | 自研 Runtime Engine |
| 流式 | hertz-contrib/sse | 自定义 http.Flusher |
| 前端 | React + Rush | Vue 3 + Vite |
| 向量 | ES + OceanBase | Qdrant (规划中) |
| 模型框架 | cloudwego/eino | eino-ext/openai |
| 插件 | 4 类型执行器 | Integration + ConnectionTester |
| CrossDomain | 16 个接口模块 | 无 (biz 包内联) |

---

## 15. 当前状态与路线图

### Phase 1 (已完成)
- 基础对话 (SSE 流式)
- 工作流 (7 可执行节点)
- 知识库 (关键词搜索)
- 资源统一管理 (7 种类型)
- Integration 系统 (12 种类型)
- 版本管理 (Agent/Workflow/Plugin)
- Trace 链路追踪

### Phase 2 (短期)
- 向量检索 (pgvector/Qdrant)
- Rerank 重排序
- 插件执行 (HTTP 调用)
- PDF/DOCX 文档解析

### Phase 3 (中期)
- 子工作流嵌套
- 中断恢复机制
- 代码执行沙箱
- 多模态输入

### Phase 4 (长期)
- Multi-Agent 模式
- 变量系统 (会话/用户级)
- NL2SQL
- Chatflow 对话流

---

## 16. API 端点清单

### 16.1 HTTP 端点 (14 Proto + 2 自定义)

**自定义 Handler:**

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/v1/conversation/messages/stream` | SSE 流式消息 |
| POST | `/v1/knowledge/documents/upload` | 文档上传 (multipart) |

**Proto 生成 Handler:**

| 服务 | RPC 数量 | 核心端点 |
|------|----------|----------|
| AgentService | 9 | CreateAgent, GetAgent, UpdateAgent, ListAgents, DeleteAgent, CreateAgentVersion, PublishAgent, GetAgentVersion, ListAgentVersions |
| WorkflowService | 20 | CreateWorkflow, GetWorkflow, SaveWorkflow, UpdateWorkflowMeta, ListWorkflows, DeleteWorkflow, PublishWorkflow, RunWorkflow, CancelWorkflowRun, ValidateWorkflowDefinition, TestRunWorkflow, DebugWorkflowNode, CopyWorkflow, NodeTemplateList, GetWorkflowVersion, GetWorkflowDetailInfo, ListWorkflowVersions, GetWorkflowReferences, QueryWorkflowNodeTypes, NodePanelSearch |
| ConversationService | 8 | CreateConversation, GetConversation, UpdateConversation, ListConversations, DeleteConversation, SendMessage, ListMessages, ClearConversation |
| KnowledgeService | 20 | CreateKnowledge, GetKnowledge, UpdateKnowledge, ListKnowledges, DeleteKnowledge, CreateKnowledgeDocument, ListKnowledgeDocuments, DeleteKnowledgeDocument, GetKnowledgeDocument, GetDocument, ListKnowledgeChunks, UpdateKnowledgeChunk, UploadKnowledgeDocument, GetDocumentProgress, CreateKnowledgeChunk, DeleteKnowledgeChunk, CreateDocumentReview, GetDocumentReview, SaveDocumentReview, UpdateChunkEmbeddingStatus |
| ResourceService | 6 | CreateResource, GetResource, UpdateResource, ListResources, DeleteResource, CopyResource |
| PluginService | 16 | CreatePlugin, GetPlugin, UpdatePlugin, ListPlugins, DeletePlugin, CreateTool, ListTools, GetTool, UpdateTool, DeleteTool, CreatePluginVersion, GetPluginVersion, ListPluginVersions, CreateToolVersion, GetToolVersion, ListToolVersions |
| AppService | 8 | CreateApp, GetApp, UpdateApp, ListApps, DeleteApp, PublishApp, GetAppPublishRecord, ListAppReleases |
| ProjectService | 5 | ListProject, CreateFolder, UpdateFolder, DeleteFolder, GetProject |
| IntegrationService | 7 | ListIntegrationCatalog, GetIntegration, CreateIntegration, UpdateIntegration, ListIntegrations, DeleteIntegration, TestIntegrationConnection |
| PromptService | 5 | CreatePrompt, GetPrompt, UpdatePrompt, ListPrompts, DeletePrompt |
| DatabaseService | 9 | CreateDatabase, GetDatabase, UpdateDatabase, ListDatabases, DeleteDatabase, TestDatabaseConnection, TestDatabaseConfig, ListDatabaseRecords, UpdateDatabaseRecords |
| RunService | 5 | GetRun, ListRuns, CancelRun, GetWorkFlowProcess, GetNodeExecuteHistory |
| MemoryVariableService | 5 | CreateMemoryVariable, GetMemoryVariable, UpdateMemoryVariable, ListMemoryVariables, DeleteMemoryVariable |
| TraceService | 2 | GetTraceSpan, ListTraceSpans |

**总计: 125 个 RPC 方法**

### 16.2 gRPC 注册 (12 个服务)

gRPC 注册 12 个服务, `MemoryVariableService` 和 `TraceService` 仅 HTTP:

```
AppService, AgentService, WorkflowService, KnowledgeService,
ConversationService, RunService, ResourceService, ProjectService,
IntegrationService, PromptService, DatabaseService, PluginService
```

---

## 17. 核心实体字段定义

### 17.1 Workflow

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 工作流ID |
| tenant_id | int64 | 租户ID (Mixin) |
| name | string | 工作流名称 |
| description | string | 工作流描述 |
| owner_id | int64 | 所有者ID |
| draft_definition | text | 草稿定义 (JSON) |
| current_version | int | 当前版本号 |
| status | int | 1草稿 2已发布 3已下线 4已删除 |
| flow_mode | string | chatflow/workflow |
| schema_type | string | Schema类型 |
| collaborator_mode | string | 协作模式 |
| created_at, updated_at | time | 时间戳 (Mixin) |
| deleted_at | time | 软删除 (Mixin) |

**索引:** (tenant_id, owner_id), (tenant_id, status)

### 17.2 Conversation

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 会话ID |
| app_id | int64? | 应用ID |
| agent_id | int64? | Agent ID |
| user_id | int64 | 用户ID |
| title | string | 会话标题 |
| status | int | 1正常 2已结束 3已删除 |
| context_json | text | 会话上下文 (JSON) |

**索引:** (tenant_id, user_id), (tenant_id, app_id), (tenant_id, agent_id), (tenant_id, status)

### 17.3 Message

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 消息ID |
| conversation_id | int64 | 会话ID |
| role | string | user/assistant/system/tool |
| type | int | 1文本 2工具调用 3工具结果 |
| content | text | 消息内容 |
| tool_call_json | text | 工具调用 (JSON) |
| token_usage_json | text | Token使用量 (JSON) |
| created_at | time | 创建时间 |

**索引:** (tenant_id, conversation_id, created_at), (tenant_id, conversation_id)

**注意:** Message 无 TimeMixin, 仅 TenantMixin + SoftDeleteMixin

### 17.4 Run

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 执行ID |
| conversation_id | int64 | 会话ID |
| workflow_id | int64? | 工作流ID |
| workflow_version | int | 工作流版本号 |
| trigger_source | string | conversation/api/schedule |
| input_json | text | 输入 (JSON) |
| output_json | text | 输出 (JSON) |
| status | int | 1运行中 2已完成 3失败 4取消 |
| error_message | string | 错误信息 |
| started_at, ended_at | time? | 时间范围 |
| execute_id | string | 执行标识符 |
| mode | string | 执行模式 |
| sync_pattern | string | 同步模式 |
| root_execution_id | int64? | 根执行ID |
| operator_id | int64? | 操作者ID |
| node_count | int | 节点数量 |
| connector_id | int64? | 连接器ID |
| log_id | int64? | 日志ID |
| resume_event_id | int64? | 恢复事件ID |

**注意:** Run 仅 SoftDeleteMixin, 无 TenantMixin/TimeMixin

### 17.5 NodeExecution

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 节点执行ID |
| run_id | int64 | 运行ID (FK → Run) |
| node_id | string | 节点ID |
| node_type | string | 节点类型 |
| input_json | text | 输入数据 (JSON) |
| output_json | text | 输出数据 (JSON) |
| raw_output | text | 原始输出 |
| status | int | 1运行中 2已完成 3失败 4跳过 |
| started_at, ended_at | time? | 时间范围 |
| duration_ms | int64 | 执行耗时 (毫秒) |
| error_message | text | 错误信息 |
| error_stack | text | 错误堆栈 |
| input_tokens | int | 输入token数 |
| output_tokens | int | 输出token数 |
| usage_json | text | 使用量详情 (JSON) |
| composite_node_index | string | 复合节点索引 |

**索引:** (tenant_id, run_id), (run_id, node_id), (run_id, status)

### 17.6 Agent

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | Agent ID |
| project_id | int64? | 所属项目ID |
| app_id | int64? | 所属应用ID |
| name | string | Agent名称 |
| description | string | Agent描述 |
| system_prompt | text | 系统提示词 |
| model | string | 模型名称 |
| tools_config | text | 工具配置 (JSON) |
| plugin_config | text | 插件配置 (JSON) |
| database_config | text | 数据库配置 (JSON) |
| knowledge_config | text | 知识库配置 (JSON) |
| workflow_id | int64? | 绑定工作流ID |
| status | int | 1草稿 2已发布 3已下线 4已删除 |

**Edges:** versions → SingleAgentVersion, tool_drafts → AgentToolDraft, tool_versions → AgentToolVersion, databases → AgentToDatabase, shortcut_commands → ShortcutCommand

### 17.7 Knowledge

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 知识库ID |
| name | string | 知识库名称 |
| description | string | 知识库描述 |
| owner_id | int64 | 所有者ID |
| format_type | string | paragraph/fixed_length |
| status | int | 1正常 2已禁用 3已删除 |
| icon_uri | string | 图标URI |
| embedding_model | string | Embedding模型ID |
| summary_model | string | 摘要模型ID |
| extra_config | text | 额外配置 (JSON) |

### 17.8 Chunk

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 切片ID |
| document_id | int64 | 文档ID |
| content | text | 切片内容 |
| metadata_json | text | 元数据 (JSON) |
| embedding_status | int | 0待处理 1处理中 2已完成 3失败 |
| created_at | time | 创建时间 |

**注意:** Chunk 仅 TenantMixin, 无 TimeMixin/SoftDeleteMixin

### 17.9 Resource

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 资源ID |
| resource_type | string | workflow/knowledge/prompt/database/plugin/voice/memory |
| ref_id | int64 | 关联对象ID |
| name | string | 资源名称 |
| description | string | 资源描述 |
| icon_uri | string | 图标URI |
| publish_status | int | 1草稿 2已发布 |
| status | int | 1正常 2已删除 |
| extra_json | string | 扩展JSON |
| owner_id | int64 | 所有者ID |

**注意:** Resource 仅 TenantMixin, 无 SoftDeleteMixin

### 17.10 Integration

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 集成实例ID |
| category | enum | internal/external/git |
| integration_type | enum | llm/image_gen/speech/web_search/content_processing/feishu/wechat/wecom/email/figma/github/gitlab |
| provider | string | 服务提供者: openai/anthropic/github/feishu等 |
| name | string | 集成名称 |
| description | string | 集成描述 |
| config | string | 连接配置 (非敏感, 明文) |
| secret | string | 密钥配置 (敏感, 加密) |
| status | int | 0未配置 1已配置 2已禁用 3连接错误 |

**唯一索引:** (tenant_id, integration_type, provider) — 防止同一租户下重复 provider 实例

### 17.11 Plugin

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 插件ID |
| name | string (max 255) | 插件名称 |
| description | string | 插件描述 |
| icon_uri | string | 图标 |
| version | string | 版本 |
| status | int | 1正常 2已停用 3已删除 |
| auth_config_json | string | 认证配置JSON |

**Edges:** drafts → PluginDraft, versions → PluginVersion

### 17.12 Database

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 数据库ID |
| name | string (max 255) | 数据源名称 |
| type | string (max 64) | mysql/postgresql |
| host | string (max 255) | 主机名/IP |
| port | int | 端口 |
| username | string (max 128) | 用户名 |
| password | string (max 255) | 密码 (加密) |
| database | string (max 128) | 数据库名 |
| table_desc | string | 数据表描述 |
| icon_uri | string | 图标URI |
| field_list_json | string | 字段列表JSON |
| records_json | string | 数据记录JSON |
| rw_mode | int | 1单用户 2只读 3多用户 |
| prompt_disabled | bool | 是否禁用Prompt调用 |
| status | int | 1正常 2连通性异常 3已删除 |

### 17.13 Prompt

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 提示词ID |
| name | string (max 255) | 提示词名称 |
| content | text | 提示词内容 |
| variables_json | text | 变量 schema JSON |
| owner_id | int64 | 所有者ID |
| status | int | 1正常 2已禁用 3已删除 |

### 17.14 MemoryVariable

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 记忆变量ID |
| project_id | int64 | 项目ID |
| agent_id | int64 | Agent ID |
| variable_name | string | 变量名称 |
| variable_type | string | 变量类型 |
| content_json | text | 内容 (JSON) |

### 17.15 App

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 应用ID |
| project_id | int64? | 所属项目ID |
| name | string | 应用名称 |
| description | string | 应用描述 |
| icon_uri | string | 应用图标URI |
| owner_id | int64 | 所有者ID |
| status | int | 1草稿 2已发布 3已下线 4已删除 |
| default_workflow_id | int64? | 默认工作流ID |
| published_version | int | 已发布版本号 |

**Edges:** release_records → AppReleaseRecord, 6 种对话模板

---

## 18. 错误码体系

### 18.1 错误定义 (biz/errors.go)

使用 Kratos `errors` 包, 遵循 HTTP 状态码语义:

| 错误变量 | HTTP 状态码 | Reason | 消息 |
|----------|------------|--------|------|
| ErrAppNotFound | 404 | APP | app not found |
| ErrAgentNotFound | 404 | AGENT | agent not found |
| ErrAgentVersionNotFound | 404 | AGENT_VERSION | agent version not found |
| ErrWorkflowNotFound | 404 | WORKFLOW | workflow not found |
| ErrKnowledgeNotFound | 404 | KNOWLEDGE | knowledge not found |
| ErrDocumentNotFound | 404 | DOCUMENT | document not found |
| ErrChunkNotFound | 404 | CHUNK | chunk not found |
| ErrConversationNotFound | 404 | CONVERSATION | conversation not found |
| ErrMessageNotFound | 404 | MESSAGE | message not found |
| ErrRunNotFound | 404 | RUN | run not found |
| ErrNodeExecutionNotFound | 404 | NODE_EXECUTION | node execution not found |
| ErrResourceNotFound | 404 | RESOURCE | resource not found |
| ErrResourceFolderNotFound | 404 | RESOURCE_FOLDER | resource folder not found |
| ErrProjectFolderNotFound | 404 | PROJECT_FOLDER | project folder not found |
| ErrProjectItemNotFound | 404 | PROJECT_ITEM | project item not found |
| ErrIntegrationNotFound | 404 | INTEGRATION | integration not found |
| ErrWorkflowVersionNotFound | 404 | WORKFLOW_VERSION | workflow version not found |
| ErrChatFlowRoleNotFound | 404 | CHATFLOW_ROLE | chatflow role config not found |
| ErrDocumentReviewNotFound | 404 | DOCUMENT_REVIEW | document review not found |
| ErrWorkflowVersionExists | 409 | WORKFLOW_VERSION | workflow version already exists |
| ErrWorkflowAlreadyRunning | 400 | WORKFLOW | workflow is already running |
| ErrUnsupportedMimeType | 400 | MIME_TYPE | unsupported mime type |

### 18.2 通用工具 (biz/validate.go, biz/pagination.go)

```go
// 分页选项
type ListOption func(*ListOptions)
func ListOffset(n int) ListOption
func ListLimit(n int) ListOption

// 通用校验
// biz/validate.go 提供请求参数校验工具
```

---

## 19. 运行时引擎详细实现

### 19.1 Engine 结构

```go
type Engine struct {
    nodes        map[string]Node    // 注册的节点类型
    provider     *LLMProvider       // LLM 模型提供者
    runRepo      RunRepo            // Run 持久化
    nodeExecRepo NodeExecutionRepo  // NodeExecution 持久化
    searcher     ChunkSearcher      // 知识库检索
    log          *log.Helper
}
```

### 19.2 Run 模型 (引擎内部)

```go
type Run struct {
    ID              int64
    ConversationID  int64
    WorkflowID      *int64
    WorkflowVersion int
    TriggerSource   string
    InputJSON       string
    OutputJSON      string
    Status          int     // 1=running 2=succeeded 3=failed 4=cancelled
    ErrorMessage    string
    StartedAt       *time.Time
    EndedAt         *time.Time
    CreatedAt       time.Time
}
```

### 19.3 执行模式

| 模式 | 方法 | 说明 |
|------|------|------|
| 同步 | `Execute(ctx, definition, runCtx)` | 阻塞执行所有节点, 返回最终输出 |
| 运行 | `RunWorkflow(ctx, ...)` | 同步执行 + 持久化 Run 记录 |
| 流式 | `RunWorkflowStream(ctx, ...)` | 流式执行, 返回 StreamReader |
| 流式核心 | `ExecuteStream(ctx, definition, runCtx)` | LLM 节点返回 StreamReader, 其他节点同步执行 |

### 19.4 流式执行细节

```
ExecuteStream()
    → 解析 Definition JSON
    → 构建邻接表 + edgeLabels
    → 从 start 节点开始遍历
    → 遇到 llm 节点:
        → llmNodeInst.StreamExecute() → StreamReader
        → SetFinalizer() 注册回调:
            → 流结束后执行下游节点 (executeStreamRemainder)
            → 持久化 NodeExecution
            → 设置 OutputVariable
        → 返回 StreamReader 给调用方
    → 遇到非 LLM 节点: 普通 Execute()
    → 最终到达 end 节点, 返回输出
```

### 19.5 节点创建 (createNode)

```go
switch config.Type {
case "start":            return &startNode{config}
case "llm":              return &llmNode{config, provider}
case "end":              return &endNode{config}
case "knowledge_retrieval": return &KnowledgeRetrievalNode{config, searcher}
case "condition":        return &conditionNode{config}
case "http":             return &httpNode{config}
case "variable_assign":  return &variableAssignNode{config}
}
```

### 19.6 边遍历逻辑

```
1. 检查 result.NextNode (condition 节点返回的 edge label)
2. 在 edgeLabels[sourceID] 中查找 label → targetID
3. 若未找到, 取 adjList[sourceID] 的第一个 target
4. 若无下一节点, 执行结束
```

### 19.7 环检测

使用 visited map, 若节点已访问则报错: `"cycle detected in workflow at node %s"`

### 19.8 NodeExecution 异步持久化

```go
func (e *Engine) recordNodeExecution(...) {
    go func() {
        e.nodeExecRepo.CreateNodeExecution(context.Background(), rec)
    }()
}
```

使用 goroutine 异步写入, 不阻塞主执行流程。

---

## 20. 中间件与配置

### 20.1 HTTP 中间件

```go
// server/http.go
http.Middleware(
    recovery.Recovery(),  // panic 恢复
)
```

当前仅使用 recovery 中间件。认证/鉴权通过网关层 (core 服务) 处理。

### 20.2 gRPC 中间件

```go
// server/grpc.go
grpc.Middleware(
    recovery.Recovery(),
)
```

### 20.3 配置结构 (Kratos)

```yaml
server:
  http:
    addr: 0.0.0.0:8400
    timeout: 30s
  grpc:
    addr: 0.0.0.0:9400
    timeout: 30s
data:
  database:
    driver: postgres
    source: postgres://user:REPLACE_ME@postgres:5432/mindcore?sslmode=disable
  redis:
    addr: redis:6379
    password: ${REDIS_PASSWORD}
    db: 0
```

### 20.4 依赖注入 (Wire)

```go
// cmd/mindcore/wire.go
var ProviderSet = wire.NewSet(
    server.ProviderSet,   // NewHTTPServer, NewGRPCServer
    service.ProviderSet,  // 14 个 New*Service
    biz.ProviderSet,      // 14 个 New*Usecase + ProviderSet
    data.ProviderSet,     // NewData, 14 个 New*Repo
    infra.ProviderSet,    // NewEngine, NewLLMProvider, NewChunkSearcher
)
```

`wire_gen.go` 由 Wire 自动生成, 包含完整的依赖图解析。

---

## 21. 前端组件清单

### 21.1 Library 组件 (12 个)

```
views/mindcore/library/components/
├── BatchImportDialog.vue       # 批量导入对话框
├── DatabaseEditDialog.vue      # 数据库编辑对话框
├── GenericResourceDialog.vue   # 通用资源对话框
├── KnowledgeEditDialog.vue     # 知识库编辑对话框
├── MemoryEditDialog.vue        # 记忆变量编辑对话框
├── ParamRow.vue                # 参数行组件
├── PluginAuthPanel.vue         # 插件认证面板
├── PluginEditDialog.vue        # 插件编辑对话框
├── PluginHistoryPanel.vue      # 插件历史面板
├── PromptEditDialog.vue        # Prompt 编辑对话框
├── ToolDebugPanel.vue          # 工具调试面板
└── ToolParamEditor.vue         # 工具参数编辑器
```

### 21.2 Chat 组件 (8 个)

```
views/mindcore/chat/components/
├── AssistantMessage.vue        # 助手消息气泡
├── ChatHeader.vue              # 聊天头部
├── ChatInput.vue               # 输入框
├── ChatMessageList.vue         # 消息列表
├── CitationCard.vue            # 引用卡片
├── KnowledgeBaseSelector.vue   # 知识库选择器
├── ReferenceDrawer.vue         # 参考抽屉
└── UserMessage.vue             # 用户消息气泡
```

### 21.3 Workspace 组件 (15 个)

```
views/mindcore/workspace/components/
├── AIChatSidebar.vue           # AI 聊天侧边栏
├── AIInlineEdit.vue            # AI 内联编辑
├── AIThinkingView.vue          # AI 思维链视图
├── DocumentList.vue            # 文档列表
├── EditorBubbleMenu.vue        # 编辑器气泡菜单
├── EditorCalloutMenu.vue       # 编辑器标注菜单
├── EditorDragHandle.vue        # 编辑器拖拽手柄
├── EditorFloatingToolbar.vue   # 编辑器浮动工具栏
├── EditorHeader.vue            # 编辑器头部
├── EditorImage.vue             # 编辑器图片
├── EditorOutline.vue           # 编辑器大纲
├── EditorSlashMenu.vue         # 编辑器斜杠菜单
├── EditorTableMenu.vue         # 编辑器表格菜单
├── EmptyState.vue              # 空状态
└── FullPolishView.vue          # 全文润色视图
```

### 21.4 API 模块 (16 个 + index.ts)

```
api/mindcore/v1/
├── agent.ts, api_key.ts, app.ts, conversation.ts
├── database.ts, file.ts, integration.ts
├── knowledge.ts, memory.ts, plugin.ts, project.ts
├── prompt.ts, resource.ts, run.ts, trace.ts, workflow.ts
└── index.ts              # barrel re-export
```

**注意:** `api_key.ts` 和 `file.ts` 无对应 Proto, 使用自定义端点。

### 21.5 Composables (26 个)

```
composables/
├── use-async.ts, useAccessUrl.ts, useBoolean.ts
├── useChatAdapter.ts, useConfirm.ts, useContext.ts
├── useCoreConfiguration.ts, useCountDown.ts
├── useDesignSetting.ts, useEventListener.ts
├── useFingerprint.ts, useGlobSetting.ts, useLayout.ts
├── useLoading.ts, useLoadingBar.ts, usePage.ts
├── usePermission.ts, useProjectSetting.ts
├── useSendCode.ts, useStorageUpload.ts
├── useTabsContextMenu.ts, useTabsOperations.ts
├── useTabsScroll.ts, useTheme.ts, useTime.ts, useToast.ts
```

### 21.6 Pinia Store (8 个)

| Store | ID | 持久化 | 核心状态 |
|-------|-----|--------|----------|
| useUserStore | app-member | localStorage | token, userInfo, config |
| useChatStore | chat | 否 | chatConfig (model, enableThinking, knowledgeBases) |
| useAsyncRouteStore | app-async-route | 否 | menus, routes (BACK/frontend 模式) |
| useDesignSettingStore | app-design-setting | localStorage | darkTheme, appTheme, radius |
| useTabsViewStore | app-tabs-view | 否 | tabsList, signal |
| useProjectSettingStore | app-project-setting | 否 | 项目设置 |
| useDictStore | dict | 否 | 字典数据 |
| useI18nStore | i18n | 否 | 国际化 |

### 21.7 工作流编辑器

```
components/workflow-editor/
├── types.ts                        # ExecutableNodeType(7) + CandidateNodeType(13) = 20 种
├── registry.ts                     # NODE_REGISTRY (22 种节点定义, 含 2 种未在 types.ts 定义: for, question)
├── definition.ts                   # Definition JSON 结构
├── stores/workflow.ts              # Pinia store (CRUD, 撤销/重做 50 步)
├── WorkflowNode.vue                # 通用节点组件
├── NodePalette.vue                 # 节点面板
├── JsonDefinitionPanel.vue         # JSON 定义面板
├── RunPanel.vue                    # 运行面板
├── composables/
│   ├── useCanvasControls.ts        # 画布控制
│   ├── useNodeDrag.ts              # 节点拖拽
│   └── useWorkflowState.ts         # 工作流状态
└── components/node-inspector/
    ├── NodeInspector.vue           # 节点检查器
    └── node-configs/               # 10 种节点配置面板
        ├── StartConfig.vue, EndConfig.vue
        ├── LLMConfig.vue, ConditionConfig.vue
        ├── HttpConfig.vue, VariableAssignConfig.vue
        ├── KnowledgeConfig.vue, CodeConfig.vue
        ├── LoopConfig.vue, TemplateConfig.vue
```

NodeCategory: types.ts 定义 11 种 (basic, logic, data, integration, ai, database, messaging, cloud, developer, utility, memory), registry.ts 实际使用 6 种 (basic, data, database, integration, logic, utility)

---

## 22. Mixin 详解

### 22.1 三种 Mixin

| Mixin | 字段 | 用途 |
|-------|------|------|
| TimeMixin | created_at, updated_at | 时间戳自动管理 |
| TenantMixin | tenant_id | 多租户数据隔离 |
| SoftDeleteMixin | deleted_at | 软删除 |

### 22.2 各实体 Mixin 组合

| 实体 | TimeMixin | TenantMixin | SoftDeleteMixin |
|------|-----------|-------------|-----------------|
| Workflow | ✓ | ✓ | ✓ |
| Conversation | ✓ | ✓ | ✓ |
| Message | ✗ | ✓ | ✓ |
| Run | ✗ | ✗ | ✓ |
| NodeExecution | ✓ | ✓ | ✓ |
| Agent | ✓ | ✓ | ✓ |
| Knowledge | ✓ | ✓ | ✓ |
| Chunk | ✗ | ✓ | ✗ |
| Resource | ✗ | ✓ | ✗ |
| Integration | ✗ | ✓ | ✗ (自建 deleted_at) |
| Plugin | ✓ | ✓ | ✓ |
| Database | ✓ | ✓ | ✓ |
| Prompt | ✓ | ✓ | ✓ |
| MemoryVariable | ✓ | ✓ | ✓ |
| App | ✓ | ✓ | ✓ |

**注意:** 部分实体 (Message, Run, Chunk, Resource, Integration) 的 Mixin 组合不同, 需注意字段可用性。

---

## 23. 数据库表清单 (52 个)

### 23.1 核心业务 (20 表)

| 表名 | 实体 | 说明 |
|------|------|------|
| agent | Agent | Agent 定义 |
| singleagentversion | SingleAgentVersion | Agent 版本 |
| singleagentpublish | SingleAgentPublish | Agent 发布记录 |
| workflow | Workflow | 工作流定义 |
| workflowversion | WorkflowVersion | 工作流版本 |
| workflowsnapshot | WorkflowSnapshot | 工作流快照 |
| workflowreference | WorkflowReference | 工作流引用 |
| workflowrunevent | WorkflowRunEvent | 工作流运行事件 |
| conversation | Conversation | 会话 |
| message | Message | 消息 |
| run | Run | 运行记录 |
| nodeexecution | NodeExecution | 节点执行 |
| knowledge | Knowledge | 知识库 |
| knowledgedocument | KnowledgeDocument | 知识文档 |
| knowledgedocumentreview | KnowledgeDocumentReview | 文档审阅 |
| chunk | Chunk | 文档切片 |
| plugin | Plugin | 插件 |
| pluginversion | PluginVersion | 插件版本 |
| plugindraft | PluginDraft | 插件草稿 |
| pluginoauthauth | PluginOAuthAuth | 插件 OAuth 认证 |

### 23.2 工具 (3 表)

| 表名 | 实体 | 说明 |
|------|------|------|
| tool | Tool | 工具定义 |
| toolversion | ToolVersion | 工具版本 |
| tooldraft | ToolDraft | 工具草稿 |

### 23.3 资源 (4 表)

| 表名 | 实体 | 说明 |
|------|------|------|
| resource | Resource | 统一资源 |
| prompt | prompts | Prompt |
| database | databases | 数据库资源 |
| memoryvariable | MemoryVariable | 记忆变量 |

### 23.4 Agent 关联 (3 表)

| 表名 | 实体 | 说明 |
|------|------|------|
| agenttooldraft | AgentToolDraft | Agent-工具草稿关联 |
| agenttoolversion | AgentToolVersion | Agent-工具版本关联 |
| agenttodatabase | AgentToDatabase | Agent-数据库关联 |

### 23.5 应用管理 (10 表)

| 表名 | 实体 | 说明 |
|------|------|------|
| app | App | 应用 |
| project | Project | 项目 |
| template | Template | 模板 |
| integration | Integration | 集成 |
| onlinedatabase | OnlineDatabase | 在线数据库 |
| appreleaserecord | AppReleaseRecord | 应用发布记录 |
| appconversationtemplatedraft | AppConversationTemplateDraft | 会话模板草稿 |
| appconversationtemplateonline | AppConversationTemplateOnline | 会话模板线上 |
| appdynamicconversationdraft | AppDynamicConversationDraft | 动态会话草稿 |
| appdynamicconversationonline | AppDynamicConversationOnline | 动态会话线上 |

### 23.6 会话模板 (2 表)

| 表名 | 实体 | 说明 |
|------|------|------|
| appstaticconversationdraft | AppStaticConversationDraft | 静态会话草稿 |
| appstaticconversationonline | AppStaticConversationOnline | 静态会话线上 |

### 23.7 Chatflow (2 表)

| 表名 | 实体 | 说明 |
|------|------|------|
| chatflowrole | ChatflowRole | Chatflow 角色 |
| chatflowroleconfig | ChatFlowRoleConfig | Chatflow 角色配置 |

### 23.8 运行时 (6 表)

| 表名 | 实体 | 说明 |
|------|------|------|
| variablesmeta | VariablesMeta | 变量元数据 |
| variableinstance | VariableInstance | 变量实例 |
| kventries | KVEntries | KV 存储 |
| shortcutcommand | ShortcutCommand | 快捷命令 |
| resourcecopytask | ResourceCopyTask | 资源拷贝任务 |
| datacopytask | DataCopyTask | 数据拷贝任务 |

### 23.9 可观测性 (1 表)

| 表名 | 实体 | 说明 |
|------|------|------|
| tracespan | TraceSpan | 链路追踪 Span |

### 23.10 其他 (1 表)

| 表名 | 实体 | 说明 |
|------|------|------|
| memoryvariablemeta | MemoryVariableMeta | 记忆变量元数据 |

---

## 24. Ent 迁移机制

### 24.1 自动迁移

```go
// data/ent/migrate/migrate.go
if err := client.Schema.Create(ctx,
    migrate.WithGlobalUniqueID(true),   // 全局唯一 ID
    migrate.WithDropColumn(true),       // 允许删除列
    migrate.WithDropIndex(true),        // 允许删除索引
    migrate.WithForeignKeys(true),      // 创建外键
); err != nil {
    log.Fatalf("failed creating schema resources: %v", err)
}
```

### 24.2 迁移选项

| 选项 | 作用 |
|------|------|
| WithGlobalUniqueID | 全局唯一 ID (跨表不重复) |
| WithDropColumn | 允许自动删除不再定义的列 |
| WithDropIndex | 允许自动删除不再定义的索引 |
| WithForeignKeys | 创建外键约束 |

### 24.3 SQL 输出

```go
// 输出迁移 SQL 而非执行
client.Schema.WriteTo(ctx, os.Stdout)
```

---

## 25. 部署详情

### 25.1 Docker Compose 基础设施

```yaml
# docker/docker-compose.yaml
services:
  etcd:       # 2379 - 服务发现
  postgres:   # 5432 - 主数据库
  openfga:    # 8080 - 权限引擎
  qdrant:     # 6333 - 向量数据库
  rustfs:     # 9000 - 对象存储 (MinIO 兼容)
  redis:      # 6379 - 缓存
networks:
  cool-platform-net: bridge
```

### 25.2 Docker Compose 应用服务

```yaml
# docker/docker-compose.apps.yaml
services:
  core:       # 8300/9300, worker_id=1
  mindcore:   # 8400/9400, worker_id=2
  message:    # 8500/9500, worker_id=3
  storage:    # 8103/9103, worker_id=4
```

每个应用服务:
- 挂载 `generated-configs/{service}/` 为只读配置
- 使用 `IDGEN_WORKER_ID` 区分雪花 ID 生成器
- 共享 `cool-platform-net` 网络

### 25.3 端口分配

| 服务 | HTTP | gRPC | 用途 |
|------|------|------|------|
| core | 8300 | 9300 | 认证、用户、权限 |
| mindcore | 8400 | 9400 | AI 智能体服务 |
| message | 8500 | 9500 | 消息服务 |
| storage | 8103 | 9103 | 文件存储 |

---

## 26. 完整文件清单

### 26.1 后端 (app/mindcore/)

```
cmd/mindcore/
├── main.go, wire.go, wire_gen.go

internal/
├── conf/              # 配置结构
├── server/
│   ├── server.go, http.go, grpc.go
├── service/           # 15 个文件 (14 服务 + service.go)
│   ├── agent.go, app.go, conversation.go, database.go
│   ├── integration.go, knowledge.go, memory.go, plugin.go
│   ├── project.go, prompt.go, resource.go, run.go
│   ├── service.go, trace.go, workflow.go
├── biz/               # 18 个文件 (14 业务 + 4 工具)
│   ├── agent.go, app.go, biz.go, conversation.go
│   ├── database.go, errors.go, integration.go, knowledge.go
│   ├── memory.go, pagination.go, plugin.go, project.go
│   ├── prompt.go, resource.go, run.go, trace.go
│   ├── validate.go, workflow.go
├── data/              # 19 个文件 (14 仓储 + 5 工具)
│   ├── agent.go, app.go, chunk_searcher.go, conversation.go
│   ├── data.go, database.go, engine.go, integration.go
│   ├── knowledge.go, memory.go, parser.go, plugin.go
│   ├── project.go, project_test.go, prompt.go, resource.go
│   ├── run.go, trace.go, workflow.go
│   └── ent/
│       ├── schema/    # 52 个实体 Schema
│       └── migrate/   # 自动迁移
├── infra/
│   ├── runtime/       # 工作流运行时 (12 个文件)
│   │   ├── engine.go, stream.go, definition.go
│   │   ├── llm.go, nodes.go, nodes_start.go
│   │   ├── nodes_llm.go, nodes_knowledge.go
│   │   ├── nodes_condition.go, nodes_http.go
│   │   ├── nodes_variable.go, nodes_end.go
│   ├── cache/, checkpoint/, crypto/
```

### 26.2 前端 (web/src/)

```
views/mindcore/
├── library/           # 资源库 (12 组件)
├── chat/              # 对话界面 (8 组件)
├── develop/           # 项目开发
├── workspace/         # 文档工作区 (15 组件)
├── integrations/      # 集成管理
├── shared/            # 共享类型

components/
├── workflow-editor/   # Vue Flow 工作流编辑器
└── ai-elements/       # AI 组件

api/mindcore/v1/       # 16 个 API 模块 + index.ts
composables/           # 26 个组合式函数
store/modules/         # 8 个 Pinia Store
```

---

## 27. 补充实体字段

### 27.1 Tool

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 工具ID |
| plugin_id | int64 | 所属插件ID |
| name | string (max 255) | 工具名称 |
| description | string | 工具描述 |
| api_schema_json | text | OpenAPI Schema 定义 |
| status | int | 1正常 2已停用 3已删除 |

**Edges:** drafts → ToolDraft, versions → ToolVersion, agent_drafts → AgentToolDraft, agent_versions → AgentToolVersion

### 27.2 KnowledgeDocument

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int64 | 文档ID |
| knowledge_id | int64 | 知识库ID |
| name | string | 文档名称 |
| source_uri | string | 文档来源URI |
| mime_type | string | MIME类型 |
| status | int | 1正常 2已删除 |
| parse_status | int | 0待解析 1解析中 2已完成 3失败 |
| chunk_count | int | 切片数量 |

**索引:** (tenant_id, knowledge_id), (tenant_id, status)

---

## 28. 基础设施详解

### 28.1 Cache 抽象 (infra/cache)

```go
// cache.go - 接口定义
type Cmdable interface {
    Pipeline() Pipeliner
    StringCmdable    // Set, Get, IncrBy, Incr
    HashCmdable      // HSet, HGetAll
    GenericCmdable   // Del, Exists, Expire
    ListCmdable      // LIndex, LPush, RPush, LSet, LPop, LRange
}
```

实现: `infra/cache/impl/redis/` — 基于 go-redis 的 Redis 8 实现。

### 28.2 Crypto 工具 (infra/crypto)

```go
// aes.go - AES-256-GCM 加密
func Encrypt(plaintext string, key []byte) (string, error)  // key 必须 32 字节, 返回 base64 密文
func Decrypt(ciphertext string, key []byte) (string, error) // 解密 base64 密文
```

用于 Integration.Secret 字段加密存储。

### 28.3 Checkpoint (预留)

`infra/checkpoint/` — 工作流中断恢复机制, 当前为空目录, Phase 3 规划。

---

## 29. 关键 Composables 详解

### 29.1 useChatAdapter

```typescript
// composables/useChatAdapter.ts
// Re-export from views/mindcore/chat/composables/useChatStream
export { useChatStream as useChatAdapter } from '@/views/mindcore/chat/composables/useChatStream'
export type { ChatStatus, ReferenceItem, StreamEvent, ToolCallPayload, ToolResultPayload }
```

SSE 流式对话核心, 封装 fetch + SSE 解析。

### 29.2 useCoreConfiguration

```typescript
// composables/useCoreConfiguration.ts
async function fetchGroupConfig<TGroup extends ConfigGroup>(group: TGroup): Promise<GroupConfigMap[TGroup]>
async function fetchPublicLoginConfig(): Promise<LoginConfigSchema>
async function saveGroupConfig(group, config): Promise<void>
```

从 core 服务获取/保存配置组 (如 LLM 配置、登录配置)。

### 29.3 usePermission

```typescript
// composables/usePermission.ts
function usePermission() {
  function hasPermission(access: string): boolean
  function hasSomePermission(accesses: string[]): boolean
  function hasEveryPermission(accesses: string[]): boolean
}
```

基于 userStore.permissions 的权限检查。

### 29.4 useStorageUpload

```typescript
// composables/useStorageUpload.ts
// 封装预签名 URL 上传流程:
// 1. initiateUpload → 获取预签名 URL
// 2. 直传 S3/RustFS
// 3. confirmUpload → 确认上传完成
```

基于 Alova uploader, 支持 BizType 和 FileVisibility 配置。

---

## 30. Pinia Store 详解

### 30.1 useUserStore (app-member)

| 功能 | 说明 |
|------|------|
| token 管理 | localStorage 存储, 30 天过期 |
| 登录 | identity + password/captcha/verification_code/session_token |
| 刷新 Token | refreshSubscribers 队列, 批量重试 401 请求 |
| GetInfo | 获取用户信息 + 权限列表 |
| GetConfig | 获取系统配置 |

### 30.2 useChatStore (chat)

| 功能 | 说明 |
|------|------|
| chatConfig | model, enableThinking, enableSearch, enableDeepResearch, knowledgeBases, chatMode |
| 配置优先级 | backend context_json > system defaults > code DEFAULT_CONFIG |
| 同步策略 | debounce 1s → UpdateConversation API |

### 30.3 useAsyncRouteStore (app-async-route)

| 功能 | 说明 |
|------|------|
| BACK 模式 | API 驱动菜单, 从后端获取路由配置 |
| frontend 模式 | 权限过滤 asyncRoutes |
| 动态路由 | addRoute 注册, generateRoutes 生成 |

### 30.4 useDesignSettingStore (app-design-setting)

| 功能 | 说明 |
|------|------|
| darkTheme | boolean/null (null = 跟随系统) |
| appTheme | 主题色 |
| radius | 圆角值 (默认 0.5) |
| 持久化 | `persist: true` → localStorage |

### 30.5 useTabsViewStore (app-tabs-view)

| 功能 | 说明 |
|------|------|
| tabsList | 标签页列表 |
| signal | 关闭信号 (1刷新 2关闭当前 3关闭其他 4关闭全部) |
| 白名单 | login, error, redirect 不显示为标签 |

### 30.6 其他 Store

| Store | ID | 说明 |
|-------|-----|------|
| useProjectSettingStore | app-project-setting | 项目设置 (导航模式、动画等) |
| useDictStore | dict | 字典数据缓存 |
| useI18nStore | i18n | 国际化语言切换 |

---

**更新时间**: 2026-05-17 03:18:00
