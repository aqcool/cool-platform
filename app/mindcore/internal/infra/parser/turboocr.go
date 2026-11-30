package parser

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"math"
	"path/filepath"
	"sort"
	"strings"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration/turboocr"
	parserentity "github.com/aqcool/cool-platform/app/mindcore/internal/infra/parser/entity"
	_ "golang.org/x/image/webp"
)

const (
	AdapterTurboOCR       = "turboocr"
	AdapterHunyuanOCR     = "hunyuan_ocr"
	AdapterPaddleOCR      = "paddleocr"
	AdapterMinerU         = "mineru"
	AdapterMediaProcessor = "media_processor"
	MaxImageBytes         = 64 << 20
	MaxDocumentBytes      = 250 << 20
)

type CapabilityResolver interface {
	ResolveCapability(context.Context, int64, string, string) (parserentity.ResolvedCapability, error)
}

type knowledgeTurboOCRClient interface {
	Close() error
	Recognize(context.Context, *turboocr.OCRRequest) (*turboocr.OCRResponse, error)
	RecognizePDF(context.Context, *turboocr.OCRPDFRequest) (*turboocr.OCRPDFResponse, error)
}

type knowledgeTurboOCRDialer func(string) (knowledgeTurboOCRClient, error)

type ProcessorClient struct {
	resolver CapabilityResolver
	dial     knowledgeTurboOCRDialer
}

func NewProcessorClient(resolver CapabilityResolver) *ProcessorClient {
	return &ProcessorClient{
		resolver: resolver,
		dial: func(endpoint string) (knowledgeTurboOCRClient, error) {
			return turboocr.NewClient(endpoint)
		},
	}
}

func (c *ProcessorClient) ParseImage(
	ctx context.Context,
	tenantID int64,
	binding string,
	payload []byte,
) (*knowledgebiz.DocumentParseResult, error) {
	if c == nil || c.resolver == nil {
		return nil, fmt.Errorf("knowledge document processor is not configured")
	}
	processor, err := c.resolveRoute(ctx, tenantID, binding, parserentity.SourceImage, parserentity.PurposeOCR)
	if err != nil {
		return nil, err
	}
	if processor.AdapterKey == AdapterHunyuanOCR {
		return c.parseHunyuanImage(ctx, processor, payload)
	}
	if processor.AdapterKey == AdapterPaddleOCR {
		return c.parsePaddleImage(ctx, processor, payload)
	}
	if processor.AdapterKey != AdapterTurboOCR {
		return nil, fmt.Errorf("OCR adapter %q does not implement image recognition", processor.AdapterKey)
	}
	if len(payload) == 0 {
		return nil, fmt.Errorf("TurboOCR image payload is empty")
	}
	if len(payload) > MaxImageBytes {
		return nil, fmt.Errorf("TurboOCR image payload exceeds %d bytes", MaxImageBytes)
	}
	features, client, err := c.openTurboOCR(processor)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	jsonResponse := features["json_bytes"]
	wantLayout := jsonResponse && features["layout"]
	response, err := client.Recognize(ctx, &turboocr.OCRRequest{
		Image:        payload,
		Layout:       wantLayout,
		AsBlocks:     wantLayout && features["blocks"],
		ReadingOrder: wantLayout && features["reading_order"],
		Tables:       jsonResponse && features["table"],
		Formulas:     jsonResponse && features["formula"],
	})
	if err != nil {
		return nil, err
	}
	width, height, err := decodeImageDimensions(payload)
	if err != nil {
		return nil, err
	}
	result, err := convertTurboOCRImage(response, width, height)
	if err != nil {
		return nil, err
	}
	setTurboOCRRuntimeMetadata(result, processor, jsonResponse, wantLayout)
	result.Metadata["requested_tables"] = jsonResponse && features["table"]
	result.Metadata["requested_formulas"] = jsonResponse && features["formula"]
	return result, nil
}

func (c *ProcessorClient) ParseDocument(
	ctx context.Context,
	tenantID int64,
	binding, filename, mimeType string,
	payload []byte,
) (*knowledgebiz.DocumentParseResult, error) {
	if c == nil || c.resolver == nil {
		return nil, fmt.Errorf("knowledge document processor is not configured")
	}
	if len(payload) == 0 {
		return nil, fmt.Errorf("document parser payload is empty")
	}
	if len(payload) > MaxDocumentBytes {
		return nil, fmt.Errorf("document parser payload exceeds %d bytes", MaxDocumentBytes)
	}
	processor, err := c.resolveRoute(ctx, tenantID, binding, parserentity.SourceDocument, parserentity.PurposeStructuredParse)
	if err != nil {
		return nil, err
	}
	switch processor.AdapterKey {
	case AdapterPaddleOCR:
		return c.parsePaddleDocument(ctx, processor, filename, mimeType, payload)
	case AdapterHunyuanOCR:
		return c.parseHunyuanDocument(ctx, processor, filename, mimeType, payload)
	case AdapterMinerU:
		return c.parseMinerUDocument(ctx, processor, filename, mimeType, payload)
	case AdapterTurboOCR:
		if !isPDFDocument(filename, mimeType) {
			return nil, fmt.Errorf("TurboOCR document parsing supports PDF sources only")
		}
		return c.parseTurboPDF(ctx, processor, payload)
	default:
		return nil, fmt.Errorf("document parser adapter %q is not implemented", processor.AdapterKey)
	}
}

func (c *ProcessorClient) ParsePDF(
	ctx context.Context,
	tenantID int64,
	binding string,
	payload []byte,
) (*knowledgebiz.DocumentParseResult, error) {
	if c == nil || c.resolver == nil {
		return nil, fmt.Errorf("knowledge document processor is not configured")
	}
	processor, err := c.resolveRoute(ctx, tenantID, binding, parserentity.SourceDocument, parserentity.PurposeOCR)
	if err != nil {
		return nil, err
	}
	if processor.AdapterKey != AdapterTurboOCR {
		return nil, fmt.Errorf("OCR adapter %q does not implement PDF recognition; bind a document parser", processor.AdapterKey)
	}
	return c.parseTurboPDF(ctx, processor, payload)
}

func (c *ProcessorClient) parseTurboPDF(
	ctx context.Context,
	processor parserentity.ResolvedCapability,
	payload []byte,
) (*knowledgebiz.DocumentParseResult, error) {
	if len(payload) == 0 {
		return nil, fmt.Errorf("TurboOCR PDF payload is empty")
	}
	if len(payload) > MaxDocumentBytes {
		return nil, fmt.Errorf("TurboOCR PDF payload exceeds %d bytes", MaxDocumentBytes)
	}
	features, client, err := c.openTurboOCR(processor)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	if !features["pdf"] {
		return nil, fmt.Errorf("TurboOCR capability %d does not support gRPC PDF recognition", processor.CapabilityID)
	}
	jsonResponse := features["json_bytes"]
	wantLayout := jsonResponse && features["layout"]
	response, err := client.RecognizePDF(ctx, &turboocr.OCRPDFRequest{
		PdfData:      payload,
		Mode:         "auto",
		Layout:       wantLayout,
		AsBlocks:     wantLayout && features["blocks"],
		ReadingOrder: wantLayout && features["reading_order"],
		Tables:       jsonResponse && features["table"],
		Formulas:     jsonResponse && features["formula"],
	})
	if err != nil {
		return nil, err
	}
	result, err := convertTurboOCRPDF(response)
	if err != nil {
		return nil, err
	}
	setTurboOCRRuntimeMetadata(result, processor, jsonResponse, wantLayout)
	result.Metadata["request_mode"] = "auto"
	result.Metadata["requested_tables"] = jsonResponse && features["table"]
	result.Metadata["requested_formulas"] = jsonResponse && features["formula"]
	return result, nil
}

func isPDFDocument(filename, mimeType string) bool {
	if strings.EqualFold(strings.TrimSpace(mimeType), "application/pdf") {
		return true
	}
	return strings.EqualFold(filepath.Ext(strings.TrimSpace(filename)), ".pdf")
}

func (c *ProcessorClient) openTurboOCR(
	processor parserentity.ResolvedCapability,
) (map[string]bool, knowledgeTurboOCRClient, error) {
	if c == nil || c.dial == nil {
		return nil, nil, fmt.Errorf("knowledge document processor is not configured")
	}
	features := featureSet(processor.Features)
	if !features["grpc"] {
		return nil, nil, fmt.Errorf(
			"TurboOCR capability %d does not advertise gRPC transport",
			processor.CapabilityID,
		)
	}
	client, err := c.dial(processor.Endpoint)
	if err != nil {
		return nil, nil, err
	}
	return features, client, nil
}

func setTurboOCRRuntimeMetadata(
	result *knowledgebiz.DocumentParseResult,
	processor parserentity.ResolvedCapability,
	jsonResponse, wantLayout bool,
) {
	result.Metadata["transport"] = "grpc"
	result.Metadata["integration_id"] = processor.IntegrationID
	result.Metadata["capability_id"] = processor.CapabilityID
	responseMode := "structured"
	if jsonResponse {
		responseMode = "json_bytes"
	}
	result.Metadata["response_mode"] = responseMode
	result.Metadata["requested_layout"] = wantLayout
}

func featureSet(features []string) map[string]bool {
	result := make(map[string]bool, len(features))
	for _, feature := range features {
		if normalized := strings.ToLower(strings.TrimSpace(feature)); normalized != "" {
			result[normalized] = true
		}
	}
	return result
}

type turboOCRJSONPage struct {
	Results         []turboOCRJSONResult  `json:"results"`
	Layout          []turboOCRJSONLayout  `json:"layout"`
	ReadingOrder    []int                 `json:"reading_order"`
	Blocks          []turboOCRJSONBlock   `json:"blocks"`
	Tables          []turboOCRJSONTable   `json:"tables"`
	Formulas        []turboOCRJSONFormula `json:"formulas"`
	TextDegraded    bool                  `json:"text_degraded"`
	TextWarning     string                `json:"text_warning"`
	TableDegraded   bool                  `json:"table_degraded"`
	TableWarning    string                `json:"table_warning"`
	FormulaDegraded bool                  `json:"formula_degraded"`
	FormulaWarning  string                `json:"formula_warning"`
}

type turboOCRJSONResult struct {
	ID          int         `json:"id"`
	Text        string      `json:"text"`
	Confidence  float64     `json:"confidence"`
	BoundingBox [][]float64 `json:"bounding_box"`
	Source      string      `json:"source"`
	LayoutID    *int        `json:"layout_id"`
}

type turboOCRJSONLayout struct {
	ID          int         `json:"id"`
	Class       string      `json:"class"`
	ClassID     int         `json:"class_id"`
	Confidence  float64     `json:"confidence"`
	BoundingBox [][]float64 `json:"bounding_box"`
}

type turboOCRJSONBlock struct {
	ID          int         `json:"id"`
	LayoutID    int         `json:"layout_id"`
	Class       string      `json:"class"`
	BoundingBox [][]float64 `json:"bounding_box"`
	Content     string      `json:"content"`
	OrderIndex  int         `json:"order_index"`
}

type turboOCRJSONTable struct {
	LayoutID    int         `json:"layout_id"`
	HTML        string      `json:"html"`
	Confidence  float64     `json:"confidence"`
	BoundingBox [][]float64 `json:"bounding_box"`
}

type turboOCRJSONFormula struct {
	LayoutID    int         `json:"layout_id"`
	Latex       string      `json:"latex"`
	Confidence  float64     `json:"confidence"`
	BoundingBox [][]float64 `json:"bounding_box"`
}

func convertTurboOCRPDF(response *turboocr.OCRPDFResponse) (*knowledgebiz.DocumentParseResult, error) {
	if response == nil || len(response.GetPages()) == 0 {
		return nil, fmt.Errorf("TurboOCR returned no PDF pages")
	}
	result := &knowledgebiz.DocumentParseResult{
		Parser:   "turboocr-grpc",
		Format:   "pdf",
		Metadata: map[string]any{"page_count": len(response.GetPages())},
	}
	pageMetadata := make([]map[string]any, 0, len(response.GetPages()))
	markdownPages := make([]string, 0, len(response.GetPages()))
	for _, page := range response.GetPages() {
		blocks, warnings, err := convertTurboOCRPage(page)
		if err != nil {
			return nil, err
		}
		result.Blocks = append(result.Blocks, blocks...)
		result.Warnings = append(result.Warnings, warnings...)
		pageMetadata = append(pageMetadata, map[string]any{
			"page": page.GetPageNumber(), "width": page.GetWidth(), "height": page.GetHeight(),
			"dpi": page.GetDpi(), "mode": page.GetMode(), "text_layer_quality": page.GetTextLayerQuality(),
		})
		if markdown := documentBlocksMarkdown(blocks); markdown != "" {
			markdownPages = append(markdownPages, fmt.Sprintf("<!-- page %d -->\n\n%s", page.GetPageNumber(), markdown))
		}
	}
	result.Metadata["pages"] = pageMetadata
	result.Markdown = strings.TrimSpace(strings.Join(markdownPages, "\n\n"))
	result.Warnings = uniqueWarnings(result.Warnings)
	if result.Markdown == "" && len(result.Blocks) == 0 {
		return nil, fmt.Errorf("TurboOCR returned no PDF content")
	}
	return result, nil
}

func convertTurboOCRImage(response *turboocr.OCRResponse, width, height int32) (*knowledgebiz.DocumentParseResult, error) {
	if response == nil {
		return nil, fmt.Errorf("TurboOCR returned an empty image response")
	}
	if message := strings.TrimSpace(response.GetError()); message != "" {
		return nil, fmt.Errorf("TurboOCR image recognition failed: %s", message)
	}
	page := &turboocr.OCRPageResult{PageNumber: 1, Width: width, Height: height, Results: response.GetResults(), JsonResponse: response.GetJsonResponse()}
	payload := turboOCRJSONPage{}
	if len(response.GetJsonResponse()) > 0 {
		if err := json.Unmarshal(response.GetJsonResponse(), &payload); err != nil {
			return nil, fmt.Errorf("decode TurboOCR image JSON: %w", err)
		}
	} else {
		payload.Results = structuredTurboOCRResults(response.GetResults())
		payload.ReadingOrder = make([]int, 0, len(response.GetReadingOrder()))
		for _, index := range response.GetReadingOrder() {
			payload.ReadingOrder = append(payload.ReadingOrder, int(index))
		}
	}
	blocks, warnings, err := convertTurboOCRPayload(page, payload)
	if err != nil {
		return nil, err
	}
	result := &knowledgebiz.DocumentParseResult{
		Parser: "turboocr-grpc", Format: "image", Blocks: blocks, Warnings: warnings,
		Metadata: map[string]any{"detection_count": response.GetNumDetections()},
	}
	result.Markdown = documentBlocksMarkdown(blocks)
	if result.Markdown == "" {
		return nil, fmt.Errorf("TurboOCR returned no image content")
	}
	return result, nil
}

func decodeImageDimensions(payload []byte) (int32, int32, error) {
	config, _, err := decodeProcessorImageConfig(payload)
	if err != nil || config.Width <= 0 || config.Height <= 0 {
		return 0, 0, fmt.Errorf("decode OCR source image dimensions: %w", err)
	}
	if int64(config.Width) > int64(math.MaxInt32) || int64(config.Height) > int64(math.MaxInt32) {
		return 0, 0, fmt.Errorf("OCR source image dimensions exceed int32")
	}
	return int32(config.Width), int32(config.Height), nil
}

func decodeProcessorImageConfig(payload []byte) (image.Config, string, error) {
	config, format, err := image.DecodeConfig(bytes.NewReader(payload))
	if err != nil {
		return image.Config{}, "", err
	}
	return config, strings.ToLower(strings.TrimSpace(format)), nil
}

func processorImageMIMEType(payload []byte) (string, error) {
	_, format, err := decodeProcessorImageConfig(payload)
	if err != nil {
		return "", fmt.Errorf("detect OCR source image format: %w", err)
	}
	switch format {
	case "jpeg":
		return "image/jpeg", nil
	case "png", "gif", "webp", "tiff", "bmp":
		return "image/" + format, nil
	default:
		return "", fmt.Errorf("unsupported OCR source image format %q", format)
	}
}

func convertTurboOCRPage(page *turboocr.OCRPageResult) ([]knowledgebiz.DocumentBlock, []string, error) {
	if page == nil {
		return nil, nil, fmt.Errorf("TurboOCR returned an empty PDF page")
	}
	payload := turboOCRJSONPage{}
	if len(page.GetJsonResponse()) > 0 {
		if err := json.Unmarshal(page.GetJsonResponse(), &payload); err != nil {
			return nil, nil, fmt.Errorf("decode TurboOCR page %d JSON: %w", page.GetPageNumber(), err)
		}
	} else {
		payload.Results = structuredTurboOCRResults(page.GetResults())
	}
	blocks, warnings, err := convertTurboOCRPayload(page, payload)
	return blocks, warnings, err
}

func convertTurboOCRPayload(
	page *turboocr.OCRPageResult,
	payload turboOCRJSONPage,
) ([]knowledgebiz.DocumentBlock, []string, error) {
	warnings := turboOCRPageWarnings(page.GetPageNumber(), payload)
	layouts := make(map[int]turboOCRJSONLayout, len(payload.Layout))
	for _, item := range payload.Layout {
		layouts[item.ID] = item
	}
	tables := make(map[int]turboOCRJSONTable, len(payload.Tables))
	for _, item := range payload.Tables {
		if strings.TrimSpace(item.HTML) != "" {
			tables[item.LayoutID] = item
		}
	}
	formulas := make(map[int]turboOCRJSONFormula, len(payload.Formulas))
	for _, item := range payload.Formulas {
		if strings.TrimSpace(item.Latex) != "" {
			formulas[item.LayoutID] = item
		}
	}
	blocks, err := appendTurboOCRAggregateBlocks(nil, page, payload.Blocks, layouts, tables, formulas)
	if err != nil {
		return nil, nil, err
	}
	usedLayouts := make(map[int]bool)
	for _, block := range blocks {
		if layoutID, ok := block.Locator["layout_id"].(int); ok {
			usedLayouts[layoutID] = true
		}
	}
	if len(payload.Blocks) == 0 {
		blocks, err = appendTurboOCRResultBlocks(blocks, page, payload, layouts, tables, formulas, usedLayouts)
		if err != nil {
			return nil, nil, err
		}
	}
	blocks, err = appendTurboOCRUnmatchedStructure(blocks, page, tables, formulas, usedLayouts)
	if err != nil {
		return nil, nil, err
	}
	return blocks, warnings, nil
}

func appendTurboOCRAggregateBlocks(
	destination []knowledgebiz.DocumentBlock,
	page *turboocr.OCRPageResult,
	items []turboOCRJSONBlock,
	layouts map[int]turboOCRJSONLayout,
	tables map[int]turboOCRJSONTable,
	formulas map[int]turboOCRJSONFormula,
) ([]knowledgebiz.DocumentBlock, error) {
	sort.SliceStable(items, func(i, j int) bool { return items[i].OrderIndex < items[j].OrderIndex })
	for _, item := range items {
		class, content, kind := item.Class, strings.TrimSpace(item.Content), "text"
		box := item.BoundingBox
		confidence := float64(0)
		if layout, ok := layouts[item.LayoutID]; ok {
			if class == "" {
				class = layout.Class
			}
			confidence = layout.Confidence
			if len(box) == 0 {
				box = layout.BoundingBox
			}
		}
		if table, ok := tables[item.LayoutID]; ok {
			content, kind, box, confidence = strings.TrimSpace(table.HTML), "table", table.BoundingBox, table.Confidence
		} else if formula, ok := formulas[item.LayoutID]; ok {
			content, kind, box, confidence = renderTurboOCRFormula(formula.Latex, class), "formula", formula.BoundingBox, formula.Confidence
		} else {
			content, kind = renderTurboOCRText(class, content)
		}
		if content == "" {
			continue
		}
		block, err := turboOCRDocumentBlock(
			page, item.OrderIndex, item.LayoutID, class, kind, content, confidence, box, "",
		)
		if err != nil {
			return nil, err
		}
		destination = append(destination, block)
	}
	return destination, nil
}

func appendTurboOCRResultBlocks(
	destination []knowledgebiz.DocumentBlock,
	page *turboocr.OCRPageResult,
	payload turboOCRJSONPage,
	layouts map[int]turboOCRJSONLayout,
	tables map[int]turboOCRJSONTable,
	formulas map[int]turboOCRJSONFormula,
	usedLayouts map[int]bool,
) ([]knowledgebiz.DocumentBlock, error) {
	order := append([]int(nil), payload.ReadingOrder...)
	if len(order) == 0 {
		order = make([]int, len(payload.Results))
		for index := range payload.Results {
			order[index] = index
		}
	}
	for position, index := range order {
		if index < 0 || index >= len(payload.Results) {
			continue
		}
		item := payload.Results[index]
		layoutID, class := -1, "text"
		if item.LayoutID != nil {
			layoutID = *item.LayoutID
			if layout, ok := layouts[layoutID]; ok {
				class = layout.Class
			}
		}
		if !usedLayouts[layoutID] {
			if table, ok := tables[layoutID]; ok {
				block, err := turboOCRDocumentBlock(
					page, position, layoutID, "table", "table", strings.TrimSpace(table.HTML),
					table.Confidence, table.BoundingBox, item.Source,
				)
				if err != nil {
					return nil, err
				}
				destination = append(destination, block)
				usedLayouts[layoutID] = true
				continue
			}
			if formula, ok := formulas[layoutID]; ok {
				block, err := turboOCRDocumentBlock(
					page, position, layoutID, class, "formula", renderTurboOCRFormula(formula.Latex, class),
					formula.Confidence, formula.BoundingBox, item.Source,
				)
				if err != nil {
					return nil, err
				}
				destination = append(destination, block)
				usedLayouts[layoutID] = true
				continue
			}
		}
		content, kind := renderTurboOCRText(class, item.Text)
		if content == "" {
			continue
		}
		block, err := turboOCRDocumentBlock(
			page, position, layoutID, class, kind, content, item.Confidence, item.BoundingBox, item.Source,
		)
		if err != nil {
			return nil, err
		}
		destination = append(destination, block)
	}
	return destination, nil
}

func appendTurboOCRUnmatchedStructure(
	destination []knowledgebiz.DocumentBlock,
	page *turboocr.OCRPageResult,
	tables map[int]turboOCRJSONTable,
	formulas map[int]turboOCRJSONFormula,
	usedLayouts map[int]bool,
) ([]knowledgebiz.DocumentBlock, error) {
	layoutIDs := make([]int, 0, len(tables)+len(formulas))
	for layoutID := range tables {
		if !usedLayouts[layoutID] {
			layoutIDs = append(layoutIDs, layoutID)
		}
	}
	for layoutID := range formulas {
		if !usedLayouts[layoutID] {
			layoutIDs = append(layoutIDs, layoutID)
		}
	}
	sort.Ints(layoutIDs)
	for _, layoutID := range layoutIDs {
		if usedLayouts[layoutID] {
			continue
		}
		if table, ok := tables[layoutID]; ok {
			block, err := turboOCRDocumentBlock(
				page, len(destination), layoutID, "table", "table", strings.TrimSpace(table.HTML),
				table.Confidence, table.BoundingBox, "",
			)
			if err != nil {
				return nil, err
			}
			destination = append(destination, block)
			usedLayouts[layoutID] = true
			continue
		}
		if formula, ok := formulas[layoutID]; ok {
			block, err := turboOCRDocumentBlock(
				page, len(destination), layoutID, "display_formula", "formula", renderTurboOCRFormula(formula.Latex, "display_formula"),
				formula.Confidence, formula.BoundingBox, "",
			)
			if err != nil {
				return nil, err
			}
			destination = append(destination, block)
			usedLayouts[layoutID] = true
		}
	}
	return destination, nil
}

func structuredTurboOCRResults(items []*turboocr.OCRResult) []turboOCRJSONResult {
	result := make([]turboOCRJSONResult, 0, len(items))
	for index, item := range items {
		if item == nil {
			continue
		}
		result = append(result, turboOCRJSONResult{
			ID: index, Text: item.GetText(), Confidence: float64(item.GetConfidence()),
			BoundingBox: turboOCRProtoBoundingBox(item.GetBoundingBox()),
		})
	}
	return result
}

func turboOCRProtoBoundingBox(items []*turboocr.BoundingBox) [][]float64 {
	result := make([][]float64, 0, len(items))
	for _, item := range items {
		if item == nil || len(item.GetX()) == 0 || len(item.GetY()) == 0 {
			continue
		}
		limit := min(len(item.GetX()), len(item.GetY()))
		for index := 0; index < limit; index++ {
			result = append(result, []float64{float64(item.GetX()[index]), float64(item.GetY()[index])})
		}
	}
	return result
}

func turboOCRDocumentBlock(
	page *turboocr.OCRPageResult,
	order, layoutID int,
	class, kind, content string,
	confidence float64,
	box [][]float64,
	source string,
) (knowledgebiz.DocumentBlock, error) {
	locator := map[string]any{
		"page": page.GetPageNumber(), "order": order, "width": page.GetWidth(), "height": page.GetHeight(),
		"dpi": page.GetDpi(), "mode": page.GetMode(), "text_layer_quality": page.GetTextLayerQuality(),
	}
	if layoutID >= 0 {
		locator["layout_id"] = layoutID
	}
	if len(box) > 0 {
		coordinate, err := parserentity.FromTurboOCR(page.GetPageNumber(), page.GetWidth(), page.GetHeight(), box)
		if err != nil {
			return knowledgebiz.DocumentBlock{}, fmt.Errorf("normalize TurboOCR page %d coordinates: %w", page.GetPageNumber(), err)
		}
		locator["coordinate"] = coordinate.Locator()
	}
	metadata := map[string]any{"layout_class": class, "confidence": confidence}
	if strings.TrimSpace(source) != "" {
		metadata["source"] = source
	}
	return knowledgebiz.DocumentBlock{Kind: kind, Content: strings.TrimSpace(content), Locator: locator, Metadata: metadata}, nil
}

func renderTurboOCRText(class, value string) (string, string) {
	content := strings.TrimSpace(value)
	if content == "" {
		return "", "text"
	}
	switch class {
	case "header", "header_image", "footer", "footer_image", "image", "chart", "seal":
		return "", "text"
	case "doc_title":
		return "# " + content, "heading"
	case "paragraph_title":
		return "## " + content, "heading"
	case "figure_title":
		return "### " + content, "heading"
	case "abstract":
		return "**Abstract** " + content, "text"
	case "aside_text":
		return "> " + strings.ReplaceAll(content, "\n", "\n> "), "text"
	case "algorithm":
		return "```algorithm\n" + content + "\n```", "text"
	case "reference", "reference_content":
		return "- " + content, "text"
	case "content":
		lines := strings.Split(content, "\n")
		for index := range lines {
			lines[index] = "- " + strings.TrimSpace(lines[index])
		}
		return strings.Join(lines, "\n"), "text"
	case "display_formula", "inline_formula":
		return renderTurboOCRFormula(content, class), "formula"
	default:
		return content, "text"
	}
}

func renderTurboOCRFormula(value, class string) string {
	latex := strings.TrimSpace(value)
	if latex == "" {
		return ""
	}
	if class == "inline_formula" {
		return "$" + latex + "$"
	}
	return "$$\n" + latex + "\n$$"
}

func turboOCRPageWarnings(pageNumber int32, payload turboOCRJSONPage) []string {
	warnings := make([]string, 0, 3)
	appendWarning := func(degraded bool, stage, detail string) {
		if !degraded {
			return
		}
		detail = strings.TrimSpace(detail)
		if detail == "" {
			detail = stage + " stage degraded"
		}
		warnings = append(warnings, fmt.Sprintf("TurboOCR page %d: %s", pageNumber, detail))
	}
	appendWarning(payload.TextDegraded, "text", payload.TextWarning)
	appendWarning(payload.TableDegraded, "table", payload.TableWarning)
	appendWarning(payload.FormulaDegraded, "formula", payload.FormulaWarning)
	return warnings
}

func documentBlocksMarkdown(blocks []knowledgebiz.DocumentBlock) string {
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		if content := strings.TrimSpace(block.Content); content != "" {
			parts = append(parts, content)
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}

func uniqueWarnings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
