package data

import (
	"context"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/dept"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type deptRepo struct {
	data *Data
}

// NewDeptRepo creates a new DeptRepo instance.
func NewDeptRepo(data *Data) biz.DeptRepo {
	return &deptRepo{data: data}
}

func (r *deptRepo) FindByID(ctx context.Context, id int64) (*ent.Dept, error) {
	po, err := r.data.db.Dept.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrDeptNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *deptRepo) FindByCode(ctx context.Context, code string) (*ent.Dept, error) {
	po, err := r.data.db.Dept.Query().Where(dept.CodeEQ(code)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrDeptNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *deptRepo) ListDepts(ctx context.Context, opts ...biz.ListOption) ([]*ent.Dept, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	return r.data.db.Dept.Query().
		Where(ents.ApplyFilter(o.Filter)).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
}

func (r *deptRepo) CountDepts(ctx context.Context, opts ...biz.ListOption) (int, error) {
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}
	query := r.data.db.Dept.Query().Where(ents.ApplyFilter(o.Filter))
	return query.Count(ctx)
}

func (r *deptRepo) CreateDept(ctx context.Context, d *ent.Dept) (*ent.Dept, error) {
	newID := idgen.NextId()

	var level int
	var tree string
	if d.Pid > 0 {
		parent, err := r.data.db.Dept.Get(ctx, d.Pid)
		if err != nil {
			return nil, err
		}
		level = parent.Level + 1
		tree = fmt.Sprintf("%s,%d", parent.Tree, newID)
	} else {
		level = 0
		tree = fmt.Sprintf("%d", newID)
	}

	po, err := r.data.db.Dept.Create().
		SetID(newID).
		SetPid(d.Pid).
		SetName(d.Name).
		SetCode(d.Code).
		SetType(d.Type).
		SetLeader(d.Leader).
		SetPhone(d.Phone).
		SetEmail(d.Email).
		SetLevel(level).
		SetTree(tree).
		SetSort(d.Sort).
		SetStatus(d.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return po, nil
}

func (r *deptRepo) UpdateDept(ctx context.Context, d *ent.Dept) (*ent.Dept, error) {
	po, err := r.data.db.Dept.UpdateOneID(d.ID).
		SetName(d.Name).
		SetCode(d.Code).
		SetType(d.Type).
		SetLeader(d.Leader).
		SetPhone(d.Phone).
		SetEmail(d.Email).
		SetSort(d.Sort).
		SetStatus(d.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *deptRepo) DeleteDept(ctx context.Context, id int64) error {
	return r.data.db.Dept.DeleteOneID(id).Exec(ctx)
}

func (r *deptRepo) ListByPID(ctx context.Context, pid int64) ([]*ent.Dept, error) {
	return r.data.db.Dept.Query().Where(dept.PidEQ(pid)).All(ctx)
}

func (r *deptRepo) ListByTreePrefix(ctx context.Context, treePrefix string) ([]*ent.Dept, error) {
	return r.data.db.Dept.Query().
		Where(dept.TreeHasPrefix(treePrefix)).
		All(ctx)
}

func (r *deptRepo) UpdateTreePath(ctx context.Context, id int64, level int, tree string) error {
	_, err := r.data.db.Dept.UpdateOneID(id).
		SetLevel(level).
		SetTree(tree).
		Save(ctx)
	return err
}

func (r *deptRepo) DeleteWithDescendants(ctx context.Context, id int64) error {
	// Get the department to delete
	deptEntity, err := r.data.db.Dept.Get(ctx, id)
	if err != nil {
		return err
	}

	// Delete all descendants
	_, err = r.data.db.Dept.Delete().
		Where(dept.TreeHasPrefix(deptEntity.Tree)).
		Exec(ctx)
	return err
}

// MoveDeptTree 在事务中移动部门及其所有后代到新的树路径
func (r *deptRepo) MoveDeptTree(ctx context.Context, deptID int64, newLevel int, newTree string, oldTree string) error {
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
	_, err = tx.Dept.UpdateOneID(deptID).
		SetLevel(newLevel).
		SetTree(newTree).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	// 2. 查询所有后代节点
	descendants, err := tx.Dept.Query().
		Where(dept.TreeHasPrefix(oldTree)).
		All(ctx)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	// 3. 批量更新后代节点的树路径
	for _, desc := range descendants {
		if desc.ID == deptID {
			continue // 跳过自己，已经更新
		}
		newDescTree := strings.Replace(desc.Tree, oldTree, newTree, 1)
		newDescLevel := len(strings.Split(newDescTree, ",")) - 1

		_, err = tx.Dept.UpdateOneID(desc.ID).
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