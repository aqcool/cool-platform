# MindCore 前端系统性迁移设计文档

> **创建日期**: 2026-04-27
> **更新日期**: 2026-04-27 (v2 - 架构修正)
> **参考项目**: `/Users/anqiang/Desktop/project/coze-studio`
> **目标项目**: `/Users/anqiang/Desktop/cool-platform/web/src/views/mindcore`

---

## 零、架构认知澄清 (重要)

### 0.1 Coze-Studio 的正确页面组织

Coze-Studio `apps/coze-studio/pages/` 下只有 **3 个业务主页面**：

| 页面文件 | 功能 | 说明 |
|---------|------|------|
| `develop.tsx` | 项目开发工作区 | 包含 Bot 列表 + 文件夹管理 |
| `library.tsx` | 资源库聚合页 | 包含 plugin/workflow/knowledge/prompt/database 等子资源 |
| `explore.tsx` | 探索市场 | 浏览模板/插件市场（可选功能）|

**关键理解**：`agents`、`workflows`、`apps` 等不是独立页面，而是作为 `library` 或 `develop` 的**子功能**。

### 0.2 MindCore 当前架构问题

| 问题 | 描述 | 影响 |
|------|------|------|
| **agents 作为独立路由** | `/mindcore/agents` 是独立菜单 | 违反 Coze-Studio 设计，应该只是 develop/library 的子组件 |
| **workflows 作为独立路由** | `/mindcore/workflows` 是独立菜单 | 同上，应该只是 library 的子组件 |
| **apps 作为独立路由** | `/mindcore/apps` 是独立菜单 | 同上，应该只是 develop 的子组件 |
| **路由与功能不匹配** | develop 已整合 agents/apps，但菜单还是分离的 | 用户体验不一致 |

### 0.3 目标架构

```
MindCore 页面结构（按 Coze-Studio 风格）:

┌─────────────────────────────────────────────────────────────┐
│  主布局 (MindcoreLayout)                                     │
│  ├── 资源库 (/library)  ← 聚合页                             │
│  │   ├── 插件 Tab    → plugins/                              │
│  │   ├── 工作流 Tab   → workflows/ (作为子组件)               │
│  │   ├── 对话流 Tab   → conversation-flows/                  │
│  │   ├── 知识库 Tab   → knowledge/                           │
│  │   ├── 提示词 Tab   → prompts/                             │
│  │   └── 数据库 Tab   → databases/                           │
│  │                                                             │
│  ├── 项目开发 (/develop) ← 主页面                             │
│  │   ├── 文件夹导航   → folders/                             │
│  │   ├── 智能体列表   → agents/ (作为子组件，不是独立路由)     │
│  │   └── 应用列表     → apps/ (作为子组件，不是独立路由)       │
│  │                                                             │
│  └── 探索市场 (/explore) ← 可选功能                           │
│      └── 模板/插件浏览                                        │
└─────────────────────────────────────────────────────────────┘

⚠️ 注意：
- /mindcore/agents 不是独立路由入口
- /mindcore/workflows 不是独立路由入口
- /mindcore/apps 不是独立路由入口
这些都只是页面的子组件（Tab/列表）
```

---

## 一、现状分析

### 1.1 当前目录结构（问题状态）

```
web/src/views/mindcore/
├── # ⚠️ 问题：agents/apps/workflows 是独立目录，不是子组件
├── agents/              # ❌ 不应该独立目录，应该作为 develop/library 子组件
│   ├── index.vue        # 305行
│   ├── edit.vue         # 编辑页
│   └── model.ts
├── apps/                # ❌ 不应该独立目录，应该作为 develop 子组件
│   ├── index.vue
│   └── model.ts
├── chat/                # 聊天对话（独立功能，保留）
│   ├── index.vue        # 1009行 ⚠️
│   └── components/
├── develop/             # ✅ 项目开发主页（正确）
│   └── index.vue
├── integrations/        # 集成管理
├── library/             # ✅ 资源库聚合页（正确）
│   ├── index.vue        # 540行
│   ├── edit.vue         # 1100+行 ⚠️
│   └── knowledge/       # 知识库子模块
│       ├── index.vue    # 1595行 🚨
│       ├── detail.vue
│       ├── KnowledgeGraph.vue  # 1181行 ⚠️
│       └── components/
├── workspace/           # 工作区
├── workflows/           # ❌ 不应该独立目录，应该作为 library 子组件
│   ├── index.vue
│   ├── edit.vue         # 768行 ⚠️
│   └── workflow-editor/
```

### 1.2 目标目录结构

```
web/src/views/mindcore/
│
├── # ============ 主页面（路由入口）============
├── library/             # ✅ 资源库聚合页（改造）
│   ├── index.vue        # 主页面框架（Tab 切换）
│   ├── edit.vue         # 创建/编辑弹窗
│   ├── plugins/         # 插件子组件
│   ├── workflows/       # 工作流子组件（从 workflows/ 迁移）
│   ├── knowledge/       # 知识库子模块（已有）
│   ├── prompts/         # 提示词子组件
│   └── databases/       # 数据库子组件
│
├── develop/             # ✅ 项目开发主页（已有，完善）
│   ├── index.vue        # 主页面框架
│   ├── folders/         # 文件夹管理组件
│   ├── agents/          # 智能体子组件（从 agents/ 迁移）
│   └── apps/            # 应用子组件（从 apps/ 迁移）
│
├── chat/                # 聊天对话（独立功能）
│   └── index.vue
│
├── explore/             # 探索市场（可选）
│
├── # ============ 共享资源（Shared）============
├── shared/              # 共享组件和类型
│   ├── components/      # 通用 UI 组件
│   ├── composables/     # 通用组合式函数
│   └── types/           # 共享类型定义
│
└── # ============ 独立功能（不在主导航）============
    ├── integrations/    # 集成管理（独立功能）
    └── workspace/       # 工作区（独立功能）

### 1.2 文件统计

| 类型 | 数量 | 说明 |
|------|------|------|
| Vue 文件 | 63 | 含页面和组件 |
| TypeScript 文件 | 22 | API、types、stores、composables |
| 总文件 | 87+ | 含 backups/ 备份文件 |

### 1.3 核心问题

#### 🚨 严重问题 (必须立即处理)

| 问题 | 文件 | 影响 |
|------|------|------|
| 超大文件 | `knowledge/index.vue` (1595行) | 无法维护、无法测试 |
| 超大文件 | `KnowledgeGraph.vue` (1181行) | 无法维护 |
| 类型滥用 | 8个文件存在 `any` | 类型安全漏洞 |
| 重复代码 | 3个 index.vue 有相同卡片布局 | 修改一处需改三处 |

#### ⚠️ 高优先级问题

| 问题 | 描述 | 影响 |
|------|------|------|
| 状态管理不统一 | 仅 workflows 使用 Pinia，其他用 ref/reactive | 架构不一致 |
| 组件复用缺失 | EmptyState/CarList 等未抽取 | 代码重复 |
| API 调用分散 | 各页面直接调用 API，无数据获取层 | 难以维护 |
| UI 库混用 | Naive UI + shadcn/ui | 样式不一致 |

#### 📋 中低优先级问题

| 问题 | 描述 |
|------|------|
| 命名不一致 | 部分用 PascalCase，部分用 camelCase |
| mock.ts 残留 | workspace/mock.ts 未清理 |
| 注释代码残留 | useKnowledgeTags.ts 中大量注释掉的代码 |
| AGENTS.md 在源码 | library/knowledge/AGENTS.md 不应在此 |

---

## 二、参考项目分析

### 2.1 Coze-Studio 前端结构

Coze-Studio 是一个基于 **React + Rush Monorepo** 的前端项目，结构如下：

```
coze-studio/frontend/
├── apps/coze-studio/    # 应用入口
│   ├── pages/           # 页面
│   │   ├── library.tsx  # 资源库
│ │   ├── develop.tsx   # 开发页
│ │   ├── docs.tsx
│ │   └── plugin/       # 插件相关
│ └── routes/           # 路由配置
│
├── packages/           # 业务包 (51个)
│ ├── arch/            # 架构层核心
│ │ ├── api-schema/    # API Schema
│ │ ├── bot-api/       # API 服务层 ⭐
│ │ │ └── src/idl/    # IDL 生成的 API 定义 (40+ 个)
│ │ ├── bot-hooks/     # 业务 Hooks
│ │ └── hooks/         # 通用 Hooks
│ │
│ ├── studio/         # Bot Studio
│ │ ├── stores/bot-detail/
│ │ ├── components/
│ │ └── workspace/
│ │
│ ├── workflow/       # 工作流引擎
│ │ ├── base/store/   # 工作流 Store
│ │ ├── nodes/        # 节点定义
│ │ ├── playground/    # 工作流画布 ⭐
│ │ └── setters/      # 节点配置器
│ │
│ ├── components/     # 通用组件库
│ │ └── src/
│ │ ├── bot-semi/     # Semi 组件封装
│ │ ├── json-viewer/
│ │ └── table-view/
│ │
│ └── foundation/     # 基础层
│     ├── global-store/
│     └── layout/
│
└── config/           # 配置包
    ├── tailwind-config/
    └── ts-config/
```

### 2.2 核心设计模式

#### 2.2.1 Monorepo 分层架构

Coze-Studio 采用 **Rush Monorepo** 组织 51 个包，按职责分层：

| 层级 | 包 | 说明 |
|------|-----|------|
| 基础设施 | `config/*`, `infra/*` | ESLint、TS、构建配置 |
| 架构层 | `arch/*` | API、Hooks、Utils |
| 基础层 | `foundation/*` | 账号、空间、全局状态 |
| 公共业务 | `common/*` | 聊天、编辑器插件 |
| 功能模块 | `studio/*`, `workflow/*`, `agent-ide/*` | 具体业务 |

#### 2.2.2 IDL 驱动的 API 层

```typescript
// Coze-Studio 使用 IDL 生成类型安全的 API
// packages/arch/bot-api/src/idl/developer_api.ts (自动生成)
export class DeveloperApiService {
  async getBotDetail(request: GetBotRequest): Promise<GetBotResponse> {
    return this.httpClient.get(`/api/v1/bot/${request.bot_id}`);
  }
}

// packages/arch/bot-api/src/idl/workflow_api.ts (自动生成)
export class WorkflowApiService {
  async createWorkflow(request: CreateWorkflowRequest): Promise<CreateWorkflowResponse> {
    return this.httpClient.post('/api/v1/workflow', request);
  }
}
```

#### 2.2.3 Zustand + Immer 状态管理

```typescript
// packages/workflow/base/store/use-workflow-store.ts
import { create } from 'zustand';
import { immer } from 'zustand/middleware/immer';

interface WorkflowState {
  nodes: WorkflowNodeJSON[];
  edges: WorkflowEdgeJSON[];
  setNodes: (nodes: WorkflowNodeJSON[]) => void;
  updateNode: (id: string, patch: Partial<WorkflowNodeJSON>) => void;
}

export const useWorkflowStore = create<WorkflowState>()(
  immer((set) => ({
    nodes: [],
    edges: [],
    setNodes: (nodes) => set({ nodes }),
    updateNode: (id, patch) => set((state) => {
      const node = state.nodes.find(n => n.id === id);
      if (node) Object.assign(node, patch);
    }),
  }))
);
```

#### 2.2.4 React Router + 布局嵌套

```typescript
// apps/coze-studio/src/routes/index.tsx
export const router = createBrowserRouter([
 {
   path: '/',
   Component: Layout,
   children: [
     {
       path: 'space/:space_id',
       Component: SpaceIdLayout,
       children: [
         { path: 'bot/:bot_id', Component: AgentIDELayout },
         { path: 'library', Component: Library },
       ],
     },
     { path: 'work_flow', Component: WorkflowPage },
   ],
 },
]);
```

#### 2.2.5 Hooks 封装模式

```typescript
// packages/arch/hooks/src/use-toggle/index.ts
export const useToggle = (initialValue = false) => {
  const [value, setValue] = useState(initialValue);
  const toggle = useCallback(() => setValue(v => !v), []);
  return [value, toggle, setValue] as const;
};

// packages/studio/stores/bot-detail/src/hooks/use-bot-detail-readonly.ts
export const useBotDetailIsReadonly = () => {
  return useBotDetailStore((s) => s.readonly);
};
```

### 2.3 Coze-Studio vs MindCore 对比

| 维度 | Coze-Studio | MindCore (当前) |
|------|-------------|----------------|
| **架构** | Rush Monorepo (51包) | 单仓库 |
| **UI 框架** | React 18 + TypeScript | Vue 3 + TypeScript |
| **组件库** | Semi Design (私有) | shadcn-vue + Naive UI 混用 |
| **API 层** | IDL 自动生成 (40+ API) | 手动封装 (16个 API) |
| **状态管理** | Zustand + React Query | Pinia (仅 workflows) + ref/reactive |
| **路由** | React Router v6 + Data Router | Vue Router |
| **样式** | Tailwind + Semi Token | Tailwind + CSS Variables |
| **Hooks** | 通用 hooks 集中管理 | composables 分散 |
| **工作流引擎** | 独立 packages/workflow/ | workflow-editor/ 目录 |
| **类型管理** | 集中 types/ + IDL 生成 | 分散各 model.ts |

### 2.4 Coze-Studio 技术栈详解

#### 2.4.1 Monorepo 架构

Coze-Studio 使用 **Rush** 管理 51 个包：

```
packages/
├── arch/           # 架构层核心 (API、Hooks、Utils)
├── studio/         # Bot Studio 业务
├── workflow/       # 工作流引擎
├── agent-ide/      # Agent IDE
├── components/     # 通用 UI 组件
├── common/        # 公共业务组件
├── foundation/     # 基础层 (账号、空间)
└── data/          # 数据层 (Knowledge、Memory)
```

#### 2.4.2 状态管理: Zustand + Immer

```typescript
// packages/workflow/base/store/use-workflow-store.ts
import { create } from 'zustand';
import { immer } from 'zustand/middleware/immer';

interface WorkflowState {
  nodes: WorkflowNodeJSON[];
  edges: WorkflowEdgeJSON[];
  setNodes: (nodes: WorkflowNodeJSON[]) => void;
  updateNode: (id: string, patch: Partial<WorkflowNodeJSON>) => void;
}

export const useWorkflowStore = create<WorkflowState>()(
  immer((set) => ({
    nodes: [],
    edges: [],
    setNodes: (nodes) => set({ nodes }),
    updateNode: (id, patch) => set((state) => {
      const node = state.nodes.find(n => n.id === id);
      if (node) Object.assign(node, patch);
    }),
  }))
);
```

**特点**:
- 使用 **Immer** 处理不可变状态更新
- **Selector** 模式避免不必要的重渲染
- Store 与组件解耦，可单独测试

#### 2.4.3 React Router v6 Data Router

```typescript
// apps/coze-studio/src/routes/index.tsx
export const router = createBrowserRouter([
 {
   path: '/',
   Component: Layout,
   children: [
     {
       path: 'space/:space_id',
       Component: SpaceIdLayout,
       children: [
         { path: 'bot/:bot_id', Component: AgentIDELayout },
         { path: 'library', Component: Library },
       ],
     },
     { path: 'work_flow', Component: WorkflowPage },
   ],
 },
]);
```

#### 2.4.4 依赖注入: Inversify

```typescript
// packages/workflow/playground/src/services/workflow-save-service.ts
@injectable()
export class WorkflowSaveService {
  @inject(WorkflowGlobalStateEntity) globalState: WorkflowGlobalStateEntity;
  @inject(WorkflowNodesService) nodesService: WorkflowNodesService;
}
```

### 2.5 可借鉴设计

| 借鉴点 | Coze-Studio 实践 | MindCore 适配方案 |
|--------|-----------------|------------------|
| **分层架构** | `arch` → `foundation` → `common` → `studio` | `shared` → `features` → `pages` |
| **API 模块化** | `bot-api/idl/` 按功能分类 (workflow, knowledge, plugin) | `v1/modules/workflow.ts` 聚合 |
| **类型集中** | `bot-typings/` + IDL 生成 | `shared/types/` 集中管理 |
| **Hooks 封装** | `arch/hooks/` 通用逻辑 | `shared/composables/` 抽取 |
| **状态模式** | Zustand + Immer 不可变更新 | Pinia + Immer 插件 |
| **组件拆分** | `components/`、`setters/`、`playground/` | `components/`、`node-configs/`、`stores/` |
| **服务层** | `WorkflowSaveService`、`WorkflowValidationService` | `useWorkflowPersistence`、`useWorkflowValidation` |

---

## 三、目标架构设计

### 3.1 整体目录结构

```
web/src/views/mindcore/
│
├── # ============ 1. 特性模块 (Feature Modules) ============
├── features/                    # 特性模块 (推荐)
│   ├── workflow/                # 工作流特性
│   │   ├── pages/
│   │   │   ├── WorkflowList.vue
│   │   │   └── WorkflowEditor.vue
│   │   ├── components/
│   │   │   ├── Canvas.vue
│   │   │   ├── NodePalette.vue
│   │   │   ├── RunPanel.vue
│   │   │   ├── WorkflowNode.vue
│   │   │   └── nodes/          # 节点组件
│   │   │       ├── StartNode.vue
│   │   │       ├── LLMNode.vue
│   │   │       ├── ConditionNode.vue
│   │   │       └── ...
│   │   ├── stores/             # Pinia Store
│   │   │   └── workflow.ts
│   │   ├── composables/        # 组合式函数
│   │   │   ├── useCanvasControls.ts
│   │   │   ├── useNodeValidation.ts
│   │   │   └── useWorkflowPersistence.ts
│   │   └── types/             # 模块内类型
│   │       └── index.ts
│   │
│   ├── knowledge/              # 知识库特性
│   │   ├── pages/
│   │   │   ├── KnowledgeList.vue    # 原 library/index.vue
│   │   │   ├── KnowledgeDetail.vue  # 原 knowledge/index.vue (拆分后)
│   │   │   └── DocumentDetail.vue   # 原 knowledge/detail.vue
│   │   ├── components/
│   │   │   ├── KnowledgeHeader.vue
│   │   │   ├── DocumentList.vue
│   │   │   ├── ChunkTable.vue
│   │   │   ├── SearchPanel.vue
│   │   │   ├── FilePreview.vue      # 统一文件预览
│   │   │   ├── parsers/             # 文档解析组件
│   │   │   │   ├── TextParser.vue
│   │   │   │   ├── PdfParser.vue
│   │   │   │   └── ImageParser.vue
│   │   │   └── modals/
│   │   │       ├── CreateModal.vue
│   │   │       ├── UploadModal.vue
│   │   │       └── ImportModal.vue
│   │   ├── composables/
│   │   │   ├── useKnowledge.ts
│   │   │   ├── useDocument.ts
│   │   │   └── useSearch.ts
│   │   └── types/
│   │       └── index.ts
│   │
│   ├── agent/                  # 智能体特性
│   │   ├── pages/
│   │   │   ├── AgentList.vue
│   │   │   └── AgentEditor.vue
│   │   ├── components/
│   │   └── types/
│   │
│   ├── app/                    # 应用特性
│   │   ├── pages/
│   │   │   ├── AppList.vue
│   │   │   └── AppDetail.vue
│   │   └── components/
│   │
│   ├── chat/                   # 聊天对话
│   │   ├── pages/
│   │   │   ├── ChatSession.vue      # 会话列表
│   │   │   └── ChatConversation.vue  # 对话主体
│   │   ├── components/
│   │   │   ├── MessageList.vue
│   │   │   ├── MessageItem.vue
│   │   │   ├── StreamingMessage.vue
│   │   │   ├── ChatInput.vue
│   │   │   ├── ToolCallView.vue
│   │   │   └── ReferenceDrawer.vue
│   │   ├── composables/
│   │   │   ├── useChatSession.ts
│   │   │   └── useStreaming.ts
│   │   └── types/
│   │
│   ├── integration/            # 集成管理
│   │   ├── pages/
│   │   │   └── IntegrationPage.vue
│   │   ├── components/
│   │   │   ├── IntegrationCard.vue
│   │   │   └── TypeSelectDialog.vue
│   │   └── types/
│   │
│   ├── develop/                # 项目开发
│   │   ├── pages/
│   │   │   └── DevelopPage.vue
│   │   ├── components/
│   │   └── types/
│   │
│   └── resource/               # 资源库 (统一入口)
│       ├── pages/
│       │   ├── ResourceList.vue
│       │   └── ResourceDetail.vue
│       └── components/
│
├── # ============ 2. 共享资源 (Shared) ============
├── shared/                      # 共享资源 (新增)
│   ├── components/              # 共享 UI 组件
│   │   ├── DataTable.vue       # 通用数据表格
│   │   ├── CardGrid.vue        # 通用卡片网格
│   │   ├── FolderTree.vue       # 树形文件夹
│   │   ├── EmptyState.vue      # 空状态组件
│   │   ├── SearchBar.vue        # 搜索栏
│   │   ├── StatusBadge.vue      # 状态徽章
│   │   ├── ConfirmDialog.vue    # 确认对话框
│   │   └── FilePreview.vue      # 文件预览
│   │
│   ├── composables/            # 共享组合式函数
│   │   ├── usePagination.ts    # 分页逻辑
│   │   ├── useFilter.ts        # 筛选逻辑
│   │   ├── useListData.ts      # 列表数据加载
│   │   ├── useFormDialog.ts     # 表单对话框
│   │   ├── useFolder.ts        # 文件夹操作
│   │   └── useConfirm.ts       # 确认对话框
│   │
│   ├── types/                  # 共享类型定义
│   │   ├── pagination.ts        # 分页类型
│   │   ├── folder.ts           # 文件夹类型
│   │   ├── response.ts         # 响应类型
│   │   └── index.ts            # 导出聚合
│   │
│   └── utils/                  # 共享工具
│       ├── formatters.ts       # 格式化工具
│       ├── validators.ts        # 验证工具
│       └── index.ts
│
├── # ============ 3. 布局与路由 (Layout) ============
├── layout/                      # 布局组件 (可选)
│   └── MindcoreLayout.vue
│
└── router/                     # 路由配置 (可选)
    └── index.ts
```

### 3.2 API 层目标结构

```
web/src/api/mindcore/
├── index.ts                    # 导出聚合
│
├── v1/                         # v1 API
│   ├── index.ts               # 导出聚合 + 类型
│   │
│   ├── modules/               # 按功能模块组织 (新增)
│   │   ├── workflow.ts        # 工作流模块 (聚合)
│   │   │   ├── types.ts      # 模块类型
│   │   │   ├── workflow.ts    # Workflow API
│   │   │   ├── run.ts        # Run API
│   │   │   └── trace.ts      # Trace API
│   │   │
│   │   ├── knowledge.ts       # 知识库模块 (聚合)
│   │   │   ├── types.ts
│   │   │   ├── knowledge.ts
│   │   │   ├── document.ts
│   │   │   └── chunk.ts
│   │   │
│   │   ├── chat.ts            # 聊天模块 (聚合)
│   │   │   ├── types.ts
│   │   │   ├── conversation.ts
│   │   │   └── message.ts
│   │   │
│   │   └── resource.ts        # 资源模块 (聚合)
│   │       └── resource.ts
│   │
│   └── entities/              # 原有实体组织 (保留兼容)
│       ├── agent.ts
│       ├── app.ts
│       ├── workflow.ts
│       ├── knowledge.ts
│       ├── conversation.ts
│       └── ...
│
└── shared/                     # 共享
    ├── types/                 # 共享类型
    └── alova.ts               # Alova 实例
```

### 3.3 组件设计模式

#### 3.3.1 组件分层

```
┌─────────────────────────────────────────────────────────┐
│                    页面层 (Pages)                        │
│  features/xxx/pages/*.vue                              │
│  职责: 布局、数据加载、路由参数处理、业务流程编排       │
└─────────────────────────────────────────────────────────┘
                           ↓ props/emits
┌─────────────────────────────────────────────────────────┐
│                  业务组件层 (Components)                 │
│  features/xxx/components/*.vue                         │
│  职责: 特定业务功能的 UI 展示和交互                    │
└─────────────────────────────────────────────────────────┘
                           ↓
┌─────────────────────────────────────────────────────────┐
│                  共享组件层 (Shared)                     │
│  shared/components/*.vue                                │
│  职责: 通用 UI 组件，可跨业务复用                      │
└─────────────────────────────────────────────────────────┘
                           ↓
┌─────────────────────────────────────────────────────────┐
│                  基础组件层 (UI)                        │
│  components/ui/*.vue (shadcn-vue)                      │
│  职责: 原子级别 UI 组件                                │
└─────────────────────────────────────────────────────────┘
```

#### 3.3.2 组件命名规范

| 类型 | 命名规范 | 示例 |
|------|---------|------|
| 页面组件 | PascalCase, 带 Page 后缀 | `WorkflowListPage.vue` |
| 业务组件 | PascalCase, 描述性名称 | `KnowledgeHeader.vue` |
| 共享组件 | PascalCase, 通用名称 | `DataTable.vue` |
| 原子组件 | PascalCase, 简短 | `Button.vue` |

### 3.4 状态管理架构

```
┌─────────────────────────────────────────────────────────┐
│                    Pinia Store 层                       │
│  features/xxx/stores/*.ts                              │
│  适用: 跨组件共享的复杂状态                            │
│  示例: workflowStore (nodes, edges, history)           │
└─────────────────────────────────────────────────────────┘
                           ↑
┌─────────────────────────────────────────────────────────┐
│                  Composables 层                         │
│  features/xxx/composables/*.ts                         │
│  shared/composables/*.ts                               │
│  适用: 可复用的逻辑封装、API 调用封装                  │
│  示例: usePagination, useKnowledge, useChatSession     │
└─────────────────────────────────────────────────────────┘
                           ↑
┌─────────────────────────────────────────────────────────┐
│                  组件内状态层                           │
│  const xxx = ref() / reactive()                        │
│  适用: 单组件内的简单状态                              │
│  示例: const loading = ref(false)                      │
└─────────────────────────────────────────────────────────┘
```

---

## 四、MindCore 目标技术栈

### 4.1 技术栈对比

| 维度 | Coze-Studio (参考) | MindCore (目标) | 迁移策略 |
|------|---------------------|-----------------|----------|
| **框架** | React 18 | Vue 3 | 保持 |
| **语言** | TypeScript 5.8 | TypeScript 5.x | 保持 |
| **包管理** | Rush (Monorepo) | pnpm workspace | 保持现有 |
| **构建** | Rsbuild | Vite | 保持 |
| **UI 组件** | Semi Design (私有) | shadcn-vue (Radix) | 统一为 shadcn-vue |
| **API 层** | IDL 自动生成 | 手动封装 + 模块聚合 | 迁移到 `v1/modules/` |
| **状态管理** | Zustand + React Query | Pinia | 统一为 Pinia |
| **路由** | React Router v6 | Vue Router | 保持 |
| **样式** | Tailwind + Semi Token | Tailwind + CSS Variables | 保持 Tailwind |
| **Hooks/Composables** | 集中管理 | 分散 | 迁移到 `shared/composables/` |
| **类型管理** | 集中 + IDL 生成 | 集中 | 迁移到 `shared/types/` |
| **测试** | Vitest | Vitest | 保持 |

### 4.2 Pinia Store 目标模式

**参考 Coze-Studio 的 Zustand + Immer 模式**:

```typescript
// web/src/views/mindcore/features/workflow/stores/workflow.ts
import { defineStore } from 'pinia';
import { immer } from 'pinia-plugin-immer';

interface WorkflowState {
  nodes: WorkflowNode[];
  edges: WorkflowEdge[];
  selectedNodeId: string | null;
  isDirty: boolean;
}

export const useWorkflowStore = defineStore('workflow', () => {
  // 状态
  const nodes = ref<WorkflowNode[]>([]);
  const edges = ref<WorkflowEdge[]>([]);
  const selectedNodeId = ref<string | null>(null);
  const isDirty = ref(false);

  // 计算属性
  const selectedNode = computed(() =>
    nodes.value.find(n => n.id === selectedNodeId.value)
  );

  // 方法 (不可变更新)
  function setNodes(newNodes: WorkflowNode[]) {
    nodes.value = newNodes;
    isDirty.value = true;
  }

  function updateNode(id: string, patch: Partial<WorkflowNode>) {
    const index = nodes.value.findIndex(n => n.id === id);
    if (index !== -1) {
      nodes.value[index] = { ...nodes.value[index], ...patch };
      isDirty.value = true;
    }
  }

  return { nodes, edges, selectedNodeId, selectedNode, isDirty, setNodes, updateNode };
});
```

### 4.3 Composables 目标模式

**参考 Coze-Studio 的 `arch/hooks/` 集中管理**:

```typescript
// web/src/views/mindcore/shared/composables/usePagination.ts
export function usePagination<T>(fetcher: (params: PageParams) => Promise<PageResult<T>>) {
  const loading = ref(false);
  const data = ref<T[]>([]);
  const pagination = reactive({
    page: 1,
    pageSize: 20,
    total: 0,
  });

  async function load(params?: Partial<PageParams>) {
    loading.value = true;
    try {
      const res = await fetcher({
        page: pagination.page,
        page_size: pagination.pageSize,
        ...params,
      });
      data.value = res.items;
      pagination.total = res.total;
    } finally {
      loading.value = false;
    }
  }

  function setPage(page: number) {
    pagination.page = page;
    load();
  }

  return { loading, data, pagination, load, setPage };
}

// web/src/views/mindcore/shared/composables/useToggle.ts
export function useToggle(initialValue = false) {
  const value = ref(initialValue);
  const toggle = () => { value.value = !value.value; };
  return { value, toggle, setValue: (v: boolean) => { value.value = v; } };
}
```

---

## 五、迁移实施计划（修正版）

> **重要**：本次迁移的核心目标是**消除错误的独立路由**，将 agents/apps/workflows 改造为 library/develop 的子组件。

### Phase 0: 路由架构修正（优先级最高）

**目标**：解决核心架构问题 - 移除不应该独立存在的菜单路由

#### 任务 0.1: 分析当前菜单配置

从后端数据库菜单配置中识别出需要修改的菜单项：
- 找到 `/mindcore/agents` 相关菜单
- 找到 `/mindcore/workflows` 相关菜单
- 找到 `/mindcore/apps` 相关菜单

#### 任务 0.2: 修改菜单结构（数据库层面）

```
Before（错误）:
├── 资源库 (/library)
├── 项目开发 (/develop)
├── 智能体 (/agents)     ← 删除
├── 工作流 (/workflows)  ← 删除
└── 应用 (/apps)         ← 删除

After（正确）:
├── 资源库 (/library)
│   ├── 全部 Tab
│   ├── 插件 Tab
│   ├── 工作流 Tab       ← 来自 workflows
│   ├── 知识库 Tab
│   └── ...其他
└── 项目开发 (/develop)
    ├── 文件夹导航
    ├── 智能体 Tab       ← 来自 agents
    └── 应用 Tab         ← 来自 apps
```

#### 任务 0.3: 确认路由映射

确认以下路由从菜单中移除，但仍可通过直接 URL 访问（用于编辑页）：
- `/mindcore/agents/edit` - 保留（编辑页）
- `/mindcore/workflows/edit` - 保留（编辑页）

#### 验收标准
- [ ] 后端菜单配置中不再有独立的 agents/workflows/apps 菜单
- [ ] library 和 develop 页面中包含相应的子组件
- [ ] 编辑页路由仍然可用

---

### Phase 1: 基础设施搭建 (预计 1 天)

**目标**: 建立共享组件和类型基础

#### 任务 1.1: 创建共享目录结构

```bash
mkdir -p web/src/views/mindcore/shared/{components,composables,types,utils}
```

#### 任务 1.2: 抽取共享组件

| 组件 | 来源 | 目标 |
|------|------|------|
| `EmptyState.vue` | workspace/components/EmptyState.vue | shared/components/ |
| `FilePreview.vue` | library/knowledge/components/FileViewer.vue | shared/components/ |

#### 任务 1.3: 创建共享类型

```typescript
// shared/types/index.ts
export * from './pagination';
export * from './folder';
export * from './response';

// shared/types/pagination.ts
export interface PaginationParams {
 page: number;
 page_size: number;
}

export interface PaginatedResponse<T> {
 items: T[];
 total: number;
 page: number;
 page_size: number;
}
```

#### 验收标准
- [ ] `shared/components/` 目录存在且包含 EmptyState
- [ ] `shared/types/` 目录存在且包含分页类型

---

### Phase 2: 超大文件拆分 (预计 3 天)

**目标**: 将超大文件拆分为可维护的小组件

#### 任务 2.1: 拆分 `knowledge/index.vue` (1595行 → ~300行 × 5)

```
library/knowledge/
├── KnowledgeDetail.vue           # 主页面框架 (~300行)
└── components/
    ├── KnowledgeHeader.vue       # 头部操作栏 (~100行)
    ├── DocumentList.vue         # 文档列表 (~200行)
    ├── ChunkTable.vue           # 切片表格 (~150行)
    ├── SearchPanel.vue          # 检索面板 (~100行)
    └── UploadPanel.vue          # 上传面板 (~100行)
```

#### 任务 2.2: 拆分 `chat/index.vue` (1009行 → ~200行 × 5)

```
chat/
├── ChatConversation.vue           # 主页面框架 (~300行)
└── components/
    ├── MessageList.vue           # 消息列表
    ├── MessageItem.vue           # 单条消息
    ├── StreamingMessage.vue      # 流式消息
    └── ToolCallView.vue         # 工具调用展示
```

#### 任务 2.3: 拆分 `workflows/edit.vue` (768行 → ~200行 × 4)

```
library/workflows/
├── WorkflowEditor.vue            # 主页面框架 (~250行)
└── components/
    ├── EditorToolbar.vue         # 顶部工具栏
    ├── CanvasArea.vue            # 画布区域
    └── PropertyPanel.vue         # 属性面板
```

#### 验收标准
- [ ] 任何 `.vue` 文件不超过 500 行
- [ ] 每个拆分后的组件有独立的类型定义
- [ ] 原有功能保持不变

---

### Phase 3: 子组件迁移 (预计 2 天)

**目标**: 将 agents/apps/workflows 改造为 library/develop 的子组件

> **设计原则**: 复用优先，不要重复造轮子。优先改造现有代码，只做增量修改。

---

## 3.1 现状分析

### 3.1.1 现有资源

| 组件/类型 | 位置 | 说明 |
|-----------|------|------|
| `library/index.vue` | `library/` | 资源库主页，已有 Tab 结构和表格展示 |
| `Resource` 类型 | `@/api/mindcore/v1/resource.ts` | 已有完整的资源类型定义 |
| `ListResources` API | `@/api/mindcore/v1/resource.ts` | 聚合 API，支持按 type 过滤 |
| `agents/index.vue` | 独立目录 | 智能体卡片列表实现 |
| `apps/index.vue` | 独立目录 | 应用卡片列表实现 |
| `workflows/index.vue` | 独立目录 | 工作流卡片列表实现 |

### 3.1.2 现有 API 类型

```typescript
// @/api/mindcore/v1/resource.ts
export interface Resource {
  id: string;
  name: string;
  description?: string;
  resource_type: ResourceType; // 'plugin' | 'workflow' | 'knowledge' | ...
  ref_id: string;            // 关联的实际资源 ID
  icon?: string;
  status?: number;
  created_at: string;
  updated_at?: string;
}

// 列表 API
export function ListResources(params: {
  page: number;
  page_size: number;
  filter?: string;
}) {
  return mindcoreAlova.Get<ResourceSet>('/v1/resources', { params });
}
```

### 3.1.3 问题识别

| 问题 | 现状 | 目标 |
|------|------|------|
| agents/apps/workflows 独立菜单 | 3 个独立路由 `/mindcore/agents`、`/mindcore/apps`、`/mindcore/workflows` | 改为 library/develop 的子组件 |
| Tab 类型不完整 | library 只有 knowledge 等部分类型 | 补充 workflow、plugin 等 Tab |
| 列表展示不一致 | agents/apps/workflows 有自己的卡片样式 | 统一使用 library 的表格样式 |

---

## 3.2 改造方案

### 方案概述

```
Before (独立菜单):
/mindcore/library      → 资源库（部分 Tab）
/mindcore/develop     → 项目开发
/mindcore/agents      → ❌ 独立菜单（错误）
/mindcore/workflows    → ❌ 独立菜单（错误）
/mindcore/apps        → ❌ 独立菜单（错误）

After (子组件):
/mindcore/library      → 资源库（完整 Tab：plugin/workflow/knowledge/prompt/database）
/mindcore/develop     → 项目开发（agents/apps 作为子视图）
```

### 核心改动

1. **library/index.vue**: 补充 workflow 等 Tab，切换 Tab 时调整 filter 参数
2. **develop/index.vue**: 添加 agents/apps 视图切换
3. **删除独立菜单**: 从后端菜单配置中移除 agents/apps/workflows 菜单项
4. **保留编辑页**: `/mindcore/agents/edit`、`/mindcore/workflows/edit` 保持可用

---

## 3.3 详细设计

### 3.3.1 library/index.vue 改造

**目标**: 补充 workflow 等 Tab，复用现有表格结构

```vue
<!-- library/index.vue - 改造后 -->

<script setup lang="ts">
// ... 现有代码保持 ...

// 资源类型定义 - 补充 workflow
type ResourceType = 'all' | 'plugin' | 'workflow' | 'conversation_flow' | 'knowledge' | 'card' | 'prompt' | 'database';

// Tab 配置 - 已有 knowledge，补充其他
const resourceTabs = [
  { type: 'all', label: '全部' },
  { type: 'plugin', label: '插件' },
  { type: 'workflow', label: '工作流' },        // ← 新增
  { type: 'conversation_flow', label: '对话流' }, // ← 新增
  { type: 'knowledge', label: '知识库' },        // 已有
  { type: 'card', label: '卡片' },              // ← 新增
  { type: 'prompt', label: '提示词' },          // ← 新增
  { type: 'database', label: '数据库' },         // ← 新增
] as const;

// 创建选项 - 补充 workflow
const resourceCreateOptions = [
  { type: 'workflow', label: '工作流', icon: GitBranch, action: () => router.push('/mindcore/workflows/edit') }, // ← 新增
  { type: 'knowledge', label: '知识库', icon: BookOpen, action: () => editRef.value?.openModal(null) },
  // ... 其他选项
];

// 表格点击处理 - 补充 workflow 跳转
function handleCardClick(item: Resource) {
  switch (item.resource_type) {
    case 'workflow':
      router.push({ path: '/mindcore/workflows/edit', query: { id: item.ref_id } });
      break;
    case 'knowledge':
      router.push({ path: '/mindcore/library/knowledge', query: { id: item.ref_id } });
      break;
    // ... 其他类型
  }
}

// Tab 切换时自动刷新
watch(activeResourceTab, () => {
  reloadTable();
});
</script>
```

**改动说明**:
- ✅ 复用现有表格结构，不新增组件
- ✅ 复用 `ListResources` API，只调整 filter
- ✅ 复用现有图标和类型映射
- ✅ 增量修改，改动最小

### 3.3.2 develop/index.vue 改造

**目标**: agents/apps 作为视图切换，复用现有组件

```vue
<!-- develop/index.vue - 改造后 -->

<script setup lang="ts">
// ... 现有代码保持 ...

// 视图类型
type DevelopView = 'all' | 'folder' | 'agent' | 'app';

// 默认显示全部
const selectedView = ref<DevelopView>('all');

// Tab 切换逻辑
function handleViewChange(view: DevelopView) {
  selectedView.value = view;
  if (view !== 'all' && view !== 'folder') {
    // 切换到 agents/apps 时，只加载对应类型
    selectedType.value = view; // 'agent' | 'app'
    loadData();
  }
}

// 筛选器配置
const viewTabs = [
  { value: 'all', label: '全部' },
  { value: 'folder', label: '文件夹' },
  { value: 'agent', label: '智能体' },
  { value: 'app', label: '应用' },
];

// 现有内容保持：文件夹卡片
// agents/apps 共用现有的 Item Cards 样式
</script>

<template>
  <!-- 现有 Header 保持 -->

  <!-- 视图切换 - 替换原来的筛选器 -->
  <div class="flex items-center gap-4 mb-6">
    <Select v-model="selectedView" @update:model-value="handleViewChange">
      <SelectOption v-for="tab in viewTabs" :key="tab.value" :value="tab.value">
        {{ tab.label }}
      </SelectOption>
    </Select>
    <!-- 现有其他筛选器保持 -->
  </div>

  <!-- 文件夹视图 (默认) -->
  <div v-if="selectedView === 'folder' || selectedView === 'all'" class="folder-view">
    <!-- 现有文件夹卡片逻辑 -->
  </div>

  <!-- 智能体视图 -->
  <div v-if="selectedView === 'agent'" class="agent-view">
    <!-- 复用现有 agents/index.vue 的卡片逻辑，但作为内嵌组件 -->
    <!-- 可以直接抽取出 AgentCard 复用 -->
  </div>

  <!-- 应用视图 -->
  <div v-if="selectedView === 'app'" class="app-view">
    <!-- 复用现有 apps/index.vue 的卡片逻辑 -->
  </div>
</template>
```

**改动说明**:
- ✅ 复用现有文件夹、agents、apps 的卡片样式
- ✅ 增量修改，只添加视图切换逻辑
- ✅ agents/apps 不需要复制代码，作为子视图复用

### 3.3.3 抽取共享卡片组件（可选）

如果后续需要进一步复用，可以抽取共享卡片：

```typescript
// shared/components/ResourceCard.vue

<script setup lang="ts">
/**
 * ResourceCard - 统一的资源卡片组件
 * 用于展示任何类型的资源（workflow/agent/app）
 */

interface Props {
  /** 资源名称 */
  name: string;
  /** 资源描述 */
  description?: string;
  /** 图标组件 */
  icon: any;
  /** 图标背景色 */
  iconBgColor?: string;
  /** 状态标签 */
  status?: { label: string; color: string };
  /** 创建时间 */
  createdAt?: string;
  /** 是否显示操作按钮 */
  showActions?: boolean;
}

withDefaults(defineProps<Props>(), {
  iconBgColor: 'bg-gray-50',
  showActions: true,
});

interface Emits {
  (e: 'click'): void;
  (e: 'edit'): void;
  (e: 'delete'): void;
}

const emit = defineEmits<Emits>();
</script>

<template>
  <Card
    class="group !rounded-xl shadow-sm hover:shadow-lg transition-all duration-300 hover:-translate-y-1 cursor-pointer h-full flex flex-col border border-gray-200 hover:border-primary"
    @click="emit('click')"
  >
    <!-- 复用现有卡片的完整样式 -->
  </Card>
</template>
```

---

## 3.4 文件改动清单

### Phase 3.1: library 改造

| 文件 | 操作 | 说明 |
|------|------|------|
| `library/index.vue` | 修改 | 补充 workflow 等 Tab 配置 |
| `library/index.vue` | 修改 | 补充创建选项和点击处理 |
| `library/types.ts` | 新增 | 抽取 resource 类型定义（如果需要） |

### Phase 3.2: develop 改造

| 文件 | 操作 | 说明 |
|------|------|------|
| `develop/index.vue` | 修改 | 添加视图切换逻辑 |
| `develop/types.ts` | 新增 | 抽取 DisplayItem 等类型（如果需要） |

### Phase 3.3: 菜单配置修改（后端）

| 改动 | 说明 |
|------|------|
| 删除菜单项 | 从后端菜单配置中移除 `/mindcore/agents`、`/mindcore/apps`、`/mindcore/workflows` |
| 保留编辑页 | 确保 `/mindcore/agents/edit`、`/mindcore/workflows/edit` 仍然可访问 |

---

## 3.5 验收标准

- [ ] `library/index.vue` 包含完整的资源类型 Tab（plugin/workflow/knowledge/prompt/database）
- [ ] Tab 切换时正确调用 `ListResources` API 并设置 filter
- [ ] `develop/index.vue` 可以切换显示文件夹/智能体/应用
- [ ] 后端菜单配置中不再有独立的 agents/apps/workflows 菜单项
- [ ] 编辑页路由仍然可用（通过卡片点击跳转）

---

### Phase 4: 共享组件抽取（可选，预计 1 天）

> **前置条件**: Phase 3 完成后，如果发现代码重复率高，再进行此阶段

**目标**: 消除重复代码，建立组件复用机制

#### 何时需要此阶段

如果在 Phase 3 完成后，发现以下情况：
- `library/index.vue`、`agents/index.vue`、`apps/index.vue` 存在重复代码
- 卡片样式重复定义
- 搜索/分页逻辑重复

#### 抽取原则

```
Before (重复):
agents/index.vue      → 有自己的卡片组件、搜索、分页逻辑
apps/index.vue        → 有自己的卡片组件、搜索、分页逻辑
workflows/index.vue   → 有自己的卡片组件、搜索、分页逻辑

After (复用):
shared/components/
├── ResourceCard.vue    → 统一的卡片组件
└── SearchBar.vue      → 统一的搜索栏

agents/index.vue      → 使用 shared 组件
apps/index.vue        → 使用 shared 组件
```

#### 任务 4.1: 创建共享卡片组件（如果需要）

```vue
<!-- shared/components/ResourceCard.vue -->

<script setup lang="ts">
/**
 * ResourceCard - 统一的资源卡片组件
 * 可复用于 workflow、agent、app 等类型
 */
import { computed } from 'vue';

interface Props {
  name: string;
  description?: string;
  icon: any;
  iconBgColor?: string;
  status?: { label: string; color: string };
  createdAt?: string;
  showActions?: boolean;
}

withDefaults(defineProps<Props>(), {
  iconBgColor: 'bg-gray-50',
  showActions: true,
});

const emit = defineEmits<{
  click: [];
  edit: [];
  delete: [];
}>();
</script>

<template>
  <!-- 复用现有 agents/index.vue 的卡片样式 -->
</template>
```

#### 验收标准（仅在需要时）
- [ ] 代码重复率降低 50%
- [ ] 不影响现有功能

---

### Phase 5: 类型安全强化（可选，预计 1 天）

> **前置条件**: Phase 3 完成后，根据实际需要决定

**目标**: 消除 `any` 类型，建立类型安全

#### 何时需要此阶段

如果在 Phase 3 完成后，发现以下情况：
- `dataList.value = ref<any[]>([])` 存在
- 类型推断不准确
- 需要更严格的类型检查

#### 任务 5.1: 类型审计

```bash
# 查找所有 any 类型
rg ":\s*any\b" web/src/views/mindcore --type vue --type ts -n
```

#### 任务 5.2: 优先级修复

| 优先级 | 问题 | 修复方案 |
|--------|------|---------|
| 高 | `dataList.value = ref<any[]>([])` | 使用 API 返回的具体类型 |
| 中 | `(props.item as any).xxx` | 定义完整类型 |
| 低 | `metadata: any` | 改为 `Record<string, unknown>` |

#### 验收标准（仅在需要时）
- [ ] 关键类型推断准确
- [ ] 无阻塞性 any 类型

#### 任务 5.3: 创建共享类型

```typescript
// shared/types/index.ts
export * from './pagination';
export * from './resource';
export * from './response';

// shared/types/resource.ts
export type ResourceType =
  | 'plugin'
  | 'workflow'
  | 'conversation_flow'
  | 'knowledge'
  | 'card'
  | 'prompt'
  | 'database'
  | 'voice'
  | 'memory';

export interface ResourceBase {
  id: string;
  name: string;
  description?: string;
  type: ResourceType;
  status: number;
  created_at: string;
  updated_at?: string;
}
```

#### 验收标准
- [ ] 所有 `any` 类型被替换为具体类型
- [ ] 共享类型定义在 `shared/types/` 中

---

### Phase 6: API 层优化 (预计 1 天)

**目标**: 建立 API 模块化组织

#### 任务 6.1: 创建 API 模块聚合

```typescript
// api/mindcore/v1/library/modules/workflow.ts
export * from './workflow';
export * from './types';
```

#### 任务 6.2: 统一 API 调用方式

所有列表页面通过 composable 获取数据：

```typescript
// library/workflows/composables/useWorkflowList.ts
export function useWorkflowList() {
  const loadWorkflows = async (params: WorkflowListParams) => {
    return ListWorkflows(params);
  };
  return { loadWorkflows, ... };
}
```

#### 验收标准
- [ ] API 调用通过 composable 封装
- [ ] 类型定义集中管理

---

### Phase 7: 目录清理（可选，预计 0.5 天）

> **前置条件**: Phase 3 完成后，如果发现旧目录不再使用，再进行此阶段

**目标**: 清理旧目录结构

#### 何时需要此阶段

如果在 Phase 3 完成后，发现以下情况：
- `agents/index.vue`、`apps/index.vue`、`workflows/index.vue` 不再被路由引用
- 旧目录已成为死代码

#### 清理原则

```
Before (新设计下不需要移动):
旧设计会移动：
  agents/index.vue → develop/agents/index.vue
  workflows/index.vue → library/workflows/index.vue

After (新设计下只清理):
保留原有目录（因为 library/develop 复用它们）
只在确认无引用时删除
```

#### 任务 7.1: 检查路由引用

```bash
# 检查 agents/index.vue 是否被路由引用
rg "agents/index" web/src/router/
rg "apps/index" web/src/router/
rg "workflows/index" web/src/router/
```

#### 任务 7.2: 删除无引用目录（仅确认后）

如果确认无引用，可删除：
- `web/src/views/mindcore/agents/` (如果 `develop/index.vue` 完全接管)
- `web/src/views/mindcore/apps/` (如果 `develop/index.vue` 完全接管)
- `web/src/views/mindcore/workflows/` (如果 `library/index.vue` 完全接管)

**注意**: 不要删除 `workflows/edit.vue`、`agents/edit.vue`，因为这些是编辑页。

#### 验收标准（仅在需要时）
- [ ] 无死代码残留
- [ ] 所有功能正常

---

## 六、风险与缓解

### 6.1 风险矩阵

| 风险 | 影响 | 概率 | 缓解措施 |
|------|------|------|---------|
| 菜单配置修改导致用户体验中断 | 高 | 低 | 先在开发环境测试，确认后再同步到生产 |
| 子组件迁移后功能异常 | 中 | 中 | 每个组件迁移后进行功能验证 |
| 超大文件拆分影响功能 | 中 | 低 | 每个文件拆分前截图保存，拆分后对比 |
| 类型推断不准确 | 低 | 低 | 仅在必要时添加类型定义 |

### 6.2 回滚计划

每完成一个 Phase，验证以下内容：

| Phase | 验证内容 |
|-------|---------|
| Phase 0 | 菜单配置正常，Tab 正常显示 |
| Phase 1 | 应用正常启动，共享组件可用 |
| Phase 2 | 所有拆分后的组件功能与原来一致 |
| **Phase 3** | library/develop Tab/视图切换正常，数据正确 |
| Phase 4 | (可选) 共享组件正常工作 |
| Phase 5 | (可选) TypeScript 编译无错误 |
| Phase 6 | API 调用正常 |
| Phase 7 | (可选) 无死代码残留 |

---

## 七、验收清单

### 7.1 架构正确性

- [ ] 后端菜单中不再有独立的 agents/workflows/apps 路由（或已整合）
- [ ] `/mindcore/library` 包含资源类型 Tab（workflow/knowledge 等）
- [ ] `/mindcore/develop` 可切换显示文件夹/智能体/应用

### 7.2 功能完整性

- [ ] library Tab 切换时正确加载对应类型数据
- [ ] develop 视图切换时正确显示对应内容
- [ ] 卡片点击跳转到编辑页正常
- [ ] 创建选项跳转到编辑页正常
- [ ] 所有列表页搜索/分页功能正常

### 7.3 代码质量

- [ ] 增量修改，无重复造轮子
- [ ] Props/Emits 使用 TypeScript 类型定义
- [ ] 组件命名一致 (PascalCase)
- [ ] 复用现有 API 层类型定义

### 7.4 类型安全（可选）

- [ ] 关键类型推断准确
- [ ] 无阻塞性 any 类型

---

## 八、附录

### 8.1 当前文件统计

```
web/src/views/mindcore/
├── agents/           # 独立目录（将被整合）
├── apps/            # 独立目录（将被整合）
├── chat/            # 4 files + components/
├── develop/         # 1 file（将添加视图切换）
├── integrations/     # 6 files
├── library/         # 2 files（将补充 workflow Tab）
│   └── knowledge/   # 15+ files
├── workspace/       # 20+ files + components/ + composables/
└── workflows/       # 6 files + workflow-editor/（保留编辑页）

总计: 87+ files
```

### 8.2 迁移后文件统计

```
web/src/views/mindcore/
├── agents/           # 保留（作为编辑页）
├── apps/            # 保留（作为编辑页）
├── chat/            # 4 files + components/
├── develop/         # 1 file（添加视图切换）
├── integrations/     # 6 files
├── library/         # 2 files（补充 workflow Tab）
│   └── knowledge/   # 15+ files
├── workspace/       # 20+ files + components/ + composables/
└── workflows/       # 6 files（保留编辑页）

总计: ~87 files (无新增文件)
```

### 8.3 迁移依赖图

```
Phase 0 (路由架构)
    ↓
Phase 1 (基础设施) → Phase 2 (文件拆分)
    ↓                        ↓
Phase 3 (子组件迁移) ← 可选优化 →
    ↓                        ↓
    └────────┬───────────┘
             ↓
      Phase 6-7 (可选)
```

---

## 八、维护规则

1. **单一事实源**: 本文档是前端迁移的事实源
2. **冲突处理**: 代码与文档冲突时，以文档为准更新代码
3. **更新频率**: 每次迁移 Phase 完成后更新本文档
4. **验收优先**: 每次提交前必须通过验收清单

---

**更新时间**: 2026-05-17 03:18:00
