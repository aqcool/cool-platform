package impl

import infraintegration "github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration"

func NewRegistry() *infraintegration.Registry {
	return infraintegration.NewRegistry(
		// Model - LLM 模型服务 (SortOrder: 10)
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

		// Image Gen - 图像生成 (SortOrder: 20)
		NewStabilityTemplate(),
		NewMidjourneyTemplate(),

		// Speech - 语音服务 (SortOrder: 30)
		NewElevenlabsTemplate(),

		// Web Search - 网络搜索 (SortOrder: 40)
		NewTavilyTemplate(),
		NewBingSearchTemplate(),
		NewGoogleSearchTemplate(),
		NewExaTemplate(),
		NewSearxngTemplate(),

		// Content Processing - 内容处理 (SortOrder: 50)
		NewContentProcessingTemplate(),

		// Feishu - 飞书 (SortOrder: 60)
		NewFeishuTemplate(),

		// Wechat - 微信公众号 (SortOrder: 70)
		NewWechatTemplate(),

		// Wecom - 企业微信 (SortOrder: 80)
		NewWecomTemplate(),

		// Email - 邮件服务 (SortOrder: 90)
		NewEmailSMTPTemplate(),

		// Figma (SortOrder: 100)
		NewFigmaTemplate(),

		// GitHub (SortOrder: 110)
		NewGitHubTemplate(),

		// GitLab (SortOrder: 120)
		NewGitLabTemplate(),
	)
}