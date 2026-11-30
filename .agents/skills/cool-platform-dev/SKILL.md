---
name: cool-platform-dev
description: Cool-Platform 业务开发与领域分析助手。用于判断服务和数据归属，并按需加载后端、前端、API、数据库、MindCore、Workflow、认证、租户与权限的项目指导。
---

# Cool-Platform 业务开发指导

先遵循仓库根目录的 `AGENTS.md`。本技能只补充业务归属、跨领域协同和专项资料路由，不重复仓库级开发约束。

## 业务事实与归属

- 具体实体、API、节点、状态、开关和迁移进度以当前源码、测试、配置及模块文档为准。
- 先确认能力所属服务、数据所有权和跨服务边界；同名概念不代表相同职责或共享同一数据源。
- 修改既有能力时，先沿当前业务入口确认实际消费者、权限边界和兼容要求。
- 涉及认证或租户业务时，确认身份来源、资源归属及平台级资源与租户级资源的边界。

## 跨领域协同

- API 契约变化需同时核对 Proto、服务注册与实现、前端调用方和模块 API 文档。
- 数据模型变化需同时核对 schema、业务读写路径、租户隔离、索引以及数据库文档。
- MindCore 或 Workflow 变化需同时核对编辑器模型、节点注册、Proto、后端执行链和已有流程兼容性。
- 认证、权限或租户变化需核对所有入口，不以单个页面或单条调用链代表完整业务边界。

## 按需读取

只读取当前任务需要的参考文件：

- 后端业务分层、聚合、认证、租户和 ID：[references/backend.md](references/backend.md)
- 前端页面、组件和交互边界：[references/frontend.md](references/frontend.md)
- API 路径、契约和兼容性：[references/api-design.md](references/api-design.md)
- Proto、Wire 与 ENT 生成关系：[references/codegen.md](references/codegen.md)
- 数据库与 schema 设计：[references/database.md](references/database.md)
- MindCore 与 Workflow：[references/mindcore.md](references/mindcore.md)
