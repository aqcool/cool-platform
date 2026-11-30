package impl

import (
	"context"

	infraintegration "github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration"
)

// WebSearchTemplate 网络搜索模板
type WebSearchTemplate struct {
	infraintegration.BaseTemplate
	def          infraintegration.Definition
	configSchema infraintegration.Schema
	secretSchema infraintegration.Schema
}

func NewTavilyTemplate() *WebSearchTemplate {
	return &WebSearchTemplate{
		def: infraintegration.Definition{
			Category:               "internal",
			IntegrationType:        "web_search",
			IntegrationName:        "网络搜索",
			IntegrationDescription: "网络搜索服务",
			ProviderType:           "tavily",
			ProviderName:           "Tavily",
			ProviderDescription:    "Tavily AI 搜索服务",
			Configurable:           true,
			SortOrder:              infraintegration.SortOrderWebSearch,
		},
		configSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "base_url", Label: "API 地址", Type: "url", Required: false, Placeholder: "https://api.tavily.com", Default: "https://api.tavily.com"},
			{Name: "max_results", Label: "最大结果数", Type: "number", Required: false, Default: 5},
			{Name: "search_depth", Label: "搜索深度", Type: "select", Required: false, Default: "basic", Options: []infraintegration.SchemaOption{
				{Label: "基础", Value: "basic"},
				{Label: "深度", Value: "advanced"},
			}},
		}},
		secretSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "api_key", Label: "API Key", Type: "password", Required: true, Secret: true, Placeholder: "tvly-xxx"},
		}},
	}
}

func NewBingSearchTemplate() *WebSearchTemplate {
	return &WebSearchTemplate{
		def: infraintegration.Definition{
			Category:               "internal",
			IntegrationType:        "web_search",
			IntegrationName:        "网络搜索",
			IntegrationDescription: "网络搜索服务",
			ProviderType:           "bing_search",
			ProviderName:           "Bing Search",
			ProviderDescription:    "Bing 搜索服务",
			Configurable:           true,
			SortOrder:              infraintegration.SortOrderWebSearch,
		},
		configSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "base_url", Label: "API 地址", Type: "url", Required: false, Placeholder: "https://api.bing.microsoft.com/v7.0", Default: "https://api.bing.microsoft.com/v7.0"},
			{Name: "max_results", Label: "最大结果数", Type: "number", Required: false, Default: 5},
		}},
		secretSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "api_key", Label: "API Key", Type: "password", Required: true, Secret: true, Placeholder: "xxx"},
		}},
	}
}

func NewGoogleSearchTemplate() *WebSearchTemplate {
	return &WebSearchTemplate{
		def: infraintegration.Definition{
			Category:               "internal",
			IntegrationType:        "web_search",
			IntegrationName:        "网络搜索",
			IntegrationDescription: "网络搜索服务",
			ProviderType:           "google_search",
			ProviderName:           "Google Search",
			ProviderDescription:    "Google 搜索服务",
			Configurable:           true,
			SortOrder:              infraintegration.SortOrderWebSearch,
		},
		configSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "base_url", Label: "API 地址", Type: "url", Required: false, Placeholder: "https://customsearch.googleapis.com", Default: "https://customsearch.googleapis.com"},
			{Name: "max_results", Label: "最大结果数", Type: "number", Required: false, Default: 5},
			{Name: "search_engine_id", Label: "搜索引擎 ID", Type: "text", Required: true, Placeholder: "xxx"},
		}},
		secretSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "api_key", Label: "API Key", Type: "password", Required: true, Secret: true, Placeholder: "xxx"},
		}},
	}
}

func NewExaTemplate() *WebSearchTemplate {
	return &WebSearchTemplate{
		def: infraintegration.Definition{
			Category:               "internal",
			IntegrationType:        "web_search",
			IntegrationName:        "网络搜索",
			IntegrationDescription: "网络搜索服务",
			ProviderType:           "exa",
			ProviderName:           "Exa",
			ProviderDescription:    "Exa AI 搜索服务",
			Configurable:           true,
			SortOrder:              infraintegration.SortOrderWebSearch,
		},
		configSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "base_url", Label: "API 地址", Type: "url", Required: false, Placeholder: "https://api.exa.ai", Default: "https://api.exa.ai"},
			{Name: "max_results", Label: "最大结果数", Type: "number", Required: false, Default: 5},
		}},
		secretSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "api_key", Label: "API Key", Type: "password", Required: true, Secret: true, Placeholder: "xxx"},
		}},
	}
}

func NewSearxngTemplate() *WebSearchTemplate {
	return &WebSearchTemplate{
		def: infraintegration.Definition{
			Category:               "internal",
			IntegrationType:        "web_search",
			IntegrationName:        "网络搜索",
			IntegrationDescription: "网络搜索服务",
			ProviderType:           "searxng",
			ProviderName:           "SearXNG",
			ProviderDescription:    "SearXNG 自托管搜索服务",
			Configurable:           true,
			SortOrder:              infraintegration.SortOrderWebSearch,
		},
		configSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "base_url", Label: "API 地址", Type: "url", Required: true, Placeholder: "http://localhost:8888"},
			{Name: "max_results", Label: "最大结果数", Type: "number", Required: false, Default: 5},
		}},
		secretSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{}},
	}
}

func (t *WebSearchTemplate) Definition() infraintegration.Definition { return t.def }
func (t *WebSearchTemplate) ConfigSchema() infraintegration.Schema   { return t.configSchema }
func (t *WebSearchTemplate) SecretSchema() infraintegration.Schema   { return t.secretSchema }

func (t *WebSearchTemplate) ValidateConfig(configJSON, secretJSON string) error {
	return t.ValidateBySchema(configJSON, secretJSON, t.ConfigSchema(), t.SecretSchema())
}

func (t *WebSearchTemplate) ValidateItem(string) error { return nil }

func (t *WebSearchTemplate) TestConnection(ctx context.Context, configJSON, secretJSON string) (*infraintegration.TestResult, error) {
	return t.TestNotImplemented(t.def.ProviderType)
}

func (t *WebSearchTemplate) DefaultItems(string) ([]infraintegration.ItemTemplate, error) {
	return nil, nil
}