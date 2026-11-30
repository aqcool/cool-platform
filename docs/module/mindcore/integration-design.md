# MindCore Integration 系统设计文档

> **最后更新**: 2026-05-22  
> **版本**: v1.0  
> **作者**: AI Assistant

---

## 一、系统概览

### 1.1 定位

MindCore 的 Integration 系统是对 Coze-Studio 插件系统的简化替代方案：

- **Coze-Studio**: `Plugin → Tool → Invocation` 三层模型
- **MindCore**: `Integration → ConnectionTester` 两层扁平化模型

### 1.2 核心价值

1. **统一集成管理**: 支持模型服务、外部平台、Git 服务等多种集成类型
2. **配置安全分离**: 非敏感配置明文存储，敏感信息加密存储
3. **连接验证**: 提供连接测试能力，确保配置正确性
4. **动态表单**: 基于 Schema 驱动的前端表单渲染

---

## 二、集成类型体系

### 2.1 三大分类

Integration 系统支持 **12 种集成类型**，分为三大类别：

```
Category: internal (核心能力)
├── model              — 大语言模型 (OpenAI / Anthropic / Google / DeepSeek 等)
├── image_gen          — 图像生成 (Stability AI / Midjourney)
├── speech             — 语音合成/识别 (ElevenLabs)
├── web_search         — 联网搜索 (Tavily / Bing / Google / Exa / SearXNG)
└── content_processing — 多模态内容处理

Category: external (外部平台)
├── feishu             — 飞书机器人/消息推送
├── wechat             — 微信公众号
├── wecom              — 企业微信
├── email              — SMTP 邮件发送
└── figma              — 设计分析与资源导出

Category: git (代码托管)
├── github             — GitHub 代码仓库同步
└── gitlab             — GitLab 代码仓库同步
```

### 2.2 Provider 体系

每个 `integration_type` 支持多个 Provider 实现：

#### 模型服务 (model) 支持的 Providers:

| Provider Type | Provider Name | Default API URL |
|---------------|---------------|-----------------|
| `openai` | OpenAI | https://api.openai.com/v1 |
| `anthropic` | Anthropic | https://api.anthropic.com/v1 |
| `google` | Google AI | https://generativelanguage.googleapis.com/v1beta |
| `azure_openai` | Azure OpenAI | - |
| `deepseek` | DeepSeek | https://api.deepseek.com/v1 |
| `zhipu` | 智谱 AI | https://open.bigmodel.cn/api/paas/v4 |
| `moonshot` | 月之暗面 | https://api.moonshot.cn/v1 |
| `minimax` | MiniMax | https://api.minimax.chat/v1 |
| `baidu_qianfan` | 百度千帆 | - |
| `aliyun_dashscope` | 阿里云灵积 | https://dashscope.aliyuncs.com/compatible-mode/v1 |
| `ollama` | Ollama | http://localhost:11434/v1 |
| `openai_compatible` | OpenAI Compatible | - |

#### 网络搜索 (web_search) 支持的 Providers:

| Provider Type | Provider Name |
|---------------|---------------|
| `tavily` | Tavily AI |
| `bing_search` | Bing Search |
| `google_search` | Google Search |
| `exa` | Exa AI |
| `searxng` | SearXNG (自托管) |

---

## 三、数据模型设计

### 3.1 Integration 主表

**数据库表**: `integration`

```go
type Integration struct {
    ID             int64        // 集成实例 ID
    TenantID       int64        // 租户 ID
    
    // 分类标识
    Category       enum         // 分类: internal/external/git
    IntegrationType enum        // 集成类型: model/image_gen/speech/...
    ProviderType   enum         // Provider 类型: openai/anthropic/...
    ProviderKey    string       // 自定义区分键（可选）
    
    // 展示信息
    Name           string       // 集成名称
    Description    string       // 集成描述
    
    // 配置存储（分离设计）
    Config         string       // 连接配置（JSON，非敏感，明文存储）
    Secret         string       // 密钥配置（JSON，敏感，加密存储）
    
    // 状态管理
    Status         int          // 0未配置 1已配置 2已禁用 3连接错误
    LastTestStatus int          // 0未测试 1成功 2失败
    LastTestMessage string      // 最近测试消息
    LastTestAt     *time.Time   // 最近测试时间
    LastErrorCode  string       // 最近错误码
    
    // 扩展
    Metadata       string       // 元数据 JSON
    Items          []IntegrationItem  // 子项列表（如模型列表）
    
    CreatedAt      time.Time
    UpdatedAt      time.Time
    DeletedAt      *time.Time   // 软删除
}
```

### 3.2 IntegrationItem 子项表

**数据库表**: `integration_item`

用于支持一个 Integration 实例下有多个子配置项（如模型服务下的多个模型）：

```go
type IntegrationItem struct {
    ID             int64        // 子项 ID
    TenantID       int64        // 租户 ID
    IntegrationID  int64        // 关联的 Integration ID
    
    ItemKey        string       // 子项唯一标识
    Name           string       // 子项名称
    Description    string       // 子项描述
    
    Status         int          // 状态
    IsDefault      bool         // 是否默认子项
    Priority       int          // 优先级（排序）
    
    Data           map[string]any  // 子项配置数据（JSON）
    
    CreatedAt      time.Time
    UpdatedAt      time.Time
    DeletedAt      *time.Time   // 软删除
}
```

### 3.3 Config/Secret 分离设计

**设计原则**:

1. **Config（非敏感配置）**: 明文存储，前端可直接读取展示
2. **Secret（敏感配置）**: 加密存储，查询时脱敏返回 `{"masked": true}`
3. **解密时机**: 仅在连接测试和实际调用时解密使用

**示例 - LLM 配置**:

```json
// Config (明文存储)
{
  "base_url": "https://api.openai.com/v1",
  "timeout": 60,
  "models": [
    {
      "name": "gpt-4o",
      "max_tokens": 4096,
      "thinking_mode": false,
      "image_support": true,
      "tool_calling": true
    }
  ]
}

// Secret (加密存储)
{
  "api_key": "sk-proj-xxxxx",
  "org_id": "org-xxxxx"
}
```

### 3.4 数据库索引

```go
// 多维度查询优化
index.Fields("tenant_id", "category")
index.Fields("tenant_id", "integration_type")
index.Fields("tenant_id", "provider_type")
index.Fields("tenant_id", "status")
index.Fields("tenant_id", "integration_type", "status")
index.Fields("tenant_id", "integration_type", "provider_type")
// 唯一约束：同一租户下，同一类型的同一 Provider 只能有一个实例
index.Fields("tenant_id", "integration_type", "provider_type", "provider_key").Unique()
```

---

## 四、API 设计

### 4.1 Proto 定义

**文件**: `api/mindcore/v1/integration.proto`

**核心 API**:

```protobuf
service IntegrationService {
  // 获取集成目录（内置定义，非持久化）
  rpc ListIntegrationCatalog(ListIntegrationCatalogRequest) returns (ListIntegrationCatalogResponse);
  
  // 集成实例 CRUD
  rpc GetIntegration(GetIntegrationRequest) returns (Integration);
  rpc CreateIntegration(CreateIntegrationRequest) returns (Integration);
  rpc UpdateIntegration(UpdateIntegrationRequest) returns (Integration);
  rpc ListIntegrations(ListIntegrationsRequest) returns (ListIntegrationsResponse);
  rpc DeleteIntegration(DeleteIntegrationRequest) returns (Integration);
  
  // 连接测试
  rpc TestIntegrationConnection(TestIntegrationConnectionRequest) returns (TestIntegrationConnectionResponse);
  
  // 集成子项 CRUD
  rpc ListIntegrationItems(ListIntegrationItemsRequest) returns (ListIntegrationItemsResponse);
  rpc CreateIntegrationItem(CreateIntegrationItemRequest) returns (IntegrationItem);
  rpc UpdateIntegrationItem(UpdateIntegrationItemRequest) returns (IntegrationItem);
  rpc DeleteIntegrationItem(DeleteIntegrationItemRequest) returns (IntegrationItem);
  rpc SetDefaultIntegrationItem(SetDefaultIntegrationItemRequest) returns (IntegrationItem);
}
```

### 4.2 Integration Catalog（目录系统）

**IntegrationCatalogItem** 定义了内置的集成类型模板：

```protobuf
message IntegrationCatalogItem {
  string integration_type = 1;
  string integration_name = 2;
  string integration_description = 3;
  string category = 4;
  string provider_type = 5;
  string provider_key = 6;
  bool configurable = 7;
  
  // 表单 schema（JSON 字符串）
  string config_schema = 8;    // 配置字段定义
  string secret_schema = 9;    // 密钥字段定义
  string item_schema = 10;     // 子项字段定义
  
  string provider_name = 11;
  string provider_description = 12;
}
```

**用途**:
1. 前端展示可选的集成类型
2. 定义表单字段结构（动态表单渲染）
3. 定义默认配置值

---

## 五、Template 模式

### 5.1 Template 接口

**文件**: `app/mindcore/internal/infra/integration/template.go`

```go
type Template interface {
    // 定义信息
    Definition() Definition
    
    // Schema 定义
    ConfigSchema() Schema
    SecretSchema() Schema
    
    // 配置验证
    ValidateConfig(configJSON, secretJSON string) error
    ValidateItem(dataJSON string) error
    
    // 连接测试
    TestConnection(ctx context.Context, configJSON, secretJSON string) (*TestResult, error)
    
    // 默认子项
    DefaultItems(configJSON string) ([]ItemTemplate, error)
}
```

### 5.2 Schema 定义

```go
type Schema struct {
    Fields []SchemaField `json:"fields"`
}

type SchemaField struct {
    Name        string         `json:"name"`
    Label       string         `json:"label,omitempty"`
    Type        string         `json:"type"`           // text/password/url/number/select/array
    Required    bool           `json:"required"`
    Secret      bool           `json:"secret,omitempty"`
    Placeholder string         `json:"placeholder,omitempty"`
    Default     any            `json:"default,omitempty"`
    Options     []SchemaOption `json:"options,omitempty"`  // 用于 select 类型
    Validation  *Validation    `json:"validation,omitempty"`
}
```

### 5.3 Template 实现

**ModelTemplate** (模型服务):

```go
type ModelTemplate struct {
    BaseTemplate
    def          Definition
    secretSchema Schema
    defaultURL   string
    httpClient   *http.Client
}

// 配置 Schema
func (t *ModelTemplate) ConfigSchema() Schema {
    return Schema{Fields: []SchemaField{
        {Name: "base_url", Label: "API 地址", Type: "url", Required: true, Default: t.defaultURL},
        {Name: "timeout", Label: "超时时间", Type: "number", Default: 60},
        {Name: "models", Label: "模型列表", Type: "array"},
    }}
}

// 密钥 Schema
func (t *ModelTemplate) SecretSchema() Schema {
    return t.secretSchema  // 包含 api_key, org_id 等字段
}

// 连接测试：HTTP GET {base_url}/models
func (t *ModelTemplate) TestConnection(ctx context.Context, configJSON, secretJSON string) (*TestResult, error) {
    // 10 秒超时，测试连接
    // 返回成功/失败/错误码/延迟等信息
}
```

**SimpleTemplate** (其他类型):

```go
type SimpleTemplate struct {
    BaseTemplate
    def          Definition
    configSchema Schema
    secretSchema Schema
}

// 使用 TestNotImplemented 返回 "未实现" 结果
func (t *SimpleTemplate) TestConnection(...) (*TestResult, error) {
    return t.TestNotImplemented(t.def.ProviderType)
}
```

### 5.4 Registry（注册中心）

**文件**: `app/mindcore/internal/infra/integration/registry.go`

```go
type Registry struct {
    templates map[string]Template
}

// 注册模板
func (r *Registry) Register(template Template) error

// 获取模板
func (r *Registry) Get(integrationType, providerType string) (Template, bool)

// 列出模板（支持分类过滤）
func (r *Registry) List(category, integrationType string) []Template

// 模板键: integrationType:providerType
func TemplateKey(integrationType, providerType string) string
```

**所有注册的模板**:

```go
func NewRegistry() *Registry {
    return NewRegistry(
        // Model - LLM 模型服务
        NewOpenAITemplate(),
        NewAnthropicTemplate(),
        NewGoogleTemplate(),
        NewAzureOpenAITemplate(),
        NewDeepSeekTemplate(),
        NewZhipuTemplate(),
        NewMoonshotTemplate(),
        NewMinimaxTemplate(),
        NewBaiduQianfanTemplate(),
        NewAliyunDashscopeTemplate(),
        NewOllamaTemplate(),
        NewOpenAICompatibleTemplate(),
        
        // Image Gen - 图像生成
        NewStabilityTemplate(),
        NewMidjourneyTemplate(),
        
        // Speech - 语音服务
        NewElevenlabsTemplate(),
        
        // Web Search - 网络搜索
        NewTavilyTemplate(),
        NewBingSearchTemplate(),
        NewGoogleSearchTemplate(),
        NewExaTemplate(),
        NewSearxngTemplate(),
        
        // Content Processing
        NewContentProcessingTemplate(),
        
        // External - 外部平台
        NewFeishuTemplate(),
        NewWechatTemplate(),
        NewWecomTemplate(),
        NewEmailSMTPTemplate(),
        NewFigmaTemplate(),
        
        // Git - 代码托管
        NewGitHubTemplate(),
        NewGitLabTemplate(),
    )
}
```

---

## 六、业务流程

### 6.1 创建集成流程

```
前端                           后端
  │                              │
  │ 1. ListIntegrationCatalog    │
  │ ─────────────────────────────>│
  │                              │ 返回所有支持的集成类型
  │<─────────────────────────────│
  │                              │
  │ 2. 用户选择集成类型           │
  │    填写配置表单              │
  │                              │
  │ 3. CreateIntegration         │
  │ ─────────────────────────────>│
  │                              │ a. ValidateConfig (Schema 验证)
  │                              │ b. 加密 Secret
  │                              │ c. 创建 Integration 记录
  │                              │ d. 创建默认 IntegrationItem
  │<─────────────────────────────│ 返回创建的 Integration
  │                              │
  │ 4. TestIntegrationConnection │
  │ ─────────────────────────────>│
  │                              │ a. 解密 Secret
  │                              │ b. 调用 Template.TestConnection
  │                              │ c. 更新测试状态
  │<─────────────────────────────│ 返回测试结果
```

### 6.2 连接测试流程

```go
func (uc *IntegrationUsecase) TestIntegrationConnection(ctx context.Context, id int64) (*TestResult, error) {
    // 1. 获取集成实例（解密 Secret）
    instance, err := uc.repo.FindByIDPlain(ctx, id)
    
    // 2. 获取对应的 Template
    template, err := uc.registry.MustGet(instance.IntegrationType, instance.ProviderType)
    
    // 3. 执行连接测试
    result, err := template.TestConnection(ctx, instance.Config, instance.Secret)
    
    // 4. 更新测试状态
    status := StatusConfigured
    lastTestStatus := TestStatusSuccess
    if !result.Success {
        status = StatusError
        lastTestStatus = TestStatusFailed
    }
    uc.repo.UpdateIntegrationTestStatus(ctx, id, status, lastTestStatus, 
        result.Message, result.ErrorCode, time.Now())
    
    return result, nil
}
```

### 6.3 模型服务的特殊处理

模型服务 (`integration_type = model`) 具有特殊的数据结构：

1. **Integration 层**: 存储共享配置（base_url, timeout, api_key）
2. **IntegrationItem 层**: 存储具体模型配置（max_tokens, capabilities）

```json
// Integration.config
{
  "base_url": "https://api.openai.com/v1",
  "timeout": 60
}

// Integration.secret
{
  "api_key": "sk-xxx"
}

// IntegrationItem.data
{
  "type": "chat_model",
  "config": {
    "max_tokens": 4096
  },
  "capabilities": {
    "thinking": false,
    "image_support": true,
    "tool_calling": true
  }
}
```

---

## 七、安全设计

### 7.1 Secret 加密

**加密实现**: `app/mindcore/internal/infra/crypto`

```go
// 加密
func Encrypt(plaintext string, key []byte) (string, error)

// 解密
func Decrypt(ciphertext string, key []byte) (string, error)
```

**加密密钥管理**:
- 从配置文件加载: `configs/config.yaml` → `data.encryption_key`
- 建议使用环境变量: `INTEGRATION_ENCRYPTION_KEY`

### 7.2 Secret 脱敏

**查询时自动脱敏**:

```go
func maskIntegrationSecret(po *ent.Integration) *ent.Integration {
    if po.Secret != "" {
        maskedJSON, _ := json.Marshal(map[string]bool{"masked": true})
        po.Secret = string(maskedJSON)
    }
    return po
}
```

**API 响应示例**:

```json
{
  "id": 123456,
  "name": "OpenAI GPT-4",
  "config": "{\"base_url\":\"https://api.openai.com/v1\",\"timeout\":60}",
  "secret": "{\"masked\":true}",
  "status": 1
}
```

### 7.3 权限控制

**租户隔离**:

```go
func (uc *IntegrationUsecase) GetIntegrationWithAuth(ctx context.Context, id int64) (*Integration, error) {
    actor, ok := auth.FromContext(ctx)
    if !ok {
        return nil, auth.ErrUnauthorized
    }
    
    instance, err := uc.repo.FindByID(ctx, id)
    if instance.TenantID != actor.TenantID {
        return nil, auth.ErrForbidden
    }
    
    return instance, nil
}
```

---

## 八、前端集成

### 8.1 页面结构

**文件**: `web/src/views/mindcore/integrations/index.vue`

**主要功能**:
1. 分类 Tab 切换（全部/内置集成/外部集成/Git 服务）
2. 集成列表展示（按集成类型分组）
3. 模型服务特殊处理（按 Provider 分组）
4. 创建/编辑/删除集成
5. 连接测试

### 8.2 动态表单渲染

**Schema → FormFields 转换**:

```typescript
function schemaToFormFields(catalog: IntegrationCatalogItem): FormFieldGroup[] {
  const configFields = parseSchemaFields(catalog.config_schema, false);
  const secretFields = parseSchemaFields(catalog.secret_schema, true);
  return [
    { section: '连接配置', fields: configFields },
    { section: '密钥配置', fields: secretFields },
  ].filter(group => group.fields.length > 0);
}
```

**字段类型映射**:

```typescript
function mapSchemaFieldType(field: any): FormField['type'] {
  if (field.name === 'models' && field.type === 'array') return 'model-list-editor';
  if (field.type === 'url') return 'url';
  if (field.type === 'number') return 'number';
  if (field.type === 'select') return 'select';
  if (field.type === 'password') return 'password';
  return 'text';
}
```

### 8.3 API 调用

**文件**: `web/src/api/mindcore/v1/integration.ts`

```typescript
export async function ListIntegrationCatalog(req?: ListIntegrationCatalogRequest)
export async function ListIntegrations(req?: ListIntegrationsRequest)
export async function GetIntegration(id: number)
export async function CreateIntegration(req: CreateIntegrationRequest)
export async function UpdateIntegration(id: number, req: UpdateIntegrationRequest)
export async function DeleteIntegration(id: number)
export async function TestIntegrationConnection(id: number)

// IntegrationItem APIs
export async function CreateIntegrationItem(req: CreateIntegrationItemRequest)
export async function UpdateIntegrationItem(id: number, req: UpdateIntegrationItemRequest)
export async function DeleteIntegrationItem(id: number)
```

---

## 九、状态管理

### 9.1 Integration 状态

```go
const (
    StatusUnconfigured = 0  // 未配置
    StatusConfigured   = 1  // 已配置
    StatusDisabled     = 2  // 已禁用
    StatusError        = 3  // 连接错误
)
```

### 9.2 测试状态

```go
const (
    TestStatusUntested = 0  // 未测试
    TestStatusSuccess  = 1  // 成功
    TestStatusFailed   = 2  // 失败
)
```

### 9.3 状态转换

```
创建时:
  有 Config/Secret → StatusConfigured (1)
  无 Config/Secret → StatusUnconfigured (0)

更新时:
  有有效 Config/Secret → StatusConfigured (1)
  无 Config/Secret → StatusUnconfigured (0)
  用户手动禁用 → StatusDisabled (2)

连接测试:
  测试成功 → StatusConfigured (1)
  测试失败 → StatusError (3)
```

---

## 十、扩展指南

### 10.1 添加新的集成类型

**步骤**:

1. 在 Proto 中添加新的 `integration_type` 枚举值
2. 在 `internal/infra/integration/impl/` 中创建新的 Template
3. 在 `register.go` 中注册新 Template
4. 前端添加对应的表单配置（如需要）

**示例 - 添加 Slack 集成**:

```go
// impl/slack.go
func NewSlackTemplate() *SimpleTemplate {
    return &SimpleTemplate{
        def: Definition{
            Category:               "external",
            IntegrationType:        "slack",
            IntegrationName:        "Slack",
            IntegrationDescription: "Slack 消息推送",
            ProviderType:           "slack",
            ProviderName:           "Slack",
            ProviderDescription:    "Slack 消息推送",
            Configurable:           true,
            SortOrder:              SortOrderSlack, // 新增排序常量
        },
        configSchema: Schema{Fields: []SchemaField{
            {Name: "workspace", Label: "工作区", Type: "text", Required: true},
        }},
        secretSchema: Schema{Fields: []SchemaField{
            {Name: "bot_token", Label: "Bot Token", Type: "password", Required: true, Secret: true},
        }},
    }
}

// impl/register.go
func NewRegistry() *Registry {
    return NewRegistry(
        // ... 其他模板
        NewSlackTemplate(),
    )
}
```

### 10.2 实现连接测试

**覆盖 `TestConnection` 方法**:

```go
func (t *SlackTemplate) TestConnection(ctx context.Context, configJSON, secretJSON string) (*TestResult, error) {
    var cfg struct {
        Workspace string `json:"workspace"`
    }
    var sec struct {
        BotToken string `json:"bot_token"`
    }
    _ = json.Unmarshal([]byte(configJSON), &cfg)
    _ = json.Unmarshal([]byte(secretJSON), &sec)
    
    return RunWithTimeout(ctx, 10*time.Second, func(ctx context.Context) (*TestResult, error) {
        // 调用 Slack API 测试连接
        req, _ := http.NewRequestWithContext(ctx, "GET", "https://slack.com/api/auth.test", nil)
        req.Header.Set("Authorization", "Bearer "+sec.BotToken)
        
        resp, err := http.DefaultClient.Do(req)
        if err != nil {
            return &TestResult{Success: false, Message: err.Error(), ErrorCode: "connection_failed"}, nil
        }
        defer resp.Body.Close()
        
        body, _ := io.ReadAll(resp.Body)
        var result struct {
            OK    bool   `json:"ok"`
            Error string `json:"error"`
        }
        json.Unmarshal(body, &result)
        
        if result.OK {
            return &TestResult{Success: true, Message: "连接成功"}, nil
        }
        return &TestResult{
            Success:   false,
            Message:   fmt.Sprintf("Slack API 错误: %s", result.Error),
            ErrorCode: "api_error",
        }, nil
    })
}
```

---

## 十一、最佳实践

### 11.1 配置管理

1. **最小权限原则**: Secret 中只存储必要的凭证
2. **默认值**: 为常用字段提供合理默认值
3. **验证规则**: 使用 `Validation` 字段添加格式验证

### 11.2 错误处理

1. **友好错误消息**: 提供用户可理解的错误描述
2. **错误码规范**: 使用一致的错误码（如 `connection_failed`, `invalid_config`）
3. **状态更新**: 测试失败后及时更新集成状态

### 11.3 性能优化

1. **连接超时**: 所有网络请求设置合理超时（建议 10 秒）
2. **并发限制**: 批量测试时控制并发数
3. **缓存策略**: Catalog 数据可前端缓存

---

## 十二、相关文档

- [MindCore 架构文档](./architecture.md)
- [MindCore API 设计](../api/mindcore-v1-api.md)
- [Coze-Studio 迁移指南](./migration-guide.md)
- [ENT Schema 文档](../data/ent-schema.md)

---

## 附录

### A. 集成类型排序权重

```go
const (
    SortOrderModel             = 10  // 模型服务
    SortOrderImageGen          = 20  // 图像生成
    SortOrderSpeech            = 30  // 语音服务
    SortOrderWebSearch         = 40  // 网络搜索
    SortOrderContentProcessing = 50  // 内容处理
    SortOrderFeishu            = 60  // 飞书
    SortOrderWechat            = 70  // 微信公众号
    SortOrderWecom             = 80  // 企业微信
    SortOrderEmail             = 90  // 邮件
    SortOrderFigma             = 100 // Figma
    SortOrderGithub            = 110 // GitHub
    SortOrderGitlab            = 120 // GitLab
)
```

### B. HTTP 端点映射

| gRPC Method | HTTP Method | HTTP Path |
|-------------|-------------|-----------|
| ListIntegrationCatalog | GET | `/v1/integration/catalog` |
| GetIntegration | GET | `/v1/integration/detail` |
| CreateIntegration | POST | `/v1/integration/create` |
| UpdateIntegration | POST | `/v1/integration/update` |
| ListIntegrations | GET | `/v1/integration/list` |
| DeleteIntegration | POST | `/v1/integration/delete` |
| TestIntegrationConnection | POST | `/v1/integration/test` |
| ListIntegrationItems | GET | `/v1/integration/item/list` |
| CreateIntegrationItem | POST | `/v1/integration/item/create` |
| UpdateIntegrationItem | POST | `/v1/integration/item/update` |
| DeleteIntegrationItem | POST | `/v1/integration/item/delete` |
| SetDefaultIntegrationItem | POST | `/v1/integration/item/set-default` |
