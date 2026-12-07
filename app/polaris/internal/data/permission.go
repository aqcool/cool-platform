package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/permission"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/permissiongroup"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

func resolvePermissionReadableTenantID(ctx context.Context) (tenantID int64, isSuper bool) {
	claims, ok := authn.FromContext(ctx)
	if ok && claims.IsSuper {
		return 0, true
	}
	if tid := middleware.GetTenantIDFromContext(ctx); tid > 0 {
		return tid, false
	}
	if ok && claims.TenantID > 0 {
		return claims.TenantID, false
	}
	return 0, false
}

type permissionRepo struct {
	data *Data
}

// NewPermissionRepo creates a new PermissionRepo instance.
func NewPermissionRepo(data *Data) biz.PermissionRepo {
	return &permissionRepo{data: data}
}

func (r *permissionRepo) FindByID(ctx context.Context, id int64) (*ent.Permission, error) {
	po, err := r.data.db.Permission.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrPermissionNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *permissionRepo) FindByCode(ctx context.Context, code string) (*ent.Permission, error) {
	po, err := r.data.db.Permission.Query().Where(permission.CodeEQ(code)).First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrPermissionNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *permissionRepo) FindByScopeCode(ctx context.Context, tenantID, appID int64, code string) (*ent.Permission, error) {
	po, err := r.data.db.Permission.Query().
		Where(permission.TenantIDEQ(tenantID), permission.AppIDEQ(appID), permission.CodeEQ(code)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrPermissionNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *permissionRepo) FindByPathMethod(ctx context.Context, path, method string) (*ent.Permission, error) {
	po, err := r.data.db.Permission.Query().
		Where(permission.PathEQ(path), permission.MethodEqualFold(method)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrPermissionNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *permissionRepo) FindByCodes(ctx context.Context, codes []string) ([]*ent.Permission, error) {
	if len(codes) == 0 {
		return []*ent.Permission{}, nil
	}
	query := r.data.db.Permission.Query().Where(permission.CodeIn(codes...))
	if tenantID, isSuper := resolvePermissionReadableTenantID(ctx); !isSuper && tenantID > 0 {
		query = query.Where(permission.TenantIDIn(0, tenantID))
	}
	pos, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	permissions := make([]*ent.Permission, 0, len(pos))
	for _, po := range pos {
		permissions = append(permissions, po)
	}
	return permissions, nil
}

func (r *permissionRepo) FindByActions(ctx context.Context, actions []string) ([]*ent.Permission, error) {
	if len(actions) == 0 {
		return []*ent.Permission{}, nil
	}
	pos, err := r.data.db.Permission.Query().Where(permission.ActionIn(actions...)).All(ctx)
	if err != nil {
		return nil, err
	}
	permissions := make([]*ent.Permission, 0, len(pos))
	for _, po := range pos {
		permissions = append(permissions, po)
	}
	return permissions, nil
}

func (r *permissionRepo) buildPermissionQuery(ctx context.Context, o biz.ListOptions) *ent.PermissionQuery {
	query := r.data.db.Permission.Query().
		Where(ents.ApplyFilter(o.Filter))
	if tenantID, isSuper := resolvePermissionReadableTenantID(ctx); !isSuper && tenantID > 0 {
		query = query.Where(permission.TenantIDIn(0, tenantID))
	}
	if appID, ok := o.Int64Filters["app_id"]; ok {
		query = query.Where(permission.AppIDEQ(appID))
	}
	return query
}

func (r *permissionRepo) CountPermissions(ctx context.Context, opts ...biz.ListOption) (int, error) {
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}
	return r.buildPermissionQuery(ctx, o).Count(ctx)
}

func (r *permissionRepo) ListPermissions(ctx context.Context, opts ...biz.ListOption) ([]*ent.Permission, error) {
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}
	query := r.buildPermissionQuery(ctx, o).Order(ents.ApplyOrderBy(o.OrderBy))

	if o.Limit > 0 {
		query = query.Offset(o.Offset).Limit(o.Limit)
	}

	pos, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	permissions := make([]*ent.Permission, 0, len(pos))
	for _, po := range pos {
		permissions = append(permissions, po)
	}
	return permissions, nil
}

func (r *permissionRepo) CreatePermission(ctx context.Context, perm *ent.Permission) (*ent.Permission, error) {
	po, err := r.data.db.Permission.Create().
		SetID(idgen.NextId()).
		SetTenantID(perm.TenantID).
		SetAppID(perm.AppID).
		SetName(perm.Name).
		SetCode(perm.Code).
		SetGroupID(perm.GroupID).
		SetType(perm.Type).
		SetResource(perm.Resource).
		SetAction(perm.Action).
		SetPath(perm.Path).
		SetMethod(perm.Method).
		SetDescription(perm.Description).
		SetSort(perm.Sort).
		SetStatus(perm.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *permissionRepo) UpdatePermission(ctx context.Context, perm *ent.Permission) (*ent.Permission, error) {
	po, err := r.data.db.Permission.UpdateOneID(perm.ID).
		SetAppID(perm.AppID).
		SetName(perm.Name).
		SetCode(perm.Code).
		SetGroupID(perm.GroupID).
		SetType(perm.Type).
		SetResource(perm.Resource).
		SetAction(perm.Action).
		SetPath(perm.Path).
		SetMethod(perm.Method).
		SetDescription(perm.Description).
		SetSort(perm.Sort).
		SetStatus(perm.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *permissionRepo) DeletePermission(ctx context.Context, id int64) error {
	return r.data.db.Permission.DeleteOneID(id).Exec(ctx)
}

type permissionGroupRepo struct {
	data *Data
}

// NewPermissionGroupRepo creates a new PermissionGroupRepo instance.
func NewPermissionGroupRepo(data *Data) biz.PermissionGroupRepo {
	return &permissionGroupRepo{data: data}
}

func (r *permissionGroupRepo) FindByID(ctx context.Context, id int64) (*ent.PermissionGroup, error) {
	po, err := r.data.db.PermissionGroup.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrPermissionGroupNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *permissionGroupRepo) FindByScopeCode(ctx context.Context, tenantID, appID int64, code string) (*ent.PermissionGroup, error) {
	po, err := r.data.db.PermissionGroup.Query().
		Where(permissiongroup.TenantIDEQ(tenantID), permissiongroup.AppIDEQ(appID), permissiongroup.CodeEQ(code)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrPermissionGroupNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *permissionGroupRepo) buildPermissionGroupQuery(ctx context.Context, o biz.ListOptions) *ent.PermissionGroupQuery {
	query := r.data.db.PermissionGroup.Query().
		Where(ents.ApplyFilter(o.Filter))
	if tenantID, isSuper := resolvePermissionReadableTenantID(ctx); !isSuper && tenantID > 0 {
		query = query.Where(permissiongroup.TenantIDIn(0, tenantID))
	}
	if appID, ok := o.Int64Filters["app_id"]; ok {
		query = query.Where(permissiongroup.AppIDEQ(appID))
	}
	return query
}

func (r *permissionGroupRepo) CountPermissionGroups(ctx context.Context, opts ...biz.ListOption) (int, error) {
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}
	return r.buildPermissionGroupQuery(ctx, o).Count(ctx)
}

func (r *permissionGroupRepo) ListPermissionGroups(ctx context.Context, opts ...biz.ListOption) ([]*ent.PermissionGroup, error) {
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}
	query := r.buildPermissionGroupQuery(ctx, o).Order(ents.ApplyOrderBy(o.OrderBy))

	if o.Limit > 0 {
		query = query.Offset(o.Offset).Limit(o.Limit)
	}

	pos, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	groups := make([]*ent.PermissionGroup, 0, len(pos))
	for _, po := range pos {
		groups = append(groups, po)
	}
	return groups, nil
}

func (r *permissionGroupRepo) CreatePermissionGroup(ctx context.Context, group *ent.PermissionGroup) (*ent.PermissionGroup, error) {
	po, err := r.data.db.PermissionGroup.Create().
		SetID(idgen.NextId()).
		SetTenantID(group.TenantID).
		SetAppID(group.AppID).
		SetName(group.Name).
		SetCode(group.Code).
		SetDescription(group.Description).
		SetSort(group.Sort).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *permissionGroupRepo) UpdatePermissionGroup(ctx context.Context, group *ent.PermissionGroup) (*ent.PermissionGroup, error) {
	po, err := r.data.db.PermissionGroup.UpdateOneID(group.ID).
		SetAppID(group.AppID).
		SetName(group.Name).
		SetCode(group.Code).
		SetDescription(group.Description).
		SetSort(group.Sort).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *permissionGroupRepo) DeletePermissionGroup(ctx context.Context, id int64) error {
	return r.data.db.PermissionGroup.DeleteOneID(id).Exec(ctx)
}

func (r *permissionGroupRepo) CountPermissionsByGroupID(ctx context.Context, groupID int64) (int, error) {
	return r.data.db.Permission.Query().
		Where(permission.GroupIDEQ(groupID)).
		Count(ctx)
}
