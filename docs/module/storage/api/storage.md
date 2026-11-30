# 存储 API

文件存储服务相关接口，支持文件上传、下载、分片上传、目录管理等功能。

## 概述

存储服务提供以下功能：
- 文件上传（普通上传、分片上传）
- 文件下载（临时 URL）
- 目录管理（创建、移动、删除）
- 文件管理（列表、详情、更新、删除）
- 租户存储配置

## 资源类型

| 类型值 | 说明 |
|--------|------|
| `folder` | 文件夹 |
| `file` | 文件 |

## 业务类型

| 类型值 | 说明 |
|--------|------|
| `1` | 通用 |
| `2` | 头像 |
| `3` | 文档 |

## 可见性

| 可见性值 | 说明 |
|----------|------|
| `1` | 私有 |
| `2` | 租户内可见 |
| `3` | 公开 |

## 文件状态

| 状态值 | 说明 |
|--------|------|
| `0` | 待上传 |
| `1` | 已上传 |

## 接口列表

### 文件上传

#### 初始化上传

初始化文件上传，获取上传 URL。

```http
POST /v1/file/initiate-upload
Content-Type: application/json

{
  "parent_id": 0,
  "name": "document.pdf",
  "size": 1024000,
  "mime_type": "application/pdf",
  "biz_type": 3,
  "visibility": 1,
  "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `parent_id` | int64 | 是 | 父目录 ID，`0` 表示根目录 |
| `name` | string | 是 | 文件名 |
| `size` | int64 | 是 | 文件大小（字节） |
| `mime_type` | string | 是 | MIME 类型 |
| `biz_type` | int32 | 否 | 业务类型：`1`通用、`2`头像、`3`文档 |
| `visibility` | int32 | 否 | 可见性：`1`私有、`2`租户、`3`公开 |
| `sha256` | string | 否 | SHA256 哈希（用于去重） |

**响应**：UploadInfo 对象

```json
{
  "upload_id": "upload_123",
  "file_id": 456,
  "upload_url": "https://storage.example.com/upload/xxx",
  "expires_at": "2026-06-09T11:00:00Z"
}
```

#### 确认上传

文件上传完成后确认。

```http
POST /v1/file/confirm-upload
Content-Type: application/json

{
  "id": 456,
  "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 文件 ID |
| `sha256` | string | 否 | 实际上传后的 SHA256 哈希 |

**响应**：File 对象

```json
{
  "id": 456,
  "tenant_id": 1,
  "type": "file",
  "parent_id": 0,
  "level": 1,
  "tree": "/456",
  "name": "document.pdf",
  "ext": "pdf",
  "mime_type": "application/pdf",
  "size": 1024000,
  "bucket": "cool-platform",
  "object_key": "files/tenant_1/document.pdf",
  "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
  "status": 1,
  "biz_type": 3,
  "visibility": 1,
  "uploaded_by": 123,
  "created_at": "2026-06-09T10:00:00Z",
  "updated_at": "2026-06-09T10:00:00Z"
}
```

### 分片上传

#### 初始化分片上传

```http
POST /v1/file/initiate-multipart-upload
Content-Type: application/json

{
  "parent_id": 0,
  "name": "large-video.mp4",
  "size": 1073741824,
  "mime_type": "video/mp4",
  "biz_type": 1,
  "visibility": 1
}
```

**请求参数**：同 `InitiateUploadRequest`

**响应**：MultipartUploadInfo 对象

```json
{
  "upload_id": "multipart_123",
  "file_id": 789,
  "part_size": 10485760,
  "parts": [
    {
      "part_number": 1,
      "upload_url": "https://storage.example.com/part/1"
    },
    {
      "part_number": 2,
      "upload_url": "https://storage.example.com/part/2"
    }
  ]
}
```

#### 完成分片上传

```http
POST /v1/file/complete-multipart-upload
Content-Type: application/json

{
  "file_id": 789,
  "upload_id": "multipart_123",
  "parts": [
    {
      "part_number": 1,
      "etag": "\"etag1\""
    },
    {
      "part_number": 2,
      "etag": "\"etag2\""
    }
  ]
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `file_id` | int64 | 是 | 文件 ID |
| `upload_id` | string | 是 | 分片上传 ID |
| `parts` | CompletedPart[] | 是 | 已完成的分片列表 |

**CompletedPart 对象**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `part_number` | int32 | 是 | 分片序号 |
| `etag` | string | 是 | 分片 ETag |

**响应**：File 对象

#### 中止分片上传

```http
POST /v1/file/abort-multipart-upload
Content-Type: application/json

{
  "file_id": 789,
  "upload_id": "multipart_123"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `file_id` | int64 | 是 | 文件 ID |
| `upload_id` | string | 是 | 分片上传 ID |

**响应**：空

### 文件下载

#### 获取下载 URL

```http
GET /v1/file/download-url?id=456&expires_in=3600
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 文件 ID |
| `expires_in` | int32 | 否 | URL 过期时间（秒），默认 3600 |

**响应**：DownloadInfo 对象

```json
{
  "download_url": "https://storage.example.com/download/xxx",
  "expires_at": "2026-06-09T11:00:00Z"
}
```

#### 批量获取下载 URL

```http
POST /v1/file/batch-download-urls
Content-Type: application/json

{
  "ids": [456, 457, 458],
  "expires_in": 3600
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `ids` | int64[] | 是 | 文件 ID 列表 |
| `expires_in` | int32 | 否 | URL 过期时间（秒），默认 3600 |

**响应**：

```json
{
  "download_urls": {
    "456": {
      "download_url": "https://storage.example.com/download/xxx",
      "expires_at": "2026-06-09T11:00:00Z"
    },
    "457": {
      "download_url": "https://storage.example.com/download/yyy",
      "expires_at": "2026-06-09T11:00:00Z"
    }
  }
}
```

### 文件管理

#### 列出文件

```http
GET /v1/file/list?parent_id=0&type=file&page=1&page_size=20&order_by=created_at+desc
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `parent_id` | int64 | 否 | 父目录 ID，`0` 表示根目录 |
| `type` | string | 否 | 类型过滤：`folder`、`file`、空表示全部 |
| `page` | int32 | 否 | 页码，默认 1 |
| `page_size` | int32 | 否 | 每页数量，默认 20 |
| `order_by` | string | 否 | 排序字段 |

**响应**：File 列表

```json
{
  "items": [
    {
      "id": 456,
      "tenant_id": 1,
      "type": "file",
      "parent_id": 0,
      "level": 1,
      "tree": "/456",
      "name": "document.pdf",
      "ext": "pdf",
      "mime_type": "application/pdf",
      "size": 1024000,
      "bucket": "cool-platform",
      "object_key": "files/tenant_1/document.pdf",
      "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
      "status": 1,
      "biz_type": 3,
      "visibility": 1,
      "uploaded_by": 123,
      "created_at": "2026-06-09T10:00:00Z",
      "updated_at": "2026-06-09T10:00:00Z"
    }
  ],
  "total": 1
}
```

#### 获取文件详情

```http
GET /v1/file/detail?id=456
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 文件 ID |

**响应**：File 对象

#### 更新文件

```http
POST /v1/file/update
Content-Type: application/json

{
  "file": {
    "id": 456,
    "name": "new-name.pdf",
    "visibility": 2
  }
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `file` | File | 是 | 文件对象（必须包含 id） |

**响应**：File 对象

#### 移动文件

```http
POST /v1/file/move
Content-Type: application/json

{
  "id": 456,
  "target_parent_id": 100
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 文件 ID |
| `target_parent_id` | int64 | 是 | 目标父目录 ID |

**响应**：File 对象

#### 删除文件

```http
POST /v1/file/delete
Content-Type: application/json

{
  "id": 456
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 文件 ID |

**响应**：空

#### 批量删除文件

```http
POST /v1/file/batch-delete
Content-Type: application/json

{
  "ids": [456, 457, 458]
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `ids` | int64[] | 是 | 文件 ID 列表 |

**响应**：空

### 目录管理

#### 创建目录

```http
POST /v1/file/create-folder
Content-Type: application/json

{
  "parent_id": 0,
  "name": "Documents"
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `parent_id` | int64 | 否 | 父目录 ID，`0` 表示根目录 |
| `name` | string | 是 | 目录名称 |

**响应**：CreateFolderResponse

```json
{
  "file": {
    "id": 100,
    "tenant_id": 1,
    "type": "folder",
    "parent_id": 0,
    "level": 1,
    "tree": "/100",
    "name": "Documents",
    "ext": "",
    "mime_type": "",
    "size": 0,
    "bucket": "",
    "object_key": "",
    "sha256": "",
    "status": 0,
    "biz_type": 0,
    "visibility": 1,
    "uploaded_by": 123,
    "created_at": "2026-06-09T10:00:00Z",
    "updated_at": "2026-06-09T10:00:00Z"
  }
}
```

#### 删除目录

删除目录及其所有子内容。

```http
POST /v1/file/delete-folder
Content-Type: application/json

{
  "id": 100
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 目录 ID |

**响应**：空

#### 移动目录

```http
POST /v1/file/move-folder
Content-Type: application/json

{
  "id": 100,
  "new_parent_id": 200
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | int64 | 是 | 目录 ID |
| `new_parent_id` | int64 | 否 | 新父目录 ID，`0` 表示移动到根目录 |

**响应**：File 对象

### 租户存储配置

#### 获取租户存储配置

```http
GET /v1/tenant-storage-config/detail?tenant_id=1
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `tenant_id` | int64 | 是 | 租户 ID |

**响应**：TenantStorageConfig 对象

```json
{
  "id": 1,
  "tenant_id": 1,
  "endpoint": "https://s3.amazonaws.com",
  "access_key": "REPLACE_ME",
  "secret_key": "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
  "bucket": "tenant-1-bucket",
  "region": "us-east-1",
  "use_ssl": true,
  "upload_expire": 3600,
  "download_expire": 3600,
  "is_custom": true,
  "created_at": "2026-06-09T10:00:00Z",
  "updated_at": "2026-06-09T10:00:00Z"
}
```

#### 更新租户存储配置

```http
POST /v1/tenant-storage-config/update
Content-Type: application/json

{
  "config": {
    "tenant_id": 1,
    "endpoint": "https://s3.amazonaws.com",
    "access_key": "REPLACE_ME",
    "secret_key": "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
    "bucket": "tenant-1-bucket",
    "region": "us-east-1",
    "use_ssl": true,
    "upload_expire": 3600,
    "download_expire": 3600,
    "is_custom": true
  }
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `config` | TenantStorageConfig | 是 | 存储配置对象 |

**响应**：TenantStorageConfig 对象

#### 删除租户存储配置

```http
POST /v1/tenant-storage-config/delete
Content-Type: application/json

{
  "tenant_id": 1
}
```

**请求参数**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `tenant_id` | int64 | 是 | 租户 ID |

**响应**：空

## 错误码

| 错误码 | HTTP 状态 | 说明 |
|--------|----------|------|
| `FILE_NOT_FOUND` | 404 | 文件不存在 |
| `FILE_ALREADY_EXISTS` | 409 | 文件已存在 |
| `FILE_TOO_LARGE` | 400 | 文件大小超过限制 |
| `INVALID_FILE_TYPE` | 400 | 不支持的文件类型 |
| `UPLOAD_EXPIRED` | 400 | 上传链接已过期 |
| `UPLOAD_FAILED` | 500 | 上传失败 |
| `DOWNLOAD_FAILED` | 500 | 下载失败 |
| `FOLDER_NOT_EMPTY` | 400 | 目录不为空 |
| `STORAGE_CONFIG_INVALID` | 400 | 存储配置无效 |
| `PERMISSION_DENIED` | 403 | 无权限访问 |

## 使用示例

### 上传文件

```bash
# 1. 初始化上传
curl -X POST http://localhost:8000/v1/file/initiate-upload \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{
    "parent_id": 0,
    "name": "document.pdf",
    "size": 1024000,
    "mime_type": "application/pdf"
  }'

# 2. 使用返回的 upload_url 上传文件（客户端直传）
# curl -X PUT {upload_url} -T document.pdf

# 3. 确认上传完成
curl -X POST http://localhost:8000/v1/file/confirm-upload \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{
    "id": 456
  }'
```

### 下载文件

```bash
# 1. 获取下载 URL
curl -X GET "http://localhost:8000/v1/file/download-url?id=456&expires_in=3600" \
  -H "Authorization: Bearer {token}"

# 2. 使用返回的 download_url 下载文件
# curl -O {download_url}
```

### 创建目录

```bash
curl -X POST http://localhost:8000/v1/file/create-folder \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{
    "parent_id": 0,
    "name": "Documents"
  }'
```

### 列出目录内容

```bash
curl -X GET "http://localhost:8000/v1/file/list?parent_id=0&page_size=50" \
  -H "Authorization: Bearer {token}"
```

---

**相关文档**：
- [即时通讯 API](../../message/api/im.md)

---

**更新时间**: 2026-06-09
