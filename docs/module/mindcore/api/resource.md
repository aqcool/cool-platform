# Resource API

提示词和技能都是 MindCore 的租户资源，统一从 AI 资产库管理。

## 提示词

| Method | Path | Purpose |
|--------|------|---------|
| POST | `/v1/prompt-template/create` | 创建提示词 |
| GET | `/v1/prompt-template/detail` | 查询提示词 |
| POST | `/v1/prompt-template/update` | 更新提示词 |
| GET | `/v1/prompt-template/list` | 分页查询租户提示词 |
| POST | `/v1/prompt-template/delete` | 删除提示词 |

提示词只包含名称和正文，不维护重复的描述字段，也不定义或解析运行时变量。Agent 编辑器选择提示词后，会将 `content` 直接写入 Agent 的 `system_prompt`；之后两者独立维护。

## 技能

| Method | Path | Purpose |
|--------|------|---------|
| POST | `/v1/skill/create` | 创建技能 |
| GET | `/v1/skill/detail` | 查询技能 |
| POST | `/v1/skill/update` | 更新技能 |
| GET | `/v1/skill/list` | 分页查询租户技能 |
| POST | `/v1/skill/delete` | 删除技能 |

技能的 `content` 对应 trpc-agent-go 的 `SKILL.md` 正文，`docs_json` 用于附加文档。启用的数据库技能与文件系统技能合并为同一个 `skill.Repository`，数据库资源优先，同名资源不会重复暴露。

## Agent 使用

技能通过 Agent 的 `bot_ext_info.skills` 绑定：

```json
{"skills": ["refund-playbook", "order-analysis"]}
```

提示词不参与运行时绑定，运行时只读取 Agent 最终保存的 `system_prompt`。技能通过名称绑定并由运行时加载。所有资源查询都要求当前租户上下文；停用或删除的技能不会被运行时加载。
