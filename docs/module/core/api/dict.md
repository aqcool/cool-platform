# 字典管理 API

## 概述

字典管理服务提供系统常用数据字典的管理功能，分为字典类型（DictType）和字典数据（DictData）两个层级。支持树形结构的字典类型和按类型组织字典数据。

## 接口列表

### 字典类型接口

#### 列出字典类型

```http
GET /v1/dict/type/list?page=1&page_size=20&filter=status=1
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

- `name` - 类型名称
- `type` - 类型标识
- `status` - 状态

**响应**：

```json
{
  "items": [
    {
      "id": 1,
      "pid": 0,
      "name": "性别",
      "type": "gender",
      "sort": 1,
      "remark": "用户性别选项",
      "status": 1,
      "created_at": "2026-06-09T10:00:00Z",
      "updated_at": "2026-06-09T10:00:00Z"
    }
  ],
  "total": 10
}
```

---

#### 获取字典类型详情

```http
GET /v1/dict/type/detail?id=1
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 类型 ID |

**响应**：返回 DictType 对象

---

#### 按类型标识查询

```http
GET /v1/dict/type/by-type?type=gender
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `type` | string | 是 | 类型标识 |

**响应**：返回 DictType 对象

---

#### 创建字典类型

```http
POST /v1/dict/type/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "pid": 0,
  "name": "性别",
  "type": "gender",
  "sort": 1,
  "remark": "用户性别选项",
  "status": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `pid` | int64 | 否 | 父类型 ID，0 表示根类型 |
| `name` | string | 是 | 类型名称 |
| `type` | string | 是 | 类型标识（唯一） |
| `sort` | int32 | 否 | 排序号 |
| `remark` | string | 否 | 备注 |
| `status` | int32 | 否 | 状态：0 禁用，1 启用（默认 1） |

**响应**：返回创建的 DictType 对象

---

#### 更新字典类型

```http
POST /v1/dict/type/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "name": "更新后的名称",
  "sort": 2,
  "status": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 类型 ID |
| `pid` | int64 | 否 | 父类型 ID |
| `name` | string | 否 | 类型名称 |
| `type` | string | 否 | 类型标识 |
| `sort` | int32 | 否 | 排序号 |
| `remark` | string | 否 | 备注 |
| `status` | int32 | 否 | 状态：0 禁用，1 启用 |

**响应**：返回更新后的 DictType 对象

---

#### 删除字典类型

```http
POST /v1/dict/type/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 类型 ID |

**响应**：空

**注意**：删除类型前需要先删除该类型下的所有字典数据。

---

### 字典数据接口

#### 列出字典数据

```http
GET /v1/dict/data/list?page=1&page_size=20&filter=type=gender
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| `page` | int32 | 页码，默认 1 |
| `page_size` | int32 | 每页数量，默认 20 |
| `filter` | string | 过滤条件（AIP-160 格式） |
| `order_by` | string | 排序字段 |

**响应**：

```json
{
  "items": [
    {
      "id": 1,
      "label": "男",
      "value": "male",
      "value_type": "string",
      "type": "gender",
      "list_class": "primary",
      "is_default": 0,
      "sort": 1,
      "remark": "",
      "status": 1,
      "created_at": "2026-06-09T10:00:00Z",
      "updated_at": "2026-06-09T10:00:00Z"
    },
    {
      "id": 2,
      "label": "女",
      "value": "female",
      "value_type": "string",
      "type": "gender",
      "list_class": "success",
      "is_default": 0,
      "sort": 2,
      "status": 1,
      "created_at": "2026-06-09T10:00:00Z",
      "updated_at": "2026-06-09T10:00:00Z"
    }
  ],
  "total": 2
}
```

---

#### 获取字典数据详情

```http
GET /v1/dict/data/detail?id=1
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 数据 ID |

**响应**：返回 DictData 对象

---

#### 按类型查询字典数据

```http
GET /v1/dict/data/by-type?type=gender&page=1&page_size=50
Authorization: Bearer {token}
```

**请求参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `type` | string | 是 | 字典类型标识 |
| `page` | int32 | 否 | 页码，默认 1 |
| `page_size` | int32 | 否 | 每页数量，默认 50 |

**响应**：返回 DictData 列表

---

#### 创建字典数据

```http
POST /v1/dict/data/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "label": "男",
  "value": "male",
  "value_type": "string",
  "type": "gender",
  "list_class": "primary",
  "is_default": 0,
  "sort": 1,
  "remark": "男性",
  "status": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `label` | string | 是 | 显示标签 |
| `value` | string | 是 | 数据值 |
| `value_type` | string | 否 | 值类型：string/int/bool |
| `type` | string | 是 | 所属字典类型 |
| `list_class` | string | 否 | 列表样式类名 |
| `is_default` | int32 | 否 | 是否默认：0 否，1 是 |
| `sort` | int32 | 否 | 排序号 |
| `remark` | string | 否 | 备注 |
| `status` | int32 | 否 | 状态：0 禁用，1 启用（默认 1） |

**响应**：返回创建的 DictData 对象

---

#### 更新字典数据

```http
POST /v1/dict/data/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "label": "更新后的标签",
  "sort": 2,
  "status": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 数据 ID |
| `label` | string | 否 | 显示标签 |
| `value` | string | 否 | 数据值 |
| `value_type` | string | 否 | 值类型 |
| `type` | string | 否 | 所属字典类型 |
| `list_class` | string | 否 | 列表样式类名 |
| `is_default` | int32 | 否 | 是否默认 |
| `sort` | int32 | 否 | 排序号 |
| `remark` | string | 否 | 备注 |
| `status` | int32 | 否 | 状态：0 禁用，1 启用 |

**响应**：返回更新后的 DictData 对象

---

#### 删除字典数据

```http
POST /v1/dict/data/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 数据 ID |

**响应**：空

---

## 数据结构

### DictType

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 类型 ID |
| `pid` | int64 | 父类型 ID |
| `name` | string | 类型名称 |
| `type` | string | 类型标识（唯一） |
| `sort` | int32 | 排序号 |
| `remark` | string | 备注 |
| `status` | int32 | 状态：0 禁用，1 启用 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

### DictData

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 数据 ID |
| `label` | string | 显示标签 |
| `value` | string | 数据值 |
| `value_type` | string | 值类型 |
| `type` | string | 所属字典类型 |
| `list_class` | string | 列表样式类名 |
| `is_default` | int32 | 是否默认：0 否，1 是 |
| `sort` | int32 | 排序号 |
| `remark` | string | 备注 |
| `status` | int32 | 状态：0 禁用，1 启用 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

---

## 列表样式类名

| 类名 | 说明 |
|------|------|
| `default` | 默认 |
| `primary` | 主要 |
| `success` | 成功 |
| `info` | 信息 |
| `warning` | 警告 |
| `danger` | 危险 |

---

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `BAD_REQUEST` | 400 | 参数错误 |
| `UNAUTHORIZED` | 401 | 未认证 |
| `FORBIDDEN` | 403 | 权限不足 |
| `NOT_FOUND` | 404 | 字典类型/数据不存在 |
| `ALREADY_EXISTS` | 409 | 类型标识已存在 |
| `DICT_TYPE_HAS_DATA` | 400 | 字典类型存在数据，无法删除 |
| `DICT_TYPE_NOT_FOUND` | 404 | 所属字典类型不存在 |

---

**相关文档**：
- [系统配置 API](./configuration.md)

---

**更新时间**: 2026-06-09
