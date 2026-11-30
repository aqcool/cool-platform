# 文档管理规范

## 文档分类

| 类型 | 位置 | 生命周期 | 用途 |
|------|------|----------|------|
| 宪法 | `.specify/memory/constitution.md` | 长期稳定 | 项目原则和开发规范 |
| 架构文档 | `docs/system/` | 长期参考 | 系统设计、技术选型 |
| 模块文档 | `docs/module/<service>/` | 版本迭代 | 服务架构、数据模型 |
| 功能规格 | `.specify/specs/<feature>/` | 开发周期 | 需求、计划、任务 |
| API文档 | `docs/module/<service>/api/` | 版本同步 | 接口定义 |
| 参考资料 | `docs/reference/` | 按需更新 | FAQ、术语表 |

## 目录结构

```
cool-platform/
├── .specify/
│   ├── memory/
│   │   ├── constitution.md          # 项目宪法
│   │   └── document-management.md   # 文档管理规范
│   ├── specs/
│   │   └── <feature>/
│   │       ├── spec.md              # 功能规格
│   │       ├── plan.md              # 实施计划
│   │       └── tasks.md             # 任务列表
│   └── templates/                   # spec-kit 模板
│
├── docs/
│   ├── INDEX.md                     # 文档索引
│   ├── system/                      # 系统级文档
│   ├── module/<service>/            # 服务模块文档
│   └── reference/                   # 参考资料
│
└── CLAUDE.md                        # AI 指令
```

## 规格命名规范

使用简短、描述性名称：
- `auth-current` - 认证系统现状分析
- `auth-improvement` - 认证系统改进
- `workflow-system` - 工作流系统
- `tenant-isolation` - 租户隔离增强

## 文档同步规则

| 场景 | 操作 |
|------|------|
| 开发完成（架构变更） | 更新 `docs/module/<service>/architecture.md` |
| 新增 API | 更新 `docs/module/<service>/api/*.md` |
| 数据表变更 | 更新 `docs/module/<service>/database.md` |
| 开发周期结束 | 归档或删除 `.specify/specs/<feature>/` |

## Spec-Kit 工作流

```
需求 → /speckit-specify → /speckit-plan → /speckit-tasks → /speckit-implement
```

## 定期维护

- 每周：检查 `.specify/specs/` 过期规格
- 每月：更新 `docs/INDEX.md` 索引
- 每迭代：同步架构文档和规格文档