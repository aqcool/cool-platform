package conf

// Email Email configuration
type Email struct {
	Provider string `json:"provider" yaml:"provider"` // smtp, sendgrid, aliyun
	Smtp     *SMTP  `json:"smtp" yaml:"smtp"`
	Sendgrid *SendGrid `json:"sendgrid" yaml:"sendgrid"`
	Aliyun   *AliyunEmail `json:"aliyun" yaml:"aliyun"`
}

// SMTP SMTP configuration
type SMTP struct {
	Host        string `json:"host" yaml:"host"`
	Port        int32  `json:"port" yaml:"port"`
	Username    string `json:"username" yaml:"username"`
	Password    string `json:"password" yaml:"password"`
	FromAddress string `json:"from_address" yaml:"from_address"`
	FromName    string `json:"from_name" yaml:"from_name"`
	UseTls      bool   `json:"use_tls" yaml:"use_tls"`
}

// SendGrid SendGrid configuration
type SendGrid struct {
	ApiKey      string `json:"api_key" yaml:"api_key"`
	FromAddress string `json:"from_address" yaml:"from_address"`
	FromName    string `json:"from_name" yaml:"from_name"`
}

// AliyunEmail Aliyun email configuration
type AliyunEmail struct {
	AccessKeyId     string `json:"access_key_id" yaml:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret" yaml:"access_key_secret"`
	Region          string `json:"region" yaml:"region"`
	FromAddress     string `json:"from_address" yaml:"from_address"`
	FromName        string `json:"from_name" yaml:"from_name"`
}
