# Artifact API

制品索引归 MindCore；文件继续由既有 trpc Artifact Service 保存。个人列表、下载和历史同步仅允许当前租户的当前登录用户，不接受请求指定 tenant_id/user_id。

| Method | Path | Purpose |
|---|---|---|
| GET | `/v1/artifact/list` | 查询本人制品最新版本 |
| GET | `/v1/artifact/download` | 下载二进制文件 |
| GET | `/v1/artifact/versions` | 分页浏览同一制品的版本历史 |
| POST | `/v1/artifact/delete` | 逻辑删除单个版本或全部版本 |
| POST | `/v1/artifact/backfill` | 索引本人历史 S3 制品 |

HTTP 网关前缀为 `/mindcore`。List/Versions/Delete/Backfill 由 Proto 生成注册；Download RPC 没有 HTTP annotation，原生二进制 handler 以同一 operation 名接入 TrustedIdentityMiddleware 和授权策略，避免 JSON/base64 文件响应。

## 列表

参数：`page`（默认 1）、`page_size`（默认 20、上限 200）、可选 `keyword`（文件名）、`kind`（document/spreadsheet/presentation/image/audio/video/other）。分类以真实 MIME 为依据。

响应为 `items`、`total`。项目字段：`id`、`name`、`version`、`mime_type`、`size_bytes`、`session_id`、`agent_id`、`run_id`、`agent_name`、`source_session_id`、`storage_status`、`created_at`。int64 使用字符串；protobuf 默认零值可省略。

先排除 deleted，再按 `(tenant_id,user_id,app_name,scope,name)` 取最高剩余版本，再筛选与分页；默认生成时间、ID 倒序。`storage_status` 为 available/missing/deleted，空间列表不返回 deleted。`session_id` 是存储会话（可能含 Multi-Agent 分支）；`source_session_id` 只有通过当前租户、当前用户的 AgentRun 验证后才返回。来源 Agent 不再启用/发布时不返回名称，前端不展示来源对话入口。无法确认历史来源时保留为空。

## 下载

优先传 `id`。对话产物可传 `session_id` + `name`，可选 `version`（包含合法版本 0），未传版本取最新未删除版本；该形式使用当前租户的 mindcore namespace。旧 Workflow 制品通过已回填的索引 ID 下载。

成功返回实际文件 bytes、MIME、UTF-8 `Content-Disposition: attachment`，以及 `nosniff` 和 `private, no-store`。服务端限定 tenant_id + user_id；文件名来自索引，不能直接请求任意对象 Key。

索引不存在、已删除或越权返回 404 `ARTIFACT`；底层文件不存在返回 404 `ARTIFACT_MISSING` 并将索引标为 missing。存储不可用等其他错误直接传播。非法 ID/版本/缺少定位字段返回 400 `ARTIFACT_INVALID`。

## 版本历史与删除

GET `/v1/artifact/versions?id=<索引 ID>&page=1&page_size=20`。以本人任一索引版本定位同一 `(tenant_id,user_id,app_name,scope,name)`，返回 `items`、`total`，版本号倒序。分页规则同列表；版本 0 有效，零值可能省略。包含已删除和失效版本，供历史状态展示；这些版本不提供下载。

POST `/v1/artifact/delete`：`{"id":"<索引 ID>","all_versions":false}`。默认仅删除指定版本，`all_versions=true` 删除该文件身份的全部现存版本；返回 `deleted` 实际变更数量，重复删除为 0。非法 ID 返回 400，越权或未知 ID 返回 404。

删除将索引状态设为 deleted，保留索引墓碑和底层文件。当前 S3/内存协议在物理删除后可能重用版本号；保留底层版本保证旧对话中的精确引用不会指向后来生成的同名文件。因此删除不释放存储容量，也不提供恢复入口。删除最高版本后列表和未指定版本的加载会选取剩余最高版本；删除全部版本后文件从空间和运行时列举中移除。后续保存沿用底层计数，生成更高版本。运行时 LoadArtifact/ListVersions/ListArtifactKeys/DeleteArtifact 同样遵循逻辑删除边界。

历史同步只补齐缺失索引，唯一身份已存在时跳过，不能复活 deleted。文件丢失标记也不能覆盖删除墓碑。

## 历史同步

POST body `{}`，返回 `indexed` 新增数量。只支持已配置 S3；内存后端返回 400 `ARTIFACT_BACKFILL`，不会假装完成持久化回填。

扫描本人 `artifact/mindcore:<tenant>/<user>/`，按对象 metadata 恢复会话和文件名（identity_encoding=base64url，避免中文 HTTP metadata 被改写），旧键按既有 session/Multi-Agent 存储协议解析。索引唯一键保证重复同步幂等。AgentRun 精确文件引用可以补充来源；缺少证据时不猜测。

旧 Workflow 的 `mindcore-workflow` namespace 缺少租户段，因此只扫描数据库 WorkflowExecution 已证明属于当前租户和 operator 的 `workflow-<executionID>` 前缀。旧文件不搬迁，索引保留原 app_name 供下载。

制品成功保存后登记索引；登记失败向调用方传播，已保存对象可由历史同步恢复。空间卡片提供全部版本删除和版本历史入口，历史弹窗支持分页、精确版本下载、单版本删除和失败重试。

**更新时间**：2026-10-07
