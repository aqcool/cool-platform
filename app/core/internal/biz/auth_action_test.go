package biz

import (
	"context"
	"testing"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/infra/action"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockActionRepository 模拟 Action 仓库
type MockActionRepository struct {
	mock.Mock
}

func (m *MockActionRepository) Create(ctx context.Context, a *action.Action) (*action.Action, error) {
	args := m.Called(ctx, a)
	return args.Get(0).(*action.Action), args.Error(1)
}

func (m *MockActionRepository) Update(ctx context.Context, a *action.Action) (*action.Action, error) {
	args := m.Called(ctx, a)
	return args.Get(0).(*action.Action), args.Error(1)
}

func (m *MockActionRepository) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockActionRepository) FindByID(ctx context.Context, id int64) (*action.Action, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*action.Action), args.Error(1)
}

func (m *MockActionRepository) FindByTenant(ctx context.Context, tenantID int64) ([]*action.Action, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).([]*action.Action), args.Error(1)
}

func (m *MockActionRepository) FindByTriggerPoint(ctx context.Context, tenantID int64, trigger action.TriggerPoint) ([]*action.Action, error) {
	args := m.Called(ctx, tenantID, trigger)
	return args.Get(0).([]*action.Action), args.Error(1)
}

func (m *MockActionRepository) UpdateStatus(ctx context.Context, id int64, status int) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

// MockExecutionLogRepository 模拟执行日志仓库
type MockExecutionLogRepository struct {
	mock.Mock
}

func (m *MockExecutionLogRepository) Create(ctx context.Context, log *action.ExecutionLog) (*action.ExecutionLog, error) {
	args := m.Called(ctx, log)
	return args.Get(0).(*action.ExecutionLog), args.Error(1)
}

func (m *MockExecutionLogRepository) FindByID(ctx context.Context, id int64) (*action.ExecutionLog, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*action.ExecutionLog), args.Error(1)
}

func (m *MockExecutionLogRepository) FindByAction(ctx context.Context, actionID int64, limit int) ([]*action.ExecutionLog, error) {
	args := m.Called(ctx, actionID, limit)
	return args.Get(0).([]*action.ExecutionLog), args.Error(1)
}

func (m *MockExecutionLogRepository) FindByUser(ctx context.Context, userID int64, limit int) ([]*action.ExecutionLog, error) {
	args := m.Called(ctx, userID, limit)
	return args.Get(0).([]*action.ExecutionLog), args.Error(1)
}

func (m *MockExecutionLogRepository) FindOne(ctx context.Context, actionID int64) (*action.ExecutionLog, error) {
	args := m.Called(ctx, actionID)
	return args.Get(0).(*action.ExecutionLog), args.Error(1)
}

func (m *MockExecutionLogRepository) List(ctx context.Context, actionID, userID, tenantID int64, status string, limit, offset int) ([]*action.ExecutionLog, int, error) {
	args := m.Called(ctx, actionID, userID, tenantID, status, limit, offset)
	return args.Get(0).([]*action.ExecutionLog), args.Int(1), args.Error(2)
}

func (m *MockExecutionLogRepository) DeleteOlderThan(ctx context.Context, olderThan time.Time) (int, error) {
	args := m.Called(ctx, olderThan)
	return args.Int(0), args.Error(1)
}

// TestCreateAction 测试创建 Action
func TestCreateAction(t *testing.T) {
	mockRepo := new(MockActionRepository)
	mockLogRepo := new(MockExecutionLogRepository)

	uc := NewAuthActionUsecase(mockRepo, mockLogRepo, nil, nil)

	ctx := context.Background()
	testAction := &action.Action{
		TenantID:        1,
		Name:           "Test Action",
		TriggerPoint:    action.TriggerPostLogin,
		ExecutorType:    action.ExecutorHTTP,
		ExecutorConfig: map[string]interface{}{
			"url":    "https://example.com/webhook",
			"method": "POST",
		},
		Status: 1,
	}

	mockRepo.On("Create", ctx, testAction).Return(testAction, nil)

	created, err := uc.CreateAction(ctx, testAction)

	assert.NoError(t, err)
	assert.Equal(t, testAction.Name, created.Name)
	mockRepo.AssertExpectations(t)
}

// TestListActions 测试列出 Actions
func TestListActions(t *testing.T) {
	mockRepo := new(MockActionRepository)
	mockLogRepo := new(MockExecutionLogRepository)

	uc := NewAuthActionUsecase(mockRepo, mockLogRepo, nil, nil)

	ctx := context.Background()
	tenantID := int64(1)

	expectedActions := []*action.Action{
		{ID: 1, TenantID: tenantID, Name: "Action 1"},
		{ID: 2, TenantID: tenantID, Name: "Action 2"},
	}

	mockRepo.On("FindByTenant", ctx, tenantID).Return(expectedActions, nil)

	actions, err := uc.ListActions(ctx, tenantID, "")

	assert.NoError(t, err)
	assert.Len(t, actions, 2)
	mockRepo.AssertExpectations(t)
}

// TestEnableAction 测试启用 Action
func TestEnableAction(t *testing.T) {
	mockRepo := new(MockActionRepository)
	mockLogRepo := new(MockExecutionLogRepository)

	uc := NewAuthActionUsecase(mockRepo, mockLogRepo, nil, nil)

	ctx := context.Background()
	actionID := int64(1)

	mockRepo.On("UpdateStatus", ctx, actionID, 1).Return(nil)

	err := uc.EnableAction(ctx, actionID)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

// TestDisableAction 测试禁用 Action
func TestDisableAction(t *testing.T) {
	mockRepo := new(MockActionRepository)
	mockLogRepo := new(MockExecutionLogRepository)

	uc := NewAuthActionUsecase(mockRepo, mockLogRepo, nil, nil)

	ctx := context.Background()
	actionID := int64(1)

	mockRepo.On("UpdateStatus", ctx, actionID, 0).Return(nil)

	err := uc.DisableAction(ctx, actionID)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}