package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/account"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type accountRepo struct {
	data *Data
}

// NewAccountRepo creates a new AccountRepo instance.
func NewAccountRepo(data *Data) biz.AccountRepo {
	return &accountRepo{
		data: data,
	}
}

func (r *accountRepo) FindByID(ctx context.Context, id int64) (*ent.Account, error) {
	po, err := r.data.db.Account.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAccountNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *accountRepo) FindByName(ctx context.Context, name string) (*ent.Account, error) {
	po, err := r.data.db.Account.Query().Where(account.UsernameEQ(name)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAccountNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *accountRepo) FindByEmail(ctx context.Context, email string) (*ent.Account, error) {
	po, err := r.data.db.Account.Query().Where(account.EmailEQ(email)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAccountNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *accountRepo) FindByMobile(ctx context.Context, mobile string) (*ent.Account, error) {
	po, err := r.data.db.Account.Query().Where(account.MobileEQ(mobile)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAccountNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *accountRepo) ListAccounts(ctx context.Context, opts ...biz.ListOption) ([]*ent.Account, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	pos, err := r.data.db.Account.Query().
		Where(ents.ApplyFilter(o.Filter)).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

func (r *accountRepo) CountAccounts(ctx context.Context, opts biz.ListOptions) (int, error) {
	query := r.data.db.Account.Query().Where(ents.ApplyFilter(opts.Filter))
	return query.Count(ctx)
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
		SetAccess(acct.Access).
		SetPasswordHash(acct.PasswordHash).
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
	update := r.data.db.Account.UpdateOneID(acct.ID).
		SetTenantID(acct.TenantID).
		SetName(acct.Name).
		SetEmail(acct.Email).
		SetAccess(acct.Access).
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
		return nil, err
	}
	return po, nil
}

func (r *accountRepo) DeleteAccount(ctx context.Context, id int64) error {
	return r.data.db.Account.DeleteOneID(id).Exec(ctx)
}

// UpdatePassword updates password hash and history
func (r *accountRepo) UpdatePassword(ctx context.Context, userID int64, passwordHash string, passwordHistory []string, passwordChangedAt time.Time) error {
	return r.data.db.Account.UpdateOneID(userID).
		SetPasswordHash(passwordHash).
		SetPasswordHistory(passwordHistory).
		SetPasswordChangedAt(passwordChangedAt).
		Exec(ctx)
}