package biz

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/risk"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/utility/utils"
)

// ==================== 风险评估器 ====================

// RiskStateStore 登录风险评估状态存储接口
type RiskStateStore interface {
	GetFailCount(ctx context.Context, userID int64) (int, error)
	IncrementFailCount(ctx context.Context, userID int64, ttl time.Duration) error
	ClearFailCount(ctx context.Context, userID int64) error
	HasKnownIP(ctx context.Context, userID int64, ip string) (bool, error)
	AddKnownIP(ctx context.Context, userID int64, ip string, ttl time.Duration) error
	GetLastGeo(ctx context.Context, userID int64) (string, bool, error)
	SetLastGeo(ctx context.Context, userID int64, geoData string, ttl time.Duration) error
}

// RiskAssessor 风险评估器
type RiskAssessor struct {
	store           RiskStateStore
	deviceTrustRepo risk.DeviceTrustRepo
	geoipService    *utils.GeoIPService
	maxFailCount    int
	trustDays       int
}

// NewRiskAssessor 创建风险评估器
func NewRiskAssessor(
	store RiskStateStore,
	deviceTrustRepo risk.DeviceTrustRepo,
	geoipService *utils.GeoIPService,
	maxFailCount int,
	trustDays int,
) *RiskAssessor {
	return &RiskAssessor{
		store:           store,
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
) (*risk.RiskResult, error) {
	slog.Info(fmt.Sprintf("[RiskAssessor] Start: userID=%d, ip=%s, ua=%s, fp=%s", userID, ip, userAgent, fingerprint))
	result := &risk.RiskResult{
		Score: 0,
	}

	// 1. 检查登录失败次数（权重30%）
	slog.Info("[RiskAssessor] Step 1: Checking fail count")
	failCount, err := ra.getFailCount(ctx, userID)
	if err != nil {
		slog.Error(fmt.Sprintf("[RiskAssessor] getFailCount error: %v", err))
		return nil, err
	}
	result.FailCount = failCount
	if failCount > 0 {
		failScore := int(math.Min(float64(failCount)*10, 30))
		result.Score += failScore
	}
	slog.Info(fmt.Sprintf("[RiskAssessor] Fail count: %d, score: %d", failCount, result.Score))

	// 2. 检查IP是否常用（权重25%）
	slog.Info("[RiskAssessor] Step 2: Checking IP")
	ipUnknown, err := ra.isUnknownIP(ctx, userID, ip)
	if err != nil {
		slog.Error(fmt.Sprintf("[RiskAssessor] isUnknownIP error: %v", err))
		return nil, err
	}
	result.IPUnknown = ipUnknown
	if ipUnknown {
		result.Score += 25
	}
	slog.Info(fmt.Sprintf("[RiskAssessor] IP unknown: %v, score: %d", ipUnknown, result.Score))

	// 3. 检查设备是否信任（权重20%）
	slog.Info("[RiskAssessor] Step 3: Checking device trust")
	if ra.deviceTrustRepo != nil {
		deviceHash := ra.generateDeviceHash(ip, userAgent, fingerprint)
		isTrusted, err := ra.deviceTrustRepo.IsTrustedDevice(ctx, userID, deviceHash)
		if err != nil {
			slog.Error(fmt.Sprintf("[RiskAssessor] IsTrustedDevice error: %v", err))
			return nil, err
		}
		result.IsTrustedDevice = isTrusted
		result.DeviceUnknown = !isTrusted
		if !isTrusted {
			result.Score += 20
		}
		slog.Info(fmt.Sprintf("[RiskAssessor] Device trusted: %v, score: %d", isTrusted, result.Score))
	} else {
		slog.Warn("[RiskAssessor] deviceTrustRepo is nil")
		result.DeviceUnknown = true
		result.Score += 20
	}

	// 4. 检查地理位置异常（权重15%）
	slog.Info("[RiskAssessor] Step 4: Checking geo location")
	geoAbnormal, countryCode, err := ra.checkGeoAbnormal(ctx, userID, ip)
	if err != nil {
		slog.Error(fmt.Sprintf("[RiskAssessor] checkGeoAbnormal error: %v", err))
		return nil, err
	}
	result.GeoAbnormal = geoAbnormal
	result.GeoCountryCode = countryCode
	if geoAbnormal {
		result.Score += 15
	}
	slog.Info(fmt.Sprintf("[RiskAssessor] Geo abnormal: %v, score: %d", geoAbnormal, result.Score))

	// 5. 检查时间异常（权重10%）
	slog.Info("[RiskAssessor] Step 5: Checking time")
	timeAbnormal := ra.checkTimeAbnormal(ctx, userID)
	result.TimeAbnormal = timeAbnormal
	if timeAbnormal {
		result.Score += 10
	}
	slog.Info(fmt.Sprintf("[RiskAssessor] Time abnormal: %v, score: %d", timeAbnormal, result.Score))

	// 确定风险等级和下一步
	result.Level = ra.calculateRiskLevel(result.Score)
	result.NextStep = ra.determineNextStep(result)
	result.RequiredCodes = ra.determineRequiredCodes(result)

	slog.Info(fmt.Sprintf("[RiskAssessor] Final result: level=%v, nextStep=%s, score=%d", result.Level, result.NextStep, result.Score))
	return result, nil
}

// calculateRiskLevel 计算风险等级
func (ra *RiskAssessor) calculateRiskLevel(score int) risk.RiskLevel {
	if score <= 30 {
		return risk.RiskLow
	} else if score <= 60 {
		return risk.RiskMedium
	}
	return risk.RiskHigh
}

// determineNextStep 确定下一步验证方式
func (ra *RiskAssessor) determineNextStep(result *risk.RiskResult) string {
	switch result.Level {
	case risk.RiskLow:
		return "password"
	case risk.RiskMedium:
		return "captcha"
	case risk.RiskHigh:
		if len(result.RequiredCodes) > 0 {
			if result.RequiredCodes[0] == risk.CodeTypeSMS {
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
func (ra *RiskAssessor) determineRequiredCodes(result *risk.RiskResult) []risk.CodeType {
	if result.Level == risk.RiskHigh {
		// 高风险需要邮箱或短信验证
		if result.IPUnknown || result.GeoAbnormal {
			return []risk.CodeType{risk.CodeTypeSMS, risk.CodeTypeEmail}
		}
	}
	return []risk.CodeType{}
}

// getFailCount 获取登录失败次数
func (ra *RiskAssessor) getFailCount(ctx context.Context, userID int64) (int, error) {
	return ra.store.GetFailCount(ctx, userID)
}

// isUnknownIP 检查是否是未知IP
func (ra *RiskAssessor) isUnknownIP(ctx context.Context, userID int64, ip string) (bool, error) {
	exists, err := ra.store.HasKnownIP(ctx, userID, ip)
	if err != nil {
		return true, err
	}
	return !exists, nil
}

// checkGeoAbnormal 检查地理位置异常并返回当前国家码
func (ra *RiskAssessor) checkGeoAbnormal(ctx context.Context, userID int64, ip string) (bool, string, error) {
	if ra.geoipService == nil {
		return false, "", nil
	}

	// 查询当前IP的地理位置
	location, err := ra.geoipService.Lookup(ip)
	if err != nil {
		return false, "", err
	}

	if location == nil {
		return false, "", nil
	}

	// 获取用户上次登录的地理位置
	lastGeo, found, err := ra.store.GetLastGeo(ctx, userID)
	if err != nil {
		return false, location.CountryCode, err
	}
	geoData := fmt.Sprintf("%s,%s,%s", location.CountryCode, location.City, ip)
	if !found {
		_ = ra.store.SetLastGeo(ctx, userID, geoData, 90*24*time.Hour)
		return false, location.CountryCode, nil
	}

	prevCountry := strings.TrimSpace(strings.SplitN(lastGeo, ",", 2)[0])
	abnormal := prevCountry != "" && location.CountryCode != "" && !strings.EqualFold(prevCountry, location.CountryCode)

	_ = ra.store.SetLastGeo(ctx, userID, geoData, 90*24*time.Hour)

	return abnormal, location.CountryCode, nil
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
	return ra.RecordSuccessWithTrustDays(ctx, userID, ip, userAgent, fingerprint, rememberDevice, ra.trustDays)
}

// RecordSuccessWithTrustDays 记录登录成功，并按配置的信任天数持久化可信设备。
func (ra *RiskAssessor) RecordSuccessWithTrustDays(
	ctx context.Context,
	userID int64,
	ip string,
	userAgent string,
	fingerprint string,
	rememberDevice bool,
	trustDays int,
) error {
	if ip != "" && ra.store != nil {
		_ = ra.store.AddKnownIP(ctx, userID, ip, 90*24*time.Hour)
	}

	if rememberDevice && trustDays > 0 && ra.deviceTrustRepo != nil {
		deviceHash := ra.generateDeviceHash(ip, userAgent, fingerprint)
		trustLevel := 50
		ttl := time.Duration(trustDays) * 24 * time.Hour
		if err := ra.deviceTrustRepo.AddTrustedDeviceWithTTL(ctx, userID, deviceHash, ip, userAgent, trustLevel, ttl); err != nil {
			return err
		}
	}

	return nil
}

// RecordFail 记录登录失败
func (ra *RiskAssessor) RecordFail(ctx context.Context, userID int64) error {
	return ra.store.IncrementFailCount(ctx, userID, 24*time.Hour) // 24小时后重置
}

// ClearFail 清除失败记录
func (ra *RiskAssessor) ClearFail(ctx context.Context, userID int64) error {
	return ra.store.ClearFailCount(ctx, userID)
}

// ==================== 设备信任接口 ====================

// DeviceTrustRepo 设备信任仓库接口（风险评估用，定义在 internal/infra/risk）
type DeviceTrustRepo = risk.DeviceTrustRepo

// TrustedDevice 信任设备领域模型
type TrustedDevice struct {
	ID         int64
	DeviceName string
	IPAddress  string
	UserAgent  string
	TrustLevel int
	LastUsedAt int64
	ExpiresAt  int64
}

// DeviceTrustQuery 设备信任查询接口（AuthUsecase 用于管理信任设备）
type DeviceTrustQuery interface {
	ListTrustedDevices(ctx context.Context, userID int64) ([]*ent.DeviceTrust, error)
	RemoveTrustedDevice(ctx context.Context, userID, deviceID int64) error
}
