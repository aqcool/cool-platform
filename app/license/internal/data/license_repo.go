package data

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/license/internal/biz"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent/auditlog"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent/license"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent/product"
	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

type licenseRepo struct {
	data     *Data
	products biz.ProductRepo
}

func NewLicenseRepo(data *Data, products biz.ProductRepo) biz.LicenseRepo {
	return &licenseRepo{data: data, products: products}
}

func (r *licenseRepo) List(ctx context.Context, filter biz.ListLicensesFilter) ([]*biz.License, int32, error) {
	q := r.data.db.License.Query().Where(license.DeletedAtIsNil())
	if tid, scoped := tenantScope(ctx); scoped {
		q = q.Where(license.TenantIDEQ(tid))
	} else if filter.TenantID != nil {
		q = q.Where(license.TenantIDEQ(*filter.TenantID))
	}
	if filter.ProductID > 0 {
		q = q.Where(license.ProductIDEQ(filter.ProductID))
	}
	if filter.OwnerUserID > 0 {
		q = q.Where(license.OwnerUserIDEQ(filter.OwnerUserID))
	}
	if filter.Kind != "" {
		q = q.Where(license.KindEQ(filter.Kind))
	}
	if filter.Status > 0 {
		q = q.Where(license.StatusEQ(filter.Status))
	}
	if kw := strings.TrimSpace(filter.Keyword); kw != "" {
		q = q.Where(license.Or(
			license.LicenseKeyContainsFold(kw),
			license.NameContainsFold(kw),
			license.CustomerEmailContainsFold(kw),
		))
	}

	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	offset := int((filter.Page - 1) * filter.PageSize)
	rows, err := q.WithProduct().
		Order(ent.Desc(license.FieldCreatedAt)).
		Offset(offset).
		Limit(int(filter.PageSize)).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	items := make([]*biz.License, 0, len(rows))
	for _, row := range rows {
		items = append(items, toBizLicense(row))
	}
	return items, int32(total), nil
}

func (r *licenseRepo) GetByID(ctx context.Context, id int64) (*biz.License, error) {
	q := r.data.db.License.Query().
		Where(license.IDEQ(id), license.DeletedAtIsNil())
	if tid, scoped := tenantScope(ctx); scoped {
		q = q.Where(license.TenantIDEQ(tid))
	}
	row, err := q.WithProduct().Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, kerrors.NotFound("LICENSE_NOT_FOUND", "license not found")
		}
		return nil, err
	}
	return toBizLicense(row), nil
}

func (r *licenseRepo) GetByKey(ctx context.Context, licenseKey string) (*biz.License, error) {
	row, err := r.data.db.License.Query().
		Where(license.LicenseKeyEQ(strings.TrimSpace(licenseKey)), license.DeletedAtIsNil()).
		WithProduct().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, kerrors.NotFound("LICENSE_NOT_FOUND", "license not found")
		}
		return nil, err
	}
	return toBizLicense(row), nil
}

func (r *licenseRepo) CreateBatch(ctx context.Context, items []*biz.License) ([]*biz.License, error) {
	builders := make([]*ent.LicenseCreate, 0, len(items))
	for _, item := range items {
		id := item.ID
		if id == 0 {
			id = idgen.NextId()
		}
		b := r.data.db.License.Create().
			SetID(id).
			SetTenantID(item.TenantID).
			SetProductID(item.ProductID).
			SetNillablePlanID(item.PlanID).
			SetNillableOwnerUserID(item.OwnerUserID).
			SetNillableIssuedByUserID(item.IssuedByUserID).
			SetLicenseKey(item.LicenseKey).
			SetKind(item.Kind).
			SetName(item.Name).
			SetCustomerEmail(item.CustomerEmail).
			SetStatus(item.Status).
			SetMaxMachines(item.MaxMachines).
			SetMaxUses(item.MaxUses).
			SetFeatures(item.Features).
			SetFingerprint(item.Fingerprint).
			SetCertAlg(item.CertAlg).
			SetNillableExpiresAt(item.ExpiresAt).
			SetMetadata(item.Metadata)
		if item.LegacyLicenseID != "" {
			b.SetLegacyLicenseID(item.LegacyLicenseID)
		}
		builders = append(builders, b)
	}

	rows, err := r.data.db.License.CreateBulk(builders...).Save(ctx)
	if err != nil {
		return nil, err
	}

	prodMap := make(map[int64]*ent.Product)
	if len(rows) > 0 {
		if p, pErr := r.data.db.Product.Get(ctx, rows[0].ProductID); pErr == nil {
			prodMap[p.ID] = p
		}
	}

	out := make([]*biz.License, 0, len(rows))
	for _, row := range rows {
		if p, ok := prodMap[row.ProductID]; ok {
			row.Edges.Product = p
		}
		out = append(out, toBizLicense(row))
	}
	return out, nil
}

func (r *licenseRepo) Update(ctx context.Context, l *biz.License) (*biz.License, error) {
	b := r.data.db.License.UpdateOneID(l.ID).
		SetStatus(l.Status).
		SetName(l.Name).
		SetCustomerEmail(l.CustomerEmail).
		SetMaxMachines(l.MaxMachines).
		SetMaxUses(l.MaxUses).
		SetFeatures(l.Features).
		SetFingerprint(l.Fingerprint).
		SetCertAlg(l.CertAlg).
		SetMetadata(l.Metadata)
	if l.ExpiresAt != nil {
		b.SetExpiresAt(*l.ExpiresAt)
	} else {
		b.ClearExpiresAt()
	}
	if _, err := b.Save(ctx); err != nil {
		if ent.IsNotFound(err) {
			return nil, kerrors.NotFound("LICENSE_NOT_FOUND", "license not found")
		}
		return nil, err
	}
	return r.GetByID(ctx, l.ID)
}

func (r *licenseRepo) GetDashboardStats(ctx context.Context) (*biz.Dashboard, error) {
	now := time.Now().UTC()
	since30d := now.AddDate(0, 0, -29).Truncate(24 * time.Hour)
	expiringDeadline := now.Add(30 * 24 * time.Hour)

	licQ := r.data.db.License.Query().Where(license.DeletedAtIsNil())
	auditQ := r.data.db.AuditLog.Query().Where(auditlog.ActionEQ("download_lic"), auditlog.CreatedAtGTE(since30d))
	prodQ := r.data.db.Product.Query().Where(product.DeletedAtIsNil())
	if tid, scoped := tenantScope(ctx); scoped {
		licQ = licQ.Where(license.TenantIDEQ(tid))
		auditQ = auditQ.Where(auditlog.TenantIDEQ(tid))
		prodQ = prodQ.Where(product.TenantIDEQ(tid))
	}

	allLicenses, err := licQ.All(ctx)
	if err != nil {
		return nil, err
	}

	var (
		activeCount   int64
		expiringSoon  int64
		issued30d     int64
		customerSet   = make(map[int64]struct{})
		dailyCountMap = make(map[string]int32)
	)
	for _, row := range allLicenses {
		customerSet[row.TenantID] = struct{}{}
		isActive := row.Status == biz.LicenseStatusActive && (row.ExpiresAt == nil || row.ExpiresAt.After(now))
		if isActive {
			activeCount++
			if row.ExpiresAt != nil && !row.ExpiresAt.After(expiringDeadline) {
				expiringSoon++
			}
		}
		if !row.CreatedAt.Before(since30d) {
			issued30d++
			day := row.CreatedAt.UTC().Format("2006-01-02")
			dailyCountMap[day]++
		}
	}

	trend := make([]biz.DailyIssuePoint, 0, 30)
	for i := 0; i < 30; i++ {
		day := since30d.AddDate(0, 0, i).Format("2006-01-02")
		trend = append(trend, biz.DailyIssuePoint{
			Date:  day,
			Count: dailyCountMap[day],
		})
	}

	exportCount, _ := auditQ.Count(ctx)

	products, err := r.products.List(ctx, biz.ListProductsFilter{Status: biz.StatusEnabled})
	if err != nil {
		return nil, err
	}
	totalProducts, _ := prodQ.Count(ctx)

	return &biz.Dashboard{
		TotalLicenses:     int64(len(allLicenses)),
		ActiveLicenses:    activeCount,
		TotalProducts:     int64(totalProducts),
		TotalCustomers:    int64(len(customerSet)),
		ExpiringSoonCount: expiringSoon,
		ExportCount30d:    int64(exportCount),
		IssuedCount30d:    issued30d,
		Trend:             trend,
		Products:          products,
	}, nil
}

func (r *licenseRepo) ListCustomerStats(ctx context.Context, page, pageSize int32) ([]*biz.CustomerStat, int32, error) {
	q := r.data.db.License.Query().Where(license.DeletedAtIsNil())
	if tid, scoped := tenantScope(ctx); scoped {
		q = q.Where(license.TenantIDEQ(tid))
	}
	rows, err := q.All(ctx)
	if err != nil {
		return nil, 0, err
	}

	now := time.Now().UTC()
	agg := make(map[int64]*biz.CustomerStat)
	for _, row := range rows {
		st, ok := agg[row.TenantID]
		if !ok {
			st = &biz.CustomerStat{TenantID: row.TenantID}
			agg[row.TenantID] = st
		}
		st.TotalLicenses++
		if row.Status == biz.LicenseStatusActive && (row.ExpiresAt == nil || row.ExpiresAt.After(now)) {
			st.ActiveLicenses++
		}
		t := row.CreatedAt
		if st.LastIssuedAt == nil || t.After(*st.LastIssuedAt) {
			st.LastIssuedAt = &t
		}
	}

	all := make([]*biz.CustomerStat, 0, len(agg))
	for _, st := range agg {
		all = append(all, st)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].TotalLicenses != all[j].TotalLicenses {
			return all[i].TotalLicenses > all[j].TotalLicenses
		}
		return all[i].TenantID < all[j].TenantID
	})

	total := int32(len(all))
	start := int((page - 1) * pageSize)
	if start >= len(all) {
		return []*biz.CustomerStat{}, total, nil
	}
	end := start + int(pageSize)
	if end > len(all) {
		end = len(all)
	}
	return all[start:end], total, nil
}

func (r *licenseRepo) ListUserStats(ctx context.Context) ([]*biz.UserLicenseStat, error) {
	q := r.data.db.License.Query().Where(
		license.DeletedAtIsNil(),
		license.OwnerUserIDNotNil(),
	)
	if tid, scoped := tenantScope(ctx); scoped {
		q = q.Where(license.TenantIDEQ(tid))
	}
	rows, err := q.All(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	agg := make(map[int64]*biz.UserLicenseStat)
	for _, row := range rows {
		if row.OwnerUserID == nil || *row.OwnerUserID <= 0 {
			continue
		}
		uid := *row.OwnerUserID
		st, ok := agg[uid]
		if !ok {
			st = &biz.UserLicenseStat{OwnerUserID: uid}
			agg[uid] = st
		}
		st.TotalLicenses++
		if row.Status == biz.LicenseStatusActive && (row.ExpiresAt == nil || row.ExpiresAt.After(now)) {
			st.ActiveLicenses++
		}
		t := row.CreatedAt
		if st.LastIssuedAt == nil || t.After(*st.LastIssuedAt) {
			st.LastIssuedAt = &t
		}
	}

	out := make([]*biz.UserLicenseStat, 0, len(agg))
	for _, st := range agg {
		out = append(out, st)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].TotalLicenses != out[j].TotalLicenses {
			return out[i].TotalLicenses > out[j].TotalLicenses
		}
		return out[i].OwnerUserID < out[j].OwnerUserID
	})
	return out, nil
}

func toBizLicense(row *ent.License) *biz.License {
	var legacyID string
	if row.LegacyLicenseID != nil {
		legacyID = *row.LegacyLicenseID
	}
	out := &biz.License{
		ID:              row.ID,
		TenantID:        row.TenantID,
		ProductID:       row.ProductID,
		PlanID:          row.PlanID,
		OwnerUserID:     row.OwnerUserID,
		IssuedByUserID:  row.IssuedByUserID,
		LicenseKey:      row.LicenseKey,
		Kind:            row.Kind,
		Name:            row.Name,
		CustomerEmail:   row.CustomerEmail,
		Status:          row.Status,
		MaxMachines:     row.MaxMachines,
		MaxUses:         row.MaxUses,
		Features:        row.Features,
		Fingerprint:     row.Fingerprint,
		CertAlg:         row.CertAlg,
		LegacyLicenseID: legacyID,
		ExpiresAt:       row.ExpiresAt,
		Metadata:        row.Metadata,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
	if row.Edges.Product != nil {
		out.ProductName = row.Edges.Product.Name
		out.ProductSlug = row.Edges.Product.Slug
	}
	return out
}
