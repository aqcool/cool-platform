package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	lockoutpolicy "github.com/aqcool/cool-platform/app/core/internal/data/ent/lockoutpolicy"
	"github.com/go-kratos/kratos/v2/log"
)

type lockoutPolicyRepo struct {
	data *Data
	log  *log.Helper
}

func NewLockoutPolicyRepo(data *Data, logger log.Logger) biz.LockoutPolicyRepo {
	return &lockoutPolicyRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *lockoutPolicyRepo) GetByTenantID(ctx context.Context, tenantID int64) (*biz.LockoutPolicy, error) {
	policy, err := r.data.db.LockoutPolicy.Query().
		Where(
			lockoutpolicy.TenantID(tenantID),
			lockoutpolicy.StatusEQ(1),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		// 如果租户没有自定义策略，返回全局策略（tenant_id=0）
		policy, err = r.data.db.LockoutPolicy.Query().
			Where(
				lockoutpolicy.TenantID(0),
				lockoutpolicy.StatusEQ(1),
			).
			Only(ctx)
	}

	if ent.IsNotFound(err) {
		// 没有任何策略，返回默认值
		return biz.DefaultLockoutPolicy(), nil
	}

	if err != nil {
		return nil, err
	}

	return convertEntLockoutPolicy(policy), nil
}

func convertEntLockoutPolicy(p *ent.LockoutPolicy) *biz.LockoutPolicy {
	return &biz.LockoutPolicy{
		ID:                    p.ID,
		TenantID:              p.TenantID,
		MaxPasswordAttempts:   int(p.MaxPasswordAttempts),
		MaxOTPAttempts:        int(p.MaxOtpAttempts),
		LockoutDuration:       int(p.LockoutDuration),
		ShowLockoutFailures:   p.ShowLockoutFailures,
		TarpitMinAttempts:     int(p.TarpitMinAttempts),
		TarpitStepDuration:    int(p.TarpitStepDurationMs),
		TarpitMaxDuration:     int(p.TarpitMaxDurationMs),
		IgnoreUnknownUsernames: p.IgnoreUnknownUsernames,
		CodeCooldownSeconds:    int(p.CodeCooldownSeconds),
		MaxCodesPerHour:        int(p.MaxCodesPerHour),
		Status:                 int(p.Status),
	}
}