package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	TestStatusUntested = 0
	TestStatusSuccess  = 1
	TestStatusFailed   = 2

	// IntegrationType 排序权重（数字越小越靠前，间隔10便于插入新类型）
	SortOrderModel             = 10  // 模型服务
	SortOrderImageGen          = 20  // 图像生成
	SortOrderSpeech            = 30  // 语音服务
	SortOrderWebSearch         = 40  // 网络搜索
	SortOrderContentProcessing = 50  // 内容处理
	SortOrderFeishu            = 60  // 飞书
	SortOrderWechat            = 70  // 微信公众号
	SortOrderWecom             = 80  // 企业微信
	SortOrderEmail             = 90  // 邮件
	SortOrderFigma             = 100 // Figma
	SortOrderGithub            = 110 // GitHub
	SortOrderGitlab            = 120 // GitLab
)

var (
	ErrTemplateNotFound = errors.New("integration template not found")
	ErrNotImplemented   = errors.New("integration connection test not implemented")
)

type Definition struct {
	Category               string
	IntegrationType        string
	IntegrationName        string
	IntegrationDescription string
	ProviderType           string
	ProviderKey            string
	ProviderName           string
	ProviderDescription    string
	Configurable           bool
	SortOrder              int // 排序权重，数字越小越靠前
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
	Pattern string `json:"pattern,omitempty"`
	Message string `json:"message,omitempty"`
}

type TestResult struct {
	Success   bool
	Message   string
	ErrorCode string
	LatencyMS int32
	Metadata  map[string]any
}

type ItemTemplate struct {
	ItemKey     string
	Name        string
	Description string
	Status      int32
	IsDefault   bool
	Priority    int32
	Data        map[string]any
}

type Template interface {
	Definition() Definition
	ConfigSchema() Schema
	SecretSchema() Schema
	ItemSchema() Schema
	ValidateConfig(configJSON, secretJSON string) error
	ValidateItem(dataJSON string) error
	TestConnection(ctx context.Context, configJSON, secretJSON string) (*TestResult, error)
	DefaultItems(configJSON string) ([]ItemTemplate, error)
}

type BaseTemplate struct{}

func (BaseTemplate) ItemSchema() Schema {
	return Schema{Fields: []SchemaField{}}
}

func (BaseTemplate) ValidateBySchema(configJSON, secretJSON string, configSchema, secretSchema Schema) error {
	if err := validatePayload("config", configJSON, configSchema); err != nil {
		return err
	}
	if err := validatePayload("secret", secretJSON, secretSchema); err != nil {
		return err
	}
	return nil
}

func (BaseTemplate) TestNotImplemented(providerType string) (*TestResult, error) {
	return &TestResult{
		Success:   false,
		Message:   fmt.Sprintf("connection test not implemented for %s", providerType),
		ErrorCode: "not_implemented",
	}, nil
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
		result.Message = "connection timeout"
		result.ErrorCode = "connection_timeout"
		return result, nil
	}
	return result, err
}

func MustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func validatePayload(label, raw string, schema Schema) error {
	if raw == "" {
		raw = "{}"
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return fmt.Errorf("invalid %s JSON format: %w", label, err)
	}

	for _, field := range schema.Fields {
		value, exists := payload[field.Name]
		if field.Required && (!exists || isEmpty(value)) {
			return fmt.Errorf("missing required %s field: %s", label, field.Name)
		}
		if !exists || isEmpty(value) {
			continue
		}
		if err := validateField(field, value); err != nil {
			return fmt.Errorf("invalid %s field %s: %w", label, field.Name, err)
		}
	}
	return nil
}

func validateField(field SchemaField, value any) error {
	switch field.Type {
	case "url":
		s, ok := value.(string)
		if !ok {
			return errors.New("must be a string")
		}
		if _, err := url.ParseRequestURI(s); err != nil {
			return errors.New("must be a valid URL")
		}
	case "number":
		switch value.(type) {
		case float64, int, int32, int64:
		default:
			return errors.New("must be a number")
		}
	case "select":
		if len(field.Options) == 0 {
			return nil
		}
		s, ok := value.(string)
		if !ok {
			return errors.New("must be a string")
		}
		for _, option := range field.Options {
			if option.Value == s {
				return nil
			}
		}
		return fmt.Errorf("must be one of: %s", optionValues(field.Options))
	}
	return nil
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
