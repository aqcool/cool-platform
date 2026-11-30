# 数据库与 ENT 检查

## 权威来源

- 连接配置：`app/<service>/configs/` 及其配置结构。
- schema：`app/<service>/internal/data/ent/schema/`。
- 生成 migration/schema snapshot：用于验证生成结果，不代替源 schema。
- 模块数据边界：`docs/module/<service>/database.md`，若存在。

不要在技能中记录数据库密码、固定数据库名或业务表清单。

## 修改流程

1. 阅读目标实体 schema、mixin、repo 和相关测试。
2. 确认字段默认值、可空性、敏感性、索引和表名。
3. 核对 tenant scope 和 ID 策略。
4. 修改源 schema。
5. 在目标服务运行 `make generate`。
6. 检查生成 diff 和 migration 影响。
7. 运行数据层测试。

## 租户检查

- `TenantMixin` 提供字段和基础索引，不会自动给所有查询添加 tenant 条件。
- detail/update/delete 同样需要 tenant scope。
- 唯一约束应判断是全局唯一还是租户内唯一。
- 关联表、运行记录和审计表根据数据归属决定是否直接保存 tenant。

## 数据库操作安全

- 默认先做只读 schema 和数据检查。
- 执行 migration、写 SQL、清理数据或恢复备份前确认目标环境和影响范围。
- 不在命令输出或文档中暴露凭据。
- 不根据示例连接串推断当前数据库地址。

## 常用只读检查

```bash
rg -n 'TenantMixin|tenant_id|Indexes|Unique' app/<service>/internal/data/ent/schema
rg -n '\\.Create\\(|\\.Query\\(|\\.Update\\(|\\.Delete\\(' app/<service>/internal/data
```
