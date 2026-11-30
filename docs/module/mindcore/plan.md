# MindCore 执行计划 (第二轮)

> **创建时间**: 2026-05-03
> **上一轮**: Phase 1-4 全部完成（节点验收、模型集成化、Conversation Flow、Knowledge 增强策略）
> **原则**: 先联调验证闭环，再扩展能力

---

## Phase 5: 端到端联调验证 (1 天)

> 目标: 启动服务，跑通主链路

### 5.1 启动服务验证

| 步骤 | 操作 | 验收标准 |
|------|------|----------|
| 1 | 启动 mindcore 服务 | HTTP 8400 / gRPC 9400 正常监听 |
| 2 | 配置 LLM Integration | 创建 OpenAI-compatible 模型，连接测试成功 |
| 3 | Workflow 创建/保存/发布/运行 | `start -> llm -> end` 全链路，`status=2` |
| 4 | Chat SSE 流式 | 发消息 → LLM 流式回复 → assistant 消息持久化 |
| 5 | Knowledge 上传摄取 | 创建知识库 → 上传文档 → chunk 生成 → Workflow 检索 |

**涉及文件**: 全链路，无代码变更，纯验证

### 5.2 ChatflowRole API 验证

| 步骤 | 操作 | 验收标准 |
|------|------|----------|
| 1 | GET `/v1/workflow/chatflow-role` | 无配置时 404 |
| 2 | POST 创建角色配置 | 返回完整 JSON，`opening_message` 有值 |
| 3 | PUT 更新角色配置 | 更新成功，GET 返回新值 |

---

## Phase 6: ChatflowRole 前端集成 (1 天)

> 目标: Workflow 编辑器支持 Chatflow 角色配置面板

### 6.1 角色配置面板

| 步骤 | 操作 | 验收标准 |
|------|------|----------|
| 1 | 检测 `flow_mode=chatflow` | 编辑器加载时判断是否为对话流 |
| 2 | 增加角色配置面板 | 头像、开场白、建议问题、背景图 |
| 3 | 调用 ChatflowRole API | 保存时 POST/PUT，加载时 GET |
| 4 | Chat 入口使用开场白 | 进入 Chat 时显示 `opening_message` 作为首条消息 |

**涉及文件**:
- 前端: `views/mindcore/library/workflow/index.vue`, 新增 `ChatflowRolePanel.vue`
- API: `web/src/api/mindcore/v1/project.ts` (已有定义)

---

## Phase 7: 卡片/音色 Schema 设计 (LATER)

> 目标: Card/Voice 资源类型具备专属 schema

### 7.1 Card 资源

| 步骤 | 操作 | 验收标准 |
|------|------|----------|
| 1 | 设计 Card Ent schema | `card` 表: template, variables_json, style_json |
| 2 | 实现 Card CRUD | ResourceService adapter |
| 3 | Card 运行态 | Chat 中渲染卡片消息（需前端渲染器） |

### 7.2 Voice 资源

| 步骤 | 操作 | 验收标准 |
|------|------|----------|
| 1 | 设计 Voice Ent schema | `voice` 表: tts_provider, voice_id, params_json |
| 2 | 实现 Voice CRUD | ResourceService adapter |
| 3 | Voice 运行态 | Chat 中语音播放（需 TTS 集成） |

---

## Phase 8: Agent 运行态消费 Memory (1 天)

> 目标: Agent 运行时能读写 MemoryVariable

### 8.1 Memory 注入 Runtime

| 步骤 | 操作 | 验收标准 |
|------|------|----------|
| 1 | Runtime Engine 新增 MemoryProvider | 从 MemoryVariable 表读取变量 |
| 2 | LLM 节点 prompt 模板注入 memory | `{{.memory.xxx}}` 可用 |
| 3 | 运行后回写 memory | LLM 输出中提取变量更新 MemoryVariable |

**涉及文件**:
- 后端: `infra/runtime/engine.go`, `nodes.go`
- 后端: `biz/memory.go`, `data/memoryvariable.go`

---

## Phase 9: Knowledge 增强 (2-3 天, LATER)

> 目标: 向量检索 + 文档解析能力

### 9.1 向量检索

| 步骤 | 操作 | 验收标准 |
|------|------|----------|
| 1 | 设计 embedding 接口 | `ChunkSearcher` 支持向量相似度 |
| 2 | 接入 embedding 模型 | OpenAI-compatible embedding API |
| 3 | Chunk 存储向量 | `chunk` 表新增 `embedding` 字段 |
| 4 | TopK 相似度检索 | `SearchByKeyword` 升级为向量检索 |

### 9.2 PDF/DOCX 解析

| 步骤 | 操作 | 验收标准 |
|------|------|----------|
| 1 | 接入 PDF parser | 支持 `application/pdf` |
| 2 | 接入 DOCX parser | 支持 `application/vnd.openxmlformats-officedocument.wordprocessingml.document` |
| 3 | 端到端验证 | 上传 PDF → 解析 → chunk → 检索 |

---

## Phase 10: 其他增强 (LATER)

| 任务 | 估算 | 说明 |
|------|------|------|
| Provider 调用适配扩展 | 1-2 天 | Claude/Gemini 非 OpenAI-compatible |
| 测试补齐 | 2-3 天 | Runtime/SendMessage/Knowledge 覆盖 |
| 清理旧 `chat-message.ts` | 0.5 天 | 统一到 mindcore conversation API |
| ResourceService 深化 | 1-2 天 | 搜索索引、跨类型引用、资源权限 |
| 集成服务后端模型深化 | 2-3 天 | 外部集成真实调用、Git 同步、Secret 加密轮换 |
| 后端文档与 proto 规划同步 | 持续 | 新增 API 前先更新文档 |

---

## 依赖关系

```
Phase 5 (联调验证) ← 最高优先级，验证 P0 闭环
    ↓
Phase 6 (ChatflowRole 前端) ← 依赖 Phase 5 验证通过
    ↓
Phase 7 (Card/Voice) ← LATER，可并行
Phase 8 (Memory 运行态) ← 可并行
Phase 9 (Knowledge 增强) ← LATER，可并行
Phase 10 (其他增强) ← LATER
```

## 时间估算

| Phase | 估算 | 优先级 |
|-------|------|--------|
| Phase 5 | 1 天 | P0 |
| Phase 6 | 1 天 | P1 |
| Phase 7 | LATER | P2 |
| Phase 8 | 1 天 | P1 |
| Phase 9 | 2-3 天 | P2 |
| Phase 10 | LATER | P2 |

**总计**: 2 天完成 P0+P1 核心项

---

**更新时间**: 2026-05-17 03:18:00
