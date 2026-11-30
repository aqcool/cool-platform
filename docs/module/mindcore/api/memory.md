# Memory API

记忆变量(Memory Variable)相关接口,用于管理变量实例和变量元数据。

## 概述

Memory 模块提供了变量管理能力,支持 KV 类型和 List 类型的变量。变量可以在 Agent 和 App 的多个版本中存储和检索,支持按渠道和用户隔离。

## 变量实例

### 创建变量实例

```http
POST /v1/variable-instance/create
Content-Type: application/json

{
  "biz_type": 1,
  "biz_id": "1",
  "version": "1.0.0",
  "keyword": "user_preference",
  "var_type": 1,
  "content": "{\"theme\":\"dark\"}",
  "channel_id": 10000010,
  "channel_uid": "user_123"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `biz_type` | int32 | 是 | 业务类型:1=agent 2=app |
| `biz_id` | string | 是 | 业务ID(agent_id 或 app_id 字符串) |
| `version` | string | 否 | 版本号,空表示草稿 |
| `keyword` | string | 是 | 变量键名 |
| `var_type` | int32 | 否 | 变量类型:1=KV 2=list |
| `content` | string | 否 | 变量内容 |
| `channel_id` | int64 | 否 | 渠道ID(coze=10000010) |
| `channel_uid` | string | 否 | 渠道用户ID |

**响应**: VariableInstance 对象

### 获取变量实例详情

```http
GET /v1/variable-instance/detail?id={id}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 变量实例ID |

**响应**: VariableInstance 对象

### 更新变量实例

```http
POST /v1/variable-instance/update
Content-Type: application/json

{
  "id": 1,
  "keyword": "new_key",
  "var_type": 1,
  "content": "{\"theme\":\"light\"}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 变量实例ID |
| `keyword` | string | 否 | 变量键名(可选) |
| `var_type` | int32 | 否 | 变量类型(可选) |
| `content` | string | 否 | 变量内容(可选) |

**响应**: VariableInstance 对象

### 变量实例列表

```http
GET /v1/variable-instance/list?biz_type=1&biz_id=1&version=&channel_id=&channel_uid=&page=1&page_size=20&filter=
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `biz_type` | int32 | 否 | 业务类型过滤 |
| `biz_id` | string | 否 | 业务ID过滤 |
| `version` | string | 否 | 版本过滤 |
| `channel_id` | int64 | 否 | 渠道ID过滤 |
| `channel_uid` | string | 否 | 渠道用户ID过滤 |
| `page` | int32 | 否 | 页码,默认 1 |
| `page_size` | int32 | 否 | 每页数量,默认 20 |
| `filter` | string | 否 | 过滤条件 |

**响应**:

```json
{
  "items": [VariableInstance...],
  "total": 100
}
```

### 删除变量实例

```http
POST /v1/variable-instance/delete
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 变量实例ID |

**响应**: VariableInstance 对象

## 变量元数据

### 创建变量元数据

```http
POST /v1/variables-meta/create
Content-Type: application/json

{
  "biz_type": 1,
  "biz_id": "1",
  "version": "1.0.0",
  "creator_id": 1,
  "variable_list": "[{\"key\":\"theme\",\"type\":\"string\",\"default\":\"light\"}]"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `biz_type` | int32 | 是 | 业务类型:1=agent 2=app |
| `biz_id` | string | 是 | 业务ID |
| `version` | string | 否 | 版本号 |
| `creator_id` | int64 | 否 | 创建者ID |
| `variable_list` | string | 否 | 变量列表定义(JSON) |

**响应**: VariablesMeta 对象

### 获取变量元数据详情

```http
GET /v1/variables-meta/detail?id={id}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 元数据ID |

**响应**: VariablesMeta 对象

### 更新变量元数据

```http
POST /v1/variables-meta/update
Content-Type: application/json

{
  "id": 1,
  "version": "1.0.1",
  "variable_list": "[{\"key\":\"theme\",\"type\":\"string\",\"default\":\"dark\"}]"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 元数据ID |
| `version` | string | 否 | 版本号(可选) |
| `variable_list` | string | 否 | 变量列表定义(可选) |

**响应**: VariablesMeta 对象

### 变量元数据列表

```http
GET /v1/variables-meta/list?biz_type=1&biz_id=1&version=&page=1&page_size=20&filter=
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `biz_type` | int32 | 否 | 业务类型过滤 |
| `biz_id` | string | 否 | 业务ID过滤 |
| `version` | string | 否 | 版本过滤 |
| `page` | int32 | 否 | 页码,默认 1 |
| `page_size` | int32 | 否 | 每页数量,默认 20 |
| `filter` | string | 否 | 过滤条件 |

**响应**:

```json
{
  "items": [VariablesMeta...],
  "total": 50
}
```

### 删除变量元数据

```http
POST /v1/variables-meta/delete
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 元数据ID |

**响应**: VariablesMeta 对象

## 数据模型

### VariableInstance

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 变量实例ID |
| `tenant_id` | int64 | 租户ID |
| `biz_type` | int32 | 业务类型:1=agent 2=app |
| `biz_id` | string | 业务ID(字符串) |
| `version` | string | 版本号,空表示草稿 |
| `keyword` | string | 变量键名 |
| `var_type` | int32 | 变量类型:1=KV 2=list |
| `content` | string | 变量内容 |
| `channel_id` | int64 | 渠道ID |
| `channel_uid` | string | 渠道用户ID |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

### VariablesMeta

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 元数据ID |
| `tenant_id` | int64 | 租户ID |
| `biz_type` | int32 | 业务类型:1=agent 2=app |
| `biz_id` | string | 业务ID(字符串) |
| `version` | string | 版本号 |
| `creator_id` | int64 | 创建者ID |
| `variable_list` | string | 变量列表定义(JSON) |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

## 变量类型

### VarType 枚举

| 值 | 说明 |
|----|------|
| `1` | KV - 键值对类型 |
| `2` | List - 列表类型 |

### BizType 枚举

| 值 | 说明 |
|----|------|
| `1` | Agent |
| `2` | App |

## 使用场景

### 用户偏好存储

```javascript
// 存储用户主题偏好
await fetch('/v1/variable-instance/create', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    biz_type: 1,
    biz_id: "1",
    keyword: "user_theme",
    var_type: 1,
    content: JSON.stringify({ theme: "dark", language: "zh" }),
    channel_uid: "user_123"
  })
});
```

### 对话历史记录

```javascript
// 记录对话历史
await fetch('/v1/variable-instance/create', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    biz_type: 1,
    biz_id: "1",
    version: "1.0.0",
    keyword: "conversation_history",
    var_type: 2,
    content: JSON.stringify(["msg1", "msg2", "msg3"]),
    channel_id: 10000010,
    channel_uid: "user_456"
  })
});
```

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `VARIABLE_INSTANCE_NOT_FOUND` | 404 | 变量实例不存在 |
| `VARIABLE_INSTANCE_ALREADY_EXISTS` | 409 | 变量实例已存在 |
| `VARIABLES_META_NOT_FOUND` | 404 | 变量元数据不存在 |
| `INVALID_VARIABLE_TYPE` | 400 | 无效的变量类型 |
| `INVALID_BIZ_TYPE` | 400 | 无效的业务类型 |
| `VARIABLE_LIST_TOO_LARGE` | 413 | 变量列表过大 |

---

**相关文档**:
- [Agent API](./agent.md)
- [App API](./app.md)

---

**更新时间**: 2026-06-09
