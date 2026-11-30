# MindCore 联调操作手册

> **最后更新**: 2026-05-31
> **目标**: 完成 Workflow、Chat SSE、Knowledge 端到端验证
> **离线冒烟**: 仓库根目录 `scripts/verify-mindcore-mainline.sh`（单测 + 编译；可选 `MINDCORE_BASE_URL` 联调）

---

## 目录

1. [环境准备](#环境准备)
2. [Workflow 验证](#workflow-验证)
3. [Chat SSE 流式验证](#chat-sse-流式验证)
4. [Knowledge 端到端验证](#knowledge-端到端验证)
5. [常见问题排查](#常见问题排查)

---

## 环境准备

### 1. 数据库连接

**配置信息**（来自 `app/mindcore/configs/config.yaml`）：

```yaml
data:
  database:
    driver: postgres
    source: host=127.0.0.1 port=5432 user=postgres password=12345678 dbname=mindcore sslmode=disable
```

**连接测试**：

```bash
# 测试数据库连接
psql -h 127.0.0.1 -p 5432 -U postgres -d mindcore

# 或者使用密码（非交互式）
PGPASSWORD=12345678 psql -h 127.0.0.1 -p 5432 -U postgres -d mindcore -c "SELECT version();"
```

**预期结果**：
- 成功连接到 PostgreSQL
- 显示 PostgreSQL 版本信息

### 2. LLM API 配置

当前已验证的本地配置：

- 模型服务：LM Studio / OpenAI-compatible
- endpoint：`http://127.0.0.1:1234/v1`
- 默认模型：`google/gemma-4-e4b`
- 来源：MindCore 集成管理中的 `llm` 集成配置

服务启动时应看到类似日志：

```text
LLM config loaded from integration: endpoint=http://127.0.0.1:1234/v1, model=google/gemma-4-e4b
```

**选项 1: OpenAI API**

```bash
# 设置环境变量
export OPENAI_API_KEY="your-openai-api-key"

# 或者在 config.yaml 中配置（不推荐提交到 git）
# llm:
#   default_provider: "openai"
#   providers:
#     openai:
#       api_key: "your-openai-api-key"
#       base_url: "https://api.openai.com/v1"
#       model: "gpt-3.5-turbo"
```

**选项 2: 本地模型（Ollama）**

```bash
# 安装 Ollama
# macOS: brew install ollama
# Linux: curl -fsSL https://ollama.com/install.sh | sh

# 启动 Ollama 服务
ollama serve

# 拉取模型
ollama pull llama2

# 配置 config.yaml
# llm:
#   default_provider: "ollama"
#   providers:
#     ollama:
#       base_url: "http://localhost:11434"
#       model: "llama2"
```

**选项 3: Mock LLM（用于测试）**

如果不配置 LLM，Workflow 中的 LLM 节点会返回错误。建议至少配置一个 LLM 服务。

### 3. 服务启动

**检查端口占用**：

```bash
# 检查 HTTP 端口（8400）
lsof -i :8400

# 检查 gRPC 端口（9400）
lsof -i :9400

# 如果端口被占用，杀掉进程
kill -9 <PID>
```

**启动 mindcore 服务**：

```bash
# 进入 mindcore 目录
cd app/mindcore

# 方式 1: 使用 go run
go run ./cmd/mindcore -conf ./configs

# 方式 2: 先编译再运行
go build -o ./bin/mindcore ./cmd/mindcore
./bin/mindcore -conf ./configs
```

**验证服务启动**：

```bash
# 方式 1: 访问健康检查端点（如果存在）
curl http://localhost:8400/health

# 方式 2: 调用简单 API
curl -X POST http://localhost:8400/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"identity": "admin", "password": "123456"}'
```

**预期结果**：
- 服务启动成功，监听 8400 和 9400 端口
- API 调用返回有效响应（如登录成功返回 JWT token）

---

## Workflow 验证

### 1. 创建 Workflow

**操作步骤**：

1. 打开浏览器，访问 `http://localhost:5173/mindcore/workflows/new`（假设前端运行在 5173 端口）
2. 观察是否自动创建默认模板（start -> llm -> end）
3. 编辑 LLM 节点属性：
   - Model: `gpt-3.5-turbo` 或本地模型名称
   - Prompt: `你是一个助手，请回答用户问题`

**数据库验证**：

```sql
-- 查询 workflow 表
SELECT id, name, definition, created_at, updated_at
FROM workflows
ORDER BY created_at DESC
LIMIT 1;

-- 检查 definition 字段是否包含正确的节点配置
-- 预期：包含 start, llm, end 三个节点
```

### 2. 保存 Workflow

**操作步骤**：

1. 点击"保存"按钮
2. 观察响应（成功提示或错误信息）
3. 刷新页面，验证 workflow 是否持久化

**数据库验证**：

```sql
-- 查询 workflow 表，确认 updated_at 更新
SELECT id, name, updated_at
FROM workflows
WHERE id = <workflow_id>;
```

### 3. 发布 Workflow

**操作步骤**：

1. 点击"发布"按钮
2. 观察返回的版本号和状态
3. 尝试发布无效 definition（如删除必需节点），验证校验逻辑

**数据库验证**：

```sql
-- 查询 workflow_versions 表
SELECT id, workflow_id, version, definition, status, created_at
FROM workflow_versions
WHERE workflow_id = <workflow_id>
ORDER BY created_at DESC;
```

### 4. 运行 Workflow

**操作步骤**：

1. 点击"运行"按钮
2. 观察 RunPanel 状态变化（pending -> running -> completed）
3. 检查返回的 run_id 和 output

**数据库验证**：

```sql
-- 查询 run 表
SELECT id, workflow_id, status, output_json, error_message, created_at
FROM run
WHERE workflow_id = <workflow_id>
ORDER BY created_at DESC;

-- 查询 node_execution 表（Trace）
SELECT id, run_id, node_type, node_id, input_json, output_json, status, duration_ms, created_at
FROM node_execution
WHERE run_id = <run_id>
ORDER BY created_at;
```

**API 调用示例**：

```bash
curl -s -X POST http://127.0.0.1:8400/v1/workflow/run \
  -H "Content-Type: application/json" \
  -d '{"workflow_id":"<workflow_id>","input_json":"{\"query\":\"只输出两个字：通过\"}"}' | jq .
```

**2026-05-02 实测结果**：

- Workflow：`798162817654853`
- Run：`801083082829893`
- 输出：`{"result":"通过"}`
- `node_execution`：`start_1`、`llm_1`、`end_1` 三条记录均为 `status=3`
- 新建/保存/发布/运行验收：Workflow `801162492104773`，版本 `1`，Run `801162535194693`

```bash
curl -s http://127.0.0.1:8400/v1/run/detail?id=801083082829893 | jq .
```

---

## Chat SSE 流式验证

### 1. 创建 App 并绑定 Workflow

**操作步骤**：

1. 进入"项目开发"页面
2. 创建新 App
3. 在 App 配置中绑定 Workflow（选择已发布的 workflow）

**数据库验证**：

```sql
-- 查询 apps 表
SELECT id, name, default_workflow_id, created_at
FROM apps
ORDER BY created_at DESC;

-- 确认 default_workflow_id 已设置
```

### 2. 从 App/Agent 进入运行态

**操作步骤**：

1. 在"项目开发"页面找到 App 或 Agent
2. 点击卡片上的"运行"，进入 Chat 运行态；已有会话的真实路由形如 `http://localhost:5173/chat/<conversation_id>?app_id=<app_id>`
3. 裸 `/chat/index` 仅显示"请选择 App 或 Agent 后再运行"，不提供独立对话输入
4. 观察运行态页面是否加载成功

**会话创建验证**：

```bash
curl -X POST http://localhost:8400/v1/conversation/create \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "app_id": <app_id>,
    "title": "新对话",
    "context_json": "{\"model\":\"gpt-4-turbo\",\"thinking_enabled\":false,\"web_search_enabled\":false,\"deep_research_enabled\":false,\"knowledge_base_ids\":[],\"chat_mode\":\"agent\"}"
  }'
```

**预期结果**：
- 返回 `id`
- 返回体中 `app_id` 与传入值一致
- 前端会在创建/进入会话后使用 `/chat/<conversation_id>?app_id=<app_id>` 渲染历史和流式回复

### 3. 发送消息并观察 SSE 流式输出

> **契约边界**：`POST /v1/conversation/message/stream` 是后端手写 HTTP SSE handler，目前不在 `api/mindcore/v1/conversation.proto` 和 codegen 产物中。前端以此手写 HTTP 契约为准，不能把 proto 中的非流式 `SendMessage` 当作 Chat 流式入口。

**SSE 请求格式**：

```json
{
  "session_id": 1,
  "content": "你好",
  "content_type": "text",
  "model": "gpt-4-turbo",
  "think": false,
  "search": false,
  "knowledge_bases": [],
  "type": "agent"
}
```

**SSE 事件格式**：

```text
event: content
data: {"id":"run-1","type":"content","content":{"type":"text","message":"你好"}}

event: complete
data: [DONE]
```

**允许事件类型**：`thinking`、`content`、`tool_call`、`tool_result`、`error`、`complete`。

**操作步骤**：

1. 在输入框输入消息："你好"
2. 点击发送
3. 观察 assistant 消息气泡：
   - 如后端返回 thinking，应显示折叠的思考过程
   - 逐字显示回复内容（content 事件）
   - tool_call/tool_result 应显示工具调用卡片
   - complete 后停止流式状态，assistant 消息进入历史列表

**curl 验证**：

```bash
curl -N -X POST http://localhost:8400/v1/conversation/message/stream \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -H "Accept: text/event-stream" \
  -d '{
    "session_id": <conversation_id>,
    "content": "你好",
    "content_type": "text",
    "model": "gpt-4-turbo",
    "think": false,
    "search": false,
    "knowledge_bases": [],
    "type": "agent"
  }'
```

**预期结果**：
- 响应头 `Content-Type` 为 `text/event-stream`
- 至少出现一个 `content` 或 `error` 事件
- 成功时最终出现 `event: complete` 和 `data: [DONE]`

**数据库验证**：

```sql
-- 查询 conversation 表
SELECT id, app_id, created_at
FROM conversation
WHERE app_id = <app_id>
ORDER BY created_at DESC;

-- 查询 message 表
SELECT id, conversation_id, role, content, created_at
FROM message
WHERE conversation_id = <conversation_id>
ORDER BY created_at;

-- 确认包含：
-- 1. role='user' 的用户消息
-- 2. role='assistant' 的助手消息
```

**刷新验证**：

1. 刷新页面
2. 验证历史消息是否正确加载
3. 验证消息顺序和内容一致

### 4. 错误场景验证

| 场景 | 操作 | 预期 |
|------|------|------|
| App 未绑定 Workflow | 用没有 `default_workflow_id` 的 App 进入 Chat | 前端显示后端错误，不保留空白 assistant 回复 |
| Workflow 未发布 | 绑定未发布 Workflow 后发送消息 | 前端显示版本/运行错误，用户消息仍可落库 |
| LLM Key 缺失 | 未配置模型密钥发送消息 | 前端显示模型调用错误，SSE 状态恢复为 ready |
| 用户停止生成 | 流式过程中点击停止 | 当前 assistant 消息标记为“已中止”，输入框恢复可发送 |

---

## Knowledge 端到端验证

### 1. 创建知识库

**API 调用**：

```bash
# 创建知识库
curl -X POST http://localhost:8400/v1/knowledge/create \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "测试知识库",
    "description": "用于端到端验证",
    "format_type": "text"
  }'
```

**数据库验证**：

```sql
-- 查询 knowledges 表
SELECT id, name, description, type, created_at
FROM knowledges
ORDER BY created_at DESC;
```

### 2. 上传或准备测试数据

上传摄取 API 已公开，支持 JSON bytes 上传和 multipart 文件上传。

**JSON 上传示例**：

```bash
CONTENT=$(printf 'MindCore 是一个基于 Go Kratos 和 ENT 的智能体平台。' | base64)
jq -cn --argjson id "<knowledge_id>" --arg content "$CONTENT" \
  '{knowledge_id:$id,name:"mindcore-test.txt",mime_type:"text/plain",content:$content}' \
  | curl -s -X POST http://127.0.0.1:8400/v1/knowledge/document/upload \
      -H "Content-Type: application/json" \
      -d @- | jq .
```

**multipart 上传示例**：

```bash
curl -s -X POST http://127.0.0.1:8400/v1/knowledge/document/upload \
  -F "file=@mindcore-test.txt;type=text/plain" \
  -F "name=mindcore-test.txt" | jq .
```

若上传链路不可用，可临时手动准备 chunk 数据：

```sql
-- 创建测试文档
INSERT INTO documents (knowledge_id, name, mime_type, parse_status, created_at, updated_at)
VALUES (1, 'test.txt', 'text/plain', 2, NOW(), NOW())
RETURNING id;

-- 插入测试 chunk
INSERT INTO knowledge_chunks (knowledge_id, document_id, content, embedding, created_at, updated_at)
VALUES
  (1, 1, 'MindCore 是一个基于 Go 语言开发的后端平台', NULL, NOW(), NOW()),
  (1, 1, '支持 Workflow、Knowledge、Conversation 等功能', NULL, NOW(), NOW()),
  (1, 1, '使用 Kratos 框架和 ENT ORM', NULL, NOW(), NOW());
```

### 3. 在 Workflow 中添加 Knowledge 节点

**操作步骤**：

1. 打开 Workflow 编辑器
2. 在 LLM 节点前添加 Knowledge 节点
3. 配置 Knowledge 节点参数：
   - Knowledge ID: `1`（刚创建的知识库 ID）
   - Query: `{{.query}}`（用户输入）
   - Output Variable: `knowledge_context`
4. 修改 LLM 节点的 Prompt：
   ```
   你是一个助手。根据以下知识回答用户问题：

   {{.knowledge_context}}

   用户问题：{{.query}}
   ```

### 4. 运行并验证检索结果

**操作步骤**：

1. 保存并发布 Workflow
2. 运行 Workflow
3. 输入查询："MindCore 是什么？"
4. 观察输出是否包含知识库内容

**数据库验证**：

```sql
-- 查询 node_execution，检查 Knowledge 节点输出
SELECT id, node_type, output_json
FROM node_execution
WHERE run_id = <run_id> AND node_type = 'knowledge_retrieval';

-- output 字段应包含检索到的 chunks
```

**2026-05-02 实测结果**：

- JSON 上传：Knowledge `801163164500037`，Document `801163164688453`，`parse_status=2`，`chunk_count=1`
- multipart 上传：Knowledge `801163225292869`，Document `801163225407557`，`parse_status=2`，`chunk_count=1`
- Knowledge Workflow：`801163311763525`
- Run：`801163793817669`
- `/v1/run/process?id=801163793817669` 顺序返回 `start_1 -> knowledge_1 -> llm_1 -> end_1`

---

## Resource 类型闭环验证

资源库不是未实现，而是主框架已完成，各资源类型能力需要逐个收口。2026-05-02 已补充并验证：

- Prompt：`/v1/prompts` 创建后自动进入 `resource`，更新同步资源名，资源复制会复制底层 Prompt，资源删除会删除底层 Prompt。
- Plugin：`/v1/plugins` 创建后自动进入 `resource`，更新同步资源名/描述/图标，资源复制会复制底层 Plugin 和 Tool，资源删除会将底层 Plugin 标记为删除态。
- Resource 查询：`ListResources` 支持 `ref_id`、`owner_id`、`created_at`、`updated_at` 过滤。

**Prompt 验证样例**：

```bash
curl -s -X POST http://127.0.0.1:8400/v1/prompt/create \
  -H "Content-Type: application/json" \
  -d '{"name":"Prompt Sync","content":"你好，{{name}}","variables_json":"{\"name\":\"string\"}"}' | jq .

curl -s --get http://127.0.0.1:8400/v1/resource/list \
  --data-urlencode 'filter=resource_type="prompt" AND ref_id=<prompt_id>' | jq .
```

**Plugin 验证样例**：

```bash
curl -s -X POST http://127.0.0.1:8400/v1/plugin/create \
  -H "Content-Type: application/json" \
  -d '{"name":"Plugin Sync","description":"插件资源同步测试","icon_uri":"plug","version":"v1.0.0"}' | jq .

curl -s -X POST http://127.0.0.1:8400/v1/resource/copy \
  -H "Content-Type: application/json" \
  -d '{"resource_id":"<resource_id>","name":"Plugin Copy"}' | jq .
```

---

## 常见问题排查

### 问题 1: 数据库连接失败

**症状**：
```
error: connection refused
```

**诊断**：

```bash
# 检查 PostgreSQL 是否运行
ps aux | grep postgres

# 检查端口是否监听
lsof -i :5432

# 检查数据库是否存在
psql -U postgres -l
```

**解决方案**：

```bash
# 启动 PostgreSQL
# macOS: brew services start postgresql
# Linux: sudo systemctl start postgresql

# 创建数据库
psql -U postgres -c "CREATE DATABASE mindcore;"

# 运行迁移（如果有）
cd app/mindcore
go run ./cmd/mindcore -conf ./configs -migrate
```

### 问题 2: LLM API 调用失败

**症状**：
```
error: LLM call failed: timeout
```

**诊断**：

```bash
# 测试 LLM API 连接
curl https://api.openai.com/v1/models \
  -H "Authorization: Bearer $OPENAI_API_KEY"

# 检查环境变量
echo $OPENAI_API_KEY
```

**解决方案**：

1. 确认 API Key 有效
2. 检查网络连接（可能需要代理）
3. 增加超时时间（在 config.yaml 中设置）
4. 使用本地模型替代（Ollama）

### 问题 3: 服务启动失败

**症状**：
```
error: bind: address already in use
```

**诊断**：

```bash
# 检查端口占用
lsof -i :8400
lsof -i :9400

# 查找进程
ps aux | grep mindcore
```

**解决方案**：

```bash
# 杀掉占用端口的进程
kill -9 <PID>

# 或者修改 config.yaml 中的端口号
```

### 问题 4: Workflow 运行失败

**症状**：
```
error: node execution failed: llm node
```

**诊断**：

```sql
-- 查询 node_executions 表，找到失败的节点
SELECT id, node_type, status, error
FROM node_executions
WHERE run_id = <run_id> AND status = 'failed';

-- 查看 input 和 output
SELECT node_type, input, output, error
FROM node_executions
WHERE id = <node_execution_id>;
```

**解决方案**：

1. 检查节点配置是否正确
2. 检查 LLM API 是否可用
3. 检查变量引用是否正确（如 `{{.query}}`）
4. 查看 error 字段的具体错误信息

### 问题 5: SSE 流式输出无响应

**症状**：
- 用户发送消息后，assistant 消息不显示
- 或者显示"思考中..."但无后续内容

**诊断**：

```bash
# 检查 SSE 端点是否正常
curl -N http://localhost:8400/v1/conversations/<id>/messages/stream \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"content": "你好"}'

# 观察是否有 SSE 事件输出
```

**解决方案**：

1. 检查 LLM API 是否正常
2. 检查 Conversation 是否绑定了 Workflow
3. 查看后端日志是否有错误
4. 检查前端 SSE 客户端实现

---

## 附录

### SQL 查询速查表

```sql
-- 查询所有 workflow
SELECT id, name, created_at FROM workflows ORDER BY created_at DESC;

-- 查询所有 workflow runs
SELECT id, workflow_id, status, created_at FROM workflow_runs ORDER BY created_at DESC;

-- 查询所有 conversations
SELECT id, app_id, created_at FROM conversations ORDER BY created_at DESC;

-- 查询所有 messages
SELECT id, conversation_id, role, content, created_at FROM messages ORDER BY created_at DESC;

-- 查询所有 knowledges
SELECT id, name, type, created_at FROM knowledges ORDER BY created_at DESC;

-- 查询所有 knowledge chunks
SELECT id, knowledge_id, document_id, content FROM knowledge_chunks ORDER BY created_at DESC;
```

### API 端点速查表

| 端点 | 方法 | 描述 |
|------|------|------|
| `/v1/auth/login` | POST | 用户登录 |
| `/v1/workflow/list` | GET | Workflow 列表 |
| `/v1/workflow/create` | POST | 创建 Workflow |
| `/v1/workflow/detail` | GET | 获取 Workflow |
| `/v1/workflow/save` | POST | 保存 Workflow |
| `/v1/workflow/delete` | POST | 删除 Workflow |
| `/v1/workflow/publish` | POST | 发布 Workflow |
| `/v1/workflow/run` | POST | 运行 Workflow |
| `/v1/run/detail` | GET | 查询 Run 状态 |
| `/v1/conversation/create` | POST | 创建 Conversation |
| `/v1/conversation/message/list` | GET | 获取消息历史 |
| `/v1/conversation/message/stream` | POST | SSE 流式发送消息 |
| `/v1/knowledge/list` | GET | Knowledge 列表 |
| `/v1/knowledge/create` | POST | 创建 Knowledge |
| `/v1/app/list` | GET | App 列表 |
| `/v1/app/create` | POST | 创建 App |

---

## 总结

完成以上验证后，你应该能够：

1. ✅ 成功创建、保存、发布、运行 Workflow
2. ✅ 验证 Chat SSE 流式输出
3. ✅ 验证 Knowledge 检索功能
4. ✅ 使用 debug-guide.md 排查问题

如果遇到问题，请参考"常见问题排查"章节，或查看数据库记录和后端日志。

---

**更新时间**: 2026-05-17 03:18:00
