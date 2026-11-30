# 技术栈

## 后端技术栈

| 技术 | 版本 | 用途 |
|------|------|------|
| **Go** | 1.26.0 | 编程语言 |
| **Kratos** | v3.0.0 | 微服务框架 |
| **ENT** | v0.14.5 | ORM 框架 |
| **Google Wire** | v0.6.0 | 依赖注入 |
| **gRPC** | v1.74.2 | 高性能 RPC |
| **Protocol Buffers** | v3 | 接口定义 |
| **yitter/idgenerator** | - | 分布式 ID 生成 |

## 前端技术栈

| 技术 | 版本 | 用途 |
|------|------|------|
| **Vue** | 3.5+ | 前端框架 |
| **Vite** | 8.0+ | 构建工具 |
| **TypeScript** | 6.0+ | 类型系统 |
| **Tailwind CSS** | 4.x | 样式框架 |
| **shadcn-vue** | latest | UI 组件库 |
| **Pinia** | 3.0+ | 状态管理 |
| **alova** | 3.x | API 请求封装 |
| **Lucide** | - | 图标库 |

## 基础设施

| 技术 | 用途 | 说明 |
|------|------|------|
| **PostgreSQL** | 主数据库 | 业务服务当前默认共用 `cool-platform` 数据库，未来可按服务拆分 |
| **Redis** | 缓存和会话 | Token/API Key 运行时状态、Casbin Watcher、缓存 |
| **Casbin** | 细粒度权限 | RBAC with domains |
| **RustFS/MinIO** | 对象存储 | 文件存储后端 |
| **etcd** | 服务发现 | Kratos 服务注册 |
| **Hatchet** | 分布式任务与工作流 | PostgreSQL 持久化、Worker 执行 |
| **Socket.IO** | 实时通信 | 内嵌于 Message 服务（端口 `8600`，polling → WebSocket） |
| **Qdrant** | 向量数据库 | MindCore 知识库文本与多模态向量检索 |
| **Neo4j** | 图数据库 | MindCore 知识图谱与跨文档/跨视频实体关系 |

## 数据库配置说明

当前 Core、Storage、Message、MindCore 四个业务服务默认共用同一个 PostgreSQL 数据库 `cool-platform`（可通过各服务的 `data.database.source` 独立配置连接串，未来按需拆分为 `core` / `storage` / `message` / `mindcore` 独立数据库）。

| 服务 / 组件 | 当前默认数据库 | 说明 |
|-------------|----------------|------|
| Core / Storage / Message / MindCore | `cool-platform` | 业务服务默认共用库，未来可按服务拆分 |
| Hatchet | `hatchet` | Docker 初始化脚本自动创建 |
| Langfuse（可选） | `langfuse` / `langfuse_shadow` | Docker 初始化脚本自动创建 |

---

**更新时间**: 2026-11-27
