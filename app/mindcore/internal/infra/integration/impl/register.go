package impl

import infraintegration "github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration"

func NewRegistry() *infraintegration.Registry {
	return infraintegration.NewRegistry(
		// Model providers use the current OpenAI-compatible runtime driver. Native
		// Anthropic, Google and Azure OpenAI templates remain hidden until their
		// runtime drivers exist.
		NewOpenAITemplate(),
		NewDeepSeekTemplate(),
		NewZhipuTemplate(),
		NewMoonshotTemplate(),
		NewSiliconFlowTemplate(),
		NewStepFunTemplate(),
		NewMinimaxTemplate(),
		NewBaiduQianfanTemplate(),
		NewVolcengineArkTemplate(),
		NewXiaomiMiMoTemplate(),
		NewAliyunDashscopeTemplate(),
		NewSenseNovaTemplate(),
		NewOpenAICompatibleTemplate(),
		// Document providers expose only the services implemented by their adapters.
		// HunyuanOCR uses an OpenAI-compatible self-hosted endpoint. TurboOCR uses
		// its native self-hosted gRPC protocol.
		NewPaddleOCRTemplate(),
		NewMinerUTemplate(),
		NewHunyuanOCRTemplate(),
		NewTurboOCRTemplate(),
		// Self-hosted only. This template never starts an official VideoRAG or
		// embedded model runtime inside MindCore.
		NewMediaProcessorTemplate(),
	)
}
