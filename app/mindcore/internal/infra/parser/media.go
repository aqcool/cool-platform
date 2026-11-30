package parser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	integrationbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/integration"
	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	parserentity "github.com/aqcool/cool-platform/app/mindcore/internal/infra/parser/entity"
	"github.com/aqcool/cool-platform/pkg/security"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	oteltrace "go.opentelemetry.io/otel/trace"
)

const (
	maxMediaProtocolResponseBytes = 16 << 20
)

type MediaASROptions struct {
	Language    string
	Diarization bool
	DurationMS  int64
}

type MediaInferenceResult struct {
	Language   string
	DurationMS int64
	Segments   []knowledgebiz.MediaSegment
	Metadata   map[string]any
	Warnings   []string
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

type MediaClient struct {
	processors CapabilityResolver
	usage      mediaUsageRecorder
	httpClient *http.Client
	log        *slog.Logger
}

type mediaUsageRecorder interface {
	RecordIntegrationUsage(context.Context, integrationbiz.IntegrationUsageRecord) error
}

func NewMediaClient(processors CapabilityResolver, dependencies ...any) *MediaClient {
	client := &MediaClient{
		processors: processors,
		httpClient: security.NewOutboundHTTPClientWithOptions(security.OutboundOptions{
			AllowPrivate: security.DefaultAllowPrivateOutbound(),
			Timeout:      120 * time.Second,
		}),
		log: slog.Default(),
	}
	for _, dependency := range dependencies {
		switch value := dependency.(type) {
		case mediaUsageRecorder:
			client.usage = value
		case *slog.Logger:
			if value != nil {
				client.log = value.With("module", "infra/parser/media")
			}
		}
	}
	return client
}

func (c *MediaClient) TranscribeFile(ctx context.Context, tenantID int64, binding, path string, options MediaASROptions) (result MediaInferenceResult, err error) {
	processor, err := c.resolveProcessor(ctx, tenantID, binding, parserentity.PurposeTranscribe)
	if err != nil {
		return MediaInferenceResult{}, err
	}
	ctx, span := startMediaIntegrationSpan(ctx, processor.IntegrationID, processor.CapabilityID, "asr")
	defer func() { finishMediaIntegrationSpan(span, err) }()
	started := time.Now()
	defer func() {
		c.recordMediaUsage(ctx, tenantID, processor.IntegrationID, processor.CapabilityID, "asr", started, err, mediaUsageMetrics{AudioDurationMS: options.DurationMS})
	}()
	fields := map[string]string{
		"model": processor.ExternalID, "language": strings.TrimSpace(options.Language),
		"diarization": strconv.FormatBool(options.Diarization), "response_format": "mindcore_verbose_json",
	}
	body, err := c.postMultipart(ctx, processor.Endpoint, parserString(processor.Credential["token"]), processor.Timeout, "/v1/audio/transcriptions", fields, path)
	if err != nil {
		return MediaInferenceResult{}, err
	}
	var response struct {
		Language   string         `json:"language"`
		DurationMS int64          `json:"duration_ms"`
		Metadata   map[string]any `json:"metadata"`
		Warnings   []string       `json:"warnings"`
		Segments   []struct {
			ID         string   `json:"id"`
			StartMS    int64    `json:"start_ms"`
			EndMS      int64    `json:"end_ms"`
			Text       string   `json:"text"`
			SpeakerID  string   `json:"speaker_id"`
			Confidence *float64 `json:"confidence"`
		} `json:"segments"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return MediaInferenceResult{}, fmt.Errorf("decode ASR response: %w", err)
	}
	duration := options.DurationMS
	if duration <= 0 {
		duration = response.DurationMS
	}
	result = MediaInferenceResult{Language: strings.TrimSpace(response.Language), DurationMS: response.DurationMS, Metadata: response.Metadata, Warnings: response.Warnings}
	speakers := map[string]string{}
	for index, item := range response.Segments {
		text := strings.TrimSpace(item.Text)
		if text == "" {
			continue
		}
		segment := knowledgebiz.MediaSegment{
			ID: strings.TrimSpace(item.ID), Kind: knowledgebiz.MediaSegmentTranscript,
			StartMS: item.StartMS, EndMS: item.EndMS, Content: text,
			SpeakerID: anonymousSpeakerID(item.SpeakerID, speakers), Language: result.Language, Confidence: item.Confidence,
		}
		if segment.ID == "" {
			segment.ID = fmt.Sprintf("speech-%d", index)
		}
		if err := validateProtocolSegment(segment, duration); err != nil {
			return MediaInferenceResult{}, fmt.Errorf("invalid ASR segment %q: %w", segment.ID, err)
		}
		result.Segments = append(result.Segments, segment)
	}
	return result, nil
}

func (c *MediaClient) DetectAudioEventsFile(ctx context.Context, tenantID int64, binding, path string, durationMS int64) (result MediaInferenceResult, err error) {
	processor, err := c.resolveProcessor(ctx, tenantID, binding, parserentity.PurposeAudioEvent)
	if err != nil {
		return MediaInferenceResult{}, err
	}
	ctx, span := startMediaIntegrationSpan(ctx, processor.IntegrationID, processor.CapabilityID, "audio_event")
	defer func() { finishMediaIntegrationSpan(span, err) }()
	started := time.Now()
	defer func() {
		c.recordMediaUsage(ctx, tenantID, processor.IntegrationID, processor.CapabilityID, "audio_event", started, err, mediaUsageMetrics{AudioDurationMS: durationMS})
	}()
	body, err := c.postMultipart(ctx, processor.Endpoint, parserString(processor.Credential["token"]), processor.Timeout, "/v1/audio/events", map[string]string{"model": processor.ExternalID}, path)
	if err != nil {
		return MediaInferenceResult{}, err
	}
	var response struct {
		DurationMS int64 `json:"duration_ms"`
		Events     []struct {
			ID          string   `json:"id"`
			StartMS     int64    `json:"start_ms"`
			EndMS       int64    `json:"end_ms"`
			Label       string   `json:"label"`
			Description string   `json:"description"`
			Confidence  *float64 `json:"confidence"`
		} `json:"events"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return MediaInferenceResult{}, fmt.Errorf("decode audio event response: %w", err)
	}
	if durationMS <= 0 {
		durationMS = response.DurationMS
	}
	result = MediaInferenceResult{DurationMS: response.DurationMS}
	for index, item := range response.Events {
		label := strings.TrimSpace(item.Label)
		content := strings.TrimSpace(item.Description)
		if content == "" {
			content = label
		}
		if label == "" || content == "" {
			continue
		}
		segment := knowledgebiz.MediaSegment{
			ID: strings.TrimSpace(item.ID), Kind: knowledgebiz.MediaSegmentAudioEvent,
			StartMS: item.StartMS, EndMS: item.EndMS, Content: content, Confidence: item.Confidence,
			Metadata: map[string]any{"label": label},
		}
		if segment.ID == "" {
			segment.ID = fmt.Sprintf("event-%d", index)
		}
		if err := validateProtocolSegment(segment, durationMS); err != nil {
			return MediaInferenceResult{}, fmt.Errorf("invalid audio event %q: %w", segment.ID, err)
		}
		result.Segments = append(result.Segments, segment)
	}
	return result, nil
}

type mediaUsageMetrics struct {
	AudioDurationMS int64
	CharacterCount  int64
	ImageCount      int64
	VideoCount      int64
}

func (c *MediaClient) recordMediaUsage(ctx context.Context, tenantID, integrationID, capabilityID int64, stage string, started time.Time, callErr error, metrics mediaUsageMetrics) {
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

func (c *MediaClient) resolveProcessor(ctx context.Context, tenantID int64, binding string, purpose parserentity.ParsePurpose) (parserentity.ResolvedCapability, error) {
	if c == nil || c.processors == nil {
		return parserentity.ResolvedCapability{}, fmt.Errorf("knowledge media processor is not configured")
	}
	capabilityType, err := capabilityTypeForPurpose(purpose)
	if err != nil {
		return parserentity.ResolvedCapability{}, err
	}
	processor, err := c.processors.ResolveCapability(ctx, tenantID, binding, capabilityType)
	if err != nil {
		return parserentity.ResolvedCapability{}, err
	}
	if processor.AdapterKey != AdapterMediaProcessor {
		return parserentity.ResolvedCapability{}, fmt.Errorf("%s capability uses unsupported media adapter %q", capabilityType, processor.AdapterKey)
	}
	return processor, nil
}

func (c *MediaClient) postMultipart(ctx context.Context, endpoint, token string, timeout time.Duration, route string, fields map[string]string, filePath string) ([]byte, error) {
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

func validateProtocolSegment(segment knowledgebiz.MediaSegment, durationMS int64) error {
	if durationMS <= 0 {
		return fmt.Errorf("input duration must be positive")
	}
	result := &knowledgebiz.MediaParseResult{
		Parser: "media-processor", Format: "segment", Media: knowledgebiz.MediaInfo{DurationMS: durationMS, HasAudio: true},
		Segments: []knowledgebiz.MediaSegment{segment},
	}
	return result.Validate()
}

func anonymousSpeakerID(raw string, identities map[string]string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if current, exists := identities[raw]; exists {
		return current
	}
	value := fmt.Sprintf("speaker_%d", len(identities))
	identities[raw] = value
	return value
}
