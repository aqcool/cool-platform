package auditlog

import (
	"context"
	"encoding/json"
	"time"
)

// Action 操作类型定义
type Action string

const (
	// 认证相关
	ActionLogin        Action = "login"
	ActionLogout       Action = "logout"
	ActionLoginFailed  Action = "login_failed"
	ActionPasswordChange Action = "password_change"
	ActionMFAEnable    Action = "mfa_enable"
	ActionMFADisable   Action = "mfa_disable"

	// 账户相关
	ActionAccountCreate Action = "account_create"
	ActionAccountUpdate Action = "account_update"
	ActionAccountDelete Action = "account_delete"

	// 角色相关
	ActionRoleCreate Action = "role_create"
	ActionRoleUpdate Action = "role_update"
	ActionRoleDelete Action = "role_delete"

	// 权限相关
	ActionPermissionGrant   Action = "permission_grant"
	ActionPermissionRevoke  Action = "permission_revoke"

	// OAuth 相关
	ActionOAuthClientCreate   Action = "oauth_client_create"
	ActionOAuthClientUpdate   Action = "oauth_client_update"
	ActionOAuthClientDelete   Action = "oauth_client_delete"
	ActionOAuthClientRegenerate Action = "oauth_client_regenerate"

	// SAML 相关
	ActionSAMLProviderCreate Action = "saml_provider_create"
	ActionSAMLProviderUpdate Action = "saml_provider_update"
	ActionSAMLProviderDelete Action = "saml_provider_delete"

	// 系统相关
	ActionConfigUpdate Action = "config_update"
	ActionAPIKeyCreate  Action = "api_key_create"
	ActionAPIKeyDelete  Action = "api_key_delete"
)

// ResourceType 资源类型定义
type ResourceType string

const (
	ResourceAccount     ResourceType = "account"
	ResourceRole        ResourceType = "role"
	ResourcePermission  ResourceType = "permission"
	ResourceOAuthClient ResourceType = "oauth_client"
	ResourceSAMLProvider ResourceType = "saml_provider"
	ResourceAPIKey      ResourceType = "api_key"
	ResourceConfig      ResourceType = "config"
	ResourceSession     ResourceType = "session"
	ResourceMFA         ResourceType = "mfa"
)

// Status 操作状态
type Status string

const (
	StatusSuccess Status = "success"
	StatusFailure Status = "failure"
)

// Log 审计日志
type Log struct {
	ID           int64
	TenantID     int64
	UserID       int64
	Action       Action
	ResourceType ResourceType
	ResourceID   int64
	ResourceName string
	Details      map[string]interface{}
	OldValues    map[string]interface{}
	NewValues    map[string]interface{}
	IPAddress    string
	UserAgent    string
	RequestID    string
	Status       Status
	ErrorMessage string
	CreatedAt    time.Time
}

// Repository 审计日志仓库接口
type Repository interface {
	Create(ctx context.Context, log *Log) (*Log, error)
	List(ctx context.Context, tenantID, userID int64, action string, resourceType string, limit, offset int) ([]*Log, int, error)
	DeleteOlderThan(ctx context.Context, olderThan time.Time) (int, error)
}

// Service 审计日志服务
type Service struct {
	repo Repository
}

// NewService 创建审计日志服务
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Log 记录审计日志
func (s *Service) Log(ctx context.Context, log *Log) error {
	_, err := s.repo.Create(ctx, log)
	return err
}

// LogAccountOperation 记录账户操作日志
func (s *Service) LogAccountOperation(ctx context.Context, action Action, tenantID, userID, operatorID int64, accountName string, oldValues, newValues map[string]interface{}, ipAddress, userAgent, requestID string) error {
	log := &Log{
		TenantID:     tenantID,
		UserID:       operatorID,
		Action:       action,
		ResourceType: ResourceAccount,
		ResourceID:   userID,
		ResourceName: accountName,
		OldValues:    oldValues,
		NewValues:    newValues,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		RequestID:    requestID,
		Status:       StatusSuccess,
		CreatedAt:    time.Now(),
	}
	return s.Log(ctx, log)
}

// LogRoleOperation 记录角色操作日志
func (s *Service) LogRoleOperation(ctx context.Context, action Action, tenantID, roleID, operatorID int64, roleName string, oldValues, newValues map[string]interface{}, ipAddress, userAgent, requestID string) error {
	log := &Log{
		TenantID:     tenantID,
		UserID:       operatorID,
		Action:       action,
		ResourceType: ResourceRole,
		ResourceID:   roleID,
		ResourceName: roleName,
		OldValues:    oldValues,
		NewValues:    newValues,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		RequestID:    requestID,
		Status:       StatusSuccess,
		CreatedAt:    time.Now(),
	}
	return s.Log(ctx, log)
}

// LogAuthOperation 记录认证操作日志
func (s *Service) LogAuthOperation(ctx context.Context, action Action, tenantID, userID int64, details map[string]interface{}, ipAddress, userAgent, requestID string, status Status, errMsg string) error {
	log := &Log{
		TenantID:     tenantID,
		UserID:       userID,
		Action:       action,
		ResourceType: ResourceSession,
		Details:      details,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		RequestID:    requestID,
		Status:       status,
		ErrorMessage: errMsg,
		CreatedAt:    time.Now(),
	}
	return s.Log(ctx, log)
}

// ToJSON 转换为 JSON 字符串
func ToJSON(v interface{}) string {
	if v == nil {
		return ""
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// ParseJSON 解析 JSON 字符串
func ParseJSON(s string) map[string]interface{} {
	if s == "" {
		return nil
	}
	var m map[string]interface{}
	json.Unmarshal([]byte(s), &m)
	return m
}
