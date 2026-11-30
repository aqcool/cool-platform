package biz

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/infra/action"
	"github.com/go-kratos/kratos/v2/log"
)

// AuthHooks 认证流程钩子
type AuthHooks struct {
	actionUc *AuthActionUsecase
	logger   *log.Helper
}

// NewAuthHooks 创建认证钩子
func NewAuthHooks(actionUc *AuthActionUsecase, logger log.Logger) *AuthHooks {
	return &AuthHooks{
		actionUc: actionUc,
		logger:   log.NewHelper(logger),
	}
}

// OnPreLogin 登录前触发
func (h *AuthHooks) OnPreLogin(ctx context.Context, userID, tenantID int64, sessionID int64, ipAddress, userAgent string) error {
	execCtx := &action.ExecutionContext{
		TriggerPoint: action.TriggerPreLogin,
		UserID:       userID,
		TenantID:     tenantID,
		SessionID:    sessionID,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		Timestamp:    time.Now(),
		CustomData: map[string]interface{}{
			"event": "pre_login",
		},
	}

	results, err := h.actionUc.ExecuteActions(ctx, action.TriggerPreLogin, execCtx)
	if err != nil {
		h.logger.WithContext(ctx).Warnf("Pre-login actions failed: %v", err)
		return err
	}

	// 检查是否有失败且需要终止的情况
	for _, r := range results {
		if r.Status == action.StatusFailure && r.Error != nil {
			h.logger.WithContext(ctx).Errorf("Pre-login action %d failed: %v", r.ActionID, r.Error)
			return r.Error
		}
	}

	return nil
}

// OnPostLogin 登录后触发
func (h *AuthHooks) OnPostLogin(ctx context.Context, userID, tenantID int64, sessionID int64, ipAddress, userAgent string, authMethod string) error {
	execCtx := &action.ExecutionContext{
		TriggerPoint: action.TriggerPostLogin,
		UserID:       userID,
		TenantID:     tenantID,
		SessionID:    sessionID,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		Timestamp:    time.Now(),
		CustomData: map[string]interface{}{
			"event":       "post_login",
			"auth_method": authMethod,
		},
	}

	results, err := h.actionUc.ExecuteActions(ctx, action.TriggerPostLogin, execCtx)
	if err != nil {
		h.logger.WithContext(ctx).Warnf("Post-login actions failed: %v", err)
		// 登录后失败不阻止流程，仅记录日志
	}

	// 记录执行结果
	for _, r := range results {
		if r.Status != action.StatusSuccess {
			h.logger.WithContext(ctx).Warnf("Post-login action %d status: %s", r.ActionID, r.Status)
		}
	}

	return nil
}

// OnPreTokenIssuance Token签发前触发
func (h *AuthHooks) OnPreTokenIssuance(ctx context.Context, userID, tenantID int64, sessionID int64, ipAddress, userAgent string) error {
	execCtx := &action.ExecutionContext{
		TriggerPoint: action.TriggerPreTokenIssuance,
		UserID:       userID,
		TenantID:     tenantID,
		SessionID:    sessionID,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		Timestamp:    time.Now(),
		CustomData: map[string]interface{}{
			"event": "pre_token_issuance",
		},
	}

	results, err := h.actionUc.ExecuteActions(ctx, action.TriggerPreTokenIssuance, execCtx)
	if err != nil {
		h.logger.WithContext(ctx).Warnf("Pre-token-issuance actions failed: %v", err)
		return err
	}

	// 检查是否有失败且需要终止的情况
	for _, r := range results {
		if r.Status == action.StatusFailure && r.Error != nil {
			h.logger.WithContext(ctx).Errorf("Pre-token-issuance action %d failed: %v", r.ActionID, r.Error)
			return r.Error
		}
	}

	return nil
}

// OnPostLogout 登出后触发
func (h *AuthHooks) OnPostLogout(ctx context.Context, userID, tenantID int64, sessionID int64, ipAddress, userAgent string) error {
	execCtx := &action.ExecutionContext{
		TriggerPoint: action.TriggerPostLogout,
		UserID:       userID,
		TenantID:     tenantID,
		SessionID:    sessionID,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		Timestamp:    time.Now(),
		CustomData: map[string]interface{}{
			"event": "post_logout",
		},
	}

	results, err := h.actionUc.ExecuteActions(ctx, action.TriggerPostLogout, execCtx)
	if err != nil {
		h.logger.WithContext(ctx).Warnf("Post-logout actions failed: %v", err)
		// 登出后失败不阻止流程，仅记录日志
	}

	// 记录执行结果
	for _, r := range results {
		if r.Status != action.StatusSuccess {
			h.logger.WithContext(ctx).Warnf("Post-logout action %d status: %s", r.ActionID, r.Status)
		}
	}

	return nil
}

// OnPasswordChange 密码修改后触发
func (h *AuthHooks) OnPasswordChange(ctx context.Context, userID, tenantID int64, ipAddress, userAgent string) error {
	execCtx := &action.ExecutionContext{
		TriggerPoint: action.TriggerPostPasswordChange,
		UserID:       userID,
		TenantID:     tenantID,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		Timestamp:    time.Now(),
		CustomData: map[string]interface{}{
			"event": "post_password_change",
		},
	}

	results, err := h.actionUc.ExecuteActions(ctx, action.TriggerPostPasswordChange, execCtx)
	if err != nil {
		h.logger.WithContext(ctx).Warnf("Password-change actions failed: %v", err)
	}

	for _, r := range results {
		if r.Status != action.StatusSuccess {
			h.logger.WithContext(ctx).Warnf("Password-change action %d status: %s", r.ActionID, r.Status)
		}
	}

	return nil
}

// OnMFAEnable MFA启用后触发
func (h *AuthHooks) OnMFAEnable(ctx context.Context, userID, tenantID int64, method string, ipAddress, userAgent string) error {
	execCtx := &action.ExecutionContext{
		TriggerPoint: action.TriggerPostMFAEnable,
		UserID:       userID,
		TenantID:     tenantID,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		Timestamp:    time.Now(),
		CustomData: map[string]interface{}{
			"event":  "post_mfa_enable",
			"method": method,
		},
	}

	results, err := h.actionUc.ExecuteActions(ctx, action.TriggerPostMFAEnable, execCtx)
	if err != nil {
		h.logger.WithContext(ctx).Warnf("MFA-enable actions failed: %v", err)
	}

	for _, r := range results {
		if r.Status != action.StatusSuccess {
			h.logger.WithContext(ctx).Warnf("MFA-enable action %d status: %s", r.ActionID, r.Status)
		}
	}

	return nil
}

// OnMFADisable MFA禁用后触发
func (h *AuthHooks) OnMFADisable(ctx context.Context, userID, tenantID int64, method string, ipAddress, userAgent string) error {
	execCtx := &action.ExecutionContext{
		TriggerPoint: action.TriggerPostMFADisable,
		UserID:       userID,
		TenantID:     tenantID,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		Timestamp:    time.Now(),
		CustomData: map[string]interface{}{
			"event":  "post_mfa_disable",
			"method": method,
		},
	}

	results, err := h.actionUc.ExecuteActions(ctx, action.TriggerPostMFADisable, execCtx)
	if err != nil {
		h.logger.WithContext(ctx).Warnf("MFA-disable actions failed: %v", err)
	}

	for _, r := range results {
		if r.Status != action.StatusSuccess {
			h.logger.WithContext(ctx).Warnf("MFA-disable action %d status: %s", r.ActionID, r.Status)
		}
	}

	return nil
}