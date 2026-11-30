# 消息模板 API

消息模板管理相关接口，支持邮件、短信、站内信等多渠道的模板管理。

## 概述

消息模板服务提供以下功能：
- 模板 CRUD 管理（创建、查询、更新、删除）
- 多渠道模板支持（站内信、邮件、短信）
- 模板预览
- 内置模板管理

## 渠道类型

| 渠道值 | 说明 |
|--------|------|
| `1` | 站内信 |
| `2` | 邮件 |
| `3` | 短信 |

## 模板状态

| 状态值 | 说明 |
|--------|------|
| `1` | 启用 |
| `2` | 禁用 |

## 接口列表

### 创建模板

```http
POST /v1/template/create
Content-Type: application/json

{
  "code": "welcome_email",
  "name": "欢迎邮件",
  "channel": 2,
  "subject": "欢迎加入 CoolPlatform",
  "content": "<h1>您好，{{username}}！</h1><p>欢迎加入 CoolPlatform。</p>",
  "variables": "[{\"name\":\"username\",\"type\":\"string\",\"required\":true}]",
  "description": "用户注册成功后发送的欢迎邮件"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `code` | string | 是 | 模板编码（唯一标识） |
| `name` | string | 是 | 模板名称 |
| `channel` | int32 | 是 | 渠道类型：`1`站内信、`2`邮件、`3`短信 |
| `subject` | string | 否 | 主题（邮件必填） |
| `content` | string | 是 | 模板内容 |
| `variables` | string | 否 | 变量定义（JSON 格式） |
| `description` | string | 否 | 模板描述 |

**响应**：Template 对象

```json
{
  "id": 1,
  "tenant_id": 1,
  "code": "welcome_email",
  "name": "欢迎邮件",
  "channel": 2,
  "subject": "欢迎加入 CoolPlatform",
  "content": "<h1>您好，{{username}}！</h1>...",
  "variables": "[{\"name\":\"username\",\"type\":\"string\",\"required\":true}]",
  "description": "用户注册成功后发送的欢迎邮件",
  "is_builtin": false,
  "status": 1,
  "created_at": "2026-06-09T10:00:00Z",
  "updated_at": "2026-06-09T10:00:00Z"
}
```

### 更新模板

```http
POST /v1/template/update
Content-Type: application/json

{
  "template": {
    "id": 1,
    "code": "welcome_email",
    "name": "欢迎邮件（更新）",
    "channel": 2,
    "subject": "欢迎加入 CoolPlatform",
    "content": "<h1>您好，{{username}}！</h1>...",
    "status": 1
  }
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `template` | Template | 是 | 模板对象（必须包含 id） |

**响应**：Template 对象

### 获取模板

```http
GET /v1/template/detail?id=1
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 模板 ID |

**响应**：Template 对象

### 根据编码获取模板

```http
GET /v1/template/by-code?code=welcome_email
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `code` | string | 是 | 模板编码 |

**响应**：Template 对象

### 列出模板

```http
GET /v1/template/list?page=1&page_size=20&filter=channel=2&order_by=created_at+desc
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `page` | int32 | 否 | 页码，默认 1 |
| `page_size` | int32 | 否 | 每页数量，默认 20 |
| `filter` | string | 否 | 过滤条件，支持：`channel`、`status`、`is_builtin` |
| `order_by` | string | 否 | 排序字段 |

**响应**：

```json
{
  "items": [
    {
      "id": 1,
      "tenant_id": 1,
      "code": "welcome_email",
      "name": "欢迎邮件",
      "channel": 2,
      "subject": "欢迎加入 CoolPlatform",
      "content": "<h1>您好，{{username}}！</h1>...",
      "is_builtin": false,
      "status": 1,
      "created_at": "2026-06-09T10:00:00Z"
    }
  ],
  "total": 1
}
```

### 删除模板

```http
POST /v1/template/delete
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 模板 ID |

**响应**：空

### 预览模板

渲染模板内容，预览最终效果。

```http
POST /v1/template/preview
Content-Type: application/json

{
  "code": "welcome_email",
  "variables": {
    "username": "张三"
  }
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `code` | string | 是 | 模板编码 |
| `variables` | map<string, string> | 否 | 模板变量值 |

**响应**：

```json
{
  "rendered_content": "<h1>您好，张三！</h1><p>欢迎加入 CoolPlatform。</p>",
  "subject": "欢迎加入 CoolPlatform"
}
```

## 变量定义格式

模板变量使用 JSON 数组定义，支持以下字段：

```json
[
  {
    "name": "username",
    "type": "string",
    "required": true,
    "description": "用户名"
  },
  {
    "name": "activation_link",
    "type": "string",
    "required": true,
    "description": "激活链接"
  },
  {
    "name": "expire_hours",
    "type": "number",
    "required": false,
    "default": 24,
    "description": "过期小时数"
  }
]
```

**变量类型**：

| 类型 | 说明 |
|------|------|
| `string` | 字符串 |
| `number` | 数字 |
| `boolean` | 布尔值 |
| `date` | 日期 |
| `datetime` | 日期时间 |

## 模板语法

模板内容使用双大括号 `{{}}` 作为变量占位符：

```html
<h1>您好，{{username}}！</h1>
<p>请点击以下链接激活您的账户：</p>
<a href="{{activation_link}}">{{activation_link}}</a>
<p>链接将在 {{expire_hours}} 小时后过期。</p>
```

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `TEMPLATE_NOT_FOUND` | 404 | 模板不存在 |
| `TEMPLATE_CODE_EXISTS` | 409 | 模板编码已存在 |
| `TEMPLATE_IS_BUILTIN` | 403 | 内置模板不可修改 |
| `INVALID_TEMPLATE_SYNTAX` | 400 | 模板语法错误 |
| `VARIABLE_MISSING` | 400 | 缺少必需变量 |

## 内置模板

系统预定义的内置模板，租户不可修改：

| 模板编码 | 渠道 | 用途 |
|----------|------|------|
| `welcome_email` | 邮件 | 欢迎邮件 |
| `password_reset` | 邮件 | 密码重置 |
| `verification_code_sms` | 短信 | 验证码短信 |
| `system_notification` | 站内信 | 系统通知 |

## 使用示例

### 创建邮件模板

```bash
curl -X POST http://localhost:8000/v1/template/create \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{
    "code": "password_reset",
    "name": "密码重置邮件",
    "channel": 2,
    "subject": "密码重置请求",
    "content": "<h1>您好，{{username}}！</h1><p>请点击以下链接重置密码：</p><a href=\"{{reset_link}}\"\>{{reset_link}}</a>",
    "variables": "[{\"name\":\"username\",\"type\":\"string\",\"required\":true},{\"name\":\"reset_link\",\"type\":\"string\",\"required\":true}]",
    "description": "用户请求重置密码时发送"
  }'
```

### 预览模板

```bash
curl -X POST http://localhost:8000/v1/template/preview \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{
    "code": "password_reset",
    "variables": {
      "username": "张三",
      "reset_link": "https://example.com/reset?token=xxx"
    }
  }'
```

### 获取所有邮件模板

```bash
curl -X GET "http://localhost:8000/v1/template/list?filter=channel=2" \
  -H "Authorization: Bearer {token}"
```

---

**相关文档**：
- [邮件 API](./email.md)
- [短信 API](./sms.md)
- [站内信 API](./notification.md)

---

**更新时间**: 2026-06-09
