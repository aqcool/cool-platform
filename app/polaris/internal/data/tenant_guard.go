package data

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/account"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/adminevent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/apikey"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/authhook"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/certificate"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/configuration"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/directorysynclog"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/loginsession"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/oauthclient"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/oauthprovider"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/oauthtoken"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/role"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/roleinclusion"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/samlapplication"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/scimtoken"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/sessionevent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/tenantdomain"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/tenantinvitation"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/userattributeschema"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/usergroup"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/usergroupmember"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/webauthncredential"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/webhook"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/webhookdelivery"
	"github.com/aqcool/cool-platform/pkg/authn"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
)

const tenantIDField = "tenant_id"

// ErrCrossTenantOperation 表示非平台超管尝试跨租户写入或篡改租户归属。
var ErrCrossTenantOperation = errors.Forbidden("CROSS_TENANT_OPERATION", "cross-tenant operation is not allowed")

// tenantScopedEntities 记录 Core 中所有包含 tenant_id 列的 ENT 实体类型。
// 平台全局表（如 Tenant、Permission、PermissionGroup）不在此集合中，自动跳过租户拦截。
var tenantScopedEntities = map[string]struct{}{
	ent.TypeAccount:             {},
	ent.TypeAdminEvent:          {},
	ent.TypeApikey:              {},
	ent.TypeAuthHook:            {},
	ent.TypeCertificate:         {},
	ent.TypeConfiguration:       {},
	ent.TypeDirectorySyncLog:    {},
	ent.TypeLoginSession:        {},
	ent.TypeOAuthClient:         {},
	ent.TypeOAuthProvider:       {},
	ent.TypeOAuthToken:          {},
	ent.TypeRole:                {},
	ent.TypeRoleInclusion:       {},
	ent.TypeSamlApplication:     {},
	ent.TypeScimToken:           {},
	ent.TypeSessionEvent:        {},
	ent.TypeTenantDomain:        {},
	ent.TypeTenantInvitation:    {},
	ent.TypeUserAttributeSchema: {},
	ent.TypeUserGroup:           {},
	ent.TypeUserGroupMember:     {},
	ent.TypeWebauthnCredential:  {},
	ent.TypeWebhook:             {},
	ent.TypeWebhookDelivery:     {},
}

type tenantWhereP interface {
	WhereP(ps ...func(*sql.Selector))
}

// registerTenantGuard 为 Core ENT Client 挂载统一租户写入 Hook 与查询 Interceptor 兜底。
// 作为 ORM 层防线，即使上层 Repo 遗漏 tenant_id 过滤，也可阻止非超管跨租户读写。
func registerTenantGuard(client *ent.Client) {
	if client == nil {
		return
	}
	client.Use(tenantMutationHook())
	client.Intercept(tenantQueryInterceptor())
}

// scopedTenantID 返回当前上下文应强制施加的租户 ID。
// 平台超管、显式调用 SkipTenantScope 的上下文或无租户上下文返回 (0, false)。
func scopedTenantID(ctx context.Context) (int64, bool) {
	if claims, ok := authn.FromContext(ctx); ok && claims.IsSuper {
		return 0, false
	}
	return pkgMiddleware.TenantScopeID(ctx)
}

func isTenantScopedEntity(entityType string) bool {
	_, ok := tenantScopedEntities[entityType]
	return ok
}

func extractInt64Field(val ent.Value) (int64, bool) {
	switch v := val.(type) {
	case int64:
		return v, true
	case *int64:
		if v == nil {
			return 0, true
		}
		return *v, true
	default:
		return 0, false
	}
}

func tenantMutationHook() ent.Hook {
	return func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if !isTenantScopedEntity(m.Type()) {
				return next.Mutate(ctx, m)
			}
			tenantID, ok := scopedTenantID(ctx)
			if !ok {
				return next.Mutate(ctx, m)
			}

			switch {
			case m.Op().Is(ent.OpCreate):
				val, exists := m.Field(tenantIDField)
				if !exists {
					if err := m.SetField(tenantIDField, tenantID); err != nil {
						return nil, err
					}
				} else if got, ok := extractInt64Field(val); ok {
					if got == 0 {
						if err := m.SetField(tenantIDField, tenantID); err != nil {
							return nil, err
						}
					} else if got != tenantID {
						return nil, fmt.Errorf("%w: create %s with tenant_id=%d under scope tenant_id=%d",
							ErrCrossTenantOperation, m.Type(), got, tenantID)
					}
				}

			case m.Op().Is(ent.OpUpdate | ent.OpUpdateOne | ent.OpDelete | ent.OpDeleteOne):
				if m.Op().Is(ent.OpUpdate | ent.OpUpdateOne) {
					if val, exists := m.Field(tenantIDField); exists {
						if got, ok := extractInt64Field(val); ok && got != 0 && got != tenantID {
							return nil, fmt.Errorf("%w: update %s tenant_id=%d under scope tenant_id=%d",
								ErrCrossTenantOperation, m.Type(), got, tenantID)
						}
					}
				}
				if wp, ok := m.(tenantWhereP); ok {
					wp.WhereP(func(s *sql.Selector) {
						s.Where(sql.EQ(s.C(tenantIDField), tenantID))
					})
				}
			}

			return next.Mutate(ctx, m)
		})
	}
}

func tenantQueryInterceptor() ent.Interceptor {
	return ent.TraverseFunc(func(ctx context.Context, q ent.Query) error {
		tenantID, ok := scopedTenantID(ctx)
		if !ok {
			return nil
		}

		switch q := q.(type) {
		case *ent.AccountQuery:
			q.Where(account.TenantIDEQ(tenantID))
		case *ent.AdminEventQuery:
			q.Where(adminevent.TenantIDEQ(tenantID))
		case *ent.ApikeyQuery:
			q.Where(apikey.TenantIDEQ(tenantID))
		case *ent.AuthHookQuery:
			q.Where(authhook.TenantIDEQ(tenantID))
		case *ent.CertificateQuery:
			q.Where(certificate.TenantIDEQ(tenantID))
		case *ent.ConfigurationQuery:
			q.Where(configuration.TenantIDEQ(tenantID))
		case *ent.DirectorySyncLogQuery:
			q.Where(directorysynclog.TenantIDEQ(tenantID))
		case *ent.LoginSessionQuery:
			q.Where(loginsession.TenantIDEQ(tenantID))
		case *ent.OAuthClientQuery:
			q.Where(oauthclient.TenantIDEQ(tenantID))
		case *ent.OAuthProviderQuery:
			q.Where(oauthprovider.TenantIDEQ(tenantID))
		case *ent.OAuthTokenQuery:
			q.Where(oauthtoken.TenantIDEQ(tenantID))
		case *ent.RoleQuery:
			q.Where(role.TenantIDEQ(tenantID))
		case *ent.RoleInclusionQuery:
			q.Where(roleinclusion.TenantIDEQ(tenantID))
		case *ent.SamlApplicationQuery:
			q.Where(samlapplication.TenantIDEQ(tenantID))
		case *ent.ScimTokenQuery:
			q.Where(scimtoken.TenantIDEQ(tenantID))
		case *ent.SessionEventQuery:
			q.Where(sessionevent.TenantIDEQ(tenantID))
		case *ent.TenantDomainQuery:
			q.Where(tenantdomain.TenantIDEQ(tenantID))
		case *ent.TenantInvitationQuery:
			q.Where(tenantinvitation.TenantIDEQ(tenantID))
		case *ent.UserAttributeSchemaQuery:
			q.Where(userattributeschema.TenantIDEQ(tenantID))
		case *ent.UserGroupQuery:
			q.Where(usergroup.TenantIDEQ(tenantID))
		case *ent.UserGroupMemberQuery:
			q.Where(usergroupmember.TenantIDEQ(tenantID))
		case *ent.WebauthnCredentialQuery:
			q.Where(webauthncredential.TenantIDEQ(tenantID))
		case *ent.WebhookQuery:
			q.Where(webhook.TenantIDEQ(tenantID))
		case *ent.WebhookDeliveryQuery:
			q.Where(webhookdelivery.TenantIDEQ(tenantID))
		}
		return nil
	})
}
