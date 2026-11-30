package biz

import (
	"github.com/aqcool/cool-platform/pkg/listing"
	"github.com/google/wire"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	NewNotificationUsecase,
	NewTemplateUsecase,
	NewEmailUsecase,
	NewSMSUsecase,
	NewVerificationUsecase,
	NewImUsecase,
	NewIMEnhancementUsecase,
	NewProxyUsecase,
)

// 类型别名 - 从 pkg/listing 导入
type ListOption = listing.Option
type ListOptions = listing.Options

// 函数别名 - 从 pkg/listing 导入
var ListFilter = listing.Filter
var ListOrderBy = listing.OrderBy
var ListOffset = listing.Offset
var ListLimit = listing.Limit