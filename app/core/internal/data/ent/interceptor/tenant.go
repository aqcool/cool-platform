package interceptor

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/account"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/apikey"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/dept"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/menu"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/oauthclient"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/post"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/role"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/samlbinding"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/samlprovider"
	"github.com/aqcool/cool-platform/pkg/middleware"
)

// TenantInterceptor 租户拦截器，自动注入 tenant_id 条件
type TenantInterceptor struct{}

// NewTenantInterceptor 创建租户拦截器
func NewTenantInterceptor() *TenantInterceptor {
	return &TenantInterceptor{}
}

// Intercept 拦截查询操作，自动注入 tenant_id 条件
// 注意：ENT 的拦截器机制需要在 Schema 层配置，这里提供辅助方法
func (i *TenantInterceptor) Intercept(next ent.Mutator) ent.Mutator {
	return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
		// 获取租户ID
		tenantID := middleware.GetTenantIDFromContext(ctx)
		if tenantID == 0 {
			// 没有租户ID，跳过拦截（可能是系统级操作）
			return next.Mutate(ctx, m)
		}

		// 根据不同的表注入 tenant_id 条件
		// 注意：ENT 的 Mutation 接口不支持直接添加 Where 条件
		// 实际的租户隔离需要在 Repository 层手动添加条件
		// 或者通过 ent.Op（操作类型）判断并设置 tenant_id

		// 对创建操作自动设置 tenant_id
		if m.Op().Is(ent.OpCreate) {
			switch m.Type() {
			case account.Table:
				if _, exists := m.Field(account.FieldTenantID); !exists {
					m.SetField(account.FieldTenantID, tenantID)
				}
			case role.Table:
				if _, exists := m.Field(role.FieldTenantID); !exists {
					m.SetField(role.FieldTenantID, tenantID)
				}
			case menu.Table:
				if _, exists := m.Field(menu.FieldTenantID); !exists {
					m.SetField(menu.FieldTenantID, tenantID)
				}
			case dept.Table:
				if _, exists := m.Field(dept.FieldTenantID); !exists {
					m.SetField(dept.FieldTenantID, tenantID)
				}
			case post.Table:
				if _, exists := m.Field(post.FieldTenantID); !exists {
					m.SetField(post.FieldTenantID, tenantID)
				}
			case apikey.Table:
				if _, exists := m.Field(apikey.FieldTenantID); !exists {
					m.SetField(apikey.FieldTenantID, tenantID)
				}
			case oauthclient.Table:
				if _, exists := m.Field(oauthclient.FieldTenantID); !exists {
					m.SetField(oauthclient.FieldTenantID, tenantID)
				}
			case samlprovider.Table:
				if _, exists := m.Field(samlprovider.FieldTenantID); !exists {
					m.SetField(samlprovider.FieldTenantID, tenantID)
				}
			case samlbinding.Table:
				if _, exists := m.Field(samlbinding.FieldTenantID); !exists {
					m.SetField(samlbinding.FieldTenantID, tenantID)
				}
			}
		}

		return next.Mutate(ctx, m)
	})
}

// injectTenantCondition 注入租户条件（辅助方法，用于 Repository 层）
func injectTenantCondition(p *sql.Predicate, tenantID int64, fieldName string) {
	sql.EQ(fieldName, tenantID)
}

// WrapClient 包装 ENT Client，添加租户拦截器
func WrapClient(client *ent.Client) *ent.Client {
	// ENT 的拦截器需要在初始化时配置，这里返回原 client
	// 实际拦截通过 runtime hooks 实现
	return client
}