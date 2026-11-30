package data

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/imconversation"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/imfile"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/immessage"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/imparticipant"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/impresence"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/notification"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/sendlog"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/template"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/verificationcode"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
)

const tenantIDColumn = "tenant_id"

// tenantScopedMutation 匹配 message 服务中所有携带 tenant_id 字段的 ENT Mutation。
type tenantScopedMutation interface {
	TenantID() (int64, bool)
	SetTenantID(int64)
	WhereP(...func(*sql.Selector))
}

// registerTenantGuard 为 message ENT Client 挂载数据层租户读写隔离兜底。
// 当请求上下文非平台超管、未显式调用 SkipTenantScope 且存在有效租户 ID 时生效。
func registerTenantGuard(client *ent.Client) {
	if client == nil {
		return
	}
	client.Use(tenantMutationHook())
	client.Intercept(tenantQueryInterceptor())
}

// effectiveTenantScope 返回当前上下文应当强制施加的租户 ID。
// 平台超管、显式 SkipTenantScope 或无租户上下文的后台任务返回 (_, false)。
func effectiveTenantScope(ctx context.Context) (int64, bool) {
	if pkgMiddleware.IsTenantScopeSkipped(ctx) {
		return 0, false
	}
	if claims, ok := authn.FromContext(ctx); ok && claims.IsSuper {
		return 0, false
	}
	return pkgMiddleware.TenantScopeID(ctx)
}

func tenantMutationHook() ent.Hook {
	return func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			tenantID, scoped := effectiveTenantScope(ctx)
			if !scoped {
				return next.Mutate(ctx, m)
			}

			tm, ok := m.(tenantScopedMutation)
			if !ok {
				return next.Mutate(ctx, m)
			}

			switch {
			case m.Op().Is(ent.OpCreate):
				val, exists := tm.TenantID()
				if !exists || val == 0 {
					tm.SetTenantID(tenantID)
				} else if val != tenantID {
					return nil, fmt.Errorf("%w: cross-tenant create denied (payload=%d, scope=%d)", authz.ErrForbidden, val, tenantID)
				}
			case m.Op().Is(ent.OpUpdate | ent.OpUpdateOne | ent.OpDelete | ent.OpDeleteOne):
				if m.Op().Is(ent.OpUpdate | ent.OpUpdateOne) {
					if val, exists := tm.TenantID(); exists && val != tenantID {
						return nil, fmt.Errorf("%w: cross-tenant update denied (payload=%d, scope=%d)", authz.ErrForbidden, val, tenantID)
					}
				}
				tm.WhereP(func(s *sql.Selector) {
					s.Where(sql.EQ(s.C(tenantIDColumn), tenantID))
				})
			}

			return next.Mutate(ctx, m)
		})
	}
}

func tenantQueryInterceptor() ent.Interceptor {
	return ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			tenantID, scoped := effectiveTenantScope(ctx)
			if !scoped {
				return next.Query(ctx, q)
			}

			switch query := q.(type) {
			case *ent.IMFileQuery:
				query.Where(imfile.TenantIDEQ(tenantID))
			case *ent.IMPresenceQuery:
				query.Where(impresence.TenantIDEQ(tenantID))
			case *ent.ImConversationQuery:
				query.Where(imconversation.TenantIDEQ(tenantID))
			case *ent.ImMessageQuery:
				query.Where(immessage.TenantIDEQ(tenantID))
			case *ent.ImParticipantQuery:
				query.Where(imparticipant.TenantIDEQ(tenantID))
			case *ent.NotificationQuery:
				query.Where(notification.TenantIDEQ(tenantID))
			case *ent.SendLogQuery:
				query.Where(sendlog.TenantIDEQ(tenantID))
			case *ent.TemplateQuery:
				query.Where(template.TenantIDEQ(tenantID))
			case *ent.VerificationCodeQuery:
				query.Where(verificationcode.TenantIDEQ(tenantID))
			}

			return next.Query(ctx, q)
		})
	})
}
