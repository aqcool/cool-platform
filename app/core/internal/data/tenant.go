package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/tenant"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/aip-go/ents"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

var (
	// ErrTenantNotFound 租户不存在
	ErrTenantNotFound = errors.NotFound("TENANT_NOT_FOUND", "租户不存在")
	// ErrTenantSlugExists 租户标识已存在
	ErrTenantSlugExists = errors.Conflict("TENANT_SLUG_EXISTS", "租户标识已存在")
	// ErrTenantNameExists 租户名称已存在
	ErrTenantNameExists = errors.Conflict("TENANT_NAME_EXISTS", "租户名称已存在")
)

// tenantRepo 租户仓库
type tenantRepo struct {
	data *Data
}

// NewTenantRepo 创建租户仓库
func NewTenantRepo(data *Data) biz.TenantRepo {
	return &tenantRepo{data: data}
}

// Create 创建租户
func (r *tenantRepo) Create(ctx context.Context, t *ent.Tenant) (*ent.Tenant, error) {
	po, err := r.data.db.Tenant.Create().
		SetID(idgen.NextId()).
		SetName(t.Name).
		SetSlug(t.Slug).
		SetNillableLogo(&t.Logo).
		SetType(t.Type).
		SetStatus(t.Status).
		SetMaxUsers(t.MaxUsers).
		SetMaxStorage(t.MaxStorage).
		SetNillableExpireAt(t.ExpireAt).
		Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			// 检查是 slug 还是 name 冲突
			if exists, _ := r.data.db.Tenant.Query().Where(tenant.Slug(t.Slug)).Exist(ctx); exists {
				return nil, ErrTenantSlugExists
			}
			return nil, ErrTenantNameExists
		}
		return nil, err
	}
	return po, nil
}

// GetByID 根据 ID 获取租户
func (r *tenantRepo) GetByID(ctx context.Context, id int64) (*ent.Tenant, error) {
	po, err := r.data.db.Tenant.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ErrTenantNotFound
		}
		return nil, err
	}
	return po, nil
}

// GetBySlug 根据 Slug 获取租户
func (r *tenantRepo) GetBySlug(ctx context.Context, slug string) (*ent.Tenant, error) {
	po, err := r.data.db.Tenant.Query().
		Where(tenant.Slug(slug)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ErrTenantNotFound
		}
		return nil, err
	}
	return po, nil
}

// List 列出租户
func (r *tenantRepo) List(ctx context.Context, opts ...biz.ListOption) ([]*ent.Tenant, int64, error) {
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}

	items, err := r.data.db.Tenant.Query().
		Where(ents.ApplyFilter(o.Filter)).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	// 查询总数
	total, err := r.Count(ctx, opts...)
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// Count 统计租户数量
func (r *tenantRepo) Count(ctx context.Context, opts ...biz.ListOption) (int64, error) {
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}

	total, err := r.data.db.Tenant.Query().
		Where(ents.ApplyFilter(o.Filter)).
		Count(ctx)
	if err != nil {
		return 0, err
	}

	return int64(total), nil
}

// Update 更新租户
func (r *tenantRepo) Update(ctx context.Context, t *ent.Tenant) (*ent.Tenant, error) {
	update := r.data.db.Tenant.UpdateOneID(t.ID)

	if t.Name != "" {
		update = update.SetName(t.Name)
	}
	if t.Logo != "" {
		update = update.SetLogo(t.Logo)
	}
	if t.MaxUsers > 0 {
		update = update.SetMaxUsers(t.MaxUsers)
	}
	if t.MaxStorage > 0 {
		update = update.SetMaxStorage(t.MaxStorage)
	}
	if t.ExpireAt != nil {
		update = update.SetNillableExpireAt(t.ExpireAt)
	}

	po, err := update.Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, ErrTenantNameExists
		}
		return nil, err
	}
	return po, nil
}

// UpdateStatus 更新租户状态
func (r *tenantRepo) UpdateStatus(ctx context.Context, id int64, status int32) error {
	_, err := r.data.db.Tenant.UpdateOneID(id).
		SetStatus(int(status)).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return ErrTenantNotFound
		}
		return err
	}
	return nil
}

// Delete 删除租户
func (r *tenantRepo) Delete(ctx context.Context, id int64) error {
	err := r.data.db.Tenant.DeleteOneID(id).Exec(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return ErrTenantNotFound
		}
		return err
	}
	return nil
}

// ResolveBySlug 通过 slug 解析租户ID（实现 TenantResolver 接口）
func (r *tenantRepo) ResolveBySlug(ctx context.Context, slug string) (tenantID int64, status int, err error) {
	po, err := r.data.db.Tenant.Query().
		Where(tenant.Slug(slug)).
		Select(tenant.FieldID, tenant.FieldStatus).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, 0, ErrTenantNotFound
		}
		return 0, 0, err
	}
	return po.ID, po.Status, nil
}

// GetTenant 获取租户信息（实现 biz.TenantRepo 接口）
func (r *tenantRepo) GetTenant(ctx context.Context, tenantID int64) (*ent.Tenant, error) {
	return r.GetByID(ctx, tenantID)
}

// GetTenantInfo 获取租户信息（实现 middleware.TenantResolver 接口）
func (r *tenantRepo) GetTenantInfo(ctx context.Context, tenantID int64) (*middleware.TenantInfo, error) {
	po, err := r.GetByID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return &middleware.TenantInfo{
		ID:         po.ID,
		Slug:       po.Slug,
		Status:     po.Status,
		MaxUsers:   po.MaxUsers,
		MaxStorage: po.MaxStorage,
	}, nil
}

// Ensure tenantRepo implements biz.TenantRepo interface
var _ biz.TenantRepo = (*tenantRepo)(nil)
