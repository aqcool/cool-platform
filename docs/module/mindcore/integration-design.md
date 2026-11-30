# MindCore 集成管理设计

集成管理是 MindCore 对外部 AI 能力的统一接入层。它管理“连接、凭据、可调用能力、调用事实”，不承担 Plugin/Tool、Knowledge、Database、Workflow 等业务资产的职责。

## 领域边界

- `integration` 表示租户配置的一条供应商连接。同一供应商可以配置多个账号；普通官方 Provider 使用模板固定 endpoint，自定义兼容 Provider 允许配置 endpoint。PaddleOCR、MinerU 同时提供托管 API 与开源自部署服务，通过 `endpoint_mode` 在同一模板内选择官方 API 或自部署端点；混元 OCR 与 TurboOCR 只提供自部署接入。
- `credential` 保存加密凭据。凭据不作为前端一级资源，只通过集成表单写入，查询只返回摘要。
- `integration_capability` 表示连接下可被 Agent、Workflow 或系统任务引用的具体能力。
- `integration_usage` 表示一次真实上游调用尝试，是使用量、成功率、延迟和费用统计的事实来源。
- Plugin/Tool、Knowledge、Database、Workflow 保持独立，不伪装成 Integration。
- 不建立无业务行为的路由、特征、格式、绑定、审计、任务或聚合中间表。

## 能力分类

Provider 模板声明供应商官方服务面，前端分类标签和筛选项直接由该结构生成，不能根据厂商品牌或模型名称临时猜测。`discoverable=true` 表示 MindCore 已有经过验证的执行适配器，可以发现并创建为运行能力；`discoverable=false` 只用于准确展示供应商的官方能力边界，不携带 `adapter_key`，也不能创建为运行能力。调用时从具体能力读取适配器，不在整条集成连接上保存含义过宽的 `driver_key`。

能力使用统一实体，按 `category + capability_type` 表达语义：

| category | capability_type | 典型计量 |
|---|---|---|
| `model` | `chat`、`embedding`、`rerank` | input/output/cached/reasoning/total tokens |
| `processor` | `asr`、`audio_event`、`ocr`、`document_parse`、`web_search` | 音频时长、字符数、页数、调用次数 |
| `generation` | `image_generation`、`video_generation`、`tts`、`music_generation`、`realtime_voice` | 图片数、视频数、音频时长、字符数 |

能力还可声明执行方式、输入输出模态、格式、特征和类型专属参数。能力实体不保留任意配置 JSON；新增稳定语义时直接增加明确字段。稳定引用为：

```json
{"integration_id":"123","capability_id":"456","model":"qwen-plus"}
```

`integration_id + capability_id` 是权威身份，`model` 只是便于展示和排障的快照。

## 生命周期

1. 用户选择后端注册的 Provider 模板并填写连接与凭据。
2. 官方模式使用模板固定 endpoint；自定义模式使用用户填写的 endpoint。非敏感配置和凭据均按模板 schema 校验，不能通过提交自定义 endpoint 覆盖未开放端点切换的 Provider。
3. 未保存配置先完成连接验证和能力发现，不提前写入草稿。
4. 用户只勾选实际需要启用的模型或能力；未选能力不创建，也不默认全选。
5. 最终确认时在同一事务中创建集成、凭据和已选能力。
6. 只有模板中 `discoverable=true` 且绑定真实适配器的服务可以创建能力；供应商已提供但 MindCore 尚未接入的服务只参与分类展示。
7. 保存后仍需显式启用；启用要求连接测试成功。验证时间仅用于审计，不会使健康连接自动失效。
8. Agent/Workflow 只选择已启用集成中的已启用能力。
9. 被 Agent、Multi-Agent 或 Workflow 引用的集成/能力不可删除。

## 调用统计

在能力适配器边界记录使用量；一次真实上游请求尝试写一行 `integration_usage`，失败也记录。不要在 Handler、Agent 回合或 Workflow 节点层猜测调用次数，因为一次业务运行可能触发多次模型调用。

事实至少包含：

- 归属：tenant、integration、capability、request、attempt、source。
- 结果：success/failure、错误码、provider request id。
- 模型：input/output/cached/reasoning/total tokens。
- 多媒体：image/video count、audio duration、character count、document page count。
- 观测：duration、trace/span、run/session/agent/workflow 标识。
- 费用：cost micros、currency；优先使用供应商返回的费用，否则只使用能力冻结的已确认人民币单价计算。

若供应商未返回费用，运行时会使用能力上保存的、已确认的人民币 `billing_rates` 按实际计量自动计算；计费声明缺少价格、币种不是人民币或计量为 0 时仍保持 0，不猜测价格。

当前统计直接基于事实表按时间范围聚合，提供今日、近 7 天、近 30 天和趋势查询。数据量证明需要时再增加汇总层，不预建聚合表。

## 前端信息架构

列表只展示能帮助选择和判断的字段：名称与 Provider、endpoint host、服务类型与数量、连接健康、启用状态、更新时间。详情使用弹窗，不使用占满页面高度的抽屉。

- 概览：连接、凭据摘要、测试与启停。
- 能力：发现、添加、编辑、启停、删除。
- 用量：今日/7 天/30 天总量及逐能力指标。

模型行不重复显示“OpenAI 兼容”“运行模型”等可由上下文推断的文案；页面不展示“集成实例、运行可用、可用模型、模型集成”一类无决策价值的统计卡片。弹窗、抽屉、选择器、表格和确认操作统一使用项目 shadcn-vue 组件。

新建集成使用三步向导：选择服务商、配置并验证连接、选择要启用的服务。服务商步骤按核实后的官方服务标签筛选；能力发现和最终创建只处理 `discoverable=true` 的已接入服务。服务选择默认不全选，至少选择一项才能创建；模型选择卡片展示类型、视觉输入、思考模式、上下文窗口、最大输出以及每百万 tokens 的输入/输出单价。

当前服务商矩阵逐项以官方 API 文档核验：OpenAI 与 Moonshot 包含联网搜索，智谱包含 GLM-Realtime，硅基流动包含其托管 OCR 模型；MiniMax 不声明官方文档未提供的通用 ASR。服务商具备但 MindCore 尚未实现调用协议的能力保持 `discoverable=false`，不能被发现或创建成运行能力。

模型候选目录由 Provider `/models` 与 [models.dev](https://github.com/anomalyco/models.dev) 的对应 Provider 模板合并生成；当 Provider 目录暂时不可用时，仍返回模板目录，避免编辑已保存集成时退化为手填模型 ID。连接测试仍单独校验当前账号与凭据是否可用。公共目录只提供结构化规格元数据；中国区服务商的价格不使用 models.dev 美元数据，改用服务商官方人民币价格的版本化本地快照。当前硅基流动快照采集自其官方价格页，日期为 2026-08-12。计费不再假定全部按 token：目录使用与 `integration_usage` 一致的结构化计量维度，分别声明输入/输出 token、请求次数、图片、视频、音频时长、字符数或文档页数，以及对应计价数量和可选人民币单价。分段价格因当前结构无法准确表达而不展示；官方金额未知时只声明计量方式，不伪造价格。没有可靠值的字段直接省略，不显示“待补充”或占位符，也不伪造视觉、思考、上下文、输出上限或价格。Embedding、Rerank、OCR 等类型在后端完成分类，前端只展示结构化结果。

## 文档服务接入

- PaddleOCR 在同一个模板中支持 AI Studio 官方 API 与 PaddleX 自部署端点。官方模式固定使用 `https://paddleocr.aistudio-app.com` 并要求 Access Token；自定义模式填写 PaddleX Serving 根地址，凭据按部署需要选填。服务清单覆盖 PP-OCRv5/v6、PP-StructureV3 与 PaddleOCR-VL。
- MinerU 在同一个模板中支持官方 Precision Extract API 与 `mineru-api` / `mineru-router` 自部署端点。官方模式固定使用 `https://mineru.net` 并要求 API Token；自定义模式填写服务根地址，通过 `GET /health` 验证，凭据按网关需要选填。服务清单覆盖 `pipeline`、`vlm` 和 `MinerU-HTML`。
- 混元 OCR 只连接 HunyuanOCR 自部署的 vLLM / llama.cpp OpenAI 兼容地址，API Key 按网关需要选填，并使用服务实际返回的模型 ID 或部署别名。
- TurboOCR 只连接自部署的原生 gRPC 服务，不提供 HTTP、官方模式、`endpoint_mode` 或 API Key 字段。端点接受 `host:port`、`grpc://host:port` 和 `grpcs://host:port`；连接验证调用 `OCRService.Health`。服务以 `UNAVAILABLE` 和 trailer `x-error-code=NOT_READY` 表示推理引擎尚未就绪，不把它误判为凭据错误。
- PaddleOCR 与 MinerU 均为异步任务，归入 `processor`，具体类型为 `ocr` 或 `document_parse`。服务由受控模板声明，不把无约束的供应商响应直接写入能力实体。
- 混元 OCR 通过 OpenAI 兼容 `/models` 和 `/chat/completions` 同步调用，同一部署模型发现为两个明确能力：`processor/ocr` 使用 spotting JSON，`processor/document_parse` 使用 document parsing 并输出 Markdown、HTML 表格和 LaTeX 公式。两者只接受图片输入，能力声明最大图像输入 `16K` Token、最大输出 `16K` Token。
- TurboOCR 从 `HealthResponse.response_mode` 与 `capabilities_json` 中读取 `build`、`layout`、`tables`、`formulas`、`autorotate` 和 PDF 模式。`json_bytes` 模式可暴露版面、阅读顺序、块、表格 HTML 和公式 LaTeX；`structured` 模式只暴露基础 OCR，不能虚报结构能力。上游四个 RPC 均为 unary，能力不得声明流式。像素和消息大小限制不映射成 Token 上限。
- 官方文档解析 API 通过读取一个确定不存在的任务验证网络与凭据；自部署 MinerU 使用 `GET /health`，PaddleX 使用服务根地址可达性探测，HunyuanOCR 使用 `/models` 验证连接并发现部署模型，TurboOCR 只调用 `OCRService.Health`。所有探测均不创建任务、上传文件或产生调用费用。自定义与自部署端点允许连接租户配置的内网地址，官方模式仍固定并校验官方公网地址。

TurboOCR 上游契约以其 [gRPC API](https://github.com/aiptimizer/TurboOCR/blob/main/docs/api/grpc.md)、[`ocr.proto`](https://github.com/aiptimizer/TurboOCR/blob/main/proto/ocr.proto)、[配置参考](https://github.com/aiptimizer/TurboOCR/blob/main/docs/build/config.md) 和 [Docker 部署说明](https://github.com/aiptimizer/TurboOCR/blob/main/docs/build/docker.md) 为准。项目固定 vendoring 已核对的 Proto 并生成 Go stub，不动态猜测 HTTP 响应。

## 私有媒体处理接入

私有媒体处理模板只支持自部署 HTTP 端点，并可连接租户配置的内网地址。能力发现可同时返回 `processor/asr`、`processor/audio_event` 以及具有 `text/audio/image/video` 输入模态的 `model/embedding`。MindCore 负责 FFmpeg 切片与知识资产，Integration 只负责模型推理；ASR、音频事件、视觉模型和多模态向量可分别绑定、更换和计量。协议与安全限制见 [media-processor-protocol.md](./media-processor-protocol.md)。

**更新时间**: 2026-08-17
