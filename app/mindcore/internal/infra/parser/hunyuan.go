package parser

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	parserentity "github.com/aqcool/cool-platform/app/mindcore/internal/infra/parser/entity"
	"github.com/aqcool/cool-platform/pkg/security"
)

const maxKnowledgeProcessorResponseBytes = 32 << 20

func (c *ProcessorClient) parseHunyuanImage(
	ctx context.Context,
	processor parserentity.ResolvedCapability,
	payload []byte,
) (*knowledgebiz.DocumentParseResult, error) {
	decoded, width, height, err := c.callHunyuan(ctx, processor, payload, parserentity.HunyuanOCRModeSpotting)
	if err != nil {
		return nil, err
	}
	items, err := decoded.Spotting()
	if err != nil {
		return nil, err
	}
	blocks := make([]knowledgebiz.DocumentBlock, 0, len(items))
	for index, item := range items {
		coordinate, err := parserentity.FromHunyuan(
			1,
			float64(width),
			float64(height),
			[][]float64{
				{item.Box[0], item.Box[1]},
				{item.Box[2], item.Box[1]},
				{item.Box[2], item.Box[3]},
				{item.Box[0], item.Box[3]},
			},
			parserentity.ScalePerThousand,
		)
		if err != nil {
			return nil, fmt.Errorf("normalize HunyuanOCR item %d coordinates: %w", index, err)
		}
		blocks = append(blocks, knowledgebiz.DocumentBlock{
			Kind: "text", Content: item.Text,
			Locator:  map[string]any{"page": 1, "order": index, "coordinate": coordinate.Locator()},
			Metadata: map[string]any{"source": "spotting_json"},
		})
	}
	result := &knowledgebiz.DocumentParseResult{
		Parser: "hunyuan-ocr", Format: "image", Blocks: blocks,
		Metadata: hunyuanMetadata(processor, "spotting", width, height),
	}
	result.Markdown = documentBlocksMarkdown(blocks)
	return result, nil
}

func (c *ProcessorClient) parseHunyuanDocument(
	ctx context.Context,
	processor parserentity.ResolvedCapability,
	filename, mimeType string,
	payload []byte,
) (*knowledgebiz.DocumentParseResult, error) {
	decoded, width, height, err := c.callHunyuan(ctx, processor, payload, parserentity.HunyuanOCRModeDocumentParsing)
	if err != nil {
		return nil, fmt.Errorf("parse HunyuanOCR document image: %w", err)
	}
	markdown, err := decoded.Text()
	if err != nil {
		return nil, err
	}
	markdown = strings.TrimSpace(markdown)
	if markdown == "" {
		return nil, fmt.Errorf("HunyuanOCR returned no structured document content")
	}
	return &knowledgebiz.DocumentParseResult{
		Parser:   "hunyuan-ocr",
		Format:   documentFormat(filename, mimeType),
		Markdown: markdown,
		Blocks: []knowledgebiz.DocumentBlock{{
			Kind: "page", Content: markdown,
			Locator:  map[string]any{"page": 1, "order": 0},
			Metadata: map[string]any{"source": "document_parsing", "structured": true},
		}},
		Metadata: hunyuanMetadata(processor, "document_parsing", width, height),
	}, nil
}

func (c *ProcessorClient) callHunyuan(
	ctx context.Context,
	processor parserentity.ResolvedCapability,
	payload []byte,
	mode parserentity.HunyuanOCRMode,
) (parserentity.HunyuanChatResponse, int32, int32, error) {
	if len(payload) == 0 {
		return parserentity.HunyuanChatResponse{}, 0, 0, fmt.Errorf("HunyuanOCR image payload is empty")
	}
	if len(payload) > MaxImageBytes {
		return parserentity.HunyuanChatResponse{}, 0, 0, fmt.Errorf("HunyuanOCR image payload exceeds %d bytes", MaxImageBytes)
	}
	width, height, err := decodeImageDimensions(payload)
	if err != nil {
		return parserentity.HunyuanChatResponse{}, 0, 0, err
	}
	mimeType, err := processorImageMIMEType(payload)
	if err != nil {
		return parserentity.HunyuanChatResponse{}, 0, 0, err
	}
	request, err := parserentity.NewHunyuanOCRRequest(processor.ExternalID, mode, mimeType, payload, nil, "")
	if err != nil {
		return parserentity.HunyuanChatResponse{}, 0, 0, err
	}
	temperature, maxTokens := float64(0), 16_384
	request.Temperature = &temperature
	request.MaxTokens = &maxTokens
	requestBody, err := json.Marshal(request)
	if err != nil {
		return parserentity.HunyuanChatResponse{}, 0, 0, fmt.Errorf("encode HunyuanOCR request: %w", err)
	}
	endpoint := strings.TrimRight(strings.TrimSpace(processor.Endpoint), "/") + "/chat/completions"
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(requestBody))
	if err != nil {
		return parserentity.HunyuanChatResponse{}, 0, 0, err
	}
	httpRequest.Header.Set("Content-Type", "application/json")
	if apiKey := parserString(processor.Credential["api_key"]); apiKey != "" {
		httpRequest.Header.Set("Authorization", "Bearer "+apiKey)
	}
	response, err := providerHTTPClient().Do(httpRequest)
	if err != nil {
		return parserentity.HunyuanChatResponse{}, 0, 0, fmt.Errorf("call HunyuanOCR: %w", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxKnowledgeProcessorResponseBytes+1))
	if err != nil {
		return parserentity.HunyuanChatResponse{}, 0, 0, fmt.Errorf("read HunyuanOCR response: %w", err)
	}
	if len(body) > maxKnowledgeProcessorResponseBytes {
		return parserentity.HunyuanChatResponse{}, 0, 0, fmt.Errorf("HunyuanOCR response exceeds %d bytes", maxKnowledgeProcessorResponseBytes)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return parserentity.HunyuanChatResponse{}, 0, 0, fmt.Errorf("HunyuanOCR returned status %d: %s", response.StatusCode, boundedProcessorMessage(body))
	}
	var decoded parserentity.HunyuanChatResponse
	if err := json.Unmarshal(body, &decoded); err != nil {
		return parserentity.HunyuanChatResponse{}, 0, 0, fmt.Errorf("decode HunyuanOCR response: %w", err)
	}
	return decoded, width, height, nil
}

func hunyuanMetadata(processor parserentity.ResolvedCapability, mode string, width, height int32) map[string]any {
	return map[string]any{
		"transport": "http", "mode": mode,
		"integration_id": processor.IntegrationID, "capability_id": processor.CapabilityID,
		"source_width": width, "source_height": height,
	}
}

func providerHTTPClient() *http.Client {
	return security.NewOutboundHTTPClientWithOptions(security.OutboundOptions{
		AllowPrivate: security.DefaultAllowPrivateOutbound(),
		Timeout:      120 * time.Second,
	})
}

func boundedProcessorMessage(value []byte) string {
	message := strings.TrimSpace(string(value))
	if len(message) > 500 {
		return message[:500] + "..."
	}
	return message
}
