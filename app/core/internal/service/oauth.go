package service

import (
	"context"
	"fmt"
	"net/url"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/infra/utils"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/aqcool/cool-platform/app/core/internal/infra/oauth"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// OAuthService OAuth HTTP 服务
type OAuthService struct {
	authUsecase    *biz.OAuthAuthUsecase
	bindingUsecase *biz.OAuthBindingUsecase
	providerUsecase *biz.OAuthProviderUsecase
	log            *log.Helper
}

// NewOAuthService 创建 OAuth HTTP 服务
func NewOAuthService(
	authUsecase *biz.OAuthAuthUsecase,
	bindingUsecase *biz.OAuthBindingUsecase,
	providerUsecase *biz.OAuthProviderUsecase,
	logger log.Logger,
) *OAuthService {
	return &OAuthService{
		authUsecase:    authUsecase,
		bindingUsecase: bindingUsecase,
		providerUsecase: providerUsecase,
		log:            log.NewHelper(logger),
	}
}

// Authorize OAuth 授权端点
func (s *OAuthService) Authorize(ctx context.Context, req *v1.AuthorizeRequest) (*v1.AuthorizeResponse, error) {
	authorizeReq := &biz.AuthorizeRequest{
		ClientID:            req.ClientId,
		RedirectURI:         req.RedirectUri,
		ResponseType:        req.ResponseType,
		Scope:               req.Scope,
		State:               req.State,
		CodeChallenge:       req.CodeChallenge,
		CodeChallengeMethod: req.CodeChallengeMethod,
	}

	// 从上下文获取用户认证信息
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, errors.Unauthorized(oauth.ErrUnauthorizedClient, "user not authenticated")
	}
	authorizeReq.UserID = a.UserID
	authorizeReq.TenantID = a.TenantID

	response, err := s.authUsecase.Authorize(ctx, authorizeReq)
	if err != nil {
		s.log.Errorf("authorize failed: %v", err)
		return nil, s.oauthErrorToKratosError(err)
	}

	return &v1.AuthorizeResponse{
		Code:  response.Code,
		State: response.State,
	}, nil
}

// Token Token 端点
func (s *OAuthService) Token(ctx context.Context, req *v1.TokenRequest) (*v1.TokenResponse, error) {
	tokenReq := &biz.TokenRequest{
		GrantType:    req.GrantType,
		Code:         req.Code,
		ClientID:     req.ClientId,
		ClientSecret: req.ClientSecret,
		RedirectURI:  req.RedirectUri,
		CodeVerifier: req.CodeVerifier,
		RefreshToken: req.RefreshToken,
		Scope:        req.Scope,
	}

	response, err := s.authUsecase.Token(ctx, tokenReq)
	if err != nil {
		s.log.Errorf("token request failed: %v", err)
		return nil, s.oauthErrorToKratosError(err)
	}

	return &v1.TokenResponse{
		AccessToken:  response.AccessToken,
		TokenType:    response.TokenType,
		ExpiresIn:    response.ExpiresIn,
		RefreshToken: response.RefreshToken,
		Scope:        response.Scope,
	}, nil
}

// Introspect Token 内省端点
func (s *OAuthService) Introspect(ctx context.Context, req *v1.IntrospectRequest) (*v1.IntrospectResponse, error) {
	introspectReq := &biz.IntrospectRequest{
		Token:         req.Token,
		TokenTypeHint: req.TokenTypeHint,
	}

	response, err := s.authUsecase.Introspect(ctx, introspectReq)
	if err != nil {
		s.log.Errorf("introspect failed: %v", err)
		return nil, s.oauthErrorToKratosError(err)
	}

	return &v1.IntrospectResponse{
		Active:     response.Active,
		ClientId:   response.ClientID,
		Username:   response.Username,
		Scope:      response.Scope,
		TokenType:  response.TokenType,
		Exp:        response.ExpiresAt,
		Iat:        response.IssuedAt,
		Nbf:        response.NotBefore,
		Sub:        response.Subject,
		Aud:        response.Audience,
		Iss:        response.Issuer,
		Jti:        response.JTI,
		UserId:     response.UserID,
		TenantId:   response.TenantID,
		Access:     response.Access,
		Acr:        response.ACR,
		AuthTime:   response.AuthTime,
	}, nil
}

// Revoke Token 吊销端点
func (s *OAuthService) Revoke(ctx context.Context, req *v1.RevokeRequest) (*emptypb.Empty, error) {
	revokeReq := &biz.RevokeRequest{
		Token:         req.Token,
		TokenTypeHint: req.TokenTypeHint,
	}

	if err := s.authUsecase.Revoke(ctx, revokeReq); err != nil {
		s.log.Errorf("revoke failed: %v", err)
		return nil, s.oauthErrorToKratosError(err)
	}

	return &emptypb.Empty{}, nil
}

// ListProviders 列出可用第三方登录提供商
func (s *OAuthService) ListProviders(ctx context.Context, req *emptypb.Empty) (*v1.ListProvidersResponse, error) {
	providers := s.providerResponse()
	return &v1.ListProvidersResponse{
		Providers: providers,
	}, nil
}

// GetAuthURL 获取第三方授权地址
func (s *OAuthService) GetAuthURL(ctx context.Context, req *v1.GetAuthURLRequest) (*v1.GetAuthURLResponse, error) {
	if req.Provider == "" || req.RedirectUri == "" {
		return nil, errors.BadRequest(oauth.ErrInvalidRequest, "provider and redirect_uri are required")
	}

	provider, err := s.buildProvider(req.Provider, req.RedirectUri)
	if err != nil {
		return nil, errors.BadRequest(oauth.ErrInvalidRequest, err.Error())
	}

	state, err := generateOAuthState()
	if err != nil {
		return nil, errors.InternalServer(oauth.ErrServerError, "failed to generate state")
	}

	// 存储 state，绑定用户（如果已登录）或标记为登录场景
	authInfo, _ := auth.FromContext(ctx)
	var userID int64
	if authInfo != nil {
		userID = authInfo.UserID
	}
	if err := s.bindingUsecase.StoreOAuthState(ctx, state, userID, req.Provider); err != nil {
		return nil, errors.InternalServer(oauth.ErrServerError, "failed to store state")
	}

	return &v1.GetAuthURLResponse{
		AuthUrl: provider.GetAuthURL(state),
		State:   state,
	}, nil
}

// OAuthLogin 第三方登录
func (s *OAuthService) OAuthLogin(ctx context.Context, req *v1.OAuthLoginRequest) (*v1.OAuthLoginResponse, error) {
	// 验证 state（登录场景 userID=0）
	valid, err := s.bindingUsecase.VerifyOAuthState(ctx, req.State, 0, req.Provider)
	if err != nil || !valid {
		return nil, errors.BadRequest(oauth.ErrInvalidRequest, "invalid or expired state")
	}

	provider, err := s.buildProvider(req.Provider, req.RedirectUri)
	if err != nil {
		return nil, errors.BadRequest(oauth.ErrInvalidRequest, err.Error())
	}

	tokenResp, err := provider.ExchangeToken(ctx, req.Code)
	if err != nil {
		return nil, errors.BadRequest(oauth.ErrInvalidGrant, err.Error())
	}

	// 优先使用 tokenResp 中的 OpenID（由 OAuth provider API 返回，已验证）
	// 如果需要更多信息，尝试调用 GetUserInfo
	var userInfo *oauth.UserInfo
	if tokenResp.OpenID != "" {
		userInfo = &oauth.UserInfo{
			OpenID:  tokenResp.OpenID,
			UnionID: tokenResp.UnionID,
		}
		// 尝试获取更多信息，失败不影响登录
		if extra, err := provider.GetUserInfo(ctx, tokenResp.AccessToken); err == nil && extra != nil {
			userInfo.Nickname = extra.Nickname
			userInfo.Email = extra.Email
			userInfo.Mobile = extra.Mobile
			userInfo.Avatar = extra.Avatar
		}
	} else {
		// tokenResp 没有 OpenID，必须调用 GetUserInfo
		userInfo, err = provider.GetUserInfo(ctx, tokenResp.AccessToken)
		if err != nil {
			return nil, errors.InternalServer(oauth.ErrServerError, err.Error())
		}
	}
	if userInfo.OpenID == "" {
		return nil, errors.InternalServer(oauth.ErrServerError, "missing openid from OAuth provider")
	}

	// 使用 usecase 处理账号解析和创建
	account, created, err := s.bindingUsecase.ResolveOrCreateAccount(
		ctx,
		req.Provider,
		userInfo.OpenID,
		userInfo.UnionID,
		userInfo.Nickname,
		userInfo.Email,
		userInfo.Mobile,
		userInfo.Avatar,
	)
	if err != nil {
		return nil, errors.InternalServer(oauth.ErrServerError, err.Error())
	}

	// 使用 usecase 发放本地登录凭证
	localToken, sessionID, err := s.bindingUsecase.IssueLocalLogin(ctx, account)
	if err != nil {
		return nil, errors.InternalServer(oauth.ErrServerError, err.Error())
	}

	return &v1.OAuthLoginResponse{
		Bound:        true,
		Created:      created,
		AccessToken:  localToken.AccessToken,
		RefreshToken: localToken.RefreshToken,
		ExpiresIn:    int64(s.bindingUsecase.GetAccessExpireDuration().Seconds()),
		SessionId:    fmt.Sprintf("%d", sessionID),
	}, nil
}

// ListBindings 获取当前用户已绑定的第三方账号
func (s *OAuthService) ListBindings(ctx context.Context, req *emptypb.Empty) (*v1.ListBindingsResponse, error) {
	currentAuth, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	bindings, err := s.bindingUsecase.ListOAuthBindings(ctx, currentAuth.UserID)
	if err != nil {
		return nil, errors.InternalServer(oauth.ErrServerError, err.Error())
	}

	bindingMap := make(map[string]*v1.OAuthBinding, len(bindings))
	for _, binding := range bindings {
		bindingMap[binding.OauthClient] = &v1.OAuthBinding{
			Provider:    binding.OauthClient,
			Nickname:    binding.Nickname,
			OauthOpenid: binding.OauthOpenid,
			CreatedAt:   timestamppb.New(binding.CreatedAt),
			UpdatedAt:   timestamppb.New(binding.UpdatedAt),
		}
	}

	return &v1.ListBindingsResponse{
		Providers: s.providerResponse(),
		Bindings:  bindingMap,
	}, nil
}

// BindOAuth 绑定当前登录账号到第三方账号
func (s *OAuthService) BindOAuth(ctx context.Context, req *v1.BindOAuthRequest) (*v1.BindOAuthResponse, error) {
	currentAuth, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// 验证 state（绑定场景需匹配当前用户）
	valid, err := s.bindingUsecase.VerifyOAuthState(ctx, req.State, currentAuth.UserID, req.Provider)
	if err != nil || !valid {
		return nil, errors.BadRequest(oauth.ErrInvalidRequest, "invalid or expired state")
	}

	provider, err := s.buildProvider(req.Provider, req.RedirectUri)
	if err != nil {
		return nil, errors.BadRequest(oauth.ErrInvalidRequest, err.Error())
	}

	tokenResp, err := provider.ExchangeToken(ctx, req.Code)
	if err != nil {
		return nil, errors.BadRequest(oauth.ErrInvalidGrant, err.Error())
	}

	// 优先使用 tokenResp 中的 OpenID（由 OAuth provider API 返回，已验证）
	// 如果需要更多信息，尝试调用 GetUserInfo
	var userInfo *oauth.UserInfo
	if tokenResp.OpenID != "" {
		userInfo = &oauth.UserInfo{
			OpenID:  tokenResp.OpenID,
			UnionID: tokenResp.UnionID,
		}
		// 尝试获取更多信息，失败不影响绑定
		if extra, err := provider.GetUserInfo(ctx, tokenResp.AccessToken); err == nil && extra != nil {
			userInfo.Nickname = extra.Nickname
			userInfo.Email = extra.Email
			userInfo.Mobile = extra.Mobile
			userInfo.Avatar = extra.Avatar
		}
	} else {
		// tokenResp 没有 OpenID，必须调用 GetUserInfo
		userInfo, err = provider.GetUserInfo(ctx, tokenResp.AccessToken)
		if err != nil {
			return nil, errors.InternalServer(oauth.ErrServerError, err.Error())
		}
	}
	if userInfo.OpenID == "" {
		return nil, errors.InternalServer(oauth.ErrServerError, "missing openid from OAuth provider")
	}

	if err := s.bindingUsecase.BindOAuthToAccount(
		ctx,
		currentAuth.UserID,
		req.Provider,
		userInfo.OpenID,
		userInfo.UnionID,
		userInfo.Nickname,
	); err != nil {
		return nil, errors.BadRequest(oauth.ErrInvalidRequest, err.Error())
	}

	return &v1.BindOAuthResponse{
		Bound:   true,
		Message: "绑定成功",
	}, nil
}

// UnbindOAuth 解绑当前账号的第三方绑定
func (s *OAuthService) UnbindOAuth(ctx context.Context, req *v1.UnbindOAuthRequest) (*emptypb.Empty, error) {
	currentAuth, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if req.Provider == "" {
		return nil, errors.BadRequest(oauth.ErrInvalidRequest, "provider is required")
	}

	if err := s.bindingUsecase.UnbindOAuth(ctx, currentAuth.UserID, req.Provider); err != nil {
		return nil, errors.InternalServer(oauth.ErrServerError, err.Error())
	}

	return &emptypb.Empty{}, nil
}

// oauthErrorToKratosError 将 OAuth 错误转换为 Kratos 错误
func (s *OAuthService) oauthErrorToKratosError(err error, descriptions ...string) error {
	if oauthErr, ok := err.(*oauth.OAuthError); ok {
		return errors.BadRequest(oauthErr.ErrorCode, oauthErr.ErrorDescription)
	}

	description := "internal server error"
	if len(descriptions) > 0 {
		description = descriptions[0]
	}

	return errors.InternalServer(oauth.ErrServerError, description)
}

type oauthProviderRuntimeConfig struct {
	name          string
	displayName   string
	clientID      string
	clientSecret  string
	extra         map[string]string
}

// loadProviderConfigs 从数据库加载 Provider 配置
func (s *OAuthService) loadProviderConfigs(ctx context.Context) []oauthProviderRuntimeConfig {
	// 从数据库读取所有启用的 Provider
	providers, err := s.providerUsecase.ListAll(ctx, 0) // tenantID=0 表示查询所有租户的配置
	if err != nil {
		s.log.Warnf("failed to load oauth providers from database: %v", err)
		return []oauthProviderRuntimeConfig{}
	}

	configs := make([]oauthProviderRuntimeConfig, 0, len(providers))
	for _, p := range providers {
		extra, err := biz.ParseExtraConfig(p.ExtraConfig)
		if err != nil {
			s.log.Warnf("failed to parse extra config for provider %s: %v", p.Name, err)
			extra = make(map[string]string)
		}

		configs = append(configs, oauthProviderRuntimeConfig{
			name:         p.Name,
			displayName:  p.DisplayName,
			clientID:     p.ClientID,
			clientSecret: p.ClientSecret,
			extra:        extra,
		})
	}

	return configs
}

// providerResponse 返回 Provider 列表响应
func (s *OAuthService) providerResponse() []*v1.OAuthProvider {
	// 从数据库读取配置
	providers, err := s.providerUsecase.ListAll(context.Background(), 0)
	if err != nil {
		s.log.Warnf("failed to load oauth providers: %v", err)
		return []*v1.OAuthProvider{}
	}

	result := make([]*v1.OAuthProvider, 0, len(providers))
	for _, p := range providers {
		result = append(result, &v1.OAuthProvider{
			Id:          int32(p.ID),
			Name:        p.Name,
			DisplayName: p.DisplayName,
			Enabled:     p.Status == 1, // status=1 表示启用
		})
	}
	return result
}

// isProviderEnabled 检查 Provider 是否启用
func (s *OAuthService) isProviderEnabled(config oauthProviderRuntimeConfig) bool {
	return config.clientID != "" && config.clientSecret != ""
}

// buildProvider 构建 OAuth Provider 实例
func (s *OAuthService) buildProvider(providerName, redirectURI string) (oauth.Provider, error) {
	redirectWithProvider, err := appendProviderToRedirectURI(redirectURI, providerName)
	if err != nil {
		return nil, err
	}

	// 从数据库读取配置
	provider, err := s.providerUsecase.GetByName(context.Background(), providerName)
	if err != nil {
		return nil, fmt.Errorf("provider %s is not configured", providerName)
	}

	if provider.Status != 1 {
		return nil, fmt.Errorf("provider %s is disabled", providerName)
	}

	extra, err := biz.ParseExtraConfig(provider.ExtraConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to parse extra config: %v", err)
	}

	switch provider.ProviderType {
	case "dingtalk":
		return oauth.NewDingTalkProvider(provider.ClientID, provider.ClientSecret, redirectWithProvider), nil
	case "wecom":
		agentID := extra["agent_id"]
		return oauth.NewWeComProvider(provider.ClientID, provider.ClientSecret, agentID, redirectWithProvider), nil
	case "feishu":
		return oauth.NewFeishuProvider(provider.ClientID, provider.ClientSecret, redirectWithProvider), nil
	case "wechat":
		return oauth.NewWeChatProvider(provider.ClientID, provider.ClientSecret, redirectWithProvider), nil
	case "qq":
		return oauth.NewQQProvider(provider.ClientID, provider.ClientSecret, redirectWithProvider), nil
	default:
		return nil, fmt.Errorf("unsupported provider type: %s", provider.ProviderType)
	}
}

func appendProviderToRedirectURI(redirectURI, provider string) (string, error) {
	parsed, err := url.Parse(redirectURI)
	if err != nil {
		return "", err
	}
	query := parsed.Query()
	query.Set("provider", provider)
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

func generateOAuthState() (string, error) {
	return utils.GenerateRandomString(16)
}
