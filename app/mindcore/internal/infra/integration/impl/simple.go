package impl

import (
	"context"

	infraintegration "github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration"
)

type SimpleTemplate struct {
	infraintegration.BaseTemplate
	def          infraintegration.Definition
	configSchema infraintegration.Schema
	secretSchema infraintegration.Schema
}

func NewFeishuTemplate() *SimpleTemplate {
	return &SimpleTemplate{
		def: infraintegration.Definition{
			Category:               "external",
			IntegrationType:        "feishu",
			IntegrationName:        "飞书",
			IntegrationDescription: "飞书机器人/消息推送",
			ProviderType:           "feishu",
			ProviderName:           "飞书",
			ProviderDescription:    "飞书机器人/消息推送",
			Configurable:           true,
			SortOrder:              infraintegration.SortOrderFeishu,
		},
		configSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "app_id", Label: "App ID", Type: "text", Required: true, Placeholder: "cli_xxx"},
			{Name: "webhook_url", Label: "Webhook URL", Type: "url", Required: false},
		}},
		secretSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "app_secret", Label: "App Secret", Type: "password", Required: true, Secret: true},
		}},
	}
}

// ==================== 微信公众号 ====================
func NewWechatTemplate() *SimpleTemplate {
	return &SimpleTemplate{
		def: infraintegration.Definition{
			Category:               "external",
			IntegrationType:        "wechat",
			IntegrationName:        "微信公众号",
			IntegrationDescription: "微信公众号消息推送",
			ProviderType:           "wechat",
			ProviderName:           "微信公众号",
			ProviderDescription:    "微信公众号消息推送",
			Configurable:           true,
			SortOrder:              infraintegration.SortOrderWechat,
		},
		configSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "app_id", Label: "App ID", Type: "text", Required: true, Placeholder: "wxxxx"},
		}},
		secretSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "app_secret", Label: "App Secret", Type: "password", Required: true, Secret: true},
			{Name: "token", Label: "Token", Type: "text", Required: false, Secret: true},
			{Name: "encoding_aes_key", Label: "Encoding AES Key", Type: "text", Required: false, Secret: true},
		}},
	}
}

// ==================== 企业微信 ====================
func NewWecomTemplate() *SimpleTemplate {
	return &SimpleTemplate{
		def: infraintegration.Definition{
			Category:               "external",
			IntegrationType:        "wecom",
			IntegrationName:        "企业微信",
			IntegrationDescription: "企业微信消息推送",
			ProviderType:           "wecom",
			ProviderName:           "企业微信",
			ProviderDescription:    "企业微信消息推送",
			Configurable:           true,
			SortOrder:              infraintegration.SortOrderWecom,
		},
		configSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "corp_id", Label: "Corp ID", Type: "text", Required: true, Placeholder: "wxxxx"},
			{Name: "agent_id", Label: "Agent ID", Type: "text", Required: true, Placeholder: "100000"},
		}},
		secretSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "secret", Label: "Secret", Type: "password", Required: true, Secret: true},
		}},
	}
}

// ==================== 邮件 ====================
func NewEmailSMTPTemplate() *SimpleTemplate {
	return &SimpleTemplate{
		def: infraintegration.Definition{
			Category:               "external",
			IntegrationType:        "email",
			IntegrationName:        "邮件服务",
			IntegrationDescription: "SMTP 邮件发送服务",
			ProviderType:           "email_smtp",
			ProviderName:           "SMTP",
			ProviderDescription:    "SMTP 邮件发送服务",
			Configurable:           true,
			SortOrder:              infraintegration.SortOrderEmail,
		},
		configSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "smtp_host", Label: "SMTP 服务器", Type: "text", Required: true, Placeholder: "smtp.example.com"},
			{Name: "smtp_port", Label: "端口", Type: "number", Required: true, Default: 587},
			{Name: "from_name", Label: "发送者名称", Type: "text", Required: false},
			{Name: "from_email", Label: "发送者邮箱", Type: "text", Required: true, Placeholder: "noreply@example.com"},
		}},
		secretSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "username", Label: "用户名", Type: "text", Required: true},
			{Name: "password", Label: "密码", Type: "password", Required: true, Secret: true},
		}},
	}
}

// ==================== Figma ====================
func NewFigmaTemplate() *SimpleTemplate {
	return &SimpleTemplate{
		def: infraintegration.Definition{
			Category:               "external",
			IntegrationType:        "figma",
			IntegrationName:        "Figma",
			IntegrationDescription: "Figma 设计协作",
			ProviderType:           "figma",
			ProviderName:           "Figma",
			ProviderDescription:    "Figma 设计协作",
			Configurable:           true,
			SortOrder:              infraintegration.SortOrderFigma,
		},
		configSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{}},
		secretSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "access_token", Label: "Access Token", Type: "password", Required: true, Secret: true},
		}},
	}
}

// ==================== GitHub ====================
func NewGitHubTemplate() *SimpleTemplate {
	return &SimpleTemplate{
		def: infraintegration.Definition{
			Category:               "git",
			IntegrationType:        "github",
			IntegrationName:        "GitHub",
			IntegrationDescription: "代码仓库同步",
			ProviderType:           "github",
			ProviderName:           "GitHub",
			ProviderDescription:    "代码仓库同步",
			Configurable:           true,
			SortOrder:              infraintegration.SortOrderGithub,
		},
		configSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "api_url", Label: "API 地址", Type: "url", Required: false, Placeholder: "https://api.github.com", Default: "https://api.github.com"},
		}},
		secretSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "access_token", Label: "Personal Access Token", Type: "password", Required: true, Secret: true},
		}},
	}
}

// ==================== GitLab ====================
func NewGitLabTemplate() *SimpleTemplate {
	return &SimpleTemplate{
		def: infraintegration.Definition{
			Category:               "git",
			IntegrationType:        "gitlab",
			IntegrationName:        "GitLab",
			IntegrationDescription: "代码仓库同步",
			ProviderType:           "gitlab",
			ProviderName:           "GitLab",
			ProviderDescription:    "代码仓库同步",
			Configurable:           true,
			SortOrder:              infraintegration.SortOrderGitlab,
		},
		configSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "base_url", Label: "GitLab 地址", Type: "url", Required: true, Placeholder: "https://gitlab.com", Default: "https://gitlab.com"},
		}},
		secretSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "access_token", Label: "Access Token", Type: "password", Required: true, Secret: true},
		}},
	}
}

// ==================== Content Processing ====================
func NewContentProcessingTemplate() *SimpleTemplate {
	return &SimpleTemplate{
		def: infraintegration.Definition{
			Category:               "internal",
			IntegrationType:        "content_processing",
			IntegrationName:        "内容处理",
			IntegrationDescription: "内容处理服务",
			ProviderType:           "custom",
			ProviderName:           "自定义",
			ProviderDescription:    "自定义内容处理服务",
			Configurable:           true,
			SortOrder:              infraintegration.SortOrderContentProcessing,
		},
		configSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "base_url", Label: "API 地址", Type: "url", Required: true, Placeholder: "https://api.example.com"},
		}},
		secretSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "api_key", Label: "API Key", Type: "password", Required: false, Secret: true},
		}},
	}
}

// ==================== 基础方法 ====================
func (t *SimpleTemplate) Definition() infraintegration.Definition { return t.def }
func (t *SimpleTemplate) ConfigSchema() infraintegration.Schema   { return t.configSchema }
func (t *SimpleTemplate) SecretSchema() infraintegration.Schema   { return t.secretSchema }

func (t *SimpleTemplate) ValidateConfig(configJSON, secretJSON string) error {
	return t.ValidateBySchema(configJSON, secretJSON, t.ConfigSchema(), t.SecretSchema())
}

func (t *SimpleTemplate) ValidateItem(string) error { return nil }

func (t *SimpleTemplate) TestConnection(context.Context, string, string) (*infraintegration.TestResult, error) {
	return t.TestNotImplemented(t.def.ProviderType)
}

func (t *SimpleTemplate) DefaultItems(string) ([]infraintegration.ItemTemplate, error) {
	return nil, nil
}
