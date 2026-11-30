# Token 黑名单 API

## 概述

Token 黑名单服务用于管理 IP 黑名单条目，提供 IP 封禁检查、黑名单条目增删改查等功能。用于安全控制，防止恶意访问。

## 接口列表

### 列出黑名单条目

```http
GET /v1/blacklist/list?page=1&page_size=20&filter=status=1
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| `page` | int32 | 页码，默认 1 |
| `page_size` | int32 | 每页数量，默认 20 |
| `filter` | string | 过滤条件（AIP-160 格式） |
| `order_by` | string | 排序字段 |

**支持的过滤字段**：

- `ip` - IP 地址
- `status` - 状态：0 禁用，1 启用

**响应**：

```json
{
  "items": [
    {
      "id": 1,
      "ip": "192.168.1.100",
      "remark": "恶意登录尝试",
      "status": 1,
      "created_at": "2026-06-09T10:00:00Z",
      "updated_at": "2026-06-09T10:00:00Z"
    }
  ],
  "total": 50
}
```

---

### 获取黑名单详情

```http
GET /v1/blacklist/detail?id=1
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 黑名单条目 ID |

**响应**：返回 Blacklist 对象

---

### 检查 IP 是否在黑名单

```http
GET /v1/blacklist/check?ip=192.168.1.100
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `ip` | string | 是 | 要检查的 IP 地址 |

**响应**：

```json
{
  "is_blacklisted": true
}
```

---

### 创建黑名单条目

```http
POST /v1/blacklist/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "ip": "192.168.1.100",
  "remark": "恶意登录尝试",
  "status": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `ip` | string | 是 | IP 地址 |
| `remark` | string | 否 | 备注说明 |
| `status` | int32 | 否 | 状态：0 禁用，1 启用（默认 1） |

**响应**：返回创建的 Blacklist 对象

---

### 更新黑名单条目

```http
POST /v1/blacklist/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "ip": "192.168.1.100",
  "remark": "更新后的备注",
  "status": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 黑名单条目 ID |
| `ip` | string | 否 | IP 地址 |
| `remark` | string | 否 | 备注说明 |
| `status` | int32 | 否 | 状态：0 禁用，1 启用 |

**响应**：返回更新后的 Blacklist 对象

---

### 删除黑名单条目

```http
POST /v1/blacklist/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 黑名单条目 ID |

**响应**：空

---

## 数据结构

### Blacklist

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 条目 ID |
| `ip` | string | IP 地址 |
| `remark` | string | 备注说明 |
| `status` | int32 | 状态：0 禁用，1 启用 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

---

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `BAD_REQUEST` | 400 | 参数错误或 IP 格式无效 |
| `UNAUTHORIZED` | 401 | 未认证 |
| `FORBIDDEN` | 403 | 权限不足 |
| `NOT_FOUND` | 404 | 黑名单条目不存在 |
| `ALREADY_EXISTS` | 409 | 该 IP 已存在黑名单中 |

---

## 使用场景

### 自动封禁恶意 IP

```go
// 登录失败超过阈值时自动加入黑名单
if failedAttempts >= 5 {
    blacklistService.CreateBlacklist(ctx, &CreateBlacklistRequest{
        Ip:     clientIP,
        Remark: "登录失败超过5次",
        Status: 1,
    })
}
```

### 请求前检查

```go
// 中间件中检查 IP
if resp, _ := blacklistService.CheckIP(ctx, &CheckIPRequest{Ip: clientIP}); resp.IsBlacklisted {
    return status.Error(codes.PermissionDenied, "IP已被封禁")
}
```

---

**相关文档**：
- [认证 API](./auth.md)
- [权限 API](./permission.md)

---

**更新时间**: 2026-06-09
