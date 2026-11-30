package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
)

// QQProvider QQ OAuth提供商
type QQProvider struct {
	appID       string
	appSecret   string
	redirectURI string
}

// NewQQProvider 创建QQ OAuth提供商
func NewQQProvider(appID, appSecret, redirectURI string) *QQProvider {
	return &QQProvider{
		appID:       appID,
		appSecret:   appSecret,
		redirectURI: redirectURI,
	}
}

// GetAuthURL 获取授权URL
func (p *QQProvider) GetAuthURL(state string) string {
	params := url.Values{}
	params.Set("client_id", p.appID)
	params.Set("redirect_uri", p.redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", "get_user_info") // 获取用户基本信息
	params.Set("state", state)

	return fmt.Sprintf("https://graph.qq.com/oauth2.0/authorize?%s", params.Encode())
}

// ExchangeToken 用授权码换取Token
func (p *QQProvider) ExchangeToken(ctx context.Context, code string) (*TokenResponse, error) {
	params := url.Values{}
	params.Set("client_id", p.appID)
	params.Set("client_secret", p.appSecret)
	params.Set("code", code)
	params.Set("redirect_uri", p.redirectURI)
	params.Set("grant_type", "authorization_code")

	url := fmt.Sprintf("https://graph.qq.com/oauth2.0/token?%s", params.Encode())

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// QQ返回的是URL编码格式：access_token=xxx&expires_in=xxx&refresh_token=xxx
	bodyStr := string(body)

	// 检查是否有错误
	if bodyStr[:9] == "callback(" {
		// JSONP格式错误
		var errResp struct {
			Error       int    `json:"error"`
			ErrorDesc   string `json:"error_description"`
		}
		// 提取JSON部分
		jsonStr := bodyStr[9 : len(bodyStr)-2]
		if err := json.Unmarshal([]byte(jsonStr), &errResp); err != nil {
			return nil, fmt.Errorf("qq token exchange failed: %s", bodyStr)
		}
		return nil, fmt.Errorf("qq token exchange failed: %s", errResp.ErrorDesc)
	}

	// 解析URL参数
	result := parseQueryString(bodyStr)

	accessToken := result["access_token"]
	if accessToken == "" {
		return nil, fmt.Errorf("qq token exchange failed: %s", bodyStr)
	}

	expiresIn := result["expires_in"]
	var expiresInInt int64
	if expiresIn != "" {
		fmt.Sscanf(expiresIn, "%d", &expiresInInt)
	}

	// 获取OpenID
	openID, err := p.getOpenID(accessToken)
	if err != nil {
		return nil, err
	}

	return &TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: result["refresh_token"],
		ExpiresIn:    expiresInInt,
		TokenType:    "Bearer",
		OpenID:       openID,
	}, nil
}

// getOpenID 获取QQ OpenID
func (p *QQProvider) getOpenID(accessToken string) (string, error) {
	url := fmt.Sprintf("https://graph.qq.com/oauth2.0/me?access_token=%s", accessToken)

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	bodyStr := string(body)

	// 提取JSON部分
	re := regexp.MustCompile(`callback\((.*)\);`)
	matches := re.FindStringSubmatch(bodyStr)
	if len(matches) < 2 {
		return "", fmt.Errorf("failed to parse openid response: %s", bodyStr)
	}

	var result struct {
		OpenID  string `json:"openid"`
		UnionID string `json:"unionid"`
		Error   int    `json:"error"`
		Msg     string `json:"error_description"`
	}

	if err := json.Unmarshal([]byte(matches[1]), &result); err != nil {
		return "", err
	}

	if result.Error != 0 {
		return "", fmt.Errorf("get openid failed: %s", result.Msg)
	}

	return result.OpenID, nil
}

// GetUserInfo 获取用户信息
func (p *QQProvider) GetUserInfo(ctx context.Context, accessToken string) (*UserInfo, error) {
	openID, err := p.getOpenID(accessToken)
	if err != nil {
		return nil, err
	}

	params := url.Values{}
	params.Set("access_token", accessToken)
	params.Set("oauth_consumer_key", p.appID)
	params.Set("openid", openID)

	url := fmt.Sprintf("https://graph.qq.com/user/get_user_info?%s", params.Encode())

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
		Ret       int    `json:"ret"`
		Msg       string `json:"msg"`
		Nickname  string `json:"nickname"`
		FigureURL string `json:"figureurl_qq_2"` // 100x100头像
		Gender    string `json:"gender"`
		Province  string `json:"province"`
		City      string `json:"city"`
		Year      string `json:"year"`
	}

	if err := json.Unmarshal(body, &userInfo); err != nil {
		return nil, err
	}

	if userInfo.Ret != 0 {
		return nil, fmt.Errorf("qq user info failed: %s", userInfo.Msg)
	}

	return &UserInfo{
		OpenID:   openID,
		Nickname: userInfo.Nickname,
		Avatar:   userInfo.FigureURL,
	}, nil
}

// GetProviderName 获取提供商名称
func (p *QQProvider) GetProviderName() string {
	return "qq"
}

// parseQueryString 解析URL参数字符串
func parseQueryString(query string) map[string]string {
	result := make(map[string]string)
	values, err := url.ParseQuery(query)
	if err != nil {
		return result
	}
	for key, vals := range values {
		if len(vals) > 0 {
			result[key] = vals[0]
		}
	}
	return result
}
