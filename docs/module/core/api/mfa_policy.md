# MFA 策略管理 API

## 概述

MFA（多因素认证）策略管理服务提供灵活的 MFA 策略配置功能。支持基于用户、角色、IP、地理位置、设备、风险评分等多种条件的 MFA 触发策略。

## 接口列表

### 创建策略

```http
POST /v1/mfa-policy/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "tenant_id": 1,
  "name": "高风险操作策略",
  "description": "敏感操作需要 MFA 验证",
  "policy_type": "tenant",
  "target_roles": ["admin", "finance"],
  "mfa_methods": ["totp", "sms"],
  "trigger_new_device": true,
  "trigger_new_ip": true,
  "trigger_sensitive_action": true,
  "sensitive_actions": ["transfer", "delete_account"],
  "session_timeout_minutes": 30,
  "device_trust_days": 30,
  "priority": 100
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `tenant_id` | int64 | 否 | 租户 ID |
| `name` | string | 是 | 策略名称 |
| `description` | string | 否 | 策略描述 |
| `policy_type` | string | 是 | 策略类型：global/tenant/user/role |
| `target_user_id` | int64 | 否 | 目标用户 ID（user 类型必填） |
| `target_roles` | string[] | 否 | 目标角色列表（role 类型必填） |
| `mfa_methods` | string[] | 否 | 允许的 MFA 方法：totp/sms/email/webauthn |
| `trigger_new_device` | bool | 否 | 新设备触发 |
| `trigger_new_ip` | bool | 否 | 新 IP 触发 |
| `ip_whitelist` | string[] | 否 | IP 白名单 |
| `ip_blacklist` | string[] | 否 | IP 黑名单 |
| `trigger_geo_anomaly` | bool | 否 | 地理位置异常触发 |
| `allowed_countries` | string[] | 否 | 允许的国家代码 |
| `risk_score_threshold` | int32 | 否 | 风险评分阈值（0-100） |
| `trigger_sensitive_action` | bool | 否 | 敏感操作触发 |
| `sensitive_actions` | string[] | 否 | 敏感操作列表 |
| `time_window` | string | 否 | 时间窗口限制 |
| `allowed_weekdays` | int32[] | 否 | 允许的星期（1-7） |
| `session_timeout_minutes` | int32 | 否 | 会话超时时间（分钟） |
| `device_trust_days` | int32 | 否 | 设备信任天数 |
| `exempt_users` | int64[] | 否 | 豁免用户列表 |
| `exempt_roles` | string[] | 否 | 豁免角色列表 |
| `priority` | int32 | 否 | 优先级（数字越小优先级越高） |

**响应**：返回创建的 Policy 对象

---

### 更新策略

```http
POST /v1/mfa-policy/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "name": "更新后的策略名称",
  "mfa_methods": ["totp", "webauthn"],
  "trigger_sensitive_action": true,
  "status": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 策略 ID |
| `name` | string | 否 | 策略名称 |
| `description` | string | 否 | 策略描述 |
| `target_roles` | string[] | 否 | 目标角色列表 |
| `mfa_methods` | string[] | 否 | 允许的 MFA 方法 |
| `trigger_new_device` | bool | 否 | 新设备触发 |
| `trigger_new_ip` | bool | 否 | 新 IP 触发 |
| `ip_whitelist` | string[] | 否 | IP 白名单 |
| `ip_blacklist` | string[] | 否 | IP 黑名单 |
| `trigger_geo_anomaly` | bool | 否 | 地理位置异常触发 |
| `allowed_countries` | string[] | 否 | 允许的国家代码 |
| `risk_score_threshold` | int32 | 否 | 风险评分阈值 |
| `trigger_sensitive_action` | bool | 否 | 敏感操作触发 |
| `sensitive_actions` | string[] | 否 | 敏感操作列表 |
| `time_window` | string | 否 | 时间窗口限制 |
| `allowed_weekdays` | int32[] | 否 | 允许的星期 |
| `session_timeout_minutes` | int32 | 否 | 会话超时时间 |
| `device_trust_days` | int32 | 否 | 设备信任天数 |
| `exempt_users` | int64[] | 否 | 豁免用户列表 |
| `exempt_roles` | string[] | 否 | 豁免角色列表 |
| `priority` | int32 | 否 | 优先级 |
| `status` | int32 | 否 | 状态：0 禁用，1 启用 |

**响应**：返回更新后的 Policy 对象

---

### 获取策略详情

```http
GET /v1/mfa-policy/get?id=1
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 策略 ID |

**响应**：

```json
{
  "id": 1,
  "tenant_id": 1,
  "name": "高风险操作策略",
  "description": "敏感操作需要 MFA 验证",
  "policy_type": "tenant",
  "target_roles": ["admin", "finance"],
  "mfa_methods": ["totp", "sms"],
  "trigger_new_device": true,
  "trigger_new_ip": true,
  "trigger_sensitive_action": true,
  "sensitive_actions": ["transfer", "delete_account"],
  "session_timeout_minutes": 30,
  "device_trust_days": 30,
  "priority": 100,
  "status": 1,
  "created_at": "2026-06-09T10:00:00Z",
  "updated_at": "2026-06-09T10:00:00Z",
  "created_by": 1
}
```

---

### 列出策略

```http
GET /v1/mfa-policy/list?tenant_id=1&page_size=20&page_token=
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| `tenant_id` | int64 | 租户 ID（可选） |
| `page_size` | int32 | 每页数量，默认 20 |
| `page_token` | string | 分页令牌 |

**响应**：

```json
{
  "policies": [
    {
      "id": 1,
      "name": "高风险操作策略",
      "policy_type": "tenant",
      "mfa_methods": ["totp", "sms"],
      "status": 1,
      "priority": 100
    }
  ],
  "next_page_token": "",
  "total": 5
}
```

---

### 删除策略

```http
POST /v1/mfa-policy/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 策略 ID |

**响应**：空

---

### 启用策略

```http
POST /v1/mfa-policy/enable
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 策略 ID |

**响应**：返回更新后的 Policy 对象

---

### 禁用策略

```http
POST /v1/mfa-policy/disable
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 策略 ID |

**响应**：返回更新后的 Policy 对象

---

### 评估策略（内部使用）

```http
POST /v1/mfa-policy/evaluate
Content-Type: application/json

{
  "user_id": 1,
  "tenant_id": 1,
  "user_roles": ["admin"],
  "ip_address": "192.168.1.1",
  "user_agent": "Mozilla/5.0",
  "device_fingerprint": "fp_abc123",
  "is_new_device": false,
  "is_new_ip": false,
  "country_code": "CN",
  "risk_score": 10,
  "action": "login"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `user_id` | int64 | 是 | 用户 ID |
| `tenant_id` | int64 | 否 | 租户 ID |
| `user_roles` | string[] | 否 | 用户角色列表 |
| `ip_address` | string | 否 | IP 地址 |
| `user_agent` | string | 否 | User Agent |
| `device_fingerprint` | string | 否 | 设备指纹 |
| `is_new_device` | bool | 否 | 是否新设备 |
| `is_new_ip` | bool | 否 | 是否新 IP |
| `country_code` | string | 否 | 国家代码 |
| `risk_score` | int32 | 否 | 风险评分（0-100） |
| `action` | string | 否 | 操作类型 |

**响应**：

```json
{
  "require_mfa": true,
  "mfa_methods": ["totp", "sms"],
  "trigger_reason": "sensitive_action",
  "risk_level": "medium"
}
```

---

## 数据结构

### Policy

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 策略 ID |
| `tenant_id` | int64 | 租户 ID |
| `name` | string | 策略名称 |
| `description` | string | 策略描述 |
| `policy_type` | string | 策略类型：global/tenant/user/role |
| `target_user_id` | int64 | 目标用户 ID |
| `target_roles` | string[] | 目标角色列表 |
| `mfa_methods` | string[] | 允许的 MFA 方法 |
| `trigger_new_device` | bool | 新设备触发 |
| `trigger_new_ip` | bool | 新 IP 触发 |
| `ip_whitelist` | string[] | IP 白名单 |
| `ip_blacklist` | string[] | IP 黑名单 |
| `trigger_geo_anomaly` | bool | 地理位置异常触发 |
| `allowed_countries` | string[] | 允许的国家代码 |
| `risk_score_threshold` | int32 | 风险评分阈值 |
| `trigger_sensitive_action` | bool | 敏感操作触发 |
| `sensitive_actions` | string[] | 敏感操作列表 |
| `time_window` | string | 时间窗口限制 |
| `allowed_weekdays` | int32[] | 允许的星期 |
| `session_timeout_minutes` | int32 | 会话超时时间 |
| `device_trust_days` | int32 | 设备信任天数 |
| `exempt_users` | int64[] | 豁免用户列表 |
| `exempt_roles` | string[] | 豁免角色列表 |
| `priority` | int32 | 优先级 |
| `status` | int32 | 状态：0 禁用，1 启用 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |
| `created_by` | int64 | 创建者 ID |

---

## 策略类型

| 类型 | 说明 |
|------|------|
| `global` | 全局策略，适用于所有用户 |
| `tenant` | 租户级别策略 |
| `user` | 针对特定用户的策略 |
| `role` | 针对特定角色的策略 |

## MFA 方法

| 方法 | 说明 |
|------|------|
| `totp` | 基于时间的一次性密码（如 Google Authenticator） |
| `sms` | 短信验证码 |
| `email` | 邮箱验证码 |
| `webauthn` | FIDO2/WebAuthn 安全密钥 |

## 触发原因

| 原因 | 说明 |
|------|------|
| `new_device` | 新设备登录 |
| `new_ip` | 新 IP 地址 |
| `geo_anomaly` | 地理位置异常 |
| `high_risk_score` | 高风险评分 |
| `sensitive_action` | 敏感操作 |
| `time_restriction` | 时间限制 |

## 风险等级

| 等级 | 说明 |
|------|------|
| `low` | 低风险 |
| `medium` | 中风险 |
| `high` | 高风险 |

---

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `BAD_REQUEST` | 400 | 参数错误 |
| `UNAUTHORIZED` | 401 | 未认证 |
| `FORBIDDEN` | 403 | 权限不足 |
| `NOT_FOUND` | 404 | 策略不存在 |
| `INVALID_POLICY_TYPE` | 400 | 无效的策略类型 |
| `INVALID_MFA_METHOD` | 400 | 无效的 MFA 方法 |

---

**相关文档**：
- [认证 API](./auth.md)
- [WebAuthn API](./webauthn.md)

---

**更新时间**: 2026-06-09
