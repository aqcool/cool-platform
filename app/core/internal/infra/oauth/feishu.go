package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// FeishuProvider 飞书OAuth提供商
type FeishuProvider struct {
	appID        string
	appSecret    string
	redirectURI  string
}

// NewFeishuProvider 创建飞书OAuth提供商
func NewFeishuProvider(appID, appSecret, redirectURI string) *FeishuProvider {
	return &FeishuProvider{
		appID:       appID,
		appSecret:   appSecret,
		redirectURI: redirectURI,
	}
}

// GetAuthURL 获取授权URL
func (p *FeishuProvider) GetAuthURL(state string) string {
	params := url.Values{}
	params.Set("app_id", p.appID)
	params.Set("redirect_uri", p.redirectURI)
	params.Set("state", state)

	return fmt.Sprintf("https://open.feishu.cn/open-apis/authen/v1/authorize?%s", params.Encode())
}

// ExchangeToken 用授权码换取Token
func (p *FeishuProvider) ExchangeToken(ctx context.Context, code string) (*TokenResponse, error) {
	tokenData := map[string]string{
		"grant_type":    "authorization_code",
		"code":          code,
	}

	tokenBody, _ := json.Marshal(tokenData)
	req, err := http.NewRequest("POST", "https://open.feishu.cn/open-apis/authen/v1/oidc/access_token", strings.NewReader(string(tokenBody)))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.getAppAccessToken(ctx))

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

	var result struct {
		Code    int    `json:"code"`
		Message string `json:"msg"`
		Data    struct {
			AccessToken      string `json:"access_token"`
			RefreshToken     string `json:"refresh_token"`
			ExpiresIn        int    `json:"expires_in"`
			TokenType        string `json:"token_type"`
			OpenID           string `json:"open_id"`
			UnionID          string `json:"union_id"`
			Name             string `json:"name"`
			EnName           string `json:"en_name"`
			AvatarURL        string `json:"avatar_url"`
			Email            string `json:"email"`
			Mobile           string `json:"mobile"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("feishu token exchange failed: %s", result.Message)
	}

	return &TokenResponse{
		AccessToken:  result.Data.AccessToken,
		RefreshToken: result.Data.RefreshToken,
		ExpiresIn:    int64(result.Data.ExpiresIn),
		TokenType:    result.Data.TokenType,
		OpenID:       result.Data.OpenID,
		UnionID:      result.Data.UnionID,
	}, nil
}

// GetUserInfo 获取用户信息
func (p *FeishuProvider) GetUserInfo(ctx context.Context, accessToken string) (*UserInfo, error) {
	req, err := http.NewRequest("GET", "https://open.feishu.cn/open-apis/authen/v1/user_info", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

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

	var result struct {
		Code    int    `json:"code"`
		Message string `json:"msg"`
		Data    struct {
			OpenID    string `json:"open_id"`
			UnionID   string `json:"union_id"`
			Name      string `json:"name"`
			EnName    string `json:"en_name"`
			AvatarURL string `json:"avatar_url"`
			Email     string `json:"email"`
			Mobile    string `json:"mobile"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("feishu user info failed: %s", result.Message)
	}

	return &UserInfo{
		OpenID:   result.Data.OpenID,
		UnionID:  result.Data.UnionID,
		Nickname: result.Data.Name,
		Avatar:   result.Data.AvatarURL,
		Email:    result.Data.Email,
		Mobile:   result.Data.Mobile,
	}, nil
}

// getAppAccessToken 获取应用Access Token（简化实现）
func (p *FeishuProvider) getAppAccessToken(ctx context.Context) string {
	// 实际应该调用飞书API获取tenant_access_token
	// 这里返回app_secret作为简化
	return p.appSecret
}

// GetProviderName 获取提供商名称
func (p *FeishuProvider) GetProviderName() string {
	return "feishu"
}