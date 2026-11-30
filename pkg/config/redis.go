package config

// Redis Redis configuration
type Redis struct {
	Network      string   `json:"network" yaml:"network"`
	Addr         string   `json:"addr" yaml:"addr"`
	ReadTimeout  Duration `json:"read_timeout" yaml:"read_timeout"`
	WriteTimeout Duration `json:"write_timeout" yaml:"write_timeout"`
	Password     string   `json:"password" yaml:"password"`
}
