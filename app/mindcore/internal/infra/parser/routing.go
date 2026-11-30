package parser

import (
	"context"
	"fmt"

	parserentity "github.com/aqcool/cool-platform/app/mindcore/internal/infra/parser/entity"
)

func (c *ProcessorClient) resolveRoute(
	ctx context.Context,
	tenantID int64,
	binding string,
	source parserentity.SourceKind,
	purpose parserentity.ParsePurpose,
) (parserentity.ResolvedCapability, error) {
	if c == nil || c.resolver == nil {
		return parserentity.ResolvedCapability{}, fmt.Errorf("parser provider runtime is not configured")
	}
	capabilityType, err := capabilityTypeForPurpose(purpose)
	if err != nil {
		return parserentity.ResolvedCapability{}, err
	}
	capability, err := c.resolver.ResolveCapability(ctx, tenantID, binding, capabilityType)
	if err != nil {
		return parserentity.ResolvedCapability{}, err
	}
	if source == "" {
		return parserentity.ResolvedCapability{}, fmt.Errorf("parser source kind is required")
	}
	return capability, nil
}

func capabilityTypeForPurpose(purpose parserentity.ParsePurpose) (string, error) {
	switch purpose {
	case parserentity.PurposeOCR:
		return "ocr", nil
	case parserentity.PurposeStructuredParse:
		return "document_parse", nil
	case parserentity.PurposeTranscribe:
		return "asr", nil
	case parserentity.PurposeAudioEvent:
		return "audio_event", nil
	default:
		return "", fmt.Errorf("unsupported parser purpose %q", purpose)
	}
}
