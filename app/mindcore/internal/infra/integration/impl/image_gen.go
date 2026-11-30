package impl

import (
	"context"

	infraintegration "github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration"
)

// ImageGenTemplate 图像生成模板
type ImageGenTemplate struct {
	infraintegration.BaseTemplate
	def          infraintegration.Definition
	configSchema infraintegration.Schema
	secretSchema infraintegration.Schema
}

func NewStabilityTemplate() *ImageGenTemplate {
	return &ImageGenTemplate{
		def: infraintegration.Definition{
			Category:               "internal",
			IntegrationType:        "image_gen",
			IntegrationName:        "图像生成",
			IntegrationDescription: "AI 图像生成服务",
			ProviderType:           "stability",
			ProviderName:           "Stability AI",
			ProviderDescription:    "Stability AI 图像生成服务",
			Configurable:           true,
			SortOrder:              infraintegration.SortOrderImageGen,
		},
		configSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "base_url", Label: "API 地址", Type: "url", Required: false, Placeholder: "https://api.stability.ai/v1", Default: "https://api.stability.ai/v1"},
			{Name: "default_size", Label: "默认尺寸", Type: "text", Required: false, Placeholder: "1024x1024", Default: "1024x1024"},
			{Name: "default_steps", Label: "默认步数", Type: "number", Required: false, Default: 30},
		}},
		secretSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "api_key", Label: "API Key", Type: "password", Required: true, Secret: true, Placeholder: "sk-xxx"},
		}},
	}
}

func NewMidjourneyTemplate() *ImageGenTemplate {
	return &ImageGenTemplate{
		def: infraintegration.Definition{
			Category:               "internal",
			IntegrationType:        "image_gen",
			IntegrationName:        "图像生成",
			IntegrationDescription: "AI 图像生成服务",
			ProviderType:           "midjourney",
			ProviderName:           "Midjourney",
			ProviderDescription:    "Midjourney 图像生成服务",
			Configurable:           true,
			SortOrder:              infraintegration.SortOrderImageGen,
		},
		configSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "base_url", Label: "API 地址", Type: "url", Required: false, Placeholder: "https://api.midjourney.com"},
		}},
		secretSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "api_key", Label: "API Key", Type: "password", Required: true, Secret: true, Placeholder: "xxx"},
		}},
	}
}

func (t *ImageGenTemplate) Definition() infraintegration.Definition { return t.def }
func (t *ImageGenTemplate) ConfigSchema() infraintegration.Schema   { return t.configSchema }
func (t *ImageGenTemplate) SecretSchema() infraintegration.Schema   { return t.secretSchema }

func (t *ImageGenTemplate) ValidateConfig(configJSON, secretJSON string) error {
	return t.ValidateBySchema(configJSON, secretJSON, t.ConfigSchema(), t.SecretSchema())
}

func (t *ImageGenTemplate) ValidateItem(string) error { return nil }

func (t *ImageGenTemplate) TestConnection(ctx context.Context, configJSON, secretJSON string) (*infraintegration.TestResult, error) {
	return t.TestNotImplemented(t.def.ProviderType)
}

func (t *ImageGenTemplate) DefaultItems(string) ([]infraintegration.ItemTemplate, error) {
	return nil, nil
}
