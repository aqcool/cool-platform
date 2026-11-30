package conf

// SMS SMS configuration
type SMS struct {
	Provider     string        `json:"provider" yaml:"provider"` // aliyun, tencent, huawei
	Aliyun       *AliyunSMS    `json:"aliyun" yaml:"aliyun"`
	Tencent      *TencentSMS   `json:"tencent" yaml:"tencent"`
	Huawei       *HuaweiSMS    `json:"huawei" yaml:"huawei"`
	Verification *Verification `json:"verification" yaml:"verification"`
}

// AliyunSMS Aliyun SMS configuration
type AliyunSMS struct {
	AccessKeyId     string `json:"access_key_id" yaml:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret" yaml:"access_key_secret"`
	Region          string `json:"region" yaml:"region"`
	SignName        string `json:"sign_name" yaml:"sign_name"`
}

// TencentSMS Tencent SMS configuration
type TencentSMS struct {
	SecretId string `json:"secret_id" yaml:"secret_id"`
	SecretKey string `json:"secret_key" yaml:"secret_key"`
	Region   string `json:"region" yaml:"region"`
	AppId    string `json:"app_id" yaml:"app_id"`
	SignName string `json:"sign_name" yaml:"sign_name"`
}

// HuaweiSMS Huawei SMS configuration
type HuaweiSMS struct {
	AppKey   string `json:"app_key" yaml:"app_key"`
	AppSecret string `json:"app_secret" yaml:"app_secret"`
	Region   string `json:"region" yaml:"region"`
	Sender   string `json:"sender" yaml:"sender"`
}

// Verification SMS verification configuration
type Verification struct {
	CodeLength      int32 `json:"code_length" yaml:"code_length"`           // 验证码长度，默认 6
	ExpireMinutes   int32 `json:"expire_minutes" yaml:"expire_minutes"`     // 过期时间(分钟)，默认 5
	MaxSendPerHour  int32 `json:"max_send_per_hour" yaml:"max_send_per_hour"` // 每小时最大发送次数，默认 3
	MaxVerifyPerDay int32 `json:"max_verify_per_day" yaml:"max_verify_per_day"` // 每天最大验证次数，默认 10
}
