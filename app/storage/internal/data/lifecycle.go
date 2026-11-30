package data

import (
	"context"
	"log/slog"

	filebiz "github.com/aqcool/cool-platform/app/storage/internal/biz/file"
	"github.com/aqcool/cool-platform/app/storage/internal/data/ent"
	"github.com/google/wire"
)

var _ filebiz.Lifecycle = (*LifecycleImpl)(nil)

var ProviderLifecycle = wire.NewSet(NewLifecycleImpl)

type LifecycleImpl struct {
	repo filebiz.FileRepo
	log  *slog.Logger
}

func NewLifecycleImpl(repo filebiz.FileRepo, logger *slog.Logger) filebiz.Lifecycle {
	return &LifecycleImpl{
		repo: repo,
		log:  logger.With("module", "data/lifecycle"),
	}
}

func (l *LifecycleImpl) OnUploadComplete(ctx context.Context, file *ent.File) error {
	return nil
}

func (l *LifecycleImpl) SoftDelete(ctx context.Context, file *ent.File) error {
	// TODO: 实现软删除逻辑
	return nil
}

func (l *LifecycleImpl) Archive(ctx context.Context, file *ent.File) error {
	return nil
}

func (l *LifecycleImpl) Restore(ctx context.Context, file *ent.File) error {
	return nil
}

func (l *LifecycleImpl) Cleanup(ctx context.Context) error {
	return nil
}
