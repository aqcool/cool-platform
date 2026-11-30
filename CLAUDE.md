# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Spec-Kit 规格驱动开发

本项目使用 [Spec-Kit](https://github.com/github/spec-kit) 进行规格驱动开发（SDD）。

### 可用技能

使用以下 `/speckit-*` 技能进行规范化开发：

| 技能 | 用途 |
|-----|------|
| `/speckit-constitution` | 创建/更新项目宪法和开发原则 |
| `/speckit-specify` | 定义功能规格（需求和用户故事） |
| `/speckit-plan` | 创建技术实施计划 |
| `/speckit-tasks` | 生成可执行任务列表 |
| `/speckit-implement` | 执行实施 |
| `/speckit-clarify` | 澄清模糊区域（可选） |
| `/speckit-analyze` | 一致性分析（可选） |
| `/speckit-checklist` | 质量检查清单（可选） |

### 规格文件位置

- **宪法**: `.specify/memory/constitution.md`
- **规格**: `.specify/specs/<feature>/spec.md`
- **计划**: `.specify/specs/<feature>/plan.md`
- **任务**: `.specify/specs/<feature>/tasks.md`

### 开发工作流

```
需求 → /speckit-specify → /speckit-plan → /speckit-tasks → /speckit-implement
```

## 文档规范

### 文档分类

| 类型 | 位置 | 生命周期 | 用途 |
|------|------|----------|------|
| **宪法** | `.specify/memory/constitution.md` | 长期稳定 | 项目原则和开发规范 |
| **架构文档** | `docs/system/` | 长期参考 | 系统设计、技术选型 |
| **模块文档** | `docs/module/<service>/` | 版本迭代 | 服务架构、数据模型 |
| **功能规格** | `.specify/specs/<feature>/` | 开发周期 | 需求、计划、任务 |
| **API文档** | `docs/module/<service>/api/` | 版本同步 | 接口定义 |
| **参考资料** | `docs/reference/` | 按需更新 | FAQ、术语表 |

### 规格文档命名规范

```
.specify/specs/<feature>/
├── spec.md              # 必需：功能规格（用户故事、验收标准）
├── plan.md              # 运行时：实施计划（技术方案）
├── tasks.md             # 运行时：任务列表（可执行任务）
└── notes.md             # 可选：开发笔记
```

### 规格命名建议

使用简短、描述性的名称：
- `auth-current` - 认证系统现状分析
- `auth-improvement` - 认证系统改进
- `workflow-system` - 工作流系统
- `tenant-isolation` - 租户隔离增强

### 文档同步规则

1. **开发完成后**：如有架构变更，同步更新 `docs/module/<service>/architecture.md`
2. **新增 API 时**：更新 `docs/module/<service>/api/*.md`
3. **数据表变更**：更新 `docs/module/<service>/database.md`
4. **规格归档**：开发周期结束后，删除或归档 `.specify/specs/<feature>/`

### 文档索引入口

- [docs/INDEX.md](docs/INDEX.md) - 文档目录索引
- [MEMORY.md](~/.claude/projects/-Users-anqiang-Desktop-cool-platform/memory/MEMORY.md) - 项目记忆索引

## Quick Start

**Backend (from `app/core/` or other app dir):**
```bash
make build        # Build service
make api          # Generate from proto
make generate     # Wire DI
go run ./cmd/core -conf ./configs
```

**Frontend (from `web/`):**
```bash
pnpm install
pnpm dev          # Development server
pnpm build        # Production build
```

## Architecture

Go microservices with Kratos v2.8.0. Each service in `app/<service>/` follows:
- `internal/service/` - HTTP/gRPC handlers
- `internal/biz/` - Business logic
- `internal/data/` - Repository + ENT ORM
- `internal/server/` - Server setup

Protobuf definitions in `api/<service>/v1/`. Frontend in `web/src/`.

## Essential Files

- `app/<service>/Makefile` - Service-specific commands
- `app/<service>/configs/config.yaml` - Database and server config
- `web/src/api/` - Frontend API clients (Alova)

## Testing

```bash
# Backend
go test ./...

# Frontend
pnpm test
```

**Admin credentials**: `admin` / `123456`
