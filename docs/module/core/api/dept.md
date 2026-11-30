# 部门管理 API

部门组织架构管理接口。

## 租户边界

- 部门创建时由仓储写入入口中间件提供的可信租户 ID，更新不改变租户归属。缺少租户上下文返回 HTTP 401（`TENANT_NOT_FOUND`）。
- 详情、列表及其总数、部门树、子节点与路径查询均限制在当前租户；更新、删除和移动的数据库写语句也包含租户条件。其他租户和 `tenant_id = 0` 的历史部门不会出现在当前租户结果中。
- 创建时的父部门、移动时的目标部门和新父部门均须属于当前租户。目标不存在或属于其他租户时返回 HTTP 404（`Dept`）；部门树请求只从当前租户节点构建结果。
- 非空部门编码在当前租户内检查重复，重复返回 HTTP 409（`DEPT`）；不同租户可以使用相同编码。编码查询失败会直接返回错误，不跳过重复检查继续写入。
- 移动部门在同一事务内更新 `pid`、`tree`、`level` 及当前租户内的后代路径，任一步失败均回滚。路径按逗号分隔的节点 ID 匹配后代，不允许移动到自身或自己的后代。
- 普通更新接口不修改父节点；调整父节点使用移动接口。删除接口仍只允许删除没有子部门的部门。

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
  "new_parent_id": 2
}
```

**响应**: 返回移动后的部门对象

`new_parent_id = 0` 表示移到根层级。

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
| 409 | 当前租户内部门编码重复 |

---

**更新时间**: 2026-09-06
