# MindCore 迁移文档

> **最后更新**: 2026-05-31
> **参考项目**: `/Users/anqiang/Desktop/project/coze-studio`
> **目标项目**: `/Users/anqiang/Desktop/cool-platform`

---

## 文档结构

| 文档 | 作用 |
|------|------|
| [README.md](./README.md) | 当前状态和一句话总结 |
| **[coze-migration-plan-v2.md](./coze-migration-plan-v2.md)** | **Coze 迁移主计划**：OUT/DIFF、Phase 0–7、验收、不搬 crossdomain |
| [coze-architecture-diff-and-migration-order.md](./coze-architecture-diff-and-migration-order.md) | **Coze 对照**：架构差异、模块依赖图（排期见 v2） |
| [architecture.md](./architecture.md) | **架构文档**：系统定位、技术栈、分层架构、Service/Biz/Data 层、工作流引擎、SSE 流式、资源管理、Integration、前端架构、部署架构、Coze 对比、路线图 |
| [plan.md](./plan.md) | **执行计划**：第二轮 6 Phase、依赖关系、时间估算 |
| [todo.md](./todo.md) | 当前可执行任务、状态、优先级 |
| [migration-guide.md](./migration-guide.md) | **迁移指南**：目标、原则、表结构清单、阶段计划、后端服务、ResourceService、IntegrationService、Knowledge 缺口、旧 API 残留、联调步骤、Coze 参考 |
| [workflow-contract.md](./workflow-contract.md) | **Workflow 契约**：节点矩阵、前后端定义、Runtime 语义、Trace 设计、修复清单、验收标准 |
| [ent-migration-completed.md](./ent-migration-completed.md) | **里程碑**：Ent Schema 迁移完成记录（37 个新增表、验证结果、后续工作） |

---

## 当前状态

**一句话**：`infra/workflow` 已落地并接线（7 类 MVP 节点、SSE、Trace、Agent 全量级联发布）；**Phase 3 端到端联调**与 Phase 4+ 资源域仍待验收。排期以 **[coze-migration-plan-v2.md](./coze-migration-plan-v2.md)** 为准。

**当前优先级（v2）**：
1. Phase 3：发布 → 测试运行 → 会话 SSE → storage 上传 → knowledge 检索（见 [debug-guide.md](./debug-guide.md)、`scripts/verify-mindcore-mainline.sh`）
2. Phase 4：Plugin/Tool 版本发布、workflow 节点扩展（产品决策后）
3. Phase 7：Coze 数据 ETL（未开始）

**详见**：[coze-migration-plan-v2.md](./coze-migration-plan-v2.md) | [todo.md](./todo.md) | [plan.md](./plan.md)

---

## 维护规则

1. **迁移排期单一事实源**：[coze-migration-plan-v2.md](./coze-migration-plan-v2.md)
2. **联调与表清单**：`migration-guide.md`（状态可能滞后，以 v2 + 代码为准）
3. **Workflow 契约**：`workflow-contract.md`（节点、画布、Trace）
3. **Todo 优先**：开发前先看 `todo.md`，其他文档作为参考
4. **冲突处理**：文档与代码冲突时，以代码实际实现为准
5. **里程碑独立**：已完成的重要迁移事件记录在独立的里程碑文档中

---

**更新时间**: 2026-05-17 03:18:00
