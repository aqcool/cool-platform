package parser

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
)

const defaultPDFExecutable = "pdf2md"

type PDFCommand struct {
	executable   string
	temporaryDir string
	semaphore    chan struct{}
}

type pdfResult struct {
	PDFType           string          `json:"pdf_type"`
	PageCount         int             `json:"page_count"`
	HasText           bool            `json:"has_text"`
	ProcessingTimeMS  int64           `json:"processing_time_ms"`
	MarkdownLength    int             `json:"markdown_length"`
	PagesNeedingOCR   []int           `json:"pages_needing_ocr"`
	OCRReasonsByPage  []pdfOCRReasons `json:"ocr_reasons_by_page"`
	IsComplex         bool            `json:"is_complex"`
	PagesWithTables   []int           `json:"pages_with_tables"`
	PagesWithColumns  []int           `json:"pages_with_columns"`
	HasEncodingIssues bool            `json:"has_encoding_issues"`
	Markdown          string          `json:"markdown"`
	Error             string          `json:"error"`
}

type pdfOCRReasons struct {
	Page    int      `json:"page"`
	Reasons []string `json:"reasons"`
}

type pdfPage struct {
	Number   int
	Markdown string
}

func newPDFCommand(cfg *conf.KnowledgeDocumentParser, maxConcurrent int) *PDFCommand {
	executable := strings.TrimSpace(os.Getenv("MINDCORE_PDF2MD_BIN"))
	temporaryDir := ""
	if cfg != nil {
		if executable == "" {
			executable = strings.TrimSpace(cfg.Executable)
		}
		temporaryDir = strings.TrimSpace(cfg.TemporaryDirectory)
	}
	if executable == "" {
		executable = defaultPDFExecutable
	}
	if maxConcurrent <= 0 {
		maxConcurrent = defaultMaxConcurrent
	}
	return &PDFCommand{
		executable: executable, temporaryDir: temporaryDir,
		semaphore: make(chan struct{}, maxConcurrent),
	}
}

func (p *PDFCommand) Parse(ctx context.Context, filename string, source []byte) (*knowledgebiz.DocumentParseResult, error) {
	select {
	case p.semaphore <- struct{}{}:
		defer func() { <-p.semaphore }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	root, err := os.MkdirTemp(p.temporaryDir, "mindcore-pdf-inspector-")
	if err != nil {
		return nil, fmt.Errorf("create pdf-inspector workspace: %w", err)
	}
	defer os.RemoveAll(root)

	inputPath := filepath.Join(root, pdfInputName(filename))
	if err := os.WriteFile(inputPath, source, 0o600); err != nil {
		return nil, fmt.Errorf("stage PDF input: %w", err)
	}
	command := exec.CommandContext(ctx, p.executable, inputPath, "--json", "--pages")
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, fmt.Errorf("PDF parsing exceeded its deadline")
		}
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = strings.TrimSpace(stdout.String())
		}
		if message == "" {
			message = err.Error()
		}
		return nil, fmt.Errorf("pdf-inspector failed: %s", message)
	}

	var decoded pdfResult
	if err := json.Unmarshal(stdout.Bytes(), &decoded); err != nil {
		return nil, fmt.Errorf("decode pdf-inspector result: %w", err)
	}
	if decoded.Error != "" {
		return nil, fmt.Errorf("pdf-inspector failed: %s", decoded.Error)
	}
	result := &knowledgebiz.DocumentParseResult{
		Parser:   "pdf-inspector",
		Format:   "pdf",
		Markdown: strings.TrimSpace(decoded.Markdown),
		Metadata: map[string]any{
			"pdf_type":            decoded.PDFType,
			"page_count":          decoded.PageCount,
			"has_text":            decoded.HasText,
			"processing_time_ms":  decoded.ProcessingTimeMS,
			"markdown_length":     decoded.MarkdownLength,
			"is_complex":          decoded.IsComplex,
			"has_encoding_issues": decoded.HasEncodingIssues,
			"pages_with_tables":   decoded.PagesWithTables,
			"pages_with_columns":  decoded.PagesWithColumns,
		},
	}
	tablePages := intSet(decoded.PagesWithTables)
	columnPages := intSet(decoded.PagesWithColumns)
	for _, page := range splitPDFPages(decoded.Markdown) {
		if strings.TrimSpace(page.Markdown) == "" {
			continue
		}
		result.Blocks = append(result.Blocks, knowledgebiz.DocumentBlock{
			Kind:    "page",
			Content: strings.TrimSpace(page.Markdown),
			Locator: map[string]any{"page": page.Number},
			Metadata: map[string]any{
				"has_table":   tablePages[page.Number],
				"has_columns": columnPages[page.Number],
			},
		})
	}
	reasons := make(map[int][]string, len(decoded.OCRReasonsByPage))
	for _, page := range decoded.OCRReasonsByPage {
		reasons[page.Page] = append([]string(nil), page.Reasons...)
	}
	for _, page := range decoded.PagesNeedingOCR {
		result.PagesNeedingOCR = append(result.PagesNeedingOCR, knowledgebiz.DocumentOCRPage{
			Page: page, Reasons: reasons[page],
		})
	}
	if len(result.PagesNeedingOCR) != 0 {
		result.Warnings = []string{"PDF contains pages that require OCR"}
	}
	if result.Markdown == "" && len(result.PagesNeedingOCR) == 0 {
		return nil, fmt.Errorf("pdf-inspector returned no content")
	}
	return result, nil
}

func pdfInputName(filename string) string {
	extension := strings.ToLower(filepath.Ext(strings.TrimSpace(filename)))
	if extension != ".pdf" {
		extension = ".pdf"
	}
	return "source" + extension
}

func splitPDFPages(markdown string) []pdfPage {
	pages := make([]pdfPage, 0)
	pageNumber := 1
	var content []string
	flush := func() {
		text := strings.TrimSpace(strings.Join(content, "\n"))
		if text != "" {
			pages = append(pages, pdfPage{Number: pageNumber, Markdown: text})
		}
		content = content[:0]
	}
	for _, line := range strings.Split(markdown, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "<!-- Page ") && strings.HasSuffix(trimmed, " -->") {
			value := strings.TrimSuffix(strings.TrimPrefix(trimmed, "<!-- Page "), " -->")
			if parsed, err := strconv.Atoi(value); err == nil && parsed > 0 {
				flush()
				pageNumber = parsed
				continue
			}
		}
		content = append(content, line)
	}
	flush()
	if len(pages) == 0 && strings.TrimSpace(markdown) != "" {
		pages = append(pages, pdfPage{Number: 1, Markdown: strings.TrimSpace(markdown)})
	}
	return pages
}

func intSet(values []int) map[int]bool {
	result := make(map[int]bool, len(values))
	for _, value := range values {
		result[value] = true
	}
	return result
}
