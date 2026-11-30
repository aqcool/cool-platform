# 术语表

本文档定义 Cool-Platform 中使用的术语和概念。

## 架构术语

### 微服务 (Microservices)

将应用拆分为多个独立部署的服务，每个服务负责特定业务能力。

- **Core Service**：核心管理服务，负责账号、角色、权限等
- **Storage Service**：文件存储服务
- **MindCore Service**：AI 智能服务
- **Message Service**：消息服务

### gRPC

Google 开源的高性能 RPC 框架，使用 Protocol Buffers 序列化。

### RESTful API

基于 HTTP 协议的 API 设计风格，遵循 REST 架构约束。

## 业务术语

### 账号 (Account)

系统用户身份，包含登录凭证和基本信息。

### 角色 (Role)

权限集合，用于批量授权。支持树形结构继承。

### 菜单 (Menu)

前端导航菜单项，仅包含目录和菜单。菜单管理接口返回树型结构和平铺字段；动态路由接口 `/v1/accounts/access` 才返回带 `meta` 的路由模型。按钮等操作权限由权限管理独立维护，不写入菜单表。

### 部门 (Dept)

组织架构单元，支持树形结构。

### 岗位 (Post)

职位定义，关联账号和职责。

### RBAC (Role-Based Access Control)

基于角色的访问控制模型。

### 数据权限 (Data Scope)

控制用户可访问的数据范围：

| 值 | 说明 |
|----|------|
| 1 | 全部数据 |
| 2 | 自定义部门 |
| 3 | 本部门数据 |
| 4 | 本部门及以下 |
| 5 | 仅本人数据 |

## 技术术语

### Kratos

B站开源的 Go 微服务框架，提供 gRPC 和 HTTP 支持。

### ENT

Facebook 开源的 Go ORM 框架，支持代码生成。

### Wire

Google 开源的 Go 依赖注入工具，编译时生成代码。

### Protocol Buffers

Google 的结构化数据序列化格式，用于定义 API 和数据结构。

### Google AIP (API Improvement Proposals)

Google 的 API 设计规范，提供标准化的 REST API 设计指南。

### JWT (JSON Web Token)

用于身份认证的令牌标准。

## 数据库术语

### Schema

数据库表结构定义。

### Migration

数据库结构变更管理。

### ORM (Object-Relational Mapping)

对象关系映射，将数据库表映射为代码对象。

## 前端术语

### Vue 3

渐进式 JavaScript 框架，支持 Composition API。

### Vite

下一代前端构建工具，提供极速开发体验。

### Pinia

Vue 3 官方推荐的状态管理库。

### Tailwind CSS

原子化 CSS 框架，通过工具类快速构建样式。

### Shadcn-vue

基于 Radix Vue 的 UI 组件库。

## 部署术语

### Docker

容器化平台，用于打包和运行应用。

### Kubernetes (K8s)

容器编排平台，用于大规模容器部署和管理。

### CI/CD

持续集成/持续部署，自动化构建、测试和部署流程。

## 相关文档

- [架构设计](../system/architecture.md)
- [API 文档](../module/core/api/README.md)

---

**更新时间**: 2026-05-17 03:18:00
