package knowledge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	integrationbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/integration"
	"github.com/aqcool/cool-platform/pkg/security"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	oteltrace "go.opentelemetry.io/otel/trace"
)

const (
	MediaProcessorAdapter         = "media_processor"
	maxMediaProtocolResponseBytes = 16 << 20
)

type MediaEmbedding struct {
	Vector       []float64
	CapabilityID int64
	Model        string
}

type mediaProtocolError struct {
	StatusCode int
	Code       string
	Message    string
	Retryable  bool
}

func (e *mediaProtocolError) Error() string {
	if e == nil {
		return "media processor error"
	}
	if e.Code == "" {
		return fmt.Sprintf("media processor returned status %d", e.StatusCode)
	}
	return fmt.Sprintf("media processor returned error %s", e.Code)
}

type MediaEmbeddingClient struct {
	models     ModelResolver
	usage      UsageRecorder
	httpClient *http.Client
	log        *slog.Logger
}

type UsageRecorder interface {
	RecordIntegrationUsage(context.Context, integrationbiz.IntegrationUsageRecord) error
}

func NewMediaEmbeddingClient(models ModelResolver, dependencies ...any) *MediaEmbeddingClient {
	client := &MediaEmbeddingClient{
		models: models,
		// 使用带 SSRF 拨号校验的出站客户端访问租户配置的媒体向量 Endpoint，避免被指向回环/元数据/平台内部服务。
		httpClient: security.NewOutboundHTTPClientWithOptions(security.OutboundOptions{
			AllowPrivate: security.DefaultAllowPrivateOutbound(),
			Timeout:      120 * time.Second,
		}),
		log: slog.Default(),
	}
	for _, dependency := range dependencies {
		switch value := dependency.(type) {
		case UsageRecorder:
			client.usage = value
		case *slog.Logger:
			if value != nil {
				client.log = value.With("module", "data/knowledge-media-client")
			}
		}
	}
	return client
}

func (c *MediaEmbeddingClient) EmbedText(ctx context.Context, tenantID int64, binding, input string) (MediaEmbedding, error) {
	return c.embed(ctx, tenantID, binding, "text", strings.TrimSpace(input), "")
}

func (c *MediaEmbeddingClient) EmbedKnowledgeText(ctx context.Context, tenantID, knowledgeID int64, input string) (MediaEmbedding, error) {
	if c == nil || c.models == nil {
		return MediaEmbedding{}, nil
	}
	model, err := c.models.ResolveKnowledgeBinding(ctx, tenantID, knowledgeID, "multimodal_embedding", "embedding")
	if err != nil {
		if strings.Contains(err.Error(), "has no multimodal_embedding model binding") {
			return MediaEmbedding{}, nil
		}
		return MediaEmbedding{}, err
	}
	return c.embedResolved(ctx, tenantID, model, "text", strings.TrimSpace(input), "")
}

func (c *MediaEmbeddingClient) EmbedFile(ctx context.Context, tenantID int64, binding, modality, path string) (MediaEmbedding, error) {
	return c.embed(ctx, tenantID, binding, strings.ToLower(strings.TrimSpace(modality)), "", path)
}

func (c *MediaEmbeddingClient) EmbedFileRange(ctx context.Context, tenantID int64, binding, modality, path string, startMS, endMS int64) (MediaEmbedding, error) {
	if startMS < 0 || endMS <= startMS {
		return MediaEmbedding{}, fmt.Errorf("media embedding range is invalid")
	}
	if c == nil || c.models == nil {
		return MediaEmbedding{}, fmt.Errorf("knowledge media embedding client is not configured")
	}
	model, err := c.models.ResolveModelReference(ctx, tenantID, binding, "embedding")
	if err != nil {
		return MediaEmbedding{}, err
	}
	return c.embedResolvedRange(ctx, tenantID, model, strings.ToLower(strings.TrimSpace(modality)), "", path, startMS, endMS)
}

func (c *MediaEmbeddingClient) embed(ctx context.Context, tenantID int64, binding, modality, input, path string) (MediaEmbedding, error) {
	if c == nil || c.models == nil {
		return MediaEmbedding{}, fmt.Errorf("knowledge media embedding client is not configured")
	}
	if modality != "text" && modality != "audio" && modality != "image" && modality != "video" {
		return MediaEmbedding{}, fmt.Errorf("unsupported media embedding modality %q", modality)
	}
	if modality == "text" && input == "" {
		return MediaEmbedding{}, fmt.Errorf("media embedding text is empty")
	}
	model, err := c.models.ResolveModelReference(ctx, tenantID, binding, "embedding")
	if err != nil {
		return MediaEmbedding{}, err
	}
	return c.embedResolved(ctx, tenantID, model, modality, input, path)
}

func (c *MediaEmbeddingClient) embedResolved(ctx context.Context, tenantID int64, model ResolvedModel, modality, input, path string) (MediaEmbedding, error) {
	return c.embedResolvedRange(ctx, tenantID, model, modality, input, path, -1, -1)
}

func (c *MediaEmbeddingClient) embedResolvedRange(ctx context.Context, tenantID int64, model ResolvedModel, modality, input, path string, startMS, endMS int64) (result MediaEmbedding, err error) {
	if model.AdapterKey != MediaProcessorAdapter {
		return MediaEmbedding{}, fmt.Errorf("embedding capability uses unsupported media adapter %q", model.AdapterKey)
	}
	ctx, span := startMediaIntegrationSpan(ctx, model.IntegrationID, model.CapabilityID, "multimodal_embedding")
	defer func() { finishMediaIntegrationSpan(span, err) }()
	metrics := mediaUsageMetrics{CharacterCount: int64(utf8.RuneCountInString(input))}
	switch modality {
	case "audio":
		if startMS >= 0 && endMS > startMS {
			metrics.AudioDurationMS = endMS - startMS
		}
	case "image":
		metrics.ImageCount = 1
	case "video":
		metrics.VideoCount = 1
	}
	started := time.Now()
	defer func() {
		c.recordMediaUsage(ctx, tenantID, model.IntegrationID, model.CapabilityID, "multimodal_embedding", started, err, metrics)
	}()
	fields := map[string]string{"model": model.Model, "modality": modality}
	if input != "" {
		fields["input"] = input
	}
	if startMS >= 0 && endMS > startMS {
		fields["start_ms"] = strconv.FormatInt(startMS, 10)
		fields["end_ms"] = strconv.FormatInt(endMS, 10)
	}
	body, err := c.postMultipart(ctx, model.Endpoint, model.APIKey, model.Timeout, "/v1/media/embeddings", fields, path)
	if err != nil {
		return MediaEmbedding{}, err
	}
	var response struct {
		Model string `json:"model"`
		Data  []struct {
			Index     int       `json:"index"`
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return MediaEmbedding{}, fmt.Errorf("decode media embedding response: %w", err)
	}
	if len(response.Data) == 0 || len(response.Data[0].Embedding) == 0 {
		return MediaEmbedding{}, fmt.Errorf("media embedding response contains no vector")
	}
	for _, value := range response.Data[0].Embedding {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return MediaEmbedding{}, fmt.Errorf("media embedding response contains a non-finite value")
		}
	}
	return MediaEmbedding{Vector: response.Data[0].Embedding, CapabilityID: model.CapabilityID, Model: response.Model}, nil
}

type mediaUsageMetrics struct {
	AudioDurationMS int64
	CharacterCount  int64
	ImageCount      int64
	VideoCount      int64
}

func (c *MediaEmbeddingClient) recordMediaUsage(ctx context.Context, tenantID, integrationID, capabilityID int64, stage string, started time.Time, callErr error, metrics mediaUsageMetrics) {
	if c == nil {
		return
	}
	durationMS := time.Since(started).Milliseconds()
	status := integrationbiz.UsageStatusSucceeded
	errorCode := ""
	if callErr != nil {
		status = integrationbiz.UsageStatusFailed
		errorCode = mediaUsageErrorCode(callErr)
	}
	if c.log != nil {
		c.log.Info("media integration call", "tenant_id", tenantID, "integration_id", integrationID, "capability_id", capabilityID, "stage", stage, "status", status, "duration_ms", durationMS, "error_code", errorCode)
	}
	if c.usage == nil || integrationID <= 0 || capabilityID <= 0 {
		return
	}
	spanContext := oteltrace.SpanFromContext(ctx).SpanContext()
	record := integrationbiz.IntegrationUsageRecord{
		TenantID: tenantID, IntegrationID: integrationID, CapabilityID: capabilityID,
		SourceType: "knowledge_media", Status: status, UsageSource: integrationbiz.UsageSourceEstimated,
		DurationMS: durationMS, ErrorCode: errorCode,
		AudioDurationMS: metrics.AudioDurationMS, CharacterCount: metrics.CharacterCount,
		ImageCount: metrics.ImageCount, VideoCount: metrics.VideoCount,
		Metadata: map[string]any{"stage": stage},
	}
	if spanContext.IsValid() {
		record.TraceID = spanContext.TraceID().String()
		record.SpanID = spanContext.SpanID().String()
	}
	recordCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if err := c.usage.RecordIntegrationUsage(recordCtx, record); err != nil && c.log != nil {
		c.log.Warn("record media integration usage", "stage", stage, "integration_id", integrationID, "capability_id", capabilityID, "err", err)
	}
}

func startMediaIntegrationSpan(ctx context.Context, integrationID, capabilityID int64, stage string) (context.Context, oteltrace.Span) {
	return otel.Tracer("mindcore/knowledge-media").Start(ctx, "mindcore.knowledge.media."+stage, oteltrace.WithAttributes(
		attribute.Int64("mindcore.integration_id", integrationID),
		attribute.Int64("mindcore.capability_id", capabilityID),
		attribute.String("mindcore.media.stage", stage),
	))
}

func finishMediaIntegrationSpan(span oteltrace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, mediaUsageErrorCode(err))
	}
	span.End()
}

func mediaUsageErrorCode(err error) string {
	if err == nil {
		return ""
	}
	var protocolErr *mediaProtocolError
	if errors.As(err, &protocolErr) && strings.TrimSpace(protocolErr.Code) != "" {
		return protocolErr.Code
	}
	if errors.Is(err, context.Canceled) {
		return "canceled"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "deadline_exceeded"
	}
	return "media_processor_error"
}

func (c *MediaEmbeddingClient) postMultipart(ctx context.Context, endpoint, token string, timeout time.Duration, route string, fields map[string]string, filePath string) ([]byte, error) {
	if strings.TrimSpace(endpoint) == "" {
		return nil, fmt.Errorf("media processor endpoint is required")
	}
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	reader, writer := io.Pipe()
	multipartWriter := multipart.NewWriter(writer)
	writeDone := make(chan error, 1)
	go func() {
		writeErr := writeMediaMultipart(multipartWriter, fields, filePath)
		if closeErr := multipartWriter.Close(); writeErr == nil {
			writeErr = closeErr
		}
		_ = writer.CloseWithError(writeErr)
		writeDone <- writeErr
	}()
	request, err := http.NewRequestWithContext(requestCtx, http.MethodPost, strings.TrimRight(endpoint, "/")+route, reader)
	if err != nil {
		_ = reader.CloseWithError(err)
		<-writeDone
		return nil, err
	}
	request.Header.Set("Content-Type", multipartWriter.FormDataContentType())
	if token = strings.TrimSpace(token); token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		_ = reader.CloseWithError(err)
		<-writeDone
		return nil, fmt.Errorf("call media processor: %w", err)
	}
	writeErr := <-writeDone
	if writeErr != nil {
		response.Body.Close()
		return nil, writeErr
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxMediaProtocolResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read media processor response: %w", err)
	}
	if len(body) > maxMediaProtocolResponseBytes {
		return nil, fmt.Errorf("media processor response exceeds %d bytes", maxMediaProtocolResponseBytes)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, decodeMediaProtocolError(response.StatusCode, body)
	}
	return body, nil
}

func writeMediaMultipart(writer *multipart.Writer, fields map[string]string, filePath string) error {
	for key, value := range fields {
		if value == "" {
			continue
		}
		if err := writer.WriteField(key, value); err != nil {
			return err
		}
	}
	if strings.TrimSpace(filePath) == "" {
		return nil
	}
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("open media input: %w", err)
	}
	defer file.Close()
	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return err
	}
	if _, err := io.Copy(part, file); err != nil {
		return fmt.Errorf("stream media input: %w", err)
	}
	return nil
}

func decodeMediaProtocolError(statusCode int, body []byte) error {
	result := &mediaProtocolError{StatusCode: statusCode, Code: "http_error", Retryable: statusCode == http.StatusTooManyRequests || statusCode >= 500}
	var envelope struct {
		Error struct {
			Code      string `json:"code"`
			Message   string `json:"message"`
			Retryable bool   `json:"retryable"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &envelope) == nil {
		if value := strings.TrimSpace(envelope.Error.Code); value != "" {
			result.Code = value
		}
		result.Message = strings.TrimSpace(envelope.Error.Message)
		result.Retryable = envelope.Error.Retryable
	}
	return result
}
