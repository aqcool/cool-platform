package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// MfaPolicyService MFA 策略管理服务
type MfaPolicyService struct {
	usecase *biz.MfaPolicyUsecase
	log     *log.Helper
}

// NewMfaPolicyService 创建 MFA 策略服务
func NewMfaPolicyService(usecase *biz.MfaPolicyUsecase, logger log.Logger) *MfaPolicyService {
	return &MfaPolicyService{
		usecase: usecase,
		log:     log.NewHelper(logger),
	}
}

// CreatePolicy 创建策略
func (s *MfaPolicyService) CreatePolicy(ctx context.Context, req *v1.CreatePolicyRequest) (*v1.Policy, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	policy := &ent.MfaPolicy{
		TenantID:               req.TenantId,
		Name:                   req.Name,
		PolicyType:             req.PolicyType,
		MfaMethods:             req.MfaMethods,
		TriggerNewDevice:       req.TriggerNewDevice,
		TriggerNewIP:           req.TriggerNewIp,
		TriggerGeoAnomaly:      req.TriggerGeoAnomaly,
		RiskScoreThreshold:     req.RiskScoreThreshold,
		TriggerSensitiveAction: req.TriggerSensitiveAction,
		SessionTimeoutMinutes:  req.SessionTimeoutMinutes,
		DeviceTrustDays:        req.DeviceTrustDays,
		Priority:               req.Priority,
		Status:                 1,
		CreatedBy:              &a.UserID,
	}

	if req.Description != "" {
		policy.Description = &req.Description
	}
	if req.TargetUserId > 0 {
		policy.TargetUserID = &req.TargetUserId
	}
	if len(req.TargetRoles) > 0 {
		policy.TargetRoles = req.TargetRoles
	}
	if len(req.IpWhitelist) > 0 {
		policy.IPWhitelist = req.IpWhitelist
	}
	if len(req.IpBlacklist) > 0 {
		policy.IPBlacklist = req.IpBlacklist
	}
	if len(req.AllowedCountries) > 0 {
		policy.AllowedCountries = req.AllowedCountries
	}
	if len(req.SensitiveActions) > 0 {
		policy.SensitiveActions = req.SensitiveActions
	}
	if req.TimeWindow != "" {
		policy.TimeWindow = &req.TimeWindow
	}
	if len(req.AllowedWeekdays) > 0 {
		policy.AllowedWeekdays = convertInt32ToInt(req.AllowedWeekdays)
	}
	if len(req.ExemptUsers) > 0 {
		policy.ExemptUsers = req.ExemptUsers
	}
	if len(req.ExemptRoles) > 0 {
		policy.ExemptRoles = req.ExemptRoles
	}

	created, err := s.usecase.CreatePolicy(ctx, policy)
	if err != nil {
		return nil, err
	}

	return s.policyToProto(created), nil
}

// UpdatePolicy 更新策略
func (s *MfaPolicyService) UpdatePolicy(ctx context.Context, req *v1.UpdatePolicyRequest) (*v1.Policy, error) {
	existing, err := s.usecase.GetPolicy(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	// 更新字段
	existing.Name = req.Name
	existing.MfaMethods = req.MfaMethods
	existing.TriggerNewDevice = req.TriggerNewDevice
	existing.TriggerNewIP = req.TriggerNewIp
	existing.TriggerGeoAnomaly = req.TriggerGeoAnomaly
	existing.RiskScoreThreshold = req.RiskScoreThreshold
	existing.TriggerSensitiveAction = req.TriggerSensitiveAction
	existing.SessionTimeoutMinutes = req.SessionTimeoutMinutes
	existing.DeviceTrustDays = req.DeviceTrustDays
	existing.Priority = req.Priority
	existing.Status = req.Status

	if req.Description != "" {
		existing.Description = &req.Description
	}
	if len(req.TargetRoles) > 0 {
		existing.TargetRoles = req.TargetRoles
	}
	if len(req.IpWhitelist) > 0 {
		existing.IPWhitelist = req.IpWhitelist
	}
	if len(req.IpBlacklist) > 0 {
		existing.IPBlacklist = req.IpBlacklist
	}
	if len(req.AllowedCountries) > 0 {
		existing.AllowedCountries = req.AllowedCountries
	}
	if len(req.SensitiveActions) > 0 {
		existing.SensitiveActions = req.SensitiveActions
	}
	if req.TimeWindow != "" {
		existing.TimeWindow = &req.TimeWindow
	}
	if len(req.AllowedWeekdays) > 0 {
		existing.AllowedWeekdays = convertInt32ToInt(req.AllowedWeekdays)
	}
	if len(req.ExemptUsers) > 0 {
		existing.ExemptUsers = req.ExemptUsers
	}
	if len(req.ExemptRoles) > 0 {
		existing.ExemptRoles = req.ExemptRoles
	}

	updated, err := s.usecase.UpdatePolicy(ctx, existing)
	if err != nil {
		return nil, err
	}

	return s.policyToProto(updated), nil
}

// GetPolicy 获取策略
func (s *MfaPolicyService) GetPolicy(ctx context.Context, req *v1.GetPolicyRequest) (*v1.Policy, error) {
	policy, err := s.usecase.GetPolicy(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return s.policyToProto(policy), nil
}

// ListPolicies 列出策略
func (s *MfaPolicyService) ListPolicies(ctx context.Context, req *v1.ListPoliciesRequest) (*v1.ListPoliciesResponse, error) {
	tenantID := req.TenantId
	if tenantID == 0 {
		a, ok := auth.FromContext(ctx)
		if ok {
			tenantID = a.TenantID
		}
	}

	policies, err := s.usecase.ListPolicies(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	result := make([]*v1.Policy, len(policies))
	for i, p := range policies {
		result[i] = s.policyToProto(p)
	}

	return &v1.ListPoliciesResponse{
		Policies: result,
		Total:    int32(len(result)),
	}, nil
}

// DeletePolicy 删除策略
func (s *MfaPolicyService) DeletePolicy(ctx context.Context, req *v1.DeletePolicyRequest) (*emptypb.Empty, error) {
	if err := s.usecase.DeletePolicy(ctx, req.Id); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// EnablePolicy 启用策略
func (s *MfaPolicyService) EnablePolicy(ctx context.Context, req *v1.EnablePolicyRequest) (*v1.Policy, error) {
	if err := s.usecase.EnablePolicy(ctx, req.Id); err != nil {
		return nil, err
	}

	policy, err := s.usecase.GetPolicy(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return s.policyToProto(policy), nil
}

// DisablePolicy 禁用策略
func (s *MfaPolicyService) DisablePolicy(ctx context.Context, req *v1.DisablePolicyRequest) (*v1.Policy, error) {
	if err := s.usecase.DisablePolicy(ctx, req.Id); err != nil {
		return nil, err
	}

	policy, err := s.usecase.GetPolicy(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return s.policyToProto(policy), nil
}

// EvaluatePolicy 评估策略
func (s *MfaPolicyService) EvaluatePolicy(ctx context.Context, req *v1.EvaluatePolicyRequest) (*v1.EvaluatePolicyResponse, error) {
	evalCtx := &biz.PolicyEvaluationContext{
		UserID:            req.UserId,
		TenantID:          req.TenantId,
		UserRoles:         req.UserRoles,
		IPAddress:         req.IpAddress,
		UserAgent:         req.UserAgent,
		DeviceFingerprint: req.DeviceFingerprint,
		IsNewDevice:       req.IsNewDevice,
		IsNewIP:           req.IsNewIp,
		RiskScore:        int(req.RiskScore),
		Action:           req.Action,
	}

	result, err := s.usecase.EvaluatePolicy(ctx, evalCtx)
	if err != nil {
		return nil, err
	}

	return &v1.EvaluatePolicyResponse{
		RequireMfa:    result.RequireMFA,
		MfaMethods:    result.MfaMethods,
		TriggerReason: result.TriggerReason,
		RiskLevel:     string(result.RiskLevel),
	}, nil
}

// policyToProto 转换策略到 Proto
func (s *MfaPolicyService) policyToProto(p *ent.MfaPolicy) *v1.Policy {
	proto := &v1.Policy{
		Id:                     p.ID,
		TenantId:               p.TenantID,
		Name:                   p.Name,
		PolicyType:             p.PolicyType,
		MfaMethods:             p.MfaMethods,
		TriggerNewDevice:       p.TriggerNewDevice,
		TriggerNewIp:           p.TriggerNewIP,
		TriggerGeoAnomaly:      p.TriggerGeoAnomaly,
		RiskScoreThreshold:     p.RiskScoreThreshold,
		TriggerSensitiveAction: p.TriggerSensitiveAction,
		SessionTimeoutMinutes:  p.SessionTimeoutMinutes,
		DeviceTrustDays:        p.DeviceTrustDays,
		Priority:               p.Priority,
		Status:                 p.Status,
		IpWhitelist:            p.IPWhitelist,
		IpBlacklist:            p.IPBlacklist,
		AllowedCountries:       p.AllowedCountries,
		SensitiveActions:       p.SensitiveActions,
		ExemptUsers:            p.ExemptUsers,
		ExemptRoles:            p.ExemptRoles,
		CreatedAt:              timestamppb.New(p.CreatedAt),
		UpdatedAt:              timestamppb.New(p.UpdatedAt),
	}

	if p.Description != nil {
		proto.Description = *p.Description
	}
	if p.TargetUserID != nil {
		proto.TargetUserId = *p.TargetUserID
	}
	if p.TimeWindow != nil {
		proto.TimeWindow = *p.TimeWindow
	}
	if p.CreatedBy != nil {
		proto.CreatedBy = *p.CreatedBy
	}
	if len(p.TargetRoles) > 0 {
		proto.TargetRoles = p.TargetRoles
	}
	if len(p.AllowedWeekdays) > 0 {
		proto.AllowedWeekdays = convertIntToInt32(p.AllowedWeekdays)
	}

	return proto
}

func convertInt32ToInt(in []int32) []int {
	result := make([]int, len(in))
	for i, v := range in {
		result[i] = int(v)
	}
	return result
}

func convertIntToInt32(in []int) []int32 {
	result := make([]int32, len(in))
	for i, v := range in {
		result[i] = int32(v)
	}
	return result
}