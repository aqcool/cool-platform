package data

import (
	"context"
	"fmt"

	entgo "entgo.io/ent"
	filebiz "github.com/aqcool/cool-platform/app/storage/internal/biz/file"
	"github.com/aqcool/cool-platform/app/storage/internal/data/ent"
	"github.com/aqcool/cool-platform/app/storage/internal/data/ent/file"
	"github.com/aqcool/cool-platform/pkg/authn"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
)

// attachTenantGuard 为 Storage ENT Client 挂载默认租户读写拦截兜底，
// 防止仓储层遗漏 tenant_id 过滤或校验导致跨租户读写。
func attachTenantGuard(client *ent.Client) {
	if client == nil {
		return
	}
	client.Use(fileTenantMutationHook())
	client.Intercept(fileTenantQueryInterceptor())
}

// resolveGuardTenantID 返回当前上下文需要强制执行的租户 ID。
// 显式跳过租户隔离（SkipTenantScope）、平台超管（IsSuper）以及无租户上下文的后台任务直接放行。
func resolveGuardTenantID(ctx context.Context) (int64, bool) {
	tenantID, ok := pkgMiddleware.TenantScopeID(ctx)
	if !ok {
		return 0, false
	}
	if claims, ok := authn.FromContext(ctx); ok && claims.IsSuper {
		return 0, false
	}
	return tenantID, true
}

func fileTenantMutationHook() ent.Hook {
	return func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			fm, ok := m.(*ent.FileMutation)
			if !ok {
				return next.Mutate(ctx, m)
			}

			tenantID, enforced := resolveGuardTenantID(ctx)
			if !enforced {
				return next.Mutate(ctx, m)
			}

			switch {
			case fm.Op().Is(ent.OpCreate):
				if targetTenantID, exists := fm.TenantID(); !exists || targetTenantID == 0 {
					fm.SetTenantID(tenantID)
				} else if targetTenantID != tenantID {
					return nil, fmt.Errorf("%w: create file tenant_id=%d mismatch current tenant_id=%d", filebiz.ErrTenantIsolation, targetTenantID, tenantID)
				}
			case fm.Op().Is(ent.OpUpdate | ent.OpUpdateOne):
				if targetTenantID, exists := fm.TenantID(); exists && targetTenantID != tenantID {
					return nil, fmt.Errorf("%w: update file tenant_id=%d mismatch current tenant_id=%d", filebiz.ErrTenantIsolation, targetTenantID, tenantID)
				}
				if delta, exists := fm.AddedTenantID(); exists && delta != 0 {
					return nil, fmt.Errorf("%w: cannot modify file tenant_id", filebiz.ErrTenantIsolation)
				}
				fm.Where(file.TenantID(tenantID))
			case fm.Op().Is(ent.OpDelete | ent.OpDeleteOne):
				fm.Where(file.TenantID(tenantID))
			}

			return next.Mutate(ctx, m)
		})
	}
}

func fileTenantQueryInterceptor() ent.Interceptor {
	return entgo.TraverseFunc(func(ctx context.Context, q entgo.Query) error {
		fq, ok := q.(*ent.FileQuery)
		if !ok {
			return nil
		}

		tenantID, enforced := resolveGuardTenantID(ctx)
		if !enforced {
			return nil
		}

		fq.Where(file.TenantID(tenantID))
		return nil
	})
}
