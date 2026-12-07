package captcha

import (
	"context"
)

// StoreAdapter 将 Repo 接口适配为 base64Captcha.Store 接口
type StoreAdapter struct {
	repo Repo
	ctx  context.Context
}

// NewStoreAdapter 创建适配器
func NewStoreAdapter(ctx context.Context, repo Repo) *StoreAdapter {
	return &StoreAdapter{
		repo: repo,
		ctx:  ctx,
	}
}

// Get 实现 base64Captcha.Store 接口
func (a *StoreAdapter) Get(id string, clear bool) string {
	val, _ := a.repo.Get(a.ctx, id, clear)
	return val
}

// Set 实现 base64Captcha.Store 接口
func (a *StoreAdapter) Set(id string, value string) error {
	return a.repo.Set(a.ctx, id, value)
}

// Verify 实现 base64Captcha.Store 接口
func (a *StoreAdapter) Verify(id, answer string, clear bool) bool {
	v := a.Get(id, clear)
	return v == answer
}
