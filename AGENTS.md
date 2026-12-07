# AGENTS.md

本文件规定 Codex 在本仓库中的通用工作约束。领域事实和专项业务指导按需读取 `.agents/skills/cool-platform-dev/` 下的技能与参考资料。

## 文档规范

### 文档分类

| 类型 | 位置 | 生命周期 | 用途 |
|------|------|----------|------|
| **架构文档** | `docs/system/` | 长期参考 | 系统设计、技术选型 |
| **模块文档** | `docs/module/<service>/` | 版本迭代 | 服务架构、数据模型 |
| **API 文档** | `docs/module/<service>/api/` | 版本同步 | 接口定义 |
| **参考资料** | `docs/reference/` | 按需更新 | FAQ、术语表 |

### 文档同步规则

1. 开发完成后如有架构变更，同步更新 `docs/module/<service>/architecture.md`。
2. 新增或调整 API 时，更新 `docs/module/<service>/api/*.md`。
3. 数据表变更时，更新 `docs/module/<service>/database.md`。

### 文档索引入口

- [docs/INDEX.md](docs/INDEX.md)：文档目录索引
- [MEMORY.md](~/.Codex/projects/-Users-anqiang-Desktop-cool-platform/memory/MEMORY.md)：项目记忆索引

## 开始工作前

1. 检查 `git status --short`，保留并避让用户已有改动。
2. 打开任务涉及的源码、测试、配置、Makefile 和模块文档，不根据文件名或历史印象猜测当前实现。
3. 沿真实调用链确认入口、调用者、当前实现、下游依赖和测试，再决定修改位置。

事实来源按以下顺序判断：

1. 用户当前要求和本文件
2. 当前源码、测试、配置和生成规则
3. `docs/module/`、`docs/system/` 中的模块与架构文档
4. 技能与参考资料中的稳定指导

若来源冲突，以优先级更高且可由当前代码验证的来源为准，并在交付时指出文档漂移。业务能力、实体清单、功能完成度、运行时开关和迁移进度应维护在源码或模块文档中，不写入本文件或技能入口。

分析、评审或诊断请求只做只读检查；实现请求按现有分层和局部模式落地，不顺带扩大范围。不得假定某个 API、表、节点或页面仍然存在，必须先搜索确认。

## 结构性改动门禁

当任务涉及新增、删除、恢复、移动、拆分或合并文件、package、接口、ProviderSet 或测试文件时：

1. 先检查目标修改点、相邻聚合和职责最接近的多个成熟实现，从反复出现的做法归纳项目风格，不把单个模块当成固定模板。
2. 检查候选路径的 `git status --short` 和 `git log --all -- <path>`。用户说明已删除或历史表明近期有意删除的文件，不得恢复、换名重建或创建等价替代文件，除非用户明确授权。
3. 修改前列出预计新增、删除、移动的路径及结构理由，形成路径白名单。白名单不扩展任务范围；出现白名单外结构变化时必须停下核对。
4. 新增接口、Provider、Manager、Adapter 或 package 前，必须存在真实替换实现、独立生命周期、稳定跨入口契约或仓库内同类先例。不得仅为缩短文件、消除一个 import、追求形式分层或统一外观而新增抽象。
5. 不以文件行数作为拆分依据。只有生命周期、权限边界、依赖或变化原因真正独立时才拆分；聚合文件可以较大。
6. 测试文件遵循下文“测试文件与验证”规则。不得机械地“一项改动一个测试文件”，也不得未经允许把临时测试文件留在交付结果中。
7. 交付前用 `git status --short` 和 `git diff --name-status` 对照路径白名单，处理所有意外新增、恢复、删除、移动和生成物变化。

## 复用与抽象

准备新增 package、组件、composable、helper、接口、provider、middleware、Workflow 节点或基础设施封装前：

1. 用名称、同义词、业务动作和依赖类型搜索源码与测试。
2. 检查相邻模块、`pkg/`、`web/src/components/`、`web/src/composables/`、注册表和工厂。
3. 检查 `go.mod`、`web/package.json` 和当前依赖是否已经提供该能力。
4. 优先通过复用、组合、参数化或小范围扩展现有实现完成。

只复用语义一致、职责匹配的能力。不得复制现有实现后仅改名，不得为同一协议、转换、校验或基础设施创建平行实现，也不得因“以后可能复用”提前抽象。新增实现时说明搜索范围、未复用原因和新边界。

## 常用命令

后端命令在 `app/<service>/` 中执行：

```bash
make build
make api
make generate
go run ./cmd/<service> -conf ./configs
```

前端命令在 `web/` 中执行：

```bash
pnpm install
pnpm dev
pnpm lint
pnpm typecheck
pnpm build
```

## 架构与项目结构

项目采用 Go/Kratos 微服务架构，前端使用 Vue。主要路径与职责边界：

- `api/proto/<service>/v1/`：Proto 源文件（API 契约单一事实来源）
- `api/gen/<service>/v1/`：生成的 Go API 代码（只读）
- `pkg/`：**仅放跨服务公用基础包（≥2 个服务共用）**，严禁将单服务私有业务或工具外泄至 `pkg/`
- `app/<service>/internal/infra/`：**仅放本服务专有的基础包、外部驱动或技术引擎**（如 SMS/Email 驱动、工作流引擎、Core 专属风控/事件/工具包）
- `app/<service>/internal/server/`：只负责端口监听、中间件注入、注册生成路由（含 Kratos v3 原生 Proto SSE）与启停生命周期；**严禁**写业务逻辑、**严禁**依赖 `internal/data`
- `app/<service>/internal/service/`：极薄入口层，**严禁**掺杂业务逻辑，仅负责输入输出的接收与转发；**严禁**依赖 `internal/data` 或 `ent`
- `app/<service>/internal/biz/`：核心业务规则层。**文件组织尽量与 `internal/service/` 一一对应**（默认同名文件，如 `service/tenant.go` ↔ `biz/tenant.go`），**只有单个模块代码过长时才拆分为同名子包**（如 `service/agent.go` ↔ `biz/agent/`）；**严禁**直连底层基础设施（如 `go-redis`、`ent` 谓词子包），缓存与持久化一律通过 `biz` 接口下沉至 `data`
- `app/<service>/internal/data/`：仓储、ENT、Redis 缓存与外部服务客户端实现；**严禁**反向依赖 `internal/service` 或本服务的 `api/gen/<service>/`
- `app/<service>/internal/data/ent/schema/`：ENT schema
- `web/src/api/<service>/`：前端 API 客户端
- `web/src/views/<service>/`：业务页面
- `web/src/components/`、`web/src/composables/`：共享组件与组合逻辑

后端保持 `Service → Biz → Data` 主调用链，不绕层，也不为形式完整增加无意义的中间层。手写后端文件按业务聚合组织，不按数据库表机械拆分。

认证使用 `pkg/authn`：通过 `authn.FromContext(ctx)` 取得强类型 `Claims`，再直接读取 `UserID`、`TenantID`、`IsSuper` 等字段；不恢复旧 `pkg/auth` 或 MapClaims 访问方式。

涉及租户资源时，同时核对 schema、创建、详情、列表、更新、删除、关联表和唯一索引的 tenant scope；例外必须能由模型和访问路径证明。

## 调用链与校验边界

把约束放在最早且真正拥有该约束的权威层，并只校验一次：

- 协议结构、输入格式和请求转换归 Service 或其他入口适配层。
- 依赖业务状态、当前用户、租户、权限或流程的业务不变量归 Biz。
- 唯一索引、外键和持久化约束归 Data 或 schema。
- 外部系统协议和错误转换归对应 adapter。

将 Proto 规则视为上游保证前，必须确认生成校验代码和入口中间件在真实 HTTP/gRPC 调用链中实际执行。规则仅有声明但入口未执行时，应修复权威入口，不在 Biz 平行复制一套协议校验。

不得重复校验调用者、类型系统、框架或 schema 已保证的条件；不得为调用链中不可达的 nil、空值、状态或假想调用者添加分支。没有明确契约时，不添加默认值、静默降级、吞错重试或 fallback。

错误已有足够语义时直接传播；只有能增加可操作上下文或完成明确错误映射时才包装。不要在多层重复记录同一错误，也不要把不同下游错误统一改成模糊的内部错误。对外部输入、认证、权限、租户、凭据、外部服务、并发、资源限制和不可逆操作保持严格防御。

## 中文注释

- 对复杂业务规则、跨层契约、兼容处理、并发控制、安全边界以及租户或权限约束，适当补充中文注释。
- 注释应解释为什么必须这样处理，包括业务背景、不变量、技术取舍和违反约束的后果；不要复述代码正在做什么。
- 过于简单的 CRUD、直接字段映射、显然的条件判断、getter/setter 和直观的方法调用不添加注释，避免逐行、逐函数注释。
- 修改代码行为时同步检查相关注释，只保留与当前实现一致且能帮助后续决策的内容。

## 生成物约束

`api/gen/`、ENT 生成代码、`wire_gen.go`、生成的 OpenAPI/文档以及带生成标记的文件均视为只读。

修改前从文件头、生成配置、Makefile 或 `go:generate` 定位权威源和生成命令。修改 Proto、schema、Wire 源或模板后使用仓库已有命令重新生成，不得手工修补生成物。生成工具不可用或结果异常时停止修改生成物，并报告阻塞与应修改的源文件。

## 测试文件与验证

- 未经用户明确允许，交付结果不得包含本次任务新增或修改的测试文件。
- 为验证行为可以临时新增或修改测试文件，但验证完成后必须删除新增文件，并仅撤销本次任务产生的临时测试改动；不得覆盖用户原有改动。
- 仓库既有测试可以直接运行，不得为了满足本规则而删除既有测试文件。
- 无法在不保留测试文件的前提下充分验证时，说明未覆盖的风险和原因，不擅自放宽本规则。

## 验证与交付

```bash
make check       # 全仓库规范门禁：gofmt + go vet + go test（含架构守卫）+ vue-tsc + oxlint
make build-all   # 验证全部 3 个微服务（gateway、core、mindcore）可编译
```

优先运行最接近改动包和真实调用路径的测试，再按风险扩大范围。不要把历史任务中的“已通过”当成当前工作树的验证结果；如存在基线失败，区分本次引入的问题与既有问题。

交付前：

1. 验证改变的业务行为、错误契约和关键边界；涉及生成流程时运行对应生成或构建命令。
2. 按“文档同步规则”更新受影响文档。
3. 重新运行 `git status --short` 和 `git diff --name-status`，确认范围、结构和生成物变化均符合预期，且未留下未经允许的测试文件改动。
4. 交付说明列出修改、验证结果、未验证项和已知基线问题。

**Admin credentials**：`admin` / `123456`
