# MindCore 与 Workflow 工作方式

本参考只描述如何取得当前事实，不保存 MindCore 的业务资产清单、节点完成度或迁移进度。

## 开始前读取

按任务范围选择：

- `docs/module/mindcore/runtime-target.md`：当前运行时边界。
- `docs/module/mindcore/architecture.md`：分层和模块边界。
- `docs/module/mindcore/database.md`：数据所有权。
- `docs/module/mindcore/api/`：公开接口。

上述文件与代码冲突时，以代码和测试为准，并报告文档漂移。

## 稳定边界

- MindCore 业务代码沿用 Service、Biz、Data 分层。
- 复杂运行时适配放在 `internal/infra/`，业务资产规则留在 Biz。
- Workflow 持久化协议、前端编辑器和后端执行器必须协同演进。
- trpc-agent-go 等运行时依赖的具体能力、开关和支持状态从当前文档与代码读取，不写入技能。
- 同名概念可能属于其他服务，例如 Message IM；删除或迁移前必须按路径和数据所有权区分。

## Workflow 修改检查

节点或 definition 变更通常需要核对：

1. Proto/API 契约；
2. 前端 `workflow-editor` 类型、registry、definition adapter 和配置面板；
3. 后端解析、校验、节点注册和执行；
4. trace、session、artifact 等输出边界；
5. 旧 definition 的兼容性；
6. 单元、集成或 E2E 验证。

不要根据静态节点列表断言某节点“已支持”或“未支持”；搜索注册表、实现和测试。

## 运行时安全

涉及模型、工具、数据库、代码执行、Skill 或 Artifact 时，核对：

- tenant 和资源绑定；
- 凭据及日志脱敏；
- 超时、取消和资源限制；
- 默认关闭或失败关闭行为；
- trace 与审计证据；
- 本地开发后端和生产隔离后端的差异。
