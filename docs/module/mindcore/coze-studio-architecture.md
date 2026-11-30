# Coze-Studio 技术架构与 Mindcore 迁移分析

## 1. Coze-Studio 整体架构

### 1.1 项目结构

```
coze-studio/
├── backend/                    # Go 后端 (主服务)
│   ├── api/                    # HTTP API 层 (handler, router, middleware)
│   ├── application/            # 应用层 (编排跨域用例)
│   ├── domain/                 # 领域层 (核心业务逻辑)
│   ├── crossdomain/            # 跨域共享模型与接口
│   ├── bizpkg/                 # 业务公共包 (LLM, 配置, 工具)
│   ├── infra/                  # 基础设施层
│   ├── internal/               # 内部测试工具/mock
│   ├── pkg/                    # 通用工具包
│   ├── types/                  # 全局类型定义
│   ├── conf/                   # 配置结构
│   └── main.go                 # 入口
├── frontend/                   # 前端 (Rush monorepo)
│   └── apps/coze-studio/       # 主 SPA 应用
├── idl/                        # IDL 定义 (Thrift/Proto)
├── common/                     # 公共资源
└── docker/                     # 容器化配置
```

### 1.2 分层架构

```
┌─────────────────────────────────────────────┐
│                  API Layer                   │
│   handler → router → middleware              │
├─────────────────────────────────────────────┤
│              Application Layer               │
│   singleagent, workflow, conversation, ...   │
├─────────────────────────────────────────────┤
│                Domain Layer                  │
│   agent, workflow, knowledge, plugin, ...    │
│   entity / service / repository (接口)       │
├─────────────────────────────────────────────┤
│              Cross-Domain Layer              │
│   shared models, interfaces, events          │
├─────────────────────────────────────────────┤
│             Infrastructure Layer             │
│   ORM, Cache, SSE, Embedding, Storage, ...   │
└─────────────────────────────────────────────┘
```

**核心设计原则:**
- Domain 层定义接口 (Repository, Service)，不依赖具体实现
- CrossDomain 层共享跨域实体模型，避免循环依赖
- Application 层编排多个 Domain Service 完成复杂用例
- Infra 层提供具体实现 (GORM, Redis, ES, OceanBase 等)

---

## 2. 核心领域模块

### 2.1 Agent (智能体)

**Coze-Studio 结构:**
```
domain/agent/singleagent/
├── entity/          # SingleAgent, AgentIdentity, ExecuteRequest, InterruptInfo
├── service/         # SingleAgentService (CRUD, 发布, 执行)
├── repository/      # SingleAgentDraftRepo, SingleAgentVersionRepo, CounterRepo
└── internal/dal/    # GORM DAO 实现
```

**核心实体 `SingleAgent`:**
```go
type SingleAgent struct {
    AgentID, CreatorID, SpaceID  int64
    Name, Desc, IconURI          string
    Version                      string
    VariablesMetaID              *int64
    OnboardingInfo               *OnboardingInfo
    ModelInfo                    *ModelInfo       // 模型配置
    Prompt                       *PromptInfo      // System Prompt
    Plugin                       []*PluginInfo     // 关联插件
    Knowledge                    *Knowledge        // 知识库配置
    Workflow                     []*WorkflowInfo   // 关联工作流
    Database                     []*Database       // 关联数据库
    BotMode                      BotMode           // 单Agent/多Agent
    SuggestReply                 *SuggestReplyInfo
    LayoutInfo                   *LayoutInfo
}
```

**Agent 执行模型:**
```go
type ExecuteRequest struct {
    Identity         *AgentIdentity  // AgentID, Version, IsDraft, ConnectorID
    UserID           string
    Input            *schema.Message
    History          []*schema.Message
    ResumeInfo       *InterruptInfo  // 中断恢复信息
    PreCallTools     []*ToolsRetriever
    CustomVariables  map[string]string
    ConversationID   int64
}

type AgentEvent struct {
    EventType                EventType
    ChatModelAnswer          *StreamReader[*Message]  // LLM 流式输出
    ToolsMessage             []*Message               // 工具调用结果
    FuncCall                 *Message                 // 函数调用请求
    Suggest                  *Message                 // 推荐回复
    Knowledge                []*Document              // 知识库召回
    Interrupt                *InterruptInfo           // 中断事件
}
```

**中断机制 (Interrupt):**
支持多种中断类型 — 本地插件确认、用户问题、信息补充、OAuth 授权、工作流 LLM 节点中断等。

### 2.2 Workflow (工作流)

**Coze-Studio 结构:**
```
domain/workflow/
├── entity/
│   ├── workflow.go           # Workflow 实体 (ID, Meta, CanvasInfo, DraftMeta, VersionMeta)
│   ├── node_meta.go          # 节点元数据
│   ├── vo/                   # Value Objects (604+ 行 node.go)
│   │   ├── node.go           # 节点定义、字段引用、类型系统
│   │   ├── canvas.go         # 画布信息
│   │   ├── meta.go           # 工作流元数据
│   │   ├── draft.go          # 草稿信息
│   │   └── ...
│   ├── chatflow_role.go      # ChatFlow 角色配置
│   └── workflow_execution.go # 执行记录
├── service/                  # 业务逻辑
├── repository/               # 持久化接口
├── config/                   # 工作流配置
├── variable/                 # 变量管理
└── component_interface.go    # 组件接口定义
```

**关键接口:**
```go
type Service interface {
    // CRUD
    Create, Save, Get, MGet, Delete, Publish, UpdateMeta
    // Schema 验证
    WorkflowSchemaCheck
    // 节点属性查询
    QueryNodeProperties
    // 树形验证
    ValidateTree
    // 引用关系
    GetWorkflowReference
    // 可执行接口
    Executable
    // 作为工具
    AsTool
    // ChatFlow
    ChatFlowRole, Conversation
    // 应用发布
    ReleaseApplicationWorkflows
    // 资源复制
    CopyWorkflowFromAppToLibrary, DuplicateWorkflowsByAppID
}
```

**节点系统 (eino 框架):**
- 基于 `cloudwego/eino/compose` 编排引擎
- 支持 DAG 执行、条件分支、并行节点
- 节点类型: LLM, Code, HTTP, Knowledge Retrieval, Condition, Variable, Input, Output
- 字段引用系统: `Reference { FromNodeKey, FromPath }` 实现节点间数据传递

### 2.3 Knowledge (知识库)

**Coze-Studio 结构:**
```
domain/knowledge/
├── entity/           # 知识库、文档、切片实体
├── processor/        # 文档处理 (解析、切片、Embedding)
├── repository/       # 持久化接口
└── service/          # 业务逻辑
```

**RAG 流程:**
1. 文档上传 → 解析 (支持多格式)
2. 文本切片 (Chunk)
3. Embedding 生成 (dense + sparse hybrid)
4. 向量存储 (ES / OceanBase)
5. 检索: 关键词 + 向量混合搜索
6. 重排序 (Rerank)

**Embedder 接口:**
```go
type Embedder interface {
    embedding.Embedder
    EmbedStringsHybrid(ctx, texts, opts) ([][]float64, []map[int]float64, error)
    Dimensions() int64
    SupportStatus() SupportStatus  // SupportDense | SupportDenseAndSparse
}
```

### 2.4 Plugin (插件系统)

**Coze-Studio 结构:**
```
domain/plugin/
├── entity/           # 插件、工具实体
├── service/          # 插件管理
├── repository/       # 持久化
├── conf/             # 插件配置
├── dto/              # 数据传输对象
├── encrypt/          # 凭证加密
└── internal/         # 内部实现
```

**插件模型:**
- Plugin → 多个 Tool (API 操作)
- 每个 Tool 有 API Schema (OpenAPI 格式)
- 支持版本管理 (PluginVersion, ToolVersion)
- 认证配置 (AuthConfig): API Key, OAuth2 等
- 工具执行: HTTP 调用外部 API

### 2.5 Conversation (对话)

**Coze-Studio 结构:**
```
domain/conversation/
├── conversation/     # 会话管理
├── message/          # 消息管理
└── agentrun/         # Agent 执行记录
```

**对话流程:**
1. 创建会话 (关联 Agent/App)
2. 用户发送消息
3. Agent 执行 (调用 LLM + Tools + Knowledge)
4. 流式返回结果 (SSE)
5. 持久化消息记录

### 2.6 Memory (记忆)

**Coze-Studio 结构:**
```
domain/memory/
├── database/         # 数据库记忆 (变量持久化)
└── variables/        # 变量管理 (会话级/用户级)
```

---

## 3. 基础设施层

### 3.1 核心组件

| 组件 | 用途 | Coze-Studio 实现 |
|------|------|------------------|
| ORM | 数据库访问 | GORM (MySQL/OceanBase) |
| Cache | 缓存 | Redis (cache.Cmdable) |
| IDGenerator | 分布式 ID | 自研 idgen |
| SSE | Server-Sent Events | hertz-contrib/sse |
| Embedding | 向量化 | eino embedding 接口 |
| Storage | 对象存储 | S3 兼容接口 |
| ES | 全文搜索 | Elasticsearch |
| RDB | 关系数据库 | 封装层 |
| LLM | 大模型调用 | eino model 接口 |
| EventBus | 事件总线 | 异步事件处理 |
| DynConf | 动态配置 | 运行时配置更新 |
| Checkpoint | 工作流检查点 | compose.CheckPointStore |

### 3.2 LLM 集成

基于字节跳动 `cloudwego/eino` 框架:
- `schema.Message` 统一消息模型
- `StreamReader[*Message]` 流式输出
- `compose.Graph` DAG 编排
- 支持多模型切换 (ModelInfo 配置)

---

## 4. API 层设计

### 4.1 路由结构

```
backend/api/
├── handler/          # HTTP 处理器
├── router/           # 路由注册
├── middleware/        # 中间件 (认证、限流、日志)
├── model/            # 请求/响应模型
└── model/app/bot_common/  # 共享 Bot 模型
```

### 4.2 流式响应

```go
// SSE Sender 接口
type SSender interface {
    Send(ctx context.Context, s *sse.Stream, event *sse.Event) error
}
```

**流式对话流程:**
1. 客户端发起 POST 请求
2. 服务端设置 SSE 响应头
3. Engine 执行工作流，遇到 LLM 节点时返回 StreamReader
4. 逐 chunk 发送 SSE 事件 (content, thinking, error, complete)
5. 流结束后 finalize (持久化、执行下游节点)

---

## 5. Mindcore 迁移对照

### 5.1 架构差异

| 维度 | Coze-Studio | Mindcore |
|------|-------------|----------|
| 框架 | Hertz (字节) | Kratos (bilibili) |
| ORM | GORM | Ent |
| 分层 | 4层 (API/App/Domain/Infra) | 4层 (service/biz/data/infra) |
| IDL | Thrift/Proto | Proto |
| 前端 | Rush monorepo + React | Vue 3 + Vite |
| 数据库 | MySQL/OceanBase | PostgreSQL |
| 向量搜索 | ES + OceanBase | pgvector |
| 模型框架 | cloudwego/eino | 自研 runtime |

### 5.2 模块映射

```
Coze-Studio                          Mindcore
─────────────────────────────────────────────────────
domain/agent/singleagent      →  biz/agent.go
domain/workflow               →  biz/workflow.go
domain/conversation           →  biz/conversation.go
domain/knowledge              →  biz/knowledge.go
domain/plugin                 →  biz/plugin.go
domain/memory                 →  biz/memory.go
domain/prompt                 →  biz/prompt.go

crossdomain/agent/model       →  biz/agent.go (内联)
crossdomain/workflow          →  biz/workflow.go (内联)

application/singleagent       →  service/ (Kratos service)
application/workflow          →  service/
application/conversation      →  service/

infra/orm                     →  data/ent/
infra/cache                   →  data/ (直接使用)
infra/sse                     →  infra/runtime/stream.go
infra/embedding               →  infra/runtime/ (内嵌)
infra/idgen                   →  data/ (内嵌)
```

### 5.3 Mindcore 简化点

1. **无 CrossDomain 层** — 共享模型直接放在 biz 包内
2. **无 Application 层** — service 层直接调 biz usecase
3. **Ent 替代 GORM** — 类型安全的 ORM
4. **自研 runtime engine** — 轻量级工作流引擎，不依赖 eino
5. **pgvector 替代 ES** — 向量搜索直接用 PostgreSQL 扩展
6. **Resource 统一抽象** — 所有资源类型 (agent, workflow, knowledge, plugin) 统一到 Resource 表

### 5.4 Mindcore Engine 实现

```
infra/runtime/
├── engine.go          # 核心引擎 (DAG 执行, 节点注册, 流式支持)
├── stream.go          # StreamReader (eino schema 封装)
├── nodes_*.go         # 各节点类型实现
└── ...
```

**引擎特点:**
- JSON 定义工作流 (nodes + edges)
- 邻接表 + edge label 实现条件分支
- 循环检测 (visited map)
- 节点执行记录 (NodeExecutionRecord, 异步持久化)
- LLM 节点支持流式执行 (StreamExecute → StreamReader)
- Finalizer 模式: 流结束后执行下游节点 + 持久化

**支持节点类型:**
```go
"start"               → startNode
"llm"                 → llmNode (支持流式)
"knowledge_retrieval" → KnowledgeRetrievalNode
"end"                 → endNode
"condition"           → conditionNode
"http"                → httpNode
"variable_assign"     → variableAssignNode
```

### 5.5 流式架构对比

**Coze-Studio:**
```
Agent.Execute() → AgentEvent { ChatModelAnswer: StreamReader }
    → SSE Handler → hertz-contrib/sse → Client
```

**Mindcore:**
```
Engine.ExecuteStream() → StreamReader { inner: eino StreamReader }
    → ConversationUsecase.SendMessageStreamToChannel() → chan StreamEvent
    → SSE Handler → Client
```

Mindcore 使用 channel 模式桥接 StreamReader 和 SSE handler，支持 `SendMessageStream` (返回 StreamReader) 和 `SendMessageStreamToChannel` (写入 channel) 两种调用方式。

---

## 6. 关键设计模式

### 6.1 Repository 模式
- 每个领域实体定义 Repo 接口
- data 层提供实现 (Ent/GORM)
- biz 层通过依赖注入使用

### 6.2 Version 管理
- Agent/Workflow/Plugin 均支持版本管理
- Draft → Publish 流程
- 版本配置快照 (ConfigJSON)

### 6.3 Resource 统一管理 (Mindcore 特有)
```go
type Resource struct {
    ID, TenantID    int64
    ResourceType    string  // "workflow", "conversation_flow", "knowledge", "prompt", "database", "plugin", "memory"
    RefID           int64   // 关联实体 ID
    Name, Description string
    PublishStatus   int
    Status          int
    OwnerID         int64
}
```
所有资源类型统一到 Resource 表，便于统一列表、搜索、权限管理。

### 6.4 多租户
- 所有实体包含 TenantID
- 查询自动过滤租户
- 租户级资源隔离

---

## 7. 数据流: 完整对话流程

```
1. 前端发送消息 (POST /conversations/{id}/messages)
2. ConversationUsecase.SendMessageStream()
3. 查找关联 Workflow (App.DefaultWorkflowID or Agent.WorkflowID)
4. 获取最新发布版本
5. Engine.RunWorkflowStream()
   a. 解析 Definition JSON
   b. 构建邻接表
   c. 从 start 节点开始执行
   d. 遇到 LLM 节点 → StreamExecute → 返回 StreamReader
   e. 设置 Finalizer (流结束后执行下游节点)
6. StreamReader 逐 chunk 读取
7. 转换为 StreamEvent → channel
8. SSE Handler 读取 channel → 写入 HTTP 响应
9. 流结束后 Finalizer 执行
   a. 持久化 Run 记录
   b. 创建 Assistant Message
   c. 执行下游节点 (end, condition, etc.)
```

---

## 8. 待完善/差异点

| 功能 | Coze-Studio | Mindcore 状态 |
|------|-------------|---------------|
| 多 Agent 模式 | 支持 (BotMode) | 未实现 |
| ChatFlow | 支持 (chatflow_role) | 未实现 |
| 中断恢复 | 完整 Interrupt 机制 | 未实现 |
| 工具预调用 | PreCallTools | 未实现 |
| 数据库节点 | Database node | 未实现 |
| 代码执行节点 | Code sandbox | 未实现 |
| OAuth 插件 | 支持 | 未实现 |
| 向量混合搜索 | Dense + Sparse | 仅关键词搜索 |
| 工作流模板 | 社区模板 | 内置模板 |
| Connector 发布 | 多渠道发布 | 未实现 |

---

## 9. Coze-Studio 工作流节点系统深度解析

### 9.1 节点接口体系

Coze-Studio 定义了 5 种节点执行接口，覆盖流式/非流式输入输出组合:

```go
// 非流式输入 → 非流式输出 (大多数节点)
type InvokableNode interface {
    Invoke(ctx context.Context, input map[string]any) (map[string]any, error)
}

// 非流式输入 → 非流式输出 (带选项，如 LLM、SubWorkflow)
type InvokableNodeWOpt interface {
    Invoke(ctx context.Context, in map[string]any, opts ...NodeOption) (map[string]any, error)
}

// 非流式输入 → 流式输出 (如 LLM 节点)
type StreamableNodeWOpt interface {
    Stream(ctx context.Context, in map[string]any, opts ...NodeOption) (*schema.StreamReader[map[string]any], error)
}

// 流式输入 → 非流式输出 (如 VariableAggregator)
type CollectableNode interface {
    Collect(ctx context.Context, in *schema.StreamReader[map[string]any]) (map[string]any, error)
}

// 流式输入 → 流式输出 (透传节点)
type TransformableNode interface {
    Transform(ctx context.Context, in *schema.StreamReader[map[string]any]) (*schema.StreamReader[map[string]any], error)
}
```

### 9.2 节点注册与适配

```go
// 节点适配器: 前端 Node → 后端 NodeSchema
type NodeAdaptor interface {
    Adapt(ctx context.Context, n *vo.Node, opts ...AdaptOption) (*schema.NodeSchema, error)
}

// 分支适配器: 条件分支端口校验
type BranchAdaptor interface {
    ExpectPorts(ctx context.Context, n *vo.Node) []string
}

// 全局注册表
var nodeAdaptors   = map[entity.NodeType]func() NodeAdaptor{}
var branchAdaptors = map[entity.NodeType]func() BranchAdaptor{}
```

每个节点类型在 init() 中注册自己的 Adaptor。

### 9.3 节点类型清单

| 节点类型 | 目录 | 接口 | 说明 |
|---------|------|------|------|
| LLM | `nodes/llm/` | InvokableNodeWOpt + StreamableNodeWOpt | 大模型调用，支持流式 |
| Code | `nodes/code/` | InvokableNode | 代码沙箱执行 |
| HTTP | `nodes/httprequester/` | InvokableNode | HTTP 请求 |
| Plugin | `nodes/plugin/` | InvokableNodeWOpt | 插件工具调用 |
| Knowledge | `nodes/knowledge/` | InvokableNode | 知识库检索 |
| SubWorkflow | `nodes/subworkflow/` | InvokableNodeWOpt | 子工作流调用 |
| Condition | `nodes/selector/` | InvokableNode | 条件分支 |
| Loop | `nodes/loop/` | InvokableNode | 循环节点 |
| Batch | `nodes/batch/` | InvokableNode | 批量处理 |
| Variable | `nodes/variableassigner/` | InvokableNode | 变量赋值 |
| VariableAggregator | `nodes/variableaggregator/` | TransformableNode | 变量聚合 |
| Entry/Exit | `nodes/entry/`, `nodes/exit/` | InvokableNode | 工作流入口/出口 |
| IntentDetector | `nodes/intentdetector/` | InvokableNode | 意图识别 |
| TextProcessor | `nodes/textprocessor/` | InvokableNode | 文本处理 |
| QA | `nodes/qa/` | InvokableNode | 问答节点 |
| Database | `nodes/database/` | InvokableNode | 数据库操作 |
| JSON | `nodes/json/` | InvokableNode | JSON 处理 |

### 9.4 执行上下文 (execute.Context)

```go
type Context struct {
    RootCtx                    // 根工作流信息
    *SubWorkflowCtx            // 子工作流信息
    *NodeCtx                   // 当前节点信息
    *BatchInfo                 // 批量执行信息
    TokenCollector *TokenCollector  // Token 用量收集 (树形结构)
    StartTime      int64
    CheckPointID   string      // 检查点 ID (用于中断恢复)
    AppVarStore    *AppVariables   // 应用级变量存储
    executed       *atomic.Int64   // 已执行节点计数
}

type RootCtx struct {
    RootWorkflowBasic *entity.WorkflowBasic
    RootExecuteID     int64
    ResumeEvent       *entity.InterruptEvent  // 中断恢复事件
    ExeCfg            workflowModel.ExecuteConfig
}

type NodeCtx struct {
    NodeKey       vo.NodeKey
    NodeExecuteID int64
    NodeName      string
    NodeType      entity.NodeType
    NodePath      []string              // 节点路径 (支持嵌套)
    TerminatePlan *vo.TerminatePlan
    ResumingEvent *entity.InterruptEvent
    CurrentRetryCount int
}
```

**关键特性:**
- **层级上下文**: Root → SubWorkflow → Node，通过 context.WithValue 传递
- **检查点机制**: CheckPointID 支持中断恢复，格式 `workflowID_subExeID_nodeKey_index`
- **Token 收集**: 树形 TokenCollector，父子关系追踪跨节点/子工作流的 token 消耗
- **应用变量**: AppVarStore 跨节点共享变量 (sync.RWMutex 保护)

### 9.5 检查点与中断恢复

```go
type ExeContextStore interface {
    GetNodeCtx(key vo.NodeKey) (*Context, bool, error)
    SetNodeCtx(key vo.NodeKey, value *Context) error
    GetWorkflowCtx() (*Context, bool, error)
    SetWorkflowCtx(value *Context) error
}
```

**恢复流程:**
1. 从 CheckPointStore 加载存储的 Context
2. `restoreWorkflowCtx` — 恢复工作流级上下文
3. `restoreNodeCtx` — 恢复节点级上下文，设置 ResumingEvent
4. 从断点继续执行

---

## 10. Coze-Studio Application 层编排

### 10.1 SingleAgent Application

```go
type SingleAgentApplicationService struct {
    appContext     *ServiceComponents     // 共享组件 (TosClient, EventBus, IDGen, ...)
    DomainSVC      singleagent.SingleAgent
    ShortcutCmdSvc shortcutCmd.ShortcutCmd
}
```

**职责:**
- Agent CRUD 编排 (校验权限 → 更新领域 → 发布事件)
- 数据库绑定/解绑 (跨域调用 crossdatabase)
- 发布历史管理 (Connector 维度)
- 快捷命令关联
- 显示信息管理

### 10.2 Conversation Application (Agent Run)

```go
func (c *ConversationApplicationService) Run(ctx, sseSender, ar *AgentRunRequest) error {
    // 1. 校验 Agent
    agentInfo := c.checkAgent(ctx, ar)
    // 2. 校验/创建会话
    conversationData := c.checkConversation(ctx, ar, userID)
    // 3. 处理消息重发 (RegenMessageID)
    // 4. 处理快捷命令
    // 5. 构建 AgentRunMeta
    arr := c.buildAgentRunRequest(ctx, ar, userID, spaceID, conversationData, shortcutCMD)
    // 6. 调用领域服务执行
    streamer := c.AgentRunDomainSVC.AgentRun(ctx, arr)
    // 7. 拉取流式结果 → SSE
    c.pullStream(ctx, sseSender, streamer, ar)
}
```

**SSE 事件类型:**
```go
const (
    RunEventCreated      // 执行开始
    RunEventInProgress   // 执行中
    RunEventAck          // 消息确认 (返回用户消息 echo)
    RunEventMessageDelta // 消息增量
    RunEventMessageCompleted // 消息完成
    RunEventCompleted    // 执行完成
    RunEventStreamDone   // 流结束
    RunEventError        // 错误
)
```

**消息类型:**
- `MessageTypeAck` — 用户消息确认
- `MessageTypeAnswer` — AI 回复
- `MessageTypeKnowledge` — 知识库召回结果
- `MessageTypeVerbose` — 详细信息 (工具调用等)

### 10.3 多模态输入处理

```go
// 支持的内容类型
ContentTypeText, ContentTypeImage, ContentTypeFile,
ContentTypeMix, ContentTypeVideo, ContentTypeAudio
```

Application 层负责:
1. 解析混合内容 (MixContentModel)
2. URI → URL 转换 (ImageX 资源服务)
3. 构建 InputMetaData 数组传给领域服务

---

## 11. Mindcore Runtime 深度解析

### 11.1 Definition 结构

```go
type Definition struct {
    Nodes []NodeConfig `json:"nodes"`
    Edges []EdgeConfig `json:"edges"`
}

type NodeConfig struct {
    ID   string         `json:"id"`
    Type string         `json:"type"`
    Data map[string]any `json:"data"`
    // Data 结构因节点类型而异:
    // LLMNodeData, KnowledgeRetrievalNodeData, ConditionNodeData, ...
}

type EdgeConfig struct {
    Source string `json:"source"`
    Target string `json:"target"`
    Label  string `json:"label"` // 条件分支标签
}
```

### 11.2 RunContext (运行时上下文)

```go
type RunContext struct {
    WorkflowID int64
    RunID      int64
    Inputs     map[string]any      // 工作流输入
    Variables  map[string]any      // 运行时变量 (节点间传递)
}

// 变量操作
func (rc *RunContext) SetVar(key string, value any)
func (rc *RunContext) GetVar(key string) any
func (rc *RunContext) GetVarString(key string) string
func (rc *RunContext) RenderTemplate(tpl string) (string, error) // {{variable}} 模板渲染
```

### 11.3 LLM Provider

```go
type LLMProvider struct {
    config *LLMConfig  // Endpoint, APIKey, DefaultModel
}

// 基于 eino-ext/openai 实现
func (p *LLMProvider) GetChatModel(ctx, modelRef) (model.BaseChatModel, error)
    → openai.NewChatModel(ctx, &openai.ChatModelConfig{
        APIKey, BaseURL, Model, Temperature: 0.7, HTTPClient: 180s timeout
    })
```

**消息构建:**
```go
func BuildMessages(systemPrompt, userPrompt string) []*schema.Message
    → [System message] + [User message]
```

### 11.4 节点实现细节

**Start 节点:**
- 支持变量映射 (StartNodeData.Variables)
- 无映射时复制全部 inputs 到 variables

**LLM 节点:**
- 模板渲染: `{{variable}}` 替换为 RunContext 中的变量值
- 支持 Generate (同步) 和 Stream (流式) 两种模式
- 输出写入 OutputVariable

**Knowledge Retrieval 节点:**
- 从 QueryVariable 获取查询文本
- 调用 ChunkSearcher.SearchByKeyword
- 拼接检索结果为 contextText
- 写入 OutputVariable

**Condition 节点:**
- 支持多条件分支
- 返回 NextNode 标签匹配 edge label

**HTTP 节点:**
- 发起外部 HTTP 请求
- 支持模板化 URL/Header/Body

**Variable Assign 节点:**
- 将值赋给指定变量

### 11.5 StreamReader 与 Finalizer

```go
type StreamReader struct {
    inner      *schema.StreamReader[*Message]
    contentBuf strings.Builder           // 累积内容
    finalizer  func(ctx, content, streamErr) (string, error)
}

// Recv() → StreamEvent { Type: "content"|"thinking"|"error"|"complete" }
// 支持 ReasoningContent (thinking) 和 Content 分离

// Finalizer 在流消费完毕后执行:
// 1. 持久化 LLM 输出到变量
// 2. 记录节点执行
// 3. 执行下游节点 (executeStreamRemainder)
// 4. 返回最终 outputJSON
```

**关键限制:** 只支持一个 LLM 节点流式执行 (多个流式 LLM 节点会报错)。

---

## 12. Coze-Studio 工作流内部引擎

### 12.1 与 Mindcore 的核心差异

Coze-Studio 使用 `cloudwego/eino/compose` 构建 DAG 执行图:

```go
// eino compose 模式
graph := compose.NewGraph[map[string]any, map[string]any]()
graph.AddNode("llm_1", llmNodeInvoker)
graph.AddNode("condition_1", conditionNodeInvoker)
graph.AddEdge("start", "llm_1")
graph.AddEdge("llm_1", "condition_1")
// ...
runnable, _ := graph.Compile(ctx)
result, _ := runnable.Invoke(ctx, input)
```

**eino 框架特性:**
- 类型安全的 DAG 编排
- 内置 CheckPoint 恢复
- 支持并行分支 (Parallel)
- Stream/Invoke/Collect/Transform 四种执行模式
- 自动处理节点间数据映射 (FieldPath 引用)

**Mindcore 自研引擎:**
- 简单邻接表遍历
- 手动循环检测
- 单 LLM 流式节点限制
- 无并行分支支持
- 无检查点恢复

### 12.2 执行流程对比

**Coze-Studio:**
```
前端 Schema → NodeAdaptor.Adapt() → NodeSchema
    → compose.Graph.Compile() → DAG
    → Graph.Invoke/Stream() → 结果
    (eino 内置节点调度、数据传递、错误处理)
```

**Mindcore:**
```
Definition JSON → json.Unmarshal → Definition
    → 遍历 Nodes, createNode() → Node 实例
    → 从 start 开始, node.Execute() → NodeResult
    → edge 查找下一节点 → 继续执行
    (手动调度, 手动变量传递)
```

---

## 13. 数据库设计 (Mindcore Ent Schema)

### 13.1 核心实体关系

```
Tenant
  ├── Agent (1:N)
  │     ├── AgentVersion (1:N)
  │     └── Agent → Workflow (N:1, optional)
  ├── Workflow (1:N)
  │     └── WorkflowVersion (1:N)
  ├── Knowledge (1:N)
  │     ├── KnowledgeDocument (1:N)
  │     │     └── Chunk (1:N)
  │     └── DocumentReview (1:1)
  ├── Plugin (1:N)
  │     ├── PluginVersion (1:N)
  │     ├── Tool (1:N)
  │     │     └── ToolVersion (1:N)
  │     └── Plugin → Resource (1:1)
  ├── Conversation (1:N)
  │     └── Message (1:N)
  ├── Resource (统一资源表)
  │     └── RefID → Agent|Workflow|Knowledge|Plugin
  ├── Run (执行记录, 1:N)
  │     └── NodeExecution (1:N)
  └── App (应用, 1:N)
        └── App → DefaultWorkflowID (N:1)
```

### 13.2 Resource 统一表设计

```sql
CREATE TABLE resources (
    id           BIGINT PRIMARY KEY,
    tenant_id    BIGINT NOT NULL,
    resource_type VARCHAR(32) NOT NULL,  -- 'workflow','conversation_flow','knowledge','prompt','database','plugin','memory'
    ref_id       BIGINT NOT NULL,        -- 关联实体 ID
    name         VARCHAR(255),
    description  TEXT,
    icon_uri     VARCHAR(512),
    publish_status INT DEFAULT 0,        -- 0=draft, 1=published
    status       INT DEFAULT 1,          -- 0=deleted, 1=active
    owner_id     BIGINT,
    created_at   TIMESTAMP,
    updated_at   TIMESTAMP
);
CREATE INDEX idx_resources_type_tenant ON resources(resource_type, tenant_id);
CREATE INDEX idx_resources_ref ON resources(resource_type, ref_id);
```

### 13.3 Agent + Version 表

```sql
CREATE TABLE agents (
    id               BIGINT PRIMARY KEY,
    tenant_id        BIGINT NOT NULL,
    project_id       BIGINT,
    app_id           BIGINT,
    name             VARCHAR(255),
    description      TEXT,
    system_prompt    TEXT,
    model            VARCHAR(128),
    tools_config     JSONB,
    plugin_config    JSONB,
    database_config  JSONB,
    knowledge_config JSONB,
    workflow_id      BIGINT,
    status           INT DEFAULT 1,
    created_at       TIMESTAMP,
    updated_at       TIMESTAMP
);

CREATE TABLE agent_versions (
    id             BIGINT PRIMARY KEY,
    tenant_id      BIGINT NOT NULL,
    agent_id       BIGINT NOT NULL,
    version_number INT NOT NULL,
    config_json    JSONB,        -- 完整配置快照
    change_log     TEXT,
    published_by   BIGINT,
    published_at   TIMESTAMP,
    status         INT DEFAULT 1, -- 1=草稿, 2=已发布, 3=已下线
    created_at     TIMESTAMP,
    updated_at     TIMESTAMP
);
```

### 13.4 Run + NodeExecution 表

```sql
CREATE TABLE runs (
    id               BIGINT PRIMARY KEY,
    conversation_id  BIGINT,
    workflow_id      BIGINT,
    workflow_version INT,
    trigger_source   VARCHAR(64),  -- 'api','conversation','test'
    input_json       TEXT,
    output_json      TEXT,
    status           INT,          -- 1=running, 2=succeeded, 3=failed, 4=cancelled
    error_message    TEXT,
    started_at       TIMESTAMP,
    ended_at         TIMESTAMP,
    created_at       TIMESTAMP
);

CREATE TABLE node_executions (
    id             BIGINT PRIMARY KEY,
    run_id         BIGINT NOT NULL,
    node_id        VARCHAR(128),
    node_type      VARCHAR(64),
    input_json     TEXT,
    output_json    TEXT,
    status         INT,
    error_message  TEXT,
    duration_ms    BIGINT,
    started_at     TIMESTAMP,
    ended_at       TIMESTAMP
);
```

---

## 14. 前端架构对比

### 14.1 Coze-Studio Frontend

```
frontend/
├── apps/coze-studio/          # 主应用 (React + Rush)
├── packages/                  # 共享包
├── infra/                     # 前端基础设施
└── config/                    # 构建配置
```

**技术栈:** React, TypeScript, Rush monorepo

### 14.2 Mindcore Frontend

```
web/src/
├── views/mindcore/            # 主页面
│   ├── library/               # 资源库 (Agent, Workflow, Knowledge, Plugin)
│   ├── conversation/          # 对话界面
│   └── shared/                # 共享类型
├── components/                # 通用组件
│   ├── ai-elements/           # AI 相关组件 (PromptInput, etc.)
│   └── ui/                    # UI 组件库
└── api/                       # API 层
```

**技术栈:** Vue 3, TypeScript, Vite, Pinia

### 14.3 前端资源管理

Mindcore 使用统一的 Resource 表驱动前端资源列表:
```typescript
// web/src/views/mindcore/shared/types/resource.ts
interface Resource {
    id: number
    resourceType: 'workflow' | 'conversation_flow' | 'knowledge' | 'prompt' | 'database' | 'plugin' | 'memory'
    refId: number
    name: string
    description: string
    publishStatus: number
    status: number
}
```

---

## 15. 关键迁移决策记录

### 15.1 为什么自研 Engine 而非复用 eino

1. **依赖简化** — eino 是字节内部框架，外部版本功能受限
2. **可控性** — 自研引擎完全掌控执行逻辑
3. **轻量化** — 当前场景不需要 eino 的复杂 DAG 编排
4. **渐进式** — 先实现核心功能，后续按需增强

### 15.2 为什么用 Ent 替代 GORM

1. **类型安全** — Ent 生成类型安全的查询代码
2. **Schema 驱动** — 代码即 Schema，变更可追踪
3. **Graph 查询** — 天然支持关联查询
4. **Kratos 生态** — 与 Kratos 框架集成更好

### 15.3 为什么 PostgreSQL + pgvector

1. **统一栈** — 减少外部依赖 (不需要 ES)
2. **pgvector** — 原生向量搜索支持
3. **JSONB** — 灵活的配置存储
4. **成本** — 单数据库运维成本低

### 15.4 为什么 Channel 模式桥接 SSE

```go
// 方式一: 直接返回 StreamReader (Mindcore 支持)
runID, streamReader, _ := engine.RunWorkflowStream(...)
// 调用方自行消费 streamReader

// 方式二: Channel 桥接 (SSE Handler 使用)
eventCh := make(chan StreamEvent)
go conversationUsecase.SendMessageStreamToChannel(ctx, convID, content, contentType, eventCh)
for event := range eventCh {
    sseSender.Send(event)
}
```

Channel 模式解耦了 Engine 和 HTTP 层，便于:
- 统一错误处理
- 超时控制
- 多消费者复用

---

## 16. 下一步优化方向

### 16.1 短期 (P0)
- [ ] 向量搜索 (pgvector Embedding)
- [ ] 代码执行节点 (Code sandbox)
- [ ] 工具调用节点 (Plugin node in workflow)

### 16.2 中期 (P1)
- [ ] 中断恢复机制 (Checkpoint)
- [ ] 多 Agent 模式
- [ ] ChatFlow (对话式工作流)
- [ ] 并行分支支持

### 16.3 长期 (P2)
- [ ] 子工作流嵌套
- [ ] 批量处理节点
- [ ] 工作流模板市场
- [ ] Connector 多渠道发布
- [ ] OAuth 插件认证

---

## 17. Coze-Studio Callback/Event 系统深度解析

### 17.1 eino Callback 机制

Coze-Studio 利用 eino 的 Callback 系统拦截工作流执行生命周期:

```go
// 三层 Handler
WorkflowHandler  → 工作流级 (OnStart, OnEnd, OnError, OnStartWithStreamInput, OnEndWithStreamOutput)
NodeHandler      → 节点级 (同上)
ToolHandler      → 工具级 (OnStart, OnEnd, OnEndWithStreamOutput, OnError)
```

**事件类型 (EventType):**
```go
WorkflowStart, WorkflowSuccess, WorkflowFailed, WorkflowCancel
WorkflowInterrupt, WorkflowResume
NodeStart, NodeEnd, NodeEndStreaming, NodeError
NodeStreamingInput, NodeStreamingOutput
FunctionCall, ToolResponse, ToolStreamingResponse, ToolError
```

### 17.2 Event 结构

```go
type Event struct {
    Type    EventType
    *Context                      // 嵌入执行上下文
    Duration time.Duration
    Input    map[string]any
    Output   map[string]any
    Answer    string              // 增量输出 (output_emitter/exit 节点)
    StreamEnd bool               // 流结束标记
    RawOutput *string
    Err   error
    Token *TokenInfo              // Token 用量
    InterruptEvents []*entity.InterruptEvent  // 中断事件
    functionCall *FunctionCallInfo
    toolResponse *entity.ToolResponseInfo
}
```

### 17.3 流式输出处理 (增量 vs 非增量)

```go
// 增量输出 (IncrementalOutput=true): LLM 等流式节点
// 逐 chunk 发送 NodeStreamingOutput 事件
// 使用两 chunk 延迟策略确保 StreamEnd 标记正确
func (n *NodeHandler) incrementalEndProcessor(...)

// 非增量输出 (IncrementalOutput=false): 普通节点
// 收集全部 chunk 后一次性发送 NodeEndStreaming 事件
func (n *NodeHandler) nonIncrementalEndProcessor(...)
```

**关键设计:** 增量模式使用 "secondPreviousEvent" 延迟发送策略 — 倒数第二个 chunk 延迟发送，确保最后一个 chunk 可以正确设置 StreamEnd 标记。

### 17.4 StreamContainer (多流合并)

```go
type StreamContainer struct {
    sw         *schema.StreamWriter[*entity.Message]
    subStreams chan *schema.StreamReader[*entity.Message]
    wg         sync.WaitGroup
}
```

支持多个子流 (如并行分支) 合并到一个输出流。

### 17.5 中断恢复流程

```
1. 节点执行触发中断 (compose.InterruptRerunError)
2. NodeHandler.OnError → 检测到中断
3. 将当前 Context 存入 ExeContextStore (CheckPoint)
4. 发送 WorkflowInterrupt 事件 (带 InterruptEvents)
5. 外部处理中断 (如等待用户输入)
6. 恢复时: restoreWorkflowCtx → restoreNodeCtx
7. 从断点节点继续执行
```

**中断事件提取 (递归):**
```go
func extractInterruptEvents(interruptInfo *compose.InterruptInfo, prefixes ...string)
    → 支持嵌套中断 (NestedInterruptInfo)
    → 支持子工作流中断 (SubWorkflowInterruptInfo)
    → 构建完整 NodePath 用于恢复定位
```

### 17.6 Token 收集器 (树形结构)

```go
type TokenCollector struct {
    Parent   *TokenCollector
    key      string
    usage    *Usage
    children []*TokenCollector
}

// 树形结构追踪:
// wf_100 (根工作流)
//   ├── llm.start_1.LLM_1 (LLM 节点)
//   └── sub_wf_200 (子工作流)
//       └── llm.start_2.LLM_2 (子工作流 LLM 节点)
```

每个使用 ChatModel 的节点创建子 TokenCollector，最终汇总到根节点。

---

## 18. Mindcore 额外模块

### 18.1 Prompt 模块

```go
type Prompt struct {
    ID, TenantID, OwnerID int64
    Name, Content         string
    VariablesJSON         string    // 变量定义 JSON
    Status                int
}
```

**特性:**
- 支持变量模板 (VariablesJSON)
- 统一 Resource 管理 (resourceType="prompt")
- CRUD + 版本管理

### 18.2 Memory 模块

```go
type MemoryVariable struct {
    ID, TenantID, ProjectID, AgentID int64
    VariableName, VariableType       string
    ContentJSON                      string    // 变量值 JSON
}
```

**特性:**
- Agent/Project 级变量存储
- 统一 Resource 管理 (resourceType="memory")
- 支持变量类型 (object, string, number, etc.)

### 18.3 Database 模块 (Mindcore 特有)

```go
type Database struct {
    ID, TenantID       int64
    Name, Type         string    // Type: "internal" | "external"
    Host, Port, Username, Password, Database string
    TableDesc, IconURI string
    FieldList          []*DatabaseField
    Records            []*DatabaseRecord
    RWMode             int       // 1=read-write, 2=read-only
    PromptDisabled     bool
    Status             int
}
```

**特性:**
- 内部/外部数据库支持
- 字段定义 (FieldList) + 数据记录 (Records)
- 统一 Resource 管理 (resourceType="database")
- 可绑定到 Agent (Agent.DatabaseConfig)

### 18.4 Resource 统一管理深度解析

**ResourceUsecase 职责:**
```go
type ResourceUsecase struct {
    resourceRepo  ResourceRepo
    workflowRepo  WorkflowRepo
    knowledgeRepo KnowledgeRepo
    promptRepo    PromptRepo
    databaseRepo  DatabaseRepo
    pluginRepo    PluginRepo
    memoryRepo    MemoryVariableRepo
}
```

**CRUD 级联操作:**
- `CreateResource` → 根据 ResourceType 创建底层实体 (prompt/database/plugin/conversation_flow/memory)
- `UpdateResource` → 同步更新底层实体
- `DeleteResource` → 级联删除底层实体
- `CopyResource` → 深拷贝资源 + 底层实体 + 关联数据 (如 Plugin 的 Tools)

**支持的 ResourceType:**
| 类型 | 底层实体 | 特殊处理 |
|------|----------|----------|
| workflow | Workflow | 直接 RefID |
| conversation_flow | Workflow (FlowMode=chatflow) | 默认 start→LLM→end 模板 |
| knowledge | Knowledge | 仅拷贝元数据 |
| prompt | Prompt | 自动创建底层实体 |
| database | Database | 默认 internal 类型 |
| plugin | Plugin + Tools | 深拷贝含 Tools |
| memory | MemoryVariable | 解析 ExtraJSON 元数据 |

**默认对话流模板:**
```json
{
  "nodes": [
    {"id": "start_1", "type": "start", "data": {"variables": [{"name": "query", "source": "query"}]}},
    {"id": "llm_1", "type": "llm", "data": {"user_prompt_template": "{{.query}}", "output_variable": "answer"}},
    {"id": "end_1", "type": "end", "data": {"output_variable": "answer"}}
  ],
  "edges": [{"source": "start_1", "target": "llm_1"}, {"source": "llm_1", "target": "end_1"}]
}
```

---

## 19. Coze-Studio Agent Run 跨域流程

### 19.1 AgentRun 接口

```go
type AgentRun interface {
    Delete(ctx, runID []int64) error
    List(ctx, ListMeta *ListRunRecordMeta) ([]*RunRecordMeta, error)
    Create(ctx, runRecord *AgentRunMeta) (*RunRecordMeta, error)
}
```

### 19.2 AgentRunMeta 结构

```go
type AgentRunMeta struct {
    ConversationID   int64
    AgentID          int64
    Content          []*InputMetaData    // 多模态输入
    DisplayContent   string
    SpaceID          int64
    UserID           string
    CozeUID          int64
    SectionID        int64
    PreRetrieveTools []*Tool             // 快捷命令预调用工具
    IsDraft          bool
    ConnectorID      int64
    ContentType      ContentType         // text, mix, image, file, video, audio
    Ext              map[string]string
}
```

### 19.3 完整 Agent Run 流程

```
1. ConversationApplicationService.Run()
2. checkAgent() → 获取 Agent 信息
3. checkConversation() → 校验/创建会话
4. 处理 RegenMessageID (消息重发)
5. 处理快捷命令 (ShortcutCmd)
6. buildAgentRunRequest() → 构建 AgentRunMeta
7. AgentRunDomainSVC.AgentRun() → 领域执行
8. pullStream() → 消费 StreamReader → SSE
```

### 19.4 SSE 事件构建

```go
// 消息类型映射
MessageTypeAck      → 用户消息确认
MessageTypeAnswer   → AI 回复
MessageTypeKnowledge → 知识库召回 (转为 MessageTypeVerbose)

// 流式响应结构
type RunStreamResponse struct {
    ConversationID string
    IsFinish       *bool
    Message        *ChatMessage
    Index          int32
    SeqID          int32
}

type ChatMessage struct {
    Role, ContentType, MessageID, SectionID string
    ContentTime                             int64
    ExtraInfo                               *ExtraInfo    // token, plugin, workflow 信息
    ReplyID, Status, Type, Content          string
    ReasoningContent                        *string
    RequiredAction                          *RequiredAction
    SenderID                                *string
}
```

### 19.5 ExtraInfo (执行元数据)

```go
type ExtraInfo struct {
    InputTokens, OutputTokens, Token  string
    PluginStatus, TimeCost            string
    WorkflowTokens, BotState          string
    PluginRequest, ToolName, Plugin   string
    MockHitInfo, MessageTitle         string
    StreamPluginRunning               string
    ExecuteDisplayName, TaskType      string
    ReferFormat                       string
}
```

---

## 20. Mindcore 运行时节点实现细节

### 20.1 Condition 节点

```go
type conditionNode struct {
    config NodeConfig
}

// 支持多条件分支
// 返回 NextNode 标签 → 匹配 edge label → 路由到对应分支
type ConditionNodeData struct {
    Conditions []ConditionRule `json:"conditions"`
}

type ConditionRule struct {
    Variable   string `json:"variable"`
    Operator   string `json:"operator"`   // eq, neq, gt, lt, contains, etc.
    Value      string `json:"value"`
    BranchName string `json:"branch_name"` // 对应 edge label
}
```

### 20.2 HTTP 节点

```go
type httpNode struct {
    config NodeConfig
}

type HTTPNodeData struct {
    URL     string            `json:"url"`
    Method  string            `json:"method"`   // GET, POST, PUT, DELETE
    Headers map[string]string `json:"headers"`
    Body    string            `json:"body"`     // 支持模板 {{variable}}
    Timeout int               `json:"timeout"`
}
```

### 20.3 Variable Assign 节点

```go
type variableAssignNode struct {
    config NodeConfig
}

type VariableAssignNodeData struct {
    Assignments []Assignment `json:"assignments"`
}

type Assignment struct {
    Variable string `json:"variable"`
    Value    string `json:"value"`    // 支持模板 {{variable}}
}
```

### 20.4 Node 接口统一

```go
type Node interface {
    Type() string
    Execute(ctx context.Context, runCtx *RunContext) (*NodeResult, error)
}

type NodeResult struct {
    Output    map[string]any
    NextNode  string    // 条件分支返回的目标标签
}
```

---

## 21. Coze-Studio vs Mindcore 完整对照表

### 21.1 工作流引擎对比

| 特性 | Coze-Studio (eino) | Mindcore (自研) |
|------|-------------------|-----------------|
| DAG 编排 | compose.Graph (类型安全) | 邻接表遍历 |
| 并行分支 | 支持 (Parallel) | 不支持 |
| 流式节点 | 多节点支持 | 单 LLM 节点限制 |
| 检查点恢复 | compose.CheckPointStore | 不支持 |
| 节点回调 | 完整 Callback 系统 | 简单记录 |
| Token 收集 | 树形 TokenCollector | 无 |
| 中断恢复 | 完整 Interrupt 机制 | 不支持 |
| 子工作流 | 支持 (嵌套) | 不支持 |
| 批量处理 | Batch 节点 | 不支持 |
| 循环 | Loop 节点 | 不支持 (仅循环检测) |
| 工具调用 | Plugin/Function 节点 | 不支持 |
| 代码执行 | Code sandbox 节点 | 不支持 |
| 数据库操作 | Database 节点 | 不支持 |
| 意图识别 | IntentDetector 节点 | 不支持 |

### 21.2 消息/对话对比

| 特性 | Coze-Studio | Mindcore |
|------|-------------|----------|
| 消息类型 | Ack, Answer, Knowledge, Verbose | user, assistant |
| 多模态输入 | text, image, file, video, audio, mix | text only |
| 消息重发 | RegenMessageID | 不支持 |
| 快捷命令 | ShortcutCmd + 预调用工具 | 不支持 |
| 消息排序 | SectionID + SeqID + Index | 简单时间排序 |
| 会话管理 | Scene + Connector 维度 | 简单 App/Agent 关联 |
| 推荐回复 | SuggestReply | 不支持 |

### 21.3 Agent 对比

| 特性 | Coze-Studio | Mindcore |
|------|-------------|----------|
| Agent 模式 | SingleMode, MultiMode | SingleMode only |
| 变量系统 | VariablesMeta (会话/用户级) | 无 |
| Onboarding | 开场白 + 推荐问题 | 无 |
| 跳转配置 | JumpConfig | 无 |
| 背景图 | BackgroundImageInfoList | 无 |
| 布局 | LayoutInfo | 无 |
| 快捷命令 | ShortcutCommand | 无 |
| 数据库绑定 | Database (PromptDisabled) | DatabaseConfig |
| 工具预调用 | PreCallTools | 无 |

### 21.4 Plugin 对比

| 特性 | Coze-Studio | Mindcore |
|------|-------------|----------|
| 插件来源 | 自定义, 官方, OAuth | 自定义 |
| API Schema | OpenAPI 3.0 | 自定义 JSON |
| 认证 | API Key, OAuth2 | AuthConfigJSON |
| 凭证加密 | encrypt 包 | 无 |
| 版本管理 | PluginVersion + ToolVersion | 支持 |
| 工具执行 | HTTP 调用 + 沙箱 | 未实现 |
| 插件市场 | marketplace | 无 |

---

## 22. 关键代码路径速查

### 22.1 Coze-Studio 关键文件

```
# Agent 执行入口
backend/crossdomain/agentrun/contract.go
backend/application/conversation/agent_run.go

# 工作流引擎
backend/domain/workflow/internal/execute/callback.go     # Callback Handler
backend/domain/workflow/internal/execute/context.go      # 执行上下文
backend/domain/workflow/internal/execute/event.go        # 事件定义
backend/domain/workflow/internal/execute/stream_container.go  # 流合并

# 节点系统
backend/domain/workflow/internal/nodes/node.go           # 节点接口
backend/domain/workflow/internal/nodes/llm/llm.go        # LLM 节点
backend/domain/workflow/internal/nodes/knowledge/         # 知识库节点
backend/domain/workflow/internal/nodes/plugin/            # 插件节点
backend/domain/workflow/internal/nodes/subworkflow/       # 子工作流节点

# 领域模型
backend/crossdomain/agent/model/single_agent.go          # Agent 核心模型
backend/domain/workflow/entity/workflow.go               # Workflow 实体
backend/domain/workflow/entity/vo/node.go                # 节点值对象 (604行)
```

### 22.2 Mindcore 关键文件

```
# 业务逻辑
app/mindcore/internal/biz/agent.go
app/mindcore/internal/biz/workflow.go
app/mindcore/internal/biz/conversation.go
app/mindcore/internal/biz/knowledge.go
app/mindcore/internal/biz/plugin.go
app/mindcore/internal/biz/resource.go
app/mindcore/internal/biz/prompt.go
app/mindcore/internal/biz/memory.go
app/mindcore/internal/biz/run.go

# 工作流引擎
app/mindcore/internal/infra/runtime/engine.go            # 核心引擎
app/mindcore/internal/infra/runtime/stream.go            # StreamReader
app/mindcore/internal/infra/runtime/llm.go               # LLM Provider
app/mindcore/internal/infra/runtime/nodes.go             # 节点实现 (start, llm, end)
app/mindcore/internal/infra/runtime/nodes_knowledge.go   # 知识库节点
app/mindcore/internal/infra/runtime/nodes_condition.go   # 条件节点
app/mindcore/internal/infra/runtime/nodes_http.go        # HTTP 节点
app/mindcore/internal/infra/runtime/nodes_variable.go    # 变量节点
app/mindcore/internal/infra/runtime/context.go           # RunContext
app/mindcore/internal/infra/runtime/definition.go        # Definition 结构

# 数据层
app/mindcore/internal/data/ent/                          # Ent schema (所有实体)
```

---

## 23. Coze-Studio Knowledge/RAG 管线深度解析

### 23.1 RAG Retrieval Chain (eino compose.Chain)

Coze-Studio 的知识库检索使用 eino `compose.Chain` 构建 DAG 管线：

```
Retrieve() 入口
    │
    ▼
queryRewriteNode (可选, LLM 改写多轮查询)
    │
    ▼
┌─────── Parallel ───────┐───────┐───────┐
│  vectorRetrieveNode    │       │       │
│  (向量检索)             │       │       │
│                        │       │       │
│  esRetrieveNode        │       │       │
│  (全文检索)             │       │       │
│                        │       │       │
│  nl2SqlRetrieveNode    │       │       │
│  (NL2SQL 表格检索)      │       │       │
│                        │       │       │
│  passRequestContext    │       │       │
│  (透传上下文)           │       │       │
└────────────────────────┘───────┘───────┘
    │
    ▼
reRankNode (多路召回结果合并 + Rerank)
    │
    ▼
packResults (组装 RetrieveSlice 响应)
```

### 23.2 三路召回策略

```go
// SearchType 控制使用哪些召回通道
switch retrieveCtx.Strategy.SearchType {
case SearchTypeSemantic:    // 仅向量
    retrieveResultArr = append(retrieveResultArr, docs2RerankData(vectorRetrieveResult))
case SearchTypeFullText:    // 仅 ES 全文
    retrieveResultArr = append(retrieveResultArr, docs2RerankData(esRetrieveResult))
case SearchTypeHybrid:      // 向量 + 全文混合
    retrieveResultArr = append(retrieveResultArr, docs2RerankData(vectorRetrieveResult))
    retrieveResultArr = append(retrieveResultArr, docs2RerankData(esRetrieveResult))
}
```

### 23.3 NL2SQL 流程

表格类型文档使用 NL2SQL：

```
ChatHistory → LLM 生成 SQL
    │
    ▼
sqlparser.ParseAndReplaceSQL(sql, replaceMap)
// 虚拟表名 → 物理表名, 列名 → _field_{columnID}
    │
    ▼
rdb.ExecuteSQL(parsedSQL)
    │
    ▼
convert.ParseAnyData(column, val) → 格式化结果
```

关键: `addSliceIdColumn()` 自动在 SELECT 中添加 `_knowledge_slice_id` 列用于后续关联。

### 23.4 Embedding 接口

```go
type Embedder interface {
    embedding.Embedder                              // eino 标准接口
    EmbedStringsHybrid(ctx, texts, opts)            // 混合嵌入 (dense + sparse)
    Dimensions() int64
    SupportStatus() SupportStatus                   // SupportDense=1, SupportDenseAndSparse=3
}
```

实现: `ark`(字节火山引擎), `openai`, `ollama`, `gemini`, `http`(通用 HTTP)

### 23.5 SearchStore 抽象

```go
type Manager interface {
    GetType() SearchStoreType  // TypeVectorStore | TypeTextStore
    GetSearchStore(ctx, collectionName) (SearchStore, error)
}

type SearchStore interface {
    Retrieve(ctx, query, opts) ([]*schema.Document, error)
}
```

collectionName 命名规则: `getCollectionName(knowledgeID)` → 每个知识库独立 collection。

### 23.6 Document 处理流程 (DocProcessor)

```go
type DocProcessor interface {
    BeforeCreate() error      // 获取数据源
    BuildDBModel() error      // 构建文档记录
    InsertDBModel() error     // 插入数据库
    Indexing() error          // 发起索引任务 (异步)
    GetResp() []*entity.Document
}
```

4 种处理器实现:
- `custom_doc`: 自定义文档 (txt/pdf/docx)
- `custom_table`: 自定义表格 (csv/xlsx)
- `local_table`: 本地表格
- `base`: 基础处理器

### 23.7 解析与分段策略

```go
type ParsingStrategy struct {
    ParsingType   ParsingType  // FastParsing(0) | AccurateParsing(1)
    ExtractImage  bool         // 提取图片元素
    ExtractTable  bool         // 提取表格元素
    ImageOCR      bool         // 图片 OCR
    FilterPages   []int        // 过滤页码
    SheetID       int64        // xlsx sheet id
    HeaderLine    int          // 表头行
    DataStartLine int          // 数据起始行
}

type ChunkingStrategy struct {
    ChunkType     parser.ChunkType  // 自定义分段 | 层级分段
    ChunkSize     int64             // 最大分段长度
    Separator     string            // 分隔符
    Overlap       int64             // 重叠长度
    MaxDepth      int64             // 层级分段最大深度
    SaveTitle     bool              // 保留层级标题
}
```

---

## 24. Coze-Studio Plugin 执行系统深度解析

### 24.1 Plugin 类型与调用链

```
PluginType (Manifest.API.Type):
├── Cloud  → httpCallImpl (HTTP REST 调用)
├── MCP    → mcpCallImpl (MCP 协议调用)
├── Custom → customCallImpl (自定义调用)
└── SaaS   → saasCallImpl (Coze SaaS API 调用)
```

### 24.2 执行场景 (ExecScene)

```go
const (
    ExecSceneOfOnlineAgent = "online_agent"  // 在线 Agent
    ExecSceneOfDraftAgent  = "draft_agent"   // 草稿 Agent
    ExecSceneOfToolDebug   = "tool_debug"    // 工具调试
    ExecSceneOfWorkflow    = "workflow"       // 工作流节点
)
```

每个场景对应不同的 plugin/tool 版本获取策略:
- `OnlineAgent`: GetOnlineTool + GetVersionAgentTool
- `DraftAgent`: GetDraftAgentTool + GetOnlineTool
- `ToolDebug`: GetDraftTool 或 GetOnlineTool
- `Workflow`: GetDraftPlugin/Tool 或 GetOnlinePlugin/Tool

### 24.3 HTTP 调用构建流程

```go
func (h *httpCallImpl) Do(ctx, args) (request, resp, err) {
    httpReq := h.buildHTTPRequest(ctx, args)
    // 1. URL: ServerURL + SubURL, 替换 Path 参数, 拼接 Query 参数
    // 2. Header: 自定义头 + X-Tt-Logid + X-AIPlugin-* 系列
    // 3. Body: OpenAPI Schema 驱动的参数编码 (JSON/form-data/multipart)
    // 4. Auth: injectAuthInfo → None | ServiceAPIToken | OAuth
    errMsg, err := h.injectAuthInfo(ctx, httpReq, args)
    if errMsg != "" {
        // OAuth 未授权 → 抛出 InterruptAndRerunErr, 前端展示授权链接
        return "", "", compose.NewInterruptAndRerunErr(event)
    }
    httpResp := restyReq.Send()
    return requestStr, httpResp.String(), nil
}
```

### 24.4 OAuth 中断授权流

```
1. Agent 执行 → 调用插件工具
2. 插件需要 OAuth → injectOAuthAccessToken 发现 token 为空
3. 返回 errMsg (含授权链接)
4. compose.NewInterruptAndRerunErr → eino 框架捕获
5. callback.go → extractInterruptEvents → InterruptEventType=7 (OAuthPlugin)
6. 前端展示授权链接 → 用户完成授权 → Resume
7. 恢复执行 → 重新调用插件 → token 有效 → 继续
```

### 24.5 响应处理策略

```go
type InvalidResponseProcessStrategy int
const (
    ReturnRaw     // 保留原始值, 递归过滤未定义字段
    ReturnDefault // 类型不匹配时返回默认零值
    ReturnErr     // 类型不匹配时返回错误
)
```

每种策略递归遍历 OpenAPI Response Schema:
- 匹配 Schema 定义的字段 → 保留
- 不匹配且 disabled (GlobalDisable/LocalDisable) → 删除
- 类型不匹配 → 按策略处理

---

## 25. Coze-Studio Code Node 深度解析

### 25.1 代码执行架构

```
CodeNode.Adapt() → 解析前端配置
    │  inputs.Code → 代码字符串
    │  inputs.Language → 3=Python, 5=JavaScript
    ▼
CodeNode.Build() → 构建 Runner
    │  validatePythonImports() → 模块白/黑名单检查
    ▼
Runner.Invoke(ctx, input)
    │  coderunner.Runner.Run(ctx, RunRequest{Code, Language, Params})
    ▼
ConvertInputs(result, outputConfig) → 类型转换
```

### 25.2 Python 模块安全

```go
// 内置模块白名单 (约 200 个标准库模块)
var pythonBuiltinModules = map[string]struct{}{...}

// 黑名单 (禁用模块)
var pythonBuiltinBlacklist = map[string]struct{}{
    "curses": {}, "dbm": {}, "fcntl": {}, "grp": {},
    "multiprocessing": {}, "threading": {}, "socket": {},
    "pty": {}, "tty": {}, "tkinter": {}, "venv": {},
    "resource": {}, "syslog": {}, "termios": {},
}

// 第三方白名单 (可配置)
wf.GetRepository().GetNodeOfCodeConfig().GetSupportThirdPartModules()
```

验证逻辑: 内置模块检查 → 黑名单过滤 → 第三方白名单 → 不在任何名单则拒绝。

### 25.3 Import 解析

正则提取 `import xxx` 和 `from xxx import yyy`:
```go
importRegex     = regexp.MustCompile(`^\s*import\s+([a-zA-Z0-9_.,\s]+)`)
fromImportRegex = regexp.MustCompile(`^\s*from\s+([a-zA-Z0-9_.]+)\s+import`)
```

---

## 26. Coze-Studio Database Node 深度解析

### 26.1 四种数据库操作

```
database/
├── query.go     → QueryConfig (SELECT)
├── insert.go    → InsertConfig (INSERT)
├── update.go    → UpdateConfig (UPDATE)
├── delete.go    → DeleteConfig (DELETE)
└── customsql.go → CustomSQLConfig (自定义 SQL)
```

### 26.2 Query 节点执行

```go
type QueryConfig struct {
    DatabaseInfoID int64
    QueryFields    []string           // 字段 ID 列表
    OrderClauses   []*database.OrderClause
    ClauseGroup    *database.ClauseGroup  // 条件组 (AND/OR)
    Limit          int64
}

func (q *Query) Invoke(ctx, in) (map[string]any, error) {
    // 1. 将 ClauseGroup 中的变量引用替换为实际值
    conditionGroup := convertClauseGroupToConditionGroup(ctx, q.clauseGroup, in)
    // 2. 调用 crossdomain 数据库服务
    response := crossdatabase.DefaultSVC().Query(ctx, &database.QueryRequest{
        DatabaseInfoID: q.databaseInfoID,
        OrderClauses:   q.orderClauses,
        SelectFields:   q.queryFields,
        Limit:          q.limit,
        ConditionGroup: conditionGroup,
    })
    // 3. 格式化输出
    return responseFormatted(q.outputTypes, response)
}
```

### 26.3 条件组 DSL

```go
type ClauseGroup struct {
    Relation   ClauseRelation  // AND | OR
    Conditions []*Condition
    SubGroups  []*ClauseGroup  // 嵌套条件组
}

type Condition struct {
    Left     string   // 字段 ID
    Operator Operator // eq, ne, gt, lt, gte, lte, in, not_in, is_null, like...
    Right    any      // 支持变量引用 {{variable_name}}
}
```

---

## 27. Coze-Studio SubWorkflow 深度解析

### 27.1 SubWorkflow 执行模型

```go
type SubWorkflow struct {
    Runner compose.Runnable[map[string]any, map[string]any]  // 独立的 eino Runnable
}

func (s *SubWorkflow) Invoke(ctx, in, opts...) {
    out, err := s.Runner.Invoke(ctx, in, nestedOpts...)
    if err != nil {
        // 捕获子工作流中断, 包装为 SubWorkflowInterruptInfo
        interruptInfo, ok := compose.ExtractInterruptInfo(err)
        iEvent := &entity.InterruptEvent{
            NodeKey:                  nodeKey,
            NodeType:                 entity.NodeTypeSubWorkflow,
            SubWorkflowInterruptInfo: interruptInfo,
        }
        return nil, compose.NewInterruptAndRerunErr(iEvent)
    }
}
```

### 27.2 Checkpoint 嵌套

```
Root Workflow CheckPoint: "wf_123"
    │
    SubWorkflow Node (nodeKey="node_5", executeID=42)
    │   newCheckpointID = "wf_123_42"  // 拼接 subExecuteID + nodeExecuteID
    │
    └── 嵌套 SubWorkflow
        │   newCheckpointID = "wf_123_42_7"
        │
        └── ...
```

每层 SubWorkflow 递增拼接 CheckpointID, 用于中断恢复时精确定位执行位置。

### 27.3 中断事件传播

```
子节点中断
    │
    ▼
SubWorkflow.Invoke() 捕获 compose.ExtractInterruptInfo
    │  创建 InterruptEvent{NodeType: SubWorkflow, SubWorkflowInterruptInfo: interruptInfo}
    ▼
compose.NewInterruptAndRerunErr(iEvent) → 向上传播
    │
    ▼
父级 callback.go → OnError → extractInterruptEvents
    │  递归提取: NodePath 前缀拼接 "sub_workflow_node_key/"
    ▼
最终中断事件发送到前端, 包含完整路径
```

### 27.4 Stream 支持

```go
func (s *SubWorkflow) Stream(ctx, in, opts...) (*schema.StreamReader[map[string]any], error) {
    out, err := s.Runner.Stream(ctx, in, nestedOpts...)
    // 同样捕获中断, 包装传播
    return out, nil
}

// FieldStreamType 判断子工作流输出是否为流式
func (c *Config) FieldStreamType(path, ns, sc) (FieldStreamType, error) {
    // 检查内部 exit 节点的 TerminatePlan
    if innerExit.Configs.TerminatePlan == ReturnVariables {
        return FieldNotStream, nil  // 返回变量模式不支持流式
    }
    // 只有 "output" 路径支持流式
    if path[0] != "output" { return FieldNotStream, err }
    return FieldIsStream, nil
}
```

---

## 28. Mindcore Ent Schema 与数据层

### 28.1 Ent Schema 完整列表 (52 个实体)

```
核心业务:
  agent, singleagentversion, singleagentpublish
  workflow, workflowversion, workflowsnapshot, workflowreference, workflowrunevent
  conversation, message, run, nodeexecution
  knowledge, knowledgedocument, knowledgedocumentreview, chunk
  plugin, pluginversion, plugindraft, pluginoauthauth
  tool, toolversion, tooldraft
  resource
  prompt, database
  memoryvariable, memoryvariablemeta

Agent 关联:
  agenttooldraft, agenttoolversion, agenttodatabase

应用管理:
  app, project, template, integration, onlinedatabase
  appreleaserecord
  appconversationtemplatedraft, appconversationtemplateonline
  appstaticconversationdraft, appstaticconversationonline
  appdynamicconversationdraft, appdynamicconversationonline
  chatflowrole, chatflowroleconfig

运行时:
  variablesmeta, variableinstance, kventries
  shortcutcommand
  resourcecopytask, datacopytask

可观测性:
  tracespan
```

### 28.2 Mixin 模式

```go
// internal/data/ent/schema/mixin/
type TenantMixin struct { ... }    // TenantID 字段
type SoftDeleteMixin struct { ... } // DeletedAt 字段 (软删除)
type TimeMixin struct { ... }       // CreatedAt, UpdatedAt 字段
```

所有 Schema 通过 `Mixin()` 组合这些公共字段, 统一租户隔离和审计追踪。

### 28.3 Resource 统一模型 (Ent Schema)

```go
// internal/data/ent/schema/resource.go
func (Resource) Fields() []ent.Field {
    return []ent.Field{
        field.Int64("id"),
        field.Int64("tenant_id"),
        field.Int64("project_id"),
        field.String("name"),
        field.String("description"),
        field.String("type"),        // agent, workflow, knowledge, prompt, database, plugin, memory
        field.Int64("owner_id"),
        field.JSON("config", nil),   // 类型特定配置
        field.Int("status"),
    }
}
```

### 28.4 数据层实现模式

```go
// internal/data/workflow.go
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

Ent 的 Builder 模式: `Create().Set*().Save(ctx)` / `Query().Where().Only(ctx)` / `Update().Set*().Save(ctx)`。

### 28.5 Service 层

15 个 Service 文件, 每个对应一个业务域:

```
service.go           → Service 注册入口
agent.go             → Agent CRUD + 版本管理
workflow.go          → Workflow CRUD + 引擎调度
conversation.go      → 对话 + 消息流式处理
knowledge.go         → 知识库 CRUD + 文档处理
resource.go          → 统一资源管理
plugin.go            → 插件 + 工具管理
prompt.go            → Prompt 管理
memory.go            → 记忆变量管理
database.go          → 数据库资源管理
run.go               → 运行记录查询
app.go               → 应用管理
project.go           → 项目管理
integration.go       → 集成管理
trace.go             → 链路追踪
```

### 28.6 Server/Transport 层

使用 Kratos 框架的 HTTP + gRPC 双协议:

```go
// internal/server/http.go
func NewHTTPServer(c *conf.Server, svc *service.Service) *http.Server {
    srv := http.NewServer(http.Address(c.Http.Addr))
    // 注册 gRPC-Gateway 转换的 REST API
    // 中间件: 日志, 错误处理, CORS, 认证
    return srv
}

// internal/server/grpc.go
func NewGRPCServer(c *conf.Server, svc *service.Service) *grpc.Server {
    srv := grpc.NewServer(grpc.Address(c.Grpc.Addr))
    // 注册 gRPC Service
    return srv
}
```

---

## 29. Coze-Studio vs Mindcore 知识库系统对比

| 特性 | Coze-Studio | Mindcore |
|------|-------------|----------|
| 检索架构 | eino compose.Chain DAG | 简单 keyword 搜索 |
| 召回通道 | 向量 + ES 全文 + NL2SQL | 关键词匹配 |
| Embedding | 混合 (dense+sparse), 5+ 实现 | 无 (Phase 1 简化) |
| Rerank | Reranker 接口 | 无 |
| 查询改写 | LLM messages2query | 无 |
| 分段策略 | 自定义/层级分段, 可配 chunk_size/overlap | 固定 500 字符段落分割 |
| 解析策略 | Fast/Accurate, 图片 OCR, 表格解析 | 简单文本解析 |
| 文档类型 | Text, Table, Image | Text only |
| 向量存储 | SearchStore 抽象 (支持 Milvus/Elasticsearch) | PostgreSQL pgvector (规划中) |
| 表格处理 | RDB + SQL 解析器 + 列类型系统 | 无 |

---

## 30. 完整 API 路由参考

### 30.1 Coze-Studio 主要 API

```
POST /api/conversation/run          → AgentRun (SSE 流式)
POST /api/conversation/create       → 创建对话
GET  /api/conversation/list         → 对话列表

POST /api/single_agent/update_draft → 更新 Agent 草稿
POST /api/single_agent/publish      → 发布 Agent
GET  /api/single_agent/info         → 获取 Agent 信息

POST /api/workflow/run              → 运行工作流
POST /api/workflow/save             → 保存工作流
GET  /api/workflow/schema           → 获取工作流 Schema

POST /api/knowledge/create          → 创建知识库
POST /api/knowledge/upload          → 上传文档
POST /api/knowledge/retrieve        → 知识检索

POST /api/plugin/execute_tool       → 执行插件工具
POST /api/plugin/debug              → 调试插件

POST /api/database/query            → 查询数据库表
POST /api/database/insert           → 插入数据
POST /api/database/update           → 更新数据
POST /api/database/delete           → 删除数据
```

### 30.2 Mindcore 主要 API

```
POST /api/mindcore/conversations/:id/messages/stream  → 流式对话 (SSE)
POST /api/mindcore/conversations                      → 创建对话
GET  /api/mindcore/conversations                      → 对话列表

POST /api/mindcore/resources                          → 创建资源 (统一)
GET  /api/mindcore/resources                          → 资源列表
PUT  /api/mindcore/resources/:id                      → 更新资源
DELETE /api/mindcore/resources/:id                    → 删除资源
POST /api/mindcore/resources/:id/copy                 → 复制资源

POST /api/mindcore/workflows/:id/run                  → 运行工作流
POST /api/mindcore/workflows/:id/run/stream           → 流式运行

GET  /api/mindcore/runs                               → 运行列表
GET  /api/mindcore/runs/:id                           → 运行详情

POST /api/mindcore/knowledge/documents/upload         → 上传文档
GET  /api/mindcore/knowledge/:id/documents            → 文档列表
```

---

## 31. Coze-Studio 前端架构

### 31.1 Rush Monorepo 结构

```
frontend/
├── apps/
│   └── coze-studio/           # 主 SPA 应用 (React 18 + React Router 6)
│       ├── src/
│       │   ├── pages/         # develop.tsx, library.tsx, explore.tsx, docs.tsx
│       │   ├── routes/        # 路由配置
│       │   ├── layout.tsx     # 全局布局
│       │   └── app.tsx        # 入口
│       └── package.json       # rsbuild 构建
│
├── packages/                  # 共享包 (workspace:* 引用)
│   ├── arch/                  # 基础架构 (@coze-arch/*)
│   │   ├── coze-design        # UI 组件库
│   │   ├── i18n               # 国际化
│   │   ├── logger             # 日志
│   │   ├── web-context        # 上下文管理
│   │   └── bot-flags          # Feature flags
│   ├── foundation/            # 基础服务 (@coze-foundation/*)
│   │   ├── global             # 全局状态
│   │   ├── layout             # 布局组件
│   │   ├── account-adapter    # 账户适配
│   │   └── space-ui-adapter   # 空间 UI 适配
│   ├── agent-ide/             # Agent IDE (@coze-agent-ide/*)
│   │   ├── agent-publish      # Agent 发布
│   │   ├── entry-adapter      # 入口适配
│   │   └── layout-adapter     # 布局适配
│   ├── workflow/              # 工作流 (@coze-workflow/*)
│   │   └── playground-adapter # 工作流画布适配
│   ├── project-ide/           # 项目 IDE (@coze-project-ide/*)
│   │   └── main               # 项目主入口
│   ├── studio/                # Studio 服务 (@coze-studio/*)
│   │   ├── api-schema         # API Schema 定义
│   │   ├── workspace-adapter  # 工作区适配
│   │   └── workspace-base     # 工作区基础
│   ├── components/            # 通用组件
│   ├── data/                  # 数据层
│   ├── common/                # 公共工具
│   └── devops/                # DevOps 工具
```

### 31.2 技术栈

| 技术 | 用途 |
|------|------|
| React 18 | UI 框架 |
| React Router 6 | 路由 |
| Zustand | 状态管理 |
| Rsbuild | 构建工具 (Rspack) |
| Rush | Monorepo 管理 |
| @coze-arch/coze-design | UI 组件库 |
| @coze-arch/i18n | 国际化 |

### 31.3 页面结构

```
pages/
├── develop.tsx        # Agent 开发页 (主 IDE)
├── library.tsx        # 资源库
├── explore.tsx        # 探索/市场
├── docs.tsx           # 文档
├── plugin/            # 插件管理
└── redirect.tsx       # 重定向
```

### 31.4 关键设计模式

- **Adapter 模式**: 大量 `*-adapter` 包, 解耦具体实现与接口定义
- **Workspace 引用**: 所有包通过 `workspace:*` 引用, Rush 管理版本
- **Feature Flags**: `@coze-arch/bot-flags` 控制功能开关
- **Foundation SDK**: `@coze-arch/foundation-sdk` 提供全局初始化和上下文

---

## 32. Mindcore 前端架构

### 32.1 项目结构

```
web/src/
├── main.ts                    # 入口
├── App.vue                    # 根组件
├── api/                       # API 层 (Alova)
│   ├── shared/alova.ts        # Alova 实例配置 (5 个: core, storage, message, mindcore, upload)
│   ├── mindcore/v1/           # MindCore API (16 个模块 + index.ts)
│   │   ├── conversation.ts    # 会话 + 消息
│   │   ├── knowledge.ts       # 知识库
│   │   ├── agent.ts           # Agent
│   │   ├── workflow.ts        # 工作流
│   │   ├── resource.ts        # 统一资源
│   │   ├── plugin.ts          # 插件
│   │   ├── run.ts             # 运行记录
│   │   ├── database.ts        # 数据库
│   │   ├── memory.ts          # 记忆
│   │   ├── prompt.ts          # Prompt
│   │   ├── file.ts            # 文件
│   │   ├── trace.ts           # 链路追踪
│   │   └── ...
│   ├── core/                  # Core 服务 API
│   ├── message/               # Message 服务 API
│   └── storage/               # Storage 服务 API
│
├── views/mindcore/            # MindCore 页面
│   ├── chat/                  # 对话页面
│   │   ├── index.vue          # 主页面 (10KB)
│   │   ├── types.ts           # 类型定义
│   │   ├── components/        # 8 个组件
│   │   │   ├── AssistantMessage.vue
│   │   │   ├── UserMessage.vue
│   │   │   ├── ChatInput.vue
│   │   │   ├── ChatMessageList.vue
│   │   │   ├── ChatHeader.vue
│   │   │   ├── CitationCard.vue
│   │   │   ├── KnowledgeBaseSelector.vue
│   │   │   └── ReferenceDrawer.vue
│   │   └── composables/       # 3 个组合式函数
│   │       ├── useChatStream.ts
│   │       ├── useConversationSession.ts
│   │       └── useMessageReferences.ts
│   │
│   ├── develop/               # Agent/Workflow 开发页
│   │   ├── index.vue          # 主页面 (33KB, 最大页面)
│   │   ├── agents/            # Agent 配置
│   │   ├── apps/              # 应用配置
│   │   └── components/
│   │
│   ├── library/               # 资源库
│   │   ├── index.vue          # 主页面 (22KB)
│   │   ├── data.ts            # 资源类型数据
│   │   ├── components/        # 12 个组件
│   │   ├── knowledge/         # 知识库管理
│   │   ├── workflow/          # 工作流管理
│   │   ├── plugin/            # 插件管理
│   │   └── database/          # 数据库管理
│   │
│   ├── workspace/             # 文档工作区
│   │   ├── index.vue          # 主页面
│   │   ├── DocumentDetail.vue # 文档详情 (24KB)
│   │   ├── components/        # 15 个组件
│   │   ├── composables/       # 组合式函数
│   │   └── extensions/        # TipTap 扩展
│   │
│   ├── integrations/          # 集成管理
│   └── shared/                # 共享类型和工具
│
├── components/                # 全局组件
│   ├── workflow-editor/       # 工作流编辑器 (Vue Flow)
│   ├── ai-elements/           # AI 元素组件
│   │   └── prompt-input/      # Prompt 输入组件
│   ├── Tiptap/                # TipTap 富文本编辑器
│   ├── Editor/                # 通用编辑器
│   ├── Upload/                # 上传组件
│   ├── ui/                    # UI 基础组件 (shadcn-vue 风格)
│   └── ...
│
├── composables/               # 全局组合式函数 (26 个)
├── store/                     # Pinia 状态管理
│   └── modules/
│       ├── user.ts            # 用户状态
│       ├── chat.ts            # 聊天状态
│       ├── asyncRoute.ts      # 动态路由
│       ├── designSetting.ts   # 主题设置
│       ├── dict.ts            # 字典数据
│       └── ...
├── router/                    # 路由
│   ├── index.ts               # 路由入口
│   ├── base.ts                # 基础路由
│   ├── generator-routers.ts   # 动态路由生成
│   └── router-guards.ts       # 路由守卫
├── layout/                    # 布局组件
├── plugins/                   # 插件注册
├── locale/                    # 国际化
├── styles/                    # 全局样式
├── utils/                     # 工具函数
└── types/                     # 全局类型
```

### 32.2 技术栈

| 技术 | 用途 |
|------|------|
| Vue 3 | UI 框架 (Composition API) |
| Vite | 构建工具 |
| Pinia | 状态管理 |
| Vue Router 4 | 路由 |
| Alova | HTTP 请求 (替代 Axios) |
| Vue Flow | 工作流画布 (@vue-flow/core) |
| TipTap 3 | 富文本编辑器 |
| Tailwind CSS | 样式框架 |
| shadcn-vue 风格 | UI 组件 (`@/components/ui/`) |
| lucide-vue-next | 图标库 |
| Vue I18n | 国际化 |
| @embedpdf | PDF 查看器 |
| @onlyoffice | Office 文档编辑 |
| @rive-app/webgl2 | 动画 (Rive) |
| @tanstack/vue-table | 表格组件 |

### 32.3 Vite 代理配置

```typescript
// 开发环境代理: 4 个后端微服务
/createProxy([
  ['/core',      'http://localhost:8000'],    // Core 服务
  ['/storage',   'http://localhost:8001'],    // Storage 服务
  ['/message',   'http://localhost:8002'],    // Message 服务
  ['/mindcore',  'http://localhost:8003'],    // MindCore 服务
])

// 代理重写: 去掉服务前缀
// /mindcore/v1/conversations → /v1/conversations (转发到 mindcore 服务)
```

---

## 33. 前端 SSE 流式实现

### 33.1 Coze-Studio (React)

Coze-Studio 使用自定义 SSE 客户端, 通过 `hertz-contrib/sse` 后端推送:

```
前端 EventSource / fetch + ReadableStream
    │
    ▼
SSE 事件流:
  event: message
  data: {"conversation_id":"123","message":{"role":"assistant","content":"..."}}

  event: done
  data: [DONE]
```

### 33.2 Mindcore (Vue 3) — useChatStream

```typescript
// composables/useChatStream.ts

export function useChatStream(options) {
  const messages = ref<UIMessage[]>([]);
  const status = ref<ChatStatus>('ready');  // ready | streaming | error

  async function sendMessage(opts) {
    // 1. 创建用户消息, 加入 messages
    // 2. 创建空 assistant 消息 (currentAssistantMessage)
    // 3. fetch POST /v1/conversation/messages/stream
    // 4. parseSSEStream() 解析事件流
  }
}
```

### 33.3 SSE 事件类型

```typescript
type StreamEvent = {
  type: 'thinking' | 'content' | 'tool_call' | 'tool_result' | 'error' | 'complete';
  content: { message: string };
};

// 事件处理:
switch (response.type) {
  case 'thinking':
    // 追加到 reasoning part (思维链)
    findOrCreateReasoningPart(parts).text += message;
    break;
  case 'content':
    // 追加到 text part (正文)
    findOrCreateTextPart(parts).text += message;
    break;
  case 'tool_call':
    // 创建 DynamicToolUIPart, 状态 input-available
    handleToolCall(message);
    break;
  case 'tool_result':
    // 更新 tool part 状态为 output-available, 附加 references
    handleToolResult(message);
    break;
  case 'error':
    error.value = message;
    status.value = 'error';
    break;
  case 'complete':
    finishCurrentAssistant(true);
    status.value = 'ready';
    break;
}
```

### 33.4 UIMessage 结构 (AI SDK 兼容)

```typescript
interface UIMessage {
  id: string;
  role: 'user' | 'assistant';
  parts: UIMessagePart[];
}

type UIMessagePart =
  | TextUIPart          // { type: 'text', text: string, state: 'streaming'|'done' }
  | ReasoningUIPart     // { type: 'reasoning', text: string, state: 'streaming'|'done' }
  | DynamicToolUIPart;  // { type: 'dynamic-tool', toolName, toolCallId, state, input, output }
```

### 33.5 工具调用渲染流程

```
1. SSE → tool_call 事件
   │  创建 DynamicToolUIPart { state: 'input-available', input: {...} }
   │  插入到 reasoning part 之后
   ▼
2. SSE → tool_result 事件
   │  找到对应 toolCallId 的 part
   │  更新 state: 'output-available', output: {...}
   │  提取 references → 合并到 message metadata
   ▼
3. 前端渲染
   │  DynamicToolUIPart → 展示工具名称、输入参数、执行结果
   │  references → CitationCard 引用卡片
```

### 33.6 参考引用处理

```typescript
// useMessageReferences.ts
function normalizeReferences(refs): ReferenceItem[] {
  // 统一不同来源的引用格式
  // 支持: knowledge_id, document_id, chunk_id, score, content
}

function dedupeReferences(refs): ReferenceItem[] {
  // 按 chunk_id 去重
}
```

---

## 34. 工作流编辑器前端

### 34.1 Mindcore Workflow Editor

基于 Vue Flow 的可视化工作流编辑器:

```
components/workflow-editor/
├── types.ts              # 类型定义
│   ├── ExecutableNodeType  (7 种: start, end, llm, knowledge_retrieval, condition, http, variable_assign)
│   ├── CandidateNodeType   (13 种: code, loop, sub_workflow, database, ...)
│   ├── RuntimeNodeType     (联合类型)
│   ├── NodeCategory        (11 种定义: basic, logic, data, integration, ai, database, messaging, cloud, developer, utility, memory; 实际使用 6 种)
│   ├── WorkflowDefinition  ({ nodes, edges })
│   └── NodeRegistryItem    (注册表项)
│
├── registry.ts           # 节点注册表 (22 种节点)
│   └── NODE_REGISTRY[]   → { type, title, description, icon, category, tone, defaultData, executable }
│
├── definition.ts         # 工作流定义工具
│
├── WorkflowNode.vue      # 通用节点组件
├── NodePalette.vue       # 节点面板 (拖拽添加)
├── JsonDefinitionPanel.vue # JSON 定义面板
├── RunPanel.vue          # 运行面板
│
├── stores/
│   └── workflow.ts       # Pinia store (节点/边 CRUD, 撤销/重做, 导入/导出)
│
├── composables/
│   ├── useCanvasControls.ts  # 画布控制 (缩放, 平移)
│   ├── useNodeDrag.ts        # 节点拖拽
│   └── useWorkflowState.ts   # 工作流状态
│
└── components/
    └── node-inspector/       # 节点属性检查器
```

### 34.2 节点注册表设计

```typescript
// registry.ts — 节点分为两类:
// executable=true: 后端 Runtime engine.createNode() 有对应执行器
// executable=false: 前端有 UI 占位, 后端暂未实现

export const NODE_REGISTRY: NodeRegistryItem[] = [
  // 可执行 (7 种)
  { type: 'start',              executable: true,  icon: Play,       category: 'basic' },
  { type: 'end',                executable: true,  icon: Square,     category: 'basic' },
  { type: 'llm',                executable: true,  icon: Bot,        category: 'basic' },
  { type: 'knowledge_retrieval', executable: true, icon: BookOpen,   category: 'basic' },
  { type: 'condition',          executable: true,  icon: GitBranch,  category: 'logic' },
  { type: 'http',               executable: true,  icon: Globe,      category: 'integration' },
  { type: 'variable_assign',    executable: true,  icon: Variable,   category: 'data' },

  // 候选 (15 种)
  { type: 'code',               executable: false, icon: Code2,      category: 'integration' },
  { type: 'loop',               executable: false, icon: Repeat,     category: 'logic' },
  { type: 'sub_workflow',       executable: false, icon: Workflow,   category: 'logic' },
  { type: 'database',           executable: false, icon: Database,   category: 'database' },
  // ... 更多
];
```

### 34.3 Workflow Store (Pinia)

```typescript
// stores/workflow.ts
export const useWorkflowStore = defineStore('workflow', () => {
  const nodes = ref<WorkflowCanvasNode[]>([]);
  const edges = ref<WorkflowCanvasEdge[]>([]);
  const selectedNodeId = ref<string | null>(null);
  const isDirty = ref(false);
  const isRunning = ref(false);

  // 撤销/重做 (最多 50 步)
  const history = ref<WorkflowDefinition[]>([]);
  const historyIndex = ref(-1);

  // 核心方法
  function addNode(node) { ... saveHistory(); isDirty = true; }
  function removeNode(nodeId) { ... }
  function updateNode(nodeId, data) { ... }
  function addEdge(edge) { ... }
  function removeEdge(edgeId) { ... }

  // 定义导入/导出
  function loadDefinition(definition: WorkflowDefinition) { ... }
  function exportDefinition(): WorkflowDefinition { ... }

  // 历史
  function undo() { ... }
  function redo() { ... }
});
```

### 34.4 Coze-Studio Workflow Editor

Coze-Studio 使用自研 `@coze-workflow/playground-adapter`:

```
packages/workflow/
└── playground-adapter/    # 工作流画布适配器
    ├── 基于 React 的自研画布
    ├── 节点拖拽、连线、缩放
    ├── 节点配置面板
    ├── 运行调试面板
    └── 与 eino compose.Graph 对齐
```

---

## 35. 前端 API 层与状态管理

### 35.1 Alova 多实例架构

Mindcore 前端使用 5 个 Alova 实例, 对应 4 个后端微服务 + 上传:

```typescript
// api/shared/alova.ts

coreAlova      // /core/v1/...    → Core 服务 (认证、用户、项目)
mindcoreAlova  // /mindcore/v1/... → MindCore 服务 (Agent、Workflow、Chat)
messageAlova   // /message/v1/... → Message 服务 (消息、通知)
storageAlova   // /storage/v1/... → Storage 服务 (文件存储)
uploadAlova    // 直传 (presigned URL, 无 baseURL)
```

### 35.2 401 Token 刷新机制

```
请求 → 401 响应
    │
    ▼
handle401WithRetry()
    │  isRefreshing = true
    │  POST /core/v1/auth/refresh { refresh_token }
    │
    ├── 成功 → saveTokens() → onRefreshed() → 重试原始请求
    │
    └── 失败 → handle401Unauthorized() → 清除存储 → 跳转登录
```

并发请求处理: `refreshSubscribers` 队列, 刷新完成后批量通知所有等待中的请求。

### 35.3 MindCore API 模块 (16 个 + index.ts)

```typescript
// api/mindcore/v1/
conversation.ts   // CreateConversation, GetConversation, ListConversations,
                  //   SendMessage, ListMessages, ClearConversation
knowledge.ts      // CreateKnowledge, UploadDocument, ListDocuments, ...
agent.ts          // CreateAgent, UpdateAgent, PublishAgent, ...
workflow.ts       // CreateWorkflow, RunWorkflow, RunWorkflowStream, ...
resource.ts       // CreateResource, ListResources, CopyResource, ...
plugin.ts         // CreatePlugin, ExecuteTool, ...
run.ts            // GetRun, ListRuns, GetNodeExecutions, ...
database.ts       // QueryDatabase, InsertRecord, ...
memory.ts         // GetMemoryVariables, SetMemoryVariable, ...
prompt.ts         // CreatePrompt, ListPrompts, ...
file.ts           // UploadFile, GetPresignedURL, ...
trace.ts          // GetTraceSpans, ...
app.ts            // CreateApp, ListApps, ...
api_key.ts        // CreateAPIKey, ListAPIKeys, DeleteAPIKey, ...
project.ts        // CreateProject, ListProjects, ...
integration.ts    // CreateIntegration, ...
api_key.ts        // CreateAPIKey, ListAPIKeys, ...
```

### 35.4 请求模式统一

```typescript
// 所有 API 使用统一的 Alova 模式:
mindcoreAlova.Get<T>(url, { params })      // GET
mindcoreAlova.Post<T>(url, body)            // POST
mindcoreAlova.Patch<T>(url, body)           // PATCH
mindcoreAlova.Delete<T>(url)                // DELETE

// 类型安全: 每个 API 函数都有明确的参数和返回类型
export function SendMessage(
  conversationId: string | number,
  params: { content: string; content_type?: string }
) {
  return mindcoreAlova.Post<SendMessageResponse>(
    `/v1/conversations/${conversationId}/messages`,
    params
  );
}
```

### 35.5 状态管理对比

| 维度 | Coze-Studio | Mindcore |
|------|-------------|----------|
| 状态库 | Zustand | Pinia |
| Store 模式 | 函数式 `create()` | Composition API `defineStore()` |
| 全局状态 | @coze-foundation/global | store/modules/ |
| 页面状态 | 组件内 useState | composables/ |
| 工作流状态 | 自研画布内置 | workflow.ts store + 50 步撤销 |

### 35.6 组件库对比

| 维度 | Coze-Studio | Mindcore |
|------|-------------|----------|
| UI 库 | @coze-arch/coze-design (自研) | shadcn-vue 风格 (自定义) |
| 图标 | 自研图标系统 | lucide-vue-next |
| 编辑器 | 自研编辑器 | TipTap 3 (富文本) |
| 工作流画布 | @coze-workflow/playground (自研 React) | Vue Flow (@vue-flow/core) |
| 表格 | 自研 | @tanstack/vue-table |
| PDF | 无 | @embedpdf/vue-pdf-viewer |
| Office | 无 | @onlyoffice/document-editor-vue |
| 动画 | 无 | @rive-app/webgl2 |

---

## 36. 前端路由与页面映射

### 36.1 Mindcore 路由结构

```
/mindcore/
├── /chat                    # 对话页面 (useChatStream)
├── /develop                 # Agent/Workflow 开发 IDE
├── /library                 # 资源库 (统一管理所有资源类型)
│   ├── /library/knowledge   # 知识库详情
│   ├── /library/workflow    # 工作流详情
│   ├── /library/plugin      # 插件详情
│   └── /library/database    # 数据库详情
├── /workspace               # 文档工作区
│   └── /workspace/:id       # 文档详情 (TipTap 编辑器)
└── /integrations            # 集成管理
```

### 36.2 Coze-Studio 路由结构

```
/
├── /develop                 # Agent 开发 IDE (主页面)
├── /library                 # 资源库
├── /explore                 # 探索/市场
├── /docs                    # 文档
└── /plugin                  # 插件管理
```

### 36.3 动态路由生成

Mindcore 使用 `generator-routers.ts` 从后端返回的菜单配置动态生成路由:

```
后端菜单 API → generator-routers.ts → addRoute() → Vue Router
```

配合 `router-guards.ts` 做权限检查和登录重定向。

---

## 37. 前端关键实现细节

### 37.1 对话页面数据流

```
用户输入
    │
    ▼
useChatStream.sendMessage()
    │  1. messages.push(createUserMessage(text))
    │  2. currentAssistantMessage = createEmptyAssistantMessage()
    │  3. fetch POST /v1/conversation/messages/stream
    ▼
SSE 事件流
    │  thinking → reasoning part 累积
    │  content  → text part 累积
    │  tool_call → 创建 tool part
    │  tool_result → 更新 tool part + references
    │  complete → finishCurrentAssistant()
    ▼
ChatMessageList.vue 渲染
    │  UserMessage.vue ← 用户消息
    │  AssistantMessage.vue ← AI 回复
    │      ├── 思维链 (reasoning part)
    │      ├── 正文 (text part)
    │      ├── 工具调用 (DynamicToolUIPart)
    │      └── CitationCard.vue ← 引用卡片
    ▼
ReferenceDrawer.vue ← 引用详情抽屉
```

### 37.2 资源库统一管理

```typescript
// library/data.ts — 定义所有资源类型的展示配置
const RESOURCE_TYPES = [
  { type: 'agent',           label: 'Agent',    icon: Bot,      route: '/library/agent' },
  { type: 'workflow',        label: '工作流',    icon: Workflow, route: '/library/workflow' },
  { type: 'conversation_flow', label: '对话流',  icon: MessageCircle, route: '/library/conversation' },
  { type: 'knowledge',       label: '知识库',    icon: BookOpen, route: '/library/knowledge' },
  { type: 'prompt',          label: 'Prompt',   icon: FileText, route: '/library/prompt' },
  { type: 'database',        label: '数据库',    icon: Database, route: '/library/database' },
  { type: 'plugin',          label: '插件',      icon: Puzzle,   route: '/library/plugin' },
  { type: 'memory',          label: '记忆',      icon: Brain,    route: '/library/memory' },
];

// 统一 CRUD: CreateResource / ListResources / UpdateResource / DeleteResource / CopyResource
```

### 37.3 工作流编辑器数据流

```
Vue Flow 画布
    │  拖拽节点 → NODE_REGISTRY[type].defaultData → addNode()
    │  连线 → addEdge()
    │  选中节点 → Node Inspector 展示属性
    ▼
workflow store
    │  nodes[], edges[], isDirty
    │  exportDefinition() → { nodes: RuntimeNode[], edges: RuntimeEdge[] }
    ▼
保存 API
    │  PATCH /v1/workflow { draft_definition: JSON.stringify(definition) }
    ▼
运行 API
    │  POST /v1/workflow/run/stream → SSE
    ▼
RunPanel.vue
    │  展示运行状态、节点执行结果、错误信息
```

### 37.4 知识库文档上传流程

```
FileChooser 组件
    │  选择文件 (PDF/DOCX/TXT/CSV/XLSX)
    ▼
Upload 组件
    │  1. 获取 presigned URL: POST /v1/files/presign
    │  2. 直传到 OSS: uploadAlova.Put(presignedURL, file)
    │  3. 创建文档记录: POST /v1/knowledge/{id}/documents
    ▼
DocumentProgress 组件
    │  轮询文档状态: GET /v1/documents/{id}
    │  状态: pending → parsing → completed / failed
    ▼
完成 → 刷新文档列表
```

---

## 38. Coze-Studio LLM Node 深度解析

### 38.1 LLM 节点核心能力

Coze-Studio LLM 节点远比 Mindcore 复杂, 集成了 ReAct Agent、知识库意图识别、输出格式控制:

```go
// llm.go — 核心结构
type Format int
const (
    FormatText     Format = iota  // 纯文本
    FormatMarkdown                // Markdown 格式
    FormatJSON                    // JSON Schema 约束输出
)
```

### 38.2 输出格式控制

```go
// JSON 格式: 注入 Schema 约束
const jsonPromptFormat = `
Strictly reply in valid JSON format.
- Ensure the output strictly conforms to the JSON schema below
- Do not include explanations, comments, or any text outside the JSON.
Here is the output JSON schema:
'''
%s
'''
`

// Markdown 格式: 注入格式规范
const markdownPrompt = `
Strictly reply in valid Markdown format.
- For headings, use number signs (#).
- For list items, start with dashes (-).
...
`
```

### 38.3 知识库意图识别

LLM 节点内置知识库意图识别 Agent, 自动选择最相关的知识库:

```go
const knowledgeIntentPrompt = `
# 角色:
你是一个知识库意图识别AI Agent。
## 目标:
- 按照「系统提示词」、用户需求、最新的聊天记录选择应该使用的知识库。
## 工作流程:
...
`
```

执行流程:
```
用户输入 + 系统提示词 + 聊天历史
    │
    ▼
knowledgeIntentPrompt → LLM 意图识别
    │  选择最相关的知识库 ID
    ▼
Knowledge Retrieval → 检索相关切片
    │
    ▼
knowledgeUserPromptTemplate → 注入检索结果
    │  "根据引用的内容回答问题: ..."
    ▼
LLM 生成最终回答
```

### 38.4 ReAct Agent 模式

LLM 节点支持 eino `react.Agent` 模式, 可调用工具:

```go
// 使用 eino flow/agent/react
import "github.com/cloudwego/eino/flow/agent/react"

// 构建 ReAct Agent
// 1. ChatModel (LLM)
// 2. Tools (插件工具列表)
// 3. Prompt (系统提示词 + 用户输入)
// 循环: LLM 思考 → 调用工具 → 观察结果 → 继续思考 → 输出
```

### 38.5 Reasoning Content (思维链)

```go
const ReasoningOutputKey = "reasoning_content"
// LLM 节点输出包含 reasoning_content 字段
// 前端通过 SSE thinking 事件展示思维链
```

### 38.6 Chat History 管理

```go
const chatHistoryKey contextKey = "chatHistory"
// 从执行上下文中获取聊天历史
// 注入到 LLM prompt 中支持多轮对话
```

---

## 39. 认证与多租户

### 39.1 Mindcore 认证架构

Mindcore 使用 Kratos 中间件 + JWT Token:

```
HTTP 请求
    │
    ▼
recovery.Recovery()        // panic 恢复
    │
    ▼
认证中间件 (网关层)        // JWT 验证, 提取 user_id
    │
    ▼
路由分发 → Service → Biz → Data
    │                       │
    │  ctx 中携带:          │  所有查询自动加:
    │  - user_id            │  - WHERE tenant_id = ?
    │  - tenant_id          │
    ▼
```

### 39.2 多租户隔离

Ent Schema 通过 TenantMixin 自动注入 `tenant_id` 字段:

```go
// mixin/tenant.go
type TenantMixin struct{ mixin.Schema }

func (TenantMixin) Fields() []ent.Field {
    return []ent.Field{
        field.Int64("tenant_id"),
    }
}
```

所有数据层查询自动携带 `tenant_id` 过滤, 确保租户数据隔离。

### 39.3 Coze-Studio 认证

Coze-Studio 使用更复杂的认证体系:
- Cookie-based session
- SaaS OAuth2 集成
- Space (空间) 级别权限
- Agent CreatorID 权限校验

### 39.4 Token 刷新流程

```
前端 401 → handle401WithRetry()
    │  POST /core/v1/auth/refresh { refresh_token }
    │
    ├── 成功 → saveTokens(access, refresh) → 重试原请求
    │         → onRefreshed() 通知并发等待的请求
    │
    └── 失败 → handle401Unauthorized() → 清存储 → 跳登录
```

---

## 40. 错误处理模式

### 40.1 Mindcore 错误处理

```go
// Kratos 标准错误格式
type KratosError struct {
    Code    int32
    Message string
    Details []any
}

// Service 层: 直接返回 error, Kratos 自动转换为 HTTP/gRPC 状态码
func (s *AgentService) GetAgent(ctx, req) (*v1.Agent, error) {
    agent, err := s.uc.GetAgent(ctx, req.Id)
    if err != nil {
        return nil, err  // Kratos middleware 自动处理
    }
    return convertAgent(agent), nil
}

// 前端错误处理:
// responded.onSuccess 中检查 response.ok
// 非 200 → throw error with code + message + details
```

### 40.2 Coze-Studio 错误处理

```go
// 自定义 errorx 包
import "github.com/coze-dev/coze-studio/backend/pkg/errorx"

// 创建带错误码的错误
errorx.New(errno.ErrAgentNotExists)
errorx.New(errno.ErrConversationPermissionCode, errorx.KV("msg", "conversation not match"))
errorx.Wrapf(err, "buildToolExecutor failed")

// 错误码体系
type Errno struct {
    Code    int
    Message string
}
// 例: ErrAgentNotExists = 10001
//     ErrConversationPermissionCode = 20001
//     ErrKnowledgeRetrieveExecFailCode = 30001
```

### 40.3 前端 Kratos 错误适配

```typescript
// alova.ts responded.onSuccess
if (!response.ok) {
    const error = new Error(data.message || '请求失败');
    (error as any).code = data.code;
    (error as any).details = data.details;
    throw error;
}
```

---

## 41. 版本管理

### 41.1 Agent 版本管理 (Mindcore)

```go
// biz/agent.go
type AgentVersion struct {
    ID          int64
    AgentID     int64
    Version     string
    ConfigJSON  string   // 快照: 完整配置 JSON
    Status      int      // 1=草稿, 2=已发布, 3=已下线
}

type AgentVersionConfig struct {
    SystemPrompt    string
    Model           string
    ToolsConfig     string
    PluginConfig    string
    DatabaseConfig  string
    KnowledgeConfig string
    WorkflowID      int64
}

// 发布流程:
// 1. 从当前 Agent 配置创建 AgentVersion (快照)
// 2. 设置 Status = 2 (已发布)
// 3. 同步到 App (如果 Agent 关联 App)
```

### 41.2 Workflow 版本管理 (Mindcore)

```go
// biz/workflow.go
type Workflow struct {
    ID              int64
    DraftDefinition string   // 草稿定义 (JSON)
    CurrentVersion  string   // 当前发布版本
    Status          int
}

// WorkflowVersion (Ent Schema)
type WorkflowVersion struct {
    ID          int64
    WorkflowID  int64
    Version     string
    Definition  string   // 版本快照
    Status      int
}
```

### 41.3 Coze-Studio 版本管理

Coze-Studio 有更完整的版本体系:
- **Draft/Online 双轨**: 每个实体有 draft 和 online 两套表
- **PluginDraft / PluginVersion**: 插件草稿与版本
- **ToolDraft / ToolVersion**: 工具草稿与版本
- **SingleAgentPublish**: Agent 发布记录
- **CommitID**: 工作流版本使用 commit hash

---

## 42. Proto/gRPC 服务定义

### 42.1 Mindcore Proto 结构

```
api/mindcore/v1/
├── conversation.proto    // 会话服务
├── knowledge.proto       // 知识库服务
├── agent.proto           // Agent 服务
├── workflow.proto        // 工作流服务
├── resource.proto        // 统一资源服务
├── plugin.proto          // 插件服务
├── run.proto             // 运行记录服务
├── database.proto        // 数据库服务
├── prompt.proto          // Prompt 服务
├── memory.proto          // 记忆变量服务
├── app.proto             // 应用服务
├── project.proto         // 项目服务
├── integration.proto     // 集成服务
└── trace.proto           // 链路追踪服务 (共 14 个)
```

注: 前端 `api_key.ts` 和 `file.ts` 无对应 Proto, 通过自定义 HTTP Handler 或 Resource 服务间接实现。

### 42.2 服务注册 (HTTP + gRPC)

```go
// server/http.go — 14 个 Proto HTTP 注册 + 2 个自定义 Handler
srv.HandleFunc("/v1/conversation/messages/stream", conversationSvc.SendMessageSSE)
srv.HandleFunc("/v1/knowledge/documents/upload", knowledgeSvc.UploadKnowledgeDocumentHTTP)

v1.RegisterAppServiceHTTPServer(srv, appSvc)
v1.RegisterAgentServiceHTTPServer(srv, agentSvc)
v1.RegisterWorkflowServiceHTTPServer(srv, workflowSvc)
v1.RegisterKnowledgeServiceHTTPServer(srv, knowledgeSvc)
v1.RegisterConversationServiceHTTPServer(srv, conversationSvc)
v1.RegisterRunServiceHTTPServer(srv, runSvc)
v1.RegisterResourceServiceHTTPServer(srv, resourceSvc)
v1.RegisterProjectServiceHTTPServer(srv, projectSvc)
v1.RegisterIntegrationServiceHTTPServer(srv, integrationSvc)
v1.RegisterPromptServiceHTTPServer(srv, promptSvc)
v1.RegisterDatabaseServiceHTTPServer(srv, databaseSvc)
v1.RegisterPluginServiceHTTPServer(srv, pluginSvc)
v1.RegisterMemoryVariableServiceHTTPServer(srv, memoryVariableSvc)
v1.RegisterTraceServiceHTTPServer(srv, traceSvc)
```

```go
// server/grpc.go — 12 个 Proto gRPC 注册
// 注: MemoryVariable 和 Trace 仅 HTTP, 无 gRPC 注册
v1.RegisterAppServiceServer(srv, appSvc)
v1.RegisterAgentServiceServer(srv, agentSvc)
v1.RegisterWorkflowServiceServer(srv, workflowSvc)
v1.RegisterKnowledgeServiceServer(srv, knowledgeSvc)
v1.RegisterConversationServiceServer(srv, conversationSvc)
v1.RegisterRunServiceServer(srv, runSvc)
v1.RegisterResourceServiceServer(srv, resourceSvc)
v1.RegisterProjectServiceServer(srv, projectSvc)
v1.RegisterIntegrationServiceServer(srv, integrationSvc)
v1.RegisterPromptServiceServer(srv, promptSvc)
v1.RegisterDatabaseServiceServer(srv, databaseSvc)
v1.RegisterPluginServiceServer(srv, pluginSvc)
```

### 42.3 自定义 Handler 优先级

```go
// 注册顺序: 自定义 Handler → Proto 生成 Handler
// 自定义 Handler 优先匹配 (SSE 流式, 文件上传)
srv.HandleFunc("/v1/conversation/messages/stream", ...)  // 自定义 SSE
srv.HandleFunc("/v1/knowledge/documents/upload", ...)    // 自定义上传
v1.Register*HTTPServer(srv, ...)                                // Proto 生成
```

### 42.4 AIP 过滤与排序

```go
// 使用 go.einride.tech/aip 实现 Google AIP 标准过滤
declarations, _ := filtering.NewDeclarations(
    filtering.DeclareStandardFunctions(),
    filtering.DeclareIdent("title", filtering.TypeString),
    filtering.DeclareIdent("status", filtering.TypeInt),
    filtering.DeclareIdent("created_at", filtering.TypeTimestamp),
)
filter, _ := filtering.ParseFilter(req, declarations)
orderBy, _ := ordering.ParseOrderBy(req)

// 前端调用示例:
// GET /v1/conversations?filter=status=1&order_by=created_at desc&page_size=20
```

---

## 43. Wire 依赖注入

### 43.1 Mindcore Wire 架构

```go
// cmd/mindcore/wire.go
//go:build wireinject

func initApp(*conf.Data, *conf.Server, log.Logger) (*kratos.App, func(), error) {
    panic(wire.Build(
        // 数据层
        data.ProviderSet,
        // 业务层
        biz.ProviderSet,
        // 服务层
        service.ProviderSet,
        // 服务器层
        server.ProviderSet,
        // 基础设施
        infra.ProviderSet,
        // 新 App
        newApp,
    ))
}
```

### 43.2 ProviderSet 清单

```go
// 各层 ProviderSet
data.ProviderSet    = wire.NewSet(
    NewData, NewEntClient, NewDB,
    // 各 Repo 实现
    NewWorkflowRepo, NewAgentRepo, NewConversationRepo, ...
)

biz.ProviderSet     = wire.NewSet(
    NewWorkflowUsecase, NewAgentUsecase, NewConversationUsecase, ...
)

service.ProviderSet = wire.NewSet(
    NewAppService, NewAgentService, NewWorkflowService, ...
)

server.ProviderSet  = wire.NewSet(NewGRPCServer, NewHTTPServer)

infra.ProviderSet   = wire.NewSet(
    runtime.NewEngine, runtime.NewLLMProvider, ...
)
```

### 43.3 wire_gen.go (自动生成)

Wire 生成 `wire_gen.go`, 包含完整的依赖注入代码。所有构造函数调用顺序由 Wire 自动推导。

---

## 44. 开发工具与构建

### 44.1 Mindcore 构建

```bash
# 后端
go build ./cmd/mindcore/           # 编译
go run ./cmd/mindcore/             # 运行
wire ./cmd/mindcore/               # 重新生成依赖注入

# 前端
cd web/
pnpm install                       # 安装依赖
pnpm dev                           # 开发服务器 (Vite)
pnpm build                         # 生产构建
```

### 44.2 Coze-Studio 构建

```bash
# 后端
go build ./backend/                # 编译
go run ./backend/main.go           # 运行

# 前端 (Rush monorepo)
cd frontend/
rush install                       # 安装依赖
rush build                         # 构建所有包
rush dev                           # 开发服务器 (Rsbuild)
```

### 44.3 代码质量工具

| 工具 | Mindcore | Coze-Studio |
|------|----------|-------------|
| Linter | oxlint | ESLint |
| Formatter | oxfmt | Prettier |
| 测试 | go test + vitest | go test + vitest |
| 类型检查 | TypeScript strict | TypeScript strict |
| 依赖注入 | Wire | Wire |
| ORM 代码生成 | ent generate | GORM gen |

---

## 45. Mindcore SSE 后端实现细节

### 45.1 SendMessageSSE Handler

```go
// service/conversation.go
func (s *ConversationService) SendMessageSSE(w http.ResponseWriter, r *http.Request) {
    // 1. 解析 conversation_id (URL 路径提取)
    // 2. 解析请求体 (content, content_type, model, think, search, knowledge_bases)
    // 3. 设置 SSE 响应头
    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    w.Header().Set("Connection", "keep-alive")
    w.Header().Set("X-Accel-Buffering", "no")  // 禁用 nginx 缓冲

    // 4. 创建 event channel, 启动 goroutine
    eventCh := make(chan biz.StreamEvent)
    go s.uc.SendMessageStreamToChannel(r.Context(), conversationID, content, contentType, eventCh)

    // 5. 循环消费事件, 写入 SSE
    for event := range eventCh {
        if event.Type == "complete" {
            sendSSEComplete(w)  // event: complete\ndata: [DONE]\n\n
            continue
        }
        sendSSEEvent(w, event.Type, sseData)  // event: {type}\ndata: {json}\n\n
    }
}
```

### 45.2 StreamEvent 到 SSE 映射

```go
type StreamEvent struct {
    Type    string  // thinking | content | tool_call | tool_result | error | complete
    Content string
}

// 写入格式:
// event: content\n
// data: {"id":"conversation-123","type":"content","content":{"type":"text","message":"Hello"}}\n\n
```

### 45.3 与 Coze-Studio SSE 对比

| 维度 | Coze-Studio | Mindcore |
|------|-------------|----------|
| SSE 库 | hertz-contrib/sse | 原生 http.Flusher |
| 事件格式 | RunStreamResponse (复杂) | sseResponseData (简单) |
| 事件类型 | Ack/MessageDelta/Completed/Error/StreamDone | thinking/content/tool_call/tool_result/error/complete |
| 消息模型 | ChatMessage (50+ 字段) | Message (7 字段) |
| 流式模式 | eino StreamReader → SSE channel | eino StreamReader → biz.StreamEvent channel |
| 中断支持 | 有 (InterruptEvent) | 无 |

---

## 46. 遗留差异与技术债

### 46.1 Mindcore 未实现的 Coze-Studio 功能

| 功能 | Coze-Studio | Mindcore 状态 |
|------|-------------|---------------|
| Multi-Agent 模式 | MultiMode | 未实现 |
| 变量系统 | VariablesMeta (会话/用户级) | 未实现 |
| Onboarding | 开场白 + 推荐问题 | 未实现 |
| 快捷命令 | ShortcutCommand | 未实现 |
| 工具预调用 | PreCallTools | 未实现 |
| 中断/恢复 | compose.InterruptAndRerunErr | 未实现 |
| 子工作流 | SubWorkflow 节点 | 前端占位, 后端未实现 |
| 代码执行 | Python/JS 沙箱 | 前端占位, 后端未实现 |
| Loop 节点 | compose 循环 | 前端占位, 后端未实现 |
| 插件执行 | HTTP/MCP/Custom 调用 | Schema 定义, 执行未实现 |
| NL2SQL | 自然语言转 SQL | 未实现 |
| 向量检索 | dense+sparse 混合嵌入 | 未实现 (仅关键词搜索) |
| Rerank | Reranker 接口 | 未实现 |
| Token 统计 | TokenCollector 树形追踪 | 基础 token_usage_json |
| 多模态输入 | 图片/文件/音频/视频 | 仅文本 |
| 数据库节点 | Query/Insert/Update/Delete/CustomSQL | 前端占位, 后端未实现 |
| Chatflow 模式 | ChatflowRole 对话流 | ChatflowRole Schema 有, 逻辑未实现 |

### 46.2 技术债清单

1. **工作流引擎**: 自建引擎缺少中断恢复、子工作流、并行执行
2. **知识库**: 仅关键词搜索, 缺少向量检索、Rerank、NL2SQL
3. **插件系统**: Schema 定义完整但执行器未实现
4. **认证**: 依赖网关层, Mindcore 自身无认证中间件
5. **多模态**: 仅支持文本输入输出
6. **测试**: 单元测试覆盖不足

### 46.3 推荐优化路径

```
Phase 1 (当前): 基础对话 + 工作流 (7 节点) + 知识库 (关键词)
    │
Phase 2 (短期): 向量检索 (pgvector) + Rerank + 插件执行 (HTTP)
    │
Phase 3 (中期): 子工作流 + 中断恢复 + 代码执行沙箱 + 多模态
    │
Phase 4 (长期): Multi-Agent + 变量系统 + NL2SQL + Chatflow
```

---

## 47. Mindcore Integration 系统

### 47.1 架构概述

Mindcore 的 Integration 系统是 Coze-Studio 插件系统的简化替代方案。Coze-Studio 使用 `Plugin → Tool → Invocation` 三层模型，Mindcore 将其扁平化为 `Integration → ConnectionTester` 两层。

### 47.2 12 种集成类型

```
Category: internal (核心能力)
├── llm              — 大语言模型 (OpenAI / Anthropic / 本地)
├── image_gen        — 图像生成 (DALL-E / Stable Diffusion)
├── speech           — 语音合成/识别 (TTS / ASR)
├── web_search       — 联网搜索
└── content_processing — 多模态内容处理

Category: external (外部平台)
├── feishu           — 飞书机器人/消息推送
├── wechat           — 微信公众号
├── wecom            — 企业微信
├── email            — SMTP 邮件发送
└── figma            — 设计分析与资源导出

Category: git (代码托管)
├── github           — GitHub 代码仓库同步
└── gitlab           — GitLab 代码仓库同步
```

### 47.3 Config/Secret 分离设计

每种集成类型都有独立的 Config（非敏感）和 Secret（敏感）结构体：

```go
// 以 LLM 为例
type LLMConfig struct {
    BaseURL string        `json:"base_url"`    // API 基础 URL
    Models  []ModelConfig `json:"models"`      // 模型列表
    Timeout int           `json:"timeout"`     // 超时时间（秒）
}

type LLMSecret struct {
    APIKey string `json:"api_key"`         // API Key
    OrgID  string `json:"org_id,omitempty"` // Organization ID（可选）
}

// ModelConfig 包含模型能力声明
type ModelConfig struct {
    Name         string `json:"name"`
    MaxTokens    int    `json:"max_tokens"`
    ThinkingMode bool   `json:"thinking_mode"` // 思考模式
    ImageSupport bool   `json:"image_support"` // 图片输入
    ToolCalling  bool   `json:"tool_calling"`  // 工具调用
}
```

存储层 Config 和 Secret 分开为两个字段，前端展示时只读取 Config，Secret 仅在连接测试和实际调用时使用。

### 47.4 Integration Catalog（内置目录）

`GetIntegrationCatalog()` 返回所有 12 种集成的定义（不持久化），包含：
- `IntegrationType` — 类型标识符
- `Name` / `Description` — 中文名称和描述
- `Category` — internal/external/git
- `Provider` — 提供商标识
- `Configurable` — 是否可配置
- `ConfigSchema` / `SecretSchema` — 通过 `toJSONSchema()` 反射生成的 JSON Schema

`toJSONSchema()` 使用 `reflect` 遍历结构体字段，根据 `json` tag 和类型推断生成 SchemaField 数组。

### 47.5 ConnectionTester 模式

```go
type ConnectionTester interface {
    Test(ctx context.Context, config string, secret string) (bool, string, error)
}
```

目前仅实现了 `LLMConnectionTester`：

```
Test 流程:
1. 解析 Config → LLMConfig (base_url, models, timeout)
2. 解析 Secret → LLMSecret (api_key)
3. 验证必填字段 (base_url, api_key)
4. HTTP GET {base_url}/v1/models
   Header: Authorization: Bearer {api_key}
5. 2xx → success, 其他 → failure (含 body 前 200 字符)
```

`TestConnectionWithTimeout()` 包装 10 秒超时 context，测试完成后更新 Integration.Status：
- 成功 → `StatusConfigured` (1)
- 失败 → `StatusError` (3)

### 47.6 状态机

```
StatusUnconfigured (0) ──配置──→ StatusConfigured (1)
StatusConfigured (1)   ──禁用──→ StatusDisabled (2)
StatusConfigured (1)   ──测试失败──→ StatusError (3)
StatusError (3)        ──重新配置──→ StatusConfigured (1)
StatusDisabled (2)     ──启用──→ StatusConfigured (1)
```

### 47.7 与 Coze-Studio 对比

| 维度 | Coze-Studio | Mindcore |
|------|-------------|----------|
| 模型 | Plugin → Tool → Invocation | Integration → ConnectionTester |
| 插件类型 | HTTP / MCP / Custom / SaaS | 12 种固定类型 |
| 认证 | None / ServiceAPIToken / OAuth (中断流) | Bearer Token (HTTP Header) |
| 执行器 | 4 种执行场景, 3 种响应策略 | 仅连接测试, 无实际执行 |
| OAuth | compose.InterruptAndRerunErr 中断 | 未实现 |
| 工具发现 | 动态获取工具列表 | 静态 Catalog |

---

## 48. App/Project 管理

### 48.1 App 实体

```go
// Ent Schema: app table
type App struct {
    ID                  int64      // 应用ID
    ProjectID           *int64     // 所属项目ID (可选)
    Name                string     // 应用名称
    Description         string     // 应用描述
    IconURI             string     // 应用图标URI
    OwnerID             int64      // 所有者ID
    Status              int        // 1草稿 2已发布 3已下线 4已删除
    DefaultWorkflowID   *int64     // 默认工作流ID
    PublishedVersion    int        // 已发布版本号
}
```

**Mixin**: TimeMixin + TenantMixin + SoftDeleteMixin

**索引**: `(tenant_id, owner_id)`, `(tenant_id, status)`

### 48.2 App 的 7 个 Edge

```
App
├── → AppReleaseRecord              (发布记录)
├── → AppConversationTemplateDraft   (对话模板-草稿)
├── → AppConversationTemplateOnline  (对话模板-线上)
├── → AppDynamicConversationDraft    (动态对话-草稿)
├── → AppDynamicConversationOnline   (动态对话-线上)
├── → AppStaticConversationDraft     (静态对话-草稿)
└── → AppStaticConversationOnline    (静态对话-线上)
```

6 种对话模板按 2 个维度分类：
- **版本**: Draft (草稿) / Online (线上)
- **模式**: Static (静态) / Dynamic (动态) / Template (模板)

### 48.3 与 Coze-Studio 对比

Coze-Studio 的 App 模型更复杂：
- `ConnectorID` — 渠道标识 (API/Web/飞书/微信等)
- `AppMode` — agent / workflow / multi_agent
- `ModelInfo` — 绑定的模型配置
- `VariablesMeta` — 会话/用户级变量
- `OnboardingInfo` — 开场白 + 推荐问题
- `ShortcutCommands` — 快捷命令
- `Version` — 版本号 + 版本类型
- `PublishedAt` — 发布时间

Mindcore 简化了 App 模型，去除了渠道绑定、多模式、变量系统等复杂功能。

---

## 49. 对话流模板系统 (ChatflowRole)

### 49.1 ChatflowRole Schema

```go
type ChatflowRole struct {
    ID             int64   // 角色ID
    WorkflowID     int64   // 工作流ID (外键)
    RoleName       string  // 角色名称
    RoleConfigJSON string  // 角色配置 (JSON, Text 类型)
}
```

**Mixin**: TimeMixin + TenantMixin + SoftDeleteMixin

**索引**: `(tenant_id, workflow_id)`, `(role_name)`

**Edge**: `ChatflowRole → Workflow` (多对一, Required)

### 49.2 Chatflow 模式说明

Chatflow 是 Coze-Studio 中一种特殊的工作流模式，将工作流节点映射为对话角色。每个角色可以：
- 拥有独立的系统提示词
- 绑定特定的知识库
- 配置输出格式
- 管理对话上下文

Mindcore 的 ChatflowRole 仅为 Schema 定义，业务逻辑尚未实现。

### 49.3 6 种对话模板

| 模式 | Draft 表 | Online 表 | 说明 |
|------|----------|-----------|------|
| Static | app_static_conversation_draft | app_static_conversation_online | 固定对话流程 |
| Dynamic | app_dynamic_conversation_draft | app_dynamic_conversation_online | 动态生成对话 |
| Template | app_conversation_template_draft | app_conversation_template_online | 可复用模板 |

每种模板都包含 `template_name`、`template_json`、`status` 字段，支持草稿/线上双轨。

---

## 50. 资源复制系统 (ResourceCopyTask)

### 50.1 Schema 定义

```go
type ResourceCopyTask struct {
    ID           int64   // 任务ID
    SourceID     int64   // 源资源ID
    TargetID     int64   // 目标资源ID
    CopyType     string  // 复制类型 (如 "workflow", "knowledge", "agent")
    Status       int     // 1待执行 2执行中 3已完成 4失败
    Progress     int     // 进度 (百分比 0-100)
    ErrorMessage string  // 错误信息
    CreatedBy    int64   // 创建者ID
}
```

**Mixin**: TimeMixin + TenantMixin + SoftDeleteMixin

**索引**: `(tenant_id, source_id)`, `(status)`

### 50.2 状态机

```
StatusPending (1) ──开始执行──→ StatusRunning (2)
StatusRunning (2) ──完成──→ StatusCompleted (3)
StatusRunning (2) ──失败──→ StatusFailed (4)
StatusFailed (4)  ──重试──→ StatusRunning (2)
```

### 50.3 与 Coze-Studio 对比

Coze-Studio 使用 `ResourceCopyTask` + `ResourceCopyRecord` 两层模型：
- `ResourceCopyTask` — 任务级 (源 → 目标)
- `ResourceCopyRecord` — 记录级 (每个资源项的复制状态)

Mindcore 扁平化为单表，通过 `progress` 字段追踪整体进度。缺少记录级细粒度追踪。

---

## 51. Trace / 可观测性

### 51.1 TraceSpan 模型

```go
type TraceSpan struct {
    ID             int64     // 主键
    TenantID       int64     // 租户 ID
    TraceID        string    // 链路 ID (全局唯一)
    SpanID         string    // 跨度 ID
    ParentSpanID   string    // 父跨度 ID (空 = root span)
    NodeID         string    // 工作流节点 ID
    Operation      string    // 操作名称 (如 "llm.chat", "knowledge.retrieve")
    TagsJSON       string    // 标签 (JSON, 扩展字段)
    DurationMs     int64     // 耗时 (毫秒)
    StatusCode     int32     // 状态码 (0=OK, 非0=Error)
    ErrorMessage   string    // 错误信息
    CreatedAt      time.Time
    UpdatedAt      time.Time
}
```

### 51.2 Trace 树结构

```
trace_id: "abc-123" (一次对话/工作流执行)
├── span_id: "s1" (root) ── operation: "conversation.send_message"
│   ├── span_id: "s2" ── parent: "s1" ── operation: "knowledge.retrieve"
│   ├── span_id: "s3" ── parent: "s1" ── operation: "llm.chat"
│   └── span_id: "s4" ── parent: "s1" ── operation: "workflow.execute"
│       ├── span_id: "s5" ── parent: "s4" ── operation: "node.llm"
│       └── span_id: "s6" ── parent: "s4" ── operation: "node.condition"
```

### 51.3 API 接口

```go
type TraceService struct {
    GetTraceSpan(ctx, id) (*TraceSpan, error)
    ListTraceSpans(ctx, opts...) ([]*TraceSpan, error)
}
```

分页使用 `ListOffset` / `ListLimit` 通用选项。

### 51.4 与 Coze-Studio 对比

Coze-Studio 的 Token 统计系统更完善：
- `TokenCollector` — 树形结构收集每层 token 消耗
- `TokenUsage` — prompt_tokens + completion_tokens + total_tokens
- 每个 LLM 节点自动上报 token 使用量

Mindcore 的 TraceSpan 仅记录操作级 span，token 统计通过 `token_usage_json` 字段在消息级别存储，无树形汇总。

---

## 52. Coze-Studio SearchStore 与 Rerank 基础设施

### 52.1 SearchStore 抽象层

```go
type SearchStore interface {
    indexer.Indexer     // 写入: Store(ctx, docs, opts)
    retriever.Retriever // 检索: Retrieve(ctx, query, opts)
    Delete(ctx, ids)    // 删除
}
```

SearchStore 统一了向量存储和文本存储的接口，支持 4 种后端实现：

| 后端 | 类型 | 说明 |
|------|------|------|
| Elasticsearch | 文本存储 | 全文检索 + BM25 排序 |
| Milvus | 向量存储 | Dense/Sparse 混合检索 |
| OceanBase | 混合存储 | SQL + 向量一体化 |
| VikingDB | 向量存储 | 字节自研, dense+sparse |

### 52.2 Manager 接口

```go
type Manager interface {
    Create(ctx, req *CreateRequest) error   // 创建集合
    Drop(ctx, req *DropRequest) error       // 删除集合
    GetType() SearchStoreType               // "vector" / "text"
    GetSearchStore(ctx, collectionName) (SearchStore, error)
}
```

Manager 负责集合生命周期管理，SearchStore 负责数据读写。

### 52.3 字段类型系统

```go
type FieldType int64
const (
    FieldTypeInt64        FieldType = 1
    FieldTypeText         FieldType = 2
    FieldTypeDenseVector  FieldType = 3  // 密集向量
    FieldTypeSparseVector FieldType = 4  // 稀疏向量
)
```

内置字段：`id` (int64), `creator_id` (int64), `text_content` (string)。

### 52.4 查询 DSL

```go
type DSL struct {
    Op    Op          // eq / ne / like / in / and / or
    Field string
    Value interface{} // 基础类型 或 []*DSL (嵌套)
}
```

支持嵌套布尔逻辑，用于检索时的元数据过滤。

### 52.5 检索选项

```go
// 索引选项
WithIndexerPartitionKey(key)   // 分区键
WithPartition(partition)       // 分区值 (数据分片)
WithIndexingFields(fields)     // 索引字段
WithProgressBar(pb)            // 进度条

// 检索选项
WithMultiMatch(fields, query)  // 多字段匹配
WithRetrieverPartitionKey(key) // 分区键
WithPartitions(partitions)     // 分区值列表
```

`MultiMatch` 支持跨字段查询，`Partition` 实现数据分片（多租户隔离）。

### 52.6 Reranker 接口与实现

```go
type Reranker interface {
    Rerank(ctx, req *Request) (*Response, error)
}

type Request struct {
    Query string
    Data  [][]*Data   // 多路召回结果 (每路一个 []*Data)
    TopN  *int64
}

type Data struct {
    Document *schema.Document
    Score    float64
}
```

**两种 Reranker 实现**：

| 实现 | 算法 | 说明 |
|------|------|------|
| RRF (Reciprocal Rank Fusion) | `score = 1 / (rank + k)`, k=60 | 默认实现, 无需外部服务 |
| VikingDB Reranker | 模型打分 | 字节自研, 需配置 API |

**RRF 算法细节**：
```
对每路召回结果按排名计算分数: score = 1.0 / (rank + 60)
同一文档取最高分 (跨路去重)
按分数降序排列, 取 TopN
```

### 52.7 RAG 检索链路 (Coze-Studio 完整流)

```
用户 Query
    │
    ▼
QueryRewrite (查询改写)
    │
    ▼
Parallel (并行召回)
├── VectorRetrieve ── dense + sparse 混合检索
├── ESRetrieve ── 全文检索 (BM25)
├── NL2SQLRetrieve ── 自然语言转 SQL
└── PassRequestContext ── 透传上下文
    │
    ▼
Rerank (重排序) ── RRF / VikingDB
    │
    ▼
PackResults (打包结果)
    │
    ▼
TopN Documents → LLM Context
```

Mindcore 当前仅实现关键词搜索，缺少向量检索、Rerank、NL2SQL 三个环节。Phase 2 计划引入 pgvector + RRF Rerank。

---

## 53. Coze-Studio CrossDomain 层详解

### 53.1 设计目的

CrossDomain 层解决领域间循环依赖问题。每个领域 (agent, workflow, knowledge, plugin, ...) 定义自己的实体和仓储接口，但需要调用其他领域时，通过 CrossDomain 接口解耦。

**核心原则:** Requests and responses must not reference domain entities and can only use models under `api/model/crossdomain`.

### 53.2 16 个 CrossDomain 模块

```
crossdomain/
├── agent/          # Agent 执行接口 (StreamExecute, ObtainAgentByIdentity)
├── agentrun/       # AgentRun 记录接口
├── app/            # 应用管理接口
├── connector/      # 渠道/连接器接口
├── conversation/   # 会话管理接口 (GetCurrent, Create, ClearHistory)
├── database/       # 数据库操作接口
├── datacopy/       # 数据复制接口
├── knowledge/      # 知识库接口 (Retrieve, Store, Delete, MGetSlice)
├── message/        # 消息管理接口
├── permission/     # 权限校验接口
├── plugin/         # 插件服务接口 (ExecuteTool, BindAgentTools, MGetTools)
├── search/         # 搜索接口
├── upload/         # 文件上传接口
├── user/           # 用户信息接口
├── variables/      # 变量管理接口 (Get/SetVariableInstance, GetVariablesMeta)
└── workflow/       # 工作流接口 (StreamExecute, SyncExecute, ReleaseApplication)
```

### 53.3 接口模式 (Singleton + DefaultSVC)

每个 CrossDomain 模块使用相同模式:

```go
type Knowledge interface {
    Retrieve(ctx, req) (*RetrieveResponse, error)
    Store(ctx, req) (*StoreResponse, error)
    Delete(ctx, req) (*DeleteResponse, error)
    // ...
}

var defaultSVC Knowledge

func DefaultSVC() Knowledge { return defaultSVC }
func SetDefaultSVC(svc Knowledge) { defaultSVC = svc }
```

- `DefaultSVC()` 全局单例, 供 Application 层调用
- `SetDefaultSVC()` 在启动时注入具体实现 (Domain 层的 Service)
- 模块通过 `go:generate mockgen` 生成 mock 用于测试

### 53.4 关键接口详解

**Agent CrossDomain:**
```go
type SingleAgent interface {
    StreamExecute(ctx, runtime *AgentRuntime) (*StreamReader[*AgentEvent], error)
    ObtainAgentByIdentity(ctx, identity *AgentIdentity) (*SingleAgent, error)
    GetSingleAgentDraft(ctx, agentID int64) (*SingleAgent, error)
}

type AgentRuntime struct {
    AgentVersion, UserID string
    AgentID, ConversationId, SpaceID, ConnectorID int64
    IsDraft          bool
    PreRetrieveTools []*agentrun.Tool
    CustomVariables  map[string]string
    HistoryMsg       []*schema.Message
    Input            *schema.Message
    ResumeInfo       *ResumeInfo
}
```

**Workflow CrossDomain:**
```go
type Workflow interface {
    StreamExecute(ctx, config ExecuteConfig, input map[string]any) (*StreamReader[*Message], error)
    SyncExecuteWorkflow(ctx, config ExecuteConfig, input map[string]any) (*WorkflowExecution, TerminatePlan, error)
    StreamResume(ctx, req *ResumeRequest, config ExecuteConfig) (*StreamReader[*Message], error)
    ReleaseApplicationWorkflows(ctx, appID int64, config *ReleaseWorkflowConfig) ([]*ValidateIssue, error)
    WorkflowAsModelTool(ctx, policies []*GetPolicy) ([]ToolFromWorkflow, error)
}
```

**Plugin CrossDomain:**
```go
type PluginService interface {
    ExecuteTool(ctx, req *ExecuteToolRequest, opts ...ExecuteToolOpt) (*ExecuteToolResponse, error)
    BindAgentTools(ctx, agentID int64, bindTools []*BindToolInfo) error
    MGetAgentTools(ctx, req *MGetAgentToolsRequest) ([]*ToolInfo, error)
    MGetDraftTools/MGetOnlineTools/MGetVersionTools(...)
    PublishAPPPlugins(ctx, req) (*PublishAPPPluginsResponse, error)
}

type InvokableTool interface {
    Info(ctx) (*schema.ToolInfo, error)
    PluginInvoke(ctx, argumentsInJSON string, cfg ExecuteConfig) (string, error)
}
```

### 53.5 Mindcore 对比

Mindcore 无 CrossDomain 层。所有共享模型直接放在 `biz` 包内，通过 Wire 依赖注入解决循环依赖。简化了代码结构，但增加了 biz 包的复杂度。

---

## 54. Mindcore Pinia Store 详解

### 54.1 Store 架构

```
web/src/store/modules/
├── user.ts           # 用户认证状态 (useUserStore)
├── chat.ts           # 聊天配置状态 (useChatStore)
├── asyncRoute.ts     # 动态路由状态 (useAsyncRouteStore)
├── designSetting.ts  # 主题设置 (useDesignSettingStore)
├── tabsView.ts       # 标签页管理 (useTabsViewStore)
├── projectSetting.ts # 项目配置
├── dict.ts           # 字典数据
└── i18n.ts           # 国际化
```

### 54.2 useUserStore (用户认证)

```typescript
// store ID: 'app-member'
interface IUserState {
    token: string;           // JWT access token
    username, realName, avatar: string;
    permissions: string[];
    info: UserInfoState | null;    // 用户详情
    config: ConfigState | null;    // 系统配置
    loginConfig: LoginConfigState | null;  // 登录配置
}
```

**核心方法:**
- `login(userInfo)` → POST /core/v1/auth/login → 存储 access_token + refresh_token (30天过期)
- `refreshAccessToken()` → POST /core/v1/auth/refresh → 刷新 token
- `GetInfo()` → GET /core/v1/account/profile → 填充用户信息
- `GetConfig()` → fetchGroupConfig(BASIC) → 系统配置
- `LoadLoginConfig()` → getPublicLoginConfig() → 登录页配置
- `logout()` → POST /core/v1/auth/logout → 清除本地状态

**Token 存储:** localStorage, 30 天过期

### 54.3 useChatStore (聊天配置)

```typescript
// store ID: 'chat'
interface ChatConfig {
    model: string;               // 默认 'gpt-4-turbo'
    enableThinking: boolean;     // 思维链
    enableSearch: boolean;       // 联网搜索
    enableDeepResearch: boolean; // 深度研究
    knowledgeBases: string[];    // 关联知识库
    chatMode: 'normal' | 'agent'; // 对话模式
}
```

**配置来源优先级:**
1. 后端会话 `context_json` (最高)
2. 系统默认配置 `CONFIG_GROUP_AGENT`
3. 代码内 `DEFAULT_CONFIG` (最低)

**同步机制:** `debounce(1s)` 将配置变更同步到后端 `UpdateConversation(id, { context_json })`

### 54.4 useAsyncRouteStore (动态路由)

```typescript
// store ID: 'app-async-route'
interface IAsyncRouteState {
    menus: RouteRecordRaw[];        // 菜单
    routers: any[];                 // 全部路由
    addRouters: any[];              // 动态添加的路由
    keepAliveComponents: string[];  // 缓存组件
    isDynamicAddedRoute: boolean;   // 是否已添加
}
```

**两种路由模式:**
- `BACK` 模式: 从后端 API 获取菜单 → `generatorDynamicRouter()`
- 前端模式: 从 `asyncRoutes` 过滤 → 按 permissions 权限匹配

### 54.5 useDesignSettingStore (主题)

```typescript
// store ID: 'app-design-setting'
interface DesignSettingState {
    darkTheme: boolean | null;  // null=跟随系统, true=暗色, false=亮色
    appTheme: string;           // 当前主题色
    appThemeList: string[];     // 可选主题列表
    radius: number;             // 圆角 (默认 0.5)
}
```

使用 `persist: true` 自动持久化到 localStorage。

### 54.6 useTabsViewStore (标签页)

```typescript
// store ID: 'app-tabs-view'
interface ITabsViewState {
    tabsList: RouteItem[];  // 打开的标签页
    signal: string;         // 关闭信号: 1刷新 2关闭当前 3关闭其他 4关闭全部
}
```

**白名单路由:** login, error, redirect 不加入标签页。

**操作:** addTabs, closeLeftTabs, closeRightTabs, closeOtherTabs, closeCurrentTab, closeAllTabs

---

## 55. Ent Migration 机制

### 55.1 自动生成

Ent 每次 `go generate ./ent` 自动生成 `ent/migrate/` 目录:

```
ent/migrate/
├── migrate.go    # Schema 迁移 API (Create, WriteTo)
└── schema.go     # 表定义 (Tables 数组)
```

### 55.2 迁移选项

```go
// 4 个迁移选项
WithGlobalUniqueID  // 每个实体分配 1<<32 范围 ID (不适合已有表)
WithDropColumn      // 删除旧列 (默认 false)
WithDropIndex       // 删除旧索引 (推荐配合 UNIQUE INDEX 使用)
WithForeignKeys     // 创建外键 (默认 true)
```

### 55.3 迁移方式

```go
// 方式 1: 自动迁移 (启动时)
client.Schema.Create(ctx)
    → migrate.Create(ctx, Tables)
    → schema.NewMigrate(drv).Create(ctx, tables...)

// 方式 2: 输出 SQL (开发时)
client.Schema.WriteTo(ctx, os.Stdout)
    → 输出 DDL 到 stdout, 不执行
```

### 55.4 Mindcore 迁移实践

Mindcore 使用 `client.Schema.Create(ctx)` 在服务启动时自动迁移。Ent 会:
1. 对比现有表结构与 Schema 定义
2. 生成 ALTER TABLE 语句 (添加列、索引)
3. 不删除列 (除非启用 WithDropColumn)
4. 不删除索引 (除非启用 WithDropIndex)

**注意:** 生产环境建议使用 `WriteTo` 生成 SQL, 人工审核后执行。

---

## 56. 部署架构

### 56.1 服务拓扑

```
┌─────────────────────────────────────────────────────┐
│                    Nginx / Gateway                    │
├──────────┬──────────┬──────────┬──────────────────────┤
│  Core    │ MindCore │ Message  │     Storage          │
│  :8300   │  :8400   │  :8500   │     :8103            │
│  gRPC    │  gRPC    │  gRPC    │     gRPC             │
│  :9300   │  :9400   │  :9500   │     :9103            │
├──────────┴──────────┴──────────┴──────────────────────┤
│              共享基础设施                               │
│  PostgreSQL :5432 │ Redis :6379 │ etcd :2379         │
│  OpenFGA :8080    │ Qdrant :6333 │ RustFS :9000      │
└─────────────────────────────────────────────────────┘
```

### 56.2 Docker Compose 分层

**基础设施层 (docker-compose.yaml):**

| 服务 | 镜像 | 端口 | 用途 |
|------|------|------|------|
| etcd | kubesphere/etcd:3.6.4-0 | 2379, 2380 | 服务注册发现 |
| postgres | postgres:17 | 5432 | 主数据库 |
| openfga | openfga/openfga:latest | 8080, 8081, 3000 | 权限引擎 (FGA) |
| qdrant | qdrant/qdrant:latest | 6333 | 向量数据库 |
| rustfs | rustfs/rustfs:latest | 9000 | 对象存储 (S3 兼容) |
| redis | redis:8.0.2 | 6379 | 缓存 |

**应用层 (docker-compose.apps.yaml):**

| 服务 | HTTP 端口 | gRPC 端口 | Worker ID | 依赖 |
|------|-----------|-----------|-----------|------|
| core | 8300 | 9300 | 1 | postgres, redis, openfga |
| mindcore | 8400 | 9400 | 2 | postgres, redis |
| message | 8500 | 9500 | 3 | postgres, redis |
| storage | 8103 | 9103 | 4 | postgres, rustfs |

### 56.3 配置管理

每个服务通过 `generated-configs/{service}/` 目录挂载配置文件 (只读):
```
generated-configs/
├── core/        # Core 服务配置 (YAML)
├── mindcore/    # MindCore 服务配置
├── message/     # Message 服务配置
└── storage/     # Storage 服务配置
```

### 56.4 网络隔离

所有服务通过 `cool-platform-net` bridge 网络通信。服务间使用 Docker DNS 解析 (如 `postgres:5432`, `redis:6379`)。

### 56.5 环境变量

关键环境变量通过 `.env` 文件或 Docker Compose `environment` 注入:

| 变量 | 默认值 | 说明 |
|------|--------|------|
| POSTGRES_USER | postgres | 数据库用户 |
| POSTGRES_PASSWORD | REPLACE_ME | 数据库密码 |
| POSTGRES_DB | core | 默认数据库 |
| REDIS_PASSWORD | 123456 | Redis 密码 |
| QDRANT_API_KEY | (无) | Qdrant API Key |
| IDGEN_WORKER_ID | (各服务不同) | 分布式 ID 生成器 Worker ID |
| IMAGE_REGISTRY | cool-platform | 镜像仓库地址 |
| IMAGE_TAG | latest | 镜像标签 |

---

**更新时间**: 2026-05-17 03:18:00
