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

```http
GET /v1/configuration/by-group?group={group}
Authorization: Bearer {token}
```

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

**更新时间**: 2026-11-27
