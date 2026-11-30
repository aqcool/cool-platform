package biz

import (
	"context"

	"github.com/aqcool/cool-platform/pkg/listing"
	"github.com/aqcool/cool-platform/app/core/internal/infra/risk"
	"github.com/aqcool/cool-platform/app/core/internal/infra/utils"
	"github.com/google/wire"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	NewAccountUsecase,
	NewRoleUsecase,
	NewMenuUsecase,
	NewDeptUsecase,
	NewPostUsecase,
	NewConfigurationUsecase,
	NewAuthUsecase,
	NewTwoFactorUsecase,
	NewOAuthBindingUsecase,
	NewOAuthClientUsecase,
	NewOAuthAuthUsecase,
	NewOAuthConsentUsecase,
	NewOAuthProviderUsecase,
	NewAPIKeyUsecase,
	NewSAMLProviderUsecase,
	NewSAMLAuthUsecase,
	NewSAMLBindingUsecase,
	NewTenantUsecase,
	NewDictUsecase,
	NewBlacklistUsecase,
	NewPermissionGroupUsecase,
	NewPermissionUsecase,
		NewMfaPolicyUsecase,
		NewAuthActionUsecase,
		NewAuthHooks,
)

// 类型别名 - 从 pkg/listing 导入
type ListOption = listing.Option
type ListOptions = listing.Options

// 函数别名 - 从 pkg/listing 导入
var ListFilter = listing.Filter
var ListOrderBy = listing.OrderBy
var ListOffset = listing.Offset
var ListLimit = listing.Limit

// ValidateRedirectURI 从 pkg/urlutil 导入
var ValidateRedirectURI = utils.ValidateRedirectURI

// DeviceTrustRepo 设备信任仓库接口（用于Wire绑定）
type DeviceTrustRepo = risk.DeviceTrustRepo

// TwoFactorRepo 2FA仓库接口（用于Wire绑定）
type TwoFactorRepo interface {
	Is2FAEnabled(ctx context.Context, userID int64) (bool, error)
	VerifyTOTP(ctx context.Context, userID int64, code string) (bool, error)
	VerifyBackupCode(ctx context.Context, userID int64, code string) (bool, error)
	GenerateTOTPSecret() (string, error)
	GenerateBackupCodes(count int) ([]string, error)
	EnableTOTP(ctx context.Context, userID int64, secret string, backupCodes []string) error
	Disable2FA(ctx context.Context, userID int64) error
	GetTOTPSecret(ctx context.Context, userID int64) (string, error)
	StoreTempTOTPSecret(ctx context.Context, userID int64, secret string) error
	GetTempTOTPSecret(ctx context.Context, userID int64) (string, error)
	DeleteTempTOTPSecret(ctx context.Context, userID int64) error
}

// TrustedDevice 信任设备领域模型
type TrustedDevice struct {
	ID         int64
	DeviceName string
	IPAddress  string
	UserAgent  string
	TrustLevel int
	LastUsedAt int64
	ExpiresAt  int64
}

// DeviceTrustManager 设备信任仓库接口
type DeviceTrustManager interface {
	DeviceTrustRepo
	ListTrustedDevicesBiz(ctx context.Context, userID int64) ([]*TrustedDevice, error)
	RemoveTrustedDevice(ctx context.Context, userID, deviceID int64) error
}