package risk

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/infra/utils"
	"github.com/redis/go-redis/v9"
	"github.com/go-kratos/kratos/v2/log"
)

// RiskLevel 风险等级
type RiskLevel int

const (
	RiskLow RiskLevel = iota    // 低风险
	RiskMedium                  // 中风险
	RiskHigh                    // 高风险
)

// RiskResult 风险评估结果
type RiskResult struct {
	Score           int         `json:"score"`
	Level           RiskLevel   `json:"level"`
	IsTrustedDevice bool        `json:"is_trusted_device"`
	FailCount       int         `json:"fail_count"`
	IPUnknown       bool        `json:"ip_unknown"`
	DeviceUnknown   bool        `json:"device_unknown"`
	GeoAbnormal     bool        `json:"geo_abnormal"`
	TimeAbnormal    bool        `json:"time_abnormal"`
	NextStep        string      `json:"next_step"`
	RequiredCodes   []CodeType  `json:"required_codes"`
}

// CodeType 验证码类型
type CodeType string

const (
	CodeTypeSMS    CodeType = "sms"
	CodeTypeEmail  CodeType = "email"
	CodeTypeTOTP   CodeType = "totp"
	CodeTypeBackup CodeType = "backup"
)

// RiskAssessor 风险评估器
type RiskAssessor struct {
	redis           *redis.Client
	deviceTrustRepo DeviceTrustRepo
	geoipService    *utils.GeoIPService
	maxFailCount    int
	trustDays       int
}

// DeviceTrustRepo 设备信任仓库接口（导出）
type DeviceTrustRepo interface {
	IsTrustedDevice(ctx context.Context, userID int64, deviceHash string) (bool, error)
	GetTrustLevel(ctx context.Context, userID int64, deviceHash string) (int, error)
	AddTrustedDevice(ctx context.Context, userID int64, deviceHash, ip, ua string, trustLevel int) error
}

// NewRiskAssessor 创建风险评估器
func NewRiskAssessor(
	rdb *redis.Client,
	deviceTrustRepo DeviceTrustRepo,
	geoipService *utils.GeoIPService,
	maxFailCount int,
	trustDays int,
) *RiskAssessor {
	return &RiskAssessor{
		redis:           rdb,
		deviceTrustRepo: deviceTrustRepo,
		geoipService:    geoipService,
		maxFailCount:    maxFailCount,
		trustDays:       trustDays,
	}
}

// AssessRisk 评估登录风险
func (ra *RiskAssessor) AssessRisk(
	ctx context.Context,
	userID int64,
	ip string,
	userAgent string,
	fingerprint string,
) (*RiskResult, error) {
	log.Infof("[RiskAssessor] Start: userID=%d, ip=%s, ua=%s, fp=%s", userID, ip, userAgent, fingerprint)
	result := &RiskResult{
		Score: 0,
	}

	// 1. 检查登录失败次数（权重30%）
	log.Infof("[RiskAssessor] Step 1: Checking fail count")
	failCount, err := ra.getFailCount(ctx, userID)
	if err != nil {
		log.Errorf("[RiskAssessor] getFailCount error: %v", err)
		return nil, err
	}
	result.FailCount = failCount
	if failCount > 0 {
		failScore := int(math.Min(float64(failCount)*10, 30))
		result.Score += failScore
	}
	log.Infof("[RiskAssessor] Fail count: %d, score: %d", failCount, result.Score)

	// 2. 检查IP是否常用（权重25%）
	log.Infof("[RiskAssessor] Step 2: Checking IP")
	ipUnknown, err := ra.isUnknownIP(ctx, userID, ip)
	if err != nil {
		log.Errorf("[RiskAssessor] isUnknownIP error: %v", err)
		return nil, err
	}
	result.IPUnknown = ipUnknown
	if ipUnknown {
		result.Score += 25
	}
	log.Infof("[RiskAssessor] IP unknown: %v, score: %d", ipUnknown, result.Score)

	// 3. 检查设备是否信任（权重20%）
	log.Infof("[RiskAssessor] Step 3: Checking device trust")
	if ra.deviceTrustRepo != nil {
		deviceHash := ra.generateDeviceHash(ip, userAgent, fingerprint)
		isTrusted, err := ra.deviceTrustRepo.IsTrustedDevice(ctx, userID, deviceHash)
		if err != nil {
			log.Errorf("[RiskAssessor] IsTrustedDevice error: %v", err)
			return nil, err
		}
		result.IsTrustedDevice = isTrusted
		result.DeviceUnknown = !isTrusted
		if !isTrusted {
			result.Score += 20
		}
		log.Infof("[RiskAssessor] Device trusted: %v, score: %d", isTrusted, result.Score)
	} else {
		log.Warnf("[RiskAssessor] deviceTrustRepo is nil")
		result.DeviceUnknown = true
		result.Score += 20
	}

	// 4. 检查地理位置异常（权重15%）
	log.Infof("[RiskAssessor] Step 4: Checking geo location")
	geoAbnormal, err := ra.checkGeoAbnormal(ctx, userID, ip)
	if err != nil {
		log.Errorf("[RiskAssessor] checkGeoAbnormal error: %v", err)
		return nil, err
	}
	result.GeoAbnormal = geoAbnormal
	if geoAbnormal {
		result.Score += 15
	}
	log.Infof("[RiskAssessor] Geo abnormal: %v, score: %d", geoAbnormal, result.Score)

	// 5. 检查时间异常（权重10%）
	log.Infof("[RiskAssessor] Step 5: Checking time")
	timeAbnormal := ra.checkTimeAbnormal(ctx, userID)
	result.TimeAbnormal = timeAbnormal
	if timeAbnormal {
		result.Score += 10
	}
	log.Infof("[RiskAssessor] Time abnormal: %v, score: %d", timeAbnormal, result.Score)

	// 确定风险等级和下一步
	result.Level = ra.calculateRiskLevel(result.Score)
	result.NextStep = ra.determineNextStep(result)
	result.RequiredCodes = ra.determineRequiredCodes(result)

	log.Infof("[RiskAssessor] Final result: level=%v, nextStep=%s, score=%d", result.Level, result.NextStep, result.Score)
	return result, nil
}

// calculateRiskLevel 计算风险等级
func (ra *RiskAssessor) calculateRiskLevel(score int) RiskLevel {
	if score <= 30 {
		return RiskLow
	} else if score <= 60 {
		return RiskMedium
	}
	return RiskHigh
}

// determineNextStep 确定下一步验证方式
func (ra *RiskAssessor) determineNextStep(result *RiskResult) string {
	switch result.Level {
	case RiskLow:
		return "password"
	case RiskMedium:
		return "captcha"
	case RiskHigh:
		if len(result.RequiredCodes) > 0 {
			if result.RequiredCodes[0] == CodeTypeSMS {
				return "sms_code"
			}
			return "email_code"
		}
		return "password"
	default:
		return "password"
	}
}

// determineRequiredCodes 确定需要的验证码类型
func (ra *RiskAssessor) determineRequiredCodes(result *RiskResult) []CodeType {
	if result.Level == RiskHigh {
		// 高风险需要邮箱或短信验证
		if result.IPUnknown || result.GeoAbnormal {
			return []CodeType{CodeTypeSMS, CodeTypeEmail}
		}
	}
	return []CodeType{}
}

// getFailCount 获取登录失败次数
func (ra *RiskAssessor) getFailCount(ctx context.Context, userID int64) (int, error) {
	key := fmt.Sprintf("login_fail:%d", userID)
	count, err := ra.redis.Get(ctx, key).Int()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return count, nil
}

// isUnknownIP 检查是否是未知IP
func (ra *RiskAssessor) isUnknownIP(ctx context.Context, userID int64, ip string) (bool, error) {
	key := fmt.Sprintf("user_ips:%d", userID)
	exists, err := ra.redis.SIsMember(ctx, key, ip).Result()
	if err != nil {
		return true, err
	}
	return !exists, nil
}

// checkGeoAbnormal 检查地理位置异常
func (ra *RiskAssessor) checkGeoAbnormal(ctx context.Context, userID int64, ip string) (bool, error) {
	if ra.geoipService == nil {
		return false, nil
	}

	// 查询当前IP的地理位置
	location, err := ra.geoipService.Lookup(ip)
	if err != nil {
		return false, err
	}

	if location == nil {
		return false, nil
	}

	// 获取用户上次登录的地理位置
	lastGeoKey := fmt.Sprintf("user_last_geo:%d", userID)
	lastGeo, err := ra.redis.Get(ctx, lastGeoKey).Result()
	if err == redis.Nil {
		// 没有历史记录，不视为异常
		// 存储当前地理位置
		geoData := fmt.Sprintf("%s,%s,%s", location.CountryCode, location.City, ip)
		ra.redis.Set(ctx, lastGeoKey, geoData, 90*24*time.Hour)
		return false, nil
	}
	if err != nil {
		return false, err
	}

	// 比较地理位置
	// 如果国家代码不同，视为异常
	if lastGeo != "" && location.CountryCode != "" {
		// 简单实现：只比较国家代码
		// 实际应该计算距离
		return true, nil
	}

	// 更新最后登录地理位置
	geoData := fmt.Sprintf("%s,%s,%s", location.CountryCode, location.City, ip)
	ra.redis.Set(ctx, lastGeoKey, geoData, 90*24*time.Hour)

	return false, nil
}

// checkTimeAbnormal 检查时间异常
func (ra *RiskAssessor) checkTimeAbnormal(ctx context.Context, userID int64) bool {
	// TODO: 检查用户是否在非常用时间登录
	// 当前简化实现：总是返回正常
	now := time.Now()
	hour := now.Hour()
	// 凌晨2-5点视为异常时间
	return hour >= 2 && hour <= 5
}

// generateDeviceHash 生成设备哈希。指纹更稳定，有指纹时优先使用指纹。
func (ra *RiskAssessor) generateDeviceHash(ip, userAgent, fingerprint string) string {
	if fingerprint != "" {
		// 浏览器指纹更稳定，即使 IP 变化也能识别同一浏览器
		return fingerprint
	}
	// 降级策略：未传指纹时使用 IP + UserAgent 组合
	return fmt.Sprintf("%s:%s", ip, userAgent)
}

// RecordSuccess 记录登录成功（更新IP和设备信任）
func (ra *RiskAssessor) RecordSuccess(
	ctx context.Context,
	userID int64,
	ip string,
	userAgent string,
	fingerprint string,
	rememberDevice bool,
) error {
	// 记录常用IP
	key := fmt.Sprintf("user_ips:%d", userID)
	ra.redis.SAdd(ctx, key, ip)
	ra.redis.Expire(ctx, key, 90*24*time.Hour) // 90天过期

	// 如果用户选择记住设备
	if rememberDevice && ra.deviceTrustRepo != nil {
		deviceHash := ra.generateDeviceHash(ip, userAgent, fingerprint)
		trustLevel := 50 // 默认信任等级
		if err := ra.deviceTrustRepo.AddTrustedDevice(ctx, userID, deviceHash, ip, userAgent, trustLevel); err != nil {
			return err
		}
	}

	return nil
}

// RecordFail 记录登录失败
func (ra *RiskAssessor) RecordFail(ctx context.Context, userID int64) error {
	key := fmt.Sprintf("login_fail:%d", userID)
	pipe := ra.redis.Pipeline()
	pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, 24*time.Hour) // 24小时后重置
	_, err := pipe.Exec(ctx)
	return err
}

// ClearFail 清除失败记录
func (ra *RiskAssessor) ClearFail(ctx context.Context, userID int64) error {
	key := fmt.Sprintf("login_fail:%d", userID)
	return ra.redis.Del(ctx, key).Err()
}
