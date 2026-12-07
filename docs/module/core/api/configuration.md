# 系统配置 API

系统配置管理接口。

## 接口列表

### 配置详情

```http
GET /v1/configuration/detail?key={key}
Authorization: Bearer {token}
```

**响应**:

```json
{
  "id": 1,
  "group": "system",
  "name": "站点名称",
  "type": "string",
  "key": "site_name",
  "config_value": "Cool Platform",
  "default_value": "Cool Platform",
  "sort": 1,
  "status": 1
}
```

---

### 获取配置值（简化接口）

按当前租户上下文读取单个配置键的有效值；若配置值为空则回退到配置的 `default_value`，配置不存在且传入 `default` 参数时返回 `default`（`type` 为 `string`）。

```http
GET /v1/configuration/value?key={key}&default={default}
Authorization: Bearer {token}
```

**请求参数**:

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `key` | string | 是 | 配置键 |
| `default` | string | 否 | 配置不存在或值为空时的回退默认值 |

**响应**:

```json
{
  "value": "Cool Platform",
  "type": "string"
}
```

---

### 按分组查询配置

按当前租户上下文（`tenant_id > 0`）读取指定分组的配置；所有配置接口均在当前租户作用域内自治读写，未落库的配置项由服务端/前端使用代码级默认值。平台超级管理员如需管理其他租户配置，应通过顶部租户切换器（`/v1/auth/switch-tenant`）切换租户上下文。

```http
GET /v1/configuration/by-group?group={group}
Authorization: Bearer {token}
```

**请求参数**:

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `group` | string | 是 | 配置分组（`basic`/`login`/`storage`/`security`/`email`/`sms`） |

**响应**:

```json
{
  "items": [
    {
      "key": "site_name",
      "config_value": "Cool Platform"
    }
  ],
  "total": 10
}
```

---

### 配置列表

```http
GET /v1/configuration/list?page_size=10&filter=group=system
Authorization: Bearer {token}
```

**请求参数**:

| 参数 | 类型 | 说明 |
|------|------|------|
| `page_size` | int | 每页数量 |
| `page` | int | 页码 |
| `filter` | string | 过滤条件 |

---

### 创建配置

```http
POST /v1/configuration/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "group": "system",
  "name": "站点名称",
  "type": "string",
  "key": "site_name",
  "config_value": "Cool Platform",
  "default_value": "Cool Platform",
  "sort": 1,
  "status": 1
}
```

**请求参数**:

| 字段 | 类型 | 说明 |
|------|------|------|
| `group` | string | 配置分组 |
| `name` | string | 配置名称 |
| `type` | string | 值类型 |
| `key` | string | 配置键 |
| `config_value` | string | 配置值 |
| `default_value` | string | 默认值 |
| `sort` | int32 | 排序 |
| `tip` | string | 提示信息 |
| `is_default` | bool | 是否系统默认 |
| `status` | int32 | 状态 |

**响应**: 返回创建的配置对象

---

### 批量更新配置

```http
POST /v1/configuration/batch-update
Authorization: Bearer {token}
Content-Type: application/json

{
  "items": [
    {
      "group": "basic",
      "name": "站点名称",
      "type": "string",
      "key": "basicName",
      "config_value": "Cool Platform"
    }
  ]
}
```

**请求参数**:

| 字段 | 类型 | 说明 |
|------|------|------|
| `items` | Configuration[] | 同组配置项列表（写入当前租户上下文） |

**响应**: 返回更新后的配置列表

---

### 更新配置

```http
POST /v1/configuration/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "config_value": "新值"
}
```

**响应**: 返回更新后的配置对象

---

### 删除配置

```http
POST /v1/configuration/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "key": "site_name"
}
```

**响应**: 空

---

### 邮件配置发送测试

使用当前租户生效的 SMTP 配置发送测试邮件（校验 `core.configuration.test_email_config` 权限）：

```http
POST /v1/configuration/email/test
Authorization: Bearer {token}
Content-Type: application/json

{
  "to": "admin@example.com",
  "subject": "Cool Platform 邮件配置测试"
}
```

### 短信配置发送测试

使用当前租户生效的短信服务商（阿里云 / 华为云 / 腾讯云）发送测试短信（校验 `core.configuration.test_sms_config` 权限）：

```http
POST /v1/configuration/sms/test
Authorization: Bearer {token}
Content-Type: application/json

{
  "phone": "13800138000",
  "template_code": "SMS_123456",
  "template_params": { "code": "482910", "expire_minutes": "5" }
}
```

### IAM 展示型图片上传与访问（无数据库表）

- `POST /v1/assets/upload`（`Authenticated` + 租户上下文）：`multipart/form-data` 上传 `file`、`category`（`avatar` 上限 2 MB；`logo` / `branding` 上限 5 MB）与可选 `old_url`；服务端校验魔数仅放行 PNG/JPEG/WEBP/GIF/ICO（禁止 SVG），按 `tenants/{tenantID}/{category}/{hex}.{ext}` 写入后尽力删除同租户前缀旧图，返回 `{ "key", "url" }`。
- `GET /v1/assets/{key}`（`Public`）：校验对象 Key 格式并从对应租户 S3 或本地兜底目录只读输出图片，响应头强制设置 `X-Content-Type-Options: nosniff`。

## 数据模型

### 密码策略配置

密码策略使用 `security` 分组，支持以下配置键：

| 配置键 | 默认值 | 有效范围 | 说明 |
|------|------|------|------|
| `security.password_min_length` | 8 | 6–128 | 密码最小字符数 |
| `security.password_require_special` | false | true / false | 是否要求标点或符号字符 |
| `security.password_history_count` | 5 | 0–24 | 禁止复用的近期密码数量，0 表示关闭 |
| `security.password_max_age_days` | 90 | 0–3650 | 密码有效期，0 表示关闭到期提醒 |
| `security.password_reminder_days` | 14 | 0–365 | 到期前提醒天数；超过有效期时按有效期计算 |

密码有效期为提醒策略，不会阻断登录。

### Configuration

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 配置 ID |
| `group` | string | 配置分组 |
| `name` | string | 配置名称 |
| `type` | string | 值类型 |
| `key` | string | 配置键 |
| `config_value` | string | 配置值 |
| `default_value` | string | 默认值 |
| `sort` | int32 | 排序 |
| `tip` | string | 提示 |
| `is_default` | bool | 是否默认 |
| `status` | int32 | 状态 |

## 错误码

| 错误码 | 说明 |
|--------|------|
| 400 | 参数错误 |
| 401 | 认证失败 |
| 403 | 权限不足 |
| 404 | 配置不存在 |

---

**更新时间**: 2026-12-07
