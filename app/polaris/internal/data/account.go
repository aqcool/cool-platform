package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/account"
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

func (r *accountRepo) FindByIDs(ctx context.Context, ids []int64) ([]*ent.Account, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	q := r.data.db.Account.Query().Where(account.IDIn(ids...))
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		q = q.Where(account.TenantIDEQ(tenantID))
	}
	return q.All(ctx)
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
	if len(o.AccountIDs) > 0 {
		query = query.Where(account.IDIn(o.AccountIDs...))
	}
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
		SetEmailVerified(acct.EmailVerified).
		SetMobile(acct.Mobile).
		SetPhoneVerified(acct.PhoneVerified).
		SetAvatar(acct.Avatar).
		SetPasswordHash(acct.PasswordHash).
		SetNillablePasswordChangedAt(acct.PasswordChangedAt).
		SetMustChangePassword(acct.MustChangePassword).
		SetRealName(acct.RealName).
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
		SetEmailVerified(acct.EmailVerified).
		SetAvatar(acct.Avatar).
		SetRealName(acct.RealName).
		SetUsername(acct.Username).
		SetMobile(acct.Mobile).
		SetPhoneVerified(acct.PhoneVerified).
		SetMustChangePassword(acct.MustChangePassword).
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

func (r *accountRepo) DeleteAccount(ctx context.Context, id int64) error {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return middleware.ErrTenantNotFound
	}
	err := r.data.db.Account.DeleteOneID(id).Where(account.TenantIDEQ(tenantID)).Exec(ctx)
	if ent.IsNotFound(err) {
		return biz.ErrAccountNotFound
	}
	return err
}

// UpdatePassword updates password hash and history, clearing any forced-change flag.
func (r *accountRepo) UpdatePassword(ctx context.Context, userID int64, passwordHash string, passwordHistory []string, passwordChangedAt time.Time) error {
	q := r.data.db.Account.UpdateOneID(userID)
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		q = q.Where(account.TenantIDEQ(tenantID))
	}
	err := q.
		SetPasswordHash(passwordHash).
		SetPasswordHistory(passwordHistory).
		SetPasswordChangedAt(passwordChangedAt).
		SetMustChangePassword(false).
		Exec(ctx)
	if ent.IsNotFound(err) {
		return biz.ErrAccountNotFound
	}
	return err
}

// AdminResetPassword 管理员在当前租户作用域内强制重置密码，可选要求下次登录修改密码。
func (r *accountRepo) AdminResetPassword(ctx context.Context, userID int64, passwordHash string, passwordHistory []string, passwordChangedAt time.Time, mustChangePassword bool) error {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return middleware.ErrTenantNotFound
	}
	err := r.data.db.Account.UpdateOneID(userID).
		Where(account.TenantIDEQ(tenantID)).
		SetPasswordHash(passwordHash).
		SetPasswordHistory(passwordHistory).
		SetPasswordChangedAt(passwordChangedAt).
		SetMustChangePassword(mustChangePassword).
		ClearLockedUntil().
		Exec(ctx)
	if ent.IsNotFound(err) {
		return biz.ErrAccountNotFound
	}
	return err
}

// ActivatePendingAccount 完成待激活账号的密码设置与邮箱已验证标记，激活后置为正常状态。
func (r *accountRepo) ActivatePendingAccount(ctx context.Context, userID int64, tenantID int64, passwordHash string, passwordChangedAt time.Time) error {
	err := r.data.db.Account.UpdateOneID(userID).
		Where(account.TenantIDEQ(tenantID), account.StatusEQ(biz.AccountStatusPending)).
		SetPasswordHash(passwordHash).
		SetPasswordChangedAt(passwordChangedAt).
		SetStatus(biz.AccountStatusActive).
		SetEmailVerified(true).
		SetMustChangePassword(false).
		ClearLockedUntil().
		Exec(ctx)
	if ent.IsNotFound(err) {
		return biz.ErrAccountNotFound
	}
	return err
}

// UpdateDeletionScheduledAt sets or clears the self-deletion cooldown expiration timestamp.
func (r *accountRepo) UpdateDeletionScheduledAt(ctx context.Context, userID int64, scheduledAt *time.Time) error {
	q := r.data.db.Account.UpdateOneID(userID)
	if scheduledAt == nil {
		q.ClearDeletionScheduledAt()
	} else {
		q.SetDeletionScheduledAt(*scheduledAt)
	}
	return q.Exec(ctx)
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

func (r *accountRepo) MarkEmailVerified(ctx context.Context, accountID int64, verified bool) error {
	q := r.data.db.Account.UpdateOneID(accountID).SetEmailVerified(verified)
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		q = q.Where(account.TenantIDEQ(tenantID))
	}
	err := q.Exec(ctx)
	if ent.IsNotFound(err) {
		return biz.ErrAccountNotFound
	}
	return err
}

func (r *accountRepo) MarkPhoneVerified(ctx context.Context, accountID int64, verified bool) error {
	q := r.data.db.Account.UpdateOneID(accountID).SetPhoneVerified(verified)
	if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
		q = q.Where(account.TenantIDEQ(tenantID))
	}
	err := q.Exec(ctx)
	if ent.IsNotFound(err) {
		return biz.ErrAccountNotFound
	}
	return err
}
