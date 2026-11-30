package data

import (
	"context"
	"encoding/json"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/actionexecutionlog"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/authaction"
	"github.com/aqcool/cool-platform/app/core/internal/infra/action"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/yitter/idgenerator-go/idgen"
)

// AuthActionRepo Action 仓库
type AuthActionRepo struct {
	data   *Data
	logger *log.Helper
}

// NewAuthActionRepo 创建 Action 仓库
func NewAuthActionRepo(data *Data, logger log.Logger) *AuthActionRepo {
	return &AuthActionRepo{
		data:   data,
		logger: log.NewHelper(logger),
	}
}

// Create 创建 Action
func (r *AuthActionRepo) Create(ctx context.Context, a *action.Action) (*action.Action, error) {
	configJSON, _ := json.Marshal(a.ExecutorConfig)
	conditionJSON, _ := json.Marshal(a.Condition)

	now := time.Now()
	created, err := r.data.db.AuthAction.Create().
		SetID(idgen.NextId()).
		SetTenantID(a.TenantID).
		SetName(a.Name).
		SetTriggerPoint(string(a.TriggerPoint)).
		SetExecutorType(string(a.ExecutorType)).
		SetExecutorConfig(string(configJSON)).
		SetCondition(string(conditionJSON)).
		SetFailureStrategy(string(a.FailureStrategy)).
		SetRetryCount(int32(a.RetryCount)).
		SetTimeoutSeconds(int32(a.TimeoutSeconds)).
		SetAsyncExecution(a.AsyncExecution).
		SetExecutionOrder(int32(a.ExecutionOrder)).
		SetStatus(int32(a.Status)).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	return entActionToModel(created), nil
}

// FindByID 根据 ID 查找
func (r *AuthActionRepo) FindByID(ctx context.Context, id int64) (*action.Action, error) {
	record, err := r.data.db.AuthAction.Query().
		Where(authaction.IDEQ(id)).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return entActionToModel(record), nil
}

// FindByTenant 查找租户所有 Action
func (r *AuthActionRepo) FindByTenant(ctx context.Context, tenantID int64) ([]*action.Action, error) {
	query := r.data.db.AuthAction.Query()
	if tenantID > 0 {
		query.Where(authaction.Or(
			authaction.TenantIDEQ(tenantID),
			authaction.TenantIDEQ(0),
		))
	}

	records, err := query.
		Where(authaction.StatusEQ(1)).
		Order(ent.Asc(authaction.FieldExecutionOrder)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	return entActionsToModels(records), nil
}

// FindByTriggerPoint 根据触发点查找
func (r *AuthActionRepo) FindByTriggerPoint(ctx context.Context, tenantID int64, trigger action.TriggerPoint) ([]*action.Action, error) {
	query := r.data.db.AuthAction.Query().
		Where(
			authaction.TriggerPointEQ(string(trigger)),
			authaction.StatusEQ(1),
		)

	if tenantID > 0 {
		query.Where(authaction.Or(
			authaction.TenantIDEQ(tenantID),
			authaction.TenantIDEQ(0),
		))
	}

	records, err := query.
		Order(ent.Asc(authaction.FieldExecutionOrder)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	return entActionsToModels(records), nil
}

// Update 更新 Action
func (r *AuthActionRepo) Update(ctx context.Context, a *action.Action) (*action.Action, error) {
	configJSON, _ := json.Marshal(a.ExecutorConfig)
	conditionJSON, _ := json.Marshal(a.Condition)

	updated, err := r.data.db.AuthAction.UpdateOneID(a.ID).
		SetName(a.Name).
		SetExecutorType(string(a.ExecutorType)).
		SetExecutorConfig(string(configJSON)).
		SetCondition(string(conditionJSON)).
		SetFailureStrategy(string(a.FailureStrategy)).
		SetRetryCount(int32(a.RetryCount)).
		SetTimeoutSeconds(int32(a.TimeoutSeconds)).
		SetAsyncExecution(a.AsyncExecution).
		SetExecutionOrder(int32(a.ExecutionOrder)).
		SetStatus(int32(a.Status)).
		SetUpdatedAt(time.Now()).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	return entActionToModel(updated), nil
}

// Delete 删除 Action
func (r *AuthActionRepo) Delete(ctx context.Context, id int64) error {
	return r.data.db.AuthAction.DeleteOneID(id).Exec(ctx)
}

// UpdateStatus 更新状态
func (r *AuthActionRepo) UpdateStatus(ctx context.Context, id int64, status int) error {
	return r.data.db.AuthAction.UpdateOneID(id).
		SetStatus(int32(status)).
		SetUpdatedAt(time.Now()).
		Exec(ctx)
}

// ListActive 列出活跃 Actions
func (r *AuthActionRepo) ListActive(ctx context.Context, tenantID int64) ([]*action.Action, error) {
	query := r.data.db.AuthAction.Query().
		Where(authaction.StatusEQ(1))

	if tenantID > 0 {
		query.Where(authaction.Or(
			authaction.TenantIDEQ(tenantID),
			authaction.TenantIDEQ(0),
		))
	}

	records, err := query.
		Order(ent.Asc(authaction.FieldExecutionOrder)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	return entActionsToModels(records), nil
}

// ActionExecutionLogRepo 执行日志仓库
type ActionExecutionLogRepo struct {
	data   *Data
	logger *log.Helper
}

// NewActionExecutionLogRepo 创建执行日志仓库
func NewActionExecutionLogRepo(data *Data, logger log.Logger) *ActionExecutionLogRepo {
	return &ActionExecutionLogRepo{
		data:   data,
		logger: log.NewHelper(logger),
	}
}

// Create 创建执行日志
func (r *ActionExecutionLogRepo) Create(ctx context.Context, execLog *action.ExecutionLog) (*action.ExecutionLog, error) {
	inputJSON, _ := json.Marshal(execLog.InputData)
	outputJSON, _ := json.Marshal(execLog.OutputData)

	now := time.Now()
	create := r.data.db.ActionExecutionLog.Create().
		SetID(idgen.NextId()).
		SetActionID(execLog.ActionID).
		SetTriggerPoint(string(execLog.TriggerPoint)).
		SetTenantID(execLog.TenantID).
		SetStatus(string(execLog.Status)).
		SetErrorMessage(execLog.ErrorMessage).
		SetDurationMs(execLog.DurationMs).
		SetRetryCount(int32(execLog.RetryCount)).
		SetCreatedAt(now)

	if execLog.InputData != nil {
		create.SetInputData(string(inputJSON))
	}
	if execLog.OutputData != nil {
		create.SetOutputData(string(outputJSON))
	}

	created, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}

	return entExecutionLogToModel(created), nil
}

// DeleteOlderThan 删除旧日志
func (r *ActionExecutionLogRepo) DeleteOlderThan(ctx context.Context, olderThan time.Time) (int, error) {
	return r.data.db.ActionExecutionLog.Delete().
		Where(actionexecutionlog.CreatedAtLT(olderThan)).
		Exec(ctx)
}

// FindByID 根据 ID 查找执行日志
func (r *ActionExecutionLogRepo) FindByID(ctx context.Context, id int64) (*action.ExecutionLog, error) {
	record, err := r.data.db.ActionExecutionLog.Query().
		Where(actionexecutionlog.IDEQ(id)).
		Only(ctx)
	if err != nil {
		return nil, err
	}
	return entExecutionLogToModel(record), nil
}

// FindOne 查找单条执行日志
func (r *ActionExecutionLogRepo) FindOne(ctx context.Context, actionID int64) (*action.ExecutionLog, error) {
	record, err := r.data.db.ActionExecutionLog.Query().
		Where(actionexecutionlog.ActionIDEQ(actionID)).
		Order(ent.Desc(actionexecutionlog.FieldCreatedAt)).
		First(ctx)
	if err != nil {
		return nil, err
	}
	return entExecutionLogToModel(record), nil
}

// FindByAction 查找 Action 的执行日志
func (r *ActionExecutionLogRepo) FindByAction(ctx context.Context, actionID int64, limit int) ([]*action.ExecutionLog, error) {
	query := r.data.db.ActionExecutionLog.Query().
		Where(actionexecutionlog.ActionIDEQ(actionID)).
		Order(ent.Desc(actionexecutionlog.FieldCreatedAt))

	if limit > 0 {
		query.Limit(limit)
	}

	records, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	return entExecutionLogsToModels(records), nil
}

// FindByUser 查找用户的执行日志
func (r *ActionExecutionLogRepo) FindByUser(ctx context.Context, userID int64, limit int) ([]*action.ExecutionLog, error) {
	query := r.data.db.ActionExecutionLog.Query().
		Where(actionexecutionlog.UserIDEQ(userID)).
		Order(ent.Desc(actionexecutionlog.FieldCreatedAt))

	if limit > 0 {
		query.Limit(limit)
	}

	records, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	return entExecutionLogsToModels(records), nil
}

// List 列出执行日志
func (r *ActionExecutionLogRepo) List(ctx context.Context, actionID, userID, tenantID int64, status string, limit, offset int) ([]*action.ExecutionLog, int, error) {
	query := r.data.db.ActionExecutionLog.Query()

	if actionID > 0 {
		query.Where(actionexecutionlog.ActionIDEQ(actionID))
	}
	if userID > 0 {
		query.Where(actionexecutionlog.UserIDEQ(userID))
	}
	if tenantID > 0 {
		query.Where(actionexecutionlog.TenantIDEQ(tenantID))
	}
	if status != "" {
		query.Where(actionexecutionlog.StatusEQ(status))
	}

	// 获取总数
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	query.Order(ent.Desc(actionexecutionlog.FieldCreatedAt))
	if limit > 0 {
		query.Limit(limit)
	}
	if offset > 0 {
		query.Offset(offset)
	}

	records, err := query.All(ctx)
	if err != nil {
		return nil, 0, err
	}

	return entExecutionLogsToModels(records), total, nil
}

// 类型转换函数

func entActionToModel(record *ent.AuthAction) *action.Action {
	var executorConfig, condition map[string]interface{}
	json.Unmarshal([]byte(record.ExecutorConfig), &executorConfig)
	if record.Condition != nil {
		json.Unmarshal([]byte(*record.Condition), &condition)
	}

	return &action.Action{
		ID:              record.ID,
		TenantID:        record.TenantID,
		Name:            record.Name,
		TriggerPoint:    action.TriggerPoint(record.TriggerPoint),
		ExecutorType:    action.ExecutorType(record.ExecutorType),
		ExecutorConfig:  executorConfig,
		Condition:       condition,
		FailureStrategy: action.FailureStrategy(record.FailureStrategy),
		RetryCount:      int(record.RetryCount),
		TimeoutSeconds:  int(record.TimeoutSeconds),
		AsyncExecution:  record.AsyncExecution,
		ExecutionOrder:  int(record.ExecutionOrder),
		Status:          int(record.Status),
		CreatedAt:       record.CreatedAt,
		UpdatedAt:       record.UpdatedAt,
	}
}

func entActionsToModels(records []*ent.AuthAction) []*action.Action {
	result := make([]*action.Action, len(records))
	for i, r := range records {
		result[i] = entActionToModel(r)
	}
	return result
}

func entExecutionLogToModel(record *ent.ActionExecutionLog) *action.ExecutionLog {
	var inputData, outputData map[string]interface{}
	if record.InputData != nil {
		json.Unmarshal([]byte(*record.InputData), &inputData)
	}
	if record.OutputData != nil {
		json.Unmarshal([]byte(*record.OutputData), &outputData)
	}

	var userID, sessionID int64
	if record.UserID != nil {
		userID = *record.UserID
	}
	if record.SessionID != nil {
		sessionID = *record.SessionID
	}

	var requestID, errorMessage string
	if record.RequestID != nil {
		requestID = *record.RequestID
	}
	if record.ErrorMessage != nil {
		errorMessage = *record.ErrorMessage
	}

	return &action.ExecutionLog{
		ID:           record.ID,
		ActionID:     record.ActionID,
		TriggerPoint: action.TriggerPoint(record.TriggerPoint),
		UserID:       userID,
		TenantID:     record.TenantID,
		SessionID:    sessionID,
		RequestID:    requestID,
		InputData:    inputData,
		OutputData:   outputData,
		Status:       action.ExecutionStatus(record.Status),
		ErrorMessage: errorMessage,
		DurationMs:   record.DurationMs,
		RetryCount:   int(record.RetryCount),
		CreatedAt:    record.CreatedAt,
	}
}
func entExecutionLogsToModels(records []*ent.ActionExecutionLog) []*action.ExecutionLog {
	result := make([]*action.ExecutionLog, len(records))
	for i, r := range records {
		result[i] = entExecutionLogToModel(r)
	}
	return result
}
