# 数据库迁移方案：引入 golang-migrate/migrate

> 状态：未来规划，尚未启动
> 动机：当前各服务使用 ENT ORM 自动迁移（`client.Schema.Create`），缺乏版本化、可回滚、可审计的数据库变更管理能力。引入 [golang-migrate/migrate](https://github.com/golang-migrate/migrate) 实现显式 SQL 迁移文件管理。

---

## 现状分析

### 当前迁移方式

各微服务（core、message、mindcore、storage）在 `internal/data/data.go` 启动时调用 ENT 自动迁移：

```go
client.Schema.Create(context.Background(), schema.WithForeignKeys(false), schema.WithDropIndex(true))
```

- 每个服务拥有独立的 `internal/data/ent/migrate/` 包（由 ENT 代码生成）
- 启动时自动 diff schema 并执行 DDL

### 现存问题

1. **无版本追踪**：ENT 自动迁移不产生版本号，无法知道当前数据库处于哪个版本
2. **不可回滚**：DDL 变更一旦发生无法自动撤销
3. **环境不一致风险**：开发/测试/生产环境的 schema 可能因启动顺序不同而产生差异
4. **CI/CD 不友好**：无法在部署流水线中独立执行迁移步骤，迁移与应用启动耦合
5. **审计缺失**：无法审查即将执行的 DDL 变更
6. **多服务冲突**：多个服务共享同一数据库时，ENT 自动迁移可能产生竞态

---

## 目标方案

### 选型：golang-migrate/migrate

- **GitHub**: https://github.com/golang-migrate/migrate
- **许可证**: MIT
- **核心特性**：
  - 顺序编号的 SQL 迁移文件（`{version}_{title}.up.sql` / `{version}_{title}.down.sql`）
  - 支持 up / down / goto / force / version 等操作
  - 内置 `schema_migrations` 版本追踪表
  - 支持 CLI 与 Go 库两种使用方式
  - 支持 PostgreSQL / MySQL / SQLite 等主流数据库
  - 可从嵌入文件（`embed.FS`）或文件系统读取迁移文件

### 迁移文件组织

推荐按服务就近存放迁移文件：

```
app/<service>/migrations/
├── 000001_init_schema.up.sql
├── 000001_init_schema.down.sql
├── 000002_add_xxx_table.up.sql
├── 000002_add_xxx_table.down.sql
└── ...
```

> **待决策**：若后续需要运维侧统一归档 SQL 脚本，也可在发布流水线中从各服务 `migrations/` 汇总导出，而不是维护两份源文件。

---

## 待办任务

### 基础设施搭建

- [ ] 引入 `github.com/golang-migrate/migrate/v4` 依赖到 `go.mod`
  - 预期：`go mod tidy` 成功

- [ ] 编写迁移执行工具包 `pkg/migrate/migrate.go`
  - 封装 `migrate.New()` 初始化逻辑
  - 支持从 `embed.FS` 和文件系统两种来源加载迁移文件
  - 提供 `Up()`, `Down()`, `Goto(version)`, `Version()` 等便捷方法
  - 支持 DryRun 模式（输出 SQL 但不执行）
  - 预期：独立包单测覆盖主要场景

- [ ] 为每个服务创建 `migrations/` 目录和初始迁移文件
  - `app/core/migrations/000001_init_core_schema.up.sql`
  - `app/message/migrations/000001_init_message_schema.up.sql`
  - `app/mindcore/migrations/000001_init_mindcore_schema.up.sql`
  - `app/storage/migrations/000001_init_storage_schema.up.sql`
  - 初始迁移文件由当前 ENT schema 导出，作为基线版本
  - 预期：每个服务的 `000001` 迁移文件可完整重建当前数据库结构

### 基线导出

- [ ] 编写基线导出脚本或工具
  - 从 ENT schema 自动生成当前数据库结构的 SQL DDL
  - 利用 ENT 的 `entc.Extensions` 或 `schema.WriteTo` 能力
  - 输出为 `000001_init_<service>_schema.up.sql`
  - 预期：导出 SQL 可在空库上执行并得到与当前自动迁移一致的表结构

- [ ] 生成对应 `.down.sql` 文件
  - 包含 `DROP TABLE IF EXISTS` 语句（按依赖倒序）
  - 预期：执行 down 文件后数据库清空所有表

### 服务启动集成

- [ ] 修改各服务 `internal/data/data.go` 的初始化流程
  - 在 ENT `client.Schema.Create()` **之前**执行 `migrate.Up()`
  - 或替换 ENT 自动迁移，完全由 golang-migrate 接管
  - 配置项：`data.migration.auto_migrate` (bool)，控制是否启动时自动执行迁移
  - 预期：启动时自动执行未应用的迁移，日志输出版本变化

- [ ] 在配置文件 `configs/config.yaml` 中增加迁移相关配置
  ```yaml
  data:
    migration:
      auto_migrate: true        # 启动时自动执行迁移
      migrations_path: ""       # 自定义迁移文件路径（覆盖嵌入默认值）
  ```
  - 预期：配置可控制迁移行为

- [ ] 处理 ENT 自动迁移与 golang-migrate 的共存过渡期
  - 过渡期方案：golang-migrate 先执行，ENT 自动迁移保留但仅做 diff 检查（不执行变更）
  - 最终方案：完全禁用 ENT 自动迁移，所有 DDL 变更通过迁移文件管理
  - 预期：过渡期两种迁移方式不冲突

### CLI 工具

- [ ] 提供 `cmd/migrate` 或在各服务 `cmd/<service>` 中增加 `migrate` 子命令
  - `migrate up [n]` — 执行 n 步迁移（默认全部）
  - `migrate down [n]` — 回滚 n 步迁移
  - `migrate goto <version>` — 迁移到指定版本
  - `migrate version` — 显示当前数据库版本
  - `migrate force <version>` — 强制设置版本号（用于修复 dirty 状态）
  - `migrate create <name>` — 创建新迁移文件模板
  - 预期：CLI 可独立操作数据库迁移，无需启动服务

### 开发工作流集成

- [ ] 在各服务 `Makefile` 中增加迁移相关目标
  ```makefile
  .PHONY: migrate-up migrate-down migrate-version migrate-create
  migrate-up:
      go run ./cmd/<service> migrate up
  migrate-create:
      migrate create -ext sql -dir ./migrations -seq $(name)
  ```
  - 预期：开发者可通过 `make migrate-up name=add_xxx` 快速创建和执行迁移

- [ ] 编写迁移文件编写指南
  - 命名规范：`{seq_version}_{short_description}.up.sql`
  - 事务使用规则（PostgreSQL 支持事务 DDL，MySQL 不支持）
  - 大表 DDL 注意事项（在线 DDL / `pt-online-schema-change`）
  - 预期：团队成员可按规范编写迁移文件

### CI/CD 集成

- [ ] 设计 CI/CD 流水线中的迁移执行策略
  - 方案 A：部署前独立执行迁移步骤
  - 方案 B：服务启动时自动迁移（当前方案，适合初期）
  - 方案 C：独立迁移 Job（Kubernetes `initContainer` 或 `Job`）
  - 预期：明确各环境（dev/staging/prod）的迁移执行方式

- [ ] 增加迁移文件 lint 检查
  - 检查 up/down 文件配对
  - 检查版本号连续性
  - 检查 SQL 语法（使用 `sqlfluff` 或类似工具）
  - 预期：CI 流水线可拦截不合规的迁移文件

### Docker 集成

- [ ] 更新 `Dockerfile` 支持迁移
  - 在构建阶段嵌入迁移文件（通过 `embed.FS`）
  - 或拷贝迁移文件到容器指定路径
  - 预期：容器启动时可正常执行迁移

- [ ] 更新 `docker-compose.yaml` 增加迁移服务（可选）
  - 使用 `migrate/migrate` CLI 镜像作为 init 服务
  - 预期：`docker compose up` 时数据库迁移先于应用启动

### 文档

- [ ] 编写迁移使用文档
  - 新建 `docs/system/database-migration.md`
  - 包含：背景、工具安装、开发流程、CLI 命令参考、FAQ
  - 预期：新成员可据此文档独立完成迁移操作

- [ ] 更新 `docs/INDEX.md` 增加迁移文档链接
  - 预期：文档索引包含迁移相关内容

---

## 验收标准

1. 每个微服务具备版本化的 SQL 迁移文件，基线版本（`000001`）与当前 ENT schema 一致。
2. 服务启动时自动执行未应用的迁移，并在 `schema_migrations` 表中记录版本。
3. 提供 CLI 命令支持手动执行迁移、回滚、查看版本。
4. 迁移文件 up/down 配对完整，CI 可校验其正确性。
5. 过渡期内 golang-migrate 与 ENT 自动迁移共存不冲突，最终完全由 golang-migrate 接管。
6. Docker 环境中迁移可正常执行。
7. 开发者文档完备，团队成员可按文档编写和执行迁移。

---

## 参考

- [golang-migrate/migrate 官方文档](https://github.com/golang-migrate/migrate)
- [ENT ORM 迁移文档](https://entgo.io/docs/migrate/)
- [Database Versioning Best Practices](https://flywaydb.org/documentation/concepts/bestPractices)
