# Knowledge API

Knowledge 使用当前三层模型：`Knowledge -> KnowledgeItem -> Chunk`。`Chunk` 是 PostgreSQL 中最小知识单元；向量索引固定写入 Qdrant，实体、关系和来源证据固定写入 Neo4j。异步摄取由 Hatchet 记录执行历史，MindCore 不建立任务表，也不提供旧后端兼容层。

## 数据边界

- `Knowledge`：知识库及摄取配置、模型绑定、自定义元数据 Schema。
- `KnowledgeItem`：文档、网页、手工内容、FAQ、Wiki、图片、音频或视频。
- `Chunk`：父子分块、文本或多媒体定位信息，以及外部索引使用的稳定 ID。
- 召回模式、TopK、阈值、重排和图谱检索参数保存于 Agent 的 `knowledge_config`，不保存在 Knowledge。
- 不提供文档版本、审核、摄取任务、SQL 向量索引或 Agent-Knowledge 关联表。
- 不接受已删除字段、旧 JSON 字符串或字段别名；旧知识数据不会迁移到当前接口。

## Knowledge

| Method | Path | Purpose |
|--------|------|---------|
| POST | `/v1/knowledge/create` | 创建知识库 |
| GET | `/v1/knowledge/detail` | 查询知识库 |
| POST | `/v1/knowledge/update` | 更新知识库及摄取配置 |
| GET | `/v1/knowledge/list` | 分页查询知识库 |
| POST | `/v1/knowledge/delete` | 删除知识库 |

`/v1/knowledge/list` 增加 `mine_only`（默认 false）。为 true 时只返回当前租户中 `owner_id=Claims.UserID` 的知识库，必须为有效 user subject；API Key/OAuth Client 不能通过此参数请求个人空间。前端不传 owner_id，现有列表分页、搜索和详情接口继续复用。本人拥有关系不替代详情/编辑接口的原有授权。

`type` 只接受 `corpus`、`faq`、`wiki`。`metadata_schema` 定义租户自定义字段；每个字段包含 `key`、`name`、`type`、`required`、`filterable`、`multiple` 和可选默认值。

`processing_config` 是强类型对象，包含 `parent_child`、`chunk_size`、`chunk_overlap`、`parent_chunk_size`、`graph` 和 `media`。`graph` 可声明实体类型、实体属性、关系类型、方向、允许的起止实体类型、关系属性、先验权重、抽取指令和示例；未知类型、重复 key、无效端点或属性类型会在写入前被拒绝。`media` 控制语言、匿名说话人、技术分片、视频场景、关键帧、视觉描述、音频事件、多模态索引和检索语义窗口。`model_bindings` 只包含 `embedding`、`vision`、`asr`、`ocr`、`graph_extract`、`document_parse`、`audio_event`、`multimodal_embedding`；视频由 ASR+视觉+多模态向量编排解析，不接受 `video_generation` 绑定。

创建和更新均按知识库类型校验能力，不只校验引用格式：

| 类型 | 必选 | 可选 |
|---|---|---|
| `corpus` | Embedding；启用媒体时必须选择 ASR | Vision、ASR、OCR、Document Parse、Audio Event、Multimodal Embedding；启用对应增强项时能力变为必选；启用图谱时必须选择 Graph Extract |
| `faq` | Embedding | 启用图谱时必须选择 Graph Extract |
| `wiki` | Embedding | 启用图谱时必须选择 Graph Extract |

每个绑定必须属于当前租户，Integration 必须为 active/healthy，Capability 必须为 active 且分类、能力类型和输入模态与字段一致。开启多模态索引时，`multimodal_embedding` 必须同时支持 `text`、`audio`、`image`；视频场景实际使用音频区间和 `media_scene_frames` 多帧画面，不要求原始视频输入或视频生成能力。关闭图谱时 `graph_extract` 必须为空；类型不支持的绑定会直接返回 `KNOWLEDGE_INVALID`。

## KnowledgeItem

| Method | Path | Purpose |
|--------|------|---------|
| POST | `/v1/knowledge/item/create` | 创建手工或引用内容 |
| POST | `/v1/knowledge/item/upload` | Multipart 上传文件 |
| GET | `/v1/knowledge/item/detail` | 查询内容详情 |
| POST | `/v1/knowledge/item/update` | 更新内容、父级和自定义元数据 |
| GET | `/v1/knowledge/item/list` | 分页查询内容 |
| POST | `/v1/knowledge/item/delete` | 删除内容 |

`kind` 只接受 `document`、`web`、`manual`、`faq`、`wiki`、`image`、`audio`、`video`。创建或上传后服务端写入 `pending`，并将稳定的 `knowledge_id/item_id` 交给 Hatchet 摄取工作流；`hatchet_run_id` 仅保存外部运行标识。

上传使用 `multipart/form-data`：

- `knowledge_id`：必填。
- `kind`：必填。
- `file`：必填。
- `title`：可选，默认使用文件名。
- `custom_metadata`：可选 JSON 对象。

## Chunk

| Method | Path | Purpose |
|--------|------|---------|
| POST | `/v1/knowledge/chunk/create` | 创建 Chunk |
| GET | `/v1/knowledge/chunk/detail` | 查询 Chunk |
| POST | `/v1/knowledge/chunk/update` | 更新 Chunk |
| GET | `/v1/knowledge/chunk/list` | 查询 Item 下的 Chunk |
| POST | `/v1/knowledge/chunk/delete` | 删除 Chunk |

`parent_id` 表达父子分块。`locator` 保存页码、时间段、画面区域等定位信息；`artifacts` 保存解析产物引用和阶段处理指纹；`metadata` 保存 Chunk 级扩展数据。Qdrant 与 Neo4j 均以 `tenant_id + knowledge_id + item_id + chunk_id` 作为外部载荷中的稳定归属信息。

当前摄取器已经完成文本来源、内置文档解析、HunyuanOCR/PaddleOCR/TurboOCR 图片 OCR、HunyuanOCR 文档图片结构化解析、PaddleOCR/MinerU/TurboOCR 文档解析、父子分块、Embedding、图谱抽取和 Chunk 级增量索引。解析执行统一收口在 `internal/infra/parser`，Knowledge Data 层只做能力解析与结果持久化。UTF-8 文本/Markdown 直接进入分块器；没有 `document_parse` 绑定时，Office 由进程内 `anydoc-go` 完整输出 Block/Note/Asset 关联，PDF 由 pdf-inspector CLI 输出逐页 Markdown 和 OCR 页，有绑定时调用对应 Processor；图片绑定 `document_parse` 时优先执行结构化解析，否则使用 `ocr`。所有结构块坐标先在 Provider 适配器中归一化，再在摄取持久化边界统一校验，只保存 `page-normalized/top-left/ratio`。PaddleOCR 与 MinerU 支持官方和自部署模式；HunyuanOCR 与 TurboOCR 只支持自部署。没有相应绑定时图片和需 OCR 的 PDF 明确失败。

音频和视频由 MindCore 本地 FFmpeg 探测与切片，再调用租户绑定的私有 ASR、视觉、音频事件和多模态向量能力。音频保留 `media_audio` 标准音轨，视频额外保留浏览器可播放的 `media_preview` MP4；视频场景保留多帧 `media_scene_frames` 制品、帧时间与前后邻接。时间起止同时投影到 Chunk 的可索引列，旧数据在服务启动时分批补齐。文本/媒体向量按最终 top-k 有界扩大候选池，融合后由 PostgreSQL 应用状态、元数据、去重和 Token 预算，再按 seed 时间范围扩展同一 Item 的邻近片段。Agent Knowledge 的“画面复核”独立于文本重排，可设置复核 1–20 个候选；一次查询只解析一次 Knowledge `vision` 绑定，最多 3 路并发、总上限 30 秒。部分失败时保留其他候选并写入 `visual_verification_status`，全部失败才中止查询。Embedding、rerank、vision、graph 和媒体处理调用分别以 `knowledge_model` / `knowledge_media` 写入 Integration usage，并关联 trace/span。阶段指纹保证单独更换视觉、事件或媒体向量能力不会重复 ASR。

## 删除语义

删除 Knowledge、KnowledgeItem 或 Chunk 会先删除 PostgreSQL 中对应的当前业务数据，并提交确定范围的 Hatchet 清理运行。Hatchet worker 按 `tenant_id + knowledge_id + item_id + chunk_id` 删除 Qdrant 向量和 Neo4j evidence；外部清理是最终一致的，删除 API 成功只表示 PostgreSQL 当前事实已删除，不能伪装成外部存储已经同步完成。

**更新时间**: 2026-08-27
