package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// DingTalkProvider 钉钉OAuth提供商
type DingTalkProvider struct {
	clientID     string
	clientSecret string
	redirectURI  string
}

// NewDingTalkProvider 创建钉钉OAuth提供商
func NewDingTalkProvider(clientID, clientSecret, redirectURI string) *DingTalkProvider {
	return &DingTalkProvider{
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURI:  redirectURI,
	}
}

// GetAuthURL 获取授权URL
func (p *DingTalkProvider) GetAuthURL(state string) string {
	params := url.Values{}
	params.Set("client_id", p.clientID)
	params.Set("redirect_uri", p.redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", "openid")
	params.Set("state", state)
	params.Set("prompt", "consent")

	return fmt.Sprintf("https://login.dingtalk.com/oauth2/auth?%s", params.Encode())
}

// ExchangeToken 用授权码换取Token
func (p *DingTalkProvider) ExchangeToken(ctx context.Context, code string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)
	data.Set("client_id", p.clientID)
	data.Set("client_secret", p.clientSecret)
	data.Set("redirect_uri", p.redirectURI)

	resp, err := http.PostForm("https://api.dingtalk.com/v1.0/oauth2/userAccessToken", data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("dingtalk token exchange failed: %s", string(body))
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, err
	}

	return &tokenResp, nil
}

// GetUserInfo 获取用户信息
func (p *DingTalkProvider) GetUserInfo(ctx context.Context, accessToken string) (*UserInfo, error) {
	req, err := http.NewRequest("GET", "https://api.dingtalk.com/v1.0/contact/users/me", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("x-acs-dingtalk-access-token", accessToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("dingtalk user info failed: %s", string(body))
	}

	var userInfo struct {
		OpenID    string `json:"openId"`
		UnionID   string `json:"unionId"`
		Nick      string `json:"nick"`
		Avatar    string `json:"avatarUrl"`
		Mobile    string `json:"mobile"`
		Email     string `json:"email"`
		CountryCode string `json:"countryCode"`
	}

	if err := json.Unmarshal(body, &userInfo); err != nil {
		return nil, err
	}

	return &UserInfo{
		OpenID:  userInfo.OpenID,
		UnionID: userInfo.UnionID,
		Nickname: userInfo.Nick,
		Avatar:  userInfo.Avatar,
		Email:   userInfo.Email,
		Mobile:  userInfo.Mobile,
	}, nil
}

// GetProviderName 获取提供商名称
func (p *DingTalkProvider) GetProviderName() string {
	return "dingtalk"
}