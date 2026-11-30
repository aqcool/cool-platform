# 快速入门

Cool-Platform 是一个现代化的全栈企业级平台,采用微服务架构设计。5分钟快速上手!

## 🏗️ 架构概览

```
┌─────────────────────────────────────────────────────────────┐
│                        前端层 (Web)                          │
│              Vue 3 + Vite + TypeScript + Tailwind            │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                      API 网关层                              │
│           Kratos (gRPC + HTTP 双协议支持)                     │
└─────────────────────────────────────────────────────────────┘
                              │
          ┌───────────────────┼───────────────────┐
          ▼                   ▼                   ▼
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│   Core Service  │  │ Storage Svc     │  │  Message Svc    │
│   (管理服务)     │  │  (文件存储)      │  │  (消息服务)      │
├─────────────────┤  ├─────────────────┤  ├─────────────────┤
│ • 用户管理       │  │ • 文件上传下载   │  │ • 站内信        │
│ • 角色权限       │  │ • 目录管理       │  │ • 邮件/短信     │
│ • 组织架构       │  │ • 处理任务       │  │ • 即时通讯      │
│ • 菜单管理       │  │                 │  │ • 消息模板      │
└─────────────────┘  └─────────────────┘  └─────────────────┘
          │                   │                   │
          └───────────────────┼───────────────────┘
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                      基础设施层                              │
│        PostgreSQL  |  Redis  |  OpenFGA  |  etcd            │
└─────────────────────────────────────────────────────────────┘
```

## 🛠️ 技术栈

### 后端
- **Go** 1.25+ | **Kratos** v2.8.0 | **ENT** v0.14.5 | **Wire** v0.6.0
- **gRPC** + **Protocol Buffers** | **Google AIP** 设计规范

### 前端
- **Vue** 3.4+ | **Vite** 5.0+ | **TypeScript** 5.0+
- **Tailwind CSS** 3.4+ | **Shadcn-vue** | **Pinia** 2.1+

### 基础设施
- **PostgreSQL** (主数据库) | **Redis** (缓存) | **OpenFGA** (权限引擎)
- **etcd** (服务发现) | **Docker** (容器化)

## ✨ 核心特性

- **标准化 API** - 遵循 Google AIP 规范,统一的资源命名和错误处理
- **微服务架构** - gRPC 内部通信,HTTP/RESTful 对外暴露,独立部署扩展
- **企业级功能** - RBAC + OpenFGA 细粒度权限、多租户、OAuth/OIDC/SAML SSO
- **现代化前端** - 响应式设计、暗色模式、类型安全、热重载

## 🚀 快速开始

### 前置要求

| 软件 | 版本 | 用途 |
|------|------|------|
| Go | 1.25+ | 后端开发 |
| Node.js | 18+ | 前端开发 |
| pnpm | 8+ (推荐) | 包管理 |
| Docker | 24+ | 容器化部署 |
| Git | 2.40+ | 版本控制 |

**macOS 一键安装:**
```bash
brew install go node pnpm docker protobuf make
```

**Windows/Linux 详细安装:** 参考下面的安装步骤

### 1. 克隆项目

```bash
git clone https://github.com/aqcool/cool-platform.git
cd cool-platform
```

### 2. 启动基础设施

```bash
cd docker
docker network create cool-platform-net
docker-compose up -d postgres redis
```

**验证服务:**
```bash
docker-compose ps
# 应看到 postgres, redis 都是 healthy 状态
```

### 3. 启动后端服务

```bash
cd ../app/core

# 首次运行:生成代码
go generate ./internal/data/ent
make api

# 启动服务
go run ./cmd/core -conf ./configs
```

服务启动后:
- **HTTP**: http://localhost:8000
- **gRPC**: localhost:9000

### 4. 启动前端

```bash
cd ../../web
pnpm install  # 首次运行
pnpm dev
```

前端将在 http://localhost:5173 启动。

### 5. 登录系统

使用默认账号登录:
- **用户名**: `admin`
- **密码**: `admin123`

## 📂 项目结构

```
cool-platform/
├── api/                      # API 定义 (Protocol Buffers)
├── app/                      # 应用服务
│   ├── core/                # 核心管理服务
│   ├── storage/             # 文件存储服务
│   └── message/             # 消息服务
├── web/                      # 前端应用 (Vue 3)
├── pkg/                      # 共享包
├── docker/                   # Docker 配置
└── docs/                     # 文档
```

## 🔧 常用命令

### 后端
```bash
cd app/core
go run ./cmd/core -conf ./configs  # 运行
make build                         # 构建
make api                           # 生成 API
go test ./...                      # 测试
```

### 前端
```bash
cd web
pnpm dev      # 开发模式
pnpm build    # 构建
pnpm lint     # 代码检查
```

### Docker
```bash
cd docker
docker-compose up -d    # 启动
docker-compose ps       # 状态
docker-compose down     # 停止
```

## 🎯 下一步

根据你的角色选择学习路径:

### 后端工程师
[系统架构](./system/architecture.md) → [Core 服务](./module/core/architecture.md) → [Core API](./module/core/api/)

### 前端工程师
[Core API](./module/core/api/) → [认证 API](./module/core/api/auth.md)

### 架构师
[架构总览](./system/architecture.md) → [多租户架构](./system/multi-tenant.md) → [权限系统](./system/permissions.md)

## 📖 完整文档

- **系统架构**: [架构总览](./system/architecture.md) | [多租户](./system/multi-tenant.md) | [权限](./system/permissions.md) | [认证](./system/authentication.md)
- **API 参考**: [认证](./module/core/api/auth.md) | [账号](./module/core/api/account.md) | [角色](./module/core/api/role.md) | [组织](./module/core/api/organization.md) | [系统](./module/core/api/system.md)
- **服务模块**: [Core](./module/core/) | [Storage](./module/storage/) | [Message](./module/message/) | [Gateway](./module/gateway/) | [MindCore](./module/mindcore/)

## 🆘 获取帮助

- 遇到问题? 查看 [常见问题](./reference/faq.md)
- 需要技术支持? 提交 [GitHub Issue](https://github.com/aqcool/cool-platform/issues)
- 想要贡献代码? 阅读 [贡献指南](./contributing/README.md)

---

**开始你的 Cool-Platform 之旅 →** [系统架构](./system/architecture.md)

---

**更新时间**: 2026-05-17 03:18:00
