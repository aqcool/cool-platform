package biz

import (
	"context"
	"time"
)

type ProductRepo interface {
	List(ctx context.Context, filter ListProductsFilter) ([]*Product, error)
	GetByID(ctx context.Context, id int64) (*Product, error)
	GetBySlug(ctx context.Context, tenantID int64, slug string) (*Product, error)
	Create(ctx context.Context, p *Product) (*Product, error)
	Update(ctx context.Context, p *Product) (*Product, error)
	UpdateKeys(ctx context.Context, id int64, signingAlg, publicKey string, privateKeyEnc []byte, legacyAccountID string) (*Product, error)
	SoftDelete(ctx context.Context, id int64) error
}

type PlanRepo interface {
	List(ctx context.Context, filter ListPlansFilter) ([]*Plan, error)
	GetByID(ctx context.Context, id int64) (*Plan, error)
	Create(ctx context.Context, p *Plan) (*Plan, error)
	Update(ctx context.Context, p *Plan) (*Plan, error)
	Delete(ctx context.Context, id int64) error
}

type LicenseRepo interface {
	List(ctx context.Context, filter ListLicensesFilter) ([]*License, int32, error)
	GetByID(ctx context.Context, id int64) (*License, error)
	GetByKey(ctx context.Context, licenseKey string) (*License, error)
	CreateBatch(ctx context.Context, items []*License) ([]*License, error)
	Update(ctx context.Context, l *License) (*License, error)
	GetDashboardStats(ctx context.Context) (*Dashboard, error)
	ListCustomerStats(ctx context.Context, page, pageSize int32) ([]*CustomerStat, int32, error)
	ListUserStats(ctx context.Context) ([]*UserLicenseStat, error)
}

type MachineRepo interface {
	List(ctx context.Context, filter ListMachinesFilter) ([]*Machine, int32, error)
	GetByID(ctx context.Context, id int64) (*Machine, error)
	GetByLicenseAndFingerprint(ctx context.Context, licenseID int64, fingerprint string) (*Machine, error)
	CountActiveByLicense(ctx context.Context, licenseID int64) (int32, error)
	UpsertActive(ctx context.Context, m *Machine) (*Machine, error)
	TouchHeartbeat(ctx context.Context, id int64, ip string, now time.Time) error
	DeactivateByID(ctx context.Context, id int64) (*Machine, error)
	DeactivateByLicenseAndFingerprint(ctx context.Context, licenseID int64, fingerprint string) (*Machine, error)
}

type AuditRepo interface {
	Create(ctx context.Context, log *AuditLog) error
	CreateBatch(ctx context.Context, logs []*AuditLog) error
	List(ctx context.Context, filter ListAuditLogsFilter) ([]*AuditLog, int32, error)
}
