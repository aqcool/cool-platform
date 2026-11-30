# Integration API

集成管理 API 以 Provider 模板、集成、能力和用量为四组资源。所有资源均按认证上下文中的租户隔离，ID 在 JSON 中使用字符串表达以避免 JavaScript 精度损失。

## Provider 模板

```http
GET /v1/integration/template/list?keyword=&category=&service_types=
```

模板由后端注册表提供，包含 `key`、`provider_key`、`definition_version`、`default_endpoint`、能力分类、结构化的 `config_schema` / `credential_schema`，以及核实后的官方 `services`。每个 service 返回闭集枚举 `type`、派生 `category` 和 `discoverable`；`discoverable=true` 表示 MindCore 已有可执行适配器并允许发现、创建该能力，`false` 表示只用于供应商分类，不会产生运行能力。内部适配器名称不会作为 Provider 级字段暴露。`service_types` 可重复提交并按 OR 过滤，前端据此生成服务商标签和分类筛选。

服务类型闭集为：`chat`、`embedding`、`rerank`、`image_generation`、`video_generation`、`asr`、`tts`、`ocr`、`document_parse`、`web_search`、`music_generation`、`realtime_voice`。没有真实适配器的官方服务可以出现在模板响应中，但必须为 `discoverable=false`，且创建接口会拒绝将其写成能力。

服务商矩阵以供应商官方 API 文档为准，不把“兼容 Chat Completions”误当成供应商的完整能力范围。OpenAI、Moonshot 的联网搜索、智谱的实时音视频和硅基流动托管 OCR 均会参与模板分类；在对应执行适配器完成前保持不可发现、不可创建。

具有 `default_endpoint` 的普通官方 Provider 固定使用模板地址，创建、更新和未保存连接测试都会忽略客户端提交的其他 endpoint。无默认地址的自定义兼容模板允许客户端填写 endpoint；显式声明 `endpoint_mode` 的模板（当前为 PaddleOCR、MinerU）在 `official` 模式使用模板地址，在 `custom` 模式使用提交的自部署 endpoint。混元 OCR 只接入 HunyuanOCR 自部署的 OpenAI 兼容服务，必须填写服务地址，API Key 按自部署网关要求选填；每个部署模型可发现 `ocr` spotting 与文档图片 `document_parse` 两类能力。TurboOCR 只接入自部署原生 gRPC 服务，端点为 `host:port`、`grpc://host:port` 或 `grpcs://host:port`，不包含 HTTP、官方模式、`endpoint_mode` 或凭据字段。

## 集成

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/v1/integration/list` | 按状态、健康、能力分类和关键词分页查询摘要 |
| GET | `/v1/integration/detail?id=` | 查询集成、凭据摘要和能力 |
| POST | `/v1/integration/create` | 从 `template_key` 原子创建集成、凭据和已选能力 |
| POST | `/v1/integration/update` | 更新连接；不传 credential 表示保留现有凭据 |
| POST | `/v1/integration/delete` | 软删除未被引用的集成 |
| POST | `/v1/integration/test` | 测试已保存集成或未保存的 `input` |
| POST | `/v1/integration/enable` | 启用已通过连接测试且当前健康的集成 |
| POST | `/v1/integration/disable` | 停用集成 |

创建示例：

```json
{
  "template_key": "openai_compatible",
  "name": "生产模型服务",
  "endpoint": "https://api.example.com/v1",
  "credential": {"data": {"api_key": "***"}},
  "capabilities": [
    {
      "category": "CAPABILITY_CATEGORY_MODEL",
      "capability_type": "chat",
      "external_id": "deepseek-chat",
      "name": "deepseek-chat",
      "execution_mode": "CAPABILITY_EXECUTION_MODE_STREAMING",
      "is_default": true
    }
  ],
  "validate_connection": true
}
```

`endpoint` 在使用自定义兼容模板、混元 OCR 或将 `endpoint_mode` 设为 `custom` 时需要提交。模型连接超时由运行时统一控制，凭据名称由系统根据集成名称生成。
`capabilities` 只提交用户确认启用的能力；服务端与集成、凭据在同一事务中写入，任一能力校验或保存失败都会整体回滚。创建向导设置 `validate_connection=true`，服务端会在事务前再次验证连接，并把成功时间写入集成健康状态，不能信任客户端声明的测试结果。

响应不会返回凭据明文，只返回 `CredentialSummary`：名称、类型、掩码提示、状态和最近验证时间。

`POST /v1/integration/test` 支持两个互斥目标：

```json
{"integration_id":"123"}
```

或：

```json
{"input":{"template_key":"openai_compatible","endpoint":"https://api.example.com/v1","credential":{"data":{"api_key":"***"}}}}
```

## 能力

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/v1/integration/capability/list` | 按集成、分类、状态和关键词查询 |
| GET | `/v1/integration/capability/detail?id=` | 查询能力详情 |
| POST | `/v1/integration/capability/discover` | 调用 Provider 驱动发现能力 |
| POST | `/v1/integration/capability/create` | 创建/导入能力 |
| POST | `/v1/integration/capability/update` | 更新能力参数 |
| POST | `/v1/integration/capability/delete` | 软删除未被引用的能力 |
| POST | `/v1/integration/capability/enable` | 启用能力 |
| POST | `/v1/integration/capability/disable` | 停用能力 |

能力核心字段：`integration_id`、`category`、`capability_type`、`adapter_key`、`external_id`、`name`、`execution_mode`、`status`、`is_default`、`priority`、模型规格、features、modalities 和 formats。`adapter_key` 由服务端根据模板服务声明写入，客户端不能自选。能力实体不提供任意 `config` JSON；新增稳定配置语义时应增加明确字段。

能力发现支持已保存集成和未保存配置两个互斥目标。创建向导使用未保存配置完成连接验证与目录预览，不会提前产生草稿数据：

发现项除能力身份、类型和模态外，还显式返回 `description`、`context_window`、`max_output_tokens`、`features`、`billing_rates` 和 `metadata_available`。`context_window` 对模型表示上下文窗口，对 OCR 表示最大输入 Token；`max_output_tokens` 对模型和 OCR 均表示最大输出 Token。每个 `billing_rates` 项由 `metric + unit_quantity + optional price + currency` 组成，计量维度直接对齐 `integration_usage`：请求次数、输入/输出 token、图片数、视频数、音频时长、字符数和文档页数均独立声明。例如模型可以同时返回“输入 1 元/百万 tokens”和“输出 2 元/百万 tokens”，生图可返回“0.1 元/张”，文档解析在价格未知时仍可声明“按页计费”而不伪造金额。中国区服务商的可见价格统一为人民币，来自服务商官方价格页的版本化本地快照；当前结构不能准确表达的分段价格不返回。真实费用仍以 `integration_usage.total_cost_micros` 为准。`metadata_available=false` 表示没有可信规格匹配，调用方不得把缺失值解释为“不支持”或 `0`，前端也不得显示“待补充”或破折号占位。

```json
{
  "input": {
    "template_key": "deepseek",
    "credential": {"data": {"api_key": "***"}}
  }
}
```

## 用量

```http
GET /v1/integration/usage/summary?integration_id=123&capability_id=&start_at=...&end_at=...&timezone=Asia%2FShanghai
GET /v1/integration/usage/trend?integration_id=123&capability_id=&start_at=...&end_at=...&granularity=USAGE_GRANULARITY_DAY&timezone=Asia%2FShanghai
```

Summary 返回集成总量与逐能力汇总；Trend 返回小时或天粒度时间桶。指标包括 request/success/failure、各类 token、image/video count、audio duration、character count、document pages、total/average duration、cost micros 和 currency。上游不返回费用时，运行时按能力冻结的人民币 `billing_rates` 计算；没有已确认单价则保持 0。

时间范围必须合法且集成属于当前租户。统计只读取 `integration_usage` 调用事实，不从 Agent run 或 Workflow 节点数推算。

完整字段与枚举以 [`api/proto/mindcore/v1/integration.proto`](../../../../api/proto/mindcore/v1/integration.proto) 为准。

**更新时间**: 2026-08-15
