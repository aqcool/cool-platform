# 文档目录索引

本文档是 Cool-Platform 的权威文档总索引，按文档分类和服务模块组织。

---

## 文档分类

| 类型 | 位置 | 生命周期 | 用途 |
| ------ | ------ | ---------- | ------ |
| 架构文档 | `docs/system/` | 长期参考 | 系统设计、技术选型 |
| 模块文档 | `docs/module/<service>/` | 版本迭代 | 服务架构、数据模型 |
| API 文档 | `docs/module/<service>/api/` | 版本同步 | 接口定义 |
| 参考资料 | `docs/reference/` | 按需更新 | FAQ、术语表 |
| 规划文档 | `docs/planning/` | 规划阶段 | 尚未启动的未来功能规划 |

---

## 📚 快速入口与模块总入口

- **快速入门**：[docs/getting-started.md](./getting-started.md)
- **文档中心简介**：[docs/README.md](./README.md)
- **模块文档索引**：[docs/module/README.md](./module/README.md)
- **贡献指南**：[docs/contributing/README.md](./contributing/README.md)

| 服务 | 架构入口 |
| ------ | ------ |
| Core | [docs/module/core/architecture.md](./module/core/architecture.md) |
| Storage | [docs/module/storage/architecture.md](./module/storage/architecture.md) |
| Message | [docs/module/message/architecture.md](./module/message/architecture.md) |
| Gateway | [docs/module/gateway/architecture.md](./module/gateway/architecture.md) |
| MindCore | [docs/module/mindcore/architecture.md](./module/mindcore/architecture.md) |

---

## 🗺️ 文档体系概览

```text
cool-platform/
├── docs/                    # 静态知识库（长期参考）
│   ├── INDEX.md             # 权威文档总索引（本文档）
│   ├── README.md            # 文档中心简介
│   ├── getting-started.md   # 快速入门指南
│   ├── system/              # 系统级文档（架构、认证、权限、多租户）
│   ├── module/              # 服务模块文档
│   │   ├── core/            # Core 服务模块
│   │   ├── storage/         # Storage 服务模块
│   │   ├── message/         # Message 服务模块
│   │   ├── gateway/         # Gateway 网关模块
│   │   └── mindcore/        # MindCore 服务模块
│   ├── reference/           # 参考资料（FAQ、术语表）
│   ├── planning/            # 规划文档（未来特性待办）
│   └── contributing/        # 贡献指南
│
├── .agents/skills/cool-platform-dev/
│   └── references/          # 开发指南（后端、前端、API设计、数据库、代码生成、部署）
│
└── AGENTS.md                # AI 代理指令（代码规范/架构模式）
```

> 开发指南（后端开发、前端开发、API 设计、数据库操作、代码生成、部署运维）位于 `.agents/skills/cool-platform-dev/references/` 目录。

---

## 📂 文档分类索引

### 1️⃣ 系统级文档 (`docs/system/`)

| 文档 | 关键词标签 | 核心内容 |
| ------ | ----------- | ---------- |
| [架构总览](./system/architecture.md) | `#微服务` `#架构` `#服务划分` `#通信` | 服务划分、架构图、服务分层 |
| [技术栈](./system/tech-stack.md) | `#技术栈` `#go` `#vue` `#kratos` `#ent` | 后端/前端技术栈版本信息 |
| [认证系统](./system/authentication.md) | `#oauth2` `#oidc` `#jwt` `#session` | OAuth/OIDC 认证流程、内部 JWT 与会话管理 |
| [多租户架构](./system/multi-tenant.md) | `#tenant` `#数据隔离` `#租户模型` `#中间件` | 租户模型、数据隔离策略、租户上下文 |
| [权限系统](./system/permissions.md) | `#casbin` `#rbac` `#细粒度` `#策略` `#授权` | Casbin 权限引擎、RBAC、策略模型 |
| [配置设计](./system/configuration-design.md) | `#配置管理` `#环境变量` `#动态配置` | 系统配置模块、配置加载策略 |
| [演进规划](./system/evolution-plan.md) | `#演进` `#规划` `#架构决策` | 系统架构演进路线图 |

---

### 2️⃣ Core 服务模块 (`docs/module/core/`)

| 文档 | 核心内容 |
| ------ | ---------- |
| [架构设计](./module/core/architecture.md) | Core 服务架构、业务模块、数据表 |
| [数据库设计](./module/core/database.md) | Core 关键关联表、租户边界与授权存储 |
| [待办事项](./module/core/todo.md) | Core 待办与未来规划（WebAuthN、自助注册/找回密码、云原生签名通道） |

**API 文档**:

| 文档 | 说明 |
| ------ | ------ |
| [认证 API](./module/core/api/auth.md) | 登录、登出、Token 刷新、会话管理 |
| [账号管理 API](./module/core/api/account.md) | 账号 CRUD、角色分配 |
| [角色权限 API](./module/core/api/role.md) | 角色 CRUD、角色继承与权限码授权 |
| [部门管理 API](./module/core/api/dept.md) | 部门 CRUD、部门树 |
| [岗位管理 API](./module/core/api/post.md) | 岗位 CRUD |
| [租户管理 API](./module/core/api/tenant.md) | 租户 CRUD、数据库配置 |
| [系统配置 API](./module/core/api/configuration.md) | 系统配置管理 |
| [权限管理 API](./module/core/api/permission.md) | 权限检查、Casbin |
| [OAuth 客户端 API](./module/core/api/oauth-client.md) | OAuth 客户端管理 |
| [OAuth 授权 API](./module/core/api/oauth.md) | OAuth 2.0 授权流程 |
| [API 密钥 API](./module/core/api/apikey.md) | API 密钥管理 |

---

### 3️⃣ Storage 服务模块 (`docs/module/storage/`)

| 文档 | 核心内容 |
| ------ | ---------- |
| [架构设计](./module/storage/architecture.md) | 存储服务架构、文件上传下载链路 |
| [待办事项](./module/storage/todo.md) | Storage 服务待办事项 |
| [存储 API](./module/storage/api/storage.md) | 文件上传下载、预签名 URL |

---

### 4️⃣ Message 服务模块 (`docs/module/message/`)

| 文档 | 核心内容 |
| ------ | ---------- |
| [架构设计](./module/message/architecture.md) | IM 即时通讯、邮件、短信、系统通知、Socket.IO |
| [待办事项](./module/message/todo.md) | Message 服务待办事项 |

**API 文档**:

| 文档 | 说明 |
| ------ | ------ |
| [邮件 API](./module/message/api/email.md) | 邮件发送、模板邮件 |
| [IM API](./module/message/api/im.md) | 即时通讯、消息管理 |
| [通知 API](./module/message/api/notification.md) | 系统通知、广播 |
| [短信 API](./module/message/api/sms.md) | 短信发送、验证码 |
| [模板 API](./module/message/api/template.md) | 消息模板管理 |

---

### 5️⃣ Gateway 网关模块 (`docs/module/gateway/`)

| 文档 | 关键词标签 | 核心内容 |
| ------ | ----------- | ---------- |
| [架构设计](./module/gateway/architecture.md) | `#gateway` `#路由` `#认证` `#限流` `#代理` | API 网关、路由转发、认证中间件、内部 JWT 签发 |
| [待办事项](./module/gateway/todo.md) | `#gateway` `#todo` | Gateway 待办事项 |

---

### 6️⃣ MindCore 服务模块 (`docs/module/mindcore/`)

| 文档 | 核心内容 |
| ------ | ---------- |
| [架构设计](./module/mindcore/architecture.md) | MindCore 架构、技术栈、分层 |
| [数据库设计](./module/mindcore/database.md) | Agent、Workflow、Knowledge、Plugin、Database 等表 |
| [运行目标](./module/mindcore/runtime-target.md) | trpc-agent-go 集成目标和运行时边界 |
| [集成设计](./module/mindcore/integration-design.md) | 外部模型与服务集成设计 |
| [文档处理协议](./module/mindcore/document-processor-protocol.md) | HunyuanOCR、PaddleOCR、MinerU、TurboOCR 的强类型协议与统一分块边界 |
| [私有媒体处理协议](./module/mindcore/media-processor-protocol.md) | 音视频切片、ASR、音频事件与多模态向量协议 |
| [调试指南](./module/mindcore/debug-guide.md) | 当前 Agent/Workflow/Session 联调步骤 |
| [待办事项](./module/mindcore/todo.md) | MindCore 未来规划（代码沙箱、外部数据库查询、异步评测与限流计费） |

**API 文档**:

| 文档 | 说明 |
| ------ | ------ |
| [Agent API](./module/mindcore/api/agent.md) | Agent CRUD、运行入口、资源绑定 |
| [Session API](./module/mindcore/api/session.md) | trpc-agent-go session 门面 |
| [Workflow API](./module/mindcore/api/workflow.md) | 工作流 CRUD、运行、追踪 |
| [Knowledge API](./module/mindcore/api/knowledge.md) | 知识库、文档、切片管理 |
| [Plugin API](./module/mindcore/api/plugin.md) | 插件、工具管理 |
| [Resource API](./module/mindcore/api/resource.md) | 提示词模板、技能资源及 Agent 绑定 |
| [Favorite API](./module/mindcore/api/favorite.md) | 用户收藏关系与失效状态 |
| [Artifact API](./module/mindcore/api/artifact.md) | 本人制品列表、下载与历史索引 |
| [Run / Trace API](./module/mindcore/api/run.md) | Agent/Workflow 运行证据与追踪 |
| [Integration API](./module/mindcore/api/integration.md) | 集成管理、连接测试 |
| [Database API](./module/mindcore/api/database.md) | 数据库资源管理 |
| [Evaluation API](./module/mindcore/api/evaluation.md) | 评测集执行、指标与轨迹 |

---

### 7️⃣ 参考资料 (`docs/reference/`)

| 文档 | 关键词标签 | 核心内容 |
| ------ | ----------- | ---------- |
| [常见问题](./reference/faq.md) | `#faq` `#故障排查` | FAQ、常见错误和解决方案 |
| [术语表](./reference/glossary.md) | `#术语` `#概念` | 专业术语解释、缩写对照 |

---

### 8️⃣ 规划文档（Planning）(`docs/planning/`)

> 以下文档记录尚未启动的未来演进规划，不代表当前已上线能力。

| 文档 | 状态 | 核心内容 |
| ------ | ------ | ---------- |
| [数据库迁移规划](./planning/database-migration-todo.md) | 规划中（未启动） | 引入 `golang-migrate/migrate` 管理版本化 SQL 迁移 |
| [消息设置规划](./planning/message-settings-todo.md) | 规划中（未启动） | 后台邮件/短信服务商与场景模板配置 |
| [安全设置规划](./planning/security-settings-todo.md) | 规划中（未启动） | 密码策略、登录失败锁定与全局 CSP 防御策略 |

---

## 🤖 AI 检索优化指南

### 按任务类型推荐文档

| 任务 | 推荐文档 |
| ------ | ---------- |
| 快速搭建本地环境 | [快速入门](./getting-started.md) → [常见问题](./reference/faq.md) |
| 添加新 API 接口 | 技能 `references/api-design.md` → `references/codegen.md` |
| 修复登录或鉴权问题 | [认证 API](./module/core/api/auth.md) → [认证系统](./system/authentication.md) |
| 调整权限策略 | [权限系统](./system/permissions.md) |
| 新增前端页面 | 技能 `references/frontend.md` → [Core API](./module/core/api/) |
| 部署到生产环境 | 技能 `references/deployment.md` |
| 理解服务架构 | [架构总览](./system/architecture.md) → 对应服务模块 |
| MindCore 调试与运行 | [运行目标](./module/mindcore/runtime-target.md) → [调试指南](./module/mindcore/debug-guide.md) |

### 按服务模块检索

| 服务 | 文档位置 |
| ------ | ---------- |
| Core（认证、账号、权限） | `docs/module/core/` |
| Storage（文件存储） | `docs/module/storage/` |
| Message（IM、邮件、短信） | `docs/module/message/` |
| Gateway（API 网关） | `docs/module/gateway/` |
| MindCore（AI 服务） | `docs/module/mindcore/` |

---

**更新时间**: 2026-11-27
