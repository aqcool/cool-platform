package service

import (
	"context"
	"encoding/json"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/infra/action"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// AuthActionService Action 管理服务
type AuthActionService struct {
	v1.UnimplementedAuthActionServiceServer
	usecase *biz.AuthActionUsecase
	log     *log.Helper
}

// NewAuthActionService 创建 Action 管理服务
func NewAuthActionService(usecase *biz.AuthActionUsecase, logger log.Logger) *AuthActionService {
	return &AuthActionService{
		usecase: usecase,
		log:     log.NewHelper(logger),
	}
}

// CreateAction 创建 Action
func (s *AuthActionService) CreateAction(ctx context.Context, req *v1.CreateActionRequest) (*v1.Action, error) {
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// 解析配置
	var executorConfig map[string]interface{}
	if err := json.Unmarshal([]byte(req.ExecutorConfig), &executorConfig); err != nil {
		return nil, err
	}

	// 解析条件
	var condition map[string]interface{}
	if req.Condition != "" {
		if err := json.Unmarshal([]byte(req.Condition), &condition); err != nil {
			return nil, err
		}
	}

	action := &action.Action{
		TenantID:        req.TenantId,
		Name:            req.Name,
		TriggerPoint:    action.TriggerPoint(req.TriggerPoint),
		ExecutorType:    action.ExecutorType(req.ExecutorType),
		ExecutorConfig:  executorConfig,
		Condition:       condition,
		FailureStrategy: action.FailureStrategy(req.FailureStrategy),
		RetryCount:      int(req.RetryCount),
		TimeoutSeconds:  int(req.TimeoutSeconds),
		AsyncExecution:  req.AsyncExecution,
		ExecutionOrder:  int(req.ExecutionOrder),
		Status:          1,
		CreatedBy:       a.UserID,
	}

	created, err := s.usecase.CreateAction(ctx, action)
	if err != nil {
		return nil, err
	}

	return s.actionToProto(created), nil
}

// UpdateAction 更新 Action
func (s *AuthActionService) UpdateAction(ctx context.Context, req *v1.UpdateActionRequest) (*v1.Action, error) {
	// 获取现有 Action
	existing, err := s.usecase.GetAction(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	// 解析配置
	var executorConfig map[string]interface{}
	if err := json.Unmarshal([]byte(req.ExecutorConfig), &executorConfig); err != nil {
		return nil, err
	}

	// 解析条件
	var condition map[string]interface{}
	if req.Condition != "" {
		if err := json.Unmarshal([]byte(req.Condition), &condition); err != nil {
			return nil, err
		}
	}

	action := &action.Action{
		ID:              req.Id,
		Name:            req.Name,
		ExecutorType:    existing.ExecutorType, // 保持原有类型
		ExecutorConfig:  executorConfig,
		Condition:       condition,
		FailureStrategy: action.FailureStrategy(req.FailureStrategy),
		RetryCount:      int(req.RetryCount),
		TimeoutSeconds:  int(req.TimeoutSeconds),
		AsyncExecution:  req.AsyncExecution,
		ExecutionOrder:  int(req.ExecutionOrder),
		Status:          int(req.Status),
	}

	updated, err := s.usecase.UpdateAction(ctx, action)
	if err != nil {
		return nil, err
	}

	return s.actionToProto(updated), nil
}

// GetAction 获取 Action
func (s *AuthActionService) GetAction(ctx context.Context, req *v1.GetActionRequest) (*v1.Action, error) {
	action, err := s.usecase.GetAction(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return s.actionToProto(action), nil
}

// ListActions 列出 Actions
func (s *AuthActionService) ListActions(ctx context.Context, req *v1.ListActionsRequest) (*v1.ListActionsResponse, error) {
	tenantID := req.TenantId
	if tenantID == 0 {
		a, ok := auth.FromContext(ctx)
		if ok {
			tenantID = a.TenantID
		}
	}

	actions, err := s.usecase.ListActions(ctx, tenantID, req.TriggerPoint)
	if err != nil {
		return nil, err
	}

	result := make([]*v1.Action, len(actions))
	for i, a := range actions {
		result[i] = s.actionToProto(a)
	}

	return &v1.ListActionsResponse{
		Actions: result,
		Total:   int32(len(result)),
	}, nil
}

// DeleteAction 删除 Action
func (s *AuthActionService) DeleteAction(ctx context.Context, req *v1.DeleteActionRequest) (*emptypb.Empty, error) {
	if err := s.usecase.DeleteAction(ctx, req.Id); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// EnableAction 启用 Action
func (s *AuthActionService) EnableAction(ctx context.Context, req *v1.EnableActionRequest) (*v1.Action, error) {
	if err := s.usecase.EnableAction(ctx, req.Id); err != nil {
		return nil, err
	}

	action, err := s.usecase.GetAction(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return s.actionToProto(action), nil
}

// DisableAction 禁用 Action
func (s *AuthActionService) DisableAction(ctx context.Context, req *v1.DisableActionRequest) (*v1.Action, error) {
	if err := s.usecase.DisableAction(ctx, req.Id); err != nil {
		return nil, err
	}

	action, err := s.usecase.GetAction(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return s.actionToProto(action), nil
}

// TestAction 测试 Action
func (s *AuthActionService) TestAction(ctx context.Context, req *v1.TestActionRequest) (*v1.TestActionResponse, error) {
	// 解析自定义数据
	var customData map[string]interface{}
	if req.CustomData != "" {
		if err := json.Unmarshal([]byte(req.CustomData), &customData); err != nil {
			return nil, err
		}
	}

	execCtx := &action.ExecutionContext{
		UserID:     req.UserId,
		TenantID:   req.TenantId,
		IPAddress:  req.IpAddress,
		UserAgent:  req.UserAgent,
		CustomData: customData,
		Timestamp:  timestamppb.Now().AsTime(),
	}

	results, err := s.usecase.TestAction(ctx, req.Id, execCtx)
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return &v1.TestActionResponse{
			Success: false,
			Status:  string(action.StatusSkipped),
		}, nil
	}

	result := results[0]
	resp := &v1.TestActionResponse{
		Success:    result.Status == action.StatusSuccess,
		Status:     string(result.Status),
		DurationMs: result.Duration.Milliseconds(),
	}

	if result.Error != nil {
		resp.ErrorMessage = result.Error.Error()
	}

	if result.OutputData != nil {
		outputJSON, _ := json.Marshal(result.OutputData)
		resp.OutputData = string(outputJSON)
	}

	return resp, nil
}

// GetExecutionLog 获取执行日志
func (s *AuthActionService) GetExecutionLog(ctx context.Context, req *v1.GetExecutionLogRequest) (*v1.ExecutionLog, error) {
	log, err := s.usecase.GetExecutionLog(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return s.executionLogToProto(log), nil
}

// ListExecutionLogs 列出执行日志
func (s *AuthActionService) ListExecutionLogs(ctx context.Context, req *v1.ListExecutionLogsRequest) (*v1.ListExecutionLogsResponse, error) {
	tenantID := req.TenantId
	if tenantID == 0 {
		a, ok := auth.FromContext(ctx)
		if ok {
			tenantID = a.TenantID
		}
	}

	limit := int(req.Limit)
	if limit <= 0 {
		limit = 20
	}

	logs, total, err := s.usecase.ListExecutionLogs(ctx, req.ActionId, req.UserId, tenantID, req.Status, limit, int(req.Offset))
	if err != nil {
		return nil, err
	}

	result := make([]*v1.ExecutionLog, len(logs))
	for i, l := range logs {
		result[i] = s.executionLogToProto(l)
	}

	return &v1.ListExecutionLogsResponse{
		Logs:  result,
		Total: int32(total),
	}, nil
}

// actionToProto 转换 Action 到 Proto
func (s *AuthActionService) actionToProto(a *action.Action) *v1.Action {
	executorConfig, _ := json.Marshal(a.ExecutorConfig)
	condition, _ := json.Marshal(a.Condition)

	proto := &v1.Action{
		Id:              a.ID,
		TenantId:        a.TenantID,
		Name:            a.Name,
		TriggerPoint:    string(a.TriggerPoint),
		ExecutorType:    string(a.ExecutorType),
		ExecutorConfig:  string(executorConfig),
		FailureStrategy: string(a.FailureStrategy),
		RetryCount:      int32(a.RetryCount),
		TimeoutSeconds:  int32(a.TimeoutSeconds),
		AsyncExecution:  a.AsyncExecution,
		ExecutionOrder:  int32(a.ExecutionOrder),
		Status:          int32(a.Status),
		CreatedAt:       timestamppb.New(a.CreatedAt),
		UpdatedAt:       timestamppb.New(a.UpdatedAt),
		CreatedBy:       a.CreatedBy,
	}

	if len(a.Condition) > 0 {
		proto.Condition = string(condition)
	}

	return proto
}

// executionLogToProto 转换执行日志到 Proto
func (s *AuthActionService) executionLogToProto(l *action.ExecutionLog) *v1.ExecutionLog {
	inputData, _ := json.Marshal(l.InputData)
	outputData, _ := json.Marshal(l.OutputData)

	return &v1.ExecutionLog{
		Id:           l.ID,
		ActionId:     l.ActionID,
		TriggerPoint: string(l.TriggerPoint),
		UserId:       l.UserID,
		TenantId:     l.TenantID,
		SessionId:    l.SessionID,
		RequestId:    l.RequestID,
		InputData:    string(inputData),
		OutputData:   string(outputData),
		Status:       string(l.Status),
		ErrorMessage: l.ErrorMessage,
		DurationMs:   l.DurationMs,
		RetryCount:   int32(l.RetryCount),
		CreatedAt:    timestamppb.New(l.CreatedAt),
	}
}
