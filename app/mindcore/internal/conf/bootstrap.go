package conf

import (
	"github.com/aqcool/cool-platform/pkg/config"
)

// Bootstrap Application bootstrap configuration
type Bootstrap struct {
	Server    *config.Server `json:"server" yaml:"server"`
	Data      *Data          `json:"data" yaml:"data"`
	Encryption *Encryption    `json:"encryption" yaml:"encryption"`
	Auth      *Auth          `json:"auth" yaml:"auth"`
	Storage   *Storage       `json:"storage" yaml:"storage"`
	Hatchet   *Hatchet       `json:"hatchet" yaml:"hatchet"` // Hatchet task queue configuration
}
