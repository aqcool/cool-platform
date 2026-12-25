package data

import (
	"context"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/license/internal/biz"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent/license"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent/plan"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent/product"
	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

type productRepo struct {
	data *Data
}

func NewProductRepo(data *Data) biz.ProductRepo {
	return &productRepo{data: data}
}

func (r *productRepo) List(ctx context.Context, filter biz.ListProductsFilter) ([]*biz.Product, error) {
	q := r.data.db.Product.Query().Where(product.DeletedAtIsNil())
	if tid, scoped := tenantScope(ctx); scoped {
		q = q.Where(product.TenantIDEQ(tid))
	}
	if filter.Status > 0 {
		q = q.Where(product.StatusEQ(filter.Status))
	}
	if kw := strings.TrimSpace(filter.Keyword); kw != "" {
		q = q.Where(product.Or(
			product.NameContainsFold(kw),
			product.SlugContainsFold(kw),
		))
	}
	rows, err := q.Order(ent.Desc(product.FieldCreatedAt)).All(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	out := make([]*biz.Product, 0, len(rows))
	for _, row := range rows {
		p := toBizProduct(row)
		totalCnt, _ := r.data.db.License.Query().
			Where(license.ProductIDEQ(row.ID), license.DeletedAtIsNil()).
			Count(ctx)
		activeCnt, _ := r.data.db.License.Query().
			Where(
				license.ProductIDEQ(row.ID),
				license.DeletedAtIsNil(),
				license.StatusEQ(biz.LicenseStatusActive),
				license.Or(license.ExpiresAtIsNil(), license.ExpiresAtGT(now)),
			).
			Count(ctx)
		planCnt, _ := r.data.db.Plan.Query().
			Where(plan.ProductIDEQ(row.ID)).
			Count(ctx)
		p.LicenseCount = int64(totalCnt)
		p.ActiveLicenseCount = int64(activeCnt)
		p.PlanCount = int64(planCnt)
		out = append(out, p)
	}
	return out, nil
}

func (r *productRepo) GetByID(ctx context.Context, id int64) (*biz.Product, error) {
	q := r.data.db.Product.Query().
		Where(product.IDEQ(id), product.DeletedAtIsNil())
	if tid, scoped := tenantScope(ctx); scoped {
		q = q.Where(product.TenantIDEQ(tid))
	}
	row, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, kerrors.NotFound("PRODUCT_NOT_FOUND", "product not found")
		}
		return nil, err
	}
	p := toBizProduct(row)
	now := time.Now().UTC()
	totalCnt, _ := r.data.db.License.Query().
		Where(license.ProductIDEQ(row.ID), license.DeletedAtIsNil()).
		Count(ctx)
	activeCnt, _ := r.data.db.License.Query().
		Where(
			license.ProductIDEQ(row.ID),
			license.DeletedAtIsNil(),
			license.StatusEQ(biz.LicenseStatusActive),
			license.Or(license.ExpiresAtIsNil(), license.ExpiresAtGT(now)),
		).
		Count(ctx)
	planCnt, _ := r.data.db.Plan.Query().Where(plan.ProductIDEQ(row.ID)).Count(ctx)
	p.LicenseCount = int64(totalCnt)
	p.ActiveLicenseCount = int64(activeCnt)
	p.PlanCount = int64(planCnt)
	return p, nil
}

func (r *productRepo) GetBySlug(ctx context.Context, tenantID int64, slug string) (*biz.Product, error) {
	row, err := r.data.db.Product.Query().
		Where(product.TenantIDEQ(tenantID), product.SlugEQ(slug), product.DeletedAtIsNil()).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, kerrors.NotFound("PRODUCT_NOT_FOUND", "product not found")
		}
		return nil, err
	}
	return toBizProduct(row), nil
}

func (r *productRepo) Create(ctx context.Context, p *biz.Product) (*biz.Product, error) {
	id := p.ID
	if id == 0 {
		id = idgen.NextId()
	}
	builder := r.data.db.Product.Create().
		SetID(id).
		SetTenantID(p.TenantID).
		SetName(p.Name).
		SetSlug(p.Slug).
		SetIcon(p.Icon).
		SetSigningAlg(p.SigningAlg).
		SetPublicKey(p.PublicKey).
		SetPrivateKeyEnc(p.PrivateKeyEnc).
		SetStatus(p.Status)
	if p.LegacyAccountID != "" {
		builder.SetLegacyAccountID(p.LegacyAccountID)
	}
	if p.LegacyProductID != "" {
		builder.SetLegacyProductID(p.LegacyProductID)
	}
	row, err := builder.Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, kerrors.Conflict("PRODUCT_ALREADY_EXISTS", "product slug already exists")
		}
		return nil, err
	}
	return toBizProduct(row), nil
}

func (r *productRepo) Update(ctx context.Context, p *biz.Product) (*biz.Product, error) {
	builder := r.data.db.Product.UpdateOneID(p.ID).
		SetName(p.Name).
		SetIcon(p.Icon).
		SetStatus(p.Status)
	if p.LegacyAccountID != "" {
		builder.SetLegacyAccountID(p.LegacyAccountID)
	}
	if p.LegacyProductID != "" {
		builder.SetLegacyProductID(p.LegacyProductID)
	}
	row, err := builder.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, kerrors.NotFound("PRODUCT_NOT_FOUND", "product not found")
		}
		return nil, err
	}
	return toBizProduct(row), nil
}

func (r *productRepo) UpdateKeys(ctx context.Context, id int64, signingAlg, publicKey string, privateKeyEnc []byte, legacyAccountID string) (*biz.Product, error) {
	builder := r.data.db.Product.UpdateOneID(id).
		SetSigningAlg(signingAlg).
		SetPublicKey(publicKey).
		SetPrivateKeyEnc(privateKeyEnc)
	if legacyAccountID != "" {
		builder.SetLegacyAccountID(legacyAccountID)
	}
	row, err := builder.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, kerrors.NotFound("PRODUCT_NOT_FOUND", "product not found")
		}
		return nil, err
	}
	return toBizProduct(row), nil
}

func (r *productRepo) SoftDelete(ctx context.Context, id int64) error {
	now := time.Now().UTC()
	q := r.data.db.Product.Update().
		Where(product.IDEQ(id), product.DeletedAtIsNil())
	if tid, scoped := tenantScope(ctx); scoped {
		q = q.Where(product.TenantIDEQ(tid))
	}
	n, err := q.SetDeletedAt(now).Save(ctx)
	if err != nil {
		return err
	}
	if n == 0 {
		return kerrors.NotFound("PRODUCT_NOT_FOUND", "product not found")
	}
	return nil
}

func toBizProduct(row *ent.Product) *biz.Product {
	var legacyAcc, legacyProd string
	if row.LegacyAccountID != nil {
		legacyAcc = *row.LegacyAccountID
	}
	if row.LegacyProductID != nil {
		legacyProd = *row.LegacyProductID
	}
	return &biz.Product{
		ID:              row.ID,
		TenantID:        row.TenantID,
		Name:            row.Name,
		Slug:            row.Slug,
		Icon:            row.Icon,
		SigningAlg:      row.SigningAlg,
		PublicKey:       row.PublicKey,
		PrivateKeyEnc:   row.PrivateKeyEnc,
		LegacyAccountID: legacyAcc,
		LegacyProductID: legacyProd,
		Status:          row.Status,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}
