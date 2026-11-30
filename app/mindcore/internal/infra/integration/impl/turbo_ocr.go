package impl

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	infraintegration "github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration/turboocr"
)

const turboOCRTimeout = 20 * time.Second

type turboOCRTemplate struct {
	infraintegration.BaseTemplate
	def infraintegration.Definition
}

type turboOCRCapabilities struct {
	Build    string                  `json:"build"`
	Features *turboOCRFeatureSupport `json:"features"`
	PDF      turboOCRPDFSupport      `json:"pdf"`
	Limits   turboOCRLimits          `json:"limits"`
}

type turboOCRFeatureSupport struct {
	Layout           bool   `json:"layout"`
	Tables           bool   `json:"tables"`
	Formulas         bool   `json:"formulas"`
	Autorotate       bool   `json:"autorotate"`
	GRPCResponseMode string `json:"grpc_response_mode"`
}

type turboOCRPDFSupport struct {
	Modes      []string `json:"modes"`
	DefaultDPI int32    `json:"default_dpi"`
	MaxPages   int32    `json:"max_pages"`
}

type turboOCRLimits struct {
	MaxBodyMB      int32 `json:"max_body_mb"`
	MaxImageDim    int32 `json:"max_image_dim"`
	MaxBatchImages int32 `json:"max_batch_images"`
}

func NewTurboOCRTemplate() *turboOCRTemplate {
	return &turboOCRTemplate{
		def: infraintegration.Definition{
			Key:         "turboocr",
			Name:        "TurboOCR",
			Description: "TurboOCR 自部署 OCR 与结构化文档解析服务",
			Icon:        "turboocr",
			ProviderKey: "turboocr",
			Version:     1,
			SortOrder:   23,
			Services: []infraintegration.ServiceDefinition{
				{Type: infraintegration.ServiceTypeOCR, AdapterKey: "turboocr", Discoverable: true},
				{Type: infraintegration.ServiceTypeDocumentParse, AdapterKey: "turboocr", Discoverable: true},
			},
		},
	}
}

func (t *turboOCRTemplate) Definition() infraintegration.Definition { return t.def }

func (t *turboOCRTemplate) ConfigSchema() infraintegration.Schema { return infraintegration.Schema{} }

func (t *turboOCRTemplate) CredentialSchema() infraintegration.Schema {
	return infraintegration.Schema{}
}

func (t *turboOCRTemplate) Validate(endpoint string, config, credential map[string]any) error {
	if err := t.ValidateBySchema(config, credential, t.ConfigSchema(), t.CredentialSchema()); err != nil {
		return err
	}
	_, err := turboocr.ParseEndpoint(endpoint)
	return err
}

func (t *turboOCRTemplate) TestConnection(ctx context.Context, endpoint string, config, credential map[string]any) (*infraintegration.TestResult, error) {
	return infraintegration.RunWithTimeout(ctx, turboOCRTimeout, func(ctx context.Context) (*infraintegration.TestResult, error) {
		if err := t.Validate(endpoint, config, credential); err != nil {
			return &infraintegration.TestResult{
				Success:   false,
				Message:   err.Error(),
				ErrorCode: "invalid_configuration",
			}, nil
		}
		health, err := turboOCRHealth(ctx, endpoint)
		if err != nil {
			return turboOCRConnectionFailure(err), nil
		}
		if err := validateTurboOCRHealth(health.Status, health.ResponseMode, health.CapabilitiesJSON); err != nil {
			return &infraintegration.TestResult{
				Success:   false,
				Message:   err.Error(),
				ErrorCode: "invalid_response",
			}, nil
		}
		return &infraintegration.TestResult{Success: true, Message: "connection successful"}, nil
	})
}

func (t *turboOCRTemplate) DiscoverCapabilities(ctx context.Context, endpoint string, config, credential map[string]any) ([]infraintegration.CapabilityDraft, error) {
	if err := t.Validate(endpoint, config, credential); err != nil {
		return nil, err
	}
	timeoutCtx, cancel := context.WithTimeout(ctx, turboOCRTimeout)
	defer cancel()
	health, err := turboOCRHealth(timeoutCtx, endpoint)
	if err != nil {
		return nil, turboOCRDiscoveryError(err)
	}
	if err := validateTurboOCRHealth(health.Status, health.ResponseMode, health.CapabilitiesJSON); err != nil {
		return nil, err
	}
	var capabilities turboOCRCapabilities
	if err := json.Unmarshal([]byte(health.CapabilitiesJSON), &capabilities); err != nil {
		return nil, fmt.Errorf("invalid_response: decode TurboOCR capabilities: %w", err)
	}
	if err := validateTurboOCRCapabilities(capabilities, health.ResponseMode); err != nil {
		return nil, err
	}
	return turboOCRCapabilityDrafts(capabilities, health.ResponseMode), nil
}

type turboOCRHealthResult struct {
	Status           string
	ResponseMode     string
	CapabilitiesJSON string
}

func turboOCRHealth(ctx context.Context, endpoint string) (turboOCRHealthResult, error) {
	client, err := turboocr.NewClient(endpoint)
	if err != nil {
		return turboOCRHealthResult{}, err
	}
	defer client.Close()
	response, err := client.Health(ctx)
	if err != nil {
		return turboOCRHealthResult{}, err
	}
	return turboOCRHealthResult{
		Status:           strings.TrimSpace(response.GetStatus()),
		ResponseMode:     strings.TrimSpace(response.GetResponseMode()),
		CapabilitiesJSON: strings.TrimSpace(response.GetCapabilitiesJson()),
	}, nil
}

func validateTurboOCRHealth(status, responseMode, capabilitiesJSON string) error {
	if status != "ok" {
		return fmt.Errorf("invalid_response: TurboOCR Health returned status %q", status)
	}
	if !validTurboOCRResponseMode(responseMode) {
		return fmt.Errorf("invalid_response: TurboOCR Health returned response mode %q", responseMode)
	}
	if strings.TrimSpace(capabilitiesJSON) == "" {
		return fmt.Errorf("invalid_response: TurboOCR Health returned no capability document")
	}
	return nil
}

func validateTurboOCRCapabilities(capabilities turboOCRCapabilities, responseMode string) error {
	if capabilities.Build != "gpu" && capabilities.Build != "cpu" {
		return fmt.Errorf("invalid_response: TurboOCR capabilities returned build %q", capabilities.Build)
	}
	if capabilities.Features == nil {
		return fmt.Errorf("invalid_response: TurboOCR capabilities omitted features")
	}
	advertisedMode := strings.TrimSpace(capabilities.Features.GRPCResponseMode)
	if !validTurboOCRResponseMode(advertisedMode) {
		return fmt.Errorf("invalid_response: TurboOCR capabilities returned gRPC response mode %q", advertisedMode)
	}
	if advertisedMode != responseMode {
		return fmt.Errorf(
			"invalid_response: TurboOCR Health response mode %q does not match capabilities %q",
			responseMode, advertisedMode,
		)
	}
	return nil
}

func validTurboOCRResponseMode(value string) bool {
	return value == "json_bytes" || value == "structured"
}

func turboOCRConnectionFailure(err error) *infraintegration.TestResult {
	providerCode := strings.TrimSpace(turboocr.ErrorCode(err))
	if providerCode == "NOT_READY" {
		return &infraintegration.TestResult{
			Success:   false,
			Message:   "TurboOCR 尚未就绪，推理引擎可能仍在构建",
			ErrorCode: "service_not_ready",
		}
	}
	errorCode := "connection_failed"
	if providerCode != "" {
		errorCode = "turboocr_" + strings.ToLower(providerCode)
	}
	return &infraintegration.TestResult{
		Success:   false,
		Message:   "TurboOCR gRPC 连接失败",
		ErrorCode: errorCode,
	}
}

func turboOCRDiscoveryError(err error) error {
	if providerCode := strings.TrimSpace(turboocr.ErrorCode(err)); providerCode != "" {
		return fmt.Errorf("turboocr_%s: %w", strings.ToLower(providerCode), err)
	}
	return fmt.Errorf("TurboOCR gRPC capability discovery failed: %w", err)
}

func turboOCRCapabilityDrafts(capabilities turboOCRCapabilities, responseMode string) []infraintegration.CapabilityDraft {
	ocrFeatures := []string{"ocr", "text_detection", "text_recognition", "line_orientation", "batch", "pdf", "grpc"}
	if capabilities.Features.Autorotate {
		ocrFeatures = append(ocrFeatures, "autorotate")
	}
	if responseMode == "json_bytes" {
		ocrFeatures = append(ocrFeatures, "json_bytes")
		if capabilities.Features.Layout {
			ocrFeatures = append(ocrFeatures, "layout", "reading_order", "blocks")
		}
		if capabilities.Features.Tables {
			ocrFeatures = append(ocrFeatures, "table")
		}
		if capabilities.Features.Formulas {
			ocrFeatures = append(ocrFeatures, "formula")
		}
	} else {
		ocrFeatures = append(ocrFeatures, "structured_response")
	}

	items := []infraintegration.CapabilityDraft{
		{
			Category:         infraintegration.CapabilityCategoryProcessor,
			CapabilityType:   "ocr",
			ExternalID:       "ocr",
			Name:             "TurboOCR OCR",
			Description:      "TurboOCR 文字检测、识别与 PDF OCR",
			ExecutionMode:    "sync",
			Features:         ocrFeatures,
			InputModalities:  []string{"image", "document"},
			OutputModalities: []string{"text", "json"},
			BillingRates: []infraintegration.BillingRate{
				{Metric: infraintegration.BillingMetricDocumentPage, UnitQuantity: 1},
			},
			MetadataAvailable: true,
		},
	}

	// TurboOCR's structured response omits layout/table/formula payloads. Do
	// not publish a document parser that the selected server mode cannot call.
	if responseMode != "json_bytes" || !capabilities.Features.Layout {
		return items
	}
	parserFeatures := []string{"ocr", "layout", "reading_order", "blocks", "pdf", "markdown", "grpc", "json_bytes"}
	outputModalities := []string{"markdown", "json"}
	if capabilities.Features.Tables {
		parserFeatures = append(parserFeatures, "table")
		outputModalities = append(outputModalities, "html")
	}
	if capabilities.Features.Formulas {
		parserFeatures = append(parserFeatures, "formula")
		outputModalities = append(outputModalities, "latex")
	}
	if capabilities.Features.Autorotate {
		parserFeatures = append(parserFeatures, "autorotate")
	}
	if slices.Contains(capabilities.PDF.Modes, "auto_verified") {
		parserFeatures = append(parserFeatures, "pdf_auto_verified")
	}
	items = append(items, infraintegration.CapabilityDraft{
		Category:         infraintegration.CapabilityCategoryProcessor,
		CapabilityType:   "document_parse",
		ExternalID:       "document-parser",
		Name:             "TurboOCR 文档解析",
		Description:      "TurboOCR 版面、阅读顺序与 Markdown 文档解析",
		ExecutionMode:    "sync",
		Features:         parserFeatures,
		InputModalities:  []string{"image", "document"},
		OutputModalities: outputModalities,
		BillingRates: []infraintegration.BillingRate{
			{Metric: infraintegration.BillingMetricDocumentPage, UnitQuantity: 1},
		},
		MetadataAvailable: true,
	})
	return items
}
