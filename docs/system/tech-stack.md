# 技术栈

## 后端技术栈

| 技术 | 版本 | 用途 |
|------|------|------|
| **Go** | 1.25+ | 编程语言 |
| **Kratos** | v2.8.0 | 微服务框架 |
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
| **PostgreSQL** | 主数据库 | 各服务独立数据库 |
| **Redis** | 缓存和会话 | Token 存储、缓存 |
| **OpenFGA** | 细粒度权限 | RBAC + ReBAC |
| **RustFS/MinIO** | 对象存储 | 文件存储后端 |
| **etcd** | 服务发现 | Kratos 服务注册 |
| **Asynq** | 异步任务队列 | 基于 Redis |
| **Centrifugo** | 实时通信 | WebSocket IM |

## 各服务数据库

| 服务 | 数据库名 |
|------|----------|
| Core | `core` |
| Storage | `storage` |
| Message | `message` |
| MindCore | `mindcore` |

---

**更新时间**: 2026-05-17 03:18:00