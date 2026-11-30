# WebAuthn API

## 概述

WebAuthn (FIDO2) 服务提供无密码认证功能，支持 Passkeys 和安全密钥。实现生物识别（指纹/面容）、PIN 码、硬件安全密钥等多种认证方式。

## 接口列表

### 注册流程

#### 开始注册

```http
POST /v1/webauthn/register/start
Authorization: Bearer {token}
Content-Type: application/json

{
  "display_name": "我的安全密钥",
  "authenticator_type": "cross-platform",
  "user_verification": "preferred",
  "resident_key": false,
  "discoverable_credential": true,
  "credential_alias": "工作电脑"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `display_name` | string | 否 | 凭证展示名称 |
| `authenticator_type` | string | 否 | 认证器类型：`platform` 设备内置 / `cross-platform` 安全密钥 |
| `user_verification` | string | 否 | 用户验证要求：`required` / `preferred` / `discouraged` |
| `resident_key` | bool | 否 | 是否要求居住凭证 |
| `discoverable_credential` | bool | 否 | 是否要求可发现凭证（Passkey） |
| `credential_alias` | string | 否 | 凭证别名 |

**响应**：

```json
{
  "challenge_id": "challenge_abc123",
  "creation_options": "{\"rp\":{...},\"user\":{...},...}",
  "challenge": "base64url_encoded_challenge",
  "expires_at": "2026-06-09T10:05:00Z"
}
```

**前端处理**：

```javascript
const options = JSON.parse(response.creation_options);
const credential = await navigator.credentials.create({ publicKey: options });
// 将 credential 发送到完成注册接口
```

---

#### 完成注册

```http
POST /v1/webauthn/register/finish
Authorization: Bearer {token}
Content-Type: application/json

{
  "challenge_id": "challenge_abc123",
  "client_data_json": "base64url_encoded_client_data",
  "attestation_object": "base64url_encoded_attestation",
  "credential_type": "public-key",
  "transports": ["usb", "nfc"],
  "display_name": "我的 YubiKey"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `challenge_id` | string | 是 | 挑战 ID（来自开始注册） |
| `client_data_json` | string | 是 | 客户端数据（base64url 编码） |
| `attestation_object` | string | 是 | 认证器响应数据（base64url 编码） |
| `credential_type` | string | 是 | 凭证类型，通常为 `public-key` |
| `transports` | string[] | 否 | 传输方式提示 |
| `display_name` | string | 否 | 用户指定的展示名称 |

**响应**：

```json
{
  "credential_id": 1,
  "display_name": "我的 YubiKey",
  "aaguid": "f8a011f3-8c0a-4d15-9446-900000000000",
  "flags": 65,
  "sign_count": 0,
  "success": true,
  "message": "注册成功"
}
```

---

### 认证流程

#### 开始认证

```http
POST /v1/webauthn/auth/start
Content-Type: application/json

{
  "identity": "user@example.com",
  "user_verification": "preferred",
  "allow_credentials": true
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `identity` | string | 否 | 用户名或邮箱（可选，用于非发现凭证） |
| `user_verification` | string | 否 | 用户验证要求 |
| `allow_credentials` | bool | 否 | 是否允许使用已存储的凭证 |

**响应**：

```json
{
  "challenge_id": "challenge_xyz789",
  "request_options": "{\"challenge\":\"...\",\"allowCredentials\":[...],...}",
  "challenge": "base64url_encoded_challenge",
  "user_id": 1,
  "expires_at": "2026-06-09T10:05:00Z"
}
```

**前端处理**：

```javascript
const options = JSON.parse(response.request_options);
const assertion = await navigator.credentials.get({ publicKey: options });
// 将 assertion 发送到完成认证接口
```

---

#### 完成认证

```http
POST /v1/webauthn/auth/finish
Content-Type: application/json

{
  "challenge_id": "challenge_xyz789",
  "credential_id": "base64url_encoded_credential_id",
  "client_data_json": "base64url_encoded_client_data",
  "authenticator_data": "base64url_encoded_auth_data",
  "signature": "base64url_encoded_signature",
  "user_handle": "base64url_encoded_user_handle"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `challenge_id` | string | 是 | 挑战 ID |
| `credential_id` | string | 是 | 凭证 ID（base64url 编码） |
| `client_data_json` | string | 是 | 客户端数据 |
| `authenticator_data` | string | 是 | 认证器数据 |
| `signature` | string | 是 | 签名（base64url 编码） |
| `user_handle` | string | 否 | 用户句柄（用于非发现凭证） |

**响应**：

```json
{
  "success": true,
  "access_token": "REPLACE_ME",
  "refresh_token": "def50200...",
  "token_type": "Bearer",
  "expires_in": 7200,
  "session_id": "session_abc123",
  "user_id": 1,
  "message": "认证成功"
}
```

---

### 凭证管理

#### 列出凭证

```http
GET /v1/webauthn/credentials?page_size=20&page_token=
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| `page_size` | int32 | 每页数量，默认 20 |
| `page_token` | string | 分页令牌 |

**响应**：

```json
{
  "credentials": [
    {
      "id": 1,
      "credential_id": "AbC123XyZ...",
      "display_name": "我的 YubiKey",
      "aaguid": "f8a011f3-8c0a-4d15-9446-900000000000",
      "credential_type": "public-key",
      "transports": ["usb", "nfc"],
      "sign_count": 42,
      "flags": 65,
      "status": 1,
      "last_used_at": "2026-06-09T10:00:00Z",
      "created_at": "2026-06-01T08:00:00Z",
      "updated_at": "2026-06-09T10:00:00Z"
    }
  ],
  "next_page_token": "",
  "total": 3
}
```

---

#### 获取凭证详情

```http
GET /v1/webauthn/credentials/{id}
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 凭证 ID（路径参数） |

**响应**：

```json
{
  "credential": {
    "id": 1,
    "credential_id": "AbC123XyZ...",
    "display_name": "我的 YubiKey",
    "aaguid": "f8a011f3-8c0a-4d15-9446-900000000000",
    "credential_type": "public-key",
    "transports": ["usb", "nfc"],
    "sign_count": 42,
    "flags": 65,
    "status": 1,
    "last_used_at": "2026-06-09T10:00:00Z",
    "created_at": "2026-06-01T08:00:00Z"
  }
}
```

---

#### 更新凭证

```http
PUT /v1/webauthn/credentials/{id}
Authorization: Bearer {token}
Content-Type: application/json

{
  "display_name": "重命名的安全密钥",
  "status": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 凭证 ID（路径参数） |
| `display_name` | string | 否 | 新的展示名称 |
| `status` | int32 | 否 | 状态：0 禁用，1 启用 |

**响应**：返回更新后的 Credential 对象

---

#### 删除凭证

```http
DELETE /v1/webauthn/credentials/{id}
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 凭证 ID（路径参数） |

**响应**：空

---

## 数据结构

### Credential

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 凭证数据库 ID |
| `credential_id` | string | WebAuthn 凭证 ID（base64url） |
| `display_name` | string | 展示名称 |
| `aaguid` | string | 认证器 GUID |
| `credential_type` | string | 凭证类型 |
| `transports` | string[] | 传输方式 |
| `sign_count` | int64 | 签名计数 |
| `flags` | int32 | 认证器标志位 |
| `status` | int32 | 状态：0 禁用，1 启用 |
| `last_used_at` | timestamp | 最后使用时间 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

### FinishAuthenticationResponse

| 字段 | 类型 | 说明 |
|------|------|------|
| `success` | bool | 是否成功 |
| `access_token` | string | 访问令牌 |
| `refresh_token` | string | 刷新令牌 |
| `token_type` | string | 令牌类型 |
| `expires_in` | int64 | 过期时间（秒） |
| `session_id` | string | 会话 ID |
| `user_id` | int64 | 用户 ID |
| `message` | string | 消息 |

---

## 认证器类型

| 类型 | 说明 |
|------|------|
| `platform` | 设备内置认证器（Touch ID、Face ID、Windows Hello） |
| `cross-platform` | 跨平台认证器（YubiKey、硬件安全密钥） |

## 传输方式

| 方式 | 说明 |
|------|------|
| `usb` | USB 连接 |
| `nfc` | NFC 近场通信 |
| `ble` | 蓝牙低功耗 |
| `hybrid` | 混合传输 |
| `internal` | 设备内部 |

## 用户验证要求

| 要求 | 说明 |
|------|------|
| `required` | 必须验证用户（PIN、生物识别） |
| `preferred` | 优先验证用户（如果支持） |
| `discouraged` | 不鼓励验证用户 |

## 认证器标志位

| 位 | 名称 | 说明 |
|----|------|------|
| 0 | `UP` (User Present) | 用户在场 |
| 1 | `RFU1` | 预留 |
| 2 | `UV` (User Verified) | 用户已验证 |
| 3-5 | `RFU2` | 预留 |
| 6 | `AT` (Attested Credential Data) | 包含认证数据 |
| 7 | `ED` (Extension Data) | 包含扩展数据 |

---

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `BAD_REQUEST` | 400 | 参数错误 |
| `UNAUTHORIZED` | 401 | 未认证 |
| `FORBIDDEN` | 403 | 权限不足 |
| `NOT_FOUND` | 404 | 凭证不存在 |
| `CHALLENGE_EXPIRED` | 400 | 挑战已过期 |
| `CHALLENGE_INVALID` | 400 | 挑战无效 |
| `CREDENTIAL_INVALID` | 400 | 凭证验证失败 |
| `CREDENTIAL_EXISTS` | 409 | 凭证已存在 |
| `WEBAUTHN_NOT_SUPPORTED` | 400 | 浏览器不支持 WebAuthn |
| `REGISTRATION_FAILED` | 400 | 注册失败 |
| `AUTHENTICATION_FAILED` | 401 | 认证失败 |

---

## 前端集成示例

### 注册新凭证

```javascript
async function registerCredential() {
  // 1. 从后端获取创建选项
  const startResp = await fetch('/v1/webauthn/register/start', {
    method: 'POST',
    headers: { 'Authorization': 'Bearer ' + token },
    body: JSON.stringify({
      display_name: '我的安全密钥',
      authenticator_type: 'cross-platform'
    })
  });
  const { challenge_id, creation_options } = await startResp.json();

  // 2. 调用 WebAuthn API
  const options = JSON.parse(creation_options);
  options.challenge = base64urlToBuffer(options.challenge);
  options.user.id = base64urlToBuffer(options.user.id);
  
  const credential = await navigator.credentials.create({ publicKey: options });

  // 3. 将结果发送到后端完成注册
  const finishResp = await fetch('/v1/webauthn/register/finish', {
    method: 'POST',
    headers: { 'Authorization': 'Bearer ' + token },
    body: JSON.stringify({
      challenge_id,
      client_data_json: bufferToBase64url(credential.response.clientDataJSON),
      attestation_object: bufferToBase64url(credential.response.attestationObject),
      credential_type: credential.type,
      transports: credential.response.getTransports?.() || []
    })
  });
  
  return await finishResp.json();
}
```

### 使用凭证认证

```javascript
async function authenticateWithWebAuthn() {
  // 1. 从后端获取认证选项
  const startResp = await fetch('/v1/webauthn/auth/start', {
    method: 'POST',
    body: JSON.stringify({ user_verification: 'preferred' })
  });
  const { challenge_id, request_options } = await startResp.json();

  // 2. 调用 WebAuthn API
  const options = JSON.parse(request_options);
  options.challenge = base64urlToBuffer(options.challenge);
  if (options.allowCredentials) {
    options.allowCredentials = options.allowCredentials.map(cred => ({
      ...cred,
      id: base64urlToBuffer(cred.id)
    }));
  }
  
  const assertion = await navigator.credentials.get({ publicKey: options });

  // 3. 将结果发送到后端完成认证
  const finishResp = await fetch('/v1/webauthn/auth/finish', {
    method: 'POST',
    body: JSON.stringify({
      challenge_id,
      credential_id: bufferToBase64url(assertion.rawId),
      client_data_json: bufferToBase64url(assertion.response.clientDataJSON),
      authenticator_data: bufferToBase64url(assertion.response.authenticatorData),
      signature: bufferToBase64url(assertion.response.signature),
      user_handle: assertion.response.userHandle 
        ? bufferToBase64url(assertion.response.userHandle) 
        : null
    })
  });
  
  return await finishResp.json();
}
```

---

**相关文档**：
- [MFA 策略 API](./mfa_policy.md)
- [认证 API](./auth.md)
- [WebAuthn 规范](https://www.w3.org/TR/webauthn-2/)
- [FIDO2 规范](https://fidoalliance.org/specifications/)

---

**更新时间**: 2026-06-09
