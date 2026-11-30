package conf

// Asynq Asynq task queue configuration
type Asynq struct {
	RedisAddr         string    `json:"redis_addr" yaml:"redis_addr"`
	RedisPassword     string    `json:"redis_password" yaml:"redis_password"`
	RedisDb           int32     `json:"redis_db" yaml:"redis_db"`
	Concurrency       int32     `json:"concurrency" yaml:"concurrency"`             // 并发处理数，默认 10
	MaxRetry          int32     `json:"max_retry" yaml:"max_retry"`                 // 最大重试次数，默认 3
	TimeoutSeconds    int32     `json:"timeout_seconds" yaml:"timeout_seconds"`     // 任务超时时间(秒)，默认 300
	RetryDelaySeconds int32     `json:"retry_delay_seconds" yaml:"retry_delay_seconds"` // 重试延迟(秒)，默认 60
	Scheduler         *Scheduler `json:"scheduler" yaml:"scheduler"`
}

// Scheduler Scheduler configuration
type Scheduler struct {
	Enabled      bool   `json:"enabled" yaml:"enabled"`
	RedisAddr    string `json:"redis_addr" yaml:"redis_addr"`
	RedisPassword string `json:"redis_password" yaml:"redis_password"`
	RedisDb      int32  `json:"redis_db" yaml:"redis_db"`
}
