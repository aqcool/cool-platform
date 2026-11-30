# 岗位管理 API

岗位信息管理接口。

## 接口列表

### 岗位列表

```http
GET /v1/post/list?page_size=10
Authorization: Bearer {token}
```

**响应**:

```json
{
  "items": [
    {
      "id": 1,
      "code": "CEO",
      "name": "首席执行官",
      "sort": 1,
      "status": 1
    }
  ],
  "total": 10
}
```

---

### 岗位详情

```http
GET /v1/post/detail?id={id}
Authorization: Bearer {token}
```

**响应**: 返回岗位对象

---

### 创建岗位

```http
POST /v1/post/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "code": "CEO",
  "name": "首席执行官",
  "remark": "最高管理岗位",
  "sort": 1,
  "status": 1
}
```

**请求参数**:

| 字段 | 类型 | 说明 |
|------|------|------|
| `code` | string | 岗位编码 |
| `name` | string | 岗位名称 |
| `remark` | string | 备注 |
| `sort` | int32 | 排序 |
| `status` | int32 | 状态（0 禁用，1 启用） |

**响应**: 返回创建的岗位对象

---

### 更新岗位

```http
POST /v1/post/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "name": "更新后的名称"
}
```

**响应**: 返回更新后的岗位对象

---

### 删除岗位

```http
POST /v1/post/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**响应**: 空

## 数据模型

### Post

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 岗位 ID |
| `code` | string | 岗位编码 |
| `name` | string | 岗位名称 |
| `remark` | string | 备注 |
| `sort` | int32 | 排序 |
| `status` | int32 | 状态 |

## 错误码

| 错误码 | 说明 |
|--------|------|
| 400 | 参数错误 |
| 401 | 认证失败 |
| 403 | 权限不足 |
| 404 | 岗位不存在 |

---

**更新时间**: 2026-06-09