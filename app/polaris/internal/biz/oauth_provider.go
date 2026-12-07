package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// OAuthProviderRepo OAuth Provider 仓库接口
type OAuthProviderRepo interface {
	Create(ctx context.Context, provider *ent.OAuthProvider) (*ent.OAuthProvider, error)
	Update(ctx context.Context, provider *ent.OAuthProvider) (*ent.OAuthProvider, error)
	Delete(ctx context.Context, id int64) error
	FindByID(ctx context.Context, id int64) (*ent.OAuthProvider, error)
	FindByName(ctx context.Context, name string) (*ent.OAuthProvider, error)
	ListAll(ctx context.Context, tenantID int64) ([]*ent.OAuthProvider, error)
	ListByTenant(ctx context.Context, tenantID int64) ([]*ent.OAuthProvider, error)
}

// OAuthProviderUsecase OAuth Provider 业务逻辑
type OAuthProviderUsecase struct {
	repo    OAuthProviderRepo
	factory ExternalOAuthClientFactory
	log     *slog.Logger
}

// NewOAuthProviderUsecase 创建 OAuth Provider 业务逻辑
func NewOAuthProviderUsecase(repo OAuthProviderRepo, factory ExternalOAuthClientFactory, logger *slog.Logger) *OAuthProviderUsecase {
	return &OAuthProviderUsecase{
		repo:    repo,
		factory: factory,
		log:     logger,
	}
}

// Create 创建 OAuth Provider
func (uc *OAuthProviderUsecase) Create(ctx context.Context, provider *ent.OAuthProvider) (*ent.OAuthProvider, error) {
	// 设置默认值
	if provider.Status == 0 {
		provider.Status = 1
	}

	return uc.repo.Create(ctx, provider)
}

// Update 更新 OAuth Provider
func (uc *OAuthProviderUsecase) Update(ctx context.Context, provider *ent.OAuthProvider) (*ent.OAuthProvider, error) {
	return uc.repo.Update(ctx, provider)
}

// Delete 删除 OAuth Provider
func (uc *OAuthProviderUsecase) Delete(ctx context.Context, id int64) error {
	return uc.repo.Delete(ctx, id)
}

// Get 获取 OAuth Provider
func (uc *OAuthProviderUsecase) Get(ctx context.Context, id int64) (*ent.OAuthProvider, error) {
	return uc.repo.FindByID(ctx, id)
}

// GetByName 根据名称获取 OAuth Provider
func (uc *OAuthProviderUsecase) GetByName(ctx context.Context, name string) (*ent.OAuthProvider, error) {
	return uc.repo.FindByName(ctx, name)
}

// ListAll 列出所有启用的 OAuth Provider
func (uc *OAuthProviderUsecase) ListAll(ctx context.Context, tenantID int64) ([]*ent.OAuthProvider, error) {
	return uc.repo.ListAll(ctx, tenantID)
}

// ParseExtraConfig 解析额外配置
func ParseExtraConfig(extraConfig string) (map[string]string, error) {
	if extraConfig == "" {
		return make(map[string]string), nil
	}

	var config map[string]string
	err := json.Unmarshal([]byte(extraConfig), &config)
	if err != nil {
		return nil, err
	}

	return config, nil
}

func isSupportedOAuthProviderType(providerType string) bool {
	switch providerType {
	case "dingtalk", "wecom", "feishu", "wechat", "qq",
		"github", "google", "gitee", "gitlab", "microsoft",
		"oauth2", "oidc", "saml":
		return true
	default:
		return false
	}
}

func isValidHTTPURL(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false
	}
	parsed, err := url.ParseRequestURI(trimmed)
	if err != nil {
		return false
	}
	return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

func validateOAuthProviderExtraConfig(providerType, extraConfig string) error {
	trimmed := strings.TrimSpace(extraConfig)
	parsed := make(map[string]string)
	if trimmed != "" {
		cfg, err := ParseExtraConfig(trimmed)
		if err != nil {
			return errors.BadRequest("INVALID_EXTRA_CONFIG", "扩展配置必须是合法的键值 JSON 对象")
		}
		parsed = cfg
	}

	switch providerType {
	case "oauth2", "oidc":
		for _, field := range []struct {
			key   string
			label string
		}{
			{key: "auth_url", label: "授权端点 (auth_url)"},
			{key: "token_url", label: "令牌端点 (token_url)"},
			{key: "userinfo_url", label: "用户信息端点 (userinfo_url)"},
		} {
			if !isValidHTTPURL(parsed[field.key]) {
				return errors.BadRequest("INVALID_EXTRA_CONFIG", fmt.Sprintf("请填写合法的 %s（需以 http:// 或 https:// 开头）", field.label))
			}
		}
	case "gitlab":
		if baseURL := strings.TrimSpace(parsed["base_url"]); baseURL != "" && !isValidHTTPURL(baseURL) {
			return errors.BadRequest("INVALID_EXTRA_CONFIG", "GitLab 实例地址 (base_url) 必须是合法的 HTTP/HTTPS URL")
		}
	case "wechat":
		switch strings.TrimSpace(parsed["login_mode"]) {
		case "", "pc_qr", "mp_oauth", "miniprogram":
		default:
			return errors.BadRequest("INVALID_EXTRA_CONFIG", "暂不支持该微信登录模式，当前仅支持 PC 微信扫码、微信网页授权和微信小程序")
		}
	case "qq", "github":
		switch strings.TrimSpace(parsed["login_mode"]) {
		case "", "web":
		default:
			return errors.BadRequest("INVALID_EXTRA_CONFIG", "暂不支持该登录模式，当前仅支持 Web 端授权登录")
		}
	case "wecom":
		switch strings.TrimSpace(parsed["login_mode"]) {
		case "", "self_built":
		default:
			return errors.BadRequest("INVALID_EXTRA_CONFIG", "暂不支持该企业微信登录模式，当前仅支持企业微信自建应用扫码")
		}
	case "dingtalk":
		switch strings.TrimSpace(parsed["login_mode"]) {
		case "", "h5_app":
		default:
			return errors.BadRequest("INVALID_EXTRA_CONFIG", "暂不支持该钉钉登录模式，当前仅支持钉钉 H5 微应用（企业内部开发）")
		}
	}
	return nil
}

func convertOAuthProviderConfig(po *ent.OAuthProvider) *v1.OAuthProviderConfig {
	if po == nil {
		return nil
	}
	cfg := &v1.OAuthProviderConfig{
		Id:           po.ID,
		TenantId:     po.TenantID,
		Name:         po.Name,
		DisplayName:  po.DisplayName,
		ProviderType: po.ProviderType,
		ClientId:     po.ClientID,
		HasSecret:    po.ClientSecret != "",
		ExtraConfig:  po.ExtraConfig,
		Status:       int32(po.Status),
	}
	if !po.CreatedAt.IsZero() {
		cfg.CreatedAt = timestamppb.New(po.CreatedAt)
	}
	if !po.UpdatedAt.IsZero() {
		cfg.UpdatedAt = timestamppb.New(po.UpdatedAt)
	}
	return cfg
}

// ensureProviderAccess 校验当前身份对 OAuth 提供商配置的租户归属（非超管严禁跨租户操作）。
func (uc *OAuthProviderUsecase) ensureProviderAccess(ctx context.Context, id int64) (*ent.OAuthProvider, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	provider, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !claims.IsSuper && provider.TenantID != claims.TenantID {
		return nil, errors.NotFound("OAUTH_PROVIDER_NOT_FOUND", "OAuth 提供方不存在")
	}
	return provider, nil
}

// ListProviderConfigsFromProto 列出当前租户的全部 OAuth 提供商配置
func (uc *OAuthProviderUsecase) ListProviderConfigsFromProto(ctx context.Context, _ *emptypb.Empty) (*v1.ListOAuthProviderConfigsResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	providers, err := uc.repo.ListByTenant(ctx, claims.TenantID)
	if err != nil {
		return nil, err
	}
	items := make([]*v1.OAuthProviderConfig, 0, len(providers))
	for _, p := range providers {
		items = append(items, convertOAuthProviderConfig(p))
	}
	return &v1.ListOAuthProviderConfigsResponse{
		Items: items,
		Total: int32(len(items)),
	}, nil
}

// GetProviderConfigFromProto 获取单个 OAuth 提供商配置详情
func (uc *OAuthProviderUsecase) GetProviderConfigFromProto(ctx context.Context, req *v1.GetOAuthProviderConfigRequest) (*v1.OAuthProviderConfig, error) {
	provider, err := uc.ensureProviderAccess(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return convertOAuthProviderConfig(provider), nil
}

// CreateProviderConfigFromProto 创建 OAuth 提供商配置
func (uc *OAuthProviderUsecase) CreateProviderConfigFromProto(ctx context.Context, req *v1.CreateOAuthProviderConfigRequest) (*v1.OAuthProviderConfig, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	name := strings.TrimSpace(req.GetName())
	displayName := strings.TrimSpace(req.GetDisplayName())
	providerType := strings.TrimSpace(req.GetProviderType())
	clientID := strings.TrimSpace(req.GetClientId())
	clientSecret := strings.TrimSpace(req.GetClientSecret())
	extraConfig := strings.TrimSpace(req.GetExtraConfig())

	if name == "" || displayName == "" || clientID == "" || clientSecret == "" {
		return nil, errors.BadRequest("INVALID_OAUTH_PROVIDER", "请完整填写标识、显示名称、Client ID 和 Client Secret")
	}
	if !isSupportedOAuthProviderType(providerType) {
		return nil, errors.BadRequest("UNSUPPORTED_PROVIDER_TYPE", "不支持的第三方身份源类型")
	}
	if err := validateOAuthProviderExtraConfig(providerType, extraConfig); err != nil {
		return nil, err
	}

	status := int(req.GetStatus())
	if status != 1 && status != 2 {
		status = 1
	}

	created, err := uc.Create(ctx, &ent.OAuthProvider{
		TenantID:     claims.TenantID,
		Name:         name,
		DisplayName:  displayName,
		ProviderType: providerType,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		ExtraConfig:  extraConfig,
		Status:       status,
	})
	if err != nil {
		return nil, err
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      created.TenantID,
		EventType:     "oauth_provider.created",
		OperationType: AdminOperationCreate,
		ResourceType:  AdminResourceOAuthProvider,
		TargetType:    "oauth_provider",
		TargetID:      auditID(created.ID),
		TargetName:    created.DisplayName,
		Summary:       fmt.Sprintf("新增第三方身份源 %s (%s)", created.DisplayName, created.ProviderType),
		Representation: map[string]any{
			"name":          created.Name,
			"display_name":  created.DisplayName,
			"provider_type": created.ProviderType,
			"status":        created.Status,
		},
	})
	return convertOAuthProviderConfig(created), nil
}

// UpdateProviderConfigFromProto 更新 OAuth 提供商配置（留空 client_secret 时保留原密钥）
func (uc *OAuthProviderUsecase) UpdateProviderConfigFromProto(ctx context.Context, req *v1.UpdateOAuthProviderConfigRequest) (*v1.OAuthProviderConfig, error) {
	existing, err := uc.ensureProviderAccess(ctx, req.GetId())
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.GetName())
	if name == "" {
		name = existing.Name
	}
	displayName := strings.TrimSpace(req.GetDisplayName())
	if displayName == "" {
		displayName = existing.DisplayName
	}
	providerType := strings.TrimSpace(req.GetProviderType())
	if providerType == "" {
		providerType = existing.ProviderType
	}
	if !isSupportedOAuthProviderType(providerType) {
		return nil, errors.BadRequest("UNSUPPORTED_PROVIDER_TYPE", "不支持的第三方身份源类型")
	}
	clientID := strings.TrimSpace(req.GetClientId())
	if clientID == "" {
		clientID = existing.ClientID
	}
	extraConfig := strings.TrimSpace(req.GetExtraConfig())
	if err := validateOAuthProviderExtraConfig(providerType, extraConfig); err != nil {
		return nil, err
	}

	status := int(req.GetStatus())
	if status != 1 && status != 2 {
		status = existing.Status
	}

	clientSecret := strings.TrimSpace(req.GetClientSecret())
	if clientSecret == ConfigSecretMask {
		clientSecret = ""
	}

	updated, err := uc.Update(ctx, &ent.OAuthProvider{
		ID:           existing.ID,
		TenantID:     existing.TenantID,
		Name:         name,
		DisplayName:  displayName,
		ProviderType: providerType,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		ExtraConfig:  extraConfig,
		Status:       status,
	})
	if err != nil {
		return nil, err
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      updated.TenantID,
		EventType:     "oauth_provider.updated",
		OperationType: AdminOperationUpdate,
		ResourceType:  AdminResourceOAuthProvider,
		TargetType:    "oauth_provider",
		TargetID:      auditID(updated.ID),
		TargetName:    updated.DisplayName,
		Summary:       fmt.Sprintf("更新第三方身份源 %s", updated.DisplayName),
		Representation: map[string]any{
			"name":           updated.Name,
			"display_name":   updated.DisplayName,
			"provider_type":  updated.ProviderType,
			"status":         updated.Status,
			"secret_rotated": clientSecret != "",
		},
	})
	return convertOAuthProviderConfig(updated), nil
}

// DeleteProviderConfigFromProto 删除 OAuth 提供商配置
func (uc *OAuthProviderUsecase) DeleteProviderConfigFromProto(ctx context.Context, req *v1.DeleteOAuthProviderConfigRequest) (*emptypb.Empty, error) {
	existing, err := uc.ensureProviderAccess(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if err := uc.Delete(ctx, req.GetId()); err != nil {
		return nil, err
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      existing.TenantID,
		EventType:     "oauth_provider.deleted",
		OperationType: AdminOperationDelete,
		ResourceType:  AdminResourceOAuthProvider,
		TargetType:    "oauth_provider",
		TargetID:      auditID(existing.ID),
		TargetName:    existing.DisplayName,
		Summary:       fmt.Sprintf("删除第三方身份源 %s (%s)", existing.DisplayName, existing.ProviderType),
	})
	return &emptypb.Empty{}, nil
}

// TestProviderConfigFromProto 校验第三方身份源配置并生成授权链接；如携带 code 则尝试完整换取用户信息。
func (uc *OAuthProviderUsecase) TestProviderConfigFromProto(ctx context.Context, req *v1.TestOAuthProviderRequest) (*v1.TestOAuthProviderResponse, error) {
	provider, err := uc.ensureProviderAccess(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(provider.ClientID) == "" || strings.TrimSpace(provider.ClientSecret) == "" {
		return nil, errors.BadRequest("INVALID_OAUTH_PROVIDER", "该身份源缺少 Client ID 或 Client Secret")
	}

	extra, err := ParseExtraConfig(provider.ExtraConfig)
	if err != nil {
		return nil, errors.BadRequest("INVALID_EXTRA_CONFIG", "扩展配置 JSON 解析失败")
	}

	redirectURI := strings.TrimSpace(req.GetRedirectUri())
	if redirectURI == "" {
		redirectURI = "https://localhost/auth/callback"
	}
	redirectWithProvider, err := appendProviderToRedirectURI(redirectURI, provider.Name)
	if err != nil {
		return nil, errors.BadRequest("INVALID_REDIRECT_URI", "回调地址格式无效")
	}

	client, err := uc.factory.New(provider.ProviderType, provider.ClientID, provider.ClientSecret, redirectWithProvider, extra)
	if err != nil {
		return nil, errors.BadRequest("OAUTH_PROVIDER_CONFIG_ERROR", fmt.Sprintf("身份源驱动初始化失败：%v", err))
	}

	if code := strings.TrimSpace(req.GetCode()); code != "" {
		tokenResp, err := client.ExchangeToken(ctx, code)
		if err != nil {
			return nil, errors.BadRequest("OAUTH_PROVIDER_TEST_FAILED", fmt.Sprintf("授权码换取令牌失败：%v", err))
		}
		subject := tokenResp.OpenID
		name := ""
		if userInfo, err := client.GetUserInfo(ctx, tokenResp.AccessToken); err == nil && userInfo != nil {
			if subject == "" {
				subject = userInfo.OpenID
			}
			name = userInfo.Nickname
		}
		return &v1.TestOAuthProviderResponse{
			Subject: subject,
			Name:    name,
			Message: "授权码校验与用户信息获取成功",
		}, nil
	}

	if provider.ProviderType == "wechat" && strings.TrimSpace(extra["login_mode"]) == "miniprogram" {
		return &v1.TestOAuthProviderResponse{
			Message: "微信小程序配置校验通过，请在小程序端通过 wx.login 获取 code 进行登录换取",
		}, nil
	}

	state := strings.TrimSpace(req.GetState())
	if state == "" {
		state, err = generateOAuthState()
		if err != nil {
			state = "test_state"
		}
	}
	authURL := strings.TrimSpace(client.GetAuthURL(state))
	if authURL == "" {
		return nil, errors.BadRequest("OAUTH_PROVIDER_TEST_FAILED", "未能生成有效的第三方授权地址")
	}
	if _, err := url.ParseRequestURI(authURL); err != nil {
		return nil, errors.BadRequest("OAUTH_PROVIDER_TEST_FAILED", "生成的第三方授权地址格式无效")
	}

	return &v1.TestOAuthProviderResponse{
		AuthUrl: authURL,
		Message: "配置校验通过，已成功生成第三方授权链接",
	}, nil
}
