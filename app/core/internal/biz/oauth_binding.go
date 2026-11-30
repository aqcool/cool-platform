package biz

import (
	"context"
	stderrors "errors"
	"fmt"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/account"
	"github.com/aqcool/cool-platform/app/core/internal/infra/utils"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/aqcool/cool-platform/pkg/event"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"golang.org/x/crypto/bcrypt"
)

// OAuthBindingUsecase OAuth账号绑定业务逻辑
type OAuthBindingUsecase struct {
	accountRepo     AccountRepo
	oauthRepo       OAuthRepo
	sessionRepo     LoginSessionRepo
	jwtManager      *auth.JWTManager
	accountUc       *AccountUsecase
	eventPublisher  event.Publisher
	log             *log.Helper
}

// NewOAuthBindingUsecase 创建OAuth账号绑定业务逻辑
func NewOAuthBindingUsecase(
	accountRepo AccountRepo,
	oauthRepo OAuthRepo,
	sessionRepo LoginSessionRepo,
	jwtManager *auth.JWTManager,
	accountUc *AccountUsecase,
	eventPublisher event.Publisher,
	logger log.Logger,
) *OAuthBindingUsecase {
	return &OAuthBindingUsecase{
		accountRepo:     accountRepo,
		oauthRepo:       oauthRepo,
		sessionRepo:     sessionRepo,
		jwtManager:      jwtManager,
		accountUc:       accountUc,
		eventPublisher:  eventPublisher,
		log:             log.NewHelper(logger),
	}
}

// OAuthCallback OAuth回调信息
type OAuthCallback struct {
	Provider   string // 提供商：dingtalk/wecom/feishu/wechat/qq
	OpenID     string // 开放ID
	UnionID    string // 统一ID（跨应用）
	Nickname   string // 昵称
	Avatar     string // 头像
	Email      string // 邮箱（如果有）
	Mobile     string // 手机号（如果有）
	RawData    map[string]interface{} // 原始数据
}

// OAuthBindingResult OAuth绑定结果
type OAuthBindingResult struct {
	Action       string // bind/create/need_bind
	Account      *ent.Account
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
	SessionID    int64
	Message      string
}

// HandleOAuthCallback 处理OAuth回调
func (uc *OAuthBindingUsecase) HandleOAuthCallback(ctx context.Context, callback *OAuthCallback) (*OAuthBindingResult, error) {
	// 1. 检查是否已绑定
	existing, err := uc.oauthRepo.FindByOAuth(ctx, callback.Provider, callback.OpenID)
	if err != nil && !stderrors.Is(err, ErrAccountNotFound) {
		return nil, err
	}

	// 已绑定，直接登录
	if existing != nil {
		account, err := uc.accountRepo.FindByID(ctx, existing.AccountID)
		if err != nil {
			return nil, err
		}
		
		return &OAuthBindingResult{
			Action:  "bind",
			Account: account,
			Message: "登录成功",
		}, nil
	}

	// 2. 未绑定，检查是否有相同邮箱的账号
	if callback.Email != "" {
		accountByEmail, err := uc.accountRepo.FindByEmail(ctx, callback.Email)
		if err == nil && accountByEmail != nil {
			// 找到相同邮箱的账号，提示绑定
			return &OAuthBindingResult{
				Action:  "need_bind",
				Account: accountByEmail,
				Message: fmt.Sprintf("发现账号 %s，是否绑定到%s？", accountByEmail.Username, callback.Provider),
			}, nil
		}
	}

	// 3. 没有相同邮箱，创建新账号
	newAccount := &ent.Account{
		Username: callback.Nickname,
		Email:    callback.Email,
		Mobile:   callback.Mobile,
		Status:   1,
		Access:   account.Access(auth.AccessUser),
	}

	created, err := uc.accountRepo.CreateAccount(ctx, newAccount)
	if err != nil {
		return nil, err
	}

	// 4. 创建OAuth绑定
	err = uc.oauthRepo.Create(ctx, &ent.Oauth{
		AccountID:   created.ID,
		Unionid:     callback.UnionID,
		OauthClient: callback.Provider,
		OauthOpenid: callback.OpenID,
		Nickname:    callback.Nickname,
		Status:      1,
	})
	if err != nil {
		return nil, err
	}

	return &OAuthBindingResult{
		Action:  "create",
		Account: created,
		Message: "账号创建成功并已绑定",
	}, nil
}

// BindOAuthToAccount 绑定OAuth到已有账号
func (uc *OAuthBindingUsecase) BindOAuthToAccount(
	ctx context.Context,
	accountID int64,
	provider string,
	openID string,
	unionID string,
	nickname string,
) error {
	// 检查是否已被其他账号绑定
	existing, err := uc.oauthRepo.FindByOAuth(ctx, provider, openID)
	if err != nil && !stderrors.Is(err, ErrAccountNotFound) {
		return err
	}
	if existing != nil {
		return errors.BadRequest("OAUTH_ALREADY_BOUND", "该第三方账号已被绑定")
	}

	// 创建绑定
	return uc.oauthRepo.Create(ctx, &ent.Oauth{
		AccountID:   accountID,
		Unionid:     unionID,
		OauthClient: provider,
		OauthOpenid: openID,
		Nickname:    nickname,
		Status:      1,
	})
}

// UnbindOAuth 解绑OAuth
func (uc *OAuthBindingUsecase) UnbindOAuth(ctx context.Context, accountID int64, provider string) error {
	return uc.oauthRepo.DeleteByAccountAndProvider(ctx, accountID, provider)
}

// ListOAuthBindings 获取账号的OAuth绑定列表
func (uc *OAuthBindingUsecase) ListOAuthBindings(ctx context.Context, accountID int64) ([]*ent.Oauth, error) {
	return uc.oauthRepo.ListByAccountID(ctx, accountID)
}

// ResolveOrCreateAccount 解析或创建 OAuth 账号
// 返回：账号对象、是否新创建、错误
func (uc *OAuthBindingUsecase) ResolveOrCreateAccount(ctx context.Context, providerName string, openID, unionID, nickname, email, mobile, avatar string) (*ent.Account, bool, error) {
	if openID == "" {
		return nil, false, fmt.Errorf("missing openid")
	}

	// 1. 检查是否已绑定
	existingBinding, err := uc.oauthRepo.FindByOAuth(ctx, providerName, openID)
	if err != nil {
		return nil, false, err
	}
	if existingBinding != nil {
		account, err := uc.accountRepo.FindByID(ctx, existingBinding.AccountID)
		return account, false, err
	}

	// 2. 尝试通过邮箱或手机号查找已有账号
	var account *ent.Account
	if email != "" {
		account, err = uc.accountRepo.FindByEmail(ctx, email)
		if err != nil && !stderrors.Is(err, ErrAccountNotFound) {
			return nil, false, err
		}
	}
	if account == nil && mobile != "" {
		account, err = uc.accountRepo.FindByMobile(ctx, mobile)
		if err != nil && !stderrors.Is(err, ErrAccountNotFound) {
			return nil, false, err
		}
	}

	// 3. 如果找到已有账号，创建绑定并返回
	if account != nil {
		if err := uc.oauthRepo.Create(ctx, &ent.Oauth{
			AccountID:   account.ID,
			Unionid:     unionID,
			OauthClient: providerName,
			OauthOpenid: openID,
			Nickname:    nickname,
			Status:      1,
		}); err != nil {
			// 如果因唯一索引冲突失败，说明并发请求已创建绑定，重新查询
			if ent.IsConstraintError(err) {
				existingBinding, retryErr := uc.oauthRepo.FindByOAuth(ctx, providerName, openID)
				if retryErr != nil {
					return nil, false, retryErr
				}
				if existingBinding != nil {
					account, retryErr = uc.accountRepo.FindByID(ctx, existingBinding.AccountID)
					return account, false, retryErr
				}
			}
			return nil, false, err
		}
		return account, false, nil
	}

	// 4. 没有找到已有账号，在事务中创建新账号和绑定
	newAccount := uc.prepareOAuthAccount(providerName, openID, nickname, email, mobile, avatar)
	newBinding := &ent.Oauth{
		Unionid:     unionID,
		OauthClient: providerName,
		OauthOpenid: openID,
		Nickname:    nickname,
		Status:      1,
	}

	account, _, err = uc.oauthRepo.CreateAccountWithBinding(ctx, newAccount, newBinding)
	if err != nil {
		return nil, false, err
	}

	return account, true, nil
}

// prepareOAuthAccount 准备 OAuth 账号数据（不执行创建）
func (uc *OAuthBindingUsecase) prepareOAuthAccount(providerName, openID, nickname, email, mobile, avatar string) *ent.Account {
	// 生成随机密码
	passwordSeed, err := utils.GenerateRandomString(24)
	if err != nil {
		passwordSeed = "random_password"
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(passwordSeed), bcrypt.DefaultCost)
	if err != nil {
		passwordHash = []byte(passwordSeed)
	}

	// 使用 openID 作为用户名，保证唯一性
	username := sanitizeUsername(providerName + "_" + openID)

	return &ent.Account{
		TenantID:     1,
		Username:     username,
		Name:         nickname,
		RealName:     nickname,
		Email:        email,
		Mobile:       mobile,
		Avatar:       avatar,
		Access:       account.Access(auth.AccessUser),
		Status:       1,
		PasswordHash: string(passwordHash),
		Salt:         "bcrypt",
	}
}

// createOAuthAccount 创建 OAuth 账号
func (uc *OAuthBindingUsecase) createOAuthAccount(ctx context.Context, providerName, openID, nickname, email, mobile, avatar string) (*ent.Account, error) {
	// 生成随机密码
	passwordSeed, err := utils.GenerateRandomString(24)
	if err != nil {
		return nil, err
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(passwordSeed), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 使用 openID 作为用户名，保证唯一性
	username := sanitizeUsername(providerName + "_" + openID)

	return uc.accountRepo.CreateAccount(ctx, &ent.Account{
		TenantID:     1,
		Username:     username,
		Name:         nickname,
		RealName:     nickname,
		Email:        email,
		Mobile:       mobile,
		Avatar:       avatar,
		Access:       account.Access(auth.AccessUser),
		Status:       1,
		PasswordHash: string(passwordHash),
		Salt:         "bcrypt",
	})
}

// IssueLocalLogin 发放本地登录凭证
func (uc *OAuthBindingUsecase) IssueLocalLogin(ctx context.Context, account *ent.Account) (*auth.TokenPair, int64, error) {
	// 生成 JWT token
	tokenPair, err := uc.jwtManager.GenerateTokenPair(account.ID, account.TenantID, auth.Access(account.Access))
	if err != nil {
		return nil, 0, err
	}

	// 生成会话 token
	sessionToken, err := utils.GenerateRandomString(32)
	if err != nil {
		return nil, 0, err
	}

	// 创建会话
	session, err := uc.sessionRepo.Create(ctx, &ent.LoginSession{
		UserID:       account.ID,
		TenantID:     account.TenantID,
		SessionToken: sessionToken,
		LastActiveAt: time.Now(),
		ExpiresAt:    time.Now().Add(uc.jwtManager.GetRefreshExpireDuration()),
		Status:       SessionStatusActive,
	})
	if err != nil {
		return nil, 0, err
	}

	// 发布 OAuth 认证成功事件
	if uc.eventPublisher != nil {
		evt := event.NewSessionEvent(event.EventOAuthAuthenticated, session.ID, account.ID, account.TenantID).
			WithAuthMethod(event.AuthMethodOAuth)
		_ = uc.eventPublisher.PublishAsync(ctx, evt)

		// 发布 Token 签发事件
		tokenEvt := event.NewSessionEvent(event.EventTokenIssued, session.ID, account.ID, account.TenantID).
			WithMetadata("access_jti", tokenPair.AccessJTI).
			WithMetadata("refresh_jti", tokenPair.RefreshJTI)
		_ = uc.eventPublisher.PublishAsync(ctx, tokenEvt)

		// 发布登录成功事件
		loginEvt := event.NewSessionEvent(event.EventLoginSuccess, session.ID, account.ID, account.TenantID)
		_ = uc.eventPublisher.PublishAsync(ctx, loginEvt)
	}

	return tokenPair, session.ID, nil
}

// GetAccessExpireDuration 获取 access token 过期时间
func (uc *OAuthBindingUsecase) GetAccessExpireDuration() time.Duration {
	return uc.jwtManager.GetAccessExpireDuration()
}

// StoreOAuthState 存储 OAuth state（防 CSRF）
// userID=0 表示登录场景，否则表示绑定场景
func (uc *OAuthBindingUsecase) StoreOAuthState(ctx context.Context, state string, userID int64, provider string) error {
	return uc.oauthRepo.StoreOAuthState(ctx, state, userID, provider)
}

// VerifyOAuthState 验证 OAuth state（防 CSRF）
// 登录场景传 userID=0，绑定场景传当前用户 ID
func (uc *OAuthBindingUsecase) VerifyOAuthState(ctx context.Context, state string, userID int64, provider string) (bool, error) {
	return uc.oauthRepo.VerifyOAuthState(ctx, state, userID, provider)
}

// sanitizeUsername 清理用户名
func sanitizeUsername(input string) string {
	input = strings.TrimSpace(strings.ToLower(input))
	input = strings.ReplaceAll(input, " ", "_")
	if input == "" {
		return "oauth_user"
	}

	var builder strings.Builder
	for _, r := range input {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			builder.WriteRune(r)
		}
	}

	result := builder.String()
	if result == "" {
		return "oauth_user"
	}
	return result
}

// OAuthRepo OAuth仓库接口
type OAuthRepo interface {
	FindByOAuth(ctx context.Context, provider string, openID string) (*ent.Oauth, error)
	FindByAccountID(ctx context.Context, accountID int64) ([]*ent.Oauth, error)
	Create(ctx context.Context, oauth *ent.Oauth) error
	DeleteByAccountAndProvider(ctx context.Context, accountID int64, provider string) error
	ListByAccountID(ctx context.Context, accountID int64) ([]*ent.Oauth, error)
	// CreateAccountWithBinding 在事务中创建账户和OAuth绑定
	CreateAccountWithBinding(ctx context.Context, account *ent.Account, oauthBinding *ent.Oauth) (*ent.Account, *ent.Oauth, error)
	// StoreOAuthState 存储 OAuth state 到 Redis（10分钟过期）
	// userID=0 表示登录场景，否则表示绑定场景
	StoreOAuthState(ctx context.Context, state string, userID int64, provider string) error
	// VerifyOAuthState 验证并删除 state，返回是否有效
	VerifyOAuthState(ctx context.Context, state string, userID int64, provider string) (bool, error)
}