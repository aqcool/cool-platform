package service

import "github.com/google/wire"

// ProviderSet is service providers.
var ProviderSet = wire.NewSet(
	NewAuthorizationPolicy,
	NewNotificationService,
	NewTemplateService,
	NewEmailService,
	NewSMSService,
	NewImService,
)
