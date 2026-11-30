package data

import (
	"context"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/dept"
	"github.com/aqcool/cool-platform/pkg/middleware"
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
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	po, err := r.data.db.Dept.Query().Where(dept.IDEQ(id), dept.TenantIDEQ(tenantID)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrDeptNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *deptRepo) FindByCode(ctx context.Context, code string) (*ent.Dept, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	po, err := r.data.db.Dept.Query().Where(dept.CodeEQ(code), dept.TenantIDEQ(tenantID)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrDeptNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *deptRepo) ListDepts(ctx context.Context, opts ...biz.ListOption) ([]*ent.Dept, int, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, 0, middleware.ErrTenantNotFound
	}
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}

	query := r.data.db.Dept.Query().Where(dept.TenantIDEQ(tenantID), ents.ApplyFilter(o.Filter))

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	depts, err := query.
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	return depts, total, nil
}

func (r *deptRepo) CreateDept(ctx context.Context, d *ent.Dept) (*ent.Dept, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	newID := idgen.NextId()

	var level int
	var tree string
	if d.Pid > 0 {
		parent, err := r.FindByID(ctx, d.Pid)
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
		SetTenantID(tenantID).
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
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	po, err := r.data.db.Dept.UpdateOneID(d.ID).
		Where(dept.TenantIDEQ(tenantID)).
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
		if ent.IsNotFound(err) {
			return nil, biz.ErrDeptNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *deptRepo) DeleteDept(ctx context.Context, id int64) error {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return middleware.ErrTenantNotFound
	}
	err := r.data.db.Dept.DeleteOneID(id).Where(dept.TenantIDEQ(tenantID)).Exec(ctx)
	if ent.IsNotFound(err) {
		return biz.ErrDeptNotFound
	}
	return err
}

func (r *deptRepo) ListByPID(ctx context.Context, pid int64) ([]*ent.Dept, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	return r.data.db.Dept.Query().Where(dept.PidEQ(pid), dept.TenantIDEQ(tenantID)).All(ctx)
}

func (r *deptRepo) ListByTreePrefix(ctx context.Context, treePrefix string) ([]*ent.Dept, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	return r.data.db.Dept.Query().
		Where(dept.TenantIDEQ(tenantID), dept.TreeHasPrefix(treePrefix)).
		All(ctx)
}

func (r *deptRepo) UpdateTreePath(ctx context.Context, id int64, level int, tree string) error {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return middleware.ErrTenantNotFound
	}
	_, err := r.data.db.Dept.UpdateOneID(id).
		Where(dept.TenantIDEQ(tenantID)).
		SetLevel(level).
		SetTree(tree).
		Save(ctx)
	if ent.IsNotFound(err) {
		return biz.ErrDeptNotFound
	}
	return err
}

func (r *deptRepo) DeleteWithDescendants(ctx context.Context, id int64) error {
	// Get the department to delete
	deptEntity, err := r.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// Delete all descendants
	_, err = r.data.db.Dept.Delete().
		Where(dept.TenantIDEQ(deptEntity.TenantID),
			dept.Or(dept.IDEQ(id), dept.TreeHasPrefix(deptEntity.Tree+","))).
		Exec(ctx)
	return err
}

// MoveDeptTree 在事务中移动部门及其所有后代到新的树路径
func (r *deptRepo) MoveDeptTree(ctx context.Context, deptID, newParentID int64, newLevel int, newTree string, oldTree string) error {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return middleware.ErrTenantNotFound
	}
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// 父节点与树路径必须一起提交，否则按 pid 构建的部门树与路径查询会不一致。
	_, err = tx.Dept.UpdateOneID(deptID).
		Where(dept.TenantIDEQ(tenantID)).
		SetPid(newParentID).
		SetLevel(newLevel).
		SetTree(newTree).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return biz.ErrDeptNotFound
		}
		return err
	}

	// 路径包含当前节点 ID；逗号限定后代边界，避免把 12 与 123 当成同一子树。
	descendants, err := tx.Dept.Query().
		Where(dept.TenantIDEQ(tenantID), dept.TreeHasPrefix(oldTree+",")).
		All(ctx)
	if err != nil {
		return err
	}

	// 3. 批量更新后代节点的树路径
	for _, desc := range descendants {
		newDescTree := strings.Replace(desc.Tree, oldTree, newTree, 1)
		newDescLevel := len(strings.Split(newDescTree, ",")) - 1

		_, err = tx.Dept.UpdateOneID(desc.ID).
			Where(dept.TenantIDEQ(tenantID)).
			SetLevel(newDescLevel).
			SetTree(newDescTree).
			Save(ctx)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}
