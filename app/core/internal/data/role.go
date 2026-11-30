package data

import (
	"context"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/role"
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
	po, err := r.data.db.Role.Get(ctx, id)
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
	return r.data.db.Role.Query().
		Where(role.IDIn(ids...)).
		All(ctx)
}

func (r *roleRepo) FindByKey(ctx context.Context, key string) (*ent.Role, error) {
	po, err := r.data.db.Role.Query().Where(role.KeyEQ(key)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrRoleNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *roleRepo) ListRoles(ctx context.Context, opts ...biz.ListOption) ([]*ent.Role, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	return r.data.db.Role.Query().
		Where(ents.ApplyFilter(o.Filter)).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
}

func (r *roleRepo) CountRoles(ctx context.Context, opts ...biz.ListOption) (int, error) {
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}
	query := r.data.db.Role.Query().Where(ents.ApplyFilter(o.Filter))
	return query.Count(ctx)
}

func (r *roleRepo) CreateRole(ctx context.Context, rl *ent.Role) (*ent.Role, error) {
	newID := idgen.NextId()

	var level int
	var tree string
	if rl.Pid > 0 {
		parent, err := r.data.db.Role.Get(ctx, rl.Pid)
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

	po, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}

	return po, nil
}

func (r *roleRepo) UpdateRole(ctx context.Context, rl *ent.Role) (*ent.Role, error) {
	update := r.data.db.Role.UpdateOneID(rl.ID).
		SetName(rl.Name).
		SetDataScope(rl.DataScope).
		SetRemark(rl.Remark).
		SetSort(rl.Sort).
		SetStatus(rl.Status)

	if rl.CustomDept != nil {
		update.SetCustomDept(rl.CustomDept)
	}

	po, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *roleRepo) DeleteRole(ctx context.Context, id int64) error {
	return r.data.db.Role.DeleteOneID(id).Exec(ctx)
}

func (r *roleRepo) ListByPID(ctx context.Context, pid int64) ([]*ent.Role, error) {
	return r.data.db.Role.Query().Where(role.PidEQ(pid)).All(ctx)
}

func (r *roleRepo) ListByTreePrefix(ctx context.Context, treePrefix string) ([]*ent.Role, error) {
	return r.data.db.Role.Query().
		Where(role.TreeHasPrefix(treePrefix)).
		All(ctx)
}

func (r *roleRepo) UpdateTreePath(ctx context.Context, id int64, level int, tree string) error {
	_, err := r.data.db.Role.UpdateOneID(id).
		SetLevel(level).
		SetTree(tree).
		Save(ctx)
	return err
}

func (r *roleRepo) DeleteWithDescendants(ctx context.Context, id int64) error {
	// Get the role to delete
	roleEntity, err := r.data.db.Role.Get(ctx, id)
	if err != nil {
		return err
	}

	// Delete all descendants
	_, err = r.data.db.Role.Delete().
		Where(role.TreeHasPrefix(roleEntity.Tree)).
		Exec(ctx)
	return err
}

// MoveRoleTree 在事务中移动角色及其所有后代到新的树路径
func (r *roleRepo) MoveRoleTree(ctx context.Context, roleID int64, newLevel int, newTree string, oldTree string) error {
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
	_, err = tx.Role.UpdateOneID(roleID).
		SetLevel(newLevel).
		SetTree(newTree).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	// 2. 查询所有后代节点
	descendants, err := tx.Role.Query().
		Where(role.TreeHasPrefix(oldTree)).
		All(ctx)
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
