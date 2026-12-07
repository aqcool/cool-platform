package risk

import (
	"context"
	"time"
)

// RiskLevel 风险等级
type RiskLevel int

const (
	RiskLow    RiskLevel = iota // 低风险
	RiskMedium                  // 中风险
	RiskHigh                    // 高风险
)

// RiskResult 风险评估结果
type RiskResult struct {
	Score           int        `json:"score"`
	Level           RiskLevel  `json:"level"`
	IsTrustedDevice bool       `json:"is_trusted_device"`
	FailCount       int        `json:"fail_count"`
	IPUnknown       bool       `json:"ip_unknown"`
	DeviceUnknown   bool       `json:"device_unknown"`
	GeoAbnormal     bool       `json:"geo_abnormal"`
	GeoCountryCode  string     `json:"geo_country_code,omitempty"`
	TimeAbnormal    bool       `json:"time_abnormal"`
	NextStep        string     `json:"next_step"`
	RequiredCodes   []CodeType `json:"required_codes"`
}

// CodeType 验证码类型
type CodeType string

const (
	CodeTypeSMS    CodeType = "sms"
	CodeTypeEmail  CodeType = "email"
	CodeTypeTOTP   CodeType = "totp"
	CodeTypeBackup CodeType = "backup"
)

// DeviceTrustRepo 设备信任仓库接口（导出）
type DeviceTrustRepo interface {
	IsTrustedDevice(ctx context.Context, userID int64, deviceHash string) (bool, error)
	GetTrustLevel(ctx context.Context, userID int64, deviceHash string) (int, error)
	AddTrustedDevice(ctx context.Context, userID int64, deviceHash, ip, ua string, trustLevel int) error
	AddTrustedDeviceWithTTL(ctx context.Context, userID int64, deviceHash, ip, ua string, trustLevel int, ttl time.Duration) error
}
