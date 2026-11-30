# MindCore 工作流系统

## 系统架构

### 前端页面结构
```
views/mindcore/
├── develop/           # 项目开发
│   ├── index.vue      # Agent 列表
│   └── agents/edit.vue # Agent 编辑
├── library/           # 资源库
│   ├── index.vue      # 资源列表
│   ├── workflow/      # 工作流编辑
│   ├── knowledge/      # 知识库管理
│   ├── plugin/         # 插件管理
│   └── prompt/         # 提示词管理
├── integrations/       # 集成管理
└── chat/              # 运行态入口
```

### 后端服务结构
```
internal/
├── service/           # HTTP/gRPC handlers
├── biz/              # 业务逻辑
│   ├── workflow.go   # 工作流管理
│   ├── runtime.go    # 运行时引擎
│   ├── knowledge.go  # 知识库
│   └── conversation.go # 对话
└── data/             # 数据层
    └── ent/schema/   # 数据模型
```

## 节点类型

### 可执行节点（7 个）
| 节点 | 状态 | 说明 |
|------|------|------|
| start | ✅ | 工作流入口 |
| end | ✅ | 工作流出口 |
| llm | ✅ | 大语言模型调用 |
| knowledge | ✅ | 知识库检索 |
| http | ✅ | HTTP 请求 |
| condition | ✅ | 条件分支 |
| variable_assign | ✅ | 变量赋值 |

### 扩展节点（4 个）
| 节点 | 状态 | 说明 |
|------|------|------|
| code | ✅ | JavaScript/Python 代码执行 |
| loop | ✅ | 循环节点（for/forEach/while） |
| question_classifier | ✅ | 问题分类器 |
| sub_workflow | ✅ | 子工作流调用 |

### 候选节点（13 个）
| 节点 | 状态 |
|------|------|
| tool | LATER |
| plugin | LATER |
| template | LATER |
| intent | LATER |
| entity | LATER |
| transform | LATER |
| database | LATER |
| api | LATER |
| web_search | LATER |
| image | LATER |
| audio | LATER |
| video | LATER |
| file | LATER |

## 待办清单

### P0：文档与迁移治理 ✅
- [x] 建立文档中心
- [x] 删除旧文档
- [x] 编写联调操作手册

### P0：Workflow 前后端契约修复 ✅
- [x] 统一 Start 节点字段
- [x] 统一 VariableAssign 字段
- [x] Condition 分支契约收口
- [x] Knowledge 节点接真实知识库
- [x] 后端 Definition 校验
- [x] RunWorkflow async 语义对齐
- [x] Workflow Run trace 第一版

### P0：模型服务迁移 ✅
- [x] 新增 ModelService API
- [x] 新增 model_instance schema
- [x] 建立 internal/modelmgr
- [x] Runtime LLM 接入模型服务
- [x] 前端新增 model API
- [x] Chat/Workflow/Knowledge 模型选择接入 MindCore

### P0：后端迁移缺口 ✅
- [x] 新增 ResourceService 后端骨架
- [x] 新增 resource/resource_folder 数据模型
- [x] 新增 ProjectFolder/ProjectItem 后端模型
- [x] 新增 IntegrationService 后端骨架
- [x] Workflow/Knowledge/Prompt/Plugin/Memory 资源适配

### P0：前端页面迁移 ✅
- [x] 资源库入口迁移
- [x] Agent 列表页
- [x] Agent 编辑页（Coze 风格重写）
- [x] Workflow 列表/编辑页
- [x] Develop 项目开发
- [x] 集成管理入口

### P0：Chat SendMessage SSE 流式 ✅
- [x] 后端 SendMessage 支持 SSE
- [x] LLM 节点改为流式调用
- [x] 前端 SSE 适配
- [x] Chat 前端组件边界收口

### P1：节点执行器扩展 ✅
- [x] Code 节点执行器
- [x] Loop 循环节点
- [x] 问题分类器节点
- [x] 子工作流调用节点

### P1：测试集管理系统
- [x] 测试集数据模型
- [ ] 测试集 CRUD API
- [ ] 测试集前端管理
- [ ] 测试集运行功能
- [ ] 执行历史查看

### P1：对话流测试功能完善
- [x] 对话流测试面板
- [x] Agent 选择器
- [x] 开场白和推荐问题
- [ ] 测试集集成
- [ ] 执行历史查看

### P2：后续增强
- [ ] 向量检索
- [ ] PDF/DOCX 解析
- [ ] 卡片/音色 schema 设计
- [ ] 测试补齐

## 参考

- [MindCore Todo](../../docs/module/mindcore/todo.md)
- [Workflow Contract](../../docs/module/mindcore/workflow-contract.md)
- [Coze Migration Plan v2](../../docs/module/mindcore/coze-migration-plan-v2.md)