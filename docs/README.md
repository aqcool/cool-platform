# Cool-Platform 文档

企业级微服务平台文档中心。

## 快速开始

1. [快速入门](./getting-started.md) - 5分钟了解并运行项目
2. [系统架构](./system/architecture.md) - 了解整体架构
3. [API 参考](./module/core/api/) - 查看接口文档

## 文档目录

### 📌 重要索引

- [**文档目录索引**](./INDEX.md) - AI 检索优化、按角色导航、快速定位指南

> 开发指南（后端、前端、API 设计、数据库、代码生成、部署）已整合到 `.claude/skills/cool-platform-dev/references/` 目录。

### 系统架构

| 文档 | 说明 |
|------|------|
| [架构总览](./system/architecture.md) | 服务划分、架构图、通信方式 |
| [技术栈](./system/tech-stack.md) | 后端/前端技术栈版本 |
| [认证系统](./system/authentication.md) | OAuth/OIDC/SAML 认证 |
| [多租户架构](./system/multi-tenant.md) | 租户模型、数据隔离 |
| [权限系统](./system/permissions.md) | OpenFGA 权限管理 |
| [配置设计](./system/configuration-design.md) | 系统配置模块 |
| [演进规划](./system/evolution-plan.md) | 架构演进路线图 |

### 服务模块

| 模块 | 说明 |
|------|------|
| [Core 服务](./module/core/architecture.md) | 用户、角色、权限、租户 |
| [Storage 服务](./module/storage/architecture.md) | 文件存储、上传下载 |
| [Message 服务](./module/message/architecture.md) | IM、邮件、短信、通知 |
| [Gateway 网关](./module/gateway/architecture.md) | 路由、认证、限流 |
| [MindCore 服务](./module/mindcore/README.md) | AI 能力、迁移文档 |

### API 参考

| 模块 | 说明 |
|------|------|
| [认证 API](./module/core/api/auth.md) | 登录、OAuth、OIDC、SAML |
| [账号管理 API](./module/core/api/account.md) | 账号 CRUD |
| [角色权限 API](./module/core/api/role.md) | 角色管理、权限分配 |
| [组织管理 API](./module/core/api/organization.md) | 部门、岗位、菜单 |
| [系统管理 API](./module/core/api/system.md) | 租户、配置、字典、API密钥 |

### 参考资料

| 文档 | 说明 |
|------|------|
| [常见问题](./reference/faq.md) | FAQ 和故障排查 |
| [术语表](./reference/glossary.md) | 术语和概念 |

## 按角色导航

### 后端工程师

[快速入门](./getting-started.md) → [系统架构](./system/architecture.md) → [Core 服务](./module/core/architecture.md)

### 前端工程师

[快速入门](./getting-started.md) → [Core API](./module/core/api/)

### 架构师

[架构总览](./system/architecture.md) → [多租户架构](./system/multi-tenant.md) → [权限系统](./system/permissions.md)

## 获取帮助

- 遇到问题? 查看 [常见问题](./reference/faq.md)
- 需要技术支持? 提交 [GitHub Issue](https://github.com/aqcool/cool-platform/issues)
- 想要贡献代码? 阅读 [贡献指南](./contributing/README.md)

---

**开始你的 Cool-Platform 之旅 →** [快速入门](./getting-started.md)

---

**更新时间**: 2026-05-17 13:08:00
