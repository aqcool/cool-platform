# 审计日志 API

Core 采用 **IAM 双流业务审计（User Security Events + Admin Events）**：

- **管理变更事件（`log_type=admin_event`）**：持久化至 PostgreSQL `admin_events`，记录组织部门、成员、角色、权限、应用、API Key、租户、系统配置等管理域写操作；支持通过 `targets` / `target_refs` 进行跨实体多目标反查。
- **用户安全事件（`log_type=login_log`）**：持久化至 PostgreSQL `session_events`，覆盖 `session.login.success`、`session.login.failed`、`session.logout`、`session.password.reset_code_sent`、`session.password.reset`、`session.password.changed`、`session.contacts.updated`、`session.oauth.bound`、`session.oauth.unbound`、`session.mfa.enabled`、`session.mfa.disabled`、`session.mfa.backup_codes_generated`、`session.account.locked`、`session.account.unlocked`、`session.invite.accepted` 等安全事件。
- **技术运行日志**：HTTP 访问日志（`access_log`）与服务运行日志不再进入 Core 持久化数据库或审计查询接口，仅由中间件与日志管道输出至 stdout / OTel / 外部可观测平台查看。

## 查询管理变更事件

`GET /v1/audit/logs?log_type=admin_event` 支持全局检索与按实体精确检索：

```http
GET /v1/audit/logs?log_type=admin_event&target_type=group&target_id=876933644218437&page=1&page_size=10
```

| 参数 | 说明 |
|------|------|
| `resource_type` | 资源域过滤（如 `GROUP`、`GROUP_MEMBERSHIP`、`GROUP_ROLE_MAPPING`、`USER`、`ROLE`、`OAUTH_CLIENT` 等） |
| `operation_type` | 操作类型过滤（`CREATE`、`UPDATE`、`DELETE`、`ACTION`） |
| `event_type` | 细粒度事件类型过滤（如 `group.member.added`、`user.role.updated`） |
| `target_type` + `target_id` | 关联目标对象过滤（精确匹配 `target_refs` 索引 `\|<type>:<id>\|`） |
| `outcome` | 执行结果过滤（`success`、`failed`） |
| `user_id` | 操作人账号 ID（十进制字符串） |
| `trace_id` / `ip` / `keyword` | 链路 ID、来源 IP、模糊关键词（匹配摘要、事件类型、操作人、目标对象） |
| `start_time` / `end_time` | 纳秒级时间戳区间过滤 |

普通账号仅能查询当前租户权限范围内的事件，系统会为每条管理事件自动补全操作人展示快照（`actor_name`）与多目标引用（`targets[]`）。

## 查询用户安全事件

`GET /v1/audit/logs?log_type=login_log` 支持按 `username`、`ip`、`event_type`、`trace_id`、`keyword` 与纳秒时间区间过滤；非平台超级用户自动限定在当前租户范围。

（若传入非 `admin_event` / `login_log` 的 `log_type`，接口返回 `400 INVALID_LOG_TYPE`。）
