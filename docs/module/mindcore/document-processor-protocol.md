# 文档处理协议边界

本文记录 MindCore 对 HunyuanOCR、PaddleOCR、MinerU 和 TurboOCR 的协议建模方式。供应商响应只在适配器边界解码，之后必须投影为现有的 `DocumentParseResult`，再交给 MindCore 的父子分块、对象存储、向量索引和图谱流水线。供应商的 JSON、任务状态和坐标格式不能直接成为数据库结构。

## 选择原则

| Provider | 接入协议 | 主要用途 | 是否同步 | 当前运行状态 |
| --- | --- | --- | --- | --- |
| HunyuanOCR | 自部署 OpenAI-compatible HTTP `/models`、`/chat/completions` | 图片文字检测、文档图片结构化 Markdown/HTML/LaTeX | 是 | 已接入 Knowledge 图片 OCR 与结构化摄取 |
| PaddleOCR / PP-StructureV3 | 官方 Go SDK；自部署 HTTP `/ocr`、`/layout-parsing` | OCR、版面、表格、公式、图表 | 官方异步；自部署同步 | 已接入 Knowledge 图片和文档摄取 |
| MinerU | 官方批处理 API；自部署 HTTP `/file_parse` | PDF、Office、图片文档解析 | 官方异步；自部署同步 | 已接入 Knowledge 文档摄取 |
| TurboOCR | 自部署原生 gRPC `Health`、`Recognize`、`RecognizePDF` | 图片和 PDF OCR/解析 | 是 | 已接入 Knowledge 图片和 PDF 摄取 |

HunyuanOCR 与 TurboOCR 只提供自部署模式；PaddleOCR 与 MinerU 同时保留官方 API 和自部署模式。四种 Provider 都由统一 `internal/infra/parser.Service` 真实调用，不以“存在 DTO 或模板”代替运行接入。

## 统一坐标契约

所有进入 `DocumentParseResult.Blocks` 的坐标都必须经过
`internal/infra/parser/entity` 坐标转换层。数据库只保存 provider-neutral 的
`DocumentBlock.Locator["coordinate"]`，不保存 `bounding_box` 等供应商字段。

```json
{
  "coordinate_system": "page-normalized",
  "origin": "top-left",
  "unit": "ratio",
  "page": 2,
  "page_size": {"width": 2000, "height": 1000},
  "polygon": [[0.1, 0.1], [0.6, 0.1], [0.6, 0.6], [0.1, 0.6]],
  "bounds": [0.1, 0.1, 0.6, 0.6]
}
```

约定如下：

- 页码统一为 1-based，原点统一为左上角；
- 坐标统一为相对页面宽高的 `[0, 1]` 比例；
- 保留原始多边形，同时提供外接矩形 `bounds`；
- TurboOCR、PaddleOCR 的像素坐标必须提供页面尺寸；
- MinerU `content_list` 的 0–1000 坐标和 `model.json` 的 `[0,1]` 坐标分别转换；
- Hunyuan spotting 严格采用官方 `spotting_json` 的 0–1000 box；
- 坐标越界、页尺寸缺失或多边形非法时，解析结果失败，不写入不可比较的定位数据。
- 外部命令和所有 Provider 适配器完成转换后，Knowledge 摄取器在持久化前还会统一调用 `ValidateLocator`，禁止绕开转换层。

这样同一文档的证据定位、前端高亮、Neo4j evidence 和 Chunk locator 都只消费这一种格式；父子分块不会重新计算或改写坐标。

## 类型边界

### HunyuanOCR

HunyuanOCR 自部署通过 llama.cpp `llama-server` 或 vLLM 暴露 OpenAI-compatible 接口。MindCore 使用：

- `HunyuanChatRequest` / `HunyuanChatResponse` 建模聊天请求和响应；
- `HunyuanOCRMode` 区分 spotting、document parsing、general parsing、information extraction、translation；
- `NewHunyuanOCRRequest` 统一构造图片 data URL、模式提示词和字段抽取请求；
- `ocr` 图片摄取使用官方 `spotting_json` 提示词，只接受无前后缀的 JSON 数组、`box/text` 两个字段和 0–1000 范围 box；
- `document_parse` 文档图片摄取使用 document parsing 模式，保留模型输出的 Markdown、HTML 表格和 LaTeX 公式；HunyuanOCR 不把 PDF 字节伪装成图片输入；
- `HunyuanChatResponse.StructuredObject` 在写入统一结果前校验 JSON 对象，拒绝模型返回的非 JSON 文本；
- `/models` 使用 `HunyuanModelsResponse`，不再使用匿名结构或 `map[string]any`。

字段抽取仍以提示词和响应校验为主，不能把模型生成的 JSON 直接当作可信 schema。业务侧应保存原始文本到运行制品，解析后的字段只作为当前结果使用。

### PaddleOCR / PP-StructureV3

Paddle 官方模式使用官方 Go SDK 的异步作业协议；自部署模式使用 PaddleX `POST /ocr` 和 `POST /layout-parsing`。自部署请求用 `PaddleOCRRequest` / `PaddleLayoutParsingRequest`，所有可选开关使用指针，以保留“未传入”和“明确关闭”的区别。

供应商有两类坐标：

- `block_bbox`、`cell_box_list`、`rec_boxes` 可直接归一化为 `BoundingBox`；
- `dt_polys`、`rec_polys`、公式和印章坐标是多边形，保留 `[][][]float64`，不能压扁成矩形后丢失原始轮廓。

`PaddleFloatOrLabelMap` 专门处理既可以是一个数字、也可以是按版面标签配置的对象的参数，避免在 HTTP 客户端中散落 `any`。`PaddleStructureResult` 明确承接版面块、OCR、表格 HTML、公式和 Markdown 结果。

### MinerU

MinerU 官方模式申请上传 URL、上传原文件、轮询批次，再下载 `full_zip_url`；自部署模式调用 `/file_parse` 并要求 ZIP 结果。MindCore 对官方批处理分别使用：

- `MinerUTaskSubmitResponse`：只承接 `task_id` 和排队状态；
- `MinerUTaskStatusResponse`：承接状态、进度和错误；
- `MinerUTaskResultResponse`：承接 Markdown、content-list、middle.json、model.json 和原文件 URL；
- `MinerUContentListV2`：保留页面和内容类型，`content` 作为按 discriminator 变化的 `json.RawMessage`，不强行抹平成字符串；
- `MinerURequestOptions.Validate`：校验页码范围和解析模式。

下载到的 Markdown、content-list 和模型结果仍要先转换成 `DocumentParseResult.Blocks` 与 `DocumentAsset`，不能把 MinerU 的 `middle.json` 作为 MindCore 持久化表。MinerU content-list 的 bbox 固定按 0–1000 页坐标转换。

### TurboOCR

TurboOCR 上游 `ocr.proto` 已生成 Go client，响应按原生 protobuf 解码，再转换为 `DocumentParseResult`。`structured` 只提供基础 OCR；只有服务报告 `json_bytes` 且声明对应能力时，MindCore 才请求版面、阅读顺序、块、表格和公式。图片像素框以 MindCore 发送的原始图片宽高归一化；PDF 使用每页响应中的 width/height，不根据 OCR 引擎内部缩放尺寸猜测。

## 模块边界

解析代码只有两个 Go package：

```text
internal/infra/parser          # Service、路由、内置解析、Provider 与媒体执行
internal/infra/parser/entity   # Provider DTO、能力 DTO、输入分类与坐标值对象
```

`internal/data/knowledge_parser_resolver.go` 是唯一保留在 Data 层的解析适配代码：它查询租户隔离的 Integration/Capability、加载解密凭据，再通过 `CapabilityResolver` 把运行安全的 DTO 交给 parser。Knowledge 入库、缓存、Markdown/Asset 持久化、Block 到 Chunk 转换及索引仍属于 Data。多模态 Embedding 属于索引模型客户端，不进入 parser。

## 统一流水线

```text
Provider request DTO
        ↓
Provider response/task DTO
        ↓ 适配器校验、坐标归一化、错误映射
DocumentParseResult
        ↓
MindCore 父子分块 → Chunk
        ├─ 对象存储：Markdown 与制品
        ├─ Qdrant：Chunk / Entity / Relation 向量
        └─ Neo4j：实体、关系与 Chunk evidence
```

MindCore 不复制供应商任务表、版本表、向量表或图谱表。异步任务由 Hatchet 编排；每个 Chunk 的处理指纹决定是否需要重新解析、Embedding 或图谱抽取。

## 官方资料

- [HunyuanOCR 官方仓库](https://github.com/Tencent-Hunyuan/HunyuanOCR)
- [PaddleOCR PP-StructureV3 服务部署与结果](https://paddlepaddle.github.io/PaddleOCR/main/en/version3.x/pipeline_usage/PP-StructureV3.html)
- [PaddleOCR 官方 Go SDK](https://github.com/PaddlePaddle/PaddleOCR/tree/main/api_sdk/go)
- [MinerU API 快速使用](https://github.com/opendatalab/MinerU/blob/master/docs/en/usage/quick_usage.md)
- [MinerU 输出文件格式](https://opendatalab.github.io/MinerU/reference/output_files/)
- [TurboOCR 官方仓库](https://github.com/aiptimizer/TurboOCR)
