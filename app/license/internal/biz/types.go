package biz

import "time"

const (
	StatusEnabled  int16 = 1
	StatusDisabled int16 = 2

	LicenseStatusActive    int16 = 1
	LicenseStatusSuspended int16 = 2
	LicenseStatusRevoked   int16 = 3

	MachineStatusActive      int16 = 1
	MachineStatusDeactivated int16 = 2
)

type Product struct {
	ID                 int64
	TenantID           int64
	Name               string
	Slug               string
	Icon               string
	SigningAlg         string
	PublicKey          string
	PrivateKeyEnc      []byte
	LegacyAccountID    string
	LegacyProductID    string
	Status             int16
	LicenseCount       int64
	ActiveLicenseCount int64
	PlanCount          int64
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type Plan struct {
	ID           int64
	TenantID     int64
	ProductID    int64
	Name         string
	Kind         string
	DurationDays int32
	MaxMachines  int32
	MaxUses      int32
	Features     []string
	PriceCents   int32
	Status       int16
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type License struct {
	ID              int64
	TenantID        int64
	ProductID       int64
	ProductName     string
	ProductSlug     string
	PlanID          *int64
	OwnerUserID     *int64
	IssuedByUserID  *int64
	LicenseKey      string
	Kind            string
	Name            string
	CustomerEmail   string
	Status          int16
	MaxMachines     int32
	MaxUses         int32
	Features        []string
	Fingerprint     string
	CertAlg         string
	LegacyLicenseID string
	ExpiresAt       *time.Time
	Metadata        map[string]any
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type AuditLog struct {
	ID          int64
	TenantID    int64
	LicenseID   int64
	LicenseKey  string
	ActorUserID int64
	Action      string
	IP          string
	Detail      map[string]any
	CreatedAt   time.Time
}

type DailyIssuePoint struct {
	Date  string
	Count int32
}

type Dashboard struct {
	TotalLicenses     int64
	ActiveLicenses    int64
	TotalProducts     int64
	TotalCustomers    int64
	ExpiringSoonCount int64
	ExportCount30d    int64
	IssuedCount30d    int64
	Trend             []DailyIssuePoint
	Products          []*Product
}

type CustomerStat struct {
	TenantID       int64
	TotalLicenses  int64
	ActiveLicenses int64
	LastIssuedAt   *time.Time
}

type UserLicenseStat struct {
	OwnerUserID    int64
	TotalLicenses  int64
	ActiveLicenses int64
	LastIssuedAt   *time.Time
}

type ListProductsFilter struct {
	Keyword string
	Status  int16
}

type ListPlansFilter struct {
	ProductID int64
	Status    int16
}

type ListLicensesFilter struct {
	Page        int32
	PageSize    int32
	ProductID   int64
	TenantID    *int64
	OwnerUserID int64
	Kind        string
	Status      int16
	Keyword     string
}

type ListAuditLogsFilter struct {
	Page      int32
	PageSize  int32
	LicenseID int64
	Action    string
}

type IssueLicenseInput struct {
	ProductID     int64
	PlanID        int64
	TenantID      int64
	OwnerUserID   int64
	Kind          string
	Name          string
	CustomerEmail string
	DurationDays  int32
	MaxMachines   int32
	MaxUses       int32
	Features      []string
	Fingerprint   string
	CertAlg       string
	Metadata      map[string]any
	Count         int32
	ClientIP      string
}

type ExportLicenseOutput struct {
	LicenseKey string
	Filename   string
	CertAlg    string
	Content    string
}

type Machine struct {
	ID              int64
	TenantID        int64
	LicenseID       int64
	LicenseKey      string
	LicenseName     string
	Fingerprint     string
	Name            string
	Platform        string
	Arch            string
	IP              string
	Status          int16
	LastHeartbeatAt *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type ListMachinesFilter struct {
	Page      int32
	PageSize  int32
	ProductID int64
	LicenseID int64
	Status    int16
}

type ValidateLicenseOutput struct {
	Valid          bool
	Code           string
	Message        string
	LicenseID      int64
	Kind           string
	Licensee       string
	MaxMachines    int32
	ActiveMachines int32
	MaxUses        int32
	Features       []string
	ExpiresAt      *time.Time
}

type ActivateMachineInput struct {
	LicenseKey       string
	Fingerprint      string
	Name             string
	Platform         string
	Arch             string
	ProductSlug      string
	IssueOfflineCert bool
	ClientIP         string
}

type ActivateMachineOutput struct {
	Activated      bool
	Code           string
	Message        string
	Machine        *Machine
	ActiveMachines int32
	MaxMachines    int32
	Features       []string
	ExpiresAt      *time.Time
	OfflineCert    string
}

type HeartbeatOutput struct {
	OK         bool
	Code       string
	Message    string
	ServerTime time.Time
	ExpiresAt  *time.Time
}
