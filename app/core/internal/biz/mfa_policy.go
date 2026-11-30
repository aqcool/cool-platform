package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/infra/utils"
	"github.com/aqcool/cool-platform/app/core/internal/infra/risk"
	"github.com/go-kratos/kratos/v2/log"
)

// MfaPolicyRepo MFA 策略仓库接口
type MfaPolicyRepo interface {
	Create(ctx context.Context, policy *ent.MfaPolicy) (*ent.MfaPolicy, error)
	Update(ctx context.Context, policy *ent.MfaPolicy) (*ent.MfaPolicy, error)
	FindByID(ctx context.Context, id int64) (*ent.MfaPolicy, error)
	ListByTenant(ctx context.Context, tenantID int64) ([]*ent.MfaPolicy, error)
	ListActivePolicies(ctx context.Context, tenantID int64) ([]*ent.MfaPolicy, error)
	Delete(ctx context.Context, id int64) error
	UpdateStatus(ctx context.Context, id int64, status int32) error
}

// PolicyEvaluationContext 策略评估上下文
type PolicyEvaluationContext struct {
	UserID           int64
	TenantID         int64
	UserRoles        []string
	IPAddress        string
	UserAgent        string
	DeviceFingerprint string
	IsNewDevice      bool
	IsNewIP          bool
	GeoLocation      *utils.Location
	RiskScore        int
	Action           string // 当前操作
	SessionAge       time.Duration
	TrustedDeviceAge time.Duration
}

// PolicyEvaluationResult 策略评估结果
type PolicyEvaluationResult struct {
	RequireMFA       bool
	MfaMethods       []string
	TriggerReason    string
	MatchingPolicy   *ent.MfaPolicy
	RiskLevel        risk.RiskLevel
}

// MfaPolicyUsecase MFA 策略业务逻辑
type MfaPolicyUsecase struct {
	policyRepo      MfaPolicyRepo
	deviceTrustRepo DeviceTrustManager
	geoipService    *utils.GeoIPService
	logger          *log.Helper
}

// NewMfaPolicyUsecase 创建 MFA 策略业务逻辑
func NewMfaPolicyUsecase(
	policyRepo MfaPolicyRepo,
	deviceTrustRepo DeviceTrustManager,
	geoipService *utils.GeoIPService,
	logger log.Logger,
) *MfaPolicyUsecase {
	return &MfaPolicyUsecase{
		policyRepo:      policyRepo,
		deviceTrustRepo: deviceTrustRepo,
		geoipService:    geoipService,
		logger:          log.NewHelper(logger),
	}
}

// EvaluatePolicy 评估是否需要触发 MFA
func (uc *MfaPolicyUsecase) EvaluatePolicy(ctx context.Context, evalCtx *PolicyEvaluationContext) (*PolicyEvaluationResult, error) {
	// 1. 获取所有启用的策略
	policies, err := uc.policyRepo.ListActivePolicies(ctx, evalCtx.TenantID)
	if err != nil {
		return nil, err
	}

	if len(policies) == 0 {
		// 没有策略，默认不需要 MFA
		return &PolicyEvaluationResult{
			RequireMFA: false,
			MfaMethods: []string{"totp"},
			RiskLevel:  risk.RiskLow,
		}, nil
	}

	// 2. 按优先级评估每个策略
	for _, policy := range policies {
		// 检查豁免
		if uc.isExempted(policy, evalCtx) {
			continue
		}

		// 检查策略是否匹配用户/角色
		if !uc.matchesTarget(policy, evalCtx) {
			continue
		}

		// 评估触发条件
		triggered, reason := uc.evaluateTriggers(policy, evalCtx)
		if triggered {
			return &PolicyEvaluationResult{
				RequireMFA:     true,
				MfaMethods:     policy.MfaMethods,
				TriggerReason:  reason,
				MatchingPolicy: policy,
				RiskLevel:      uc.calculateRiskLevel(evalCtx.RiskScore),
			}, nil
		}
	}

	// 3. 所有策略都未触发
	return &PolicyEvaluationResult{
		RequireMFA: false,
		MfaMethods: []string{"totp"},
		RiskLevel:  uc.calculateRiskLevel(evalCtx.RiskScore),
	}, nil
}

// isExempted 检查是否豁免
func (uc *MfaPolicyUsecase) isExempted(policy *ent.MfaPolicy, evalCtx *PolicyEvaluationContext) bool {
	// 检查豁免用户
	for _, exemptUserID := range policy.ExemptUsers {
		if exemptUserID == evalCtx.UserID {
			return true
		}
	}

	// 检查豁免角色
	for _, exemptRole := range policy.ExemptRoles {
		for _, userRole := range evalCtx.UserRoles {
			if userRole == exemptRole {
				return true
			}
		}
	}

	return false
}

// matchesTarget 检查策略是否匹配目标
func (uc *MfaPolicyUsecase) matchesTarget(policy *ent.MfaPolicy, evalCtx *PolicyEvaluationContext) bool {
	switch policy.PolicyType {
	case "global":
		return true
	case "tenant":
		return policy.TenantID == evalCtx.TenantID || policy.TenantID == 0
	case "user":
		return policy.TargetUserID != nil && *policy.TargetUserID == evalCtx.UserID
	case "role":
		if len(policy.TargetRoles) == 0 {
			return false
		}
		for _, targetRole := range policy.TargetRoles {
			for _, userRole := range evalCtx.UserRoles {
				if userRole == targetRole {
					return true
				}
			}
		}
		return false
	default:
		return false
	}
}

// evaluateTriggers 评估触发条件
func (uc *MfaPolicyUsecase) evaluateTriggers(policy *ent.MfaPolicy, evalCtx *PolicyEvaluationContext) (bool, string) {
	// 1. 新设备触发
	if policy.TriggerNewDevice && evalCtx.IsNewDevice {
		if evalCtx.TrustedDeviceAge > time.Duration(policy.DeviceTrustDays)*24*time.Hour {
			return true, "new_device"
		}
	}

	// 2. 新 IP 触发
	if policy.TriggerNewIP && evalCtx.IsNewIP {
		// 检查 IP 白名单
		if !uc.isInWhitelist(policy.IPWhitelist, evalCtx.IPAddress) {
			return true, "new_ip"
		}
	}

	// 3. IP 黑名单触发
	if uc.isInBlacklist(policy.IPBlacklist, evalCtx.IPAddress) {
		return true, "ip_blacklist"
	}

	// 4. 地理位置异常触发
	if policy.TriggerGeoAnomaly && evalCtx.GeoLocation != nil {
		if len(policy.AllowedCountries) > 0 {
			if !uc.isAllowedCountry(policy.AllowedCountries, evalCtx.GeoLocation.CountryCode) {
				return true, "geo_anomaly"
			}
		}
	}

	// 5. 风险评分触发
	if evalCtx.RiskScore >= int(policy.RiskScoreThreshold) {
		return true, fmt.Sprintf("risk_score:%d", evalCtx.RiskScore)
	}

	// 6. 敏感操作触发
	if policy.TriggerSensitiveAction && evalCtx.Action != "" {
		if len(policy.SensitiveActions) > 0 {
			for _, sensitiveAction := range policy.SensitiveActions {
				if evalCtx.Action == sensitiveAction {
					return true, "sensitive_action"
				}
			}
		}
	}

	// 7. 时段限制
	if policy.TimeWindow != nil && *policy.TimeWindow != "" {
		if !uc.isWithinTimeWindow(*policy.TimeWindow) {
			return true, "time_window"
		}
	}

	// 8. 会话超时
	if evalCtx.SessionAge > time.Duration(policy.SessionTimeoutMinutes)*time.Minute {
		return true, "session_timeout"
	}

	return false, ""
}

// isInWhitelist 检查 IP 是否在白名单
func (uc *MfaPolicyUsecase) isInWhitelist(whitelist []string, ip string) bool {
	for _, allowedIP := range whitelist {
		if ip == allowedIP || strings.HasPrefix(ip, allowedIP) {
			return true
		}
	}
	return false
}

// isInBlacklist 检查 IP 是否在黑名单
func (uc *MfaPolicyUsecase) isInBlacklist(blacklist []string, ip string) bool {
	for _, blockedIP := range blacklist {
		if ip == blockedIP || strings.HasPrefix(ip, blockedIP) {
			return true
		}
	}
	return false
}

// isAllowedCountry 检查国家是否允许
func (uc *MfaPolicyUsecase) isAllowedCountry(allowedCountries []string, countryCode string) bool {
	for _, country := range allowedCountries {
		if country == countryCode {
			return true
		}
	}
	return false
}

// isWithinTimeWindow 检查当前时间是否在允许时段内
func (uc *MfaPolicyUsecase) isWithinTimeWindow(timeWindowJSON string) bool {
	var timeWindow struct {
		Start string `json:"start"`
		End   string `json:"end"`
	}
	if err := json.Unmarshal([]byte(timeWindowJSON), &timeWindow); err != nil {
		return true // 解析失败，默认允许
	}

	now := time.Now()
	startTime, _ := time.Parse("15:04", timeWindow.Start)
	endTime, _ := time.Parse("15:04", timeWindow.End)

	currentTime := time.Date(0, 1, 1, now.Hour(), now.Minute(), 0, 0, time.Local)
	startCompare := time.Date(0, 1, 1, startTime.Hour(), startTime.Minute(), 0, 0, time.Local)
	endCompare := time.Date(0, 1, 1, endTime.Hour(), endTime.Minute(), 0, 0, time.Local)

	return currentTime.After(startCompare) && currentTime.Before(endCompare)
}

// calculateRiskLevel 计算风险等级
func (uc *MfaPolicyUsecase) calculateRiskLevel(score int) risk.RiskLevel {
	if score >= 80 {
		return risk.RiskHigh
	} else if score >= 50 {
		return risk.RiskMedium
	}
	return risk.RiskLow
}

// CreatePolicy 创建策略
func (uc *MfaPolicyUsecase) CreatePolicy(ctx context.Context, policy *ent.MfaPolicy) (*ent.MfaPolicy, error) {
	return uc.policyRepo.Create(ctx, policy)
}

// UpdatePolicy 更新策略
func (uc *MfaPolicyUsecase) UpdatePolicy(ctx context.Context, policy *ent.MfaPolicy) (*ent.MfaPolicy, error) {
	return uc.policyRepo.Update(ctx, policy)
}

// GetPolicy 获取策略
func (uc *MfaPolicyUsecase) GetPolicy(ctx context.Context, id int64) (*ent.MfaPolicy, error) {
	return uc.policyRepo.FindByID(ctx, id)
}

// ListPolicies 列出策略
func (uc *MfaPolicyUsecase) ListPolicies(ctx context.Context, tenantID int64) ([]*ent.MfaPolicy, error) {
	return uc.policyRepo.ListByTenant(ctx, tenantID)
}

// DeletePolicy 删除策略
func (uc *MfaPolicyUsecase) DeletePolicy(ctx context.Context, id int64) error {
	return uc.policyRepo.Delete(ctx, id)
}

// EnablePolicy 启用策略
func (uc *MfaPolicyUsecase) EnablePolicy(ctx context.Context, id int64) error {
	return uc.policyRepo.UpdateStatus(ctx, id, 1)
}

// DisablePolicy 禁用策略
func (uc *MfaPolicyUsecase) DisablePolicy(ctx context.Context, id int64) error {
	return uc.policyRepo.UpdateStatus(ctx, id, 0)
}