package data

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/account"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/accountpost"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/post"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type accountRepo struct {
	data *Data
}

func NewAccountRepo(data *Data) biz.AccountRepo {
	return &accountRepo{
		data: data,
	}
}

func (r *accountRepo) FindByID(ctx context.Context, id int64) (*ent.Account, error) {
	q := r.data.db.Account.Query().Where(account.IDEQ(id))
	// 平台管理员切换视角后，其本人资料仍属于原租户；其他账号按当前租户读取。
	actor, _ := authn.FromContext(ctx)
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 && !(actor.IsSuper && actor.UserID == id) {
		q = q.Where(account.TenantIDEQ(tenantID))
	}
	po, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAccountNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *accountRepo) FindByName(ctx context.Context, name string) (*ent.Account, error) {
	q := r.data.db.Account.Query().Where(account.UsernameEQ(name))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		q = q.Where(account.TenantIDEQ(tenantID))
	}
	po, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAccountNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *accountRepo) FindByEmail(ctx context.Context, email string) (*ent.Account, error) {
	q := r.data.db.Account.Query().Where(account.EmailEQ(email))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		q = q.Where(account.TenantIDEQ(tenantID))
	}
	po, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAccountNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *accountRepo) FindByMobile(ctx context.Context, mobile string) (*ent.Account, error) {
	q := r.data.db.Account.Query().Where(account.MobileEQ(mobile))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		q = q.Where(account.TenantIDEQ(tenantID))
	}
	po, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAccountNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *accountRepo) ListAccounts(ctx context.Context, opts ...biz.ListOption) ([]*ent.Account, int, error) {
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}

	query := r.data.db.Account.Query().Where(ents.ApplyFilter(o.Filter))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		query = query.Where(account.TenantIDEQ(tenantID))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	pos, err := query.
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	return pos, total, nil
}

func (r *accountRepo) CreateAccount(ctx context.Context, acct *ent.Account) (*ent.Account, error) {
	po, err := r.data.db.Account.Create().
		SetID(idgen.NextId()).
		SetTenantID(acct.TenantID).
		SetName(acct.Name).
		SetUsername(acct.Username).
		SetEmail(acct.Email).
		SetMobile(acct.Mobile).
		SetAvatar(acct.Avatar).
		SetPasswordHash(acct.PasswordHash).
		SetNillablePasswordChangedAt(acct.PasswordChangedAt).
		SetSalt(acct.Salt).
		SetRealName(acct.RealName).
		SetDeptID(acct.DeptID).
		SetSex(acct.Sex).
		SetRemark(acct.Remark).
		SetStatus(acct.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *accountRepo) UpdateAccount(ctx context.Context, acct *ent.Account) (*ent.Account, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	// 账号归属不参与更新，租户条件必须直接约束写语句，不能只依赖写入前的查询。
	update := r.data.db.Account.UpdateOneID(acct.ID).
		Where(account.TenantIDEQ(tenantID)).
		SetName(acct.Name).
		SetEmail(acct.Email).
		SetAvatar(acct.Avatar).
		SetDeptID(acct.DeptID).
		SetRealName(acct.RealName).
		SetUsername(acct.Username).
		SetSex(acct.Sex).
		SetMobile(acct.Mobile).
		SetRemark(acct.Remark).
		SetStatus(acct.Status)
	// Only update the password hash if it's not empty
	if acct.PasswordHash != "" {
		update.SetPasswordHash(acct.PasswordHash)
	}
	po, err := update.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAccountNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *accountRepo) GetAccountPostIDs(ctx context.Context, accountID int64) ([]int64, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	// 关联表没有租户字段，读取时同时限定两端归属，旧的跨租户关系也不能暴露岗位 ID。
	rows, err := r.data.db.AccountPost.Query().
		Where(accountpost.AccountIDEQ(accountID), func(s *sql.Selector) {
			accounts := sql.Table(account.Table)
			posts := sql.Table(post.Table)
			s.Where(sql.In(s.C(accountpost.FieldAccountID), sql.Select(accounts.C(account.FieldID)).
				From(accounts).Where(sql.EQ(accounts.C(account.FieldTenantID), tenantID))))
			s.Where(sql.In(s.C(accountpost.FieldPostID), sql.Select(posts.C(post.FieldID)).
				From(posts).Where(sql.EQ(posts.C(post.FieldTenantID), tenantID))))
		}).
		All(ctx)
	if err != nil {
		return nil, err
	}
	postIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		postIDs = append(postIDs, row.PostID)
	}
	return postIDs, nil
}

func (r *accountRepo) SyncAccountPosts(ctx context.Context, accountID int64, postIDs []int64) error {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return middleware.ErrTenantNotFound
	}

	// 去重目标岗位 ID，避免重复插入冲突。
	seen := make(map[int64]struct{}, len(postIDs))
	uniquePostIDs := make([]int64, 0, len(postIDs))
	for _, id := range postIDs {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniquePostIDs = append(uniquePostIDs, id)
	}

	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// 在同一事务内先删后批量插，避免中途失败留下半更新的岗位关联状态。
	if _, err := tx.AccountPost.Delete().
		Where(accountpost.AccountIDEQ(accountID)).
		Exec(ctx); err != nil {
		return err
	}

	if len(uniquePostIDs) > 0 {
		creates := make([]*ent.AccountPostCreate, 0, len(uniquePostIDs))
		for _, id := range uniquePostIDs {
			creates = append(creates, tx.AccountPost.Create().
				SetAccountID(accountID).
				SetPostID(id))
		}
		if err := tx.AccountPost.CreateBulk(creates...).Exec(ctx); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *accountRepo) DeleteAccount(ctx context.Context, id int64) error {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return middleware.ErrTenantNotFound
	}
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// account_post 没有外键或租户字段。先按租户删除账号证明归属，再在同一事务中
	// 清理关联；账号不存在或属于其他租户时不能触碰关系，清理失败也必须恢复账号。
	if err := tx.Account.DeleteOneID(id).Where(account.TenantIDEQ(tenantID)).Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return biz.ErrAccountNotFound
		}
		return err
	}
	if _, err := tx.AccountPost.Delete().Where(accountpost.AccountIDEQ(id)).Exec(ctx); err != nil {
		return err
	}
	return tx.Commit()
}

// UpdatePassword updates password hash and history
func (r *accountRepo) UpdatePassword(ctx context.Context, userID int64, passwordHash string, passwordHistory []string, passwordChangedAt time.Time) error {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return middleware.ErrTenantNotFound
	}
	err := r.data.db.Account.UpdateOneID(userID).
		Where(account.TenantIDEQ(tenantID)).
		SetPasswordHash(passwordHash).
		SetPasswordHistory(passwordHistory).
		SetPasswordChangedAt(passwordChangedAt).
		Exec(ctx)
	if ent.IsNotFound(err) {
		return biz.ErrAccountNotFound
	}
	return err
}

// UpdateLockedUntil sets or clears the account lockout expiration timestamp.
func (r *accountRepo) UpdateLockedUntil(ctx context.Context, userID int64, lockedUntil *time.Time) error {
	q := r.data.db.Account.UpdateOneID(userID)
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		q = q.Where(account.TenantIDEQ(tenantID))
	}
	if lockedUntil == nil {
		q = q.ClearLockedUntil()
	} else {
		q = q.SetLockedUntil(*lockedUntil)
	}
	err := q.Exec(ctx)
	if ent.IsNotFound(err) {
		return biz.ErrAccountNotFound
	}
	return err
}
