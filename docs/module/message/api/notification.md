# 站内信 API

站内信（通知）相关接口，支持系统通知、用户消息、告警等消息类型。

## 概述

站内信服务提供以下功能：
- 创建通知（单发）
- 广播通知（批量发送）
- 管理通知（列表、详情、删除）
- 已读管理（标记已读、全部已读、未读计数）

## 通知类型

| 类型值 | 说明 |
|--------|------|
| `1` | 系统通知 |
| `2` | 用户消息 |
| `3` | 告警 |

## 优先级

| 优先级值 | 说明 |
|----------|------|
| `1` | 普通 |
| `2` | 重要 |
| `3` | 紧急 |

## 接口列表

### 创建通知

创建单条通知。

```http
POST /v1/notification/create
Content-Type: application/json

{
  "receiver_id": 123,
  "sender_id": 1,
  "type": 1,
  "title": "系统维护通知",
  "content": "系统将于今晚 22:00 进行维护",
  "data": "{\"link\":\"/maintenance\"}",
  "priority": 2
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `receiver_id` | int64 | 是 | 接收者用户 ID |
| `sender_id` | int64 | 否 | 发送者用户 ID（系统通知可为空） |
| `type` | int32 | 是 | 通知类型：`1`系统、`2`用户、`3`告警 |
| `title` | string | 是 | 通知标题 |
| `content` | string | 是 | 通知内容 |
| `data` | string | 否 | 扩展数据（JSON 格式） |
| `priority` | int32 | 否 | 优先级：`1`普通、`2`重要、`3`紧急 |

**响应**：Notification 对象

```json
{
  "id": 1,
  "tenant_id": 1,
  "receiver_id": 123,
  "sender_id": 1,
  "type": 1,
  "title": "系统维护通知",
  "content": "系统将于今晚 22:00 进行维护",
  "data": "{\"link\":\"/maintenance\"}",
  "priority": 2,
  "read_at": null,
  "status": 1,
  "created_at": "2026-06-09T10:00:00Z",
  "updated_at": "2026-06-09T10:00:00Z"
}
```

### 广播通知

批量发送通知给多个用户。

```http
POST /v1/notification/broadcast
Content-Type: application/json

{
  "receiver_ids": [123, 456, 789],
  "type": 1,
  "title": "重要通知",
  "content": "请尽快更新您的密码",
  "data": "{\"action\":\"update_password\"}",
  "priority": 2
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `receiver_ids` | int64[] | 是 | 接收者用户 ID 列表 |
| `type` | int32 | 是 | 通知类型 |
| `title` | string | 是 | 通知标题 |
| `content` | string | 是 | 通知内容 |
| `data` | string | 否 | 扩展数据（JSON 格式） |
| `priority` | int32 | 否 | 优先级 |

**响应**：Notification 列表

```json
{
  "items": [
    {
      "id": 1,
      "tenant_id": 1,
      "receiver_id": 123,
      "sender_id": 1,
      "type": 1,
      "title": "重要通知",
      "content": "请尽快更新您的密码",
      "priority": 2,
      "status": 1,
      "created_at": "2026-06-09T10:00:00Z"
    }
  ],
  "total": 3
}
```

### 获取通知详情

```http
GET /v1/notification/detail?id=1
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 通知 ID |

**响应**：Notification 对象

### 列出通知

获取当前用户的通知列表。

```http
GET /v1/notification/list?page=1&page_size=20&filter=type=1&order_by=created_at+desc
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `page` | int32 | 否 | 页码，默认 1 |
| `page_size` | int32 | 否 | 每页数量，默认 20 |
| `filter` | string | 否 | 过滤条件，支持：`type`、`status`、`priority`、`created_at` |
| `order_by` | string | 否 | 排序字段 |

**响应**：

```json
{
  "items": [
    {
      "id": 1,
      "tenant_id": 1,
      "receiver_id": 123,
      "sender_id": 1,
      "type": 1,
      "title": "系统维护通知",
      "content": "系统将于今晚 22:00 进行维护",
      "priority": 2,
      "read_at": null,
      "status": 1,
      "created_at": "2026-06-09T10:00:00Z"
    }
  ],
  "total": 1
}
```

### 标记已读

标记单条通知为已读。

```http
POST /v1/notification/mark-read
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 通知 ID |

**响应**：Notification 对象（`read_at` 字段已更新）

### 全部标记已读

标记所有通知为已读。

```http
POST /v1/notification/mark-all-read
Content-Type: application/json

{
  "type": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `type` | int32 | 否 | 按类型过滤，不传则全部标记 |

**响应**：空

### 获取未读数量

获取当前用户的未读通知数量。

```http
GET /v1/notification/unread-count?type=1
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `type` | int32 | 否 | 按类型统计 |

**响应**：

```json
{
  "count": 10,
  "count_by_type": {
    "1": 5,
    "2": 3,
    "3": 2
  }
}
```

### 删除通知

```http
POST /v1/notification/delete
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 通知 ID |

**响应**：空

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `NOTIFICATION_NOT_FOUND` | 404 | 通知不存在 |
| `INVALID_RECEIVER` | 400 | 接收者无效 |
| `PERMISSION_DENIED` | 403 | 无权限操作此通知 |

## 使用示例

### 发送系统通知

```bash
curl -X POST http://localhost:8000/v1/notification/create \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{
    "receiver_id": 123,
    "type": 1,
    "title": "系统维护通知",
    "content": "系统将于今晚 22:00 进行维护",
    "priority": 2
  }'
```

### 获取未读通知数

```bash
curl -X GET http://localhost:8000/v1/notification/unread-count \
  -H "Authorization: Bearer {token}"
```

### 标记所有通知已读

```bash
curl -X POST http://localhost:8000/v1/notification/mark-all-read \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{}'
```

---

**相关文档**：
- [即时通讯 API](./im.md)
- [邮件 API](./email.md)

---

**更新时间**: 2026-06-09
