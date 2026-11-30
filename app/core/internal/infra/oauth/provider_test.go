package oauth

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestProviderFactory 测试Provider工厂
func TestProviderFactory(t *testing.T) {
	factory := NewProviderFactory()
	require.NotNil(t, factory)

	// 测试注册提供商
	dingtalk := NewDingTalkProvider("test-client-id", "test-client-secret", "http://localhost/callback")
	factory.Register(dingtalk)

	// 测试获取提供商
	p, ok := factory.Get("dingtalk")
	require.True(t, ok)
	assert.Equal(t, "dingtalk", p.GetProviderName())

	// 测试获取不存在的提供商
	_, ok = factory.Get("nonexistent")
	assert.False(t, ok)

	// 测试列出所有提供商
	providers := factory.ListProviders()
	assert.Len(t, providers, 1)
	assert.Equal(t, "dingtalk", providers[0])
}

// TestDingTalkProvider 测试钉钉Provider
func TestDingTalkProvider(t *testing.T) {
	provider := NewDingTalkProvider("test-client-id", "test-client-secret", "http://localhost/callback")
	require.NotNil(t, provider)

	// 测试获取授权URL
	authURL := provider.GetAuthURL("test-state")
	assert.Contains(t, authURL, "login.dingtalk.com")
	assert.Contains(t, authURL, "test-client-id")
	assert.Contains(t, authURL, "test-state")
	assert.Equal(t, "dingtalk", provider.GetProviderName())
}

// TestWeChatProvider 测试微信Provider
func TestWeChatProvider(t *testing.T) {
	provider := NewWeChatProvider("test-app-id", "test-app-secret", "http://localhost/callback")
	require.NotNil(t, provider)

	// 测试获取授权URL
	authURL := provider.GetAuthURL("test-state")
	assert.Contains(t, authURL, "open.weixin.qq.com")
	assert.Contains(t, authURL, "test-app-id")
	assert.Contains(t, authURL, "snsapi_login")
	assert.Equal(t, "wechat", provider.GetProviderName())
}

// TestQQProvider 测试QQ Provider
func TestQQProvider(t *testing.T) {
	provider := NewQQProvider("test-app-id", "test-app-secret", "http://localhost/callback")
	require.NotNil(t, provider)

	// 测试获取授权URL
	authURL := provider.GetAuthURL("test-state")
	assert.Contains(t, authURL, "graph.qq.com")
	assert.Contains(t, authURL, "test-app-id")
	assert.Contains(t, authURL, "get_user_info")
	assert.Equal(t, "qq", provider.GetProviderName())
}

// TestFeishuProvider 测试飞书Provider
func TestFeishuProvider(t *testing.T) {
	provider := NewFeishuProvider("test-app-id", "test-app-secret", "http://localhost/callback")
	require.NotNil(t, provider)

	// 测试获取授权URL
	authURL := provider.GetAuthURL("test-state")
	assert.Contains(t, authURL, "open.feishu.cn")
	assert.Contains(t, authURL, "test-app-id")
	assert.Equal(t, "feishu", provider.GetProviderName())
}

// TestWeComProvider 测试企业微信Provider
func TestWeComProvider(t *testing.T) {
	provider := NewWeComProvider("test-corp-id", "test-corp-secret", "test-agent-id", "http://localhost/callback")
	require.NotNil(t, provider)

	// 测试获取授权URL
	authURL := provider.GetAuthURL("test-state")
	assert.Contains(t, authURL, "open.weixin.qq.com")
	assert.Contains(t, authURL, "test-corp-id")
	assert.Contains(t, authURL, "snsapi_privateinfo")
	assert.Equal(t, "wecom", provider.GetProviderName())
}

// TestParseQueryString 测试解析URL参数字符串
func TestParseQueryString(t *testing.T) {
	result := parseQueryString("access_token=abc123&expires_in=3600&refresh_token=def456")
	assert.Equal(t, "abc123", result["access_token"])
	assert.Equal(t, "3600", result["expires_in"])
	assert.Equal(t, "def456", result["refresh_token"])

	// 测试空字符串
	result = parseQueryString("")
	assert.Empty(t, result)

	// 测试无效格式
	result = parseQueryString("invalid")
	assert.Empty(t, result)
}

// MockProvider 用于测试的Mock Provider
type MockProvider struct {
	name string
}

func (m *MockProvider) GetAuthURL(state string) string {
	return "http://mock.com/auth?state=" + state
}

func (m *MockProvider) ExchangeToken(ctx context.Context, code string) (*TokenResponse, error) {
	return &TokenResponse{
		AccessToken:  "mock-token",
		RefreshToken: "mock-refresh",
		ExpiresIn:    3600,
		TokenType:    "Bearer",
		OpenID:       "mock-openid",
	}, nil
}

func (m *MockProvider) GetUserInfo(ctx context.Context, accessToken string) (*UserInfo, error) {
	return &UserInfo{
		OpenID:   "mock-openid",
		Nickname: "Mock User",
		Email:    "mock@example.com",
	}, nil
}

func (m *MockProvider) GetProviderName() string {
	return m.name
}

// TestMockProvider 测试Mock Provider
func TestMockProvider(t *testing.T) {
	mock := &MockProvider{name: "mock"}
	factory := NewProviderFactory()
	factory.Register(mock)

	p, ok := factory.Get("mock")
	require.True(t, ok)

	// 测试ExchangeToken
	tokenResp, err := p.ExchangeToken(context.Background(), "test-code")
	require.NoError(t, err)
	assert.Equal(t, "mock-token", tokenResp.AccessToken)
	assert.Equal(t, "mock-openid", tokenResp.OpenID)

	// 测试GetUserInfo
	userInfo, err := p.GetUserInfo(context.Background(), "test-token")
	require.NoError(t, err)
	assert.Equal(t, "Mock User", userInfo.Nickname)
	assert.Equal(t, "mock@example.com", userInfo.Email)
}
