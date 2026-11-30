# 部门管理 API

部门组织架构管理接口。

## 接口列表

### 部门列表

```http
GET /v1/dept/list?page_size=10&filter=status=1
Authorization: Bearer {token}
```

**请求参数**:

| 参数 | 类型 | 说明 |
|------|------|------|
| `page_size` | int | 每页数量 |
| `page` | int | 页码 |
| `filter` | string | 过滤条件 |
| `order_by` | string | 排序 |

**响应**:

```json
{
  "items": [
    {
      "id": 1,
      "pid": 0,
      "name": "技术部",
      "code": "TECH",
      "type": "company",
      "leader": "张三",
      "phone": "13800138000",
      "email": "tech@example.com",
      "level": 1,
      "sort": 1,
      "status": 1
    }
  ],
  "total": 10
}
```

---

### 部门详情

```http
GET /v1/dept/detail?id={id}
Authorization: Bearer {token}
```

**请求参数**:

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 部门 ID |

**响应**: 返回部门对象

---

### 创建部门

```http
POST /v1/dept/create
Authorization: Bearer {token}
Content-Type: application/json

{
  "pid": 0,
  "name": "技术部",
  "code": "TECH",
  "type": "company",
  "leader": "张三",
  "phone": "13800138000",
  "email": "tech@example.com",
  "sort": 1,
  "status": 1
}
```

**请求参数**:

| 字段 | 类型 | 说明 |
|------|------|------|
| `pid` | int64 | 父部门 ID（0 为根部门） |
| `name` | string | 部门名称 |
| `code` | string | 部门编码 |
| `type` | string | 类型 |
| `leader` | string | 负责人 |
| `phone` | string | 电话 |
| `email` | string | 邮箱 |
| `sort` | int | 排序 |
| `status` | int | 状态（0 禁用，1 启用） |

**响应**: 返回创建的部门对象

---

### 更新部门

```http
POST /v1/dept/update
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "name": "更新后的名称"
}
```

**响应**: 返回更新后的部门对象

---

### 删除部门

```http
POST /v1/dept/delete
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1
}
```

**响应**: 空

---

### 移动部门

```http
POST /v1/dept/move
Authorization: Bearer {token}
Content-Type: application/json

{
  "id": 1,
  "pid": 2
}
```

**响应**: 返回移动后的部门对象

---

### 部门树

```http
GET /v1/dept/tree
Authorization: Bearer {token}
```

**响应**:

```json
{
  "nodes": [
    {
      "id": 1,
      "name": "技术部",
      "children": [
        {
          "id": 2,
          "name": "前端组"
        }
      ]
    }
  ]
}
```

## 数据模型

### Dept

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 部门 ID |
| `pid` | int64 | 父部门 ID |
| `name` | string | 部门名称 |
| `code` | string | 部门编码 |
| `type` | string | 类型 |
| `leader` | string | 负责人 |
| `phone` | string | 电话 |
| `email` | string | 邮箱 |
| `level` | int32 | 层级 |
| `tree` | string | 树路径 |
| `sort` | int32 | 排序 |
| `status` | int32 | 状态 |

## 错误码

| 错误码 | 说明 |
|--------|------|
| 400 | 参数错误 |
| 401 | 认证失败 |
| 403 | 权限不足 |
| 404 | 部门不存在 |

---

**更新时间**: 2026-06-09