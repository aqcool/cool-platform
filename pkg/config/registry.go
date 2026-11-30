package config

// EtcdRegistry Etcd registry configuration
type EtcdRegistry struct {
	Endpoints []string `json:"endpoints" yaml:"endpoints"`
	Username  string   `json:"username" yaml:"username"`
	Password  string   `json:"password" yaml:"password"`
	Timeout   Duration `json:"timeout" yaml:"timeout"`
}

// Registry Service registry configuration
type Registry struct {
	Etcd *EtcdRegistry `json:"etcd" yaml:"etcd"`
}
