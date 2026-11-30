package service

import "github.com/google/wire"

// ProviderSet is service providers.
var ProviderSet = wire.NewSet(
	NewAccountService,
	NewRoleService,
	NewMenuService,
	NewDeptService,
	NewPostService,
	NewConfigurationService,
	NewAuthService,
	NewOAuthClientService,
	NewOAuthService,
	NewOIDCService,
	NewAPIKeyService,
	NewSAMLHandler,
	NewSAMLService,
	NewTenantService,
	NewDictService,
	NewBlacklistService,
	NewCaptchaService,
	NewPermissionService,
	NewObservabilityService,
	NewMfaPolicyService,
	NewAuthActionService,
	NewKeyRotationService,
	NewAccountInfoRepoAdapter,
)