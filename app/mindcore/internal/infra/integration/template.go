package integration

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var (
	ErrTemplateNotFound = errors.New("集成模板不存在")
	ErrNotImplemented   = errors.New("集成连接测试未实现")
)

type CapabilityCategory string

const (
	CapabilityCategoryModel      CapabilityCategory = "model"
	CapabilityCategoryProcessor  CapabilityCategory = "processor"
	CapabilityCategoryGeneration CapabilityCategory = "generation"
)

// ServiceType is the closed taxonomy of callable services exposed by an
// integration connector. Model features such as vision, reasoning and tool
// calling deliberately do not belong here.
type ServiceType string

const (
	ServiceTypeChat            ServiceType = "chat"
	ServiceTypeEmbedding       ServiceType = "embedding"
	ServiceTypeRerank          ServiceType = "rerank"
	ServiceTypeImageGeneration ServiceType = "image_generation"
	ServiceTypeVideoGeneration ServiceType = "video_generation"
	ServiceTypeASR             ServiceType = "asr"
	ServiceTypeTTS             ServiceType = "tts"
	ServiceTypeOCR             ServiceType = "ocr"
	ServiceTypeDocumentParse   ServiceType = "document_parse"
	ServiceTypeWebSearch       ServiceType = "web_search"
	ServiceTypeMusicGeneration ServiceType = "music_generation"
	ServiceTypeRealtimeVoice   ServiceType = "realtime_voice"
	ServiceTypeAudioEvent      ServiceType = "audio_event"
)

type ServiceDefinition struct {
	Type         ServiceType
	AdapterKey   string
	Discoverable bool
}

func (s ServiceType) Category() (CapabilityCategory, bool) {
	switch s {
	case ServiceTypeChat, ServiceTypeEmbedding, ServiceTypeRerank:
		return CapabilityCategoryModel, true
	case ServiceTypeASR, ServiceTypeOCR, ServiceTypeDocumentParse, ServiceTypeWebSearch, ServiceTypeAudioEvent:
		return CapabilityCategoryProcessor, true
	case ServiceTypeImageGeneration, ServiceTypeVideoGeneration, ServiceTypeTTS, ServiceTypeMusicGeneration, ServiceTypeRealtimeVoice:
		return CapabilityCategoryGeneration, true
	default:
		return "", false
	}
}

type Definition struct {
	Key                 string
	Name                string
	Description         string
	Icon                string
	ProviderKey         string
	Version             int
	SortOrder           int
	DefaultEndpoint     string
	CredentialType      string
	CredentialSchemaKey string
	Services            []ServiceDefinition
}

func (d Definition) Service(serviceType ServiceType) (ServiceDefinition, bool) {
	for _, service := range d.Services {
		if service.Type == serviceType {
			return service, true
		}
	}
	return ServiceDefinition{}, false
}

func (d Definition) ServiceCategories() []CapabilityCategory {
	seen := make(map[CapabilityCategory]struct{}, len(d.Services))
	result := make([]CapabilityCategory, 0, 3)
	for _, service := range d.Services {
		category, ok := service.Type.Category()
		if !ok {
			continue
		}
		if _, exists := seen[category]; exists {
			continue
		}
		seen[category] = struct{}{}
		result = append(result, category)
	}
	return result
}

type Schema struct {
	Fields []SchemaField `json:"fields"`
}

type SchemaField struct {
	Name        string         `json:"name"`
	Label       string         `json:"label,omitempty"`
	Type        string         `json:"type"`
	Required    bool           `json:"required"`
	Secret      bool           `json:"secret,omitempty"`
	Placeholder string         `json:"placeholder,omitempty"`
	Suffix      string         `json:"suffix,omitempty"`
	Default     any            `json:"default,omitempty"`
	Options     []SchemaOption `json:"options,omitempty"`
	Validation  *Validation    `json:"validation,omitempty"`
	VisibleWhen *VisibleWhen   `json:"visible_when,omitempty"`
}

type SchemaOption struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type VisibleWhen struct {
	Field string   `json:"field"`
	In    []string `json:"in"`
}

type Validation struct {
	Pattern string   `json:"pattern,omitempty"`
	Message string   `json:"message,omitempty"`
	Minimum *float64 `json:"minimum,omitempty"`
	Maximum *float64 `json:"maximum,omitempty"`
}

type TestResult struct {
	Success   bool
	Message   string
	ErrorCode string
	LatencyMS int32
}

type BillingMetric string

const (
	BillingMetricRequest         BillingMetric = "request"
	BillingMetricInputTokens     BillingMetric = "input_tokens"
	BillingMetricOutputTokens    BillingMetric = "output_tokens"
	BillingMetricImage           BillingMetric = "image"
	BillingMetricVideo           BillingMetric = "video"
	BillingMetricAudioDurationMS BillingMetric = "audio_duration_ms"
	BillingMetricCharacter       BillingMetric = "character"
	BillingMetricDocumentPage    BillingMetric = "document_page"
)

// BillingRate declares which usage dimension a provider charges for.
// Price is optional so a connector can expose the correct meter even when a
// verified public price is unavailable or depends on a private contract.
type BillingRate struct {
	Metric       BillingMetric
	UnitQuantity int64
	Price        *float64
	Currency     string
}

type CapabilityDraft struct {
	Category          CapabilityCategory
	CapabilityType    string
	ExternalID        string
	Name              string
	Description       string
	ExecutionMode     string
	Features          []string
	InputModalities   []string
	OutputModalities  []string
	ContextWindow     *int32
	MaxOutputTokens   *int32
	BillingRates      []BillingRate
	MetadataAvailable bool
}

type Template interface {
	Definition() Definition
	ConfigSchema() Schema
	CredentialSchema() Schema
	Validate(endpoint string, config, credential map[string]any) error
	TestConnection(ctx context.Context, endpoint string, config, credential map[string]any) (*TestResult, error)
	DiscoverCapabilities(ctx context.Context, endpoint string, config, credential map[string]any) ([]CapabilityDraft, error)
}

type BaseTemplate struct{}

func (BaseTemplate) ValidateBySchema(config, credential map[string]any, configSchema, credentialSchema Schema) error {
	if err := validatePayload("config", config, configSchema); err != nil {
		return err
	}
	return validatePayload("credential", credential, credentialSchema)
}

func RunWithTimeout(ctx context.Context, timeout time.Duration, fn func(context.Context) (*TestResult, error)) (*TestResult, error) {
	start := time.Now()
	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	result, err := fn(timeoutCtx)
	if result == nil {
		result = &TestResult{}
	}
	result.LatencyMS = int32(time.Since(start).Milliseconds())
	if timeoutCtx.Err() == context.DeadlineExceeded {
		result.Success = false
		result.Message = "连接超时"
		result.ErrorCode = "connection_timeout"
		return result, nil
	}
	return result, err
}

func validatePayload(label string, payload map[string]any, schema Schema) error {
	if payload == nil {
		payload = map[string]any{}
	}
	fields := make(map[string]struct{}, len(schema.Fields))
	for _, field := range schema.Fields {
		fields[field.Name] = struct{}{}
	}
	for name := range payload {
		if _, ok := fields[name]; !ok {
			return fmt.Errorf("未知的 %s 字段：%s", label, name)
		}
	}
	for _, field := range schema.Fields {
		value, exists := payload[field.Name]
		if field.Required && (!exists || isEmpty(value)) {
			return fmt.Errorf("缺少必填的 %s 字段：%s", label, field.Name)
		}
		if !exists || isEmpty(value) {
			continue
		}
		if err := validateField(field, value); err != nil {
			return fmt.Errorf("%s 字段 %s 无效：%w", label, field.Name, err)
		}
	}
	return nil
}

func validateField(field SchemaField, value any) error {
	switch field.Type {
	case "text", "password":
		if _, ok := value.(string); !ok {
			return errors.New("必须是字符串")
		}
	case "url":
		s, ok := value.(string)
		if !ok {
			return errors.New("必须是字符串")
		}
		if _, err := url.ParseRequestURI(s); err != nil {
			return errors.New("必须是有效的 URL")
		}
	case "number":
		number, ok := numericValue(value)
		if !ok {
			return errors.New("必须是数字")
		}
		if field.Validation != nil && field.Validation.Minimum != nil && number < *field.Validation.Minimum {
			return fmt.Errorf("不能小于 %v", *field.Validation.Minimum)
		}
		if field.Validation != nil && field.Validation.Maximum != nil && number > *field.Validation.Maximum {
			return fmt.Errorf("不能大于 %v", *field.Validation.Maximum)
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return errors.New("必须是布尔值")
		}
	case "select":
		if len(field.Options) == 0 {
			return nil
		}
		s, ok := value.(string)
		if !ok {
			return errors.New("必须是字符串")
		}
		for _, option := range field.Options {
			if option.Value == s {
				return nil
			}
		}
		return fmt.Errorf("必须是以下值之一：%s", optionValues(field.Options))
	default:
		return fmt.Errorf("不支持的结构字段类型 %q", field.Type)
	}
	if field.Validation != nil && field.Validation.Pattern != "" {
		text, ok := value.(string)
		if !ok {
			return errors.New("必须是字符串")
		}
		matched, err := regexp.MatchString(field.Validation.Pattern, text)
		if err != nil {
			return errors.New("校验规则无效")
		}
		if !matched {
			if field.Validation.Message != "" {
				return errors.New(field.Validation.Message)
			}
			return errors.New("不符合要求的格式")
		}
	}
	return nil
}

func numericValue(value any) (float64, bool) {
	switch current := value.(type) {
	case float64:
		return current, true
	case float32:
		return float64(current), true
	case int:
		return float64(current), true
	case int32:
		return float64(current), true
	case int64:
		return float64(current), true
	default:
		return 0, false
	}
}

func isEmpty(v any) bool {
	switch value := v.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(value) == ""
	case []any:
		return len(value) == 0
	}
	return false
}

func optionValues(options []SchemaOption) string {
	values := make([]string, 0, len(options))
	for _, option := range options {
		values = append(values, option.Value)
	}
	return strings.Join(values, ", ")
}
