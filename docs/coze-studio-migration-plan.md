# Coze-Studio 后端迁移到 MindCore 计划

> **已过时**：排期与 OUT/DIFF 清单请以 **[module/mindcore/coze-migration-plan-v2.md](./module/mindcore/coze-migration-plan-v2.md)** 为准。本文保留作历史参考。

## 项目背景

将 `/Users/anqiang/Desktop/project/coze-studio` 后端服务迁移到 `cool-platform` 的 `mindcore` 服务中。

### 源项目架构（Coze-Studio）

| 层级 | 目录 | 说明 |
|------|------|------|
| Domain | `backend/domain/` | 业务逻辑核心（DDD 领域层） |
| Application | `backend/application/` | 应用服务、用例编排 |
| API | `backend/api/` | HTTP handlers、路由 |
| Infra | `backend/infra/` | 基础设施实现 |
| CrossDomain | `backend/crossdomain/` | 跨域关注点 |

**技术栈**：Hertz + GORM + NSQ + MySQL + Redis + Elasticsearch + Milvus + MinIO + etcd

### 目标项目架构（MindCore）

| 层级 | 目录 | 说明 |
|------|------|------|
| Service | `internal/service/` | HTTP/gRPC handlers |
| Biz | `internal/biz/` | 业务逻辑 |
| Data | `internal/data/` | 数据层 + ENT ORM |

**技术栈**：Kratos v2.8.0 + ENT + PostgreSQL + Redis + Qdrant + Hatchet + MinIO

---

## 技术栈变更

| 组件 | Coze-Studio | MindCore | 变更原因 |
|------|-------------|----------|----------|
| HTTP 框架 | Hertz | Kratos | 统一项目框架 |
| ORM | GORM | ENT | 统一 ORM，代码生成 |
| 数据库 | MySQL | PostgreSQL | 功能更强，JSONB 原生支持 |
| 消息队列 | NSQ | Hatchet | 支持工作流编排，Web UI 监控 |
| 搜索引擎 | Elasticsearch | PostgreSQL 全文搜索 | 简化架构，基础搜索够用 |
| 向量数据库 | Milvus | Qdrant | 部署简单，性能优秀 |
| 对象存储 | MinIO | MinIO（复用 Storage 服务） | 不单独实现，通过 Storage 服务 API 调用 |
| 分布式数据库 | OceanBase | 不需要 | 保持单机 PostgreSQL |

---

## 模块对比分析

### Domain 模块映射

| Coze-Studio Domain | MindCore 对应 | 迁移策略 |
|---------------------|--------------|----------|
| agent | agent.go + shortcutcommand.go | Schema 已存在，需增强业务逻辑 |
| app | app.go | Schema 已存在，需增强 |
| connector | integration.go | 重命名映射 |
| conversation | conversation.go | Schema 已存在，需增强 |
| datacopy | datacopytask.go | Schema 已存在，需增强业务逻辑 |
| knowledge | knowledge.go | Schema 已存在，需增强 |
| memory | memoryvariable.go | Schema 已存在，需增强 |
| openauth | - | 暂不实现，可复用 Core 服务 OAuth |
| permission | - | 新增 |
| plugin | plugin.go + pluginoauthauth.go | Schema 已存在，需增强 |
| prompt | prompt.go | Schema 已存在，需增强 |
| search | - | 暂不实现，用 PostgreSQL 全文搜索 + Qdrant 替代 |
| shortcutcmd | shortcutcommand.go | Schema 已存在，需增强业务逻辑 |
| template | template.go | Schema 已存在，需增强业务逻辑 |
| upload | Storage 服务 | 复用 Storage 服务，不单独实现 |
| user | Core 服务 | 用户管理归属 Core，MindCore 通过 API 调用 |
| workflow | workflow.go | Schema 已存在，需增强 |

### Infra 模块映射

| Coze-Studio Infra | MindCore 状态 | 迁移策略 |
|--------------------|---------------|----------|
| cache | Redis 已配置 | 适配接口 |
| checkpoint | - | 新增 |
| coderunner | - | 新增（Docker 容器） |
| document | Storage 服务已有 | 复用 Storage 服务 API |
| dynconf | - | 新增 |
| embedding | - | 新增（Qdrant 客户端） |
| es | - | 不需要，用 PostgreSQL 全文搜索替代 |
| eventbus | - | 新增（Hatchet） |
| idgen | - | 新增 |
| imagex | - | 新增 |
| oceanbase | - | 不需要，保持单机 PostgreSQL |
| orm | ENT 已有 | 保持 ENT |
| rdb | PostgreSQL 已有 | 保持 |
| sqlparser | - | 新增 |
| sse | - | 新增 |
| storage | Storage 服务已有 | 复用 Storage 服务，不单独实现 |

---

## 迁移计划

### Phase 1: 数据库 Schema 迁移（预估 1 周）

#### 1.1 Schema 现状审计

**现有 50 个 Schema，全部包含 TenantMixin + TimeMixin。**

**需要修复的问题**：

| 问题 | 严重程度 | 涉及文件 |
|------|----------|----------|
| `workflowrunevent` 引用 `Run.Type`，但 `run.go` 不存在 | ❌ 阻断 | workflowrunevent.go |
| 缺少 `nodeexecution.go` schema | ❌ 阻断 | 新建 |
| `chunk` 缺少 SoftDeleteMixin | ⚠️ 需确认 | chunk.go |
| `connectorworkflowversion` 缺少 SoftDeleteMixin | ⚠️ 需确认 | connectorworkflowversion.go |
| `integration` 缺少 SoftDeleteMixin | ⚠️ 需确认 | integration.go |
| `integrationitem` 缺少 SoftDeleteMixin | ⚠️ 需确认 | integrationitem.go |

**SoftDeleteMixin 差异说明**：以上 4 个 schema 未使用软删除，需确认是否为有意设计。如需软删除则添加 `mixin.SoftDeleteMixin{}`。

#### 1.2 缺失 Schema 新增

**任务 1**：创建 `run.go` - 工作流运行记录表

```go
// app/mindcore/internal/data/ent/schema/run.go
type Run struct { ent.Schema }

func (Run) Mixin() []ent.Mixin {
    return []ent.Mixin{
        mixin.TimeMixin{},
        mixin.TenantMixin{},
        mixin.SoftDeleteMixin{},
    }
}

func (Run) Fields() []ent.Field {
    return []ent.Field{
        field.Int64("id").Unique().Immutable().Comment("运行ID"),
        field.Int64("workflow_id").Comment("工作流ID"),
        field.Int64("workflow_version_id").Optional().Nillable().Comment("工作流版本ID"),
        field.Int64("user_id").Comment("触发用户ID"),
        field.String("status").Default("pending").Comment("状态: pending/running/succeeded/failed/cancelled"),
        field.Text("input_json").Optional().Comment("输入参数(JSON)"),
        field.Text("output_json").Optional().Comment("输出结果(JSON)"),
        field.Int("total_tokens").Default(0).Comment("总Token消耗"),
        field.Time("started_at").Optional().Nillable().Comment("开始时间"),
        field.Time("finished_at").Optional().Nillable().Comment("结束时间"),
    }
}

func (Run) Edges() []ent.Edge {
    return []ent.Edge{
        edge.From("workflow", Workflow.Type).Ref("runs").Field("workflow_id").Required().Unique(),
        edge.To("run_events", WorkflowRunEvent.Type),
        edge.To("node_executions", NodeExecution.Type),
    }
}

func (Run) Indexes() []ent.Index {
    return []ent.Index{
        index.Fields("tenant_id", "workflow_id"),
        index.Fields("tenant_id", "user_id"),
        index.Fields("status"),
    }
}
```

**任务 2**：创建 `nodeexecution.go` - 节点执行记录表

```go
// app/mindcore/internal/data/ent/schema/nodeexecution.go
type NodeExecution struct { ent.Schema }

func (NodeExecution) Mixin() []ent.Mixin {
    return []ent.Mixin{
        mixin.TimeMixin{},
        mixin.TenantMixin{},
        mixin.SoftDeleteMixin{},
    }
}

func (NodeExecution) Fields() []ent.Field {
    return []ent.Field{
        field.Int64("id").Unique().Immutable().Comment("节点执行ID"),
        field.Int64("run_id").Comment("运行ID"),
        field.String("node_id").Comment("节点ID"),
        field.String("node_type").Comment("节点类型"),
        field.String("status").Default("pending").Comment("状态: pending/running/succeeded/failed/skipped"),
        field.Text("input_json").Optional().Comment("输入数据(JSON)"),
        field.Text("output_json").Optional().Comment("输出数据(JSON)"),
        field.Int("tokens").Default(0).Comment("Token消耗"),
        field.Time("started_at").Optional().Nillable().Comment("开始时间"),
        field.Time("finished_at").Optional().Nillable().Comment("结束时间"),
        field.Text("error_message").Optional().Comment("错误信息"),
    }
}

func (NodeExecution) Edges() []ent.Edge {
    return []ent.Edge{
        edge.From("run", Run.Type).Ref("node_executions").Field("run_id").Required().Unique(),
    }
}

func (NodeExecution) Indexes() []ent.Index {
    return []ent.Index{
        index.Fields("tenant_id", "run_id"),
        index.Fields("node_id"),
        index.Fields("status"),
    }
}
```

**任务 3**：更新 `workflow.go` 补充 `runs` edge

**任务 4**：确认 4 个缺少 SoftDeleteMixin 的 schema 是否需要添加

#### 1.3 Schema 全量清单

| 类别 | Schema | 表名 | SoftDelete |
|------|--------|------|-----------|
| Agent | agent | agent | ✅ |
| Agent | shortcutcommand | shortcut_command | ✅ |
| Agent | singleagentversion | single_agent_version | ✅ |
| Agent | singleagentpublish | single_agent_publish | ✅ |
| Agent | agenttodatabase | agent_to_database | ✅ |
| Agent | agenttooldraft | agent_to_oldraft | ✅ |
| Agent | agenttoolversion | agent_to_olversion | ✅ |
| App | app | app | ✅ |
| App | folder | folder | ✅ |
| App | project | project | ✅ |
| App | appreleaserecord | app_release_record | ✅ |
| App | appconversationtemplatedraft | app_conversation_template_draft | ✅ |
| App | appconversationtemplateonline | app_conversation_template_online | ✅ |
| App | appdynamicconversationdraft | app_dynamic_conversation_draft | ✅ |
| App | appdynamicconversationonline | app_dynamic_conversation_online | ✅ |
| App | appstaticconversationdraft | app_static_conversation_draft | ✅ |
| App | appstaticconversationonline | app_static_conversation_online | ✅ |
| Workflow | workflow | workflow | ✅ |
| Workflow | workflowversion | workflow_version | ✅ |
| Workflow | workflowsnapshot | workflow_snapshot | ✅ |
| Workflow | workflowreference | workflow_reference | ✅ |
| Workflow | workflowrunevent | workflow_run_event | ✅ |
| Workflow | connectorworkflowversion | connector_workflow_version | ⚠️ 缺失 |
| Workflow | **run** (新增) | run | ✅ |
| Workflow | **nodeexecution** (新增) | node_execution | ✅ |
| Knowledge | knowledge | knowledge | ✅ |
| Knowledge | knowledgedocument | knowledge_document | ✅ |
| Knowledge | knowledgedocumentreview | knowledge_document_review | ✅ |
| Knowledge | chunk | chunk | ⚠️ 缺失 |
| Conversation | conversation | conversation | ✅ |
| Conversation | message | message | ✅ |
| Conversation | chatflowrole | chatflow_role | ✅ |
| Conversation | chatflowroleconfig | chatflow_role_config | ✅ |
| Plugin | plugin | plugin | ✅ |
| Plugin | plugindraft | plugin_draft | ✅ |
| Plugin | pluginversion | plugin_version | ✅ |
| Plugin | pluginoauthauth | plugin_oauth_auth | ✅ |
| Tool | tool | tool | ✅ |
| Tool | tooldraft | tool_draft | ✅ |
| Tool | toolversion | tool_version | ✅ |
| Integration | integration | integration | ⚠️ 缺失 |
| Integration | integrationitem | integration_item | ⚠️ 缺失 |
| Database | database | database | ✅ |
| Database | onlinedatabase | online_database | ✅ |
| Template | template | template | ✅ |
| Copy | datacopytask | data_copy_task | ✅ |
| Copy | resourcecopytask | resource_copy_task | ✅ |
| Prompt | prompt | prompt | ✅ |
| Variable | variablesmeta | variables_meta | ✅ |
| Variable | variableinstance | variable_instance | ✅ |
| Variable | memoryvariable | memory_variable | ✅ |
| Variable | memoryvariablemeta | memory_variable_meta | ✅ |
| KV | kventries | kv_entries | ✅ |

#### 1.4 数据迁移（可选）

如有历史数据需要迁移：
1. 导出 Coze-Studio MySQL 数据
2. 转换为 PostgreSQL 兼容格式
3. 导入 MindCore 数据库

---

### Phase 2: 基础设施组件（预估 2 周）

| 组件 | 目录 | 用途 |
|------|------|------|
| Qdrant | `internal/infra/qdrant/` | Embedding 存储、向量检索 |
| Hatchet | `internal/infra/hatchet/` | 异步任务处理、工作流编排 |
| 代码执行器 | `internal/infra/coderunner/` | 插件代码执行（Docker） |
| SSE | `internal/infra/sse/` | 实时消息推送 |

配置参考现有 `configs/config.yaml`，按需添加新组件配置。

---

### Phase 2: Domain 层迁移（预估 4 周）

模块独立迁移，每个模块完成后进行单元测试验证。

#### 2.1 Agent Domain 迁移

**源文件**：`backend/domain/agent/singleagent/`
**目标**：增强 `internal/biz/agent.go`

**任务**：
1. 分析 Coze-Studio Agent entity 和 repository
2. 适配到 ENT ORM
3. 迁移 Agent service 接口
4. 实现 Agent UseCase
5. 集成 ShortcutCommand 业务逻辑

**关键接口迁移**：
```go
type AgentService interface {
    CreateAgent(ctx context.Context, req *CreateAgentRequest) (*Agent, error)
    UpdateAgent(ctx context.Context, req *UpdateAgentRequest) (*Agent, error)
    GetAgent(ctx context.Context, id string) (*Agent, error)
    ListAgents(ctx context.Context, req *ListAgentRequest) ([]*Agent, error)
    DeleteAgent(ctx context.Context, id string) error
    PublishAgent(ctx context.Context, id string) error
}
```

#### 2.2 Workflow Domain 迁移

**源文件**：`backend/domain/workflow/`
**目标**：增强 `internal/biz/workflow.go`

**任务**：
1. 迁移 Workflow entity、service、variable、config、plugin
2. 集成 Hatchet 任务编排

**关键组件**：WorkflowVersion、WorkflowSnapshot、WorkflowReference、WorkflowRunEvent、WorkflowVariable

#### 2.3 Knowledge Domain 迁移

**源文件**：`backend/domain/knowledge/`
**目标**：增强 `internal/biz/knowledge.go`

**任务**：
1. 迁移 Knowledge entity、Document 处理、Chunk 分片逻辑
2. 集成 PostgreSQL 全文搜索（tsvector/tsquery）
3. 集成 Qdrant 向量检索

#### 2.4 Plugin Domain 迁移

**源文件**：`backend/domain/plugin/`
**目标**：增强 `internal/biz/plugin.go`

**任务**：
1. 迁移 Plugin entity、OAuth、Version 管理
2. 集成代码执行器（Docker 容器）

#### 2.5 Conversation Domain 迁移

**源文件**：`backend/domain/conversation/`
**目标**：增强 `internal/biz/conversation.go`

**任务**：
1. 迁移 Conversation entity、Message entity、Chatflow Role
2. 实现 SSE 实时推送

#### 2.6 其他 Domain

| Domain | 策略 | 说明 |
|--------|------|------|
| permission | 新增 | 权限管理 |
| upload | 复用 Storage 服务 | 调用 Storage 服务 API，不单独实现 |
| user | 归属 Core 服务 | MindCore 通过 API 调用 Core 服务 |

---

### Phase 3: Application 层迁移（预估 3 周）

#### 3.1 迁移 Application Services

**源目录**：`backend/application/`

| 源 | 目标 |
|----|------|
| `application/singleagent/` | `internal/biz/agent.go` |
| `application/workflow/` | `internal/biz/workflow.go` |
| `application/knowledge/` | `internal/biz/knowledge.go` |
| `application/plugin/` | `internal/biz/plugin.go` |
| `application/conversation/` | `internal/biz/conversation.go` |
| `application/memory/` | `internal/biz/memory.go` |
| `application/template/` | `internal/biz/template.go` |

#### 3.2 用例编排

1. 分析每个 Application Service 的 UseCase
2. 适配到 Kratos Biz 层
3. 处理事务边界
4. 处理错误映射

---

### Phase 4: API 层迁移（预估 2 周）

#### 4.1 Proto 定义生成

1. 分析 Coze-Studio API routes
2. 生成 `api/mindcore/v1/` proto 文件
3. 定义 Request/Response 消息和 Service 接口

```protobuf
service AgentService {
  rpc CreateAgent (CreateAgentRequest) returns (CreateAgentResponse);
  rpc UpdateAgent (UpdateAgentRequest) returns (UpdateAgentResponse);
  rpc GetAgent (GetAgentRequest) returns (GetAgentResponse);
  rpc ListAgents (ListAgentsRequest) returns (ListAgentsResponse);
  rpc DeleteAgent (DeleteAgentRequest) returns (DeleteAgentResponse);
  rpc PublishAgent (PublishAgentRequest) returns (PublishAgentResponse);
}
```

#### 4.2 HTTP Handlers 迁移

1. 将 Hertz handlers → Kratos HTTP Service
2. 适配请求参数绑定和响应格式
3. 处理中间件（认证、日志等）

#### 4.3 中间件迁移

**源目录**：`backend/api/middleware/`

1. Authentication middleware
2. Authorization middleware
3. Logging middleware
4. Rate limiting middleware
5. Request validation middleware

---

### Phase 5: 跨域关注点迁移（预估 1 周）

**源目录**：`backend/crossdomain/`

1. 错误处理
2. 日志记录
3. 追踪监控
4. 缓存策略
5. 权限校验

---

### Phase 6: 测试与验证（预估 2 周）

#### 6.1 单元测试
1. 每个 Biz 模块单元测试
2. 每个 Data 模块单元测试
3. Mock 接口测试

#### 6.2 集成测试
1. API 端到端测试
2. Workflow 执行测试
3. Knowledge 搜索测试
4. Plugin 执行测试

#### 6.3 性能测试
1. 压力测试关键接口
2. 优化数据库查询
3. 优化缓存策略

---

## 关键技术决策

### 1. 任务队列：Hatchet

支持复杂工作流编排（DAG、条件分支、重试策略），提供 Web UI 监控，Go SDK 集成简单。

### 2. 搜索：PostgreSQL 全文搜索 + Qdrant

不使用 Elasticsearch。PostgreSQL `tsvector`/`tsquery` 满足基础全文搜索，Qdrant 提供向量检索。简化架构，减少运维复杂度。

### 3. 向量数据库：Qdrant

部署简单（Docker 一键），性能优秀，提供 RESTful API 和 gRPC 接口。

### 4. 代码执行器：Docker 容器

保持 Docker，成熟稳定。

### 5. 对象存储：复用 Storage 服务

MindCore 不单独实现文件存储，通过 Storage 服务 API 调用。

---

## 风险与挑战

### 技术风险

1. **ORM 差异**：GORM → ENT 的 schema 和查询语法差异
2. **框架差异**：Hertz → Kratos 的 handler 和 middleware 模式差异
3. **存储差异**：MySQL → PostgreSQL 的 SQL 语法差异
4. **任务队列**：NSQ → Hatchet 的事件模型适配

### 业务风险

1. **功能完整性**：确保所有功能正确迁移
2. **数据迁移**：现有数据迁移策略
3. **兼容性**：与前端 API 的兼容性
4. **性能**：迁移后性能不低于原系统

---

## 时间估算

| Phase | 预估时间 | 人力 |
|-------|----------|------|
| Phase 1: 基础设施准备 | 2 周 | 2 人 |
| Phase 2: Domain 层迁移 | 4 周 | 3 人 |
| Phase 3: Application 层迁移 | 3 周 | 2 人 |
| Phase 4: API 层迁移 | 2 周 | 2 人 |
| Phase 5: 跨域关注点迁移 | 1 周 | 1 人 |
| Phase 6: 测试与验证 | 2 周 | 2 人 |
| **总计** | **14 周** | **平均 2-3 人** |

---

## 迁移顺序

1. Agent → 基础功能 + ShortcutCommand
2. Workflow → 核心编排 + Hatchet 集成
3. Conversation → 用户交互 + SSE
4. Knowledge → 知识管理 + Qdrant 向量检索
5. Plugin → 扩展能力 + 代码执行器
6. Memory → 状态管理
7. Template → 模板管理
8. Permission → 权限管理

---

## 相关资源

- Coze-Studio 源码：`/Users/anqiang/Desktop/project/coze-studio/backend/`
- MindCore 目标：`app/mindcore/`
- Kratos 文档：https://go-kratos.dev/
- ENT 文档：https://entgo.io/
- Qdrant 文档：https://qdrant.tech/documentation/
- Hatchet 文档：https://docs.hatchet.run/
