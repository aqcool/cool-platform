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
	parserentity "github.com/aqcool/cool-platform/app/mindcore/internal/infra/parser/entity"
)

const (
	hunyuanOCRMaxInputTokens  = int32(16_384)
	hunyuanOCRMaxOutputTokens = int32(16_384)
)

type hunyuanOCRTemplate struct {
	infraintegration.BaseTemplate
	def infraintegration.Definition
}

func NewHunyuanOCRTemplate() *hunyuanOCRTemplate {
	return &hunyuanOCRTemplate{
		def: infraintegration.Definition{
			Key:                 "hunyuan_ocr",
			Name:                "混元 OCR",
			Description:         "HunyuanOCR 自部署文字识别与文档理解服务",
			Icon:                "hunyuan",
			ProviderKey:         "hunyuan_ocr",
			Version:             1,
			SortOrder:           22,
			CredentialType:      "api_key",
			CredentialSchemaKey: "hunyuan_ocr.api_key",
			Services: []infraintegration.ServiceDefinition{
				{Type: infraintegration.ServiceTypeOCR, AdapterKey: "hunyuan_ocr", Discoverable: true},
				{Type: infraintegration.ServiceTypeDocumentParse, AdapterKey: "hunyuan_ocr", Discoverable: true},
			},
		},
	}
}

func (t *hunyuanOCRTemplate) Definition() infraintegration.Definition { return t.def }

func (t *hunyuanOCRTemplate) ConfigSchema() infraintegration.Schema {
	return infraintegration.Schema{}
}

func (t *hunyuanOCRTemplate) CredentialSchema() infraintegration.Schema {
	return infraintegration.Schema{Fields: []infraintegration.SchemaField{
		{Name: "api_key", Label: "API Key", Type: "password", Secret: true},
	}}
}

func (t *hunyuanOCRTemplate) Validate(endpoint string, config, credential map[string]any) error {
	if err := t.ValidateBySchema(config, credential, t.ConfigSchema(), t.CredentialSchema()); err != nil {
		return err
	}
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return fmt.Errorf("endpoint is required")
	}
	return security.ValidateOutboundURL(context.Background(), endpoint, true)
}

func (t *hunyuanOCRTemplate) TestConnection(ctx context.Context, endpoint string, config, credential map[string]any) (*infraintegration.TestResult, error) {
	return infraintegration.RunWithTimeout(ctx, 20*time.Second, func(ctx context.Context) (*infraintegration.TestResult, error) {
		models, result, err := t.fetchModels(ctx, endpoint, config, credential)
		if err != nil || result == nil || !result.Success {
			return result, err
		}
		if len(models) == 0 {
			return &infraintegration.TestResult{
				Success:   false,
				Message:   "服务未返回可用的混元 OCR 模型",
				ErrorCode: "no_ocr_models",
			}, nil
		}
		return &infraintegration.TestResult{Success: true, Message: "connection successful"}, nil
	})
}

func (t *hunyuanOCRTemplate) DiscoverCapabilities(ctx context.Context, endpoint string, config, credential map[string]any) ([]infraintegration.CapabilityDraft, error) {
	models, result, err := t.fetchModels(ctx, endpoint, config, credential)
	if err != nil {
		return nil, err
	}
	if result == nil || !result.Success {
		if result == nil {
			return nil, fmt.Errorf("capability discovery failed")
		}
		return nil, fmt.Errorf("%s: %s", result.ErrorCode, result.Message)
	}
	items := make([]infraintegration.CapabilityDraft, 0, len(models)*2)
	for _, modelID := range models {
		items = append(items, hunyuanOCRCapability(modelID))
		items = append(items, hunyuanDocumentParseCapability(modelID))
	}
	return items, nil
}

func (t *hunyuanOCRTemplate) fetchModels(ctx context.Context, endpoint string, config, credential map[string]any) ([]string, *infraintegration.TestResult, error) {
	if err := t.Validate(endpoint, config, credential); err != nil {
		return nil, &infraintegration.TestResult{Success: false, Message: err.Error(), ErrorCode: "invalid_configuration"}, nil
	}
	baseURL := strings.TrimRight(strings.TrimSpace(endpoint), "/")
	allowPrivate := security.DefaultAllowPrivateOutbound()
	if err := security.ValidateOutboundURL(ctx, baseURL, allowPrivate); err != nil {
		return nil, &infraintegration.TestResult{Success: false, Message: err.Error(), ErrorCode: "unsafe_endpoint"}, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/models", nil)
	if err != nil {
		return nil, nil, err
	}
	if apiKey, _ := credential["api_key"].(string); strings.TrimSpace(apiKey) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(apiKey))
	}
	resp, err := security.NewOutboundHTTPClient(allowPrivate).Do(req)
	if err != nil {
		return nil, &infraintegration.TestResult{
			Success:   false,
			Message:   "连接失败",
			ErrorCode: "connection_failed",
		}, nil
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, &infraintegration.TestResult{
			Success:   false,
			Message:   "凭据验证失败",
			ErrorCode: "invalid_credentials",
		}, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &infraintegration.TestResult{
			Success:   false,
			Message:   fmt.Sprintf("连接失败，HTTP 状态码：%d", resp.StatusCode),
			ErrorCode: "http_error",
		}, nil
	}

	var payload parserentity.HunyuanModelsResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, &infraintegration.TestResult{
			Success:   false,
			Message:   "服务提供方返回的 /models 响应无效",
			ErrorCode: "invalid_response",
		}, nil
	}
	if payload.Error != nil && strings.TrimSpace(payload.Error.Message) != "" {
		return nil, &infraintegration.TestResult{
			Success:   false,
			Message:   strings.TrimSpace(payload.Error.Message),
			ErrorCode: "provider_error",
		}, nil
	}
	models := make([]string, 0, len(payload.Data))
	for _, model := range payload.Data {
		modelID := strings.TrimSpace(model.ID)
		if modelID == "" {
			continue
		}
		models = append(models, modelID)
	}
	return models, &infraintegration.TestResult{Success: true}, nil
}

func hunyuanOCRCapability(modelID string) infraintegration.CapabilityDraft {
	return infraintegration.CapabilityDraft{
		Category:         infraintegration.CapabilityCategoryProcessor,
		CapabilityType:   "ocr",
		ExternalID:       modelID,
		Name:             modelID,
		Description:      "HunyuanOCR 自部署文字识别与文档理解",
		ExecutionMode:    "sync",
		Features:         []string{"ocr", "text_recognition", "document_parse", "table", "formula", "information_extraction", "document_translation"},
		InputModalities:  []string{"image", "document"},
		OutputModalities: []string{"text", "markdown", "json"},
		ContextWindow:    int32Ptr(hunyuanOCRMaxInputTokens),
		MaxOutputTokens:  int32Ptr(hunyuanOCRMaxOutputTokens),
		BillingRates: []infraintegration.BillingRate{
			{Metric: infraintegration.BillingMetricInputTokens, UnitQuantity: 1_000_000},
			{Metric: infraintegration.BillingMetricOutputTokens, UnitQuantity: 1_000_000},
		},
		MetadataAvailable: true,
	}
}

func hunyuanDocumentParseCapability(modelID string) infraintegration.CapabilityDraft {
	result := hunyuanOCRCapability(modelID)
	result.CapabilityType = "document_parse"
	result.Name = modelID + " 文档结构化解析"
	result.Description = "HunyuanOCR 文档图片结构化解析，输出 Markdown、HTML 表格与 LaTeX 公式"
	result.Features = []string{"document_parse", "layout", "table", "formula", "markdown"}
	result.InputModalities = []string{"image"}
	result.OutputModalities = []string{"markdown"}
	return result
}
