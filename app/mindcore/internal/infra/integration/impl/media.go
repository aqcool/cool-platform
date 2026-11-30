package impl

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/aqcool/cool-platform/pkg/security"
	"io"
	"net/http"
	"strings"
	"time"

	infraintegration "github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration"
)

// mediaProcessorTemplate describes a private, self-hosted implementation of
// the MindCore media processor protocol. MindCore never embeds or starts the
// model runtime represented by this Integration.
type mediaProcessorTemplate struct {
	infraintegration.BaseTemplate
}

func NewMediaProcessorTemplate() *mediaProcessorTemplate { return &mediaProcessorTemplate{} }

func (t *mediaProcessorTemplate) Definition() infraintegration.Definition {
	return infraintegration.Definition{
		Key: "media_processor", Name: "MindCore Media Processor", ProviderKey: "self_hosted_media",
		Description: "私有部署的 ASR、音频事件与多模态向量服务", Version: 1, SortOrder: 24,
		CredentialType: "bearer_token", CredentialSchemaKey: "media_processor.token",
		Services: []infraintegration.ServiceDefinition{
			{Type: infraintegration.ServiceTypeASR, AdapterKey: "media_processor", Discoverable: true},
			{Type: infraintegration.ServiceTypeAudioEvent, AdapterKey: "media_processor", Discoverable: true},
			{Type: infraintegration.ServiceTypeEmbedding, AdapterKey: "media_processor", Discoverable: true},
		},
	}
}

func (t *mediaProcessorTemplate) ConfigSchema() infraintegration.Schema {
	return infraintegration.Schema{Fields: []infraintegration.SchemaField{
		{Name: "asr_model", Label: "ASR 模型", Type: "text", Placeholder: "例如 whisper-large-v3"},
		{Name: "audio_event_model", Label: "音频事件模型", Type: "text", Placeholder: "留空则不发现该能力"},
		{Name: "multimodal_model", Label: "多模态 Embedding", Type: "text", Placeholder: "留空则不发现该能力"},
	}}
}

func (t *mediaProcessorTemplate) CredentialSchema() infraintegration.Schema {
	return infraintegration.Schema{Fields: []infraintegration.SchemaField{
		{Name: "token", Label: "Bearer Token", Type: "password", Secret: true, Placeholder: "内网无鉴权时可留空"},
	}}
}

func (t *mediaProcessorTemplate) Validate(endpoint string, config, credential map[string]any) error {
	if err := t.ValidateBySchema(config, credential, t.ConfigSchema(), t.CredentialSchema()); err != nil {
		return err
	}
	if strings.TrimSpace(endpoint) == "" {
		return fmt.Errorf("endpoint is required")
	}
	if mediaConfigValue(config, "asr_model") == "" && mediaConfigValue(config, "audio_event_model") == "" && mediaConfigValue(config, "multimodal_model") == "" {
		return fmt.Errorf("at least one media model must be configured")
	}
	// This template exists only for operator-controlled private deployments.
	return security.ValidateOutboundURL(context.Background(), endpoint, true)
}

func (t *mediaProcessorTemplate) TestConnection(ctx context.Context, endpoint string, config, credential map[string]any) (*infraintegration.TestResult, error) {
	return infraintegration.RunWithTimeout(ctx, 15*time.Second, func(ctx context.Context) (*infraintegration.TestResult, error) {
		if err := t.Validate(endpoint, config, credential); err != nil {
			return &infraintegration.TestResult{Success: false, Message: err.Error(), ErrorCode: "invalid_configuration"}, nil
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(strings.TrimSpace(endpoint), "/")+"/health", nil)
		if err != nil {
			return nil, err
		}
		setMediaAuthorization(request, credential)
		response, err := security.NewOutboundHTTPClient(security.DefaultAllowPrivateOutbound()).Do(request)
		if err != nil {
			return &infraintegration.TestResult{Success: false, Message: "连接失败", ErrorCode: "connection_failed"}, nil
		}
		defer response.Body.Close()
		payload, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return &infraintegration.TestResult{Success: false, Message: fmt.Sprintf("健康检查返回状态码：%d", response.StatusCode), ErrorCode: "http_error"}, nil
		}
		var health struct {
			Status string `json:"status"`
		}
		if err := json.Unmarshal(payload, &health); err != nil || !strings.EqualFold(strings.TrimSpace(health.Status), "ok") {
			return &infraintegration.TestResult{Success: false, Message: "健康检查响应无效", ErrorCode: "invalid_response"}, nil
		}
		return &infraintegration.TestResult{Success: true, Message: "connection successful"}, nil
	})
}

func (t *mediaProcessorTemplate) DiscoverCapabilities(_ context.Context, endpoint string, config, credential map[string]any) ([]infraintegration.CapabilityDraft, error) {
	if err := t.Validate(endpoint, config, credential); err != nil {
		return nil, err
	}
	items := make([]infraintegration.CapabilityDraft, 0, 3)
	if model := mediaConfigValue(config, "asr_model"); model != "" {
		items = append(items, infraintegration.CapabilityDraft{
			Category: infraintegration.CapabilityCategoryProcessor, CapabilityType: "asr", ExternalID: model, Name: model,
			Description: "带时间戳的离线语音识别与可选匿名说话人分离", ExecutionMode: "sync",
			Features:        []string{"timestamps", "language_detection", "diarization", "anonymous_speakers"},
			InputModalities: []string{"audio"}, OutputModalities: []string{"text", "json"},
			BillingRates:      []infraintegration.BillingRate{{Metric: infraintegration.BillingMetricAudioDurationMS, UnitQuantity: 1000}},
			MetadataAvailable: true,
		})
	}
	if model := mediaConfigValue(config, "audio_event_model"); model != "" {
		items = append(items, infraintegration.CapabilityDraft{
			Category: infraintegration.CapabilityCategoryProcessor, CapabilityType: "audio_event", ExternalID: model, Name: model,
			Description: "非语言声音事件检测", ExecutionMode: "sync", Features: []string{"timestamps", "confidence"},
			InputModalities: []string{"audio"}, OutputModalities: []string{"json"},
			BillingRates:      []infraintegration.BillingRate{{Metric: infraintegration.BillingMetricAudioDurationMS, UnitQuantity: 1000}},
			MetadataAvailable: true,
		})
	}
	if model := mediaConfigValue(config, "multimodal_model"); model != "" {
		items = append(items, infraintegration.CapabilityDraft{
			Category: infraintegration.CapabilityCategoryModel, CapabilityType: "embedding", ExternalID: model, Name: model,
			Description: "统一文本、音频、图像和视频语义空间的离线向量模型", ExecutionMode: "sync",
			Features:        []string{"multimodal", "cross_modal_retrieval"},
			InputModalities: []string{"text", "audio", "image", "video"}, OutputModalities: []string{"embedding"},
			BillingRates:      []infraintegration.BillingRate{{Metric: infraintegration.BillingMetricRequest, UnitQuantity: 1}},
			MetadataAvailable: true,
		})
	}
	return items, nil
}

func mediaConfigValue(config map[string]any, key string) string {
	value, _ := config[key].(string)
	return strings.TrimSpace(value)
}

func setMediaAuthorization(request *http.Request, credential map[string]any) {
	token, _ := credential["token"].(string)
	if token = strings.TrimSpace(token); token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
}
