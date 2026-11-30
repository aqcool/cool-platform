package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type EvaluationRepo interface {
	CreateSet(context.Context, *ent.EvaluationSet) (*ent.EvaluationSet, error)
	GetSet(context.Context, int64) (*ent.EvaluationSet, error)
	ListSets(context.Context, EvaluationSetFilter, ...querybiz.ListOption) ([]*ent.EvaluationSet, int, error)
	CreateCase(context.Context, *ent.EvaluationCase) (*ent.EvaluationCase, error)
	ListCases(context.Context, EvaluationCaseFilter, ...querybiz.ListOption) ([]*ent.EvaluationCase, int, error)
	CreateRun(context.Context, *ent.EvaluationRun) (*ent.EvaluationRun, error)
	UpdateRun(context.Context, *ent.EvaluationRun) (*ent.EvaluationRun, error)
	ListRuns(context.Context, EvaluationRunFilter, ...querybiz.ListOption) ([]*ent.EvaluationRun, int, error)
	CountCases(context.Context, int64) (int, error)
	CountCasesBySetIDs(context.Context, int64, []int64) (map[int64]int, error)
}

// maxSyncEvaluationCases 限制单次同步评测的最大用例数，避免同步 HTTP/gRPC 请求长时间阻塞与超时。
const maxSyncEvaluationCases = 50

type EvaluationSetFilter struct {
	TenantID   int64
	TargetType string
	TargetID   int64
	Status     int
	Keyword    string
}

type EvaluationCaseFilter struct {
	TenantID  int64
	EvalSetID int64
	Status    int
}

type EvaluationRunFilter struct {
	TenantID   int64
	EvalSetID  int64
	CaseID     int64
	TargetType string
	TargetID   int64
	Status     int
}

type EvaluationUsecase struct {
	repo    EvaluationRepo
	log     *slog.Logger
	runtime *EvaluationRuntime
}

// EvaluationAgentRunner abstracts AgentRunUsecase for evaluation runs without importing biz/agent.
type EvaluationAgentRunner interface {
	RunAgent(ctx context.Context, req *v1.RunAgentRequest) (*v1.RunAgentResponse, error)
	GetAgentRun(ctx context.Context, req *v1.GetAgentRunRequest) (*v1.AgentRun, error)
}

// EvaluationWorkflowRunner abstracts WorkflowUsecase for evaluation runs without importing biz/workflow.
type EvaluationWorkflowRunner interface {
	RunWorkflow(ctx context.Context, req *v1.RunWorkflowRequest) (*v1.RunWorkflowResponse, error)
	GetRunTrace(ctx context.Context, req *v1.GetRunTraceRequest) (*v1.GetRunTraceResponse, error)
}

// EvaluationRuntime is the only execution dependency of the evaluator. It
// deliberately delegates to the existing Agent/Workflow usecases so an eval
// run has the same auth, tenant, session, trace and artifact semantics as a
// normal user-triggered run.
type EvaluationRuntime struct {
	agent    EvaluationAgentRunner
	workflow EvaluationWorkflowRunner
}

func NewEvaluationRuntime(agent EvaluationAgentRunner, workflow EvaluationWorkflowRunner) *EvaluationRuntime {
	return &EvaluationRuntime{agent: agent, workflow: workflow}
}

func NewEvaluationUsecase(repo EvaluationRepo, logger *slog.Logger) *EvaluationUsecase {
	return &EvaluationUsecase{repo: repo, log: logger}
}

func NewEvaluationUsecaseWithRuntime(repo EvaluationRepo, runtime *EvaluationRuntime, logger *slog.Logger) *EvaluationUsecase {
	return &EvaluationUsecase{repo: repo, runtime: runtime, log: logger}
}

func (uc *EvaluationUsecase) CreateEvaluationSet(ctx context.Context, req *v1.CreateEvaluationSetRequest) (*v1.EvaluationSet, error) {
	tenantID, err := tenantIDFromClaims(ctx)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.GetName())
	if name == "" {
		return nil, errors.BadRequest("EVALUATION_INVALID_INPUT", "评测集名称不能为空")
	}
	if err := validateOptionalJSON(req.GetConfigJson(), "config_json"); err != nil {
		return nil, err
	}
	set, err := uc.repo.CreateSet(ctx, &ent.EvaluationSet{
		TenantID:    tenantID,
		Name:        name,
		Description: req.GetDescription(),
		TargetType:  strings.TrimSpace(req.GetTargetType()),
		TargetID:    req.GetTargetId(),
		ConfigJSON:  req.GetConfigJson(),
		Status:      1,
	})
	if err != nil {
		return nil, err
	}
	return uc.toEvaluationSet(ctx, set), nil
}

func (uc *EvaluationUsecase) GetEvaluationSet(ctx context.Context, req *v1.GetEvaluationSetRequest) (*v1.GetEvaluationSetResponse, error) {
	if _, err := tenantIDFromClaims(ctx); err != nil {
		return nil, err
	}
	set, err := uc.repo.GetSet(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	resp := &v1.GetEvaluationSetResponse{Set: uc.toEvaluationSet(ctx, set)}
	if req.GetIncludeCases() {
		items, _, err := uc.repo.ListCases(ctx, EvaluationCaseFilter{TenantID: set.TenantID, EvalSetID: set.ID}, querybiz.ListLimit(500))
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			resp.Cases = append(resp.Cases, toEvaluationCase(item))
		}
	}
	return resp, nil
}

func (uc *EvaluationUsecase) ListEvaluationSets(ctx context.Context, req *v1.ListEvaluationSetsRequest) (*v1.ListEvaluationSetsResponse, error) {
	tenantID, err := tenantIDFromClaims(ctx)
	if err != nil {
		return nil, err
	}
	items, total, err := uc.repo.ListSets(ctx, EvaluationSetFilter{
		TenantID:   tenantID,
		TargetType: strings.TrimSpace(req.GetTargetType()),
		TargetID:   req.GetTargetId(),
		Status:     int(req.GetStatus()),
		Keyword:    strings.TrimSpace(req.GetKeyword()),
	}, querybiz.WithPage(querybiz.DefaultPage(req.GetPage()), querybiz.DefaultPageSize(req.GetPageSize())))
	if err != nil {
		return nil, err
	}
	setIDs := make([]int64, 0, len(items))
	for _, item := range items {
		setIDs = append(setIDs, item.ID)
	}
	caseCounts := map[int64]int{}
	if len(setIDs) > 0 {
		caseCounts, err = uc.repo.CountCasesBySetIDs(ctx, tenantID, setIDs)
		if err != nil {
			return nil, err
		}
	}
	resp := &v1.ListEvaluationSetsResponse{Total: int32(total)}
	for _, item := range items {
		resp.Items = append(resp.Items, toEvaluationSetWithCount(item, caseCounts[item.ID]))
	}
	return resp, nil
}

func (uc *EvaluationUsecase) AddEvaluationCase(ctx context.Context, req *v1.AddEvaluationCaseRequest) (*v1.EvaluationCase, error) {
	tenantID, err := tenantIDFromClaims(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.GetName()) == "" {
		return nil, errors.BadRequest("EVALUATION_INVALID_INPUT", "评测用例名称不能为空")
	}
	set, err := uc.repo.GetSet(ctx, req.GetEvalSetId())
	if err != nil {
		return nil, err
	}
	if set.TenantID != tenantID {
		return nil, authz.ErrForbidden
	}
	if err := validateEvaluationCaseJSON(req); err != nil {
		return nil, err
	}
	item, err := uc.repo.CreateCase(ctx, &ent.EvaluationCase{
		TenantID:        tenantID,
		EvalSetID:       req.GetEvalSetId(),
		Name:            strings.TrimSpace(req.GetName()),
		InputJSON:       req.GetInputJson(),
		ExpectedJSON:    req.GetExpectedJson(),
		RubricsJSON:     req.GetRubricsJson(),
		ToolFixtureJSON: req.GetToolFixtureJson(),
		MetadataJSON:    req.GetMetadataJson(),
		Status:          1,
	})
	if err != nil {
		return nil, err
	}
	return toEvaluationCase(item), nil
}

func (uc *EvaluationUsecase) ListEvaluationCases(ctx context.Context, req *v1.ListEvaluationCasesRequest) (*v1.ListEvaluationCasesResponse, error) {
	tenantID, err := tenantIDFromClaims(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := uc.repo.GetSet(ctx, req.GetEvalSetId()); err != nil {
		return nil, err
	}
	items, total, err := uc.repo.ListCases(ctx, EvaluationCaseFilter{
		TenantID:  tenantID,
		EvalSetID: req.GetEvalSetId(),
		Status:    int(req.GetStatus()),
	}, querybiz.WithPage(querybiz.DefaultPage(req.GetPage()), querybiz.DefaultPageSize(req.GetPageSize())))
	if err != nil {
		return nil, err
	}
	resp := &v1.ListEvaluationCasesResponse{Total: int32(total)}
	for _, item := range items {
		resp.Items = append(resp.Items, toEvaluationCase(item))
	}
	return resp, nil
}

func (uc *EvaluationUsecase) CreateEvaluationRun(ctx context.Context, req *v1.CreateEvaluationRunRequest) (*v1.EvaluationRun, error) {
	tenantID, err := tenantIDFromClaims(ctx)
	if err != nil {
		return nil, err
	}
	set, err := uc.repo.GetSet(ctx, req.GetEvalSetId())
	if err != nil {
		return nil, err
	}
	if set.TenantID != tenantID {
		return nil, authz.ErrForbidden
	}
	if err := validateEvaluationRunJSON(req); err != nil {
		return nil, err
	}
	status := int(req.GetStatus())
	if status == 0 {
		status = 1
	}
	targetType := strings.TrimSpace(req.GetTargetType())
	targetID := req.GetTargetId()
	if targetType == "" {
		targetType = set.TargetType
	}
	if targetID == 0 {
		targetID = set.TargetID
	}
	run, err := uc.repo.CreateRun(ctx, &ent.EvaluationRun{
		TenantID:           tenantID,
		EvalSetID:          req.GetEvalSetId(),
		CaseID:             req.GetCaseId(),
		TargetType:         targetType,
		TargetID:           targetID,
		Status:             status,
		MetricResultsJSON:  req.GetMetricResultsJson(),
		ResultJSON:         req.GetResultJson(),
		ToolTrajectoryJSON: req.GetToolTrajectoryJson(),
		TraceID:            strings.TrimSpace(req.GetTraceId()),
		SpanID:             strings.TrimSpace(req.GetSpanId()),
		ErrorMessage:       req.GetErrorMessage(),
		DurationMs:         req.GetDurationMs(),
	})
	if err != nil {
		return nil, err
	}
	return toEvaluationRun(run), nil
}

func (uc *EvaluationUsecase) ListEvaluationRuns(ctx context.Context, req *v1.ListEvaluationRunsRequest) (*v1.ListEvaluationRunsResponse, error) {
	tenantID, err := tenantIDFromClaims(ctx)
	if err != nil {
		return nil, err
	}
	items, total, err := uc.repo.ListRuns(ctx, EvaluationRunFilter{
		TenantID:   tenantID,
		EvalSetID:  req.GetEvalSetId(),
		CaseID:     req.GetCaseId(),
		TargetType: strings.TrimSpace(req.GetTargetType()),
		TargetID:   req.GetTargetId(),
		Status:     int(req.GetStatus()),
	}, querybiz.WithPage(querybiz.DefaultPage(req.GetPage()), querybiz.DefaultPageSize(req.GetPageSize())))
	if err != nil {
		return nil, err
	}
	resp := &v1.ListEvaluationRunsResponse{Total: int32(total)}
	for _, item := range items {
		resp.Items = append(resp.Items, toEvaluationRun(item))
	}
	return resp, nil
}

// RunEvaluationSet executes every active case against the configured Agent or
// Workflow. Each case gets its own persisted EvaluationRun, while the actual
// runtime call is delegated to the same production usecase used by the UI.
func (uc *EvaluationUsecase) RunEvaluationSet(ctx context.Context, req *v1.RunEvaluationSetRequest) (*v1.RunEvaluationSetResponse, error) {
	tenantID, err := tenantIDFromClaims(ctx)
	if err != nil {
		return nil, err
	}
	if uc.runtime == nil || (uc.runtime.agent == nil && uc.runtime.workflow == nil) {
		return nil, errors.BadRequest("EVALUATION_RUNTIME", "评测运行环境未配置")
	}
	set, err := uc.repo.GetSet(ctx, req.GetEvalSetId())
	if err != nil {
		return nil, err
	}
	if set.TenantID != tenantID {
		return nil, authz.ErrForbidden
	}
	targetType := strings.ToLower(strings.TrimSpace(req.GetTargetType()))
	if targetType == "" {
		targetType = strings.ToLower(strings.TrimSpace(set.TargetType))
	}
	targetID := req.GetTargetId()
	if targetID == 0 {
		targetID = set.TargetID
	}
	if targetID <= 0 || (targetType != "agent" && targetType != "workflow") {
		return nil, errors.BadRequest("EVALUATION_TARGET", "评测目标必须是具有有效 ID 的智能体或工作流")
	}
	if targetType == "agent" && uc.runtime.agent == nil {
		return nil, errors.BadRequest("EVALUATION_RUNTIME", "智能体评测运行环境未配置")
	}
	if targetType == "workflow" && uc.runtime.workflow == nil {
		return nil, errors.BadRequest("EVALUATION_RUNTIME", "工作流评测运行环境未配置")
	}

	maxCases := int(req.GetMaxCases())
	if maxCases > maxSyncEvaluationCases {
		return nil, errors.BadRequest(
			"EVALUATION_MAX_CASES_EXCEEDED",
			fmt.Sprintf("单次同步评测最多支持 %d 条用例，请调小 max_cases 后重试", maxSyncEvaluationCases),
		)
	}
	queryLimit := maxCases
	if queryLimit <= 0 {
		queryLimit = maxSyncEvaluationCases
	}
	cases, total, err := uc.repo.ListCases(ctx, EvaluationCaseFilter{TenantID: tenantID, EvalSetID: set.ID, Status: 1}, querybiz.ListLimit(queryLimit))
	if err != nil {
		return nil, err
	}
	if (maxCases <= 0 && total > maxSyncEvaluationCases) || len(cases) > maxSyncEvaluationCases {
		actualCount := total
		if len(cases) > actualCount {
			actualCount = len(cases)
		}
		return nil, errors.BadRequest(
			"EVALUATION_MAX_CASES_EXCEEDED",
			fmt.Sprintf("当前评测集包含 %d 条活跃用例，超过单次同步评测上限 %d，请通过 max_cases 限制执行数量", actualCount, maxSyncEvaluationCases),
		)
	}
	result := &v1.RunEvaluationSetResponse{EvalSetId: set.ID, TotalCases: int32(len(cases))}
	for _, evalCase := range cases {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		run, runErr := uc.executeEvaluationCase(ctx, tenantID, set, evalCase, targetType, targetID)
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if runErr != nil {
			result.FailedCases++
		} else {
			result.SucceededCases++
		}
		if run != nil {
			result.Runs = append(result.Runs, run)
			var metrics map[string]any
			if json.Unmarshal([]byte(run.GetMetricResultsJson()), &metrics) == nil {
				if passed, ok := metrics["passed"].(bool); ok && passed {
					result.MetricPassedCases++
				} else if runErr == nil {
					result.MetricFailedCases++
				}
			}
		}
		if runErr != nil && req.GetFailFast() {
			break
		}
	}
	if result.FailedCases > 0 {
		result.Status = 3
	} else {
		result.Status = 2
	}
	if result.TotalCases > 0 {
		result.PassRate = float64(result.MetricPassedCases) / float64(result.TotalCases)
	}
	return result, nil
}

func (uc *EvaluationUsecase) executeEvaluationCase(ctx context.Context, tenantID int64, set *ent.EvaluationSet, evalCase *ent.EvaluationCase, targetType string, targetID int64) (*v1.EvaluationRun, error) {
	started := time.Now()
	sessionID := fmt.Sprintf("evaluation/%d/%d/%s", set.ID, evalCase.ID, uuid.NewString())
	run, err := uc.repo.CreateRun(ctx, &ent.EvaluationRun{
		TenantID:   tenantID,
		EvalSetID:  set.ID,
		CaseID:     evalCase.ID,
		TargetType: targetType,
		TargetID:   targetID,
		Status:     1,
	})
	if err != nil {
		return nil, err
	}

	outputJSON, answer, traceID, spanID, workflowExecutionID, trajectoryJSON, execErr := uc.invokeEvaluationTarget(ctx, targetType, targetID, sessionID, evalCase.InputJSON)
	metrics, evalErr := evaluateCaseOutput(evalCase.ExpectedJSON, evalCase.RubricsJSON, answer, outputJSON, execErr)
	runErr := execErr
	if runErr == nil && evalErr != nil {
		runErr = evalErr
	}
	resultPayload := map[string]any{
		"case_id":               evalCase.ID,
		"session_id":            sessionID,
		"target_type":           targetType,
		"target_id":             targetID,
		"output_json":           outputJSON,
		"answer":                answer,
		"workflow_execution_id": workflowExecutionID,
	}
	metricJSON := MustJSON(metrics)
	resultJSON := MustJSON(resultPayload)
	if strings.TrimSpace(trajectoryJSON) == "" {
		trajectoryJSON = extractEvaluationTrajectory(outputJSON)
	}
	patch := &ent.EvaluationRun{
		ID:                 run.ID,
		TenantID:           tenantID,
		EvalSetID:          set.ID,
		CaseID:             evalCase.ID,
		TargetType:         targetType,
		TargetID:           targetID,
		Status:             2,
		MetricResultsJSON:  metricJSON,
		ResultJSON:         resultJSON,
		ToolTrajectoryJSON: trajectoryJSON,
		TraceID:            traceID,
		SpanID:             spanID,
		DurationMs:         time.Since(started).Milliseconds(),
	}
	if runErr != nil {
		patch.Status = 3
		patch.ErrorMessage = runErr.Error()
	}
	updated, updateErr := uc.repo.UpdateRun(ctx, patch)
	if updateErr != nil {
		return nil, updateErr
	}
	return toEvaluationRun(updated), runErr
}

func (uc *EvaluationUsecase) invokeEvaluationTarget(ctx context.Context, targetType string, targetID int64, sessionID, inputJSON string) (outputJSON, answer, traceID, spanID string, workflowExecutionID int64, trajectoryJSON string, err error) {
	inputJSON = strings.TrimSpace(inputJSON)
	if inputJSON == "" {
		inputJSON = "{}"
	}
	switch targetType {
	case "agent":
		resp, runErr := uc.runtime.agent.RunAgent(ctx, &v1.RunAgentRequest{AgentId: targetID, SessionId: sessionID, InputJson: inputJSON})
		if runErr != nil {
			return "", "", "", "", 0, "", runErr
		}
		if resp == nil {
			return "", "", "", "", 0, "", errors.InternalServer("EVALUATION_RUNTIME", "智能体未返回响应")
		}
		outputJSON = resp.GetOutputJson()
		answer = strings.TrimSpace(resp.GetAnswer())
		traceID, spanID, _ = AgentRunOutputMetadata(outputJSON)
		if detail, detailErr := uc.runtime.agent.GetAgentRun(ctx, &v1.GetAgentRunRequest{Id: resp.GetRunId()}); detailErr == nil && detail != nil {
			trajectoryJSON = MustJSON(map[string]any{
				"tool_results":     detail.GetToolResults(),
				"database_results": detail.GetDatabaseResults(),
				"artifact_refs":    detail.GetArtifactRefs(),
			})
		}
		return outputJSON, answer, traceID, spanID, resp.GetWorkflowExecutionId(), trajectoryJSON, nil
	case "workflow":
		resp, runErr := uc.runtime.workflow.RunWorkflow(ctx, &v1.RunWorkflowRequest{Id: targetID, SessionId: sessionID, InputJson: inputJSON})
		if runErr != nil {
			return "", "", "", "", 0, "", runErr
		}
		if resp == nil {
			return "", "", "", "", 0, "", errors.InternalServer("EVALUATION_RUNTIME", "工作流未返回响应")
		}
		outputJSON = resp.GetOutputJson()
		answer = ExtractAgentAnswer(outputJSON)
		if answer == "" {
			answer = strings.TrimSpace(outputJSON)
		}
		if trace, traceErr := uc.runtime.workflow.GetRunTrace(ctx, &v1.GetRunTraceRequest{RunId: resp.GetRunId()}); traceErr == nil && trace != nil {
			trajectoryJSON = MustJSON(map[string]any{
				"node_results":     trace.GetNodeResults(),
				"tool_results":     trace.GetToolResults(),
				"database_results": trace.GetDatabaseResults(),
			})
		}
		return outputJSON, answer, "", "", resp.GetRunId(), trajectoryJSON, nil
	default:
		return "", "", "", "", 0, "", errors.BadRequest("EVALUATION_TARGET", "不支持的评测目标类型")
	}
}

func evaluateCaseOutput(expectedJSON, rubricsJSON, answer, outputJSON string, execErr error) (map[string]any, error) {
	metrics := map[string]any{"passed": execErr == nil, "score": float64(0)}
	if execErr != nil {
		metrics["error"] = execErr.Error()
		return metrics, nil
	}
	expectedJSON = strings.TrimSpace(expectedJSON)
	actual := strings.TrimSpace(answer)
	if expectedJSON != "" {
		metrics["exact_match"] = matchExactValue(expectedJSON, actual, outputJSON)
	}
	rubric := map[string]any{}
	if strings.TrimSpace(rubricsJSON) != "" {
		if err := json.Unmarshal([]byte(rubricsJSON), &rubric); err != nil {
			rubricErr := errors.BadRequest("EVALUATION_INVALID_RUBRIC", fmt.Sprintf("invalid rubrics_json: %v", err))
			metrics["passed"] = false
			metrics["error"] = rubricErr.Error()
			return metrics, rubricErr
		}
		// 仅允许已知规则键，防止未实现的规则（如 llm_judge、regex）被静默忽略而产生假阳性。
		unsupportedKeys := make([]string, 0)
		for key := range rubric {
			if key != "exact_match" && key != "contains" {
				unsupportedKeys = append(unsupportedKeys, key)
			}
		}
		if len(unsupportedKeys) > 0 {
			sort.Strings(unsupportedKeys)
			rubricErr := errors.BadRequest(
				"EVALUATION_UNSUPPORTED_RUBRIC",
				fmt.Sprintf("不支持的评测规则: %s（当前仅支持 exact_match、contains）", strings.Join(unsupportedKeys, ", ")),
			)
			metrics["passed"] = false
			metrics["error"] = rubricErr.Error()
			return metrics, rubricErr
		}
	}
	if exactRule, ok := rubric["exact_match"]; ok {
		switch value := exactRule.(type) {
		case bool:
			if value {
				if _, exists := metrics["exact_match"]; !exists {
					metrics["exact_match"] = actual == ""
				}
			} else {
				delete(metrics, "exact_match")
			}
		case string:
			metrics["exact_match"] = strings.TrimSpace(value) == actual
		default:
			rawExpected, _ := json.Marshal(value)
			metrics["exact_match"] = matchExactValue(string(rawExpected), actual, outputJSON)
		}
	}
	if contains, ok := rubric["contains"]; ok {
		values := []string{}
		switch value := contains.(type) {
		case string:
			values = append(values, value)
		case []any:
			for _, item := range value {
				text, ok := item.(string)
				if !ok {
					rubricErr := errors.BadRequest("EVALUATION_INVALID_RUBRIC", "contains 规则数组元素必须为字符串")
					metrics["passed"] = false
					metrics["error"] = rubricErr.Error()
					return metrics, rubricErr
				}
				values = append(values, text)
			}
		default:
			rubricErr := errors.BadRequest("EVALUATION_INVALID_RUBRIC", "contains 规则必须为字符串或字符串数组")
			metrics["passed"] = false
			metrics["error"] = rubricErr.Error()
			return metrics, rubricErr
		}
		matched := true
		for _, value := range values {
			matched = matched && strings.Contains(actual, value)
		}
		metrics["contains"] = matched
	}
	passed := true
	if value, ok := metrics["exact_match"].(bool); ok {
		passed = passed && value
	}
	if value, ok := metrics["contains"].(bool); ok {
		passed = passed && value
	}
	if expectedJSON == "" && len(rubric) == 0 {
		passed = true
	}
	metrics["passed"] = passed
	if passed {
		metrics["score"] = float64(1)
	}
	return metrics, nil
}

func matchExactValue(expectedJSON, actual, outputJSON string) bool {
	var expected any
	var actualValue any
	if json.Unmarshal([]byte(expectedJSON), &expected) == nil && json.Unmarshal([]byte(outputJSON), &actualValue) == nil {
		return jsonValueEqual(expected, actualValue)
	}
	return strings.TrimSpace(expectedJSON) == actual
}

func jsonValueEqual(left, right any) bool {
	leftJSON, _ := json.Marshal(left)
	rightJSON, _ := json.Marshal(right)
	return string(leftJSON) == string(rightJSON)
}

func extractEvaluationTrajectory(outputJSON string) string {
	var payload map[string]any
	if json.Unmarshal([]byte(outputJSON), &payload) != nil {
		return "[]"
	}
	if steps, ok := payload["steps"]; ok {
		return MustJSON(steps)
	}
	return "[]"
}

func (uc *EvaluationUsecase) toEvaluationSet(ctx context.Context, e *ent.EvaluationSet) *v1.EvaluationSet {
	if e == nil {
		return nil
	}
	count, _ := uc.repo.CountCases(ctx, e.ID)
	return toEvaluationSetWithCount(e, count)
}

func toEvaluationSetWithCount(e *ent.EvaluationSet, count int) *v1.EvaluationSet {
	if e == nil {
		return nil
	}
	return &v1.EvaluationSet{
		Id:          e.ID,
		TenantId:    e.TenantID,
		Name:        e.Name,
		Description: e.Description,
		TargetType:  e.TargetType,
		TargetId:    e.TargetID,
		ConfigJson:  e.ConfigJSON,
		Status:      int32(e.Status),
		CaseCount:   int32(count),
		CreatedAt:   timestamppb.New(e.CreatedAt),
		UpdatedAt:   timestamppb.New(e.UpdatedAt),
	}
}

func toEvaluationCase(e *ent.EvaluationCase) *v1.EvaluationCase {
	if e == nil {
		return nil
	}
	return &v1.EvaluationCase{
		Id:              e.ID,
		TenantId:        e.TenantID,
		EvalSetId:       e.EvalSetID,
		Name:            e.Name,
		InputJson:       e.InputJSON,
		ExpectedJson:    e.ExpectedJSON,
		RubricsJson:     e.RubricsJSON,
		ToolFixtureJson: e.ToolFixtureJSON,
		MetadataJson:    e.MetadataJSON,
		Status:          int32(e.Status),
		CreatedAt:       timestamppb.New(e.CreatedAt),
		UpdatedAt:       timestamppb.New(e.UpdatedAt),
	}
}

func toEvaluationRun(e *ent.EvaluationRun) *v1.EvaluationRun {
	if e == nil {
		return nil
	}
	return &v1.EvaluationRun{
		Id:                 e.ID,
		TenantId:           e.TenantID,
		EvalSetId:          e.EvalSetID,
		CaseId:             e.CaseID,
		TargetType:         e.TargetType,
		TargetId:           e.TargetID,
		Status:             int32(e.Status),
		MetricResultsJson:  e.MetricResultsJSON,
		ResultJson:         e.ResultJSON,
		ToolTrajectoryJson: e.ToolTrajectoryJSON,
		TraceId:            e.TraceID,
		SpanId:             e.SpanID,
		ErrorMessage:       e.ErrorMessage,
		DurationMs:         e.DurationMs,
		CreatedAt:          timestamppb.New(e.CreatedAt),
		UpdatedAt:          timestamppb.New(e.UpdatedAt),
	}
}

func tenantIDFromClaims(ctx context.Context) (int64, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return 0, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID
	return tenantID, nil
}

func validateEvaluationCaseJSON(req *v1.AddEvaluationCaseRequest) error {
	for _, item := range []struct {
		name  string
		value string
	}{
		{"input_json", req.GetInputJson()},
		{"expected_json", req.GetExpectedJson()},
		{"rubrics_json", req.GetRubricsJson()},
		{"tool_fixture_json", req.GetToolFixtureJson()},
		{"metadata_json", req.GetMetadataJson()},
	} {
		if err := validateOptionalJSON(item.value, item.name); err != nil {
			return err
		}
	}
	return nil
}

func validateEvaluationRunJSON(req *v1.CreateEvaluationRunRequest) error {
	for _, item := range []struct {
		name  string
		value string
	}{
		{"metric_results_json", req.GetMetricResultsJson()},
		{"result_json", req.GetResultJson()},
		{"tool_trajectory_json", req.GetToolTrajectoryJson()},
	} {
		if err := validateOptionalJSON(item.value, item.name); err != nil {
			return err
		}
	}
	return nil
}

func validateOptionalJSON(value, name string) error {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	if !json.Valid([]byte(value)) {
		return errors.BadRequest("EVALUATION_INVALID_JSON", name+" 必须是有效的 JSON")
	}
	return nil
}
