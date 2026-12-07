package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/tenantdomain"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

type domainRepo struct {
	data *Data
}

func NewDomainRepo(data *Data) biz.DomainRepo {
	return &domainRepo{data: data}
}

func (r *domainRepo) List(ctx context.Context, tenantID int64) ([]*ent.TenantDomain, error) {
	return r.data.db.TenantDomain.Query().
		Where(tenantdomain.TenantIDEQ(tenantID)).
		Order(ent.Desc(tenantdomain.FieldCreatedAt)).
		All(ctx)
}

func (r *domainRepo) FindByID(ctx context.Context, tenantID, id int64) (*ent.TenantDomain, error) {
	po, err := r.data.db.TenantDomain.Query().
		Where(
			tenantdomain.IDEQ(id),
			tenantdomain.TenantIDEQ(tenantID),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("DOMAIN_NOT_FOUND", "域名记录不存在")
		}
		return nil, err
	}
	return po, nil
}

func (r *domainRepo) FindVerifiedByDomain(ctx context.Context, domain string) (*ent.TenantDomain, error) {
	po, err := r.data.db.TenantDomain.Query().
		Where(
			tenantdomain.DomainEQ(domain),
			tenantdomain.VerifiedEQ(true),
		).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return po, nil
}

func (r *domainRepo) Create(ctx context.Context, d *ent.TenantDomain) (*ent.TenantDomain, error) {
	return r.data.db.TenantDomain.Create().
		SetID(idgen.NextId()).
		SetTenantID(d.TenantID).
		SetDomain(d.Domain).
		SetVerificationToken(d.VerificationToken).
		SetVerified(d.Verified).
		SetProviderID(d.ProviderID).
		Save(ctx)
}

func (r *domainRepo) MarkVerified(ctx context.Context, id int64) (*ent.TenantDomain, error) {
	now := time.Now()
	return r.data.db.TenantDomain.UpdateOneID(id).
		SetVerified(true).
		SetVerifiedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
}

func (r *domainRepo) UpdateProvider(ctx context.Context, id, providerID int64) (*ent.TenantDomain, error) {
	return r.data.db.TenantDomain.UpdateOneID(id).
		SetProviderID(providerID).
		SetUpdatedAt(time.Now()).
		Save(ctx)
}

func (r *domainRepo) Delete(ctx context.Context, tenantID, id int64) error {
	_, err := r.data.db.TenantDomain.Delete().
		Where(
			tenantdomain.IDEQ(id),
			tenantdomain.TenantIDEQ(tenantID),
		).
		Exec(ctx)
	return err
}
