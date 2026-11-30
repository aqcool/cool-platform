package oidc

import (
	"context"
	"crypto/rand"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// IDTokenClaims ID Token Claims (OpenID Connect)
type IDTokenClaims struct {
	// 租户信息
	TenantID string `json:"tid,omitempty"`

	// 标准 Claims
	Name              string `json:"name,omitempty"`
	GivenName         string `json:"given_name,omitempty"`
	FamilyName        string `json:"family_name,omitempty"`
	MiddleName        string `json:"middle_name,omitempty"`
	Nickname          string `json:"nickname,omitempty"`
	PreferredUsername string `json:"preferred_username,omitempty"`
	Profile           string `json:"profile,omitempty"`
	Picture           string `json:"picture,omitempty"`
	Website           string `json:"website,omitempty"`
	Email             string `json:"email,omitempty"`
	EmailVerified     bool   `json:"email_verified,omitempty"`
	Gender            string `json:"gender,omitempty"`
	Birthdate         string `json:"birthdate,omitempty"`
	Zoneinfo          string `json:"zoneinfo,omitempty"`
	Locale            string `json:"locale,omitempty"`
	PhoneNumber       string `json:"phone_number,omitempty"`
	PhoneNumberVerified bool `json:"phone_number_verified,omitempty"`
	Address           string `json:"address,omitempty"`
	UpdatedAt         int64  `json:"updated_at,omitempty"`

	// 认证相关信息
	AuthTime int64  `json:"auth_time,omitempty"` // 认证时间
	Nonce    string `json:"nonce,omitempty"`
	ACR      string `json:"acr,omitempty"` // Authentication Context Class Reference
	AMR      string `json:"amr,omitempty"` // Authentication Methods References

	jwt.RegisteredClaims
}

// UserInfo OIDC UserInfo 响应
type UserInfo struct {
	Subject           string `json:"sub"`
	Name              string `json:"name,omitempty"`
	GivenName         string `json:"given_name,omitempty"`
	FamilyName        string `json:"family_name,omitempty"`
	MiddleName        string `json:"middle_name,omitempty"`
	Nickname          string `json:"nickname,omitempty"`
	PreferredUsername string `json:"preferred_username,omitempty"`
	Profile           string `json:"profile,omitempty"`
	Picture           string `json:"picture,omitempty"`
	Website           string `json:"website,omitempty"`
	Email             string `json:"email,omitempty"`
	EmailVerified     bool   `json:"email_verified,omitempty"`
	Gender            string `json:"gender,omitempty"`
	Birthdate         string `json:"birthdate,omitempty"`
	Zoneinfo          string `json:"zoneinfo,omitempty"`
	Locale            string `json:"locale,omitempty"`
	PhoneNumber       string `json:"phone_number,omitempty"`
	PhoneNumberVerified bool `json:"phone_number_verified,omitempty"`
	Address           string `json:"address,omitempty"`
	UpdatedAt         int64  `json:"updated_at,omitempty"`
}

// AccountInfo 账号信息接口
type AccountInfo struct {
	UserID            int64
	TenantID          int64
	Username          string
	RealName          string
	Email             string
	EmailVerified     bool
	Mobile            string
	MobileVerified    bool
	Avatar            string
	Gender            int
}

// AccountRepo 账号仓库接口
type AccountRepo interface {
	FindByID(ctx context.Context, id int64) (*AccountInfo, error)
}

// OIDCProvider OIDC Provider
type OIDCProvider struct {
	issuer      string
	keyManager  *KeyManager
	accountRepo AccountRepo
}

// NewOIDCProvider 创建 OIDC Provider
func NewOIDCProvider(issuer string, keyManager *KeyManager, accountRepo AccountRepo) *OIDCProvider {
	return &OIDCProvider{
		issuer:      issuer,
		keyManager:  keyManager,
		accountRepo: accountRepo,
	}
}

// GenerateIDToken 生成 ID Token
func (p *OIDCProvider) GenerateIDToken(
	ctx context.Context,
	clientID string,
	userID, tenantID int64,
	scopes []string,
	nonce string,
	authTime time.Time,
) (string, error) {
	// 获取用户信息
	account, err := p.accountRepo.FindByID(ctx, userID)
	if err != nil {
		return "", err
	}

	now := time.Now()
	expiresAt := now.Add(1 * time.Hour) // ID Token 默认有效期 1 小时

	// 构建 ID Token Claims
	claims := IDTokenClaims{
		TenantID: strconv.FormatInt(tenantID, 10),
		AuthTime: authTime.Unix(),
		Nonce:    nonce,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Issuer:    p.issuer,
			Subject:   strconv.FormatInt(userID, 10),
			Audience:  []string{clientID},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	// 根据请求的 scopes 填充用户信息
	p.fillUserInfo(&claims, account, scopes)

	// 签发 ID Token（使用 RS256）
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(p.keyManager.GetPrivateKey())
}

// fillUserInfo 根据 scopes 填充用户信息
func (p *OIDCProvider) fillUserInfo(claims *IDTokenClaims, account *AccountInfo, scopes []string) {
	// openid scope - 基本信息（Subject 已在 RegisteredClaims 中设置）

	// profile scope - 用户资料
	if containsScope(scopes, "profile") {
		claims.Name = account.RealName
		claims.PreferredUsername = account.Username
		claims.Picture = account.Avatar

		// 性别
		if account.Gender == 1 {
			claims.Gender = "male"
		} else if account.Gender == 2 {
			claims.Gender = "female"
		}
	}

	// email scope - 邮箱
	if containsScope(scopes, "email") {
		claims.Email = account.Email
		claims.EmailVerified = account.EmailVerified
	}

	// phone scope - 手机号
	if containsScope(scopes, "phone") {
		claims.PhoneNumber = account.Mobile
		claims.PhoneNumberVerified = account.MobileVerified
	}
}

// GetUserInfo 获取用户信息
func (p *OIDCProvider) GetUserInfo(ctx context.Context, userID int64, scopes []string) (*UserInfo, error) {
	// 获取用户信息
	account, err := p.accountRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 构建 UserInfo
	userInfo := &UserInfo{
		Subject: strconv.FormatInt(account.UserID, 10),
	}

	// 根据 scopes 填充信息
	if containsScope(scopes, "profile") {
		userInfo.Name = account.RealName
		userInfo.PreferredUsername = account.Username
		userInfo.Picture = account.Avatar

		if account.Gender == 1 {
			userInfo.Gender = "male"
		} else if account.Gender == 2 {
			userInfo.Gender = "female"
		}
	}

	if containsScope(scopes, "email") {
		userInfo.Email = account.Email
		userInfo.EmailVerified = account.EmailVerified
	}

	if containsScope(scopes, "phone") {
		userInfo.PhoneNumber = account.Mobile
		userInfo.PhoneNumberVerified = account.MobileVerified
	}

	return userInfo, nil
}

// containsScope 检查是否包含指定 scope
func containsScope(scopes []string, target string) bool {
	for _, scope := range scopes {
		if scope == target {
			return true
		}
	}
	return false
}

// ValidateIDToken 验证 ID Token
func (p *OIDCProvider) ValidateIDToken(tokenString string, clientID string) (*IDTokenClaims, error) {
	// 解析 Token
	token, err := jwt.ParseWithClaims(tokenString, &IDTokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		// 验证签名算法
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		// 返回公钥用于验证
		return p.keyManager.GetPublicKey(), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	claims, ok := token.Claims.(*IDTokenClaims)
	if !ok {
		return nil, fmt.Errorf("invalid claims")
	}

	// 验证 issuer
	if claims.Issuer != p.issuer {
		return nil, fmt.Errorf("invalid issuer")
	}

	// 验证 audience - 确保 token 的 aud 包含当前客户端的 client_id
	if clientID != "" {
		audienceValid := false
		for _, aud := range claims.Audience {
			if aud == clientID {
				audienceValid = true
				break
			}
		}
		if !audienceValid {
			return nil, fmt.Errorf("invalid audience: token not issued for this client")
		}
	}

	return claims, nil
}

// GenerateRandomNonce 生成随机 nonce
func GenerateRandomNonce() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64URLEncode(bytes), nil
}