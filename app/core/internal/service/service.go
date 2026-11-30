package service

import "github.com/google/wire"

// ProviderSet is service providers.
var ProviderSet = wire.NewSet(
	NewAuthorizationPolicy,
	NewAccountService,
	NewRoleService,
	NewDeptService,
	NewPostService,
	NewConfigurationService,
	NewAuthService,
	NewOAuthClientService,
	NewOAuthService,
	NewOIDCService,
	NewAPIKeyService,
	NewTenantService,
	NewCaptchaService,
	NewPermissionService,
	NewAuditService,
)
