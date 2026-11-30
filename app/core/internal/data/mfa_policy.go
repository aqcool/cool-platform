package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/mfapolicy"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/yitter/idgenerator-go/idgen"
)

// MfaPolicyRepo MFA 策略仓库
type MfaPolicyRepo struct {
	data   *Data
	logger *log.Helper
}

// NewMfaPolicyRepo 创建 MFA 策略仓库
func NewMfaPolicyRepo(data *Data, logger log.Logger) *MfaPolicyRepo {
	return &MfaPolicyRepo{
		data:   data,
		logger: log.NewHelper(logger),
	}
}

// Create 创建策略
func (r *MfaPolicyRepo) Create(ctx context.Context, policy *ent.MfaPolicy) (*ent.MfaPolicy, error) {
	if policy.ID == 0 {
		policy.ID = idgen.NextId()
	}
	now := time.Now()
	create := r.data.db.MfaPolicy.Create().
		SetID(policy.ID).
		SetTenantID(policy.TenantID).
		SetName(policy.Name).
		SetPolicyType(policy.PolicyType).
		SetMfaMethods(policy.MfaMethods).
		SetTriggerNewDevice(policy.TriggerNewDevice).
		SetTriggerNewIP(policy.TriggerNewIP).
		SetTriggerGeoAnomaly(policy.TriggerGeoAnomaly).
		SetRiskScoreThreshold(policy.RiskScoreThreshold).
		SetTriggerSensitiveAction(policy.TriggerSensitiveAction).
		SetSessionTimeoutMinutes(policy.SessionTimeoutMinutes).
		SetDeviceTrustDays(policy.DeviceTrustDays).
		SetPriority(policy.Priority).
		SetStatus(policy.Status).
		SetCreatedAt(now).
		SetUpdatedAt(now)

	// Optional fields
	if policy.Description != nil {
		create.SetDescription(*policy.Description)
	}
	if policy.TargetUserID != nil {
		create.SetTargetUserID(*policy.TargetUserID)
	}
	if len(policy.TargetRoles) > 0 {
		create.SetTargetRoles(policy.TargetRoles)
	}
	if len(policy.IPWhitelist) > 0 {
		create.SetIPWhitelist(policy.IPWhitelist)
	}
	if len(policy.IPBlacklist) > 0 {
		create.SetIPBlacklist(policy.IPBlacklist)
	}
	if len(policy.AllowedCountries) > 0 {
		create.SetAllowedCountries(policy.AllowedCountries)
	}
	if len(policy.SensitiveActions) > 0 {
		create.SetSensitiveActions(policy.SensitiveActions)
	}
	if policy.TimeWindow != nil {
		create.SetTimeWindow(*policy.TimeWindow)
	}
	if len(policy.AllowedWeekdays) > 0 {
		create.SetAllowedWeekdays(policy.AllowedWeekdays)
	}
	if len(policy.ExemptUsers) > 0 {
		create.SetExemptUsers(policy.ExemptUsers)
	}
	if len(policy.ExemptRoles) > 0 {
		create.SetExemptRoles(policy.ExemptRoles)
	}
	if policy.CreatedBy != nil {
		create.SetCreatedBy(*policy.CreatedBy)
	}

	return create.Save(ctx)
}

// Update 更新策略
func (r *MfaPolicyRepo) Update(ctx context.Context, policy *ent.MfaPolicy) (*ent.MfaPolicy, error) {
	update := r.data.db.MfaPolicy.UpdateOneID(policy.ID).
		SetName(policy.Name).
		SetMfaMethods(policy.MfaMethods).
		SetTriggerNewDevice(policy.TriggerNewDevice).
		SetTriggerNewIP(policy.TriggerNewIP).
		SetTriggerGeoAnomaly(policy.TriggerGeoAnomaly).
		SetRiskScoreThreshold(policy.RiskScoreThreshold).
		SetTriggerSensitiveAction(policy.TriggerSensitiveAction).
		SetSessionTimeoutMinutes(policy.SessionTimeoutMinutes).
		SetDeviceTrustDays(policy.DeviceTrustDays).
		SetPriority(policy.Priority).
		SetStatus(policy.Status).
		SetUpdatedAt(time.Now())

	// Optional fields
	if policy.Description != nil {
		update.SetDescription(*policy.Description)
	}
	if len(policy.TargetRoles) > 0 {
		update.SetTargetRoles(policy.TargetRoles)
	}
	if len(policy.IPWhitelist) > 0 {
		update.SetIPWhitelist(policy.IPWhitelist)
	}
	if len(policy.IPBlacklist) > 0 {
		update.SetIPBlacklist(policy.IPBlacklist)
	}
	if len(policy.AllowedCountries) > 0 {
		update.SetAllowedCountries(policy.AllowedCountries)
	}
	if len(policy.SensitiveActions) > 0 {
		update.SetSensitiveActions(policy.SensitiveActions)
	}
	if policy.TimeWindow != nil {
		update.SetTimeWindow(*policy.TimeWindow)
	}
	if len(policy.AllowedWeekdays) > 0 {
		update.SetAllowedWeekdays(policy.AllowedWeekdays)
	}
	if len(policy.ExemptUsers) > 0 {
		update.SetExemptUsers(policy.ExemptUsers)
	}
	if len(policy.ExemptRoles) > 0 {
		update.SetExemptRoles(policy.ExemptRoles)
	}

	return update.Save(ctx)
}

// FindByID 根据ID查找
func (r *MfaPolicyRepo) FindByID(ctx context.Context, id int64) (*ent.MfaPolicy, error) {
	return r.data.db.MfaPolicy.Query().
		Where(mfapolicy.IDEQ(id)).
		Only(ctx)
}

// ListByTenant 列出租户所有策略
func (r *MfaPolicyRepo) ListByTenant(ctx context.Context, tenantID int64) ([]*ent.MfaPolicy, error) {
	query := r.data.db.MfaPolicy.Query()
	if tenantID > 0 {
		query.Where(mfapolicy.Or(
			mfapolicy.TenantIDEQ(tenantID),
			mfapolicy.TenantIDEQ(0), // 包含全局策略
		))
	}
	return query.
		Where(mfapolicy.StatusEQ(1)).
		Order(ent.Desc(mfapolicy.FieldPriority)).
		All(ctx)
}

// ListActivePolicies 列出所有启用的策略（用于评估）
func (r *MfaPolicyRepo) ListActivePolicies(ctx context.Context, tenantID int64) ([]*ent.MfaPolicy, error) {
	return r.data.db.MfaPolicy.Query().
		Where(
			mfapolicy.StatusEQ(1),
			mfapolicy.Or(
				mfapolicy.TenantIDEQ(tenantID),
				mfapolicy.TenantIDEQ(0),
			),
		).
		Order(ent.Desc(mfapolicy.FieldPriority)).
		All(ctx)
}

// Delete 删除策略
func (r *MfaPolicyRepo) Delete(ctx context.Context, id int64) error {
	return r.data.db.MfaPolicy.DeleteOneID(id).Exec(ctx)
}

// UpdateStatus 更新状态
func (r *MfaPolicyRepo) UpdateStatus(ctx context.Context, id int64, status int32) error {
	return r.data.db.MfaPolicy.UpdateOneID(id).
		SetStatus(status).
		SetUpdatedAt(time.Now()).
		Exec(ctx)
}