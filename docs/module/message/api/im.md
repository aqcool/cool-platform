# 即时通讯 API

即时通讯（IM）相关接口，支持单聊、群聊、消息管理、在线状态等功能。

## 概述

即时通讯服务提供以下功能：
- 会话管理（创建、获取、加入、离开）
- 消息管理（发送、撤回、编辑、搜索）
- 已读管理（标记已读、已读回执）
- 在线状态（用户在线状态、输入状态）
- 文件传输（上传、下载）
- 消息固定

## 会话类型

| 类型值 | 说明 |
|--------|------|
| `1` | 单聊 |
| `2` | 群聊 |
| `3` | 广播 |

## 消息类型

| 类型值 | 说明 |
|--------|------|
| `1` | 文本 |
| `2` | 图片 |
| `3` | 文件 |
| `4` | 音频 |
| `5` | 视频 |
| `6` | 位置 |
| `7` | 系统 |

## 在线状态

| 状态值 | 说明 |
|--------|------|
| `online` | 在线 |
| `offline` | 离线 |
| `away` | 离开 |
| `busy` | 忙碌 |

## 接口列表

### 会话管理

#### 创建会话

```http
POST /v1/conversation/create
Content-Type: application/json

{
  "type": 2,
  "name": "项目讨论组",
  "avatar": "https://example.com/group-avatar.png",
  "participant_ids": [123, 456, 789]
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `type` | int32 | 是 | 会话类型：`1`单聊、`2`群聊、`3`广播 |
| `name` | string | 否 | 会话名称（群聊必填） |
| `avatar` | string | 否 | 会话头像 URL |
| `participant_ids` | int64[] | 是 | 参与者用户 ID 列表 |

**响应**：Conversation 对象

```json
{
  "id": 1,
  "tenant_id": 1,
  "type": 2,
  "name": "项目讨论组",
  "avatar": "https://example.com/group-avatar.png",
  "owner_id": 123,
  "last_message_id": 0,
  "last_message_at": null,
  "unread_count": 0,
  "status": 1,
  "created_at": "2026-06-09T10:00:00Z",
  "updated_at": "2026-06-09T10:00:00Z",
  "participant_ids": [123, 456, 789]
}
```

#### 获取会话

```http
GET /v1/conversation/detail?id=1
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 会话 ID |

**响应**：Conversation 对象

#### 获取会话列表

```http
GET /v1/conversation/list?page=1&page_size=20&filter=type=2&order_by=last_message_at+desc
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `page` | int32 | 否 | 页码，默认 1 |
| `page_size` | int32 | 否 | 每页数量，默认 20 |
| `filter` | string | 否 | 过滤条件 |
| `order_by` | string | 否 | 排序字段 |

**响应**：

```json
{
  "items": [
    {
      "id": 1,
      "tenant_id": 1,
      "type": 2,
      "name": "项目讨论组",
      "avatar": "https://example.com/avatar.png",
      "owner_id": 123,
      "last_message_id": 100,
      "last_message_at": "2026-06-09T10:00:00Z",
      "unread_count": 5,
      "status": 1,
      "created_at": "2026-06-09T09:00:00Z",
      "participant_ids": [123, 456, 789]
    }
  ],
  "total": 1
}
```

#### 加入会话

```http
POST /v1/conversation/join
Content-Type: application/json

{
  "conversation_id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `conversation_id` | int64 | 是 | 会话 ID |

**响应**：Conversation 对象

#### 离开会话

```http
POST /v1/conversation/leave
Content-Type: application/json

{
  "conversation_id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `conversation_id` | int64 | 是 | 会话 ID |

**响应**：空

#### 获取固定消息

```http
GET /v1/conversation/pinned?conversation_id=1
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `conversation_id` | int64 | 是 | 会话 ID |

**响应**：ImMessage 列表

```json
{
  "items": [
    {
      "id": 100,
      "tenant_id": 1,
      "conversation_id": 1,
      "sender_id": 123,
      "type": 1,
      "content": "重要通知：项目截止日期",
      "extra": "",
      "reply_to_id": 0,
      "recalled_at": null,
      "edited_at": null,
      "status": 1,
      "created_at": "2026-06-09T10:00:00Z"
    }
  ]
}
```

### 消息管理

#### 获取历史消息

```http
GET /v1/message/list?conversation_id=1&page=1&page_size=50&ascending=false
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `conversation_id` | int64 | 是 | 会话 ID |
| `page` | int32 | 否 | 页码，默认 1 |
| `page_size` | int32 | 否 | 每页数量，默认 50 |
| `ascending` | bool | 否 | 是否升序（旧消息在前），默认 false |

**响应**：ImMessage 列表

```json
{
  "items": [
    {
      "id": 100,
      "tenant_id": 1,
      "conversation_id": 1,
      "sender_id": 123,
      "type": 1,
      "content": "大家好！",
      "extra": "",
      "reply_to_id": 0,
      "recalled_at": null,
      "edited_at": null,
      "status": 1,
      "created_at": "2026-06-09T10:00:00Z"
    }
  ],
  "total": 100
}
```

#### 撤回消息

```http
POST /v1/message/recall
Content-Type: application/json

{
  "message_id": 100
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `message_id` | int64 | 是 | 消息 ID |

**响应**：ImMessage 对象（`recalled_at` 字段已更新）

#### 编辑消息

```http
POST /v1/message/edit
Content-Type: application/json

{
  "message_id": 100,
  "content": "编辑后的内容"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `message_id` | int64 | 是 | 消息 ID |
| `content` | string | 是 | 新内容 |

**响应**：ImMessage 对象（`edited_at` 字段已更新）

#### 固定/取消固定消息

```http
POST /v1/message/pin
Content-Type: application/json

{
  "message_id": 100,
  "pin": true
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `message_id` | int64 | 是 | 消息 ID |
| `pin` | bool | 是 | true 固定，false 取消固定 |

**响应**：ImMessage 对象

#### 搜索消息

```http
GET /v1/message/search?query=关键词&conversation_id=1&sender_id=123&page=1&page_size=20
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `query` | string | 是 | 搜索关键词 |
| `conversation_id` | int64 | 否 | 限定会话 ID |
| `sender_id` | int64 | 否 | 限定发送者 ID |
| `message_type` | int32 | 否 | 限定消息类型 |
| `start_time` | timestamp | 否 | 开始时间 |
| `end_time` | timestamp | 否 | 结束时间 |
| `page` | int32 | 否 | 页码 |
| `page_size` | int32 | 否 | 每页数量 |

**响应**：ImMessage 列表

### 已读管理

#### 标记消息已读

```http
POST /v1/conversation/mark-read
Content-Type: application/json

{
  "conversation_id": 1,
  "last_message_id": 100
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `conversation_id` | int64 | 是 | 会话 ID |
| `last_message_id` | int64 | 是 | 最后阅读的消息 ID |

**响应**：空

#### 获取消息已读状态

```http
GET /v1/message/read-status?message_id=100
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `message_id` | int64 | 是 | 消息 ID |

**响应**：

```json
{
  "message_id": 100,
  "total_recipients": 5,
  "read_count": 3,
  "read_by_user_ids": [123, 456, 789],
  "unread_by_user_ids": [101, 102]
}
```

### 在线状态

#### 获取会话在线状态

```http
GET /v1/conversation/presence?conversation_id=1
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `conversation_id` | int64 | 是 | 会话 ID |

**响应**：

```json
{
  "items": [
    {
      "user_id": "123",
      "channel": "web",
      "joined_at": "2026-06-09T10:00:00Z"
    }
  ]
}
```

#### 获取用户在线状态

```http
GET /v1/user/presence?user_id=123
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `user_id` | int64 | 是 | 用户 ID |

**响应**：

```json
{
  "presence": {
    "user_id": 123,
    "status": "online",
    "last_seen": "2026-06-09T10:00:00Z",
    "device": "web"
  }
}
```

### 文件传输

#### 创建文件上传

```http
POST /v1/im-file/upload
Content-Type: application/json

{
  "filename": "document.pdf",
  "content_type": "application/pdf",
  "size": 1024000,
  "conversation_id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `filename` | string | 是 | 文件名 |
| `content_type` | string | 是 | MIME 类型 |
| `size` | int64 | 是 | 文件大小（字节） |
| `conversation_id` | int64 | 是 | 会话 ID |

**响应**：

```json
{
  "upload_url": "https://storage.example.com/upload/xxx",
  "file_id": "file_123",
  "expires_at": 1717920000
}
```

#### 获取文件信息

```http
GET /v1/im-file/detail?file_id=file_123
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `file_id` | string | 是 | 文件 ID |

**响应**：FileInfo 对象

```json
{
  "file_id": "file_123",
  "filename": "document.pdf",
  "content_type": "application/pdf",
  "size": 1024000,
  "url": "https://storage.example.com/file_123",
  "uploader_id": 123,
  "conversation_id": 1,
  "uploaded_at": "2026-06-09T10:00:00Z"
}
```

#### 删除文件

```http
POST /v1/im-file/delete
Content-Type: application/json

{
  "file_id": "file_123"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `file_id` | string | 是 | 文件 ID |

**响应**：空

### Token 管理

#### 生成 IM Token

```http
POST /v1/im/token
Content-Type: application/json

{
  "user_id": 123
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `user_id` | int64 | 否 | 用户 ID（系统内部调用时使用） |

**响应**：

```json
{
  "token": "REPLACE_ME",
  "expires_at": 1717920000
}
```

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `CONVERSATION_NOT_FOUND` | 404 | 会话不存在 |
| `MESSAGE_NOT_FOUND` | 404 | 消息不存在 |
| `NOT_CONVERSATION_MEMBER` | 403 | 不是会话成员 |
| `MESSAGE_RECALL_EXPIRED` | 400 | 消息撤回超时 |
| `CANNOT_EDIT_OTHERS_MESSAGE` | 403 | 不能编辑他人消息 |
| `FILE_TOO_LARGE` | 400 | 文件大小超过限制 |

## 使用示例

### 创建群聊

```bash
curl -X POST http://localhost:8000/v1/conversation/create \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{
    "type": 2,
    "name": "项目讨论组",
    "participant_ids": [123, 456, 789]
  }'
```

### 获取会话历史消息

```bash
curl -X GET "http://localhost:8000/v1/message/list?conversation_id=1&page_size=50" \
  -H "Authorization: Bearer {token}"
```

### 撤回消息

```bash
curl -X POST http://localhost:8000/v1/message/recall \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{
    "message_id": 100
  }'
```

---

**相关文档**：
- [站内信 API](./notification.md)
- [存储 API](../../storage/api/storage.md)

---

**更新时间**: 2026-06-09
