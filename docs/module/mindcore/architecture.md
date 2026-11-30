# MindCore Architecture

MindCore is the AI capability layer for Cool Platform. It keeps business assets and runtime audit records, while delegating session and message history to `trpc-agent-go/session`.

## Scope

MindCore keeps these core modules:

| Module | Responsibility |
|--------|----------------|
| Integration | Model and external capability configuration. Models come from Integrations, not a separate model-provider module. |
| Agent | Runnable AI entity with prompt, model, resource bindings, skills, planner config, and runtime entry. |
| Workflow | Coze/VueFlow JSON DAG definition, execution, node traces, and graph compatibility checks. |
| Plugin / Tool | OpenAPI/tool definitions, tool invocation, OAuth when needed, and execution audit. |
| Knowledge | Knowledge bases, documents, chunks, retrieval, and Workflow/Agent runtime access. |
| Database | Managed data tables, query/write operations, and audit logs. |
| Session | HTTP session facade backed by `trpc-agent-go/session`; MindCore does not own conversation/message tables. |
| Evaluation | Eval sets, cases, run results, and trace-linked evaluation records. |
| Favorite / Artifact | Current-user resource relations and searchable artifact metadata; bytes remain in the existing trpc Artifact backend. |

MindCore does not keep Coze C-end features such as App/Project, folder playground, drafts, history versions, versioned publish records/online connectors, shortcut commands, or MindCore-owned conversation/message storage. Agent publication and tenant-default selection are direct states on the current record.

## Backend Layers

通用出站 HTTP 校验、DNS 固定拨号与响应体限流已统一收口在 `pkg/security/outbound_http.go`：
- 覆盖模型、模型目录、文档、媒体、混元 OCR 适配器，以及 **4 处业务出站 HTTP 调用**（Workflow HTTP 节点 `internal/infra/workflow/nodes/http.go`、Plugin 工具执行 `internal/infra/plugin/httpclient/do.go`、Plugin OpenAPI 远端导入 `internal/infra/plugin/convert/convert.go`、Plugin OAuth Token 交换/刷新 `internal/data/plugin_oauth_repo.go`）。
- 通过 `COOL_ALLOW_PRIVATE_OUTBOUND`（默认 `false`）控制是否允许政企内网私有网段出站；**无论开关是否开启，永远封锁本机回环/未指定/多播、链路本地与云元数据（`169.254.0.0/16`、`metadata.google.internal`、`metadata.goog`）以及平台内部服务名**（`localhost`、`host.docker.internal`、`gateway`、`core`、`mindcore`、`storage`、`message`、`postgres`、`redis`、`qdrant`、`neo4j`、`etcd`、`hatchet*`、`rustfs`/`minio` 等及 `*.localhost`/`*.internal`）。
- 禁用环境代理、限制重定向最多 5 次且逐跳校验，并通过 `ReadBodyWithLimit` 统一将出站响应体上限控制在 `10MB`（`DefaultMaxOutboundBodyBytes`）。

模型目录（`internal/infra/integration/impl/model_catalog.go`）支持离线与容错退避：设置 `COOL_OFFLINE_MODE=true` 时跳过外网 `models.dev` 刷新、仅使用内置目录；联网刷新失败后进入 **10 分钟冷却期**（`modelCatalogFailureCooldown = 10m`），避免断网或内网环境下的频繁重试。

The service follows the project-wide Kratos layering:

| Layer | Path | Rule |
|-------|------|------|
| Service | `app/mindcore/internal/service` | HTTP adapters plus the internal Voice gRPC adapter only. |
| Biz | `app/mindcore/internal/biz` | Tenant-aware business rules, runtime assembly, validation. |
| Data | `app/mindcore/internal/data` | ENT repositories and persistence. No runtime orchestration logic. |
| Infra | `app/mindcore/internal/infra` | Agent runtime, Workflow engine, integrations, tools and parser. Code execution uses trpc-agent-go CodeExecutor. |

## Runtime Flow

Agent execution builds an Agent runtime from persisted Agent config and bindings, then chooses one of three paths:

1. Entry Workflow exists: inject Agent runtime variables and run the Workflow engine.
2. No entry Workflow: run the trpc-agent-go backed autonomous Agent path.
3. Multi-Agent mode: `internal/infra/agent` strictly parses the persisted graph, schedules each topological layer concurrently, cancels sibling branches on failure, and deterministically merges results in authoring order. Biz resolves tenant-scoped resources for each node and projects the result into AgentRun and Session.

All three paths write run/session evidence and expose traceable results through HTTP.

`internal/infra/agent` owns the shared Agent runtime: model construction, bound Plugin/Workflow/Database tools, Knowledge projection, Planner, Skill, Session, CodeExecutor, Artifact, multi-Agent graph scheduling and trpc event projection. Direct Agent runs and Workflow Agent nodes both call this package. `internal/infra/workflow/adapter` only supplies Workflow providers plus the tenant-scoped Integration model resolver; it no longer owns the general Agent runner.

Concrete infrastructure constructors are registered in MindCore's existing `internal/data.ProviderSet`; Biz constructors depend on the runtime contracts they consume. Plugin HTTP/OAuth request execution and external database connection probes therefore live under `internal/infra`, not in use cases. Managed database record mutations cross one Data method, lock the tenant-scoped DatabaseSource aggregate root, and apply the complete replacement in one ENT transaction.

The user-facing `/workspace` is outside the administration layout. It uses the existing Agent and Session APIs: `/workspace` resolves the explicit tenant default, `/workspace/apps` lists active published Agents, and `/workspace/agents/:agentId/chat` binds one Agent to its trpc-agent-go sessions. No separate App API or compatibility route is introduced.

Workflow execution keeps the Coze/VueFlow JSON DAG format. Nodes can call LLM, plugins/tools, knowledge retrieval, database operations, code execution, and nested workflow capabilities as they are implemented.

Knowledge normalization is implemented behind the single `internal/infra/parser.Service` facade. Provider execution, AnyDoc, pdf-inspector, FFmpeg, ASR and audio-event calls live in `internal/infra/parser`; provider wire contracts, capability DTOs and canonical coordinates live in `internal/infra/parser/entity`. `internal/data` only resolves tenant Integration credentials and owns source hydration, parse-result persistence, parent-child chunking, object-storage references, Qdrant indexing and Neo4j evidence. UTF-8 text and Markdown go directly to the chunker. Office/OpenDocument/RTF/EPUB/CSV are parsed in-process through [`anydoc-go`](https://github.com/aqcool/anydoc-go), a Go → cgo → Rust static bridge that preserves AnyDoc blocks, notes, embedded bytes and image-to-asset IDs without Node.js, subprocesses or conversion files. PDF remains a separate `pdf2md --json --pages` route from pdf-inspector, so only PDF uses a bounded temporary input file. A Corpus may bind a `document_parse` Integration to replace the built-in route; every route still projects into the same block/artifact contract.

Audio and video follow the same ownership boundary. MindCore uses local FFmpeg/ffprobe for bounded temporary files, standardized audio, browser-compatible MP4 previews, technical shards, scene boundaries and ordered keyframes. Tenant-bound ASR, vision, audio-event and multimodal-embedding Integrations form the VideoRAG pipeline; video-generation capabilities are intentionally excluded, and the multimodal embedding contract requires text, audio and image because video scenes are represented by audio ranges plus contact sheets. Each scene stores a multi-frame contact sheet plus frame timestamps and deterministic previous/next edges. Timeline bounds are projected into indexed Chunk columns and backfilled for existing rows. Retrieval uses a bounded over-fetch from the text/media Qdrant channels, applies authoritative PostgreSQL filtering, and queries same-item neighbours by indexed seed time ranges. Agent Knowledge visual verification is independent from text reranking, resolves the Knowledge vision capability once per query, and verifies only the configured top candidates with bounded concurrency. Partial visual failures are retained as result status while a complete visual-stage failure stops the query. Model and media calls write Integration usage linked to their trace/span. Cross-video semantics remain in Neo4j through knowledge-scoped canonical entity keys. No official VideoRAG service runs in the platform. See [media-processor-protocol.md](./media-processor-protocol.md).

## Biz & Infra Package Boundaries

The Biz layer aligns 1:1 with `internal/service/` by default; only large domain aggregates split into same-name subpackages:

- Root `internal/biz/` (`package biz`): `database.go`, `evaluation.go`, `prompt_template.go`, `favorite.go`, `artifact.go`, `session.go`, `skill.go`, `skill_files.go`, `resource.go`, and root `ProviderSet`.
- `biz/agent/`: Agent assets, runtime orchestration, chat streams and run records.
- `biz/workflow/`: Workflow assets, execution, stream projection and execution-result conversion.
- `biz/knowledge/`: Knowledge assets, ingestion contracts, retrieval rules and document/media parsing contracts.
- `biz/integration/`: Integration configuration, capabilities, credentials and usage queries.
- `biz/plugin/`: Plugin tools, API schemas, debugging and OAuth.
- `biz/query/`: Shared list-query pagination and filter options without domain dependencies.

Root `package biz` does not import domain subpackages (Evaluation delegates to Agent/Workflow via thin runner interfaces bound in `cmd/mindcore/wire.go`), preventing circular dependencies. External Knowledge drivers (OpenAI-compatible ModelClient, MediaEmbeddingClient with SSRF-hardened outbound HTTP, optional Qdrant vector driver, optional Neo4j graph driver) live in `internal/infra/knowledge/`, keeping `internal/data/` focused on ENT repositories, PostgreSQL vector/graph persistence, caches and data assembly.

## Session Boundary

MindCore does not own conversation or message facts. Session state, event history, summary and message-like records are stored through `trpc-agent-go/session`.

The MindCore Session API is a thin business facade for runtime visibility and integration with the existing gateway/frontend.

## Data Boundary

Current data ownership is documented in [database.md](./database.md). Important boundaries:

- `agent`, binding tables, workflow/run/trace tables are MindCore business assets. `ReplaceAgentBindings`（`internal/data/agent.go`）与 `replaceFields`（`internal/data/database.go`）均在单次 ENT 数据库事务内原子执行删旧插新，失败自动回滚。
- Knowledge business facts live in PostgreSQL `knowledge`, `knowledge_item`, and `chunk`. By default, both vector retrieval (`knowledge_vector_point`, switchable via `KNOWLEDGE_VECTOR_BACKEND=postgres|qdrant`) and LightRAG-style entity/relation/evidence graph retrieval (`knowledge_graph_entity`, `knowledge_graph_relation`, `knowledge_graph_evidence`, switchable via `KNOWLEDGE_GRAPH_BACKEND=postgres|neo4j`) also run natively on PostgreSQL, making Qdrant and Neo4j optional external scale-out backends. Hatchet owns asynchronous ingestion history when enabled, falling back to a bounded in-process worker when disabled.
- Knowledge source cleanup is dispatched as a Hatchet operation. When a run is scheduled, the worker removes vector/graph projections and then the source object; when Hatchet is disabled or enqueueing fails, the source object keeps the existing synchronous cleanup fallback. `storageServiceUploader.DeleteObject`（`internal/data/storage_service_uploader.go`）已接入 Storage 删除接口（`POST /v1/file/delete`，按 `file_id` 或反查 `object_key` 对应 `file_id`），并通过 `X-Internal-Token` 携带内部服务 JWT 鉴权。
- Parsed Markdown and embedded assets live in object storage and are referenced from Item/Chunk artifacts; parser output does not create another relational model.
- `memory_variable`, `variable_schema`, `prompt` and `shortcut_command` are legacy Coze-era tables and are not part of the MindCore AI middle-platform data model.
- `conversation` and `message` are not part of the MindCore data model.

## API Boundary

Public routes should focus on the AI middle-platform lifecycle:

- Agent create/update/list/run.
- Workflow create/update/run/trace.
- Integration model/config management.
- Plugin/Tool, Knowledge, Database CRUD and runtime access.
- Session/Evaluation visibility.

MindCore exposes Agent, Workflow, Plugin, Knowledge, Integration, Database, Session, Evaluation, PromptTemplate and Skill over HTTP only; no gRPC service is registered until a real RPC consumer exists.

HTTP 授权策略（`app/mindcore/internal/service/authz_policy.go`）采用 **Fail-Closed** 模型：
- `PublicHTTP` 仅包含 MindCore 自有的协议回调 `/v1/oauth/callback`，不继承 Core 的登录或 OIDC 公共路径。
- `AuthenticatedHTTP` 显式登记按 `UserID + TenantID` 隔离的用户个人态与工作台运行入口（个人收藏 `/v1/favorite/*`、个人制品 `/v1/artifact/list|versions|delete|download`（不含管理端点 `/v1/artifact/backfill`）、个人会话 `/v1/session/*`、工作台对话与运行记录 `/v1/agent/chat|run|recently-edit` 与 `/v1/agent-run/*`、工作流运行与控制 `/v1/workflow/run|run-stream|cancel-run|pause-run|resume-run|run-trace`、个人级插件 OAuth 状态 `/v1/oauth/status|revoke|save-token|exchange|confirm-info|confirm`），仅允许用户主体并强制租户上下文；API Key 与 OAuth Client 不可进入此路径。
- 其余所有管理面及未登记端点落入 `Authorized` Fail-Closed Fallback，必须命中具体 RBAC 权限码或 API Key/OAuth Client Scope，否则直接拒绝。

The native multipart upload handler is registered through the Kratos router and explicitly enters the same middleware chain as generated handlers. `/v1/oauth/callback` does the same.

Deprecated C-end routes and unused gRPC services must stay unregistered. Server registration tests assert both boundaries.

## References

- Runtime target: [runtime-target.md](./runtime-target.md)
- Database model: [database.md](./database.md)
- Private media processor protocol: [media-processor-protocol.md](./media-processor-protocol.md)

## Workspace personal resources

`/workspace/space` contains real, independently paginated artifact, favorite and owned-knowledge lists. It is a frontend entry point, not a new backend service. Favorite/Artifact use the existing MindCore Service → Biz → Data layers and current-user Claims; owned knowledge adds mine_only to the existing API.

Artifact persistence is decorated at the existing trpc Artifact Service boundary: successful saves register metadata, while existing S3/in-memory implementations keep file ownership. Agent and Workflow Code outputs use the tenant namespace mindcore:<tenant>. Code artifact.created events carry the actual file name, version and session (including Multi-Agent branches), allowing conversation cards to download through the same authenticated binary endpoint.

Artifact history lists all indexed versions, including deleted/missing states, with pagination. Deletion tombstones one version or all versions of the owned storage identity. The decorator filters deleted versions from runtime loads and enumeration, retaining underlying bytes to prevent storage version number reuse. Workspace download rejects deleted versions; backfill and missing-file updates preserve tombstones. The space UI provides history, exact-version download and confirmed deletion.

Historical S3 backfill stays within proven user/tenant storage prefixes. The older Workflow namespace is indexed only through user/tenant-owned WorkflowExecution records. Metadata stores the original namespace; bytes are not moved. Returning to a source conversation requires an owned AgentRun and an available published Agent; uncertain historical sources remain empty.

Workspace resource detail is read-only and reuses Knowledge/KnowledgeItem, Skill and PromptTemplate APIs. Existing library pages remain the management entry points. Favorites store relations only, resolve current availability in batches, and retain invalid relations for removal. List/search/filter/error/empty states use API facts, including protobuf default values.

API contracts: [Favorite](api/favorite.md), [Artifact](api/artifact.md), [Knowledge](api/knowledge.md). ENT schema creation includes the two metadata tables through the existing startup process.
