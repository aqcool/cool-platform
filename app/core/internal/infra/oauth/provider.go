package oauth

import "context"

// Provider OAuth提供商接口
type Provider interface {
	// GetAuthURL 获取授权URL
	GetAuthURL(state string) string

	// ExchangeToken 用授权码换取Token
	ExchangeToken(ctx context.Context, code string) (*TokenResponse, error)

	// GetUserInfo 获取用户信息
	GetUserInfo(ctx context.Context, accessToken string) (*UserInfo, error)

	// GetProviderName 获取提供商名称
	GetProviderName() string
}

// ProviderFactory OAuth提供商工厂
type ProviderFactory struct {
	providers map[string]Provider
}

// NewProviderFactory 创建提供商工厂
func NewProviderFactory() *ProviderFactory {
	return &ProviderFactory{
		providers: make(map[string]Provider),
	}
}

// Register 注册提供商
func (f *ProviderFactory) Register(provider Provider) {
	f.providers[provider.GetProviderName()] = provider
}

// Get 获取提供商
func (f *ProviderFactory) Get(name string) (Provider, bool) {
	p, ok := f.providers[name]
	return p, ok
}

// GetAll 获取所有提供商
func (f *ProviderFactory) GetAll() map[string]Provider {
	return f.providers
}

// ListProviders 列出所有提供商名称
func (f *ProviderFactory) ListProviders() []string {
	names := make([]string, 0, len(f.providers))
	for name := range f.providers {
		names = append(names, name)
	}
	return names
}
