package biz

import "github.com/google/wire"

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	NewRoleUsecase,
	NewDeptUsecase,
	NewPostUsecase,
	NewConfigurationUsecase,
	NewAPIKeyUsecase,
	NewTenantUsecase,
	NewPermissionGroupUsecase,
	NewPermissionUsecase,
	NewCaptchaUsecase,
	NewAuditUsecase,
	NewAccountUsecase,
	NewAuthUsecase,
	NewTokens,
	NewTwoFactorUsecase,
	NewOAuthBindingUsecase,
	NewOAuthClientUsecase,
	NewOAuthAuthUsecase,
	NewOAuthConsentUsecase,
	NewOAuthProviderUsecase,
	NewOIDCUsecase,
	NewMfaPolicyUsecase,
)
