package data

import (
	"context"
	"errors"
	"fmt"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	pkgmiddleware "github.com/aqcool/cool-platform/pkg/middleware"
)

// ErrCrossTenantMutation 表示当前租户上下文尝试写入或篡改其他租户的数据。
var ErrCrossTenantMutation = errors.New("mindcore: cross-tenant mutation is forbidden")

type tenantScopedMutation interface {
	TenantID() (int64, bool)
	SetTenantID(int64)
	WhereP(...func(*entsql.Selector))
}

// registerTenantGuard 为 MindCore ENT Client 挂载统一的租户读写拦截兜底。
// 对所有带 tenant_id 的实体：非超管且上下文存在有效租户时，自动约束写入与查询范围；
// 超管或显式调用 pkgmiddleware.SkipTenantScope(ctx) 的后台任务将放行。
func registerTenantGuard(client *ent.Client) {
	if client == nil {
		return
	}
	client.Use(tenantMutationHook())
	client.Intercept(tenantQueryInterceptor())
}

func resolveEnforcedTenantID(ctx context.Context) (int64, bool) {
	if ctx == nil || pkgmiddleware.IsTenantScopeSkipped(ctx) {
		return 0, false
	}
	if claims, ok := authn.FromContext(ctx); ok && claims.IsSuper {
		return 0, false
	}
	return pkgmiddleware.TenantScopeID(ctx)
}

func tenantMutationHook() ent.Hook {
	return func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			tenantID, enforced := resolveEnforcedTenantID(ctx)
			if !enforced {
				return next.Mutate(ctx, m)
			}
			tm, ok := m.(tenantScopedMutation)
			if !ok {
				return next.Mutate(ctx, m)
			}

			switch {
			case m.Op().Is(ent.OpCreate):
				if got, exists := tm.TenantID(); !exists || got == 0 {
					tm.SetTenantID(tenantID)
				} else if got != tenantID {
					return nil, fmt.Errorf("%w: context tenant %d cannot create %s for tenant %d", ErrCrossTenantMutation, tenantID, m.Type(), got)
				}
			case m.Op().Is(ent.OpUpdate | ent.OpUpdateOne):
				if got, exists := tm.TenantID(); exists && got != tenantID {
					return nil, fmt.Errorf("%w: context tenant %d cannot reassign %s to tenant %d", ErrCrossTenantMutation, tenantID, m.Type(), got)
				}
				tm.WhereP(tenantIDPredicate(tenantID))
			case m.Op().Is(ent.OpDelete | ent.OpDeleteOne):
				tm.WhereP(tenantIDPredicate(tenantID))
			}

			return next.Mutate(ctx, m)
		})
	}
}

func tenantQueryInterceptor() ent.Interceptor {
	return ent.TraverseFunc(func(ctx context.Context, q ent.Query) error {
		tenantID, enforced := resolveEnforcedTenantID(ctx)
		if !enforced {
			return nil
		}
		applyTenantQueryPredicate(q, tenantIDPredicate(tenantID))
		return nil
	})
}

func tenantIDPredicate(tenantID int64) func(*entsql.Selector) {
	return func(s *entsql.Selector) {
		s.Where(entsql.EQ(s.C("tenant_id"), tenantID))
	}
}

func applyTenantQueryPredicate(q ent.Query, pred func(*entsql.Selector)) {
	switch typed := q.(type) {
	case *ent.AgentQuery:
		typed.Where(pred)
	case *ent.AgentDatabaseQuery:
		typed.Where(pred)
	case *ent.AgentRunQuery:
		typed.Where(pred)
	case *ent.AgentToolQuery:
		typed.Where(pred)
	case *ent.AgentWorkflowQuery:
		typed.Where(pred)
	case *ent.ArtifactQuery:
		typed.Where(pred)
	case *ent.ChunkQuery:
		typed.Where(pred)
	case *ent.CredentialQuery:
		typed.Where(pred)
	case *ent.DatabaseFieldQuery:
		typed.Where(pred)
	case *ent.DatabaseQueryLogQuery:
		typed.Where(pred)
	case *ent.DatabaseRecordQuery:
		typed.Where(pred)
	case *ent.DatabaseSourceQuery:
		typed.Where(pred)
	case *ent.DatabaseTableQuery:
		typed.Where(pred)
	case *ent.EvaluationCaseQuery:
		typed.Where(pred)
	case *ent.EvaluationRunQuery:
		typed.Where(pred)
	case *ent.EvaluationSetQuery:
		typed.Where(pred)
	case *ent.FavoriteQuery:
		typed.Where(pred)
	case *ent.IntegrationQuery:
		typed.Where(pred)
	case *ent.IntegrationCapabilityQuery:
		typed.Where(pred)
	case *ent.IntegrationUsageQuery:
		typed.Where(pred)
	case *ent.KnowledgeQuery:
		typed.Where(pred)
	case *ent.KnowledgeGraphEntityQuery:
		typed.Where(pred)
	case *ent.KnowledgeGraphEvidenceQuery:
		typed.Where(pred)
	case *ent.KnowledgeGraphRelationQuery:
		typed.Where(pred)
	case *ent.KnowledgeItemQuery:
		typed.Where(pred)
	case *ent.KnowledgeVectorPointQuery:
		typed.Where(pred)
	case *ent.NodeExecutionQuery:
		typed.Where(pred)
	case *ent.PluginQuery:
		typed.Where(pred)
	case *ent.PluginOAuthAuthQuery:
		typed.Where(pred)
	case *ent.PromptTemplateQuery:
		typed.Where(pred)
	case *ent.SkillQuery:
		typed.Where(pred)
	case *ent.ToolQuery:
		typed.Where(pred)
	case *ent.ToolExecutionQuery:
		typed.Where(pred)
	case *ent.WorkflowQuery:
		typed.Where(pred)
	case *ent.WorkflowCheckpointQuery:
		typed.Where(pred)
	case *ent.WorkflowExecutionQuery:
		typed.Where(pred)
	case *ent.WorkflowReferenceQuery:
		typed.Where(pred)
	case *ent.WorkflowRunEventQuery:
		typed.Where(pred)
	}
}
