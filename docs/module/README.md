# 模块文档索引

本文档按服务维度组织，便于按业务域快速定位架构、数据库、待办和接口说明。完整文档目录见 [文档总索引](../INDEX.md)。

## 1. 基础与认证服务

- **Core**
  - 架构设计：[core/architecture.md](./core/architecture.md)
  - 数据库设计：[core/database.md](./core/database.md)
  - 待办事项：[core/todo.md](./core/todo.md)
  - API 文档：[core/api/](./core/api/)

## 2. 运营与交付服务

- **Storage**
  - 架构设计：[storage/architecture.md](./storage/architecture.md)
  - 待办事项：[storage/todo.md](./storage/todo.md)
  - API 文档：[storage/api/](./storage/api/)

- **Message**
  - 架构设计：[message/architecture.md](./message/architecture.md)
  - 待办事项：[message/todo.md](./message/todo.md)
  - API 文档：[message/api/](./message/api/)

- **Gateway**
  - 架构设计：[gateway/architecture.md](./gateway/architecture.md)
  - 待办事项：[gateway/todo.md](./gateway/todo.md)

## 3. AI 与智能编排服务

- **MindCore**
  - 架构设计：[mindcore/architecture.md](./mindcore/architecture.md)
  - 数据库设计：[mindcore/database.md](./mindcore/database.md)
  - 运行目标：[mindcore/runtime-target.md](./mindcore/runtime-target.md)
  - 调试指南：[mindcore/debug-guide.md](./mindcore/debug-guide.md)
  - 待办事项：[mindcore/todo.md](./mindcore/todo.md)
  - API 文档：[mindcore/api/](./mindcore/api/)

---

使用建议：
- 先看服务架构设计，再看对应的 API 文档和待办事项。
- 新增功能时，优先更新服务目录下的架构与 API 文档，再同步到 [文档总索引](../INDEX.md)。
