# Coze Studio 与 MindCore 架构差异及迁移顺序

> **最后更新**: 2026-05-31  
> **Coze 参考路径**: `/Users/anqiang/Desktop/project/coze-studio/backend`  
> **MindCore 路径**: `app/mindcore/`  
> **迁移排期（主计划）**: **[coze-migration-plan-v2.md](./coze-migration-plan-v2.md)** — Phase 0–7、OUT/DIFF 清单、验收标准  
> **相关文档**: [数据库设计](./database.md) · [迁移指南](./migration-guide.md) · [架构细节](./architecture.md) · [Workflow 契约](./workflow-contract.md)

---

## 1. 文档目的

本文档回答三个问题，帮助在迁移过程中「不乱」：

1. **Coze 和 MindCore 架构上差在哪？**
2. **功能模块之间的依赖关系是什么？**
3. **应该按什么顺序迁移/补齐能力？**（**详细排期见 [coze-migration-plan-v2.md](./coze-migration-plan-v2.md)**）

> **重要结论**：MindCore 不是 Coze MySQL 库的 Ent 移植，而是在 Cool-Platform 多服务架构下、受 Coze 产品启发的**多租户重实现**。功能域大部分有对应，但数据模型与编排方式不兼容，不能指望直接挂载 Coze 生产库。
>
> **不迁移 Coze 聚合层**：`crossdomain`、`search`/ES、`application` 三层 Service 壳、EventBus 刷索引等 — 见 v2 计划 §2 OUT 清单。MindCore 灵魂是 **Data + Biz + Infra(`workflow`)**，模块协作靠 **Wire 注入 Repo** 与 **`infra/workflow/external` Provider**，不是 `SetDefaultSVC()`。

---

## 2. 一句话对照

| | Coze Studio Backend | Cool-Platform MindCore |
|---|---|---|
| 形态 | 单体进程，DDD + crossdomain | Kratos 微服务之一 |
| 隔离 | `space_id` | `tenant_id`（`TenantMixin`） |
| ORM | GORM + gorm/gen | Ent Schema 驱动 |
| 用户/文件/密钥 | 内置在同一 backend | 外置 **core** / **storage** |
| 模型配置 | `modelmgr` | **integration**（集成管理） |
| Agent 配置 | 20+ JSON 宽表 | 窄表 + `config_json` 版本 |
| Workflow | `workflow_meta` + `workflow_draft` | 合并为单表 `workflow` |
| 模块通信 | `crossdomain.SetDefaultSVC()` | **Biz 注入 Repo** + **`infra/workflow/external` Provider**（Wire，无全局单例） |
| 工作流引擎 | `domain/workflow` | **`infra/workflow`**（`infra/runtime` 仅为启动 stub，将删除） |

---

## 3. 宏观架构对比

### 3.1 Coze Studio（单体）

```
HTTP Handler
    → Application（singleagent / workflow / conversation / …）
        → Domain + DAL
        → crossdomain（模块间解耦）
        → infra（OSS / Redis / ES / EventBus / Milvus …）
```

Coze 在 `application/application.go` 中按依赖分三批初始化：

- **L0 基础**：user、upload、prompt、modelmgr、connector、template、openauth
- **L1 一级业务**：plugin、memory（variables + database）、knowledge、workflow、shortcutcmd
- **L2 编排层**：singleagent、app、search、conversation

### 3.2 Cool-Platform（微服务）

```
gateway
    → core（租户 / 账号 / 权限 / APIKey）
    → mindcore（Agent / Workflow / Knowledge / Conversation …）
    → storage（文件）
    → message（邮件 / 短信 / IM）
```

MindCore 内部分层：

```
Service → Biz（用例编排、多 Repo）
            ↓
         Data（Ent Repo，纯持久化）
            ↓
         Infra
            ├── workflow/     ← 工作流执行（Coze domain/workflow 能力落点）
            ├── integration/  ← 模型与外部集成
            ├── parser/       ← 文档解析
            └── runtime/      ← 仅启动占位（boot stub，禁止扩展）
```

### 3.3 架构对照图

```mermaid
flowchart LR
  subgraph coze["Coze — 单体"]
    C_APP[Application]
    C_DOM[Domain]
    C_CROSS[crossdomain]
    C_INFRA[infra]
    C_APP --> C_DOM --> C_CROSS --> C_INFRA
  end

  subgraph cool["Cool-Platform"]
    CORE[core]
    MC[mindcore]
    ST[storage]
    CORE --> MC
    ST --> MC
  end
```

---

## 4. 模块映射（Coze → Cool-Platform）

| Coze 模块 | 职责 | Cool-Platform 落点 | 状态（2026-05 代码） |
|-----------|------|-------------------|---------------------|
| `user` / `space` | 用户、工作空间 | **core** tenant/account | 外迁 |
| `permission` | 权限 | **core** OpenFGA | 外迁 |
| `upload` / `files` | 文件 | **storage** | 外迁 |
| `openauth` / `api_key` | API 密钥 | **core** apikey | 外迁 |
| `modelmgr` | 模型实例 | **mindcore** integration | 已重做 |
| `connector` | 发布渠道 | 部分表字段 | **缺独立模块** |
| `prompt` | Prompt 资源 | mindcore prompt | 有 API |
| `template` | 模板市场 | ENT 有 `template` 表 | **无 biz/service** |
| `plugin` | 插件/工具 | mindcore plugin | 有 API |
| `memory/variables` | 变量 | mindcore memory | 有 API |
| `memory/database` | Bot 内置数据库 | mindcore database | 有 API |
| `knowledge` | 知识库/RAG | mindcore knowledge | 有 API |
| `workflow` | 工作流 | mindcore workflow | CRUD 有，**引擎未完成** |
| `shortcutcmd` | 快捷指令 | ENT 有表 | **无 biz/service** |
| `singleagent` | Bot 编排+发布 | mindcore agent | CRUD 有，**未编排子模块** |
| `app` | 应用/Chatflow | mindcore app + chatflow_role | 部分 |
| `conversation` | 会话/消息 | mindcore conversation | 有，依赖引擎 |
| `search` | 全局搜索 | — | **SKIP**（用 Library List，见 v2 §2） |
| `datacopy` | 跨空间复制 | ENT 有 `data_copy_task` | **SKIP** 跨 space；租户内复制 LATER |
| — | 项目文件夹 | mindcore folder | Cool 新增 |
| — | 集成管理 | mindcore integration | Cool 新增 |

---

## 5. 依赖关系

### 5.1 Coze 模块依赖（简化）

```mermaid
flowchart BT
  INFRA[infra]

  subgraph L0["L0 — 只依赖 infra"]
    USER[user]
    UPLOAD[upload]
    PROMPT[prompt]
    MODEL[modelmgr]
    CONN[connector]
  end

  subgraph L1["L1 — 一级业务"]
    PLUGIN[plugin]
    MEM[memory]
    KNOW[knowledge]
    WF[workflow]
    SHORT[shortcutcmd]
  end

  subgraph L2["L2 — 编排层"]
    AGENT[singleagent]
    APP[app]
    CONV[conversation]
    SEARCH[search]
  end

  INFRA --> L0
  L0 --> PLUGIN
  L0 --> MEM
  MEM --> KNOW
  PLUGIN --> WF
  MEM --> WF
  KNOW --> WF
  L1 --> AGENT
  L1 --> APP
  AGENT --> CONV
  AGENT --> SEARCH
  APP --> SEARCH
```

**Coze Agent 发布级联**（L2 核心复杂度）：

```
Publish Agent
  ├── VariablesDomainSVC.PublishMeta
  ├── PluginDomainSVC.PublishAgentTools
  ├── ShortcutCMDDomainSVC.PublishCMDs
  ├── DatabaseDomainSVC.PublishDatabase
  └── 按 connector 创建 SingleAgentVersion
```

### 5.2 MindCore 当前依赖（从 Wire / Usecase）

```mermaid
flowchart BT
  CORE[core: tenant + auth]
  STOR[storage: 文件]
  INT[integration: LLM]

  FOLDER[folder]
  PROMPT[prompt]
  PLUGIN[plugin]
  VAR[memory variables]
  DB[database]
  KNOW[knowledge]
  WF[workflow CRUD]
  ENGINE[infra/workflow.Engine]

  AGENT[agent]
  APP[app]
  CONV[conversation]

  CORE --> FOLDER
  CORE --> AGENT
  INT --> ENGINE
  KNOW --> ENGINE
  VAR --> ENGINE
  WF --> ENGINE
  ENGINE --> CONV
  WF --> CONV
  APP --> CONV
  AGENT --> CONV
```

**与 Coze 的关键差异**：

1. **Agent 是孤岛**：`AgentUsecase` 只操作 agent/version/publish Repo，发布未做资源校验与 `publishRepo` 流水（见 v2 Phase 5）。
2. **Conversation 绑 Workflow Engine**：`ConversationUsecase` → `biz.Engine` → **`infra/workflow.Engine`**（Wire 经 `data.NewEngine`，v2 Phase 1–2 已完成）。
3. **Integration 替代 modelmgr**：LLM 经 integration；引擎装配应从 `data/engine.go` 迁出，由 Wire 注入 `workflow` + external。
4. **Search / Template / crossdomain**：**故意不迁移**；Shortcut / Connector 为 LATER 或简化占位。

---

## 6. 数据库层差异摘要

详细表结构见 [database.md](./database.md)。此处只列影响迁移决策的差异：

| 类型 | Coze | MindCore | 影响 |
|------|------|----------|------|
| 租户字段 | `space_id` | `tenant_id` | 导入需映射 |
| 时间类型 | `int64` 毫秒 | `time.Time` | 导入需转换 |
| Agent | `single_agent_draft` 宽表 | `agent` + `config_json` | 需 JSON 转换器 |
| Workflow | `workflow_meta` + `workflow_draft` | 单表 `workflow` | 需合并脚本 |
| 知识切片 | `knowledge_document_slice` | `chunk` | 表名不同，字段较对齐 |
| Bot 数据库 | `draft_database_info` / `online_database_info` | `databases` / `online_databases` | 语义需产品确认后再 ETL |
| 外迁表 | user/space/files/model_instance/api_key | core / storage | 不在 mindcore 找 |

**不能**把 Coze 的 `opencoze` 库直接给 MindCore 使用；功能 Phase 3（工作流引擎）完成前，不建议做生产数据迁移。

---

## 7. 各模块完成度（功能视角）

| 模块 | Schema | Biz/Service | 运行时 | 与 Coze 对齐 |
|------|--------|-------------|--------|-------------|
| Integration | ✅ | ✅ | ✅ | 新架构 |
| Folder | ✅ | ✅ | — | 新增 |
| Prompt | ✅ | ✅ | — | 中 |
| Plugin | ✅ | ✅ | 部分 | 中 |
| Memory/Variables | ✅ | ✅ | 部分 | 中 |
| Database | ✅ | ✅ | 有 records | 中 |
| Knowledge | ✅ | ✅ | 解析+切片+关键词 | 中高 |
| Workflow | ✅ | ✅ CRUD + 运行 | **`infra/workflow` 7 节点 MVP** | 中 |
| Agent | ✅ | ✅ CRUD + 全量级联发布 | 依赖 workflow/conversation | 中 |
| App / Chatflow | ✅ | 部分 | 依赖 Workflow | 中 |
| Conversation | ✅ | ✅ | workflow 流式 SSE | 中 |
| Shortcut | ✅ | ✅ CRUD API | gateway 显式路由 | 中 |
| Template | ✅ | ❌ | — | 未迁移 |
| Search | — | — | — | **SKIP**（差异化） |
| Connector | 表字段 | ❌ | — | LATER / API 占位 |
| Publish 编排 | ✅ | `AgentPublishOrchestrator` | connector KV | 中高 |

**当前主要差距**：Phase 3 **端到端联调**未签字；画布仍 VueFlow（70+ Coze 节点未移植）；Search/Connector Ent 按 DIFF 跳过；Phase 7 ETL 未开始。

---

## 8. 推荐迁移顺序

**完整 Phase 0–7、OUT/DIFF 清单、验收标准、团队约束** 见主计划：

👉 **[coze-migration-plan-v2.md](./coze-migration-plan-v2.md)**

### 8.1 与旧版 Phase 编号对照（便于读历史文档）

| 旧文档 Phase（本文曾用） | v2 主计划 |
|--------------------------|-----------|
| 平台地基 core/storage/integration | 已具备；v2 **Phase 0** 治理 + 持续接入 storage |
| 组织层 folder/prompt | 已基本完成；并入 v2 **Phase 4** 资源域 |
| 独立资源 plugin/memory/knowledge | v2 **Phase 4** |
| 工作流引擎 | v2 **Phase 1–2**（`infra/workflow` + 删 runtime）★ |
| Agent/App/Conversation | v2 **Phase 3–5**（主链路 → 简化发布） |
| search/template/datacopy | v2 **SKIP / Phase 6 LATER** |

### 8.2 路线图总览（v2）

```text
Phase 0  治理 + 画布 ADR + external 契约
   ↓
Phase 1  infra/workflow（MVP 节点）          ★ 硬瓶颈
   ↓
Phase 2  Biz 接线，删除 infra/runtime
   ↓
Phase 3  主链路验收（WF + Conversation + Knowledge）
   ↓
Phase 4  资源域
   ↓
Phase 5  Agent/App 简化发布
   ↓
Phase 6  差异化增强
   ↓
Phase 7  Coze 数据 ETL（可选）
```

---

## 9. 功能迁移 vs 数据迁移

| v2 功能 Phase | 若从 Coze 导数据 |
|---------------|------------------|
| Phase 0–3 完成前 | **不建议**生产 ETL |
| Phase 4 后 | plugin、knowledge 可先 ETL |
| Phase 3 后 | 合并 `workflow_meta` + `workflow_draft` → `workflow` |
| Phase 5 后 | `single_agent_draft` → `agent` + `config_json` |
| Phase 5 后 | database：确认语义后再导 |
| Phase 3 后 | conversation/message 较可直接导 |

---

## 10. 心智模型（排查时用）

遇到任意表或模块，问三句：

1. **Coze 里有没有？** — 没有则按 MindCore 自有能力理解，勿硬对齐。
2. **应该在 mindcore 还是 core/storage？** — 用户/租户/文件/密钥不在 mindcore。
3. **是同表演进还是重设计？** — 只有「同表演进」才值得写 Coze→MindCore 数据脚本。

---

## 11. 相关文档

| 文档 | 内容 |
|------|------|
| **[coze-migration-plan-v2.md](./coze-migration-plan-v2.md)** | **迁移主计划**（排期、OUT/DIFF、验收） |
| [database.md](./database.md) | MindCore 表清单 |
| [migration-guide.md](./migration-guide.md) | 联调步骤、历史表清单（状态可能滞后） |
| [workflow-contract.md](./workflow-contract.md) | 节点与画布契约 |
| [architecture.md](./architecture.md) | MindCore 内部分层与技术细节 |
| [coze-studio-architecture.md](./coze-studio-architecture.md) | Coze 源项目架构笔记 |
| [../../coze-studio-migration-plan.md](../../coze-studio-migration-plan.md) | 早期计划（已由 v2 取代） |
| [../../system/multi-tenant.md](../../system/multi-tenant.md) | 多租户模型 |

> **维护说明**：排期以 **v2 主计划** 为准；本文侧重差异与依赖图。与 `migration-guide.md` / `todo.md` 冲突时，以 **v2 + 代码** 为准。
