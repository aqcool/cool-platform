package parser

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	parserentity "github.com/aqcool/cool-platform/app/mindcore/internal/infra/parser/entity"
	"github.com/aqcool/cool-platform/pkg/security"
)

const (
	maxMinerUArchiveBytes     = 100 << 20
	maxMinerUArchiveFileBytes = 100 << 20
	maxMinerUArchiveFiles     = 4096
	minerUPollInterval        = 2 * time.Second
	minerUPollTimeout         = 30 * time.Minute
)

func (c *ProcessorClient) parseMinerUDocument(
	ctx context.Context,
	processor parserentity.ResolvedCapability,
	filename, mimeType string,
	payload []byte,
) (*knowledgebiz.DocumentParseResult, error) {
	var archive []byte
	var metadata map[string]any
	var err error
	if processorEndpointMode(processor) == "custom" {
		archive, metadata, err = callMinerUSelfHosted(ctx, processor, filename, payload)
	} else {
		archive, metadata, err = callMinerUOfficial(ctx, processor, filename, payload)
	}
	if err != nil {
		return nil, err
	}
	result, err := convertMinerUArchive(archive, filename, mimeType)
	if err != nil {
		return nil, err
	}
	for key, value := range metadata {
		result.Metadata[key] = value
	}
	return result, nil
}

func callMinerUSelfHosted(
	ctx context.Context,
	processor parserentity.ResolvedCapability,
	filename string,
	payload []byte,
) ([]byte, map[string]any, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("files", safeProcessorFilename(filename))
	if err != nil {
		return nil, nil, err
	}
	if _, err := part.Write(payload); err != nil {
		return nil, nil, err
	}
	fields := map[string]string{
		"backend": processor.ExternalID, "parse_method": "auto",
		"return_md": "true", "return_content_list": "true", "response_format_zip": "true",
	}
	for name, value := range fields {
		if err := writer.WriteField(name, value); err != nil {
			return nil, nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, nil, err
	}
	targetURL := strings.TrimRight(processor.Endpoint, "/") + "/file_parse"
	if err := security.ValidateOutboundURL(ctx, targetURL, true); err != nil {
		return nil, nil, fmt.Errorf("validate self-hosted MinerU endpoint: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, &body)
	if err != nil {
		return nil, nil, err
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	if token := processorBearerToken(processor); token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := minerUHTTPClient(true).Do(request)
	if err != nil {
		return nil, nil, fmt.Errorf("call self-hosted MinerU: %w", err)
	}
	defer response.Body.Close()
	archive, err := readBoundedProcessorBody(response, maxMinerUArchiveBytes)
	if err != nil {
		return nil, nil, err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, nil, fmt.Errorf("self-hosted MinerU returned status %d: %s", response.StatusCode, boundedProcessorMessage(archive))
	}
	if !isZIP(archive) {
		return nil, nil, fmt.Errorf("self-hosted MinerU did not return the requested ZIP result: %s", boundedProcessorMessage(archive))
	}
	return archive, minerUMetadata(processor, "custom"), nil
}

func callMinerUOfficial(
	ctx context.Context,
	processor parserentity.ResolvedCapability,
	filename string,
	payload []byte,
) ([]byte, map[string]any, error) {
	token := parserString(processor.Credential["api_token"])
	if token == "" {
		return nil, nil, fmt.Errorf("MinerU official API requires api_token")
	}
	uploadRequest := parserentity.MinerUBatchUploadRequest{
		Files:        []parserentity.MinerUBatchUploadFile{{Name: safeProcessorFilename(filename)}},
		ModelVersion: processor.ExternalID,
	}
	if err := uploadRequest.Validate(); err != nil {
		return nil, nil, err
	}
	var uploadResponse parserentity.MinerUBatchUploadResponse
	if err := minerUJSON(ctx, processor, http.MethodPost, "/api/v4/file-urls/batch", uploadRequest, &uploadResponse); err != nil {
		return nil, nil, err
	}
	if err := uploadResponse.Validate(); err != nil {
		return nil, nil, err
	}
	allowPrivate := security.DefaultAllowPrivateOutbound()
	uploadURL := uploadResponse.Data.FileURLs[0]
	if err := security.ValidateOutboundURL(ctx, uploadURL, allowPrivate); err != nil {
		return nil, nil, fmt.Errorf("validate MinerU upload URL: %w", err)
	}
	upload, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, bytes.NewReader(payload))
	if err != nil {
		return nil, nil, err
	}
	upload.Header.Set("Content-Type", "application/octet-stream")
	uploadResult, err := minerUHTTPClient(allowPrivate).Do(upload)
	if err != nil {
		return nil, nil, fmt.Errorf("upload document to MinerU: %w", err)
	}
	_ = uploadResult.Body.Close()
	if uploadResult.StatusCode < 200 || uploadResult.StatusCode >= 300 {
		return nil, nil, fmt.Errorf("upload document to MinerU returned status %d", uploadResult.StatusCode)
	}
	pollCtx, cancel := context.WithTimeout(ctx, minerUPollTimeout)
	defer cancel()
	ticker := time.NewTicker(minerUPollInterval)
	defer ticker.Stop()
	for {
		var result parserentity.MinerUBatchResultResponse
		path := "/api/v4/extract-results/batch/" + uploadResponse.Data.BatchID
		if err := minerUJSON(pollCtx, processor, http.MethodGet, path, nil, &result); err != nil {
			return nil, nil, err
		}
		if err := result.Validate(); err != nil {
			return nil, nil, err
		}
		item := result.Data.ExtractResult[0]
		switch strings.ToLower(strings.TrimSpace(item.State)) {
		case "done", "completed", "success":
			if strings.TrimSpace(item.FullZipURL) == "" {
				return nil, nil, fmt.Errorf("MinerU completed without full_zip_url")
			}
			archive, err := downloadProcessorFile(pollCtx, item.FullZipURL, maxMinerUArchiveBytes)
			if err != nil {
				return nil, nil, err
			}
			metadata := minerUMetadata(processor, "official")
			metadata["batch_id"] = result.Data.BatchID
			return archive, metadata, nil
		case "failed", "error":
			return nil, nil, fmt.Errorf("MinerU extraction failed: %s", strings.TrimSpace(item.Error))
		}
		select {
		case <-pollCtx.Done():
			return nil, nil, fmt.Errorf("wait for MinerU extraction: %w", pollCtx.Err())
		case <-ticker.C:
		}
	}
}

func convertMinerUArchive(archive []byte, filename, mimeType string) (*knowledgebiz.DocumentParseResult, error) {
	if !isZIP(archive) {
		return nil, fmt.Errorf("MinerU result is not a ZIP archive")
	}
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, fmt.Errorf("open MinerU ZIP: %w", err)
	}
	if len(reader.File) > maxMinerUArchiveFiles {
		return nil, fmt.Errorf("MinerU ZIP contains too many files")
	}
	var markdown string
	var contentList []byte
	var contentV2 bool
	for _, file := range reader.File {
		name := filepath.ToSlash(file.Name)
		clean := filepath.ToSlash(filepath.Clean(name))
		if strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") || clean == ".." {
			return nil, fmt.Errorf("MinerU ZIP contains unsafe path %q", file.Name)
		}
		if file.UncompressedSize64 > maxMinerUArchiveFileBytes {
			return nil, fmt.Errorf("MinerU ZIP file %q is too large", file.Name)
		}
		lower := strings.ToLower(clean)
		switch {
		case strings.HasSuffix(lower, "_content_list_v2.json"):
			contentList, err = readMinerUZipFile(file)
			contentV2 = true
		case contentList == nil && strings.HasSuffix(lower, "_content_list.json"):
			contentList, err = readMinerUZipFile(file)
		case markdown == "" && strings.HasSuffix(lower, ".md"):
			var data []byte
			data, err = readMinerUZipFile(file)
			markdown = strings.TrimSpace(string(data))
		}
		if err != nil {
			return nil, err
		}
	}
	blocks := []knowledgebiz.DocumentBlock{}
	if len(contentList) > 0 {
		if contentV2 {
			blocks, err = convertMinerUContentV2(contentList)
		} else {
			blocks, err = convertMinerUContentList(contentList)
		}
		if err != nil {
			return nil, err
		}
	}
	if markdown == "" {
		markdown = documentBlocksMarkdown(blocks)
	}
	if markdown == "" && len(blocks) == 0 {
		return nil, fmt.Errorf("MinerU ZIP contains neither Markdown nor content list")
	}
	return &knowledgebiz.DocumentParseResult{
		Parser: "mineru", Format: documentFormat(filename, mimeType), Markdown: markdown, Blocks: blocks,
		Metadata: map[string]any{"content_list_version": map[bool]string{true: "v2", false: "legacy"}[contentV2]},
	}, nil
}

func convertMinerUContentV2(payload []byte) ([]knowledgebiz.DocumentBlock, error) {
	var pages parserentity.MinerUContentListV2
	if err := json.Unmarshal(payload, &pages); err != nil {
		return nil, fmt.Errorf("decode MinerU content_list_v2: %w", err)
	}
	blocks := []knowledgebiz.DocumentBlock{}
	for pageIndex, page := range pages {
		for order, item := range page {
			content := minerUV2Content(item.Content)
			if content == "" {
				continue
			}
			locator := map[string]any{"page": pageIndex + 1, "order": order}
			if len(item.BBox) > 0 {
				coordinate, err := parserentity.FromMinerUContent(pageIndex, 0, 0, item.BBox)
				if err != nil {
					return nil, fmt.Errorf("normalize MinerU page %d block %d: %w", pageIndex+1, order, err)
				}
				locator["coordinate"] = coordinate.Locator()
			}
			blocks = append(blocks, knowledgebiz.DocumentBlock{
				Kind: minerUBlockKind(item.Type, item.SubType), Content: content, Locator: locator,
				Metadata: map[string]any{"type": item.Type, "sub_type": item.SubType, "anchor": item.Anchor},
			})
		}
	}
	return blocks, nil
}

func convertMinerUContentList(payload []byte) ([]knowledgebiz.DocumentBlock, error) {
	var items []parserentity.MinerUContentListBlock
	if err := json.Unmarshal(payload, &items); err != nil {
		return nil, fmt.Errorf("decode MinerU content_list: %w", err)
	}
	blocks := make([]knowledgebiz.DocumentBlock, 0, len(items))
	for order, item := range items {
		content := strings.TrimSpace(item.Text)
		if content == "" {
			if item.TableBody != "" {
				content = strings.TrimSpace(item.TableBody)
			} else if item.ImagePath != "" {
				content = strings.TrimSpace(strings.Join(item.ImageCaption, "\n"))
			}
		}
		if content == "" {
			continue
		}
		locator := map[string]any{"page": item.PageIndex + 1, "order": order}
		if len(item.BBox) > 0 {
			coordinate, err := parserentity.FromMinerUContent(item.PageIndex, 0, 0, item.BBox)
			if err != nil {
				return nil, fmt.Errorf("normalize MinerU item %d: %w", order, err)
			}
			locator["coordinate"] = coordinate.Locator()
		}
		blocks = append(blocks, knowledgebiz.DocumentBlock{
			Kind: minerUBlockKind(item.Type, item.SubType), Content: content, Locator: locator,
			Metadata: map[string]any{"type": item.Type, "sub_type": item.SubType, "text_level": item.TextLevel},
		})
	}
	return blocks, nil
}

func minerUV2Content(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return strings.TrimSpace(text)
	}
	var value any
	if json.Unmarshal(raw, &value) != nil {
		return ""
	}
	parts := []string{}
	collectMinerUText(value, &parts)
	return strings.TrimSpace(strings.Join(parts, "\n"))
}

func collectMinerUText(value any, parts *[]string) {
	switch typed := value.(type) {
	case string:
		if text := strings.TrimSpace(typed); text != "" {
			*parts = append(*parts, text)
		}
	case []any:
		for _, child := range typed {
			collectMinerUText(child, parts)
		}
	case map[string]any:
		priority := []string{"text", "content", "latex", "html", "code", "caption"}
		for _, key := range priority {
			if child, exists := typed[key]; exists {
				collectMinerUText(child, parts)
			}
		}
	}
}

func minerUJSON(ctx context.Context, processor parserentity.ResolvedCapability, method, path string, requestValue, responseValue any) error {
	var body io.Reader
	if requestValue != nil {
		payload, err := json.Marshal(requestValue)
		if err != nil {
			return err
		}
		body = bytes.NewReader(payload)
	}
	allowPrivate := security.DefaultAllowPrivateOutbound()
	targetURL := strings.TrimRight(processor.Endpoint, "/") + path
	if err := security.ValidateOutboundURL(ctx, targetURL, allowPrivate); err != nil {
		return fmt.Errorf("validate MinerU endpoint URL: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, method, targetURL, body)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/json")
	if requestValue != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	request.Header.Set("Authorization", "Bearer "+parserString(processor.Credential["api_token"]))
	response, err := minerUHTTPClient(allowPrivate).Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	payload, err := readBoundedProcessorBody(response, maxKnowledgeProcessorResponseBytes)
	if err != nil {
		return err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("MinerU returned status %d: %s", response.StatusCode, boundedProcessorMessage(payload))
	}
	if err := json.Unmarshal(payload, responseValue); err != nil {
		return fmt.Errorf("decode MinerU response: %w", err)
	}
	return nil
}

func downloadProcessorFile(ctx context.Context, rawURL string, limit int64) ([]byte, error) {
	allowPrivate := security.DefaultAllowPrivateOutbound()
	if err := security.ValidateOutboundURL(ctx, rawURL, allowPrivate); err != nil {
		return nil, fmt.Errorf("validate processor download URL: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	response, err := minerUHTTPClient(allowPrivate).Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("download processor result returned status %d", response.StatusCode)
	}
	return readBoundedProcessorBody(response, limit)
}

func readBoundedProcessorBody(response *http.Response, limit int64) ([]byte, error) {
	payload, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(payload)) > limit {
		return nil, fmt.Errorf("processor response exceeds %d bytes", limit)
	}
	return payload, nil
}

func readMinerUZipFile(file *zip.File) ([]byte, error) {
	reader, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	payload, err := io.ReadAll(io.LimitReader(reader, maxMinerUArchiveFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(payload) > maxMinerUArchiveFileBytes {
		return nil, fmt.Errorf("MinerU ZIP file %q is too large", file.Name)
	}
	return payload, nil
}

func isZIP(payload []byte) bool {
	return len(payload) >= 4 && bytes.Equal(payload[:4], []byte{'P', 'K', 3, 4})
}

func safeProcessorFilename(filename string) string {
	name := filepath.Base(strings.TrimSpace(filename))
	if name == "" || name == "." {
		return "document.bin"
	}
	return name
}

func minerUMetadata(processor parserentity.ResolvedCapability, mode string) map[string]any {
	return map[string]any{
		"transport": "http", "endpoint_mode": mode,
		"integration_id": processor.IntegrationID, "capability_id": processor.CapabilityID,
		"model": processor.ExternalID,
	}
}

func minerUHTTPClient(allowPrivate bool) *http.Client {
	return security.NewOutboundHTTPClientWithOptions(security.OutboundOptions{
		AllowPrivate: allowPrivate,
		Timeout:      minerUPollTimeout,
	})
}

func minerUBlockKind(blockType, subType string) string {
	value := strings.ToLower(strings.TrimSpace(blockType + " " + subType))
	switch {
	case strings.Contains(value, "table"):
		return "table"
	case strings.Contains(value, "equation"), strings.Contains(value, "formula"):
		return "formula"
	case strings.Contains(value, "image"), strings.Contains(value, "figure"):
		return "image"
	case strings.Contains(value, "title"), strings.Contains(value, "heading"):
		return "heading"
	case strings.Contains(value, "code"):
		return "code"
	default:
		return "text"
	}
}
