# Storage 服务

文件存储服务，负责文件上传下载、目录管理、S3 对象存储集成。

## 架构

```
app/storage/
├── cmd/storage/            # 应用入口
├── configs/                 # 配置文件
└── internal/
    ├── service/             # HTTP/gRPC 处理
    ├── biz/                 # 业务逻辑
    │   ├── file.go         # 文件管理
    │   ├── s3_client.go    # S3 客户端接口
    │   ├── tenant_storage_config.go # 租户存储配置
    │   └── interfaces.go   # 接口定义
    ├── data/                # 数据访问 + ENT
    │   └── ent/schema/
    │       ├── file.go
    │       └── tenant_storage_config.go
    └── server/              # 服务器配置
```

## 业务逻辑

### 核心功能

| 功能 | 说明 |
|------|------|
| 文件上传 | 预签名 URL 直传 S3，支持分片上传 |
| 文件下载 | 预签名 URL 下载，支持权限控制 |
| 目录管理 | 文件夹创建、删除、层级管理 |
| 文件可见性 | private/tenant/public 三级可见性 |
| 租户存储配置 | 支持租���自定义 S3 配置 |

### 文件可见性

| 级别 | 说明 |
|------|------|
| `private` (1) | 仅上传者可访问 |
| `tenant` (2) | 租户内可访问 |
| `public` (3) | 公开，但仍受租户边界约束 |

### 文件引用规则

| 场景 | 引用方式 |
|------|----------|
| 公开/租户素材 | `s3://bucket/object_key` 稳定 URI |
| 私有文件 | `file_id` |
| 临时访问 | `download_url`（运行时生成，有时效性） |

## 数据库设计

| 表名 | 说明 |
|------|------|
| `file` | 文件元数据（id, name, size, mime_type, object_key, parent_id, visibility, tenant_id） |
| `tenant_storage_config` | 租户存储配置（S3 endpoint, bucket, credentials） |

## API

| 接口 | 方法 | 说明 |
|------|------|------|
| `/v1/file/list` | GET | 文件列表 |
| `/v1/file/detail` | GET | 文件详情 |
| `/v1/file/initiate-upload` | POST | 初始化上传（获取预签名 URL） |
| `/v1/file/confirm-upload` | POST | 确认上传完成 |
| `/v1/file/download-url` | GET | 获取下载 URL |
| `/v1/file/batch-download-urls` | POST | 批量获取下载 URL |
| `/v1/file/create-folder` | POST | 创建文件夹 |
| `/v1/file/delete` | POST | 删除文件 |
| `/v1/file/multipart/*` | POST | 分片上传相关 |

---

**更新时间**: 2026-05-17 03:18:00