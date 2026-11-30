package parser

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	paddleapi "github.com/PaddlePaddle/PaddleOCR/api_sdk/go"
	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	parserentity "github.com/aqcool/cool-platform/app/mindcore/internal/infra/parser/entity"
)

func (c *ProcessorClient) parsePaddleImage(
	ctx context.Context,
	processor parserentity.ResolvedCapability,
	payload []byte,
) (*knowledgebiz.DocumentParseResult, error) {
	if len(payload) == 0 {
		return nil, fmt.Errorf("PaddleOCR image payload is empty")
	}
	width, height, err := decodeImageDimensions(payload)
	if err != nil {
		return nil, err
	}
	pages, metadata, err := c.callPaddleOCR(ctx, processor, payload)
	if err != nil {
		return nil, err
	}
	result := &knowledgebiz.DocumentParseResult{
		Parser: "paddleocr", Format: "image", Metadata: metadata,
	}
	for index, page := range pages {
		pageIndex := index
		if page.PageIndex != nil {
			pageIndex = *page.PageIndex
		}
		blocks, err := convertPaddlePage(page, pageIndex, float64(width), float64(height))
		if err != nil {
			return nil, err
		}
		result.Blocks = append(result.Blocks, blocks...)
	}
	result.Markdown = documentBlocksMarkdown(result.Blocks)
	if result.Markdown == "" {
		return nil, fmt.Errorf("PaddleOCR returned no image content")
	}
	return result, nil
}

func (c *ProcessorClient) parsePaddleDocument(
	ctx context.Context,
	processor parserentity.ResolvedCapability,
	filename, mimeType string,
	payload []byte,
) (*knowledgebiz.DocumentParseResult, error) {
	if len(payload) == 0 {
		return nil, fmt.Errorf("PaddleOCR document payload is empty")
	}
	pages, metadata, err := c.callPaddleDocument(ctx, processor, filename, payload)
	if err != nil {
		return nil, err
	}
	result := &knowledgebiz.DocumentParseResult{Parser: "paddleocr", Format: documentFormat(filename, mimeType), Metadata: metadata}
	markdownPages := make([]string, 0, len(pages))
	for index, page := range pages {
		pageIndex := index
		if page.PrunedResult.PageIndex != nil {
			pageIndex = *page.PrunedResult.PageIndex
		}
		width, height, err := paddlePageDimensions(ctx, page.InputImage)
		if err != nil && paddlePageHasCoordinates(page.PrunedResult) {
			return nil, fmt.Errorf("resolve PaddleOCR page %d dimensions: %w", pageIndex+1, err)
		}
		blocks, err := convertPaddlePage(page.PrunedResult, pageIndex, width, height)
		if err != nil {
			return nil, err
		}
		result.Blocks = append(result.Blocks, blocks...)
		if markdown := strings.TrimSpace(page.Markdown.Text); markdown != "" {
			markdownPages = append(markdownPages, markdown)
		}
	}
	result.Markdown = strings.TrimSpace(strings.Join(markdownPages, "\n\n"))
	if result.Markdown == "" {
		result.Markdown = documentBlocksMarkdown(result.Blocks)
	}
	if result.Markdown == "" && len(result.Blocks) == 0 {
		return nil, fmt.Errorf("PaddleOCR returned no document content")
	}
	return result, nil
}

func (c *ProcessorClient) callPaddleOCR(
	ctx context.Context,
	processor parserentity.ResolvedCapability,
	payload []byte,
) ([]parserentity.PaddleStructureResult, map[string]any, error) {
	mode := processorEndpointMode(processor)
	metadata := paddleMetadata(processor, mode)
	if mode == "official" {
		extension, err := processorImageExtension(payload)
		if err != nil {
			return nil, nil, err
		}
		path, cleanup, err := writeProcessorTempFile("paddle-ocr-*", extension, payload)
		if err != nil {
			return nil, nil, err
		}
		defer cleanup()
		client, err := paddleOfficialClient(processor)
		if err != nil {
			return nil, nil, err
		}
		response, err := client.OCR(ctx, &paddleapi.OCRRequest{Model: processor.ExternalID, FilePath: path})
		if err != nil {
			return nil, nil, fmt.Errorf("call PaddleOCR official API: %w", err)
		}
		pages := make([]parserentity.PaddleStructureResult, 0, len(response.Pages))
		for _, page := range response.Pages {
			parsed, err := decodePaddleStructure(page.PrunedResult)
			if err != nil {
				return nil, nil, err
			}
			pages = append(pages, parsed)
		}
		metadata["job_id"] = response.JobID
		return pages, metadata, nil
	}
	fileType := 1
	request := parserentity.PaddleOCRRequest{File: base64.StdEncoding.EncodeToString(payload), FileType: &fileType}
	if err := request.Validate(); err != nil {
		return nil, nil, err
	}
	var response parserentity.PaddleAPIResponse[parserentity.PaddleOCRResultEnvelope]
	if err := postProcessorJSON(ctx, processor, "/ocr", request, &response); err != nil {
		return nil, nil, err
	}
	if err := response.Validate(); err != nil {
		return nil, nil, err
	}
	pages := make([]parserentity.PaddleStructureResult, 0, len(response.Result.OCRResults))
	for _, page := range response.Result.OCRResults {
		pages = append(pages, page.PrunedResult)
	}
	metadata["log_id"] = response.LogID
	return pages, metadata, nil
}

func processorImageExtension(payload []byte) (string, error) {
	_, format, err := decodeProcessorImageConfig(payload)
	if err != nil {
		return "", fmt.Errorf("detect PaddleOCR source image format: %w", err)
	}
	switch strings.ToLower(format) {
	case "jpeg":
		return ".jpg", nil
	case "png", "gif", "webp", "tiff", "bmp":
		return "." + strings.ToLower(format), nil
	default:
		return "", fmt.Errorf("unsupported PaddleOCR source image format %q", format)
	}
}

func (c *ProcessorClient) callPaddleDocument(
	ctx context.Context,
	processor parserentity.ResolvedCapability,
	filename string,
	payload []byte,
) ([]parserentity.PaddleLayoutParsingPage, map[string]any, error) {
	mode := processorEndpointMode(processor)
	metadata := paddleMetadata(processor, mode)
	if mode == "official" {
		extension := filepath.Ext(filename)
		path, cleanup, err := writeProcessorTempFile("paddle-document-*", extension, payload)
		if err != nil {
			return nil, nil, err
		}
		defer cleanup()
		client, err := paddleOfficialClient(processor)
		if err != nil {
			return nil, nil, err
		}
		response, err := client.ParseDocument(ctx, &paddleapi.DocParsingRequest{Model: processor.ExternalID, FilePath: path})
		if err != nil {
			return nil, nil, fmt.Errorf("call PaddleOCR official API: %w", err)
		}
		pages := make([]parserentity.PaddleLayoutParsingPage, 0, len(response.Pages))
		for _, page := range response.Pages {
			parsed, err := decodePaddleStructure(page.PrunedResult)
			if err != nil {
				return nil, nil, err
			}
			pages = append(pages, parserentity.PaddleLayoutParsingPage{
				PrunedResult: parsed,
				Markdown:     parserentity.PaddleMarkdownPage{Text: page.MarkdownText, Images: page.MarkdownImages},
				OutputImages: page.OutputImages, InputImage: page.InputImageURL, Exports: page.Exports,
			})
		}
		metadata["job_id"] = response.JobID
		return pages, metadata, nil
	}
	fileType := paddleFileType(filename)
	request := parserentity.PaddleLayoutParsingRequest{File: base64.StdEncoding.EncodeToString(payload), FileType: &fileType}
	if err := request.Validate(); err != nil {
		return nil, nil, err
	}
	var response parserentity.PaddleAPIResponse[parserentity.PaddleLayoutParsingEnvelope]
	if err := postProcessorJSON(ctx, processor, "/layout-parsing", request, &response); err != nil {
		return nil, nil, err
	}
	if err := response.Validate(); err != nil {
		return nil, nil, err
	}
	metadata["log_id"] = response.LogID
	return response.Result.LayoutParsingResults, metadata, nil
}

func paddleOfficialClient(processor parserentity.ResolvedCapability) (*paddleapi.Client, error) {
	token := parserString(processor.Credential["access_token"])
	if token == "" {
		return nil, fmt.Errorf("PaddleOCR official API requires access_token")
	}
	return paddleapi.NewClient(
		paddleapi.WithToken(token),
		paddleapi.WithBaseURL(strings.TrimRight(processor.Endpoint, "/")),
		paddleapi.WithHTTPClient(providerHTTPClient()),
		paddleapi.WithRequestTimeout(2*time.Minute),
		paddleapi.WithPollTimeout(15*time.Minute),
	)
}

func convertPaddlePage(result parserentity.PaddleStructureResult, pageIndex int, width, height float64) ([]knowledgebiz.DocumentBlock, error) {
	blocks := make([]knowledgebiz.DocumentBlock, 0, len(result.ParsingResList))
	for index, item := range result.ParsingResList {
		content := strings.TrimSpace(item.BlockContent)
		if content == "" {
			continue
		}
		locator := map[string]any{"page": pageIndex + 1, "order": index}
		if paddleBoundingBoxPresent(item.BlockBBox) {
			if width <= 0 || height <= 0 {
				return nil, fmt.Errorf("PaddleOCR page %d returned pixel coordinates without source dimensions", pageIndex+1)
			}
			coordinate, err := parserentity.FromPaddleRect(pageIndex, width, height, parserentity.Rect{
				X0: item.BlockBBox.X0,
				Y0: item.BlockBBox.Y0,
				X1: item.BlockBBox.X1,
				Y1: item.BlockBBox.Y1,
			})
			if err != nil {
				return nil, fmt.Errorf("normalize PaddleOCR page %d block %d: %w", pageIndex+1, index, err)
			}
			locator["coordinate"] = coordinate.Locator()
		}
		blocks = append(blocks, knowledgebiz.DocumentBlock{
			Kind: paddleBlockKind(item.BlockLabel), Content: content, Locator: locator,
			Metadata: map[string]any{"label": item.BlockLabel, "sub_label": item.SubLabel},
		})
	}
	if len(blocks) == 0 && result.OverallOCRRes != nil {
		for index, text := range result.OverallOCRRes.RecTexts {
			text = strings.TrimSpace(text)
			if text == "" {
				continue
			}
			locator := map[string]any{"page": pageIndex + 1, "order": index}
			if index < len(result.OverallOCRRes.RecPolys) {
				if width <= 0 || height <= 0 {
					return nil, fmt.Errorf("PaddleOCR page %d returned pixel coordinates without source dimensions", pageIndex+1)
				}
				coordinate, err := parserentity.FromPaddlePolygon(pageIndex, width, height, result.OverallOCRRes.RecPolys[index])
				if err != nil {
					return nil, fmt.Errorf("normalize PaddleOCR page %d line %d: %w", pageIndex+1, index, err)
				}
				locator["coordinate"] = coordinate.Locator()
			}
			metadata := map[string]any{}
			if index < len(result.OverallOCRRes.RecScores) {
				metadata["confidence"] = result.OverallOCRRes.RecScores[index]
			}
			blocks = append(blocks, knowledgebiz.DocumentBlock{Kind: "text", Content: text, Locator: locator, Metadata: metadata})
		}
	}
	return blocks, nil
}

func decodePaddleStructure(value any) (parserentity.PaddleStructureResult, error) {
	payload, err := json.Marshal(value)
	if err != nil {
		return parserentity.PaddleStructureResult{}, fmt.Errorf("encode PaddleOCR structured result: %w", err)
	}
	var result parserentity.PaddleStructureResult
	if err := json.Unmarshal(payload, &result); err != nil {
		return parserentity.PaddleStructureResult{}, fmt.Errorf("decode PaddleOCR structured result: %w", err)
	}
	return result, nil
}

func paddlePageHasCoordinates(result parserentity.PaddleStructureResult) bool {
	for _, item := range result.ParsingResList {
		if paddleBoundingBoxPresent(item.BlockBBox) {
			return true
		}
	}
	return result.OverallOCRRes != nil && (len(result.OverallOCRRes.RecPolys) > 0 || len(result.OverallOCRRes.RecBoxes) > 0)
}

func paddleBoundingBoxPresent(box parserentity.BoundingBox) bool {
	return box.X1 > box.X0 && box.Y1 > box.Y0
}

func paddlePageDimensions(ctx context.Context, source string) (float64, float64, error) {
	data, err := readProcessorImage(ctx, source)
	if err != nil {
		return 0, 0, err
	}
	width, height, err := decodeImageDimensions(data)
	return float64(width), float64(height), err
}

func readProcessorImage(ctx context.Context, source string) ([]byte, error) {
	source = strings.TrimSpace(source)
	if source == "" {
		return nil, fmt.Errorf("provider did not return the processed page image")
	}
	if comma := strings.Index(source, ","); strings.HasPrefix(source, "data:") && comma >= 0 {
		source = source[comma+1:]
	}
	if decoded, err := base64.StdEncoding.DecodeString(source); err == nil && len(decoded) > 0 {
		return decoded, nil
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, fmt.Errorf("invalid provider page image URL: %w", err)
	}
	response, err := providerHTTPClient().Do(request)
	if err != nil {
		return nil, fmt.Errorf("download provider page image: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("download provider page image returned status %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, MaxImageBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxImageBytes {
		return nil, fmt.Errorf("provider page image exceeds %d bytes", MaxImageBytes)
	}
	return data, nil
}

func postProcessorJSON(ctx context.Context, processor parserentity.ResolvedCapability, path string, requestValue, responseValue any) error {
	payload, err := json.Marshal(requestValue)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(processor.Endpoint, "/")+path, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	if token := processorBearerToken(processor); token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := providerHTTPClient().Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxKnowledgeProcessorResponseBytes+1))
	if err != nil {
		return err
	}
	if len(body) > maxKnowledgeProcessorResponseBytes {
		return fmt.Errorf("processor response exceeds %d bytes", maxKnowledgeProcessorResponseBytes)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("processor returned status %d: %s", response.StatusCode, boundedProcessorMessage(body))
	}
	if err := json.Unmarshal(body, responseValue); err != nil {
		return fmt.Errorf("decode processor response: %w", err)
	}
	return nil
}

func processorEndpointMode(processor parserentity.ResolvedCapability) string {
	mode := strings.ToLower(strings.TrimSpace(parserString(processor.Config["endpoint_mode"])))
	if mode == "custom" {
		return mode
	}
	return "official"
}

func processorBearerToken(processor parserentity.ResolvedCapability) string {
	if token := parserString(processor.Credential["access_token"]); token != "" {
		return token
	}
	return parserString(processor.Credential["api_token"])
}

func paddleMetadata(processor parserentity.ResolvedCapability, mode string) map[string]any {
	return map[string]any{
		"transport": "http", "endpoint_mode": mode,
		"integration_id": processor.IntegrationID, "capability_id": processor.CapabilityID,
		"model": processor.ExternalID,
	}
}

func writeProcessorTempFile(pattern, extension string, payload []byte) (string, func(), error) {
	if extension == "" {
		extension = ".bin"
	}
	file, err := os.CreateTemp("", pattern+extension)
	if err != nil {
		return "", nil, err
	}
	path := file.Name()
	cleanup := func() { _ = os.Remove(path) }
	if _, err := file.Write(payload); err != nil {
		_ = file.Close()
		cleanup()
		return "", nil, err
	}
	if err := file.Close(); err != nil {
		cleanup()
		return "", nil, err
	}
	return path, cleanup, nil
}

func paddleFileType(filename string) int {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".pdf":
		return 0
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".tif", ".tiff", ".bmp":
		return 1
	default:
		return 2
	}
}

func documentFormat(filename, mimeType string) string {
	if extension := strings.TrimPrefix(strings.ToLower(filepath.Ext(filename)), "."); extension != "" {
		return extension
	}
	if slash := strings.Index(mimeType, "/"); slash >= 0 {
		return strings.TrimSpace(mimeType[slash+1:])
	}
	return "document"
}

func paddleBlockKind(label string) string {
	normalized := strings.ToLower(strings.TrimSpace(label))
	switch {
	case strings.Contains(normalized, "table"):
		return "table"
	case strings.Contains(normalized, "formula"), strings.Contains(normalized, "equation"):
		return "formula"
	case strings.Contains(normalized, "image"), strings.Contains(normalized, "figure"), strings.Contains(normalized, "chart"):
		return "image"
	case strings.Contains(normalized, "title"), strings.Contains(normalized, "heading"):
		return "heading"
	default:
		return "text"
	}
}
