# 快速入门

Cool-Platform 是一个现代化的全栈企业级平台，采用 Go/Kratos 微服务架构与 Vue 3 前端。

## 🏗️ 架构概览

```text
┌─────────────────────────────────────────────────────────────────────────┐
│                             前端层 (Web)                                 │
│            Vue 3 + Vite 8 + TypeScript 6 + Tailwind CSS 4               │
└─────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                          Gateway 网关 (:8080)                            │
│          路由转发、JWT/API Key 认证、内部短 JWT (X-Internal-Token)         │
└─────────────────────────────────────────────────────────────────────────┘
                                    │
       ┌───────────────────┬────────┴────────┬───────────────────┐
       ▼                   ▼                 ▼                   ▼
┌──────────────┐   ┌──────────────┐   ┌──────────────┐   ┌──────────────┐
│ Core (:8300) │   │ Storage      │   │ Message      │   │ MindCore     │
│ gRPC :9300   │   │ :8103 / 9103 │   │ :8500 / 8600 │   │ :8400 / 9400 │
├──────────────┤   ├──────────────┤   ├──────────────┤   ├──────────────┤
│ • 身份认证    │   │ • 文件上传下载│   │ • IM/SocketIO│   │ • Agent      │
│ • 账号/组织   │   │ • 目录管理    │   │ • 邮件/短信   │   │ • Workflow   │
│ • 角色/权限   │   │ • S3 对象存储 │   │ • 通知/模板   │   │ • Knowledge  │
│ • 多租户/配置 │   │              │   │              │   │ • Plugin     │
└──────────────┘   └──────────────┘   └──────────────┘   └──────────────┘
       │                   │                 │                   │
       └───────────────────┴────────┬────────┴───────────────────┘
                                    ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                              基础设施层                                   │
│  PostgreSQL | Redis | Casbin | etcd | RustFS | Hatchet | Qdrant | Neo4j │
└─────────────────────────────────────────────────────────────────────────┘
```

## 🛠️ 技术栈

- **后端**：Go 1.26.0 · Kratos v3.0.0 · ENT v0.14.5 · Wire v0.6.0 · gRPC + Protocol Buffers（Google AIP 规范）
- **前端**：Vue 3.5+ · Vite 8.0+ · TypeScript 6.0+ · Tailwind CSS 4.x · shadcn-vue · Pinia 3.0+ · alova 3.x
- **基础设施**：PostgreSQL · Redis · Casbin · etcd · RustFS (S3) · Hatchet · Socket.IO · Qdrant · Neo4j

完整版本信息见 [技术栈](./system/tech-stack.md)。

## 🚀 快速开始

### 前置要求

| 软件 | 版本 | 用途 |
| ------ | ------ | ------ |
| Go | 1.26.0 | 后端开发 |
| Node.js | 20+ | 前端开发 |
| pnpm | 11+ | 前端包管理 |
| Docker | 24+ | 基础设施与容器化部署 |
| Git | 2.40+ | 版本控制 |

**macOS 一键安装示例**：
```bash
brew install go node pnpm docker protobuf make
```

### 1. 克隆项目

```bash
git clone https://github.com/aqcool/cool-platform.git
cd cool-platform
```

### 2. 初始化环境变量与密钥

Docker Compose 依赖 `docker/.env` 注入数据库、存储及服务间密钥。你可以从示例文件复制，或直接运行脚本生成随机密钥：

```bash
cd docker

# 方式一：运行脚本自动生成强随机密钥并写入 docker/.env（推荐）
./generate-secrets.sh

# 方式二：从模板复制后按需修改
cp .env.example .env
```

> 警告：生产环境严禁使用 `.env.example` 中的默认值，且不要将真实的 `docker/.env` 提交到版本控制。

**关键安全与运行时环境变量**：

| 环境变量 | 默认值 | 说明 |
| ------ | ------ | ------ |
| `INTERNAL_JWT_SECRET`（亦支持 `COOL_INTERNAL_JWT_SECRET`） | 本地开发回退值 | Gateway 与下游微服务以及服务间通信签发/校验内部短 JWT（`X-Internal-Token` 请求头）的共享密钥，生产环境必须显式配置强随机密钥且与对外用户 JWT 密钥隔离 |
| `COOL_ALLOW_PRIVATE_OUTBOUND` | `false` | 是否允许后端安全出站 HTTP 客户端（如 Workflow HTTP 节点、模型集成、插件调用）访问政企内网私有网段；即便设为 `true`，仍始终禁止回环地址、链路本地/云元数据与平台内部核心服务域名 |
| `COOL_OFFLINE_MODE` | `false` | 离线模式开关；设为 `true` 时禁用 MindCore 模型目录对公网（如 `models.dev`）的自动拉取，适用于政企内网/断网部署 |

### 3. 启动基础设施

RustFS 固定使用 `rustfs/rustfs:1.0.1` 正式版：

```bash
cd docker
docker network inspect cool-platform-net >/dev/null 2>&1 || docker network create cool-platform-net
docker compose up -d postgres redis etcd rustfs loki tempo otel-collector
```

如需运行 MindCore 知识库能力，可一并启动 `qdrant`、`neo4j` 与 `hatchet` 相关容器。

**验证基础设施状态**：
```bash
docker compose ps
# postgres、redis、etcd 应为 healthy；RustFS 等组件应为 running。
```

### 4. 启动后端服务

至少启动 **Core** 与 **Gateway**（按需再启动 Storage、Message、MindCore）：

```bash
# 终端 1：启动 Core 服务
cd app/core
go run ./cmd/core -conf ./configs

# 终端 2：启动 Gateway 网关
cd app/gateway
go run ./cmd/gateway -conf ./configs/config.yaml -addr 0.0.0.0:8080
```

如需本地启动其他业务服务：
```bash
# Storage 服务
cd app/storage && go run ./cmd/storage -conf ./configs

# Message 服务（含 Socket.IO）
cd app/message && go run ./cmd/message -conf ./configs

# MindCore 服务
cd app/mindcore && go run ./cmd/mindcore -conf ./configs
```

**服务默认端口一览**：

| 服务 | HTTP 端口 | gRPC / 其他端口 | Gateway 代理前缀 |
| ------ | ------ | ------ | ------ |
| **Gateway** | `8080` | - | 统一入口 |
| **Core** | `8300` | gRPC `9300` | `/core/v1/*`、`/.well-known/*`、`/oauth/*` |
| **MindCore** | `8400` | gRPC `9400` | `/mindcore/v1/*` |
| **Message** | `8500` | Socket.IO `8600`（无 gRPC） | `/message/v1/*`、`/socket.io/*` |
| **Storage** | `8103` | gRPC `9103` | `/storage/v1/*` |
| **Web 前端** | `8002` | - | 开发代理至 `127.0.0.1:8080` |

### 5. 启动前端

```bash
cd web
pnpm install  # 首次运行
pnpm dev
```

前端开发服务器默认监听 `http://localhost:8002`（由 `web/.env.development` 中的 `VITE_PORT` 配置），并将 `/core/v1`、`/mindcore/v1`、`/message/v1`、`/storage/v1`、`/socket.io` 自动代理到 Gateway（`http://127.0.0.1:8080`）。

### 6. 登录系统

打开 `http://localhost:8002`，使用默认管理员账号登录：
- **用户名**：`admin`
- **密码**：`123456`

## 📂 项目结构

```text
cool-platform/
├── api/                      # Protocol Buffers 源文件 (proto/) 与生成代码 (gen/)
├── app/                      # 后端微服务
│   ├── core/                 # 身份、账号、权限、租户、配置核心服务
│   ├── gateway/              # 统一 API 网关
│   ├── storage/              # 文件存储服务
│   ├── message/              # IM、邮件、短信、通知服务
│   └── mindcore/             # AI Agent / Workflow / Knowledge 服务
├── pkg/                      # 跨服务共享包（authn、authz、security、event 等）
├── web/                      # 前端应用 (Vue 3)
├── docker/                   # Docker Compose 配置、.env.example 与密钥生成脚本
└── docs/                     # 项目文档
```

## 🔧 常用命令

### 后端（在 `app/<service>/` 目录下执行）
```bash
make build                         # 构建二进制
make api                           # 从 Proto 生成 API 代码
make generate                      # 生成 ENT / Wire 等代码
go run ./cmd/<service> -conf ./configs
go test ./...                      # 运行测试
```

### 前端（在 `web/` 目录下执行）
```bash
pnpm dev        # 启动开发服务器
pnpm lint       # oxlint 代码检查
pnpm typecheck  # vue-tsc 类型检查
pnpm build      # 生产构建
```

### Docker（在 `docker/` 目录下执行）
```bash
docker compose up -d    # 启动基础设施
docker compose ps       # 查看容器状态
docker compose down     # 停止并移除容器
```

## 📖 下一步阅读

- **完整文档索引**：[docs/INDEX.md](./INDEX.md)
- **系统架构**：[架构总览](./system/architecture.md) | [认证系统](./system/authentication.md) | [多租户](./system/multi-tenant.md) | [权限系统](./system/permissions.md)
- **模块文档**：[Core](./module/core/architecture.md) | [Storage](./module/storage/architecture.md) | [Message](./module/message/architecture.md) | [Gateway](./module/gateway/architecture.md) | [MindCore](./module/mindcore/architecture.md)
- **排错与术语**：[常见问题](./reference/faq.md) | [术语表](./reference/glossary.md) | [贡献指南](./contributing/README.md)

---

**更新时间**: 2026-11-27
