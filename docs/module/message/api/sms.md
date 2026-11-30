# 短信 API

短信发送相关接口，支持普通短信、模板短信、验证码发送等功能。

## 概述

短信服务提供以下功能：
- 发送普通短信
- 发送模板短信
- 发送验证码
- 验证验证码
- 查询短信发送状态

### 通道支持状态

| 通道 | 状态 | 说明 |
|------|------|------|
| 阿里云 SMS (`aliyun`) | 生产可用 | 基于官方 SDK（`dysmsapi-20170525/v3`），仅支持模板短信（`SendTemplate`），不支持无模板直发文本 |
| 华为云 SMS (`huawei`) | 可用 | 通过 HTTP API + `SDK-HMAC-SHA256` 签名发送 |
| 腾讯云 SMS (`tencent`) | 待实现 | 尚未实现 `TC3-HMAC-SHA256` 请求签名，调用显式返回 `ErrTencentProviderNotImplemented`，详见 [todo.md](../todo.md) |

## 接口列表

### 发送短信

发送普通短信内容。

```http
POST /v1/sms/send
Content-Type: application/json

{
  "phones": ["13800138000"],
  "content": "您的验证码是 123456",
  "sign_name": "CoolPlatform"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `phones` | string[] | 是 | 手机号列表 |
| `content` | string | 是 | 短信内容 |
| `sign_name` | string | 否 | 短信签名 |

**响应**：SendLog 对象

```json
{
  "id": 1,
  "tenant_id": 1,
  "channel": 3,
  "template_id": 0,
  "template_code": "",
  "receiver": "13800138000",
  "subject": "",
  "content": "您的验证码是 123456",
  "variables": "",
  "provider": "aliyun",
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

### 发送模板短信

使用预定义的短信模板发送短信。

```http
POST /v1/sms/send-template
Content-Type: application/json

{
  "phones": ["13800138000"],
  "template_code": "SMS_12345678",
  "template_params": {
    "code": "123456",
    "product": "CoolPlatform"
  },
  "sign_name": "CoolPlatform"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `phones` | string[] | 是 | 手机号列表 |
| `template_code` | string | 是 | 短信模板编码 |
| `template_params` | map<string, string> | 否 | 模板参数 |
| `sign_name` | string | 否 | 短信签名 |

**响应**：SendLog 对象

### 发送验证码

发送验证码到指定手机号或邮箱。

```http
POST /v1/sms/send-verification-code
Content-Type: application/json

{
  "target": "13800138000",
  "purpose": "login",
  "channel": 2
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `target` | string | 是 | 手机号或邮箱 |
| `purpose` | string | 是 | 用途：`register`、`login`、`reset_password` |
| `channel` | int32 | 否 | 渠道：`1`邮件、`2`短信（默认） |

**响应**：

```json
{
  "success": true,
  "message": "验证码已发送",
  "expires_in": 300
}
```

### 验证验证码

验证用户输入的验证码。

```http
POST /v1/sms/verify-code
Content-Type: application/json

{
  "target": "13800138000",
  "code": "123456",
  "purpose": "login"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `target` | string | 是 | 手机号或邮箱 |
| `code` | string | 是 | 验证码 |
| `purpose` | string | 是 | 用途：`register`、`login`、`reset_password` |

**响应**：

```json
{
  "valid": true,
  "message": "验证成功"
}
```

### 获取短信状态

查询短信发送状态。

```http
GET /v1/sms/detail?id=1
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 发送记录 ID |

**响应**：SendLog 对象

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `SMS_SEND_FAILED` | 500 | 短信发送失败 |
| `TEMPLATE_NOT_FOUND` | 404 | 模板不存在 |
| `INVALID_PHONE_NUMBER` | 400 | 手机号格式错误 |
| `VERIFICATION_CODE_EXPIRED` | 400 | 验证码已过期 |
| `VERIFICATION_CODE_INVALID` | 400 | 验证码错误 |
| `RATE_LIMIT_EXCEEDED` | 429 | 发送频率超限 |

## 使用示例

### 发送登录验证码

```bash
curl -X POST http://localhost:8000/v1/sms/send-verification-code \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{
    "target": "13800138000",
    "purpose": "login",
    "channel": 2
  }'
```

### 验证登录验证码

```bash
curl -X POST http://localhost:8000/v1/sms/verify-code \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{
    "target": "13800138000",
    "code": "123456",
    "purpose": "login"
  }'
```

### 发送模板短信

```bash
curl -X POST http://localhost:8000/v1/sms/send-template \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{
    "phones": ["13800138000"],
    "template_code": "SMS_12345678",
    "template_params": {
      "code": "654321",
      "product": "CoolPlatform"
    },
    "sign_name": "CoolPlatform"
  }'
```

---

**相关文档**：
- [邮件 API](./email.md)
- [消息模板 API](./template.md)

---

**更新时间**: 2026-11-27
