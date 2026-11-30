package config

import (
	"encoding/json"
	"time"

	"gopkg.in/yaml.v3"
)

// Gateway 顶层配置
type Gateway struct {
	Name        string          `json:"name" yaml:"name"`
	Version     string          `json:"version,omitempty" yaml:"version,omitempty"`
	Hosts       []string        `json:"hosts,omitempty" yaml:"hosts,omitempty"` // deprecated
	Endpoints   []*Endpoint     `json:"endpoints" yaml:"endpoints"`
	Middlewares []*Middleware   `json:"middlewares,omitempty" yaml:"middlewares,omitempty"`
	TLSStore    map[string]*TLS `json:"tls_store,omitempty" yaml:"tls_store,omitempty"`
	Auth        *AuthConfig     `json:"auth,omitempty" yaml:"auth,omitempty"`
	CORS        *CorsConfig     `json:"cors,omitempty" yaml:"cors,omitempty"`
}

// Endpoint 路由端点
type Endpoint struct {
	Path        string            `json:"path" yaml:"path"`
	Method      string            `json:"method,omitempty" yaml:"method,omitempty"`
	Description string            `json:"description,omitempty" yaml:"description,omitempty"`
	Protocol    string            `json:"protocol,omitempty" yaml:"protocol,omitempty"` // HTTP, GRPC
	Timeout     Duration          `json:"timeout,omitempty" yaml:"timeout,omitempty"`
	Middlewares []*Middleware     `json:"middlewares,omitempty" yaml:"middlewares,omitempty"`
	Backends    []*Backend        `json:"backends" yaml:"backends"`
	Retry       *Retry            `json:"retry,omitempty" yaml:"retry,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty" yaml:"metadata,omitempty"`
	Host        string            `json:"host,omitempty" yaml:"host,omitempty"`
	Stream      bool              `json:"stream,omitempty" yaml:"stream,omitempty"`
}

// UnmarshalYAML supports both 'backend' and 'backends' field names
func (e *Endpoint) UnmarshalYAML(node *yaml.Node) error {
	// Create a temporary struct to capture both field names
	var raw struct {
		Path        string            `yaml:"path"`
		Method      string            `yaml:"method"`
		Description string            `yaml:"description"`
		Protocol    string            `yaml:"protocol"`
		Timeout     Duration          `yaml:"timeout"`
		Middlewares []*Middleware     `yaml:"middlewares"`
		Backend     []*Backend        `yaml:"backend"`  // singular form
		Backends    []*Backend        `yaml:"backends"` // plural form
		Retry       *Retry            `yaml:"retry"`
		Metadata    map[string]string `yaml:"metadata"`
		Host        string            `yaml:"host"`
		Stream      bool              `yaml:"stream"`
	}

	if err := node.Decode(&raw); err != nil {
		return err
	}

	e.Path = raw.Path
	e.Method = raw.Method
	e.Description = raw.Description
	e.Protocol = raw.Protocol
	e.Timeout = raw.Timeout
	e.Middlewares = raw.Middlewares
	// Merge backend and backends, preferring backends if both exist
	if len(raw.Backends) > 0 {
		e.Backends = raw.Backends
	} else if len(raw.Backend) > 0 {
		e.Backends = raw.Backend
	}
	e.Retry = raw.Retry
	e.Metadata = raw.Metadata
	e.Host = raw.Host
	e.Stream = raw.Stream

	return nil
}

// Backend 后端服务
type Backend struct {
	Target        string            `json:"target" yaml:"target"`
	Weight        *int64            `json:"weight,omitempty" yaml:"weight,omitempty"`
	HealthCheck   *HealthCheck      `json:"health_check,omitempty" yaml:"health_check,omitempty"`
	TLS           bool              `json:"tls,omitempty" yaml:"tls,omitempty"`
	TLSConfigName string            `json:"tls_config_name,omitempty" yaml:"tls_config_name,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}

// HealthCheck 健康检查
type HealthCheck struct{}

// TLS TLS 配置
type TLS struct {
	Insecure   bool   `json:"insecure,omitempty" yaml:"insecure,omitempty"`
	CACert     string `json:"cacert,omitempty" yaml:"cacert,omitempty"`
	Cert       string `json:"cert,omitempty" yaml:"cert,omitempty"`
	Key        string `json:"key,omitempty" yaml:"key,omitempty"`
	ServerName string `json:"server_name,omitempty" yaml:"server_name,omitempty"`
}

// Middleware 中间件配置
type Middleware struct {
	Name     string          `json:"name" yaml:"name"`
	Options  json.RawMessage `json:"options,omitempty" yaml:"options,omitempty"`
	Required bool            `json:"required,omitempty" yaml:"required,omitempty"`
}

// UnmarshalYAML 处理 options 字段的 YAML 到 JSON 转换
func (m *Middleware) UnmarshalYAML(node *yaml.Node) error {
	// 创建临时结构体来解析基本字段
	var raw struct {
		Name     string `yaml:"name"`
		Required bool   `yaml:"required"`
	}
	if err := node.Decode(&raw); err != nil {
		return err
	}
	m.Name = raw.Name
	m.Required = raw.Required

	// 解析 options 字段为 JSON
	var optionsMap map[string]interface{}
	// 手动解析 YAML node 中的 options
	for i := 0; i < len(node.Content); i += 2 {
		key := node.Content[i].Value
		if key == "options" {
			valueNode := node.Content[i+1]
			if err := valueNode.Decode(&optionsMap); err != nil {
				return err
			}
			// 将 map 转换为 JSON
			jsonData, err := json.Marshal(optionsMap)
			if err != nil {
				return err
			}
			m.Options = jsonData
			break
		}
	}
	return nil
}

// Retry 重试策略
type Retry struct {
	Attempts      uint32      `json:"attempts" yaml:"attempts"`
	PerTryTimeout Duration    `json:"per_try_timeout,omitempty" yaml:"per_try_timeout,omitempty"`
	Conditions    []Condition `json:"conditions,omitempty" yaml:"conditions,omitempty"`
	Priorities    []string    `json:"priorities,omitempty" yaml:"priorities,omitempty"`
}

// Condition 重试条件
type Condition struct {
	ByStatusCode string           `json:"by_status_code,omitempty" yaml:"by_status_code,omitempty"`
	ByHeader     *HeaderCondition `json:"by_header,omitempty" yaml:"by_header,omitempty"`
}

// HeaderCondition Header 条件
type HeaderCondition struct {
	Name  string `json:"name" yaml:"name"`
	Value string `json:"value" yaml:"value"`
}

// PriorityConfig 优先级配置（用于灰度发布）
type PriorityConfig struct {
	Name      string      `json:"name" yaml:"name"`
	Version   string      `json:"version" yaml:"version"`
	Endpoints []*Endpoint `json:"endpoints" yaml:"endpoints"`
}

// Duration 自定义时间类型，支持 YAML/JSON 解析
type Duration time.Duration

// UnmarshalYAML 实现 yaml.Unmarshaler 接口
func (d *Duration) UnmarshalYAML(unmarshal func(interface{}) error) error {
	var s string
	if err := unmarshal(&s); err != nil {
		return err
	}
	dur, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	*d = Duration(dur)
	return nil
}

// UnmarshalJSON 实现 json.Unmarshaler 接口
func (d *Duration) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	dur, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	*d = Duration(dur)
	return nil
}

// MarshalYAML 实现 yaml.Marshaler 接口
func (d Duration) MarshalYAML() (interface{}, error) {
	return time.Duration(d).String(), nil
}

// MarshalJSON 实现 json.Marshaler 接口
func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Duration(d).String())
}

// AsDuration 转换为 time.Duration
func (d Duration) AsDuration() time.Duration {
	return time.Duration(d)
}
