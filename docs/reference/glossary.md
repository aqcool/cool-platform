# 术语表

本文档定义 Cool-Platform 中使用的架构、业务、安全与技术术语。

## 架构术语

### 微服务 (Microservices)

将应用拆分为多个独立部署的服务，每个服务负责特定业务能力：

- **Gateway Service**：统一 API 网关（HTTP `:8080`），负责路由转发、限流、CORS、外部认证与内部短 JWT 签发
- **Core Service**：核心身份与权限服务（HTTP `:8300` / gRPC `:9300`），负责认证、账号、角色、权限、组织、租户与系统配置
- **Storage Service**：文件存储服务（HTTP `:8103` / gRPC `:9103`），负责文件上传下载、目录管理与 S3 对象存储适配
- **Message Service**：消息服务（HTTP `:8500` / Socket.IO `:8600`），负责 IM 即时通讯、邮件、短信、通知与模板管理
- **MindCore Service**：AI 智能服务（HTTP `:8400` / gRPC `:9400`），负责 Agent、Workflow、Knowledge、Plugin 与评测

### gRPC

Google 开源的高性能 RPC 框架，使用 Protocol Buffers 序列化，用于 Core、Storage、MindCore 等服务间内部通信。

### RESTful API

基于 HTTP 协议的 API 设计风格。Cool-Platform 遵循 Google AIP 规范，统一使用 `/v1/{entity}/{action}` 路径约定。

### Socket.IO

内嵌于 Message 服务的实时双向通讯通道（端口 `8600`，支持 polling 自动升级到 WebSocket），通过 Gateway 同源 `/socket.io/*` 代理对外提供 IM 实时推送。

## 认证与安全术语

### pkg/authn

跨服务统一的认证与身份上下文包。业务代码统一通过 `authn.FromContext(ctx)` 获取强类型 `Claims`，并直接读取 `UserID`、`TenantID`、`IsSuper`、`SubjectType` 等字段。

### X-Internal-Token（内部短 JWT）

Gateway 校验外部用户 JWT / API Key 后，或微服务间内部调用时，使用 `INTERNAL_JWT_SECRET`（`COOL_INTERNAL_JWT_SECRET`）签发的短生命周期 HS256 JWT，通过 `X-Internal-Token` 请求头传递给下游服务，替代明文 `X-User-*` 透传头以防止身份伪造。

### Casbin

基于策略的访问控制引擎，Cool-Platform 采用 RBAC with domains（租户域隔离）模型执行细粒度接口与操作权限校验。

### SSRF 出站防护 (`pkg/security`)

后端出站 HTTP 客户端的统一安全边界，默认拦截回环、私有网段、链路本地/云元数据与平台内部服务域名；政企内网部署可按需通过 `COOL_ALLOW_PRIVATE_OUTBOUND=true` 放行合法内网网段。

## 业务术语

### 账号 (Account)

系统用户身份，包含登录凭证、基础资料与租户归属。

### 租户 (Tenant)

多租户隔离的顶层逻辑边界，支撑数据与权限按租户域隔离。

### 角色 (Role)

权限集合，用于批量授权，支持树形结构继承。

### 菜单 (Menu)

控制台按静态 Vue 路由组织导航。登录后通过 `GET /v1/account/access` 获取当前租户中的角色和权限码，侧栏和路由守卫使用相同的访问条件。

### 部门 (Dept)

组织架构单元，支持树形结构。

### 岗位 (Post)

职位定义，关联账号和职责。

### RBAC (Role-Based Access Control)

基于角色的访问控制模型。

### 数据权限 (Data Scope)

控制用户可访问的数据范围：

| 值 | 说明 |
| ---- | ------ |
| 1 | 全部数据 |
| 2 | 自定义部门 |
| 3 | 本部门数据 |
| 4 | 本部门及以下 |
| 5 | 仅本人数据 |

## 后端与数据技术术语

### Kratos

开源的 Go 微服务框架，提供 gRPC 和 HTTP 双协议支持与中间件生态。

### ENT

Go 实体框架 / ORM，通过 Schema 定义表结构并生成强类型查询与迁移代码。

### Wire

Google 开源的 Go 编译时依赖注入代码生成工具。

### Protocol Buffers

Google 的结构化数据序列化与 IDL 接口定义语言，源文件位于 `api/proto/`，生成代码位于 `api/gen/`。

### Google AIP (API Improvement Proposals)

Google 的 API 设计规范，提供标准化的资源命名、分页与错误模型指南。

### RustFS

S3 兼容的高性能对象存储服务，作为 Storage 服务的默认文件存储后端。

### Hatchet

基于 PostgreSQL 持久化的分布式任务调度与工作流执行引擎。

### Qdrant / Neo4j

MindCore 知识库使用的向量数据库（文本与多模态向量检索）与图数据库（知识图谱与实体关系检索）。

## 前端术语

### Vue 3

渐进式 JavaScript 框架，Cool-Platform 前端使用 Vue 3.5+ 与 Composition API（`<script setup>`）。

### Vite

前端开发服务器与构建工具（当前使用 Vite 8.x）。

### Pinia

Vue 3 官方状态管理库。

### alova

前端轻量级请求策略与 API 客户端封装库。

### Tailwind CSS

原子化 CSS 框架（当前使用 Tailwind CSS 4.x）。

### shadcn-vue

基于 Reka UI 与 Tailwind CSS 的可定制 Vue 组件集合。

## 部署术语

### Docker / Docker Compose

容器化打包与本地/单机多容器编排工具，配置文件位于 `docker/`。

### Kubernetes (K8s)

容器编排平台，用于大规模生产环境的容器调度与治理。

### CI/CD

持续集成 / 持续部署，自动化构建、测试、检查和发布流程。

## 相关文档

- [文档总索引](../INDEX.md)
- [架构总览](../system/architecture.md)
- [模块文档索引](../module/README.md)

---

**更新时间**: 2026-11-27
