package oidc

import (
	"encoding/json"
	"net/http"

	"github.com/aqcool/cool-platform/pkg/auth"
)

// UserInfoHandler UserInfo 端点处理器
type UserInfoHandler struct {
	provider *OIDCProvider
	jwtManager *auth.JWTManager
}

// NewUserInfoHandler 创建 UserInfo 处理器
func NewUserInfoHandler(provider *OIDCProvider, jwtManager *auth.JWTManager) *UserInfoHandler {
	return &UserInfoHandler{
		provider: provider,
		jwtManager: jwtManager,
	}
}

// ServeHTTP 处理 UserInfo 请求
// GET /oauth/userinfo
// Authorization: Bearer <access_token>
func (h *UserInfoHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 1. 从请求中提取 Access Token
	token := extractBearerToken(r)
	if token == "" {
		h.writeError(w, "invalid_request", "missing access token")
		return
	}

	// 2. 验证 Access Token
	claims, err := h.jwtManager.ParseAccessToken(token)
	if err != nil {
		h.writeError(w, "invalid_token", "invalid access token")
		return
	}

	// 3. 从 context 获取用户信息
	ctx := r.Context()

	// 从 claims 中提取 scope（需要扩展 TokenClaims）
	// 暂时使用默认 scopes
	scopes := []string{"openid", "profile", "email"}

	// 4. 获取用户信息
	userInfo, err := h.provider.GetUserInfo(ctx, claims.UserID, scopes)
	if err != nil {
		h.writeError(w, "invalid_request", "failed to get user info")
		return
	}

	// 5. 返回用户信息
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")

	_ = json.NewEncoder(w).Encode(userInfo)
}

// extractBearerToken 从请求中提取 Bearer Token
func extractBearerToken(r *http.Request) string {
	// 从 Authorization Header 提取
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		// Bearer token
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			return authHeader[7:]
		}
	}

	return ""
}

// writeError 写入错误响应
func (h *UserInfoHandler) writeError(w http.ResponseWriter, errorCode, description string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")

	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error":             errorCode,
		"error_description": description,
	})
}