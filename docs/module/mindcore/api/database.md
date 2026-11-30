# Database API

数据库(Database)资源相关接口,用于管理外部数据库连接和数据操作。

## 概述

Database 模块支持连接多种类型的外部数据库(MySQL、PostgreSQL等),并提供统一的接口进行数据查询和操作。数据库资源可以被 Agent 和 Workflow 引用。

## 基础 CRUD

### 创建数据库

```http
POST /v1/database/create
Content-Type: application/json

{
  "name": "用户数据库",
  "type": "mysql",
  "host": "localhost",
  "port": 3306,
  "username": "root",
  "password": "password",
  "database": "users",
  "table_desc": "用户信息表",
  "icon_uri": "mysql_icon.png",
  "field_list": [
    {
      "name": "id",
      "desc": "用户ID",
      "type": 2,
      "must_required": true,
      "is_system_field": true
    }
  ],
  "rw_mode": 1,
  "prompt_disabled": false
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | 是 | 数据库名称 |
| `type` | string | 否 | 数据库类型: mysql/postgresql |
| `host` | string | 否 | 主机地址 |
| `port` | int32 | 否 | 端口号 |
| `username` | string | 否 | 用户名 |
| `password` | string | 否 | 密码(加密存储) |
| `database` | string | 否 | 数据库名 |
| `table_desc` | string | 否 | 表描述 |
| `icon_uri` | string | 否 | 图标 URI |
| `field_list` | DatabaseField[] | 否 | 字段列表 |
| `rw_mode` | int32 | 否 | 读写模式 |
| `prompt_disabled` | bool | 否 | 是否禁用提示 |

**响应**: Database 对象

### 获取数据库详情

```http
GET /v1/database/detail?id={id}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 数据库ID |

**响应**: Database 对象

### 更新数据库

```http
POST /v1/database/update
Content-Type: application/json

{
  "id": 1,
  "name": "新名称",
  "host": "new_host",
  "port": 3307,
  "username": "new_user",
  "password": "new_password",
  "database": "new_db",
  "status": 1,
  "table_desc": "新描述",
  "icon_uri": "new_icon.png",
  "field_list": [],
  "rw_mode": 1,
  "prompt_disabled": false
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 数据库ID |
| `name` | string | 否 | 数据库名称(可选) |
| `type` | string | 否 | 数据库类型(可选) |
| `host` | string | 否 | 主机地址(可选) |
| `port` | int32 | 否 | 端口号(可选) |
| `username` | string | 否 | 用户名(可选) |
| `password` | string | 否 | 密码(可选) |
| `database` | string | 否 | 数据库名(可选) |
| `status` | int32 | 否 | 状态(可选) |
| `table_desc` | string | 否 | 表描述(可选) |
| `icon_uri` | string | 否 | 图标 URI(可选) |
| `field_list` | DatabaseField[] | 否 | 字段列表(可选) |
| `rw_mode` | int32 | 否 | 读写模式(可选) |
| `prompt_disabled` | bool | 否 | 是否禁用提示(可选) |

**响应**: Database 对象

### 数据库列表

```http
GET /v1/database/list?page=1&page_size=20&filter=&order_by=
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `page` | int32 | 否 | 页码,默认 1 |
| `page_size` | int32 | 否 | 每页数量,默认 20 |
| `filter` | string | 否 | 过滤条件 |
| `order_by` | string | 否 | 排序字段 |

**响应**:

```json
{
  "items": [Database...],
  "total": 100
}
```

### 删除数据库

```http
POST /v1/database/delete
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 数据库ID |

**响应**: Database 对象

## 连接测试

### 测试已有数据库连接

```http
POST /v1/database/test-connection
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 数据库ID |

**响应**:

```json
{
  "success": true,
  "message": "连接成功",
  "version": "8.0.32",
  "latency_ms": 15
}
```

### 测试数据库配置

```http
POST /v1/database/test-config
Content-Type: application/json

{
  "name": "测试数据库",
  "type": "mysql",
  "host": "localhost",
  "port": 3306,
  "username": "root",
  "password": "password",
  "database": "test"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | 是 | 数据库名称 |
| `type` | string | 是 | 数据库类型 |
| `host` | string | 是 | 主机地址 |
| `port` | int32 | 是 | 端口号 |
| `username` | string | 是 | 用户名 |
| `password` | string | 是 | 密码 |
| `database` | string | 是 | 数据库名 |

**响应**: TestConnectionResponse

## 数据记录操作

### 查询数据记录

```http
GET /v1/database/records?database_id=1&page=1&page_size=20&table_type=0
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `database_id` | int64 | 是 | 数据库ID |
| `page` | int32 | 否 | 页码,默认 1 |
| `page_size` | int32 | 否 | 每页数量,默认 20 |
| `table_type` | DatabaseTableType | 否 | 表类型:0草稿 1在线 |

**响应**:

```json
{
  "items": [
    {
      "id": "1",
      "values": {
        "name": "张三",
        "age": "25"
      }
    }
  ],
  "total": 100,
  "has_more": true
}
```

### 更新数据记录

```http
POST /v1/database/update-records
Content-Type: application/json

{
  "database_id": 1,
  "record_data_add": [
    {
      "id": "",
      "values": {
        "name": "李四",
        "age": "30"
      }
    }
  ],
  "record_data_alter": [
    {
      "id": "1",
      "values": {
        "name": "张三(已修改)"
      }
    }
  ],
  "record_data_delete": [
    {
      "id": "2"
    }
  ],
  "table_type": 0
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `database_id` | int64 | 是 | 数据库ID |
| `record_data_add` | DatabaseRecord[] | 否 | 新增记录列表 |
| `record_data_alter` | DatabaseRecord[] | 否 | 修改记录列表 |
| `record_data_delete` | DatabaseRecord[] | 否 | 删除记录列表 |
| `table_type` | DatabaseTableType | 否 | 表类型 |

**响应**: ListDatabaseRecordsResponse

### 重置数据记录

```http
POST /v1/database/reset
Content-Type: application/json

{
  "database_id": 1,
  "table_type": 0
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `database_id` | int64 | 是 | 数据库ID |
| `table_type` | DatabaseTableType | 否 | 表类型 |

**响应**: ListDatabaseRecordsResponse

### 获取 Agent 关联的数据库列表

```http
GET /v1/database/list-by-agent?agent_id=1
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `agent_id` | int64 | 是 | Agent ID |

**响应**:

```json
{
  "items": [Database...]
}
```

## 数据模型

### Database

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 数据库ID |
| `tenant_id` | int64 | 租户ID |
| `name` | string | 数据库名称 |
| `type` | string | 数据库类型: mysql/postgresql |
| `host` | string | 主机地址 |
| `port` | int32 | 端口号 |
| `username` | string | 用户名 |
| `password` | string | 密码(加密或只写) |
| `database` | string | 数据库名 |
| `status` | int32 | 状态 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |
| `table_desc` | string | 表描述 |
| `icon_uri` | string | 图标 URI |
| `field_list` | DatabaseField[] | 字段列表 |
| `rw_mode` | int32 | 读写模式 |
| `prompt_disabled` | bool | 是否禁用提示 |
| `record_count` | int32 | 记录数量 |

### DatabaseField

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 字段ID |
| `name` | string | 字段名 |
| `desc` | string | 字段描述 |
| `type` | DatabaseFieldType | 字段类型 |
| `must_required` | bool | 是否必填 |
| `is_system_field` | bool | 是否系统字段 |

### DatabaseFieldType 枚举

| 值 | 说明 |
|----|------|
| `0` | 未指定 |
| `1` | 文本(TEXT) |
| `2` | 数字(NUMBER) |
| `3` | 日期(DATE) |
| `4` | 浮点数(FLOAT) |
| `5` | 布尔值(BOOLEAN) |

### DatabaseRecord

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | string | 记录ID |
| `values` | map<string,string> | 字段值映射 |

### DatabaseTableType 枚举

| 值 | 说明 |
|----|------|
| `0` | 草稿(DRAFT) |
| `1` | 在线(ONLINE) |

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `DATABASE_NOT_FOUND` | 404 | 数据库不存在 |
| `DATABASE_ALREADY_EXISTS` | 409 | 数据库已存在 |
| `CONNECTION_FAILED` | 500 | 连接失败 |
| `AUTHENTICATION_FAILED` | 401 | 认证失败 |
| `PERMISSION_DENIED` | 403 | 权限不足 |
| `INVALID_CONFIG` | 400 | 配置无效 |
| `QUERY_FAILED` | 500 | 查询执行失败 |

---

**相关文档**:
- [Agent API](./agent.md)
- [工作流 API](./workflow.md)

---

**更新时间**: 2026-06-09
