# Core 数据库设计

本文记录 Core 中需要跨表约束的关键业务关系。完整实体字段以 `app/core/internal/data/ent/schema/` 为权威来源。

## 控制台应用与权限目录

`oauth_client` 中的第一方公共客户端（`web-console` 与 `web-mindcore`）由种子脚本登记在平台域（`tenant_id = 0`）。应用使用公共客户端、精确的回调地址和 S256 PKCE。用户令牌仍携带当前租户。

除基础协议字段（`redirect_uris`、`post_logout_redirect_uris`、`grant_types`、`scopes`、`require_pkce`、`cors_origins`、`id_token_lifetime`、`allowed_audiences`、`require_mfa`、`custom_data`）外，`oauth_client` 通过可选 JSON 字段 `access_policy` 承载应用访问授权策略（`allow_all` 或按角色/用户组/成员 `restricted`，并同步至 OpenFGA `application#allowed_subject`）；启用 `require_mfa` 时由 OAuth 授权端点在签发授权码前校验源会话 `login_session.auth_methods` 已包含多因素认证因子。已移除未运行时生效的冗余 `login_config` 与 `security_config` 列。

`permission` 与 `permission_group` 通过 `(tenant_id, app_id, code)` 维护作用域隔离（`tenant_id = 0` 为平台内置权限，`app_id = 0` 为平台全局，`app_id > 0` 归属具体应用；内置 MindCore 权限归属 `web-mindcore`）。`Core` 与 `MindCore` 通过带租户作用域与缓存的 `pkg/authz.PermissionCatalog` 解析权限编码，再统一交由 OpenFGA 判定。已部署环境中的旧 `menu`、`role_menu` 表以及已退服 `storage`、`message` 相关权限组与文件/消息表不再使用。

## OpenFGA 关系模型与存储

授权关系图与实时裁决由独立的 OpenFGA 容器（`openfga` 数据库与主服务共享同一 PostgreSQL 实例，与 Core 业务表解耦）承担：

| 对象类型 | 关键关系 | 说明 |
|------|------|------|
| `tenant` | `super_admin`、`admin`、`member` | 租户成员与超级管理员关系 |
| `group` | `tenant`、`child`、`member`、`member_or_sub` | 统一层级用户组树与递归成员集合（`child` 由子组指向父组） |
| `application` | `tenant`、`allowed_subject`、`can_access`、`app_admin` | 由 `oauth_client.access_policy` 同步的应用访问门禁 |
| `role` | `tenant`、`application`、`included_by`、`direct_assignee`、`assignee` | 扁平的租户与应用作用域角色；`included_by` 表达 `role_inclusion` 显式复合角色包含关系（DAG）；`direct_assignee` 支持 `time_window` 条件（由 `role.valid_from`/`valid_until` 同步） |
| `permission` | `tenant`、`application`、`grantee`、`execute` | 权限码对角色/用户的授权及基于 `tenant#super_admin` 的超管放行 |

## IAM 审计事件表

Core 采用双流 IAM 审计架构：业务安全事件与管理变更事件持久化至 PostgreSQL，普通 HTTP 访问日志（`access_log`）与服务技术日志不再入库或由 Core 查询，仅通过 stdout / OTel 输出至外部日志平台。

### `admin_events`（IAM 管理变更事件）

存储所有 IAM 管理域写操作及跨实体变更（支持借鉴 Okta `target[]` 的多目标关联检索），权威定义见 `app/core/internal/data/ent/schema/admin_event.go`：

| 列 | 类型 | 约束 | 说明 |
|----|------|------|------|
| `id` | bigint | 主键 | 雪花 ID |
| `tenant_id` | bigint | 非空，默认 0 | 租户 ID，用于非超管查询的租户隔离 |
| `event_type` | varchar(64) | 非空 | 事件类型（如 `group.created`、`group.member.added`、`user.role.updated`） |
| `operation_type` | varchar(16) | 非空 | `CREATE` / `UPDATE` / `DELETE` / `ACTION` |
| `resource_type` | varchar(32) | 非空 | 资源域（如 `DEPT`、`DEPT_MEMBERSHIP`、`USER`、`ROLE`、`OAUTH_CLIENT`、`CONFIG` 等） |
| `actor_id` / `actor_type` / `actor_name` | bigint / varchar | 非空 | 操作人账号 ID、类型与可读快照名（缓存回查补全，避免展示裸雪花 ID） |
| `target_type` / `target_id` / `target_name` | varchar | 非空 | 主操作目标类型、ID 与可读名称 |
| `targets` / `target_refs` | jsonb / text | 可选 | 多目标关联数组与竖线边界索引串 `\|<type>:<id>\|` |
| `outcome` / `summary` / `representation` | varchar / jsonb | — | 执行结果、事件摘要与脱敏后的变更详情（不记录密钥、密码与敏感配置值） |
| `ip_address` / `user_agent` / `trace_id` | varchar | — | 请求客户端 IP、User-Agent 与 OTel Trace ID |
| `created_at` | timestamptz | 非空 | 事件发生时间 |

- 建立 `(tenant_id, created_at)`、`(tenant_id, resource_type, created_at)`、`(tenant_id, actor_id, created_at)` 与 `(target_type, target_id, created_at)` 索引；写入由应用内异步缓冲队列批量落盘，队列满时丢弃以避免阻塞业务请求。
- 内置每日定时留存清理任务，默认保留 90 天（可通过环境变量 `ADMIN_EVENT_RETENTION_DAYS` 调整，`0` 表示关闭自动清理）。

### `session_events`（用户安全事件）

存储账号会话及安全自助变更事件，除登录成功/失败（`session.login.success` / `session.login.failed`）、登出（`session.logout`）与账号锁定解锁（`session.account.locked` / `session.account.unlocked`）外，还覆盖重置密码验证码（`session.password.reset_code_sent`）、重置密码（`session.password.reset`）、修改密码（`session.password.changed`）、修改绑定手机/邮箱（`session.contacts.updated`，脱敏存储）、绑定/解绑第三方账号（`session.oauth.bound` / `session.oauth.unbound`）、启用/停用 MFA 及生成备用码（`session.mfa.enabled` / `session.mfa.disabled` / `session.mfa.backup_codes_generated`）。

### `webauthn_credentials`（Passkey / FIDO2 凭证表）

存储用户绑定的 FIDO2 通行密钥公钥凭证（包含 `tenant_id`、`user_id`、`credential_id`、`public_key`、`attestation_type`、`sign_count`、`aaguid`、`transports`、`flags`、`status`、`last_used_at` 等字段）与 `(tenant_id, user_id)` 索引；临时认证挑战会话已由 PostgreSQL 迁移至 Redis（`webauthn:session:<id>`，5 分钟一次性消费），旧 `webauthn_challenges` 表已移除。

### `account`（账号表入职与状态字段）

`account` 表通过 `status`（`1=正常`、`2=禁用`、`3=未激活`）与 `must_change_password` 布尔列共同控制成员入职与凭据生命周期：通过邮箱邀请链接创建的成员初始为 `status=3` 且生成随机不可预测占位哈希，经 `/v1/auth/activate` 设置密码并验证邮箱后置为 `status=1`、`email_verified=true`；直接设密且勾选 `must_change_password=true` 或经管理员 `POST /v1/account/reset-password` 置标时，成员下次登录须通过 `STEP_CHANGE_PASSWORD` 完成改密后才会清除该标记。

## Schema 管理

Core 使用 ENT schema 建表。各服务切换到新版本后，执行 `make seed` 登记控制台，并在同一事务里移除旧接口授权与已退役的 `dict_data`、`dict_type`、`webauthn_challenges` 表、清理历史全局配置基线（`configuration.tenant_id = 0`）与已退役的 `*.is_custom` 开关（`configuration` 严格按 `tenant_id > 0` 租户自治隔离），同时为既有 `webauthn_credentials` 补齐 `tenant_id` 与 `attestation_type` 列。默认回调适用于 localhost 和 127.0.0.1 的 8002 端口；其他部署需设置完整回调白名单，例如：

```sh
WEB_CONSOLE_REDIRECT_URIS='["https://console.example.com/auth/console/callback"]' make seed
```
