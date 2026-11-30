package parser

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/aqcool/anydoc-go"
	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
)

const (
	defaultParserTimeout      = 120 * time.Second
	defaultMaxSourceBytes     = int64(256 << 20)
	defaultMaxAssetBytes      = int64(64 << 20)
	defaultMaxTotalAssetBytes = int64(256 << 20)
	defaultMaxConcurrent      = 2
)

// Parser routes PDFs to pdf-inspector and parses Office documents in-process
// through anydoc-go. Office conversion does not create input or asset files.
type Parser struct {
	office    *anydoc.Converter
	pdf       *PDFCommand
	timeout   time.Duration
	maxSource int64
	maxAsset  int64
	maxAssets int64
}

func NewParser(cfg *conf.KnowledgeRuntime) *Parser {
	parserCfg := (*conf.KnowledgeDocumentParser)(nil)
	if cfg != nil {
		parserCfg = cfg.DocumentParser
	}
	timeout := defaultParserTimeout
	maxSource := defaultMaxSourceBytes
	maxAsset := defaultMaxAssetBytes
	maxAssets := defaultMaxTotalAssetBytes
	maxConcurrent := defaultMaxConcurrent
	if parserCfg != nil {
		if parserCfg.TimeoutSeconds > 0 {
			timeout = time.Duration(parserCfg.TimeoutSeconds) * time.Second
		}
		if parserCfg.MaxSourceBytes > 0 {
			maxSource = parserCfg.MaxSourceBytes
		}
		if parserCfg.MaxAssetBytes > 0 {
			maxAsset = parserCfg.MaxAssetBytes
		}
		if parserCfg.MaxTotalAssetBytes > 0 {
			maxAssets = parserCfg.MaxTotalAssetBytes
		}
		if parserCfg.MaxConcurrent > 0 {
			maxConcurrent = parserCfg.MaxConcurrent
		}
	}
	return &Parser{
		office:    anydoc.NewConverter(maxConcurrent),
		pdf:       newPDFCommand(parserCfg, maxConcurrent),
		timeout:   timeout,
		maxSource: maxSource,
		maxAsset:  maxAsset,
		maxAssets: maxAssets,
	}
}

func (p *Parser) ParseDocument(ctx context.Context, request knowledgebiz.DocumentParseRequest) (*knowledgebiz.DocumentParseResult, error) {
	if request.Source == nil {
		return nil, fmt.Errorf("document source is required")
	}
	if request.Size > p.maxSource {
		return nil, fmt.Errorf("document source exceeds %d bytes", p.maxSource)
	}
	source, err := io.ReadAll(io.LimitReader(request.Source, p.maxSource+1))
	if err != nil {
		return nil, fmt.Errorf("read document source: %w", err)
	}
	if int64(len(source)) > p.maxSource {
		return nil, fmt.Errorf("document source exceeds %d bytes", p.maxSource)
	}

	format, err := resolveFormat(ctx, source, request.Filename, request.MimeType)
	if err != nil {
		return nil, err
	}
	parseCtx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	if format == anydoc.FormatPDF {
		return p.pdf.Parse(parseCtx, request.Filename, source)
	}

	parsed, err := p.office.Parse(parseCtx, source, format)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("document parsing exceeded %s", p.timeout)
		}
		if anydoc.IsCode(err, anydoc.ErrorUnsupported) {
			return nil, fmt.Errorf("%w: %v", knowledgebiz.ErrDocumentFormatUnsupported, err)
		}
		return nil, fmt.Errorf("parse Office document: %w", err)
	}
	result, err := officeResult(parsed, p.maxAsset, p.maxAssets)
	if err != nil {
		return nil, err
	}
	if result.Markdown == "" && len(result.Blocks) == 0 {
		return nil, fmt.Errorf("document parser returned no content")
	}
	return result, nil
}

func resolveFormat(ctx context.Context, source []byte, filename, mimeType string) (anydoc.Format, error) {
	if isPDF(filename, mimeType, source) {
		return anydoc.FormatPDF, nil
	}
	format, ok, err := anydoc.DetectFormat(ctx, source)
	if err != nil {
		return "", fmt.Errorf("detect document format: %w", err)
	}
	if ok {
		if format == anydoc.FormatPDF {
			return anydoc.FormatPDF, nil
		}
		return format, nil
	}
	extension := strings.TrimPrefix(strings.ToLower(filepath.Ext(strings.TrimSpace(filename))), ".")
	if extension != "" {
		if format := formatFromExtension(extension); format != "" {
			return format, nil
		}
	}
	return "", fmt.Errorf("%w: unrecognized document format for %s", knowledgebiz.ErrDocumentFormatUnsupported, filename)
}

func isPDF(filename, mimeType string, source []byte) bool {
	mime := strings.TrimSpace(strings.Split(mimeType, ";")[0])
	return strings.EqualFold(mime, "application/pdf") ||
		strings.EqualFold(filepath.Ext(strings.TrimSpace(filename)), ".pdf") ||
		bytes.HasPrefix(source, []byte("%PDF-"))
}

func formatFromExtension(extension string) anydoc.Format {
	switch extension {
	case "doc":
		return anydoc.FormatDOC
	case "docx", "docm":
		return anydoc.FormatDOCX
	case "odt":
		return anydoc.FormatODT
	case "ppt", "pps", "pot":
		return anydoc.FormatPPT
	case "pptx", "pptm", "ppsx", "ppsm":
		return anydoc.FormatPPTX
	case "rtf":
		return anydoc.FormatRTF
	case "epub":
		return anydoc.FormatEPUB
	case "xls", "xlsx", "xlsm", "xlsb":
		return anydoc.FormatXLSX
	case "ods":
		return anydoc.FormatODS
	case "odp":
		return anydoc.FormatODP
	case "csv":
		return anydoc.FormatCSV
	default:
		return ""
	}
}
