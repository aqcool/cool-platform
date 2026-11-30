# MindCore 迁移指南

> **最后更新**: 2026-05-31  
> **参考项目**: `/Users/anqiang/Desktop/project/coze-studio`  
> **目标项目**: `/Users/anqiang/Desktop/cool-platform`  
> **迁移排期（主计划）**: [coze-migration-plan-v2.md](./coze-migration-plan-v2.md) — 请先读此文；本文侧重联调步骤与历史表清单。

---

## 一、当前状态

**一句话总结**：资源库/集成/Workflow CRUD 与 **`infra/workflow` 执行引擎**已接线（Wire → `data.NewEngine` → `workflow.Engine`）；**Phase 3 端到端联调**（发布、SSE、storage、knowledge）须按 [debug-guide.md](./debug-guide.md) 与 `scripts/verify-mindcore-mainline.sh` 验收。

> 下文 §1.1「已落地」中部分条目指 API/Schema 存在，**不等于**主链路已跑通；勿与 v2 Phase 3 验收清单混淆。

### 1.1 已落地能力

| 模块 | API | Biz/Data | Ent | 状态 |
|------|-----|----------|-----|------|
| App | `app.proto` | `app.go` | `app` | 基础 CRUD、发布、绑定 Workflow |
| Agent | `agent.proto` | `agent.go` | `agent` | 基础 CRUD 与配置保存 |
| Workflow | `workflow.proto` | `workflow.go` | `workflow`、`workflow_version` | 草稿、保存、发布、运行入口 |
| Workflow 引擎 | 无单独 proto | `infra/workflow` | `workflow_run`、`node_execution` | 7 类 MVP 节点（start/llm/knowledge/end/condition/http/variable_assign） |
| Conversation | `conversation.proto` | `conversation.go` | `conversation`、`message` | 会话、消息、SSE SendMessage |
| Run | `run.proto` | `run.go` | `run` | 查询、取消、运行状态 |
| Knowledge | `knowledge.proto` | `knowledge.go` | `knowledge`、`knowledge_document`、`chunk` | CRUD 和关键字检索 |
| Model | `model.proto` | `model.go`、`modelmgr` | `model_instance` | OpenAI-compatible 优先 |
| Plugin | `plugin.proto` | `plugin.go` | `plugin` | 基础 CRUD |
| Prompt | `prompt.proto` | `prompt.go` | `promptresource` | 基础 CRUD |
| Database | `database.proto` | `database.go` | `databaseinfo` | 基础 CRUD |
| Resource | `resource.proto` | `resource.go` | `resource`、`resource_folder` | metadata-only |
| Project | `project.proto` | `project.go` | `project_folder`、`project_item` | 目录 CRUD |
| Integration | `integration.proto` | `integration.go` | `integration` | catalog、配置状态、连接测试 |
| Infra | 无 | `infra/cache`、`infra/checkpoint` | 无 | Redis 缓存、检查点 |

### 1.2 当前缺口

| 缺口 | 影响 | 优先级 | 状态 |
|------|------|--------|------|
| Workflow 节点契约不一致 | start/variable_assign/condition 字段前后端不匹配 | P0 | ✅ 已修复 |
| Run trace 缺失 | 无法定位节点级错误 | P0 | ✅ 已实现 |
| Knowledge 上传摄取 API | biz 层有链路，service/proto 未暴露 | P0 | ✅ 已暴露 |
| 旧 core API 残留 | `knowledgebase.ts`、`session.ts` 仍走 `/knowledgebases/*` | P0 | ✅ 已清理 |
| ResourceService 深化 | 资源复制/移动/跨空间操作缺失 | P1 | ✅ 已实现 DuplicateResource |
| Plugin/Tool 版本管理 | 缺草稿/版本/发布分离 | P1 | ✅ 已实现 |
| Agent 版本管理 | 缺草稿/版本/发布分离 | P1 | ✅ 已实现 |
| 记忆库 | 无 Variable/KV Memory | P2 | ✅ 已实现 |
| Trace 系统 | 无分布式追踪能力 | P2 | ✅ 已实现 |
| API Key 管理 | 无 API Key 管理能力 | P2 | ✅ 已实现 |
| 文件管理 | 无文件管理能力 | P2 | ✅ 已实现 |

---

## 二、迁移目标与原则

### 2.1 目标

在 Cool-Platform 内建设 AI 中枢服务，承载：
- AI App / Agent 管理
- Workflow 可视化定义、发布和运行
- Knowledge 知识库管理与检索
- Resource Library 资源库（Workflow、Knowledge、Prompt、Database、Plugin 等）
- Integrations 集成管理（外部服务、Git、LLM 模型）
- Develop 项目开发（App、Agent、多级目录）
- Conversation 会话与消息

### 2.2 原则

1. **以当前项目技术栈为准**：Kratos + Ent ORM + Google Wire + Vue 3
2. **能力映射，不直接拷贝**：参考 Coze 产品结构，按当前架构重建
3. **基础设施按需引入**：只迁移 cache/checkpoint，其他评估后暂不引入
4. **先主链路，后增强项**：Workflow 创建→编辑→保存→发布→运行→Conversation→Run

### 2.3 能力边界

**纳入本轮**：
- App、Agent、Workflow、Knowledge、Conversation、Run 基础 CRUD 和主链路
- Workflow Runtime 基础节点（7 个可执行节点）
- 前端页面迁移和 Coze 分层纠偏
- Model 服务、ResourceService、ProjectFolder、IntegrationService 骨架

**暂不纳入**：
- Coze 全量节点生态
- 插件 OAuth 认证和完整运行时
- 开放平台、代码沙箱
- 向量检索和高级文档解析
- 完整流式 trace

---

## 三、完整表结构清单

### 3.1 总体对比

| 维度 | Coze Studio | MindCore 当前 | 缺失 |
|------|-------------|---------------|------|
| 总表数 | 55 | 25 | **30** |
| 核心业务表 | 完整 | 部分 | 草稿/版本/发布分离缺失 |
| 执行追踪 | 完整（Span-based Trace） | 基础 | 节点级 trace 缺失 |
| 工具生态 | 完整 | 基础 | Plugin/Tool 版本管理缺失 |

### 3.2 已迁移表（25 个）

| 表名 | 用途 | 状态 |
|------|------|------|
| `app` | 应用草稿 | ✅ 已迁移（单表，无 draft/online 分离） |
| `agent` | Agent 配置 | ✅ 已迁移（单表，配置分散在 JSON） |
| `workflow` | Workflow 元数据+草稿 | ✅ 已迁移（合并 meta+draft） |
| `workflow_version` | Workflow 版本 | ✅ 已迁移 |
| `run` | 执行记录 | ✅ 已迁移（缺节点 trace） |
| `knowledge` | 知识库 | ✅ 已迁移 |
| `knowledge_document` | 知识文档 | ✅ 已迁移 |
| `chunk` | 文档切片 | ✅ 已迁移 |
| `conversation` | 会话 | ✅ 已迁移 |
| `message` | 消息 | ✅ 已迁移 |
| `model_instance` | 模型实例 | ✅ 已迁移 |
| `plugin` | 插件 | ✅ 已迁移（缺版本管理） |
| `tool` | 工具 | ✅ 已迁移（缺版本管理） |
| `promptresource` | 提示词资源 | ✅ 已迁移 |
| `databaseinfo` | 数据库配置 | ✅ 已迁移（单表） |
| `resource` | 资源索引 | ✅ 已迁移（metadata-only） |
| `resource_folder` | 资源文件夹 | ✅ 已迁移 |
| `project_folder` | 项目文件夹 | ✅ 已迁移 |
| `project_item` | 项目资源绑定 | ✅ 已迁移 |
| `integration` | 集成配置 | ✅ 已迁移 |
| `cache` | Redis 缓存 | ✅ 已迁移（infra 包） |
| `checkpoint` | 检查点存储 | ✅ 已迁移（infra 包） |

### 3.3 待迁移表（30 个）

**P0 核心主链路**：
| 表名 | 用途 | 备注 |
|------|------|------|
| `node_execution` | 节点执行记录 | 节点级 trace 核心 |
| `workflow_run_event` | Workflow 运行事件 | SSE 事件流、中断恢复 |

**P1 草稿/版本/发布分离**：
| 表名 | 用途 |
|------|------|
| `app_release_record` | 应用发布记录 |
| `single_agent_version` | Agent 版本 |
| `single_agent_publish` | Agent 发布记录 |
| `agent_tool_draft` / `agent_tool_version` | Agent-Tool 绑定 |
| `agent_to_database` | Agent-Database 关联 |
| `plugin_draft` / `plugin_version` | 插件草稿/版本 |
| `tool_draft` / `tool_version` | 工具草稿/版本 |
| `online_database_info` | 数据库线上版 |

**P2 增强功能**：
| 表名 | 用途 |
|------|------|
| `api_key` | API Key 管理 |
| `workflow_reference` | 工作流引用 |
| `workflow_snapshot` | 执行快照 |
| `knowledge_document_review` | 文档审阅 |
| `plugin_oauth_auth` | OAuth 认证 |
| `variable_instance` / `variables_meta` | 记忆库 |
| `files` | 文件管理 |
| `trace_span` | Trace Span 记录 |
| `memory_variable` / `memory_variable_meta` | 记忆变量 |

**P3 可选功能**：
| 表名 | 用途 |
|------|------|
| `template` | 模板库 |
| `data_copy_task` / `resource_copy_task` | 数据复制任务 |
| `shortcut_command` | 快捷指令 |
| `kv_entries` | 通用 KV |
| `app_conversation_template_*` | 会话模板 |
| `chat_flow_role_config` / `chatflow_role` | 对话流角色 |

### 3.4 关键设计原则

1. **JSON-first 配置**：Agent/Plugin 等复杂配置使用 JSON 字段
2. **草稿/发布分离**：draft 表用于编辑，version 表用于发布快照
3. **租户隔离**：所有表必须包含 `tenant_id` 字段
4. **软删除**：使用 `deleted_at` 字段
5. **时间戳**：使用毫秒级时间戳（bigint）

---

## 四、阶段计划

### S0-S3：已完成
- ✅ S0：文档治理
- ✅ S1：主链路边界收口（7 可执行 + 13 候选节点）
- ✅ S2：Workflow 前端编辑闭环
- ✅ S3：Model 服务迁移

### S4-S5：代码完成/待联调
- ⏳ S4：端到端联调（Workflow → App → Conversation → Run）
- ⏳ S5：Knowledge MVP 验证

### S6-S8：已完成
- ✅ S6：体验增强（流式输出代码完成）
- ✅ S7：稳定化（后续补测试）
- ✅ S8：Infra 包迁移（cache + checkpoint）

### S9-S11：前端入口完成/待后端统一
- ✅ S9：前端页面迁移（Develop/Library/Integrations 入口）
- ✅ S10：资源库路由迁移（`/mindcore/library`）
- ✅ S11：集成管理迁移（模型归入 `/mindcore/integrations`）

### S12-S14：未完成/P0
- ❌ S12：后端承载补齐（ResourceService/ProjectFolder/IntegrationService 骨架已完成，需深化）
- ❌ S13：旧 API 残留清理（部分完成，仍需清理 KnowledgeGraph/Tags/FAQ）
- ❌ S14：Workflow 契约收口（节点字段、definition 校验、async 语义、Run trace）

---

## 五、执行策略

### 阶段 1：P0 补充（1-2 天）
1. 统一 Workflow 节点字段契约（start/variable_assign/condition）
2. 新增 `node_execution` 表，Runtime 写入节点执行记录
3. 补 Knowledge 上传摄取公开 API
4. 清理旧 core API 残留

### 阶段 2：P1 核心分离（3-5 天）
1. 重构 `agent` 表为 JSON-first 配置
2. 新增 Agent/Plugin/Tool 版本/发布表
3. 新增 App 发布记录表
4. ResourceService 深化（复制/移动/跨空间）

### 阶段 3：P2 增强（5-7 天）
1. API Key 管理
2. 记忆库（Variable）
3. Trace 系统基础
4. 文件管理

### 阶段 4：P3 可选（后续）
1. 模板库
2. 数据复制任务
3. 会话模板管理

---

## 六、后端服务实现清单

新增任何后端服务时必须同步完成：

1. `api/mindcore/v1/*.proto`
2. `make api` 生成 `pb.go`、`grpc.pb.go`、`http.pb.go`
3. Ent schema 和生成代码
4. `internal/biz` usecase 和 repo interface
5. `internal/data` repo 实现
6. `internal/service` service 实现
7. `service/biz/data` ProviderSet
8. Wire 生成（`make generate`）
9. `internal/server/http.go` 和 `grpc.go` 注册
10. `web/src/api/mindcore/v1/*.ts`
11. 菜单/路由/页面引用同步
12. 本文档状态同步

---

## 七、旧 API 残留清单

| 文件 | 当前问题 | 处理策略 |
|------|----------|----------|
| `web/src/api/mindcore/v1/knowledgebase.ts` | 使用 `coreAlova`，路径为 `/knowledgebases/*` | 拆分成 MindCore 原生 Knowledge API |
| `web/src/api/mindcore/v1/session.ts` | 使用 `coreAlova`，路径为 `/knowledgebases/session*` | 迁到 MindCore Conversation |
| `web/src/api/mindcore/v1/chat-message.ts` | 使用 `coreAlova`，路径为 `/knowledgebases/message*` | 迁到 MindCore Conversation/Message API |

**依赖旧 API 的页面**：
- `chat/components/KnowledgeBaseSelector.vue` - 仍使用旧 `knowledgebase.ts`
- `chat/components/ReferenceDrawer.vue` - 仍使用旧 `knowledgebase.ts`
- `library/knowledge/KnowledgeGraph.vue` - MindCore 后端无图谱 API
- `library/knowledge/detail.vue` - OnlyOffice 回调仍是旧路径

**验收标准**：
```bash
rg "coreAlova|/knowledgebases" web/src/api/mindcore web/src/views/mindcore -g '!web/src/backups/**'
```
只允许出现在明确标记的 legacy 过渡文件中。

---

## 八、ResourceService 细化范围

### 8.1 资源类型

| 类型 | 当前状态 | 第一版策略 |
|------|----------|------------|
| `plugin` | 有基础 CRUD | metadata-only + 配置占位 |
| `workflow` | 有 WorkflowService | Resource adapter 指向 workflow |
| `conversation_flow` | 无 | 先定义类型和创建占位 |
| `knowledge` | 有部分 KnowledgeService | Resource adapter 指向 knowledge |
| `card` | 无 | metadata-only |
| `prompt` | 有基础 CRUD | metadata-only |
| `database` | 有基础 CRUD | metadata-only |
| `voice` | 无 | metadata-only |
| `memory` | 无 | metadata-only |

### 8.2 Resource API

| API | 用途 |
|-----|------|
| `ListResources` | 支持 `cursor/page`、`keyword`、`resource_type`、`owner_filter`、`publish_status`、`folder_id` |
| `GetResource` | 查询资源元数据和关联对象 |
| `CreateResource` | metadata-only 创建 |
| `UpdateResource` | 名称、描述、图标、状态、文件夹 |
| `DeleteResource` | 软删除 |
| `MoveResource` | 移动到资源库文件夹 |
| `DuplicateResource` | 复制资源 |
| `ListResourceFolders` | 资源库文件夹树 |
| `CreateResourceFolder` | 新建文件夹 |
| `RenameResourceFolder` | 重命名文件夹 |
| `DeleteResourceFolder` | 删除文件夹 |

---

## 九、IntegrationService 细化范围

### 9.1 集成分类

| 分类 | 类型 | 当前状态 |
|------|------|----------|
| 内置集成 | 大语言模型 | ModelService 已有 |
| 内置集成 | 生图/视频/语音/向量/联网搜索/内容处理 | 无 |
| 外部集成 | 飞书/邮件/微信/火山方舟/Figma | 无 |
| Git 服务 | Github | 无 |

### 9.2 Integration API

| API | HTTP | 用途 |
|-----|------|------|
| `ListIntegrationCatalog` | `GET /v1/integration/catalog` | 返回内置/外部/Git 的 catalog |
| `GetIntegrationInstance` | `GET /v1/integration/detail?id={id}` | 查看配置详情，密钥脱敏 |
| `CreateIntegrationInstance` | `POST /v1/integration/create` | 创建集成配置 |
| `UpdateIntegrationInstance` | `POST /v1/integration/update` | 更新集成配置 |
| `UpdateIntegrationStatus` | `POST /v1/integration/update-status` | 启停/更新状态 |
| `ListIntegrationInstances` | `GET /v1/integration/list` | 返回租户配置状态 |
| `DeleteIntegrationInstance` | `POST /v1/integration/delete` | 删除配置 |
| `TestIntegrationConnection` | `POST /v1/integration/test` | 测试连接 |

---

## 十、Knowledge 细化缺口

| 缺口 | 当前前端是否依赖 | 建议 |
|------|------------------|------|
| 文件上传并解析 | 是 | 新增 `UploadKnowledgeDocument` HTTP multipart |
| 解析任务提交/状态 | 是 | 新增 `SubmitParseTask`、`GetParseTask` |
| 标签管理 | 是 | 第一版可先移除 UI 或补 tags API |
| FAQ entries | 是 | 如果要保留 FAQ 表格，需要补 `KnowledgeFAQService` |
| KnowledgeGraph | 是 | 要么隐藏图谱入口，要么新增图谱 API |
| OnlyOffice callback | 是 | 明确迁移到 MindCore 或移除 |
| Chunk 删除 | 旧 API 有 | 补 `DeleteKnowledgeChunk` |
| Search API | Runtime 内部有 | 补 `SearchKnowledge` 便于前端调试 |

---

## 十一、菜单与路由细节

**当前菜单目标**：
- `/mindcore/develop`：项目开发，只放 App/Agent
- `/mindcore/library`：资源库
- `/mindcore/integrations`：集成管理

**需要检查**：
- `/mindcore/knowledgebases` 不应作为正式菜单
- `/mindcore/models` 不应作为可见菜单（产品入口应为 `/mindcore/integrations/models`）
- `/mindcore/workflows` 隐藏路由保留，资源库进入
- `/mindcore/apps` / `/mindcore/agents` 隐藏路由保留，Develop 进入

---

## 十二、联调步骤

### 12.1 环境准备

```bash
# 确认 PostgreSQL 和 Redis 运行
docker ps | grep postgres
docker ps | grep redis

# 配置 LLM API Key（app/mindcore/configs/config.yaml）
data:
  llm:
    endpoint: "https://api.openai.com/v1"
    api_key: "sk-xxx"
    default_model: "gpt-4o-mini"
```

### 12.2 启动服务

```bash
cd /Users/anqiang/Desktop/cool-platform
go run ./app/mindcore/cmd/mindcore --conf ./app/mindcore/configs/config.yaml
```

### 12.3 验证链路

1. 创建 Workflow → 保存 → 发布 → 运行
2. 创建 App 并绑定 Workflow
3. 创建 Conversation（带 app_id）
4. 发送 SSE 流式消息
5. 查询 Run 状态
6. 创建 Knowledge → 上传文档 → 验证检索

**详细命令和预期结果**：debug-guide.md 待创建，联调步骤见本文件的第十二节。

---

## 十三、Coze 参考要点

### 13.1 可复用思想
- Workflow 草稿与发布版本分离
- Canvas definition 和 Runtime schema 分离
- 节点能力分层
- Run/Trace 独立记录
- Knowledge 文档与 chunk 分离

### 13.2 不要复用代码
- React 前端
- FlowGram-specific 数据结构
- Coze DDD 目录结构
- crossdomain 注入方式
- 全量节点协议

### 13.3 关键目录参考
```
backend/domain/workflow/internal/canvas/    # 画布数据转换
backend/domain/workflow/internal/compose/   # Workflow 编排
backend/domain/workflow/internal/nodes/     # 节点生态
backend/domain/knowledge/                   # Knowledge 处理
idl/workflow/*.thrift                       # Workflow IDL
idl/conversation/*.thrift                   # Conversation IDL
idl/data/knowledge/*.thrift                 # Knowledge IDL
```

---

## 十四、维护规则

1. **单一事实源**：后端缺口统一写进本文档，不分散
2. **冲突处理**：文档与代码冲突时，以代码实际实现为准
3. **更新频率**：每次代码变化后，只更新受影响的部分
4. **Todo 优先**：开发前先看 `todo.md`，本文档作为参考

---

## 十五、里程碑记录

Ent Schema 迁移完成记录已独立为 [ent-migration-completed.md](./ent-migration-completed.md)，包含 37 个新增表的完整清单、验证结果和后续工作追踪。

---

**更新时间**: 2026-05-17 03:18:00
