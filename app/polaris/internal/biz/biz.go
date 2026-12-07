package biz

import "github.com/google/wire"

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	NewRoleUsecase,
	NewGroupUsecase,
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
	NewWebAuthNUsecase,
	NewOAuthBindingUsecase,
	NewOAuthClientUsecase,
	NewOAuthAuthUsecase,
	NewOAuthConsentUsecase,
	NewOAuthProviderUsecase,
	NewOIDCUsecase,
	NewMfaPolicyUsecase,
	NewAssetUsecase,
	NewCertificateUsecase,
	NewInvitationUsecase,
	NewAttributeSchemaUsecase,
	NewWebhookUsecase,
	NewSamlUsecase,
	NewDomainUsecase,
	NewDirectorySyncUsecase,
	NewAuthHookUsecase,
)
