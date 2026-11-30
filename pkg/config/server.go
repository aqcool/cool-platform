package config

import "strings"

// HTTP HTTP server configuration
type HTTP struct {
	Network string   `json:"network" yaml:"network"`
	Addr    string   `json:"addr" yaml:"addr"`
	Timeout Duration `json:"timeout" yaml:"timeout"`
}

// GRPC GRPC server configuration
type GRPC struct {
	Network string   `json:"network" yaml:"network"`
	Addr    string   `json:"addr" yaml:"addr"`
	Timeout Duration `json:"timeout" yaml:"timeout"`
}

// Server Server configuration (HTTP + GRPC)
type Server struct {
	Http *HTTP `json:"http" yaml:"http"`
	Grpc *GRPC `json:"grpc" yaml:"grpc"`
}

func (s *Server) GetServerHost() string {
	if s.Http.Network == "" {
		return "http://127.0.0.1:8888"
	}
	if strings.HasPrefix(s.Http.Network, "http://") || strings.HasPrefix(s.Http.Network, "https://") {
		return s.Http.Network
	}
	return "https://" + s.Http.Network
}
