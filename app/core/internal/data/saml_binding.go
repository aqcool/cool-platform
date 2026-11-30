package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/samlbinding"
	"github.com/aqcool/cool-platform/app/core/internal/infra/saml"
	"github.com/yitter/idgenerator-go/idgen"
)

// samlBindingRepo SAML Binding 仓库
type samlBindingRepo struct {
	data *Data
}

// NewSAMLBindingRepo 创建 SAML Binding 仓库
func NewSAMLBindingRepo(data *Data) biz.SAMLBindingRepo {
	return &samlBindingRepo{data: data}
}


// Create 创建 SAML Binding
func (r *samlBindingRepo) Create(ctx context.Context, binding *ent.SAMLBinding) (*ent.SAMLBinding, error) {
	po, err := r.data.db.SAMLBinding.Create().
		SetID(idgen.NextId()).
		SetUserID(binding.UserID).
		SetProviderID(binding.ProviderID).
		SetTenantID(binding.TenantID).
		SetNameID(binding.NameID).
		SetNillableNameIDFormat(&binding.NameIDFormat).
		SetNillableAttributes(&binding.Attributes).
		SetNillableSessionIndex(&binding.SessionIndex).
		Save(ctx)

	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, saml.ErrSAMLBindingNotFound
		}
		return nil, err
	}

	return po, nil
}

// FindByID 根据 ID 查询 SAML Binding
func (r *samlBindingRepo) FindByID(ctx context.Context, id int64) (*ent.SAMLBinding, error) {
	po, err := r.data.db.SAMLBinding.Query().
		Where(samlbinding.ID(id)).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, saml.ErrSAMLBindingNotFound
		}
		return nil, err
	}

	return po, nil
}

// FindByUserID 根据用户 ID 查询绑定列表
func (r *samlBindingRepo) FindByUserID(ctx context.Context, userID int64) ([]*ent.SAMLBinding, error) {
	pos, err := r.data.db.SAMLBinding.Query().
		Where(samlbinding.UserID(userID)).
		Order(ent.Desc(samlbinding.FieldCreatedAt)).
		All(ctx)

	if err != nil {
		return nil, err
	}

	bindings := make([]*ent.SAMLBinding, 0, len(pos))
	for _, po := range pos {
		bindings = append(bindings, po)
	}

	return bindings, nil
}

// FindByNameID 根据 NameID 查询绑定
func (r *samlBindingRepo) FindByNameID(ctx context.Context, nameID string) ([]*ent.SAMLBinding, error) {
	pos, err := r.data.db.SAMLBinding.Query().
		Where(samlbinding.NameID(nameID)).
		All(ctx)

	if err != nil {
		return nil, err
	}

	bindings := make([]*ent.SAMLBinding, 0, len(pos))
	for _, po := range pos {
		bindings = append(bindings, po)
	}

	return bindings, nil
}

// FindByProviderAndNameID 根据提供商和 NameID 查询绑定
func (r *samlBindingRepo) FindByProviderAndNameID(ctx context.Context, providerID int64, nameID string) (*ent.SAMLBinding, error) {
	po, err := r.data.db.SAMLBinding.Query().
		Where(
			samlbinding.ProviderID(providerID),
			samlbinding.NameID(nameID),
		).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, saml.ErrSAMLBindingNotFound
		}
		return nil, err
	}

	return po, nil
}

// UpdateSessionIndex 更新 SessionIndex
func (r *samlBindingRepo) UpdateSessionIndex(ctx context.Context, id int64, sessionIndex string) error {
	_, err := r.data.db.SAMLBinding.UpdateOneID(id).
		SetSessionIndex(sessionIndex).
		SetUpdatedAt(time.Now()).
		Save(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return saml.ErrSAMLBindingNotFound
		}
		return err
	}

	return nil
}

// Delete 删除 SAML Binding
func (r *samlBindingRepo) Delete(ctx context.Context, id int64) error {
	err := r.data.db.SAMLBinding.DeleteOneID(id).Exec(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return saml.ErrSAMLBindingNotFound
		}
		return err
	}
	return nil
}

// DeleteByUserID 删除用户所有绑定
func (r *samlBindingRepo) DeleteByUserID(ctx context.Context, userID int64) error {
	_, err := r.data.db.SAMLBinding.Delete().
		Where(samlbinding.UserID(userID)).
		Exec(ctx)

	if err != nil {
		return err
	}

	return nil
}

// List 列出 SAML Binding
func (r *samlBindingRepo) List(ctx context.Context, tenantID int64, providerID int64, page, pageSize int) ([]*ent.SAMLBinding, int, error) {
	query := r.data.db.SAMLBinding.Query()

	if tenantID > 0 {
		query = query.Where(samlbinding.TenantID(tenantID))
	}

	if providerID > 0 {
		query = query.Where(samlbinding.ProviderID(providerID))
	}

	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	pos, err := query.
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Order(ent.Desc(samlbinding.FieldCreatedAt)).
		All(ctx)

	if err != nil {
		return nil, 0, err
	}

	bindings := make([]*ent.SAMLBinding, 0, len(pos))
	for _, po := range pos {
		bindings = append(bindings, po)
	}

	return bindings, total, nil
}

// CreateAccountWithSAMLBinding 在事务中创建账户和SAML绑定
func (r *samlBindingRepo) CreateAccountWithSAMLBinding(ctx context.Context, account *ent.Account, binding *ent.SAMLBinding) (*ent.Account, *ent.SAMLBinding, error) {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer func() {
		if v := recover(); v != nil {
			_ = tx.Rollback()
			panic(v)
		}
	}()

	// 1. 创建账户
	accountID := idgen.NextId()
	accountPO, err := tx.Account.Create().
		SetID(accountID).
		SetTenantID(account.TenantID).
		SetUsername(account.Username).
		SetName(account.Name).
		SetEmail(account.Email).
		SetMobile(account.Mobile).
		SetStatus(account.Status).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		return nil, nil, err
	}

	// 2. 创建 SAML 绑定
	bindingPO, err := tx.SAMLBinding.Create().
		SetID(idgen.NextId()).
		SetUserID(accountPO.ID).
		SetProviderID(binding.ProviderID).
		SetTenantID(binding.TenantID).
		SetNameID(binding.NameID).
		SetNillableNameIDFormat(&binding.NameIDFormat).
		SetNillableAttributes(&binding.Attributes).
		SetNillableSessionIndex(&binding.SessionIndex).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		return nil, nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}

	return accountPO, bindingPO, nil
}