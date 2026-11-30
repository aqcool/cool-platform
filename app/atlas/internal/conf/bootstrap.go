package conf

import (
	"github.com/aqcool/cool-platform/pkg/config"
)

// Bootstrap Application bootstrap configuration
type Bootstrap struct {
	Server *config.Server `json:"server" yaml:"server"`
	Data   *Data          `json:"data" yaml:"data"`
}