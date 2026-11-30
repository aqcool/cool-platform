package agent

import (
	"context"
	"fmt"
	"strings"

	"trpc.group/trpc-go/trpc-agent-go/model"
	"trpc.group/trpc-go/trpc-agent-go/model/openai"
)

// ModelConfig holds resolved LLM connection settings for constructing a model instance.
// The workflow adapter populates it from the tenant's integration config and hands
// it to NewModel on every call, so agent stays free of integration/adapter types.
type ModelConfig struct {
	ProviderType string // provider driver key (e.g. openai_compatible, deepseek)
	Endpoint     string // OpenAI-compatible base URL
	APIKey       string // Bearer token
	DefaultModel string // Model name (e.g. qwen-plus, deepseek-chat)
}

// NewModel builds a per-tenant trpc-agent-go model instance from the resolved LLM config.
//
// A fresh instance is constructed on every call so that concurrent tenants never
// share endpoint/apiKey state (multi-tenant isolation, spec FR-002). The variant
// is inferred from the endpoint: DashScope -> Qwen (so that enable_thinking maps
// to the DashScope/Qwen-native "enabled_thinking" field), DeepSeek is left to
// trpc-agent-go's built-in inference, otherwise the default OpenAI-compatible
// variant is used.
//
// This does NOT read environment variables: the integration config is the single
// source of truth.
func NewModel(cfg ModelConfig) (model.Model, error) {
	if !IsProviderRuntimeSupported(cfg.ProviderType) {
		return nil, fmt.Errorf("model provider %q is not backed by a runtime driver", cfg.ProviderType)
	}
	name := cfg.DefaultModel
	opts := []openai.Option{
		openai.WithAPIKey(cfg.APIKey),
		openai.WithBaseURL(cfg.Endpoint),
		openai.WithHTTPClientOptions(openai.WithHTTPClientTransport(modelHTTPTransport(allowsPrivateModelEndpoint(cfg.ProviderType)))),
	}
	if v, ok := inferVariant(cfg.Endpoint, cfg.DefaultModel); ok {
		opts = append(opts, openai.WithVariant(v))
	}
	base := openai.New(name, opts...)
	if isDashScopeEndpoint(cfg.Endpoint) {
		return &thinkingFieldModel{
			Model: base,
			key:   "enable_thinking",
		}, nil
	}
	return base, nil
}

func allowsPrivateModelEndpoint(providerType string) bool {
	providerType = strings.ToLower(strings.TrimSpace(providerType))
	// Empty is reserved for internal callers/tests predating persisted provider
	// identity. User-created integrations always have an explicit provider.
	return providerType == ""
}

// IsProviderRuntimeSupported reports whether MindCore has a real model runtime
// driver for the provider. An empty value is accepted for internal callers and
// tests that predate provider-aware resolution; persisted integrations always
// pass an explicit provider type.
func IsProviderRuntimeSupported(providerType string) bool {
	switch strings.ToLower(strings.TrimSpace(providerType)) {
	case "", "openai", "openai_compatible", "custom", "deepseek", "zhipu", "moonshot", "aliyun_dashscope", "siliconflow", "stepfun", "minimax", "baidu_qianfan", "volcengine_ark", "xiaomi_mimo":
		return true
	default:
		return false
	}
}

// thinkingFieldModel adapts provider-specific thinking field names at the
// project boundary. trpc-agent-go v1.10 emits enabled_thinking for its Qwen
// variant, while DashScope's OpenAI-compatible API expects enable_thinking.
// Keeping the translation here avoids leaking provider wire quirks into Agent
// and Workflow request construction.
type thinkingFieldModel struct {
	model.Model
	key string
}

func (m *thinkingFieldModel) GenerateContent(ctx context.Context, request *model.Request) (<-chan *model.Response, error) {
	return m.Model.GenerateContent(ctx, translateThinkingField(request, m.key))
}

func translateThinkingField(request *model.Request, key string) *model.Request {
	if request == nil || request.ThinkingEnabled == nil || strings.TrimSpace(key) == "" {
		return request
	}
	out := *request
	out.GenerationConfig = request.GenerationConfig
	value := *request.ThinkingEnabled
	out.ThinkingEnabled = nil
	out.ExtraFields = make(map[string]any, len(request.ExtraFields)+1)
	for field, fieldValue := range request.ExtraFields {
		out.ExtraFields[field] = fieldValue
	}
	out.ExtraFields[key] = value
	return &out
}

func isDashScopeEndpoint(endpoint string) bool {
	return strings.Contains(strings.ToLower(endpoint), "dashscope")
}

// inferVariant picks the trpc-agent-go variant from endpoint signals.
// Returns ok=false to fall back to openai.New's built-in inference (which already
// detects DeepSeek from the base URL) when no provider-specific behavior is
// required. Do not infer Qwen from the model name alone: OpenAI-compatible
// providers such as SiliconFlow expose Qwen models but do not necessarily accept
// DashScope-specific request fields.
func inferVariant(endpoint, modelName string) (openai.Variant, bool) {
	combined := strings.ToLower(endpoint + " " + modelName)
	switch {
	case strings.Contains(combined, "dashscope.aliyuncs.com"), strings.Contains(combined, "dashscope"):
		return openai.VariantQwen, true
	default:
		// Let openai.New infer (it handles DeepSeek from base URL); otherwise OpenAI.
		return "", false
	}
}
