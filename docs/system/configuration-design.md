# 系统配置设计

Cool-Platform 采用**两层配置体系**：进程启动与基础设施参数通过静态 YAML + 环境变量管理；运行时可变更的租户/全局业务参数由 Core 服务的 `configuration` 模块统一持久化并缓存。

## 一、静态启动配置

### 1.1 配置文件分布

| 环境 | 路径 | 用途 |
|------|------|------|
| 本地开发 | `app/<service>/configs/config.yaml` | 本机直连运行（`core`、`gateway`、`message`、`mindcore`、`storage`） |
| 容器部署 | `docker/config/<service>/config.yaml` | Docker Compose 部署配置（另含 `loki`、`otel-collector`、`tempo`） |

### 1.2 公共配置结构（`pkg/config`）

跨服务通用的基础配置模型定义在 `pkg/config/`，由各服务按需组合：

- `Server`（`server.go`）：`http` / `grpc` 监听地址、网络协议与超时。
- `Database`（`database.go`）：`driver`、`source`（PostgreSQL DSN，业务服务当前默认共用 `cool-platform` 库）。
- `Redis`（`redis.go`）：`addr`、`password`、`read_timeout`、`write_timeout`。
- `Registry`（`registry.go`）：etcd `endpoints`、认证信息与超时。
- `Duration`（`duration.go`）：支持 YAML/JSON 字符串时长（如 `"5s"`、`"0.2s"`）解析。

### 1.3 核心环境变量

敏感密钥、安全开关及部署环境差异通过环境变量注入（覆盖配置文件或作为运行时开关）：

| 环境变量 | 生效范围 | 说明 |
|----------|----------|------|
| `COOL_INTERNAL_JWT_SECRET` / `INTERNAL_JWT_SECRET` | Gateway 与全部微服务 | 内部短 JWT（`X-Internal-Token`，HS256）签发与验签共享密钥。解析优先级：显式配置 → `COOL_INTERNAL_JWT_SECRET` → `INTERNAL_JWT_SECRET` → 本地开发默认值；**生产环境必须配置强随机密钥（≥16 字节）且严禁与对外用户登录密钥复用** |
| `COOL_ALLOW_PRIVATE_OUTBOUND` | `pkg/security`（全服务出站 HTTP） | SSRF 防护开关。默认禁止向内网/回环/保留地址发起出站请求；仅在可信内网集成测试或私有部署确需访问内网端点时显式开启 |
| `COOL_OFFLINE_MODE` | MindCore（`model_catalog` 等） | 离线模式开关。启用后跳过外部在线模型目录/远端元数据拉取，适配内网或无外网环境 |
| `MINDCORE_ENCRYPTION_SECRET_KEY` | MindCore | 模型供应商 API Key、插件凭据等敏感字段的加密主密钥；生产环境必须显式配置并持久化保管 |
| `STORAGE_PUBLIC_ENDPOINT` | Storage | 对象存储对外可访问地址（如 `localhost:9000` 或公网域名），用于签发浏览器可直连的预签名上传/下载 URL |

## 二、动态业务配置（Core `configuration` 模块）

运行时业务配置由 Core 服务集中管理（源码位于 `app/core/internal/biz/configuration.go`），支持全局默认配置与租户级覆盖。

### 2.1 数据模型

存储于 PostgreSQL `configuration` 表（Schema：`app/core/internal/data/ent/schema/configuration.go`）：

| 字段 | 类型 | 约束 / 说明 |
|------|------|-------------|
| `id` | int64 | 主键（分布式 ID） |
| `tenant_id` | int64 | 租户 ID；`0` 表示平台全局默认配置 |
| `group` | string | 配置分组（索引） |
| `name` | string | 参数显示名称 |
| `type` | string | 键值类型：`string`、`int`、`uint`、`bool`、`TIMESTAMP`、`date` |
| `key` | string | 参数键名，与 `tenant_id` 构成联合唯一索引 `(tenant_id, key)` |
| `config_value` | string | 当前配置值（ENT 标记 `Sensitive()`，不输出至日志） |
| `default_value` | string | 系统默认值 |
| `sort` | int | 分组内排序权重 |
| `tip` | string | 参数说明 |
| `is_default` | int | 是否系统预置（`0` 否 / `1` 是） |
| `status` | int | 状态（`0` 禁用 / `1` 启用，索引） |

### 2.2 业务配置分组

Core 当前内置 5 个合法配置分组（`AllConfigurationGroups`）：

| 分组 | 用途 | 典型配置项 |
|------|------|------------|
| `basic` | 站点基础信息 | 项目名称、多语言开关、默认语言、默认头像 |
| `login` | 登录与 MFA 策略 | 验证码开关/类型、`login.mfa_enable`、新设备/新 IP 触发、风险阈值、可信设备天数 |
| `storage` | 对象存储配置 | `storage.is_custom`、`storage.endpoint`、`access_key`、`secret_key`、`bucket`、`region`、`use_ssl`、预签名过期时间 |
| `preview` | 文件预览配置 | 预览服务开关与策略 |
| `security` | 账号与密码安全 | `security.ip_blacklist` / `ip_whitelist`、最大登录失败次数、锁定时长、会话超时、密码最小长度/复杂度/历史复用/有效期 |

### 2.3 缓存与租户隔离策略

- **缓存键**：`config:<tenant_id>:<key>`，写入 Redis 时统一设置 **5 分钟 TTL**。
- **失效策略**：单条更新、批量更新、删除时主动删除对应缓存键；缓存读取失败时记录警告并回退数据库查询。
- **租户归属**：读写接口统一从 `authn.FromContext(ctx)` 提取 `TenantID`，未认证场景（如公开登录配置）回退 `0`（全局配置）。
- **存储配置回退**：`GetTenantStorageConfig` 优先检查租户级 `storage.is_custom`；开启自定义时返回租户独立 S3 配置，否则回退平台全局默认配置。

### 2.4 API 契约（`api/proto/core/v1/configuration.proto`）

| 接口 | 方法与路径 | 访问级别 | 说明 |
|------|------------|----------|------|
| `GetConfiguration` | `GET /v1/configuration/detail` | Authorized | 按 Key 查询配置详情 |
| `GetConfigurationByGroup` | `GET /v1/configuration/by-group` | Authorized | 按分组查询配置列表 |
| `ListConfigurations` | `GET /v1/configuration/list` | Authorized | 分页检索配置 |
| `GetConfigurationValue` | `GET /v1/configuration/value` | Authorized | 获取单配置值（支持默认值） |
| `CreateConfiguration` | `POST /v1/configuration/create` | Authorized | 创建配置项 |
| `UpdateConfiguration` | `POST /v1/configuration/update` | Authorized | 更新配置项并失效缓存 |
| `BatchUpdateConfigurations` | `POST /v1/configuration/batch-update` | Authorized | 批量更新并逐项失效缓存 |
| `DeleteConfiguration` | `POST /v1/configuration/delete` | Authorized | 删除配置项并失效缓存 |
| `GetPublicLoginConfig` | `GET /v1/public/configuration/login` | Public | 获取登录页公开配置 |
| `GetTenantStorageConfig` | `GET /v1/configuration/tenant-storage` / 内部 gRPC | Authorized / `SubjectService` | 获取租户生效 S3 配置（API 响应自动脱敏密钥；Storage 通过内部 gRPC 调用） |

## 相关文档

- [系统架构总览](./architecture.md)
- [多租户架构](./multi-tenant.md)
- [权限系统](./permissions.md)

---

**更新时间**: 2026-11-27
