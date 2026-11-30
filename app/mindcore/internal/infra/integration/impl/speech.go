package impl

import (
	"context"

	infraintegration "github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration"
)

// SpeechTemplate 语音服务模板
type SpeechTemplate struct {
	infraintegration.BaseTemplate
	def          infraintegration.Definition
	configSchema infraintegration.Schema
	secretSchema infraintegration.Schema
}

func NewElevenlabsTemplate() *SpeechTemplate {
	return &SpeechTemplate{
		def: infraintegration.Definition{
			Category:               "internal",
			IntegrationType:        "speech",
			IntegrationName:        "语音服务",
			IntegrationDescription: "语音合成与识别服务",
			ProviderType:           "elevenlabs",
			ProviderName:           "ElevenLabs",
			ProviderDescription:    "ElevenLabs 语音合成服务",
			Configurable:           true,
			SortOrder:              infraintegration.SortOrderSpeech,
		},
		configSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "base_url", Label: "API 地址", Type: "url", Required: false, Placeholder: "https://api.elevenlabs.io/v1", Default: "https://api.elevenlabs.io/v1"},
			{Name: "default_voice", Label: "默认语音", Type: "text", Required: false, Placeholder: "voice_id"},
			{Name: "default_model", Label: "默认模型", Type: "text", Required: false, Default: "eleven_multilingual_v2"},
		}},
		secretSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "api_key", Label: "API Key", Type: "password", Required: true, Secret: true, Placeholder: "xi-xxx"},
		}},
	}
}

func (t *SpeechTemplate) Definition() infraintegration.Definition { return t.def }
func (t *SpeechTemplate) ConfigSchema() infraintegration.Schema   { return t.configSchema }
func (t *SpeechTemplate) SecretSchema() infraintegration.Schema   { return t.secretSchema }

func (t *SpeechTemplate) ValidateConfig(configJSON, secretJSON string) error {
	return t.ValidateBySchema(configJSON, secretJSON, t.ConfigSchema(), t.SecretSchema())
}

func (t *SpeechTemplate) ValidateItem(string) error { return nil }

func (t *SpeechTemplate) TestConnection(ctx context.Context, configJSON, secretJSON string) (*infraintegration.TestResult, error) {
	return t.TestNotImplemented(t.def.ProviderType)
}

func (t *SpeechTemplate) DefaultItems(string) ([]infraintegration.ItemTemplate, error) {
	return nil, nil
}