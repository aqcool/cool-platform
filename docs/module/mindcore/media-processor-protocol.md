# MindCore 私有媒体处理协议

MindCore 不运行或依赖官方 VideoRAG 服务。媒体文件由 MindCore 使用 FFmpeg 完成探测、标准化、技术分片、场景检测和关键帧提取；模型推理由租户配置的自托管 Integration 承担。服务可以使用 WhisperX、sherpa-onnx、SenseVoice、PANNs/BEATs、ImageBind/LanguageBind 或其他离线开源运行时，只要实现本文协议。

所有时间均为相对当前请求媒体的毫秒半开区间 `[start_ms, end_ms)`。MindCore 会把技术分片的局部时间换算为源文件绝对时间，并负责跨片去重。

## Integration 配置

选择“私有媒体处理”模板并配置自托管 HTTP 根地址及可选 Bearer Token。连接测试调用 `GET /health`：

```json
{"status":"ok","version":"1.0.0"}
```

模板只允许自部署模式，明确允许内网地址；普通日志不会写入令牌、原始媒体或模型响应正文。

## ASR 与匿名说话人

`POST /v1/audio/transcriptions`，`multipart/form-data` 字段：

- `file`：MindCore 生成的 16 kHz 单声道 FLAC 技术分片。
- `model`：能力的部署模型 ID。
- `language`：可选；留空表示自动识别。
- `diarization`：`true|false`。
- `response_format`：固定为 `mindcore_verbose_json`。

```json
{
  "language": "zh",
  "duration_ms": 61000,
  "segments": [{
    "id": "s0",
    "start_ms": 1200,
    "end_ms": 4800,
    "text": "我们开始今天的会议。",
    "speaker_id": "speaker_0",
    "confidence": 0.96
  }],
  "warnings": []
}
```

`speaker_id` 只能是匿名局部标签，不得返回真实姓名或声纹身份。Whisper 本身只做 ASR；需要词级对齐和说话人分离时可由协议服务内部组合 WhisperX/Pyannote，MindCore 不绑定具体实现。

## 非语言音频事件

`POST /v1/audio/events`，multipart 字段为 `file`、`model`：

```json
{
  "duration_ms": 61000,
  "events": [{
    "id": "e0",
    "start_ms": 23000,
    "end_ms": 25800,
    "label": "alarm",
    "description": "持续的高频警报声",
    "confidence": 0.91
  }]
}
```

事件与 ASR 使用独立 capability 和处理指纹。启用、关闭或更换事件模型时复用标准音轨与 ASR 结果，只重跑事件阶段。

## 多模态向量

`POST /v1/media/embeddings`。查询文本传 `input`；媒体传 `file`。始终传 `model` 和 `modality=text|audio|image|video`。音频或视频区间可传 `start_ms`、`end_ms`；服务只编码该区间，省略时编码整个文件。

```json
{
  "model": "multimodal-embedding",
  "data": [{"index": 0, "embedding": [0.1, 0.2, 0.3]}]
}
```

同一 capability 声明的文本与媒体模态必须返回同维度、同语义空间向量。MindCore 将媒体向量写入独立 Qdrant collection，并按 Chunk ID 与文本召回结果做加权 RRF 融合；视觉对话模型不能替代这个统一向量空间。

## 错误、超时与计量

```json
{"error":{"code":"unsupported_format","message":"audio format is not supported","retryable":false}}
```

HTTP 429、5xx 或显式 `retryable=true` 可进入 Hatchet 重试。MindCore 将调用超时和上游取消继续传递到请求 context，并为每次 ASR、事件和媒体向量上游尝试写入结构化日志、OpenTelemetry span 与 `integration_usage`；计量包含耗时、音频毫秒数、图片/视频数或查询字符数，不记录媒体正文和凭据。

## 部署约束

- MindCore 容器内必须存在 `ffmpeg` 和 `ffprobe`；模型服务与权重不打包进 MindCore。
- 私有部署可将多个推理后端包装为一个协议服务，也可创建多个 Integration 并在知识库中分别绑定。
- 运行环境可完全断网；模型权重、容器镜像和依赖应预先进入私有仓库或本地缓存。
- 服务端必须限制上传大小、并发、推理时间和响应体大小。

**更新时间**: 2026-08-17
