package impl

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/aqcool/cool-platform/pkg/security"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	infraintegration "github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration"
)

type ModelTemplate struct {
	infraintegration.BaseTemplate
	def              infraintegration.Definition
	credentialSchema infraintegration.Schema
	configSchema     infraintegration.Schema
	allowPrivate     bool
	modelQuery       string
	modelsEndpoint   func(string) string
	modelFilter      func(string) bool
	catalogProvider  string
	catalogLookup    func(context.Context, string) (map[string]modelMetadata, error)
}

func NewOpenAICompatibleTemplate() *ModelTemplate {
	template := newModelTemplate("openai_compatible", "OpenAI Compatible", "兼容 OpenAI API 的模型服务", "")
	addOpenAICompatibleModelServices(template, infraintegration.ServiceTypeEmbedding, infraintegration.ServiceTypeRerank)
	return template
}

func NewOpenAITemplate() *ModelTemplate {
	template := newModelTemplate("openai", "OpenAI", "OpenAI 模型服务", "https://api.openai.com/v1",
		infraintegration.SchemaField{Name: "org_id", Label: "Organization ID", Type: "text"},
	)
	addOpenAICompatibleModelServices(template, infraintegration.ServiceTypeEmbedding)
	addDeclaredModelServices(template, "openai_api", false,
		infraintegration.ServiceTypeImageGeneration,
		infraintegration.ServiceTypeVideoGeneration,
		infraintegration.ServiceTypeASR,
		infraintegration.ServiceTypeTTS,
		infraintegration.ServiceTypeRealtimeVoice,
		infraintegration.ServiceTypeWebSearch,
	)
	template.catalogProvider = "openai"
	return template
}

func NewAnthropicTemplate() *ModelTemplate {
	return newModelTemplate("anthropic", "Anthropic", "Anthropic Claude 模型服务", "https://api.anthropic.com/v1")
}

func NewGoogleTemplate() *ModelTemplate {
	return newModelTemplate("google", "Google AI", "Google Gemini 模型服务", "https://generativelanguage.googleapis.com/v1beta")
}

func NewAzureOpenAITemplate() *ModelTemplate {
	return newModelTemplate("azure_openai", "Azure OpenAI", "Azure OpenAI 模型服务", "",
		infraintegration.SchemaField{Name: "api_version", Label: "API Version", Type: "text", Placeholder: "2024-02-15-preview"},
	)
}

func NewDeepSeekTemplate() *ModelTemplate {
	template := newModelTemplate("deepseek", "DeepSeek", "DeepSeek 模型服务", "https://api.deepseek.com/v1")
	template.catalogProvider = "deepseek"
	return template
}

func NewZhipuTemplate() *ModelTemplate {
	template := newModelTemplate("zhipu", "智谱 AI", "智谱 GLM 模型服务", "https://open.bigmodel.cn/api/paas/v4")
	addDeclaredModelServices(template, "zhipu_api", false,
		infraintegration.ServiceTypeEmbedding,
		infraintegration.ServiceTypeRerank,
		infraintegration.ServiceTypeImageGeneration,
		infraintegration.ServiceTypeVideoGeneration,
		infraintegration.ServiceTypeASR,
		infraintegration.ServiceTypeTTS,
		infraintegration.ServiceTypeRealtimeVoice,
		infraintegration.ServiceTypeWebSearch,
	)
	template.catalogProvider = "zhipuai"
	return template
}

func NewMoonshotTemplate() *ModelTemplate {
	template := newModelTemplate("moonshot", "Moonshot", "月之暗面 Kimi 模型服务", "https://api.moonshot.cn/v1")
	addDeclaredModelServices(template, "moonshot_api", false, infraintegration.ServiceTypeWebSearch)
	template.catalogProvider = "moonshotai-cn"
	return template
}

func NewSiliconFlowTemplate() *ModelTemplate {
	template := newModelTemplate("siliconflow", "硅基流动", "SiliconCloud 模型服务", "https://api.siliconflow.cn/v1")
	template.catalogProvider = "siliconflow-cn"
	addOpenAICompatibleModelServices(template,
		infraintegration.ServiceTypeEmbedding,
		infraintegration.ServiceTypeRerank,
		infraintegration.ServiceTypeImageGeneration,
		infraintegration.ServiceTypeASR,
		infraintegration.ServiceTypeTTS,
	)
	template.def.Services = append(template.def.Services, infraintegration.ServiceDefinition{
		Type: infraintegration.ServiceTypeVideoGeneration, AdapterKey: "siliconflow_video", Discoverable: true,
	})
	// SiliconCloud also hosts OCR models, but KnowledgeIngestion does not yet
	// have a SiliconFlow OCR adapter. Keep it visible in the official service
	// surface without exposing a capability that cannot execute.
	addDeclaredModelServices(template, "siliconflow_ocr", false, infraintegration.ServiceTypeOCR)
	return template
}

func NewStepFunTemplate() *ModelTemplate {
	template := newModelTemplate("stepfun", "阶跃星辰", "StepFun 模型服务", "https://api.stepfun.com/v1")
	addDeclaredModelServices(template, "stepfun_api", false,
		infraintegration.ServiceTypeImageGeneration,
		infraintegration.ServiceTypeASR,
		infraintegration.ServiceTypeTTS,
		infraintegration.ServiceTypeRealtimeVoice,
		infraintegration.ServiceTypeWebSearch,
	)
	template.modelFilter = isStepFunChatModel
	template.catalogProvider = "stepfun"
	return template
}

func NewMinimaxTemplate() *ModelTemplate {
	template := newModelTemplate("minimax", "MiniMax", "MiniMax 模型服务", "https://api.minimaxi.com/v1")
	addDeclaredModelServices(template, "minimax_api", false,
		infraintegration.ServiceTypeImageGeneration,
		infraintegration.ServiceTypeVideoGeneration,
		infraintegration.ServiceTypeTTS,
		infraintegration.ServiceTypeMusicGeneration,
	)
	template.catalogProvider = "minimax-cn"
	return template
}

func NewBaiduQianfanTemplate() *ModelTemplate {
	template := newModelTemplate("baidu_qianfan", "百度千帆", "百度千帆 ModelBuilder 模型服务", "https://qianfan.baidubce.com/v2")
	addDeclaredModelServices(template, "baidu_qianfan_api", false,
		infraintegration.ServiceTypeEmbedding,
		infraintegration.ServiceTypeRerank,
		infraintegration.ServiceTypeImageGeneration,
		infraintegration.ServiceTypeVideoGeneration,
		infraintegration.ServiceTypeASR,
		infraintegration.ServiceTypeTTS,
		infraintegration.ServiceTypeOCR,
		infraintegration.ServiceTypeWebSearch,
	)
	return template
}

func NewVolcengineArkTemplate() *ModelTemplate {
	template := newModelTemplate("volcengine_ark", "火山方舟", "豆包及火山方舟模型服务", "https://ark.cn-beijing.volces.com/api/v3")
	addDeclaredModelServices(template, "volcengine_ark_api", false,
		infraintegration.ServiceTypeEmbedding,
		infraintegration.ServiceTypeImageGeneration,
		infraintegration.ServiceTypeVideoGeneration,
		infraintegration.ServiceTypeWebSearch,
	)
	return template
}

func NewXiaomiMiMoTemplate() *ModelTemplate {
	template := newModelTemplate("xiaomi_mimo", "小米 MiMo", "小米 MiMo 模型服务", "https://api.xiaomimimo.com/v1")
	template.catalogProvider = "xiaomi"
	template.def.Services = append(template.def.Services,
		infraintegration.ServiceDefinition{Type: infraintegration.ServiceTypeASR, AdapterKey: "xiaomi_mimo_speech", Discoverable: true},
		infraintegration.ServiceDefinition{Type: infraintegration.ServiceTypeTTS, AdapterKey: "xiaomi_mimo_speech", Discoverable: true},
	)
	return template
}

func NewAliyunDashscopeTemplate() *ModelTemplate {
	template := newModelTemplate("aliyun_dashscope", "阿里云百炼", "阿里云百炼模型服务", "https://dashscope.aliyuncs.com/compatible-mode/v1")
	addDeclaredModelServices(template, "aliyun_dashscope_api", false,
		infraintegration.ServiceTypeEmbedding,
		infraintegration.ServiceTypeRerank,
		infraintegration.ServiceTypeImageGeneration,
		infraintegration.ServiceTypeVideoGeneration,
		infraintegration.ServiceTypeASR,
		infraintegration.ServiceTypeTTS,
		infraintegration.ServiceTypeRealtimeVoice,
	)
	template.catalogProvider = "alibaba-cn"
	return template
}

// NewSenseNovaTemplate registers SenseTime's 日日新 ModelStudio OpenAI-compatible
// endpoint. 日日新的 chat endpoint is OpenAI-compatible, while model discovery
// remains on the native /v1/llm/models endpoint, so the template keeps those two
// URLs separate. The API_TOKEN is stored in the standard api_key credential slot
// so all existing runtime adapters can consume it without a provider-specific
// credential path.
func NewSenseNovaTemplate() *ModelTemplate {
	template := newModelTemplate(
		"sensenova",
		"商汤日日新",
		"商汤日日新大模型服务（OpenAI 兼容模式）",
		"https://api.sensenova.cn/compatible-mode/v2",
	)
	template.credentialSchema = infraintegration.Schema{Fields: []infraintegration.SchemaField{
		{Name: "api_key", Label: "API Token", Type: "password", Required: true, Secret: true, Placeholder: "粘贴商汤大装置生成的 API_TOKEN"},
	}}
	template.configSchema = infraintegration.Schema{Fields: []infraintegration.SchemaField{
		{
			Name:    "endpoint_mode",
			Label:   "接入地址",
			Type:    "select",
			Default: "https://api.sensenova.cn/compatible-mode/v2",
			Options: []infraintegration.SchemaOption{
				{Label: "ModelStudio 兼容 API", Value: "https://api.sensenova.cn/compatible-mode/v2"},
				{Label: "Token Plan", Value: "https://token.sensenova.cn/v1"},
				{Label: "自定义端点", Value: "custom"},
			},
		},
	}}
	template.modelsEndpoint = senseNovaModelsEndpoint
	return template
}

func newModelTemplate(providerKey, name, description, defaultEndpoint string, extraCredentialFields ...infraintegration.SchemaField) *ModelTemplate {
	credentialFields := []infraintegration.SchemaField{
		{Name: "api_key", Label: "API Key", Type: "password", Required: true, Secret: true},
	}
	credentialFields = append(credentialFields, extraCredentialFields...)
	return &ModelTemplate{
		def: infraintegration.Definition{
			Key:                 providerKey,
			Name:                name,
			Description:         description,
			ProviderKey:         providerKey,
			Version:             1,
			SortOrder:           10,
			DefaultEndpoint:     defaultEndpoint,
			CredentialType:      "api_key",
			CredentialSchemaKey: providerKey + ".api_key",
			Services: []infraintegration.ServiceDefinition{
				{Type: infraintegration.ServiceTypeChat, AdapterKey: "openai_compatible", Discoverable: true},
			},
		},
		credentialSchema: infraintegration.Schema{Fields: credentialFields},
		catalogLookup:    lookupModelsDevProvider,
	}
}

func addOpenAICompatibleModelServices(template *ModelTemplate, serviceTypes ...infraintegration.ServiceType) {
	addDeclaredModelServices(template, "openai_compatible", true, serviceTypes...)
}

// addDeclaredModelServices records the provider's official service surface.
// Discoverable is deliberately independent: false means the provider offers
// the service, but MindCore does not yet have a verified executable adapter for
// discovering and creating that capability.
func addDeclaredModelServices(template *ModelTemplate, adapterKey string, discoverable bool, serviceTypes ...infraintegration.ServiceType) {
	if !discoverable {
		adapterKey = ""
	}
	for _, serviceType := range serviceTypes {
		if _, exists := template.def.Service(serviceType); exists {
			continue
		}
		template.def.Services = append(template.def.Services, infraintegration.ServiceDefinition{
			Type: serviceType, AdapterKey: adapterKey, Discoverable: discoverable,
		})
	}
}

func (t *ModelTemplate) Definition() infraintegration.Definition { return t.def }

func (t *ModelTemplate) ConfigSchema() infraintegration.Schema {
	return t.configSchema
}

func (t *ModelTemplate) CredentialSchema() infraintegration.Schema { return t.credentialSchema }

func (t *ModelTemplate) Validate(endpoint string, config, credential map[string]any) error {
	if err := t.ValidateBySchema(config, credential, t.ConfigSchema(), t.CredentialSchema()); err != nil {
		return err
	}
	if strings.TrimSpace(endpoint) == "" {
		return fmt.Errorf("endpoint is required")
	}
	return security.ValidateOutboundURL(context.Background(), endpoint, t.allowPrivate || security.DefaultAllowPrivateOutbound())
}

func (t *ModelTemplate) TestConnection(ctx context.Context, endpoint string, config, credential map[string]any) (*infraintegration.TestResult, error) {
	return infraintegration.RunWithTimeout(ctx, 60*time.Second, func(ctx context.Context) (*infraintegration.TestResult, error) {
		models, result, err := t.fetchModels(ctx, endpoint, credential)
		if err != nil || !result.Success {
			return result, err
		}
		if len(models) == 0 {
			return &infraintegration.TestResult{Success: false, Message: "服务提供方未返回可用模型", ErrorCode: "no_models"}, nil
		}
		return &infraintegration.TestResult{Success: true, Message: "connection successful"}, nil
	})
}

func (t *ModelTemplate) DiscoverCapabilities(ctx context.Context, endpoint string, config, credential map[string]any) ([]infraintegration.CapabilityDraft, error) {
	if err := t.Validate(endpoint, config, credential); err != nil {
		return nil, err
	}
	metadata := map[string]modelMetadata{}
	catalogModels := []string{}
	if t.catalogLookup != nil && t.catalogProvider != "" {
		if catalog, catalogErr := t.catalogLookup(ctx, t.catalogProvider); catalogErr == nil {
			metadata = catalog
			catalogModels = modelIDsFromCatalog(catalog, t.modelFilter)
		}
	}
	models := catalogModels
	if len(catalogModels) == 0 || hasProviderDiscoveryBudget(ctx) {
		providerModels, result, err := t.fetchModels(ctx, endpoint, credential)
		if err != nil {
			if len(catalogModels) == 0 {
				return nil, err
			}
		} else if !result.Success {
			if len(catalogModels) == 0 {
				return nil, fmt.Errorf("%s: %s", result.ErrorCode, result.Message)
			}
		} else {
			models = mergeModelIDs(providerModels, catalogModels)
		}
	}
	items := make([]infraintegration.CapabilityDraft, 0, len(models))
	for _, model := range models {
		lowerModel := strings.ToLower(model)
		itemMetadata, ok := metadata[lowerModel]
		if !ok {
			if stripped := stripChannelPrefix(lowerModel); stripped != lowerModel {
				itemMetadata, ok = metadata[stripped]
			}
		}
		if t.def.ProviderKey == "siliconflow" {
			// models.dev prices are USD. SiliconFlow China prices are maintained as
			// a fixed CNY snapshot below, so never leak the USD values into this catalog.
			itemMetadata.InputPrice = nil
			itemMetadata.OutputPrice = nil
			itemMetadata.PriceCurrency = ""
		}
		if providerMetadata, providerOK := providerModelMetadata(t.def.ProviderKey, model); providerOK {
			itemMetadata = mergeModelMetadata(itemMetadata, providerMetadata)
			ok = true
		}
		draft := capabilityFromModelID(model, itemMetadata, ok)
		service, supported := t.def.Service(infraintegration.ServiceType(draft.CapabilityType))
		if !supported || !service.Discoverable {
			continue
		}
		items = append(items, draft)
	}
	return items, nil
}

func hasProviderDiscoveryBudget(ctx context.Context) bool {
	deadline, ok := ctx.Deadline()
	return !ok || time.Until(deadline) >= 2*time.Second
}

func modelIDsFromCatalog(catalog map[string]modelMetadata, filter func(string) bool) []string {
	models := make([]string, 0, len(catalog))
	for key, metadata := range catalog {
		modelID := strings.TrimSpace(metadata.ID)
		if modelID == "" {
			modelID = key
		}
		if modelID != "" && (filter == nil || filter(modelID)) {
			models = append(models, modelID)
		}
	}
	sort.Strings(models)
	return models
}

func mergeModelIDs(providerModels, catalogModels []string) []string {
	merged := append([]string(nil), providerModels...)
	seen := make(map[string]struct{}, len(merged))
	for _, model := range merged {
		seen[strings.ToLower(strings.TrimSpace(model))] = struct{}{}
	}
	for _, model := range catalogModels {
		key := strings.ToLower(strings.TrimSpace(model))
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		merged = append(merged, model)
	}
	return merged
}

func (t *ModelTemplate) fetchModels(ctx context.Context, endpoint string, credential map[string]any) ([]string, *infraintegration.TestResult, error) {
	allowPrivate := t.allowPrivate || security.DefaultAllowPrivateOutbound()
	baseURL := strings.TrimRight(strings.TrimSpace(endpoint), "/")
	if err := security.ValidateOutboundURL(ctx, baseURL, allowPrivate); err != nil {
		return nil, &infraintegration.TestResult{Success: false, Message: err.Error(), ErrorCode: "unsafe_endpoint"}, nil
	}
	modelsURL := baseURL + "/models"
	if t.modelsEndpoint != nil {
		modelsURL = t.modelsEndpoint(baseURL)
	}
	if err := security.ValidateOutboundURL(ctx, modelsURL, allowPrivate); err != nil {
		return nil, &infraintegration.TestResult{Success: false, Message: err.Error(), ErrorCode: "unsafe_endpoint"}, nil
	}
	if t.modelQuery != "" {
		modelsURL += "?" + t.modelQuery
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, modelsURL, nil)
	if err != nil {
		return nil, nil, err
	}
	if apiKey, _ := credential["api_key"].(string); apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	if orgID, _ := credential["org_id"].(string); orgID != "" {
		req.Header.Set("OpenAI-Organization", orgID)
	}
	resp, err := security.NewOutboundHTTPClient(allowPrivate).Do(req)
	if err != nil {
		if strings.Contains(err.Error(), "is not allowed") {
			return nil, &infraintegration.TestResult{Success: false, Message: "目标地址被出站安全策略拦截", ErrorCode: "unsafe_endpoint"}, nil
		}
		return nil, &infraintegration.TestResult{Success: false, Message: "连接失败", ErrorCode: "connection_failed"}, nil
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &infraintegration.TestResult{Success: false, Message: fmt.Sprintf("连接失败，HTTP 状态码：%d", resp.StatusCode), ErrorCode: "http_error"}, nil
	}
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, &infraintegration.TestResult{Success: false, Message: "服务提供方返回的 /models 响应无效", ErrorCode: "invalid_response"}, nil
	}
	models := make([]string, 0, len(payload.Data))
	for _, model := range payload.Data {
		if id := strings.TrimSpace(model.ID); id != "" && (t.modelFilter == nil || t.modelFilter(id)) {
			models = append(models, id)
		}
	}
	return models, &infraintegration.TestResult{Success: true}, nil
}

func senseNovaModelsEndpoint(endpoint string) string {
	parsed, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return strings.TrimRight(strings.TrimSpace(endpoint), "/") + "/models"
	}
	if strings.EqualFold(parsed.Hostname(), "token.sensenova.cn") {
		return parsed.Scheme + "://" + parsed.Host + "/v1/models"
	}
	return parsed.Scheme + "://" + parsed.Host + "/v1/llm/models"
}

func isStepFunChatModel(id string) bool {
	lower := strings.ToLower(id)
	for _, marker := range []string{"tts", "asr", "audio", "speech", "image", "video", "music"} {
		if strings.Contains(lower, marker) {
			return false
		}
	}
	return true
}

func capabilityFromModelID(id string, metadata modelMetadata, hasMetadata bool) infraintegration.CapabilityDraft {
	lower := strings.ToLower(id)
	draft := infraintegration.CapabilityDraft{
		Category:         infraintegration.CapabilityCategoryModel,
		CapabilityType:   "chat",
		ExternalID:       id,
		Name:             id,
		ExecutionMode:    "streaming",
		InputModalities:  []string{"text"},
		OutputModalities: []string{"text"},
	}
	if strings.Contains(lower, "ocr") {
		draft.Category = infraintegration.CapabilityCategoryProcessor
		draft.CapabilityType = "ocr"
		draft.ExecutionMode = "sync"
	} else if isASRModel(lower) {
		draft.Category = infraintegration.CapabilityCategoryProcessor
		draft.CapabilityType = "asr"
		draft.ExecutionMode = "streaming"
		draft.InputModalities = []string{"audio"}
		draft.OutputModalities = []string{"text"}
	} else if isTTSModel(lower) {
		draft.Category = infraintegration.CapabilityCategoryGeneration
		draft.CapabilityType = "tts"
		draft.ExecutionMode = "streaming"
		draft.InputModalities = []string{"text"}
		draft.OutputModalities = []string{"audio"}
	} else if isVideoGenerationModel(lower) {
		draft.Category = infraintegration.CapabilityCategoryGeneration
		draft.CapabilityType = "video_generation"
		draft.ExecutionMode = "async"
		draft.InputModalities = []string{"text", "image"}
		draft.OutputModalities = []string{"video"}
	} else if isImageGenerationModel(lower) {
		draft.Category = infraintegration.CapabilityCategoryGeneration
		draft.CapabilityType = "image_generation"
		draft.ExecutionMode = "sync"
		draft.InputModalities = []string{"text", "image"}
		draft.OutputModalities = []string{"image"}
	} else if strings.Contains(lower, "rerank") || strings.Contains(lower, "reranker") {
		draft.CapabilityType = "rerank"
		draft.ExecutionMode = "sync"
		draft.OutputModalities = []string{"scores"}
	} else if strings.Contains(lower, "embed") || strings.Contains(lower, "embedding") || strings.Contains(lower, "/bge-") || strings.HasPrefix(lower, "bge-") || strings.Contains(lower, "/gte-") {
		draft.CapabilityType = "embedding"
		draft.ExecutionMode = "sync"
		draft.OutputModalities = []string{"vector"}
	} else {
		if isVisionModel(lower) {
			draft.Features = appendModelFeature(draft.Features, "vision", true)
			draft.InputModalities = []string{"text", "image"}
		}
		if isReasoningModel(lower) {
			draft.Features = appendModelFeature(draft.Features, "reasoning", true)
		}
	}
	if hasMetadata {
		draft.MetadataAvailable = true
		draft.Description = metadata.Description
		if draft.Category == infraintegration.CapabilityCategoryModel || draft.CapabilityType == "asr" || draft.CapabilityType == "tts" {
			draft.ContextWindow = metadata.ContextWindow
		}
		if draft.CapabilityType == "chat" || draft.CapabilityType == "asr" || draft.CapabilityType == "tts" {
			draft.MaxOutputTokens = metadata.MaxOutputTokens
		}
		draft.BillingRates = tokenBillingRates(metadata.InputPrice, metadata.OutputPrice, metadata.PriceCurrency)
		if strings.TrimSpace(metadata.Name) != "" {
			draft.Name = metadata.Name
		}
		if len(metadata.InputModalities) > 0 {
			draft.InputModalities = metadata.InputModalities
		}
		if len(metadata.OutputModalities) > 0 {
			draft.OutputModalities = metadata.OutputModalities
		}
		draft.Features = appendModelFeature(draft.Features, "reasoning", metadata.Reasoning)
		draft.Features = appendModelFeature(draft.Features, "tool_calling", metadata.ToolCall)
		draft.Features = appendModelFeature(draft.Features, "structured_output", metadata.StructuredOutput)
		draft.Features = appendModelFeature(draft.Features, "vision", containsString(metadata.InputModalities, "image"))
	}
	return draft
}

func isVisionModel(lowerID string) bool {
	return containsAny(lowerID, "vision", "-vl", "/vl", "omni", "qvq", "4v", "glm-4.1v", "glm-4.5v")
}

func isReasoningModel(lowerID string) bool {
	return containsAny(lowerID, "deepseek-r1", "-r1-", "/r1", "thinking", "qwq", "qvq", "reasoner", "/o1", "/o3", "/o4")
}

func isASRModel(lowerID string) bool {
	return containsAny(lowerID,
		"-asr", "/asr", "speech-to-text", "speech2text", "sensevoice", "telespeech", "whisper",
	)
}

func isTTSModel(lowerID string) bool {
	return containsAny(lowerID,
		"-tts", "/tts", "text-to-speech", "text2speech", "cosyvoice", "fish-speech", "moss-ttsd", "moss-tts",
	)
}

func isVideoGenerationModel(lowerID string) bool {
	return containsAny(lowerID,
		"text-to-video", "image-to-video", "t2v", "i2v", "video-generation", "video_generation",
		"cogvideo", "hailuo", "sora", "wan2.", "wanx2.",
	)
}

func isImageGenerationModel(lowerID string) bool {
	return containsAny(lowerID,
		"text-to-image", "image-to-image", "stable-diffusion", "sdxl", "/flux", "flux.", "kolors", "qwen-image", "image-generation", "image_generation",
		"cogview", "dall-e", "gpt-image", "image-01", "seedream",
	)
}

func containsAny(value string, markers ...string) bool {
	for _, marker := range markers {
		if strings.Contains(value, marker) {
			return true
		}
	}
	return false
}

func tokenBillingRates(inputPrice, outputPrice *float64, currency string) []infraintegration.BillingRate {
	rates := make([]infraintegration.BillingRate, 0, 2)
	if inputPrice != nil {
		rates = append(rates, infraintegration.BillingRate{
			Metric:       infraintegration.BillingMetricInputTokens,
			UnitQuantity: 1_000_000,
			Price:        inputPrice,
			Currency:     currency,
		})
	}
	if outputPrice != nil {
		rates = append(rates, infraintegration.BillingRate{
			Metric:       infraintegration.BillingMetricOutputTokens,
			UnitQuantity: 1_000_000,
			Price:        outputPrice,
			Currency:     currency,
		})
	}
	return rates
}

func mergeModelMetadata(base, override modelMetadata) modelMetadata {
	if override.Name != "" {
		base.Name = override.Name
	}
	if override.Description != "" {
		base.Description = override.Description
	}
	if len(override.InputModalities) > 0 {
		base.InputModalities = override.InputModalities
	}
	if len(override.OutputModalities) > 0 {
		base.OutputModalities = override.OutputModalities
	}
	if override.ContextWindow != nil {
		base.ContextWindow = override.ContextWindow
	}
	if override.MaxOutputTokens != nil {
		base.MaxOutputTokens = override.MaxOutputTokens
	}
	if override.InputPrice != nil {
		base.InputPrice = override.InputPrice
	}
	if override.OutputPrice != nil {
		base.OutputPrice = override.OutputPrice
	}
	if override.PriceCurrency != "" {
		base.PriceCurrency = override.PriceCurrency
	}
	base.Reasoning = base.Reasoning || override.Reasoning
	base.ToolCall = base.ToolCall || override.ToolCall
	base.Attachment = base.Attachment || override.Attachment
	base.StructuredOutput = base.StructuredOutput || override.StructuredOutput
	return base
}

func appendModelFeature(features []string, feature string, enabled bool) []string {
	if !enabled || containsString(features, feature) {
		return features
	}
	return append(features, feature)
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
