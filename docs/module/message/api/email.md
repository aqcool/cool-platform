# 邮件 API

邮件发送相关接口，支持普通邮件、模板邮件、批量发送等功能。

## 概述

邮件服务提供以下功能：
- 发送普通邮件（支持 HTML 和纯文本）
- 发送模板邮件（基于预定义模板）
- 批量发送邮件
- 查询邮件发送状态
- 分页查询全渠道发送日志（`GET /v1/send-log/list`，支持按 `channel`、`status`、`receiver` 筛选）

### 通道支持状态

| 通道 | 状态 | 说明 |
|------|------|------|
| SMTP (`smtp`) | 生产可用（默认） | 标准 SMTP / TLS 邮件发送 |
| SendGrid (`sendgrid`) | 可用 | 基于 SendGrid v3 HTTP API（Bearer Token） |
| 阿里云 DirectMail (`aliyun`) | 待实现 | 尚未实现请求签名，调用显式返回 `ErrAliyunProviderNotImplemented`，详见 [todo.md](../todo.md) |

## 接口列表

### 发送邮件

发送普通邮件，支持 HTML 格式和附件。

```http
POST /v1/email/send
Content-Type: application/json

{
  "to": ["user@example.com"],
  "subject": "邮件主题",
  "content": "<h1>邮件内容</h1>",
  "is_html": true,
  "attachments": [
    {
      "name": "file.pdf",
      "content_type": "application/pdf",
      "data": "base64_encoded_content",
      "file_id": 123
    }
  ]
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `to` | string[] | 是 | 收件人邮箱地址列表 |
| `subject` | string | 是 | 邮件主题 |
| `content` | string | 是 | 邮件内容 |
| `is_html` | bool | 否 | 是否为 HTML 格式，默认 false |
| `attachments` | Attachment[] | 否 | 附件列表 |

**Attachment 对象**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | 是 | 附件名称 |
| `content_type` | string | 是 | MIME 类型 |
| `data` | bytes | 否 | 附件数据（Base64 编码） |
| `file_id` | int64 | 否 | Storage 服务文件引用 ID |

**响应**：

```json
{
  "id": 1,
  "tenant_id": 1,
  "channel": 2,
  "template_id": 0,
  "template_code": "",
  "receiver": "user@example.com",
  "subject": "邮件主题",
  "content": "<h1>邮件内容</h1>",
  "variables": "",
  "provider": "smtp",
  "provider_message_id": "",
  "status": 1,
  "error_message": "",
  "retry_count": 0,
  "sent_at": null,
  "delivered_at": null,
  "created_at": "2026-06-09T10:00:00Z",
  "updated_at": "2026-06-09T10:00:00Z"
}
```

**SendLog 状态说明**：

| 状态值 | 说明 |
|--------|------|
| `1` | 待发送 |
| `2` | 发送中 |
| `3` | 发送成功 |
| `4` | 发送失败 |

### 发送模板邮件

使用预定义的邮件模板发送邮件。

```http
POST /v1/email/send-template
Content-Type: application/json

{
  "to": ["user@example.com"],
  "template_code": "welcome_email",
  "variables": {
    "username": "张三",
    "activation_link": "https://example.com/activate?token=xxx"
  }
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `to` | string[] | 是 | 收件人邮箱地址列表 |
| `template_code` | string | 是 | 模板编码 |
| `variables` | map<string, string> | 否 | 模板变量键值对 |

**响应**：SendLog 对象（同上）

### 批量发送邮件

批量发送多封邮件。

```http
POST /v1/email/send-batch
Content-Type: application/json

{
  "emails": [
    {
      "to": ["user1@example.com"],
      "subject": "主题1",
      "content": "内容1",
      "is_html": false
    },
    {
      "to": ["user2@example.com"],
      "subject": "主题2",
      "content": "内容2",
      "is_html": true
    }
  ]
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `emails` | SendEmailRequest[] | 是 | 邮件请求列表 |

**响应**：

```json
{
  "send_logs": [
    {
      "id": 1,
      "tenant_id": 1,
      "channel": 2,
      "receiver": "user1@example.com",
      "subject": "主题1",
      "status": 1,
      "created_at": "2026-06-09T10:00:00Z"
    },
    {
      "id": 2,
      "tenant_id": 1,
      "channel": 2,
      "receiver": "user2@example.com",
      "subject": "主题2",
      "status": 1,
      "created_at": "2026-06-09T10:00:00Z"
    }
  ],
  "total": 2
}
```

### 获取邮件状态

查询邮件发送状态。

```http
GET /v1/email/detail?id=1
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 发送记录 ID |

**响应**：SendLog 对象

```json
{
  "id": 1,
  "tenant_id": 1,
  "channel": 2,
  "template_id": 0,
  "template_code": "",
  "receiver": "user@example.com",
  "subject": "邮件主题",
  "content": "邮件内容",
  "variables": "",
  "provider": "smtp",
  "provider_message_id": "msg_xxx",
  "status": 3,
  "error_message": "",
  "retry_count": 0,
  "sent_at": "2026-06-09T10:00:01Z",
  "delivered_at": "2026-06-09T10:00:02Z",
  "created_at": "2026-06-09T10:00:00Z",
  "updated_at": "2026-06-09T10:00:02Z"
}
```

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `EMAIL_SEND_FAILED` | 500 | 邮件发送失败 |
| `TEMPLATE_NOT_FOUND` | 404 | 模板不存在 |
| `INVALID_EMAIL_ADDRESS` | 400 | 邮箱地址格式错误 |
| `ATTACHMENT_TOO_LARGE` | 400 | 附件大小超过限制 |

## 使用示例

### 发送 HTML 邮件

```bash
curl -X POST http://localhost:8000/v1/email/send \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{
    "to": ["user@example.com"],
    "subject": "欢迎注册",
    "content": "<h1>欢迎！</h1><p>感谢您的注册。</p>",
    "is_html": true
  }'
```

### 发送带附件的邮件

```bash
curl -X POST http://localhost:8000/v1/email/send \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{
    "to": ["user@example.com"],
    "subject": "附件邮件",
    "content": "请查看附件",
    "attachments": [
      {
        "name": "document.pdf",
        "content_type": "application/pdf",
        "file_id": 123
      }
    ]
  }'
```

### 发送模板邮件

```bash
curl -X POST http://localhost:8000/v1/email/send-template \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{
    "to": ["user@example.com"],
    "template_code": "password_reset",
    "variables": {
      "username": "张三",
      "reset_link": "https://example.com/reset?token=xxx"
    }
  }'
```

---

**相关文档**：
- [消息模板 API](./template.md)
- [短信 API](./sms.md)

---

**更新时间**: 2026-11-27
