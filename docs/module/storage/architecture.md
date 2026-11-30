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
    │   ├── file/            # 文件管理、上传模型、对象存储契约和领域错误
    │   └── biz.go           # 文件用例的 Wire ProviderSet
    ├── data/                # 数据访问 + ENT
    │   └── ent/schema/
    │       ├── file.go
    │       └── tenant_storage_config.go
    └── server/              # 服务器配置
```

文件、目录、上传确认和分片上传共用文件资源生命周期，集中在 `biz/file` 包内。Service 和 Data 直接引用该包的用例、模型及仓储契约，根 `biz` 只负责注入组装。

## 业务逻辑

### 核心功能

| 功能 | 说明 |
|------|------|
| 文件上传 | 预签名 URL 直传 S3，支持分片上传 |
| 文件下载 | 预签名 URL 下载，支持租户与权限控制 |
| 目录管理 | 文件夹创建、删除、层级管理 |
| 文件可见性 | private/tenant/public 三级可见性 |
| 租户存储配置 | 支持租户自定义 S3 配置（通过 Core gRPC 获取） |

### 文件可见性

| 级别 | 说明 |
|------|------|
| `private` (1) | 私有，仅上传者或经业务授权的调用方访问 |
| `tenant` (2) | 租户内可见，当前租户成员可访问 |
| `public` (3) | 公开，可供租户配置与外部素材复用，但仍受租户边界约束 |

租户隔离优先于可见性检查：任一租户的文件（含 `public`）均不可跨租户作为其他租户的文件直接访问。

### 稳定资源引用规则

Storage 将「文件元数据」、「持久化业务引用」与「运行时临时访问」分层解耦：

| 场景 | 持久化引用方式 | 说明 |
|------|----------------|------|
| 公开/租户素材（Logo、品牌图、封面等） | `s3://bucket/object_key`（或公网 CDN URL） | 稳定 URI；前端通过 `web/src/composables/useAccessUrl.ts` 的 `buildStorageUri()` 构造、`buildAccessUrl()` 转浏览器访问地址 |
| 私有文件（私密附件、受控文档等） | `file_id` | 仅持久化文件 ID，访问时经后端鉴权再签发临时链接 |
| 运行时预览/下载 | `download_url` | 短期预签名 URL，带时效与签名，**禁止持久化到配置项或业务表** |

前端约束：
- `FileChooser` 必须按场景显式声明输出模式：`asset` 模式输出 `s3://bucket/object_key`，`private` 模式输出 `file_id`，禁止将 `download_url` 作为保存值。
- 稳定 URI 与公开预览地址解析统一收口在 `web/src/composables/useAccessUrl.ts`（`buildStorageUri` / `buildAccessUrl` / `normalizeUrl` / `usePreviewPrefix`），私有下载调用 `web/src/api/storage/v1/file.ts`（`getDownloadUrl` / `batchGetDownloadUrls`），不得在组件内重复拼接 `s3://` 或封装平行工具函数。

### 安全与配置边界

- **上传文件名路径穿越清洗**：`InitiateUpload` / `InitiateMultipartUpload` 通过 `sanitizeObjectKeyFileName` 剥离路径分隔符（`/`、`\`）与 `..` 路径段，按 `<tenantID>/<parentID>/<uuid>-<safeName><ext>` 生成租户隔离的对象键。
- **预签名下载租户归属校验**：`GetDownloadUrl` 与 `BatchGetDownloadUrls` 签发预签名链接前，先拒绝空值、前导 `/`、`\`、`..` 及 NUL 字节的非法 `object_key`，再优先查询 `file` 表校验 `file.TenantID == tenantID`；对未入库的历史/外部对象，非超级管理员必须严格满足 `<tenantID>/` 前缀，否则返回租户隔离错误。
- **批量下载并发限流**：`BatchGetDownloadUrls` 使用信号量将并发签发预签名 URL 的上限限制为 `10`（`maxBatchDownloadConcurrency = 10`），并支持 `context` 取消与 goroutine panic 恢复。
- **公网预签名端点配置（`STORAGE_PUBLIC_ENDPOINT`）**：配置项 `s3.public_endpoint`（容器部署默认由环境变量 `STORAGE_PUBLIC_ENDPOINT` 注入，默认 `localhost:9000`）用于构造独立的 `presignClient` 签发供浏览器直传/下载的预签名 URL；未配置时回退使用内部 `s3.endpoint`。

### 认证与授权

- 普通 Storage API 从 Gateway 写入的可信身份（内部 JWT）恢复 `authn.Claims`，并按权限码执行用户 Casbin 或 API Key/OAuth Client Scope 授权。
- Storage 通过 `CoreConfigClient` 调用 Core gRPC（`ConfigurationService.GetTenantStorageConfig`）拉取租户存储配置时，经 `pkg/middleware.InternalJWTClientMiddleware("storage", "")` 自动携带内部服务 JWT 鉴权。
- 公开的同源预签名对象代理不携带平台身份，其 AWS 签名协议由对象存储验证。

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
| `/v1/file/download-url` | GET | 按 `object_key` 获取预签名下载 URL |
| `/v1/file/batch-download-urls` | POST | 按 `object_keys` 批量获取下载 URL（并发上限 10） |
| `/v1/file/create-folder` | POST | 创建文件夹 |
| `/v1/file/delete` | POST | 删除文件 |
| `/v1/file/multipart/*` | POST | 分片上传相关 |

---

**更新时间**: 2026-11-27
