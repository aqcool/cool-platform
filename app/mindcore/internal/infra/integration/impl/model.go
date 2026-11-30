package impl

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	infraintegration "github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration"
)

type ModelTemplate struct {
	infraintegration.BaseTemplate
	def          infraintegration.Definition
	secretSchema infraintegration.Schema
	defaultURL   string
	httpClient   *http.Client
}

func NewOpenAICompatibleTemplate() *ModelTemplate {
	return newModelTemplate("openai_compatible", "OpenAI Compatible", "兼容 OpenAI API 的模型服务", "")
}

func NewOpenAITemplate() *ModelTemplate {
	return newModelTemplate("openai", "OpenAI", "OpenAI 模型服务", "https://api.openai.com/v1",
		infraintegration.SchemaField{Name: "org_id", Label: "Org ID", Type: "text", Required: false, Secret: true},
	)
}

func NewAnthropicTemplate() *ModelTemplate {
	return newModelTemplate("anthropic", "Anthropic", "Anthropic Claude 模型服务", "https://api.anthropic.com/v1")
}

func NewGoogleTemplate() *ModelTemplate {
	return newModelTemplate("google", "Google AI", "Google Gemini 模型服务", "https://generativelanguage.googleapis.com/v1beta")
}

func NewAzureOpenAITemplate() *ModelTemplate {
	return newModelTemplate("azure_openai", "Azure OpenAI", "Azure OpenAI 模型服务", "",
		infraintegration.SchemaField{Name: "api_version", Label: "API Version", Type: "text", Required: false, Placeholder: "2024-02-15-preview"},
	)
}

func NewDeepSeekTemplate() *ModelTemplate {
	return newModelTemplate("deepseek", "DeepSeek", "DeepSeek 模型服务", "https://api.deepseek.com/v1")
}

func NewZhipuTemplate() *ModelTemplate {
	return newModelTemplate("zhipu", "智谱 AI", "智谱 GLM 模型服务", "https://open.bigmodel.cn/api/paas/v4")
}

func NewMoonshotTemplate() *ModelTemplate {
	return newModelTemplate("moonshot", "Moonshot", "月之暗面 Kimi 模型服务", "https://api.moonshot.cn/v1")
}

func NewMinimaxTemplate() *ModelTemplate {
	return newModelTemplate("minimax", "MiniMax", "MiniMax 模型服务", "https://api.minimax.chat/v1")
}

func NewBaiduQianfanTemplate() *ModelTemplate {
	return newModelTemplate("baidu_qianfan", "百度千帆", "百度千帆模型服务", "")
}

func NewAliyunDashscopeTemplate() *ModelTemplate {
	return newModelTemplate("aliyun_dashscope", "阿里云灵积", "阿里云通义千问模型服务", "https://dashscope.aliyuncs.com/compatible-mode/v1")
}

func NewOllamaTemplate() *ModelTemplate {
	return newModelTemplate("ollama", "Ollama", "Ollama 本地模型服务", "http://localhost:11434/v1")
}

func newModelTemplate(providerType, name, description, defaultURL string, extraSecretFields ...infraintegration.SchemaField) *ModelTemplate {
	secretFields := []infraintegration.SchemaField{
		{Name: "api_key", Label: "API Key", Type: "password", Required: true, Secret: true, Placeholder: "sk-xxx"},
	}
	secretFields = append(secretFields, extraSecretFields...)

	return &ModelTemplate{
		def: infraintegration.Definition{
			Category:               "internal",
			IntegrationType:        "model",
			IntegrationName:        "模型服务",
			IntegrationDescription: "模型服务提供商与模型配置",
			ProviderType:           providerType,
			ProviderName:           name,
			ProviderDescription:    description,
			Configurable:           true,
			SortOrder:              infraintegration.SortOrderModel,
		},
		secretSchema: infraintegration.Schema{Fields: secretFields},
		defaultURL:   defaultURL,
		httpClient:   &http.Client{Timeout: 10 * time.Second},
	}
}

func (t *ModelTemplate) Definition() infraintegration.Definition {
	return t.def
}

func (t *ModelTemplate) ConfigSchema() infraintegration.Schema {
	return infraintegration.Schema{Fields: []infraintegration.SchemaField{
		{Name: "base_url", Label: "API 地址", Type: "url", Required: true, Placeholder: "https://api.example.com/v1", Default: t.defaultURL},
		{Name: "timeout", Label: "超时时间", Type: "number", Required: false, Default: 60},
	}}
}

func (t *ModelTemplate) SecretSchema() infraintegration.Schema {
	return t.secretSchema
}

func (t *ModelTemplate) ItemSchema() infraintegration.Schema {
	return infraintegration.Schema{Fields: []infraintegration.SchemaField{
		{
			Name:     "type",
			Label:    "模型类型",
			Type:     "select",
			Required: true,
			Default:  "chat_model",
			Options: []infraintegration.SchemaOption{
				{Label: "对话模型", Value: "chat_model"},
				{Label: "Embedding 模型", Value: "embedding_model"},
				{Label: "Rerank 模型", Value: "rerank_model"},
				{Label: "视觉模型", Value: "vision_model"},
			},
		},
		{Name: "max_tokens", Label: "上下文长度", Type: "number", Required: false, Placeholder: "4096", Suffix: "tokens", Default: 4096},
		{
			Name:        "dimensions",
			Label:       "输出维度",
			Type:        "number",
			Required:    false,
			Placeholder: "1024",
			Suffix:      "维",
			VisibleWhen: &infraintegration.VisibleWhen{Field: "type", In: []string{"embedding_model"}},
		},
		{
			Name:        "capabilities",
			Label:       "模型能力",
			Type:        "capability_editor",
			Required:    false,
			Default:     map[string]bool{"thinking": false, "image": false, "tool": false},
			VisibleWhen: &infraintegration.VisibleWhen{Field: "type", In: []string{"chat_model", "vision_model"}},
		},
	}}
}

func (t *ModelTemplate) ValidateConfig(configJSON, secretJSON string) error {
	return t.ValidateBySchema(configJSON, secretJSON, t.ConfigSchema(), t.SecretSchema())
}

func (t *ModelTemplate) ValidateItem(dataJSON string) error {
	if strings.TrimSpace(dataJSON) == "" {
		return nil
	}
	var data struct {
		Type   string `json:"type"`
		Config struct {
			MaxTokens  int `json:"max_tokens"`
			Dimensions int `json:"dimensions"`
		} `json:"config"`
		Capabilities *struct {
			Thinking     bool `json:"thinking"`
			ImageSupport bool `json:"image_support"`
			ToolCalling  bool `json:"tool_calling"`
		} `json:"capabilities"`
	}
	if err := json.Unmarshal([]byte(dataJSON), &data); err != nil {
		return err
	}
	if data.Type != "" && data.Type != "chat_model" && data.Type != "embedding_model" && data.Type != "rerank_model" && data.Type != "vision_model" {
		return fmt.Errorf("model integration item data.type must be chat_model, embedding_model, rerank_model or vision_model")
	}
	if data.Type == "" {
		data.Type = "chat_model"
	}
	if data.Type == "embedding_model" && data.Capabilities != nil {
		return fmt.Errorf("embedding model item must not contain capabilities")
	}
	if data.Type == "rerank_model" && data.Capabilities != nil {
		return fmt.Errorf("rerank model item must not contain capabilities")
	}
	if data.Type == "vision_model" && data.Capabilities != nil && !data.Capabilities.ImageSupport {
		return fmt.Errorf("vision model item must enable image_support")
	}
	return nil
}

func (t *ModelTemplate) TestConnection(ctx context.Context, configJSON, secretJSON string) (*infraintegration.TestResult, error) {
	var cfg struct {
		BaseURL string `json:"base_url"`
	}
	var sec struct {
		APIKey string `json:"api_key"`
	}
	_ = json.Unmarshal([]byte(configJSON), &cfg)
	_ = json.Unmarshal([]byte(secretJSON), &sec)

	return infraintegration.RunWithTimeout(ctx, 10*time.Second, func(ctx context.Context) (*infraintegration.TestResult, error) {
		baseURL := strings.TrimRight(cfg.BaseURL, "/")
		if baseURL == "" {
			return &infraintegration.TestResult{Success: false, Message: "missing required field: base_url", ErrorCode: "invalid_config"}, nil
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/models", nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+sec.APIKey)

		resp, err := t.httpClient.Do(req)
		if err != nil {
			return &infraintegration.TestResult{Success: false, Message: fmt.Sprintf("connection failed: %v", err), ErrorCode: "connection_failed"}, nil
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		bodyText := string(body)
		if len(bodyText) > 200 {
			bodyText = bodyText[:200] + "..."
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return &infraintegration.TestResult{Success: true, Message: "connection successful"}, nil
		}
		return &infraintegration.TestResult{
			Success:   false,
			Message:   fmt.Sprintf("connection failed with status %d: %s", resp.StatusCode, bodyText),
			ErrorCode: "http_error",
		}, nil
	})
}

func (t *ModelTemplate) DefaultItems(configJSON string) ([]infraintegration.ItemTemplate, error) {
	var cfg struct {
		Models []struct {
			Name         string `json:"name"`
			MaxTokens    int    `json:"max_tokens"`
			ThinkingMode bool   `json:"thinking_mode"`
			ImageSupport bool   `json:"image_support"`
			ToolCalling  bool   `json:"tool_calling"`
		} `json:"models"`
	}
	if configJSON != "" {
		if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
			return nil, err
		}
	}
	items := make([]infraintegration.ItemTemplate, 0, len(cfg.Models))
	for i, model := range cfg.Models {
		if strings.TrimSpace(model.Name) == "" {
			continue
		}
		items = append(items, infraintegration.ItemTemplate{
			ItemKey:   model.Name,
			Name:      model.Name,
			Status:    1,
			IsDefault: i == 0,
			Priority:  int32(i),
			Data: map[string]any{
				"type": "chat_model",
				"config": map[string]any{
					"max_tokens": model.MaxTokens,
				},
				"capabilities": map[string]any{
					"thinking":      model.ThinkingMode,
					"image_support": model.ImageSupport,
					"tool_calling":  model.ToolCalling,
				},
			},
		})
	}
	return items, nil
}
