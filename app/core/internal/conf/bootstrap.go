package conf

import (
	"github.com/aqcool/cool-platform/pkg/config"
)

// Bootstrap Application bootstrap configuration
type Bootstrap struct {
	Server   *config.Server `json:"server" yaml:"server"`
	Data     *Data          `json:"data" yaml:"data"`
	Auth     *Auth          `json:"auth" yaml:"auth"`
	Tenant   *Tenant        `json:"tenant" yaml:"tenant"`
	Saml     *SAML          `json:"saml" yaml:"saml"`
	Registry *config.Registry `json:"registry" yaml:"registry"`
}
