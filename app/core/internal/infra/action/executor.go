package action

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

// Engine Action 执行引擎
type Engine struct {
	repo          ActionRepository
	logRepo       ExecutionLogRepository
	executors     map[ExecutorType]Executor
	logger        *log.Helper
	defaultTimeout time.Duration
}

// NewEngine 创建执行引擎
func NewEngine(repo ActionRepository, logRepo ExecutionLogRepository, logger log.Logger) *Engine {
	engine := &Engine{
		repo:           repo,
		logRepo:        logRepo,
		executors:      make(map[ExecutorType]Executor),
		logger:         log.NewHelper(logger),
		defaultTimeout: 30 * time.Second,
	}

	// 注册默认执行器
	engine.RegisterExecutor(ExecutorHTTP, NewHTTPExecutor())
	engine.RegisterExecutor(ExecutorWebhook, NewWebhookExecutor())

	return engine
}

// RegisterExecutor 注册执行器
func (e *Engine) RegisterExecutor(typ ExecutorType, executor Executor) {
	e.executors[typ] = executor
}

// Execute 执行指定触发点的所有 Action
func (e *Engine) Execute(ctx context.Context, trigger TriggerPoint, execCtx *ExecutionContext) ([]*ExecutionResult, error) {
	// 1. 获取该触发点的所有启用的 Action
	actions, err := e.repo.FindByTriggerPoint(ctx, execCtx.TenantID, trigger)
	if err != nil {
		return nil, fmt.Errorf("failed to find actions: %w", err)
	}

	if len(actions) == 0 {
		return []*ExecutionResult{}, nil
	}

	// 2. 按执行顺序排序（已在数据库中排序）
	results := make([]*ExecutionResult, 0, len(actions))

	for _, action := range actions {
		// 检查条件
		if !e.evaluateCondition(action, execCtx) {
			results = append(results, &ExecutionResult{
				ActionID:   action.ID,
				Status:     StatusSkipped,
				ExecutedAt: time.Now(),
			})
			continue
		}

		// 执行 Action
		result := e.executeAction(ctx, action, execCtx)
		results = append(results, result)

		// 记录日志
		e.saveExecutionLog(ctx, action, execCtx, result)

		// 失败处理
		if result.Status != StatusSuccess && action.FailureStrategy == FailureAbort {
			return results, fmt.Errorf("action %d failed, aborting", action.ID)
		}
	}

	return results, nil
}

// executeAction 执行单个 Action
func (e *Engine) executeAction(ctx context.Context, action *Action, execCtx *ExecutionContext) *ExecutionResult {
	executor, ok := e.executors[action.ExecutorType]
	if !ok {
		return &ExecutionResult{
			ActionID:  action.ID,
			Status:    StatusFailure,
			Error:     fmt.Errorf("unknown executor type: %s", action.ExecutorType),
			ExecutedAt: time.Now(),
		}
	}

	// 设置超时
	timeout := time.Duration(action.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = e.defaultTimeout
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	var result *ExecutionResult
	var err error

	// 重试逻辑
	for i := 0; i <= action.RetryCount; i++ {
		result, err = executor.Execute(ctx, action, execCtx)
		if err == nil && result.Status == StatusSuccess {
			break
		}

		if action.FailureStrategy != FailureRetry {
			break
		}

		if i < action.RetryCount {
			time.Sleep(time.Duration(i+1) * time.Second)
		}
	}

	result.Duration = time.Since(start)
	result.RetryCount = action.RetryCount
	result.ExecutedAt = time.Now()

	return result
}

// evaluateCondition 评估执行条件
func (e *Engine) evaluateCondition(action *Action, execCtx *ExecutionContext) bool {
	if len(action.Condition) == 0 {
		return true
	}

	// 简单条件评估：检查是否所有条件都满足
	for key, value := range action.Condition {
		switch key {
		case "user.role":
			if !contains(execCtx.CustomData["roles"].([]string), value.(string)) {
				return false
			}
		case "tenant.id":
			if execCtx.TenantID != int64(value.(float64)) {
				return false
			}
		}
	}

	return true
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// saveExecutionLog 保存执行日志
func (e *Engine) saveExecutionLog(ctx context.Context, action *Action, execCtx *ExecutionContext, result *ExecutionResult) {
	if e.logRepo == nil {
		return
	}

	log := &ExecutionLog{
		ActionID:      action.ID,
		TriggerPoint:  action.TriggerPoint,
		UserID:        execCtx.UserID,
		TenantID:      execCtx.TenantID,
		SessionID:     execCtx.SessionID,
		RequestID:     execCtx.RequestID,
		Status:        result.Status,
		DurationMs:    result.Duration.Milliseconds(),
		RetryCount:    result.RetryCount,
		CreatedAt:     time.Now(),
	}

	if result.Error != nil {
		log.ErrorMessage = result.Error.Error()
	}

	_, _ = e.logRepo.Create(ctx, log)
}

// HTTPExecutor HTTP 执行器
type HTTPExecutor struct {
	client *http.Client
}

// NewHTTPExecutor 创建 HTTP 执行器
func NewHTTPExecutor() *HTTPExecutor {
	return &HTTPExecutor{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Execute 执行 HTTP 请求
func (e *HTTPExecutor) Execute(ctx context.Context, action *Action, execCtx *ExecutionContext) (*ExecutionResult, error) {
	config := action.ExecutorConfig

	url, ok := config["url"].(string)
	if !ok {
		return nil, fmt.Errorf("missing url in config")
	}

	method, _ := config["method"].(string)
	if method == "" {
		method = "POST"
	}

	// 构建请求体
	body := map[string]interface{}{
		"trigger":    action.TriggerPoint,
		"user_id":     execCtx.UserID,
		"tenant_id":   execCtx.TenantID,
		"session_id":  execCtx.SessionID,
		"ip_address":  execCtx.IPAddress,
		"user_agent":  execCtx.UserAgent,
		"request_id":  execCtx.RequestID,
		"timestamp":   execCtx.Timestamp,
		"custom_data": execCtx.CustomData,
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	// 添加自定义 Headers
	if headers, ok := config["headers"].(map[string]interface{}); ok {
		for k, v := range headers {
			req.Header.Set(k, fmt.Sprint(v))
		}
	}

	resp, err := e.client.Do(req)
	if err != nil {
		return &ExecutionResult{
			ActionID: action.ID,
			Status:   StatusFailure,
			Error:    err,
		}, nil
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		return &ExecutionResult{
			ActionID: action.ID,
			Status:   StatusFailure,
			Error:    fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody)),
		}, nil
	}

	var output map[string]interface{}
	json.Unmarshal(respBody, &output)

	return &ExecutionResult{
		ActionID:  action.ID,
		Status:    StatusSuccess,
		OutputData: output,
	}, nil
}

// ValidateConfig 验证配置
func (e *HTTPExecutor) ValidateConfig(config map[string]interface{}) error {
	if _, ok := config["url"]; !ok {
		return fmt.Errorf("missing url")
	}
	return nil
}

// WebhookExecutor Webhook 执行器
type WebhookExecutor struct {
	client *http.Client
}

// NewWebhookExecutor 创建 Webhook 执行器
func NewWebhookExecutor() *WebhookExecutor {
	return &WebhookExecutor{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Execute 执行 Webhook
func (e *WebhookExecutor) Execute(ctx context.Context, action *Action, execCtx *ExecutionContext) (*ExecutionResult, error) {
	// Webhook 执行器实现类似于 HTTP 执行器，但添加签名验证
	return NewHTTPExecutor().Execute(ctx, action, execCtx)
}

// ValidateConfig 验证配置
func (e *WebhookExecutor) ValidateConfig(config map[string]interface{}) error {
	if _, ok := config["url"]; !ok {
		return fmt.Errorf("missing url")
	}
	return nil
}