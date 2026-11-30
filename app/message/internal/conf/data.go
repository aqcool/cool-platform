package conf

import (
	"github.com/aqcool/cool-platform/pkg/config"
)

// Data Data layer configuration
type Data struct {
	Database *config.Database `json:"database" yaml:"database"`
	Redis    *config.Redis    `json:"redis" yaml:"redis"`
}
