package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/role"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/roleinclusion"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type roleRepo struct {
	data *Data
}

// NewRoleRepo creates a new RoleRepo instance.
func NewRoleRepo(data *Data) biz.RoleRepo {
	return &roleRepo{data: data}
}

func (r *roleRepo) FindByID(ctx context.Context, id int64) (*ent.Role, error) {
	query := r.data.db.Role.Query().Where(role.IDEQ(id))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		query.Where(role.TenantIDEQ(tenantID))
	}
	po, err := query.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrRoleNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *roleRepo) FindByIDs(ctx context.Context, ids []int64) ([]*ent.Role, error) {
	if len(ids) == 0 {
		return []*ent.Role{}, nil
	}
	query := r.data.db.Role.Query().Where(role.IDIn(ids...))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		query.Where(role.TenantIDEQ(tenantID))
	}
	return query.All(ctx)
}

func (r *roleRepo) FindByKey(ctx context.Context, key string) (*ent.Role, error) {
	query := r.data.db.Role.Query().Where(role.KeyEQ(key))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		query.Where(role.TenantIDEQ(tenantID))
	}
	po, err := query.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrRoleNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *roleRepo) FindByScopeKey(ctx context.Context, appID int64, key string) (*ent.Role, error) {
	query := r.data.db.Role.Query().Where(role.AppIDEQ(appID), role.KeyEQ(key))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		query.Where(role.TenantIDEQ(tenantID))
	}
	po, err := query.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrRoleNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *roleRepo) ListRoles(ctx context.Context, opts ...biz.ListOption) ([]*ent.Role, int, error) {
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}

	query := r.data.db.Role.Query().Where(ents.ApplyFilter(o.Filter))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		query.Where(role.TenantIDEQ(tenantID))
	}
	if appID, ok := o.Int64Filters["app_id"]; ok {
		query.Where(role.AppIDEQ(appID))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	roles, err := query.
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	return roles, total, nil
}

func (r *roleRepo) CreateRole(ctx context.Context, rl *ent.Role) (*ent.Role, error) {
	newID := idgen.NextId()

	create := r.data.db.Role.Create().
		SetID(newID).
		SetTenantID(rl.TenantID).
		SetAppID(rl.AppID).
		SetName(rl.Name).
		SetKey(rl.Key).
		SetRemark(rl.Remark).
		SetSort(rl.Sort).
		SetStatus(rl.Status).
		SetIsBuiltin(rl.IsBuiltin).
		SetNillableValidFrom(rl.ValidFrom).
		SetNillableValidUntil(rl.ValidUntil)

	po, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}

	return po, nil
}

func (r *roleRepo) UpdateRole(ctx context.Context, rl *ent.Role) (*ent.Role, error) {
	current, err := r.FindByID(ctx, rl.ID)
	if err != nil {
		return nil, err
	}
	update := r.data.db.Role.UpdateOne(current).
		SetName(rl.Name).
		SetKey(rl.Key).
		SetRemark(rl.Remark).
		SetSort(rl.Sort).
		SetStatus(rl.Status)

	if rl.ValidFrom != nil {
		update.SetValidFrom(*rl.ValidFrom)
	} else {
		update.ClearValidFrom()
	}

	if rl.ValidUntil != nil {
		update.SetValidUntil(*rl.ValidUntil)
	} else {
		update.ClearValidUntil()
	}

	po, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *roleRepo) DeleteRole(ctx context.Context, id int64) error {
	current, err := r.FindByID(ctx, id)
	if err != nil {
		return err
	}
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// 删除角色时同步清理其作为复合角色或被包含角色的关联边，避免悬挂关系。
	if _, err := tx.RoleInclusion.Delete().
		Where(
			roleinclusion.TenantIDEQ(current.TenantID),
			roleinclusion.Or(
				roleinclusion.RoleIDEQ(current.ID),
				roleinclusion.IncludedRoleIDEQ(current.ID),
			),
		).
		Exec(ctx); err != nil {
		return err
	}
	if err := tx.Role.DeleteOneID(current.ID).Exec(ctx); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *roleRepo) ListIncludedRoleIDs(ctx context.Context, roleID int64) ([]int64, error) {
	query := r.data.db.RoleInclusion.Query().
		Where(roleinclusion.RoleIDEQ(roleID)).
		Order(ent.Asc(roleinclusion.FieldID))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		query.Where(roleinclusion.TenantIDEQ(tenantID))
	}
	rows, err := query.Select(roleinclusion.FieldIncludedRoleID).All(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.IncludedRoleID)
	}
	return ids, nil
}

func (r *roleRepo) ListInclusionsByRoleIDs(ctx context.Context, roleIDs []int64) (map[int64][]int64, error) {
	result := make(map[int64][]int64)
	if len(roleIDs) == 0 {
		return result, nil
	}
	query := r.data.db.RoleInclusion.Query().
		Where(roleinclusion.RoleIDIn(roleIDs...)).
		Order(ent.Asc(roleinclusion.FieldID))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		query.Where(roleinclusion.TenantIDEQ(tenantID))
	}
	rows, err := query.Select(roleinclusion.FieldRoleID, roleinclusion.FieldIncludedRoleID).All(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.RoleID] = append(result[row.RoleID], row.IncludedRoleID)
	}
	return result, nil
}

func (r *roleRepo) ListAllInclusions(ctx context.Context, tenantID int64) (map[int64][]int64, error) {
	rows, err := r.data.db.RoleInclusion.Query().
		Where(roleinclusion.TenantIDEQ(tenantID)).
		Order(ent.Asc(roleinclusion.FieldID)).
		Select(roleinclusion.FieldRoleID, roleinclusion.FieldIncludedRoleID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	result := make(map[int64][]int64)
	for _, row := range rows {
		result[row.RoleID] = append(result[row.RoleID], row.IncludedRoleID)
	}
	return result, nil
}

func (r *roleRepo) ReplaceRoleInclusions(ctx context.Context, tenantID, roleID int64, includedRoleIDs []int64) error {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.RoleInclusion.Delete().
		Where(
			roleinclusion.TenantIDEQ(tenantID),
			roleinclusion.RoleIDEQ(roleID),
		).
		Exec(ctx); err != nil {
		return err
	}
	if len(includedRoleIDs) > 0 {
		bulk := make([]*ent.RoleInclusionCreate, 0, len(includedRoleIDs))
		for _, incID := range includedRoleIDs {
			bulk = append(bulk, tx.RoleInclusion.Create().
				SetTenantID(tenantID).
				SetRoleID(roleID).
				SetIncludedRoleID(incID))
		}
		if err := tx.RoleInclusion.CreateBulk(bulk...).Exec(ctx); err != nil {
			return err
		}
	}
	return tx.Commit()
}
