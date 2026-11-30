package action

import (
	"context"
	"time"
)

// TriggerPoint 触发点定义
type TriggerPoint string

const (
	// 登录前触发（验证凭证后、签发Token前）
	TriggerPreLogin TriggerPoint = "pre_login"
	// 登录后触发（签发Token后）
	TriggerPostLogin TriggerPoint = "post_login"
	// Token 签发前触发
	TriggerPreTokenIssuance TriggerPoint = "pre_token_issuance"
	// 登出后触发
	TriggerPostLogout TriggerPoint = "post_logout"
	// 密码修改后触发
	TriggerPostPasswordChange TriggerPoint = "post_password_change"
	// MFA 启用后触发
	TriggerPostMFAEnable TriggerPoint = "post_mfa_enable"
	// MFA 禁用后触发
	TriggerPostMFADisable TriggerPoint = "post_mfa_disable"
)

// ExecutorType 执行器类型
type ExecutorType string

const (
	ExecutorHTTP    ExecutorType = "http"
	ExecutorWebhook ExecutorType = "webhook"
	ExecutorScript  ExecutorType = "script"
)

// FailureStrategy 失败策略
type FailureStrategy string

const (
	// 忽略失败，继续执行
	FailureIgnore FailureStrategy = "ignore"
	// 重试
	FailureRetry FailureStrategy = "retry"
	// 终止流程
	FailureAbort FailureStrategy = "abort"
)

// ExecutionStatus 执行状态
type ExecutionStatus string

const (
	StatusSuccess  ExecutionStatus = "success"
	StatusFailure  ExecutionStatus = "failure"
	StatusTimeout  ExecutionStatus = "timeout"
	StatusSkipped  ExecutionStatus = "skipped"
	StatusPending  ExecutionStatus = "pending"
)

// Action Action 定义
type Action struct {
	ID              int64
	TenantID        int64
	Name            string
	Description     string
	TriggerPoint    TriggerPoint
	ExecutorType    ExecutorType
	ExecutorConfig  map[string]interface{}
	Condition       map[string]interface{}
	FailureStrategy FailureStrategy
	RetryCount      int
	TimeoutSeconds  int
	AsyncExecution  bool
	ExecutionOrder  int
	Status          int
	CreatedAt       time.Time
	UpdatedAt       time.Time
	CreatedBy       int64
}

// ExecutionContext 执行上下文
type ExecutionContext struct {
	TriggerPoint    TriggerPoint
	UserID          int64
	TenantID        int64
	SessionID       int64
	IPAddress       string
	UserAgent       string
	RequestID       string
	Timestamp       time.Time
	CustomData      map[string]interface{}
}

// ExecutionResult 执行结果
type ExecutionResult struct {
	ActionID    int64
	Status      ExecutionStatus
	OutputData   map[string]interface{}
	Error       error
	Duration    time.Duration
	RetryCount  int
	ExecutedAt  time.Time
}

// Executor 执行器接口
type Executor interface {
	// Execute 执行 Action
	Execute(ctx context.Context, action *Action, execCtx *ExecutionContext) (*ExecutionResult, error)
	// ValidateConfig 验证配置
	ValidateConfig(config map[string]interface{}) error
}

// ActionRepository Action 仓库接口
type ActionRepository interface {
	// 创建/更新/删除
	Create(ctx context.Context, action *Action) (*Action, error)
	Update(ctx context.Context, action *Action) (*Action, error)
	Delete(ctx context.Context, id int64) error

	// 查询
	FindByID(ctx context.Context, id int64) (*Action, error)
	FindByTenant(ctx context.Context, tenantID int64) ([]*Action, error)
	FindByTriggerPoint(ctx context.Context, tenantID int64, trigger TriggerPoint) ([]*Action, error)
	ListActive(ctx context.Context, tenantID int64) ([]*Action, error)

	// 状态管理
	UpdateStatus(ctx context.Context, id int64, status int) error
}

// ExecutionLogRepository 执行日志仓库接口
type ExecutionLogRepository interface {
	Create(ctx context.Context, log *ExecutionLog) (*ExecutionLog, error)
	FindByAction(ctx context.Context, actionID int64, limit int) ([]*ExecutionLog, error)
	FindByUser(ctx context.Context, userID int64, limit int) ([]*ExecutionLog, error)
	DeleteOlderThan(ctx context.Context, olderThan time.Time) (int, error)
}

// ExecutionLog 执行日志
type ExecutionLog struct {
	ID          int64
	ActionID    int64
	TriggerPoint TriggerPoint
	UserID      int64
	TenantID    int64
	SessionID   int64
	RequestID   string
	InputData   map[string]interface{}
	OutputData  map[string]interface{}
	Status      ExecutionStatus
	ErrorMessage string
	DurationMs  int64
	RetryCount  int
	CreatedAt   time.Time
}