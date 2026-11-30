# MindCore Workflow 前后端契约

> **最后更新**: 2026-05-31  
> **迁移排期**: [coze-migration-plan-v2.md](./coze-migration-plan-v2.md)（`infra/workflow` 为执行引擎；`infra/runtime` 仅 parser/boot stub）
> **范围**: `api/mindcore/v1/workflow.proto`、`run.proto`、`app/mindcore/internal/infra/workflow`、`web/src/components/workflow-editor`

---

## ADR-001：画布格式（Phase 0.3，2026-05-31）

**决策**：继续以 **VueFlow definition JSON** 作为 `draft_definition` / `workflow_version.canvas` 的存储与执行格式。

```json
{
  "nodes": [{"id","type","title","data":{...}}],
  "edges": [{"source","target","label"?}]
}
```

**理由**：前端编辑器、Biz `ValidateDefinition`、`infra/workflow/graph.Parse` 已对齐可执行节点（含 `code`、`loop`、`question_classifier`、`sub_workflow`、`text_processor`、`json_*`、`plugin`、`database`、`question`、`input`、`output` 等；`comment`/`variable` 为注解跳过）。

**推迟**：Coze Canvas JSON ↔ VueFlow 双向 adapter（`internal/canvas/adaptor` 仅有 Coze→schema 只读能力）。在需要 40+ Coze 节点或导入 Coze 工作流时再开 ADR-002，不在 Phase 0–2 引入 crossdomain 或 Eino Compose 全量移植。

**执行引擎**：`biz.Engine` → `*workflow.Engine`（Wire `data.NewEngine`），Provider 经 `infra/workflow/external` 注入（LLM / Knowledge / Memory / DefinitionLoader）。

---

## 一、当前结论（2026-05-31）

| 路径 | 引擎 | 画布格式 | 节点数 | 状态 |
|------|------|----------|--------|------|
| **生产路径（当前）** | `infra/workflow` `*Engine` | VueFlow definition JSON | **30 类可执行** + 2 注解 | Wire 已接，Ent 执行落库 |
| **遗留 stub** | `infra/runtime` | — | — | 仅 ParserRegistry / 类型占位，禁止扩展 |
| **Coze 全量引擎** | — | Coze Canvas | 40+ | **不迁移**；adapter deferred |

**已具备（Phase 0–2）**：
- Workflow CRUD、发布、运行 / 测试运行 → `*workflow.Engine`
- VueFlow 画布 + `graph.Parse` 执行全量 registry 节点（Coze PascalCase 类型自动归一化）
- `external` Providers：integration LLM、`KnowledgeRepo` 检索、Memory、DefinitionLoader
- `workflow_execution` + `node_execution` 同步落库（`workflowExecutionRecorder`）
- 单元测试：`engine_test` Start→LLM→End（mock LLM）

**Phase 3+ 待办**：
- 删除 `infra/runtime` 中非 parser 占位（或迁至 `infra/parser`）
- gorm-gen 残留清理、GetRunTrace / RunPanel Trace
- async 取消、真流式 LLM token、ResourceService、Agent 发布联动
- 前后端 `variable_assign` / `start` 字段完全对齐

---

## 二、架构与职责边界

```
web/workflow-editor          internal/service/workflow.go
       │                              │
       ▼                              ▼
  VueFlow definition          biz.WorkflowUsecase
  (start/llm/end...)                 │
       │                    ┌────────┴────────┐
       │                    ▼                 ▼
       │           infra/runtime         infra/workflow
       │           (7 节点, 当前)         *Engine (40+ 节点, 目标)
       │                    │                 │
       └─ adapter ──────────┴─────────────────┘
                            ▼
                    data/workflow.go (Ent)
```

**契约分层**：
- **API 层**：`workflow.proto` / `run.proto` — 对外 HTTP/gRPC，不变
- **Biz 层**：编排 + 鉴权 + 错误映射（`biz/errors.go`）
- **Infra 层**：复杂运行时（`infra/workflow`，具体类型 `*Engine`，无巨型 interface）
- **Data 层**：Ent CRUD + `workflowDataRepo` 委托接口

---

## 三、节点契约矩阵

### 3.1 命名对照（前端 VueFlow type ↔ 后端 Coze NodeType）

前端 `registry.ts` 使用 snake_case 短名；Coze 引擎使用 PascalCase `NodeType` 常量。保存到后端时需经 adapter 映射（**尚未实现**，画布格式 defer）。

| 前端 `registry.ts` type | 后端 `entity.NodeType` | 后端 executor 目录 | 前端 executable | 主链路可验收 |
|-------------------------|------------------------|-------------------|-----------------|--------------|
| `start` | `Entry` | `entry/` | true | 旧 runtime ✅ |
| `end` | `Exit` | `exit/` | true | 旧 runtime ✅ |
| `llm` | `LLM` | `llm/` | true | 旧 runtime ✅ |
| `knowledge_retrieval` | `KnowledgeRetriever` | `knowledge/` | true | 旧 runtime ✅ |
| `condition` | `Selector` | `selector/` | true | 旧 runtime ✅ |
| `http` | `HTTPRequester` | `httprequester/` | true | 旧 runtime ✅ |
| `variable_assign` | `VariableAssigner` | `variableassigner/` | true | 旧 runtime ⚠️ 字段不一致 |
| `code` | `CodeRunner` | `code/` | true | 新引擎 only |
| `loop` | `Loop` | `loop/` | true | 新引擎 only |
| `question_classifier` | `IntentDetector` | `intentdetector/` | true | 新引擎 only |
| `sub_workflow` | `SubWorkflow` | `subworkflow/` | true | 新引擎 only |
| `variable` | — | — | false | — |
| `set_variable` | `VariableAssignerWithinLoop` | `variableassigner/` | false | — |
| `database` | `DatabaseQuery` 等 | `database/` | false | 新引擎有 executor |
| `output` | `OutputEmitter` | `emitter/` | false | 新引擎 only |
| `input` | `InputReceiver` | `receiver/` | false | 新引擎 only |
| `text_processor` | `TextProcessor` | `textprocessor/` | false | 新引擎 only |
| `json_stringify` | `JsonSerialization` | `json/` | false | 新引擎 only |
| `json_parser` | `JsonDeserialization` | `json/` | false | 新引擎 only |
| `comment` | `Comment` | — | false | 画布装饰，不执行 |
| `question` | `QuestionAnswer` | `qa/` | false | 新引擎 only |

### 3.2 新引擎有 executor、前端 registry 未收录（17 个）

这些节点在 `entity/node_meta.go` + `internal/nodes/` 已实现，前端面板尚未暴露：

| 后端 NodeType | 说明 |
|---------------|------|
| `Plugin` | 插件调用 |
| `DatabaseCustomSQL` / `DatabaseInsert` / `DatabaseUpdate` / `DatabaseDelete` | 数据库 CRUD |
| `KnowledgeIndexer` / `KnowledgeDeleter` | 知识库写入/删除 |
| `VariableAggregator` | 变量聚合 |
| `Batch` | 批处理（复合节点） |
| `Break` / `Continue` | 循环/批处理内跳出与继续（`runChain` 信号） |
| `CreateConversation` / `ConversationList` / `ConversationUpdate` / `ConversationDelete` | 会话管理 |
| `ConversationHistory` / `ClearConversationHistory` | 会话历史 |
| `CreateMessage` / `EditMessage` / `DeleteMessage` / `MessageList` | 消息 CRUD |

### 3.3 主链路可执行节点（7 个，旧 runtime）

按 [mindcore.md 规范](.claude/skills/cool-platform-dev/references/mindcore.md)：候选节点 = 后端就绪 + 前端可见 + `executable=true`，否则不进入主链路验收。

| 节点 | 后端 data schema（runtime） | 前端当前字段 | 状态 |
|------|----------------------------|--------------|------|
| `start` | `variables: [{ name, type, source }]` | 混用 `input_variable` / `input_variables` / `variables` | 🔴 需统一 |
| `llm` | `model`、`system_prompt`、`user_prompt_template`、`output_variable`、`temperature`、`max_tokens` | 基本一致 | 🟢 |
| `knowledge_retrieval` | `knowledge_id`、`query_variable`、`output_variable`、`top_k` | 知识库假数据 | 🟡 需接 ListKnowledges |
| `end` | `output_variable` | 一致 | 🟡 end 输出未作最终 output |
| `condition` | `conditions[]`、`default_branch` | 基本一致 | 🟡 variable 命名 |
| `http` | `url`、`method`、`headers`、`body`、`timeout`、`output_variable` | 基本一致 | 🟡 |
| `variable_assign` | `assignments[{ target_variable, source_variable, expression }]` | `assignments[{ variable, value, operation }]` | 🔴 完全不一致 |

### 3.4 候选节点规则（不变）

```
executable=false 的节点：
- 可以展示在面板
- 保存前必须拦截（validateWorkflowDefinition）
- 提升为 executable 必须同时完成：后端 executor + 前端 setter + registry executable=true + 联调
```

---

## 四、画布格式（待决策，本轮 defer）

| 格式 | 使用方 | 结构 | 状态 |
|------|--------|------|------|
| **VueFlow definition** | 前端编辑器、`draft_definition` 当前存储 | `{ nodes[{id,type,data}], edges[] }` | 生产在用 |
| **Coze Canvas** | `infra/workflow` 引擎 | `vo.Canvas`（nodes/blocks/edges，Coze schema） | 引擎期望格式 |

**Phase 1 前需决策**：
- A) 前端增加 Coze canvas adapter（保存时双向转换）
- B) 后端 Engine 增加 VueFlow definition 入口（adapter 在 infra 层）
- C) 前端整体切换到 Coze 画布编辑器

当前 `internal/canvas/adaptor/` 已有 Coze → schema 转换，**无** VueFlow → Coze 转换。

---

## 五、后端现状

### 5.1 API（不变）

| API | HTTP | 当前执行引擎 |
|-----|------|-------------|
| `CreateWorkflow` | `POST /v1/workflow/create` | — |
| `GetWorkflow` | `GET /v1/workflow/detail?id={id}` | — |
| `SaveWorkflow` | `POST /v1/workflow/save` | — |
| `PublishWorkflow` | `POST /v1/workflow/publish` | — |
| `RunWorkflow` | `POST /v1/workflow/run` | **旧 runtime**（同步） |
| `CancelWorkflowRun` | `POST /v1/workflow-run/cancel` | 仅改状态，不中断 goroutine |

**API 缺口**（Phase 1）：GetWorkflowVersion、DuplicateWorkflow、GetRunTrace、ValidateWorkflowDefinition、ResourceService adapter

### 5.2 数据模型

| 表 | 关键字段 | 备注 |
|----|----------|------|
| `workflow` | `tenant_id`、draft_definition、current_version | Ent + TenantMixin ✅ |
| `workflow_version` | definition、published_at | Ent ✅ |
| `run` | input_json、output_json、status | Ent，已扩展 node trace 字段 |
| `node_execution` | node_id、status、input/output | Ent ✅ |

gorm-gen 表（`internal/repo/dal/`，Phase 0.3 删除）：workflow_meta、workflow_draft、workflow_execution、app_conversation_* 等

### 5.3 新引擎 definition（Coze Canvas，Phase 0.7 启用后）

引擎通过 `internal/canvas/adaptor/to_schema.go` 将 Coze canvas 转为 Eino compose schema。节点配置在 `vo.Node.Data` 内，按 `NodeType` 挂载不同 struct（见 `entity/vo/canvas.go`）。

**规则**：
- 节点 type 为 Coze `NodeType` 字符串（如 `"LLM"`、`"Entry"`）
- 前端 VueFlow 的 `type: workflowNode` + `data.runtime_type` **不能**直接喂给新引擎
- 坐标、Comment 节点不参与执行

---

## 六、前端现状

### 6.1 目录与职责

| 文件/目录 | 职责 |
|-----------|------|
| `workflows/index.vue` | 列表、创建、发布、删除 |
| `workflows/edit.vue` | 编辑器编排 |
| `workflow-editor/registry.ts` | 节点面板（20 项，11 executable） |
| `workflow-editor/definition.ts` | VueFlow ↔ definition adapter |
| `workflow-editor/RunPanel.vue` | 运行输入/输出 |
| `node-inspector/node-configs/*` | 各节点 setter |

### 6.2 Definition Adapter 契约（VueFlow，当前生产格式）

**保存**：`VueFlow → flowToDefinition → validate → JSON → SaveWorkflow.draft_definition`

**加载**：解析 draft → normalize legacy type → 恢复 position → `type: workflowNode`

**不得保存**：VueFlow 内部 type、展示用 edge 字段、executable=false 节点、旧字段 `knowledge-retriever`

---

## 七、保存 / 发布 / 运行链路

### 7.1 运行（当前）

1. 前端 `RunWorkflow(id, { input_json, async: true })`
2. `biz.WorkflowUsecase` → `data/engine.go`（旧 runtime）
3. 解析 VueFlow definition，从 `start` 顺序执行 7 类节点
4. 前端轮询 `GetRun`

**已知问题**：
- `async` 参数无实际异步语义
- 取消不中断执行中 goroutine
- `ExecuteStream` 遇 LLM 即返回，后续节点不执行
- output_json 来自全部 Variables，非严格 end 输出

### 7.2 运行（目标，Phase 0.7）

```go
cfg := entity.ExecuteConfig{
    ID: workflowID,
    From: vo.FromLatestVersion,
    Mode: entity.ExecuteModeRelease,
    TenantID: auth.GetTenantID(ctx),
}
exec, _, err := uc.wfEngine.SyncExecute(ctx, cfg, inputMap)
```

---

## 八、代码级修复清单

### 8.1 合规重构剩余（Phase 0.3–0.7）

| 任务 | 文件/范围 | 优先级 |
|------|-----------|--------|
| gorm-gen → Ent | `repository.go`、`conversation_repository.go` | P0 |
| Wire 接线 | `cmd/mindcore/wire.go`、`data/data.go` | P0 |
| biz 切 Engine | `biz/workflow.go` | P0 |
| 删 runtime | `infra/runtime/`（17 文件）、`data/engine.go` 旧构造 | P0 |
| external 适配器 | `external/providers.go` + biz Usecase 包装 | P0 |
| 画布格式 adapter | VueFlow ↔ Coze canvas | P1（defer） |

### 8.2 旧 runtime 字段契约（7 节点主链路，与引擎切换独立）

| 文件 | 问题 | 修复 |
|------|------|------|
| `runtime/nodes.go` | start 未读 node config | startNode 持有 config |
| `runtime/nodes.go` | knowledge query panic 风险 | 安全取值 |
| `runtime/nodes.go` | end output 未作最终输出 | Engine 记录 FinalOutput |
| `runtime/engine.go` | ExecuteStream 不完整 | Phase 1 文档标注或修复 |
| `VariableAssignConfig.vue` | 字段与后端不一致 | 对齐 `target_variable/source_variable/expression` |
| `StartConfig.vue` | 三套字段混用 | 统一 `variables[]` |
| `KnowledgeConfig.vue` | 假数据 | 接 `ListKnowledges` |

---

## 九、Run / Trace 设计（Phase 1）

当前 Run 仅记录 workflow 级 input/output/status。Coze 式调试需 `workflow_run_event` + `GetRunTrace` + RunPanel Trace tab。Ent `node_execution` schema 已扩展，待新引擎接线后写入。

---

## 十、Resource Library（Phase 1）

Workflow 应作为资源库资源（`resource_type=workflow`）。当前 Workflow 在 Develop 路径，ResourceService 未接入。

---

## 十一、验收清单

### 11.1 当前可验收（旧 runtime，7 节点）

- [ ] start→llm→end 默认链路跑通
- [ ] Start 变量能被 LLM `{{.query}}` 使用
- [ ] VariableAssign 字段对齐后能写目标变量
- [ ] 保存/刷新不丢节点和坐标
- [ ] 发布生成 workflow_version

### 11.2 Phase 0.7 后验收（新 Engine）

- [ ] Wire 启动无 panic
- [ ] biz 调用 `*Engine.SyncExecute`
- [x] `infra/runtime` 已删除（2026-05-31）
- [ ] Ent 全量，无 gorm-gen import
- [ ] external Providers 非 noop

### 11.3 Phase 1 验收

- [ ] 流式全链路
- [ ] Run trace / GetRunTrace
- [ ] ResourceService 接入
- [ ] async 语义一致

---

## 十二、不允许再发生的情况

- 前端只改 `registry.ts` executable=true，后端无 executor
- 节点 setter 与后端 struct 不一致仍能保存
- Candidate 节点进入 publish/run
- 新增 DDD 巨型 interface（`workflow.Service` 50+ 方法类）
- crossdomain 式全局 noop Provider 长期不接线
- 文档仍写 `interface.go` / `service/` 目录（已平铺删除）

---

**更新时间**: 2026-05-23
