# 文档目录索引

---

## 文档分类

| 类型 | 位置 | 生命周期 | 用途 |
|------|------|----------|------|
| 宪法 | `.specify/memory/constitution.md` | 长期稳定 | 项目原则和开发规范 |
| 架构文档 | `docs/system/` | 长期参考 | 系统设计、技术选型 |
| 模块文档 | `docs/module/<service>/` | 版本迭代 | 服务架构、数据模型 |
| 功能规格 | `.specify/specs/<feature>/` | 开发周期 | 需求、计划、任务 |
| API文档 | `docs/module/<service>/api/` | 版本同步 | 接口定义 |

## Spec-Kit 规格索引

| 规格 | 文件 |
|------|------|
| 工作流系统 | [.specify/specs/workflow-system/spec.md](../.specify/specs/workflow-system/spec.md) |
| 登录安全对比 | [.specify/specs/login-security/spec.md](../.specify/specs/login-security/spec.md) |

---

## 🗺️ 文档体系概览

```
cool-platform/
├── docs/                    # 静态知识库（长期参考）
│   ├── system/              # 系统级文档（架构、认证、权限、多租户）
│   ├── module/              # 服务模块文档
│   │   ├── core/            # Core 服务模块
│   │   ├── storage/         # Storage 服务模块
│   │   ├── message/         # Message 服务模块
│   │   ├── gateway/         # Gateway 网关模块
│   │   ├── mindcore/        # MindCore 服务模块
│   │   └── atlas/           # Atlas 小程序服务模块
│   └── reference/           # 参考资料
│
├── .claude/skills/cool-platform-dev/
│   └── references/          # 开发指南（后端、前端、API设计、数据库、代码生成、部署）
│
└── CLAUDE.md                # AI 代理指令（代码规范/架构模式）
```

> 开发指南（后端开发、前端开发、API 设计、数据库操作、代码生成、部署运维）已整合到 `.claude/skills/cool-platform-dev/references/` 目录。

---

## 📂 文档分类索引

### 1️⃣ 系统级文档 (`docs/system/`)

| 文档 | 关键词标签 | 核心内容 |
|------|-----------|----------|
| [架构总览](./system/architecture.md) | `#微服务` `#架构` `#服务划分` `#通信` | 服务划分、架构图、服务分层 |
| [技术栈](./system/tech-stack.md) | `#技术栈` `#go` `#vue` `#kratos` `#ent` | 后端/前端技术栈版本信息 |
| [认证系统](./system/authentication.md) | `#oauth2` `#oidc` `#saml` `#jwt` `#session` | OAuth/OIDC/SAML 认证流程、会话管理 |
| [多租户架构](./system/multi-tenant.md) | `#tenant` `#数据隔离` `#租户模型` `#中间件` | 租户模型、数据隔离策略、租户上下文 |
| [权限系统](./system/permissions.md) | `#openfga` `#rbac` `#细粒度` `#策略` `#授权` | OpenFGA 权限引擎、RBAC、策略模型 |
| [配置设计](./system/configuration-design.md) | `#配置管理` `#环境变量` `#动态配置` | 系统配置模块、配置加载策略 |
| [演进规划](./system/evolution-plan.md) | `#演进` `#规划` `#架构决策` | 系统架构演进路线图 |

---

### 2️⃣ Core 服务模块 (`docs/module/core/`)

| 文档 | 核心内容 |
|------|----------|
| [架构设计](./module/core/architecture.md) | Core 服务架构、业务模块、数据表 |
| [待办事项](./module/core/todo.md) | Core 服务待办事项 |

**API 文档**:

| 文档 | 说明 |
|------|------|
| [认证 API](./module/core/api/auth.md) | 登录、登出、Token 刷新、会话管理 |
| [账号管理 API](./module/core/api/account.md) | 账号 CRUD、角色分配 |
| [角色权限 API](./module/core/api/role.md) | 角色 CRUD、菜单权限 |
| [菜单管理 API](./module/core/api/menu.md) | 菜单 CRUD、路由配置 |
| [部门管理 API](./module/core/api/dept.md) | 部门 CRUD、部门树 |
| [岗位管理 API](./module/core/api/post.md) | 岗位 CRUD |
| [字典管理 API](./module/core/api/dict.md) | 字典类型、字典数据 |
| [租户管理 API](./module/core/api/tenant.md) | 租户 CRUD、数据库配置 |
| [系统配置 API](./module/core/api/configuration.md) | 系统配置管理 |
| [权限管理 API](./module/core/api/permission.md) | 权限检查、OpenFGA |
| [MFA 策略 API](./module/core/api/mfa_policy.md) | 多因素认证策略 |
| [OAuth 客户端 API](./module/core/api/oauth-client.md) | OAuth 客户端管理 |
| [OAuth 授权 API](./module/core/api/oauth.md) | OAuth 2.0 授权流程 |
| [WebAuthN API](./module/core/api/webauthn.md) | WebAuthN 凭证管理 |
| [API 密钥 API](./module/core/api/apikey.md) | API 密钥管理 |
| [黑名单 API](./module/core/api/blacklist.md) | Token 黑名单 |
| [组织管理 API](./module/core/api/organization.md) | 组织架构 |
| [系统管理 API](./module/core/api/system.md) | 系统级配置 |

---

### 3️⃣ Storage 服务模块 (`docs/module/storage/`)

| 文档 | 核心内容 |
|------|----------|
| [架构设计](./module/storage/architecture.md) | 存储服务架构、文件上传下载链路 |
| [待办事项](./module/storage/todo.md) | Storage 服务待办事项 |
| [存储 API](./module/storage/api/storage.md) | 文件上传下载、预签名 URL |

---

### 4️⃣ Message 服务模块 (`docs/module/message/`)

| 文档 | 核心内容 |
|------|----------|
| [架构设计](./module/message/architecture.md) | IM 即时通讯、邮件、短信、系统通知 |
| [待办事项](./module/message/todo.md) | Message 服务待办事项 |

**API 文档**:

| 文档 | 说明 |
|------|------|
| [邮件 API](./module/message/api/email.md) | 邮件发送、模板邮件 |
| [IM API](./module/message/api/im.md) | 即时通讯、消息管理 |
| [通知 API](./module/message/api/notification.md) | 系统通知、广播 |
| [短信 API](./module/message/api/sms.md) | 短信发送、验证码 |
| [模板 API](./module/message/api/template.md) | 消息模板管理 |

---

### 5️⃣ Gateway 网关模块 (`docs/module/gateway/`)

| 文档 | 关键词标签 | 核心内容 |
|------|-----------|----------|
| [架构设计](./module/gateway/architecture.md) | `#gateway` `#路由` `#认证` `#限流` `#代理` | API 网关、路由转发、认证中间件 |
| [待办事项](./module/gateway/todo.md) | `#gateway` `#todo` | Gateway 待办事项 |

---

### 6️⃣ MindCore 服务模块 (`docs/module/mindcore/`)

| 文档 | 核心内容 |
|------|----------|
| [架构设计](./module/mindcore/architecture.md) | MindCore 架构、技术栈、分层 |
| [数据库设计](./module/mindcore/database.md) | Agent、App、Workflow、Knowledge 等表 |
| [Workflow 契约](./module/mindcore/workflow-contract.md) | 节点矩阵、runtime/workflow 过渡 |
| [调试指南](./module/mindcore/debug-guide.md) | 联调步骤、命令参考 |
| [待办事项](./module/mindcore/todo.md) | 当前可执行任务和阻塞项 |

**API 文档**:

| 文档 | 说明 |
|------|------|
| [Agent API](./module/mindcore/api/agent.md) | Agent CRUD、版本管理 |
| [App API](./module/mindcore/api/app.md) | 应用管理、发布 |
| [Conversation API](./module/mindcore/api/conversation.md) | 对话、消息、SSE 流式 |
| [Workflow API](./module/mindcore/api/workflow.md) | 工作流 CRUD、运行、发布 |
| [Knowledge API](./module/mindcore/api/knowledge.md) | 知识库、文档、切片管理 |
| [Plugin API](./module/mindcore/api/plugin.md) | 插件、工具管理 |
| [Prompt API](./module/mindcore/api/prompt.md) | 提示词管理 |
| [Resource API](./module/mindcore/api/resource.md) | 统一资源管理 |
| [Run API](./module/mindcore/api/run.md) | 运行记录查询、追踪 |
| [Integration API](./module/mindcore/api/integration.md) | 集成管理、连接测试 |
| [Database API](./module/mindcore/api/database.md) | 数据库资源管理 |
| [Memory API](./module/mindcore/api/memory.md) | 记忆变量管理 |
| [Folder API](./module/mindcore/api/folder.md) | 文件夹管理 |
| [Shortcut API](./module/mindcore/api/shortcut.md) | 快捷命令管理 |

**迁移文档**:

| 文档 | 说明 |
|------|------|
| [迁移文档中心](./module/mindcore/README.md) | MindCore 迁移文档入口 |
| [Coze 迁移主计划 v2](./module/mindcore/coze-migration-plan-v2.md) | 迁移阶段、验收标准 |
| [架构差异与迁移顺序](./module/mindcore/coze-architecture-diff-and-migration-order.md) | Coze vs MindCore 对照 |
| [迁移指南](./module/mindcore/migration-guide.md) | 联调步骤、历史表清单 |

---

### 7️⃣ Atlas 服务模块 (`docs/module/atlas/`) - 规划中

| 文档 | 核心内容 |
|------|----------|
| [API 设计](./module/atlas/api_design.md) | Atlas API 设计规范 |
| [业务逻辑](./module/atlas/business_logic.md) | 小程序业务逻辑 |
| [数据设计](./module/atlas/data_design.md) | 数据表设计 |
| [页面设计](./module/atlas/page_design.md) | 小程序页面设计 |
| [小程序设计](./module/atlas/mini-program-design.md) | 小程序整体设计 |

---

### 8️⃣ 参考资料 (`docs/reference/`)

| 文档 | 关键词标签 | 核心内容 |
|------|-----------|----------|
| [常见问题](./reference/faq.md) | `#faq` `#故障排查` | FAQ、常见错误和解决方案 |
| [术语表](./reference/glossary.md) | `#术语` `#概念` | 专业术语解释、缩写对照 |

---

## 🤖 AI 检索优化指南

### 按任务类型推荐文档

| 任务 | 推荐文档 |
|------|----------|
| 添加新 API 接口 | 技能 references/api-design.md → references/codegen.md |
| 修复登录问题 | [认证 API](./module/core/api/auth.md) → [认证系统](./system/authentication.md) |
| 调整权限策略 | [权限系统](./system/permissions.md) |
| 新增前端页面 | 技能 references/frontend.md → [Core API](./module/core/api/) |
| 部署到生产环境 | 技能 references/deployment.md |
| 理解服务架构 | [架构总览](./system/architecture.md) → 对应服务模块 |
| Coze → MindCore 迁移 | [coze-migration-plan-v2.md](./module/mindcore/coze-migration-plan-v2.md) → [架构差异](./module/mindcore/coze-architecture-diff-and-migration-order.md) |

### 按服务模块检索

| 服务 | 文档位置 |
|------|----------|
| Core（认证、账号、权限） | `docs/module/core/` |
| Storage（文件存储） | `docs/module/storage/` |
| Message（IM、邮件、短信） | `docs/module/message/` |
| Gateway（API 网关） | `docs/module/gateway/` |
| MindCore（AI 服务） | `docs/module/mindcore/` |

---

**更新时间**: 2026-06-09
