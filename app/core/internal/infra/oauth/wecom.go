package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// WeComProvider 企业微信OAuth提供商
type WeComProvider struct {
	corpID       string
	corpSecret   string
	agentID      string
	redirectURI  string
}

// NewWeComProvider 创建企业微信OAuth提供商
func NewWeComProvider(corpID, corpSecret, agentID, redirectURI string) *WeComProvider {
	return &WeComProvider{
		corpID:      corpID,
		corpSecret:  corpSecret,
		agentID:     agentID,
		redirectURI: redirectURI,
	}
}

// GetAuthURL 获取授权URL
func (p *WeComProvider) GetAuthURL(state string) string {
	params := url.Values{}
	params.Set("appid", p.corpID)
	params.Set("redirect_uri", p.redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", "snsapi_privateinfo")
	params.Set("state", state)
	params.Set("agentid", p.agentID)

	return fmt.Sprintf("https://open.weixin.qq.com/connect/oauth2/authorize?%s#wechat_redirect", params.Encode())
}

// ExchangeToken 用授权码换取Token
func (p *WeComProvider) ExchangeToken(ctx context.Context, code string) (*TokenResponse, error) {
	params := url.Values{}
	params.Set("corpid", p.corpID)
	params.Set("corpsecret", p.corpSecret)

	url := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/gettoken?%s", params.Encode())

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
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
	}

	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, err
	}

	if tokenResp.ErrCode != 0 {
		return nil, fmt.Errorf("wecom token exchange failed: %s", tokenResp.ErrMsg)
	}

	// 用access_token获取用户信息
	userResp, err := p.getUserInfo(tokenResp.AccessToken, code)
	if err != nil {
		return nil, err
	}

	return &TokenResponse{
		AccessToken: tokenResp.AccessToken,
		ExpiresIn:   int64(tokenResp.ExpiresIn),
		OpenID:      userResp.UserID,
		UnionID:     userResp.UnionID,
	}, nil
}

// GetUserInfo 获取用户信息
func (p *WeComProvider) GetUserInfo(ctx context.Context, accessToken string) (*UserInfo, error) {
	// 企业微信需要先用code获取userid，再用userid获取详细信息
	// 这里简化实现，实际应该在ExchangeToken中完成
	return nil, fmt.Errorf("use ExchangeToken instead")
}

func (p *WeComProvider) getUserInfo(accessToken, code string) (*WeComUserInfo, error) {
	params := url.Values{}
	params.Set("access_token", accessToken)
	params.Set("code", code)

	url := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/auth/getuserinfo?%s", params.Encode())

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var userInfo WeComUserInfo
	if err := json.Unmarshal(body, &userInfo); err != nil {
		return nil, err
	}

	if userInfo.ErrCode != 0 {
		return nil, fmt.Errorf("wecom user info failed: %s", userInfo.ErrMsg)
	}

	return &userInfo, nil
}

// GetProviderName 获取提供商名称
func (p *WeComProvider) GetProviderName() string {
	return "wecom"
}

// WeComUserInfo 企业微信用户信息
type WeComUserInfo struct {
	UserID   string `json:"userid"`
	OpenID   string `json:"open_userid"`
	UnionID  string `json:"unionid"`
	ErrCode  int    `json:"errcode"`
	ErrMsg   string `json:"errmsg"`
}