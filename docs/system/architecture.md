# 系统架构总览

Cool-Platform 采用微服务架构设计，各服务独立部署、独立扩展。

## 服务划分

| 服务 | 职责 | 状态 |
|------|------|------|
| **Core** | 身份与权限中心（用户、角色、租户、组织、认证、IAM 资产与通知投递） | ✅ 已实现 |
| **MindCore** | AI 智能服务（Agent、Workflow、Knowledge、Plugin、Session） | ✅ 已实现 |
| **Gateway** | API 网关（路由、认证、限流、代理） | ✅ 已实现 |

原独立微服务 `Storage` 与 `Message` 已退服，其底层对象存储与邮件/短信通道能力沉淀为共享库 `pkg/storage` 与 `pkg/message`，由 `Core` 与 `MindCore` 按需直接实例化。

## 架构图

```
┌─────────────────────────────────────────────────────────────┐
│                        前端层 (Web)                          │
│              Vue 3 + Vite + TypeScript                       │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                      Gateway 网关                            │
│         路由、认证、限流、服务发现、反向代理                    │
└─────────────────────────────────────────────────────────────┘
                              │
              ┌───────────────┴───────────────┐
              ▼                               ▼
┌───────────────────────────┐   ┌───────────────────────────┐
│        Core Service       │   │      MindCore Service     │
│        (HTTP/gRPC)        │   │        (HTTP/gRPC)        │
├───────────────────────────┤   ├───────────────────────────┤
│ • 账号 / 角色 / 组织 / 租户│   │ • Agent / Workflow        │
│ • 认证授权 / 动态配置       │   │ • Knowledge / Plugin      │
│ • pkg/storage (IAM 资产)  │   │ • pkg/storage (S3/Local)  │
│ • pkg/message (SMTP/SMS)  │   │ • Session / Artifact      │
└─────────────┬─────────────┘   └─────────────┬─────────────┘
              │                               │
              └───────────────┬───────────────┘
                              ▼
┌─────────────────────────────────────────────────────────────┐
│        PostgreSQL  |  Redis  |  OpenFGA  |  etcd            │
│        RustFS (S3) | Hatchet |  Qdrant   |  Neo4j           │
└─────────────────────────────────────────────────────────────┘
```

## 通信方式

### 对外通信（HTTP/RESTful）

- 统一通过 Gateway 代理 HTTP 服务（`/core/v1/*`、`/mindcore/v1/*`、`/.well-known/*`、`/oauth/*`）
- 遵循 Google AIP 设计规范：`/v1/{entity}/{action}`
- 仅使用 GET/POST 方法（资产与对象下载等二进制流式接口使用原生 HTTP Handler）

### 内部通信（gRPC）

- Core、MindCore 提供 gRPC 端口用于服务间内部调用，默认走内网并通过 etcd 服务发现

### 数据存储边界

- 业务微服务当前默认共用同一个 PostgreSQL 数据库 `cool-platform`（各服务通过自身 ENT Schema 管理表结构），未来可按服务拆分为独立数据库
- MindCore 知识库额外依赖 `Qdrant`（文本与多模态向量检索）和 `Neo4j`（知识图谱与跨文档/跨视频实体关系）

## 服务分层架构

除 Gateway 外，各服务采用 Clean Architecture 分层：

```
app/<service>/
├── cmd/<service>/           # 应用入口
├── configs/                 # 配置文件
└── internal/
    ├── service/             # 服务层 (gRPC/HTTP 接口)
    ├── biz/                 # 业务逻辑层 (Use Cases)
    ├── data/                # 数据访问层 (Repositories + ENT)
    └── server/              # 服务器配置
```

## Gateway 架构

Gateway 作为统一入口，采用代理模式：

```
app/gateway/
├── cmd/gateway/             # 应用入口
├── configs/                 # 配置文件
├── client/                  # 服务客户端
├── discovery/               # 服务发现
├── middleware/              # 中间件（认证、限流等）
├── proxy/                   # 代理转发
├── router/                  # 路由配置
└── server/                  # 服务器配置
```

---

**更新时间**: 2026-11-27