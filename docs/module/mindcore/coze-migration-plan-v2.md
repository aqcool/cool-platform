# Coze Studio → MindCore 迁移计划（v2）

> **文档类型**: 迁移主计划（单一事实源）  
> **最后更新**: 2026-05-31  
> **Coze 参考**: `/Users/anqiang/Desktop/project/coze-studio`（重点 `backend/domain/workflow`、`backend/application` 仅作依赖顺序参考）  
> **MindCore 路径**: `app/mindcore/`  
> **关联**: [架构差异摘要](./coze-architecture-diff-and-migration-order.md) · [Workflow 契约](./workflow-contract.md) · [迁移指南](./migration-guide.md)

---

## 0. 文档地位

本文档替代「按 Coze 模块堆 Schema / 补 crossdomain」的旧思路，作为 **Coze → MindCore 迁移的唯一排期依据**。

与下列文档冲突时，以 **本文 + 代码** 为准：

- `migration-guide.md`（历史状态可能滞后）
- `plan.md` / `todo.md`（任务粒度，需服从本文 Phase）
- `../../coze-studio-migration-plan.md`（早期总体计划，已过时）

---

## 1. MindCore 灵魂（分层，不搬聚合层）

| 层 | 职责 | 禁止 |
|----|------|------|
| **Service** | HTTP/gRPC、参数转换 | 业务编排、调 SDK |
| **Biz** | 用例编排、校验、状态机、多 Repo 协作；依赖 **接口** | 实现工作流节点、HTTP 客户端、解析器细节 |
| **Data** | Ent CRUD、事务、Repo 实现 | 业务规则、DAG 执行 |
| **Infra** | 可替换技术能力：`workflow`、`integration`、`parser`、`coderunner`… | 租户策略、发布语义 |
| **外服** | core / storage / gateway / message | — |

**模块通信**：

- **不迁移** Coze `crossdomain.SetDefaultSVC()`。
- **替代方案**：Biz 注入各模块 `XxxRepo`；`infra/workflow/external` 注入 Provider（LLM、Knowledge、Plugin…），由 Wire 显式组装。

**`infra/runtime`**：

- 仅为 **编译/启动占位**（boot stub），`RunWorkflow*` 为 TODO。
- **禁止**在此实现节点或投入功能；切到 `infra/workflow` 后 **删除**。

---

## 2. 明确不迁移的 Coze 聚合层（OUT）

| Coze 组件 | 作用 | MindCore |
|-----------|------|----------|
| `crossdomain/*` + `SetDefaultSVC` | 全局跨模块门面 | **OUT** |
| `application` 三层 Service 结构 | 单体启动编排 | **OUT**（仅参考 init 依赖顺序 → Wire） |
| `search` + ResourcePacker + ES | 资源索引与动作元数据 | **OUT** → Library 分类型 List API |
| `ResourceEventBus` / `ProjectEventBus` | 刷 ES 索引 | **OUT** |
| `crossdomain/agentrun` | Agent 运行门面 | **OUT** → Conversation + workflow |
| `crossdomain/message` 独立门面 | 跨模块消息 | **OUT** → MessageRepo |
| `ctxcache` | 全局请求缓存 | **OUT** |
| `appinfra.AppDependencies` | 单体依赖袋 | **OUT** |
| `openauth` | 开放平台密钥 | **OUT** → core apikey |
| `user` / `upload` | 用户与文件 | **OUT** → core / storage |
| `permission` domain | 空间权限 | **OUT** → core OpenFGA |
| `template` 模板市场 | 市场分发 | **OUT**（无产品需求不建 Biz） |
| `datacopy` 跨 space | 跨工作区复制 | **OUT**（仅保留租户内 `resource_copy_task` 可选） |
| Coze Plugin OAuth 完整运行时 | 插件授权生态 | **OUT** |
| NSQ / ES / Milvus / OceanBase | 中间件栈 | **不照搬** |

---

## 3. 与 Coze 刻意区分（DIFF）

| 维度 | Coze | MindCore |
|------|------|----------|
| 租户 | `space_id` | `tenant_id`（core） |
| 模型 | `modelmgr` | **integration** |
| 外部能力 | Plugin 三层 | **Integration 两层** + Plugin 作工作流资源 |
| 工作流画布 | Coze Canvas JSON | VueFlow definition（需 **ADR：adapter 或切 Canvas**） |
| Agent | 宽表 draft | 窄表 + `config_json` 版本 |
| Workflow 表 | meta + draft | 单表 `workflow` + `workflow_version` |
| 资源发现 | ES 全局搜索 | **资源库 List + Folder** |
| 文件 | upload 内置 | **storage 服务** |
| Agent 发布 | 五域级联 + connector | **全量级联发布**（Phase 5，Biz `AgentPublishOrchestrator`） |

---

## 4. 能力三分法（每个 API/表先归类）

| 标记 | 含义 | 示例 |
|------|------|------|
| **MIGRATE** | 必须有，按分层实现 | workflow 执行、conversation SSE、knowledge 切片 |
| **ADAPT** | 概念类似，实现不同 | modelmgr→integration；search→List；publish→简化 Biz |
| **SKIP** | 故意不要 | crossdomain、ES search、template 市场、跨 space datacopy |

**纪律**：SKIP 不写 Biz；MIGRATE 必须先有 Biz 用例再保留/新增 Schema。

---

## 5. 分阶段计划

### Phase 0 — 治理与契约（约 1 周）

| ID | 动作 | 验收 | 状态 |
|----|------|------|------|
| 0.1 | 团队对齐本文 OUT/DIFF 清单 | PR 评审引用本节 | **DONE** |
| 0.2 | **冻结 Schema**：无 Biz 用例不新增 Ent | CI/评审检查 | **DONE** |
| 0.3 | **画布 ADR**（VueFlow ↔ Coze Canvas）写入 `workflow-contract.md` | 决策记录在案 | **DONE** |
| 0.4 | 定义 `infra/workflow/external` Provider 列表 | 文档 + 空接口 | **DONE** |
| 0.5 | 修正 `todo.md`/`plan.md` 中与 runtime stub 矛盾的 DONE | 状态与代码一致 | **DONE** |

---

### Phase 1 — `infra/workflow` 落地（约 3–4 周，硬瓶颈）

**目标**：从 Coze **只移植执行域**，不移植 application/crossdomain。

**Coze 参考路径**（只读）：

```
backend/domain/workflow/internal/compose
backend/domain/workflow/internal/execute
backend/domain/workflow/internal/nodes/*
backend/domain/workflow/service/executable_impl.go
```

**MindCore 目录目标**：

```
app/mindcore/internal/infra/workflow/
├── engine.go
├── compose/
├── execute/
├── nodes/           # MVP 先 7–10 类，再扩展
└── external/        # 替代 crossdomain
    ├── llm.go       # → integration
    ├── knowledge.go
    ├── plugin.go
    ├── variables.go
    ├── database.go
    └── storage.go   # → storage 服务客户端
```

**MVP 节点（与前端 executable 对齐）**  
Entry/Start、LLM、KnowledgeRetriever、Selector、HTTPRequester、VariableAssigner、Exit/End。  
其余节点：registry **candidate**，禁止 publish/run。

**禁止**：

- 新建 `crossdomain`
- 在 `infra/runtime` 写实现
- 一次 port 70+ 节点

**验收**：

- [x] `infra/workflow` 存在，Wire 可注入
- [x] 单测：Entry→LLM→Exit 通过
- [x] external Provider 非 noop（LLM 走 integration）

---

### Phase 2 — Biz 接线 + 删除 runtime（约 1 周）

| ID | 动作 |
|----|------|
| 2.1 | `biz.Engine` 由 `workflow.Engine` 实现 |
| 2.2 | `WorkflowUsecase`、`ConversationUsecase` 切新引擎；错误映射 `biz/errors.go` |
| 2.3 | Wire 注入 `workflow.NewEngine`；删除 `data.NewEngine`、`infra/runtime` |
| 2.4 | Biz 不再 import `infra/runtime` |

**验收**：

- [x] 服务启动无 `infra/runtime` 依赖（stub 已删除，2026-05-31）
- [x] Workflow 运行 + Conversation SSE 有真实输出（`verify-coze-migration-phases.sh` §3.1–3.3）
- [x] `node_execution` 有写入（`verify-coze-migration-phases.sh` §3.1 run-trace）

---

### Phase 3 — 主链路产品验收（约 2 周）

| 链路 | Biz | Infra | Data / 外服 |
|------|-----|-------|-------------|
| 画布保存/发布 | WorkflowUsecase | — | workflow/version |
| 测试运行 | TestRunWorkflow | workflow | node_execution |
| 对话 SSE | ConversationUsecase | workflow 流式 | message |
| 知识库 | KnowledgeUsecase | parser | **storage** + chunk |
| 模型 | — | workflow→integration | integration |

**验收**：

- [x] Workflow：创建 → 保存 → 发布 → 测试运行成功
- [x] 会话 SSE 有 assistant 回复
- [x] 文档上传 → chunk → knowledge 节点可检索
- [x] 文件走 storage，无 S3 空实现静默成功（未配置时 `noopS3Uploader` 显式报错）

**验收命令**（唯一闸门）：

```bash
# 离线：Phase 0–2 + 编译
./scripts/verify-coze-migration-phases.sh

# 完整 Phase 3（需 mindcore + LLM integration + storage）
MINDCORE_BASE_URL=http://127.0.0.1:8400 ./scripts/verify-coze-migration-phases.sh
```

联调细节见 [debug-guide.md](./debug-guide.md)。快速单测仍可用 `scripts/verify-mindcore-mainline.sh`。

---

### Phase 4 — 资源域（约 2 周，无 Search 聚合）

| 模块 | Coze 参考 | MindCore |
|------|-----------|----------|
| Plugin/Tool | application/plugin | 补版本/发布 Biz |
| Prompt | application/prompt | 维持 |
| Memory | application/memory | 接入 workflow external.variables |
| Database | application/memory/database | 简化 online 发布 Biz |
| Knowledge | application/knowledge | parser + storage，关键词检索 |
| Folder/Resource | — | Cool 自有 metadata |

**验收**：

- [x] 各模块 API 独立可用（list/create）
- [x] workflow 可引用真实资源 ID（`database` / `knowledge_retrieval` 节点；plugin 可选 `MINDCORE_TEST_PLUGIN_ID`）

```bash
MINDCORE_BASE_URL=http://127.0.0.1:8400 ./scripts/verify-coze-migration-phases.sh
```

---

### Phase 5 — Agent / App 全量发布编排（约 2 周）

**Coze 参考**：`application/singleagent/publish.go` + domain `PublishMeta` / `PublishAgentTools` / `PublishCMDs` / `PublishDatabase` / connector。

**MindCore `PublishAgent` 语义（`biz.AgentPublishOrchestrator`，非简化）**：

1. 校验 `config_json` 内资源 ID 存在且同 tenant（plugin/tool/database/knowledge/workflow/variables_meta）  
2. `VariablesMetaUsecase.PublishMeta` → 版本化 variables_meta  
3. `agent_tool_draft` → `agent_tool_version`（按 agent 版本号）  
4. `shortcut_command` 草稿 → online（`is_online=1`）  
5. `agent_to_database` 草稿 → `online_databases` 快照  
6. 写 `single_agent_publish` 流水 + 更新 `single_agent_version` / agent 状态  
7. Connector：`kv_entries` 存 `AgentPublishInfo`；`GetPublishConnectorList` / `PublishAgentToConnector` 读真实状态（白名单 999 SDK / 1024 API，对齐 Coze consts）

**App / Chatflow**：`PublishApp` 绑定 `default_workflow_id` 的 `workflow.current_version` 到 release record。  
**仍 SKIP**：`app_conversation_template_*` 全套 draft/online、ES 项目事件、crossdomain connector 服务。

**验收**：

- [x] 发布记录可查（`publishRepo.Create`）；非法引用发布失败  
- [x] GetOnlineAgent 读已发布版本快照  
- [x] Connector 列表/绑定非静态占位  
- [x] 每 connector 独立 `single_agent_version` 行（`connector_id` + `UpsertConnectorPublishedVersion` / `ResolveOnlineVersion`）

**验收命令**（与 Phase 3–4 同一脚本 §5 段；需先跑通 §3–4）：

```bash
MINDCORE_BASE_URL=http://127.0.0.1:8400 ./scripts/verify-coze-migration-phases.sh
# 成功行：PHASE 0–5 ACCEPTANCE PASSED
```

---

### Phase 6 — 差异化增强（按需）

| 项 | 优先级 |
|----|--------|
| Integration 扩展 | P1 |
| MindCore + core OpenFGA | P1 |
| Qdrant 向量 | P2 |
| Shortcut command | **DONE**（`ShortcutCommandService` CRUD + 发布级联） |
| Connector 真发布 | **DONE**（`connector_id` 版本行 + KV 元数据） |
| DebugWorkflowNode | **DONE**（`Engine.DebugNode`） |
| workflow_run_event | **DONE**（流式 run 写入 `workflow_run_event`） |
| Card / Voice | LATER |

---

### Phase 7 — 数据 ETL（Phase 3 通过后）

不做「挂载 Coze MySQL」。仅脚本 ETL：`space→tenant`、workflow 合并、agent JSON 转换、conversation/message 等。  
详见 [coze-architecture-diff-and-migration-order.md §9](./coze-architecture-diff-and-migration-order.md#9-功能迁移-vs-数据迁移)。

---

## 6. 路线图总览

```text
Phase 0  治理 + 画布 ADR + external 契约          [~1w]
   ↓
Phase 1  infra/workflow（MVP 节点 + external）     [~3–4w]  ★
   ↓
Phase 2  Biz 接线，删除 infra/runtime               [~1w]
   ↓
Phase 3  主链路验收（WF + Conv + Knowledge）        [~2w]
   ↓
Phase 4  资源域                                    [~2w]
   ↓
Phase 5  Agent/App 全量发布编排                      [~2w]
   ↓
Phase 6  差异化增强                                [按需]
   ↓
Phase 7  Coze 数据 ETL                             [可选]
```

**并行约束**：Phase 4/5 可提前设计 Biz 接口，但 **运行态依赖 Phase 1–3**。

---

## 7. 团队执行约束

1. Coze 代码仅作 **`domain/workflow` + nodes** 参考，禁止复制 `application`/`crossdomain` 目录结构。  
2. 新需求先标 MIGRATE/ADAPT/SKIP。  
3. **Biz 不膨胀**：重逻辑在 `infra/workflow` 等；Biz 编排。  
4. **`infra/runtime` 已删除**；禁止在新路径复现「第二套引擎」，执行只走 `infra/workflow`。  
5. 验收以 **Phase 3 清单** 为准，不以表/API 数量为准。  
6. 目标不是 Coze parity，是 **Cool-Platform 多租户 AI 中枢可运行**。

---

## 8. Coze 模块 → MindCore 落点（速查）

| Coze | 落点 | 标记 |
|------|------|------|
| user/space | core | ADAPT（外迁） |
| permission | core OpenFGA | ADAPT |
| upload/files | storage | ADAPT |
| modelmgr | mindcore integration | ADAPT |
| domain/workflow | **infra/workflow** | MIGRATE |
| plugin | mindcore plugin + external | MIGRATE |
| knowledge | mindcore knowledge + infra/parser | MIGRATE |
| memory | mindcore memory/database | MIGRATE |
| singleagent | mindcore agent（全量级联发布） | ADAPT |
| app/conversation | mindcore app/conversation | MIGRATE |
| search | — | SKIP |
| crossdomain | — | SKIP |
| template/shortcut/connector/datacopy | 见 Phase 5/6/SKIP | SKIP 或 LATER |

---

## 9. 相关文档

| 文档 | 用途 |
|------|------|
| [coze-architecture-diff-and-migration-order.md](./coze-architecture-diff-and-migration-order.md) | 差异摘要、Coze 依赖图、数据 ETL 备注 |
| [workflow-contract.md](./workflow-contract.md) | 节点矩阵、画布、Trace |
| [migration-guide.md](./migration-guide.md) | 联调命令、历史表清单 |
| [architecture.md](./architecture.md) | MindCore 内部分层 |
| [todo.md](./todo.md) | 可执行任务（须服从本文 Phase） |

---

**维护**：每完成一个 Phase，更新本文验收勾选与 `coze-architecture-diff` §7 完成度表。

---

## 10. Phase 0–3 完成状态（2026-05-31）

| Phase | 状态 | 验收 |
|-------|------|------|
| **0 治理** | **DONE** | `verify-coze-migration-phases.sh` §Phase 0 |
| **1 infra/workflow** | **DONE** | 同上 §Phase 1（单测 + Wire + integration LLM） |
| **2 Biz 接线** | **DONE** | 同上 §Phase 2；`infra/runtime` 已删除 |
| **3 主链路** | **DONE** | `MINDCORE_BASE_URL=... ./scripts/verify-coze-migration-phases.sh` §3 全绿 |
| **4 资源域** | **DONE** | 同上脚本 §4（prompt/database/variables-meta + workflow database 节点） |
| **5 Agent/App 发布** | **DONE** | 同上脚本 §5 全绿（`PHASE 0–5 ACCEPTANCE PASSED`） |
| **Agent/App 能力对齐** | **未完工** | 见 [agent-app-coze-capability-matrix.md](./agent-app-coze-capability-matrix.md)；勿与 Phase 5 混为一谈 |

**Phase 6+ 按需**（Integration/OpenFGA/Qdrant 等）；**Phase 7 ETL** 未开始 — 见上文 §5–§7。

| 后续项 | 说明 |
|--------|------|
| Storage 微服务 | knowledge 已走 S3/MinIO 或 `storage.service_url`；`external.Storage` 供 workflow 节点后续接线 |
| 70+ Coze 节点 | **不迁移**；当前 ~30 类 VueFlow 可执行 + 类型别名 |
| Phase 7 ETL | 未开始 |
