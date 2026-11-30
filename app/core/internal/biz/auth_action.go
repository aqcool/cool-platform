package biz

import (
	"context"
	"encoding/json"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/infra/action"
	"github.com/go-kratos/kratos/v2/log"
)

// AuthActionUsecase Action 业务逻辑
type AuthActionUsecase struct {
	repo    ActionRepository
	logRepo ExecutionLogRepository
	engine  *action.Engine
	logger  *log.Helper
}

// NewAuthActionUsecase 创建 Action 业务逻辑
func NewAuthActionUsecase(repo ActionRepository, logRepo ExecutionLogRepository, engine *action.Engine, logger log.Logger) *AuthActionUsecase {
	return &AuthActionUsecase{
		repo:    repo,
		logRepo: logRepo,
		engine:  engine,
		logger:  log.NewHelper(logger),
	}
}

// CreateAction 创建 Action
func (uc *AuthActionUsecase) CreateAction(ctx context.Context, a *action.Action) (*action.Action, error) {
	return uc.repo.Create(ctx, a)
}

// UpdateAction 更新 Action
func (uc *AuthActionUsecase) UpdateAction(ctx context.Context, a *action.Action) (*action.Action, error) {
	// 获取现有 Action
	existing, err := uc.repo.FindByID(ctx, a.ID)
	if err != nil {
		return nil, err
	}

	// 更新字段
	existing.Name = a.Name
	existing.ExecutorType = a.ExecutorType
	existing.ExecutorConfig = a.ExecutorConfig
	existing.Condition = a.Condition
	existing.FailureStrategy = a.FailureStrategy
	existing.RetryCount = a.RetryCount
	existing.TimeoutSeconds = a.TimeoutSeconds
	existing.AsyncExecution = a.AsyncExecution
	existing.ExecutionOrder = a.ExecutionOrder
	existing.Status = a.Status

	return uc.repo.Update(ctx, existing)
}

// GetAction 获取 Action
func (uc *AuthActionUsecase) GetAction(ctx context.Context, id int64) (*action.Action, error) {
	return uc.repo.FindByID(ctx, id)
}

// ListActions 列出 Actions
func (uc *AuthActionUsecase) ListActions(ctx context.Context, tenantID int64, triggerPoint string) ([]*action.Action, error) {
	if triggerPoint != "" {
		return uc.repo.FindByTriggerPoint(ctx, tenantID, action.TriggerPoint(triggerPoint))
	}
	return uc.repo.FindByTenant(ctx, tenantID)
}

// DeleteAction 删除 Action
func (uc *AuthActionUsecase) DeleteAction(ctx context.Context, id int64) error {
	return uc.repo.Delete(ctx, id)
}

// EnableAction 启用 Action
func (uc *AuthActionUsecase) EnableAction(ctx context.Context, id int64) error {
	return uc.repo.UpdateStatus(ctx, id, 1)
}

// DisableAction 禁用 Action
func (uc *AuthActionUsecase) DisableAction(ctx context.Context, id int64) error {
	return uc.repo.UpdateStatus(ctx, id, 0)
}

// TestAction 测试 Action
func (uc *AuthActionUsecase) TestAction(ctx context.Context, id int64, execCtx *action.ExecutionContext) ([]*action.ExecutionResult, error) {
	// 获取 Action
	a, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 执行 Action
	return uc.engine.Execute(ctx, a.TriggerPoint, execCtx)
}

// ExecuteActions 执行指定触发点的所有 Actions
func (uc *AuthActionUsecase) ExecuteActions(ctx context.Context, trigger action.TriggerPoint, execCtx *action.ExecutionContext) ([]*action.ExecutionResult, error) {
	return uc.engine.Execute(ctx, trigger, execCtx)
}

// GetExecutionLog 获取执行日志
func (uc *AuthActionUsecase) GetExecutionLog(ctx context.Context, id int64) (*action.ExecutionLog, error) {
	return uc.logRepo.FindByID(ctx, id)
}

// ListExecutionLogs 列出执行日志
func (uc *AuthActionUsecase) ListExecutionLogs(ctx context.Context, actionID, userID, tenantID int64, status string, limit, offset int) ([]*action.ExecutionLog, int, error) {
	return uc.logRepo.List(ctx, actionID, userID, tenantID, status, limit, offset)
}

// CleanupOldLogs 清理旧日志
func (uc *AuthActionUsecase) CleanupOldLogs(ctx context.Context, retentionDays int) (int, error) {
	olderThan := time.Now().AddDate(0, 0, -retentionDays)
	return uc.logRepo.DeleteOlderThan(ctx, olderThan)
}

// ActionRepository Action 仓库接口
type ActionRepository interface {
	Create(ctx context.Context, action *action.Action) (*action.Action, error)
	Update(ctx context.Context, action *action.Action) (*action.Action, error)
	Delete(ctx context.Context, id int64) error
	FindByID(ctx context.Context, id int64) (*action.Action, error)
	FindByTenant(ctx context.Context, tenantID int64) ([]*action.Action, error)
	FindByTriggerPoint(ctx context.Context, tenantID int64, trigger action.TriggerPoint) ([]*action.Action, error)
	UpdateStatus(ctx context.Context, id int64, status int) error
}

// ExecutionLogRepository 执行日志仓库接口
type ExecutionLogRepository interface {
	Create(ctx context.Context, log *action.ExecutionLog) (*action.ExecutionLog, error)
	FindByID(ctx context.Context, id int64) (*action.ExecutionLog, error)
	FindOne(ctx context.Context, actionID int64) (*action.ExecutionLog, error)
	FindByAction(ctx context.Context, actionID int64, limit int) ([]*action.ExecutionLog, error)
	FindByUser(ctx context.Context, userID int64, limit int) ([]*action.ExecutionLog, error)
	List(ctx context.Context, actionID, userID, tenantID int64, status string, limit, offset int) ([]*action.ExecutionLog, int, error)
	DeleteOlderThan(ctx context.Context, olderThan time.Time) (int, error)
}

// ParseExecutorConfig 解析执行器配置
func ParseExecutorConfig(configJSON string) (map[string]interface{}, error) {
	var config map[string]interface{}
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return nil, err
	}
	return config, nil
}

// ParseCondition 解析条件
func ParseCondition(conditionJSON string) (map[string]interface{}, error) {
	if conditionJSON == "" {
		return nil, nil
	}
	var condition map[string]interface{}
	if err := json.Unmarshal([]byte(conditionJSON), &condition); err != nil {
		return nil, err
	}
	return condition, nil
}