package service

import "github.com/google/wire"

// ProviderSet is service providers.
var ProviderSet = wire.NewSet(
	NewAuthorizationPolicy,
	NewAccountService,
	NewRoleService,
	NewGroupService,
	NewConfigurationService,
	NewAuthService,
	NewWebAuthNService,
	NewOAuthClientService,
	NewOAuthService,
	NewOIDCService,
	NewAPIKeyService,
	NewTenantService,
	NewCaptchaService,
	NewPermissionService,
	NewAuditService,
	NewAssetService,
	NewCertificateService,
	NewInvitationService,
	NewAttributeSchemaService,
	NewWebhookService,
	NewSamlService,
	NewDomainService,
	NewDirectorySyncService,
	NewAuthHookService,
)
