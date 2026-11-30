package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	pkgkey "github.com/aqcool/cool-platform/app/core/internal/infra/key"
	"github.com/go-kratos/kratos/v2/log"
)

// OIDCAccountRepoAdapter OIDC AccountRepo 适配器
type OIDCAccountRepoAdapter struct {
	repo biz.AccountRepo
}

// NewOIDCAccountRepoAdapter 创建适配器
func NewOIDCAccountRepoAdapter(repo biz.AccountRepo) OIDCAccountRepoAdapter {
	return OIDCAccountRepoAdapter{repo: repo}
}

// FindByID 获取用户信息
func (a OIDCAccountRepoAdapter) FindByID(ctx context.Context, userID int64) (*OIDCAccountInfo, error) {
	account, err := a.repo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &OIDCAccountInfo{
		UserID:         account.ID,
		TenantID:       account.TenantID,
		Username:       account.Username,
		RealName:       account.RealName,
		Email:          account.Email,
		EmailVerified:  account.Email != "",
		Mobile:         account.Mobile,
		MobileVerified: account.Mobile != "",
		Avatar:         account.Avatar,
	}, nil
}

// OIDCAccountInfo OIDC 账号信息
type OIDCAccountInfo struct {
	UserID         int64
	TenantID       int64
	Username       string
	RealName       string
	Email          string
	EmailVerified  bool
	Mobile         string
	MobileVerified bool
	Avatar         string
}

// NewKeyManager 创建数据库支持的密钥管理器
func NewKeyManager(repo pkgkey.Repository, logger log.Logger) (*pkgkey.KeyManager, error) {
	km := pkgkey.NewKeyManager(repo, logger)

	// 注册 JWT 密钥类型 (RS256, 有效期 365 天, 提前 30 天轮换)
	km.RegisterKeyType(pkgkey.KeyTypeJWT, pkgkey.AlgorithmRS256, 365*24*time.Hour, 30*24*time.Hour)

	// 注册 OIDC 密钥类型 (RS256, 有效期 365 天, 提前 30 天轮换)
	km.RegisterKeyType(pkgkey.KeyTypeOIDC, pkgkey.AlgorithmRS256, 365*24*time.Hour, 30*24*time.Hour)

	// 注册 OAuth 密钥类型 (RS256, 有效期 180 天, 提前 14 天轮换)
	km.RegisterKeyType(pkgkey.KeyTypeOAuth, pkgkey.AlgorithmRS256, 180*24*time.Hour, 14*24*time.Hour)

	return km, nil
}
