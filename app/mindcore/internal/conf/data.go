package conf

import (
	"github.com/aqcool/cool-platform/pkg/config"
)

// Data Data layer configuration
type Data struct {
	Database *config.Database `json:"database" yaml:"database"`
	Redis    *config.Redis    `json:"redis" yaml:"redis"`
	Llm      *LLM              `json:"llm" yaml:"llm"`
}

// LLM LLM configuration
type LLM struct {
	Endpoint     string `json:"endpoint" yaml:"endpoint"`
	ApiKey       string `json:"api_key" yaml:"api_key"`
	DefaultModel string `json:"default_model" yaml:"default_model"`
}
