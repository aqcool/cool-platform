# Core 数据库设计

本文记录 Core 中需要跨表约束的关键业务关系。完整实体字段以 `app/core/internal/data/ent/schema/` 为权威来源。

## 控制台应用与权限目录

`oauth_client` 中的 `web-console` 由种子脚本登记在平台域（`tenant_id = 0`）。应用使用公共客户端、精确的回调地址和 S256 PKCE。用户令牌仍携带当前租户。

`permission` 表持有权限码和受保护接口的 HTTP 方法、路径与启用状态。各服务共享该目录。已部署环境中的旧 `menu`、`role_menu` 表可保留作归档，新版本没有读写路径。

## Casbin 策略表

`casbin_rules` 只允许以下策略类型：

| 类型 | 含义 |
|------|------|
| `g` | 租户域内的用户-角色分配 |
| `g4` | 租户域内的子角色-父角色继承 |
| `p2` | 租户域内角色获授的权限码，动作固定为 `execute` |

用户 ID 与角色 ID 都按裸十进制值保存，不增加类型前缀。`g` 与 `g4` 必须严格分工，不能把两类关系重新混入同一角色图；这是允许两个独立 ID 序列出现同号值的前提。历史 `g` 角色继承行没有足够信息可自动判型，本次不生成迁移 SQL，存量环境部署前需依据账户和角色事实显式整理。

## 审计与服务日志表

`audit_logs` 存储未配置 Loki 时的 HTTP 访问日志（`access_log`）与服务告警/错误日志（`serve_log`）：

| 列 | 类型 | 约束 | 说明 |
|----|------|------|------|
| `id` | bigint | 主键 | 雪花 ID |
| `tenant_id` | bigint | 非空，默认 0 | 租户 ID，用于非超管查询的租户隔离 |
| `user_id` / `username` | bigint / varchar | 非空 | 从内部 JWT 还原的操作人身份 |
| `log_type` | varchar(32) | 非空 | `access_log` 或 `serve_log` |
| `level` | varchar(16) | 非空 | `INFO` / `WARN` / `ERROR` |
| `method` / `url` / `ip` / `status_code` / `take_up_time` | — | 非空 | 请求方法、路径、客户端 IP、响应状态码与耗时（毫秒） |
| `trace_id` / `message` / `metadata` | varchar / text / jsonb | — | OTel 链路 ID、消息摘要与扩展字段 |
| `created_at` | timestamptz | 非空 | 记录时间 |

- 建立 `(log_type, created_at)`、`(tenant_id, log_type, created_at)` 与 `(trace_id)` 索引；写入由应用内异步缓冲队列批量落盘，队列满时丢弃以避免阻塞业务请求。
- 内置每日定时留存清理任务，默认保留 30 天（可通过环境变量 `AUDIT_LOG_RETENTION_DAYS` 调整，`0` 表示关闭自动清理）。

## Schema 管理

Core 使用 ENT schema 建表。各服务切换到新版本后，执行 `make seed` 登记控制台，并在同一事务里移除旧接口授权和已退役的 `dict_data`、`dict_type` 表。默认回调适用于 localhost 和 127.0.0.1 的 8002 端口；其他部署需设置完整回调白名单，例如：

```sh
WEB_CONSOLE_REDIRECT_URIS='["https://console.example.com/auth/console/callback"]' make seed
```
