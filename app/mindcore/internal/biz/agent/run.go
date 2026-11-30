package agent

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	workflowbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	AgentRunStatusRunning     = 1
	AgentRunStatusSuccess     = 2
	AgentRunStatusFailed      = 3
	AgentRunStatusInterrupted = 4
)

type AgentRunRepo interface {
	CreateRun(context.Context, *ent.AgentRun) (*ent.AgentRun, error)
	CompleteRun(context.Context, int64, AgentRunCompletion) (*ent.AgentRun, error)
	GetRun(context.Context, int64) (*ent.AgentRun, error)
	ListRuns(context.Context, AgentRunFilter, ...querybiz.ListOption) ([]*ent.AgentRun, int, error)
	ListToolExecutions(context.Context, []int64) ([]*ent.ToolExecution, error)
	ListDatabaseQueryLogs(context.Context, []int64) ([]*ent.DatabaseQueryLog, error)
}

type AgentRunCompletion struct {
	Status              int
	WorkflowExecutionID int64
	OutputJSON          string
	ErrorCode           string
	ErrorMessage        string
	DurationMs          int64
	TokenUsageJSON      string
	TraceID             string
	SpanID              string
}

type AgentRunFilter struct {
	TenantID    int64
	UserID      string
	AgentID     int64
	SessionID   string
	RuntimeKind string
	Status      int
}

func (uc *AgentRunUsecase) GetAgentRun(ctx context.Context, req *v1.GetAgentRunRequest) (*v1.AgentRun, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	run, err := uc.agentRun.GetRun(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if run.TenantID != claims.TenantID {
		return nil, authz.ErrForbidden
	}
	// 运行记录属于个人执行历史，非平台超管仅允许查询本人产生的记录。
	if !claims.IsSuper && run.UserID != agentRunUserID(claims) {
		return nil, authz.ErrForbidden
	}
	executionIDs := []int64{run.ID}
	if run.WorkflowExecutionID != nil && *run.WorkflowExecutionID > 0 && *run.WorkflowExecutionID != run.ID {
		executionIDs = append(executionIDs, *run.WorkflowExecutionID)
	}
	tools, err := uc.agentRun.ListToolExecutions(ctx, executionIDs)
	if err != nil {
		return nil, err
	}
	databaseLogs, err := uc.agentRun.ListDatabaseQueryLogs(ctx, executionIDs)
	if err != nil {
		return nil, err
	}
	detail := agentRunToProto(run)
	detail.ToolResults = make([]*v1.ToolExecutionResult, len(tools))
	artifactPayloads := make([]string, 0, len(tools)+1)
	artifactPayloads = append(artifactPayloads, run.OutputJSON)
	for i, item := range tools {
		detail.ToolResults[i] = workflowbiz.ConvertToolExecutionResultToProto(item)
		artifactPayloads = append(artifactPayloads, item.ResponseJSON)
	}
	detail.DatabaseResults = make([]*v1.DatabaseQueryResult, len(databaseLogs))
	for i, item := range databaseLogs {
		detail.DatabaseResults[i] = workflowbiz.ConvertDatabaseQueryResultToProto(item)
		artifactPayloads = append(artifactPayloads, item.OutputJSON)
	}
	detail.ArtifactRefs = CollectAgentArtifactRefs(artifactPayloads...)
	return detail, nil
}

func (uc *AgentRunUsecase) ListAgentRuns(ctx context.Context, req *v1.ListAgentRunsRequest) (*v1.ListAgentRunsResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID
	page := int(req.GetPage())
	pageSize := int(req.GetPageSize())
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	filter := AgentRunFilter{
		TenantID:    tenantID,
		AgentID:     req.GetAgentId(),
		SessionID:   strings.TrimSpace(req.GetSessionId()),
		RuntimeKind: strings.TrimSpace(req.GetRuntimeKind()),
		Status:      int(req.GetStatus()),
	}
	if !claims.IsSuper {
		filter.UserID = agentRunUserID(claims)
	}
	items, total, err := uc.agentRun.ListRuns(ctx, filter, querybiz.ListOffset((page-1)*pageSize), querybiz.ListLimit(pageSize))
	if err != nil {
		return nil, err
	}
	resp := &v1.ListAgentRunsResponse{Items: make([]*v1.AgentRun, 0, len(items)), Total: int32(total)}
	for _, item := range items {
		resp.Items = append(resp.Items, agentRunToProto(item))
	}
	return resp, nil
}

func agentRunToProto(run *ent.AgentRun) *v1.AgentRun {
	if run == nil {
		return nil
	}
	out := &v1.AgentRun{
		Id:             run.ID,
		TenantId:       run.TenantID,
		AgentId:        run.AgentID,
		SessionId:      run.SessionID,
		UserId:         run.UserID,
		RuntimeKind:    run.RuntimeKind,
		Status:         int32(run.Status),
		InputJson:      run.InputJSON,
		OutputJson:     run.OutputJSON,
		ErrorCode:      run.ErrorCode,
		ErrorMessage:   run.ErrorMessage,
		DurationMs:     run.DurationMs,
		TokenUsageJson: run.TokenUsageJSON,
		TraceId:        run.TraceID,
		SpanId:         run.SpanID,
		CreatedAt:      timestamppb.New(run.CreatedAt),
		UpdatedAt:      timestamppb.New(run.UpdatedAt),
	}
	if run.WorkflowExecutionID != nil {
		out.WorkflowExecutionId = *run.WorkflowExecutionID
	}
	return out
}

// CollectAgentArtifactRefs extracts runtime artifact identities for run detail and historical indexing.
func CollectAgentArtifactRefs(payloads ...string) []*v1.AgentArtifactRef {
	refs := make([]*v1.AgentArtifactRef, 0)
	seen := make(map[string]struct{})
	var visit func(any)
	visit = func(value any) {
		switch item := value.(type) {
		case map[string]any:
			if rawRef, ok := item["ref"].(string); ok && strings.HasPrefix(rawRef, "artifact://") {
				ref := &v1.AgentArtifactRef{
					ToolCallId: artifactStringValue(item["tool_call_id"]),
					Name:       artifactStringValue(item["name"]),
					Version:    int32Value(item["version"]),
					Ref:        rawRef,
				}
				fillArtifactRefIdentity(ref)
				key := ref.Ref
				if _, exists := seen[key]; !exists {
					seen[key] = struct{}{}
					refs = append(refs, ref)
				}
			}
			for _, child := range item {
				visit(child)
			}
		case []any:
			for _, child := range item {
				visit(child)
			}
		case string:
			if strings.HasPrefix(item, "artifact://") {
				ref := &v1.AgentArtifactRef{Ref: item}
				fillArtifactRefIdentity(ref)
				key := ref.Ref
				if _, exists := seen[key]; !exists {
					seen[key] = struct{}{}
					refs = append(refs, ref)
				}
			}
		}
	}
	for _, raw := range payloads {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		var payload any
		if json.Unmarshal([]byte(raw), &payload) == nil {
			visit(payload)
		}
	}
	return refs
}

func artifactStringValue(value any) string {
	text, _ := value.(string)
	return text
}

func int32Value(value any) int32 {
	switch number := value.(type) {
	case float64:
		return int32(number)
	case string:
		parsed, _ := strconv.ParseInt(number, 10, 32)
		return int32(parsed)
	default:
		return 0
	}
}

func fillArtifactRefIdentity(ref *v1.AgentArtifactRef) {
	identity := strings.TrimPrefix(ref.Ref, "artifact://")
	separator := strings.LastIndex(identity, "@")
	if separator < 0 {
		if ref.Name == "" {
			ref.Name = identity
		}
		return
	}
	if ref.Name == "" {
		ref.Name = identity[:separator]
	}
	if ref.Version == 0 {
		version, _ := strconv.ParseInt(identity[separator+1:], 10, 32)
		ref.Version = int32(version)
	}
}
