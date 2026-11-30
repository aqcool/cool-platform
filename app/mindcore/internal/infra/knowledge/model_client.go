package knowledge

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	integrationbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/integration"
	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"github.com/aqcool/cool-platform/pkg/security"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	oteltrace "go.opentelemetry.io/otel/trace"
)

const OpenAICompatibleAdapter = "openai_compatible"

const maxKnowledgeVisionImageBytes = 16 << 20

type ResolvedModel struct {
	IntegrationID int64
	CapabilityID  int64
	Endpoint      string
	APIKey        string
	Model         string
	Timeout       time.Duration
	AdapterKey    string
}

type ModelResolver interface {
	ResolveKnowledgeBinding(context.Context, int64, int64, string, string) (ResolvedModel, error)
	ResolveModelReference(context.Context, int64, string, string) (ResolvedModel, error)
}

type ModelClient struct {
	resolver   ModelResolver
	usage      UsageRecorder
	httpClient *http.Client
	log        *slog.Logger
}

type GraphExtraction struct {
	Entities  []GraphEntity
	Relations []GraphRelation
}

type knowledgeGraphEntityType struct {
	Key        string
	Name       string
	Properties []knowledgeGraphProperty
}

type knowledgeGraphRelationType struct {
	Key, Name         string
	SourceEntityTypes map[string]struct{}
	TargetEntityTypes map[string]struct{}
	Directed          bool
	PriorWeight       float64
	Properties        []knowledgeGraphProperty
}

type knowledgeGraphProperty struct {
	Key        string
	Type       int
	Required   bool
	Multiple   bool
	EnumValues map[string]struct{}
}

type knowledgeGraphSchema struct {
	Enabled       bool
	EntityTypes   map[string]knowledgeGraphEntityType
	RelationTypes map[string]knowledgeGraphRelationType
	Instructions  string
	Examples      []map[string]any
	PromptConfig  map[string]any
}

func NewModelClient(resolver ModelResolver, dependencies ...any) *ModelClient {
	client := &ModelClient{
		resolver: resolver,
		// 使用带 SSRF 拨号校验的出站客户端访问租户配置的模型 Endpoint，避免被指向回环/元数据/平台内部服务。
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
				client.log = value.With("module", "data/knowledge-model-client")
			}
		}
	}
	return client
}

func (c *ModelClient) startModelCall(
	ctx context.Context,
	tenantID int64,
	model ResolvedModel,
	stage string,
	metrics mediaUsageMetrics,
) (context.Context, func(error)) {
	ctx, span := otel.Tracer("mindcore/knowledge-model").Start(ctx, "mindcore.knowledge.model."+stage, oteltrace.WithAttributes(
		attribute.Int64("mindcore.integration_id", model.IntegrationID),
		attribute.Int64("mindcore.capability_id", model.CapabilityID),
		attribute.String("mindcore.knowledge_model.stage", stage),
	))
	started := time.Now()
	return ctx, func(callErr error) {
		if callErr != nil {
			span.RecordError(callErr)
			span.SetStatus(codes.Error, knowledgeModelUsageErrorCode(callErr))
		}
		span.End()
		c.recordModelUsage(ctx, tenantID, model.IntegrationID, model.CapabilityID, stage, started, callErr, metrics)
	}
}

func (c *ModelClient) recordModelUsage(
	ctx context.Context,
	tenantID, integrationID, capabilityID int64,
	stage string,
	started time.Time,
	callErr error,
	metrics mediaUsageMetrics,
) {
	if c == nil {
		return
	}
	durationMS := time.Since(started).Milliseconds()
	status := integrationbiz.UsageStatusSucceeded
	errorCode := ""
	if callErr != nil {
		status = integrationbiz.UsageStatusFailed
		errorCode = knowledgeModelUsageErrorCode(callErr)
	}
	if c.log != nil {
		c.log.Info("knowledge model call", "tenant_id", tenantID, "integration_id", integrationID, "capability_id", capabilityID, "stage", stage, "status", status, "duration_ms", durationMS, "error_code", errorCode)
	}
	if c.usage == nil || integrationID <= 0 || capabilityID <= 0 {
		return
	}
	spanContext := oteltrace.SpanFromContext(ctx).SpanContext()
	record := integrationbiz.IntegrationUsageRecord{
		TenantID: tenantID, IntegrationID: integrationID, CapabilityID: capabilityID,
		SourceType: "knowledge_model", Status: status, UsageSource: integrationbiz.UsageSourceEstimated,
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
		c.log.Warn("record knowledge model usage", "stage", stage, "integration_id", integrationID, "capability_id", capabilityID, "err", err)
	}
}

func knowledgeModelUsageErrorCode(err error) string {
	if errors.Is(err, context.Canceled) {
		return "canceled"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "deadline_exceeded"
	}
	return "knowledge_model_error"
}

func (c *ModelClient) Embed(ctx context.Context, tenantID, knowledgeID int64, input string) (result Embedding, err error) {
	if c == nil || c.resolver == nil {
		return Embedding{}, knowledgebiz.ErrKnowledgeRetrievalUnavailable
	}
	model, err := c.resolver.ResolveKnowledgeBinding(ctx, tenantID, knowledgeID, "embedding", "embedding")
	if err != nil {
		return Embedding{}, err
	}
	ctx, finish := c.startModelCall(ctx, tenantID, model, "embedding", mediaUsageMetrics{CharacterCount: int64(utf8.RuneCountInString(input))})
	defer func() { finish(err) }()
	payload, err := json.Marshal(map[string]any{
		"model": model.Model, "input": input, "encoding_format": "float",
	})
	if err != nil {
		return Embedding{}, err
	}
	body, err := c.postModelJSON(ctx, model, "/embeddings", payload)
	if err != nil {
		return Embedding{}, err
	}
	var response struct {
		Data []struct {
			Embedding []float64 `json:"embedding"`
			Index     int       `json:"index"`
		} `json:"data"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return Embedding{}, fmt.Errorf("decode embedding response: %w", err)
	}
	if response.Error != nil && strings.TrimSpace(response.Error.Message) != "" {
		return Embedding{}, fmt.Errorf("embedding API: %s", response.Error.Message)
	}
	if len(response.Data) == 0 || len(response.Data[0].Embedding) == 0 {
		return Embedding{}, fmt.Errorf("embedding API returned no vector")
	}
	return Embedding{Vector: response.Data[0].Embedding, CapabilityID: model.CapabilityID}, nil
}

func (c *ModelClient) Rerank(
	ctx context.Context,
	tenantID int64,
	query string,
	chunks []*external.RetrievedChunk,
	modelRef string,
) (result []*external.RetrievedChunk, err error) {
	if c == nil || c.resolver == nil {
		return nil, knowledgebiz.ErrKnowledgeRetrievalUnavailable
	}
	if len(chunks) == 0 {
		return []*external.RetrievedChunk{}, nil
	}
	model, err := c.resolver.ResolveModelReference(ctx, tenantID, modelRef, "rerank")
	if err != nil {
		return nil, err
	}
	documents := make([]string, len(chunks))
	characterCount := utf8.RuneCountInString(query)
	for index, chunk := range chunks {
		if chunk != nil {
			documents[index] = chunk.Content
			characterCount += utf8.RuneCountInString(chunk.Content)
		}
	}
	ctx, finish := c.startModelCall(ctx, tenantID, model, "rerank", mediaUsageMetrics{CharacterCount: int64(characterCount)})
	defer func() { finish(err) }()
	payload, err := json.Marshal(map[string]any{"model": model.Model, "query": query, "documents": documents})
	if err != nil {
		return nil, err
	}
	body, err := c.postModelJSON(ctx, model, "/rerank", payload)
	if err != nil {
		return nil, err
	}
	var response struct {
		Results []struct {
			Index          int     `json:"index"`
			RelevanceScore float64 `json:"relevance_score"`
		} `json:"results"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("decode rerank response: %w", err)
	}
	if response.Error != nil && strings.TrimSpace(response.Error.Message) != "" {
		return nil, fmt.Errorf("rerank API: %s", response.Error.Message)
	}
	seen := map[int]struct{}{}
	result = make([]*external.RetrievedChunk, 0, len(response.Results))
	for _, item := range response.Results {
		if item.Index < 0 || item.Index >= len(chunks) || chunks[item.Index] == nil {
			continue
		}
		if _, exists := seen[item.Index]; exists {
			continue
		}
		seen[item.Index] = struct{}{}
		clone := *chunks[item.Index]
		clone.Score = item.RelevanceScore
		result = append(result, &clone)
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("rerank API returned no valid results")
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Score == result[j].Score {
			return result[i].ID < result[j].ID
		}
		return result[i].Score > result[j].Score
	})
	return result, nil
}

func (c *ModelClient) CaptionImage(ctx context.Context, tenantID int64, binding, path, mediaType string) (result string, err error) {
	if c == nil || c.resolver == nil {
		return "", fmt.Errorf("knowledge vision model is not configured")
	}
	model, err := c.resolver.ResolveModelReference(ctx, tenantID, binding, "chat")
	if err != nil {
		return "", err
	}
	ctx, finish := c.startModelCall(ctx, tenantID, model, "vision_caption", mediaUsageMetrics{ImageCount: 1})
	defer func() { finish(err) }()
	if model.AdapterKey != OpenAICompatibleAdapter {
		return "", fmt.Errorf("vision capability uses unsupported adapter %q", model.AdapterKey)
	}
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open keyframe: %w", err)
	}
	payload, readErr := io.ReadAll(io.LimitReader(file, maxKnowledgeVisionImageBytes+1))
	closeErr := file.Close()
	if readErr != nil {
		return "", fmt.Errorf("read keyframe: %w", readErr)
	}
	if closeErr != nil {
		return "", fmt.Errorf("close keyframe: %w", closeErr)
	}
	if len(payload) == 0 || len(payload) > maxKnowledgeVisionImageBytes {
		return "", fmt.Errorf("keyframe size must be between 1 and %d bytes", maxKnowledgeVisionImageBytes)
	}
	mediaType = strings.TrimSpace(mediaType)
	if mediaType == "" {
		mediaType = "image/jpeg"
	}
	requestPayload, err := json.Marshal(map[string]any{
		"model": model.Model,
		"messages": []map[string]any{{
			"role": "user",
			"content": []map[string]any{
				{"type": "text", "text": "请客观描述这个视频关键帧中可检索的主体、动作、界面、文字、图表和环境；不要推断画面外信息。"},
				{"type": "image_url", "image_url": map[string]string{"url": "data:" + mediaType + ";base64," + base64.StdEncoding.EncodeToString(payload)}},
			},
		}},
		"temperature": 0,
	})
	if err != nil {
		return "", err
	}
	body, err := c.postModelJSON(ctx, model, "/chat/completions", requestPayload)
	if err != nil {
		return "", err
	}
	var response struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("decode vision response: %w", err)
	}
	if response.Error != nil && strings.TrimSpace(response.Error.Message) != "" {
		return "", fmt.Errorf("vision API: %s", response.Error.Message)
	}
	if len(response.Choices) == 0 || strings.TrimSpace(response.Choices[0].Message.Content) == "" {
		return "", fmt.Errorf("vision API returned no caption")
	}
	return strings.TrimSpace(response.Choices[0].Message.Content), nil
}

func (c *ModelClient) VerifyKnowledgeImage(ctx context.Context, tenantID, knowledgeID int64, query, path, mediaType string) (result float64, err error) {
	if c == nil || c.resolver == nil {
		return 0, fmt.Errorf("knowledge vision model is not configured")
	}
	model, err := c.ResolveKnowledgeVision(ctx, tenantID, knowledgeID)
	if err != nil {
		return 0, err
	}
	return c.VerifyKnowledgeImageWithModel(ctx, tenantID, model, query, path, mediaType)
}

func (c *ModelClient) ResolveKnowledgeVision(ctx context.Context, tenantID, knowledgeID int64) (ResolvedModel, error) {
	if c == nil || c.resolver == nil {
		return ResolvedModel{}, fmt.Errorf("knowledge vision model is not configured")
	}
	return c.resolver.ResolveKnowledgeBinding(ctx, tenantID, knowledgeID, "vision", "chat")
}

func (c *ModelClient) VerifyKnowledgeImageWithModel(ctx context.Context, tenantID int64, model ResolvedModel, query, path, mediaType string) (result float64, err error) {
	ctx, finish := c.startModelCall(ctx, tenantID, model, "visual_verification", mediaUsageMetrics{ImageCount: 1, CharacterCount: int64(utf8.RuneCountInString(query))})
	defer func() { finish(err) }()
	if model.AdapterKey != OpenAICompatibleAdapter {
		return 0, fmt.Errorf("vision capability uses unsupported adapter %q", model.AdapterKey)
	}
	file, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("open visual input: %w", err)
	}
	payload, readErr := io.ReadAll(io.LimitReader(file, maxKnowledgeVisionImageBytes+1))
	closeErr := file.Close()
	if readErr != nil {
		return 0, fmt.Errorf("read visual input: %w", readErr)
	}
	if closeErr != nil {
		return 0, fmt.Errorf("close visual input: %w", closeErr)
	}
	if len(payload) == 0 || len(payload) > maxKnowledgeVisionImageBytes {
		return 0, fmt.Errorf("visual input size must be between 1 and %d bytes", maxKnowledgeVisionImageBytes)
	}
	if strings.TrimSpace(mediaType) == "" {
		mediaType = "image/jpeg"
	}
	requestPayload, err := json.Marshal(map[string]any{
		"model": model.Model,
		"messages": []map[string]any{{
			"role": "user",
			"content": []map[string]any{
				{"type": "text", "text": "判断这组按时间排列的视频场景帧对检索问题的直接相关度。只返回 0 到 1 的数字，不要解释。问题：" + strings.TrimSpace(query)},
				{"type": "image_url", "image_url": map[string]string{"url": "data:" + mediaType + ";base64," + base64.StdEncoding.EncodeToString(payload)}},
			},
		}},
		"temperature": 0,
	})
	if err != nil {
		return 0, err
	}
	body, err := c.postModelJSON(ctx, model, "/chat/completions", requestPayload)
	if err != nil {
		return 0, err
	}
	var response struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return 0, fmt.Errorf("decode visual verification response: %w", err)
	}
	if response.Error != nil && strings.TrimSpace(response.Error.Message) != "" {
		return 0, fmt.Errorf("vision API: %s", response.Error.Message)
	}
	if len(response.Choices) == 0 {
		return 0, fmt.Errorf("vision API returned no verification score")
	}
	raw := strings.TrimSpace(response.Choices[0].Message.Content)
	raw = strings.Trim(raw, "` \n\r\t")
	score, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(score) || math.IsInf(score, 0) || score < 0 || score > 1 {
		return 0, fmt.Errorf("vision API returned invalid verification score %q", raw)
	}
	return score, nil
}

// ExtractGraph asks the Knowledge graph_extract model for schema-constrained
// JSON and converts local model IDs into stable canonical graph keys.
func (c *ModelClient) ExtractGraph(
	ctx context.Context,
	tenantID, knowledgeID, chunkID int64,
	content string,
	graphConfig map[string]any,
	fingerprint string,
) (result GraphExtraction, err error) {
	if c == nil || c.resolver == nil {
		return GraphExtraction{}, knowledgebiz.ErrKnowledgeRetrievalUnavailable
	}
	if tenantID <= 0 || knowledgeID <= 0 || chunkID <= 0 || strings.TrimSpace(content) == "" || strings.TrimSpace(fingerprint) == "" {
		return GraphExtraction{}, fmt.Errorf("knowledge graph extraction requires scope, content and fingerprint")
	}
	schema, err := parseKnowledgeGraphSchema(graphConfig)
	if err != nil {
		return GraphExtraction{}, err
	}
	if !schema.Enabled {
		return GraphExtraction{}, nil
	}
	model, err := c.resolver.ResolveKnowledgeBinding(ctx, tenantID, knowledgeID, "graph_extract", "chat")
	if err != nil {
		return GraphExtraction{}, err
	}
	ctx, finish := c.startModelCall(ctx, tenantID, model, "graph_extract", mediaUsageMetrics{CharacterCount: int64(utf8.RuneCountInString(content))})
	defer func() { finish(err) }()
	prompt, err := buildKnowledgeGraphExtractionPrompt(schema)
	if err != nil {
		return GraphExtraction{}, err
	}
	payload, err := json.Marshal(map[string]any{
		"model": model.Model,
		"messages": []map[string]string{
			{"role": "system", "content": prompt},
			{"role": "user", "content": content},
		},
		"temperature":     0,
		"response_format": map[string]string{"type": "json_object"},
	})
	if err != nil {
		return GraphExtraction{}, err
	}
	body, err := c.postModelJSON(ctx, model, "/chat/completions", payload)
	if err != nil {
		return GraphExtraction{}, err
	}
	var response struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return GraphExtraction{}, fmt.Errorf("decode graph extraction response: %w", err)
	}
	if response.Error != nil && strings.TrimSpace(response.Error.Message) != "" {
		return GraphExtraction{}, fmt.Errorf("graph extraction API: %s", response.Error.Message)
	}
	if len(response.Choices) == 0 || strings.TrimSpace(response.Choices[0].Message.Content) == "" {
		return GraphExtraction{}, fmt.Errorf("graph extraction API returned no content")
	}
	return decodeKnowledgeGraphExtraction(
		[]byte(stripKnowledgeJSONFence(response.Choices[0].Message.Content)), schema, chunkID, fingerprint,
	)
}

func parseKnowledgeGraphSchema(raw map[string]any) (knowledgeGraphSchema, error) {
	schema := knowledgeGraphSchema{
		Enabled: boolFromKnowledgeValue(raw["enabled"]), EntityTypes: map[string]knowledgeGraphEntityType{},
		RelationTypes: map[string]knowledgeGraphRelationType{}, Instructions: strings.TrimSpace(knowledgeString(raw["instructions"])),
		PromptConfig: raw,
	}
	for index, entityRaw := range knowledgeMapValues(raw["entity_types"]) {
		key, name := strings.TrimSpace(knowledgeString(entityRaw["key"])), strings.TrimSpace(knowledgeString(entityRaw["name"]))
		if key == "" || name == "" {
			return schema, fmt.Errorf("knowledge graph entity schema %d requires key and name", index)
		}
		if _, exists := schema.EntityTypes[key]; exists {
			return schema, fmt.Errorf("knowledge graph entity schema key %q is duplicated", key)
		}
		properties, err := parseKnowledgeGraphProperties(entityRaw["properties"])
		if err != nil {
			return schema, fmt.Errorf("knowledge graph entity schema %q: %w", key, err)
		}
		schema.EntityTypes[key] = knowledgeGraphEntityType{Key: key, Name: name, Properties: properties}
	}
	for index, relationRaw := range knowledgeMapValues(raw["relation_types"]) {
		key, name := strings.TrimSpace(knowledgeString(relationRaw["key"])), strings.TrimSpace(knowledgeString(relationRaw["name"]))
		if key == "" || name == "" {
			return schema, fmt.Errorf("knowledge graph relation schema %d requires key and name", index)
		}
		if _, exists := schema.RelationTypes[key]; exists {
			return schema, fmt.Errorf("knowledge graph relation schema key %q is duplicated", key)
		}
		sourceTypes := knowledgeStringSet(relationRaw["source_entity_types"])
		targetTypes := knowledgeStringSet(relationRaw["target_entity_types"])
		if len(sourceTypes) == 0 || len(targetTypes) == 0 {
			return schema, fmt.Errorf("knowledge graph relation schema %q requires endpoint types", key)
		}
		for entityType := range sourceTypes {
			if _, exists := schema.EntityTypes[entityType]; !exists {
				return schema, fmt.Errorf("knowledge graph relation schema %q uses unknown source entity type %q", key, entityType)
			}
		}
		for entityType := range targetTypes {
			if _, exists := schema.EntityTypes[entityType]; !exists {
				return schema, fmt.Errorf("knowledge graph relation schema %q uses unknown target entity type %q", key, entityType)
			}
		}
		properties, err := parseKnowledgeGraphProperties(relationRaw["properties"])
		if err != nil {
			return schema, fmt.Errorf("knowledge graph relation schema %q: %w", key, err)
		}
		priorWeight := knowledgeGraphFloat(relationRaw["prior_weight"])
		schema.RelationTypes[key] = knowledgeGraphRelationType{
			Key: key, Name: name, SourceEntityTypes: sourceTypes, TargetEntityTypes: targetTypes,
			Directed: boolFromKnowledgeValue(relationRaw["directed"]), PriorWeight: math.Max(0, priorWeight), Properties: properties,
		}
	}
	schema.Examples = knowledgeMapValues(raw["examples"])
	if schema.Enabled && (len(schema.EntityTypes) == 0 || len(schema.RelationTypes) == 0) {
		return schema, fmt.Errorf("enabled knowledge graph requires entity and relation schemas")
	}
	return schema, nil
}

func parseKnowledgeGraphProperties(raw any) ([]knowledgeGraphProperty, error) {
	items := knowledgeMapValues(raw)
	result := make([]knowledgeGraphProperty, 0, len(items))
	seen := map[string]struct{}{}
	for index, item := range items {
		key := strings.TrimSpace(knowledgeString(item["key"]))
		propertyType := int(knowledgeInt64(item["type"]))
		if key == "" || propertyType < 1 || propertyType > 6 {
			return nil, fmt.Errorf("property %d requires key and supported type", index)
		}
		if _, exists := seen[key]; exists {
			return nil, fmt.Errorf("property key %q is duplicated", key)
		}
		seen[key] = struct{}{}
		result = append(result, knowledgeGraphProperty{
			Key: key, Type: propertyType, Required: boolFromKnowledgeValue(item["required"]),
			Multiple: boolFromKnowledgeValue(item["multiple"]), EnumValues: knowledgeStringSet(item["enum_values"]),
		})
	}
	return result, nil
}

func buildKnowledgeGraphExtractionPrompt(schema knowledgeGraphSchema) (string, error) {
	contract, err := json.Marshal(schema.PromptConfig)
	if err != nil {
		return "", err
	}
	return `Extract only facts explicitly supported by the supplied text.
Return one JSON object with exactly these arrays:
{"entities":[{"id":"local-id","type":"configured entity key","name":"canonical name","description":"short evidence-grounded description","properties":{}}],"relations":[{"type":"configured relation key","source_id":"entity local-id","target_id":"entity local-id","description":"short evidence-grounded description","confidence":0.0,"strength":0.0,"properties":{}}]}.
confidence and strength must be numbers from 0 to 1. Never invent entity types, relation types, endpoints, or required properties. Return empty arrays when no valid fact exists.
Custom schema and examples:
` + string(contract) + "\nAdditional instructions:\n" + schema.Instructions, nil
}

func decodeKnowledgeGraphExtraction(
	body []byte,
	schema knowledgeGraphSchema,
	chunkID int64,
	fingerprint string,
) (GraphExtraction, error) {
	var raw struct {
		Entities []struct {
			ID          string         `json:"id"`
			Type        string         `json:"type"`
			Name        string         `json:"name"`
			Description string         `json:"description"`
			Properties  map[string]any `json:"properties"`
		} `json:"entities"`
		Relations []struct {
			Type        string         `json:"type"`
			SourceID    string         `json:"source_id"`
			TargetID    string         `json:"target_id"`
			Description string         `json:"description"`
			Confidence  *float64       `json:"confidence"`
			Strength    *float64       `json:"strength"`
			Properties  map[string]any `json:"properties"`
		} `json:"relations"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return GraphExtraction{}, fmt.Errorf("decode graph extraction content: %w", err)
	}
	result := GraphExtraction{}
	type extractedEntity struct {
		Key, Type, Name string
	}
	byLocalID := make(map[string]extractedEntity, len(raw.Entities))
	byCanonicalKey := make(map[string]GraphEntity, len(raw.Entities))
	for index, item := range raw.Entities {
		localID, entityType, name := strings.TrimSpace(item.ID), strings.TrimSpace(item.Type), strings.TrimSpace(item.Name)
		entitySchema, exists := schema.EntityTypes[entityType]
		if localID == "" || !exists || name == "" {
			return result, fmt.Errorf("graph extraction entity %d has invalid id, type or name", index)
		}
		if _, exists := byLocalID[localID]; exists {
			return result, fmt.Errorf("graph extraction entity id %q is duplicated", localID)
		}
		if err := validateKnowledgeGraphProperties(item.Properties, entitySchema.Properties); err != nil {
			return result, fmt.Errorf("graph extraction entity %q: %w", localID, err)
		}
		key := canonicalKnowledgeGraphKey("entity", entityType, name)
		byLocalID[localID] = extractedEntity{Key: key, Type: entityType, Name: name}
		if _, exists := byCanonicalKey[key]; !exists {
			description := strings.TrimSpace(item.Description)
			if description == "" {
				description = name
			}
			byCanonicalKey[key] = GraphEntity{
				Key: key, Name: name, EntityType: entityType, Description: description,
				TokenCount: ApproximateTokens(description), Properties: item.Properties,
			}
		}
	}
	for _, entity := range byCanonicalKey {
		result.Entities = append(result.Entities, entity)
	}
	sort.Slice(result.Entities, func(i, j int) bool { return result.Entities[i].Key < result.Entities[j].Key })

	for index, item := range raw.Relations {
		relationType := strings.TrimSpace(item.Type)
		relationSchema, exists := schema.RelationTypes[relationType]
		if !exists {
			return result, fmt.Errorf("graph extraction relation %d uses unknown type %q", index, relationType)
		}
		source, sourceExists := byLocalID[strings.TrimSpace(item.SourceID)]
		target, targetExists := byLocalID[strings.TrimSpace(item.TargetID)]
		if !sourceExists || !targetExists {
			return result, fmt.Errorf("graph extraction relation %d uses unknown endpoint", index)
		}
		if _, valid := relationSchema.SourceEntityTypes[source.Type]; !valid {
			return result, fmt.Errorf("graph extraction relation %d source type %q is not allowed", index, source.Type)
		}
		if _, valid := relationSchema.TargetEntityTypes[target.Type]; !valid {
			return result, fmt.Errorf("graph extraction relation %d target type %q is not allowed", index, target.Type)
		}
		if err := validateKnowledgeGraphProperties(item.Properties, relationSchema.Properties); err != nil {
			return result, fmt.Errorf("graph extraction relation %d: %w", index, err)
		}
		sourceKey, targetKey := source.Key, target.Key
		if !relationSchema.Directed && targetKey < sourceKey {
			sourceKey, targetKey = targetKey, sourceKey
		}
		key := canonicalKnowledgeGraphKey("relation", relationType, sourceKey, targetKey)
		description := strings.TrimSpace(item.Description)
		if description == "" {
			description = source.Name + " " + relationSchema.Name + " " + target.Name
		}
		confidence, strength := 1.0, 1.0
		if item.Confidence != nil {
			confidence = ClampFloat(*item.Confidence)
		}
		if item.Strength != nil {
			strength = ClampFloat(*item.Strength)
		}
		result.Relations = append(result.Relations, GraphRelation{
			Key: key, SourceKey: sourceKey, TargetKey: targetKey, RelationType: relationType,
			Description: description, ContributionID: knowledgebiz.KnowledgeContributionID(chunkID, key, fingerprint),
			TokenCount: ApproximateTokens(description), Confidence: confidence, Strength: strength,
			PriorWeight: relationSchema.PriorWeight, Properties: item.Properties,
		})
	}
	sort.Slice(result.Relations, func(i, j int) bool {
		if result.Relations[i].Key == result.Relations[j].Key {
			return result.Relations[i].ContributionID < result.Relations[j].ContributionID
		}
		return result.Relations[i].Key < result.Relations[j].Key
	})
	return result, nil
}

func validateKnowledgeGraphProperties(values map[string]any, schema []knowledgeGraphProperty) error {
	if values == nil {
		values = map[string]any{}
	}
	for _, property := range schema {
		value, exists := values[property.Key]
		if !exists || value == nil {
			if property.Required {
				return fmt.Errorf("required property %q is missing", property.Key)
			}
			continue
		}
		items := []any{value}
		if property.Multiple {
			list, ok := value.([]any)
			if !ok {
				return fmt.Errorf("property %q must be an array", property.Key)
			}
			items = list
		}
		for _, item := range items {
			if !knowledgeGraphPropertyTypeMatches(item, property.Type) {
				return fmt.Errorf("property %q has the wrong type", property.Key)
			}
			if len(property.EnumValues) > 0 {
				text, ok := item.(string)
				if !ok {
					return fmt.Errorf("property %q enum value must be a string", property.Key)
				}
				if _, valid := property.EnumValues[text]; !valid {
					return fmt.Errorf("property %q uses unsupported enum value %q", property.Key, text)
				}
			}
		}
	}
	return nil
}

func knowledgeGraphPropertyTypeMatches(value any, propertyType int) bool {
	switch propertyType {
	case 1, 5, 6:
		_, ok := value.(string)
		return ok
	case 2:
		_, ok := knowledgeFloat64(value)
		return ok
	case 3:
		number, ok := knowledgeFloat64(value)
		return ok && math.Trunc(number) == number
	case 4:
		_, ok := value.(bool)
		return ok
	default:
		return false
	}
}

func canonicalKnowledgeGraphKey(namespace string, values ...string) string {
	normalized := make([]string, 0, len(values))
	for _, value := range values {
		normalized = append(normalized, strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(value))), " "))
	}
	sum := sha256.Sum256([]byte(strings.Join(normalized, "\x00")))
	return namespace + ":" + fmt.Sprintf("%x", sum[:16])
}

func ApproximateTokens(value string) int {
	count := utf8.RuneCountInString(strings.TrimSpace(value))
	if count == 0 {
		return 0
	}
	return max(1, (count+3)/4)
}

func stripKnowledgeJSONFence(value string) string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "```") {
		value = strings.TrimPrefix(value, "```")
		value = strings.TrimSpace(value)
		if newline := strings.IndexByte(value, '\n'); newline >= 0 && !strings.HasPrefix(value, "{") {
			value = value[newline+1:]
		}
		value = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(value), "```"))
	}
	return value
}

func knowledgeMapValues(value any) []map[string]any {
	switch items := value.(type) {
	case []map[string]any:
		return items
	case []any:
		result := make([]map[string]any, 0, len(items))
		for _, item := range items {
			if mapped, ok := item.(map[string]any); ok {
				result = append(result, mapped)
			}
		}
		return result
	default:
		return nil
	}
}

func knowledgeStringSet(value any) map[string]struct{} {
	result := map[string]struct{}{}
	switch items := value.(type) {
	case []string:
		for _, item := range items {
			if item = strings.TrimSpace(item); item != "" {
				result[item] = struct{}{}
			}
		}
	case []any:
		for _, item := range items {
			if text := strings.TrimSpace(knowledgeString(item)); text != "" {
				result[text] = struct{}{}
			}
		}
	}
	return result
}

func boolFromKnowledgeValue(value any) bool {
	result, _ := value.(bool)
	return result
}

func (c *ModelClient) postModelJSON(ctx context.Context, model ResolvedModel, path string, payload []byte) ([]byte, error) {
	endpoint, err := NormalizeModelEndpoint(model.Endpoint)
	if err != nil {
		return nil, err
	}
	timeout := model.Timeout
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(requestCtx, http.MethodPost, endpoint+path, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	if model.APIKey != "" {
		request.Header.Set("Authorization", "Bearer "+model.APIKey)
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if response.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("model API error %d: %s", response.StatusCode, strings.TrimSpace(string(body)))
	}
	return body, nil
}

func NormalizeModelEndpoint(raw string) (string, error) {
	endpoint := strings.TrimRight(strings.TrimSpace(raw), "/")
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", fmt.Errorf("model integration endpoint must be an http(s) URL")
	}
	return endpoint, nil
}

func ModelTimeout(raw any) time.Duration {
	seconds := 120.0
	switch value := raw.(type) {
	case float64:
		seconds = value
	case float32:
		seconds = float64(value)
	case int:
		seconds = float64(value)
	case int64:
		seconds = float64(value)
	case json.Number:
		if parsed, err := value.Float64(); err == nil {
			seconds = parsed
		}
	case string:
		_, _ = fmt.Sscanf(strings.TrimSpace(value), "%f", &seconds)
	}
	if seconds <= 0 || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		seconds = 120
	}
	if seconds < 1 {
		seconds = 1
	}
	if seconds > 600 {
		seconds = 600
	}
	return time.Duration(seconds * float64(time.Second))
}

func knowledgeString(value any) string {
	text, _ := value.(string)
	return strings.TrimSpace(text)
}

func knowledgeInt64(value any) int64 {
	switch current := value.(type) {
	case int:
		return int64(current)
	case int32:
		return int64(current)
	case int64:
		return current
	case float32:
		return int64(current)
	case float64:
		return int64(current)
	case json.Number:
		result, _ := current.Int64()
		return result
	case string:
		result, _ := strconv.ParseInt(strings.TrimSpace(current), 10, 64)
		return result
	default:
		return 0
	}
}

func knowledgeFloat64(value any) (float64, bool) {
	switch current := value.(type) {
	case int:
		return float64(current), true
	case int32:
		return float64(current), true
	case int64:
		return float64(current), true
	case float32:
		return float64(current), true
	case float64:
		return current, true
	case json.Number:
		result, err := current.Float64()
		return result, err == nil
	default:
		return 0, false
	}
}
