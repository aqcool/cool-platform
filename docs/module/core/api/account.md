# 账号服务 API

## 概述

账号服务提供登录认证、账号管理等功能。

## 内置超级管理员约束

- `is_super` 是系统保留身份，只能通过初始化或受控运维设置。日常管理员通过角色和权限授权，账号管理接口不提供超级管理员的创建、升级或降级能力。
- 创建请求的 `is_super` 只能省略或为 `false`；传入 `true` 返回 HTTP 403，reason 为 `ACCOUNT_SUPERUSER_READONLY`。
- 更新接口接收完整账号快照，`is_super` 必须与详情返回的值一致。内置账号更新时须保留 `true`；传入 `false` 或省略该字段会被视为降级请求并返回 HTTP 403。仓储更新不写入此字段。
- 内置超级管理员只允许本人通过用户身份更新资料，并且必须保持 `status = 1`；其他账号、API Key 或 OAuth 客户端不能代为修改。违反约束返回 HTTP 403，reason 为 `ACCOUNT_SUPERUSER_PROTECTED`。租户归属遵循下述所有账号通用的只读约束。
- 内置超级管理员不能删除，拒绝发生在清理角色、用户组关系之前。本人修改密码和 MFA 的既有流程继续有效。
- 这些规则同样约束已登录的超级管理员，不存在通过普通接口新增另一个超级管理员的例外。

当前仓库没有自动创建或重置内置账号的启动流程。已有内置账号由部署数据或受控运维维护；服务启动不会覆盖其密码和配置。

## 租户写入边界

- 账号创建采用入口中间件提供的可信租户 ID，忽略请求中的 `tenant_id`，缺少租户上下文返回 HTTP 401（`TENANT_NOT_FOUND`）。账号与用户组校验共用同一租户范围。
- 账号更新、删除和修改密码使用入口中间件提供的可信租户范围，数据库写语句同时约束账号 ID 与租户 ID。缺少租户上下文时返回 HTTP 401（`TENANT_NOT_FOUND`），不会执行无租户范围的写入。
- 更新请求中的 `tenant_id` 必须与账号详情原值一致，普通账号和超级管理员均不能通过此接口迁移租户。变更该字段返回 HTTP 403（`ACCOUNT_TENANT_READONLY`）；仓储更新也不写入租户字段。
- 目标账号不存在或属于其他租户时，更新、删除返回 HTTP 404（`Account`），不会修改该账号或清理其角色、用户组关系。数据库操作故障保留原错误语义，不伪装为账号不存在。
- 删除账号时同步清理其 `user_group_member` 用户组关联及 OpenFGA 中的角色、用户组和租户关系元组。
- 创建、更新账号时，`group_ids` 与非零 `primary_group_id` 必须全部对应当前租户的用户组。校验失败返回 HTTP 404，并且不会写入账号或修改关联；`primary_group_id` 会自动并入所属用户组列表并标记 `is_primary = true`。
- 修改邮箱或手机号后自动将对应的 `email_verified` / `phone_verified` 重置为 `false`，经验证码校验成功后置为 `true`。

## 接口列表

### 登录与当前访问权限

`POST /v1/auth/check-identity` 和 `POST /v1/auth/login` 完成身份验证。控制台取得登录凭据后以 Web 控制台第一方客户端（`app_0195a7e3c4b27d108f2a6c9e41b0d501`）发起 OAuth 授权码流程。

`GET /v1/account/access` 返回当前用户在当前租户的有效角色摘要（含直属、用户组及上级组继承、角色包含）及有效权限码。前端按这些权限码筛选静态路由。示例响应如下。

```json
{
  "permissions": ["core.role.list"],
  "roles": [{"id": "42", "name": "运维", "code": "ops"}]
}
```

### 登出

```http
POST /v1/auth/logout
Authorization: Bearer {token}
```

**响应**：空

---

### 获取当前账号

```http
GET /v1/account/profile
Authorization: Bearer {token}
```

### 自助更新个人资料（已认证用户）

```http
POST /v1/account/profile
Authorization: Bearer {token}
Content-Type: application/json

{
  "real_name": "张明",
  "avatar": "https://example.com/avatar.png",
  "remark": "平台研发"
}
```

### 发送与校验邮箱/手机号验证码（已认证用户）

```http
POST /v1/account/contact/send-code
Authorization: Bearer {token}
Content-Type: application/json

{
  "channel": "email",
  "target": "user@example.com"
}
```

```http
POST /v1/account/contact/verify
Authorization: Bearer {token}
Content-Type: application/json

{
  "channel": "email",
  "target": "user@example.com",
  "code": "123456"
}
```

- 支持 `email` 与 `sms` 渠道；发送前校验目标格式与同租户唯一性，带 60 秒冷却与每小时 5 次限流，验证码 10 分钟有效（最多连续输错 5 次）。校验通过后更新对应联系字段并将 `email_verified` / `phone_verified` 置为 `true`。

**响应**：

```json
{
  "id": "1",
  "username": "admin",
  "real_name": "管理员",
  "primary_group_id": "1",
  "role_id": "1",
  "avatar": "https://example.com/avatar.png",
  "email": "admin@example.com",
  "mobile": "13800138000",
  "status": 1,
  "is_super": false,
  "totp_enabled": false,
  "locked_until": null,
  "create_time": "2026-01-01T00:00:00Z",
  "update_time": "2026-01-01T00:00:00Z"
}
```

---

### 管理员解锁账号

```http
POST /v1/account/unlock
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1001
}
```

**说明**：清除当前租户下目标账号的 `locked_until` 锁定状态，立即恢复其密码登录能力。

**响应**：空对象。

---

### 修改当前账号密码

```http
POST /v1/account/change-password
Authorization: Bearer {token}
Content-Type: application/json

{
  "old_password": "CurrentPassword1",
  "new_password": "NewPassword2"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `old_password` | string | 是 | 当前登录密码 |
| `new_password` | string | 是 | 新密码，需满足当前租户密码策略，并且不能与当前密码或策略范围内的历史密码相同 |

**响应**：空对象。

密码策略由 `security` 配置组控制，默认最小长度为 8、检查最近 5 个历史密码、最长使用 90 天并提前 14 天提醒。大写字母、小写字母和数字始终必需；可额外要求特殊字符。当 `security.password_max_age_days > 0` 且密码已超期时，由 `security.password_expire_action` 控制登录行为：`enforce`（默认）在登录验证通过后拦截并要求通过 `STEP_CHANGE_PASSWORD` 完成改密；`remind` 则放行登录，由控制台顶栏及账户安全页提示到期并支持“今日不再提醒”。即将到期时亦在控制台登录后顶栏轻提醒。

---

### 获取当前账号密码策略与到期状态

```http
GET /v1/account/password-policy
Authorization: Bearer {token}
```

**响应**：

```json
{
  "changed_at": "2026-07-01T08:00:00Z",
  "expires_at": "2026-09-29T08:00:00Z",
  "days_remaining": 32,
  "expiring_soon": false,
  "expired": false,
  "min_length": 8,
  "require_special": false,
  "history_count": 5,
  "max_age_days": 90,
  "reminder_days": 14
}
```

`max_age_days` 为 0 时关闭定期更换提醒，响应不包含 `expires_at`。

---

### 查询账号列表

```http
GET /v1/account/list?page_size=10&filter=status=1
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| `page_size` | int | 每页数量 |
| `page` | int | 页码，从 1 开始 |
| `filter` | string | 过滤条件 |
| `order_by` | string | 排序字段 |
| `group_id` | int64 | 可选，按所属用户组 ID（自动包含子孙组）过滤成员（列表项返回 `group_ids` 与 `primary_group_id`） |

**支持的过滤字段**：

- `name` - 姓名
- `username` - 用户名
- `email` - 邮箱
- `mobile` - 手机号
- `status` - 状态
- `role_id` - 角色 ID

**响应**：

```json
{
  "items": [
    {
      "id": 1,
      "username": "admin",
      "real_name": "管理员"
    }
  ],
  "total": 100
}
```

---

### 创建账号

```http
POST /v1/account/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "username": "newuser",
  "password": "NewPassword1",
  "must_change_password": true,
  "send_invite": false,
  "real_name": "新用户",
  "email": "user@example.com",
  "mobile": "13800138001",
  "primary_group_id": "1",
  "role_ids": [2],
  "is_super": false,
  "status": 1
}
```

- **直接设置初始密码**（`send_invite = false`，默认）：须提供符合租户密码策略的 `password`，可选设置 `must_change_password = true` 要求成员首次登录时强制改密。
- **发送邮箱激活链接**（`send_invite = true`）：无需提供 `password`，须提供同租户唯一有效邮箱 `email`；创建后账号状态为 `3`（未激活），服务端签发 24 小时一次性激活链接并投递邮件（邮件通道未配置或发送失败时回滚账号创建）。

**响应**：返回创建的账号对象（含 `must_change_password` 字段；`status: 1` 正常、`2` 禁用、`3` 未激活）。

---

### 管理员重置账号密码

```http
POST /v1/account/reset-password
Authorization: Bearer {token}
Content-Type: application/json

{
  "account_id": 1001,
  "new_password": "TempPassword1",
  "must_change_password": true
}
```

**说明**：按租户密码复杂度校验并重置目标账号密码（可选置位 `must_change_password`），同时清除锁定并吊销目标账号所有现存令牌与会话；不允许非超级管理员重置超级管理员密码，也不支持对 `status = 3` 未激活账号使用。

**响应**：空对象。

---

### 管理员重发邀请激活链接

```http
POST /v1/account/resend-invite
Authorization: Bearer {token}
Content-Type: application/json

{
  "account_id": 1001
}
```

**说明**：为仍处于 `status = 3`（未激活）且绑定有效邮箱的账号重新签发 24 小时激活令牌并发送激活邮件。

**响应**：空对象。

---

### 更新账号

```http
POST /v1/account/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "real_name": "更新后的名称",
  "email": "newemail@example.com"
}
```

**响应**：返回更新后的账号对象

此接口不是部分更新接口。客户端应先获取完整账号详情，保留 `id`、`tenant_id`、`is_super`、`status` 等原值，再提交修改后的资料。

---

### 删除账号

```http
POST /v1/account/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**响应**：空

---

### 获取账号详情

```http
GET /v1/account/detail?id={id}
Authorization: Bearer {token}
```

**响应**：返回账号对象

---

### 分配角色

```http
POST /v1/account/roles
Authorization: Bearer {token}
Content-Type: application/json

{
  "role_ids": [1, 2, 3]
}
```

**响应**：空

---

### 获取账号角色

```http
GET /v1/account/roles?id={account_id}
Authorization: Bearer {token}
```

**响应**：

```json
{
  "roles": [
    {
      "id": "1",
      "name": "管理员",
      "key": "admin"
    }
  ],
  "next_page_token": ""
}
```

## 错误码

| 错误码 | 说明 |
|--------|------|
| 400 | 参数错误 |
| 401 | 认证失败 |
| 403 | 权限不足 |
| 404 | 账号不存在 |
| 409 | 用户名已存在 |
---

**更新时间**: 2026-09-06
