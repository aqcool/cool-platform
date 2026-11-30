package data

import (
	"context"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/role"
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

func (r *roleRepo) ListRoles(ctx context.Context, opts ...biz.ListOption) ([]*ent.Role, int, error) {
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}

	query := r.data.db.Role.Query().Where(ents.ApplyFilter(o.Filter))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		query.Where(role.TenantIDEQ(tenantID))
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

	var level int
	var tree string
	if rl.Pid > 0 {
		parent, err := r.FindByID(ctx, rl.Pid)
		if err != nil {
			return nil, err
		}
		level = parent.Level + 1
		tree = fmt.Sprintf("%s,%d", parent.Tree, newID)
	} else {
		level = 0
		tree = fmt.Sprintf("%d", newID)
	}

	create := r.data.db.Role.Create().
		SetID(newID).
		SetTenantID(rl.TenantID).
		SetName(rl.Name).
		SetKey(rl.Key).
		SetDataScope(rl.DataScope).
		SetPid(rl.Pid).
		SetLevel(level).
		SetTree(tree).
		SetRemark(rl.Remark).
		SetSort(rl.Sort).
		SetStatus(rl.Status)

	if rl.CustomDept != nil {
		create.SetCustomDept(rl.CustomDept)
	}

	if rl.AccessPolicy != nil {
		create.SetAccessPolicy(rl.AccessPolicy)
	}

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
		SetDataScope(rl.DataScope).
		SetRemark(rl.Remark).
		SetSort(rl.Sort).
		SetStatus(rl.Status)

	if rl.CustomDept != nil {
		update.SetCustomDept(rl.CustomDept)
	}

	if rl.AccessPolicy != nil {
		update.SetAccessPolicy(rl.AccessPolicy)
	} else {
		update.ClearAccessPolicy()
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
	return r.data.db.Role.DeleteOneID(current.ID).Exec(ctx)
}

func (r *roleRepo) ListByPID(ctx context.Context, pid int64) ([]*ent.Role, error) {
	query := r.data.db.Role.Query().Where(role.PidEQ(pid))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		query.Where(role.TenantIDEQ(tenantID))
	}
	return query.All(ctx)
}

func (r *roleRepo) ListByTreePrefix(ctx context.Context, treePrefix string) ([]*ent.Role, error) {
	query := r.data.db.Role.Query().Where(role.TreeHasPrefix(treePrefix))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		query.Where(role.TenantIDEQ(tenantID))
	}
	return query.All(ctx)
}

func (r *roleRepo) UpdateTreePath(ctx context.Context, id int64, level int, tree string) error {
	current, err := r.FindByID(ctx, id)
	if err != nil {
		return err
	}
	_, err = r.data.db.Role.UpdateOne(current).
		SetLevel(level).
		SetTree(tree).
		Save(ctx)
	return err
}

func (r *roleRepo) DeleteWithDescendants(ctx context.Context, id int64) error {
	// Get the role to delete
	roleEntity, err := r.FindByID(ctx, id)
	if err != nil {
		return err
	}

	_, err = r.data.db.Role.Delete().Where(
		role.TreeHasPrefix(roleEntity.Tree),
		role.TenantIDEQ(roleEntity.TenantID),
	).Exec(ctx)
	return err
}

// MoveRoleTree 在事务中移动角色及其所有后代到新的树路径
func (r *roleRepo) MoveRoleTree(ctx context.Context, roleID, newParentID int64, newLevel int, newTree string, oldTree string) error {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if v := recover(); v != nil {
			_ = tx.Rollback()
			panic(v)
		}
	}()

	// 1. 更新当前节点的树路径
	tenantID := middleware.GetTenantIDFromContext(ctx)
	currentQuery := tx.Role.Query().Where(role.IDEQ(roleID))
	if tenantID > 0 {
		currentQuery.Where(role.TenantIDEQ(tenantID))
	}
	current, err := currentQuery.Only(ctx)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	_, err = tx.Role.UpdateOne(current).
		SetPid(newParentID).
		SetLevel(newLevel).
		SetTree(newTree).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	// 2. 查询所有后代节点
	descendantQuery := tx.Role.Query().Where(role.TreeHasPrefix(oldTree))
	if tenantID > 0 {
		descendantQuery.Where(role.TenantIDEQ(tenantID))
	}
	descendants, err := descendantQuery.All(ctx)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	// 3. 批量更新后代节点的树路径
	for _, desc := range descendants {
		if desc.ID == roleID {
			continue // 跳过自己，已经更新
		}
		newDescTree := strings.Replace(desc.Tree, oldTree, newTree, 1)
		newDescLevel := len(strings.Split(newDescTree, ",")) - 1

		_, err = tx.Role.UpdateOneID(desc.ID).
			SetLevel(newDescLevel).
			SetTree(newDescTree).
			Save(ctx)
		if err != nil {
			_ = tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}
