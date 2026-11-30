package config

import (
	"encoding/json"
	"time"
)

// Duration 是一个支持字符串解析的时间时长类型
// 可以从 YAML/JSON 中的字符串（如 "10s", "1m30s"）解析
// 它内嵌 time.Duration，可以直接作为 time.Duration 使用
type Duration struct {
	time.Duration
}

// UnmarshalJSON 实现 json.Unmarshaler 接口
func (d *Duration) UnmarshalJSON(b []byte) error {
	var v interface{}
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}

	switch value := v.(type) {
	case float64:
		d.Duration = time.Duration(value)
		return nil
	case string:
		var err error
		d.Duration, err = time.ParseDuration(value)
		return err
	default:
		return nil
	}
}

// UnmarshalYAML 实现 yaml.Unmarshaler 接口
func (d *Duration) UnmarshalYAML(unmarshal func(interface{}) error) error {
	var v interface{}
	if err := unmarshal(&v); err != nil {
		return err
	}

	switch value := v.(type) {
	case int:
		d.Duration = time.Duration(value)
		return nil
	case float64:
		d.Duration = time.Duration(value)
		return nil
	case string:
		var err error
		d.Duration, err = time.ParseDuration(value)
		return err
	default:
		return nil
	}
}

// MarshalJSON 实现 json.Marshaler 接口
func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Duration.String())
}

// MarshalYAML 实现 yaml.Marshaler 接口
func (d Duration) MarshalYAML() (interface{}, error) {
	return d.Duration.String(), nil
}

// NewDuration 从 time.Duration 创建 Duration
func NewDuration(d time.Duration) Duration {
	return Duration{Duration: d}
}

// ParseDuration 解析字符串为 Duration
func ParseDuration(s string) (Duration, error) {
	d, err := time.ParseDuration(s)
	if err != nil {
		return Duration{}, err
	}
	return Duration{Duration: d}, nil
}

// AsTimeDuration 返回底层的 time.Duration
func (d Duration) AsTimeDuration() time.Duration {
	return d.Duration
}
