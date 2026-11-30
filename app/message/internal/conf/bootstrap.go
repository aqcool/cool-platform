package conf

import (
	"github.com/aqcool/cool-platform/pkg/config"
)

// Bootstrap Application bootstrap configuration
type Bootstrap struct {
	Server    *config.Server `json:"server" yaml:"server"`
	Data      *Data          `json:"data" yaml:"data"`
	Email     *Email         `json:"email" yaml:"email"`
	Sms       *SMS           `json:"sms" yaml:"sms"`
	Centrifugo *Centrifugo   `json:"centrifugo" yaml:"centrifugo"`
	Asynq     *Asynq         `json:"asynq" yaml:"asynq"`
	Auth      *Auth          `json:"auth" yaml:"auth"`
	Hatchet   *Hatchet       `json:"hatchet" yaml:"hatchet"` // Hatchet task queue configuration
}
