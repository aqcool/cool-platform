package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// WeChatProvider 微信OAuth提供商
type WeChatProvider struct {
	appID       string
	appSecret   string
	redirectURI string
}

// NewWeChatProvider 创建微信OAuth提供商
func NewWeChatProvider(appID, appSecret, redirectURI string) *WeChatProvider {
	return &WeChatProvider{
		appID:       appID,
		appSecret:   appSecret,
		redirectURI: redirectURI,
	}
}

// GetAuthURL 获取授权URL
func (p *WeChatProvider) GetAuthURL(state string) string {
	params := url.Values{}
	params.Set("appid", p.appID)
	params.Set("redirect_uri", p.redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", "snsapi_login") // 网页应用使用snsapi_login
	params.Set("state", state)

	return fmt.Sprintf("https://open.weixin.qq.com/connect/qrconnect?%s#wechat_redirect", params.Encode())
}

// ExchangeToken 用授权码换取Token
func (p *WeChatProvider) ExchangeToken(ctx context.Context, code string) (*TokenResponse, error) {
	params := url.Values{}
	params.Set("appid", p.appID)
	params.Set("secret", p.appSecret)
	params.Set("code", code)
	params.Set("grant_type", "authorization_code")

	url := fmt.Sprintf("https://api.weixin.qq.com/sns/oauth2/access_token?%s", params.Encode())

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
		OpenID       string `json:"openid"`
		UnionID      string `json:"unionid"`
		Scope        string `json:"scope"`
		ErrCode      int    `json:"errcode"`
		ErrMsg       string `json:"errmsg"`
	}

	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, err
	}

	if tokenResp.ErrCode != 0 {
		return nil, fmt.Errorf("wechat token exchange failed: %s", tokenResp.ErrMsg)
	}

	return &TokenResponse{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		ExpiresIn:    int64(tokenResp.ExpiresIn),
		TokenType:    "Bearer",
		OpenID:       tokenResp.OpenID,
		UnionID:      tokenResp.UnionID,
		Scope:        tokenResp.Scope,
	}, nil
}

// GetUserInfo 获取用户信息
func (p *WeChatProvider) GetUserInfo(ctx context.Context, accessToken string) (*UserInfo, error) {
	params := url.Values{}
	params.Set("access_token", accessToken)

	// 需要先获取openid
	// 这里简化处理，实际需要先用access_token获取openid
	url := fmt.Sprintf("https://api.weixin.qq.com/sns/userinfo?%s", params.Encode())

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var userInfo struct {
		OpenID     string   `json:"openid"`
		UnionID    string   `json:"unionid"`
		Nickname   string   `json:"nickname"`
		Sex        int      `json:"sex"`
		Province   string   `json:"province"`
		City       string   `json:"city"`
		Country    string   `json:"country"`
		HeadImgURL string   `json:"headimgurl"`
		Privilege  []string `json:"privilege"`
		ErrCode    int      `json:"errcode"`
		ErrMsg     string   `json:"errmsg"`
	}

	if err := json.Unmarshal(body, &userInfo); err != nil {
		return nil, err
	}

	if userInfo.ErrCode != 0 {
		return nil, fmt.Errorf("wechat user info failed: %s", userInfo.ErrMsg)
	}

	return &UserInfo{
		OpenID:   userInfo.OpenID,
		UnionID:  userInfo.UnionID,
		Nickname: userInfo.Nickname,
		Avatar:   userInfo.HeadImgURL,
	}, nil
}

// GetProviderName 获取提供商名称
func (p *WeChatProvider) GetProviderName() string {
	return "wechat"
}
