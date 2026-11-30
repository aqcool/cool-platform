package biz

import (
	"github.com/google/wire"
)

// ProviderSet is root biz providers. Subpackage usecases are wired directly in cmd/mindcore/wire.go
// to keep package biz free of subpackage imports and prevent circular dependencies.
var ProviderSet = wire.NewSet(
	NewDatabaseUsecase,
	NewSessionUsecase,
	NewEvaluationRuntime,
	NewEvaluationUsecaseWithRuntime,
	NewPromptTemplateUsecase,
	NewFavoriteUsecase,
	NewArtifactUsecase,
	NewSkillUsecase,
)
