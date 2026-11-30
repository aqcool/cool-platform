package conf

// Centrifugo Centrifugo configuration
type Centrifugo struct {
	ApiUrl            string `json:"api_url" yaml:"api_url"`                         // API 地址
	ApiKey            string `json:"api_key" yaml:"api_key"`                         // API 密钥
	TokenSecret       string `json:"token_secret" yaml:"token_secret"`               // JWT Token 密钥
	TokenExpireSeconds int32  `json:"token_expire_seconds" yaml:"token_expire_seconds"` // Token 过期时间(秒)
	EnablePresence     bool   `json:"enable_presence" yaml:"enable_presence"`         // 是否启用在线状态
	EnableHistory      bool   `json:"enable_history" yaml:"enable_history"`           // 是否启用消息历史
	HistorySize       int32  `json:"history_size" yaml:"history_size"`               // 历史消息保留数量
	HistoryTtlSeconds int32  `json:"history_ttl_seconds" yaml:"history_ttl_seconds"` // 历史消息保留时间(秒)
}
