package impl

import (
	"context"
	"fmt"
	"github.com/aqcool/cool-platform/pkg/security"
	"io"
	"net/http"
	"strings"
	"time"

	infraintegration "github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration"
)

// documentTemplate describes a document-processing provider whose public API
// exposes a stable, finite service catalog instead of an OpenAI-style /models
// endpoint. Connection testing remains provider-native and side-effect free.
type documentTemplate struct {
	infraintegration.BaseTemplate
	def               infraintegration.Definition
	credentialSchema  infraintegration.Schema
	credentialField   string
	officialProbePath string
	customProbePath   string
	services          []infraintegration.CapabilityDraft
	allowPrivate      bool
}

func NewPaddleOCRTemplate() *documentTemplate {
	return &documentTemplate{
		def: infraintegration.Definition{
			Key:                 "paddleocr",
			Name:                "PaddleOCR",
			Description:         "飞桨 OCR 与文档解析服务",
			ProviderKey:         "paddleocr",
			Version:             1,
			SortOrder:           20,
			DefaultEndpoint:     "https://paddleocr.aistudio-app.com",
			CredentialType:      "access_token",
			CredentialSchemaKey: "paddleocr.access_token",
			Services: []infraintegration.ServiceDefinition{
				{Type: infraintegration.ServiceTypeOCR, AdapterKey: "paddleocr", Discoverable: true},
				{Type: infraintegration.ServiceTypeDocumentParse, AdapterKey: "paddleocr", Discoverable: true},
			},
		},
		credentialSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "access_token", Label: "Access Token", Type: "password", Secret: true, Placeholder: "官方 API 必填；自定义端点按需填写"},
		}},
		credentialField:   "access_token",
		officialProbePath: "/api/v2/ocr/jobs/cool-platform-connection-test",
		services: []infraintegration.CapabilityDraft{
			processorService("PP-OCRv6", "PP-OCRv6", "新一代通用文字识别", "ocr", []string{"image", "document"}, []string{"text", "json"}, "text_detection", "text_recognition", "orientation"),
			processorService("PP-OCRv5", "PP-OCRv5", "通用文字识别", "ocr", []string{"image", "document"}, []string{"text", "json"}, "text_detection", "text_recognition", "orientation"),
			processorService("PP-OCRv5-latin", "PP-OCRv5 Latin", "拉丁文字识别", "ocr", []string{"image", "document"}, []string{"text", "json"}, "latin", "text_detection", "text_recognition"),
			processorService("PP-StructureV3", "PP-StructureV3", "复杂文档版面与结构解析", "document_parse", []string{"image", "document"}, []string{"markdown", "json"}, "layout", "table", "formula", "chart"),
			processorService("PaddleOCR-VL", "PaddleOCR-VL", "视觉语言文档解析", "document_parse", []string{"image", "document"}, []string{"markdown", "json"}, "vision", "layout", "table", "formula"),
			processorService("PaddleOCR-VL-1.5", "PaddleOCR-VL 1.5", "视觉语言文档解析", "document_parse", []string{"image", "document"}, []string{"markdown", "json"}, "vision", "layout", "table", "formula"),
			processorService("PaddleOCR-VL-1.6", "PaddleOCR-VL 1.6", "视觉语言文档解析", "document_parse", []string{"image", "document"}, []string{"markdown", "json"}, "vision", "layout", "table", "formula"),
		},
	}
}

func NewMinerUTemplate() *documentTemplate {
	return &documentTemplate{
		def: infraintegration.Definition{
			Key:                 "mineru",
			Name:                "MinerU",
			Description:         "MinerU 高精度文档解析服务",
			ProviderKey:         "mineru",
			Version:             1,
			SortOrder:           21,
			DefaultEndpoint:     "https://mineru.net",
			CredentialType:      "api_token",
			CredentialSchemaKey: "mineru.api_token",
			Services: []infraintegration.ServiceDefinition{
				{Type: infraintegration.ServiceTypeDocumentParse, AdapterKey: "mineru", Discoverable: true},
			},
		},
		credentialSchema: infraintegration.Schema{Fields: []infraintegration.SchemaField{
			{Name: "api_token", Label: "API Token", Type: "password", Secret: true, Placeholder: "官方 API 必填；自定义端点按需填写"},
		}},
		credentialField:   "api_token",
		officialProbePath: "/api/v4/extract/task/cool-platform-connection-test",
		customProbePath:   "/health",
		services: []infraintegration.CapabilityDraft{
			processorService("pipeline", "MinerU Pipeline", "通用文档解析流水线", "document_parse", []string{"document", "image"}, []string{"markdown", "json"}, "layout", "table", "formula", "ocr"),
			processorService("vlm", "MinerU VLM", "视觉语言文档解析", "document_parse", []string{"document", "image"}, []string{"markdown", "json"}, "vision", "layout", "table", "formula"),
			processorService("MinerU-HTML", "MinerU HTML", "网页与 HTML 文档解析", "document_parse", []string{"document", "html"}, []string{"markdown", "json"}, "html", "layout"),
		},
	}
}

func processorService(externalID, name, description, capabilityType string, inputModalities, outputModalities []string, features ...string) infraintegration.CapabilityDraft {
	return infraintegration.CapabilityDraft{
		Category:         infraintegration.CapabilityCategoryProcessor,
		CapabilityType:   capabilityType,
		ExternalID:       externalID,
		Name:             name,
		Description:      description,
		ExecutionMode:    "async",
		Features:         features,
		InputModalities:  inputModalities,
		OutputModalities: outputModalities,
		BillingRates: []infraintegration.BillingRate{{
			Metric:       infraintegration.BillingMetricDocumentPage,
			UnitQuantity: 1,
		}},
		MetadataAvailable: true,
	}
}

func (t *documentTemplate) Definition() infraintegration.Definition { return t.def }

func (t *documentTemplate) ConfigSchema() infraintegration.Schema {
	return infraintegration.Schema{Fields: []infraintegration.SchemaField{
		{
			Name:    "endpoint_mode",
			Label:   "接入方式",
			Type:    "select",
			Default: "official",
			Options: []infraintegration.SchemaOption{
				{Label: "官方 API", Value: "official"},
				{Label: "自定义端点", Value: "custom"},
			},
		},
	}}
}

func (t *documentTemplate) CredentialSchema() infraintegration.Schema { return t.credentialSchema }

func (t *documentTemplate) Validate(endpoint string, config, credential map[string]any) error {
	if err := t.ValidateBySchema(config, credential, t.ConfigSchema(), t.CredentialSchema()); err != nil {
		return err
	}
	if strings.TrimSpace(endpoint) == "" {
		return fmt.Errorf("endpoint is required")
	}
	mode := endpointMode(config)
	if mode == "official" {
		token, _ := credential[t.credentialField].(string)
		if strings.TrimSpace(token) == "" {
			return fmt.Errorf("missing required credential field: %s", t.credentialField)
		}
	}
	return security.ValidateOutboundURL(context.Background(), endpoint, t.allowPrivate || mode == "custom" || security.DefaultAllowPrivateOutbound())
}

func (t *documentTemplate) TestConnection(ctx context.Context, endpoint string, config, credential map[string]any) (*infraintegration.TestResult, error) {
	return infraintegration.RunWithTimeout(ctx, 15*time.Second, func(ctx context.Context) (*infraintegration.TestResult, error) {
		if err := t.Validate(endpoint, config, credential); err != nil {
			return &infraintegration.TestResult{Success: false, Message: err.Error(), ErrorCode: "invalid_configuration"}, nil
		}
		token, _ := credential[t.credentialField].(string)
		return t.probe(ctx, endpoint, endpointMode(config), token)
	})
}

func (t *documentTemplate) DiscoverCapabilities(_ context.Context, endpoint string, config, credential map[string]any) ([]infraintegration.CapabilityDraft, error) {
	if err := t.Validate(endpoint, config, credential); err != nil {
		return nil, err
	}
	return cloneCapabilityDrafts(t.services), nil
}

func (t *documentTemplate) probe(ctx context.Context, endpoint, mode, token string) (*infraintegration.TestResult, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(endpoint), "/")
	allowPrivate := t.allowPrivate || mode == "custom" || security.DefaultAllowPrivateOutbound()
	if err := security.ValidateOutboundURL(ctx, baseURL, allowPrivate); err != nil {
		return &infraintegration.TestResult{Success: false, Message: err.Error(), ErrorCode: "unsafe_endpoint"}, nil
	}
	probePath := t.officialProbePath
	if mode == "custom" {
		probePath = t.customProbePath
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+probePath, nil)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(token) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(token))
	}

	resp, err := security.NewOutboundHTTPClient(allowPrivate).Do(req)
	if err != nil {
		return &infraintegration.TestResult{Success: false, Message: "连接失败", ErrorCode: "connection_failed"}, nil
	}
	defer resp.Body.Close()
	_, _ = io.ReadAll(io.LimitReader(resp.Body, 4096))

	if probeSucceeded(mode, t.customProbePath, resp.StatusCode) {
		return &infraintegration.TestResult{Success: true, Message: "connection successful"}, nil
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return &infraintegration.TestResult{Success: false, Message: "凭据验证失败", ErrorCode: "invalid_credentials"}, nil
	}
	return &infraintegration.TestResult{
		Success:   false,
		Message:   fmt.Sprintf("连接失败，HTTP 状态码：%d", resp.StatusCode),
		ErrorCode: "http_error",
	}, nil
}

func endpointMode(config map[string]any) string {
	mode, _ := config["endpoint_mode"].(string)
	if strings.TrimSpace(mode) == "custom" {
		return "custom"
	}
	return "official"
}

func probeSucceeded(mode, customProbePath string, status int) bool {
	if status >= 200 && status < 300 {
		return true
	}
	if mode != "custom" {
		// The official API probe requests a deliberately absent job. A 404 proves
		// that the authenticated API route is reachable without creating work.
		return status == http.StatusNotFound
	}
	// PaddleX does not publish a stable health route for every pipeline. A
	// 404/405 from the configured base URL still proves the service is reachable;
	// MinerU has a documented /health route and therefore requires a 2xx result.
	return customProbePath == "" && (status == http.StatusNotFound || status == http.StatusMethodNotAllowed)
}

func cloneCapabilityDrafts(items []infraintegration.CapabilityDraft) []infraintegration.CapabilityDraft {
	cloned := make([]infraintegration.CapabilityDraft, len(items))
	for index, item := range items {
		cloned[index] = item
		cloned[index].Features = append([]string(nil), item.Features...)
		cloned[index].InputModalities = append([]string(nil), item.InputModalities...)
		cloned[index].OutputModalities = append([]string(nil), item.OutputModalities...)
		cloned[index].BillingRates = append([]infraintegration.BillingRate(nil), item.BillingRates...)
	}
	return cloned
}
