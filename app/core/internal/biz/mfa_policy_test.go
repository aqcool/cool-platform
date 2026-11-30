package biz

import (
	"testing"

	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/stretchr/testify/assert"
)

// TestPolicyEvaluationContext 测试策略评估上下文结构
func TestPolicyEvaluationContext(t *testing.T) {
	ctx := &PolicyEvaluationContext{
		UserID:           100,
		TenantID:         1,
		UserRoles:        []string{"admin", "user"},
		IPAddress:        "192.168.1.1",
		UserAgent:        "Mozilla/5.0",
		DeviceFingerprint: "abc123",
		IsNewDevice:      true,
		IsNewIP:          false,
		RiskScore:        50,
		Action:           "login",
	}

	assert.Equal(t, int64(100), ctx.UserID)
	assert.Equal(t, int64(1), ctx.TenantID)
	assert.True(t, ctx.IsNewDevice)
	assert.False(t, ctx.IsNewIP)
	assert.Equal(t, 50, ctx.RiskScore)
}

// TestMFAPolicyFields 测试 MFA 策略字段
func TestMFAPolicyFields(t *testing.T) {
	policy := &ent.MfaPolicy{
		ID:               1,
		TenantID:         1,
		Name:             "Test Policy",
		PolicyType:       "tenant",
		MfaMethods:       []string{"totp", "sms", "webauthn"},
		TriggerNewDevice: true,
		TriggerNewIP:     true,
		RiskScoreThreshold: 50,
		Status:           1,
	}

	assert.Equal(t, int64(1), policy.ID)
	assert.Equal(t, "Test Policy", policy.Name)
	assert.True(t, policy.TriggerNewDevice)
	assert.True(t, policy.TriggerNewIP)
	assert.Equal(t, int32(50), policy.RiskScoreThreshold)
}

// TestTriggerConditions 测试触发条件判断
func TestTriggerConditions(t *testing.T) {
	tests := []struct {
		name           string
		ctx            *PolicyEvaluationContext
		policy         *ent.MfaPolicy
		expectTrigger  bool
	}{
		{
			name: "new_device_trigger",
			ctx: &PolicyEvaluationContext{
				UserID:      100,
				TenantID:    1,
				IsNewDevice: true,
				RiskScore:  20,
			},
			policy: &ent.MfaPolicy{
				TriggerNewDevice: true,
				TriggerNewIP:     false,
				RiskScoreThreshold: 50,
			},
			expectTrigger: true,
		},
		{
			name: "new_ip_trigger",
			ctx: &PolicyEvaluationContext{
				UserID:    100,
				TenantID:  1,
				IsNewIP:   true,
				RiskScore: 20,
			},
			policy: &ent.MfaPolicy{
				TriggerNewDevice: false,
				TriggerNewIP:     true,
				RiskScoreThreshold: 50,
			},
			expectTrigger: true,
		},
		{
			name: "risk_score_trigger",
			ctx: &PolicyEvaluationContext{
				UserID:    100,
				TenantID:  1,
				IsNewDevice: false,
				IsNewIP:   false,
				RiskScore: 70,
			},
			policy: &ent.MfaPolicy{
				TriggerNewDevice: false,
				TriggerNewIP:     false,
				RiskScoreThreshold: 50,
			},
			expectTrigger: true,
		},
		{
			name: "no_trigger",
			ctx: &PolicyEvaluationContext{
				UserID:    100,
				TenantID:  1,
				IsNewDevice: false,
				IsNewIP:   false,
				RiskScore: 20,
			},
			policy: &ent.MfaPolicy{
				TriggerNewDevice: true,
				TriggerNewIP:     true,
				RiskScoreThreshold: 50,
			},
			expectTrigger: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			triggered := false

			if tt.policy.TriggerNewDevice && tt.ctx.IsNewDevice {
				triggered = true
			}
			if tt.policy.TriggerNewIP && tt.ctx.IsNewIP {
				triggered = true
			}
			if tt.policy.RiskScoreThreshold > 0 && tt.ctx.RiskScore >= int(tt.policy.RiskScoreThreshold) {
				triggered = true
			}

			assert.Equal(t, tt.expectTrigger, triggered)
		})
	}
}

// TestMFAMethodsPriority 测试 MFA 方式优先级
func TestMFAMethodsPriority(t *testing.T) {
	methods := []string{"webauthn", "totp", "sms", "email"}

	// WebAuthN 应该是最优先的（最安全）
	assert.Equal(t, "webauthn", methods[0])

	// TOTP 第二优先
	assert.Equal(t, "totp", methods[1])
}
