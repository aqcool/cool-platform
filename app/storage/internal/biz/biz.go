package biz

import (
	filebiz "github.com/aqcool/cool-platform/app/storage/internal/biz/file"
	"github.com/google/wire"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	filebiz.NewFileUsecase,
)
