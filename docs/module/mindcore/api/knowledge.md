# Knowledge API

知识库(Knowledge)相关接口,包含知识库管理、文档管理、切片(Chunk)管理等。

## 概述

Knowledge 模块提供了完整的知识库管理能力,支持上传文档、自动解析切片、向量嵌入等功能。知识库可以被 Agent 引用,用于检索增强生成(RAG)。

## 知识库管理

### 创建知识库

```http
POST /v1/knowledge/create
Content-Type: application/json

{
  "name": "产品知识库",
  "description": "公司产品文档和资料",
  "format_type": "text",
  "icon_uri": "knowledge_icon.png",
  "embedding_model": "text-embedding-3-large",
  "summary_model": "gpt-4",
  "extra_config": "{}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | 是 | 知识库名称 |
| `description` | string | 否 | 知识库描述 |
| `format_type` | string | 否 | 格式类型 |
| `icon_uri` | string | 否 | 图标 URI |
| `embedding_model` | string | 否 | 嵌入模型 |
| `summary_model` | string | 否 | 摘要模型 |
| `extra_config` | string | 否 | 额外配置(JSON) |

**响应**: Knowledge 对象

### 获取知识库详情

```http
GET /v1/knowledge/detail?id={id}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 知识库ID |

**响应**: Knowledge 对象

### 更新知识库

```http
POST /v1/knowledge/update
Content-Type: application/json

{
  "id": 1,
  "name": "新产品知识库",
  "description": "更新后的描述",
  "icon_uri": "new_icon.png",
  "status": 1,
  "embedding_model": "text-embedding-3-small",
  "summary_model": "gpt-3.5-turbo",
  "extra_config": "{}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 知识库ID |
| `name` | string | 否 | 名称(可选) |
| `description` | string | 否 | 描述(可选) |
| `icon_uri` | string | 否 | 图标(可选) |
| `status` | int32 | 否 | 状态(可选) |
| `embedding_model` | string | 否 | 嵌入模型(可选) |
| `summary_model` | string | 否 | 摘要模型(可选) |
| `extra_config` | string | 否 | 额外配置(可选) |

**响应**: Knowledge 对象

### 知识库列表

```http
GET /v1/knowledge/list?page=1&page_size=20&filter=&order_by=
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
  "items": [Knowledge...],
  "total": 100
}
```

### 删除知识库

```http
POST /v1/knowledge/delete
Content-Type: application/json

{
  "id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 知识库ID |

**响应**: Knowledge 对象

## 文档管理

### 创建文档

```http
POST /v1/knowledge/document/create
Content-Type: application/json

{
  "knowledge_id": 1,
  "name": "产品手册.pdf",
  "source_uri": "document/product_manual.pdf",
  "mime_type": "application/pdf"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `knowledge_id` | int64 | 是 | 知识库ID |
| `name` | string | 是 | 文档名称 |
| `source_uri` | string | 否 | 文档URI |
| `mime_type` | string | 否 | MIME 类型 |

**响应**: KnowledgeDocument 对象

### 上传文档

```http
POST /v1/knowledge/document/upload
Content-Type: multipart/form-data

knowledge_id: 1
name: 产品手册.pdf
mime_type: application/pdf
content: <file_content>
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `knowledge_id` | int64 | 是 | 知识库ID |
| `name` | string | 是 | 文档名称 |
| `mime_type` | string | 是 | MIME 类型 |
| `content` | bytes | 是 | 文件内容 |

**响应**: KnowledgeDocument 对象

**说明**: 上传文档后会自动触发解析流程。

### 获取文档解析进度

```http
GET /v1/knowledge/document/progress?document_id=1
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `document_id` | int64 | 是 | 文档ID |

**响应**:

```json
{
  "progress": {
    "document_id": 1,
    "parse_status": 1,
    "current_stage": "chunking",
    "processed_count": 50,
    "total_count": 100,
    "error_message": "",
    "chunk_count": 45
  }
}
```

### 文档列表

```http
GET /v1/knowledge/document/list?knowledge_id=1&page=1&page_size=20&filter=&order_by=
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `knowledge_id` | int64 | 是 | 知识库ID |
| `page` | int32 | 否 | 页码,默认 1 |
| `page_size` | int32 | 否 | 每页数量,默认 20 |
| `filter` | string | 否 | 过滤条件 |
| `order_by` | string | 否 | 排序字段 |

**响应**:

```json
{
  "items": [KnowledgeDocument...],
  "total": 50
}
```

### 获取文档详情

```http
GET /v1/knowledge/document/detail?knowledge_id=1&document_id=1
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `knowledge_id` | int64 | 是 | 知识库ID |
| `document_id` | int64 | 是 | 文档ID |

**响应**: KnowledgeDocument 对象

### 获取文档

```http
GET /v1/knowledge/document/get?id=1
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 文档ID |

**响应**: KnowledgeDocument 对象

### 删除文档

```http
POST /v1/knowledge/document/delete
Content-Type: application/json

{
  "knowledge_id": 1,
  "document_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `knowledge_id` | int64 | 是 | 知识库ID |
| `document_id` | int64 | 是 | 文档ID |

**响应**: KnowledgeDocument 对象

## 切片(Chunk)管理

### 切片列表

```http
GET /v1/knowledge/chunk/list?knowledge_id=1&document_id=1&page=1&page_size=20
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `knowledge_id` | int64 | 是 | 知识库ID |
| `document_id` | int64 | 是 | 文档ID |
| `page` | int32 | 否 | 页码,默认 1 |
| `page_size` | int32 | 否 | 每页数量,默认 20 |

**响应**:

```json
{
  "items": [Chunk...],
  "total": 200
}
```

### 创建切片

```http
POST /v1/knowledge/chunk/create
Content-Type: application/json

{
  "document_id": 1,
  "content": "切片内容文本",
  "metadata_json": "{\"page\":1,\"section\":\"introduction\"}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `document_id` | int64 | 是 | 文档ID |
| `content` | string | 是 | 切片内容 |
| `metadata_json` | string | 否 | 元数据(JSON) |

**响应**: Chunk 对象

### 更新切片

```http
POST /v1/knowledge/chunk/update
Content-Type: application/json

{
  "chunk_id": 1,
  "content": "更新后的切片内容",
  "metadata_json": "{}"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `chunk_id` | int64 | 是 | 切片ID |
| `content` | string | 否 | 内容(可选) |
| `metadata_json` | string | 否 | 元数据(可选) |

**响应**: Chunk 对象

### 删除切片

```http
POST /v1/knowledge/chunk/delete
Content-Type: application/json

{
  "chunk_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `chunk_id` | int64 | 是 | 切片ID |

**响应**: Chunk 对象

### 更新切片向量状态

```http
POST /v1/knowledge/chunk/update-embedding-status
Content-Type: application/json

{
  "chunk_id": 1,
  "embedding_status": 2,
  "error_message": ""
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `chunk_id` | int64 | 是 | 切片ID |
| `embedding_status` | int32 | 是 | 向量状态:0待处理 1处理中 2已完成 3失败 |
| `error_message` | string | 否 | 错误信息(失败时) |

**响应**: Chunk 对象

## 文档审阅

### 创建文档审阅

```http
POST /v1/knowledge/document/create-review
Content-Type: application/json

{
  "document_id": 1,
  "reviewer_id": 1,
  "comments": "需要修改部分内容"
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `document_id` | int64 | 是 | 文档ID |
| `reviewer_id` | int64 | 否 | 审阅者ID |
| `comments` | string | 否 | 审阅意见 |

**响应**: DocumentReview 对象

### 获取文档审阅

```http
GET /v1/knowledge/document/review?document_id=1
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `document_id` | int64 | 是 | 文档ID |

**响应**: DocumentReview 对象

### 保存文档审阅

```http
POST /v1/knowledge/document/save-review
Content-Type: application/json

{
  "document_id": 1,
  "status": 1,
  "comments": "已通过",
  "reviewer_id": 1
}
```

**请求参数**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `document_id` | int64 | 是 | 文档ID |
| `status` | int32 | 是 | 审阅状态:0待审阅 1已通过 2需修改 3已拒绝 |
| `comments` | string | 否 | 审阅意见 |
| `reviewer_id` | int64 | 否 | 审阅者ID |

**响应**: DocumentReview 对象

## 数据模型

### Knowledge

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 知识库ID |
| `tenant_id` | int64 | 租户ID |
| `name` | string | 知识库名称 |
| `description` | string | 知识库描述 |
| `owner_id` | int64 | 负责人ID |
| `format_type` | string | 格式类型 |
| `status` | int32 | 状态:1正常 2已禁用 3已删除 |
| `icon_uri` | string | 图标 URI |
| `embedding_model` | string | 嵌入模型 |
| `summary_model` | string | 摘要模型 |
| `extra_config` | string | 额外配置(JSON) |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

### KnowledgeDocument

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 文档ID |
| `tenant_id` | int64 | 租户ID |
| `knowledge_id` | int64 | 知识库ID |
| `name` | string | 文档名称 |
| `source_uri` | string | 文档源URI |
| `mime_type` | string | MIME 类型 |
| `status` | int32 | 状态:1正常 2已删除 |
| `parse_status` | int32 | 解析状态:0待解析 1解析中 2已完成 3失败 |
| `chunk_count` | int32 | 切片数量 |
| `created_at` | timestamp | 创建时间 |
| `updated_at` | timestamp | 更新时间 |

### Chunk

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 切片ID |
| `tenant_id` | int64 | 租户ID |
| `document_id` | int64 | 文档ID |
| `content` | string | 切片内容 |
| `metadata_json` | string | 元数据(JSON) |
| `embedding_status` | int32 | 向量状态:0待处理 1处理中 2已完成 3失败 |
| `created_at` | timestamp | 创建时间 |

### DocumentReview

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int64 | 审阅ID |
| `tenant_id` | int64 | 租户ID |
| `document_id` | int64 | 文档ID |
| `reviewer_id` | int64 | 审阅者ID |
| `status` | int32 | 状态:0待审阅 1已通过 2需修改 3已拒绝 |
| `comments` | string | 审阅意见 |
| `reviewed_at` | timestamp | 审阅时间 |
| `created_at` | timestamp | 创建时间 |

## 状态说明

### 文档解析状态

| 值 | 说明 |
|----|------|
| `0` | 待解析 |
| `1` | 解析中 |
| `2` | 已完成 |
| `3` | 失败 |

### 向量状态

| 值 | 说明 |
|----|------|
| `0` | 待处理 |
| `1` | 处理中 |
| `2` | 已完成 |
| `3` | 失败 |

### 审阅状态

| 值 | 说明 |
|----|------|
| `0` | 待审阅 |
| `1` | 已通过 |
| `2` | 需修改 |
| `3` | 已拒绝 |

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `KNOWLEDGE_NOT_FOUND` | 404 | 知识库不存在 |
| `KNOWLEDGE_ALREADY_EXISTS` | 409 | 知识库已存在 |
| `DOCUMENT_NOT_FOUND` | 404 | 文档不存在 |
| `DOCUMENT_PARSE_FAILED` | 500 | 文档解析失败 |
| `CHUNK_NOT_FOUND` | 404 | 切片不存在 |
| `EMBEDDING_FAILED` | 500 | 向量嵌入失败 |
| `FILE_TOO_LARGE` | 413 | 文件过大 |
| `UNSUPPORTED_FILE_TYPE` | 415 | 不支持的文件类型 |

---

**相关文档**:
- [Agent API](./agent.md)
- [集成 API](./integration.md)

---

**更新时间**: 2026-06-09
