package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/storage/internal/biz"
	"github.com/aqcool/cool-platform/app/storage/internal/data/ent"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

var _ biz.Lifecycle = (*LifecycleImpl)(nil)

var ProviderLifecycle = wire.NewSet(NewLifecycleImpl)

type LifecycleImpl struct {
	repo biz.FileRepo
	log  *log.Helper
}

func NewLifecycleImpl(repo biz.FileRepo, logger log.Logger) biz.Lifecycle {
	return &LifecycleImpl{
		repo: repo,
		log:  log.NewHelper(log.With(logger, "module", "data/lifecycle")),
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